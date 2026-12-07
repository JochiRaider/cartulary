package packformat

import (
	"bytes"
	"encoding/base64"
	"math"
	"time"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
	"github.com/google/uuid"
)

// unboundedDocument marks retained documents that carry no byte bound of
// their own. Their shapes bound every collection they contain.
const unboundedDocument = math.MaxInt

func documentSizeAdmitted(size, maxBytes int) bool { return size > 0 && size <= maxBytes }

// admission is the one strict admission rule for documents that Reference
// Data retains or exchanges: a byte bound, strict JSON, safe integers, the
// compiled closed shape and, for retained bytes, the canonical encoding.
// Callers map a rejection to their own error contract.
//
// Every compiled document shape types each member, and its integer type
// already admits only safe integers. The safe-integer rule therefore changes
// no verdict for a shaped document; it keeps the policy identical for every
// document, including the one whose members its decoder checks.
type admission struct {
	// shape is the compiled closed shape of the object, or of each element
	// of a list. It is nil only where the contract uses keywords that the
	// shape language does not compile; that decoder checks the members.
	shape *shape
	// maxBytes is the byte bound, or unboundedDocument. The zero value
	// admits nothing.
	maxBytes int
	// reserialized admits bytes that are not the canonical encoding of their
	// value: a transport document ends in a newline, and another owner's
	// JSONB column returns Postgres' own serialization. Bytes that Reference
	// Data retains are always canonical.
	reserialized bool
}

// object admits a document whose value is one object.
func (a admission) object(data []byte) (map[string]any, bool) {
	value, ok := a.decode(data)
	document, isObject := formatschema.Object(value)
	if !ok || !isObject || !a.matches(value) || !a.encodes(value, data) {
		return nil, false
	}
	return document, true
}

// list admits a document whose value is an array of objects.
func (a admission) list(data []byte) ([]any, bool) {
	value, ok := a.decode(data)
	elements, isList := value.([]any)
	if !ok || !isList || !a.encodes(value, data) {
		return nil, false
	}
	for _, element := range elements {
		if _, isObject := formatschema.Object(element); !isObject || !a.matches(element) {
			return nil, false
		}
	}
	return elements, true
}

func (a admission) decode(data []byte) (any, bool) {
	if !documentSizeAdmitted(len(data), a.maxBytes) {
		return nil, false
	}
	value, err := canonicaljson.DecodeStrict(data)
	return value, err == nil && formatschema.SafeNumbers(value)
}

func (a admission) matches(value any) bool { return a.shape == nil || a.shape.matches(value) }

func (a admission) encodes(value any, data []byte) bool {
	if a.reserialized {
		return true
	}
	canonical, err := canonicaljson.Marshal(value)
	return err == nil && bytes.Equal(canonical, data)
}

// The scalar rules below apply to members of an admitted document. A compiled
// shape that declares the date-time or uuid format already requires the
// canonical form, so a decoder calls these only for what the shape language
// cannot say: an order, a decoded value, or a format that the contract leaves
// to a pattern.

// documentTime parses a timestamp member. The shape has admitted it as
// canonical UTC; a member that the shape does not type yields the zero time.
func documentTime(value any) time.Time {
	text, _ := value.(string)
	at, _ := time.Parse(time.RFC3339Nano, text)
	return at
}

// documentUUID admits a UUID member in canonical form. The nil UUID is not an
// identity.
func documentUUID(value any) (uuid.UUID, bool) {
	text, _ := value.(string)
	id, err := uuid.Parse(text)
	return id, err == nil && id != uuid.Nil && id.String() == text
}

// documentBytes admits a member that carries bytes as canonical padded
// base64: not empty, and at most maxBytes once decoded.
func documentBytes(value any, maxBytes int) ([]byte, bool) {
	text, _ := value.(string)
	data, err := base64.StdEncoding.Strict().DecodeString(text)
	if err != nil || len(data) == 0 || len(data) > maxBytes || base64.StdEncoding.EncodeToString(data) != text {
		return nil, false
	}
	return data, true
}

// strictlyAscending reports whether a list of string members is sorted and
// free of repeats, which is how every signer list is retained.
func strictlyAscending(values any) bool {
	list, _ := values.([]any)
	previous := ""
	for _, value := range list {
		text, ok := value.(string)
		if !ok || text <= previous {
			return false
		}
		previous = text
	}
	return true
}
