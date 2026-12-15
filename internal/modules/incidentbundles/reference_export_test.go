package incidentbundles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/platform/archivepolicy"
)

type unreadableContainer struct{ read bool }

func (r *unreadableContainer) Read([]byte) (int, error) {
	r.read = true
	return 0, errors.New("unexpected allocation/read")
}

func testBoundedContainerExport(t *testing.T) {
	t.Helper()
	limits := Limits{Archives: archivepolicy.Limits{MaxMembers: 5, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 10}}
	files := newArchiveTestMembers(t, limits)
	if _, err := files.WriteMember(context.Background(), "data/existing", bytes.NewReader([]byte("1234"))); err != nil {
		t.Fatal(err)
	}
	sink := boundedContainerSink(files)
	denied := &unreadableContainer{}
	if err := sink(context.Background(), "ext/reference_packs/over", 7, denied); err == nil || denied.read {
		t.Fatal("over-budget container read")
	}
	if err := sink(context.Background(), "ext/reference_packs/exact", 6, bytes.NewReader([]byte("123456"))); err != nil {
		t.Fatal("exact remaining budget rejected", err)
	}
	wantMembers := []incidentportability.Member{
		{Path: "data/existing", ByteSize: 4, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("1234")))},
		{Path: "ext/reference_packs/exact", ByteSize: 6, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("123456")))},
	}
	if got := files.Members(); !slices.Equal(got, wantMembers) {
		t.Fatalf("members=%+v want=%+v", got, wantMembers)
	}
	for path, want := range map[string]string{"data/existing": "1234", "ext/reference_packs/exact": "123456"} {
		got, err := incidentportability.ReadControl(t.Context(), files, path, 6)
		if err != nil || string(got) != want {
			t.Fatalf("member %s bytes=%q want=%q err=%v", path, got, want, err)
		}
	}
	if err := sink(context.Background(), "ext/reference_packs/next", 1, denied); err == nil || denied.read {
		t.Fatal("cumulative budget not enforced")
	}
	for _, body := range []string{"12", "1234"} {
		target := newArchiveTestMembers(t, limits)
		if err := boundedContainerSink(target)(context.Background(), "ext/reference_packs/length", 3, bytes.NewReader([]byte(body))); err == nil || len(target.members) != 0 {
			t.Fatal("short/long stream published")
		}
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := boundedContainerSink(newArchiveTestMembers(t, limits))(canceled, "ext/reference_packs/canceled", 1, denied); !errors.Is(err, context.Canceled) || denied.read {
		t.Fatal("canceled stream read", err)
	}
	memberLimits := limits
	memberLimits.Archives.MaxMembers = 2
	if err := boundedContainerSink(newArchiveTestMembers(t, memberLimits))(context.Background(), "ext/reference_packs/member", 1, denied); err == nil || denied.read {
		t.Fatal("outer metadata members not counted")
	}
	// Whole archive construction includes its actual generated manifest and
	// checksum bytes in the export limit, beyond the container copy budget.
	input := manifestInput{BundleID: "22222222-2222-4222-8222-222222222222", IncidentID: "11111111-1111-4111-8111-111111111111", IncidentKey: "LIMIT", ExportedAt: "2026-10-03T00:00:00Z", ReferencePackMode: referencePackModeRefsOnly}
	source := minimalRequiredBundleFiles()
	archive, err := buildFixtureBundleArchive(t, input, source)
	if err != nil {
		t.Fatal(err)
	}
	members := archive.members.Members()
	total := int64(0)
	for _, member := range members {
		total += member.ByteSize
	}
	boundary := Limits{Archives: archivepolicy.Limits{MaxMembers: int64(len(members)), MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: total}}
	if _, err := buildFixtureBundleArchiveWithin(t, boundary, input, source); err != nil {
		t.Fatal("complete export equality rejected", err)
	}
	boundary.IncidentBundles.MaxExtractedBytes--
	if _, err := buildFixtureBundleArchiveWithin(t, boundary, input, source); err == nil {
		t.Fatal("metadata bytes escaped export limit")
	}
	var _ io.Reader = denied
}
