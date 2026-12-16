package reportcomposition

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestCompositionCanonicalDigests_Unit(t *testing.T) {
	// Independently stated UTF-8 bytes and Python hashlib SHA-256 vector.
	canonical := []byte("{\"n\":9007199254740991,\"nested\":{\"text\":\"R&D <review>\u2028\u2029\"},\"schema_id\":\"cartulary.report_composition.v1\"}")
	const expected = "1f4becedac6db2d612b1c5e19957c8f26fd7bfc81d0b302e8af6fb5a0f50361d"
	for _, member := range []string{"composition_sha256", "preview_source_sha256"} {
		raw := append(append([]byte(nil), canonical[:len(canonical)-1]...), []byte(",\""+member+"\":\"ignored\"}")...)
		digest := compositionDigest
		if member == "preview_source_sha256" {
			digest = previewSourceDigest
		}
		got, err := digest(raw)
		if err != nil || got != expected {
			t.Fatalf("%s digest = %s, %v", member, got, err)
		}
		changed := bytes.ReplaceAll(raw, []byte("R&D"), []byte("R and D"))
		if altered, err := digest(changed); err != nil || altered == expected {
			t.Fatal("altered content not distinguished", err)
		}
		for _, invalid := range []string{`null`, `[]`, `{"x":1,"x":2}`, `{"nested":{"x":1,"x":2}}`, `{"n":1.0}`, `{"n":1e0}`, `{"n":-0}`, `{"n":9007199254740992}`, `{"x":"\ud800"}`, "{\"x\":\"\xff\"}"} {
			if _, err := digest([]byte(invalid)); err == nil {
				t.Errorf("%s admitted %q", member, invalid)
			}
		}
	}
	record := resourceRecord{CompositionID: uuid.MustParse("10000000-0000-4000-8000-000000000001"), IncidentID: uuid.MustParse("20000000-0000-4000-8000-000000000002"), TemplateID: "template", TemplateVersion: "1", DraftVersion: 1, Draft: storedDraft(`[]`, `[]`, `[]`)}
	data, sha, err := canonicalComposition(record, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := compositionDigest(data); err != nil || got != sha {
		t.Fatal("immutable digest", got, err)
	}
	const expectedComposition = `{"authored_against_snapshot_id":null,"authored_texts":[],"composition_id":"10000000-0000-4000-8000-000000000001","composition_sha256":"6a79f96bb86f31c263169d3d5e32c58a8f3fffb11a31d047e0653fcc40bf7f0b","composition_version":"v1","deck_ops":[],"diagram_decls":[],"incident_id":"20000000-0000-4000-8000-000000000002","schema_id":"cartulary.report_composition.v1","template_id":"template","template_version":"1"}`
	if string(data) != expectedComposition {
		t.Fatalf("immutable canonical bytes = %s", data)
	}
	if summary := inlineSummary(t, record, data); !summary.Valid || summary.CompositionSHA256 == nil || *summary.CompositionSHA256 != sha {
		t.Fatal("inline digest disagrees with version creation", summary)
	}
	// A schema-valid, record-bound content change under the stale declared
	// digest can only be rejected by the digest stage.
	for name, altered := range map[string][]byte{
		"declared digest": bytes.Replace(data, []byte(sha), []byte(strings.Repeat("0", 64)), 1),
		"content":         bytes.Replace(data, []byte(`"authored_against_snapshot_id":null`), []byte(`"authored_against_snapshot_id":"snapshot-1"`), 1),
	} {
		if bytes.Equal(altered, data) {
			t.Fatalf("%s alteration did not change the bytes", name)
		}
		summary := inlineSummary(t, record, altered)
		issues := summary.Issues
		if summary.Valid || summaryStage(summary) != "canonical_digest_validation" || len(issues) != 1 || issues[0].Code != "composition_digest_mismatch" {
			t.Fatalf("%s alteration: %v, want only composition_digest_mismatch", name, summary)
		}
	}
	version := &versionRecord{CompositionID: record.CompositionID, CanonicalComposition: data, CompositionSHA256: sha, CompositionVersion: 1}
	if !versionSummary(t, record, *version).Valid {
		t.Fatal("valid retained version rejected")
	}
	// The version lookup reads a version under its resource, so a row of
	// another composition never reaches validation; the bytes' own identity
	// is bound instead.
	for _, change := range []func(*versionRecord){
		func(v *versionRecord) { v.CompositionVersion++ },
		func(v *versionRecord) { v.CompositionSHA256 = strings.Repeat("0", 64) },
		func(v *versionRecord) {
			object, _ := decodeCompositionObject(v.CanonicalComposition)
			object["deck_ops"] = []any{map[string]any{"op_id": "bad", "op_kind": "raw_markdown", "on_unresolved": "fail", "payload": map[string]any{}}}
			v.CanonicalComposition = resealRenderSource(t, object, "composition_sha256")
			v.CompositionSHA256, _ = compositionDigest(v.CanonicalComposition)
		},
	} {
		altered := *version
		change(&altered)
		if versionSummary(t, record, altered).Valid {
			t.Fatal("retained version validation accepted changed identity or a rehashed invalid body")
		}
	}
	for _, kind := range []string{"draft", "version"} {
		var selected *versionRecord
		if kind == "version" {
			selected = version
		}
		source, expected, _, compositionSHA, err := previewSource(record, selected, PreviewRequest{SourceKind: kind})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := previewSourceDigest(source); err != nil || got != expected {
			t.Fatal("preview digest", got, err)
		}
		if (kind == "draft") != (compositionSHA == nil) {
			t.Fatal("preview/release digest conflated")
		}
	}
	// Original raw tokens must survive until strict admission, including persisted data.
	for _, raw := range []string{`[{"n":1.0}]`, `[{"n":1,"n":2}]`, `[{"x":"\ud800"}]`} {
		record.Draft = storedDraft(`[]`, `[]`, raw)
		if _, _, err := canonicalComposition(record, 1); err == nil {
			t.Errorf("composition repaired %s", raw)
		}
		if _, _, _, _, err := previewSource(record, nil, PreviewRequest{SourceKind: "draft"}); err == nil {
			t.Errorf("preview repaired %s", raw)
		}
		// The member map holds the raw token, as one a body reader passed on.
		members := map[string]json.RawMessage{"client_txn_id": json.RawMessage(`"c"`), "template_id": json.RawMessage(`"t"`), "template_version": json.RawMessage(`"1"`), "authored_texts": json.RawMessage(raw)}
		if _, err := decodeBody(members, decodeCreateDraftRequest); err == nil || answerOf(err).Status != 400 {
			t.Errorf("invalid raw input response: %#v", err)
		}
	}
	omitted, e1 := decodeBody(testMembers(`{"client_txn_id":"same","template_id":"template","template_version":"1"}`), decodeCreateDraftRequest)
	explicit, e2 := decodeBody(testMembers(`{"client_txn_id":"same","template_id":"template","template_version":"1","deck_ops":[],"diagram_decls":[],"authored_texts":[]}`), decodeCreateDraftRequest)
	if e1 != nil || e2 != nil || !bytes.Equal(omitted.Normalized, explicit.Normalized) {
		t.Fatal("default materialization drift", e1, e2)
	}
}

// TestCompositionFreezeVerifiesPersistedBytes_Unit is REQ-RC-042's check
// condition by condition: freeze acknowledges a version only when storage
// returned the bytes and digest it computed, and the digest recomputes from
// those bytes. Each case breaks one condition and keeps the others, except
// that stored bytes no reader accepts also have no digest to recompute, so
// that case breaks the read and the recomputation together: no input
// isolates the read. The integration test proves that a refusal rolls the
// version back.
func TestCompositionFreezeVerifiesPersistedBytes_Unit(t *testing.T) {
	computed := []byte(goldenComposition)
	zeros := strings.Repeat("0", 64)
	if err := verifyPersistedVersion(versionRecord{CompositionSHA256: goldenCompositionSHA256, CanonicalComposition: computed}, computed, goldenCompositionSHA256); err != nil {
		t.Fatal("the version freeze computed was refused", err)
	}
	// The digest excludes its own member, so these bytes recompute to the
	// same digest and differ from what freeze computed only in that member.
	resealed := []byte(strings.Replace(goldenComposition, goldenCompositionSHA256, zeros, 1))
	for name, broken := range map[string]struct {
		persisted versionRecord
		computed  []byte
		digest    string
	}{
		"stored bytes differ":       {versionRecord{CompositionSHA256: goldenCompositionSHA256, CanonicalComposition: resealed}, computed, goldenCompositionSHA256},
		"stored digest differs":     {versionRecord{CompositionSHA256: zeros, CanonicalComposition: computed}, computed, goldenCompositionSHA256},
		"digest does not recompute": {versionRecord{CompositionSHA256: zeros, CanonicalComposition: computed}, computed, zeros},
		"stored bytes unreadable":   {versionRecord{CompositionSHA256: goldenCompositionSHA256, CanonicalComposition: []byte(`{"x":1,"x":2}`)}, []byte(`{"x":1,"x":2}`), goldenCompositionSHA256},
	} {
		err := verifyPersistedVersion(broken.persisted, broken.computed, broken.digest)
		if answer := answerOf(err); answer == nil || answer.Status != http.StatusConflict || answer.Details["validation_code"] != "composition_digest_mismatch" {
			t.Errorf("%s: %v, want 409 composition_digest_mismatch", name, err)
		}
	}
}
