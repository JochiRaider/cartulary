package parties

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/records"
	conflictresolution "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// ConflictCommand is one admitted Workbook conflict resolution.
type ConflictCommand struct {
	ActorUserID uuid.UUID
	Admission   ConflictResolveAdmission
	RequestID   string
	Now         time.Time
}

// ResolveConflict resolves a same-field conflict. keep_saved keeps the saved
// value through Revisions and reports MutationKeptSaved, or MutationReplayed
// for a repeated request. use_unsaved and merged_value run as a Patch at the
// claimed row version. For keep_saved, claims that do not name a writable
// Party field return ErrPartyNotFound; for the other kinds,
// AdmitConflictResolveJSON already rejected a field key outside the Party
// registry with an AdmissionError.
func (f *MutationFacade) ResolveConflict(
	ctx context.Context,
	command ConflictCommand,
) (MutationResult, error) {
	admission := command.Admission
	if admission.claims.RecordID == uuid.Nil || admission.claims.ViewSchemaID != ViewSchemaID ||
		admission.claims.FieldKey == "" || admission.claims.CurrentRowVersion < 1 {
		return MutationResult{}, &ValidationError{Field: "conflict_token", ReasonCode: "invalid_value"}
	}
	if admission.resolutionKind != "keep_saved" {
		return f.Patch(ctx, PatchCommand{
			ActorUserID: command.ActorUserID,
			RecordID:    admission.claims.RecordID,
			Admission:   *admission.patch,
			RequestID:   command.RequestID,
			Now:         command.Now,
		})
	}
	mechanics := conflictresolution.Command{
		ActorUserID: command.ActorUserID,
		RecordID:    admission.claims.RecordID,
		Claims: conflictresolution.ConflictTokenClaims{
			RouteKey:          workbookConflictResolveOperation,
			RecordID:          admission.claims.RecordID.String(),
			ViewSchemaID:      admission.claims.ViewSchemaID,
			FieldKey:          admission.claims.FieldKey,
			CurrentRowVersion: admission.claims.CurrentRowVersion,
		},
		ClientTxnID: admission.clientTxnID,
		RequestHash: append([]byte(nil), admission.requestHash[:]...),
		RequestID:   command.RequestID,
		RouteKey:    workbookConflictResolveOperation,
	}
	result, err := f.keepSaved.KeepSaved(
		ctx,
		f.pool,
		mechanics,
		f.loadConflictTarget,
	)
	if err != nil {
		return MutationResult{}, err
	}
	rowVersion, parseErr := rowVersionFromGenericRow(result.Row)
	if parseErr != nil {
		return MutationResult{}, fmt.Errorf("parties: keep-saved result: %w", parseErr)
	}
	if result.RowVersion != 0 && result.RowVersion != rowVersion {
		return MutationResult{}, fmt.Errorf("parties: keep-saved result row version mismatch")
	}
	incidentID := result.IncidentID
	if incidentID == uuid.Nil {
		incidentID, err = f.replayIncident(ctx, result.RecordID)
		if err != nil {
			return MutationResult{}, err
		}
	}
	return MutationResult{
		Outcome:          conflictMutationOutcome(result.Replayed),
		Row:              result.Row,
		IncidentID:       incidentID,
		RecordID:         result.RecordID,
		ChangeSetID:      nil,
		RowVersion:       rowVersion,
		ChangedFieldKeys: []string{},
	}, nil
}

func (f *MutationFacade) loadConflictTarget(
	ctx context.Context,
	tx pgx.Tx,
	command conflictresolution.Command,
) (conflictresolution.Target, error) {
	// Records classifies the target under FOR UPDATE (REQ-01-705: missing,
	// then deleted); type, incident lifecycle and version follow in order.
	meta, err := f.recordStore.ClassifyTargetTx(ctx, tx, command.RecordID, records.TargetLockUpdate)
	if err != nil {
		return conflictresolution.Target{}, err
	}
	if meta.RecordType != "party" || command.Claims.ViewSchemaID != ViewSchemaID {
		return conflictresolution.Target{}, ErrPartyNotFound
	}
	field, ok := viewschema.LookupField(command.Claims.ViewSchemaID, command.Claims.FieldKey)
	if !ok || !field.Writable {
		return conflictresolution.Target{}, ErrPartyNotFound
	}
	if err := f.incidentAccess.RequireOpenTx(ctx, tx, meta.IncidentID); err != nil {
		return conflictresolution.Target{}, err
	}
	row, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
	if err != nil {
		return conflictresolution.Target{}, err
	}
	return conflictresolution.Target{
		IncidentID: meta.IncidentID,
		RecordID:   command.RecordID,
		RowVersion: meta.RowVersion,
		Row:        row,
	}, nil
}

func conflictMutationOutcome(replayed bool) MutationOutcome {
	if replayed {
		return MutationReplayed
	}
	return MutationKeptSaved
}
