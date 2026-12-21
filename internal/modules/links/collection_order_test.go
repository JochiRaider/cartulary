package links_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	envelopetest "github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/testdeadline"
)

// testOrderedCollectionCommands applies collection commands whose actions name
// one item more than once. Core 01 REQ-01-069 applies collection_actions_v1
// atomically and in request order, and REQ-01-063 lets a duplicate addition
// change nothing. The probes then show that a command locks its records in
// canonical UUID order whatever its action order, and that removal-only work
// locks no target. The prepared cases show that preparation locks the
// additions, and a named source, in one statement that applying does not
// repeat, that applying admits a source that preparation could not name, and
// that a prepared collection applies once and only to its source.
func testOrderedCollectionCommands(t *testing.T, db dbport.DB, incident, actor uuid.UUID) {
	const field = "fixture.ordered_refs"
	now := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	store := newStore(t)
	seedParty := func(t *testing.T, id uuid.UUID) {
		t.Helper()
		envelopetest.SeedRecordEnvelope(t, db, incident, actor, id, "party")
		if _, err := db.Exec(context.Background(), `INSERT INTO parties(record_id,incident_id,display_name,party_kind) VALUES($1,$2,'Ordered target','organization')`, id, incident); err != nil {
			t.Fatal(err)
		}
	}
	command := func(source uuid.UUID, actions ...links.ReferenceAction) referenceCommand {
		return referenceCommand{IncidentID: incident, SourceRecordID: source, ActorUserID: actor, FieldKey: field, LinkType: vocabulary.LinkTypeReferencesRecord, ExpectedTargetType: "party", Actions: actions, Now: now}
	}
	activeLinks := func(t *testing.T, q pgx.Tx, source uuid.UUID) map[uuid.UUID]string {
		t.Helper()
		rows, err := q.Query(context.Background(), `SELECT dst_record_id, record_link_id::text FROM record_links WHERE src_record_id=$1 AND field_key=$2 AND deleted_at IS NULL`, source, field)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		active := map[uuid.UUID]string{}
		for rows.Next() {
			var dst uuid.UUID
			var id string
			if err := rows.Scan(&dst, &id); err != nil {
				t.Fatal(err)
			}
			active[dst] = id
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return active
	}

	x, y := uuid.New(), uuid.New()
	seedParty(t, x)
	seedParty(t, y)
	add, remove := links.AddReference, links.RemoveReference
	for _, tc := range []struct {
		name       string
		seeded     bool
		actions    []links.ReferenceAction
		operations []string
		changed    []uuid.UUID
		active     []uuid.UUID
		refused    bool
	}{
		{name: "transient", actions: []links.ReferenceAction{add(x), remove(x)}, operations: []string{"create", "delete"}, changed: []uuid.UUID{x}},
		{name: "duplicate", actions: []links.ReferenceAction{add(x), add(x)}, operations: []string{"create"}, changed: []uuid.UUID{x}, active: []uuid.UUID{x}},
		{name: "recreate", seeded: true, actions: []links.ReferenceAction{remove(x), add(x)}, operations: []string{"delete", "create"}, changed: []uuid.UUID{x}, active: []uuid.UUID{x}},
		{name: "replace", seeded: true, actions: []links.ReferenceAction{remove(x), add(y)}, operations: []string{"delete", "create"}, changed: []uuid.UUID{x, y}, active: []uuid.UUID{y}},
		{name: "present duplicate", seeded: true, actions: []links.ReferenceAction{add(x)}, active: []uuid.UUID{x}},
		{name: "missing first", actions: []links.ReferenceAction{remove(x), add(x)}, refused: true},
		{name: "later invalid", seeded: true, actions: []links.ReferenceAction{remove(x), add(x), remove(x), remove(x)}, refused: true},
	} {
		t.Run("ordered actions/"+tc.name, func(t *testing.T) {
			ctx, cancel := testdeadline.Context(t)
			defer cancel()
			source := uuid.New()
			entitytest.SeedHostRecord(t, db, incident, actor, source, "Ordered source", source.String(), "", "")
			tx, err := db.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(context.Background()) }()
			initial := ""
			if tc.seeded {
				if _, err := applyReferences(ctx, store, tx, command(source, add(x))); err != nil {
					t.Fatal(err)
				}
				initial = activeLinks(t, tx, source)[x]
			}
			result, err := applyReferences(ctx, store, tx, command(source, tc.actions...))
			if tc.refused {
				var invalid *links.CollectionValidationError
				if !errors.As(err, &invalid) || invalid.Field != field || len(result.Mutations()) != 0 {
					t.Fatalf("refused actions: result=%#v error=%v", result, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			mutations := result.Mutations()
			if len(mutations) != len(tc.operations) {
				t.Fatalf("history entries %d, want %d", len(mutations), len(tc.operations))
			}
			for i, m := range mutations {
				if m.TargetKind() != "record_link" || m.OperationKind() != tc.operations[i] {
					t.Fatalf("history entry %d = %s %s, want record_link %s", i, m.TargetKind(), m.OperationKind(), tc.operations[i])
				}
			}
			if got := result.ChangedTargetIDs(); !slices.Equal(got, tc.changed) {
				t.Fatalf("changed targets = %v, want %v", got, tc.changed)
			}
			active := activeLinks(t, tx, source)
			if len(active) != len(tc.active) {
				t.Fatalf("active references = %v, want %v", active, tc.active)
			}
			for _, dst := range tc.active {
				if active[dst] == "" {
					t.Fatalf("active references = %v, want %v", active, tc.active)
				}
			}
			if tc.name == "recreate" && (active[x] == initial || mutations[0].TargetID() != initial || mutations[1].TargetID() != active[x]) {
				t.Fatalf("recreate kept link %s; history %s then %s, active %s", initial, mutations[0].TargetID(), mutations[1].TargetID(), active[x])
			}
			if tc.name == "present duplicate" && active[x] != initial {
				t.Fatalf("duplicate addition replaced link %s with %s", initial, active[x])
			}
		})
	}

	t.Run("ordered actions/tags", func(t *testing.T) {
		ctx, cancel := testdeadline.Context(t)
		defer cancel()
		const tagField = "fixture.ordered_tags"
		record := uuid.New()
		entitytest.SeedHostRecord(t, db, incident, actor, record, "Ordered tags", record.String(), "", "")
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		tags := func(actions ...links.TagAction) (links.CollectionMutationResult, error) {
			return store.ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{IncidentID: incident, RecordID: record, ActorUserID: actor, FieldKey: tagField, Actions: actions, Now: now})
		}
		text := links.TagText{RawText: "Lateral", NormalizedText: "lateral"}
		created, err := tags(links.AddTag(text), links.AddTag(links.TagText{RawText: "LATERAL", NormalizedText: "lateral"}))
		if err != nil || len(created.Mutations()) != 1 || created.Mutations()[0].OperationKind() != "create" || len(created.ChangedTargetIDs()) != 0 {
			t.Fatalf("duplicate tag additions: result=%#v error=%v", created, err)
		}
		_, firstID, err := links.ParseRecordTagItemRef(created.Mutations()[0].TargetID())
		if err != nil {
			t.Fatal(err)
		}
		first := links.RecordTagRef{RecordID: record, RecordTagID: firstID}
		recreated, err := tags(links.RemoveTag(first), links.AddTag(text))
		if err != nil {
			t.Fatal(err)
		}
		history := recreated.Mutations()
		if len(history) != 2 || history[0].OperationKind() != "delete" || history[1].OperationKind() != "create" || history[0].TargetID() != created.Mutations()[0].TargetID() || history[1].TargetID() == history[0].TargetID() {
			t.Fatalf("remove then add of one tag = %#v", history)
		}
		if _, err := tags(links.RemoveTag(first), links.AddTag(text)); err == nil {
			t.Fatal("removing a tag that an earlier command removed succeeded")
		} else if invalid := (*links.CollectionValidationError)(nil); !errors.As(err, &invalid) || invalid.Field != tagField {
			t.Fatalf("stale tag removal error = %v", err)
		}
	})

	lockRecord := func(t *testing.T, ctx context.Context, id uuid.UUID) (pgx.Tx, int32) {
		t.Helper()
		holder, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = holder.Rollback(context.Background()) })
		var pid int32
		if err := holder.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			t.Fatal(err)
		}
		if _, err := holder.Exec(ctx, `SELECT record_id FROM records WHERE record_id=$1 FOR NO KEY UPDATE`, id); err != nil {
			t.Fatal(err)
		}
		return holder, pid
	}

	t.Run("lock order is canonical whatever the action order", func(t *testing.T) {
		ctx, cancel := testdeadline.Context(t)
		defer cancel()
		low, high, source := uuid.New(), uuid.New(), uuid.New()
		low[0], high[0], source[0] = 0x20, 0x30, 0x40
		seedParty(t, low)
		seedParty(t, high)
		entitytest.SeedHostRecord(t, db, incident, actor, source, "Ordered lock source", source.String(), "", "")
		holder, holderPID := lockRecord(t, ctx, low)
		writer, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = writer.Rollback(context.Background()) }()
		type outcome struct {
			result links.CollectionMutationResult
			err    error
		}
		done := make(chan outcome, 1)
		go func() {
			r, e := applyReferences(ctx, store, writer, command(source, add(high), add(low)))
			done <- outcome{r, e}
		}()
		consumed := false
		defer func() {
			cancel()
			if !consumed {
				<-done
			}
		}()
		for {
			var waiting bool
			if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND $1::integer=ANY(pg_blocking_pids(pid)))`, holderPID).Scan(&waiting); err != nil {
				t.Fatal(err)
			}
			if waiting {
				break
			}
			select {
			case r := <-done:
				consumed = true
				t.Fatalf("command did not wait for the held target: %v", r.err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(10 * time.Millisecond):
			}
		}
		probe, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		_, err = probe.Exec(ctx, `SELECT record_id FROM records WHERE record_id = ANY($1::uuid[]) FOR NO KEY UPDATE NOWAIT`, []uuid.UUID{high, source})
		_ = probe.Rollback(context.Background())
		if err != nil {
			t.Fatalf("command locked a later record before the earliest one it waits for: %v", err)
		}
		if err := holder.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		r := <-done
		consumed = true
		if r.err != nil || len(r.result.Mutations()) != 2 || !slices.Equal(r.result.ChangedTargetIDs(), []uuid.UUID{high, low}) {
			t.Fatalf("command after the wait: changed=%v error=%v", r.result.ChangedTargetIDs(), r.err)
		}
	})

	t.Run("removal-only work locks no target", func(t *testing.T) {
		ctx, cancel := testdeadline.Context(t)
		defer cancel()
		target, source := uuid.New(), uuid.New()
		seedParty(t, target)
		entitytest.SeedHostRecord(t, db, incident, actor, source, "Removal source", source.String(), "", "")
		seed, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := applyReferences(ctx, store, seed, command(source, add(target))); err != nil {
			t.Fatal(err)
		}
		if err := seed.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		lockRecord(t, ctx, target)
		writer, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = writer.Rollback(context.Background()) }()
		bounded, stop := context.WithTimeout(ctx, 5*time.Second)
		defer stop()
		result, err := applyReferences(bounded, store, writer, command(source, remove(target)))
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("removal waited for a record lock: %v", err)
		}
		if err != nil || len(result.Mutations()) != 1 || result.Mutations()[0].OperationKind() != "delete" {
			t.Fatalf("removal-only command: result=%#v error=%v", result, err)
		}
	})

	t.Run("prepared collection", func(t *testing.T) {
		ctx, cancel := testdeadline.Context(t)
		defer cancel()
		target, source, deleted := uuid.New(), uuid.New(), uuid.New()
		seedParty(t, target)
		entitytest.SeedHostRecord(t, db, incident, actor, source, "Prepared source", source.String(), "", "")
		entitytest.SeedHostRecord(t, db, incident, actor, deleted, "Deleted source", deleted.String(), "", "")
		envelopetest.SoftDeleteRecord(t, db, envelopetest.Tombstone{RecordID: deleted, DeletedBy: actor, AtLastUpdate: true})
		begin := func(t *testing.T) *envelopeLockRecorder {
			t.Helper()
			tx, err := db.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
			return &envelopeLockRecorder{Tx: tx}
		}
		collection := func(source uuid.UUID) links.ReferenceCollection {
			return links.ReferenceCollection{IncidentID: incident, SourceRecordID: source, FieldKey: field, LinkType: vocabulary.LinkTypeReferencesRecord, ExpectedTargetType: "party", Actions: []links.ReferenceAction{add(target)}}
		}
		write := func(source uuid.UUID) links.ReferenceCollectionWrite {
			return links.ReferenceCollectionWrite{SourceRecordID: source, ActorUserID: actor, Now: now}
		}
		requireLocks := func(t *testing.T, tx *envelopeLockRecorder, want ...[]uuid.UUID) {
			t.Helper()
			sortIDs := func(ids []uuid.UUID) []uuid.UUID {
				ids = slices.Clone(ids)
				slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
				return ids
			}
			if len(tx.locked) != len(want) {
				t.Fatalf("envelope lock statements = %v, want %v", tx.locked, want)
			}
			for i := range want {
				if !slices.Equal(sortIDs(tx.locked[i]), sortIDs(want[i])) {
					t.Fatalf("envelope lock statement %d locked %v, want %v", i, tx.locked[i], want[i])
				}
			}
		}
		requireMisuse := func(t *testing.T, err error) {
			t.Helper()
			var invalid *links.CollectionValidationError
			if err == nil || errors.As(err, &invalid) {
				t.Fatalf("misuse error = %v, want an internal error", err)
			}
		}
		prepare := func(t *testing.T, tx pgx.Tx, source uuid.UUID) *links.PreparedReferenceCollection {
			t.Helper()
			prepared, err := store.PrepareReferenceCollectionTx(ctx, tx, collection(source))
			if err != nil {
				t.Fatal(err)
			}
			return prepared
		}

		t.Run("a named source is locked with the additions, once", func(t *testing.T) {
			tx := begin(t)
			prepared := prepare(t, tx, source)
			result, err := prepared.ApplyTx(ctx, write(source))
			if err != nil || len(result.Mutations()) != 1 {
				t.Fatalf("apply: result=%#v error=%v", result, err)
			}
			requireLocks(t, tx, []uuid.UUID{target, source})
			_, err = prepared.ApplyTx(ctx, write(source))
			requireMisuse(t, err)
			if active := activeLinks(t, tx, source); len(active) != 1 {
				t.Fatalf("active links after a second apply = %v", active)
			}
		})
		t.Run("a new source is locked and admitted when applying", func(t *testing.T) {
			tx := begin(t)
			prepared := prepare(t, tx, uuid.Nil)
			requireLocks(t, tx, []uuid.UUID{target})
			result, err := prepared.ApplyTx(ctx, write(source))
			if err != nil || len(result.Mutations()) != 1 {
				t.Fatalf("apply: result=%#v error=%v", result, err)
			}
			requireLocks(t, tx, []uuid.UUID{target}, []uuid.UUID{source})
		})
		t.Run("a new source must be an available endpoint", func(t *testing.T) {
			tx := begin(t)
			_, err := prepare(t, tx, uuid.Nil).ApplyTx(ctx, write(deleted))
			var unavailable *links.EndpointUnavailableError
			if !errors.As(err, &unavailable) || unavailable.Role != links.EndpointSource || unavailable.RecordID != deleted {
				t.Fatalf("apply to a deleted source = %v", err)
			}
			if active := activeLinks(t, tx, deleted); len(active) != 0 {
				t.Fatalf("refused apply wrote %v", active)
			}
		})
		t.Run("a named source is the only source", func(t *testing.T) {
			tx := begin(t)
			_, err := prepare(t, tx, source).ApplyTx(ctx, write(deleted))
			requireMisuse(t, err)
			if len(activeLinks(t, tx, deleted)) != 0 || len(activeLinks(t, tx, source)) != 0 {
				t.Fatal("misapplied collection wrote a link")
			}
		})
		t.Run("only preparation makes one", func(t *testing.T) {
			var zero links.PreparedReferenceCollection
			_, err := zero.ApplyTx(ctx, write(source))
			requireMisuse(t, err)
			var none *links.PreparedReferenceCollection
			_, err = none.ApplyTx(ctx, write(source))
			requireMisuse(t, err)
		})
	})
}

// envelopeLockRecorder records the records each envelope lock statement run
// through the transaction locks.
type envelopeLockRecorder struct {
	pgx.Tx
	locked [][]uuid.UUID
}

func (r *envelopeLockRecorder) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.HasPrefix(sql, recordenvelope.SelectSQL) && strings.HasSuffix(sql, "FOR NO KEY UPDATE") && len(args) == 1 {
		if ids, ok := args[0].([]uuid.UUID); ok {
			r.locked = append(r.locked, slices.Clone(ids))
		}
	}
	return r.Tx.Query(ctx, sql, args...)
}
