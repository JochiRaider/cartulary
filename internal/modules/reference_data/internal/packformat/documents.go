package packformat

import (
	"bytes"
	"math"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
)

// Byte bounds for pack members that Reference Data reads before the format
// library admits them. The library enforces the same values privately, so
// each is declared once here and every application reader references it.
const (
	ManifestMaxBytes      = 1048576
	BundleHintMaxBytes    = 16384
	MetadataFileMaxBytes  = 2097152
	MetadataTotalMaxBytes = 8388608
)

// unboundedDocument marks retained documents that carry no byte bound of
// their own. Their shapes bound every collection they contain.
const unboundedDocument = math.MaxInt

func documentSizeAdmitted(size, maxBytes int) bool { return size > 0 && size <= maxBytes }

// admitDocument is the one strict admission rule for canonical documents that
// Reference Data retains or exchanges: a byte bound, strict JSON, an object,
// safe integers, the compiled closed shape and canonical bytes. Callers map a
// rejection to their own error contract.
//
// Every compiled document shape types each member, and its integer type
// already admits only safe integers. The safe-integer rule therefore changes
// no verdict today; it keeps the policy identical for every document.
func admitDocument(data []byte, rule *shape, maxBytes int) (map[string]any, bool) {
	if !documentSizeAdmitted(len(data), maxBytes) {
		return nil, false
	}
	value, err := canonicaljson.DecodeStrict(data)
	if err != nil {
		return nil, false
	}
	document, ok := object(value)
	if !ok || !validPackNumbers(value) || !rule.matches(value) {
		return nil, false
	}
	canonical, err := canonicaljson.Marshal(value)
	if err != nil || !bytes.Equal(canonical, data) {
		return nil, false
	}
	return document, true
}
