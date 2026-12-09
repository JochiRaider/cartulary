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

// appendStoredValues writes a row's stored form, its non-empty values keyed by
// ordinal, from the record's decoded fields.
func (c unmappedColumns) appendStoredValues(out *bytes.Buffer, fields []string) error {
	if c.err != nil {
		return c.err
	}
	out.WriteByte('{')
	first := true
	for _, column := range c.columns {
		value := fields[column.ordinal-1]
		if value == "" {
			continue
		}
		if !first {
			out.WriteByte(',')
		}
		first = false
		out.WriteString(`"` + column.key + `":`)
		if err := appendCanonicalString(out, value); err != nil {
			return err
		}
	}
	out.WriteByte('}')
	return nil
}

// appendCanonical writes the canonical public unmapped_raw object, the bytes
// writeCanonical produces for the equivalent retainedRawValues. value returns
// the decoded value of the column at index i.
func (c unmappedColumns) appendCanonical(out *bytes.Buffer, value func(i int) string) error {
	if c.err != nil {
		return c.err
	}
	var digest [sha256.Size]byte
	var digestHex [2 * sha256.Size]byte
	out.WriteByte('{')
	for i, column := range c.columns {
		if i > 0 {
			out.WriteByte(',')
		}
		decoded := value(i)
		if decoded == "" {
			out.Write(column.empty)
			continue
		}
		out.Write(column.prefix)
		if err := appendCanonicalString(out, decoded); err != nil {
			return err
		}
		digest = sha256.Sum256([]byte(decoded))
		hex.Encode(digestHex[:], digest[:])
		out.WriteString(`,"decoded_value_sha256":"`)
		out.Write(digestHex[:])
		out.WriteString(`"}`)
	}
	out.WriteByte('}')
	return nil
}

// appendRecordCanonical writes the public object for one decoded record.
func (c unmappedColumns) appendRecordCanonical(out *bytes.Buffer, fields []string) error {
	return c.appendCanonical(out, func(i int) string { return fields[c.columns[i].ordinal-1] })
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
	if err := c.appendCanonical(&b, func(i int) string { return values[c.columns[i].key] }); err != nil {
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
