package workbookassembly

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// partyReceipts keeps Party receipts in Auth's route-idempotency table. It
// stores and returns what Parties gives it; Parties owns the receipt codec.
type partyReceipts struct {
	store *authn.Store
}

func (r partyReceipts) Get(ctx context.Context, key parties.IdempotencyKey) (parties.StoredReceipt, bool, error) {
	record, err := r.store.GetRouteIdempotency(ctx, partyRouteIdempotencyKey(key))
	if errors.Is(err, authn.ErrNotFound) {
		return parties.StoredReceipt{}, false, nil
	}
	if err != nil {
		return parties.StoredReceipt{}, false, err
	}
	return parties.StoredReceipt{RequestHash: record.RequestHash, Status: record.StatusCode, Body: record.ResponseJSON}, true, nil
}

func (partyReceipts) PutTx(ctx context.Context, tx pgx.Tx, key parties.IdempotencyKey, receipt parties.StoredReceipt) error {
	err := authn.InsertRouteIdempotency(ctx, tx, partyRouteIdempotencyKey(key), nil, receipt.RequestHash, receipt.Status, receipt.Body)
	if authn.IsUniqueViolation(err) {
		return parties.ErrClientTxnConflict
	}
	return err
}

func partyRouteIdempotencyKey(key parties.IdempotencyKey) authn.RouteIdempotencyKey {
	return authn.RouteIdempotencyKey{
		RouteKey: key.RouteKey, ActorUserID: key.ActorUserID,
		ScopeKey: key.ScopeKey, ClientTxnID: key.ClientTxnID,
	}
}

func newPartyMutationDependencies(
	pool dbport.DB,
	appender *revisions.Appender,
	conflictFields conflicttokens.FieldResolver,
	projectionRows partyprojection.Rows,
	publications collaboration.RecordChangedAppender,
) parties.MutationDependencies {
	return parties.MutationDependencies{
		IncidentState:     admission.NewChecker(pool),
		Receipts:          partyReceipts{store: authn.NewStore(pool)},
		RecordEnvelopes:   records.NewStore(pool),
		Projections:       projectionRows,
		Revisions:         appender,
		RevisionWindow:    conflicttokens.NewRevisionWindowReader(),
		ConflictFields:    conflictFields,
		KeepSavedReceipts: NewConflictIdempotencyPort(pool),
		Collaboration:     publications,
	}
}

func NewPartyMutationContribution(
	pool dbport.DB,
	conflictTokens conflicttokens.ConflictTokenCodec,
	appender *revisions.Appender,
	conflictFields conflicttokens.FieldResolver,
	projectionRows partyprojection.Rows,
	publications collaboration.RecordChangedAppender,
) (*parties.MutationFacade, error) {
	facade, err := parties.NewMutationContribution(
		pool,
		conflictTokens,
		newPartyMutationDependencies(pool, appender, conflictFields, projectionRows, publications),
	)
	if err != nil {
		return nil, fmt.Errorf("compose Parties mutation contribution: %w", err)
	}
	return facade, nil
}
