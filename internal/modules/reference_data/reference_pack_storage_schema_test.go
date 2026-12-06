package reference_data_test

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/contractadmission"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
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

	// The stored kind constraint admits the operation-input kinds and the two
	// kinds that carry their own input contract, and nothing else. The rejected
	// insert aborts the transaction, so it runs last.
	t.Run("operation kinds equal the kinds the owner writes", func(t *testing.T) {
		var definition string
		var enforced bool
		if err := db.QueryRow(ctx, `SELECT pg_catalog.pg_get_constraintdef(oid), convalidated AND conenforced FROM pg_catalog.pg_constraint WHERE conrelid='public.reference_pack_operations'::regclass AND conname='rp_operations_ck1'`).Scan(&definition, &enforced); err != nil || !enforced {
			t.Fatal("operation kind constraint must be validated and enforced", enforced, err)
		}
		var stored []string
		for _, match := range regexp.MustCompile(`'([a-z_]+)'::text`).FindAllStringSubmatch(definition, -1) {
			stored = append(stored, match[1])
		}
		written := append(packformat.OperationInputKinds(), "reconcile", "portable_retention")
		slices.Sort(stored)
		slices.Sort(written)
		if !slices.Equal(stored, written) {
			t.Fatalf("stored operation kinds = %v, written kinds = %v (%s)", stored, written, definition)
		}
		_, err := db.Exec(ctx, `INSERT INTO public.reference_pack_operations(operation_id,kind,actor_kind,admitted_at,frozen_input) VALUES(gen_random_uuid(),'renewal','system',now(),'\x7b7d')`)
		var rejected *pgconn.PgError
		if !errors.As(err, &rejected) || rejected.Code != "23514" || rejected.ConstraintName != "rp_operations_ck1" {
			t.Fatalf("an undefined operation kind must fail the kind constraint, got %v", err)
		}
	})
}
