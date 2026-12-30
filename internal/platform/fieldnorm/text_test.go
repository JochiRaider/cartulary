package fieldnorm

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/gen/contractstringcontracts"
	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/stringcontractcorpus"
)

type corpusText []struct {
	Text   string `json:"text"`
	Repeat int    `json:"repeat"`
}

func (text corpusText) String() string {
	var builder strings.Builder
	for _, segment := range text {
		builder.WriteString(strings.Repeat(segment.Text, segment.Repeat))
	}
	return builder.String()
}

type corpusCase struct {
	CaseID     string     `json:"case_id"`
	ContractID string     `json:"string_contract_id"`
	Input      corpusText `json:"input"`
	Outcome    string     `json:"outcome"`
	Value      corpusText `json:"value"`
}

func stringContractCases(t *testing.T) []corpusCase {
	t.Helper()
	artifact, ok := contractstringcontracts.Index["contracts/string-contracts/normalization_corpus.v1.json"]
	if !ok {
		t.Fatal("the generated string-contract corpus is missing")
	}
	var corpus struct {
		SchemaID string       `json:"schema_id"`
		Cases    []corpusCase `json:"cases"`
	}
	if err := json.Unmarshal([]byte(artifact.JSON), &corpus); err != nil {
		t.Fatalf("decode the string-contract corpus: %v", err)
	}
	if corpus.SchemaID != stringcontractcorpus.ID || len(corpus.Cases) == 0 {
		t.Fatalf("string-contract corpus schema=%q cases=%d", corpus.SchemaID, len(corpus.Cases))
	}
	return corpus.Cases
}

// AC-709: the shared cases, which the browser client runs too, decide what
// every string contract makes of a text and what its bindings make of the
// outcome.
func TestStringContractCorpus(t *testing.T) {
	outcomes := map[string]TextOutcome{
		"value": TextValue, "empty": TextEmpty, "control": TextControl, "length": TextLength, "form": TextForm,
	}
	for _, current := range stringContractCases(t) {
		t.Run(current.CaseID, func(t *testing.T) {
			contract, registered := stringcontracts.LookupContract(current.ContractID)
			want, known := outcomes[current.Outcome]
			if !registered || !known {
				t.Fatalf("contract %q registered=%t, outcome %q known=%t", current.ContractID, registered, current.Outcome, known)
			}
			input, value := current.Input.String(), current.Value.String()
			if got, outcome := NormalizeContractText(contract, input); outcome != want || got != value {
				t.Fatalf("NormalizeContractText(%.60q) = %.60q, %d; want %.60q, %d", input, got, outcome, value, want)
			}
			if got, ok := RequiredText(contract, input); ok != (want == TextValue) || got != value {
				t.Fatalf("RequiredText(%.60q) = %.60q, %t", input, got, ok)
			}
			for _, clearable := range []bool{true, false} {
				clears := want == TextEmpty && clearable && contract.NormalizedEmpty() != stringcontracts.EmptyInvalid
				got, ok := BoundText(contract, clearable, input)
				if ok != (want == TextValue || clears) || (got != nil) != (want == TextValue) || (got != nil && *got != value) {
					t.Fatalf("BoundText(clearable=%t, %.60q) admits=%t value=%t", clearable, input, ok, got != nil)
				}
			}
			if stored := IsStoredText(contract, input); stored != (want == TextValue && input != "" && input == value) {
				t.Fatalf("IsStoredText(%.60q) = %t", input, stored)
			}
			if want == TextValue && value != "" && !IsStoredText(contract, value) {
				t.Fatalf("the normalized form %.60q is not a stored form", value)
			}
			// The Entities identity differs in its Unicode version only.
			if contract == stringcontracts.AliasTextV1 {
				if got, ok := NormalizeEntityAliasText(input); ok != (want == TextValue) || got != value {
					t.Fatalf("NormalizeEntityAliasText(%.60q) = %.60q, %t", input, got, ok)
				}
			}
		})
	}
}

// No text passes the zero Contract, and no contract admits bytes that are not
// UTF-8, whether or not it normalizes.
func TestContractTextFailsClosed(t *testing.T) {
	var none stringcontracts.Contract
	if contract, ok := stringcontracts.LookupContract("single_line_title_v2"); ok || contract != none {
		t.Fatal("an unregistered identifier found a contract")
	}
	for _, text := range []string{"", "text"} {
		if got, outcome := NormalizeContractText(none, text); outcome != TextUnregistered || got != "" {
			t.Fatalf("the zero contract answered %q with %q, %d", text, got, outcome)
		}
		if _, ok := RequiredText(none, text); ok {
			t.Fatalf("the zero contract admitted %q as required text", text)
		}
		if _, ok := BoundText(none, true, text); ok {
			t.Fatalf("the zero contract admitted %q as bound text", text)
		}
	}
	seen := map[string]bool{}
	for _, current := range stringContractCases(t) {
		if seen[current.ContractID] {
			continue
		}
		seen[current.ContractID] = true
		contract, _ := stringcontracts.LookupContract(current.ContractID)
		for _, text := range []string{"\xff", "a long enough\xfftext", "\xed\xa0\x80"} {
			if _, outcome := NormalizeContractText(contract, text); outcome != TextControl {
				t.Fatalf("%s answered the invalid UTF-8 %q with outcome %d", current.ContractID, text, outcome)
			}
		}
	}
}

// NormalizeLine serves text that no string contract binds. It has the rules
// and the order of the single-line contracts, and no length bound.
func TestNormalizeLineRejectsOnlyC0C1Controls(t *testing.T) {
	long := strings.Repeat("é", 40000)
	for _, tc := range []struct {
		name, raw, want string
		ok              bool
	}{
		{"ZWNJ with NFC, trim and interior whitespace", " \u2003Cafe\u0301  Zoe\u200Cy\u2003 ", "Café  Zoe\u200Cy", true},
		{"emoji ZWJ sequence", "Analyst \U0001F469\u200D\U0001F4BB", "Analyst \U0001F469\u200D\U0001F4BB", true},
		{"no length bound", long, long, true},
		{"C1 NEL", "Ana\u0085Lyst", "", false},
		{"C0 BEL", "Ana\u0007Lyst", "", false},
		{"interior LF", "Ana\nLyst", "", false},
		{"DEL", "Ana\u007FLyst", "", false},
		{"leading TAB is rejected, not trimmed", "\tAnaLyst", "", false},
		{"trailing LF is rejected, not trimmed", "AnaLyst\n", "", false},
		{"trailing NEL is rejected, not trimmed", "AnaLyst\u0085", "", false},
		{"whitespace only", " \u2003 ", "", false},
		{"invalid UTF-8", "Ana\xffLyst", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := NormalizeLine(tc.raw)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("NormalizeLine(%.60q) = %.60q, %v; want %.60q, %v", tc.raw, got, ok, tc.want, tc.ok)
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
