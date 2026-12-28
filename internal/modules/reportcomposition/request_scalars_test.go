package reportcomposition

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

// TestCompositionRequestScalars_Unit holds every request member to the scalar
// its table names (Tables 4-C and 6-B to 6-D): each bad value fails the
// decoder with composition_schema_invalid naming the member, and the boundary
// values pass. It also pins the order in which one admission of a body
// refuses it, and the normalized form of each route's request.
func TestCompositionRequestScalars_Unit(t *testing.T) {
	bodies := map[string]map[string]any{
		"create": {"client_txn_id": "c"},
		"save":   {"client_txn_id": "s", "base_draft_version": 1, "title": "Deck"},
		"retire": {"client_txn_id": "r", "base_draft_version": 1},
	}
	decode := func(route string, body map[string]any) error {
		t.Helper()
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		_, err = routeBody(route, testMembers(encoded))
		return err
	}
	with := func(route, member string, value any) map[string]any {
		body := maps.Clone(bodies[route])
		body[member] = value
		return body
	}
	for route, body := range bodies {
		if err := decode(route, body); err != nil {
			t.Fatalf("%s: valid body rejected: %#v", route, answerOf(err))
		}
	}

	// Table 4-C client_txn_id: nonblank, at most 128 UTF-8 bytes, no C0 or
	// C1 control. A key over the bound is the request's defect, never the
	// receipt store's.
	badTxnIDs := []any{"", " \t ", strings.Repeat("k", 129), strings.Repeat("k", 127) + "é", strings.Repeat("k", 4096), "a\u0007b", "a\u007fb", "a\u0085b", 7, nil}
	badPositive := []any{0, -1, 9007199254740992, 1.5, "1", nil}
	badTitles := []any{nil, 7, "a\nb", "a\tb", "a\u0085b", strings.Repeat("é", 201)}
	badDocuments := []any{nil, "deck", []any{}, map[string]any{}}
	for _, group := range []struct {
		members map[string]string
		bad     []any
	}{
		{map[string]string{"create": "client_txn_id", "save": "client_txn_id", "retire": "client_txn_id"}, badTxnIDs},
		{map[string]string{"save": "base_draft_version", "retire": "base_draft_version"}, badPositive},
		{map[string]string{"create": "title", "save": "title"}, badTitles},
	} {
		for route, member := range group.members {
			for _, value := range group.bad {
				expectRejection(t, route+" "+member+"="+string(mustJSON(t, value)), decode(route, with(route, member, value)), CodeSchemaInvalid, member)
			}
		}
	}
	for _, route := range []string{"create", "save"} {
		for _, value := range badDocuments {
			err := decode(route, with(route, "document", value))
			rejected := rejectionOf(err)
			if rejected == nil || rejected.code != CodeSchemaInvalid || !strings.HasPrefix(rejected.field, "document") {
				t.Errorf("%s document=%s: %#v", route, mustJSON(t, value), answerOf(err))
			}
		}
	}
	// A document member is checked as §15 says: its own path in field, and a
	// limit as a limit.
	tooLong := testDeckWith(textBlockJSON("b1", 0, strings.Repeat("a", maxTextCharacters+1)))
	for _, route := range []string{"create", "save"} {
		expectRejection(t, route+" limit", decode(route, with(route, "document", decoded(t, tooLong))), CodeLimitExceeded, "document.slides[0].rows[0].columns[0].blocks[0].text.content")
		expectRejection(t, route+" duplicate", decode(route, with(route, "document", decoded(t, testDeckWith(textBlockJSON("b1", 0, ""), textBlockJSON("b1", 0, ""))))),
			CodeDuplicateID, "document.slides[0].rows[0].columns[0].blocks[1].block_id")
	}
	// A save carries a title, a document or both.
	expectRejection(t, "save without title or document", decode("save", map[string]any{"client_txn_id": "s", "base_draft_version": 1}), CodeSchemaInvalid, "")
	// Boundary values each scalar admits.
	for _, accepted := range []struct {
		route, member string
		value         any
	}{
		{"create", "client_txn_id", strings.Repeat("k", 128)},
		{"create", "client_txn_id", strings.Repeat("k", 126) + "é"},
		{"create", "client_txn_id", " spaced key "},
		{"create", "client_txn_id", "κλειδί‍✓"},
		{"create", "title", ""},
		{"create", "title", strings.Repeat("é", 200)},
		{"create", "title", "<b>{{ title }}</b> https://example.invalid"},
		{"create", "document", decoded(t, testFullDeckJSON)},
		{"save", "base_draft_version", 9007199254740991},
		{"save", "document", decoded(t, testFullDeckJSON)},
		{"retire", "base_draft_version", 9007199254740991},
	} {
		if err := decode(accepted.route, with(accepted.route, accepted.member, accepted.value)); err != nil {
			t.Errorf("%s %s=%#v rejected: %#v", accepted.route, accepted.member, accepted.value, answerOf(err))
		}
	}
	// REQ-RC-019d: U+0000 at any depth, in a value or a member name, refuses
	// the body before any other member validation, naming the first
	// top-level member in byte order that holds it. A top-level name holding
	// it is not attributable. Only U+0000 is refused here; an escaped
	// backslash followed by "u0000", and other controls, are left to member
	// grammars.
	for _, nul := range []struct{ body, field string }{
		{`{"client_txn_id":"c\u0000"}`, "client_txn_id"},
		{`{"document":{"slides":[{"notes":"n\u0000"}]}}`, "document"},
		{`{"document":{"sl\u0000ides":[]}}`, "document"},
		{`{"zeta":"\u0000","alpha":["\u0000"],"mu":"clean"}`, "alpha"},
		{`{"a\u0000b":1,"client_txn_id":"c"}`, ""},
	} {
		_, rejected := admitBody(testMembers(nul.body))
		if rejected == nil {
			t.Errorf("%s: U+0000 admitted", nul.body)
			continue
		}
		expectRejection(t, nul.body, rejected, CodeSchemaInvalid, nul.field)
	}
	for _, clean := range []string{`{"client_txn_id":"c\\u0000"}`, `{"title":["\u0001","\u001f"]}`, `{}`} {
		if _, rejected := admitBody(testMembers(clean)); rejected != nil {
			t.Errorf("%s: refused as U+0000: %#v", clean, rejected)
		}
	}
	// The same request with several unknown members names the same one, the
	// first in byte order; a member of the retired model is unknown.
	for range 20 {
		err := decode("retire", map[string]any{"client_txn_id": "r", "base_draft_version": 1, "zeta": 1, "alpha": 1, "mu": 1})
		expectRejection(t, "unknown members", err, CodeSchemaInvalid, "alpha")
	}
	for _, retired := range []string{"template_id", "deck_ops", "diagram_decls", "authored_texts", "authored_against_snapshot_id"} {
		expectRejection(t, "create "+retired, decode("create", with("create", retired, []any{})), CodeSchemaInvalid, retired)
		expectRejection(t, "save "+retired, decode("save", with("save", retired, []any{})), CodeSchemaInvalid, retired)
	}
	// The body is admitted once, in this order: REQ-RC-019d, then unknown
	// members, then each member in its table's order, a number's spelling
	// being part of its member's grammar. Each body has two defects of
	// different kinds; the refusal names the one that order reaches first.
	t.Run("refusal order", func(t *testing.T) {
		for _, refused := range []struct{ name, route, body, field string }{
			{"nul-vs-number", "create", `{"aa":1.0,"client_txn_id":"x\u0000"}`, "client_txn_id"},
			{"nul-in-name-vs-value", "create", `{"\u0000k":1,"aa":"\u0000"}`, ""},
			{"two-nul", "create", `{"b":"\u0000","a":"\u0000"}`, "a"},
			{"nul-nested-key-vs-number", "create", `{"document":{"k\u0000":1},"aa":1.0}`, "document"},
			{"unknown-before-number", "retire", `{"zz":1,"base_draft_version":1.0,"client_txn_id":"r"}`, "zz"},
			{"table-order-over-number", "retire", `{"base_draft_version":1e0,"client_txn_id":7}`, "client_txn_id"},
			{"unknown-vs-missing", "create", `{"aa":true,"title":"t"}`, "aa"},
			{"unknown-before-nested-number", "create", `{"client_txn_id":"c","document":{"n":1e2},"zz":1}`, "zz"},
			{"table-order", "save", `{"title":"a\nb","client_txn_id":"","base_draft_version":0}`, "client_txn_id"},
			{"version-before-title", "save", `{"title":"a\nb","client_txn_id":"s","base_draft_version":0}`, "base_draft_version"},
			{"title-before-document", "save", `{"title":"a\nb","client_txn_id":"s","base_draft_version":1,"document":{}}`, "title"},
			{"key-blank", "retire", `{"client_txn_id":"   ","base_draft_version":1}`, "client_txn_id"},
		} {
			_, err := routeBody(refused.route, testMembers(refused.body))
			if err == nil {
				t.Errorf("%s: admitted", refused.name)
				continue
			}
			expectRejection(t, refused.name, err, CodeSchemaInvalid, refused.field)
		}
	})
	// The normalized form of each route's request is the idempotency
	// identity of every retained receipt: these bytes must not change. A
	// document stands for its digest, an omitted create member for its
	// default, and a member a save leaves unchanged for null.
	t.Run("normalized forms", func(t *testing.T) {
		empty, err := storeDeck(emptyDeck())
		if err != nil {
			t.Fatal(err)
		}
		full := mustAdmitDocument(t, testFullDeckJSON)
		for _, form := range []struct{ name, route, body, normalized string }{
			{"create-omitted", "create", `{"client_txn_id":"c-1 κλειδί ✓"}`, `{"client_txn_id":"c-1 κλειδί ✓","document_sha256":"` + empty.sha256 + `","title":""}`},
			{"create-defaults-explicit", "create", `{"title":"","document":{"slides":[],"schema_id":"cartulary.report_composition.v3"},"client_txn_id":"c-1 κλειδί ✓"}`, `{"client_txn_id":"c-1 κλειδί ✓","document_sha256":"` + empty.sha256 + `","title":""}`},
			{"create-full", "create", `{"client_txn_id":"c-2","title":"Briefing é","document":` + testFullDeckJSON + `}`, `{"client_txn_id":"c-2","document_sha256":"` + full.sha256 + `","title":"Briefing é"}`},
			{"save-title", "save", `{"client_txn_id":"s-1","base_draft_version":3,"title":""}`, `{"base_draft_version":3,"client_txn_id":"s-1","document_sha256":null,"title":""}`},
			{"save-document", "save", `{"client_txn_id":"s-2","base_draft_version":9007199254740991,"document":` + testFullDeckJSON + `}`, `{"base_draft_version":9007199254740991,"client_txn_id":"s-2","document_sha256":"` + full.sha256 + `","title":null}`},
			{"save-both", "save", `{"document":{"schema_id":"cartulary.report_composition.v3","slides":[]},"title":"T","base_draft_version":2,"client_txn_id":"s-3"}`, `{"base_draft_version":2,"client_txn_id":"s-3","document_sha256":"` + empty.sha256 + `","title":"T"}`},
			{"retire", "retire", `{"client_txn_id":"r-1","base_draft_version":7}`, `{"base_draft_version":7,"client_txn_id":"r-1"}`},
		} {
			normalized, err := routeBody(form.route, testMembers(form.body))
			if err != nil || string(normalized) != form.normalized+"\n" {
				t.Errorf("%s: %s %v", form.name, normalized, err)
			}
		}
	})
}

// routeBody decodes a body as the named route admits and decodes it, and
// returns the request's normalized form.
func routeBody(route string, raw map[string]json.RawMessage) ([]byte, error) {
	switch route {
	case "create":
		request, err := decodeBody(raw, decodeCreateRequest)
		return request.Normalized, err
	case "save":
		request, err := decodeBody(raw, decodeSaveRequest)
		return request.Normalized, err
	case "retire":
		request, err := decodeBody(raw, decodeRetireRequest)
		return request.Normalized, err
	}
	panic("unknown route " + route)
}
