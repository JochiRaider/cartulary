package networkflow

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// A row's public direction_evidence and observation_source_ref objects are
// stored apart from their public shape, as unmapped values are
// (unmapped_storage.go). A table keeps its direction-evidence inputs once:
// each input's key, source column ordinal and header digest, in NF-REQ-080f
// order. A row keeps its first endpoint slot, its two roles and its inputs'
// value digests (NF-REQ-080g), and no source reference: the table and the
// row's source locator determine it (NF-REQ-109a). Reads rebuild every public
// object from the row and its table, and the rebuilt evidence has exactly the
// canonical bytes the normalized row digest frames.

// directionEvidenceInput is one NF-REQ-080f input without the row's value
// digest.
type directionEvidenceInput struct {
	InputKey            string `json:"input_key"`
	SourceColumnOrdinal int    `json:"source_column_ordinal"`
	RawHeaderSHA256     string `json:"raw_header_sha256"`
}

// directionEvidenceInputs is a table's inputs in NF-REQ-080f order.
type directionEvidenceInputs []directionEvidenceInput

// storedDirectionEvidence is a row's part of its direction evidence.
type storedDirectionEvidence struct {
	FirstEndpoint string
	FirstRole     string
	SecondRole    string
	// InputValueDigests concatenates the 64-digit raw_value_sha256 of each of
	// the table's inputs, in input order.
	InputValueDigests string
}

// evidenceInputKeys lists the inputs each derivation binds, in NF-REQ-080f
// order; the declared derivation has no orientation inputs.
var evidenceInputKeys = map[string][]string{
	deriveDeclaredDirection: {fieldInputFirstIP, fieldInputFirstPort, fieldInputSecondIP, fieldInputSecondPort},
	deriveCiscoOrientation:  {fieldInputFirstIP, fieldInputFirstPort, fieldInputFirstOrientation, fieldInputSecondIP, fieldInputSecondPort, fieldInputSecondOrientation},
}

// directionEvidenceInputsForMapping derives the inputs an approved mapping
// binds for its endpoint derivation.
func directionEvidenceInputsForMapping(mapping approvedMapping) directionEvidenceInputs {
	fields := sourceFieldMappings(mapping)
	keys := evidenceInputKeys[mapping.EndpointDerivationID]
	inputs := make(directionEvidenceInputs, 0, len(keys))
	for _, key := range keys {
		binding, ok := fields[key]
		if !ok {
			continue
		}
		input := directionEvidenceInput{InputKey: key, SourceColumnOrdinal: binding.SourceColumnOrdinal}
		if ordinal := binding.SourceColumnOrdinal; ordinal >= 1 && ordinal <= len(mapping.SourceColumns) {
			input.RawHeaderSHA256 = mapping.SourceColumns[ordinal-1].RawHeaderSHA256
		}
		inputs = append(inputs, input)
	}
	return inputs
}

// sourceProfileDerivation returns the endpoint derivation of a known source
// profile.
func sourceProfileDerivation(sourceProfileID string) (string, bool) {
	profile, ok := mappingSourceProfile(sourceProfileID)
	if !ok {
		return "", false
	}
	_, known := evidenceInputKeys[profile.EndpointDerivationID]
	return profile.EndpointDerivationID, known
}

// validFor reports whether inputs are exactly the inputs derivationID binds,
// with unique positive ordinals and header digests.
func (inputs directionEvidenceInputs) validFor(derivationID string) bool {
	keys, ok := evidenceInputKeys[derivationID]
	if !ok || len(inputs) != len(keys) {
		return false
	}
	seen := make(map[int]bool, len(inputs))
	for i, input := range inputs {
		if input.InputKey != keys[i] || input.SourceColumnOrdinal < 1 || seen[input.SourceColumnOrdinal] || !validLowerSHA256(input.RawHeaderSHA256) {
			return false
		}
		seen[input.SourceColumnOrdinal] = true
	}
	return true
}

// decodeDirectionEvidenceInputs reads a table's stored inputs, which must be
// valid for the table's source profile.
func decodeDirectionEvidenceInputs(stored []byte, sourceProfileID string) (directionEvidenceInputs, error) {
	decoder := json.NewDecoder(bytes.NewReader(stored))
	decoder.DisallowUnknownFields()
	var inputs directionEvidenceInputs
	if err := decoder.Decode(&inputs); err != nil || decoder.More() {
		return nil, errCanonicalValue
	}
	derivation, ok := sourceProfileDerivation(sourceProfileID)
	if !ok || !inputs.validFor(derivation) {
		return nil, errCanonicalValue
	}
	return inputs, nil
}

// storedJSON is the table's stored form.
func (inputs directionEvidenceInputs) storedJSON() ([]byte, error) {
	if inputs == nil {
		return nil, errCanonicalValue
	}
	return json.Marshal(inputs)
}

// valueDigests is a row's stored value digests for one decoded record.
func (inputs directionEvidenceInputs) valueDigests(fields []string) string {
	var digests strings.Builder
	digests.Grow(64 * len(inputs))
	for _, input := range inputs {
		digests.WriteString(sha256Hex([]byte(fields[input.SourceColumnOrdinal-1])))
	}
	return digests.String()
}

// appendPublic writes the canonical NF-REQ-080f object: the bytes
// writeCanonical produces for the equivalent evidence map.
func (inputs directionEvidenceInputs) appendPublic(out *bytes.Buffer, derivationID string, row storedDirectionEvidence) error {
	if len(row.InputValueDigests) != 64*len(inputs) || !lowerHex(row.InputValueDigests) {
		return errCanonicalValue
	}
	out.WriteString(`{"derivation_id":`)
	if err := appendCanonicalString(out, derivationID); err != nil {
		return err
	}
	out.WriteString(`,"first_endpoint":`)
	if err := appendCanonicalString(out, row.FirstEndpoint); err != nil {
		return err
	}
	out.WriteString(`,"first_role":`)
	if err := appendCanonicalString(out, row.FirstRole); err != nil {
		return err
	}
	out.WriteString(`,"inputs":[`)
	for i, input := range inputs {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(`{"input_key":`)
		if err := appendCanonicalString(out, input.InputKey); err != nil {
			return err
		}
		out.WriteString(`,"raw_header_sha256":`)
		if err := appendCanonicalString(out, input.RawHeaderSHA256); err != nil {
			return err
		}
		out.WriteString(`,"raw_value_sha256":"`)
		out.WriteString(row.InputValueDigests[64*i : 64*(i+1)])
		out.WriteString(`","source_column_ordinal":`)
		out.WriteString(strconv.Itoa(input.SourceColumnOrdinal))
		out.WriteByte('}')
	}
	out.WriteString(`],"second_role":`)
	if err := appendCanonicalString(out, row.SecondRole); err != nil {
		return err
	}
	out.WriteByte('}')
	return nil
}

// public rebuilds a row's NF-REQ-080f object.
func (inputs directionEvidenceInputs) public(derivationID string, row storedDirectionEvidence) (json.RawMessage, error) {
	var b bytes.Buffer
	if err := inputs.appendPublic(&b, derivationID, row); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// storedFrom splits a public NF-REQ-080f object into the row's stored part.
// The object must be exactly what the inputs rebuild from that part.
func (inputs directionEvidenceInputs) storedFrom(derivationID string, public json.RawMessage) (storedDirectionEvidence, error) {
	var evidence struct {
		FirstEndpoint string `json:"first_endpoint"`
		FirstRole     string `json:"first_role"`
		SecondRole    string `json:"second_role"`
		Inputs        []struct {
			RawValueSHA256 string `json:"raw_value_sha256"`
		} `json:"inputs"`
	}
	if err := json.Unmarshal(public, &evidence); err != nil || len(evidence.Inputs) != len(inputs) {
		return storedDirectionEvidence{}, errInvalidNormalizedRow
	}
	var digests strings.Builder
	for _, input := range evidence.Inputs {
		if !validLowerSHA256(input.RawValueSHA256) {
			return storedDirectionEvidence{}, errInvalidNormalizedRow
		}
		digests.WriteString(input.RawValueSHA256)
	}
	stored := storedDirectionEvidence{FirstEndpoint: evidence.FirstEndpoint, FirstRole: evidence.FirstRole, SecondRole: evidence.SecondRole, InputValueDigests: digests.String()}
	rebuilt, err := inputs.public(derivationID, stored)
	if err != nil || !canonicalEqual(public, rebuilt) {
		return storedDirectionEvidence{}, errInvalidNormalizedRow
	}
	return stored, nil
}

func lowerHex(value string) bool {
	for i := 0; i < len(value); i++ {
		if c := value[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// validateStoredDirection is the owner invariant at write, claim and restore
// boundaries (NF-REQ-080f): the stored slot and roles derive exactly the row's
// direction under its table's derivation, and the row holds one value digest
// for each of the table's inputCount inputs.
func validateStoredDirection(a, b flowEndpoint, direction flowDirection, evidence storedDirectionEvidence, derivationID string, inputCount int) error {
	if !canonicalEndpointsValid(a, b) || !direction.valid() || evidence.FirstEndpoint != "a" && evidence.FirstEndpoint != "b" {
		return errInvalidNormalizedRow
	}
	first, second := a, b
	if evidence.FirstEndpoint == "b" {
		first, second = b, a
	}
	derived, err := deriveEndpoints(derivationID, first, second, evidence.FirstRole, evidence.SecondRole)
	if err != nil || derived.Direction != direction || derived.FirstEndpoint != evidence.FirstEndpoint {
		return errInvalidNormalizedRow
	}
	if len(evidence.InputValueDigests) != 64*inputCount || !lowerHex(evidence.InputValueDigests) {
		return errInvalidNormalizedRow
	}
	return nil
}

// observationSourceRef rebuilds the Table 12-C object for one of the table's
// rows. Its members are in key order.
func (table tableRecord) observationSourceRef(sourceRowNumber int64, sourceRowDigest string) (json.RawMessage, error) {
	return json.Marshal(observationProvenance{
		CommittedSourceID:     table.CommittedSourceID.String(),
		MappingFingerprint:    table.MappingFingerprint,
		ParserProfileID:       table.ParserProfileID,
		SourceContentSHA256:   table.SourceContentSHA256,
		SourceProfileID:       table.SourceProfileID,
		SourceRowDigestSHA256: sourceRowDigest,
		SourceRowNumber:       sourceRowNumber,
	})
}

// observationProvenance encodes the observation source reference in key order.
type observationProvenance struct {
	CommittedSourceID     string `json:"committed_source_id"`
	MappingFingerprint    string `json:"mapping_fingerprint"`
	ParserProfileID       string `json:"parser_profile_id"`
	SourceContentSHA256   string `json:"source_content_sha256"`
	SourceProfileID       string `json:"source_profile_id"`
	SourceRowDigestSHA256 string `json:"source_row_digest_sha256"`
	SourceRowNumber       int64  `json:"source_row_number"`
}

// presentRow rebuilds a stored row's public unmapped_raw, direction_evidence
// and observation_source_ref objects from its table.
func (table tableRecord) presentRow(row *flowRow) error {
	if row.NetworkFlowTableID != table.TableID {
		return errCanonicalValue
	}
	unmapped, err := table.UnmappedColumns.public(row.UnmappedValues)
	if err != nil {
		return err
	}
	derivation, ok := sourceProfileDerivation(table.SourceProfileID)
	if !ok {
		return errCanonicalValue
	}
	evidence, err := table.DirectionEvidenceInputs.public(derivation, row.Evidence)
	if err != nil {
		return err
	}
	ref, err := table.observationSourceRef(row.SourceRowNumber, row.SourceRowDigestSHA256)
	if err != nil {
		return err
	}
	row.UnmappedRaw, row.DirectionEvidence, row.ObservationSourceRef = unmapped, evidence, ref
	return nil
}

// presentRows rebuilds each row's public objects from its table. A row whose
// table is absent is an internal inconsistency.
func presentRows(rows []flowRow, tables map[string]tableRecord) error {
	for i := range rows {
		table, ok := tables[rows[i].NetworkFlowTableID]
		if !ok {
			return errCanonicalValue
		}
		if err := table.presentRow(&rows[i]); err != nil {
			return err
		}
	}
	return nil
}

// indexTables indexes tables by table ID.
func indexTables(tables []tableRecord) map[string]tableRecord {
	result := make(map[string]tableRecord, len(tables))
	for _, table := range tables {
		result[table.TableID] = table
	}
	return result
}
