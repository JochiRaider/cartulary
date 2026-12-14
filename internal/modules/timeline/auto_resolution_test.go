package timeline

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/timeline/sourcerepository"
)

// changingAliasesEntityPort serves each entity type's eligible aliases as they
// stand before the reference lock wait on its first read, and as a concurrent
// writer has left them on every later read.
type changingAliasesEntityPort struct {
	EntityPort
	reads         map[string]int
	before, after map[string][]EntityAlias
}

func (port *changingAliasesEntityPort) ListEligibleAliasesTx(_ context.Context, _ pgx.Tx, _ uuid.UUID, entityType string) ([]EntityAlias, error) {
	port.reads[entityType]++
	if port.reads[entityType] == 1 {
		return port.before[entityType], nil
	}
	return port.after[entityType], nil
}

// protectedEnvelopesRecordPort records each set of envelopes the preparation
// protects.
type protectedEnvelopesRecordPort struct {
	RecordPort
	envelopes map[uuid.UUID]sourcerepository.Envelope
	locked    [][]uuid.UUID
}

func (port *protectedEnvelopesRecordPort) LoadEnvelopesTx(_ context.Context, _ pgx.Tx, ids []uuid.UUID, _ bool) (map[uuid.UUID]sourcerepository.Envelope, error) {
	return port.pick(ids), nil
}

func (port *protectedEnvelopesRecordPort) LoadEnvelopesForNoKeyUpdateTx(_ context.Context, _ pgx.Tx, ids []uuid.UUID) (map[uuid.UUID]sourcerepository.Envelope, error) {
	port.locked = append(port.locked, slices.Clone(ids))
	return port.pick(ids), nil
}

func (port *protectedEnvelopesRecordPort) pick(ids []uuid.UUID) map[uuid.UUID]sourcerepository.Envelope {
	found := make(map[uuid.UUID]sourcerepository.Envelope, len(ids))
	for _, id := range ids {
		if envelope, present := port.envelopes[id]; present {
			found[id] = envelope
		}
	}
	return found
}

// A request reads each entity type's eligible aliases once to freeze every
// token's candidate and once more after its reference envelopes are protected,
// however many rows and tokens it carries (REQ-03-277).
func TestAutoResolutionPreparationReadsAliasesOncePerEntityType(t *testing.T) {
	for _, rowCount := range []int{2, 40} {
		t.Run(fmt.Sprintf("%d rows", rowCount), func(t *testing.T) {
			incidentID := uuid.New()
			deletedAt := time.Now()
			records := &protectedEnvelopesRecordPort{envelopes: map[uuid.UUID]sourcerepository.Envelope{}}
			record := func(recordType string, deleted *time.Time) uuid.UUID {
				id := uuid.New()
				records.envelopes[id] = sourcerepository.Envelope{RecordID: id, IncidentID: incidentID, RecordType: recordType, DeletedAt: deleted}
				return id
			}
			hosts, identities := make([]uuid.UUID, rowCount), make([]uuid.UUID, rowCount)
			var hostAliases, identityAliases []EntityAlias
			rows := make([]referenceRow, rowCount)
			for index := range rowCount {
				hosts[index], identities[index] = record("host", nil), record("identity", nil)
				hostAliases = append(hostAliases, EntityAlias{RecordID: hosts[index], RawText: fmt.Sprintf("host-%d", index)})
				identityAliases = append(identityAliases, EntityAlias{RecordID: identities[index], RawText: fmt.Sprintf("user-%d@example.test", index)})
				rows[index].changes = []PatchChange{
					{FieldKey: "timeline.host_refs", ActionPayload: &CollectionActionPayload{Actions: []CollectionAction{{Op: "add_token", RawText: fmt.Sprintf("Host-%d", index)}}}},
					{FieldKey: "timeline.identity_refs", ActionPayload: &CollectionActionPayload{Actions: []CollectionAction{{Op: "add_token", RawText: fmt.Sprintf("USER-%d@example.test", index)}}}},
				}
			}
			// Several aliases on one record are one candidate.
			hostAliases = append(hostAliases, EntityAlias{RecordID: hosts[0], RawText: "HOST-0"})
			shared, sharedToo, renamed, replacement, deleted, laterUnique := record("host", nil), record("host", nil), record("host", nil), record("host", nil), record("host", &deletedAt), record("host", nil)
			before := append(slices.Clone(hostAliases),
				EntityAlias{RecordID: shared, RawText: "shared"}, EntityAlias{RecordID: sharedToo, RawText: "shared"},
				EntityAlias{RecordID: renamed, RawText: "renamed"}, EntityAlias{RecordID: deleted, RawText: "deleted"},
				EntityAlias{RecordID: laterUnique, RawText: "later-unique"}, EntityAlias{RecordID: shared, RawText: "later-unique"})
			// During the wait the renamed alias moves to another host and the
			// later-unique text loses its competing alias.
			after := append(slices.Clone(hostAliases),
				EntityAlias{RecordID: shared, RawText: "shared"}, EntityAlias{RecordID: sharedToo, RawText: "shared"},
				EntityAlias{RecordID: replacement, RawText: "renamed"}, EntityAlias{RecordID: deleted, RawText: "deleted"},
				EntityAlias{RecordID: laterUnique, RawText: "later-unique"})
			unresolved := []string{"Shared", "nobody", "Host-0?", "maybe host-1", "Renamed", "Deleted", "Later-Unique"}
			for _, token := range unresolved {
				rows[0].changes[0].ActionPayload.Actions = append(rows[0].changes[0].ActionPayload.Actions, CollectionAction{Op: "add_token", RawText: token})
			}
			entities := &changingAliasesEntityPort{
				reads:  map[string]int{},
				before: map[string][]EntityAlias{"host": before, "identity": identityAliases},
				after:  map[string][]EntityAlias{"host": after, "identity": identityAliases},
			}
			s := &store{recordStore: records, entityStore: entities}
			plan := &referencePreparation{}
			if err := s.prepareReferencesTx(t.Context(), nil, incidentID, rows, referenceScopeBatch, true, plan); err != nil {
				t.Fatal(err)
			}
			if entities.reads["host"] != 2 || entities.reads["identity"] != 2 {
				t.Fatalf("eligible alias reads = %v, want 2 for each entity type", entities.reads)
			}
			if len(records.locked) != 1 {
				t.Fatalf("reference envelope sets protected = %d, want 1", len(records.locked))
			}
			for _, id := range append(slices.Concat(hosts, identities), renamed, deleted) {
				if !slices.Contains(records.locked[0], id) {
					t.Fatalf("initially matched target %s was not protected before confirmation", id)
				}
			}
			for _, id := range []uuid.UUID{shared, sharedToo, laterUnique, replacement} {
				if slices.Contains(records.locked[0], id) {
					t.Fatalf("unmatched or replacement host %s was protected", id)
				}
			}
			for index := range rowCount {
				for _, check := range []struct {
					field, token string
					want         uuid.UUID
				}{
					{"timeline.host_refs", fmt.Sprintf("Host-%d", index), hosts[index]},
					{"timeline.identity_refs", fmt.Sprintf("USER-%d@example.test", index), identities[index]},
				} {
					match, err := preparedAutoResolutionMatch(check.field, check.token, plan.auto)
					if err != nil || match == nil || match.RecordID != check.want {
						t.Fatalf("%s %q = %v, %v; want %s", check.field, check.token, match, err, check.want)
					}
				}
			}
			for _, token := range unresolved {
				if match, err := preparedAutoResolutionMatch("timeline.host_refs", token, plan.auto); err != nil || match != nil {
					t.Fatalf("host %q = %v, %v; want unresolved", token, match, err)
				}
			}

			// A retried attempt keeps the frozen decisions: it rereads once more
			// and the token that became unique during the wait stays unresolved.
			if err := s.prepareReferencesTx(t.Context(), nil, incidentID, rows, referenceScopeBatch, true, plan); err != nil {
				t.Fatal(err)
			}
			if entities.reads["host"] != 3 || entities.reads["identity"] != 3 {
				t.Fatalf("eligible alias reads after a retried attempt = %v, want 3 for each entity type", entities.reads)
			}
			if match, err := preparedAutoResolutionMatch("timeline.host_refs", "Later-Unique", plan.auto); err != nil || match != nil {
				t.Fatalf("token unique only after the wait = %v, %v; want unresolved", match, err)
			}
		})
	}
}
