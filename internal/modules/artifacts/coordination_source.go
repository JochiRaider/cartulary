package artifacts

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/contractartifacts"
	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

const coordinationSourceInput = contractartifacts.CoordinationSourceInputKey

// isCoordinationView reports whether a view is a target of the generated
// Core 01 REQ-01-674 matrix, and so admits the create-only source input.
func isCoordinationView(view string) bool {
	return slices.ContainsFunc(contractartifacts.CoordinationSources, func(source contractartifacts.CoordinationSource) bool {
		return slices.Contains(source.TargetViewSchemaIDs, view)
	})
}

// coordinationSourceAdmits reports whether the matrix admits a source record
// of this type and artifact subtype for the target view.
func coordinationSourceAdmits(recordType, artifactType, targetView string) bool {
	return slices.ContainsFunc(contractartifacts.CoordinationSources, func(source contractartifacts.CoordinationSource) bool {
		return source.RecordType == recordType && source.ArtifactType == artifactType &&
			slices.Contains(source.TargetViewSchemaIDs, targetView)
	})
}

// coordinationSourceHasSubtype reports whether the matrix identifies sources
// of this record type by artifact subtype.
func coordinationSourceHasSubtype(recordType string) bool {
	return slices.ContainsFunc(contractartifacts.CoordinationSources, func(source contractartifacts.CoordinationSource) bool {
		return source.RecordType == recordType && source.ArtifactType != ""
	})
}

// Source context is an association, never a semantic target field. The incident
// comes exclusively from the authorized route; source lookup cannot retarget it.
func (f *MutationFacade) validateCoordinationSourceTx(ctx context.Context, tx pgx.Tx, incidentID, sourceID uuid.UUID, targetView string) error {
	invalid := func() error {
		return &ValidationError{Field: coordinationSourceInput, ReasonCode: mutationreason.InvalidValue}
	}
	envelope, err := f.recordEnvelopes.LoadEnvelopeTx(ctx, tx, sourceID, true)
	if errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
		return invalid()
	}
	if err != nil {
		return err
	}
	if envelope.IncidentID != incidentID || envelope.DeletedAt != nil || !isCoordinationView(targetView) {
		return invalid()
	}
	// Core 02 REQ-02-273: a merged Host or Identity fails as a soft-deleted
	// source does.
	merged, err := f.linkStore.IsMergedEndpointTx(ctx, tx, incidentID, sourceID)
	if err != nil {
		return err
	}
	if merged {
		return invalid()
	}
	var subtype string
	if coordinationSourceHasSubtype(envelope.RecordType) {
		if err := tx.QueryRow(ctx, `SELECT artifact_type FROM artifacts WHERE record_id=$1 AND incident_id=$2`, sourceID, incidentID).Scan(&subtype); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return invalid()
			}
			return err
		}
	}
	if !coordinationSourceAdmits(envelope.RecordType, subtype, targetView) {
		return invalid()
	}
	return nil
}
