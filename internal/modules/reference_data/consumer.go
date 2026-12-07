package reference_data

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/referencepacks/format/dataset"
)

type PackProvenance struct {
	PackSetID             string               `json:"pack_set_id"`
	PackKey               string               `json:"pack_key"`
	PackVersion           string               `json:"pack_version"`
	ManifestSHA256        string               `json:"manifest_sha256"`
	PayloadSHA256         string               `json:"payload_sha256"`
	PackContractVersion   string               `json:"pack_contract_version"`
	ContentProfileID      string               `json:"content_profile_id"`
	ContentProfileVersion string               `json:"content_profile_version"`
	AuthorityClass        string               `json:"authority_class"`
	SourceProfileID       string               `json:"source_profile_id"`
	SourceProfileSHA256   string               `json:"source_profile_sha256"`
	SourceIdentifier      string               `json:"source_identifier"`
	SourceVersion         string               `json:"source_version"`
	SourceAsOf            *string              `json:"source_as_of"`
	SourceArtifacts       []PackSourceArtifact `json:"source_artifacts"`
	License               PackLicense          `json:"license"`
	VerificationMethod    string               `json:"verification_method"`
	LastVerifiedAt        time.Time            `json:"last_verified_at"`
	TrustValidUntil       *time.Time           `json:"trust_valid_until"`
	VerifiedSignerKeyIDs  []string             `json:"verified_signer_key_ids"`
}

type ConsumerError struct {
	Code       string  `json:"code"`
	ReasonCode *string `json:"reason_code"`
}

func (e *ConsumerError) Error() string         { return "reference pack consumer: " + e.Code }
func consumerError(code string) *ConsumerError { return &ConsumerError{Code: code} }

// The values of this module that other owners name or branch on: the keys of
// the Base registries, and the two indicator evaluation codes that the
// Indicator owner maps to a field of its own request. The strings are
// persisted or on the wire and do not change.
const (
	HostRegistryKey      = packformat.HostRegistryKey
	EvidenceRegistryKey  = packformat.EvidenceRegistryKey
	IndicatorRegistryKey = packformat.IndicatorRegistryKey

	ConsumerIndicatorTypeUnsupported      = packformat.IndicatorTypeUnsupported
	ConsumerIndicatorValueKindUnsupported = packformat.IndicatorValueKindUnsupported
)

// ConsumerResult has exactly one populated arm. A failure never echoes input
// or invents provenance or algorithm metadata for an unresolved type.
type ConsumerResult[T any] struct {
	Value *T             `json:"value"`
	Error *ConsumerError `json:"error"`
}

func consumerSuccess[T any](value T) ConsumerResult[T] { return ConsumerResult[T]{Value: &value} }
func consumerFailure[T any](err error) ConsumerResult[T] {
	var public *ConsumerError
	if errors.As(err, &public) {
		return ConsumerResult[T]{Error: public}
	}
	var format *packformat.Failure
	if errors.As(err, &format) {
		code := format.Code
		if code == "indicator_input_too_long" {
			return ConsumerResult[T]{Error: &ConsumerError{Code: "invalid_pack_request", ReasonCode: &code}}
		}
		return ConsumerResult[T]{Error: consumerError(code)}
	}
	return ConsumerResult[T]{Error: consumerError("pack_unavailable")}
}

type GetPackEntryRequest struct {
	PackSetID string `json:"pack_set_id"`
	PackKey   string `json:"pack_key"`
	EntryID   string `json:"entry_id"`
}
type LookupPackEntriesRequest struct {
	PackSetID   string  `json:"pack_set_id"`
	PackKey     string  `json:"pack_key"`
	LookupKind  string  `json:"lookup_kind"`
	LookupValue any     `json:"lookup_value"`
	Limit       *int    `json:"limit,omitempty"`
	Cursor      *string `json:"cursor,omitempty"`
}
type EvaluateIndicatorRequest struct {
	PackSetID       string `json:"pack_set_id"`
	IndicatorTypeID string `json:"indicator_type_id"`
	ValueKind       string `json:"value_kind"`
	RawValue        string `json:"raw_value"`
}
type GetPackProvenanceRequest struct {
	PackSetID string `json:"pack_set_id"`
	PackKey   string `json:"pack_key"`
}
type GetPackDescriptorRequest struct {
	PackSetID string `json:"pack_set_id"`
	PackKey   string `json:"pack_key"`
}
type PackDescriptor struct {
	Descriptor json.RawMessage `json:"descriptor"`
	Provenance PackProvenance  `json:"provenance"`
}
type PackEntry struct {
	Item       json.RawMessage `json:"item"`
	Provenance PackProvenance  `json:"provenance"`
}
type PackEntryPage struct {
	Items      []json.RawMessage `json:"items"`
	NextCursor *string           `json:"next_cursor"`
	Provenance PackProvenance    `json:"provenance"`
}
type IndicatorEvaluation struct {
	Evaluation
	Provenance PackProvenance `json:"provenance"`
}

// Consumer resolves exact retained sets and content. Every read passes the
// recorded availability gate, and entries are answered from the index, so most
// reads open no retained object. A read that opens one, the dataset
// descriptor, verifies it and on definitive loss invokes owner integrity
// publication: candidate health, effective selection/fallback and audit
// attestations may change independently of the read's failure. The integrity
// scan finds the loss that no read touches. Requested historical content is
// never substituted. Operational storage failures fail closed without
// declaring content invalid.
//
// Use RegistryAssignments when reading as part of a guarded source mutation;
// its consumer has transaction lifetime and rollback obligations. A Consumer
// is not a promise of side-effect-free reads or a transaction snapshot.
type Consumer interface {
	ResolveCurrentPackSet(context.Context) ConsumerResult[PackSet]
	GetPackEntry(context.Context, GetPackEntryRequest) ConsumerResult[PackEntry]
	LookupPackEntries(context.Context, LookupPackEntriesRequest) ConsumerResult[PackEntryPage]
	EvaluateIndicatorValue(context.Context, EvaluateIndicatorRequest) ConsumerResult[IndicatorEvaluation]
	GetPackProvenance(context.Context, GetPackProvenanceRequest) ConsumerResult[PackProvenance]
	GetPackDescriptor(context.Context, GetPackDescriptorRequest) ConsumerResult[PackDescriptor]
}

type indexedItem struct {
	Item     json.RawMessage
	Position string
}
type consumerRepository interface {
	CurrentSet(context.Context) (PackSet, error)
	// Member resolves one member of a retained set that passes the
	// availability gate, with its provenance anchor.
	Member(ctx context.Context, setID, key string) (PackSetMember, PackProvenance, error)
	Entry(context.Context, PackSetMember, string) (json.RawMessage, error)
	Descriptor(context.Context, PackSetMember) (json.RawMessage, error)
	Lookup(context.Context, PackSetMember, packformat.LookupInput, string, int) ([]indexedItem, error)
}
type packConsumer struct {
	repository consumerRepository
	codec      *pagination.Codec
	now        func() time.Time
}

var setIDPattern = regexp.MustCompile(`^rpset_[0-9a-f]{64}$`)
var consumerPackKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}(\.[a-z][a-z0-9_]{0,31}){1,7}$`)

func newPackConsumer(repository consumerRepository, codec *pagination.Codec, now func() time.Time) Consumer {
	return &packConsumer{repository: repository, codec: codec, now: now}
}
func (c *packConsumer) ResolveCurrentPackSet(ctx context.Context) ConsumerResult[PackSet] {
	set, err := c.repository.CurrentSet(ctx)
	if err != nil {
		return consumerFailure[PackSet](err)
	}
	return consumerSuccess(set)
}
func validConsumerKey(key string) bool {
	return len(key) <= 128 && consumerPackKeyPattern.MatchString(key)
}
func (c *packConsumer) GetPackProvenance(ctx context.Context, request GetPackProvenanceRequest) ConsumerResult[PackProvenance] {
	if err := packformat.ValidateConsumerRequest("GetPackProvenance", map[string]any{"pack_set_id": request.PackSetID, "pack_key": request.PackKey}); err != nil {
		return consumerFailure[PackProvenance](err)
	}
	_, provenance, err := c.repository.Member(ctx, request.PackSetID, request.PackKey)
	if err != nil {
		return consumerFailure[PackProvenance](err)
	}
	return consumerSuccess(provenance)
}
func (c *packConsumer) GetPackDescriptor(ctx context.Context, request GetPackDescriptorRequest) ConsumerResult[PackDescriptor] {
	if err := packformat.ValidateConsumerRequest("GetPackDescriptor", map[string]any{"pack_set_id": request.PackSetID, "pack_key": request.PackKey}); err != nil {
		return consumerFailure[PackDescriptor](err)
	}
	member, provenance, err := c.repository.Member(ctx, request.PackSetID, request.PackKey)
	if err != nil {
		return consumerFailure[PackDescriptor](err)
	}
	raw, err := c.repository.Descriptor(ctx, member)
	if err != nil {
		return consumerFailure[PackDescriptor](err)
	}
	return consumerSuccess(PackDescriptor{Descriptor: raw, Provenance: provenance})
}

func (c *packConsumer) GetPackEntry(ctx context.Context, request GetPackEntryRequest) ConsumerResult[PackEntry] {
	if err := packformat.ValidateConsumerRequest("GetPackEntry", map[string]any{"pack_set_id": request.PackSetID, "pack_key": request.PackKey, "entry_id": request.EntryID}); err != nil {
		return consumerFailure[PackEntry](err)
	}
	member, provenance, err := c.repository.Member(ctx, request.PackSetID, request.PackKey)
	if err != nil {
		return consumerFailure[PackEntry](err)
	}
	if err := packformat.ValidateEntryIdentity(member.Key, request.EntryID); err != nil {
		return consumerFailure[PackEntry](err)
	}
	item, err := c.repository.Entry(ctx, member, request.EntryID)
	if err != nil {
		return consumerFailure[PackEntry](err)
	}
	return consumerSuccess(PackEntry{Item: item, Provenance: provenance})
}
func (c *packConsumer) EvaluateIndicatorValue(ctx context.Context, request EvaluateIndicatorRequest) ConsumerResult[IndicatorEvaluation] {
	return EvaluateIndicatorEntry(request, func(typeID string) (packformat.IndicatorPolicy, PackProvenance, error) {
		member, provenance, err := c.repository.Member(ctx, request.PackSetID, IndicatorRegistryKey)
		if err != nil {
			return packformat.IndicatorPolicy{}, PackProvenance{}, err
		}
		row, err := c.repository.Entry(ctx, member, typeID)
		if err != nil {
			var public *ConsumerError
			if errors.As(err, &public) && public.Code == "entry_not_found" {
				return packformat.IndicatorPolicy{}, PackProvenance{}, consumerError(ConsumerIndicatorTypeUnsupported)
			}
			return packformat.IndicatorPolicy{}, PackProvenance{}, err
		}
		var entry struct {
			ID        string   `json:"entry_id"`
			Kinds     []string `json:"allowed_value_kinds"`
			Normalize string   `json:"normalization_algorithm_id"`
			Validate  string   `json:"validation_algorithm_id"`
			Defang    string   `json:"defang_algorithm_id"`
			Dedupe    string   `json:"dedupe_algorithm_id"`
		}
		if err := json.Unmarshal(row, &entry); err != nil {
			return packformat.IndicatorPolicy{}, PackProvenance{}, err
		}
		return packformat.IndicatorPolicy{Type: entry.ID, Kinds: entry.Kinds, Normalize: entry.Normalize, Validate: entry.Validate, Defang: entry.Defang, Dedupe: entry.Dedupe}, provenance, nil
	})
}

// EvaluateIndicatorEntry is the EvaluateIndicatorValue contract for one
// indicator registry entry: request validation, the entry lookup, evaluation
// and public error mapping, in that order. The consumer looks entries up in
// the retained registry of the requested set. The owner fixture looks them up
// in the packaged Base registry, so callers tested against it observe the
// production error contract.
func EvaluateIndicatorEntry(request EvaluateIndicatorRequest, lookup func(typeID string) (packformat.IndicatorPolicy, PackProvenance, error)) ConsumerResult[IndicatorEvaluation] {
	if err := packformat.ValidateConsumerRequest("EvaluateIndicatorValue", map[string]any{"pack_set_id": request.PackSetID, "indicator_type_id": request.IndicatorTypeID, "value_kind": request.ValueKind, "raw_value": request.RawValue}); err != nil {
		return consumerFailure[IndicatorEvaluation](err)
	}
	policy, provenance, err := lookup(request.IndicatorTypeID)
	if err != nil {
		return consumerFailure[IndicatorEvaluation](err)
	}
	evaluation, err := packformat.Evaluate(policy, request.ValueKind, request.RawValue)
	if err != nil {
		return consumerFailure[IndicatorEvaluation](err)
	}
	return consumerSuccess(IndicatorEvaluation{Evaluation: Evaluation(evaluation), Provenance: provenance})
}
func (c *packConsumer) LookupPackEntries(ctx context.Context, request LookupPackEntriesRequest) ConsumerResult[PackEntryPage] {
	now := c.now().UTC()
	bad := func(code string) ConsumerResult[PackEntryPage] {
		return consumerFailure[PackEntryPage](consumerError(code))
	}
	fields := map[string]any{"pack_set_id": request.PackSetID, "pack_key": request.PackKey, "lookup_kind": request.LookupKind, "lookup_value": request.LookupValue}
	if request.Limit != nil {
		fields["limit"] = json.Number(strconv.Itoa(*request.Limit))
	}
	if request.Cursor != nil {
		fields["cursor"] = *request.Cursor
	}
	if err := packformat.ValidateConsumerRequest("LookupPackEntries", fields); err != nil {
		return consumerFailure[PackEntryPage](err)
	}
	member, provenance, err := c.repository.Member(ctx, request.PackSetID, request.PackKey)
	if err != nil {
		return consumerFailure[PackEntryPage](err)
	}
	var query packformat.LookupInput
	if packformat.IsGenericProfile(member.ProfileID) {
		var raw json.RawMessage
		raw, err = c.repository.Descriptor(ctx, member)
		if err == nil {
			var descriptor dataset.Descriptor
			descriptor, err = dataset.DecodeDescriptor(raw)
			if err != nil {
				err = consumerError("pack_unavailable")
			} else {
				var input []byte
				input, err = canonicaljson.Marshal(request.LookupValue)
				if err != nil {
					err = consumerError("invalid_pack_request")
				} else {
					query.Kind = request.LookupKind
					query.Value, err = dataset.Normalize(descriptor, request.LookupKind, input)
					if errors.Is(err, dataset.ErrUnsupportedLookup) {
						err = consumerError("lookup_kind_unsupported")
					} else if err != nil {
						err = consumerError("invalid_pack_request")
					}
				}
			}
		}
	} else {
		query, err = packformat.NormalizeLookup(member.Key, request.LookupKind, request.LookupValue)
	}
	if err != nil {
		return consumerFailure[PackEntryPage](err)
	}
	limit := packformat.LookupLimitDefault
	if request.Limit != nil {
		limit = *request.Limit
	}
	scope := map[string]string{"set": request.PackSetID, "pack": request.PackKey, "kind": query.Kind, "value": query.Value}
	position := ""
	if request.Cursor != nil {
		cursor, err := c.codec.Decode(*request.Cursor)
		if err != nil || cursor.Route != "reference_pack.lookup.v2" || cursor.Mode != pagination.ModeKeyset || cursor.ActorUserID != "reference_pack_consumer" || len(cursor.Scope) != 4 || len(cursor.Position) != 3 || !packformat.LookupLimit.Admits(int64(cursor.Limit)) {
			return bad("cursor_invalid")
		}
		issued, e1 := time.Parse(time.RFC3339Nano, cursor.Position["issued"])
		expires, e2 := time.Parse(time.RFC3339Nano, cursor.Position["expires"])
		if e1 != nil || e2 != nil || issued.Format(time.RFC3339Nano) != cursor.Position["issued"] || expires.Format(time.RFC3339Nano) != cursor.Position["expires"] || !expires.Equal(issued.Add(900*time.Second)) || !now.Before(expires) || now.Before(issued) {
			return bad("cursor_invalid")
		}
		for key, value := range scope {
			if cursor.Scope[key] != value {
				return bad("cursor_query_mismatch")
			}
		}
		if request.Limit != nil && limit != cursor.Limit {
			return bad("cursor_query_mismatch")
		}
		limit = cursor.Limit
		position = cursor.Position["after"]
		if position == "" {
			return bad("cursor_invalid")
		}
	}
	rows, err := c.repository.Lookup(ctx, member, query, position, limit+1)
	if err != nil {
		return consumerFailure[PackEntryPage](err)
	}
	page := PackEntryPage{Items: []json.RawMessage{}, Provenance: provenance}
	if len(rows) > limit {
		rows = rows[:limit]
		token, err := c.codec.Encode(pagination.Cursor{Mode: pagination.ModeKeyset, Route: "reference_pack.lookup.v2", ActorUserID: "reference_pack_consumer", Limit: limit, Scope: scope, Position: map[string]string{"after": rows[len(rows)-1].Position, "issued": now.Format(time.RFC3339Nano), "expires": now.Add(900 * time.Second).Format(time.RFC3339Nano)}})
		if err != nil {
			return consumerFailure[PackEntryPage](err)
		}
		page.NextCursor = &token
	}
	for _, row := range rows {
		page.Items = append(page.Items, row.Item)
	}
	return consumerSuccess(page)
}

// Decode the original bytes before ordinary struct decoding can erase duplicate
// keys, null/omission distinctions or malformed Unicode. Decode into a temporary
// value so rejected input never partly mutates a reused request.
func decodeConsumerRequest(operation string, data []byte, target any) error {
	if err := packformat.AdmitConsumerRequest(operation, data); err != nil {
		return consumerFailure[any](err).Error
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return consumerError("invalid_pack_request")
	}
	return nil
}

func (r *GetPackEntryRequest) UnmarshalJSON(data []byte) error {
	type admitted GetPackEntryRequest
	var value admitted
	if err := decodeConsumerRequest("GetPackEntry", data, &value); err != nil {
		return err
	}
	*r = GetPackEntryRequest(value)
	return nil
}
func (r *LookupPackEntriesRequest) UnmarshalJSON(data []byte) error {
	type admitted LookupPackEntriesRequest
	var value admitted
	if err := decodeConsumerRequest("LookupPackEntries", data, &value); err != nil {
		return err
	}
	*r = LookupPackEntriesRequest(value)
	return nil
}
func (r *EvaluateIndicatorRequest) UnmarshalJSON(data []byte) error {
	type admitted EvaluateIndicatorRequest
	var value admitted
	if err := decodeConsumerRequest("EvaluateIndicatorValue", data, &value); err != nil {
		return err
	}
	*r = EvaluateIndicatorRequest(value)
	return nil
}
func (r *GetPackProvenanceRequest) UnmarshalJSON(data []byte) error {
	type admitted GetPackProvenanceRequest
	var value admitted
	if err := decodeConsumerRequest("GetPackProvenance", data, &value); err != nil {
		return err
	}
	*r = GetPackProvenanceRequest(value)
	return nil
}

func (r *GetPackDescriptorRequest) UnmarshalJSON(data []byte) error {
	type admitted GetPackDescriptorRequest
	var value admitted
	if err := decodeConsumerRequest("GetPackDescriptor", data, &value); err != nil {
		return err
	}
	*r = GetPackDescriptorRequest(value)
	return nil
}
