package workbookassembly

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

// ceilingTimelineOwner answers every batch as Revisions refuses a commit
// above the Core 02 REQ-02-277 ceiling, wrapped as the store wraps it.
type ceilingTimelineOwner struct{ TimelineOperations }

var errCeilingCommit = fmt.Errorf("commit timeline batch mutation transaction: %w", revisions.ErrReversibleChangeSetLimitExceeded)

func (ceilingTimelineOwner) ApplyClipboardPaste(context.Context, timeline.ClipboardPasteCommand) (timeline.BatchMutationResult, error) {
	return timeline.BatchMutationResult{}, errCeilingCommit
}

func (ceilingTimelineOwner) ApplyClearCells(context.Context, timeline.ClearCellsCommand) (timeline.BatchMutationResult, error) {
	return timeline.BatchMutationResult{}, errCeilingCommit
}

func (ceilingTimelineOwner) ApplyFillDown(context.Context, timeline.FillDownCommand) (timeline.BatchMutationResult, error) {
	return timeline.BatchMutationResult{}, errCeilingCommit
}

func (ceilingTimelineOwner) ApplyMultiRowTagAssignment(context.Context, timeline.MultiRowTagAssignmentCommand) (timeline.BatchMutationResult, error) {
	return timeline.BatchMutationResult{}, errCeilingCommit
}

// TestBatchesRefuseTheChangeSetCeiling_Unit: Timeline bulk mutation and
// clipboard paste, and Host and Identity clipboard paste, turn the Revisions
// ceiling refusal into the Workbook change-set limit failure, while the
// single-record classifier leaves it an internal error, as REQ-02-277
// requires of every other producer. No admitted Host or Identity paste
// reaches the ceiling (500 rows, one record mutation and at most one alias
// each), so this mapping is the only place its refusal can be shown.
func TestBatchesRefuseTheChangeSetCeiling_Unit(t *testing.T) {
	owner := ceilingTimelineOwner{}
	view := timeline.TimelineViewSchemaID
	record := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	requireLimit := func(t *testing.T, outcome workbook.MutationOutcome, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("execute = %v", err)
		}
		failure, rejected := outcome.Failure()
		if !rejected || failure.Kind() != workbook.MutationFailureChangeSetLimit {
			t.Fatalf("outcome = %#v", outcome)
		}
	}

	paste, err := newTimelineClipboardProvider(owner)
	if err != nil {
		t.Fatal(err)
	}
	pasteOperation, failure, err := paste.DecodeClipboard(testMembers(fmt.Sprintf(`{"view_schema_id":%q,"client_txn_id":"txn-ceiling-paste","clipboard_text":"Ceiling","format":"tsv","start_field_key":"timeline.activity_synopsis_text","columns":["timeline.activity_synopsis_text"],"targets":[{"kind":"record","record_id":%q,"base_row_version":1}]}`, view, record)))
	if err != nil || failure != nil {
		t.Fatalf("decode paste = %#v, %v", failure, err)
	}
	outcome, err := pasteOperation.Execute(t.Context(), workbook.ClipboardCommand{ViewSchemaID: view})
	requireLimit(t, outcome, err)

	bulk, err := newTimelineBulkProvider(owner)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`"kind":"clear_cells_v1","field_keys":["timeline.activity_synopsis_text"]`,
		`"kind":"fill_down_v1","field_key":"timeline.activity_synopsis_text","value":"Ceiling"`,
		`"kind":"multi_row_tag_assignment_v1","tag_name":"Ceiling"`,
	} {
		operation, failure, err := bulk.DecodeBulk(testMembers(fmt.Sprintf(`{"view_schema_id":%q,"client_txn_id":"txn-ceiling-bulk",%s,"targets":[{"record_id":%q,"base_row_version":1}]}`, view, body, record)))
		if err != nil || failure != nil {
			t.Fatalf("decode bulk %s = %#v, %v", body, failure, err)
		}
		outcome, err := operation.Execute(t.Context(), workbook.BulkCommand{ViewSchemaID: view})
		requireLimit(t, outcome, err)
	}

	refusePaste := func(context.Context, authn.UserRecord, uuid.UUID, hostidentity.ClipboardPasteRequest, string, time.Time) (hostidentity.ClipboardPasteResult, error) {
		return hostidentity.ClipboardPasteResult{}, fmt.Errorf("commit entity clipboard paste transaction: %w", revisions.ErrReversibleChangeSetLimitExceeded)
	}
	for _, entity := range []struct {
		surface     hostidentity.Surface
		view, field string
	}{
		{hostidentity.HostSurface(), entitycontract.HostsViewSchemaID, "host.aliases"},
		{hostidentity.IdentitySurface(), entitycontract.IdentitiesViewSchemaID, "identity.aliases"},
	} {
		paste, err := newEntityClipboardProvider(entity.surface, refusePaste)
		if err != nil {
			t.Fatal(err)
		}
		operation, failure, err := paste.DecodeClipboard(testMembers(fmt.Sprintf(`{"view_schema_id":%q,"client_txn_id":"txn-ceiling-entity","clipboard_text":"ceiling-alias","format":"tsv","start_field_key":%q,"columns":[%q],"targets":[{"kind":"create"}]}`, entity.view, entity.field, entity.field)))
		if err != nil || failure != nil {
			t.Fatalf("decode %s paste = %#v, %v", entity.view, failure, err)
		}
		outcome, err := operation.Execute(t.Context(), workbook.ClipboardCommand{ViewSchemaID: entity.view})
		requireLimit(t, outcome, err)
	}

	if failure, safe := timelineActionFailure(errCeilingCommit, "txn-ceiling-patch", "changes"); safe {
		t.Fatalf("a single-record write classified the ceiling as %#v", failure)
	}
}
