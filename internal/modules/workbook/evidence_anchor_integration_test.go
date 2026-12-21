package workbook_test

// Anchored Evidence create (Core 01 REQ-01-713): one write creates the
// Evidence and its single attached_evidence relationship to the anchor.
import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookroutetest"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

const (
	anchorHostsViewSchemaID      = "cartulary.view.hosts.v1"
	anchorIdentitiesViewSchemaID = "cartulary.view.identities.v1"
	anchorNotesViewSchemaID      = "cartulary.view.notes.v1"
)

// TestEvidenceAnchoredCreateAttachesAnchor proves AC-633: a Timeline anchor
// joins timeline.attached_evidence_ids as Timeline's own collection addition
// in the create's one change set, every other anchor gets a relationship
// without a field and keeps its row version, and replay returns the
// original anchor members.
func TestEvidenceAnchoredCreateAttachesAnchor(t *testing.T) {
	f := newEvidenceAnchorFixture(t, "workbook-evidence-anchor-attach")
	timelineID := f.create(t, timeline.TimelineViewSchemaID, "anchor-timeline", map[string]any{"timeline.activity_synopsis_text": "Anchor row"})
	hostID := f.create(t, anchorHostsViewSchemaID, "anchor-host", map[string]any{"host.display_name": "Anchor host", "host.hostname": "anchor-host"})
	identityID := f.create(t, anchorIdentitiesViewSchemaID, "anchor-identity", map[string]any{"identity.display_name": "Anchor identity", "identity.upn": "anchor@example.test"})
	taskID := f.create(t, tasksdecisions.TaskRequestsViewSchemaID, "anchor-task", map[string]any{"task.title": "Anchor task", "task.task_kind": "request"})

	t.Run("timeline anchor joins attached evidence", func(t *testing.T) {
		before := f.durable(t)
		version := f.rowVersion(t, timelineID)
		result := f.requireCreated(t, "anchored-timeline", map[string]any{evidence.AnchorInputKey: timelineID.String()})
		requireEvidenceAnchorReceipt(t, result, timelineID, timeline.AttachedEvidenceFieldKey)
		after := f.durable(t)
		if after.ChangeSets != before.ChangeSets+1 || after.Evidence != before.Evidence+1 || after.Links != before.Links+1 {
			t.Fatalf("anchored create wrote %+v, had %+v; want one change set, Evidence and relationship", after, before)
		}
		if got := f.rowVersion(t, timelineID); got != version+1 {
			t.Fatalf("Timeline row version %d, want %d", got, version+1)
		}
		if got := f.timelineRowVersion(t, timelineID); got != version+1 {
			t.Fatalf("Timeline source row version %d, want %d", got, version+1)
		}
		f.requireRelationship(t, timelineID, result.RecordID, timeline.AttachedEvidenceFieldKey)
		if got := f.count(t, `SELECT count(*) FROM change_set_mutations WHERE change_set_id = $1 AND target_kind = 'timeline_record' AND target_id = $2 AND operation_kind = 'patch'`, result.ChangeSetID, timelineID.String()); got != 1 {
			t.Fatalf("change set holds %d Timeline patches, want 1", got)
		}
		// One record_changed per changed record, the Evidence first.
		want := []string{result.RecordID.String(), timelineID.String()}
		if got := collaborationsupport.OrderedRecordChangeIntentRecordIDs(t, f.harness.DB, result.ChangeSetID.String()); !reflect.DeepEqual(got, want) {
			t.Fatalf("record_changed intents for %v, want %v", got, want)
		}
		timelineVersion := version + 1
		collaborationsupport.RequireIntentCount(t, f.harness.DB, collaborationsupport.IntentSelector{
			EventFamily: "record_changed", SourceChangeSetID: result.ChangeSetID.String(),
			SourceRecordID: timelineID.String(), SourceRowVersion: &timelineVersion,
		}, 1)
		cells := result.Payload["row"].(map[string]any)["cells"].(map[string]any)
		if got := fmt.Sprint(cells["evidence.linked_record_count"].(map[string]any)["value"]); got != "1" {
			t.Fatalf("Evidence row counts %s relationships, want 1", got)
		}
	})

	for _, anchor := range []struct {
		name string
		id   uuid.UUID
	}{{"host", hostID}, {"identity", identityID}, {"task request", taskID}} {
		t.Run(anchor.name+" anchor gets a relationship without a field", func(t *testing.T) {
			before := f.durable(t)
			version := f.rowVersion(t, anchor.id)
			result := f.requireCreated(t, "anchored-"+anchor.name, map[string]any{evidence.AnchorInputKey: anchor.id.String()})
			requireEvidenceAnchorReceipt(t, result, anchor.id, "")
			after := f.durable(t)
			if after.ChangeSets != before.ChangeSets+1 || after.Links != before.Links+1 {
				t.Fatalf("anchored create wrote %+v, had %+v; want one change set and relationship", after, before)
			}
			if got := f.rowVersion(t, anchor.id); got != version {
				t.Fatalf("%s row version %d changed from %d", anchor.name, got, version)
			}
			f.requireRelationship(t, anchor.id, result.RecordID, "")
			if got := f.count(t, `SELECT count(*) FROM change_set_mutations WHERE change_set_id = $1 AND target_id = $2`, result.ChangeSetID, anchor.id.String()); got != 0 {
				t.Fatalf("change set records %d mutations of the %s record", got, anchor.name)
			}
		})
	}

	t.Run("replay returns the anchor and a changed anchor conflicts", func(t *testing.T) {
		members := map[string]any{evidence.AnchorInputKey: timelineID.String()}
		first := f.requireCreated(t, "anchored-replay", members)
		before := f.durable(t)
		version := f.rowVersion(t, timelineID)
		outcome, err := f.createEvidence(context.Background(), t, "anchored-replay", members, Time(time.Hour))
		replay := workbookroutetest.RequireMutationResult(t, outcome, err)
		if !replay.Replayed || replay.RecordID != first.RecordID || replay.ChangeSetID != first.ChangeSetID {
			t.Fatalf("replay = %+v, want the original receipt %+v", replay, first)
		}
		for _, member := range []string{"anchor_record_id", "link_type", "field_key"} {
			if replay.Payload[member] != first.Payload[member] {
				t.Fatalf("replay %s = %v, want %v", member, replay.Payload[member], first.Payload[member])
			}
		}
		for name, changed := range map[string]map[string]any{
			"other anchor":   {evidence.AnchorInputKey: hostID.String()},
			"null anchor":    {evidence.AnchorInputKey: nil},
			"omitted anchor": {},
		} {
			outcome, err := f.createEvidence(context.Background(), t, "anchored-replay", changed, Time(time.Hour))
			requireEvidenceAnchorFailureKind(t, name, outcome, err, workbook.MutationFailureClientTxnConflict)
		}
		if after := f.durable(t); after != before {
			t.Fatalf("replay and conflicts wrote %+v, had %+v", after, before)
		}
		if got := f.rowVersion(t, timelineID); got != version {
			t.Fatalf("replay advanced the Timeline row to %d from %d", got, version)
		}
	})

	t.Run("explicit null anchor creates unanchored evidence", func(t *testing.T) {
		before := f.durable(t)
		result := f.requireCreated(t, "unanchored-null", map[string]any{evidence.AnchorInputKey: nil})
		for _, member := range []string{"anchor_record_id", "link_type", "field_key"} {
			if _, present := result.Payload[member]; present {
				t.Fatalf("unanchored receipt carries %s: %#v", member, result.Payload)
			}
		}
		if after := f.durable(t); after.Links != before.Links || after.Evidence != before.Evidence+1 {
			t.Fatalf("unanchored create wrote %+v, had %+v", after, before)
		}
	})
}

// TestEvidenceAnchoredCreateRejectsUnavailableAnchors proves AC-634: an
// anchor that is missing, foreign, deleted, merged or outside the anchor
// matrix fails naming only the input and leaves no Evidence, relationship,
// custody event, blob association, change set or idempotency row; a
// superseded Timeline row refuses the addition as a patch would.
func TestEvidenceAnchoredCreateRejectsUnavailableAnchors(t *testing.T) {
	ctx := context.Background()
	f := newEvidenceAnchorFixture(t, "workbook-evidence-anchor-reject")
	other := storesupport.CreateIncidentInStore(t, f.harness.DB, f.actor, "anchor-reject-other-incident", "IR-ANCHOR-OTHER", "Foreign anchors")
	foreignTimeline := mustCreateRow(t, f.store, f.actor, other.ID, timeline.TimelineViewSchemaID, "anchor-foreign-timeline", map[string]any{"timeline.activity_synopsis_text": "Foreign row"}, nil, Time(0)).RecordID
	host := func(name string) uuid.UUID {
		return f.create(t, anchorHostsViewSchemaID, "anchor-"+name, map[string]any{"host.display_name": "Host " + name, "host.hostname": name})
	}
	identity := func(name string) uuid.UUID {
		return f.create(t, anchorIdentitiesViewSchemaID, "anchor-"+name, map[string]any{"identity.display_name": "Identity " + name, "identity.upn": name + "@example.test"})
	}
	survivorHost, mergedHost, deletedHost := host("survivor-host"), host("merged-host"), host("deleted-host")
	survivorIdentity, mergedIdentity := identity("survivor-identity"), identity("merged-identity")
	deletedTimeline := f.create(t, timeline.TimelineViewSchemaID, "anchor-deleted-timeline", map[string]any{"timeline.activity_synopsis_text": "Deleted row"})
	note := f.create(t, anchorNotesViewSchemaID, "anchor-note", map[string]any{"note.title": "Anchor note", "note.body": "Not an anchor"})
	plainEvidence := f.create(t, evidence.ViewSchemaID, "anchor-evidence", map[string]any{"evidence.title": "Not an anchor"})
	if _, err := f.harness.DB.Exec(ctx, `UPDATE hosts SET host_state = 'merged', merged_into_record_id = $1 WHERE record_id = $2`, survivorHost, mergedHost); err != nil {
		t.Fatal(err)
	}
	if _, err := f.harness.DB.Exec(ctx, `UPDATE identities SET identity_state = 'merged', merged_into_record_id = $1 WHERE record_id = $2`, survivorIdentity, mergedIdentity); err != nil {
		t.Fatal(err)
	}
	for _, recordID := range []uuid.UUID{deletedHost, deletedTimeline} {
		envelopetest.SoftDeleteRecord(t, f.harness.DB, envelopetest.Tombstone{RecordID: recordID, DeletedBy: f.actor.ID})
	}

	for _, rejected := range []struct {
		name string
		id   uuid.UUID
	}{
		{"missing", uuid.New()},
		{"foreign", foreignTimeline},
		{"deleted-host", deletedHost},
		{"deleted-timeline", deletedTimeline},
		{"merged-host", mergedHost},
		{"merged-identity", mergedIdentity},
		{"note", note},
		{"evidence", plainEvidence},
	} {
		t.Run(rejected.name, func(t *testing.T) {
			before := f.durable(t)
			// The anchor is refused before the initial blob is examined, so
			// a rejected anchor cannot associate a blob.
			outcome, err := f.createEvidence(ctx, t, "rejected-"+rejected.name, map[string]any{
				evidence.AnchorInputKey:           rejected.id.String(),
				"evidence.initial_object_blob_id": uuid.NewString(),
			}, Time(time.Minute))
			requireMutationValidation(t, outcome, err, evidence.AnchorInputKey, "invalid_value")
			if after := f.durable(t); after != before {
				t.Fatalf("rejected anchor wrote %+v, had %+v", after, before)
			}
		})
	}

	t.Run("superseded timeline refuses the addition", func(t *testing.T) {
		superseded := f.create(t, timeline.TimelineViewSchemaID, "anchor-superseded-timeline", map[string]any{"timeline.activity_synopsis_text": "Superseded row"})
		if _, err := f.harness.DB.Exec(ctx, `UPDATE timeline_events SET capture_state = 'superseded', superseded_by_user_id = $2, superseded_at = now() WHERE record_id = $1`, superseded, f.actor.ID); err != nil {
			t.Fatal(err)
		}
		before := f.durable(t)
		version := f.rowVersion(t, superseded)
		outcome, err := f.createEvidence(ctx, t, "rejected-superseded", map[string]any{evidence.AnchorInputKey: superseded.String()}, Time(time.Minute))
		requireEvidenceAnchorFailureKind(t, "superseded", outcome, err, workbook.MutationFailureIllegalTransition)
		if after := f.durable(t); after != before {
			t.Fatalf("refused addition wrote %+v, had %+v", after, before)
		}
		if got := f.rowVersion(t, superseded); got != version {
			t.Fatalf("refused addition advanced the Timeline row to %d from %d", got, version)
		}
	})

	// The create admits its anchor before it locks it. A deletion that commits
	// in between is found under the lock, by Links for an anchor without a
	// field and by Timeline for its own row.
	for _, anchor := range []struct {
		name string
		id   uuid.UUID
	}{
		{"host", host("waiting-host")},
		{"timeline", f.create(t, timeline.TimelineViewSchemaID, "anchor-waiting-timeline", map[string]any{"timeline.activity_synopsis_text": "Waiting row"})},
	} {
		t.Run(anchor.name+" deleted while the create waits", func(t *testing.T) {
			ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			before := f.durable(t)
			holder, err := f.harness.DB.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = holder.Rollback(context.Background()) }()
			var pid int32
			if err := holder.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
				t.Fatal(err)
			}
			envelopetest.SoftDeleteRecord(t, holder, envelopetest.Tombstone{RecordID: anchor.id, DeletedBy: f.actor.ID})
			type creation struct {
				outcome workbook.MutationOutcome
				err     error
			}
			body := mustEncodeAnchorBody(t, "waiting-"+anchor.name, map[string]any{evidence.AnchorInputKey: anchor.id.String()})
			done := make(chan creation, 1)
			go func() {
				outcome, err := workbookroutetest.CreateWorkbookRow(f.store, ctx, workbook.CreateCommand{
					Actor: f.actor, IncidentID: f.incident, ViewSchemaID: evidence.ViewSchemaID,
					RequestID: "req-waiting-" + anchor.name, Now: Time(time.Minute),
				}, bytes.NewReader(body))
				done <- creation{outcome, err}
			}()
			for waiting := false; !waiting; {
				select {
				case early := <-done:
					t.Fatalf("anchored create did not wait for the deletion: %#v", early)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-time.After(10 * time.Millisecond):
				}
				if err := f.harness.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND $1::integer=ANY(pg_blocking_pids(pid)))`, pid).Scan(&waiting); err != nil {
					t.Fatal(err)
				}
			}
			if err := holder.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			late := <-done
			requireMutationValidation(t, late.outcome, late.err, evidence.AnchorInputKey, "invalid_value")
			if after := f.durable(t); after != before {
				t.Fatalf("refused anchor wrote %+v, had %+v", after, before)
			}
		})
	}

	t.Run("survivors stay anchors", func(t *testing.T) {
		for _, survivor := range []uuid.UUID{survivorHost, survivorIdentity} {
			result := f.requireCreated(t, "anchored-survivor-"+survivor.String(), map[string]any{evidence.AnchorInputKey: survivor.String()})
			requireEvidenceAnchorReceipt(t, result, survivor, "")
		}
	})
}

// TestEvidenceAnchoredCreateConcurrentTimelinePatch proves the Timeline
// addition carries no base version: anchored creates racing ordinary
// Timeline patches neither deadlock nor lose an addition, and every write
// advances the Timeline row exactly once.
func TestEvidenceAnchoredCreateConcurrentTimelinePatch(t *testing.T) {
	f := newEvidenceAnchorFixture(t, "workbook-evidence-anchor-concurrency")
	timelineID := f.create(t, timeline.TimelineViewSchemaID, "concurrent-timeline", map[string]any{"timeline.activity_synopsis_text": "Concurrent anchor"})
	initial := f.rowVersion(t, timelineID)
	const creates, patches, patchAttempts = 4, 4, 40
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	start := make(chan struct{})
	var wg sync.WaitGroup
	createErrs := make([]error, creates)
	createResults := make([]workbook.MutationResult, creates)
	for i := range creates {
		body := mustEncodeAnchorBody(t, fmt.Sprintf("concurrent-create-%d", i), map[string]any{evidence.AnchorInputKey: timelineID.String()})
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			outcome, err := workbookroutetest.CreateWorkbookRow(f.store, ctx, workbook.CreateCommand{
				Actor: f.actor, IncidentID: f.incident, ViewSchemaID: evidence.ViewSchemaID,
				RequestID: fmt.Sprintf("req-concurrent-create-%d", i), Now: Time(time.Duration(i) * time.Second),
			}, bytes.NewReader(body))
			if err != nil {
				createErrs[i] = err
				return
			}
			result, ok := outcome.Result()
			if !ok {
				failure, _ := outcome.Failure()
				createErrs[i] = fmt.Errorf("anchored create rejected: %s", failure.Kind())
				return
			}
			createResults[i] = result
		}()
	}
	patchErrs := make([]error, patches)
	for i := range patches {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			patchErrs[i] = f.patchTimelineUntilApplied(ctx, timelineID, i, patchAttempts)
		}()
	}
	close(start)
	wg.Wait()
	for i, err := range createErrs {
		if err != nil {
			t.Fatalf("anchored create %d: %v", i, err)
		}
		requireEvidenceAnchorReceipt(t, createResults[i], timelineID, timeline.AttachedEvidenceFieldKey)
	}
	for i, err := range patchErrs {
		if err != nil {
			t.Fatalf("Timeline patch %d: %v", i, err)
		}
	}

	want := initial + creates + patches
	if got := f.rowVersion(t, timelineID); got != want {
		t.Fatalf("Timeline row version %d, want %d", got, want)
	}
	if got := f.timelineRowVersion(t, timelineID); got != want {
		t.Fatalf("Timeline source row version %d, want %d", got, want)
	}
	if got := f.count(t, `SELECT count(*) FROM record_links WHERE incident_id = $1 AND src_record_id = $2 AND link_type = 'attached_evidence' AND field_key = $3 AND deleted_at IS NULL`, f.incident, timelineID, timeline.AttachedEvidenceFieldKey); got != creates {
		t.Fatalf("Timeline holds %d attached Evidence, want %d", got, creates)
	}
	if got := f.count(t, `SELECT count(DISTINCT after_version_id) FROM change_set_mutations WHERE target_kind = 'timeline_record' AND target_id = $1 AND operation_kind = 'patch'`, timelineID.String()); got != creates+patches {
		t.Fatalf("Timeline history holds %d distinct patched versions, want %d", got, creates+patches)
	}
}

type evidenceAnchorFixture struct {
	harness  *storesupport.StoreHarness
	store    *workbook.WorkbookContributionCatalog
	actor    authn.UserRecord
	incident uuid.UUID
}

type evidenceAnchorDurableState struct {
	Records, Evidence, BlobbedEvidence, Links, Custody, ChangeSets, Mutations, Intents, Idempotency int
}

func newEvidenceAnchorFixture(t *testing.T, name string) evidenceAnchorFixture {
	t.Helper()
	harness := storesupport.StartStore(t, name)
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: name + "@example.test", DisplayName: "Evidence Anchor"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, name+"-incident", "IR-ANCHOR", "Anchored Evidence create")
	return evidenceAnchorFixture{
		harness:  harness,
		store:    workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens()),
		actor:    actor,
		incident: incident.ID,
	}
}

func (f evidenceAnchorFixture) create(t *testing.T, viewSchemaID, txn string, values map[string]any) uuid.UUID {
	t.Helper()
	return mustCreateRow(t, f.store, f.actor, f.incident, viewSchemaID, txn, values, nil, Time(0)).RecordID
}

func mustEncodeAnchorBody(t *testing.T, txn string, members map[string]any) []byte {
	t.Helper()
	body := map[string]any{"client_txn_id": txn, "evidence.title": "Evidence " + txn}
	for key, value := range members {
		body[key] = value
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func (f evidenceAnchorFixture) createEvidence(ctx context.Context, t *testing.T, txn string, members map[string]any, now time.Time) (workbook.MutationOutcome, error) {
	t.Helper()
	return workbookroutetest.CreateWorkbookRow(f.store, ctx, workbook.CreateCommand{
		Actor: f.actor, IncidentID: f.incident, ViewSchemaID: evidence.ViewSchemaID, RequestID: "req-" + txn, Now: now,
	}, bytes.NewReader(mustEncodeAnchorBody(t, txn, members)))
}

func (f evidenceAnchorFixture) requireCreated(t *testing.T, txn string, members map[string]any) workbook.MutationResult {
	t.Helper()
	outcome, err := f.createEvidence(context.Background(), t, txn, members, Time(time.Minute))
	result := workbookroutetest.RequireMutationResult(t, outcome, err)
	if result.Replayed || result.ChangeSetID == uuid.Nil {
		t.Fatalf("create %s = %+v, want a committed create", txn, result)
	}
	return result
}

// patchTimelineUntilApplied edits a different Timeline field from the
// current version, re-reading it after a stale-version refusal as a client
// would, so every patch eventually commits beside the anchored creates.
func (f evidenceAnchorFixture) patchTimelineUntilApplied(ctx context.Context, recordID uuid.UUID, index, attempts int) error {
	for attempt := range attempts {
		var version int64
		if err := f.harness.DB.QueryRow(ctx, `SELECT row_version FROM records WHERE record_id = $1`, recordID).Scan(&version); err != nil {
			return err
		}
		body, err := json.Marshal(map[string]any{
			"view_schema_id": timeline.TimelineViewSchemaID, "base_row_version": version,
			"client_txn_id": fmt.Sprintf("concurrent-patch-%d-%d", index, attempt),
			"changes":       []map[string]any{{"field_key": "timeline.activity_synopsis_text", "value": fmt.Sprintf("Patch %d attempt %d", index, attempt)}},
		})
		if err != nil {
			return err
		}
		outcome, err := workbookroutetest.PatchWorkbookRow(f.store, ctx, workbook.PatchCommand{
			Actor: f.actor, RecordID: recordID, AuthoritativeRecordType: "timeline_event",
			RequestID: fmt.Sprintf("req-concurrent-patch-%d-%d", index, attempt), Now: Time(time.Duration(index) * time.Second),
		}, bytes.NewReader(body))
		if err != nil {
			return err
		}
		if _, ok := outcome.Result(); ok {
			return nil
		}
		failure, _ := outcome.Failure()
		switch failure.Kind() {
		case workbook.MutationFailureRowVersionConflict, workbook.MutationFailureSameFieldConflict:
			continue
		default:
			return fmt.Errorf("patch refused: %s", failure.Kind())
		}
	}
	return fmt.Errorf("patch did not apply in %d attempts", attempts)
}

func (f evidenceAnchorFixture) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := f.harness.DB.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

func (f evidenceAnchorFixture) rowVersion(t *testing.T, recordID uuid.UUID) int64 {
	t.Helper()
	return RecordVersion(t, f.harness.DB, recordID)
}

func (f evidenceAnchorFixture) timelineRowVersion(t *testing.T, recordID uuid.UUID) int64 {
	t.Helper()
	var version int64
	if err := f.harness.DB.QueryRow(context.Background(), `SELECT row_version FROM timeline_events WHERE record_id = $1`, recordID).Scan(&version); err != nil {
		t.Fatalf("query Timeline row version: %v", err)
	}
	return version
}

func (f evidenceAnchorFixture) durable(t *testing.T) evidenceAnchorDurableState {
	t.Helper()
	var state evidenceAnchorDurableState
	if err := f.harness.DB.QueryRow(context.Background(), `
SELECT
    (SELECT count(*) FROM records WHERE incident_id = $1),
    (SELECT count(*) FROM evidence WHERE incident_id = $1),
    (SELECT count(*) FROM evidence WHERE incident_id = $1 AND object_blob_id IS NOT NULL),
    (SELECT count(*) FROM record_links WHERE incident_id = $1),
    (SELECT count(*) FROM evidence_custody_events WHERE incident_id = $1),
    (SELECT count(*) FROM change_sets WHERE incident_id = $1),
    (SELECT count(*) FROM change_set_mutations m JOIN change_sets c ON c.change_set_id = m.change_set_id WHERE c.incident_id = $1),
    (SELECT count(*) FROM route_idempotency WHERE actor_user_id = $2)
`, f.incident, f.actor.ID).Scan(&state.Records, &state.Evidence, &state.BlobbedEvidence, &state.Links, &state.Custody,
		&state.ChangeSets, &state.Mutations, &state.Idempotency); err != nil {
		t.Fatalf("count durable anchor state: %v", err)
	}
	state.Intents = collaborationsupport.CountIntents(t, f.harness.DB, collaborationsupport.IntentSelector{IncidentID: f.incident.String()})
	return state
}

// requireRelationship checks the one active attached_evidence relationship
// from the anchor to the Evidence and the field it belongs to ("" for none).
func (f evidenceAnchorFixture) requireRelationship(t *testing.T, anchorID, evidenceID uuid.UUID, fieldKey string) {
	t.Helper()
	var field *string
	if err := f.harness.DB.QueryRow(context.Background(), `
SELECT field_key FROM record_links
 WHERE incident_id = $1 AND src_record_id = $2 AND dst_record_id = $3
   AND link_type = 'attached_evidence' AND deleted_at IS NULL`, f.incident, anchorID, evidenceID).Scan(&field); err != nil {
		t.Fatalf("query anchor relationship: %v", err)
	}
	got := ""
	if field != nil {
		got = *field
	}
	if (field == nil) != (fieldKey == "") || got != fieldKey {
		t.Fatalf("relationship field %v, want %q", field, fieldKey)
	}
	if got := f.count(t, `SELECT count(*) FROM record_links WHERE incident_id = $1 AND (src_record_id = $2 OR dst_record_id = $2) AND deleted_at IS NULL`, f.incident, evidenceID); got != 1 {
		t.Fatalf("created Evidence has %d relationships, want 1", got)
	}
}

// requireEvidenceAnchorReceipt checks the anchored receipt members of a
// workbook create; fieldKey "" expects a null field.
func requireEvidenceAnchorReceipt(t *testing.T, result workbook.MutationResult, anchorID uuid.UUID, fieldKey string) {
	t.Helper()
	if result.Payload["anchor_record_id"] != anchorID.String() || result.Payload["link_type"] != "attached_evidence" {
		t.Fatalf("anchored receipt = %#v, want anchor %s", result.Payload, anchorID)
	}
	field, present := result.Payload["field_key"]
	if !present {
		t.Fatalf("anchored receipt has no field_key: %#v", result.Payload)
	}
	if fieldKey == "" && field != nil || fieldKey != "" && field != fieldKey {
		t.Fatalf("anchored receipt field_key = %#v, want %q", field, fieldKey)
	}
	if err := workbook.SuccessfulAnchoredEvidenceMutation(result).Validate(); err != nil {
		t.Fatalf("anchored receipt fails the mutation contract: %v", err)
	}
}

func requireEvidenceAnchorFailureKind(t *testing.T, name string, outcome workbook.MutationOutcome, err error, want workbook.MutationFailureKind) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected operational failure: %v", name, err)
	}
	if err := outcome.Validate(); err != nil {
		t.Fatalf("%s: invalid mutation outcome: %v", name, err)
	}
	failure, ok := outcome.Failure()
	if !ok || failure.Kind() != want {
		t.Fatalf("%s: outcome %#v, want failure %s", name, outcome, want)
	}
}
