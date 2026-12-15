package incidentportability

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
)

type testMemberRead struct {
	member Member
	bytes  string
	closed bool
}

func (s *testMemberRead) Members() []Member { return []Member{s.member} }
func (s *testMemberRead) Member(path string) (Member, bool) {
	return s.member, path == s.member.Path
}
func (s *testMemberRead) OpenMember(context.Context, string) (io.ReadCloser, Member, error) {
	return &closeTrackingRead{Reader: strings.NewReader(s.bytes), close: func() { s.closed = true }}, s.member, nil
}

type closeTrackingRead struct {
	io.Reader
	close func()
}

func (r *closeTrackingRead) Close() error { r.close(); return nil }

func TestPreparedMemberChecksMetadataAndActualBytes_Unit(t *testing.T) {
	t.Run("binding looks each path up without listing the source", func(t *testing.T) {
		source := &lookupOnlyMembers{t: t, members: map[string]Member{
			"data/a.ndjson": {Path: "data/a.ndjson", ByteSize: 1},
			"data/b.ndjson": {Path: "data/b.ndjson", ByteSize: 2},
		}}
		bound, err := BindMembers(source, []string{"data/b.ndjson", "data/a.ndjson"})
		if err != nil || source.lookups != 2 {
			t.Fatalf("bind = %v after %d lookups; want two lookups", err, source.lookups)
		}
		if member, ok := bound.Member("data/b.ndjson"); !ok || member.ByteSize != 2 {
			t.Fatalf("bound lookup = %v, %v", member, ok)
		}
		if _, ok := bound.Member("data/c.ndjson"); ok {
			t.Fatal("bound lookup found an unbound path")
		}
		var failure *VerificationFailure
		if _, err := BindMembers(source, []string{"data/c.ndjson"}); !errors.As(err, &failure) || failure.ReasonCode != "missing_required_file" {
			t.Fatalf("absent path = %v; want missing_required_file", err)
		}
	})
	raw := "{\"value\":1}\n"
	digest := sha256.Sum256([]byte(raw))
	expected := Member{Path: "data/source.ndjson", ByteSize: int64(len(raw)), SHA256: hex.EncodeToString(digest[:])}
	for _, name := range []string{"valid", "changed descriptor", "substituted bytes", "truncated", "overlong", "cancelled"} {
		t.Run(name, func(t *testing.T) {
			source := &testMemberRead{member: expected, bytes: raw}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch name {
			case "changed descriptor":
				source.member.ByteSize++
			case "substituted bytes":
				source.bytes = strings.Replace(raw, "1", "2", 1)
			case "truncated":
				source.bytes = ""
			case "overlong":
				source.bytes += "{}\n"
			case "cancelled":
				cancel()
			}
			calls := 0
			err := WalkMember(ctx, source, expected, func(map[string]any) error { calls++; return nil })
			if !source.closed {
				t.Fatal("member was not closed")
			}
			if name == "valid" {
				if err != nil || calls != 1 {
					t.Fatal(calls, err)
				}
				return
			}
			if name == "cancelled" {
				if !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
				return
			}
			var failure *VerificationFailure
			if !errors.As(err, &failure) || failure.ReasonCode != "checksum_mismatch" {
				t.Fatal(err)
			}
			if name == "changed descriptor" && calls != 0 {
				t.Fatal("changed descriptor reached owner")
			}
		})
	}
	t.Run("seal-verified readers are hashed once", checkSealVerifiedReaders)
}

// lookupOnlyMembers answers lookups and fails the test if listed.
type lookupOnlyMembers struct {
	t       *testing.T
	members map[string]Member
	lookups int
}

func (m *lookupOnlyMembers) Members() []Member {
	m.t.Fatal("binding listed every member")
	return nil
}

func (m *lookupOnlyMembers) Member(path string) (Member, bool) {
	m.lookups++
	member, ok := m.members[path]
	return member, ok
}

func (m *lookupOnlyMembers) OpenMember(context.Context, string) (io.ReadCloser, Member, error) {
	return nil, Member{}, errors.New("not opened")
}
