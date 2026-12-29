package recoveryassembly

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	extensionsrecovery "github.com/JochiRaider/cartulary/internal/modules/extensions/recoverycontribution"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestExtensionRecoveryInventorySnapshot_Integration(t *testing.T) {
	runtimeDB, recoveryDB := extensionInventoryDatabase(t)
	ctx := t.Context()
	// Insert out of order, using only lifecycle states admitted by the real DDL.
	// No Coordinator, claim set, or profile callbacks participate in enumeration.
	for _, row := range []struct{ id, state, deletion string }{
		{"z_published", "published", "not_applicable"},
		{"b_allocated", "allocated", "not_applicable"},
		{"d_deleted", "abandoned", "deleted"},
		{"c_pending", "abandoned", "pending"},
		{"a_ready", "ready", "not_applicable"},
	} {
		insertExtensionInventoryRow(t, runtimeDB, row.id, row.state, row.deletion)
	}
	insertExtensionInventoryRow(t, runtimeDB, "owned_published", "published", "not_applicable")
	if _, err := runtimeDB.Exec(ctx, `UPDATE extension_staged_objects SET reserved_resource_kind='object_blob', reserved_resource_id=$1 WHERE staging_id='owned_published'`, uuid.NewString()+":"+uuid.NewString()); err != nil {
		t.Fatal(err)
	}
	// Published named resources are inventoried by their durable source owner;
	// the shared registry remains in the deployment database inventory only.
	source := &extensionInventoryBytes{bodies: map[string][]byte{
		"staged/a_ready":     extensionInventoryBody("a_ready"),
		"staged/z_published": extensionInventoryBody("z_published"),
		"staged/m_new":       extensionInventoryBody("m_new"),
	}}
	provider := extensionsrecovery.RecoveryObjectInventory(source)
	repository := NewSnapshotRepository(recoveryDB)
	err := repository.WithinCapture(ctx, func(snapshot recovery.Snapshot, control recovery.TargetControl) error {
		for _, setting := range []struct {
			query sqlshape.Fragment
			want  string
		}{
			{sqlshape.Literal("SHOW transaction_isolation"), "repeatable read"},
			{sqlshape.Literal("SHOW transaction_read_only"), "on"},
		} {
			rows, err := snapshot.QueryRows(ctx, setting.query)
			if err != nil {
				return err
			}
			var got string
			if !rows.Next() {
				rows.Close()
				t.Fatal("missing transaction setting")
			}
			err = rows.Scan(&got)
			rows.Close()
			if err != nil {
				return err
			}
			if got != setting.want {
				t.Fatalf("%s = %q, want %q", sqlshape.Text(setting.query), got, setting.want)
			}
		}
		first, err := provider.Inventory(ctx, snapshot)
		if err != nil {
			return err
		}
		if source.opens != 0 {
			t.Fatal("enumeration opened object bytes")
		}
		assertExtensionInventoryMembers(t, first, []string{"a_ready", "z_published"})

		// A second connection commits while the original snapshot remains open.
		// Synchronous commit gives an explicit ordering boundary without sleeps.
		writer, err := runtimeDB.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return err
		}
		defer func() { _ = writer.Rollback(ctx) }()
		if _, err := writer.Exec(ctx, `UPDATE public.extension_staged_objects
SET state='abandoned', ready_at=NULL, abandoned_at=staged_at + interval '2 hours',
    delete_state='pending', next_delete_attempt_at=staged_at + interval '2 hours'
WHERE staging_id='a_ready'`); err != nil {
			return err
		}
		insertExtensionInventoryRow(t, writer, "m_new", "ready", "not_applicable")
		if err := writer.Commit(ctx); err != nil {
			return err
		}
		second, err := provider.Inventory(ctx, snapshot)
		if err != nil {
			return err
		}
		assertExtensionInventoryMembers(t, second, []string{"a_ready", "z_published"})
		return nil
	}, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.WithinCapture(ctx, func(snapshot recovery.Snapshot, control recovery.TargetControl) error {
		members, err := provider.Inventory(ctx, snapshot)
		if err != nil {
			return err
		}
		assertExtensionInventoryMembers(t, members, []string{"m_new", "z_published"})
		return nil
	}, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestExtensionRecoveryCaptureRejectsInvalidBytes_Integration(t *testing.T) {
	runtimeDB, recoveryDB := extensionInventoryDatabase(t)
	insertExtensionInventoryRow(t, runtimeDB, "capture", "published", "not_applicable")
	// A committed import source is held in database rows, so capture reads it
	// through its snapshot. This one spans two chunks.
	committedBody := bytes.Repeat([]byte("committed-source\n"), 4200)
	committedSum := sha256.Sum256(committedBody)
	committedDigest := hex.EncodeToString(committedSum[:])
	if _, err := runtimeDB.Exec(t.Context(), `INSERT INTO import_committed_source_blobs (content_sha256, byte_size) VALUES ($1, $2)`, committedDigest, len(committedBody)); err != nil {
		t.Fatal(err)
	}
	for ordinal, start := 0, 0; start < len(committedBody); ordinal, start = ordinal+1, start+65536 {
		chunk := committedBody[start:min(start+65536, len(committedBody))]
		if _, err := runtimeDB.Exec(t.Context(), `INSERT INTO import_committed_source_chunks (content_sha256, chunk_ordinal, source_bytes) VALUES ($1, $2, $3)`, committedDigest, ordinal, chunk); err != nil {
			t.Fatal(err)
		}
	}
	// A session source is held in database rows under its import session, so
	// capture streams it through the same snapshot. This one spans two chunks.
	sessionBody := bytes.Repeat([]byte("session-source\n"), 5000)
	sessionSum := sha256.Sum256(sessionBody)
	sessionDigest := hex.EncodeToString(sessionSum[:])
	sessionUser, sessionIncident, sessionID := uuid.New(), uuid.New(), uuid.New()
	for _, seed := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, email, display_name, password_hash) VALUES ($1, 'capture@example.test', 'Capture', 'unused')`, []any{sessionUser}},
		{`INSERT INTO incidents (id, incident_key, incident_key_canonical, title, status, created_by_user_id, updated_by_user_id) VALUES ($1, 'CAPTURE', 'capture', 'Capture', 'active', $2, $2)`, []any{sessionIncident, sessionUser}},
		{`INSERT INTO import_sessions (import_session_id, incident_id, created_by_user_id, client_txn_id, assistant_profile, source_file_kind, original_filename, source_content_sha256, source_media_type, source_byte_size, parser_profile_id, parser_version, session_status)
VALUES ($1, $2, $3, 'capture', 'generic', 'csv', 'capture.csv', $4, 'text/csv', $5, 'csv', '1', 'created')`, []any{sessionID, sessionIncident, sessionUser, sessionDigest, len(sessionBody)}},
		{`INSERT INTO import_session_sources (import_session_id, source_content_sha256, source_byte_size) VALUES ($1, $2, $3)`, []any{sessionID, sessionDigest, len(sessionBody)}},
	} {
		if _, err := runtimeDB.Exec(t.Context(), seed.sql, seed.args...); err != nil {
			t.Fatal(err)
		}
	}
	for ordinal, start := 0, 0; start < len(sessionBody); ordinal, start = ordinal+1, start+65536 {
		chunk := sessionBody[start:min(start+65536, len(sessionBody))]
		if _, err := runtimeDB.Exec(t.Context(), `INSERT INTO import_session_source_chunks (import_session_id, chunk_ordinal, source_bytes) VALUES ($1, $2, $3)`, sessionID, ordinal, chunk); err != nil {
			t.Fatal(err)
		}
	}
	state, err := CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatal(err)
	}
	wantBody := extensionInventoryBody("capture")
	unavailable := errors.New("staged object unavailable")
	for _, name := range []string{"valid", "unavailable", "size_mismatch", "digest_mismatch"} {
		t.Run(name, func(t *testing.T) {
			body := append([]byte(nil), wantBody...)
			source := &extensionInventoryBytes{bodies: map[string][]byte{}}
			switch name {
			case "unavailable":
				source.openErr = unavailable
			case "size_mismatch":
				body = append(body, '!')
			case "digest_mismatch":
				body[0] ^= 1
			}
			source.bodies["staged/capture"] = body
			inventories, err := CurrentObjectInventoryCatalog(source, source, source)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := NewFilesystemStorage(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = raw.Close() })
			key, err := recovery.ParseRecoveryEncryptionKey(recoveryEvidenceTestKey)
			if err != nil {
				t.Fatal(err)
			}
			encrypted, err := recovery.NewEncryptedBackupStorage(raw, key)
			if err != nil {
				t.Fatal(err)
			}
			storage, err := recovery.RequireStreamingBackupStorage(encrypted)
			if err != nil {
				t.Fatal(err)
			}
			observedStorage := &extensionCaptureStorage{StreamingBackupStorage: storage}
			extensionCatalog, err := extensionassembly.GeneratedRecoveryCatalog()
			if err != nil {
				t.Fatal(err)
			}
			proofScratch, err := OpenTemporaryWork(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = proofScratch.Close() })
			capture, err := recovery.NewCaptureService(NewSnapshotRepository(recoveryDB), observedStorage, state, inventories, extensionCatalog, proofScratch, currentPosition(t))
			if err != nil {
				t.Fatal(err)
			}
			// While capture reads a stored object, none of its sessions holds a
			// snapshot or a transaction ID, so a backup does not hold back
			// vacuum for as long as its objects stream. The retention lease is
			// still open then, and holds only its lock. The Recovery role may
			// not read another session's state or type, so sessions are told
			// from background workers by their user.
			holders := -1
			source.onOpen = func() {
				if err := recoveryDB.QueryRow(t.Context(), `
SELECT count(*) FROM pg_stat_activity
WHERE datname = current_database() AND pid <> pg_backend_pid() AND usename IS NOT NULL
  AND (backend_xmin IS NOT NULL OR backend_xid IS NOT NULL)`).Scan(&holders); err != nil {
					t.Error(err)
				}
			}
			at := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)
			captured, err := capture.Capture(t.Context(), recovery.CaptureParams{
				BackupSetID: uuid.New(), ConsistencyPointAt: at, CreatedAt: at, RetainedUntil: at.Add(24 * time.Hour),
			})
			if source.opens != 1 {
				t.Fatalf("capture did not reach the real staged inventory: opens=%d, error=%v", source.opens, err)
			}
			if holders != 0 {
				t.Fatalf("%d sessions held a snapshot or a transaction ID while capture read a stored object; want 0", holders)
			}
			if name != "valid" {
				wantErr := recovery.ErrInvalidBackup
				if name == "unavailable" {
					wantErr = unavailable
				}
				if !errors.Is(err, wantErr) || !reflect.DeepEqual(captured, recovery.CapturedBackup{}) {
					t.Fatalf("invalid bytes yielded backup evidence or wrong failure: %v / %#v", err, captured)
				}
				for _, ref := range observedStorage.written {
					if strings.HasSuffix(ref, "/integrity_manifest.json") || strings.HasSuffix(ref, "/object_store_manifest.json") {
						t.Fatalf("invalid bytes published a completion manifest: %s", ref)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if captured.IntegrityManifest.RecoveryStateCatalogSHA256 != state.DigestSHA256() || captured.IntegrityProof.PlaintextSHA256 == "" {
				t.Fatal("successful backup lacks catalog-bound integrity evidence")
			}
			var output bytes.Buffer
			if err := storage.ReadArtifactStream(t.Context(), captured.ObjectManifestProof, &output); err != nil {
				t.Fatal(err)
			}
			var manifest recovery.ObjectStoreBackupManifest
			if err := json.Unmarshal(output.Bytes(), &manifest); err != nil {
				t.Fatal(err)
			}
			if len(manifest.Objects) != 3 {
				t.Fatalf("captured objects = %d, want the staged object, the committed source and the session source", len(manifest.Objects))
			}
			session := manifest.Objects[2]
			if session.OwnerID != "module.imports" || session.ObjectFamilyID != "imports.source_streams" || session.LogicalObjectID != sessionID.String() ||
				session.StorageKey != "database-inline/import_session_sources/"+sessionID.String() || session.ContentType != "text/csv" ||
				session.PlaintextBytes != int64(len(sessionBody)) || session.PlaintextSHA256 != sessionDigest {
				t.Fatalf("capture lost the session source held in the database: %#v", session)
			}
			committed := manifest.Objects[1]
			if committed.OwnerID != "module.imports" || committed.ObjectFamilyID != "imports.committed_sources" || committed.LogicalObjectID != committedDigest ||
				committed.StorageKey != "database-inline/import_committed_source_blobs/"+committedDigest ||
				committed.PlaintextBytes != int64(len(committedBody)) || committed.PlaintextSHA256 != committedDigest {
				t.Fatalf("capture lost the committed source held in the database: %#v", committed)
			}
			member := manifest.Objects[0]
			if member.OwnerID != "module.extensions" || member.ObjectFamilyID != "extensions.staged_objects" || member.LogicalObjectID != "capture" || member.StorageKey != "staged/capture" || member.PlaintextBytes != int64(len(wantBody)) || member.PlaintextSHA256 != extensionInventoryDigest(wantBody) {
				t.Fatalf("capture lost source-owner object facts: %#v", member)
			}
		})
	}
}

func extensionInventoryDatabase(t *testing.T) (postgres.AdmittedPool, postgres.AdmittedPool) {
	t.Helper()
	db := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "extension-recovery-inventory")
	open := func(purpose postgres.Purpose, role string) postgres.AdmittedPool {
		t.Helper()
		dsn, err := db.DSNForPurpose(purpose)
		if err != nil {
			t.Fatal(err)
		}
		pool, err := postgres.Setup(t.Context(), postgres.Settings{BindingKind: "managed_service", DSN: dsn, Purpose: purpose, ExpectedRole: role})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		return pool
	}
	return open(postgres.PurposeRuntime, "cartulary_runtime"), open(postgres.PurposeRecovery, "cartulary_recovery")
}

type extensionInventoryWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func insertExtensionInventoryRow(t *testing.T, db extensionInventoryWriter, id, state, deletion string) {
	t.Helper()
	at := time.Date(2026, 10, 31, 1, 0, 0, 0, time.UTC)
	var ready, published, abandoned, nextDelete any
	switch state {
	case "ready":
		ready = at.Add(time.Minute)
	case "published":
		ready, published = at.Add(time.Minute), at.Add(2*time.Minute)
	case "abandoned":
		abandoned = at.Add(time.Minute)
		if deletion == "pending" {
			nextDelete = at.Add(2 * time.Minute)
		}
	}
	body := extensionInventoryBody(id)
	var size, digest any
	if state != "allocated" {
		size, digest = int64(len(body)), extensionInventoryDigest(body)
	}
	if _, err := db.Exec(t.Context(), `INSERT INTO public.extension_staged_objects
(staging_id, owner_profile_id, operation_id, storage_identity, expected_byte_size, expected_sha256,
 staged_at, staging_expires_at, ready_at, published_at, abandoned_at, state,
 delete_state, delete_attempt_count, next_delete_attempt_at, last_delete_error_code)
VALUES ($1,'import','inventory-'||$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,0,$12,NULL)`,
		id, "staged/"+id, size, digest, at, at.Add(24*time.Hour), ready, published, abandoned, state, deletion, nextDelete,
	); err != nil {
		t.Fatalf("insert lifecycle fixture %s: %v", id, err)
	}
}

func assertExtensionInventoryMembers(t *testing.T, members []recovery.ObjectMember, ids []string) {
	t.Helper()
	if len(members) != len(ids) {
		t.Fatalf("inventory count = %d, want %d", len(members), len(ids))
	}
	for i, id := range ids {
		member, want := members[i], extensionInventoryBody(id)
		if member.LogicalObjectID != id || member.StorageKey != "staged/"+id || member.PlaintextBytes != int64(len(want)) || member.PlaintextSHA256 != extensionInventoryDigest(want) || member.ContentType != "application/octet-stream" {
			t.Fatalf("ordered inventory member %d = %#v, want %s", i, member, id)
		}
		reader, err := member.Open(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil || closeErr != nil || !bytes.Equal(body, want) {
			t.Fatalf("staged bytes %s differ: %v / %v", id, readErr, closeErr)
		}
	}
}

func extensionInventoryBody(id string) []byte { return []byte("immutable staged bytes: " + id) }
func extensionInventoryDigest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

type extensionInventoryBytes struct {
	bodies  map[string][]byte
	openErr error
	opens   int
	// onOpen, when set, runs as each object is opened.
	onOpen func()
}

func (s *extensionInventoryBytes) OpenRecoveryObject(_ context.Context, key string) (io.ReadCloser, error) {
	s.opens++
	if s.onOpen != nil {
		s.onOpen()
	}
	if s.openErr != nil {
		return nil, s.openErr
	}
	body, ok := s.bodies[key]
	if !ok {
		return nil, errors.New("unexpected inventory object")
	}
	return io.NopCloser(bytes.NewReader(body)), nil
}
func (s *extensionInventoryBytes) StatRecoveryObject(_ context.Context, key string) (recovery.ObjectSourceInfo, error) {
	body, ok := s.bodies[key]
	if !ok {
		return recovery.ObjectSourceInfo{}, errors.New("unexpected inventory object")
	}
	return recovery.ObjectSourceInfo{PlaintextBytes: int64(len(body))}, nil
}

type extensionCaptureStorage struct {
	recovery.StreamingBackupStorage
	written []string
}

func (s *extensionCaptureStorage) WriteArtifactStream(ctx context.Context, request recovery.BackupArtifactStreamWriteRequest) (recovery.BackupArtifactStreamProof, error) {
	proof, err := s.StreamingBackupStorage.WriteArtifactStream(ctx, request)
	if err == nil {
		s.written = append(s.written, request.LogicalRef)
	}
	return proof, err
}

// currentPosition is the migration position of this release, which is the
// position of every database the Postgres fixtures prepare.
func currentPosition(t testing.TB) recovery.MigrationPosition {
	t.Helper()
	position, err := CurrentMigrationPosition()
	if err != nil {
		t.Fatal(err)
	}
	return position
}
