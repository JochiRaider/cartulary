package parties

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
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
	if !admission.admitted {
		return MutationResult{}, errNotAdmitted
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
	mechanics := conflicttokens.Command{
		ActorUserID: command.ActorUserID,
		RecordID:    admission.claims.RecordID,
		Claims: conflicttokens.ConflictTokenClaims{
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
	result, err := conflicttokens.KeepSaved(ctx, f.pool, f.keepSavedReceipts, mechanics, f.loadConflictTarget)
	if errors.Is(err, conflicttokens.ErrClientTxnConflict) {
		return MutationResult{}, ErrClientTxnConflict
	}
	if err != nil {
		return MutationResult{}, fmt.Errorf("keep saved party value: %w", err)
	}
	row, ok := result.Payload["row"].(map[string]any)
	if !ok {
		return MutationResult{}, fmt.Errorf("parties: keep-saved result has no row")
	}
	rowVersion, parseErr := rowVersionFromGenericRow(row)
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
		Row:              row,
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
	command conflicttokens.Command,
) (conflicttokens.Target, error) {
	// Records classifies the target under FOR UPDATE (REQ-01-705: missing,
	// then deleted); type, incident lifecycle and version follow in order.
	meta, err := f.recordStore.ClassifyTargetTx(ctx, tx, command.RecordID, records.TargetLockUpdate)
	if err != nil {
		return conflicttokens.Target{}, fmt.Errorf("classify party conflict target: %w", err)
	}
	if meta.RecordType != RecordType {
		return conflicttokens.Target{}, ErrPartyNotFound
	}
	field, ok := viewschema.LookupField(command.Claims.ViewSchemaID, command.Claims.FieldKey)
	if !ok || !field.Writable {
		return conflicttokens.Target{}, ErrPartyNotFound
	}
	if err := f.incidentAccess.RequireOpenTx(ctx, tx, meta.IncidentID); err != nil {
		return conflicttokens.Target{}, fmt.Errorf("admit party conflict incident: %w", err)
	}
	row, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
	if err != nil {
		return conflicttokens.Target{}, fmt.Errorf("load party conflict row: %w", err)
	}
	return conflicttokens.Target{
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

// checkConflictClasses requires the Party view schema to give each registry
// field the registry's conflict class. A same-field conflict takes its class
// from the registry, so the view schema that resolves it must agree.
func checkConflictClasses(viewClass func(fieldKey string) (string, bool)) error {
	for _, field := range policy.Fields() {
		class, ok := viewClass(field.FieldKey)
		if field.ConflictClass == "" || !ok || class != field.ConflictClass {
			return fmt.Errorf("field %s has registry conflict class %q and view schema class %q", field.FieldKey, field.ConflictClass, class)
		}
	}
	return nil
}

// viewConflictClass is the conflict class the Party view schema gives a field.
func viewConflictClass(fieldKey string) (string, bool) {
	field, ok := viewschema.LookupField(ViewSchemaID, fieldKey)
	return field.ConflictResolutionClass, ok
}
