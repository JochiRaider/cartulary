package reportcomposition

import (
	"bytes"
	"encoding/json"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// sharedDeckNames are the six shared test decks of RC-FIX-101 (tracker
// §11.2), stored for every consumer under contracts/report-composition.
var sharedDeckNames = []string{
	"before-after.v2.json",
	"full-map.v2.json",
	"key-step.v2.json",
	"overlap.v2.json",
	"sequence.v2.json",
	"text-only.v2.json",
}

// sharedDeck is one shared test deck as stored: its file bytes, and its
// canonical bytes as a save stores them.
type sharedDeck struct {
	name      string
	file      []byte
	canonical []byte
}

// readSharedDecks reads the six decks. Each file is one deck document; its
// canonical form is the generic canonical form of the file.
func readSharedDecks(t *testing.T) []sharedDeck {
	t.Helper()
	const directory = "contracts/report-composition/fixtures"
	//cartulary:reads contracts/report-composition/fixtures
	entries, err := os.ReadDir(checkout.Path(t, directory))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, sharedDeckNames) {
		t.Fatalf("shared decks = %v, want %v", names, sharedDeckNames)
	}
	decks := make([]sharedDeck, 0, len(names))
	for _, name := range names {
		//cartulary:reads contracts/report-composition/fixtures
		file, err := os.ReadFile(checkout.Path(t, path.Join(directory, name)))
		if err != nil {
			t.Fatal(err)
		}
		canonical, err := canonicaljson.CanonicalizeExtension(file)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		decks = append(decks, sharedDeck{name: name, file: file, canonical: bytes.TrimSuffix(canonical, []byte("\n"))})
	}
	return decks
}

// TestCompositionSharedTestDecks_Unit is the unit half of RC-FIX-101 and the
// Phase 3 exit: each shared deck saves, its stored bytes are its own
// canonical form, and they save again unchanged. Together the decks hold
// every feature tracker §11.2 names.
func TestCompositionSharedTestDecks_Unit(t *testing.T) {
	var all []Deck
	for _, deck := range readSharedDecks(t) {
		stored, err := admitted(decoded(t, string(deck.file)))
		if err != nil {
			t.Errorf("%s does not save: %v (%#v)", deck.name, err, answerOf(err))
			continue
		}
		if !bytes.Equal(stored.canonical, deck.canonical) || stored.sha256 != documentDigest(deck.canonical) {
			t.Errorf("%s is stored as other bytes than its own canonical form", deck.name)
		}
		if again := mustAdmitDocument(t, string(stored.canonical)); !bytes.Equal(again.canonical, stored.canonical) {
			t.Errorf("%s does not read back unchanged", deck.name)
		}
		// The file lists members in the order of the canonical bytes, so a
		// reader sees what is stored.
		if !bytes.Equal(deck.file, indentedLikeFixture(t, deck.canonical)) {
			t.Errorf("%s is not indented canonical JSON", deck.name)
		}
		typed, _ := decodeDeck(decoded(t, string(deck.file)), "document")
		all = append(all, typed)
	}

	var mermaid strings.Builder
	features := map[string]bool{}
	for _, deck := range all {
		for _, slide := range deck.Slides {
			for _, row := range slide.Rows {
				for _, column := range row.Columns {
					for _, block := range column.Blocks {
						if block.Step > 0 {
							features["a block on a later step"] = true
						}
						if block.Diagram != nil {
							mermaid.WriteString(block.Diagram.Mermaid)
							features["a hand-placed diagram"] = features["a hand-placed diagram"] || len(block.Diagram.Positions) > 0
							features["reveal steps"] = features["reveal steps"] || len(block.Diagram.Reveals) > 0
						}
						if block.Image != nil && len(block.Image.Covers) > 0 {
							features["a covered screenshot"] = true
						}
					}
				}
			}
		}
	}
	text := mermaid.String()
	features["a branch"] = strings.Contains(text, "ATT e1@") && strings.Contains(text, "ATT e2@")
	features["a failed attempt"] = strings.Contains(text, "-.-x")
	features["parallel activity"] = strings.Contains(text, "\n  par")
	features["a return"] = strings.Contains(text, "returns")
	features["an unlinked step"] = strings.Contains(text, "not linked")
	for _, feature := range []string{
		"a branch", "a failed attempt", "parallel activity", "a return", "an unlinked step",
		"a hand-placed diagram", "reveal steps", "a covered screenshot", "a block on a later step",
	} {
		if !features[feature] {
			t.Errorf("no shared deck holds %s", feature)
		}
	}
}

// indentedLikeFixture is canonical bytes written as the fixture files are:
// two-space indentation and a final line feed, members in canonical order.
func indentedLikeFixture(t *testing.T, canonical []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := json.Indent(&out, canonical, "", "  "); err != nil {
		t.Fatal(err)
	}
	out.WriteByte('\n')
	return out.Bytes()
}
