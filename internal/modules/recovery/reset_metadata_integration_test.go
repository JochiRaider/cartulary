package recovery_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/testutil/referencetest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestVerificationResetPreservesMigrationIdentity_Integration(t *testing.T) {
	ctx := context.Background()
	targetDB := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "recovery-reset-metadata")
	admin, err := pgtest.OpenPurposeDatabase(t.Context(), targetDB.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	recoveryDSN, err := targetDB.DSNForPurpose(postgres.PurposeRecovery)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := postgres.Setup(ctx, postgres.Settings{BindingKind: "managed_service", DSN: recoveryDSN, Purpose: postgres.PurposeRecovery, ExpectedRole: "cartulary_recovery"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := recovery.RebuildPostgresDerivedState(ctx, nil, "unknown.algorithm"); !errors.Is(err, recovery.ErrUnsupportedPostgresRebuild) {
		t.Fatalf("unknown rebuild reached database: %v", err)
	}
	rebuildTx, err := pool.Pool().Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, algorithm := range []string{"entities.restore_active_identifier_claims.v1", "indicators.restore_active_identities.v1", "parties.restore_active_key_claims.v1"} {
		if err := recovery.RebuildPostgresDerivedState(ctx, rebuildTx, algorithm); err != nil {
			t.Fatal(err)
		}
	}
	if err := rebuildTx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	objects, err := objectstore.NewFilesystemStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	packs, err := referenceassembly.NewRecoveryStorage(t.TempDir(), t.TempDir(), referencetest.DefaultLimits(), referencetest.Lifetime(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(packs.Close)
	target := recovery.RestoreTarget{Postgres: pool.Pool(), ObjectStore: objects, ReferencePacks: packs, ExportOutputs: testExportOutputs(t)}
	catalog := currentStateCatalog(t)
	extensions := testExtensionBackupCatalog(t)
	admission, err := recoveryassembly.AcquireTargetServingAdmission(ctx, pool, 5*time.Second, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		settle, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = admission.Release(settle)
	})
	generation := uuid.New()
	bindings := recovery.TargetBindingDigests{DatabaseSHA256: strings.Repeat("1", 64), ObjectStoreSHA256: strings.Repeat("2", 64), ReferencePackStorageSHA256: strings.Repeat("3", 64), ExportOutputsSHA256: strings.Repeat("4", 64)}
	if err := recovery.ResetRestoreVerificationTarget(ctx, admission, target, generation, bindings, extensions, catalog); err != nil {
		t.Fatal(err)
	}

	// The Recovery role issues the target marker once, never changes its
	// generation, and replaces it only while the stored marker is the one it
	// read. Reset preserves the marker, the portable journal and the operator
	// recovery journal.
	if _, err := recovery.ReadTargetMarker(ctx, pool.Pool()); !errors.Is(err, recovery.ErrTargetMarkerNotIssued) {
		t.Fatalf("unissued target marker: %v", err)
	}
	issued := recovery.TargetMarker{GenerationID: generation, Body: []byte(`{"marker":1}`)}
	renewed := recovery.TargetMarker{GenerationID: generation, Body: []byte(`{"marker":2}`)}
	for _, step := range []struct {
		name           string
		previous, next recovery.TargetMarker
		want           error
	}{
		{"issue", recovery.TargetMarker{}, issued, nil},
		{"issue again", recovery.TargetMarker{}, recovery.TargetMarker{GenerationID: uuid.New(), Body: issued.Body}, recovery.ErrTargetMarkerConflict},
		{"renew", issued, renewed, nil},
		{"renew from a stale read", issued, recovery.TargetMarker{GenerationID: generation, Body: []byte(`{"marker":3}`)}, recovery.ErrTargetMarkerConflict},
		{"change generation", renewed, recovery.TargetMarker{GenerationID: uuid.New(), Body: renewed.Body}, recovery.ErrTargetMarkerConflict},
	} {
		if err := recovery.PublishTargetMarker(ctx, pool.Pool(), step.previous, step.next); !errors.Is(err, step.want) {
			t.Fatalf("%s target marker: %v, want %v", step.name, err, step.want)
		}
	}
	key, err := recovery.ParseRecoveryEncryptionKey(RecoveryMasterKey)
	if err != nil {
		t.Fatal(err)
	}
	portableJournal, err := recoveryassembly.NewPortableRestoreJournal(pool.Pool(), func() (recovery.RecoveryEncryptionKey, error) { return key, nil })
	if err != nil {
		t.Fatal(err)
	}
	portableOperation := uuid.New()
	portableIntent, err := recovery.EncryptOperatorRecoveryJournalPayload(key, uuid.NewString(), "cartulary.portable_restore_intent.v1:"+portableOperation.String()+":intent", []byte(`{"record":"intent"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := portableJournal.AppendIntent(ctx, portableOperation, portableIntent); err != nil {
		t.Fatalf("append portable intent as the Recovery role: %v", err)
	}
	// The operator recovery journal is deployment-local, and the Recovery
	// role only appends to it (Core 01 REQ-01-596, Core 04 REQ-04-113).
	journalOperation := uuid.New()
	journalRecord, err := recovery.EncryptOperatorRecoveryJournalPayload(key, uuid.NewString(), "reset-journal:"+journalOperation.String(), []byte(`{"record":"journal"}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Pool().Exec(ctx, `INSERT INTO operator_recovery_journal (operation_id, operation, result, envelope_schema_id, encryption_mode, key_fingerprint_sha256, payload_sha256, operator_recovery_journal_id, sealed_payload)
VALUES ($1, 'restore_verify_latest', 'started', $2, $3, $4, $5, $6, $7)`, journalOperation, journalRecord.SchemaID, journalRecord.EncryptionMode, journalRecord.KeyFingerprintSHA256, journalRecord.PayloadSHA256, journalRecord.RecordID, journalRecord.SealedPayload); err != nil {
		t.Fatalf("append operator journal as the Recovery role: %v", err)
	}
	requireTargetLocalState := func() {
		t.Helper()
		if marker, err := recovery.ReadTargetMarker(ctx, pool.Pool()); err != nil || marker.GenerationID != generation || string(marker.Body) != string(renewed.Body) {
			t.Fatalf("target marker after reset: %+v, %v", marker, err)
		}
		if stored, err := portableJournal.ReadRecord(ctx, portableOperation, application.PortableRecordIntent); err != nil || stored.RecordID != portableIntent.RecordID || string(stored.SealedPayload) != string(portableIntent.SealedPayload) {
			t.Fatalf("portable intent after reset: %+v, %v", stored, err)
		}
		var journaled int
		if err := pool.Pool().QueryRow(ctx, `SELECT count(*) FROM operator_recovery_journal WHERE operation_id = $1 AND result = 'started' AND sealed_payload = $2`, journalOperation, journalRecord.SealedPayload).Scan(&journaled); err != nil || journaled != 1 {
			t.Fatalf("operator journal after reset: %d rows, %v", journaled, err)
		}
	}
	if err := recovery.ResetRestoreVerificationTarget(ctx, admission, target, generation, bindings, extensions, catalog); err != nil {
		t.Fatal(err)
	}
	requireTargetLocalState()
	// The Recovery role cannot rewrite or erase journal rows.
	for name, statement := range map[string]string{
		"update":   `UPDATE operator_recovery_journal SET result = 'failed'`,
		"delete":   `DELETE FROM operator_recovery_journal`,
		"truncate": `TRUNCATE operator_recovery_journal`,
	} {
		var refused *pgconn.PgError
		if _, err := pool.Pool().Exec(ctx, statement); !errors.As(err, &refused) || refused.Code != "42501" {
			t.Errorf("Recovery role %s of the operator journal: %v; want insufficient privilege", name, err)
		}
	}

	var ledgerBefore, lineageBefore int
	if err := admin.QueryRow(`SELECT (SELECT count(*) FROM goose_db_version), (SELECT count(*) FROM schema_migration_lineage)`).Scan(&ledgerBefore, &lineageBefore); err != nil {
		t.Fatal(err)
	}
	// Ordinary fixtures have completed admitted initialization. Only this
	// migration-purpose fixture preparation may create the missing-marker case.
	var initialFormat string
	if err := admin.QueryRow(`SELECT format_id FROM application_crypto_format WHERE singleton`).Scan(&initialFormat); err != nil || initialFormat != recovery.ApplicationCryptoFormatID {
		t.Fatalf("fixture was not admitted: %q %v", initialFormat, err)
	}
	if _, err := admin.Exec(`DELETE FROM application_crypto_format`); err != nil {
		t.Fatal(err)
	}
	for _, present := range []bool{false, true} {
		if present {
			if _, err := admin.Exec(`INSERT INTO application_crypto_format(singleton,format_id) VALUES (true,$1)`, recovery.ApplicationCryptoFormatID); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := admin.Exec(`INSERT INTO users(email,display_name,password_hash,mfa_required,is_active,is_deployment_admin) VALUES ('reset@example.test','Reset','fixture',false,true,false)`); err != nil {
			t.Fatal(err)
		}
		if err := recovery.ResetRestoreVerificationTarget(ctx, admission, target, generation, bindings, extensions, catalog); err != nil {
			t.Fatal(err)
		}
		var markerCount, users, ledger, lineage int
		var format string
		if err := admin.QueryRow(`SELECT (SELECT count(*) FROM application_crypto_format), COALESCE((SELECT format_id FROM application_crypto_format),''), (SELECT count(*) FROM users), (SELECT count(*) FROM goose_db_version), (SELECT count(*) FROM schema_migration_lineage)`).Scan(&markerCount, &format, &users, &ledger, &lineage); err != nil {
			t.Fatal(err)
		}
		if (markerCount == 1) != present || (present && format != recovery.ApplicationCryptoFormatID) || users != 0 || ledger != ledgerBefore || lineage != lineageBefore {
			t.Fatalf("reset changed metadata or retained mutable state: present=%t marker=%d/%q users=%d ledger=%d lineage=%d", present, markerCount, format, users, ledger, lineage)
		}
		requireTargetLocalState()
	}
	var canWrite bool
	if err := pool.Pool().QueryRow(ctx, `SELECT has_table_privilege(current_user,'application_crypto_format','INSERT,UPDATE,DELETE,TRUNCATE')`).Scan(&canWrite); err != nil || canWrite {
		t.Fatalf("recovery identity privileges: %t %v", canWrite, err)
	}
	if _, err := admin.Exec(`INSERT INTO users(email,display_name,password_hash,mfa_required,is_active,is_deployment_admin) VALUES ('keep@example.test','Keep','fixture',false,true,false)`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(`CREATE TABLE public.unowned_recovery_state(id integer)`); err != nil {
		t.Fatal(err)
	}
	if err := recovery.ResetRestoreVerificationTarget(ctx, admission, target, generation, bindings, extensions, catalog); !errors.Is(err, recoverystate.ErrInvalidCatalog) || !strings.Contains(err.Error(), "database tables and frozen catalog") {
		t.Fatalf("reset with unknown table error = %v; want the frozen-catalog coverage rejection", err)
	}
	var count int
	if err := admin.QueryRow(`SELECT count(*) FROM users`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("unknown-table rejection mutated target: %d %v", count, err)
	}
}
