package workbookassembly

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type NoteAssociationProjectionRows interface {
	LoadRowTx(context.Context, pgx.Tx, string, uuid.UUID) (map[string]any, error)
	RefreshRowsTx(context.Context, pgx.Tx, string, []uuid.UUID) error
}

// RecordSummaryLabels is the projections-owned REQ-01-333a label reader.
type RecordSummaryLabels interface {
	RecordSummaryLabelsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]string, error)
}

type noteAssociationRows struct {
	projections NoteAssociationProjectionRows
	labels      RecordSummaryLabels
}

func (a noteAssociationRows) LoadEvidenceTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (map[string]any, error) {
	return a.projections.LoadRowTx(ctx, tx, "cartulary.view.evidence.v1", id)
}
func (a noteAssociationRows) RefreshEvidenceTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	return a.projections.RefreshRowsTx(ctx, tx, "cartulary.view.evidence.v1", []uuid.UUID{id})
}

// LabelTx serves the REQ-01-675 safe display label, which is the REQ-01-333a
// linked record summary. Counterparts are live and in the Note's incident.
func (a noteAssociationRows) LabelTx(ctx context.Context, tx pgx.Tx, record recordenvelope.Envelope) (string, error) {
	labels, err := a.labels.RecordSummaryLabelsTx(ctx, tx, record.IncidentID, []uuid.UUID{record.RecordID})
	if err != nil {
		return "", err
	}
	label, ok := labels[record.RecordID]
	if !ok {
		return "", fmt.Errorf("note association counterpart %s has no summary label", record.RecordID)
	}
	return label, nil
}

type noteAssociationProvider struct{ owner *artifacts.NoteAssociations }

func NewNoteAssociationProvider(pool dbport.DB, mutations *artifacts.MutationFacade, rows NoteAssociationProjectionRows, labels RecordSummaryLabels) (workbook.NoteAssociationProvider, error) {
	if isNilDependency(pool) || isNilDependency(rows) || isNilDependency(labels) {
		return nil, errors.New("note association projection dependencies are required")
	}
	linkStore, err := links.NewStore(hostidentity.NewSourceFacts())
	if err != nil {
		return nil, err
	}
	owner, err := artifacts.NewNoteAssociations(mutations, admission.NewChecker(pool), linkStore, noteAssociationRows{projections: rows, labels: labels})
	if err != nil {
		return nil, err
	}
	return &noteAssociationProvider{owner: owner}, nil
}

func (p *noteAssociationProvider) List(ctx context.Context, q workbook.NoteAssociationQuery) (workbook.NoteAssociationPage, *workbook.MutationFailure, error) {
	kind, valid := artifacts.ParseNoteAssociationKind(q.Kind)
	if !valid {
		// The Workbook decoder admits only the three public kind tokens
		// (REQ-01-675), so another kind here is an invariant break.
		return workbook.NoteAssociationPage{}, nil, fmt.Errorf("note association list admitted unknown kind %q", q.Kind)
	}
	result, err := p.owner.List(ctx, artifacts.NoteAssociationRead{ActorUserID: q.ActorID, IncidentID: q.Target.IncidentID, NoteID: q.Target.RecordID, Kind: kind, Limit: q.Limit, BeforeTime: q.BeforeTime, BeforeID: q.BeforeID})
	if failure, safe := noteAssociationReadFailure(err); safe {
		return workbook.NoteAssociationPage{}, failure, nil
	}
	if err != nil {
		return workbook.NoteAssociationPage{}, nil, err
	}
	items := make([]workbook.NoteAssociationItem, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, workbook.NoteAssociationItem{ItemRef: item.ItemRef, CounterpartID: item.CounterpartID, ViewSchemaID: item.ViewSchemaID, DisplayLabel: item.DisplayLabel, Direction: item.Direction})
	}
	return workbook.NoteAssociationPage{NoteID: result.NoteID, RowVersion: result.RowVersion, Items: items, HasMore: result.HasMore, LastTime: result.LastTime, LastID: result.LastID}, nil, nil
}

func (p *noteAssociationProvider) Apply(ctx context.Context, c workbook.NoteAssociationCommand, members map[string]json.RawMessage) (workbook.MutationOutcome, error) {
	request, err := artifacts.AdmitNoteAssociations(members)
	if err != nil {
		return workbook.RejectedMutation(artifactAdmissionFailure(err)), nil
	}
	result, applyErr := p.owner.Apply(ctx, artifacts.NoteAssociationCommand{ActorUserID: c.Actor.ID, IncidentID: c.Target.IncidentID, NoteID: c.Target.RecordID, Admission: request, RequestID: c.RequestID, Now: c.Now})
	if failure, safe := noteAssociationFailure(applyErr, request.ClientTxnID()); safe {
		return workbook.RejectedMutation(failure), nil
	}
	if applyErr != nil {
		return workbook.MutationOutcome{}, applyErr
	}
	return workbook.SuccessfulRowMutation(artifactMutationResult(result)), nil
}

// noteAssociationReadFailure classifies a Note association read. Any incident
// member may read (REQ-01-675), so the only typed outcome is the Note's
// not-found: a caller who lost visibility, or a Note that is missing, deleted
// or of another type. Every other failure, including an insufficient role or a
// kind or limit the Workbook decoder already admitted, is internal_error
// (REQ-01-706).
func noteAssociationReadFailure(err error) (*workbook.MutationFailure, bool) {
	if admission.IsDenied(err, admission.DenialNotVisible) ||
		errors.Is(err, pgx.ErrNoRows) ||
		errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
		return workbook.TargetNotFoundFailure(), true
	}
	return nil, false
}

func noteAssociationFailure(err error, txn string) (*workbook.MutationFailure, bool) {
	if admission.IsDenied(err, admission.DenialInsufficientRole) {
		return workbook.AuthorizationDeniedFailure(), true
	}
	if admission.IsDenied(err, admission.DenialNotVisible) {
		return workbook.TargetNotFoundFailure(), true
	}
	return artifactMutationFailure(err, txn)
}
