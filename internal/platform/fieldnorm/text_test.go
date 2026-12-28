package fieldnorm

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalizeAliasTextV1(t *testing.T) {
	normalized, ok := NormalizeAliasText("\u2003Cafe\u0301  Gateway\u2003")
	if !ok || normalized != "Café  Gateway" {
		t.Fatalf("unexpected normalized alias: %q ok=%v", normalized, ok)
	}
	if _, ok := NormalizeAliasText("gateway\u0085alias"); ok {
		t.Fatal("C1 control must be rejected")
	}
	if _, ok := NormalizeAliasText(strings.Repeat("x", 257)); ok {
		t.Fatal("aliases longer than 256 Unicode scalars must be rejected")
	}
	// The bound counts scalars, not bytes: 256 two-byte scalars are accepted.
	if normalized, ok := NormalizeAliasText(strings.Repeat("é", 256)); !ok || normalized != strings.Repeat("é", 256) {
		t.Fatalf("256-scalar alias must be accepted: %q ok=%v", normalized, ok)
	}
	if _, ok := NormalizeAliasText(strings.Repeat("é", 257)); ok {
		t.Fatal("257-scalar alias must be rejected")
	}
	if normalized, ok := NormalizeAliasText("gateway\u200Balias"); !ok || normalized != "gateway\u200Balias" {
		t.Fatalf("non-C0/C1 format character must not be broadened into rejection: %q ok=%v", normalized, ok)
	}
}

// REQ-01-489..REQ-01-493: the shared single-line rules reject only C0/C1
// controls; Unicode format characters such as ZWNJ and ZWJ remain source data.
func TestNormalizeLineRejectsOnlyC0C1Controls(t *testing.T) {
	t.Run("a contract adds its length bound to the single-line rules", func(t *testing.T) {
		for _, tc := range []struct {
			contractID string
			limit      int
			atLimit    func(int) string
		}{
			{"display_name_line_v1", 256, func(n int) string { return strings.Repeat("é", n) }},
			{"single_line_title_v1", 512, func(n int) string { return strings.Repeat("é", n) }},
			{"entity_identifier_text_v1", 256, func(n int) string { return strings.Repeat("é", n) }},
			{"email_address_v1", 320, func(n int) string { return strings.Repeat("é", n-len("@b.test")) + "@b.test" }},
		} {
			kept := tc.atLimit(tc.limit)
			if utf8.RuneCountInString(kept) != tc.limit {
				t.Fatalf("%s sample has %d scalars, want %d", tc.contractID, utf8.RuneCountInString(kept), tc.limit)
			}
			if normalized, ok := NormalizeContractLine(tc.contractID, "\u2003"+kept+" "); !ok || normalized != kept {
				t.Fatalf("%s must keep %d scalars whole after trimming: ok=%v scalars=%d", tc.contractID, tc.limit, ok, utf8.RuneCountInString(normalized))
			}
			if _, ok := NormalizeContractLine(tc.contractID, "é"+kept); ok {
				t.Fatalf("%s accepted %d scalars", tc.contractID, tc.limit+1)
			}
			if _, ok := NormalizeContractLine(tc.contractID, "bad\u0085"+kept[:4]); ok {
				t.Fatalf("%s accepted a C1 control", tc.contractID)
			}
			if _, ok := NormalizeContractLine(tc.contractID, " \u2003 "); ok {
				t.Fatalf("%s returned normalized-empty text as valid", tc.contractID)
			}
		}
		for _, raw := range []string{"plain", "two@at@example.test", "@example.test", "local@", "a b@example.test", "a@exa\u2003mple.test"} {
			if _, ok := NormalizeContractLine("email_address_v1", raw); ok {
				t.Fatalf("email_address_v1 accepted %q", raw)
			}
		}
		if normalized, ok := NormalizeContractLine("email_address_v1", " Alex.Analyst@Example.Test "); !ok || normalized != "Alex.Analyst@Example.Test" {
			t.Fatalf("email_address_v1 must trim and keep case: %q ok=%v", normalized, ok)
		}
		if normalized, ok := NormalizeContractLine("entity_identifier_text_v1", "ws\u200d01"); !ok || normalized != "ws\u200d01" {
			t.Fatalf("the text contract leaves a format character to the identifier class rule: %q ok=%v", normalized, ok)
		}
		for _, contractID := range []string{"", "multiline_body_v1", "alias_text_v1", "locator_text_v1"} {
			if _, ok := NormalizeContractLine(contractID, "text"); ok {
				t.Fatalf("contract %q is not served and must not normalize", contractID)
			}
		}
	})
	for _, tc := range []struct {
		name, raw, want string
		ok              bool
	}{
		{"ZWNJ with NFC, trim and interior whitespace", " \u2003Cafe\u0301  Zoe\u200Cy\u2003 ", "Café  Zoe\u200Cy", true},
		{"emoji ZWJ sequence", "Analyst \U0001F469\u200D\U0001F4BB", "Analyst \U0001F469\u200D\U0001F4BB", true},
		{"C1 NEL", "Ana\u0085Lyst", "", false},
		{"C0 BEL", "Ana\u0007Lyst", "", false},
		{"interior LF", "Ana\nLyst", "", false},
		{"DEL", "Ana\u007FLyst", "", false},
		{"whitespace only", " \u2003 ", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := NormalizeLine(tc.raw)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("NormalizeLine(%q) = %q, %v; want %q, %v", tc.raw, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// REQ-01-491: multiline_body_v1 rejects C0/C1 controls other than LF and TAB;
// Unicode format characters such as ZWNJ and ZWJ remain source data.
func TestNormalizeNoteRejectsOnlyC0C1Controls(t *testing.T) {
	for _, tc := range []struct {
		name, raw, want string
		ok              bool
	}{
		{"ZWNJ with NFC, line endings and trim", " \u2003Cafe\u0301\r\nZoe\u200Cy\tline\rend\u2003 ", "Café\nZoe\u200Cy\tline\nend", true},
		{"emoji ZWJ sequence", "Analyst \U0001F469\u200D\U0001F4BB\n\tReason", "Analyst \U0001F469\u200D\U0001F4BB\n\tReason", true},
		{"C1 NEL", "Ana\u0085Lyst", "", false},
		{"C0 BEL", "Ana\u0007Lyst", "", false},
		{"DEL", "Ana\u007FLyst", "", false},
		{"leading VT is rejected, not trimmed", "\u000BReason", "", false},
		{"trailing NEL is rejected, not trimmed", "Reason\u0085", "", false},
		{"whitespace only", " \r\n\t\u2003 ", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := NormalizeNote(tc.raw)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("NormalizeNote(%q) = %q, %v; want %q, %v", tc.raw, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// REQ-01-496: reason_note_v1 rejects C0/C1 controls other than LF and TAB
// before trimming, bounds the normalized text at 4096 scalars, and returns
// normalized-empty text as valid so the binding can clear or reject it.
func TestNormalizeReasonNoteV1(t *testing.T) {
	for _, tc := range []struct {
		name, raw, want string
		ok              bool
	}{
		{"ZWNJ with NFC, line endings and trim", " \u2003Cafe\u0301\r\nZoe\u200Cy\tline\rend\u2003 ", "Café\nZoe\u200Cy\tline\nend", true},
		{"emoji ZWJ sequence", "Analyst \U0001F469\u200D\U0001F4BB\n\tReason", "Analyst \U0001F469\u200D\U0001F4BB\n\tReason", true},
		{"empty", "", "", true},
		{"whitespace only", " \r\n\t\u2003 ", "", true},
		{"format characters count as scalars", strings.Repeat("a\u200D", 2048), strings.Repeat("a\u200D", 2048), true},
		{"bound applies after trimming", "  " + strings.Repeat("\U0001F600", 4096) + "\r\n", strings.Repeat("\U0001F600", 4096), true},
		{"over the scalar bound", strings.Repeat("a\u200D", 2048) + "a", "", false},
		{"C1 NEL", "Ana\u0085Lyst", "", false},
		{"C0 BEL", "Ana\u0007Lyst", "", false},
		{"DEL", "Ana\u007FLyst", "", false},
		{"leading VT is rejected, not trimmed", "\u000BReason", "", false},
		{"trailing NEL is rejected, not trimmed", "Reason\u0085", "", false},
		{"whitespace control only", " \u000C ", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := NormalizeReasonNote(tc.raw)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("NormalizeReasonNote(%q) = %q, %v; want %q, %v", tc.raw, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// REQ-01-488 / REQ-01-067: the label sort key is NFC then locale-independent
// case folding, and for tags it equals the stored normalized_tag_name.
func TestTextSortKeyFoldsNFCAndMatchesTagNormalization(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"Alpha", "alpha"},
		{"ALPHA", "alpha"},
		{"Straße", "strasse"},
		{"Café", "café"},
		{"Café", "café"},
		{"Ω", "ω"},
		{"", ""},
	} {
		if got := TextSortKey(tc.raw); got != tc.want {
			t.Fatalf("TextSortKey(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
	// Diacritics stay significant under the key.
	if TextSortKey("cafe") == TextSortKey("café") {
		t.Fatal("diacritics must remain significant")
	}
	for _, raw := range []string{"  Evidence Follow-Up  ", "Hidden tag Ω 東京", "Straße", "Café"} {
		label, normalized, ok := NormalizeTagLabel(raw)
		if !ok {
			t.Fatalf("tag %q rejected", raw)
		}
		if key := TextSortKey(label); key != normalized {
			t.Fatalf("tag %q: TextSortKey(label)=%q, normalized=%q", raw, key, normalized)
		}
	}
}

// FoldCase is Unicode full case folding: each Cherokee letter folds to its
// capital, as CaseFolding.txt and PostgreSQL's casefold do, and folding is
// idempotent on every scalar value, so a folded key compares equal to the key
// of its own text.
func TestFoldCaseIsUnicodeCaseFolding(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"Ꭰ", "Ꭰ"},
		{"ꭰ", "Ꭰ"},
		{"ꮿ", "Ꮿ"},
		{"Ᏽ", "Ᏽ"},
		{"ᏽ", "Ᏽ"},
		{"ᏣᎳᎩ ꮳꮃꭹ", "ᏣᎳᎩ ᏣᎳᎩ"},
		{"Straße", "strasse"},
		{"ﬁle", "file"},
		{"İstanbul", "i̇stanbul"},
		{"ΣΑΣ", "σασ"},
	} {
		if got := FoldCase(tc.raw); got != tc.want {
			t.Fatalf("FoldCase(%q) = %+q, want %+q", tc.raw, got, tc.want)
		}
	}
	if TextSortKey("ᏣᎳᎩ") != TextSortKey("ꮳꮃꭹ") {
		t.Fatal("Cherokee capitals and small letters must share a sort key")
	}
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		once := FoldCase(string(r))
		if twice := FoldCase(once); twice != once {
			t.Fatalf("U+%04X folds to %+q and then to %+q", r, once, twice)
		}
	}
}
