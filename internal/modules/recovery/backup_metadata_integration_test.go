package recovery_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/referencetest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/app/projectionassembly"
	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/testsupport/blobfixture"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/networkflow"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	referencehttp "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport/fixturehttp"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport/extensionstate"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
)

type recoveryPackFixture struct {
	referencefixture.PortablePackFixture
	ManifestSHA256, PayloadSHA256, SetSHA256 string
}

// The pack rows keep filesystem backup storage, so this row runs the same
// capture and restore against a managed backup bucket (Core 04 REQ-04-108).
func TestRealBackingStorageMetadataPersistsAndLatestLookup_Integration(t *testing.T) {
	restoreBackingStorageMetadata(t, "managed_service", nil)
}

func runBackingStorageMetadataRestore(t *testing.T, pack *recoveryPackFixture, historical ...*recoveryPackFixture) {
	restoreBackingStorageMetadata(t, "filesystem_root", pack, historical...)
}

func restoreBackingStorageMetadata(t *testing.T, backupBindingKind string, pack *recoveryPackFixture, historical ...*recoveryPackFixture) {
	var previous *recoveryPackFixture
	if len(historical) > 0 {
		previous = historical[0]
	}
	runtimeHarness := appsupport.StartRuntime(t)
	objects := s3test.Start(t)
	options := appsupport.ServerOptions{Prefix: "backup_restore-i-10-01-metadata", TestRouteMode: appserver.TestRouteModeDisabled}
	if pack != nil {
		bootstrap := filepath.Join(t.TempDir(), "bootstrap.json")
		if err := os.WriteFile(bootstrap, pack.Bootstrap, 0600); err != nil {
			t.Fatal(err)
		}
		options.Env = map[string]string{"CARTULARY__REFERENCE_PACKS__TRUST_BOOTSTRAP_PATH": bootstrap, "CARTULARY__REFERENCE_PACKS__CLOCK_TRUSTED": "true"}
	}
	harness := runtimeHarness.StartServer(t, options)
	ctx := t.Context()
	recoveryDSN, err := harness.Database.DSNForPurpose(postgres.PurposeRecovery)
	if err != nil {
		t.Fatalf("resolve source Recovery DSN: %v", err)
	}
	recoveryAdmission, err := postgres.Setup(ctx, postgres.Settings{
		BindingKind:  "managed_service",
		DSN:          recoveryDSN,
		Purpose:      postgres.PurposeRecovery,
		ExpectedRole: "cartulary_recovery",
	})
	if err != nil {
		t.Fatalf("open admitted source Recovery pool: %v", err)
	}
	t.Cleanup(recoveryAdmission.Close)
	recoveryPool := recoveryAdmission.Pool()
	store := recovery.NewStore(recoveryPool)
	backupBinding := recovery.RootBinding{BindingKind: "filesystem_root", Path: harness.Server.Config.Roots.BackupStorage.Path}
	backupEnv := map[string]string{recovery.RecoveryMasterKeyEnv: RecoveryMasterKey}
	var backupBucket string
	if backupBindingKind == "managed_service" {
		backupBucket = fmt.Sprintf("recovery-backup-vault-%d", time.Now().UnixNano())
		if err := objects.CreateBucket(ctx, backupBucket); err != nil {
			t.Fatalf("create backup bucket: %v", err)
		}
		t.Cleanup(func() {
			if err := objects.CleanupBucket(context.Background(), backupBucket); err != nil {
				t.Logf("cleanup backup bucket: %v", err)
			}
		})
		backupBinding = recovery.RootBinding{BindingKind: "managed_service", ServiceRef: "backup_vault"}
		maps.Copy(backupEnv, objects.EnvForServiceRef(backupBinding.ServiceRef, backupBucket))
	}
	backupSettings, err := recoveryassembly.ResolveBackupSettings(backupBinding, objectstore.Settings{}, backupEnv)
	if err != nil {
		t.Fatalf("resolve backup storage binding: %v", err)
	}
	backupStorage, err := recoveryassembly.NewBackupStorage(ctx, backupBinding, backupSettings, harness.Server.Config.Roots.TemporaryWork.Path, backupEnv)
	if err != nil {
		t.Fatalf("create backup storage: %v", err)
	}

	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	if pack != nil {
		selected := pack
		if previous != nil {
			selected = previous
		}
		referencehttp.ImportPackFixture(t, harness.Server, adminLogin, selected.PortablePackFixture, "restore-pack-import")
		activation := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/reference-packs/"+selected.Key+"/"+selected.Version+"/activate", map[string]any{"client_txn_id": "restore-pack-activate"}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader("X-CSRF-Token", adminLogin.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, activation, http.StatusOK)
		if previous != nil {
			referencehttp.ImportPackFixture(t, harness.Server, adminLogin, pack.PortablePackFixture, "restore-pack-import-current")
		}
	}

	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-backup_restore-i-10-01-incident",
		"incident_key":  "backup_restore-i-10-01",
		"title":         "Recovery and coordination recovery-metadata Backup Metadata",
	})
	incidentID := uuid.MustParse(incident["incident_id"].(string))
	var snapshotJobID, sourceReferenceBinding string
	if previous != nil {
		response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/snapshots", map[string]any{"incident_id": incidentID.String(), "client_txn_id": "restore-historical-pin"}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader("X-CSRF-Token", adminLogin.CSRF.Value))
		job := httptestx.RequireSuccessEnvelope(t, response, http.StatusAccepted)["data"].(map[string]any)
		snapshotJobID = job["job_id"].(string)
		httptestx.PollJob(t, harness.Server.HTTP.URL, snapshotJobID, httptestx.PollOptions{
			Timeout: 120 * time.Second,
			Request: []func(*http.Request){httptestx.WithCookies(adminLogin.Session)},
		}, "succeeded")
		if err := harness.DB.QueryRow(`SELECT (snapshot_admission_json->'reference_packs')::text FROM reporting_job_payloads WHERE job_id=$1`, snapshotJobID).Scan(&sourceReferenceBinding); err != nil {
			t.Fatal(err)
		}
		activation := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/reference-packs/"+pack.Key+"/"+pack.Version+"/activate", map[string]any{"client_txn_id": "restore-pack-activate-current"}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader("X-CSRF-Token", adminLogin.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, activation, http.StatusOK)
	}

	// These retained declarations are deliberately incompatible with current
	// profile semantics. Recovery must preserve their exact logical entries;
	// only a later claim may reject them. The large JSON integer must never pass
	// through a floating-point database decoding path.
	for _, id := range []string{"nfgv_ffffffffffffffffffffffffffffffff", "nfgv_00000000000000000000000000000001"} {
		if _, err := recoveryPool.Exec(ctx, `INSERT INTO network_flow_graph_views
		(graph_view_id,incident_id,display_name,normalized_display_name,declaration_state,
		 refresh_intent_json,semantic_query_json,semantic_query_sha256,desired_source_snapshot_id,
		 graph_view_version,materialization_generation,created_by_user_id,created_at,updated_at,retired_at)
		VALUES ($1,$2,'Retained Ω','retained ω','retired','{}',
		 '{"schema_id":"incompatible.profile.semantic.v1","counter":9007199254740993}',
		 repeat('a',64),'retained-source',1,1,$3,now(),now(),now())`, id, incidentID, adminUserID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := recoveryPool.Exec(ctx, `INSERT INTO extension_state_metadata
	(profile_id,migration_lineage_id,state_version,metadata_version,created_at,updated_at)
VALUES ('network_flow_activity','network_flow_activity.state_v1',7,1,now(),now())
	ON CONFLICT (profile_id) DO NOTHING`); err != nil {
		t.Fatal(err)
	}

	historyUser := flowtest.SeedActor(t, harness.DB, flowtest.ActorAttributes{Email: "recovery-history@example.test", DisplayName: "Removed member"})
	scenariotest.CreateMembership(t, harness.Server, adminLogin, incidentID.String(), map[string]any{"client_txn_id": "recovery-history-create", "user_id": historyUser.ID.String(), "role": "viewer"})
	removed := httptestx.DoJSON(t, http.DefaultClient, http.MethodDelete, harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/memberships/"+historyUser.ID.String(), map[string]any{"base_membership_version": 1}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader("X-CSRF-Token", adminLogin.CSRF.Value))
	if removed.StatusCode != http.StatusNoContent {
		t.Fatalf("remove recovery history membership: status=%d", removed.StatusCode)
	}
	_ = removed.Body.Close()
	objectKey := "backup_restore/i-10-01/" + incident["incident_id"].(string) + "/proof.txt"
	objectPayload := []byte("backup_restore backup proof")
	sourceBucket := "backup-restore-i-10-01-source-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := objects.CreateBucket(ctx, sourceBucket); err != nil {
		t.Fatalf("create source SeaweedFS bucket: %v", err)
	}
	sourceObjectStore := S3StoreForBucket(t, harness, objects, sourceBucket)
	if err := sourceObjectStore.PutObject(ctx, objectKey, bytes.NewReader(objectPayload), int64(len(objectPayload)), "text/plain"); err != nil {
		t.Fatalf("write object-store proof before capture: %v", err)
	}
	objectSHA := SHA256Hex(objectPayload)
	objectBlobID := uuid.MustParse("00000000-0000-0000-0000-000000101003")
	textPlain := "text/plain"
	blobfixture.Seed(t, harness.Pool, blobfixture.Spec{
		ObjectBlobID: objectBlobID, IncidentID: incidentID, CreatedByUserID: adminUserID,
		State: blobfixture.Available, StorageKey: objectKey, ByteSize: int64(len(objectPayload)),
		ExpectedSHA256Hex: &objectSHA, ObservedContentType: &textPlain,
		CreatedAt: asTime(t, "2026-05-22T12:00:00Z"),
	})
	stateCatalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatal(err)
	}
	sourcePacks, err := referenceassembly.NewRecoveryStorage(harness.Server.Config.Roots.TemporaryWork.Path, harness.Server.Config.Roots.ReferencePackStorage.Path, referencefixture.DefaultLimits(), referencetest.Lifetime(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sourcePacks.Close)
	inventories, err := recoveryassembly.CurrentObjectInventoryCatalog(recoveryassembly.NewObjectSource(sourceObjectStore), sourcePacks, nil)
	if err != nil {
		t.Fatal(err)
	}
	streaming, err := recovery.RequireStreamingBackupStorage(backupStorage)
	if err != nil {
		t.Fatal(err)
	}
	snapshotCuts := &bindingSnapshotCut{SnapshotRepository: recoveryassembly.NewSnapshotRepository(recoveryPool), mutate: func(ctx context.Context) error {
		_, err := recoveryPool.Exec(ctx, `UPDATE network_flow_graph_views SET display_name='Later source Ω' WHERE graph_view_id='nfgv_00000000000000000000000000000001'`)
		return err
	}}
	capture, err := recovery.NewCaptureService(snapshotCuts, streaming, stateCatalog, inventories, testExtensionBackupCatalog(t), recoverytest.ProofScratch(t), currentMigrationPosition(t))
	if err != nil {
		t.Fatal(err)
	}
	asOf := time.Now().UTC()
	captureAt := func(id uuid.UUID, created, point time.Time) (recovery.CapturedBackup, recovery.BackupSet) {
		t.Helper()
		captured, err := capture.Capture(ctx, recovery.CaptureParams{BackupSetID: id, ConsistencyPointAt: point, CreatedAt: created, RetainedUntil: created.Add(31 * 24 * time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		if err := recovery.RecordBackupCandidate(ctx, recoveryPool, id, uuid.New(), created); err != nil {
			t.Fatal(err)
		}
		published, err := store.PublishCapturedBackup(ctx, captured)
		if err != nil {
			t.Fatal(err)
		}
		return captured, published
	}
	olderID := uuid.MustParse("00000000-0000-0000-0000-000000101001")
	captureAt(olderID, asOf.Add(-6*time.Hour), asOf.Add(-5*time.Hour))
	latestID := uuid.MustParse("00000000-0000-0000-0000-000000101002")
	latestCaptured, latestCreated := captureAt(latestID, asOf.Add(-2*time.Hour), asOf.Add(-time.Hour))
	if snapshotCuts.snapshots != 2 || snapshotCuts.mutations != 1 {
		t.Fatalf("capture snapshot boundaries: snapshots=%d mutations=%d", snapshotCuts.snapshots, snapshotCuts.mutations)
	}
	var changedSource int
	if err := recoveryPool.QueryRow(ctx, `SELECT count(*) FROM network_flow_graph_views WHERE display_name='Later source Ω'`).Scan(&changedSource); err != nil || changedSource != 1 {
		t.Fatalf("concurrent source write did not occur: %d %v", changedSource, err)
	}

	for _, proof := range []recovery.BackupArtifactStreamProof{latestCaptured.PostgresProof, latestCaptured.ObjectManifestProof, latestCaptured.IntegrityProof} {
		var body bytes.Buffer
		if err := streaming.ReadArtifactStream(ctx, proof, &body); err != nil {
			t.Fatal(err)
		}
		recovery.AssertCurrentArtifactSchema(t, body.Bytes())
		if proof.LogicalRef == latestCaptured.PostgresProof.LogicalRef {
			var snapshot struct {
				SchemaID string           `json:"schema_id"`
				Proofs   []map[string]any `json:"extension_binding_proofs"`
			}
			if err := json.Unmarshal(body.Bytes(), &snapshot); err != nil {
				t.Fatal(err)
			}
			bindings := testExtensionBackupCatalog(t).Bindings()
			if snapshot.SchemaID != "cartulary.postgres_snapshot_artifact.v3" || len(snapshot.Proofs) != len(bindings) {
				t.Fatalf("current capture must emit snapshot v3 with every binding proof: schema=%s proofs=%d bindings=%d", snapshot.SchemaID, len(snapshot.Proofs), len(bindings))
			}
			for i, binding := range bindings {
				proof := snapshot.Proofs[i]
				wantCount := float64(0)
				if binding.CurrentCodec.Postgres.Mapping().TableName == "network_flow_graph_views" {
					wantCount = 2
				}
				if proof["item_count"] != wantCount || (wantCount > 0 && proof["content_bytes"].(float64) <= 0) {
					t.Fatalf("logical binding count/bytes = %#v", proof)
				}

				if proof["schema_id"] != "cartulary.extension_postgres_binding_proof.v1" ||
					proof["profile_id"] != binding.ProfileID || proof["binding_id"] != binding.BindingID ||
					proof["physical_state_binding_sha256"] != binding.PhysicalStateBindingSHA256 ||
					proof["implementation_binding_sha256"] != binding.ImplementationBindingSHA256 ||
					proof["backup_codec_id"] != binding.CurrentCodec.CodecID || proof["backup_codec_sha256"] != binding.CurrentCodec.CodecSHA256 {
					t.Fatal("captured binding proof does not identify the admitted current binding")
				}
			}
		}
	}
	var objectManifestBody bytes.Buffer
	if err := streaming.ReadArtifactStream(ctx, latestCaptured.ObjectManifestProof, &objectManifestBody); err != nil {
		t.Fatal(err)
	}
	var objectManifest recovery.ObjectStoreBackupManifest
	if err := json.Unmarshal(objectManifestBody.Bytes(), &objectManifest); err != nil {
		t.Fatal(err)
	}
	foundBlob := false
	for _, item := range objectManifest.Objects {
		if item.OwnerID == "module.evidence" && item.StorageKey == objectKey {
			if item.PlaintextSHA256 != objectSHA || item.PlaintextBytes != int64(len(objectPayload)) {
				t.Fatalf("backup blob identity changed: %#v", item)
			}
			foundBlob = true
		}
	}
	if !foundBlob || len(objectManifest.Objects) <= 1 {
		t.Fatal("backup omitted evidence blob or Reference Pack assets")
	}

	reopenedStore := recovery.NewStore(recoveryPool)
	targetDB := runtimeHarness.PrepareIsolatedDatabase(t, "backup_restore-i-10-01-service-backed-target")
	targetAdmissionPool := openCurrentRestorePool(t, targetDB)
	targetPool := targetAdmissionPool.Pool()
	targetBucket := "backup-restore-i-10-01-target-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := objects.CreateBucket(ctx, targetBucket); err != nil {
		t.Fatalf("create target SeaweedFS bucket: %v", err)
	}
	targetObjectStore := S3StoreForBucket(t, harness, objects, targetBucket)
	if objects, err := targetObjectStore.ListObjects(ctx, ""); err != nil {
		t.Fatalf("list fresh target SeaweedFS bucket: %v", err)
	} else if len(objects) != 0 {
		t.Fatalf("fresh target SeaweedFS bucket is not empty before restore: %#v", objects)
	}

	targetPublishedRoot := t.TempDir()
	targetPacks, err := referenceassembly.NewRecoveryStorage(t.TempDir(), targetPublishedRoot, referencefixture.DefaultLimits(), referencetest.Lifetime(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(targetPacks.Close)

	structural, err := recovery.NewBackupCatalog(reopenedStore, backupStorage, testExtensionBackupCatalog(t), stateCatalog, currentMigrationPosition(t)).VerifyBackupSet(ctx, latestCreated)
	if err != nil {
		t.Fatal(err)
	}
	restoreSource := capturedBackupContractFixture{Store: reopenedStore, BackupStorage: backupStorage, BackupSet: latestCreated, sourcePool: recoveryPool, state: stateCatalog, AsOf: asOf}
	composeTarget := func(t testing.TB, pool postgres.AdmittedPool) recovery.RestoreTarget {
		t.Helper()
		projection, err := projectionassembly.Build(pool)
		if err != nil {
			t.Fatal(err)
		}
		return recovery.RestoreTarget{Postgres: pool, ObjectStore: targetObjectStore, ReferencePacks: targetPacks, ExportOutputs: testExportOutputs(t), ProofScratch: recoverytest.ProofScratch(t), Projections: projection.RecoveryPorts().Rebuilder, EvidenceObjects: evidence.NewRecoveryProvider(pool)}
	}
	for _, defect := range []string{"missing", "extra", "identity", "content"} {
		t.Run("binding readback rejects "+defect, func(t *testing.T) {
			failedDB := runtimeHarness.PrepareIsolatedDatabase(t, "binding-readback-"+defect)
			failedPool := openCurrentRestorePool(t, failedDB)
			runner := recovery.NewRestoreRunner(testExtensionBackupCatalog(t), stateCatalog)
			admitted := admitCurrentRestore(t, restoreSource, runner, composeTarget(t, failedPool))
			trace := &observedBindingRestore{AtomicRestoreTarget: recovery.AtomicRestoreTargetForTest(admitted.Fence), defect: defect}
			if err := structural.Restore(ctx, trace, nil); !errors.Is(err, recovery.ErrExtensionBindingInvalid) {
				t.Fatalf("corrupt logical binding admitted: %v", err)
			}
			var want []string
			for _, binding := range testExtensionBackupCatalog(t).Bindings() {
				want = append(want, "table:"+binding.CurrentCodec.Postgres.Mapping().TableName, "validate:"+binding.BindingID)
			}
			if !slices.Equal(trace.steps, want) || trace.objects != 0 {
				t.Fatalf("restore advanced before valid readback: steps=%v objects=%d", trace.steps, trace.objects)
			}
			var retained int
			if err := failedPool.QueryRow(ctx, `SELECT count(*) FROM network_flow_graph_views`).Scan(&retained); err != nil || retained != 0 {
				t.Fatalf("failed binding committed: %d %v", retained, err)
			}
		})
	}
	runner := recovery.NewRestoreRunner(testExtensionBackupCatalog(t), stateCatalog)
	selected, err := selectedBackupSet(recovery.NewBackupCatalog(reopenedStore, backupStorage, testExtensionBackupCatalog(t), stateCatalog, currentMigrationPosition(t)).RestoreCandidateBackup(ctx, asOf))
	if err != nil || selected.BackupSetID != latestID {
		t.Fatalf("latest successful retained selection against real backing Postgres = %s, want %s: %v", selected.BackupSetID, latestID, err)
	}
	admitted := admitCurrentRestore(t, restoreSource, runner, composeTarget(t, targetAdmissionPool))
	serviceBackedRestore, err := runner.RestoreBackupSet(ctx, admitted.Fence.Target(), selected)
	if err != nil {
		t.Fatalf("restore latest retained backup into fresh SeaweedFS-backed target: %v", err)
	}
	admitted.Complete(t, serviceBackedRestore.BackupSet)
	if err := targetPacks.ValidateHistoricalState(ctx, targetPool); err != nil {
		t.Fatal("restored reference availability", err)
	}
	if pack != nil {
		var restoredSet, restoredManifest, restoredPayload, restoredContainerRef string
		if err := targetPool.QueryRow(ctx, `SELECT s.pack_set_id,v.manifest_sha256,v.payload_sha256,e.container_ref FROM reference_pack_current_set s CROSS JOIN reference_pack_versions v JOIN reference_pack_candidates c USING(pack_key,pack_version) JOIN reference_pack_envelopes e ON e.envelope_id=c.current_envelope_id WHERE v.pack_key=$1 AND v.pack_version=$2`, pack.Key, pack.Version).Scan(&restoredSet, &restoredManifest, &restoredPayload, &restoredContainerRef); err != nil {
			t.Fatal(err)
		}
		if restoredSet != "rpset_"+pack.SetSHA256 || restoredManifest != pack.ManifestSHA256 || restoredPayload != pack.PayloadSHA256 {
			t.Fatal("restored pack provenance changed")
		}
		recovered, err := targetPacks.OpenRecoveryObject(ctx, restoredContainerRef)
		if err != nil {
			t.Fatal(err)
		}
		recoveredBytes, recoveredReadErr := io.ReadAll(recovered)
		recoveredCloseErr := recovered.Close()
		if recoveredReadErr != nil || recoveredCloseErr != nil || !bytes.Equal(recoveredBytes, pack.Container) {
			t.Fatal("restored pack envelope differs", recoveredReadErr, recoveredCloseErr)
		}
		t.Logf("pack recovered exact set=%s manifest=%s", restoredSet, restoredManifest)
	}
	if previous != nil {
		var restoredBinding, pinned, containerRef string
		if err := targetPool.QueryRow(ctx, `SELECT (snapshot_admission_json->'reference_packs')::text FROM reporting_job_payloads WHERE job_id=$1`, snapshotJobID).Scan(&restoredBinding); err != nil || restoredBinding != sourceReferenceBinding {
			t.Fatal("restored snapshot provenance", err)
		}
		if err := targetPool.QueryRow(ctx, `SELECT pack_set_id FROM reference_pack_pins WHERE owner_id=$1 AND owner_kind='reporting_snapshot_job'`, snapshotJobID).Scan(&pinned); err != nil || pinned != "rpset_"+previous.SetSHA256 {
			t.Fatal("restored historical pin", pinned, err)
		}
		for _, query := range []string{
			`SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text),'[]')::text FROM reference_pack_roots t`,
			`SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text),'[]')::text FROM reference_pack_metadata_versions t`,
			`SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text),'[]')::text FROM reference_pack_envelopes t`,
			`SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text),'[]')::text FROM reference_pack_sets t`,
		} {
			var original, restored string
			if err := recoveryPool.QueryRow(ctx, query).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if err := targetPool.QueryRow(ctx, query).Scan(&restored); err != nil || restored != original {
				t.Fatal("retained trust/set/envelope bytes changed", query, err)
			}
		}
		if err := targetPool.QueryRow(ctx, `SELECT e.container_ref FROM reference_pack_candidates c JOIN reference_pack_envelopes e ON e.envelope_id=c.current_envelope_id WHERE c.pack_key=$1 AND c.pack_version=$2`, previous.Key, previous.Version).Scan(&containerRef); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(targetPublishedRoot, containerRef)
		original, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(original, previous.Container) {
			t.Fatal("historical envelope bytes", err)
		}
		for _, defect := range []string{"corruption", "loss"} {
			if defect == "loss" {
				err = os.Remove(path)
			} else {
				err = os.WriteFile(path, []byte("corrupted retained Entra envelope"), 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = targetPacks.ValidateHistoricalState(ctx, targetPool); err == nil {
				t.Fatal("required historical envelope defect reached readiness", defect)
			}
			if err = os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			if err = targetPacks.ValidateHistoricalState(ctx, targetPool); err != nil {
				t.Fatal("restored exact envelope did not recover readiness", err)
			}
		}
	}
	var retainedCount int
	if err := targetPool.QueryRow(ctx, `SELECT count(*) FROM network_flow_graph_views
	 WHERE semantic_query_json->>'counter'='9007199254740993' AND declaration_state='retired' AND display_name='Retained Ω'`).Scan(&retainedCount); err != nil || retainedCount != 2 {
		t.Fatalf("logical restored bytes: count=%d error=%v", retainedCount, err)
	}
	assertRestoredInactiveStateRejectedOnlyByClaim(t, targetPool)
	restoredEvidence, err := evidence.NewRecoveryProvider(targetPool).ListRequiredRecoveryObjects(ctx)
	if err != nil || serviceBackedRestore.BackupSet.BackupSetID != latestID || len(restoredEvidence) != 1 {
		t.Fatalf("service-backed restore selected wrong backup or missed blob lifecycle: %#v objects=%d error=%v", serviceBackedRestore, len(restoredEvidence), err)
	}
	var restoredVersion int64
	if err := targetPool.QueryRow(ctx, `SELECT last_version FROM incident_membership_versions WHERE incident_id=$1 AND user_id=$2`, incidentID, historyUser.ID).Scan(&restoredVersion); err != nil || restoredVersion != 1 {
		t.Fatalf("restored deleted-membership history=%d err=%v", restoredVersion, err)
	}
	var restoredMemberships int
	if err := targetPool.QueryRow(ctx, `SELECT count(*) FROM incident_memberships WHERE incident_id=$1 AND user_id=$2`, incidentID, historyUser.ID).Scan(&restoredMemberships); err != nil || restoredMemberships != 0 {
		t.Fatalf("restore recreated deleted membership: %d err=%v", restoredMemberships, err)
	}
	restoredObject, _, err := targetObjectStore.ReadObject(ctx, objectKey, objectstore.ReadOptions{})
	if err != nil {
		t.Fatalf("read restored SeaweedFS object: %v", err)
	}
	restoredBytes, readErr := io.ReadAll(restoredObject)
	closeErr := restoredObject.Close()
	if readErr != nil {
		t.Fatalf("read restored SeaweedFS object body: %v", readErr)
	}
	if closeErr != nil {
		t.Fatalf("close restored SeaweedFS object body: %v", closeErr)
	}
	if !bytes.Equal(restoredBytes, objectPayload) {
		t.Fatalf("restored SeaweedFS object bytes changed: got %q want %q", restoredBytes, objectPayload)
	}
	var restoredBlobCount int
	if err := targetPool.QueryRow(ctx, `
SELECT count(*)
  FROM object_blobs
 WHERE object_blob_id = $1
   AND storage_key = $2
   AND upload_state = 'available'
   AND observed_sha256_hex = $3
`, objectBlobID, objectKey, objectSHA).Scan(&restoredBlobCount); err != nil {
		t.Fatalf("query restored object blob row: %v", err)
	}
	if restoredBlobCount != 1 {
		t.Fatalf("restored object blob lifecycle row count got %d want 1", restoredBlobCount)
	}
	// Recovery restores the exact coherent lifecycle tuple (REQ-01-571).
	blobfixture.RequireCoherent(t, targetPool, objectBlobID)
	const blobRow = `SELECT to_jsonb(b)::text FROM object_blobs b WHERE b.object_blob_id = $1`
	var sourceBlob, restoredBlob string
	if err := harness.Pool.QueryRow(ctx, blobRow, objectBlobID).Scan(&sourceBlob); err != nil {
		t.Fatalf("read source object blob row: %v", err)
	}
	if err := targetPool.QueryRow(ctx, blobRow, objectBlobID).Scan(&restoredBlob); err != nil {
		t.Fatalf("read restored object blob row: %v", err)
	}
	if restoredBlob != sourceBlob {
		t.Fatalf("restored object blob row differs from source:\nsource   %s\nrestored %s", sourceBlob, restoredBlob)
	}

	reloaded, retained := retainedBackupSet(t, reopenedStore, latestID)
	if !retained {
		t.Fatal("committed latest backup metadata is not retained")
	}
	if reloaded.BackupSetID != latestCreated.BackupSetID ||
		!reloaded.ConsistencyPointAt.Equal(latestCreated.ConsistencyPointAt) ||
		reloaded.PostgresRestoreAnchor != latestCreated.PostgresRestoreAnchor ||
		reloaded.ObjectStoreRestoreAnchor != latestCreated.ObjectStoreRestoreAnchor ||
		reloaded.IntegrityManifestSHA256 != latestCreated.IntegrityManifestSHA256 {
		t.Fatalf("committed metadata did not persist stable identity, point, and anchors:\ncreated=%#v\nreloaded=%#v", latestCreated, reloaded)
	}
	var incidentProof recovery.BackupArtifactStreamProof
	for _, artifact := range latestCaptured.IntegrityManifest.Artifacts {
		if strings.HasSuffix(artifact.LogicalRef, "/postgres/incidents.ndjson") {
			incidentProof = recovery.BackupArtifactStreamProof{LogicalRef: artifact.LogicalRef, ContentType: artifact.ContentType, PlaintextBytes: artifact.PlaintextBytes, PlaintextSHA256: artifact.PlaintextSHA256, EnvelopeRef: artifact.EnvelopeRef, EnvelopeSHA256: artifact.EnvelopeSHA256}
		}
	}
	if incidentProof.LogicalRef == "" {
		t.Fatal("backup omitted incident table unit")
	}
	var rawBody []byte
	if backupBindingKind == "managed_service" {
		reader, _, err := S3StoreForBucket(t, harness, objects, backupBucket).ReadObject(ctx, incidentProof.EnvelopeRef, objectstore.ReadOptions{})
		if err != nil {
			t.Fatalf("read the envelope from the backup bucket: %v", err)
		}
		rawBody, err = io.ReadAll(reader)
		_ = reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(harness.Server.Config.Roots.BackupStorage.Path, "backup_sets")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("managed backup storage wrote to the filesystem root: %v", err)
		}
	} else {
		rawBody, err = os.ReadFile(filepath.Join(harness.Server.Config.Roots.BackupStorage.Path, filepath.FromSlash(incidentProof.EnvelopeRef)))
		if err != nil {
			t.Fatal(err)
		}
	}
	if bytes.Contains(rawBody, []byte("backup_restore-i-10-01")) {
		t.Fatal("encrypted backup envelope contains incident plaintext")
	}
	var incidentRows bytes.Buffer
	if err := streaming.ReadArtifactStream(ctx, incidentProof, &incidentRows); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(incidentRows.Bytes(), []byte("backup_restore-i-10-01")) {
		t.Fatal("authenticated backup omitted incident content")
	}
	var manifestBody bytes.Buffer
	if err := streaming.ReadArtifactStream(ctx, latestCaptured.IntegrityProof, &manifestBody); err != nil {
		t.Fatal(err)
	}
	var manifest recovery.BackupIntegrityManifest
	if err := json.Unmarshal(manifestBody.Bytes(), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.SchemaID != recovery.BackupIntegrityManifestV5SchemaID || manifest.BackupSetID != latestID.String() || reloaded.IntegrityManifestSHA256 != latestCaptured.IntegrityProof.PlaintextSHA256 {
		t.Fatalf("persisted integrity manifest does not match reloaded metadata: %#v", manifest)
	}
	if _, err := recovery.NewBackupCatalog(reopenedStore, backupStorage, testExtensionBackupCatalog(t), stateCatalog, currentMigrationPosition(t)).VerifyBackupSet(ctx, reloaded); err != nil {
		t.Fatal(err)
	}

	if reloaded.VerificationState != recovery.VerificationUnverified || reloaded.LastVerifiedRestoreAt != nil {
		t.Fatalf("committed backup metadata must remain unverified with null restore timestamp until verification: %#v", reloaded)
	}
	requireRetentionFloor(t, reloaded.CreatedAt, reloaded.RetainedUntil, "retained_until")
	requireRetentionFloor(t, reloaded.CreatedAt, reloaded.PostgresRestoreAnchorRetainedUntil, "postgres_restore_anchor_retained_until")
	requireRetentionFloor(t, reloaded.CreatedAt, reloaded.ObjectStoreRestoreAnchorRetainedUntil, "object_store_restore_anchor_retained_until")
}

func S3StoreForBucket(t testing.TB, harness *appsupport.ServerHarness, objects *s3test.Harness, bucket string) objectstore.Store {
	t.Helper()
	const serviceRef = "object_primary"
	cfg := harness.Server.Config
	cfg.Roots.ObjectStorage.BindingKind = "managed_service"
	cfg.Roots.ObjectStorage.Path = ""
	cfg.Roots.ObjectStorage.ServiceRef = serviceRef
	env := objects.EnvForServiceRef(serviceRef, bucket)
	store, err := storesupport.OpenObjectStore(context.Background(), cfg, env)
	if err != nil {
		t.Fatalf("open SeaweedFS object-store adapter for bucket %s: %v", bucket, err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})
	return store
}

func SHA256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func asTime(t testing.TB, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time fixture %q: %v", value, err)
	}
	return parsed
}

func assertRestoredInactiveStateRejectedOnlyByClaim(t testing.TB, pool *pgxpool.Pool) {
	t.Helper()
	calls := 0
	claim := extensionstate.NetworkFlowClaim(t, pool, networkflow.ExtensionStateFamilyCounters(), func(ctx context.Context, reader extensionstate.Reader) error {
		calls++
		return networkflow.ValidateExtensionState(ctx, reader)
	})
	if err := claim(); err == nil || calls != 1 {
		t.Fatalf("later owner claim: calls=%d error=%v", calls, err)
	}
	var count int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM network_flow_graph_views`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("failed claim changed restored entries: %d %v", count, err)
	}
}

// Faults are introduced at the target storage boundary. Capture, authenticated
// input admission, transaction handling and logical readback are production code.
type observedBindingRestore struct {
	recovery.AtomicRestoreTarget
	defect  string
	steps   []string
	objects int
}

func (target *observedBindingRestore) WithAtomicRestore(ctx context.Context, catalog *recoverystate.Catalog, run func(recovery.RestoreMutation) error) error {
	return target.AtomicRestoreTarget.WithAtomicRestore(ctx, catalog, func(mutation recovery.RestoreMutation) error {
		return run(&observedBindingMutation{RestoreMutation: mutation, target: target})
	})
}

type observedBindingMutation struct {
	recovery.RestoreMutation
	target  *observedBindingRestore
	changed bool
}

func (m *observedBindingMutation) InsertPostgresRow(ctx context.Context, table string, row json.RawMessage) error {
	if table != "network_flow_graph_views" || m.changed {
		return m.RestoreMutation.InsertPostgresRow(ctx, table, row)
	}
	m.changed = true
	if m.target.defect == "missing" {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(row, &fields); err != nil {
		return err
	}
	if m.target.defect == "extra" {
		if err := m.RestoreMutation.InsertPostgresRow(ctx, table, row); err != nil {
			return err
		}
	}
	switch m.target.defect {
	case "extra", "identity":
		fields["graph_view_id"] = json.RawMessage(`"nfgv_11111111111111111111111111111111"`)
	case "content":
		fields["display_name"] = json.RawMessage(`"Changed Ω"`)
	default:
		return fmt.Errorf("unknown target defect")
	}
	changed, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return m.RestoreMutation.InsertPostgresRow(ctx, table, changed)
}
func (m *observedBindingMutation) FinishPostgresTable(ctx context.Context, table string) error {
	m.target.steps = append(m.target.steps, "table:"+table)
	return m.RestoreMutation.FinishPostgresTable(ctx, table)
}
func (m *observedBindingMutation) ValidatePostgresBinding(ctx context.Context, binding recovery.ExtensionBackupBinding, proof recovery.PostgresBindingProof) error {
	m.target.steps = append(m.target.steps, "validate:"+binding.BindingID)
	return m.RestoreMutation.ValidatePostgresBinding(ctx, binding, proof)
}
func (m *observedBindingMutation) RestoreObject(ctx context.Context, object recovery.ObjectManifestEntry, reader io.Reader) error {
	m.target.objects++
	return m.RestoreMutation.RestoreObject(ctx, object, reader)
}

// The writer commits after the table unit is streamed but before binding-proof
// queries. Proofs and table bytes must continue to observe the same real snapshot.
type bindingSnapshotCut struct {
	recovery.SnapshotRepository
	snapshots, mutations int
	mutate               func(context.Context) error
}

func (r *bindingSnapshotCut) WithinCapture(ctx context.Context, run func(recovery.Snapshot, recovery.TargetControl) error, stored func() error) error {
	r.snapshots++
	return r.SnapshotRepository.WithinCapture(ctx, func(snapshot recovery.Snapshot, control recovery.TargetControl) error {
		return run(bindingSnapshotView{Snapshot: snapshot, repository: r}, control)
	}, stored)
}

type bindingSnapshotView struct {
	recovery.Snapshot
	repository *bindingSnapshotCut
}

func (s bindingSnapshotView) StreamCanonicalTableRows(ctx context.Context, table string, visit func(json.RawMessage) error) error {
	if err := s.Snapshot.StreamCanonicalTableRows(ctx, table, visit); err != nil {
		return err
	}
	if table == "network_flow_graph_views" && s.repository.snapshots == 2 {
		if err := s.repository.mutate(ctx); err != nil {
			return err
		}
		s.repository.mutations++
	}
	return nil
}
