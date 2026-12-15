package incidentbundles

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
)

// TestExportSnapshotAndMemberIndex_Unit holds the export's snapshot order and
// the member store's index: blob bytes are copied only after the snapshot
// that listed them commits, a failed snapshot still rolls back after its
// context ends, and listing a member store sorts it once per write.
func TestExportSnapshotAndMemberIndex_Unit(t *testing.T) {
	t.Run("blobs are copied after the snapshot commits", func(t *testing.T) {
		tx := &recordingSnapshotTx{}
		stop := errors.New("copy observed")
		blobs := &orderedBlobPort{tx: tx, stop: stop}
		_, err := exportBuilderForTest(t, tx, blobs, nil).build(context.Background(), exportScopeForTest(t), uuid.New(), exportSelection{ReferencePackMode: referencePackModeRefsOnly}, testBundleID, time.Now())
		if !errors.Is(err, stop) {
			t.Fatalf("build = %v; want the copy's own error", err)
		}
		if !blobs.listedInSnapshot || !blobs.copiedAfterCommit {
			t.Fatalf("listed in the snapshot %v, copied after commit %v; want both", blobs.listedInSnapshot, blobs.copiedAfterCommit)
		}
	})

	t.Run("a failed snapshot rolls back after its context ends", func(t *testing.T) {
		tx := &recordingSnapshotTx{}
		ctx, cancel := context.WithCancel(context.Background())
		_, err := exportBuilderForTest(t, tx, &orderedBlobPort{tx: tx}, cancel).build(ctx, exportScopeForTest(t), uuid.New(), exportSelection{ReferencePackMode: referencePackModeRefsOnly}, testBundleID, time.Now())
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("build = %v; want the cancelled export", err)
		}
		if !tx.rolledBack || tx.rollbackContextErr != nil || tx.committed {
			t.Fatalf("rolled back %v with context error %v, committed %v; want a rollback on a live context", tx.rolledBack, tx.rollbackContextErr, tx.committed)
		}
	})

	t.Run("a member store sorts its listing once per write", func(t *testing.T) {
		members, err := newMemberStore(exportOperationID(testBundleID), exportScopeForTest(t), archiveBound{testLimits()})
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"data/b", "data/a"} {
			if _, err := members.WriteMember(context.Background(), path, strings.NewReader(path)); err != nil {
				t.Fatal(err)
			}
		}
		listed := members.Members()
		listed[0].Path = "changed"
		if again := members.Members(); again[0].Path != "data/a" || again[1].Path != "data/b" {
			t.Fatalf("listing = %v; want path order, unchanged by the caller", again)
		}
		if _, err := members.WriteMember(context.Background(), "data/0", strings.NewReader("0")); err != nil {
			t.Fatal(err)
		}
		if paths := memberPaths(members.Members()); !slices.Equal(paths, []string{"data/0", "data/a", "data/b"}) {
			t.Fatalf("listing after a write = %v; want the new member in order", paths)
		}
		if member, ok := members.Member("data/a"); !ok || member.ByteSize != int64(len("data/a")) {
			t.Fatalf("lookup = %v, %v", member, ok)
		}
		if _, ok := members.Member("data/absent"); ok {
			t.Fatal("lookup found an absent member")
		}
	})
}

var testBundleID = uuid.MustParse("00000000-0000-4000-8000-0000000000b1")

func memberPaths(members []incidentportability.Member) []string {
	paths := make([]string, len(members))
	for i, member := range members {
		paths[i] = member.Path
	}
	return paths
}

func exportScopeForTest(t *testing.T) *stagedobjects.Scope {
	t.Helper()
	scope, err := stagedobjects.NewScope(exportOperationID(testBundleID), ProfileID, &portabilityAllocatorFake{})
	if err != nil {
		t.Fatal(err)
	}
	return scope
}

// exportBuilderForTest builds over one source port, the incident's, which
// writes every required structured file. cancel, when set, ends the export's
// context inside that port, which then fails.
func exportBuilderForTest(t *testing.T, tx *recordingSnapshotTx, blobs BlobPortability, cancel context.CancelFunc) bundleBuilder {
	t.Helper()
	return bundleBuilder{
		limits:             testLimits(),
		artifactReferences: noArtifactReferences{},
		pool:               recordingSnapshots{tx: tx},
		blobPort:           blobs,
		portability:        noPortability{},
		sourceCatalog:      fixedSourceCatalog{incidentSourcePort{cancel: cancel}},
		referencePacks:     noReferencePacks{},
	}
}

// recordingSnapshotTx records how the export's snapshot ends.
type recordingSnapshotTx struct {
	pgx.Tx
	committed          bool
	rolledBack         bool
	rollbackContextErr error
}

func (tx *recordingSnapshotTx) Commit(context.Context) error {
	tx.committed = true
	return nil
}

func (tx *recordingSnapshotTx) Rollback(ctx context.Context) error {
	if tx.committed {
		return pgx.ErrTxClosed
	}
	tx.rolledBack, tx.rollbackContextErr = true, ctx.Err()
	return nil
}

type recordingSnapshots struct{ tx *recordingSnapshotTx }

func (s recordingSnapshots) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) { return s.tx, nil }

// orderedBlobPort records whether the blob list was read inside the snapshot
// and the copy ran after it committed. stop ends the build at the copy.
type orderedBlobPort struct {
	recordingBlobPortability
	tx                                  *recordingSnapshotTx
	stop                                error
	listedInSnapshot, copiedAfterCommit bool
}

func (p *orderedBlobPort) ExportBlobFiles(context.Context, incidentportability.Queryer, uuid.UUID) (func(context.Context, incidentportability.MemberWriter) error, error) {
	p.listedInSnapshot = !p.tx.committed && !p.tx.rolledBack
	return func(context.Context, incidentportability.MemberWriter) error {
		p.copiedAfterCommit = p.tx.committed
		return p.stop
	}, nil
}

type fixedSourceCatalog []sourceport.Port

func (c fixedSourceCatalog) Ports() []sourceport.Port { return c }

type incidentSourcePort struct {
	sourceport.Port
	cancel context.CancelFunc
}

func (incidentSourcePort) Descriptor() sourceport.Descriptor {
	return sourceport.Descriptor{FamilyID: incidentSourceFamily}
}

func (p incidentSourcePort) Export(ctx context.Context, export sourceport.ExportContext) error {
	if p.cancel != nil {
		p.cancel()
		return ctx.Err()
	}
	for _, path := range requiredStructuredFiles {
		content := ""
		if path == "data/incident.json" {
			content = `{"incident_key":"SNAPSHOT"}`
		}
		if path == "data/actors.ndjson" || path == "data/reference_pack_refs.json" {
			continue // build writes these itself
		}
		if _, err := export.Members.WriteMember(ctx, path, strings.NewReader(content)); err != nil {
			return err
		}
	}
	return nil
}

type noArtifactReferences struct{ ArtifactReferenceSource }

func (noArtifactReferences) ReferenceBindingsTx(context.Context, pgx.Tx, uuid.UUID) ([]reference_data.SetBinding, error) {
	return nil, nil
}

type noReferencePacks struct {
	reference_data.IncidentReferences
}

func (noReferencePacks) ExportTx(context.Context, pgx.Tx, uuid.UUID, []reference_data.SetBinding) ([]byte, error) {
	return bytes.Clone([]byte("[]\n")), nil
}

func (noReferencePacks) ExportContentTx(context.Context, pgx.Tx, reference_data.IncidentReferenceExportRequest) ([]byte, error) {
	return nil, nil
}

type noPortability struct{ portabilityCoordinator }

func (noPortability) export(context.Context, ExportSnapshotQuery, uuid.UUID, incidentportability.MemberWriter, incidentportability.ActorReferences) error {
	return nil
}
