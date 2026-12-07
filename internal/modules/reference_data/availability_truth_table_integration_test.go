package reference_data

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// availabilityRow is one recorded candidate condition and the verdict that each
// site asking "can this version be read" gives for it. The sites are the
// consumer read gate, the invalidation entry point, the integrity scan, the
// first-loss flag of a failed verification, and readiness.
type availabilityRow struct {
	name                         string
	health, failure, missing     string // an empty failure or missing reason is NULL
	removed, noEnvelope, noIndex bool

	// gate is the consumer read gate on a set that no owner pins, and
	// gatePinned the same gate on a pinned set.
	gate, gatePinned bool
	// entry is the invalidation entry point: "checked" when it reads the
	// retained bytes, "skipped" when the recorded condition already settles
	// the version, and "absent" when it finds no verified candidate.
	entry string
	// scanned reports whether the integrity scan visits the version while a
	// pinned set holds it.
	scanned bool
	// flagged is the first-loss flag of a reverification that finds retained
	// bytes gone: "flagged", "unflagged", or the reason admission refuses.
	flagged string
	// readyPinned and readyCurrent are readiness while a pinned set, or the
	// current set, holds the version.
	readyPinned, readyCurrent bool
}

// The schema admits every row below. The owner's writers do not produce the
// staged, envelope-less and index-less rows for a version that a set holds;
// they are here because each site decides them by its own expression.
var availabilityRows = []availabilityRow{
	{name: "verified", health: "verified_available",
		gate: true, gatePinned: true, entry: "checked", scanned: true, flagged: "flagged", readyPinned: true, readyCurrent: true},
	{name: "verified with an earlier failure code", health: "verified_available", failure: "metadata_expired",
		gate: true, gatePinned: true, entry: "checked", scanned: true, flagged: "flagged", readyPinned: true, readyCurrent: true},
	{name: "failed on expired metadata", health: "failed", failure: "metadata_expired",
		gate: false, gatePinned: true, entry: "checked", scanned: true, flagged: "flagged", readyPinned: true, readyCurrent: false},
	{name: "failed on content", health: "failed", failure: "checksum_mismatch",
		gate: false, gatePinned: false, entry: "skipped", scanned: false, flagged: "unflagged", readyPinned: false, readyCurrent: false},
	{name: "failed without a code", health: "failed",
		gate: false, gatePinned: false, entry: "skipped", scanned: false, flagged: "unflagged", readyPinned: false, readyCurrent: false},
	{name: "staged", health: "staged",
		gate: false, gatePinned: false, entry: "skipped", scanned: false, flagged: "unflagged", readyPinned: false, readyCurrent: false},
	{name: "missing after storage loss", health: "missing", failure: "payload_missing", missing: "storage_loss",
		gate: false, gatePinned: false, entry: "skipped", scanned: false, flagged: "unflagged", readyPinned: false, readyCurrent: false},
	{name: "removed", health: "missing", missing: "administrative_removal", removed: true,
		gate: false, gatePinned: false, entry: "skipped", scanned: false, flagged: "removed", readyPinned: false, readyCurrent: false},
	{name: "verified without an envelope", health: "verified_available", noEnvelope: true,
		gate: true, gatePinned: true, entry: "absent", scanned: false, flagged: "no_successful_verification", readyPinned: false, readyCurrent: false},
	{name: "verified without an index", health: "verified_available", noIndex: true,
		gate: false, gatePinned: false, entry: "checked", scanned: true, flagged: "flagged", readyPinned: false, readyCurrent: false},
}

// openRecordingStorage records which retained objects are opened.
type openRecordingStorage struct {
	ArtifactStorage
	mu     *sync.Mutex
	opened map[string]int
}

func (s openRecordingStorage) OpenPublished(ctx context.Context, ref StorageRef) (ContainerReader, int64, error) {
	s.mu.Lock()
	s.opened[ref.String()]++
	s.mu.Unlock()
	return s.ArtifactStorage.OpenPublished(ctx, ref)
}

// testAvailabilityTruthTable records, for every candidate condition, what each
// availability site decides. The version must be published and intact, and set
// must be a retained set that holds it and is neither current nor pinned. The
// operation owns the pin the table creates.
func testAvailabilityTruthTable(t *testing.T, pool *pgxpool.Pool, c *verificationService, storage *coordinatorMemoryStorage, key, version, set string, operation uuid.UUID, at time.Time) {
	ctx := context.Background()
	var envelope *string
	var index *uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT current_envelope_id,current_index_id FROM reference_pack_candidates WHERE pack_key=$1 AND pack_version=$2`, key, version).Scan(&envelope, &index); err != nil || envelope == nil || index == nil {
		t.Fatal("the fixture version must hold an envelope and an index", err)
	}
	var base string
	if err := pool.QueryRow(ctx, `SELECT pack_set_id FROM reference_pack_current_set WHERE singleton`).Scan(&base); err != nil || base == set {
		t.Fatal("the fixture set must not be current", err)
	}
	var manifest string
	if err := pool.QueryRow(ctx, `SELECT o.storage_ref FROM reference_pack_object_refs r JOIN reference_pack_objects o USING(object_id) WHERE r.owner_kind='version' AND r.owner_id=$1 AND r.logical_path='manifest.json'`, versionObjectID(key, version)).Scan(&manifest); err != nil {
		t.Fatal(err)
	}
	// The SQL derivation of the version object identifier equals the Go one.
	var derived string
	if err := pool.QueryRow(ctx, `SELECT `+versionObjectIDSQL+` FROM reference_pack_candidates c WHERE c.pack_key=$1 AND c.pack_version=$2`, key, version).Scan(&derived); err != nil || derived != versionObjectID(key, version) {
		t.Fatal("the SQL and Go derivations of the version object identifier differ", derived, err)
	}
	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	nullable := func(value string) *string {
		if value == "" {
			return nil
		}
		return &value
	}
	apply := func(t *testing.T, row availabilityRow) {
		t.Helper()
		rowEnvelope, rowIndex := envelope, index
		if row.noEnvelope {
			rowEnvelope = nil
		}
		if row.noIndex {
			rowIndex = nil
		}
		exec(t, `UPDATE reference_pack_candidates SET health=$3,last_failure_code=$4,missing_reason=$5,removed=$6,administratively_disabled=false,current_envelope_id=$7,current_index_id=$8 WHERE pack_key=$1 AND pack_version=$2`,
			key, version, row.health, nullable(row.failure), nullable(row.missing), row.removed, rowEnvelope, rowIndex)
	}
	// retain makes the set pinned, current, both or neither.
	retain := func(t *testing.T, pinned, current bool) {
		t.Helper()
		exec(t, `DELETE FROM reference_pack_pins WHERE owner_kind='availability_table'`)
		if pinned {
			exec(t, `INSERT INTO reference_pack_pins(owner_kind,owner_id,pack_set_id,operation_id) VALUES('availability_table','row',$1,$2)`, set, operation)
		}
		selected := base
		if current {
			selected = set
		}
		exec(t, `UPDATE reference_pack_current_set SET pack_set_id=$1,revision=revision+1`, selected)
	}
	gate := func(t *testing.T) bool {
		t.Helper()
		_, _, err := observingRepository(pool, storage).Member(ctx, set, key)
		var unavailable *ConsumerError
		if err != nil && (!errors.As(err, &unavailable) || unavailable.Code != "pack_unavailable") {
			t.Fatal(err)
		}
		return err == nil
	}
	integrity := func(t *testing.T) (*integrityService, openRecordingStorage) {
		t.Helper()
		recording := openRecordingStorage{ArtifactStorage: storage, mu: &sync.Mutex{}, opened: map[string]int{}}
		service, err := newIntegrityService(pool, recording, func() time.Time { return at }, integrityOptions{Finalizer: newBaseTestFinalizer(t), Limits: DefaultLimits()})
		if err != nil {
			t.Fatal(err)
		}
		return service, recording
	}
	entry := func(t *testing.T) string {
		t.Helper()
		service, recording := integrity(t)
		err := service.InvalidateUnavailablePack(ctx, key, version)
		switch {
		case errors.Is(err, errNotFound):
			return "absent"
		case err != nil:
			t.Fatal(err)
		case recording.opened[manifest] > 0:
			return "checked"
		}
		return "skipped"
	}
	scanned := func(t *testing.T) bool {
		t.Helper()
		service, recording := integrity(t)
		if err := service.scanRetainedVersions(ctx); err != nil {
			t.Fatal(err)
		}
		return recording.opened[manifest] > 0
	}
	ready := func(t *testing.T) bool {
		t.Helper()
		err := CheckReadyState(ctx, pool)
		if err != nil && err.Error() != "reference pack: required content unavailable" {
			t.Fatal(err)
		}
		return err == nil
	}
	// flagged runs one reverification that finds the manifest gone and reads
	// the first-loss flag of its attempt member.
	flagged := func(t *testing.T) string {
		t.Helper()
		retained := storage.objects[manifest]
		delete(storage.objects, manifest)
		defer func() { storage.objects[manifest] = retained }()
		admission := operationAdmission{ID: uuid.New(), Kind: "reverify", ActorKind: "system", At: at, Keys: []string{key}, Version: version, ClockTrusted: true, TimeoutSeconds: 1800}
		// commit runs one step in its own transaction, as the coordinator does.
		commit := func(step func(pgx.Tx) error) error {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			if err := step(tx); err != nil {
				return err
			}
			return tx.Commit(ctx)
		}
		if err := commit(func(tx pgx.Tx) error { _, err := admitOperationTx(ctx, tx, admission); return err }); err != nil {
			var rejected *OperationRejection
			if !errors.As(err, &rejected) {
				t.Fatal(err)
			}
			return rejected.Reason
		}
		var attempt executionAttempt
		if err := commit(func(tx pgx.Tx) (err error) { attempt, err = beginAttemptTx(ctx, tx, admission.ID, at); return err }); err != nil {
			t.Fatal(err)
		}
		for ordinal := int64(1); ordinal <= attempt.Count; ordinal++ {
			member, err := c.frozenMember(ctx, attempt, ordinal)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.prepareMember(ctx, attempt, member); err != nil {
				t.Fatal(err)
			}
		}
		if err := commit(func(tx pgx.Tx) error { return publishAttemptTx(ctx, tx, attempt, attempt.Start.Add(time.Second)) }); err != nil {
			t.Fatal(err)
		}
		var code *string
		var invalidated bool
		if err := pool.QueryRow(ctx, `SELECT failure_code,invalidated_content FROM reference_pack_attempt_members WHERE attempt_id=$1`, attempt.ID).Scan(&code, &invalidated); err != nil || code == nil || *code != "payload_missing" {
			t.Fatal("the reverification must fail on the lost manifest", code, err)
		}
		if invalidated {
			return "flagged"
		}
		return "unflagged"
	}

	// Membership is its own input: the scan and readiness consider a version
	// only while the current set or a pinned set holds it.
	t.Run("membership", func(t *testing.T) {
		apply(t, availabilityRows[0])
		retain(t, false, false)
		if scanned(t) || !ready(t) {
			t.Fatal("a version that no current or pinned set holds was scanned or blocked readiness")
		}
		retain(t, false, true)
		if !scanned(t) || !ready(t) {
			t.Fatal("a healthy member of the current set was not scanned or blocked readiness")
		}
		apply(t, availabilityRows[3])
		retain(t, false, false)
		if scanned(t) || !ready(t) {
			t.Fatal("a failed version that no current or pinned set holds was scanned or blocked readiness")
		}
	})
	for _, row := range availabilityRows {
		t.Run(row.name, func(t *testing.T) {
			got := row
			apply(t, row)
			retain(t, true, false)
			got.gatePinned, got.entry, got.scanned, got.readyPinned = gate(t), entry(t), scanned(t), ready(t)
			retain(t, false, true)
			got.gate, got.readyCurrent = gate(t), ready(t)
			retain(t, false, false)
			got.flagged = flagged(t)
			if got != row {
				t.Fatalf("availability verdicts changed:\n got %+v\nwant %+v", got, row)
			}
		})
	}
	retain(t, false, false)
	apply(t, availabilityRows[0])
}
