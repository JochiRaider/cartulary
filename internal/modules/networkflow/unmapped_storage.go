package networkflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strconv"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// Retained unmapped values are stored apart from their public shape. A table
// keeps its unmapped source columns once, ordinal to exact header text; a row
// keeps only its non-empty unmapped values, ordinal to exact decoded value.
// The public unmapped_raw object (NF-REQ-106, Table 12-A1) and the normalized
// row digest are rebuilt from both, an absent ordinal standing for the empty
// string. A 116-column export stores about 1 KB per row this way instead of
// about 29 KB.

// unmappedColumns is one table's retained unmapped source columns in ordinal
// order, with each column's canonical Table 12-A1 member precomputed around
// its value.
type unmappedColumns struct {
	columns []unmappedColumn
	// err records a header that cannot be canonical JSON; every encoding that
	// needs the columns returns it.
	err error
}

type unmappedColumn struct {
	ordinal int
	key     string
	header  string
	// prefix runs from the member name through `"decoded_value":`; empty is
	// the complete member for an empty value.
	prefix []byte
	empty  []byte
	// storedName is the stored form's member name and colon.
	storedName []byte
}

var emptySHA256Hex = sha256Hex(nil)

// unmappedColumnsForMapping derives the columns a mapping retains: every
// source column neither mapped nor explicitly ignored, under
// preserve_unmapped_raw only (Table 10-C).
func unmappedColumnsForMapping(mapping approvedMapping) unmappedColumns {
	if mapping.UnknownColumnPolicy != unknownColumnPolicyPreserve {
		return unmappedColumns{}
	}
	used := map[int]bool{}
	for _, field := range mapping.FieldMappings {
		if field.MappingKind == mappingKindSourceColumn || field.MappingKind == mappingKindIgnoredSourceColumn {
			used[field.SourceColumnOrdinal] = true
		}
	}
	headers := map[int]string{}
	for _, column := range mapping.SourceColumns {
		if column.SourceColumnOrdinal > 0 && !used[column.SourceColumnOrdinal] {
			headers[column.SourceColumnOrdinal] = column.RawHeaderText
		}
	}
	return newUnmappedColumns(headers)
}

// decodeUnmappedColumns reads a table's stored columns.
func decodeUnmappedColumns(stored []byte) (unmappedColumns, error) {
	decoded, err := canonicaljson.DecodeStrict(stored)
	if err != nil {
		return unmappedColumns{}, err
	}
	object, ok := decoded.(map[string]any)
	if !ok {
		return unmappedColumns{}, errCanonicalValue
	}
	headers := make(map[int]string, len(object))
	for key, value := range object {
		ordinal, err := strconv.Atoi(key)
		header, isString := value.(string)
		if err != nil || ordinal < 1 || strconv.Itoa(ordinal) != key || !isString {
			return unmappedColumns{}, errCanonicalValue
		}
		headers[ordinal] = header
	}
	columns := newUnmappedColumns(headers)
	return columns, columns.err
}

func newUnmappedColumns(headers map[int]string) unmappedColumns {
	ordinals := make([]int, 0, len(headers))
	for ordinal := range headers {
		ordinals = append(ordinals, ordinal)
	}
	slices.Sort(ordinals)
	result := unmappedColumns{columns: make([]unmappedColumn, 0, len(ordinals))}
	for _, ordinal := range ordinals {
		column := unmappedColumn{ordinal: ordinal, key: strconv.Itoa(ordinal), header: headers[ordinal]}
		column.storedName = []byte(`"` + column.key + `":`)
		var b bytes.Buffer
		b.WriteString(`"` + column.key + `":{"source_column_ordinal":` + column.key + `,"raw_header_text":`)
		if err := appendCanonicalString(&b, column.header); err != nil && result.err == nil {
			result.err = err
		}
		b.WriteString(`,"raw_header_sha256":"` + sha256Hex([]byte(column.header)) + `","decoded_value":`)
		column.prefix = slices.Clone(b.Bytes())
		b.WriteString(`"","decoded_value_sha256":"` + emptySHA256Hex + `"}`)
		column.empty = b.Bytes()
		result.columns = append(result.columns, column)
	}
	return result
}

// storedJSON is the table's stored form: ordinal to exact header text.
func (c unmappedColumns) storedJSON() (json.RawMessage, error) {
	if c.err != nil {
		return nil, c.err
	}
	var b bytes.Buffer
	b.WriteByte('{')
	for i, column := range c.columns {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`"` + column.key + `":`)
		if err := appendCanonicalString(&b, column.header); err != nil {
			return nil, err
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// appendRecord writes one decoded record's canonical public unmapped_raw
// object to public and, unless stored is nil, the row's stored form to stored.
func (c unmappedColumns) appendRecord(public, stored *bytes.Buffer, fields []string) error {
	return c.appendForms(public, stored, func(i int) string { return fields[c.columns[i].ordinal-1] })
}

// appendForms writes one row's unmapped values in both forms; value returns
// the decoded value of the column at index i. public receives the canonical
// public unmapped_raw object, the bytes writeCanonical produces for the
// equivalent retainedRawValues. stored, unless nil, receives the stored form:
// the non-empty values keyed by ordinal. Both hold a value as the same
// canonical string, so each value is read and encoded once. Each form is built
// in its buffer's spare capacity and written when complete, so the two buffers
// must differ and a failure writes nothing.
func (c unmappedColumns) appendForms(public, stored *bytes.Buffer, value func(i int) string) error {
	if c.err != nil {
		return c.err
	}
	object := append(public.AvailableBuffer(), '{')
	var values []byte
	if stored != nil {
		values = append(stored.AvailableBuffer(), '{')
	}
	for i := range c.columns {
		column := &c.columns[i]
		if i > 0 {
			object = append(object, ',')
		}
		decoded := value(i)
		if decoded == "" {
			object = append(object, column.empty...)
			continue
		}
		object = append(object, column.prefix...)
		encodedAt := len(object)
		var err error
		if object, err = appendCanonicalStringBytes(object, decoded); err != nil {
			return err
		}
		if stored != nil {
			if len(values) > 1 {
				values = append(values, ',')
			}
			values = append(values, column.storedName...)
			values = append(values, object[encodedAt:]...)
		}
		digest := sha256.Sum256([]byte(decoded))
		object = append(object, `,"decoded_value_sha256":"`...)
		object = hex.AppendEncode(object, digest[:])
		object = append(object, `"}`...)
	}
	public.Write(append(object, '}'))
	if stored != nil {
		stored.Write(append(values, '}'))
	}
	return nil
}

// storedValues decodes a stored row's values. They must name retained columns
// and must not be empty; values that pass always rebuild through public.
func (c unmappedColumns) storedValues(stored json.RawMessage) (map[string]string, error) {
	values := map[string]string{}
	if err := json.Unmarshal(stored, &values); err != nil || values == nil {
		return nil, errCanonicalValue
	}
	known := 0
	for _, column := range c.columns {
		if value, ok := values[column.key]; ok {
			if value == "" {
				return nil, errCanonicalValue
			}
			known++
		}
	}
	if known != len(values) {
		return nil, errCanonicalValue
	}
	return values, nil
}

// public rebuilds a stored row's public unmapped_raw object.
func (c unmappedColumns) public(stored json.RawMessage) (json.RawMessage, error) {
	values, err := c.storedValues(stored)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := c.appendForms(&b, nil, func(i int) string { return values[c.columns[i].key] }); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// storedValuesObject reports whether stored is a JSON object, the shape every
// stored row value takes.
func storedValuesObject(stored json.RawMessage) bool {
	stored = bytes.TrimSpace(stored)
	return len(stored) >= 2 && stored[0] == '{' && stored[len(stored)-1] == '}'
}
