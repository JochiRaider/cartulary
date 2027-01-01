package reference_data_test

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/gen/contractreferencepacks"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/contractadmission"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestReferencePackStorageReferenceHeadSchemaContract_Integration(t *testing.T) {
	harness := pgtest.Start(t)
	db := harness.BeginRollbackDBT(t, "reference-pack-storage-reference-head")
	ctx := context.Background()
	if _, err := db.Exec(ctx, `SET LOCAL ROLE cartulary_recovery`); err != nil {
		t.Fatal(err)
	}
	var reference, path int
	if err := db.QueryRow(ctx, `SELECT count(*) FILTER(WHERE column_name='storage_ref'), count(*) FILTER(WHERE column_name IN ('storage_path','bundle_storage_path')) FROM information_schema.columns WHERE table_schema='public' AND table_name='reference_pack_objects'`).Scan(&reference, &path); err != nil || reference != 1 || path != 0 {
		t.Fatal("immutable storage must retain opaque references", reference, path, err)
	}
	if err := contractadmission.Validate(ctx, db); err != nil {
		t.Fatal("fresh admission", err)
	}

	// Each closed list that a CHECK constraint stores equals the contract list
	// it mirrors.
	t.Run("stored value lists equal their contract lists", func(t *testing.T) {
		for _, tc := range []struct {
			table, constraint string
			contract          []string
		}{
			{"reference_pack_events", "rp_events_ck2", contractValues(t, "attestation.v1.schema.json", "properties", "event_kind")},
			{"reference_pack_operations", "rp_operations_ck2", contractValues(t, "attestation.v1.schema.json", "properties", "actor_kind")},
			{"reference_pack_candidates", "rp_candidates_ck1", contractValues(t, "attestation.v1.schema.json", "properties", "distribution_kind")},
			{"reference_pack_candidates", "rp_candidates_ck2", contractValues(t, "administrative_version.v2.schema.json", "properties", "health")},
			{"reference_pack_candidates", "rp_candidates_ck3", contractValues(t, "administrative_version.v2.schema.json", "properties", "missing_reason")},
			{"reference_pack_attempts", "rp_attempts_ck1", append(contractValues(t, "attempt_result.v1.schema.json", "oneOf", 0, "properties", "outcome"), contractValues(t, "attempt_result.v1.schema.json", "oneOf", 1, "properties", "outcome")...)},
		} {
			stored := storedValues(t, db, tc.table, tc.constraint)
			slices.Sort(tc.contract)
			if !slices.Equal(stored, tc.contract) {
				t.Fatalf("%s stores %v, the contract defines %v", tc.constraint, stored, tc.contract)
			}
		}
	})

	// No contract lists the owners of an object reference. The owner writes a
	// reference for a version, an envelope and an operation.
	t.Run("object reference owners equal the kinds the owner writes", func(t *testing.T) {
		written := []string{"envelope", "operation", "version"}
		if stored := storedValues(t, db, "reference_pack_object_refs", "rp_object_refs_ck1"); !slices.Equal(stored, written) {
			t.Fatalf("stored owner kinds = %v, written kinds = %v", stored, written)
		}
	})

	// The stored kind constraint admits the operation-input kinds and the two
	// kinds that carry their own input contract, and nothing else. The rejected
	// insert aborts the transaction, so it runs last.
	t.Run("operation kinds equal the kinds the owner writes", func(t *testing.T) {
		// The contract lists the kinds that carry an operation input; reconcile
		// and portable_retention carry their own input contracts.
		written := append(contractValues(t, "operation_input.v4.schema.json", "properties", "kind"), "reconcile", "portable_retention")
		slices.Sort(written)
		if stored := storedValues(t, db, "reference_pack_operations", "rp_operations_ck1"); !slices.Equal(stored, written) {
			t.Fatalf("stored operation kinds = %v, written kinds = %v", stored, written)
		}
		_, err := db.Exec(ctx, `INSERT INTO public.reference_pack_operations(operation_id,kind,actor_kind,admitted_at,frozen_input) VALUES(gen_random_uuid(),'renewal','system',now(),'\x7b7d')`)
		var rejected *pgconn.PgError
		if !errors.As(err, &rejected) || rejected.Code != "23514" || rejected.ConstraintName != "rp_operations_ck1" {
			t.Fatalf("an undefined operation kind must fail the kind constraint, got %v", err)
		}
	})
}

// The probe copies the stored checks without the foreign keys, so the bound is
// tested without records that an importer made.
func TestReferencePackGenericIndexStorageBound_Integration(t *testing.T) {
	ctx := t.Context()
	db := pgtest.Start(t).BeginRollbackDBT(t, "reference-pack-generic-index-bound")
	if _, err := db.Exec(ctx, `CREATE TEMPORARY TABLE generic_index_bound_probe (LIKE public.reference_pack_indexes INCLUDING CONSTRAINTS) ON COMMIT DROP`); err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{0, 1, 1048577, 4194303, 4194304} {
		attempt, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		_, err = attempt.Exec(ctx, `INSERT INTO generic_index_bound_probe (index_id, entry_kind, entry_id, canonical_item)
VALUES ('00000000-0000-0000-0000-000000000001', 'object', 'object:1', decode(repeat('78', $1), 'hex'))`, size)
		if rollbackErr := attempt.Rollback(ctx); rollbackErr != nil {
			t.Fatal(rollbackErr)
		}
		if size >= 1 && size <= 4194303 {
			if err != nil {
				t.Fatalf("an item of %d bytes was refused: %v", size, err)
			}
			continue
		}
		var rejected *pgconn.PgError
		if !errors.As(err, &rejected) || rejected.ConstraintName != "rp_indexes_ck3" {
			t.Fatalf("an item of %d bytes: got %v, want a refusal by rp_indexes_ck3", size, err)
		}
	}
}

// storedValues returns, sorted, the closed list of strings that one CHECK
// constraint admits. The constraint must be validated and enforced.
func storedValues(t *testing.T, db *pgtest.RollbackDB, table, constraint string) []string {
	t.Helper()
	var definition string
	var enforced bool
	if err := db.QueryRow(context.Background(), `SELECT pg_catalog.pg_get_constraintdef(oid), convalidated AND conenforced FROM pg_catalog.pg_constraint WHERE conrelid=('public.'||$1)::regclass AND conname=$2`, table, constraint).Scan(&definition, &enforced); err != nil || !enforced {
		t.Fatal("a stored value list must be validated and enforced", constraint, enforced, err)
	}
	var stored []string
	for _, match := range regexp.MustCompile(`'([a-z_]+)'::text`).FindAllStringSubmatch(definition, -1) {
		stored = append(stored, match[1])
	}
	if len(stored) == 0 {
		t.Fatal("constraint stores no closed list", constraint, definition)
	}
	slices.Sort(stored)
	return stored
}

// contractValues returns the strings that one member of a compiled pack
// contract admits: its enum without null, or its constant. The path names
// object members and array positions from the schema root.
func contractValues(t *testing.T, name string, path ...any) []string {
	t.Helper()
	var node any
	for _, artifact := range contractreferencepacks.Artifacts {
		if artifact.Path == "contracts/reference-packs/"+name {
			if err := json.Unmarshal([]byte(artifact.JSON), &node); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, step := range path {
		switch step := step.(type) {
		case string:
			object, _ := node.(map[string]any)
			node = object[step]
		case int:
			array, _ := node.([]any)
			if step >= len(array) {
				t.Fatal("contract path leaves the schema", name, path)
			}
			node = array[step]
		}
	}
	member, ok := node.(map[string]any)
	if !ok {
		t.Fatal("contract member not found", name, path)
	}
	values := []string{}
	if constant, ok := member["const"].(string); ok {
		values = append(values, constant)
	}
	enum, _ := member["enum"].([]any)
	for _, value := range enum {
		if value, ok := value.(string); ok {
			values = append(values, value)
		}
	}
	if len(values) == 0 {
		t.Fatal("contract member defines no closed list", name, path)
	}
	return values
}
