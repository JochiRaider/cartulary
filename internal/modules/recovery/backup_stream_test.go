package recovery_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
)

func TestCurrentCaptureRestoreUsesExactCatalogAndCodecs_Unit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	stateCatalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatalf("build state catalog: %v", err)
	}
	body := bytes.Repeat([]byte("owner-object\n"), 1024)
	digest := sha256.Sum256(body)
	providers := make([]recovery.ObjectInventoryProvider, 0)
	for _, family := range stateCatalog.Document().ObjectFamilies {
		family := family
		inventory := func(context.Context, recovery.Snapshot) ([]recovery.ObjectMember, error) {
			return []recovery.ObjectMember{{
				LogicalObjectID: "fixture-object",
				StorageKey:      "owners/" + family.ObjectFamilyID + "/fixture-object",
				ContentType:     "application/octet-stream",
				PlaintextBytes:  int64(len(body)),
				PlaintextSHA256: hex.EncodeToString(digest[:]),
				Open: func(context.Context) (io.ReadCloser, error) {
					return io.NopCloser(bytes.NewReader(body)), nil
				},
			}}, nil
		}
		providers = append(providers, recovery.NewObjectInventoryProvider(
			family.OwnerID,
			family.ObjectFamilyID,
			*family.InventoryAlgorithmID,
			inventory,
		))
	}
	if _, err := recovery.NewObjectInventoryCatalog(
		stateCatalog,
		providers[:len(providers)-1]...,
	); !errors.Is(err, recovery.ErrInvalidBackup) {
		t.Fatalf("incomplete object inventory error = %v, want %v", err, recovery.ErrInvalidBackup)
	}
	retired := append([]recovery.ObjectInventoryProvider(nil), providers...)
	for index, provider := range retired {
		if provider.ObjectFamilyID() == "evidence.blobs" {
			retired[index] = recovery.NewObjectInventoryProvider("module.evidence", "evidence.blobs", "evidence.snapshot_blob_inventory.v1", func(context.Context, recovery.Snapshot) ([]recovery.ObjectMember, error) {
				t.Fatal("retired Evidence inventory executed before catalog rejection")
				return nil, nil
			})
		}
	}
	if _, err := recovery.NewObjectInventoryCatalog(stateCatalog, retired...); !errors.Is(err, recovery.ErrInvalidBackup) {
		t.Fatalf("retired Evidence inventory admitted: %v", err)
	}
	inventories, err := recovery.NewObjectInventoryCatalog(stateCatalog, providers...)
	if err != nil {
		t.Fatalf("build object inventories: %v", err)
	}

	rawStorage, err := recoveryassembly.NewFilesystemStorage(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	t.Cleanup(func() { _ = rawStorage.Close() })
	key, err := recovery.ParseRecoveryEncryptionKey(recoveryMasterKey)
	if err != nil {
		t.Fatalf("parse key: %v", err)
	}
	byteStorage, err := recovery.NewEncryptedBackupStorage(rawStorage, key)
	if err != nil {
		t.Fatalf("create encrypted storage: %v", err)
	}
	streamingStorage, err := recovery.RequireStreamingBackupStorage(byteStorage)
	if err != nil {
		t.Fatalf("require streaming storage: %v", err)
	}
	currentSemantic := json.RawMessage(`{"aggregation":{"bucket_width_seconds":60,"include_example_row_refs":true,"mode":"time_bucket_v1"},"filters":[],"schema_id":"cartulary.network_flow.graph_semantic_query.v3","selected_table_ids":["nft_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"],"time_range":{"end_utc":"2026-08-16T00:02:00Z","start_utc":"2026-08-16T00:00:00Z"}}`)
	currentGraphRows := []json.RawMessage{
		json.RawMessage(`{"graph_view_id":"nfgv_00000000000000000000000000000001","semantic_query_json":` + string(currentSemantic) + `}`),
	}
	snapshots := &snapshotRepositoryFake{
		position: currentMigrationPosition(t),
		rows: map[string][]json.RawMessage{
			stateCatalog.RequiredTableNames()[0]: {
				json.RawMessage(`{"z":"last","a":"first"}`),
				// A bigint above 2^53, a 30-digit numeric, a float8 with an
				// exponent and negative zero keep PostgreSQL's lexical form, and
				// strings follow the extension rules (Core 01 REQ-01-648).
				json.RawMessage(`{"z":"\u003c&\u003e\u2028","n":9007199254740993,"d":123456789012345678901234567890.000001,"f":1.25e-7,"m":-0,"j":{"y":[1.50,2],"x":null}}`),
			},
			"network_flow_graph_views": currentGraphRows,
		},
	}
	capture, err := recovery.NewCaptureService(
		snapshots,
		streamingStorage,
		stateCatalog,
		inventories, emptyExtensionBackupCatalog(t), recoverytest.ProofScratch(t), currentMigrationPosition(t))
	if err != nil {
		t.Fatalf("create capture: %v", err)
	}
	at := time.Date(2026, 7, 29, 20, 0, 0, 0, time.UTC)
	backupID := uuid.MustParse("10000000-0000-4000-8000-000000000008")
	captured, err := capture.Capture(ctx, recovery.CaptureParams{
		BackupSetID: backupID, ConsistencyPointAt: at,
		CreatedAt: at.Add(time.Second), RetainedUntil: at.Add(30 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("capture backup: %v", err)
	}
	if snapshots.transactions != 1 {
		t.Fatalf("snapshot transactions = %d, want 1", snapshots.transactions)
	}
	wantArtifactProofs := len(stateCatalog.RequiredTableNames()) + 5
	if got := len(captured.IntegrityManifest.Artifacts); got != wantArtifactProofs {
		t.Fatalf("integrity artifact proofs = %d, want %d", got, wantArtifactProofs)
	}
	if captured.IntegrityManifest.SchemaID != recovery.BackupIntegrityManifestV5SchemaID {
		t.Fatalf("capture did not emit the current integrity schema")
	}
	graphArtifactCounts := map[string]int{}
	for _, proof := range captured.IntegrityManifest.Artifacts {
		if proof.Kind == "graph_projection_restore_implementation_binding" || proof.Kind == "graph_projection_restore_source_registry" {
			graphArtifactCounts[proof.Kind]++
			if proof.Kind == "graph_projection_restore_implementation_binding" && proof.SchemaID != "cartulary.graph_projection_restore_implementation_binding.v9" {
				t.Fatalf("fresh backup used non-current Graph implementation binding schema %q", proof.SchemaID)
			}
			if proof.Kind == "graph_projection_restore_source_registry" && proof.SchemaID != "cartulary.graph_projection_restore_source_registry.v6" {
				t.Fatalf("fresh backup used non-current Graph source registry schema %q", proof.SchemaID)
			}
		}
	}
	if graphArtifactCounts["graph_projection_restore_implementation_binding"] != 1 ||
		graphArtifactCounts["graph_projection_restore_source_registry"] != 1 {
		t.Fatalf("Graph Projection restore artifacts must occur exactly once: %#v", graphArtifactCounts)
	}
	if captured.IntegrityManifest.CodecRegistrySHA256 != recovery.CodecRegistrySHA256() {
		t.Fatalf("fresh backup codec inventory = %q; want current-only %q", captured.IntegrityManifest.CodecRegistrySHA256, recovery.CodecRegistrySHA256())
	}
	if captured.IntegrityManifest.RecoveryStateCatalogSHA256 != stateCatalog.DigestSHA256() {
		t.Fatalf("fresh backup catalog = %q; want current catalog %q", captured.IntegrityManifest.RecoveryStateCatalogSHA256, stateCatalog.DigestSHA256())
	}

	exerciseTransferClosure(t, rawStorage, key, stateCatalog, captured)
	t.Run("transfer beyond the retired reference count", func(t *testing.T) {
		exerciseTransferBeyondRetiredCount(t, key, stateCatalog, wantArtifactProofs)
	})

	algorithmIDs := recovery.RequiredRestoreAlgorithmIDs(stateCatalog)
	verified, err := recovery.NewBackupCatalog(nil, streamingStorage, emptyExtensionBackupCatalog(t), stateCatalog, currentMigrationPosition(t)).VerifyBackupSet(ctx, transferBackupSet(captured))
	if err != nil {
		t.Fatalf("verify backup: %v", err)
	}
	target := &atomicRestoreTargetFake{}
	if err := verified.Restore(ctx, target, nil); err != nil {
		t.Fatalf("restore backup: %v", err)
	}
	if target.commits != 1 || target.rollbacks != 0 {
		t.Fatalf("atomic restore commits/rollbacks = %d/%d, want 1/0", target.commits, target.rollbacks)
	}
	if target.stateCatalogSHA256 != captured.IntegrityManifest.RecoveryStateCatalogSHA256 {
		t.Fatalf("restore target catalog = %s, want selected %s", target.stateCatalogSHA256, captured.IntegrityManifest.RecoveryStateCatalogSHA256)
	}
	if !slices.Equal(target.tables, stateCatalog.RequiredTableNames()) {
		t.Fatalf("restored table membership/order differs from the selected current catalog: %v", target.tables)
	}
	firstTable := stateCatalog.RequiredTableNames()[0]
	if got := string(target.rows[firstTable][0]); got != `{"a":"first","z":"last"}` {
		t.Fatalf("canonical restored row = %s", got)
	}
	if got, want := string(target.rows[firstTable][1]), "{\"d\":123456789012345678901234567890.000001,\"f\":1.25e-7,\"j\":{\"x\":null,\"y\":[1.50,2]},\"m\":-0,\"n\":9007199254740993,\"z\":\"<&>\u2028\"}"; got != want {
		t.Fatalf("exact restored row = %s, want %s", got, want)
	}
	for _, family := range stateCatalog.Document().ObjectFamilies {
		if got := target.objects["owners/"+family.ObjectFamilyID+"/fixture-object"]; !bytes.Equal(got, body) {
			t.Fatalf("restored owner object differs: %s", family.ObjectFamilyID)
		}
	}
	if got := target.rows["network_flow_graph_views"]; len(got) != len(currentGraphRows) ||
		string(got[0]) != string(currentGraphRows[0]) {
		t.Fatalf("fresh state-4 backup did not restore current Network Flow semantics exactly: %#v", got)
	}
	sort.Strings(target.algorithms)
	if got, want := target.algorithms, algorithmIDs; !equalStrings(got, want) {
		t.Fatalf("restore algorithms = %v, want %v", got, want)
	}
	// Only an object write labels its own stage. The runner labels every other
	// failure of this pass as the PostgreSQL stage.
	for _, test := range []struct {
		name        string
		target      *atomicRestoreTargetFake
		objectStage bool
	}{
		{"object write failure", &atomicRestoreTargetFake{objectErr: errors.New("injected object write failure")}, true},
		{"PostgreSQL row failure", &atomicRestoreTargetFake{rowErr: errors.New("injected row failure")}, false},
	} {
		err := verified.Restore(ctx, test.target, nil)
		var stage *recovery.RestoreStageError
		staged := errors.As(err, &stage)
		if err == nil || staged != test.objectStage || (staged && stage.Stage != recovery.RestoreStepObjectStoreRestore) || test.target.rollbacks != 1 {
			t.Fatalf("%s: restore error %v, object stage %t, rollbacks %d", test.name, err, staged, test.target.rollbacks)
		}
	}
	for _, raw := range []json.RawMessage{
		json.RawMessage(`{"a":"one","a":"two"}`),
		json.RawMessage(`{"a":"\ud800"}`),
		append(append([]byte(`{"a":"`), 0xff), []byte(`"}`)...),
		json.RawMessage(`{"a":null} {}`),
	} {
		snapshots.rows[firstTable] = []json.RawMessage{raw}
		if _, err := capture.Capture(ctx, recovery.CaptureParams{BackupSetID: uuid.New(), ConsistencyPointAt: at, CreatedAt: at, RetainedUntil: at.Add(31 * 24 * time.Hour)}); err == nil {
			t.Fatal("backup capture repaired lossy row JSON")
		}
	}
}

const recoveryMasterKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

type snapshotRepositoryFake struct {
	rows         map[string][]json.RawMessage
	position     recovery.MigrationPosition
	transactions int
}

func (repository *snapshotRepositoryFake) WithinCapture(
	_ context.Context,
	run func(recovery.Snapshot, recovery.TargetControl) error,
	stored func() error,
) error {
	repository.transactions++
	if err := run(snapshotFake{rows: repository.rows, position: repository.position}, recovery.TargetControl{SchemaID: recovery.TargetStateSchemaID, State: recovery.TargetInitialized, Revision: 1}); err != nil {
		return err
	}
	return stored()
}

type snapshotFake struct {
	rows     map[string][]json.RawMessage
	position recovery.MigrationPosition
}

func (snapshot snapshotFake) MigrationPosition(context.Context) (recovery.MigrationPosition, error) {
	return snapshot.position, nil
}

func (snapshot snapshotFake) StreamCanonicalTableRows(
	_ context.Context,
	tableName string,
	visit func(json.RawMessage) error,
) error {
	for _, row := range snapshot.rows[tableName] {
		if err := visit(row); err != nil {
			return err
		}
	}
	return nil
}

func (snapshotFake) QueryRows(
	context.Context,
	sqlshape.Fragment,
	...any,
) (recovery.SnapshotRows, error) {
	return nil, errors.New("unexpected owner query")
}

type atomicRestoreTargetFake struct {
	objectErr          error
	rowErr             error
	tables             []string
	rows               map[string][]json.RawMessage
	objects            map[string][]byte
	algorithms         []string
	commits            int
	rollbacks          int
	stateCatalogSHA256 string
}

func (target *atomicRestoreTargetFake) WithAtomicRestore(
	ctx context.Context,
	stateCatalog *recoverystate.Catalog,
	run func(recovery.RestoreMutation) error,
) error {
	target.stateCatalogSHA256 = stateCatalog.DigestSHA256()
	mutation := &restoreMutationFake{
		objectErr: target.objectErr,
		rowErr:    target.rowErr,
		rows:      make(map[string][]json.RawMessage),
		objects:   make(map[string][]byte),
	}
	if err := run(mutation); err != nil {
		target.rollbacks++
		return err
	}
	target.tables = mutation.tables
	target.rows = mutation.rows
	target.objects = mutation.objects
	target.algorithms = mutation.algorithms
	target.commits++
	return ctx.Err()
}

type restoreMutationFake struct {
	objectErr  error
	rowErr     error
	tables     []string
	rows       map[string][]json.RawMessage
	objects    map[string][]byte
	algorithms []string
}

func (mutation *restoreMutationFake) PreparePostgresTables(
	_ context.Context,
	tableNames []string,
) error {
	mutation.tables = append([]string(nil), tableNames...)
	return nil
}

func (mutation *restoreMutationFake) InsertPostgresRow(
	_ context.Context,
	tableName string,
	row json.RawMessage,
) error {
	if mutation.rowErr != nil {
		return mutation.rowErr
	}
	mutation.rows[tableName] = append(mutation.rows[tableName], append(json.RawMessage(nil), row...))
	return nil
}

func (*restoreMutationFake) FinishPostgresTable(context.Context, string) error {
	return nil
}

func (mutation *restoreMutationFake) RestoreObject(
	_ context.Context,
	object recovery.ObjectManifestEntry,
	reader io.Reader,
) error {
	if mutation.objectErr != nil {
		return mutation.objectErr
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	mutation.objects[object.StorageKey] = body
	return nil
}

func (mutation *restoreMutationFake) RunCatalogAlgorithm(
	_ context.Context,
	algorithmID string,
) error {
	mutation.algorithms = append(mutation.algorithms, algorithmID)
	return nil
}

func equalStrings(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func emptyExtensionBackupCatalog(t testing.TB) *recovery.ExtensionBackupCatalog {
	t.Helper()
	catalog, err := recovery.NewExtensionBackupCatalog(nil)
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}
func (*restoreMutationFake) ValidatePostgresBinding(context.Context, recovery.ExtensionBackupBinding, recovery.PostgresBindingProof) error {
	return errors.New("unexpected binding validation in empty-catalog fixture")
}
