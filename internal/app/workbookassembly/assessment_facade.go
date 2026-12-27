package workbookassembly

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/app/assessmentassembly"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	incidentadmission "github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type assessmentIdempotencyAdapter struct{}

func (assessmentIdempotencyAdapter) AdmitCreateTx(ctx context.Context, tx pgx.Tx, key assessments.CreateIdempotencyKey) (assessments.CreateIdempotencyRecord, bool, error) {
	routeKey := authn.RouteIdempotencyKey{
		RouteKey:    key.RouteKey,
		ActorUserID: key.ActorUserID,
		ScopeKey:    key.ScopeKey,
		ClientTxnID: key.ClientTxnID,
	}
	if err := authn.LockRouteIdempotencyTx(ctx, tx, routeKey); err != nil {
		return assessments.CreateIdempotencyRecord{}, false, err
	}
	record, err := authn.GetRouteIdempotencyTx(ctx, tx, routeKey)
	if errors.Is(err, authn.ErrNotFound) {
		return assessments.CreateIdempotencyRecord{}, false, nil
	}
	if err != nil {
		return assessments.CreateIdempotencyRecord{}, false, err
	}
	receipt, err := decodeAssessmentCreateResult(record.ResponseJSON, record.ScopeKey, record.StatusCode, record.RequestHash)
	if err != nil {
		return assessments.CreateIdempotencyRecord{}, false, err
	}
	return receipt, true, nil
}

func (assessmentIdempotencyAdapter) StoreCreateTx(ctx context.Context, tx pgx.Tx, key assessments.CreateIdempotencyKey, receipt assessments.CreateIdempotencyRecord) error {
	payload, err := encodeAssessmentCreateResult(key.ScopeKey, receipt)
	if err != nil {
		return err
	}
	err = authn.InsertRouteIdempotency(ctx, tx, authn.RouteIdempotencyKey{
		RouteKey:    key.RouteKey,
		ActorUserID: key.ActorUserID,
		ScopeKey:    key.ScopeKey,
		ClientTxnID: key.ClientTxnID,
	}, nil, receipt.RequestHash, http.StatusCreated, payload)
	if authn.IsUniqueViolation(err) {
		return assessments.ErrClientTxnConflict
	}
	return err
}

func NewAssessmentMutationContribution(
	pool dbport.DB,
	projectionRows assessmentprojection.Rows,
	linkRows links.ProjectionRows,
	entitySourceFacts *hostidentity.SourceFacts,
	appender *revisions.Appender,
	publications collaboration.RecordChangedAppender,
	conflictFields conflicttokens.FieldResolver,
) (*assessments.Facade, error) {
	history, err := assessmentassembly.NewRevisionHistory(appender, conflictFields)
	if err != nil {
		return nil, fmt.Errorf("compose assessment facade: %w", err)
	}
	create, err := assessmentassembly.NewCreateDependencies(pool, entitySourceFacts, projectionRows, history, publications)
	if err != nil {
		return nil, fmt.Errorf("compose assessment facade: %w", err)
	}
	supportLinks, err := assessmentassembly.NewSupportLinkApplier(linkRows)
	if err != nil {
		return nil, err
	}
	return assessments.NewFacade(pool, assessments.FacadeDependencies{
		CreateDependencies: create,
		Idempotency:        assessmentIdempotencyAdapter{},
		Incidents:          incidentadmission.NewChecker(pool),
		SupportLinks:       supportLinks,
		ChangeSets:         history,
	})
}
