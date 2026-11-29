package timeline_test

import (
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/projectionassembly"
	"github.com/JochiRaider/cartulary/internal/app/timelineassembly"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

func newTestTimelineBundle(
	t testing.TB,
	pool dbport.DB,
	conflictTokens conflicttokens.ConflictTokenCodec,
) *timelineassembly.Bundle {
	t.Helper()
	bundle, _ := newTestTimelineComposition(t, pool, conflictTokens)
	return bundle
}

func newTestTimelineComposition(
	t testing.TB,
	pool dbport.DB,
	conflictTokens conflicttokens.ConflictTokenCodec,
) (*timelineassembly.Bundle, *projectionassembly.Runtime) {
	t.Helper()
	revisionComposition := revisionsupport.MustComposition(t)
	projections := mustBuildProjectionRuntime(t, pool)
	evidenceOwner := workbooksupport.NewEvidenceSourceRuntimeForTimeline(
		pool,
		conflictTokens,
		revisionComposition.Runtime.Appender(),
		revisionComposition.RecordChanges,
		projections,
	)
	bundle, err := timelineassembly.NewBundle(timelineassembly.Dependencies{
		Postgres:            pool,
		ConflictTokens:      conflictTokens,
		ConflictFields:      revisionComposition.Runtime.ConflictFieldResolver(),
		Revisions:           revisionComposition.Runtime.Appender(),
		Collaboration:       revisionComposition.RecordChanges,
		EvidenceAttachments: evidenceOwner.TimelineAttachmentContribution(),
		TimelineProjection:  projections.TimelinePorts().Writer,
		EntityProjection:    projections.EntityMutationRows(),
		AssessmentRows:      projections.AssessmentPorts().Rows,
	})
	if err != nil {
		t.Fatalf("compose Timeline test bundle: %v", err)
	}
	return bundle, projections
}

func mustBuildProjectionRuntime(t testing.TB, pool dbport.DB) *projectionassembly.Runtime {
	t.Helper()
	runtime, err := projectionassembly.Build(pool)
	if err != nil {
		t.Fatalf("compose projection runtime: %v", err)
	}
	return runtime
}
