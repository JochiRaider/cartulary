package revisions_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestChangeSetCeilingRefusesTheCommit_Integration drives the Core 02
// REQ-02-277 ceiling through the production Appender and a BeginTx
// transaction: the count follows the stored before values and the described
// history record sets, a refused commit leaves nothing, a change set at both
// limits or an irreversible one commits, and a rollback is held to the ceiling
// like any other source.
func TestChangeSetCeilingRefusesTheCommit_Integration(t *testing.T) {
	h := storesupport.StartStore(t, "change-set-ceiling")
	actor := authstoretest.SeedActor(t, h.DB, authstoretest.ActorAttributes{Email: "change-set-ceiling@example.test", DisplayName: "Change set ceiling"})
	incident := storesupport.CreateIncidentInStore(t, h.DB, actor, "change-set-ceiling-incident", "IR-CEILING", "Change set ceiling")
	host := uuid.New()
	entitytest.SeedHostRecord(t, h.DB, incident.ID, actor.ID, host, "Ceiling Host", "ceiling-host", "", "")
	appender := revisionsupport.MustComposition(t).Runtime.Appender()
	now := time.Now().UTC().Truncate(time.Microsecond)

	// fill appends to one change set: updates of the host, each naming it
	// alone, then alias creations that each name a fresh record.
	type plan struct {
		source               string
		hostUpdates, aliases int
		creation             bool
	}
	fill := func(t *testing.T, tx pgx.Tx, changeSetID uuid.UUID, p plan) {
		t.Helper()
		snapshot, err := appender.CaptureRecordSnapshotTx(t.Context(), tx, host)
		if err != nil {
			t.Fatal(err)
		}
		sequence := 0
		updates := make([]revisions.AppendRecordMutationParams, 0, p.hostUpdates+1)
		for range p.hostUpdates {
			sequence++
			updates = append(updates, revisions.AppendRecordMutationParams{
				ChangeSetID: changeSetID, SequenceNo: sequence, TargetKind: "record", RecordID: host,
				OperationKind: "update", BeforeSnapshot: &snapshot, AfterSnapshot: &snapshot,
			})
		}
		if p.creation {
			sequence++
			updates = append(updates, revisions.AppendRecordMutationParams{
				ChangeSetID: changeSetID, SequenceNo: sequence, TargetKind: "record", RecordID: host,
				OperationKind: "create", AfterSnapshot: &snapshot,
			})
		}
		if err := appender.AppendRecordMutationsTx(t.Context(), tx, updates); err != nil {
			t.Fatal(err)
		}
		for index := range p.aliases {
			sequence++
			alias := uuid.New()
			value := expectedAliasHistory(alias, incident.ID, uuid.New(), actor.ID, "host", fmt.Sprintf("Ceiling Alias %d", index), now)
			if err := appender.AppendNonRowMutationTx(t.Context(), tx, revisions.AppendNonRowMutationParams{
				ChangeSetID: changeSetID, SequenceNo: sequence, TargetKind: "entity_alias",
				TargetID: "entity_alias:" + alias.String(), OperationKind: "create", AfterValue: value,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	commit := func(t *testing.T, p plan) (uuid.UUID, error) {
		t.Helper()
		tx, err := revisions.BeginTx(t.Context(), h.DB, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		changeSetID, err := appender.AppendChangeSetTx(t.Context(), tx, revisions.AppendChangeSetParams{
			IncidentID: incident.ID, ActorUserID: actor.ID, Source: p.source, CreatedAt: now,
		})
		if err != nil {
			t.Fatal(err)
		}
		fill(t, tx, changeSetID, p)
		return changeSetID, tx.Commit(t.Context())
	}
	committedMutations := func(t *testing.T, changeSetID uuid.UUID) (changeSets, mutations int) {
		t.Helper()
		if err := h.DB.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM change_sets WHERE change_set_id=$1),
       (SELECT count(*) FROM change_set_mutations WHERE change_set_id=$1)`, changeSetID).Scan(&changeSets, &mutations); err != nil {
			t.Fatal(err)
		}
		return changeSets, mutations
	}

	refused := map[string]plan{
		"one mutation above the mutation ceiling": {source: "workbook.bulk_mutations", hostUpdates: revisions.MaxReversibleChangeSetMutations + 1},
		// The host is not among the alias records, so they are all distinct.
		"one record above the record ceiling":   {source: "workbook.bulk_mutations", aliases: revisions.MaxReversibleChangeSetAffectedRecords + 1},
		"a rollback above the mutation ceiling": {source: "rollback", hostUpdates: revisions.MaxReversibleChangeSetMutations + 1},
	}
	for name, p := range refused {
		t.Run("refused: "+name, func(t *testing.T) {
			changeSetID, err := commit(t, p)
			if !errors.Is(err, revisions.ErrReversibleChangeSetLimitExceeded) {
				t.Fatalf("commit = %v", err)
			}
			if changeSets, mutations := committedMutations(t, changeSetID); changeSets != 0 || mutations != 0 {
				t.Fatalf("a refused commit left %d change sets and %d mutations", changeSets, mutations)
			}
		})
	}
	committed := map[string]plan{
		// 4,999 alias records and the host are 5,000 records in 20,000 mutations.
		"at both ceilings": {
			source:      "workbook.bulk_mutations",
			hostUpdates: revisions.MaxReversibleChangeSetMutations - revisions.MaxReversibleChangeSetAffectedRecords + 1,
			aliases:     revisions.MaxReversibleChangeSetAffectedRecords - 1,
		},
		"irreversible through a creation": {source: "workbook.bulk_mutations", hostUpdates: revisions.MaxReversibleChangeSetMutations + 1, creation: true},
	}
	for name, p := range committed {
		t.Run("committed: "+name, func(t *testing.T) {
			changeSetID, err := commit(t, p)
			if err != nil {
				t.Fatalf("commit = %v", err)
			}
			want := p.hostUpdates + p.aliases
			if p.creation {
				want++
			}
			if changeSets, mutations := committedMutations(t, changeSetID); changeSets != 1 || mutations != want {
				t.Fatalf("committed %d change sets and %d mutations; want 1 and %d", changeSets, mutations, want)
			}
		})
	}
}
