package incidentbundles

// Import application: the final transaction writes what preparation staged.

import (
	"context"
	"errors"
	"maps"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/importfinalizerport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

func (i importer) applyPreparedImportTx(ctx context.Context, tx pgx.Tx, prepared *preparedImport, params importParams) (uuid.UUID, error) {
	revisionSequenceOriginalNext, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(ctx, tx)
	if err != nil {
		return uuid.UUID{}, revisionsSequenceError(err)
	}
	incidentID := prepared.IncidentID
	// The in-transaction uniqueness authority: it runs under the incident
	// serialization lock, before any port applies. It belongs in Write because
	// the coordinator passes a Write error through to the job unchanged, while
	// it replaces the same error from Validate with an extension validation
	// failure.
	exists, err := incidentExists(ctx, tx, incidentID)
	if err != nil {
		return uuid.UUID{}, err
	}
	if exists {
		return uuid.UUID{}, &verificationError{ReasonCode: "duplicate_incident_id"}
	}
	importContext := prepared.importContext
	importContext.RewrittenObjectBlobs = prepared.rewrittenMembers
	// NewModule admitted a catalog that begins with the incident family.
	if err := prepared.sourcePreparations[0].port.ApplyImportTx(
		ctx, tx, prepared.sourcePreparations[0].prepared, importContext,
	); err != nil {
		return uuid.UUID{}, verificationErrorFromDeclaredPort(prepared.sourcePreparations[0].port, err)
	}
	if err := i.importActors(ctx, tx, prepared.importContext.Actors, incidentID); err != nil {
		return uuid.UUID{}, verificationErrorFromPort(err)
	}
	if err := i.referencePacks.ApplyImportTx(ctx, tx, prepared.referencePacks); err != nil {
		return uuid.Nil, referenceImportError(err)
	}
	if err := prepared.artifacts.ApplyTx(ctx, tx); err != nil {
		return uuid.Nil, verificationErrorFromPort(err)
	}
	for _, source := range prepared.sourcePreparations[1:] {
		if err := source.port.ApplyImportTx(ctx, tx, source.prepared, importContext); err != nil {
			return uuid.UUID{}, verificationErrorFromDeclaredPort(source.port, err)
		}
	}
	for _, source := range prepared.sourcePreparations {
		if err := source.port.ValidateImportTx(ctx, tx, source.prepared, importContext); err != nil {
			return uuid.UUID{}, verificationErrorFromDeclaredPort(source.port, err)
		}
	}
	if err := revisions.FinishIncidentBundleImportedRevisionSequenceTx(
		ctx,
		tx,
		revisionSequenceOriginalNext,
	); err != nil {
		return uuid.UUID{}, revisionsSequenceError(err)
	}
	// Step 9 flushes the attribution every port staged while preparing, after
	// every ValidateImportTx (Core 01 REQ-01-641), and checks the counts.
	attributions := transactionAttributions{tx: tx, incidentID: incidentID, localUserID: params.ActorUserID}
	if err := flushStagedAttributions(ctx, &attributions, prepared, importContext); err != nil {
		return uuid.UUID{}, err
	}
	if err := i.projectionRebuild.RebuildImportedIncidentTx(ctx, tx, incidentID); err != nil {
		return uuid.UUID{}, err
	}
	if err := i.finalizer.FinalizeIncidentBundleImportTx(ctx, tx, importfinalizerport.Params{
		IncidentID:        incidentID,
		SubmittedByUserID: params.ActorUserID,
		PublishedAt:       params.PublishedAt,
		RequestID:         params.RequestID,
		ClientTxnID:       params.ClientTxnID,
	}); err != nil {
		if errors.Is(err, importfinalizerport.ErrInitialAdminUnavailable) {
			return uuid.UUID{}, &verificationError{ReasonCode: "initial_admin_unavailable"}
		}
		return uuid.UUID{}, err
	}
	return incidentID, nil
}

// flushStagedAttributions writes every port's staged attribution with one COPY
// and requires the database aggregates to equal the staged expectations. The
// rows were admitted while preparing, so a difference is an internal failure.
func flushStagedAttributions(ctx context.Context, sink *transactionAttributions, prepared *preparedImport, importContext sourceport.ImportContext) error {
	var streams []incidentportability.AttributionStream
	for _, source := range prepared.sourcePreparations {
		portStreams, err := source.port.PreparedAttributions(source.prepared, importContext)
		if err != nil {
			return err
		}
		streams = append(streams, portStreams...)
	}
	if len(streams) == 0 {
		return nil
	}
	if err := sink.FlushImportedAttributions(ctx, importContext.Preparation, streams...); err != nil {
		return err
	}
	expected := map[string]int64{}
	for _, stream := range streams {
		for table, count := range stream.Tables {
			expected[table] += count
		}
	}
	actual, err := sink.CountImportedAttributions(ctx, incidentportability.AttributionTables(streams...))
	if err != nil {
		return err
	}
	if !maps.Equal(actual, expected) {
		return errors.New("incident bundle attribution counts differ from preparation")
	}
	return nil
}
