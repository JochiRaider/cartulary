package reference_data_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	verificationtest "github.com/JochiRaider/cartulary/internal/testutil/referencetest"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type faultingArtifactStorage struct {
	reference_data.ArtifactStorage
	readFailure bool
}

func (s faultingArtifactStorage) OpenPublished(ctx context.Context, ref reference_data.StorageRef) (reference_data.ContainerReader, int64, error) {
	if !s.readFailure {
		return nil, 0, fs.ErrPermission
	}
	reader, size, err := s.ArtifactStorage.OpenPublished(ctx, ref)
	if err != nil {
		return nil, 0, err
	}
	return failedArtifactReader{reader}, size, nil
}

type failedArtifactReader struct{ reference_data.ContainerReader }

func (failedArtifactReader) ReadAt([]byte, int64) (int, error) { return 0, io.ErrClosedPipe }

// countingArtifactStorage counts the retained objects a consumer opens.
type countingArtifactStorage struct {
	reference_data.ArtifactStorage
	opened *atomic.Int64
}

func (s countingArtifactStorage) OpenPublished(ctx context.Context, ref reference_data.StorageRef) (reference_data.ContainerReader, int64, error) {
	s.opened.Add(1)
	return s.ArtifactStorage.OpenPublished(ctx, ref)
}

// Loss of retained bytes has two detectors. Consumer operations answered from
// the index open no retained object, so the integrity scan publishes loss they
// do not touch. A consumer operation that opens retained bytes detects loss of
// what it opens at once and, inside a source transaction, aborts it first.
func TestConsumerLossPublishesInvalidationAndAbortsSourceTransaction_Integration(t *testing.T) {
	ctx := context.Background()
	runtime := appsupport.StartRuntime(t)
	harness := startReferencePackServer(t, runtime, "reference-pack-consumer-integrity")
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	storage, err := referenceassembly.NewRootStorage(harness.Server.Config.Roots.TemporaryWork.Path, harness.Server.Config.Roots.ReferencePackStorage.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	codec := pagination.NewCodec([32]byte([]byte(strings.Repeat("i", 32))))
	var opened atomic.Int64
	consumer, err := reference_data.NewConsumer(harness.Pool, countingArtifactStorage{storage, &opened}, codec, time.Now, consumerIntegrityOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	scan := func(storage reference_data.ArtifactStorage) error {
		return reference_data.ScanRetainedVersions(ctx, harness.Pool, storage, time.Now, consumerIntegrityOptions(t))
	}
	invalidations := func(key, version string) int {
		return queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_events WHERE pack_key=$1 AND pack_version=$2 AND event_kind='payload_invalidation'`, key, version)
	}
	classification := func(key, version string) (string, *string) {
		t.Helper()
		var health string
		var missing *string
		if err := harness.Pool.QueryRow(ctx, `SELECT health,missing_reason FROM reference_pack_candidates WHERE pack_key=$1 AND pack_version=$2`, key, version).Scan(&health, &missing); err != nil {
			t.Fatal(err)
		}
		return health, missing
	}
	base := consumer.ResolveCurrentPackSet(ctx)
	if base.Error != nil {
		t.Fatal(base.Error)
	}
	for index, tc := range []struct {
		name, health string
		corrupt      bool
	}{
		{name: "absent authoritative member", health: "missing"},
		{name: "present truncated member", health: "failed", corrupt: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version := fmt.Sprint(index + 1)
			importReferencePack(t, harness, admin, "type_registry.host", version, "integrity-import-"+version)
			httptestx.RequireSuccessEnvelope(t, postAction(t, harness, admin, "/api/v1/reference-packs/type_registry.host/"+version+"/activate", "integrity-activate-"+version, ""), http.StatusOK)
			set := consumer.ResolveCurrentPackSet(ctx)
			if set.Error != nil {
				t.Fatal(set.Error)
			}
			var originalProvenance []byte
			if err := harness.Pool.QueryRow(ctx, `SELECT canonical_provenance FROM reference_pack_sets WHERE pack_set_id=$1`, set.Value.ID).Scan(&originalProvenance); err != nil {
				t.Fatal(err)
			}
			// The host registry defines the entry "unknown".
			request := reference_data.GetPackEntryRequest{PackSetID: set.Value.ID, PackKey: "type_registry.host", EntryID: "unknown"}
			// Reads answered from the index reach every answer with no retained
			// object opened, whatever the state of storage.
			indexServed := func(reader reference_data.Consumer) {
				t.Helper()
				if result := reader.GetPackEntry(ctx, request); result.Error != nil || len(result.Value.Item) == 0 || result.Value.Provenance.PackVersion != version {
					t.Fatal("index-served entry read", result.Error)
				}
				if result := reader.GetPackEntry(ctx, reference_data.GetPackEntryRequest{PackSetID: set.Value.ID, PackKey: "type_registry.host", EntryID: "absent_entry"}); result.Error == nil || result.Error.Code != "entry_not_found" {
					t.Fatal("index-served absent entry read", result.Error)
				}
				if result := reader.GetPackProvenance(ctx, reference_data.GetPackProvenanceRequest{PackSetID: set.Value.ID, PackKey: "type_registry.host"}); result.Error != nil || result.Value.PackVersion != version {
					t.Fatal("index-served provenance read", result.Error)
				}
				if result := reader.EvaluateIndicatorValue(ctx, reference_data.EvaluateIndicatorRequest{PackSetID: set.Value.ID, IndicatorTypeID: "ipv4_addr", ValueKind: "atomic", RawValue: "192.0.2.1"}); result.Error != nil {
					t.Fatal("index-served evaluation", result.Error)
				}
				if current := reader.ResolveCurrentPackSet(ctx); current.Error != nil || current.Value.ID != set.Value.ID {
					t.Fatal("index-served read changed the effective set", current.Error)
				}
			}
			if index == 0 {
				for _, readFailure := range []bool{false, true} {
					faulting := faultingArtifactStorage{storage, readFailure}
					faulted, err := reference_data.NewConsumer(harness.Pool, faulting, codec, time.Now, consumerIntegrityOptions(t))
					if err != nil {
						t.Fatal(err)
					}
					indexServed(faulted)
					// The scan reads every member. An operational fault fails
					// the pass and condemns nothing.
					if err := scan(faulting); err == nil {
						t.Fatal("scan passed over an operational storage fault")
					}
					var healthy bool
					if err := harness.Pool.QueryRow(ctx, `SELECT health='verified_available' AND last_failure_code IS NULL FROM reference_pack_candidates WHERE pack_key='type_registry.host' AND pack_version=$1`, version).Scan(&healthy); err != nil || !healthy {
						t.Fatal("operational failure condemned retained content", err)
					}
					if current := consumer.ResolveCurrentPackSet(ctx); current.Error != nil || current.Value.ID != set.Value.ID {
						t.Fatal("operational failure changed the effective set")
					}
					if invalidations("type_registry.host", version) != 0 {
						t.Fatal("operational failure published an invalidity attestation")
					}
				}
			}
			if tc.corrupt {
				if err := os.WriteFile(storedBundlePath(t, harness, "type_registry.host", version), []byte("{}\n"), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				removeStoredBundle(t, harness, "type_registry.host", version)
			}
			// Between the loss and its detection the index still answers, and
			// it is the answer of the verified content.
			opened.Store(0)
			indexServed(consumer)
			if opened.Load() != 0 {
				t.Fatal("index-served reads opened retained objects", opened.Load())
			}
			if health, _ := classification("type_registry.host", version); health != "verified_available" || invalidations("type_registry.host", version) != 0 {
				t.Fatal("an index-served read published a detection", health)
			}
			// The next scan publishes the loss.
			if err := scan(storage); err != nil {
				t.Fatal(err)
			}
			health, missing := classification("type_registry.host", version)
			if health != tc.health || (missing != nil) != (health == "missing") || missing != nil && *missing != "storage_loss" {
				t.Fatal("wrong classification", health, missing)
			}
			current := consumer.ResolveCurrentPackSet(ctx)
			if current.Error != nil || current.Value.ID != base.Value.ID {
				t.Fatal("invalidation did not commit Base fallback", current)
			}
			var first []byte
			if err := harness.Pool.QueryRow(ctx, `SELECT canonical_attestation FROM reference_pack_events WHERE event_kind='payload_invalidation' AND pack_key='type_registry.host' AND pack_version=$1`, version).Scan(&first); err != nil {
				t.Fatal(err)
			}
			// Later passes and reads leave the first detection in place.
			if err := scan(storage); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if result := consumer.GetPackEntry(ctx, request); result.Error == nil || result.Error.Code != "pack_unavailable" {
					t.Fatal("invalidated set was substituted", result.Error)
				}
			}
			var count int
			var retained []byte
			if count = invalidations("type_registry.host", version); count != 1 {
				t.Fatal("duplicate detection attestation", count)
			}
			if err := harness.Pool.QueryRow(ctx, `SELECT canonical_attestation FROM reference_pack_events WHERE event_kind='payload_invalidation' AND pack_key='type_registry.host' AND pack_version=$1`, version).Scan(&retained); err != nil || !bytes.Equal(first, retained) {
				t.Fatal("first detection changed", err)
			}
			if err := harness.Pool.QueryRow(ctx, `SELECT canonical_provenance FROM reference_pack_sets WHERE pack_set_id=$1`, set.Value.ID).Scan(&retained); err != nil || !bytes.Equal(originalProvenance, retained) {
				t.Fatal("historical provenance changed", err)
			}
			for _, kind := range []string{"payload_invalidation", "safety_fallback"} {
				if err := harness.Pool.QueryRow(ctx, `SELECT count(*) FROM administrative_audit_projections p JOIN reference_pack_events e ON p.target_id=e.operation_id::text WHERE e.event_kind='payload_invalidation' AND e.pack_key='type_registry.host' AND e.pack_version=$1 AND p.action_code=$2 AND p.actor_kind='system' AND p.actor_user_id IS NULL AND p.source='system'`, version, "reference_pack_"+kind).Scan(&count); err != nil || count != 1 {
					t.Fatal("first detection audit not atomic or idempotent", kind, count, err)
				}
			}
		})
	}

	// The serving runtime runs both detectors' upkeep: collection each minute
	// and the integrity scan each hour, and it must be told how to report a
	// dead loop.
	t.Run("runtime maintenance cadences", func(t *testing.T) {
		integrity := consumerIntegrityOptions(t)
		composed, err := reference_data.NewRuntime(reference_data.RuntimeOptions{Postgres: harness.Pool, Storage: storage, Lifetime: verificationtest.Lifetime(t), Finalizer: integrity.Finalizer, Limits: integrity.Limits, Now: time.Now})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := composed.Maintenance(reference_data.MaintenanceOptions{Storage: storage, Workspaces: storage}); err == nil {
			t.Fatal("maintenance composed without a component-loss report")
		}
		maintenance, err := composed.Maintenance(reference_data.MaintenanceOptions{Storage: storage, Workspaces: storage, ComponentLost: func() { t.Error("maintenance loop lost") }})
		if err != nil {
			t.Fatal(err)
		}
		if got := reference_data.MaintenanceIntervals(maintenance); len(got) != 2 || got[0] != time.Minute || got[1] != time.Hour {
			t.Fatal("maintenance cadences", got)
		}
		if err := maintenance.Close(ctx); err != nil {
			t.Fatal(err)
		}
	})

	// The descriptor of a generic dataset pack is retained bytes. Reading it
	// verifies it; its loss fails the read, releases the whole source
	// transaction and publishes the invalidation, with no scan in between.
	t.Run("byte read inside guarded source mutation", func(t *testing.T) {
		const key = "advisory.unregistered_fifth_dataset"
		fixture := unregisteredGenericFixture(t, key)
		container := referencePackBundle(t, bundleOptions{PackKey: key, PackKind: "enrichment", PackVersion: "1", Members: fixture.Members})
		job := httptestx.RequireSuccessEnvelope(t, postReferencePackUpload(t, harness.Server.HTTP.URL, admin, `{"client_txn_id":"integrity-generic-import"}`, container, "generic.zip", reference_data.MediaTypeZip), http.StatusAccepted)["data"].(map[string]any)
		if terminal := requireJob(t, harness, admin, job["job_id"].(string)); terminal["status"] != "succeeded" {
			t.Fatalf("generic import: %#v", terminal)
		}
		httptestx.RequireSuccessEnvelope(t, postAction(t, harness, admin, "/api/v1/reference-packs/"+key+"/1/activate", "integrity-generic-activate", ""), http.StatusOK)
		set := consumer.ResolveCurrentPackSet(ctx)
		if set.Error != nil {
			t.Fatal(set.Error)
		}
		request := reference_data.GetPackDescriptorRequest{PackSetID: set.Value.ID, PackKey: key}
		opened.Store(0)
		if result := consumer.GetPackDescriptor(ctx, request); result.Error != nil || opened.Load() != 1 {
			t.Fatal("a descriptor read opens exactly the descriptor", result.Error, opened.Load())
		}
		// A lookup of a generic pack selects its normalizers from the retained
		// descriptor, so it opens and verifies that one object and no other.
		opened.Store(0)
		if page := consumer.LookupPackEntries(ctx, reference_data.LookupPackEntriesRequest{PackSetID: set.Value.ID, PackKey: key, LookupKind: "label", LookupValue: "Fixture"}); page.Error != nil || len(page.Value.Items) != 2 || opened.Load() != 1 {
			t.Fatal("a generic lookup opens exactly the descriptor", page.Error, opened.Load())
		}
		if err := os.Remove(storedPackMemberPath(t, harness, key, "1", "payload/descriptor.json")); err != nil {
			t.Fatal(err)
		}
		tx, err := harness.Pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		reader, err := registryAssignments(t, harness.Pool, storage, codec, time.Now).BeginTx(ctx, tx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET display_name='must roll back after content loss' WHERE is_deployment_admin`); err != nil {
			t.Fatal(err)
		}
		if result := reader.GetPackDescriptor(ctx, request); result.Error == nil || result.Error.Code != "pack_unavailable" {
			t.Fatal("lost content was consumed", result.Error)
		}
		if err := tx.Commit(ctx); !errors.Is(err, pgx.ErrTxClosed) {
			t.Fatal("source transaction could commit after integrity loss", err)
		}
		var modified bool
		if err := harness.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE display_name='must roll back after content loss')`).Scan(&modified); err != nil || modified {
			t.Fatal("source write escaped rollback", err)
		}
		if health, missing := classification(key, "1"); health != "missing" || missing == nil || *missing != "storage_loss" {
			t.Fatal("wrong classification", health, missing)
		}
		// An optional pack leaves the effective set; the set that held it is
		// replaced, and no member for the key remains current.
		if current := consumer.ResolveCurrentPackSet(ctx); current.Error != nil || current.Value.ID == set.Value.ID {
			t.Fatal("invalidation did not replace the effective set", current.Error)
		}
		if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_current_set s JOIN reference_pack_set_members m USING(pack_set_id) WHERE m.pack_key=$1`, key) != 0 {
			t.Fatal("invalidated optional pack is still in the effective set")
		}
		if result := consumer.GetPackDescriptor(ctx, request); result.Error == nil || result.Error.Code != "pack_unavailable" {
			t.Fatal("invalidated content was served", result.Error)
		}
		if count := invalidations(key, "1"); count != 1 {
			t.Fatal("byte-read detection not published exactly once", count)
		}
	})
}

func TestRequiredBaseLossClearsSelectionAndBlocksReadiness_Integration(t *testing.T) {
	ctx := context.Background()
	runtime := appsupport.StartRuntime(t)
	harness := startReferencePackServer(t, runtime, "reference-pack-base-loss")
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	storage, err := referenceassembly.NewRootStorage(harness.Server.Config.Roots.TemporaryWork.Path, harness.Server.Config.Roots.ReferencePackStorage.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	codec := pagination.NewCodec([32]byte([]byte(strings.Repeat("b", 32))))
	consumer, err := reference_data.NewConsumer(harness.Pool, storage, codec, time.Now, consumerIntegrityOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	base := consumer.ResolveCurrentPackSet(ctx)
	if base.Error != nil {
		t.Fatal(base.Error)
	}
	ready := func(want int) {
		t.Helper()
		response, err := http.Get(harness.Server.HTTP.URL + "/readyz")
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != want {
			t.Fatalf("readiness = %d, want %d", response.StatusCode, want)
		}
	}
	ready(http.StatusOK)
	scan := func() error {
		return reference_data.ScanRetainedVersions(ctx, harness.Pool, storage, time.Now, consumerIntegrityOptions(t))
	}
	// The scan covers the current set and pinned sets. A pin keeps the Base
	// set in its scope after the first loss clears the current selection.
	pin, err := harness.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reference_data.PinCurrentTx(ctx, pin, "test_snapshot", uuid.NewString(), uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := pin.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// A second historical loss must remain attributable after the current set
	// is already absent. Repeated passes must not multiply attestations.
	for _, key := range []string{"type_registry.host", "type_registry.evidence"} {
		version := ""
		for _, member := range base.Value.Members {
			if member.Key == key {
				version = member.Version
			}
		}
		if version == "" {
			t.Fatal("missing Base fixture")
		}
		removeStoredBundle(t, harness, key, version)
		for range 2 {
			if err := scan(); err != nil {
				t.Fatal(err)
			}
			result := consumer.GetPackEntry(ctx, reference_data.GetPackEntryRequest{PackSetID: base.Value.ID, PackKey: key, EntryID: "unknown"})
			if result.Error == nil || result.Error.Code != "pack_unavailable" {
				t.Fatal("lost built-in remained usable", result)
			}
		}
		if got := queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_candidates WHERE pack_key=$1 AND pack_version=$2 AND health='missing' AND missing_reason='storage_loss'`, key, version); got != 1 {
			t.Fatal("definitive loss rolled back")
		}
		if got := queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_events WHERE event_kind='payload_invalidation' AND pack_key=$1 AND pack_version=$2 AND convert_from(canonical_attestation,'UTF8')::jsonb->'resulting_pack_set_id'='null'::jsonb`, key, version); got != 1 {
			t.Fatal("loss attestation not durable and idempotent", got)
		}
		ready(http.StatusServiceUnavailable)
	}
	if result := consumer.ResolveCurrentPackSet(ctx); result.Error == nil || result.Error.Code != "pack_unavailable" {
		t.Fatal("incomplete current selection was exposed")
	}
	if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_current_set WHERE pack_set_id IS NULL`) != 1 {
		t.Fatal("incomplete set was retained as current")
	}
	if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_sets WHERE pack_set_id=$1`, base.Value.ID) != 1 {
		t.Fatal("immutable historical set erased")
	}
	if err := reference_data.ValidateRequiredState(ctx, harness.Pool, storage, reference_data.DefaultLimits(), verificationtest.Lifetime(t)); err == nil {
		t.Fatal("startup validation accepted missing current selection")
	}
	requireReasonError(t, postAction(t, harness, admin, "/api/v1/reference-packs/refresh", "blocked-base-loss", ""), http.StatusConflict, "reference_pack_operation_rejected", "required_registry_gap")
	assignments := registryAssignments(t, harness.Pool, storage, codec, time.Now)
	tx, err := harness.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := assignments.BeginTx(ctx, tx); err == nil {
		t.Fatal("new registry mutation admitted without a current set")
	}
}

func TestUnavailableBasePreservesHealthyReplacement_Integration(t *testing.T) {
	ctx := context.Background()
	runtime := appsupport.StartRuntime(t)
	harness := startReferencePackServer(t, runtime, "reference-pack-inactive-base-loss")
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	storage, err := referenceassembly.NewRootStorage(harness.Server.Config.Roots.TemporaryWork.Path, harness.Server.Config.Roots.ReferencePackStorage.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	consumer, err := reference_data.NewConsumer(harness.Pool, storage, pagination.NewCodec([32]byte([]byte(strings.Repeat("h", 32)))), time.Now, consumerIntegrityOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	base := consumer.ResolveCurrentPackSet(ctx)
	if base.Error != nil {
		t.Fatal(base.Error)
	}
	version := ""
	for _, member := range base.Value.Members {
		if member.Key == "type_registry.host" {
			version = member.Version
		}
	}
	importReferencePack(t, harness, admin, "type_registry.host", "1", "healthy-replacement-import")
	httptestx.RequireSuccessEnvelope(t, postAction(t, harness, admin, "/api/v1/reference-packs/type_registry.host/1/activate", "healthy-replacement-activate", ""), http.StatusOK)
	current := consumer.ResolveCurrentPackSet(ctx)
	if current.Error != nil {
		t.Fatal(current.Error)
	}
	removeStoredBundle(t, harness, "type_registry.host", version)
	// The replaced Base set is neither current nor pinned, so it is outside the
	// integrity scan: a pass finds nothing. Its loss is published when a
	// detector that does cover it reports the version, as startup admission
	// does.
	if err := reference_data.ScanRetainedVersions(ctx, harness.Pool, storage, time.Now, consumerIntegrityOptions(t)); err != nil {
		t.Fatal(err)
	}
	if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_candidates WHERE pack_key='type_registry.host' AND pack_version=$1 AND health='verified_available'`, version) != 1 {
		t.Fatal("integrity scan checked a version outside the current and pinned sets")
	}
	if err := reference_data.InvalidateUnavailablePack(ctx, harness.Pool, storage, time.Now, consumerIntegrityOptions(t), "type_registry.host", version); err != nil {
		t.Fatal(err)
	}
	result := consumer.GetPackEntry(ctx, reference_data.GetPackEntryRequest{PackSetID: base.Value.ID, PackKey: "type_registry.host", EntryID: "unknown"})
	if result.Error == nil || result.Error.Code != "pack_unavailable" {
		t.Fatal("lost historical Base remained usable")
	}
	if got := consumer.ResolveCurrentPackSet(ctx); got.Error != nil || got.Value.ID != current.Value.ID {
		t.Fatal("inactive Base loss erased healthy replacement")
	}
	if err := reference_data.CheckReadyState(ctx, harness.Pool); err != nil {
		t.Fatal("healthy replacement blocked readiness", err)
	}
	requireReasonError(t, postAction(t, harness, admin, "/api/v1/reference-packs/type_registry.host/1/disable", "unsafe-disable", ""), http.StatusConflict, "reference_pack_operation_rejected", "required_registry_gap")
	if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_candidates WHERE pack_key='type_registry.host' AND pack_version='1' AND health='verified_available' AND NOT administratively_disabled`) != 1 {
		t.Fatal("rejected disablement changed state")
	}
	if got := consumer.ResolveCurrentPackSet(ctx); got.Error != nil || got.Value.ID != current.Value.ID {
		t.Fatal("rejected disablement cleared current set")
	}
}
