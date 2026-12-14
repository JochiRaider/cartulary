package revisionassembly

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

type commandAuthorizerAdapter struct {
	access *admission.Checker
}

func (adapter commandAuthorizerAdapter) AuthorizeCommandTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	actor revisions.ActorID,
	kind revisions.CommandKind,
) error {
	roles := admission.RolesReviewerAdmin
	if kind == revisions.CommandSoftDelete {
		roles = admission.RolesEditorReviewerAdmin
	}
	_, err := adapter.access.CheckTx(ctx, tx, incidentID, actor.UUID(), admission.Requirement{
		AllowedRoles: roles,
		Lifecycle:    admission.LifecycleOpen,
	})
	switch {
	case admission.IsDenied(err, admission.DenialIncidentClosed):
		return revisions.ErrCommandIncidentClosed
	case admission.IsDenied(err, admission.DenialNotVisible):
		return revisions.ErrCommandTargetNotFound
	case admission.IsDenied(err, admission.DenialInsufficientRole):
		return revisions.ErrCommandRoleDenied
	default:
		return err
	}
}

type commandIdempotencyAdapter struct {
	store *authn.Store
}

func (adapter commandIdempotencyAdapter) Get(ctx context.Context, key revisions.IdempotencyKey) (revisions.IdempotencyRecord, error) {
	record, err := adapter.store.GetRouteIdempotency(ctx, authn.RouteIdempotencyKey{
		RouteKey:    key.RouteKey,
		ActorUserID: key.ActorID.UUID(),
		ScopeKey:    key.ScopeKey,
		ClientTxnID: key.ClientTxnID,
	})
	if errors.Is(err, authn.ErrNotFound) {
		return revisions.IdempotencyRecord{}, revisions.ErrIdempotencyNotFound
	}
	if err != nil {
		return revisions.IdempotencyRecord{}, err
	}
	return revisions.IdempotencyRecord{RequestHash: record.RequestHash, ResponseJSON: record.ResponseJSON}, nil
}

func (adapter commandIdempotencyAdapter) PutSuccessTx(
	ctx context.Context,
	tx pgx.Tx,
	key revisions.IdempotencyKey,
	requestHash []byte,
	responseJSON []byte,
) error {
	err := authn.InsertRouteIdempotency(ctx, tx, authn.RouteIdempotencyKey{
		RouteKey:    key.RouteKey,
		ActorUserID: key.ActorID.UUID(),
		ScopeKey:    key.ScopeKey,
		ClientTxnID: key.ClientTxnID,
	}, nil, requestHash, http.StatusOK, responseJSON)
	if authn.IsUniqueViolation(err) {
		return revisions.ErrClientTxnConflict
	}
	return err
}

type recordEnvelopeAdapter struct {
	store *records.Store
}

func (adapter recordEnvelopeAdapter) VisitIncidentRecordIDsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, visit func(uuid.UUID) error) error {
	if adapter.store == nil {
		return pgx.ErrNoRows
	}
	return adapter.store.VisitIncidentRecordIDsTx(ctx, tx, incidentID, visit)
}

func (adapter recordEnvelopeAdapter) RecordTypesTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	recordIDs []uuid.UUID,
) (map[uuid.UUID]string, error) {
	if adapter.store == nil {
		return nil, pgx.ErrNoRows
	}
	envelopes, err := adapter.store.LoadEnvelopesTx(ctx, tx, recordIDs, false)
	if err != nil {
		return nil, err
	}
	types := make(map[uuid.UUID]string, len(envelopes))
	for recordID, envelope := range envelopes {
		if envelope.IncidentID == incidentID {
			types[recordID] = envelope.RecordType
		}
	}
	return types, nil
}

func (adapter recordEnvelopeAdapter) LoadEnvelope(ctx context.Context, recordID uuid.UUID) (revisions.RecordEnvelope, error) {
	envelope, err := adapter.store.LoadEnvelope(ctx, recordID)
	return adaptRecordEnvelope(envelope, err)
}

func (adapter recordEnvelopeAdapter) LoadEnvelopeTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, lock bool) (revisions.RecordEnvelope, error) {
	envelope, err := adapter.store.LoadEnvelopeTx(ctx, tx, recordID, lock)
	return adaptRecordEnvelope(envelope, err)
}

func (adapter recordEnvelopeAdapter) LoadEnvelopesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID, lock bool) (map[uuid.UUID]revisions.RecordEnvelope, error) {
	envelopes, err := adapter.store.LoadEnvelopesTx(ctx, tx, recordIDs, lock)
	if err != nil {
		return nil, adaptRecordEnvelopeError(err)
	}
	result := make(map[uuid.UUID]revisions.RecordEnvelope, len(envelopes))
	for recordID, envelope := range envelopes {
		if result[recordID], err = adaptRecordEnvelope(envelope, nil); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (adapter recordEnvelopeAdapter) AdvanceVersionsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID, actorID uuid.UUID, now time.Time) (map[uuid.UUID]int64, error) {
	versions, err := adapter.store.AdvanceVersionsTx(ctx, tx, recordIDs, actorID, now)
	return versions, adaptRecordEnvelopeError(err)
}

func (adapter recordEnvelopeAdapter) SetDeleteStateTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, actorID uuid.UUID, now time.Time, deleting bool) (int64, error) {
	value, err := adapter.store.SetDeleteStateTx(ctx, tx, recordID, actorID, now, deleting)
	return value, adaptRecordEnvelopeError(err)
}

func (adapter recordEnvelopeAdapter) LockDestructiveRecordsNowaitTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	err := records.LockDestructiveOperationRecordsNowaitTx(ctx, tx, recordIDs)
	var locked *records.DestructiveOperationRecordLockedError
	if errors.As(err, &locked) {
		return &revisions.EnvelopeLockError{RecordID: locked.RecordID}
	}
	return adaptRecordEnvelopeError(err)
}

func adaptRecordEnvelope(envelope recordenvelope.Envelope, err error) (revisions.RecordEnvelope, error) {
	if err != nil {
		return revisions.RecordEnvelope{}, adaptRecordEnvelopeError(err)
	}
	return revisions.RecordEnvelope{
		RecordID:        envelope.RecordID,
		IncidentID:      envelope.IncidentID,
		RecordType:      envelope.RecordType,
		RowVersion:      envelope.RowVersion,
		CreatedByUserID: envelope.CreatedByUserID,
		CreatedAt:       envelope.CreatedAt,
		UpdatedByUserID: envelope.UpdatedByUserID,
		UpdatedAt:       envelope.UpdatedAt,
		DeletedAt:       envelope.DeletedAt,
		DeletedByUserID: envelope.DeletedByUserID,
	}, nil
}

func adaptRecordEnvelopeError(err error) error {
	if errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
		return revisions.ErrEnvelopeNotFound
	}
	return err
}
