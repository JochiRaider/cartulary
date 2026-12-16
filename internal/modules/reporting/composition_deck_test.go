package reporting

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
)

func testCompositionDeckOperations(t *testing.T) {
	contract, _ := ResolveTemplateContract(DefaultTemplateID, DefaultTemplateVersion)
	anchor := func(id string) *reportcomposition.SectionAnchor {
		return &reportcomposition.SectionAnchor{AnchorKind: "section_anchor", DeclarationID: id}
	}
	blockAnchor := func(id, kind string) *reportcomposition.BlockAnchor {
		return &reportcomposition.BlockAnchor{AnchorKind: "block_anchor", SectionAnchor: *anchor(id), BlockKind: kind}
	}
	fixture := func() []reportingDeckSlide {
		result := []reportingDeckSlide{}
		for _, id := range []string{"first", "second", "third"} {
			blocks := []ReportingBlock{{BlockID: id + "-source", BlockKind: "paragraph", ContentClass: ContentClassSourceEvidence, Fields: []ReportingField{{FieldKey: "value", Value: id, SourceRefs: []string{id}, DisclosurePartitionRefs: []string{"public"}}}}}
			result = append(result, reportingDeckSlide{Title: id, Layout: "default", Blocks: blocks, sectionOrigin: &deckSectionOrigin{DeclarationID: id}, derivedBlockIDs: derivedDeckBlockIDs(blocks), clickProfile: "none"})
		}
		return result
	}
	texts := []reportcomposition.AuthoredText{
		{AuthoredTextID: "title", TextRole: "title_override", Body: "Changed second", DisclosurePartitionRef: "public"},
		{AuthoredTextID: "note", TextRole: "speaker_notes", Body: "Presenter note", DisclosurePartitionRef: "internal_only"},
		{AuthoredTextID: "one", TextRole: "authored_text", Body: "One", DisclosurePartitionRef: "public"},
		{AuthoredTextID: "two", TextRole: "authored_text", Body: "Two", DisclosurePartitionRef: "public"},
	}
	op := func(kind string, p reportcomposition.OperationPayload) reportcomposition.Operation {
		return reportcomposition.Operation{OpKind: kind, Payload: p}
	}
	checkReason := func(slides []reportingDeckSlide, ops []reportcomposition.Operation, want string) {
		t.Helper()
		err := applyCompositionToDeck(&slides, unboundDeck(testDocument(reportcomposition.Document{DeckOps: ops, AuthoredTexts: texts})), contract)
		var failure *renderValidationError
		if !errors.As(err, &failure) || failure.ReasonCode != want {
			t.Fatalf("want %s, got %v", want, err)
		}
	}
	t.Run("ordered effects and actual target", func(t *testing.T) {
		slides := fixture()
		ops := []reportcomposition.Operation{
			op("override_title", reportcomposition.OperationPayload{SectionAnchor: anchor("second"), AuthoredTextRef: "title"}),
			op("set_speaker_notes", reportcomposition.OperationPayload{SectionAnchor: anchor("second"), AuthoredTextRef: "note"}),
			op("override_slide_layout", reportcomposition.OperationPayload{SectionAnchor: anchor("second"), LayoutID: "section"}),
			op("reorder_sections", reportcomposition.OperationPayload{SectionAnchors: []reportcomposition.SectionAnchor{*anchor("third"), *anchor("second")}}),
			op("insert_authored_block", reportcomposition.OperationPayload{BlockAnchor: blockAnchor("second", "paragraph"), Position: "after", AuthoredTextRef: "one"}),
			op("insert_authored_block", reportcomposition.OperationPayload{BlockAnchor: blockAnchor("second", "paragraph"), Position: "after", AuthoredTextRef: "two"}),
		}
		if err := applyCompositionToDeck(&slides, unboundDeck(testDocument(reportcomposition.Document{DeckOps: ops, AuthoredTexts: texts})), contract); err != nil {
			t.Fatal(err)
		}
		if slides[0].Title != "third" || slides[1].Title != "Changed second" || slides[2].Title != "first" || slides[1].Layout != "section" || *slides[1].SpeakerNotes != "Presenter note" {
			t.Fatal("operation applied to wrong section")
		}
		values := []any{}
		for _, b := range slides[1].Blocks {
			values = append(values, b.Fields[0].Value)
		}
		if !reflect.DeepEqual(values, []any{"second", "One", "Two"}) {
			t.Fatal("insertion order", values)
		}
		if slides[1].Blocks[1].BlockID != "sec-0002.b0002" || slides[1].Blocks[1].ContentClass != ContentClassPresentationText {
			t.Fatal("authored block structure")
		}
	})
	t.Run("removals and drop policy", func(t *testing.T) {
		remove := op("exclude_section", reportcomposition.OperationPayload{SectionAnchor: anchor("second")})
		checkReason(fixture(), []reportcomposition.Operation{remove, remove}, "composition_anchor_unresolved")
		dropped := remove
		dropped.OnUnresolved = "drop"
		slides := fixture()
		if err := applyCompositionToDeck(&slides, unboundDeck(testDocument(reportcomposition.Document{DeckOps: []reportcomposition.Operation{remove, dropped}})), contract); err != nil || len(slides) != 2 {
			t.Fatal(err)
		}
		slides = fixture()
		slides[1].sectionOrigin.Required = true
		checkReason(slides, []reportcomposition.Operation{remove}, "required_section_empty")
		slides = fixture()
		slides = append(slides, slides[1])
		checkReason(slides, []reportcomposition.Operation{dropped}, "composition_anchor_ambiguous")
		bad := op("override_slide_layout", reportcomposition.OperationPayload{SectionAnchor: anchor("missing"), LayoutID: "unknown"})
		bad.OnUnresolved = "drop"
		checkReason(fixture(), []reportcomposition.Operation{bad}, "invalid_scalar_value")
	})
	t.Run("block uniqueness and current membership", func(t *testing.T) {
		remove := op("exclude_block", reportcomposition.OperationPayload{BlockAnchor: blockAnchor("second", "paragraph")})
		slides := fixture()
		slides[1].Blocks = append(slides[1].Blocks, ReportingBlock{BlockID: "other", BlockKind: "paragraph"})
		slides[1].derivedBlockIDs["other"] = true
		remove.OnUnresolved = "drop"
		checkReason(slides, []reportcomposition.Operation{remove}, "composition_anchor_ambiguous")
		remove.OnUnresolved = "fail"
		checkReason(fixture(), []reportcomposition.Operation{remove, remove}, "composition_anchor_unresolved")
		slides = fixture()
		slides[1].sectionOrigin.Required = true
		checkReason(slides, []reportcomposition.Operation{remove}, "required_section_empty")
		remove.Payload.BlockAnchor.RecordAnchor = &reportcomposition.RecordAnchor{AnchorKind: "record_anchor", RecordID: "unretained"}
		checkReason(fixture(), []reportcomposition.Operation{remove}, "composition_anchor_unresolved")
	})
	t.Run("atomic dropped reorder and repeated reorder", func(t *testing.T) {
		reorder := op("reorder_sections", reportcomposition.OperationPayload{SectionAnchors: []reportcomposition.SectionAnchor{*anchor("third"), *anchor("missing")}})
		reorder.OnUnresolved = "drop"
		slides := fixture()
		if err := applyCompositionToDeck(&slides, unboundDeck(testDocument(reportcomposition.Document{DeckOps: []reportcomposition.Operation{reorder}})), contract); err != nil || slides[0].Title != "first" {
			t.Fatal("partial reorder", err)
		}
		reorder.Payload.SectionAnchors = []reportcomposition.SectionAnchor{*anchor("third")}
		other := reorder
		other.Payload.SectionAnchors = []reportcomposition.SectionAnchor{*anchor("second")}
		if err := applyCompositionToDeck(&slides, unboundDeck(testDocument(reportcomposition.Document{DeckOps: []reportcomposition.Operation{reorder, other}})), contract); err != nil || slides[0].Title != "second" || slides[1].Title != "third" || slides[2].Title != "first" {
			t.Fatal(err)
		}
	})
	t.Run("nested removal recomputes references", func(t *testing.T) {
		slides := fixture()
		leaf := slides[1].Blocks[0]
		slides[1].Blocks = []ReportingBlock{{BlockID: "list", BlockKind: "bullet_list", Children: []ReportingBlock{leaf}}, {BlockID: "metric", BlockKind: "metric", Fields: []ReportingField{{FieldKey: "count", Value: 1, SourceRefs: []string{"metric-source"}, DisclosurePartitionRefs: []string{"public"}}}}}
		slides[1].derivedBlockIDs = derivedDeckBlockIDs(slides[1].Blocks)
		remove := op("exclude_block", reportcomposition.OperationPayload{BlockAnchor: blockAnchor("second", "paragraph")})
		if err := applyCompositionToDeck(&slides, unboundDeck(testDocument(reportcomposition.Document{DeckOps: []reportcomposition.Operation{remove}})), contract); err != nil {
			t.Fatal(err)
		}
		if len(slides[1].Blocks) != 1 || slides[1].Blocks[0].BlockKind != "metric" || !reflect.DeepEqual(slides[1].Blocks[0].SourceRefs, []string{"metric-source"}) {
			t.Fatal("removed parent or source survived")
		}
	})
	t.Run("notes and title partitions follow their chunks", func(t *testing.T) {
		slides := fixture()
		ops := []reportcomposition.Operation{
			op("set_speaker_notes", reportcomposition.OperationPayload{SectionAnchor: anchor("second"), AuthoredTextRef: "note"}),
			op("insert_authored_block", reportcomposition.OperationPayload{BlockAnchor: blockAnchor("second", "paragraph"), Position: "before", AuthoredTextRef: "one"}),
			op("insert_authored_block", reportcomposition.OperationPayload{BlockAnchor: blockAnchor("second", "paragraph"), Position: "before", AuthoredTextRef: "two"}),
		}
		if err := applyCompositionToDeck(&slides, unboundDeck(testDocument(reportcomposition.Document{DeckOps: ops, AuthoredTexts: texts})), contract); err != nil {
			t.Fatal(err)
		}
		if slides[1].Blocks[0].Fields[0].Value != "One" || slides[1].Blocks[1].Fields[0].Value != "Two" {
			t.Fatal("before order")
		}
		limits, _ := resolveRenderLimits(map[string]json.RawMessage{"blocks_per_slide": json.RawMessage(`1`)})
		chunks, err := chunkDeckSlides(slides, limits)
		if err != nil {
			t.Fatal(err)
		}
		if chunks[1].SpeakerNotes == nil || !reflect.DeepEqual(chunks[1].DisclosurePartitionRefs, []string{"public", "internal_only"}) {
			t.Fatal("note disclosure absent", chunks[1].DisclosurePartitionRefs)
		}
		if chunks[2].SpeakerNotes != nil || !reflect.DeepEqual(chunks[2].DisclosurePartitionRefs, []string{"public"}) {
			t.Fatal("note disclosure leaked into another chunk")
		}
	})
	t.Run("wire anchors survive projection and chunking", func(t *testing.T) {
		input := compositionTextFixture(t, []reportcomposition.AuthoredText{}, []reportcomposition.Operation{})
		input.ExportModel = fixtureStructuredRenderModel(t, []ExportField{{Path: "/incident/status", Value: "A", ContentClass: ContentClassDerivedAnalytic}, {Path: "/incident/title", Value: "B", ContentClass: ContentClassDerivedAnalytic}})
		encoded, _ := canonicalJSON(input.ExportModel)
		input.ExportModelSHA256 = reportingObjectDigest(ExportModelSchemaID, encoded)
		contract.Sections[0].DeclID = "named"
		contract.DeclaredLimits = map[string]json.RawMessage{"blocks_per_slide": json.RawMessage(`1`)}
		raw := sealedReportingCompositionFixture(t, []byte(`{"schema_id":"cartulary.report_composition.v1","authored_texts":[{"authored_text_id":"title","text_role":"title_override","body":"Semantic title","disclosure_partition_ref":"public"}],"diagram_decls":[],"deck_ops":[{"op_id":"title","op_kind":"override_title","on_unresolved":"fail","payload":{"section_anchor":{"anchor_kind":"section_anchor","template_section_decl_id":"named","expansion_key":null},"authored_text_ref":"title"}}]}`), input.ExportModel.IncidentID, contract)
		input.CompositionJSON, input.TemplateContract = raw, contract
		redacted, err := redactRenderInput(context.Background(), input)
		if err != nil {
			t.Fatal(err)
		}
		model := redacted.Model
		deck, err := deriveDeckModel(contract, model, renderOutputOptions{}, readTestComposition(t, raw))
		if err != nil || len(deck.Slides) != 2 || deck.Slides[0].Title != "Semantic title (1/2)" || deck.Slides[1].Title != "Semantic title (2/2)" {
			t.Fatal("anchor projection or chunk order", err)
		}
		broken := strings.ReplaceAll(string(raw), `"named"`, `"sld-0001"`)
		brokenRaw := sealedReportingCompositionFixture(t, []byte(broken), model.IncidentID, contract)
		if _, err := deriveDeckModel(contract, model, renderOutputOptions{}, readTestComposition(t, brokenRaw)); err == nil {
			t.Fatal("structural identifier became semantic target")
		}
	})
}
