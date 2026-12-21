package links_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestMergeDeduplicatesOnlyFullFieldAwareTupleCharacterization(t *testing.T) {
	harness := storesupport.StartStore(t, "links-field-aware-merge-characterization")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "links-field-merge@example.test", DisplayName: "Links Field Merge", DeploymentAdmin: true})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-links-field-merge-incident", "IR-LINK-MERGE", "Links field merge")
	ctx := context.Background()
	now := time.Date(2026, time.August, 21, 18, 41, 0, 0, time.UTC)
	survivor := uuid.New()
	loser := uuid.New()
	target := uuid.New()
	for _, recordID := range []uuid.UUID{survivor, loser, target} {
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, recordID)
	}
	tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin merge characterization: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
INSERT INTO record_links (
    record_link_id, incident_id, src_record_id, dst_record_id, link_type,
    field_key, provenance, owner_user_id, created_by_user_id, decided_at, created_at
) VALUES
    ('00000000-0000-0000-0000-000000000101', $1, $2, $4, 'references_record', 'fixture.links.field_a', 'manual', $5, $5, $6, $6),
    ('00000000-0000-0000-0000-000000000102', $1, $3, $4, 'references_record', 'fixture.links.field_a', 'manual', $5, $5, $6, $6),
    ('00000000-0000-0000-0000-000000000103', $1, $3, $4, 'references_record', 'fixture.links.field_b', 'manual', $5, $5, $6, $6),
    ('00000000-0000-0000-0000-000000000104', $1, $2, $4, 'references_record', NULL, 'manual', $5, $5, $6, $6),
    ('00000000-0000-0000-0000-000000000105', $1, $3, $4, 'references_record', NULL, 'manual', $5, $5, $6, $6),
    ('00000000-0000-0000-0000-000000000106', $1, $3, $2, 'references_record', NULL, 'manual', $5, $5, $6, $6)
`, incident.ID, survivor, loser, target, actor.ID, now); err != nil {
		t.Fatalf("seed merge links: %v", err)
	}
	linkStatements := &linkStatementRecorder{Tx: tx}
	endpointLocks := &envelopeLockRecorder{Tx: linkStatements}
	result, err := links.NewCoordinator().RepointMergedLinksTx(ctx, endpointLocks, links.RepointMergedLinksCommand{
		IncidentID: incident.ID, SurvivorRecordID: survivor, LoserRecordID: loser,
		ActorUserID: actor.ID, Now: now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("repoint merged links: %v", err)
	}
	// One read of the loser's links. Then a lookup and a tombstone for each of
	// the two duplicates, a lookup, a tombstone and an insert for the moved
	// link, and a tombstone for the link that would join the survivor to itself.
	// The merge already holds every endpoint, so none is locked again.
	if len(linkStatements.statements) != 9 || len(endpointLocks.locked) != 0 {
		t.Fatalf("repoint sent %d link statements and %d endpoint locks, want 9 and 0", len(linkStatements.statements), len(endpointLocks.locked))
	}
	if result.DedupedCount != 3 || result.RepointedCount != 1 || len(result.Mutations()) != 5 {
		t.Fatalf("merge result = deduped:%d repointed:%d mutations:%d, want 3/1/5", result.DedupedCount, result.RepointedCount, len(result.Mutations()))
	}
	var activeA, activeB, activeNull, loserActive int
	if err := tx.QueryRow(ctx, `
SELECT
    count(*) FILTER (WHERE src_record_id = $2 AND field_key = 'fixture.links.field_a'),
    count(*) FILTER (WHERE src_record_id = $2 AND field_key = 'fixture.links.field_b'),
    count(*) FILTER (WHERE src_record_id = $2 AND field_key IS NULL),
    count(*) FILTER (WHERE src_record_id = $3)
  FROM record_links
 WHERE incident_id = $1 AND dst_record_id = $4
   AND link_type = 'references_record' AND deleted_at IS NULL
`, incident.ID, survivor, loser, target).Scan(&activeA, &activeB, &activeNull, &loserActive); err != nil {
		t.Fatalf("query merged field-aware links: %v", err)
	}
	if activeA != 1 || activeB != 1 || activeNull != 1 || loserActive != 0 {
		t.Fatalf("post-merge active counts = fieldA:%d fieldB:%d loser:%d, want 1/1/0", activeA, activeB, loserActive)
	}
	originals := make(map[string]map[string]any)
	deleted := make(map[string]bool)
	for i, fixture := range []struct {
		src, dst   uuid.UUID
		field      any
		tombstoned bool
	}{
		{survivor, target, "fixture.links.field_a", false},
		{loser, target, "fixture.links.field_a", true},
		{loser, target, "fixture.links.field_b", true},
		{survivor, target, nil, false},
		{loser, target, nil, true},
		{loser, survivor, nil, true},
	} {
		id := fmt.Sprintf("00000000-0000-0000-0000-%012d", 101+i)
		value := map[string]any{"record_link_id": id, "incident_id": incident.ID.String(), "src_record_id": fixture.src.String(), "dst_record_id": fixture.dst.String(), "link_type": "references_record", "field_key": fixture.field, "provenance": "manual", "confidence": nil, "owner_user_id": actor.ID.String(), "created_by_user_id": actor.ID.String(), "decided_at": now.Format(time.RFC3339Nano), "created_at": now.Format(time.RFC3339Nano), "deleted_at": nil, "deleted_by_user_id": nil}
		originals[id], deleted[id] = value, fixture.tombstoned
		stored := maps.Clone(value)
		if fixture.tombstoned {
			stored["deleted_at"], stored["deleted_by_user_id"] = now.Add(time.Minute).Format(time.RFC3339Nano), actor.ID.String()
		}
		requireMergeStoredLink(t, tx, stored)
	}
	seenDeletes, creates := make(map[string]bool), 0
	for _, mutation := range result.Mutations() {
		if mutation.TargetKind() != "record_link" {
			t.Fatalf("unexpected target kind %s", mutation.TargetKind())
		}
		switch mutation.OperationKind() {
		case "delete":
			id := mutation.TargetID()
			if !deleted[id] || seenDeletes[id] {
				t.Fatalf("unexpected/repeated deletion %s", id)
			}
			seenDeletes[id] = true
			requireMergeLinkValue(t, mutationMap(t, mutation.BeforeValue()), originals[id])
			after := maps.Clone(originals[id])
			after["deleted_at"], after["deleted_by_user_id"] = now.Add(time.Minute).Format(time.RFC3339Nano), actor.ID.String()
			requireMergeLinkValue(t, mutationMap(t, mutation.AfterValue()), after)
		case "create":
			creates++
			id, err := uuid.Parse(mutation.TargetID())
			if err != nil || id == uuid.Nil || id.String() != mutation.TargetID() || originals[mutation.TargetID()] != nil || mutation.BeforeValue() != nil {
				t.Fatalf("replacement has no fresh identity: %#v", mutation)
			}
			after := maps.Clone(originals["00000000-0000-0000-0000-000000000103"])
			after["record_link_id"], after["src_record_id"] = id.String(), survivor.String()
			requireMergeLinkValue(t, mutationMap(t, mutation.AfterValue()), after)
			requireMergeStoredLink(t, tx, after)
		default:
			t.Fatalf("unexpected operation %s", mutation.OperationKind())
		}
	}
	if len(seenDeletes) != 4 || creates != 1 {
		t.Fatalf("physical effects deletes=%v creates=%d", seenDeletes, creates)
	}
	var physicalRows int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM record_links WHERE incident_id=$1`, incident.ID).Scan(&physicalRows); err != nil || physicalRows != 7 {
		t.Fatalf("physical rows=%d error=%v", physicalRows, err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	creator := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "links-original-creator@example.test", DisplayName: "Original creator", DeploymentAdmin: true})
	for _, provenance := range []string{"manual", "auto_match", "import", "system", "rollback"} {
		confidences := []any{nil}
		if provenance == "auto_match" {
			confidences = []any{100}
		}
		if provenance == "import" || provenance == "system" || provenance == "rollback" {
			confidences = []any{nil, 0, 37, 100}
		}
		for _, confidence := range confidences {
			t.Run(fmt.Sprintf("retained %s confidence %v", provenance, confidence), func(t *testing.T) {
				port, err := links.NewIncidentBundleSourcePort()
				if err != nil {
					t.Fatal(err)
				}
				linkID := uuid.New()
				linkType := "references_record"
				if provenance == "auto_match" {
					linkType = "observed_on_host"
				}
				row := map[string]any{
					"record_link_id": linkID.String(), "incident_id": incident.ID.String(),
					"src_record_id": target.String(), "dst_record_id": loser.String(),
					"link_type": linkType, "field_key": nil, "provenance": provenance, "confidence": confidence,
					"owner_user_id": actor.ID.String(), "created_by_user_id": creator.ID.String(),
					"decided_at": now.Add(time.Hour).Format("2006-01-02T15:04:05.999999+00:00"), "created_at": now.Format("2006-01-02T15:04:05.999999+00:00"),
					"deleted_at": nil, "deleted_by_user_id": nil,
				}
				payload, err := json.Marshal(row)
				if err != nil {
					t.Fatal(err)
				}
				actors, err := sourceport.NewActorCatalog([]sourceport.ActorDescriptor{{SourceActorID: actor.ID.String(), DisplayName: "Owner"}, {SourceActorID: creator.ID.String(), DisplayName: "Creator"}})
				if err != nil {
					t.Fatal(err)
				}
				input := sourceport.ImportContext{IncidentID: incident.ID, ActorUserID: actor.ID, BundleVersion: 8,
					OperationID: "merge-" + provenance,
					Actors:      actors, Preparation: portabilitysupport.NewPreparationStore()}
				prepared, err := port.PrepareImport(ctx, portabilitysupport.MapBundle{
					"data/record_links.ndjson": append(payload, '\n'), "data/tags.ndjson": {}, "data/record_tags.ndjson": {},
				}, input)
				if err != nil {
					t.Fatal(err)
				}
				tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = tx.Rollback(ctx) }()
				if err := port.ApplyImportTx(ctx, tx, prepared, input); err != nil {
					t.Fatal(err)
				}
				if err := port.ValidateImportTx(ctx, tx, prepared, input); err != nil {
					t.Fatal(err)
				}
				// Import rebinds deployment actors. Exercise a valid later ownership change
				// so creation attribution differs from the current owner.
				if _, err := tx.Exec(ctx, `UPDATE record_links SET owner_user_id=$2 WHERE record_link_id=$1`, linkID, creator.ID); err != nil {
					t.Fatal(err)
				}
				result, err := links.NewCoordinator().RepointMergedLinksTx(ctx, tx, links.RepointMergedLinksCommand{
					IncidentID: incident.ID, SurvivorRecordID: survivor, LoserRecordID: loser,
					ActorUserID: actor.ID, Now: now.Add(2 * time.Hour),
				})
				if err != nil {
					t.Fatalf("merge admitted retained %s: %v", provenance, err)
				}
				mutations := result.Mutations()
				if result.RepointedCount != 1 || result.DedupedCount != 0 || len(mutations) != 2 {
					t.Fatalf("unexpected merge result: %#v", result)
				}
				before, after := mutationMap(t, mutations[0].BeforeValue()), mutationMap(t, mutations[1].AfterValue())
				wantBefore := maps.Clone(row)
				wantBefore["owner_user_id"], wantBefore["created_by_user_id"] = creator.ID.String(), actor.ID.String()
				wantBefore["created_at"], wantBefore["decided_at"] = now.Format(time.RFC3339Nano), now.Add(time.Hour).Format(time.RFC3339Nano)
				newID, err := uuid.Parse(mutations[1].TargetID())
				if err != nil || newID == uuid.Nil || newID == linkID || newID.String() != mutations[1].TargetID() || mutations[0].TargetKind() != "record_link" || mutations[1].TargetKind() != "record_link" || mutations[0].TargetID() != linkID.String() || mutations[0].OperationKind() != "delete" || mutations[1].OperationKind() != "create" || mutations[1].BeforeValue() != nil {
					t.Fatal("repoint did not retain separate delete/create identities")
				}
				wantDeleted := maps.Clone(wantBefore)
				wantDeleted["deleted_at"], wantDeleted["deleted_by_user_id"] = now.Add(2*time.Hour).Format(time.RFC3339Nano), actor.ID.String()
				wantAfter := maps.Clone(wantBefore)
				wantAfter["record_link_id"], wantAfter["dst_record_id"] = newID.String(), survivor.String()
				requireMergeLinkValue(t, before, wantBefore)
				requireMergeLinkValue(t, mutationMap(t, mutations[0].AfterValue()), wantDeleted)
				requireMergeLinkValue(t, after, wantAfter)
				requireMergeStoredLink(t, tx, wantDeleted)
				requireMergeStoredLink(t, tx, wantAfter)
				provider := links.RevisionProviderContribution().NonRowTargets[0]
				// Both inverses go to the owner in one request, latest first.
				var targets []rollbackcontract.NonRowTarget
				for i := len(mutations) - 1; i >= 0; i-- {
					mutation := mutations[i]
					targets = append(targets, rollbackcontract.NonRowTarget{IncidentID: incident.ID, TargetKind: mutation.TargetKind(), TargetID: mutation.TargetID(), OperationKind: mutation.OperationKind(), BeforeValue: mutationMap(t, mutation.BeforeValue()), AfterValue: mutationMap(t, mutation.AfterValue())})
				}
				// The production clock carries nanoseconds and the table keeps
				// microseconds, so each after value must be the stored row.
				rollbackAt := now.Add(3*time.Hour + 123456789*time.Nanosecond)
				statements := &linkStatementRecorder{Tx: tx}
				results, err := provider.RollbackProvider.ApplyInversesTx(ctx, statements, rollbackcontract.ApplyInversesRequest{
					Targets: targets, ActorUserID: actor.ID, Now: rollbackAt,
				})
				if err != nil || len(results) != len(targets) {
					t.Fatalf("repoint inverses = %d results, %v", len(results), err)
				}
				requireMergeLinkValue(t, results[len(results)-1].AfterValue, wantBefore)
				requireMergeStoredLink(t, tx, wantBefore)
				wantAfter["deleted_at"], wantAfter["deleted_by_user_id"] = rollbackAt.Truncate(time.Microsecond).Format(time.RFC3339Nano), actor.ID.String()
				requireMergeLinkValue(t, results[0].AfterValue, wantAfter)
				requireMergeStoredLink(t, tx, wantAfter)
				// One read of the current rows, then one tombstone and one
				// restore, each of which returns the rows it stored.
				if len(statements.statements) != 3 || strings.Contains(statements.statements[0], "UPDATE") ||
					!strings.Contains(statements.statements[1], "UPDATE") || !strings.Contains(statements.statements[2], "UPDATE") {
					t.Fatalf("inverses sent %q, want one read and then two writes", statements.statements)
				}
			})
		}
	}
	for _, invalid := range []struct {
		provenance, linkType string
		confidence           any
	}{
		{"manual", "references_record", 37}, {"auto_match", "observed_on_host", nil},
		{"auto_match", "observed_on_host", 99}, {"auto_match", "references_record", 100},
	} {
		t.Run(fmt.Sprintf("reject %s %s %v", invalid.provenance, invalid.linkType, invalid.confidence), func(t *testing.T) {
			tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if _, err := tx.Exec(ctx, `INSERT INTO record_links(incident_id,src_record_id,dst_record_id,link_type,provenance,confidence,owner_user_id,created_by_user_id,decided_at,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$7,$8,$8)`, incident.ID, target, loser, invalid.linkType, invalid.provenance, invalid.confidence, actor.ID, now); err != nil {
				t.Fatal(err)
			}
			result, err := links.NewCoordinator().RepointMergedLinksTx(ctx, tx, links.RepointMergedLinksCommand{IncidentID: incident.ID, SurvivorRecordID: survivor, LoserRecordID: loser, ActorUserID: actor.ID, Now: now.Add(time.Hour)})
			if err == nil || len(result.Mutations()) != 0 {
				t.Fatal("invalid retained tuple was transformed")
			}
			var count int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM record_links WHERE incident_id=$1 AND dst_record_id=$2 AND deleted_at IS NULL`, incident.ID, loser).Scan(&count); err != nil || count != 1 {
				t.Fatal("invalid input changed source", err)
			}
		})
	}
	t.Run("tag history matches stored rows", func(t *testing.T) {
		tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `
INSERT INTO record_tags (record_tag_id, incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id, created_at, updated_at)
VALUES ($1, $4, $5, 'alpha', 'alpha', $7, $8, $8),
       ($2, $4, $6, 'alpha', 'alpha', $7, $8, $8),
       ($3, $4, $6, 'beta', 'beta', $7, $8, $8)
`, uuid.New(), uuid.New(), uuid.New(), incident.ID, survivor, loser, actor.ID, now); err != nil {
			t.Fatalf("seed merge tags: %v", err)
		}
		// The production clock carries nanoseconds and the table keeps
		// microseconds, so history must come from the stored rows.
		mergeAt := now.Add(time.Minute + 123456789*time.Nanosecond)
		result, err := links.NewCoordinator().RepointMergedTagsTx(ctx, tx, links.RepointMergedTagsCommand{
			IncidentID: incident.ID, SurvivorRecordID: survivor, LoserRecordID: loser,
			ActorUserID: actor.ID, Now: mergeAt,
		})
		if err != nil {
			t.Fatalf("repoint merged tags: %v", err)
		}
		mutations := result.Mutations()
		if result.RepointedCount != 1 || result.DedupedCount != 1 || len(mutations) != 2 {
			t.Fatalf("tag merge result = repointed:%d deduped:%d mutations:%d, want 1/1/2", result.RepointedCount, result.DedupedCount, len(mutations))
		}
		var targets []rollbackcontract.NonRowTarget
		for i := len(mutations) - 1; i >= 0; i-- {
			mutation := mutations[i]
			after := mutationMap(t, mutation.AfterValue())
			if got, want := mergeStoredTagJSON(t, tx, after["record_tag_id"]), mergeValueJSON(t, after); got != want {
				t.Errorf("%s entry after side = %s, stored row = %s", mutation.OperationKind(), want, got)
			}
			targets = append(targets, rollbackcontract.NonRowTarget{IncidentID: incident.ID, TargetKind: mutation.TargetKind(), TargetID: mutation.TargetID(), OperationKind: mutation.OperationKind(), BeforeValue: mutationMap(t, mutation.BeforeValue()), AfterValue: after})
		}
		provider := links.RevisionProviderContribution().NonRowTargets[1]
		results, err := provider.RollbackProvider.ApplyInversesTx(ctx, tx, rollbackcontract.ApplyInversesRequest{
			Targets: targets, ActorUserID: actor.ID, Now: mergeAt.Add(time.Minute),
		})
		if err != nil || len(results) != len(targets) {
			t.Fatalf("merge tag inverses = %d results, %v", len(results), err)
		}
		for index, result := range results {
			before := mutationMap(t, mutations[len(mutations)-1-index].BeforeValue())
			stored := mergeStoredTagJSON(t, tx, before["record_tag_id"])
			if want := mergeValueJSON(t, before); stored != want {
				t.Errorf("rolled back tag = %s, want %s", stored, want)
			}
			if got := mergeValueJSON(t, result.AfterValue); got != stored {
				t.Errorf("tag inverse after side = %s, stored row = %s", got, stored)
			}
		}
		added, err := newStore(t).ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{
			IncidentID: incident.ID, RecordID: target, ActorUserID: actor.ID, FieldKey: "timeline.tags",
			Actions: []links.TagAction{links.AddTag(links.TagText{RawText: "Gamma", NormalizedText: "gamma"})}, Now: mergeAt,
		})
		if err != nil || len(added.Mutations()) != 1 {
			t.Fatalf("add tag = %#v, %v", added, err)
		}
		create := added.Mutations()[0]
		results, err = provider.RollbackProvider.ApplyInversesTx(ctx, tx, rollbackcontract.ApplyInversesRequest{
			Targets:     []rollbackcontract.NonRowTarget{{IncidentID: incident.ID, TargetKind: create.TargetKind(), TargetID: create.TargetID(), OperationKind: create.OperationKind(), AfterValue: mutationMap(t, create.AfterValue())}},
			ActorUserID: actor.ID, Now: mergeAt.Add(time.Minute),
		})
		if err != nil || len(results) != 1 {
			t.Fatalf("tag create inverse = %d results, %v", len(results), err)
		}
		if got, stored := mergeValueJSON(t, results[0].AfterValue), mergeStoredTagJSON(t, tx, results[0].BeforeValue["record_tag_id"]); got != stored || results[0].AfterValue["deleted_at"] == nil {
			t.Errorf("tag create inverse after side = %s, stored row = %s", got, stored)
		}
	})
}

// mergeStoredTagJSON returns the stored tag as JSON, with its times in the
// canonical history form.
func mergeStoredTagJSON(t testing.TB, tx pgx.Tx, recordTagID any) string {
	t.Helper()
	var encoded []byte
	if err := tx.QueryRow(t.Context(), `SELECT to_jsonb(t) FROM record_tags t WHERE record_tag_id=$1`, recordTagID).Scan(&encoded); err != nil {
		t.Fatal(err)
	}
	var stored map[string]any
	if err := json.Unmarshal(encoded, &stored); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"created_at", "updated_at", "deleted_at"} {
		if stored[field] == nil {
			continue
		}
		clock, err := time.Parse(time.RFC3339Nano, stored[field].(string))
		if err != nil {
			t.Fatal(err)
		}
		stored[field] = clock.UTC().Format(time.RFC3339Nano)
	}
	return mergeValueJSON(t, stored)
}

func mergeValueJSON(t testing.TB, value map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func requireMergeLinkValue(t testing.TB, got, want map[string]any) {
	t.Helper()
	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("Link value=%s want=%s", gotJSON, wantJSON)
	}
}

func requireMergeStoredLink(t testing.TB, tx pgx.Tx, want map[string]any) {
	t.Helper()
	var encoded []byte
	if err := tx.QueryRow(t.Context(), `SELECT to_jsonb(l) FROM record_links l WHERE record_link_id=$1`, want["record_link_id"]).Scan(&encoded); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"created_at", "decided_at", "deleted_at"} {
		if got[field] == nil {
			continue
		}
		clock, err := time.Parse(time.RFC3339Nano, got[field].(string))
		if err != nil {
			t.Fatal(err)
		}
		got[field] = clock.UTC().Format(time.RFC3339Nano)
	}
	requireMergeLinkValue(t, got, want)
}
