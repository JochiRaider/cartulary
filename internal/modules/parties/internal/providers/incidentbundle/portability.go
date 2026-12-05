package incidentbundle

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

const partyIncidentBundlePath = "data/parties.ndjson"

// partyFields is the generated Party registry in registry order. The bundle
// members, the staged row, each invariant check and the column list of every
// statement in portability_statements.go derive from it. TestPartyPortableStatementsFollowRegistry
// pins the statements to it, and TestPartyPortableMembersFollowContract pins
// the members to cartulary.incident_bundle.parties.row.v1.
var partyFields = policy.Fields()

// partyIncidentBundleMembers are the record identity followed by one member
// per registry field, named by its source column, in registry order.
var partyIncidentBundleMembers = append([]string{"record_id", "incident_id"}, policy.SourceColumns()...)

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

// preparedPartyImport is the admitted, staged row stream. The source port binds
// it to its operation, incident, actor, bundle version and contract major, and
// admits only the declared bundle versions, so it holds only what the port does
// not: the staged rows and whether staging finished.
type preparedPartyImport struct {
	rows   incidentportability.PreparedRowStream
	staged bool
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

// walk visits the staged rows in order; the final transaction reads no bundle
// member.
func (p preparedPartyImport) walk(ctx context.Context, importContext sourceport.ImportContext, visit func(partyPortableRow) error) error {
	return incidentportability.ReadPreparedRows(ctx, importContext.Preparation, p.rows, partyRowCodec{}, visit)
}

// matches reports whether the prepared rows are staged and the import context
// still carries the preparation store they were staged in.
func (prepared preparedPartyImport) matches(importContext sourceport.ImportContext) bool {
	return prepared.staged && importContext.Preparation != nil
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
	fields, err := policy.ReadStoredSource(raw)
	if err != nil {
		return partyPortableRow{}, false
	}
	row := partyPortableRow{RecordID: recordID, IncidentID: incidentID, Values: make([]*string, len(fields))}
	for position, field := range fields {
		if field.Field.Required && field.Text == nil {
			return partyPortableRow{}, false
		}
		row.Values[position] = field.Text
	}
	return row, true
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
