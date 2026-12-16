// Package canonicaljson implements reporting_canonical_json_v1. It is owned by
// Reporting and shared with Report Composition; it is not the RFC 8785 profile.
package canonicaljson

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	strictjson "github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/google/uuid"
)

var errCanonicalReportingJSON = errors.New("reporting: invalid canonical JSON")

// maxNesting is the number of arrays and objects one value may nest. It is
// encoding/json's own bound, which Canonicalize applies through the
// platform's strict decoder, so a value Canonicalize admits always encodes.
const maxNesting = 10000

// maxIndirections bounds a chain of interfaces and pointers between two
// arrays or objects. Such a chain adds no nesting, and no producer builds one
// this long, so a longer chain is refused as the cycle it almost always is.
// The depth this validator counts matches the decoder's for every value the
// decoder produces; a Go struct may count a level its encoding omits, an
// embedded struct or an omitted empty member, which no producer nests near
// the bound.
const maxIndirections = 64

// Reporting owns UTF-8 byte ordering and integer-only number tokens. This is
// deliberately separate from the Reference Pack RFC 8785 canonicalizer, whose
// UTF-16 ordering and number admission have different contracts.
func Canonicalize(raw []byte) ([]byte, error) {
	value, err := strictjson.DecodeStrict(raw)
	if err != nil {
		return nil, errCanonicalReportingJSON
	}
	return Encode(value)
}

// Encode returns the canonical bytes of a value in the domain the platform's
// strict decoder produces: nil, bool, string, json.Number, []any and
// map[string]any. It refuses a number ValidNumber refuses and any other type,
// so Canonicalize is DecodeStrict followed by Encode, and a caller holding
// decoded values encodes them without a second decode.
func Encode(value any) ([]byte, error) {
	return appendReportingJSON(nil, value)
}

// ValidNumber reports whether a number token the strict decoder kept is a
// reporting_canonical_json_v1 number: an integer of at most 2^53-1 in
// magnitude, spelled in its shortest decimal form.
func ValidNumber(number json.Number) bool {
	s := number.String()
	n, err := strconv.ParseInt(s, 10, 64)
	return err == nil && n >= -9007199254740991 && n <= 9007199254740991 && strconv.FormatInt(n, 10) == s
}

func Marshal(value any) ([]byte, error) {
	if err := validateReportingValue(reflect.ValueOf(value), 0, 0); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, errCanonicalReportingJSON
	}
	return Canonicalize(raw)
}

// Check producer values before encoding/json can repair malformed strings or
// encode a binary slice as an ordinary string. RawMessage is JSON admission,
// never permission to skip duplicate, Unicode or number checks. depth counts
// the arrays and objects that enclose v, as the decoder does; indirections
// counts the interfaces and pointers since the last of them.
func validateReportingValue(v reflect.Value, depth int, indirections int) error {
	if !v.IsValid() {
		return nil
	}
	if v.Type() == reflect.TypeFor[json.RawMessage]() {
		if v.IsNil() {
			return nil
		}
		_, err := Canonicalize(v.Bytes())
		return err
	}
	if v.Type() == reflect.TypeFor[time.Time]() {
		return nil
	}
	// UUID is an admitted textual identity with a fixed lowercase JSON
	// representation, despite its Go storage being a byte array. This does not
	// admit arbitrary byte buffers or user-defined marshalers.
	if v.Type() == reflect.TypeFor[uuid.UUID]() {
		return nil
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		if indirections == maxIndirections {
			return errCanonicalReportingJSON
		}
		return validateReportingValue(v.Elem(), depth, indirections+1)
	case reflect.String:
		if !utf8.ValidString(v.String()) {
			return errCanonicalReportingJSON
		}
	case reflect.Float32, reflect.Float64:
		n := v.Float()
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n || math.Abs(n) > 9007199254740991 || (n == 0 && math.Signbit(n)) {
			return errCanonicalReportingJSON
		}
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return errCanonicalReportingJSON
		}
		if v.Kind() == reflect.Slice && v.IsNil() {
			return nil
		}
		if depth == maxNesting {
			return errCanonicalReportingJSON
		}
		for i := 0; i < v.Len(); i++ {
			if err := validateReportingValue(v.Index(i), depth+1, 0); err != nil {
				return err
			}
		}
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return errCanonicalReportingJSON
		}
		if v.IsNil() {
			return nil
		}
		if depth == maxNesting {
			return errCanonicalReportingJSON
		}
		iter := v.MapRange()
		for iter.Next() {
			if !utf8.ValidString(iter.Key().String()) {
				return errCanonicalReportingJSON
			}
			if err := validateReportingValue(iter.Value(), depth+1, 0); err != nil {
				return err
			}
		}
	case reflect.Struct:
		if depth == maxNesting {
			return errCanonicalReportingJSON
		}
		for i := 0; i < v.NumField(); i++ {
			field := v.Type().Field(i)
			if !field.IsExported() || strings.Split(field.Tag.Get("json"), ",")[0] == "-" {
				continue
			}
			if err := validateReportingValue(v.Field(i), depth+1, 0); err != nil {
				return err
			}
		}
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
	default:
		return errCanonicalReportingJSON
	}
	return nil
}

func appendReportingJSON(out []byte, value any) ([]byte, error) {
	switch v := value.(type) {
	case nil:
		return append(out, "null"...), nil
	case bool:
		return strconv.AppendBool(out, v), nil
	case string:
		return appendReportingString(out, v), nil
	case json.Number:
		if !ValidNumber(v) {
			return nil, errCanonicalReportingJSON
		}
		return append(out, v...), nil
	case []any:
		out = append(out, '[')
		for i, item := range v {
			if i > 0 {
				out = append(out, ',')
			}
			var err error
			out, err = appendReportingJSON(out, item)
			if err != nil {
				return nil, err
			}
		}
		return append(out, ']'), nil
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		out = append(out, '{')
		for i, key := range keys {
			if i > 0 {
				out = append(out, ',')
			}
			out = appendReportingString(out, key)
			out = append(out, ':')
			var err error
			out, err = appendReportingJSON(out, v[key])
			if err != nil {
				return nil, err
			}
		}
		return append(out, '}'), nil
	default:
		return nil, errCanonicalReportingJSON
	}
}

func appendReportingString(out []byte, value string) []byte {
	out = append(out, '"')
	const hex = "0123456789abcdef"
	for _, r := range value {
		switch r {
		case '"', '\\':
			out = append(out, '\\', byte(r))
		case '\b':
			out = append(out, '\\', 'b')
		case '\t':
			out = append(out, '\\', 't')
		case '\n':
			out = append(out, '\\', 'n')
		case '\f':
			out = append(out, '\\', 'f')
		case '\r':
			out = append(out, '\\', 'r')
		default:
			if r < 32 {
				out = append(out, '\\', 'u', '0', '0', hex[r>>4], hex[r&15])
			} else {
				out = utf8.AppendRune(out, r)
			}
		}
	}
	return append(out, '"')
}
