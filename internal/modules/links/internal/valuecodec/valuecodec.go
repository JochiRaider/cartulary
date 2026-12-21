// Package valuecodec is the pure canonical codec of Links history values and
// targets. It has no database dependency.
package valuecodec

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// The target kinds and operations of Links history entries (Core 02
// REQ-02-267). Every Links package names them through these constants.
const (
	TargetRecordLink = "record_link"
	TargetRecordTag  = "record_tag"

	OperationCreate   = "create"
	OperationPatch    = "patch"
	OperationDelete   = "delete"
	OperationRollback = "rollback"
)

// RecordLinkMutationValue is one record_links row as a history value. Map
// returns its canonical form, the only form history stores.
type RecordLinkMutationValue struct {
	RecordLinkID    uuid.UUID
	IncidentID      uuid.UUID
	SrcRecordID     uuid.UUID
	DstRecordID     uuid.UUID
	LinkType        vocabulary.LinkType
	FieldKey        *string
	Provenance      vocabulary.LinkProvenance
	Confidence      *int
	OwnerUserID     uuid.UUID
	CreatedByUserID uuid.UUID
	DecidedAt       time.Time
	CreatedAt       time.Time
	DeletedAt       *time.Time
	DeletedByUserID *uuid.UUID
}

// RecordTagMutationValue is one record_tags row as a history value. Map
// returns its canonical form, the only form history stores.
type RecordTagMutationValue struct {
	RecordTagID       uuid.UUID
	IncidentID        uuid.UUID
	RecordID          uuid.UUID
	TagName           string
	NormalizedTagName string
	CreatedByUserID   uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
	DeletedByUserID   *uuid.UUID
}

// RecordLinkMutation is an admitted record_link history entry: its operation
// and its typed sides. Before is nil only for a create.
type RecordLinkMutation struct {
	Operation string
	Before    *RecordLinkMutationValue
	After     RecordLinkMutationValue
}

// RecordTagMutation is an admitted record_tag history entry: its operation
// and its typed sides. Before is nil only for a create.
type RecordTagMutation struct {
	Operation string
	Before    *RecordTagMutationValue
	After     RecordTagMutationValue
}

var recordLinkMembers = []string{
	"record_link_id", "incident_id", "src_record_id", "dst_record_id",
	"link_type", "field_key", "provenance", "confidence", "owner_user_id",
	"created_by_user_id", "decided_at", "created_at", "deleted_at",
	"deleted_by_user_id",
}

var recordTagMembers = []string{
	"record_tag_id", "incident_id", "record_id", "tag_name",
	"normalized_tag_name", "created_by_user_id", "created_at", "updated_at",
	"deleted_at", "deleted_by_user_id",
}

// HistoryRecordReference is one record that a history value names, with the
// incident the value places it in.
type HistoryRecordReference struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
}

// HistoryRecordReferences admits only the reference scalars. Complete shape and
// operation admission remains with ValidateHistoryMutation.
func HistoryRecordReferences(targetKind string, beforeValue, afterValue map[string]any) ([]HistoryRecordReference, error) {
	var fields []string
	switch targetKind {
	case TargetRecordLink:
		fields = []string{"src_record_id", "dst_record_id"}
	case TargetRecordTag:
		fields = []string{"record_id"}
	default:
		return nil, fmt.Errorf("unsupported target kind")
	}
	var references []HistoryRecordReference
	for _, value := range []map[string]any{beforeValue, afterValue} {
		if value == nil {
			continue
		}
		incidentID, err := canonicalUUID(value, "incident_id")
		if err != nil {
			return nil, err
		}
		for _, field := range fields {
			recordID, err := canonicalUUID(value, field)
			if err != nil {
				return nil, err
			}
			references = append(references, HistoryRecordReference{IncidentID: incidentID, RecordID: recordID})
		}
	}
	return references, nil
}

// ValidateHistoryMutation admits a retained history entry. It is the decode
// of the entry's kind with the decoded entry discarded.
func ValidateHistoryMutation(targetKind string, targetID string, operationKind string, beforeValue map[string]any, afterValue map[string]any) error {
	var err error
	switch targetKind {
	case TargetRecordLink:
		_, err = DecodeRecordLinkMutation(targetID, operationKind, beforeValue, afterValue)
	case TargetRecordTag:
		_, err = DecodeRecordTagMutation(targetID, operationKind, beforeValue, afterValue)
	default:
		err = fmt.Errorf("unsupported target kind")
	}
	return err
}

// DecodeRecordLinkMutation decodes each side of a retained record_link entry
// once and admits the entry: its sides for the operation, the transition
// between them, and its target, which is the link both sides hold.
func DecodeRecordLinkMutation(targetID string, operationKind string, beforeValue map[string]any, afterValue map[string]any) (RecordLinkMutation, error) {
	if operationKind == OperationCreate {
		if beforeValue != nil || afterValue == nil {
			return RecordLinkMutation{}, fmt.Errorf("invalid create sides")
		}
		after, err := DecodeRecordLinkMutationValue(afterValue)
		if err != nil || after.DeletedAt != nil || targetID != after.RecordLinkID.String() {
			return RecordLinkMutation{}, fmt.Errorf("invalid create value")
		}
		return RecordLinkMutation{Operation: operationKind, After: after}, nil
	}
	if beforeValue == nil || afterValue == nil {
		return RecordLinkMutation{}, fmt.Errorf("missing retained side")
	}
	before, err := DecodeRecordLinkMutationValue(beforeValue)
	if err != nil {
		return RecordLinkMutation{}, err
	}
	after, err := DecodeRecordLinkMutationValue(afterValue)
	if err != nil {
		return RecordLinkMutation{}, err
	}
	if targetID != before.RecordLinkID.String() || !sameRecordLinkIdentity(before, after) || before.Equal(after) {
		return RecordLinkMutation{}, fmt.Errorf("unstable link identity")
	}
	switch operationKind {
	case OperationPatch:
		if before.DeletedAt != nil || after.DeletedAt != nil ||
			before.CreatedByUserID != after.CreatedByUserID || !before.CreatedAt.Equal(after.CreatedAt) {
			return RecordLinkMutation{}, fmt.Errorf("invalid patch transition")
		}
	case OperationDelete:
		if before.DeletedAt != nil || after.DeletedAt == nil ||
			!equalRecordLinkExceptDeletion(before, after) {
			return RecordLinkMutation{}, fmt.Errorf("invalid delete transition")
		}
	case OperationRollback:
		if !legalRecordLinkRollbackTransition(before, after) {
			return RecordLinkMutation{}, fmt.Errorf("invalid rollback transition")
		}
	default:
		return RecordLinkMutation{}, fmt.Errorf("unsupported operation")
	}
	return RecordLinkMutation{Operation: operationKind, Before: &before, After: after}, nil
}

// DecodeRecordTagMutation decodes each side of a retained record_tag entry
// once and admits the entry: its sides for the operation, the transition
// between them, and its target, which names the record the operation
// addresses (RecordTagTargetID).
func DecodeRecordTagMutation(targetID string, operationKind string, beforeValue map[string]any, afterValue map[string]any) (RecordTagMutation, error) {
	if operationKind == OperationCreate {
		if beforeValue != nil || afterValue == nil {
			return RecordTagMutation{}, fmt.Errorf("invalid create sides")
		}
		after, err := DecodeRecordTagMutationValue(afterValue)
		if err != nil || after.DeletedAt != nil || targetID != RecordTagTargetID(after.RecordID, after.RecordTagID) {
			return RecordTagMutation{}, fmt.Errorf("invalid create value")
		}
		return RecordTagMutation{Operation: operationKind, After: after}, nil
	}
	if beforeValue == nil || afterValue == nil {
		return RecordTagMutation{}, fmt.Errorf("missing retained side")
	}
	before, err := DecodeRecordTagMutationValue(beforeValue)
	if err != nil {
		return RecordTagMutation{}, err
	}
	after, err := DecodeRecordTagMutationValue(afterValue)
	if err != nil {
		return RecordTagMutation{}, err
	}
	if before.RecordTagID != after.RecordTagID || before.IncidentID != after.IncidentID ||
		before.CreatedByUserID != after.CreatedByUserID || !before.CreatedAt.Equal(after.CreatedAt) ||
		before.TagName != after.TagName || before.NormalizedTagName != after.NormalizedTagName ||
		before.Equal(after) {
		return RecordTagMutation{}, fmt.Errorf("unstable tag identity")
	}
	switch operationKind {
	case OperationPatch:
		if targetID != RecordTagTargetID(before.RecordID, before.RecordTagID) ||
			before.DeletedAt != nil || after.DeletedAt != nil || !after.UpdatedAt.After(before.UpdatedAt) {
			return RecordTagMutation{}, fmt.Errorf("invalid patch transition")
		}
	case OperationDelete:
		if targetID != RecordTagTargetID(before.RecordID, before.RecordTagID) ||
			before.RecordID != after.RecordID || before.DeletedAt != nil || after.DeletedAt == nil ||
			!after.UpdatedAt.Equal(*after.DeletedAt) || !after.UpdatedAt.After(before.UpdatedAt) {
			return RecordTagMutation{}, fmt.Errorf("invalid delete transition")
		}
	case OperationRollback:
		if targetID != RecordTagTargetID(after.RecordID, after.RecordTagID) ||
			!legalRecordTagRollbackTransition(before, after) {
			return RecordTagMutation{}, fmt.Errorf("invalid rollback transition")
		}
	default:
		return RecordTagMutation{}, fmt.Errorf("unsupported operation")
	}
	return RecordTagMutation{Operation: operationKind, Before: &before, After: after}, nil
}

// DecodeRecordLinkMutationValue decodes the canonical history form of a link:
// exactly its members, each in its canonical text, holding a value that
// Validate admits.
func DecodeRecordLinkMutationValue(value map[string]any) (RecordLinkMutationValue, error) {
	if err := exactMembers(value, recordLinkMembers); err != nil {
		return RecordLinkMutationValue{}, err
	}
	member := memberReader{value: value}
	link := RecordLinkMutationValue{
		RecordLinkID:    member.uuid("record_link_id"),
		IncidentID:      member.uuid("incident_id"),
		SrcRecordID:     member.uuid("src_record_id"),
		DstRecordID:     member.uuid("dst_record_id"),
		LinkType:        member.linkType("link_type"),
		FieldKey:        member.nullableText("field_key"),
		Provenance:      member.provenance("provenance"),
		Confidence:      member.nullableInteger("confidence"),
		OwnerUserID:     member.uuid("owner_user_id"),
		CreatedByUserID: member.uuid("created_by_user_id"),
		DecidedAt:       member.timestamp("decided_at"),
		CreatedAt:       member.timestamp("created_at"),
		DeletedAt:       member.nullableTimestamp("deleted_at"),
		DeletedByUserID: member.nullableUUID("deleted_by_user_id"),
	}
	if member.err != nil {
		return RecordLinkMutationValue{}, member.err
	}
	if err := link.Validate(); err != nil {
		return RecordLinkMutationValue{}, err
	}
	return link, nil
}

// DecodeRecordTagMutationValue decodes the canonical history form of a tag:
// exactly its members, each in its canonical text, holding a value that
// Validate admits.
func DecodeRecordTagMutationValue(value map[string]any) (RecordTagMutationValue, error) {
	if err := exactMembers(value, recordTagMembers); err != nil {
		return RecordTagMutationValue{}, err
	}
	member := memberReader{value: value}
	tag := RecordTagMutationValue{
		RecordTagID:       member.uuid("record_tag_id"),
		IncidentID:        member.uuid("incident_id"),
		RecordID:          member.uuid("record_id"),
		TagName:           member.text("tag_name"),
		NormalizedTagName: member.text("normalized_tag_name"),
		CreatedByUserID:   member.uuid("created_by_user_id"),
		CreatedAt:         member.timestamp("created_at"),
		UpdatedAt:         member.timestamp("updated_at"),
		DeletedAt:         member.nullableTimestamp("deleted_at"),
		DeletedByUserID:   member.nullableUUID("deleted_by_user_id"),
	}
	if member.err != nil {
		return RecordTagMutationValue{}, member.err
	}
	if err := tag.Validate(); err != nil {
		return RecordTagMutationValue{}, err
	}
	return tag, nil
}

// Validate reports whether the link is a value history can hold: the rules
// its canonical form must meet beyond its member types. It admits exactly the
// links whose Map DecodeRecordLinkMutationValue accepts, so a stored row is
// checked without a map.
func (v RecordLinkMutationValue) Validate() error {
	switch {
	case !nonNilUUIDs(v.RecordLinkID, v.IncidentID, v.SrcRecordID, v.DstRecordID, v.OwnerUserID, v.CreatedByUserID) ||
		v.DeletedByUserID != nil && *v.DeletedByUserID == uuid.Nil:
		return fmt.Errorf("invalid identifier")
	case v.SrcRecordID == v.DstRecordID:
		return fmt.Errorf("identical endpoints")
	case v.LinkType.String() == "":
		return fmt.Errorf("invalid link_type")
	case v.FieldKey != nil && (*v.FieldKey == "" || strings.TrimSpace(*v.FieldKey) != *v.FieldKey):
		return fmt.Errorf("invalid field_key")
	case v.Provenance.String() == "":
		return fmt.Errorf("invalid provenance")
	case v.Confidence != nil && (*v.Confidence < 0 || *v.Confidence > 100):
		return fmt.Errorf("invalid confidence")
	case v.Provenance == vocabulary.LinkProvenanceManual && v.Confidence != nil:
		return fmt.Errorf("manual confidence must be null")
	case v.Provenance == vocabulary.LinkProvenanceAutoMatch &&
		(v.LinkType != vocabulary.LinkTypeObservedOnHost && v.LinkType != vocabulary.LinkTypeObservedAsIdentity || v.Confidence == nil || *v.Confidence != 100):
		return fmt.Errorf("invalid auto_match metadata")
	case !canonicalInstants(v.DecidedAt, v.CreatedAt) || v.DeletedAt != nil && !canonicalInstants(*v.DeletedAt):
		return fmt.Errorf("invalid timestamp")
	case (v.DeletedAt == nil) != (v.DeletedByUserID == nil):
		return fmt.Errorf("invalid deletion tuple")
	case v.DeletedAt != nil && v.DeletedAt.Before(v.CreatedAt):
		return fmt.Errorf("invalid deletion timestamp")
	}
	return nil
}

// Validate reports whether the tag is a value history can hold, as the link
// Validate does for links.
func (v RecordTagMutationValue) Validate() error {
	switch {
	case !nonNilUUIDs(v.RecordTagID, v.IncidentID, v.RecordID, v.CreatedByUserID) ||
		v.DeletedByUserID != nil && *v.DeletedByUserID == uuid.Nil:
		return fmt.Errorf("invalid identifier")
	case v.TagName == "" || v.NormalizedTagName == "":
		return fmt.Errorf("missing tag name")
	case !canonicalInstants(v.CreatedAt, v.UpdatedAt) || v.DeletedAt != nil && !canonicalInstants(*v.DeletedAt):
		return fmt.Errorf("invalid timestamp")
	case v.UpdatedAt.Before(v.CreatedAt):
		return fmt.Errorf("invalid updated_at")
	case (v.DeletedAt == nil) != (v.DeletedByUserID == nil):
		return fmt.Errorf("invalid deletion tuple")
	case v.DeletedAt != nil && !v.DeletedAt.Equal(v.UpdatedAt):
		return fmt.Errorf("deleted_at must equal updated_at")
	}
	return nil
}

// Map returns the canonical history form of the link as a fresh map.
func (v RecordLinkMutationValue) Map() map[string]any {
	value := map[string]any{
		"record_link_id":     v.RecordLinkID.String(),
		"incident_id":        v.IncidentID.String(),
		"src_record_id":      v.SrcRecordID.String(),
		"dst_record_id":      v.DstRecordID.String(),
		"link_type":          v.LinkType.String(),
		"field_key":          nil,
		"provenance":         v.Provenance.String(),
		"confidence":         integerPointerValue(v.Confidence),
		"owner_user_id":      v.OwnerUserID.String(),
		"created_by_user_id": v.CreatedByUserID.String(),
		"decided_at":         v.DecidedAt.UTC().Format(time.RFC3339Nano),
		"created_at":         v.CreatedAt.UTC().Format(time.RFC3339Nano),
		"deleted_at":         formatTimestampPointer(v.DeletedAt),
		"deleted_by_user_id": formatUUIDPointer(v.DeletedByUserID),
	}
	if v.FieldKey != nil {
		value["field_key"] = *v.FieldKey
	}
	return value
}

// Equal reports whether two links hold the same value: every member equal,
// and each timestamp the same instant.
func (v RecordLinkMutationValue) Equal(other RecordLinkMutationValue) bool {
	return equalRecordLinkExceptDeletion(v, other) &&
		equalPointers(v.DeletedAt, other.DeletedAt, time.Time.Equal) &&
		equalPointers(v.DeletedByUserID, other.DeletedByUserID, equalComparable)
}

// HasProvenanceAndConfidence reports whether the link holds this provenance
// and confidence. An upsert that matches both leaves the link unchanged.
func (v RecordLinkMutationValue) HasProvenanceAndConfidence(provenance vocabulary.LinkProvenance, confidence *int) bool {
	return v.Provenance == provenance && equalPointers(v.Confidence, confidence, equalComparable)
}

// Map returns the canonical history form of the tag as a fresh map.
func (v RecordTagMutationValue) Map() map[string]any {
	return map[string]any{
		"record_tag_id":       v.RecordTagID.String(),
		"incident_id":         v.IncidentID.String(),
		"record_id":           v.RecordID.String(),
		"tag_name":            v.TagName,
		"normalized_tag_name": v.NormalizedTagName,
		"created_by_user_id":  v.CreatedByUserID.String(),
		"created_at":          v.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updated_at":          v.UpdatedAt.UTC().Format(time.RFC3339Nano),
		"deleted_at":          formatTimestampPointer(v.DeletedAt),
		"deleted_by_user_id":  formatUUIDPointer(v.DeletedByUserID),
	}
}

// Equal reports whether two tags hold the same value, as the link Equal does
// for links.
func (v RecordTagMutationValue) Equal(other RecordTagMutationValue) bool {
	return v.RecordTagID == other.RecordTagID && v.IncidentID == other.IncidentID && v.RecordID == other.RecordID &&
		v.TagName == other.TagName && v.NormalizedTagName == other.NormalizedTagName &&
		v.CreatedByUserID == other.CreatedByUserID && v.CreatedAt.Equal(other.CreatedAt) && v.UpdatedAt.Equal(other.UpdatedAt) &&
		equalPointers(v.DeletedAt, other.DeletedAt, time.Time.Equal) &&
		equalPointers(v.DeletedByUserID, other.DeletedByUserID, equalComparable)
}

func exactMembers(value map[string]any, members []string) error {
	if value == nil || len(value) != len(members) {
		return fmt.Errorf("invalid member set")
	}
	for _, member := range members {
		if _, ok := value[member]; !ok {
			return fmt.Errorf("missing %s", member)
		}
	}
	return nil
}

// memberReader reads the typed members of one history value whose member set
// is exact. It keeps the first member that is not in its canonical text, and
// every read after that returns a zero value.
type memberReader struct {
	value map[string]any
	err   error
}

func (r *memberReader) fail(key string) {
	r.err = fmt.Errorf("invalid %s", key)
}

func (r *memberReader) uuid(key string) uuid.UUID {
	if r.err != nil {
		return uuid.Nil
	}
	parsed, err := canonicalUUID(r.value, key)
	r.err = err
	return parsed
}

func (r *memberReader) nullableUUID(key string) *uuid.UUID {
	if r.err != nil || r.value[key] == nil {
		return nil
	}
	parsed := r.uuid(key)
	return &parsed
}

func (r *memberReader) text(key string) string {
	if r.err != nil {
		return ""
	}
	text, ok := r.value[key].(string)
	if !ok {
		r.fail(key)
	}
	return text
}

func (r *memberReader) nullableText(key string) *string {
	if r.err != nil || r.value[key] == nil {
		return nil
	}
	text := r.text(key)
	return &text
}

func (r *memberReader) linkType(key string) vocabulary.LinkType {
	text := r.text(key)
	if r.err != nil {
		return vocabulary.LinkTypeInvalid
	}
	linkType, err := vocabulary.ParseLinkType(text)
	if err != nil {
		r.fail(key)
	}
	return linkType
}

func (r *memberReader) provenance(key string) vocabulary.LinkProvenance {
	text := r.text(key)
	if r.err != nil {
		return vocabulary.LinkProvenanceInvalid
	}
	provenance, err := vocabulary.ParseLinkProvenance(text)
	if err != nil {
		r.fail(key)
	}
	return provenance
}

func (r *memberReader) timestamp(key string) time.Time {
	if r.err != nil {
		return time.Time{}
	}
	parsed, err := canonicalTimestamp(r.value, key)
	r.err = err
	return parsed
}

func (r *memberReader) nullableTimestamp(key string) *time.Time {
	if r.err != nil || r.value[key] == nil {
		return nil
	}
	parsed := r.timestamp(key)
	return &parsed
}

func (r *memberReader) nullableInteger(key string) *int {
	if r.err != nil {
		return nil
	}
	parsed, err := nullableInteger(r.value, key)
	r.err = err
	return parsed
}

func canonicalUUID(value map[string]any, key string) (uuid.UUID, error) {
	text, ok := value[key].(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("invalid %s", key)
	}
	parsed, err := uuid.Parse(text)
	if err != nil || parsed == uuid.Nil || parsed.String() != text {
		return uuid.Nil, fmt.Errorf("invalid %s", key)
	}
	return parsed, nil
}

func canonicalTimestamp(value map[string]any, key string) (time.Time, error) {
	text, ok := value[key].(string)
	if !ok {
		return time.Time{}, fmt.Errorf("invalid %s", key)
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil || parsed.UTC().Format(time.RFC3339Nano) != text {
		return time.Time{}, fmt.Errorf("invalid %s", key)
	}
	return parsed.UTC(), nil
}

// nullableInteger reads an integer member in each form a producer sends: int
// from Map, float64 from stored history JSON and json.Number from a bundle.
func nullableInteger(value map[string]any, key string) (*int, error) {
	if value[key] == nil {
		return nil, nil
	}
	var parsed int64
	switch typed := value[key].(type) {
	case int:
		parsed = int64(typed)
	case float64:
		parsed = int64(typed)
		if float64(parsed) != typed {
			return nil, fmt.Errorf("invalid %s", key)
		}
	case json.Number:
		value, err := strconv.ParseInt(typed.String(), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid %s", key)
		}
		parsed = value
	default:
		return nil, fmt.Errorf("invalid %s", key)
	}
	if int64(int(parsed)) != parsed {
		return nil, fmt.Errorf("invalid %s", key)
	}
	result := int(parsed)
	return &result, nil
}

// canonicalInstants reports whether each instant has a canonical RFC 3339
// text, which needs a four-digit year.
func canonicalInstants(instants ...time.Time) bool {
	for _, at := range instants {
		if year := at.UTC().Year(); year < 0 || year > 9999 {
			return false
		}
	}
	return true
}

func nonNilUUIDs(ids ...uuid.UUID) bool {
	for _, id := range ids {
		if id == uuid.Nil {
			return false
		}
	}
	return true
}

const recordTagTargetPrefix = "record_tag:"

// RecordTagTargetID is the sole encoding of a record_tag history target (Core
// 02 REQ-02-268): record_tag:<canonical record UUID>:<canonical record tag
// UUID>. The operation chooses the record: a create addresses the after
// value's record, a patch or delete the before value's record, and an inverse
// keeps the target it reverses.
func RecordTagTargetID(recordID uuid.UUID, recordTagID uuid.UUID) string {
	return recordTagTargetPrefix + recordID.String() + ":" + recordTagID.String()
}

// ParseRecordTagTargetID accepts exactly what RecordTagTargetID emits: two
// canonical, non-nil UUIDs after the record_tag prefix.
func ParseRecordTagTargetID(targetID string) (uuid.UUID, uuid.UUID, error) {
	rest, prefixed := strings.CutPrefix(targetID, recordTagTargetPrefix)
	recordText, tagText, separated := strings.Cut(rest, ":")
	recordID, recordErr := uuid.Parse(recordText)
	tagID, tagErr := uuid.Parse(tagText)
	if !prefixed || !separated || recordErr != nil || tagErr != nil ||
		recordID == uuid.Nil || tagID == uuid.Nil ||
		recordID.String() != recordText || tagID.String() != tagText {
		return uuid.Nil, uuid.Nil, fmt.Errorf("invalid record_tag target %q", targetID)
	}
	return recordID, tagID, nil
}

func sameRecordLinkIdentity(left RecordLinkMutationValue, right RecordLinkMutationValue) bool {
	return left.RecordLinkID == right.RecordLinkID && left.IncidentID == right.IncidentID &&
		left.SrcRecordID == right.SrcRecordID && left.DstRecordID == right.DstRecordID &&
		left.LinkType == right.LinkType
}

func equalRecordLinkExceptDeletion(left RecordLinkMutationValue, right RecordLinkMutationValue) bool {
	return sameRecordLinkIdentity(left, right) && equalPointers(left.FieldKey, right.FieldKey, equalComparable) &&
		left.HasProvenanceAndConfidence(right.Provenance, right.Confidence) &&
		left.OwnerUserID == right.OwnerUserID && left.CreatedByUserID == right.CreatedByUserID &&
		left.DecidedAt.Equal(right.DecidedAt) && left.CreatedAt.Equal(right.CreatedAt)
}

func legalRecordLinkRollbackTransition(before RecordLinkMutationValue, after RecordLinkMutationValue) bool {
	if before.CreatedByUserID != after.CreatedByUserID || !before.CreatedAt.Equal(after.CreatedAt) {
		return false
	}
	switch {
	case before.DeletedAt == nil && after.DeletedAt != nil:
		return equalRecordLinkExceptDeletion(before, after)
	case before.DeletedAt != nil && after.DeletedAt == nil:
		return equalRecordLinkExceptDeletion(before, after)
	case before.DeletedAt == nil && after.DeletedAt == nil:
		return true
	default:
		return false
	}
}

func legalRecordTagRollbackTransition(before RecordTagMutationValue, after RecordTagMutationValue) bool {
	switch {
	case before.DeletedAt == nil && after.DeletedAt != nil:
		return before.RecordID == after.RecordID
	case before.DeletedAt != nil && after.DeletedAt == nil:
		return before.RecordID == after.RecordID
	case before.DeletedAt == nil && after.DeletedAt == nil:
		return true
	default:
		return false
	}
}

// equalPointers reports whether both pointers are nil, or both are set and
// equal holds for their values.
func equalPointers[T any](left *T, right *T, equal func(T, T) bool) bool {
	return left == nil && right == nil || left != nil && right != nil && equal(*left, *right)
}

func equalComparable[T comparable](left T, right T) bool {
	return left == right
}

func formatTimestampPointer(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func formatUUIDPointer(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return value.String()
}

func integerPointerValue(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}
