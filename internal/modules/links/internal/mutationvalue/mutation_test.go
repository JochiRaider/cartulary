package mutationvalue

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

var (
	testLinkID   = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	testTagID    = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	testIncident = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	testSource   = uuid.MustParse("44444444-4444-4444-8444-444444444444")
	testTarget   = uuid.MustParse("55555555-5555-4555-8555-555555555555")
	testActor    = uuid.MustParse("66666666-6666-4666-8666-666666666666")
	testTime     = time.Date(2026, 7, 9, 20, 0, 0, 123, time.UTC)
)

func testLink() valuecodec.RecordLinkMutationValue {
	fieldKey := "fixture.links.field"
	return valuecodec.RecordLinkMutationValue{
		RecordLinkID: testLinkID, IncidentID: testIncident, SrcRecordID: testSource, DstRecordID: testTarget,
		LinkType: vocabulary.LinkTypeReferencesRecord, FieldKey: &fieldKey, Provenance: vocabulary.LinkProvenanceManual,
		OwnerUserID: testActor, CreatedByUserID: testActor, DecidedAt: testTime, CreatedAt: testTime,
	}
}

func testTag() valuecodec.RecordTagMutationValue {
	return valuecodec.RecordTagMutationValue{
		RecordTagID: testTagID, IncidentID: testIncident, RecordID: testSource, TagName: "Urgent",
		NormalizedTagName: "urgent", CreatedByUserID: testActor, CreatedAt: testTime, UpdatedAt: testTime,
	}
}

func deleted(link valuecodec.RecordLinkMutationValue) valuecodec.RecordLinkMutationValue {
	at, actor := testTime.Add(time.Minute), testActor
	link.DeletedAt, link.DeletedByUserID = &at, &actor
	return link
}

// The isolation producers rely on: an entry keeps the canonical maps of the
// values it was built from, whatever the producer does with them afterwards;
// a reader's copy and a copied entry share nothing with it; and an absent
// side reads as an untyped nil.
func TestMutationIsolatesConstructionAndReaders(t *testing.T) {
	before, after := testLink(), deleted(testLink())
	wantBefore, wantAfter := before.Map(), after.Map()
	mutation, err := NewRecordLink(valuecodec.OperationDelete, &before, &after)
	if err != nil {
		t.Fatalf("NewRecordLink: %v", err)
	}
	if mutation.TargetKind() != valuecodec.TargetRecordLink || mutation.TargetID() != testLinkID.String() || mutation.OperationKind() != valuecodec.OperationDelete {
		t.Fatalf("entry identity = %s %s %s", mutation.TargetKind(), mutation.TargetID(), mutation.OperationKind())
	}

	*before.FieldKey = "construction-corruption"
	*after.DeletedAt = time.Time{}
	before.LinkType = vocabulary.LinkTypeSupersedes
	readBefore := mutation.BeforeValue().(map[string]any)
	readAfter := mutation.AfterValue().(map[string]any)
	if !maps.Equal(readBefore, wantBefore) || !maps.Equal(readAfter, wantAfter) {
		t.Fatalf("producer changes reached the entry: before=%#v after=%#v", readBefore, readAfter)
	}

	readBefore["field_key"] = "reader-corruption"
	delete(readAfter, "deleted_at")
	if !maps.Equal(mutation.BeforeValue().(map[string]any), wantBefore) || !maps.Equal(mutation.AfterValue().(map[string]any), wantAfter) {
		t.Fatal("a reader's copy shares state with the entry")
	}

	copied := slices.Clone([]Value{mutation})
	copied[0].BeforeValue().(map[string]any)["field_key"] = "copy-corruption"
	if !maps.Equal(mutation.BeforeValue().(map[string]any), wantBefore) {
		t.Fatal("a copied entry shares state with the original")
	}

	link := testLink()
	created, err := NewRecordLink(valuecodec.OperationCreate, nil, &link)
	if err != nil {
		t.Fatalf("NewRecordLink create: %v", err)
	}
	if created.BeforeValue() != nil {
		t.Fatalf("absent before side = %#v, want untyped nil", created.BeforeValue())
	}
	tag := testTag()
	tagged, err := NewRecordTag(valuecodec.OperationCreate, valuecodec.RecordTagTargetID(testSource, testTagID), nil, &tag)
	if err != nil {
		t.Fatalf("NewRecordTag create: %v", err)
	}
	if tagged.BeforeValue() != nil || !maps.Equal(tagged.AfterValue().(map[string]any), tag.Map()) {
		t.Fatalf("tag entry sides = %#v, %#v", tagged.BeforeValue(), tagged.AfterValue())
	}
}

func TestMutationConstructorRejectsInvalidGrammar(t *testing.T) {
	recordID := testSource.String()
	tagID := testTagID.String()
	validTagID := "record_tag:" + recordID + ":" + tagID
	link, otherLink, nilLink := testLink(), testLink(), testLink()
	nilLink.RecordLinkID = uuid.Nil
	otherLink.RecordLinkID = uuid.MustParse("77777777-7777-4777-8777-777777777777")
	tag := testTag()
	linkCases := []struct {
		name          string
		operation     string
		before, after *valuecodec.RecordLinkMutationValue
	}{
		{"no sides", valuecodec.OperationCreate, nil, nil},
		{"nil link id", valuecodec.OperationCreate, nil, &nilLink},
		{"sides hold different links", valuecodec.OperationPatch, &link, &otherLink},
		{"unknown operation", valuecodec.OperationRollback, &link, &link},
		{"create before", valuecodec.OperationCreate, &link, &link},
		{"patch missing before", valuecodec.OperationPatch, nil, &link},
		{"delete missing after", valuecodec.OperationDelete, &link, nil},
	}
	for _, test := range linkCases {
		t.Run("link "+test.name, func(t *testing.T) {
			if _, err := NewRecordLink(test.operation, test.before, test.after); err == nil {
				t.Fatal("invalid mutation grammar accepted")
			}
		})
	}
	tagCases := []struct {
		name          string
		targetID      string
		operation     string
		before, after *valuecodec.RecordTagMutationValue
	}{
		{"invalid tag id", "record_tag:invalid:" + tagID, valuecodec.OperationCreate, nil, &tag},
		{"uppercase tag record id", "record_tag:AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA:" + tagID, valuecodec.OperationCreate, nil, &tag},
		{"urn tag id", "record_tag:" + recordID + ":urn:uuid:" + tagID, valuecodec.OperationCreate, nil, &tag},
		{"extra tag segment", validTagID + ":" + tagID, valuecodec.OperationCreate, nil, &tag},
		{"nil tag id", "record_tag:" + recordID + ":" + uuid.Nil.String(), valuecodec.OperationCreate, nil, &tag},
		{"link target", testLinkID.String(), valuecodec.OperationCreate, nil, &tag},
		{"unknown operation", validTagID, "restore", &tag, &tag},
		{"create before", validTagID, valuecodec.OperationCreate, &tag, &tag},
		{"create missing after", validTagID, valuecodec.OperationCreate, nil, nil},
		{"delete missing after", validTagID, valuecodec.OperationDelete, &tag, nil},
	}
	for _, test := range tagCases {
		t.Run("tag "+test.name, func(t *testing.T) {
			if _, err := NewRecordTag(test.operation, test.targetID, test.before, test.after); err == nil {
				t.Fatal("invalid mutation grammar accepted")
			}
		})
	}
}
