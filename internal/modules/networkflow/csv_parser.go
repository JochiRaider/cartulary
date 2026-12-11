package networkflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const previewRecordLimit = 50

var unsignedDecimalRE = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)

type parsedCSV struct {
	SourceContentSHA256 string
	SourceColumns       []sourceColumnDescriptor
	Records             []csvRecord
}

type csvRecord struct {
	SourceRowNumber int64
	Fields          []string
	// Oversized lists, in column order, the fields truncated at the scalar
	// limit.
	Oversized     []oversizedCell
	RawFieldCount int
	FieldCountOK  bool
}

// oversizedCell reports whether the field at index was truncated.
func (r csvRecord) oversizedCell(index int) (oversizedCell, bool) {
	for _, cell := range r.Oversized {
		if cell.Index == index {
			return cell, true
		}
	}
	return oversizedCell{}, false
}

// cellSHA256 is the SHA-256 of the field's complete decoded value.
func (r csvRecord) cellSHA256(index int) string {
	if cell, ok := r.oversizedCell(index); ok {
		return cell.SHA256
	}
	return sha256Hex([]byte(r.Fields[index]))
}

type parseMode int

const (
	parseModePreview parseMode = iota
	parseModeApply
)

func parseCSVPreview(reader io.Reader, expectedSHA256 string, limits EffectiveLimits) (parsedCSV, error) {
	decoder, err := newCSVDecoder(reader, expectedSHA256, limits, parseModePreview)
	if err != nil {
		return parsedCSV{}, err
	}
	records := []csvRecord{}
	for {
		record, err := decoder.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return parsedCSV{}, err
		}
		records = append(records, record)
	}
	return parsedCSV{SourceContentSHA256: decoder.SourceSHA256, SourceColumns: decoder.Columns, Records: records}, nil
}

func sourceColumnsFromHeader(header []string, limits EffectiveLimits) ([]sourceColumnDescriptor, error) {
	columns := make([]sourceColumnDescriptor, 0, len(header))
	for index, value := range header {
		if invalidHeaderText(value, limits) {
			return nil, &sourceValidationError{Code: "network_flow_invalid_header", ReasonCode: "forbidden_header_control"}
		}
		columns = append(columns, sourceColumnDescriptor{
			SourceColumnOrdinal:           index + 1,
			RawHeaderText:                 value,
			NormalizedHeaderForSuggestion: sourceAliasMatchKey(value),
			RawHeaderSHA256:               sha256Hex([]byte(value)),
			SampleValues:                  []safeSample{},
		})
	}
	return columns, nil
}

func invalidHeaderText(value string, limits EffectiveLimits) bool {
	if int64(utf8.RuneCountInString(value)) > limits.MaxHeaderScalarLength {
		return true
	}
	for _, r := range value {
		if r == '\t' {
			continue
		}
		if isC0C1Control(r) {
			return true
		}
	}
	return false
}

func addColumnSamples(columns []sourceColumnDescriptor, record csvRecord) {
	for index := range columns {
		_, oversized := record.oversizedCell(index)
		if record.Fields[index] == "" && !oversized {
			columns[index].DetectedEmptyCount++
		}
		if len(columns[index].SampleValues) >= previewRecordLimit {
			continue
		}
		sample := safeSample{RawValueSHA256: stringPtr(record.cellSHA256(index))}
		if !oversized && safeNumericSample(record.Fields[index]) {
			sample.SafeSample = stringPtr(strings.Clone(record.Fields[index]))
		}
		columns[index].SampleValues = append(columns[index].SampleValues, sample)
	}
}

// Preview retains all diagnostics for the decoder's bounded record prefix.
// Accepted records are counted and discarded; apply accounting belongs to the
// streaming validation passes.
type previewValidationResult struct {
	AcceptedRowCount       int64
	ResolvedDirectionCount int64
	UnknownDirectionCount  int64
	RejectedRowCount       int64
	Diagnostics            []rejectedRowDiagnostic
}

func validatePreview(parsed parsedCSV, mapping approvedMapping, fingerprint string, limits EffectiveLimits) (previewValidationResult, error) {
	result := previewValidationResult{Diagnostics: []rejectedRowDiagnostic{}}
	plan := newRecordPlan(mapping)
	for _, record := range parsed.Records {
		row, diagnostics, err := validateCSVRecordWith(record, parsed.SourceColumns, mapping, fingerprint, parsed.SourceContentSHA256, limits, plan, false)
		if err != nil {
			return previewValidationResult{}, err
		}
		if len(diagnostics) == 0 {
			result.AcceptedRowCount++
			if row.Direction.Kind == directionUnknown {
				result.UnknownDirectionCount++
			} else {
				result.ResolvedDirectionCount++
			}
		} else {
			result.RejectedRowCount++
			result.Diagnostics = append(result.Diagnostics, diagnostics...)
		}
	}
	return result, nil
}

func validateCSVRecord(record csvRecord, columns []sourceColumnDescriptor, mapping approvedMapping, fingerprint, sourceSHA string, limits EffectiveLimits, plan recordPlan) (normalizedRow, []rejectedRowDiagnostic, error) {
	return validateCSVRecordWith(record, columns, mapping, fingerprint, sourceSHA, limits, plan, true)
}

// validateCSVRecordWith validates one record. Without materialize it computes
// every check, diagnostic and digest but leaves the row's stored unmapped
// values unencoded, for a pass that keeps only digests and counts.
func validateCSVRecordWith(record csvRecord, columns []sourceColumnDescriptor, mapping approvedMapping, fingerprint, sourceSHA string, limits EffectiveLimits, plan recordPlan, materialize bool) (normalizedRow, []rejectedRowDiagnostic, error) {
	var row normalizedRow
	var diagnostics []rejectedRowDiagnostic
	if !record.FieldCountOK {
		diagnostics = []rejectedRowDiagnostic{fieldCountDiagnostic(record, len(columns))}
	} else {
		var err error
		row, diagnostics, err = validateRecordWith(record, mapping, fingerprint, plan, limits, materialize)
		if err != nil {
			return normalizedRow{}, nil, err
		}
	}
	for i := range diagnostics {
		d := &diagnostics[i]
		d.DiagnosticID = diagnosticID(sourceSHA, fingerprint, d.SourceRowNumber, d.SourceColumnOrdinal, d.FieldKey, d.ErrorCode, d.ReasonCode)
	}
	slices.SortFunc(diagnostics, compareDiagnostics)
	return row, diagnostics, nil
}

func validateRecordWith(record csvRecord, mapping approvedMapping, mappingFingerprint string, plan recordPlan, limits EffectiveLimits, materialize bool) (normalizedRow, []rejectedRowDiagnostic, error) {
	fieldMappings := plan.fields
	diagnostics := []rejectedRowDiagnostic{}
	for _, cell := range record.Oversized {
		index := cell.Index
		var fieldKey *string
		for _, mapped := range fieldMappings {
			if mapped.SourceColumnOrdinal == index+1 {
				fieldKey = stringPtr(mapped.FieldKey)
				break
			}
		}
		d := diagnostic(record.SourceRowNumber, sourceColumnOrdinalPtr(index+1), headerHashPtr(mapping, index+1), fieldKey, "network_flow_resource_limit_exceeded", "cell_scalar_limit_exceeded", "")
		d.SafeSample = nil
		d.RawValueSHA256 = stringPtr(cell.SHA256)
		d.LimitName = stringPtr("network_flow.max_raw_cell_scalar_length")
		limit, actual := limits.MaxRawCellScalarLength, cell.ScalarCount
		d.LimitValue, d.ActualValue = &limit, &actual
		diagnostics = append(diagnostics, d)
	}
	values := map[string]any{}
	var flowStart time.Time
	var flowEnd time.Time
	for _, fieldKey := range requiredFields(mapping.SourceProfileID) {
		fieldMapping := fieldMappings[fieldKey]
		if cellValidationBlocked(record, mapping, fieldMapping, fieldKey) {
			continue
		}
		value, diagnostic := mappedValue(record, mapping, fieldMapping, fieldKey)
		if diagnostic != nil {
			diagnostics = append(diagnostics, *diagnostic)
			continue
		}
		values[fieldKey] = value
		switch fieldKey {
		case fieldFlowStartUTC:
			flowStart = value.(time.Time)
		case fieldFlowEndUTC:
			flowEnd = value.(time.Time)
		}
	}
	for _, fieldKey := range []string{fieldInputInterface, fieldOutputInterface} {
		if fieldMapping, ok := fieldMappings[fieldKey]; ok {
			if cellValidationBlocked(record, mapping, fieldMapping, fieldKey) {
				continue
			}
			value, diagnostic := mappedValue(record, mapping, fieldMapping, fieldKey)
			if diagnostic != nil {
				diagnostics = append(diagnostics, *diagnostic)
				continue
			}
			values[fieldKey] = value
		} else {
			values[fieldKey] = nil
		}
	}
	_, startValid := values[fieldFlowStartUTC]
	_, endValid := values[fieldFlowEndUTC]
	if startValid && endValid && flowEnd.Before(flowStart) {
		diagnostics = append(diagnostics, diagnostic(record.SourceRowNumber, sourceColumnOrdinalPtr(fieldMappings[fieldFlowEndUTC].SourceColumnOrdinal), headerHashPtr(mapping, fieldMappings[fieldFlowEndUTC].SourceColumnOrdinal), stringPtr(fieldFlowEndUTC), "network_flow_end_before_start", "end_before_start", record.Fields[fieldMappings[fieldFlowEndUTC].SourceColumnOrdinal-1]))
	}
	diagnostics = append(diagnostics, orientationConflictDiagnostics(record, mapping, values, fieldMappings)...)
	if len(diagnostics) > 0 {
		return normalizedRow{}, diagnostics, nil
	}
	endpoints, evidence, err := normalizeRecordEndpoints(record, mapping, values, plan.evidenceInputs)
	if err != nil {
		return normalizedRow{}, nil, err
	}
	scratch := recordScratch.Get().(*recordBuffers)
	defer putRecordScratch(scratch)
	sourceRowDigest := sourceRowDigest(&scratch.digest, mapping.ParserProfileID, record.SourceRowNumber, record.Fields)
	normalizedValues := map[string]any{
		fieldFlowStartUTC:     formatTimestamp(values[fieldFlowStartUTC].(time.Time)),
		fieldFlowEndUTC:       formatTimestamp(values[fieldFlowEndUTC].(time.Time)),
		fieldEndpointAIP:      endpoints.A.IP,
		fieldEndpointBIP:      endpoints.B.IP,
		fieldEndpointAPort:    nullableInt32Value(endpoints.A.Port),
		fieldEndpointBPort:    nullableInt32Value(endpoints.B.Port),
		fieldIPProtocol:       values[fieldIPProtocol],
		fieldBytesCount:       values[fieldBytesCount],
		fieldPacketsCount:     values[fieldPacketsCount],
		fieldExporterID:       nil,
		fieldInputInterface:   values[fieldInputInterface],
		fieldOutputInterface:  values[fieldOutputInterface],
		fieldTCPFlags:         nil,
		fieldApplicationLabel: nil,
		fieldDirection:        endpoints.Direction.resource(),
		fieldDirectionEvidence: canonicalAppender(func(b *bytes.Buffer) error {
			return plan.evidenceInputs.appendPublic(b, mapping.EndpointDerivationID, evidence)
		}),
		fieldObservationSourceRef: nil,
	}
	// The pass over the record's unmapped cells that frames their public
	// object in the digest also writes the row's stored values.
	var stored *bytes.Buffer
	if materialize {
		stored = &scratch.stored
		stored.Reset()
	}
	normalizedDigest, err := normalizedRowDigest(&scratch.digest, mappingFingerprint, normalizedValues, func(b *bytes.Buffer) error {
		return plan.unmapped.appendRecord(b, stored, record.Fields)
	})
	if err != nil {
		return normalizedRow{}, nil, err
	}
	var storedUnmapped []byte
	if materialize {
		storedUnmapped = bytes.Clone(stored.Bytes())
	}
	return normalizedRow{
		Direction: endpoints.Direction, Evidence: evidence,
		SourceRowNumber:           record.SourceRowNumber,
		SourceRowDigestSHA256:     sourceRowDigest,
		NormalizedRowDigestSHA256: normalizedDigest,
		FlowStartUTC:              values[fieldFlowStartUTC].(time.Time),
		FlowEndUTC:                values[fieldFlowEndUTC].(time.Time),
		EndpointAIP:               endpoints.A.IP,
		EndpointBIP:               endpoints.B.IP,
		EndpointAPort:             endpoints.A.Port,
		EndpointBPort:             endpoints.B.Port,
		IPProtocol:                int32(values[fieldIPProtocol].(int)),
		BytesCount:                values[fieldBytesCount].(string),
		PacketsCount:              values[fieldPacketsCount].(string),
		InputInterface:            stringPtrFromAny(values[fieldInputInterface]),
		OutputInterface:           stringPtrFromAny(values[fieldOutputInterface]),
		UnmappedValues:            storedUnmapped,
		normalizedDerivationID:    mapping.EndpointDerivationID,
	}, nil, nil
}

// recordBuffers are the buffers one record's digests are framed in and its
// stored values are written to.
type recordBuffers struct {
	digest, stored bytes.Buffer
}

// recordScratch reuses a record's buffers across records; an export-width
// record frames about 30 KiB. Buffers grown past maxPooledRecordScratch are
// left to the collector.
var recordScratch = sync.Pool{New: func() any { return new(recordBuffers) }}

const maxPooledRecordScratch = 1 << 20

func putRecordScratch(b *recordBuffers) {
	if b.digest.Cap()+b.stored.Cap() <= maxPooledRecordScratch {
		recordScratch.Put(b)
	}
}

func cellValidationBlocked(record csvRecord, mapping approvedMapping, field fieldMapping, key string) bool {
	oversized := func(ordinal int) bool {
		_, ok := record.oversizedCell(ordinal - 1)
		return ok
	}
	if oversized(field.SourceColumnOrdinal) {
		return true
	}
	if (key == fieldFlowStartUTC || key == fieldFlowEndUTC) && mapping.TimestampProfile.Mode == "netflow_sys_uptime_milliseconds" {
		profile := mapping.TimestampProfile
		return profile.NetFlowExportTimeColumnOrdinal != nil && oversized(*profile.NetFlowExportTimeColumnOrdinal) || profile.NetFlowExporterUptimeAtExportColumnOrdinal != nil && oversized(*profile.NetFlowExporterUptimeAtExportColumnOrdinal)
	}
	return false
}

func mappedValue(record csvRecord, mapping approvedMapping, fieldMapping fieldMapping, fieldKey string) (any, *rejectedRowDiagnostic) {
	if fieldMapping.SourceColumnOrdinal <= 0 || fieldMapping.SourceColumnOrdinal > len(record.Fields) {
		diag := diagnostic(record.SourceRowNumber, nil, nil, stringPtr(fieldKey), errorCodeForField(fieldKey), "missing_or_empty", "")
		return nil, &diag
	}
	raw := record.Fields[fieldMapping.SourceColumnOrdinal-1]
	transformed := raw
	if fieldMapping.TransformID == transformTrimASCIISpace || fieldMapping.TransformID == transformOrientation {
		transformed = strings.Trim(transformed, " ")
	}
	if transformed == "" {
		profileField, _ := mappingProfileField(mapping.SourceProfileID, fieldKey)
		if fieldMapping.EmptyValuePolicy == emptyPolicyNull && profileField.EmptyValuePolicy == emptyPolicyNull {
			return nil, nil
		}
		diag := diagnostic(record.SourceRowNumber, sourceColumnOrdinalPtr(fieldMapping.SourceColumnOrdinal), headerHashPtr(mapping, fieldMapping.SourceColumnOrdinal), stringPtr(fieldKey), errorCodeForField(fieldKey), "missing_or_empty", raw)
		return nil, &diag
	}
	var (
		value any
		err   error
	)
	switch fieldMapping.TransformID {
	case transformOrientation:
		var ok bool
		value, ok = normalizeOrientation(transformed)
		if !ok {
			err = fmt.Errorf("unsupported orientation")
		}
	case transformTimestampProfile:
		value, err = parseTimestampForRecord(transformed, mapping.TimestampProfile, &record)
	case transformIPLiteral:
		value, err = parseIPLiteral(transformed)
	case transformPortNumber:
		value, err = parseBoundedDecimalInt(transformed, 65535)
	case transformProtocol:
		value, err = parseProtocol(transformed)
	case transformUint64Decimal:
		value, err = parseUint64Decimal(transformed)
	case transformTrimASCIISpace:
		value, err = parseBoundedText256(transformed)
	default:
		err = fmt.Errorf("unsupported transform")
	}
	if err != nil {
		reason := "invalid_syntax"
		if fieldMapping.TransformID == transformTimestampProfile {
			reason = timestampReason(err)
		} else if errors.Is(err, errOutOfRange) {
			reason = "out_of_range"
		}
		diag := diagnostic(record.SourceRowNumber, sourceColumnOrdinalPtr(fieldMapping.SourceColumnOrdinal), headerHashPtr(mapping, fieldMapping.SourceColumnOrdinal), stringPtr(fieldKey), errorCodeForField(fieldKey), reason, raw)
		return nil, &diag
	}
	return value, nil
}

var errOutOfRange = errors.New("out of range")

func parseIPLiteral(value string) (string, error) {
	if strings.Contains(value, "%") {
		return "", fmt.Errorf("zone not allowed")
	}
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return "", err
	}
	if addr.Is4() {
		parts := strings.Split(value, ".")
		if len(parts) != 4 {
			return "", fmt.Errorf("invalid ipv4")
		}
		for _, part := range parts {
			if len(part) > 1 && strings.HasPrefix(part, "0") {
				return "", fmt.Errorf("leading zero")
			}
		}
	}
	return addr.String(), nil
}

func parseBoundedDecimalInt(value string, max uint64) (int, error) {
	parsed, err := parseUint64(value)
	if err != nil {
		return 0, err
	}
	if parsed > max {
		return 0, errOutOfRange
	}
	return int(parsed), nil
}

func parseProtocol(value string) (int, error) {
	trimmed := strings.Trim(value, " ")
	upper := strings.ToUpper(trimmed)
	switch upper {
	case "TCP":
		return 6, nil
	case "UDP":
		return 17, nil
	case "ICMP":
		return 1, nil
	case "ICMPV6", "ICMP_V6":
		return 58, nil
	case "GRE":
		return 47, nil
	case "ESP":
		return 50, nil
	case "AH":
		return 51, nil
	}
	return parseBoundedDecimalInt(trimmed, 255)
}

func parseUint64Decimal(value string) (string, error) {
	parsed, err := parseUint64(value)
	if err != nil {
		return "", err
	}
	return strconv.FormatUint(parsed, 10), nil
}

func parseUint64(value string) (uint64, error) {
	if !unsignedDecimalRE.MatchString(value) {
		return 0, fmt.Errorf("invalid decimal")
	}
	parsed, ok := new(big.Int).SetString(value, 10)
	if !ok || parsed.BitLen() > 64 {
		return 0, errOutOfRange
	}
	return parsed.Uint64(), nil
}

func parseBoundedText256(value string) (string, error) {
	if utf8.RuneCountInString(value) > 256 || containsForbiddenBoundedTextControl(value) {
		return "", errOutOfRange
	}
	return value, nil
}

func containsForbiddenBoundedTextControl(value string) bool {
	for _, r := range value {
		if r == '\t' {
			continue
		}
		if isC0C1Control(r) {
			return true
		}
	}
	return false
}

// recordPlan is what validating a record needs from its approved mapping,
// derived once per pass rather than once per record.
type recordPlan struct {
	fields         map[string]fieldMapping
	unmapped       unmappedColumns
	evidenceInputs directionEvidenceInputs
}

func newRecordPlan(mapping approvedMapping) recordPlan {
	return recordPlan{fields: sourceFieldMappings(mapping), unmapped: unmappedColumnsForMapping(mapping), evidenceInputs: directionEvidenceInputsForMapping(mapping)}
}

func sourceFieldMappings(mapping approvedMapping) map[string]fieldMapping {
	result := map[string]fieldMapping{}
	for _, fieldMapping := range mapping.FieldMappings {
		if fieldMapping.MappingKind == mappingKindSourceColumn {
			result[fieldMapping.FieldKey] = fieldMapping
		}
	}
	return result
}

func fieldCountDiagnostic(record csvRecord, want int) rejectedRowDiagnostic {
	return diagnostic(record.SourceRowNumber, nil, nil, nil, "network_flow_csv_field_count_mismatch", "field_count_mismatch", "")
}

func diagnostic(sourceRowNumber int64, sourceColumnOrdinal *int64, rawHeaderSHA256 *string, fieldKey *string, errorCode string, reasonCode string, rawValue string) rejectedRowDiagnostic {
	sample := sampleForValue(rawValue)
	if sourceColumnOrdinal == nil {
		sample = safeSample{}
	} else if fieldKey == nil || !numericDiagnosticField(*fieldKey) {
		sample.SafeSample = nil
	}
	diagnostic := rejectedRowDiagnostic{
		SourceRowNumber:     sourceRowNumber,
		SourceColumnOrdinal: sourceColumnOrdinal,
		RawHeaderSHA256:     rawHeaderSHA256,
		FieldKey:            fieldKey,
		ErrorCode:           errorCode,
		ReasonCode:          reasonCode,
		SafeSample:          sample.SafeSample,
		RawValueSHA256:      sample.RawValueSHA256,
		MessageKey:          "network_flow.diagnostic." + errorCode + "." + reasonCode,
		MessageArgs:         json.RawMessage(`{}`),
		Message:             "network_flow.diagnostic." + errorCode + "." + reasonCode,
	}
	return diagnostic
}

func sampleForValue(value string) safeSample {
	hash := sha256Hex([]byte(value))
	sample := safeSample{RawValueSHA256: &hash}
	if safeNumericSample(value) {
		// A retained diagnostic must not hold its record's decoded text.
		v := strings.Clone(value)
		sample.SafeSample = &v
	}
	return sample
}

func sourceColumnOrdinalPtr(value int) *int64 {
	v := int64(value)
	return &v
}

func headerHashPtr(mapping approvedMapping, ordinal int) *string {
	if ordinal <= 0 || ordinal > len(mapping.SourceColumns) {
		return nil
	}
	value := mapping.SourceColumns[ordinal-1].RawHeaderSHA256
	return &value
}

func stringPtr(value string) *string {
	return &value
}

func stringPtrFromAny(value any) *string {
	if value == nil {
		return nil
	}
	text, ok := value.(string)
	if !ok {
		return nil
	}
	return &text
}

func errorCodeForField(fieldKey string) string {
	switch fieldKey {
	case fieldFlowStartUTC, fieldFlowEndUTC:
		return "network_flow_invalid_timestamp"
	case fieldInputFirstIP, fieldInputSecondIP:
		return "network_flow_invalid_ip"
	case fieldInputFirstPort, fieldInputSecondPort:
		return "network_flow_invalid_port"
	case fieldInputFirstOrientation, fieldInputSecondOrientation:
		return "network_flow_invalid_orientation"
	case fieldIPProtocol:
		return "network_flow_invalid_protocol"
	case fieldBytesCount, fieldPacketsCount:
		return "network_flow_invalid_counter"
	case fieldInputInterface, fieldOutputInterface:
		return "network_flow_invalid_text"
	default:
		return "network_flow_invalid_request"
	}
}

func formatTimestamp(value time.Time) string {
	value = value.UTC()
	if value.Nanosecond() == 0 {
		return value.Format(time.RFC3339)
	}
	return strings.TrimRight(strings.TrimRight(value.Format("2006-01-02T15:04:05.999999Z"), "0"), ".")
}
