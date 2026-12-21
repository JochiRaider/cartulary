package valuecodec

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

var (
	testLinkID     = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	testTagID      = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	testIncidentID = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	testSourceID   = uuid.MustParse("44444444-4444-4444-8444-444444444444")
	testDestID     = uuid.MustParse("55555555-5555-4555-8555-555555555555")
	testActorID    = uuid.MustParse("66666666-6666-4666-8666-666666666666")
	testCreatedAt  = time.Date(2026, 7, 9, 20, 0, 0, 123, time.UTC)
)

func TestDecodeRecordMutationValuesRejectLegacyShapes(t *testing.T) {
	tests := []struct {
		name   string
		decode func(map[string]any) error
		value  map[string]any
	}{
		{
			name: "record tag alias",
			decode: func(value map[string]any) error {
				_, err := DecodeRecordTagMutationValue(value)
				return err
			},
			value: map[string]any{
				"tag_id": testTagID.String(), "incident_id": testIncidentID.String(),
				"record_id": testSourceID.String(), "tag_name": "Urgent", "normalized_tag_name": "urgent",
			},
		},
		{
			name: "compact record link",
			decode: func(value map[string]any) error {
				_, err := DecodeRecordLinkMutationValue(value)
				return err
			},
			value: map[string]any{
				"record_link_id": testLinkID.String(), "incident_id": testIncidentID.String(),
				"src_record_id": testSourceID.String(), "dst_record_id": testDestID.String(),
				"link_type": "references_record",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.decode(test.value); err == nil {
				t.Fatal("legacy mutation value was accepted")
			}
		})
	}
}

func TestDecodeRecordLinkMutationValueStrictNegativeMatrix(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "missing nullable member", mutate: func(value map[string]any) { delete(value, "field_key") }},
		{name: "unknown member", mutate: func(value map[string]any) { value["comment"] = "legacy" }},
		{name: "mistyped confidence", mutate: func(value map[string]any) { value["confidence"] = "100" }},
		{name: "noncanonical uuid", mutate: func(value map[string]any) { value["record_link_id"] = "11111111-1111-4111-8111-11111111111A" }},
		{name: "noncanonical timestamp", mutate: func(value map[string]any) { value["created_at"] = "2026-07-09T16:00:00.000000123-04:00" }},
		{name: "unknown link type", mutate: func(value map[string]any) { value["link_type"] = "legacy_link" }},
		{name: "unknown provenance", mutate: func(value map[string]any) { value["provenance"] = "legacy" }},
		{name: "manual confidence", mutate: func(value map[string]any) { value["confidence"] = 100 }},
		{name: "partial deletion tuple", mutate: func(value map[string]any) {
			value["deleted_at"] = testCreatedAt.Add(time.Minute).Format(time.RFC3339Nano)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := canonicalLinkValue()
			test.mutate(value)
			if _, err := DecodeRecordLinkMutationValue(value); err == nil {
				t.Fatal("noncanonical link value was accepted")
			}
		})
	}
	// A typed value, such as a stored row, meets the rules the decoder
	// applies to its canonical form: Validate refuses exactly the values
	// whose map the decoder refuses.
	t.Run("typed values meet the decoder's rules", func(t *testing.T) {
		fieldKey, padded, empty := "fixture.links.field", " fixture.links.field", ""
		confidence, partial, exact := 50, 99, 100
		before, nilID := testCreatedAt.Add(-time.Minute), uuid.Nil
		far := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
		for name, test := range map[string]struct {
			mutate func(*RecordLinkMutationValue)
			valid  bool
		}{
			"canonical":            {mutate: func(*RecordLinkMutationValue) {}, valid: true},
			"field key":            {mutate: func(v *RecordLinkMutationValue) { v.FieldKey = &fieldKey }, valid: true},
			"auto match":           {mutate: func(v *RecordLinkMutationValue) { autoMatch(v, &exact) }, valid: true},
			"nil owner":            {mutate: func(v *RecordLinkMutationValue) { v.OwnerUserID = uuid.Nil }},
			"identical endpoints":  {mutate: func(v *RecordLinkMutationValue) { v.DstRecordID = v.SrcRecordID }},
			"invalid link type":    {mutate: func(v *RecordLinkMutationValue) { v.LinkType = vocabulary.LinkTypeInvalid }},
			"empty field key":      {mutate: func(v *RecordLinkMutationValue) { v.FieldKey = &empty }},
			"padded field key":     {mutate: func(v *RecordLinkMutationValue) { v.FieldKey = &padded }},
			"invalid provenance":   {mutate: func(v *RecordLinkMutationValue) { v.Provenance = vocabulary.LinkProvenanceInvalid }},
			"manual confidence":    {mutate: func(v *RecordLinkMutationValue) { v.Confidence = &confidence }},
			"auto match below 100": {mutate: func(v *RecordLinkMutationValue) { autoMatch(v, &partial) }},
			"auto match reference": {mutate: func(v *RecordLinkMutationValue) {
				autoMatch(v, &exact)
				v.LinkType = vocabulary.LinkTypeReferencesRecord
			}},
			"partial deletion tuple":  {mutate: func(v *RecordLinkMutationValue) { v.DeletedAt = &testCreatedAt }},
			"nil deleting user":       {mutate: func(v *RecordLinkMutationValue) { v.DeletedAt, v.DeletedByUserID = &testCreatedAt, &nilID }},
			"deleted before creation": {mutate: func(v *RecordLinkMutationValue) { v.DeletedAt, v.DeletedByUserID = &before, &testActorID }},
			"five-digit year":         {mutate: func(v *RecordLinkMutationValue) { v.DecidedAt = far }},
			"confidence above maximum": {mutate: func(v *RecordLinkMutationValue) {
				over := 101
				v.Confidence = &over
				v.Provenance = vocabulary.LinkProvenanceImport
			}},
		} {
			t.Run(name, func(t *testing.T) {
				value := canonicalLink()
				test.mutate(&value)
				validateErr := value.Validate()
				_, decodeErr := DecodeRecordLinkMutationValue(value.Map())
				if (validateErr == nil) != test.valid || (decodeErr == nil) != test.valid {
					t.Fatalf("Validate = %v, decode of its map = %v, want valid=%t", validateErr, decodeErr, test.valid)
				}
			})
		}
	})
}

func autoMatch(value *RecordLinkMutationValue, confidence *int) {
	value.LinkType, value.Provenance, value.Confidence = vocabulary.LinkTypeObservedOnHost, vocabulary.LinkProvenanceAutoMatch, confidence
}

func TestDecodeRecordTagMutationValueStrictNegativeMatrix(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "missing nullable member", mutate: func(value map[string]any) { delete(value, "deleted_at") }},
		{name: "unknown member", mutate: func(value map[string]any) { value["tag_id"] = testTagID.String() }},
		{name: "mistyped nullable member", mutate: func(value map[string]any) { value["deleted_by_user_id"] = 17 }},
		{name: "noncanonical timestamp", mutate: func(value map[string]any) { value["updated_at"] = "2026-07-09T20:00:00.123000000Z" }},
		{name: "partial deletion tuple", mutate: func(value map[string]any) { value["deleted_at"] = testCreatedAt.Format(time.RFC3339Nano) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := canonicalTagValue()
			test.mutate(value)
			if _, err := DecodeRecordTagMutationValue(value); err == nil {
				t.Fatal("noncanonical tag value was accepted")
			}
		})
	}
	t.Run("typed values meet the decoder's rules", func(t *testing.T) {
		before, later, nilID := testCreatedAt.Add(-time.Minute), testCreatedAt.Add(time.Minute), uuid.Nil
		far := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
		for name, test := range map[string]struct {
			mutate func(*RecordTagMutationValue)
			valid  bool
		}{
			"canonical": {mutate: func(*RecordTagMutationValue) {}, valid: true},
			"deleted": {mutate: func(v *RecordTagMutationValue) {
				v.UpdatedAt, v.DeletedAt, v.DeletedByUserID = later, &later, &testActorID
			}, valid: true},
			"nil record":              {mutate: func(v *RecordTagMutationValue) { v.RecordID = uuid.Nil }},
			"empty tag name":          {mutate: func(v *RecordTagMutationValue) { v.TagName = "" }},
			"empty normalized name":   {mutate: func(v *RecordTagMutationValue) { v.NormalizedTagName = "" }},
			"updated before creation": {mutate: func(v *RecordTagMutationValue) { v.UpdatedAt = before }},
			"partial deletion tuple":  {mutate: func(v *RecordTagMutationValue) { v.DeletedAt = &testCreatedAt }},
			"nil deleting user":       {mutate: func(v *RecordTagMutationValue) { v.DeletedAt, v.DeletedByUserID = &testCreatedAt, &nilID }},
			"deleted apart from update": {mutate: func(v *RecordTagMutationValue) {
				v.UpdatedAt, v.DeletedAt, v.DeletedByUserID = later, &testCreatedAt, &testActorID
			}},
			"five-digit year": {mutate: func(v *RecordTagMutationValue) { v.UpdatedAt = far }},
		} {
			t.Run(name, func(t *testing.T) {
				value := canonicalTag()
				test.mutate(&value)
				validateErr := value.Validate()
				_, decodeErr := DecodeRecordTagMutationValue(value.Map())
				if (validateErr == nil) != test.valid || (decodeErr == nil) != test.valid {
					t.Fatalf("Validate = %v, decode of its map = %v, want valid=%t", validateErr, decodeErr, test.valid)
				}
			})
		}
	})
}

func TestHistoryMutationOperationMatrix(t *testing.T) {
	activeLink := canonicalLinkValue()
	patchedLink := maps.Clone(activeLink)
	patchedLink["provenance"] = "system"
	patchedLink["owner_user_id"] = testDestID.String()
	patchedLink["decided_at"] = testCreatedAt.Add(time.Minute).Format(time.RFC3339Nano)
	deletedLink := maps.Clone(patchedLink)
	deletedLink["deleted_at"] = testCreatedAt.Add(2 * time.Minute).Format(time.RFC3339Nano)
	deletedLink["deleted_by_user_id"] = testActorID.String()

	// Keep these addresses independent of the formatter used by the validator.
	const sourceTagTarget = "record_tag:44444444-4444-4444-8444-444444444444:22222222-2222-4222-8222-222222222222"
	const destTagTarget = "record_tag:55555555-5555-4555-8555-555555555555:22222222-2222-4222-8222-222222222222"
	activeTag := canonicalTagValue()
	patchedTag := maps.Clone(activeTag)
	patchedTag["record_id"] = testDestID.String()
	patchedTag["updated_at"] = testCreatedAt.Add(time.Minute).Format(time.RFC3339Nano)
	deletedTag := maps.Clone(patchedTag)
	deletedTag["updated_at"] = testCreatedAt.Add(2 * time.Minute).Format(time.RFC3339Nano)
	deletedTag["deleted_at"] = deletedTag["updated_at"]
	deletedTag["deleted_by_user_id"] = testActorID.String()
	undoneCreate := maps.Clone(deletedTag)
	undoneCreate["record_id"] = testSourceID.String()

	tests := []struct {
		name      string
		kind      string
		targetID  string
		operation string
		before    map[string]any
		after     map[string]any
		wantError bool
	}{
		{name: "link create", kind: "record_link", targetID: testLinkID.String(), operation: "create", after: activeLink},
		{name: "link patch", kind: "record_link", targetID: testLinkID.String(), operation: "patch", before: activeLink, after: patchedLink},
		{name: "link delete", kind: "record_link", targetID: testLinkID.String(), operation: "delete", before: patchedLink, after: deletedLink},
		{name: "link rollback create", kind: "record_link", targetID: testLinkID.String(), operation: "rollback", before: patchedLink, after: deletedLink},
		{name: "link rollback delete", kind: "record_link", targetID: testLinkID.String(), operation: "rollback", before: deletedLink, after: patchedLink},
		{name: "link no-op patch", kind: "record_link", targetID: testLinkID.String(), operation: "patch", before: activeLink, after: maps.Clone(activeLink), wantError: true},
		{name: "link missing side", kind: "record_link", targetID: testLinkID.String(), operation: "patch", after: patchedLink, wantError: true},
		{name: "tag create", kind: "record_tag", targetID: sourceTagTarget, operation: "create", after: activeTag},
		{name: "tag patch", kind: "record_tag", targetID: sourceTagTarget, operation: "patch", before: activeTag, after: patchedTag},
		{name: "tag delete", kind: "record_tag", targetID: destTagTarget, operation: "delete", before: patchedTag, after: deletedTag},
		{name: "tag rollback create", kind: "record_tag", targetID: sourceTagTarget, operation: "rollback", before: activeTag, after: undoneCreate},
		{name: "tag rollback patch", kind: "record_tag", targetID: sourceTagTarget, operation: "rollback", before: patchedTag, after: activeTag},
		{name: "tag rollback delete", kind: "record_tag", targetID: destTagTarget, operation: "rollback", before: deletedTag, after: patchedTag},
		{name: "tag bare uuid", kind: "record_tag", targetID: testTagID.String(), operation: "patch", before: activeTag, after: patchedTag, wantError: true},
		{name: "tag create wrong record", kind: "record_tag", targetID: destTagTarget, operation: "create", after: activeTag, wantError: true},
		{name: "tag create wrong tag", kind: "record_tag", targetID: "record_tag:44444444-4444-4444-8444-444444444444:22222222-2222-4222-8222-222222222223", operation: "create", after: activeTag, wantError: true},
		{name: "tag after-addressed patch", kind: "record_tag", targetID: destTagTarget, operation: "patch", before: activeTag, after: patchedTag, wantError: true},
		{name: "tag delete wrong record", kind: "record_tag", targetID: sourceTagTarget, operation: "delete", before: patchedTag, after: deletedTag, wantError: true},
		{name: "tag rollback patch addressed to current record", kind: "record_tag", targetID: destTagTarget, operation: "rollback", before: patchedTag, after: activeTag, wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateHistoryMutation(test.kind, test.targetID, test.operation, test.before, test.after)
			if (err != nil) != test.wantError {
				t.Fatalf("validation error = %v, wantError=%t", err, test.wantError)
			}
			// Validation is the decode of the entry's kind: it refuses the
			// same entries, and an admitted entry's typed sides are the
			// entry's own.
			operation, before, after, err := decodeEntry(test.kind, test.targetID, test.operation, test.before, test.after)
			if (err != nil) != test.wantError {
				t.Fatalf("decode error = %v, wantError=%t", err, test.wantError)
			}
			if err == nil && (operation != test.operation || !maps.Equal(before, test.before) || !maps.Equal(after, test.after)) {
				t.Fatalf("decoded %s entry = %#v -> %#v, want %#v -> %#v", operation, before, after, test.before, test.after)
			}
		})
	}
	t.Run("the tag target grammar is exact", func(t *testing.T) {
		if got := RecordTagTargetID(testSourceID, testTagID); got != sourceTagTarget {
			t.Fatalf("encoded target %q, want %q", got, sourceTagTarget)
		}
		recordID, recordTagID, err := ParseRecordTagTargetID(destTagTarget)
		if err != nil || recordID != testDestID || recordTagID != testTagID {
			t.Fatalf("parsed %s, %s, %v", recordID, recordTagID, err)
		}
		const lettered = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		for _, target := range []string{
			"",
			testTagID.String(),
			"record_tag:" + testSourceID.String(),
			"record_tag:" + testSourceID.String() + ":",
			sourceTagTarget + ":" + testTagID.String(),
			"record_link:" + testSourceID.String() + ":" + testTagID.String(),
			"Record_tag:" + testSourceID.String() + ":" + testTagID.String(),
			"record_tag:" + strings.ToUpper(lettered) + ":" + testTagID.String(),
			"record_tag:" + testSourceID.String() + ":{" + testTagID.String() + "}",
			"record_tag:urn:uuid:" + testSourceID.String() + ":" + testTagID.String(),
			"record_tag:" + strings.ReplaceAll(testSourceID.String(), "-", "") + ":" + testTagID.String(),
			"record_tag:" + uuid.Nil.String() + ":" + testTagID.String(),
			"record_tag:" + testSourceID.String() + ":" + uuid.Nil.String(),
		} {
			if _, _, err := ParseRecordTagTargetID(target); err == nil {
				t.Fatalf("accepted target %q", target)
			}
		}
	})
}

func TestDecodedMutationValuesRetainEveryCanonicalField(t *testing.T) {
	link, err := DecodeRecordLinkMutationValue(canonicalLinkValue())
	if err != nil {
		t.Fatalf("decode link restore plan: %v", err)
	}
	if link.RecordLinkID != testLinkID || link.OwnerUserID != testActorID || link.CreatedByUserID != testActorID ||
		!link.DecidedAt.Equal(testCreatedAt) || !link.CreatedAt.Equal(testCreatedAt) || link.Provenance != vocabulary.LinkProvenanceManual ||
		link.FieldKey != nil || link.Confidence != nil || link.DeletedAt != nil || link.DeletedByUserID != nil {
		t.Fatalf("decoded link value lost canonical state: %#v", link)
	}

	tag, err := DecodeRecordTagMutationValue(canonicalTagValue())
	if err != nil {
		t.Fatalf("decode tag restore plan: %v", err)
	}
	if tag.RecordTagID != testTagID || tag.RecordID != testSourceID || tag.CreatedByUserID != testActorID ||
		tag.TagName != "Urgent" || tag.NormalizedTagName != "urgent" || !tag.CreatedAt.Equal(testCreatedAt) ||
		!tag.UpdatedAt.Equal(testCreatedAt) || tag.DeletedAt != nil || tag.DeletedByUserID != nil {
		t.Fatalf("decoded tag value lost canonical state: %#v", tag)
	}
}

// Each typed row value has exactly one canonical map form: the fixed member
// set of the history shape, built fresh on every call, and the decoder
// reproduces it byte for byte.
func TestRecordMutationValuesEmitCanonicalFreshMaps(t *testing.T) {
	fieldKey, confidence := "fixture.links.field", 100
	deletedAt, deletedBy := testCreatedAt.Add(time.Minute), testActorID
	for name, test := range map[string]struct {
		value RecordLinkMutationValue
		want  map[string]any
	}{
		"active manual": {canonicalLink(), map[string]any{
			"record_link_id": testLinkID.String(), "incident_id": testIncidentID.String(),
			"src_record_id": testSourceID.String(), "dst_record_id": testDestID.String(),
			"link_type": "references_record", "field_key": nil, "provenance": "manual", "confidence": nil,
			"owner_user_id": testActorID.String(), "created_by_user_id": testActorID.String(),
			"decided_at": "2026-07-09T20:00:00.000000123Z", "created_at": "2026-07-09T20:00:00.000000123Z",
			"deleted_at": nil, "deleted_by_user_id": nil,
		}},
		"deleted auto match with field": {RecordLinkMutationValue{
			RecordLinkID: testLinkID, IncidentID: testIncidentID, SrcRecordID: testSourceID, DstRecordID: testDestID,
			LinkType: vocabulary.LinkTypeObservedOnHost, FieldKey: &fieldKey, Provenance: vocabulary.LinkProvenanceAutoMatch,
			Confidence: &confidence, OwnerUserID: testActorID, CreatedByUserID: testActorID, DecidedAt: testCreatedAt,
			CreatedAt: testCreatedAt, DeletedAt: &deletedAt, DeletedByUserID: &deletedBy,
		}, map[string]any{
			"record_link_id": testLinkID.String(), "incident_id": testIncidentID.String(),
			"src_record_id": testSourceID.String(), "dst_record_id": testDestID.String(),
			"link_type": "observed_on_host", "field_key": "fixture.links.field", "provenance": "auto_match", "confidence": 100,
			"owner_user_id": testActorID.String(), "created_by_user_id": testActorID.String(),
			"decided_at": "2026-07-09T20:00:00.000000123Z", "created_at": "2026-07-09T20:00:00.000000123Z",
			"deleted_at": "2026-07-09T20:01:00.000000123Z", "deleted_by_user_id": testActorID.String(),
		}},
	} {
		t.Run("link "+name, func(t *testing.T) {
			first := test.value.Map()
			if !maps.Equal(first, test.want) || len(first) != len(recordLinkMembers) {
				t.Fatalf("link map = %#v, want %#v", first, test.want)
			}
			first["record_link_id"] = "mutated"
			if second := test.value.Map(); !maps.Equal(second, test.want) {
				t.Fatalf("link map was not fresh: %#v", second)
			}
			decoded, err := DecodeRecordLinkMutationValue(test.want)
			if err != nil {
				t.Fatalf("decode link value: %v", err)
			}
			if !maps.Equal(decoded.Map(), test.want) || !decoded.Equal(test.value) {
				t.Fatalf("decoded link map = %#v, want %#v", decoded.Map(), test.want)
			}
		})
	}

	deletedTag := canonicalTag()
	deletedTag.UpdatedAt, deletedTag.DeletedAt, deletedTag.DeletedByUserID = deletedAt, &deletedAt, &deletedBy
	for name, test := range map[string]struct {
		value RecordTagMutationValue
		want  map[string]any
	}{
		"active": {canonicalTag(), map[string]any{
			"record_tag_id": testTagID.String(), "incident_id": testIncidentID.String(), "record_id": testSourceID.String(),
			"tag_name": "Urgent", "normalized_tag_name": "urgent", "created_by_user_id": testActorID.String(),
			"created_at": "2026-07-09T20:00:00.000000123Z", "updated_at": "2026-07-09T20:00:00.000000123Z",
			"deleted_at": nil, "deleted_by_user_id": nil,
		}},
		"deleted": {deletedTag, map[string]any{
			"record_tag_id": testTagID.String(), "incident_id": testIncidentID.String(), "record_id": testSourceID.String(),
			"tag_name": "Urgent", "normalized_tag_name": "urgent", "created_by_user_id": testActorID.String(),
			"created_at": "2026-07-09T20:00:00.000000123Z", "updated_at": "2026-07-09T20:01:00.000000123Z",
			"deleted_at": "2026-07-09T20:01:00.000000123Z", "deleted_by_user_id": testActorID.String(),
		}},
	} {
		t.Run("tag "+name, func(t *testing.T) {
			first := test.value.Map()
			if !maps.Equal(first, test.want) || len(first) != len(recordTagMembers) {
				t.Fatalf("tag map = %#v, want %#v", first, test.want)
			}
			first["tag_name"] = "mutated"
			if second := test.value.Map(); !maps.Equal(second, test.want) {
				t.Fatalf("tag map was not fresh: %#v", second)
			}
			decoded, err := DecodeRecordTagMutationValue(test.want)
			if err != nil {
				t.Fatalf("decode tag value: %v", err)
			}
			if !maps.Equal(decoded.Map(), test.want) || !decoded.Equal(test.value) {
				t.Fatalf("decoded tag map = %#v, want %#v", decoded.Map(), test.want)
			}
		})
	}

	// Equal compares typed members, and agrees with comparing the canonical
	// maps: one changed member makes two values unequal, and the same
	// instant in another zone does not. HasProvenanceAndConfidence compares
	// only those two members, by value.
	t.Run("equality agrees with the canonical form", func(t *testing.T) {
		zone := time.FixedZone("UTC-4", -4*60*60)
		otherID, fieldKey, confidence, later := uuid.MustParse("77777777-7777-4777-8777-777777777777"), "fixture.links.field", 7, testCreatedAt.Add(time.Second)
		for name, mutate := range map[string]func(*RecordLinkMutationValue){
			"same value": func(*RecordLinkMutationValue) {},
			"another zone": func(v *RecordLinkMutationValue) {
				v.DecidedAt, v.CreatedAt = testCreatedAt.In(zone), testCreatedAt.In(zone)
			},
			"link":          func(v *RecordLinkMutationValue) { v.RecordLinkID = otherID },
			"incident":      func(v *RecordLinkMutationValue) { v.IncidentID = otherID },
			"source":        func(v *RecordLinkMutationValue) { v.SrcRecordID = otherID },
			"destination":   func(v *RecordLinkMutationValue) { v.DstRecordID = otherID },
			"link type":     func(v *RecordLinkMutationValue) { v.LinkType = vocabulary.LinkTypeDerivedFrom },
			"field key":     func(v *RecordLinkMutationValue) { v.FieldKey = &fieldKey },
			"provenance":    func(v *RecordLinkMutationValue) { v.Provenance = vocabulary.LinkProvenanceImport },
			"confidence":    func(v *RecordLinkMutationValue) { v.Confidence = &confidence },
			"owner":         func(v *RecordLinkMutationValue) { v.OwnerUserID = otherID },
			"creator":       func(v *RecordLinkMutationValue) { v.CreatedByUserID = otherID },
			"decision time": func(v *RecordLinkMutationValue) { v.DecidedAt = later },
			"creation time": func(v *RecordLinkMutationValue) { v.CreatedAt = later },
			"deletion time": func(v *RecordLinkMutationValue) { v.DeletedAt = &later },
			"deleting user": func(v *RecordLinkMutationValue) { v.DeletedByUserID = &otherID },
		} {
			other := canonicalLink()
			mutate(&other)
			if got, want := canonicalLink().Equal(other), maps.Equal(canonicalLink().Map(), other.Map()); got != want || got != (name == "same value" || name == "another zone") {
				t.Fatalf("link %s: Equal = %t, canonical maps equal = %t", name, got, want)
			}
			if got := canonicalLink().HasProvenanceAndConfidence(other.Provenance, other.Confidence); got != (name != "provenance" && name != "confidence") {
				t.Fatalf("link %s: HasProvenanceAndConfidence = %t", name, got)
			}
		}
		matched, asked := 100, 100
		automatic := canonicalLink()
		automatic.Provenance, automatic.Confidence = vocabulary.LinkProvenanceAutoMatch, &matched
		if !automatic.HasProvenanceAndConfidence(vocabulary.LinkProvenanceAutoMatch, &asked) || automatic.HasProvenanceAndConfidence(vocabulary.LinkProvenanceAutoMatch, nil) {
			t.Fatal("HasProvenanceAndConfidence compares confidence by value, and a missing confidence differs")
		}
		for name, mutate := range map[string]func(*RecordTagMutationValue){
			"same value": func(*RecordTagMutationValue) {},
			"another zone": func(v *RecordTagMutationValue) {
				v.CreatedAt, v.UpdatedAt = testCreatedAt.In(zone), testCreatedAt.In(zone)
			},
			"tag":             func(v *RecordTagMutationValue) { v.RecordTagID = otherID },
			"incident":        func(v *RecordTagMutationValue) { v.IncidentID = otherID },
			"record":          func(v *RecordTagMutationValue) { v.RecordID = otherID },
			"name":            func(v *RecordTagMutationValue) { v.TagName = "Other" },
			"normalized name": func(v *RecordTagMutationValue) { v.NormalizedTagName = "other" },
			"creator":         func(v *RecordTagMutationValue) { v.CreatedByUserID = otherID },
			"creation time":   func(v *RecordTagMutationValue) { v.CreatedAt = later },
			"update time":     func(v *RecordTagMutationValue) { v.UpdatedAt = later },
			"deletion time":   func(v *RecordTagMutationValue) { v.DeletedAt = &later },
			"deleting user":   func(v *RecordTagMutationValue) { v.DeletedByUserID = &otherID },
		} {
			other := canonicalTag()
			mutate(&other)
			if got, want := canonicalTag().Equal(other), maps.Equal(canonicalTag().Map(), other.Map()); got != want || got != (name == "same value" || name == "another zone") {
				t.Fatalf("tag %s: Equal = %t, canonical maps equal = %t", name, got, want)
			}
		}
	})
}

// decodeEntry decodes a history entry of either kind and returns its
// operation and its sides as canonical maps, nil for an absent side.
func decodeEntry(kind, targetID, operation string, before, after map[string]any) (string, map[string]any, map[string]any, error) {
	if kind == TargetRecordLink {
		entry, err := DecodeRecordLinkMutation(targetID, operation, before, after)
		if err != nil {
			return "", nil, nil, err
		}
		return entry.Operation, sideMap(entry.Before), entry.After.Map(), nil
	}
	entry, err := DecodeRecordTagMutation(targetID, operation, before, after)
	if err != nil {
		return "", nil, nil, err
	}
	return entry.Operation, sideMap(entry.Before), entry.After.Map(), nil
}

func sideMap[T interface{ Map() map[string]any }](side *T) map[string]any {
	if side == nil {
		return nil
	}
	return (*side).Map()
}

func canonicalLink() RecordLinkMutationValue {
	return RecordLinkMutationValue{
		RecordLinkID: testLinkID, IncidentID: testIncidentID, SrcRecordID: testSourceID,
		DstRecordID: testDestID, LinkType: vocabulary.LinkTypeReferencesRecord, Provenance: vocabulary.LinkProvenanceManual,
		OwnerUserID: testActorID, CreatedByUserID: testActorID, DecidedAt: testCreatedAt, CreatedAt: testCreatedAt,
	}
}

func canonicalTag() RecordTagMutationValue {
	return RecordTagMutationValue{
		RecordTagID: testTagID, IncidentID: testIncidentID, RecordID: testSourceID,
		TagName: "Urgent", NormalizedTagName: "urgent", CreatedByUserID: testActorID,
		CreatedAt: testCreatedAt, UpdatedAt: testCreatedAt,
	}
}

func canonicalLinkValue() map[string]any {
	return canonicalLink().Map()
}

func canonicalTagValue() map[string]any {
	return canonicalTag().Map()
}
