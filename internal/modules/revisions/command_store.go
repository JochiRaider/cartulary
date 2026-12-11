package revisions

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

type commandStore struct {
	transactions           TransactionRunner
	appender               *Appender
	envelopes              RecordEnvelopePort
	authorization          CommandAuthorizer
	idempotency            IdempotencyPort
	projectionDependencies []ProjectionDependencyReader
	projections            ProjectionRefresher
	liveRecords            LiveRecordReader
	conflictFields         conflicts.FieldResolver
	deleteRestoreSources   *DeleteRestoreSourceCatalog
	targetSemantics        *TargetSemanticsCatalog
	recordPublications     RecordPublicationPort
	importedAttributions   ImportedAttributionResolver
}

type ImportedAttributionResolver interface {
	ResolveImportedSourceActorsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, sourceTable string, sourceColumn string, sourceRowIDs []string) (map[string]string, error)
	// A nil map identifies native history. Imported history resolves every requested actor.
	ResolveImportedHistoryActorsTx(ctx context.Context, tx pgx.Tx, incidentID, changeSetID uuid.UUID, sourceActorIDs []string) (map[string]string, error)
}

// conflictFieldSet resolves the field descriptors of a record view, which
// decide the writable fields that a destructive write records as conflict facts.
func (s *commandStore) conflictFieldSet(viewSchemaID string) (conflicts.FieldDescriptorSet, error) {
	fields, err := s.conflictFields.ResolveViewSchema(viewSchemaID)
	if err != nil {
		return conflicts.FieldDescriptorSet{}, fmt.Errorf("resolve conflict fields of %s: %w", viewSchemaID, err)
	}
	return fields, nil
}
