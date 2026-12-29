package entities

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

const (
	entityMentionsBundlePath = "data/entity_mentions.ndjson"
	hostsBundlePath          = "data/hosts.ndjson"
	identitiesBundlePath     = "data/identities.ndjson"
	preservedIDsBundlePath   = "data/entity_preserved_identifiers.ndjson"
	entityAliasesBundlePath  = "data/entity_aliases.ndjson"
	entitySourceIdentity     = "entities.source_identity_admitted"
	entityRowShape           = "entities.row_shape_exact"
	entityTextStored         = "entities.normalization_exact"
	entityOrdered            = "entities.alias_identifier_ordered"
	entityMentionsObserved   = "entities.mentions_observational"
	entityEnvelopeTypeScope  = "entities.envelope_type_scope"
	entityResolutionMerge    = "entities.resolution_merge_coherent"
	entityNormalized         = "entities.alias_identifier_normalized"
	entityClassified         = "entities.alias_identifier_classified"
	entityUnique             = "entities.alias_identifier_unique"
	entitySameIncident       = "entities.alias_identifier_same_incident"
	entityAttribution        = "entities.attribution_exact"
)

// entityInvariantPrecedence lists the family's invariants in the precedence
// order of Core 01 REQ-01-666: of several defects the earliest is reported.
var entityInvariantPrecedence = []string{
	entitySourceIdentity, entityRowShape, entityTextStored, entityOrdered, entityMentionsObserved,
	entityEnvelopeTypeScope, entityResolutionMerge, entityNormalized, entityClassified, entityUnique,
	entitySameIncident, entityAttribution,
}

// entityMemberKind is the JSON type and scalar form a member is declared in.
type entityMemberKind uint8

const (
	entityUUIDMember entityMemberKind = iota + 1
	entityNullableUUIDMember
	entityTextMember
	entityNullableTextMember
	entityIntegerMember
	entityTimestampMember
	entityNullableTimestampMember
)

// entityPortablePath declares one logical path: its stable identity and the
// kind of every member of a row.
type entityPortablePath struct {
	identity string
	members  map[string]entityMemberKind
}

// entityShapedRow holds the members of one row after the shape pass, each in
// the Go type of its declared kind and nil for a null member.
type entityShapedRow map[string]any

var (
	entityPortableIntegerPattern   = regexp.MustCompile(`^(?:0|[1-9][0-9]*)$`)
	entityPortableTimestampPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]{1,6})?\+00:00$`)

	// The text members of a Host row and of an Identity row are declared
	// nullable, display_name included: a null display name is a defect of the
	// text rule, not of the row's shape (Core 01 REQ-01-666).
	hostPortablePath = entityPortablePath{identity: "record_id", members: map[string]entityMemberKind{
		"record_id": entityUUIDMember, "incident_id": entityUUIDMember, "display_name": entityNullableTextMember,
		"hostname": entityNullableTextMember, "aad_device_id": entityNullableTextMember, "fqdn": entityNullableTextMember,
		"entity_origin": entityTextMember, "seed_entity_mention_id": entityNullableUUIDMember, "host_state": entityTextMember,
		"merged_into_record_id": entityNullableUUIDMember, "row_version": entityIntegerMember,
		"created_at": entityTimestampMember, "updated_at": entityTimestampMember,
		"created_by_user_id": entityUUIDMember, "updated_by_user_id": entityUUIDMember,
		"location": entityNullableTextMember, "os_platform": entityNullableTextMember, "business_owner": entityNullableTextMember,
		"criticality": entityNullableTextMember, "containment_status": entityNullableTextMember,
	}}
	identityPortablePath = entityPortablePath{identity: "record_id", members: map[string]entityMemberKind{
		"record_id": entityUUIDMember, "incident_id": entityUUIDMember, "display_name": entityNullableTextMember,
		"upn": entityNullableTextMember, "email": entityNullableTextMember, "sam_account_name": entityNullableTextMember,
		"aad_object_id": entityNullableTextMember, "sid": entityNullableTextMember,
		"entity_origin": entityTextMember, "seed_entity_mention_id": entityNullableUUIDMember, "identity_state": entityTextMember,
		"merged_into_record_id": entityNullableUUIDMember, "row_version": entityIntegerMember,
		"created_at": entityTimestampMember, "updated_at": entityTimestampMember,
		"created_by_user_id": entityUUIDMember, "updated_by_user_id": entityUUIDMember,
		"privilege_level": entityNullableTextMember, "mfa_state": entityNullableTextMember, "reset_status": entityNullableTextMember,
	}}
	mentionPortablePath = entityPortablePath{identity: "entity_mention_id", members: map[string]entityMemberKind{
		"entity_mention_id": entityUUIDMember, "source_record_id": entityUUIDMember, "entity_type": entityTextMember,
		"source_field_key": entityTextMember, "origin_kind": entityTextMember, "origin_locator": entityTextMember,
		"raw_text": entityTextMember, "normalized_text": entityTextMember, "resolution_status": entityTextMember,
		"row_version": entityIntegerMember, "ordinal": entityIntegerMember, "created_by_user_id": entityUUIDMember,
		"created_at": entityTimestampMember, "resolved_record_id": entityNullableUUIDMember,
		"resolved_by_user_id": entityNullableUUIDMember, "resolved_at": entityNullableTimestampMember,
		"resolution_method": entityNullableTextMember,
	}}
	preservedPortablePath = entityPortablePath{identity: "entity_preserved_identifier_id", members: map[string]entityMemberKind{
		"entity_preserved_identifier_id": entityUUIDMember, "incident_id": entityUUIDMember, "record_id": entityUUIDMember,
		"entity_type": entityTextMember, "identifier_type": entityTextMember, "raw_value": entityTextMember,
		"normalized_value": entityTextMember, "classification": entityTextMember, "created_by_user_id": entityUUIDMember,
		"created_at": entityTimestampMember, "deleted_at": entityNullableTimestampMember,
	}}
	aliasPortablePath = entityPortablePath{identity: "entity_alias_id", members: map[string]entityMemberKind{
		"entity_alias_id": entityUUIDMember, "incident_id": entityUUIDMember, "record_id": entityUUIDMember,
		"entity_type": entityTextMember, "raw_text": entityTextMember, "normalized_text": entityTextMember,
		"classification": entityTextMember, "created_by_user_id": entityUUIDMember,
		"created_at": entityTimestampMember, "deleted_at": entityNullableTimestampMember,
	}}
)

type entityPortableBinding struct {
	operationID   string
	incidentID    uuid.UUID
	bundleVersion int
}

// preparedEntityImport carries bundle members only while preparing; the value
// the final transaction receives holds staged streams (Core 01 REQ-01-641).
type preparedEntityImport struct {
	binding       entityPortableBinding
	members       *incidentportability.BoundMembers
	staged        bool
	sourceDigest  string
	hostRows      incidentportability.PreparedRowStream
	identityRows  incidentportability.PreparedRowStream
	mentionRows   incidentportability.PreparedRowStream
	preservedRows incidentportability.PreparedRowStream
	aliasRows     incidentportability.PreparedRowStream
	attribution   incidentportability.AttributionStream
}

type entityFailureAccumulator struct{ invariant string }

func (a *entityFailureAccumulator) add(invariant string) {
	if invariant != "" && (a.invariant == "" || entityInvariantRank(invariant) < entityInvariantRank(a.invariant)) {
		a.invariant = invariant
	}
}
func (a *entityFailureAccumulator) candidates(values []entityFailureCandidate) {
	for _, value := range values {
		a.add(value.invariant)
	}
}
func (a entityFailureAccumulator) err() error {
	if a.invariant == "" {
		return nil
	}
	return entitySourceFailure(a.invariant)
}

type portableHostRow struct {
	RecordID, IncidentID                                                uuid.UUID
	DisplayName                                                         string
	Hostname, AADDeviceID, FQDN                                         *string
	EntityOrigin                                                        string
	SeedMentionID, MergedIntoRecordID                                   *uuid.UUID
	State                                                               string
	RowVersion                                                          int64
	CreatedAt, UpdatedAt                                                time.Time
	PortableCreatedByID, PortableUpdatedByID                            uuid.UUID
	RuntimeCreatedByID, RuntimeUpdatedByID                              uuid.UUID
	Location, OSPlatform, BusinessOwner, Criticality, ContainmentStatus *string
}

type portableIdentityRow struct {
	RecordID, IncidentID                         uuid.UUID
	DisplayName                                  string
	UPN, Email, SAMAccountName, AADObjectID, SID *string
	EntityOrigin                                 string
	SeedMentionID, MergedIntoRecordID            *uuid.UUID
	State                                        string
	RowVersion                                   int64
	CreatedAt, UpdatedAt                         time.Time
	PortableCreatedByID, PortableUpdatedByID     uuid.UUID
	RuntimeCreatedByID, RuntimeUpdatedByID       uuid.UUID
	PrivilegeLevel, MFAState, ResetStatus        *string
}

type portableMentionRow struct {
	MentionID, SourceRecordID                 uuid.UUID
	EntityType, SourceFieldKey, OriginKind    string
	OriginLocator, RawText, NormalizedText    string
	ResolutionStatus                          string
	RowVersion                                int64
	Ordinal                                   int32
	PortableCreatedByID, RuntimeCreatedByID   uuid.UUID
	CreatedAt                                 time.Time
	ResolvedRecordID                          *uuid.UUID
	PortableResolvedByID, RuntimeResolvedByID *uuid.UUID
	ResolvedAt                                *time.Time
	ResolutionMethod                          *string
}

type portablePreservedIdentifierRow struct {
	PreservedID, IncidentID, RecordID         uuid.UUID
	EntityType, IdentifierType                string
	RawValue, NormalizedValue, Classification string
	PortableCreatedByID, RuntimeCreatedByID   uuid.UUID
	CreatedAt                                 time.Time
	DeletedAt                                 *time.Time
}

type portableAliasRow struct {
	AliasID, IncidentID, RecordID           uuid.UUID
	EntityType, RawText, NormalizedText     string
	Classification                          string
	PortableCreatedByID, RuntimeCreatedByID uuid.UUID
	CreatedAt                               time.Time
	DeletedAt                               *time.Time
}

type entityFailureCandidate struct {
	invariant, path, identity, digest string
}

func (binding entityPortableBinding) matches(importContext sourceport.ImportContext) bool {
	return binding.operationID != "" && binding.operationID == importContext.OperationID &&
		binding.incidentID != uuid.Nil && binding.incidentID == importContext.IncidentID &&
		binding.bundleVersion == 8 && binding.bundleVersion == importContext.BundleVersion
}

func entityFailure(invariant, path, identity string, value any) entityFailureCandidate {
	encoded, _ := json.Marshal(value)
	digest := sha256.Sum256(encoded)
	return entityFailureCandidate{invariant: invariant, path: path, identity: identity, digest: hex.EncodeToString(digest[:])}
}

func selectedEntityFailure(candidates []entityFailureCandidate) error {
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		left, right := candidates[i], candidates[j]
		if entityInvariantRank(left.invariant) != entityInvariantRank(right.invariant) {
			return entityInvariantRank(left.invariant) < entityInvariantRank(right.invariant)
		}
		if left.path != right.path {
			return left.path < right.path
		}
		if (left.identity != "") != (right.identity != "") {
			return left.identity != ""
		}
		if left.identity != right.identity {
			return left.identity < right.identity
		}
		return left.digest < right.digest
	})
	return entitySourceFailure(candidates[0].invariant)
}

func entityInvariantRank(invariant string) int {
	for index, declared := range entityInvariantPrecedence {
		if declared == invariant {
			return index + 1
		}
	}
	return 0
}

// shape admits one decoded row in the order of Core 01 REQ-01-666: its stable
// identity first, then the exact member set and the JSON type and scalar form
// of every member. It returns the typed members, the row's identity, and the
// invariant of the defect it found, empty for none.
func (path entityPortablePath) shape(raw map[string]any) (entityShapedRow, string, string) {
	identity, canonical := entityCanonicalUUID(raw[path.identity])
	if !canonical {
		return nil, "", entitySourceIdentity
	}
	if len(raw) != len(path.members) {
		return nil, identity.String(), entityRowShape
	}
	shaped := make(entityShapedRow, len(path.members))
	for name, kind := range path.members {
		value, present := raw[name]
		if !present {
			return nil, identity.String(), entityRowShape
		}
		member, ok := kind.read(value)
		if !ok {
			return nil, identity.String(), entityRowShape
		}
		shaped[name] = member
	}
	return shaped, identity.String(), ""
}

// read returns a member's value in the Go type of its kind, or nil for a null
// member of a kind that admits one.
func (kind entityMemberKind) read(value any) (any, bool) {
	if value == nil {
		return nil, kind == entityNullableUUIDMember || kind == entityNullableTextMember || kind == entityNullableTimestampMember
	}
	switch kind {
	case entityUUIDMember, entityNullableUUIDMember:
		return entityCanonicalUUID(value)
	case entityTextMember, entityNullableTextMember:
		text, ok := value.(string)
		return text, ok
	case entityIntegerMember:
		return entityCanonicalInteger(value)
	case entityTimestampMember, entityNullableTimestampMember:
		return entityCanonicalTimestamp(value)
	default:
		return nil, false
	}
}

// entityMember reads a member that the shape pass admitted as non-null.
func entityMember[T any](row entityShapedRow, member string) T {
	value, _ := row[member].(T)
	return value
}

// entityOptionalMember reads a member that may be null.
func entityOptionalMember[T any](row entityShapedRow, member string) *T {
	value, present := row[member].(T)
	if !present {
		return nil
	}
	return &value
}

// entityFieldTextStored reports whether a text member of a Host or Identity
// row holds the text its field's string contract stores. Null is stored only
// for a member that may be null: an absent identifier or a cleared field is
// null, never empty text.
func entityFieldTextStored(recordType, member string, text *string, nullable bool) bool {
	if text == nil {
		return nullable
	}
	return entitycontract.StoredText(recordType, member, *text)
}

// entityActorsAdmitted reports whether every actor is in the admitted roster.
func entityActorsAdmitted(importContext sourceport.ImportContext, actors ...uuid.UUID) bool {
	for _, actor := range actors {
		if _, admitted := importContext.Actors.Lookup(actor.String()); !admitted {
			return false
		}
	}
	return true
}

func entityCanonicalUUID(value any) (uuid.UUID, bool) {
	text, ok := value.(string)
	if !ok {
		return uuid.Nil, false
	}
	parsed, err := uuid.Parse(text)
	return parsed, err == nil && parsed.String() == text
}

func entityCanonicalInteger(value any) (int64, bool) {
	number, ok := value.(json.Number)
	if !ok || !entityPortableIntegerPattern.MatchString(number.String()) {
		return 0, false
	}
	parsed, err := strconv.ParseInt(number.String(), 10, 64)
	return parsed, err == nil
}

func entityCanonicalTimestamp(value any) (time.Time, bool) {
	text, ok := value.(string)
	if !ok || !entityPortableTimestampPattern.MatchString(text) {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil || entityFormatTimestamp(parsed) != text {
		return time.Time{}, false
	}
	return parsed.UTC(), true
}

func entityFormatTimestamp(value time.Time) string {
	return value.UTC().Format("2006-01-02T15:04:05.999999+00:00")
}

func entityUUIDPtrEqual(left, right *uuid.UUID) bool {
	return (left == nil && right == nil) || (left != nil && right != nil && *left == *right)
}

func entityStringPtrEqual(left, right *string) bool {
	return (left == nil && right == nil) || (left != nil && right != nil && *left == *right)
}

func entityTimePtrEqual(left, right *time.Time) bool {
	return (left == nil && right == nil) || (left != nil && right != nil && left.Equal(*right))
}

func entityRuntimeActorPointer(portable *uuid.UUID, runtime uuid.UUID) *uuid.UUID {
	if portable == nil {
		return nil
	}
	value := runtime
	return &value
}
