package imports

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

func TestCSVSourceAdmissionIsTargetNeutral(t *testing.T) {
	s := &service{limits: Limits{MaxCSVSourceBytes: 1024, MaxRows: 1, MaxColumns: 1, MaxCells: 1}}
	for _, content := range []string{"", "a,b\n1,2\n3,4\n", "header\nliteral\"quote\n", "header\n\"unclosed", "header\n\xff"} {
		if apiErr := s.admitUploadedSourceSize(uploadedSource{Kind: sourceFileKindCSV, ByteSize: int64(len(content))}); apiErr != nil {
			t.Fatalf("source admission rejected %q: %#v", content, apiErr)
		}
		var units []discoveredUnit
		err := s.discoverImportUnits(context.Background(), sourceFileKindCSV, []byte(content), func(unit discoveredUnit) error {
			units = append(units, unit)
			return nil
		})
		if err != nil || len(units) != 1 {
			t.Fatalf("source admission interpreted %q: %v", content, err)
		}
		u := units[0]
		if u.LocatorKind != "csv_file" || u.SourceRectA1 != "" || u.Columns != nil || u.SourceRows != nil || u.PreviewRows != nil {
			t.Fatal("source admission fabricated a projection")
		}
	}
	if apiErr := s.admitUploadedSourceSize(uploadedSource{Kind: sourceFileKindCSV, ByteSize: 1025}); apiErr == nil {
		t.Fatal("CSV byte overflow admitted")
	}
	for _, body := range []string{`{}`, `{"target_kind":"network_flow_table","extension_profile_id":null}`, `{"target_kind":"network_flow_table","extension_profile_id":"network_flow_activity","client_txn_id":"no"}`} {
		if _, err := decodeSourceInspectionRequest(strings.NewReader(body)); err == nil {
			t.Fatalf("invalid inspection request admitted: %s", body)
		}
	}
}

// zeroSource is an upload part of remaining zero bytes that exists only as a
// count, so an oversized source costs the test no memory either.
type zeroSource struct{ remaining int64 }

func (z *zeroSource) Read(p []byte) (int, error) {
	if z.remaining == 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > z.remaining {
		p = p[:z.remaining]
	}
	clear(p)
	z.remaining -= int64(len(p))
	return len(p), nil
}

// memorySourceStaging stands in for the temporary_work root. It enforces the
// write bound, counts open stages and records the largest staged source.
type memorySourceStaging struct {
	fail    error
	open    int
	largest int64
}

func (m *memorySourceStaging) StageSource(_ context.Context, maxBytes int64, write func(io.Writer) error) (io.ReadCloser, error) {
	if m.fail != nil {
		return nil, m.fail
	}
	buffer := &boundedStage{remaining: maxBytes}
	if err := write(buffer); err != nil {
		return nil, err
	}
	m.open++
	m.largest = max(m.largest, int64(buffer.data.Len()))
	return &memoryStage{Reader: bytes.NewReader(buffer.data.Bytes()), staging: m}, nil
}

type boundedStage struct {
	data      bytes.Buffer
	remaining int64
}

func (b *boundedStage) Write(p []byte) (int, error) {
	if int64(len(p)) > b.remaining {
		return 0, errors.New("stage bound exceeded")
	}
	b.remaining -= int64(len(p))
	return b.data.Write(p)
}

type memoryStage struct {
	*bytes.Reader
	staging *memorySourceStaging
	closed  bool
}

func (m *memoryStage) Close() error {
	if !m.closed {
		m.closed = true
		m.staging.open--
	}
	return nil
}

// failingPart is an upload body whose read fails after its content.
type failingPart struct{ content io.Reader }

func (f failingPart) Read(p []byte) (int, error) {
	n, err := f.content.Read(p)
	if errors.Is(err, io.EOF) {
		return n, errors.New("connection reset")
	}
	return n, err
}

func TestUploadedSourceRetentionIsBounded(t *testing.T) {
	limits := Limits{MaxCSVSourceBytes: 16, MaxXLSXSourceBytes: 32}
	receive := func(t *testing.T, part io.Reader, limits Limits) (uploadedSource, string, *memorySourceStaging) {
		t.Helper()
		staging := &memorySourceStaging{}
		s := &service{limits: limits, sourceStaging: staging}
		var source uploadedSource
		digest, err := s.receiveUploadedSource(context.Background(), part, &source)
		if err != nil {
			t.Fatalf("receive: %v", err)
		}
		return source, digest, staging
	}
	staged := func(t *testing.T, source *uploadedSource) []byte {
		t.Helper()
		if source.Staged == nil {
			t.Fatal("source was not staged")
		}
		data, err := io.ReadAll(source.Staged)
		if err != nil {
			t.Fatalf("read staged source: %v", err)
		}
		return data
	}
	for _, tc := range []struct {
		name    string
		content string
		kind    string
	}{
		{"empty", "", sourceFileKindCSV},
		{"shorter than the signature", "ab", sourceFileKindCSV},
		{"csv at its ceiling", strings.Repeat("c", 16), sourceFileKindCSV},
		{"xlsx signature selects the larger ceiling", "PK\x03\x04" + strings.Repeat("x", 28), sourceFileKindXLSX},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, digest, staging := receive(t, strings.NewReader(tc.content), limits)
			want := sha256.Sum256([]byte(tc.content))
			if source.Kind != tc.kind || source.ByteSize != int64(len(tc.content)) || !bytes.Equal(staged(t, &source), []byte(tc.content)) || digest != hex.EncodeToString(want[:]) {
				t.Fatalf("received %+v digest %q", source, digest)
			}
			if err := source.Close(); err != nil || staging.open != 0 || source.Staged != nil {
				t.Fatalf("closing the source left %d stages open: %v", staging.open, err)
			}
		})
	}
	for _, tc := range []struct {
		name   string
		prefix string
		size   int64
		kind   string
		reason string
		bound  int64
	}{
		{"csv one byte over", "", 17, sourceFileKindCSV, "csv_source_too_large", 16},
		{"xlsx one byte over", "PK\x03\x04", 33, sourceFileKindXLSX, "xlsx_source_too_large", 32},
		{"csv at twice its ceiling is counted, not kept", "", 32, sourceFileKindCSV, "csv_source_too_large", 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rest := &zeroSource{remaining: tc.size - int64(len(tc.prefix))}
			source, digest, staging := receive(t, io.MultiReader(strings.NewReader(tc.prefix), rest), limits)
			if source.Kind != tc.kind || source.ByteSize != tc.size || source.Staged != nil || digest != "" {
				t.Fatalf("oversized source kept or miscounted: kind=%s size=%d digest=%q", source.Kind, source.ByteSize, digest)
			}
			if staging.open != 0 || staging.largest > tc.bound {
				t.Fatalf("oversized source left %d stages open and staged %d bytes", staging.open, staging.largest)
			}
			s := &service{limits: limits}
			apiErr := s.admitUploadedSourceSize(source)
			if apiErr == nil || apiErr.Details["reason_code"] != tc.reason || apiErr.Details["requested_byte_size"] != tc.size {
				t.Fatalf("oversized source rejection = %#v", apiErr)
			}
		})
	}
	t.Run("a source past twice its ceiling is cut off", func(t *testing.T) {
		staging := &memorySourceStaging{}
		s := &service{limits: limits, sourceStaging: staging}
		rest := &zeroSource{remaining: 8 << 20}
		var source uploadedSource
		digest, err := s.receiveUploadedSource(context.Background(), rest, &source)
		if !errors.Is(err, errSourceOverrun) || digest != "" || source.Staged != nil || staging.open != 0 || source.ByteSize != 33 {
			t.Fatalf("overrun = %v, source %+v, open stages %d", err, source, staging.open)
		}
		if read := 8<<20 - rest.remaining; read > 64<<10 {
			t.Fatalf("overrun read %d bytes of the part", read)
		}
		apiErr := s.admitUploadedSourceSize(source)
		if apiErr == nil || apiErr.Details["reason_code"] != "csv_source_too_large" || apiErr.Details["requested_byte_size"] != int64(33) {
			t.Fatalf("overrun rejection = %#v", apiErr)
		}
	})
	t.Run("a cancelled request is the client's fault", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		s := &service{limits: limits, sourceStaging: &memorySourceStaging{fail: context.Canceled}}
		var source uploadedSource
		if _, err := s.receiveUploadedSource(ctx, strings.NewReader("a,b\n"), &source); err == nil || errors.Is(err, errSourceStaging) || source.Staged != nil {
			t.Fatalf("cancelled staging = %v", err)
		}
	})
	t.Run("maximum ceiling does not overflow", func(t *testing.T) {
		source, _, _ := receive(t, strings.NewReader("a,b\n"), Limits{MaxCSVSourceBytes: math.MaxInt64, MaxXLSXSourceBytes: math.MaxInt64})
		if string(staged(t, &source)) != "a,b\n" || source.ByteSize != 4 {
			t.Fatalf("maximum ceiling truncated the source: %+v", source)
		}
	})
	t.Run("a staging failure is a server fault", func(t *testing.T) {
		s := &service{limits: limits, sourceStaging: &memorySourceStaging{fail: errors.New("no space left on device")}}
		var source uploadedSource
		if _, err := s.receiveUploadedSource(context.Background(), strings.NewReader("a,b\n"), &source); !errors.Is(err, errSourceStaging) || source.Staged != nil {
			t.Fatalf("staging failure = %v", err)
		}
	})
	t.Run("a failed body read is the client's fault", func(t *testing.T) {
		for _, content := range []string{"a,b\n", strings.Repeat("c", 40)} {
			staging := &memorySourceStaging{}
			s := &service{limits: limits, sourceStaging: staging}
			var source uploadedSource
			_, err := s.receiveUploadedSource(context.Background(), failingPart{content: strings.NewReader(content)}, &source)
			if err == nil || errors.Is(err, errSourceStaging) || source.Staged != nil || staging.open != 0 {
				t.Fatalf("body read failure after %d bytes = %v, open stages %d", len(content), err, staging.open)
			}
		}
	})
}
