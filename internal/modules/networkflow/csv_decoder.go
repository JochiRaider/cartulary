package networkflow

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
	"unicode/utf8"
)

// oversizedCell is a cell whose decoded value exceeds the scalar limit. Its
// field keeps only the value's first limit scalars, so the decoder records the
// complete value's scalar count and SHA-256 here.
type oversizedCell struct {
	Index       int
	ScalarCount int64
	SHA256      string
}

// csvDecoder owns only the header, its bounded preview samples and the current
// record. The raw hash covers read-ahead and the uninterpreted preview tail.
type csvDecoder struct {
	input       *bufio.Reader
	hash        hash.Hash
	expectedSHA string
	limits      EffectiveLimits
	mode        parseMode
	dataCount   int64
	bom         bool
	finished    bool
	// value holds the current record's retained decoded bytes and ends the
	// offset where each retained field stops; both are reused across records.
	value []byte
	ends  []int
	// cellHash digests the oversized cell being decoded.
	cellHash     hash.Hash
	Columns      []sourceColumnDescriptor
	SourceSHA256 string
}

func newCSVDecoder(reader io.Reader, expectedSHA string, limits EffectiveLimits, mode parseMode) (*csvDecoder, error) {
	d := &csvDecoder{hash: sha256.New(), cellHash: sha256.New(), expectedSHA: expectedSHA, limits: limits, mode: mode}
	d.input = bufio.NewReaderSize(io.TeeReader(reader, d.hash), 64*1024)
	if bom, _ := d.input.Peek(3); len(bom) == 3 && bom[0] == 0xef && bom[1] == 0xbb && bom[2] == 0xbf {
		_, _ = d.input.Discard(3)
		d.bom = true
	}
	header, err := d.readRecord(1, int(limits.MaxColumnsPerCSV), limits.MaxHeaderScalarLength)
	if err == io.EOF {
		reason := "zero_bytes"
		if d.bom {
			reason = "bom_only"
		}
		return nil, d.sourceError("network_flow_csv_empty_file", reason, 1, nil)
	}
	if err != nil {
		return nil, err
	}
	if int64(header.RawFieldCount) > limits.MaxColumnsPerCSV {
		return nil, d.limitError("column_limit_exceeded", "network_flow.max_columns_per_csv", limits.MaxColumnsPerCSV, int64(header.RawFieldCount), 1, nil)
	}
	if len(header.Oversized) > 0 {
		cell := header.Oversized[0]
		return nil, d.limitError("header_scalar_limit_exceeded", "network_flow.max_header_scalar_length", limits.MaxHeaderScalarLength, cell.ScalarCount, 1, sourceColumnOrdinalPtr(cell.Index+1))
	}
	d.Columns, err = sourceColumnsFromHeader(header.Fields, limits)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (d *csvDecoder) Next() (csvRecord, error) {
	if d.finished {
		return csvRecord{}, io.EOF
	}
	if d.mode == parseModePreview && d.dataCount == previewRecordLimit {
		return csvRecord{}, d.finish()
	}
	record, err := d.readRecord(d.dataCount+2, len(d.Columns), d.limits.MaxRawCellScalarLength)
	if err == io.EOF {
		if d.dataCount == 0 {
			return csvRecord{}, d.sourceError("network_flow_no_data_rows", "header_only", 1, nil)
		}
		return csvRecord{}, d.finish()
	}
	if err != nil {
		return csvRecord{}, err
	}
	d.dataCount++
	if d.dataCount > d.limits.MaxRowsPerCSV {
		return csvRecord{}, d.limitError("row_limit_exceeded", "network_flow.max_rows_per_csv", d.limits.MaxRowsPerCSV, d.dataCount, record.SourceRowNumber, nil)
	}
	record.FieldCountOK = record.RawFieldCount == len(d.Columns)
	if record.FieldCountOK && d.dataCount <= previewRecordLimit {
		addColumnSamples(d.Columns, record)
	}
	return record, nil
}

func (d *csvDecoder) finish() error {
	// The remaining bytes are deliberately not decoded as CSV or UTF-8.
	if _, err := io.Copy(io.Discard, d.input); err != nil {
		return err
	}
	d.SourceSHA256 = hex.EncodeToString(d.hash.Sum(nil))
	if d.expectedSHA != "" && d.expectedSHA != d.SourceSHA256 {
		return errSourceChanged
	}
	d.finished = true
	return io.EOF
}

// readRecord decodes one RFC 4180 record with Table 9-B's lenient quoting: a
// quote opens a quoted field only at the field's start, and only a delimiter,
// line break or doubled quote may follow a closing quote. Every byte is checked
// in input order, so the first defect in the source is the one reported. Runs
// of ASCII bytes are copied whole; other bytes decode as UTF-8 scalars.
//
// The first maxFields fields are retained, each up to scalarLimit scalars; a
// longer field is truncated there and recorded as oversized with its complete
// scalar count and digest. Fields past maxFields are only counted.
func (d *csvDecoder) readRecord(number int64, maxFields int, scalarLimit int64) (csvRecord, error) {
	record := csvRecord{SourceRowNumber: number}
	d.value, d.ends = d.value[:0], d.ends[:0]
	var scalars int64
	fieldStart, hashing := 0, false
	started, quoted, closed, atFieldStart := false, false, false, true
	columnPtr := func() *int64 { return sourceColumnOrdinalPtr(record.RawFieldCount + 1) }
	// keep accounts for one decoded run holding n scalars.
	keep := func(run []byte, n int64) {
		if record.RawFieldCount >= maxFields {
			scalars += n
			return
		}
		if !hashing {
			allowed := scalarLimit - scalars
			if allowed >= n {
				d.value = append(d.value, run...)
				scalars += n
				return
			}
			if allowed > 0 {
				// Only an ASCII run can hold more than one scalar.
				d.value = append(d.value, run[:allowed]...)
				run = run[allowed:]
			}
			hashing = true
			d.cellHash.Reset()
			_, _ = d.cellHash.Write(d.value[fieldStart:])
		}
		_, _ = d.cellHash.Write(run)
		scalars += n
	}
	endField := func() {
		if record.RawFieldCount < maxFields {
			if scalars > scalarLimit {
				record.Oversized = append(record.Oversized, oversizedCell{Index: record.RawFieldCount, ScalarCount: scalars, SHA256: hex.EncodeToString(d.cellHash.Sum(nil))})
			}
			d.ends = append(d.ends, len(d.value))
		}
		record.RawFieldCount++
		scalars, fieldStart, hashing = 0, len(d.value), false
		atFieldStart, closed = true, false
	}
	finish := func() csvRecord {
		endField()
		text := string(d.value)
		record.Fields = make([]string, len(d.ends))
		start := 0
		for i, end := range d.ends {
			record.Fields[i] = text[start:end]
			start = end
		}
		return record
	}
	need := 1
	for {
		window, readErr := d.peek(need)
		need = 1
		if len(window) == 0 {
			if readErr != io.EOF {
				return csvRecord{}, readErr
			}
			if quoted {
				return csvRecord{}, d.sourceError("network_flow_csv_malformed_quote", "unclosed_quote", number, columnPtr())
			}
			if !started {
				return csvRecord{}, io.EOF
			}
			return finish(), nil
		}
		i := 0
		for i < len(window) {
			c := window[i]
			if c >= utf8.RuneSelf {
				if readErr == nil && !utf8.FullRune(window[i:]) {
					need = utf8.UTFMax
					break
				}
				r, size := utf8.DecodeRune(window[i:])
				if r == utf8.RuneError && size == 1 {
					return csvRecord{}, d.sourceError("network_flow_invalid_utf8", "invalid_utf8_sequence", number, columnPtr())
				}
				if r == '\ufeff' {
					return csvRecord{}, d.sourceError("network_flow_invalid_utf8", "bom_not_at_offset_zero", number, columnPtr())
				}
				started = true
				if closed {
					return csvRecord{}, d.sourceError("network_flow_csv_malformed_quote", "invalid_after_closing_quote", number, columnPtr())
				}
				atFieldStart = false
				keep(window[i:i+size], 1)
				i += size
				continue
			}
			started = true
			if quoted {
				if c == '"' {
					quoted, closed = false, true
					i++
					continue
				}
				n := asciiRun(window[i:], false)
				keep(window[i:i+n], int64(n))
				i += n
				continue
			}
			if closed {
				if c == '"' {
					// A doubled quote inside a quoted field is one literal quote.
					quoted, closed = true, false
					keep(window[i:i+1], 1)
					i++
					continue
				}
				if c != ',' && c != '\r' && c != '\n' {
					return csvRecord{}, d.sourceError("network_flow_csv_malformed_quote", "invalid_after_closing_quote", number, columnPtr())
				}
			}
			switch {
			case c == ',':
				endField()
				i++
			case c == '\r' || c == '\n':
				i++
				_, _ = d.input.Discard(i)
				if c == '\r' {
					if next, _ := d.input.Peek(1); len(next) == 1 && next[0] == '\n' {
						_, _ = d.input.Discard(1)
					}
				}
				return finish(), nil
			case atFieldStart && c == '"':
				quoted, atFieldStart = true, false
				i++
			default:
				atFieldStart = false
				n := asciiRun(window[i:], true)
				keep(window[i:i+n], int64(n))
				i += n
			}
		}
		_, _ = d.input.Discard(i)
	}
}

// peek returns every buffered input byte, reading first when fewer than min
// are buffered. Fewer than min bytes come back only with the read error.
func (d *csvDecoder) peek(min int) ([]byte, error) {
	if d.input.Buffered() < min {
		if window, err := d.input.Peek(min); err != nil {
			return window, err
		}
	}
	return d.input.Peek(d.input.Buffered())
}

// asciiRun measures the ASCII bytes at the start of b that a field keeps as
// they are: up to a quote in a quoted field, or up to a delimiter or line
// break in an unquoted one, where a quote after the field's start is literal.
// The first byte always counts.
func asciiRun(b []byte, unquoted bool) int {
	n := 1
	for n < len(b) {
		c := b[n]
		if c >= utf8.RuneSelf || c == '"' && !unquoted || unquoted && (c == ',' || c == '\r' || c == '\n') {
			break
		}
		n++
	}
	return n
}

func (d *csvDecoder) sourceError(code, reason string, row int64, column *int64) *sourceValidationError {
	phase := "apply"
	if d.mode == parseModePreview {
		phase = "preview"
	}
	return &sourceValidationError{Code: code, ReasonCode: reason, Phase: phase, SourceRowNumber: row, SourceColumnOrdinal: column}
}

func (d *csvDecoder) limitError(reason, name string, limit, actual, row int64, column *int64) error {
	err := d.sourceError("network_flow_resource_limit_exceeded", reason, row, column)
	err.LimitName, err.LimitValue, err.ActualValue = name, limit, actual
	return err
}
