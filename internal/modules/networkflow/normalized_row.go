package networkflow

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// normalizedRow is the write input from record normalization. Storage identity,
// import attribution and observation provenance cannot be supplied through it.
type normalizedRow struct {
	Direction flowDirection
	// Evidence is the row's stored part of its direction evidence; the
	// table's inputs complete it (row_storage.go).
	Evidence                  storedDirectionEvidence
	SourceRowNumber           int64
	SourceRowDigestSHA256     string
	NormalizedRowDigestSHA256 string
	FlowStartUTC              time.Time
	FlowEndUTC                time.Time
	EndpointAIP               string
	EndpointBIP               string
	EndpointAPort             *int32
	EndpointBPort             *int32
	IPProtocol                int32
	BytesCount                string
	PacketsCount              string
	ExporterID                *string
	InputInterface            *string
	OutputInterface           *string
	TCPFlags                  *int32
	ApplicationLabel          *string
	// UnmappedValues is the row's stored unmapped form: its non-empty
	// unmapped values keyed by source column ordinal (unmapped_storage.go).
	UnmappedValues json.RawMessage
	// normalizedDerivationID is set only by validateRecord, which derives
	// Direction and Evidence together from the same endpoints with this
	// derivation. persistedRow then checks the derivation against the table's
	// profile instead of re-deriving the direction it already derived; the
	// row CHECK still validates the stored evidence. Rows from any other
	// producer leave it empty and are fully re-validated.
	normalizedDerivationID string
}

var errInvalidImportContext = errors.New("invalid network flow import context")
var errInvalidNormalizedRow = errors.New("invalid normalized network flow row")

type rowImportContext struct {
	incidentID, actorUserID, committedSourceID           uuid.UUID
	sourceSHA, fingerprint, sourceProfile, parserProfile string
	// derivation and evidenceInputs are the table's endpoint derivation and
	// direction-evidence inputs, which every row's stored evidence completes;
	// unmapped is the table's retained unmapped columns, which every row's
	// stored values name.
	derivation     string
	evidenceInputs directionEvidenceInputs
	unmapped       unmappedColumns
	createdAt      time.Time
}

// Validate before any table write. Only Imports supplies this context in product
// code; the borrowed transaction remains under its commit/rollback authority.
func validatedRowImportContext(params createTableParams) (rowImportContext, error) {
	profile, knownProfile := mappingSourceProfile(params.SourceProfileID)
	derivation, knownDerivation := sourceProfileDerivation(params.SourceProfileID)
	now := params.Now.UTC()
	if params.IncidentID == uuid.Nil || params.ActorUserID == uuid.Nil || params.ImportSessionID == uuid.Nil || params.ImportUnitID == uuid.Nil || params.CommittedSourceID == uuid.Nil ||
		params.ImportRows == nil || params.SourceRawCellScalarLimit < 1 || params.SourceRawCellScalarLimit > 16384 ||
		!validLowerSHA256(params.SourceContentSHA256) || !validLowerSHA256(params.MappingFingerprint) ||
		!validLowerSHA256(params.SourceFilenameDigest) || !safeKeyIDPattern.MatchString(params.SourceFilenameDigestKeyID) ||
		!knownProfile || profile.ConformanceStatus != "required_v1" || params.ParserProfileID == "" || params.ParserProfileID != profile.ParserProfileID ||
		!knownDerivation || !params.DirectionEvidenceInputs.validFor(derivation) ||
		params.Now.IsZero() || now.Year() < 1 || now.Year() > 9999 {
		return rowImportContext{}, errInvalidImportContext
	}
	return rowImportContext{
		incidentID: params.IncidentID, actorUserID: params.ActorUserID,
		committedSourceID: params.CommittedSourceID,
		sourceSHA:         params.SourceContentSHA256, fingerprint: params.MappingFingerprint,
		sourceProfile: params.SourceProfileID, parserProfile: params.ParserProfileID,
		derivation: derivation, evidenceInputs: params.DirectionEvidenceInputs,
		unmapped: params.UnmappedColumns, createdAt: now,
	}, nil
}

func (context rowImportContext) persistedRow(tableID string, source normalizedRow) (flowRow, error) {
	if len(tableID) != 36 || !strings.HasPrefix(tableID, "nft_") || strings.ToLower(tableID) != tableID {
		return flowRow{}, errInvalidImportContext
	}
	if _, err := hex.DecodeString(tableID[4:]); err != nil {
		return flowRow{}, errInvalidImportContext
	}
	if source.SourceRowNumber < 1 || !validLowerSHA256(source.SourceRowDigestSHA256) || !validLowerSHA256(source.NormalizedRowDigestSHA256) {
		return flowRow{}, errInvalidNormalizedRow
	}
	a, b := flowEndpoint{source.EndpointAIP, source.EndpointAPort}, flowEndpoint{source.EndpointBIP, source.EndpointBPort}
	if source.normalizedDerivationID != "" {
		if context.derivation == "" || context.derivation != source.normalizedDerivationID || !canonicalEndpointsValid(a, b) || !source.Direction.valid() ||
			len(source.Evidence.InputValueDigests) != 64*len(context.evidenceInputs) {
			return flowRow{}, errInvalidNormalizedRow
		}
	} else if err := validateStoredDirection(a, b, source.Direction, source.Evidence, context.derivation, len(context.evidenceInputs)); err != nil {
		return flowRow{}, err
	}
	// validateRecord's stored values come from the record plan's encoder for
	// the table's columns, so only their shape is checked; any other
	// producer's values are checked against the columns as every read is.
	if source.normalizedDerivationID != "" {
		if !storedValuesObject(source.UnmappedValues) {
			return flowRow{}, fmt.Errorf("%w: unmapped values", errInvalidNormalizedRow)
		}
	} else if _, err := context.unmapped.storedValues(source.UnmappedValues); err != nil {
		return flowRow{}, fmt.Errorf("%w: unmapped values: %w", errInvalidNormalizedRow, err)
	}
	return flowRow{
		RowID:              rowID(context.incidentID, tableID, source.SourceRowNumber, source.SourceRowDigestSHA256, source.NormalizedRowDigestSHA256),
		NetworkFlowTableID: tableID, IncidentID: context.incidentID,
		SourceRowNumber:           source.SourceRowNumber,
		SourceRowDigestSHA256:     source.SourceRowDigestSHA256,
		NormalizedRowDigestSHA256: source.NormalizedRowDigestSHA256,
		MappingFingerprint:        context.fingerprint,
		Direction:                 source.Direction, Evidence: source.Evidence,
		FlowStartUTC: source.FlowStartUTC, FlowEndUTC: source.FlowEndUTC,
		EndpointAIP: source.EndpointAIP, EndpointBIP: source.EndpointBIP,
		EndpointAPort: source.EndpointAPort, EndpointBPort: source.EndpointBPort, IPProtocol: source.IPProtocol,
		BytesCount: source.BytesCount, PacketsCount: source.PacketsCount,
		ExporterID: source.ExporterID, InputInterface: source.InputInterface, OutputInterface: source.OutputInterface,
		TCPFlags: source.TCPFlags, ApplicationLabel: source.ApplicationLabel,
		UnmappedValues: append(json.RawMessage(nil), source.UnmappedValues...),
		CreatedAt:      context.createdAt, CreatedByUserID: context.actorUserID,
	}, nil
}
