package incidentbundle

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

const partyIncidentBundlePath = "data/parties.ndjson"

// partyFields is the generated Party registry in registry order. The bundle
// members, the staged row, each invariant check and the column list of every
// statement below derive from it. TestPartyPortableStatementsFollowRegistry
// pins the statements to it, and TestPartyPortableMembersFollowContract pins
// the members to cartulary.incident_bundle.parties.row.v1.
var partyFields = policy.Fields()

// partyIncidentBundleMembers are the record identity followed by one member
// per registry field, named by its source column, in registry order.
var partyIncidentBundleMembers = append([]string{"record_id", "incident_id"}, policy.SourceColumns()...)

// partyPortableClaims are the claim-bearing registry fields in key-kind order,
// the order in which the claim inventory query returns one record's claims.
var partyPortableClaims = partyPortableClaimFields()

type partyPortableClaim struct {
	position int
	fieldKey string
	keyKind  string
}

func partyPortableClaimFields() []partyPortableClaim {
	var claims []partyPortableClaim
	for position, field := range partyFields {
		if field.ClaimRole != "" {
			claims = append(claims, partyPortableClaim{position: position, fieldKey: field.FieldKey, keyKind: field.ClaimRole})
		}
	}
	slices.SortFunc(claims, func(left, right partyPortableClaim) int {
		return strings.Compare(left.keyKind, right.keyKind)
	})
	return claims
}

// The statements name the Party source columns in registry order; the insert
// and the validation scan bind them by position.
const (
	partyPortableExportSQL = `
SELECT jsonb_build_object(
           'record_id', record_id,
           'incident_id', incident_id,
           'display_name', display_name,
           'party_kind', party_kind,
           'organization_name', organization_name,
           'role_title', role_title,
           'primary_email', primary_email,
           'timezone_name', timezone_name,
           'external_ref', external_ref,
           'notes', notes
       )
  FROM parties
 WHERE incident_id = $1
 ORDER BY record_id`

	partyPortableInsertSQL = `
INSERT INTO parties (
    record_id, incident_id,
    display_name, party_kind, organization_name, role_title,
    primary_email, timezone_name, external_ref, notes
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	// The required-field and enum checks bind each enum field's registry values
	// as one text array, from $2 in registry order.
	partyPortableLifecycleSQL = `
SELECT EXISTS (
    SELECT 1
      FROM parties
     WHERE incident_id = $1
       AND (
           display_name IS NULL OR display_name = '' OR
           party_kind IS NULL OR party_kind = '' OR
           NOT (party_kind = ANY ($2::text[]))
       )
)`

	partyPortableValidationSQL = `
SELECT party.record_id, party.incident_id,
       party.display_name, party.party_kind, party.organization_name, party.role_title,
       party.primary_email, party.timezone_name, party.external_ref, party.notes,
       record.deleted_at IS NULL
  FROM parties party
  JOIN records record ON record.record_id = party.record_id
 WHERE party.incident_id = $1
 ORDER BY party.record_id`
)

// partyPortableRow is one bundle row after shape admission: its identity and
// one value per registry field, in registry order. It is also the staged
// prepared-row encoding, which never leaves one import operation.
type partyPortableRow struct {
	RecordID   uuid.UUID `json:"id"`
	IncidentID uuid.UUID `json:"incident"`
	Values     []*string `json:"values"`
}

// preparedPartyRows is the staged admitted-row stream (Core 01 REQ-01-641):
// the final transaction reads it and opens no bundle member.
const preparedPartyRows = "parties.rows"

type partyRowCodec struct{}

func (partyRowCodec) Encode(row partyPortableRow) ([]byte, error) {
	return incidentportability.EncodeJSONRow(row)
}

func (partyRowCodec) Decode(line []byte) (partyPortableRow, error) {
	var row partyPortableRow
	if err := incidentportability.DecodeJSONRow(line, &row); err != nil {
		return partyPortableRow{}, err
	}
	if len(row.Values) != len(partyFields) {
		return partyPortableRow{}, incidentportability.ErrPreparedStream
	}
	return row, nil
}

func (partyRowCodec) Columns() []string { return nil }

func (partyRowCodec) Values(partyPortableRow) ([]any, error) {
	return nil, incidentportability.ErrPreparedStream
}

type preparedPartyImport struct {
	operationID   string
	incidentID    uuid.UUID
	bundleVersion int
	contractMajor int
	rows          incidentportability.PreparedRowStream
	staged        bool
}

func exportIncidentBundleFiles(
	ctx context.Context,
	q incidentportability.Queryer,
	incidentID uuid.UUID,
	members incidentportability.MemberWriter,
) error {
	err := incidentportability.ExportNDJSONTo(ctx, q, incidentID, partyIncidentBundlePath, sqlshape.Literal(partyPortableExportSQL), members)
	if err != nil {
		return err
	}
	return nil
}

func preparePartyImport(
	ctx context.Context,
	bundle sourceport.Bundle,
	importContext sourceport.ImportContext,
	descriptor sourceport.Descriptor,
) (preparedPartyImport, error) {
	if err := ctx.Err(); err != nil {
		return preparedPartyImport{}, err
	}
	if bundle == nil || importContext.OperationID == "" ||
		importContext.IncidentID == uuid.Nil || importContext.BundleVersion != 8 ||
		descriptor.ContractMajor != sourceport.ContractMajor {
		return preparedPartyImport{}, sourceport.ErrPreparedBinding
	}

	if importContext.Preparation == nil {
		return preparedPartyImport{}, errors.New("parties: incident bundle preparation staging is required")
	}
	members, err := incidentportability.BindMembers(bundle, []string{partyIncidentBundlePath})
	if err != nil {
		return preparedPartyImport{}, err
	}
	prepared := preparedPartyImport{operationID: importContext.OperationID, incidentID: importContext.IncidentID, bundleVersion: importContext.BundleVersion, contractMajor: descriptor.ContractMajor}
	previous := ""
	err = incidentportability.WalkPath(ctx, members, partyIncidentBundlePath, func(raw map[string]any) error {
		recordID, ok := canonicalPartyPortableUUID(raw["record_id"])
		incidentID, inScope := canonicalPartyPortableUUID(raw["incident_id"])
		if !ok || !inScope || incidentID != importContext.IncidentID || recordID.String() <= previous {
			return descriptor.DeclaredFailure("parties.source_identity_admitted")
		}
		previous = recordID.String()
		return nil
	})
	if err != nil {
		return preparedPartyImport{}, partyStreamFailure(descriptor, err)
	}
	// Each bounded pass preserves the owner's semantic precedence without sorting
	// or retaining the complete source collection. The last pass stages the
	// admitted rows.
	if err := walkPartyMembers(ctx, members, descriptor, func(partyPortableRow) error { return nil }); err != nil {
		return preparedPartyImport{}, err
	}
	if err := walkPartyMembers(ctx, members, descriptor, func(row partyPortableRow) error {
		if !partyPortableLifecycleAdmitted(row.Values) {
			return descriptor.DeclaredFailure("parties.identity_lifecycle")
		}
		return nil
	}); err != nil {
		return preparedPartyImport{}, err
	}
	prepared.rows, err = incidentportability.StagePreparedRows(ctx, importContext.Preparation, preparedPartyRows, partyRowCodec{}, func(emit func(partyPortableRow) error) error {
		return walkPartyMembers(ctx, members, descriptor, func(row partyPortableRow) error {
			if !partyPortableNormalizationExact(row.Values) {
				return descriptor.DeclaredFailure("parties.normalization_exact")
			}
			return emit(row)
		})
	})
	if err != nil {
		return preparedPartyImport{}, err
	}
	prepared.staged = true
	return prepared, nil
}

// walk visits the staged rows in order; the final transaction reads no bundle
// member.
func (p preparedPartyImport) walk(ctx context.Context, importContext sourceport.ImportContext, visit func(partyPortableRow) error) error {
	return incidentportability.ReadPreparedRows(ctx, importContext.Preparation, p.rows, partyRowCodec{}, visit)
}

func walkPartyMembers(ctx context.Context, members *incidentportability.BoundMembers, descriptor sourceport.Descriptor, visit func(partyPortableRow) error) error {
	err := incidentportability.WalkPath(ctx, members, partyIncidentBundlePath, func(raw map[string]any) error {
		row, valid := partyPortableRowShape(raw)
		if !valid {
			return descriptor.DeclaredFailure("parties.version_shape_exact")
		}
		return visit(row)
	})
	return partyStreamFailure(descriptor, err)
}
func partyStreamFailure(descriptor sourceport.Descriptor, err error) error {
	var malformed *incidentportability.StrictNDJSONDecodeError
	if errors.As(err, &malformed) {
		return descriptor.DeclaredFailure("parties.version_shape_exact")
	}
	return err
}

func applyPreparedPartyImportTx(
	ctx context.Context,
	tx pgx.Tx,
	prepared preparedPartyImport,
	importContext sourceport.ImportContext,
	descriptor sourceport.Descriptor,
) error {
	if !prepared.matches(importContext, descriptor) || tx == nil {
		return sourceport.ErrPreparedBinding
	}
	return prepared.walk(ctx, importContext, func(row partyPortableRow) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		args := make([]any, 0, len(row.Values)+2)
		args = append(args, row.RecordID, row.IncidentID)
		for _, value := range row.Values {
			args = append(args, value)
		}
		tag, err := tx.Exec(ctx, partyPortableInsertSQL, args...)
		if err != nil {
			return classifyPartyPortableApplyError(descriptor, err)
		}
		if tag.RowsAffected() != 1 {
			return descriptor.DeclaredFailure("parties.source_identity_admitted")
		}
		return nil
	})
}

func validatePreparedPartyImportTx(
	ctx context.Context,
	tx pgx.Tx,
	prepared preparedPartyImport,
	importContext sourceport.ImportContext,
	descriptor sourceport.Descriptor,
) error {
	if !prepared.matches(importContext, descriptor) || tx == nil {
		return sourceport.ErrPreparedBinding
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var envelopeInvalid bool
	if err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM parties party
      LEFT JOIN records record
        ON record.record_id = party.record_id
       AND record.incident_id = party.incident_id
     WHERE party.incident_id = $1
       AND (record.record_id IS NULL OR record.record_type <> 'party')
    UNION ALL
    SELECT 1
      FROM records record
      LEFT JOIN parties party
        ON party.record_id = record.record_id
       AND party.incident_id = record.incident_id
     WHERE record.incident_id = $1
       AND record.record_type = 'party'
       AND party.record_id IS NULL
)`, importContext.IncidentID).Scan(&envelopeInvalid); err != nil {
		return fmt.Errorf("validate Party bundle envelopes: %w", err)
	}
	if envelopeInvalid {
		return descriptor.DeclaredFailure("parties.envelope_type_scope")
	}

	var lifecycleInvalid bool
	lifecycleArgs := []any{importContext.IncidentID}
	for _, field := range partyFields {
		if len(field.EnumValues) > 0 {
			lifecycleArgs = append(lifecycleArgs, field.EnumValues)
		}
	}
	if err := tx.QueryRow(ctx, partyPortableLifecycleSQL, lifecycleArgs...).Scan(&lifecycleInvalid); err != nil {
		return fmt.Errorf("validate Party bundle lifecycle: %w", err)
	}
	if lifecycleInvalid {
		return descriptor.DeclaredFailure("parties.identity_lifecycle")
	}

	actualRows, err := tx.Query(ctx, partyPortableValidationSQL, importContext.IncidentID)
	if err != nil {
		return fmt.Errorf("query Party bundle source rows: %w", err)
	}
	defer actualRows.Close()
	expectedClaims := newPartyClaimInventory()
	err = prepared.walk(ctx, importContext, func(expected partyPortableRow) error {
		if !actualRows.Next() {
			if err := actualRows.Err(); err != nil {
				return fmt.Errorf("read Party bundle source rows: %w", err)
			}
			return descriptor.DeclaredFailure("parties.source_identity_admitted")
		}
		actual := partyPortableRow{Values: make([]*string, len(partyFields))}
		var active bool
		targets := make([]any, 0, len(partyFields)+3)
		targets = append(targets, &actual.RecordID, &actual.IncidentID)
		for position := range actual.Values {
			targets = append(targets, &actual.Values[position])
		}
		targets = append(targets, &active)
		if err := actualRows.Scan(targets...); err != nil {
			return fmt.Errorf("scan Party bundle source row: %w", err)
		}
		if actual.RecordID != expected.RecordID || actual.IncidentID != expected.IncidentID {
			return descriptor.DeclaredFailure("parties.source_identity_admitted")
		}
		if !partyPortableValuesEqual(actual.Values, expected.Values, true) {
			return descriptor.DeclaredFailure("parties.identity_lifecycle")
		}
		if !partyPortableNormalizationExact(actual.Values) || !partyPortableValuesEqual(actual.Values, expected.Values, false) {
			return descriptor.DeclaredFailure("parties.normalization_exact")
		}
		if active {
			for _, claim := range partyPortableClaims {
				admitted, err := policy.AdmitStored(claim.fieldKey, actual.Values[claim.position])
				if err != nil {
					return descriptor.DeclaredFailure("parties.normalization_exact")
				}
				if normalized, present := admitted.ExactMatchClaimValue(); present {
					expectedClaims.add(importContext.IncidentID, actual.RecordID, claim.keyKind, normalized)
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if actualRows.Next() {
		return descriptor.DeclaredFailure("parties.source_identity_admitted")
	}
	if err := actualRows.Err(); err != nil {
		return fmt.Errorf("read Party bundle source rows: %w", err)
	}
	actualRows.Close()
	// key_kind sorts bytewise to match partyPortableClaimFields, whatever the
	// database collation.
	claimRows, err := tx.Query(ctx, `SELECT party_record_id,key_kind,normalized_value FROM party_active_key_claims WHERE incident_id=$1 ORDER BY party_record_id,key_kind COLLATE "C",normalized_value`, importContext.IncidentID)
	if err != nil {
		return fmt.Errorf("query Party bundle claims: %w", err)
	}
	defer claimRows.Close()
	actualClaims := newPartyClaimInventory()
	for claimRows.Next() {
		var recordID uuid.UUID
		var key, value string
		if err := claimRows.Scan(&recordID, &key, &value); err != nil {
			return fmt.Errorf("scan Party bundle claim: %w", err)
		}
		actualClaims.add(importContext.IncidentID, recordID, key, value)
	}
	if err := claimRows.Err(); err != nil {
		return fmt.Errorf("read Party bundle claims: %w", err)
	}
	if expectedClaims.count != actualClaims.count || !bytes.Equal(expectedClaims.digest.Sum(nil), actualClaims.digest.Sum(nil)) {
		return descriptor.DeclaredFailure("parties.identity_lifecycle")
	}
	return nil
}

type partyClaimInventory struct {
	count  uint64
	digest hash.Hash
}

func newPartyClaimInventory() *partyClaimInventory { return &partyClaimInventory{digest: sha256.New()} }
func (i *partyClaimInventory) add(incidentID, recordID uuid.UUID, key, value string) {
	encoded, _ := json.Marshal([]string{incidentID.String(), recordID.String(), key, value})
	_, _ = i.digest.Write(encoded)
	_, _ = i.digest.Write([]byte{'\n'})
	i.count++
}

func (prepared preparedPartyImport) matches(
	importContext sourceport.ImportContext,
	descriptor sourceport.Descriptor,
) bool {
	return prepared.staged && importContext.Preparation != nil && prepared.operationID != "" &&
		prepared.operationID == importContext.OperationID &&
		prepared.incidentID != uuid.Nil &&
		prepared.incidentID == importContext.IncidentID &&
		prepared.bundleVersion == 8 &&
		prepared.bundleVersion == importContext.BundleVersion &&
		prepared.contractMajor == sourceport.ContractMajor &&
		prepared.contractMajor == descriptor.ContractMajor
}

func canonicalPartyPortableUUID(value any) (uuid.UUID, bool) {
	raw, ok := value.(string)
	if !ok {
		return uuid.UUID{}, false
	}
	parsed, err := uuid.Parse(raw)
	return parsed, err == nil && parsed.String() == raw
}

// partyPortableRowShape admits the exact member set: a canonical identity,
// a string for every required field, and a string or null for every optional
// one. Values are checked against the registry in later passes.
func partyPortableRowShape(raw map[string]any) (partyPortableRow, bool) {
	if len(raw) != len(partyIncidentBundleMembers) {
		return partyPortableRow{}, false
	}
	for _, member := range partyIncidentBundleMembers {
		if _, present := raw[member]; !present {
			return partyPortableRow{}, false
		}
	}
	recordID, recordAdmitted := canonicalPartyPortableUUID(raw["record_id"])
	incidentID, incidentAdmitted := canonicalPartyPortableUUID(raw["incident_id"])
	if !recordAdmitted || !incidentAdmitted {
		return partyPortableRow{}, false
	}
	row := partyPortableRow{RecordID: recordID, IncidentID: incidentID, Values: make([]*string, len(partyFields))}
	for position, field := range partyFields {
		value, admitted := nullablePartyPortableString(raw[field.SourceColumn])
		if !admitted || (field.Required && value == nil) {
			return partyPortableRow{}, false
		}
		row.Values[position] = value
	}
	return row, true
}

func nullablePartyPortableString(value any) (*string, bool) {
	if value == nil {
		return nil, true
	}
	text, ok := value.(string)
	if !ok {
		return nil, false
	}
	return &text, true
}

// partyPortableLifecycleAdmitted is the identity_lifecycle check on one row:
// every required field is non-empty and every enum field holds one of its
// registry values.
func partyPortableLifecycleAdmitted(values []*string) bool {
	for position, field := range partyFields {
		value := values[position]
		if field.Required && (value == nil || *value == "") {
			return false
		}
		if len(field.EnumValues) > 0 && value != nil && !slices.Contains(field.EnumValues, *value) {
			return false
		}
	}
	return true
}

// partyPortableNormalizationExact reports whether every value is already in
// the form admission stores, so an import never rewrites history.
func partyPortableNormalizationExact(values []*string) bool {
	for position, field := range partyFields {
		if !policy.IsStoredExact(field.FieldKey, values[position]) {
			return false
		}
	}
	return true
}

// partyPortableValuesEqual compares the enum fields when enumOnly is set, and
// every field otherwise.
func partyPortableValuesEqual(left, right []*string, enumOnly bool) bool {
	for position, field := range partyFields {
		if enumOnly && len(field.EnumValues) == 0 {
			continue
		}
		if !optionalPartyStringEqual(left[position], right[position]) {
			return false
		}
	}
	return true
}

func optionalPartyStringEqual(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func classifyPartyPortableApplyError(descriptor sourceport.Descriptor, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return fmt.Errorf("insert Party bundle row: %w", err)
	}
	switch postgresError.ConstraintName {
	case "parties_pkey":
		return descriptor.DeclaredFailure("parties.source_identity_admitted")
	case "party_active_key_claims_pkey", "party_active_key_claims_record_key_unique":
		return descriptor.DeclaredFailure("parties.identity_lifecycle")
	case "parties_record_envelope_fkey", "parties_incident_id_fkey":
		return descriptor.DeclaredFailure("parties.envelope_type_scope")
	default:
		if postgresError.Code == "23514" || postgresError.Code == "23502" {
			return descriptor.DeclaredFailure("parties.identity_lifecycle")
		}
		return fmt.Errorf("insert Party bundle row: %w", err)
	}
}
