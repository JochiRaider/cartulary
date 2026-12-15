package networkflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/google/uuid"
)

// errPortableNetworkFlow rejects a bundle's Network Flow content. It is the
// participant's payload verdict in the Incident Bundles rejection vocabulary.
var errPortableNetworkFlow = fmt.Errorf("network flow portable state is invalid: %w", incidentbundles.ErrPortabilityPayload)

// errPortableImportPlan reports that the final import transaction found its
// own prepared plan, or the new incident's Network Flow state, inconsistent:
// a server fault, never a verdict on the bundle.
var errPortableImportPlan = errors.New("network flow portable import plan is inconsistent")

// preparedNetworkFlow is preparation-only state. It holds the admitted bundle
// members; the final transaction receives only a portableImportPlan.
type preparedNetworkFlow struct {
	incidentID   uuid.UUID
	operationID  string
	actorID      uuid.UUID
	actors       sourceport.ActorCatalog
	members      *incidentportability.BoundMembers
	tables       map[string]tableRecord
	counts       map[string]int64
	limits       EffectiveLimits
	graphs       []preparedPortableGraph
	preparation  incidentbundles.PreparationMembers
	observations incidentportability.PreparedRowStream
	diagnostics  incidentportability.PreparedRowStream
	bindings     incidentportability.PreparedRowStream
}

type preparedPortableGraph struct {
	declaration graphViewDeclaration
	members     *incidentportability.BoundMembers
	path        string
}

// walkPortable reads one admitted member in a single pass: one hash, one
// strict scan and one typed decode per line (incidentportability.WalkTyped).
func walkPortable[T any](ctx context.Context, members incidentportability.MemberReader, path, required, nullable string, visit func(T) error) error {
	shape := incidentportability.RecordShape{Required: strings.Fields(required), Nullable: strings.Fields(nullable)}
	err := incidentportability.WalkTyped(ctx, members, portabilityMemberPrefix+path, shape, func(value *T, line []byte) error {
		// A typed round trip must preserve every nested member. Unknown nested
		// fields and omitted required struct fields cannot disappear on import.
		closed, err := json.Marshal(*value)
		if err != nil || !canonicalEqual(json.RawMessage(line), json.RawMessage(closed)) {
			return fmt.Errorf("%s nested record shape: %w", path, errPortableNetworkFlow)
		}
		if err := visit(*value); err != nil {
			return fmt.Errorf("%s record admission: %w", path, err)
		}
		return nil
	})
	var shapeErr *incidentportability.RecordShapeError
	if errors.As(err, &shapeErr) {
		return fmt.Errorf("%s record shape: %w", path, errPortableNetworkFlow)
	}
	return err
}
func validPortableTime(value time.Time) bool {
	return value.Year() >= 1 && value.Year() <= 9999 && value.Location() == time.UTC && value.Nanosecond()%1000 == 0
}
func (p *preparedNetworkFlow) actor(id uuid.UUID) bool {
	_, ok := p.actors.Lookup(id.String())
	return id != uuid.Nil && ok
}

func prepareNetworkFlow(ctx context.Context, invocation incidentbundles.ImportInvocation, limits EffectiveLimits) (*preparedNetworkFlow, error) {
	if invocation.ProfileID != ProfileID || invocation.ContractMajor != contractMajor || invocation.StateVersion != 7 || invocation.ContentSchemaID != portabilityContentSchema || invocation.ClaimState != incidentbundles.ClaimStateClaimed || invocation.IncidentID == uuid.Nil || invocation.ActorUserID == uuid.Nil || invocation.OperationID == "" {
		return nil, errPortableNetworkFlow
	}
	dependencies, ok := invocation.Dependencies.(interface {
		CommittedSources() committedPortabilitySources
		IndicatorReferences() portableIndicatorReferences
	})
	if !ok || invocation.Dependencies.IncidentScope() != invocation.IncidentID {
		return nil, incidentbundles.ErrPortabilityUnavailable
	}
	paths := make([]string, 0, len(portabilityFamilyPaths))
	for _, path := range portabilityFamilyPaths {
		paths = append(paths, portabilityMemberPrefix+path)
	}
	if invocation.Members == nil || len(invocation.Members.Members()) != len(paths) {
		return nil, errPortableNetworkFlow
	}
	if invocation.PreparationMembers == nil {
		return nil, incidentbundles.ErrPortabilityUnavailable
	}
	members, err := incidentportability.BindMembers(invocation.Members, paths)
	if err != nil {
		return nil, err
	}
	p := &preparedNetworkFlow{incidentID: invocation.IncidentID, operationID: invocation.OperationID, actorID: invocation.ActorUserID, actors: invocation.Actors, members: members, tables: map[string]tableRecord{}, counts: map[string]int64{"tables": 0, "observations": 0, "diagnostics": 0, "indicator_bindings": 0, "graph_views": 0}, limits: limits, preparation: invocation.PreparationMembers}
	previous := ""
	var active int64
	sourceIDs := map[uuid.UUID]bool{}
	names := map[string]bool{}
	err = walkPortable(ctx, members, "tables.ndjson", portableTableMembers, "deleted_at", func(v portableTable) error {
		if v.TableID <= previous || int64(len(p.tables)) >= limits.MaxRetainedTablesPerIncident || !p.actor(v.CreatedByUserID) || v.IncidentID != p.incidentID {
			return errPortableNetworkFlow
		}
		previous = v.TableID
		table := v.retained()
		name, nameErr := normalizeExplicitDisplayName(table.DisplayName)
		profile, known := mappingSourceProfile(table.SourceProfileID)
		if nameErr != nil || name != table.DisplayName || !known || profile.ParserProfileID != table.ParserProfileID || !linkTableIDPattern.MatchString(table.TableID) || table.TableVersion < 1 || table.CommittedSourceID == uuid.Nil || sourceIDs[table.CommittedSourceID] || !validLowerSHA256(table.SourceInterpretationSHA256) || !validLowerSHA256(table.SourceContentSHA256) || !validLowerSHA256(table.MappingFingerprint) || table.RowCountAccepted < 1 || table.RowCountAccepted > limits.MaxAcceptedRowsPerTable || table.RowCountRejected < 0 || table.RowCountRejected > limits.MaxRowsPerCSV-table.RowCountAccepted || table.SourceRawCellScalarLimit < 1 || table.SourceRawCellScalarLimit > 16384 || utf8.RuneCountInString(table.SourceFilenameDisplay) > 256 || !validPortableTime(table.CreatedAt) || !validPortableTime(table.UpdatedAt) || table.UpdatedAt.Before(table.CreatedAt) {
			return errPortableNetworkFlow
		}
		switch table.TableStatus {
		case tableStatusActive:
			active++
			if table.DeletedAt != nil || active > limits.MaxActiveTablesPerIncident || names[table.DisplayName] {
				return errPortableNetworkFlow
			}
			names[table.DisplayName] = true
		case "soft_deleted":
			if table.DeletedAt == nil || !validPortableTime(*table.DeletedAt) || table.DeletedAt.Before(table.CreatedAt) || table.DeletedAt.After(table.UpdatedAt) {
				return errPortableNetworkFlow
			}
		default:
			return errPortableNetworkFlow
		}
		source, err := dependencies.CommittedSources().ReadSource(ctx, table.CommittedSourceID)
		if err != nil {
			return err
		}
		if source.IncidentID != p.incidentID || source.ContentSHA256 != table.SourceContentSHA256 || source.MappingFingerprint != table.MappingFingerprint || source.TargetKind != targetKindNetworkFlowTable || source.ExtensionProfileID != ProfileID || source.SourceFileKind != "csv" {
			return errPortableNetworkFlow
		}
		var envelope struct {
			OwnerMapping         json.RawMessage `json:"owner_mapping"`
			OwnerMappingSchemaID string          `json:"owner_mapping_schema_id"`
		}
		if json.Unmarshal(source.ApprovedMapping, &envelope) != nil || envelope.OwnerMappingSchemaID != importMappingSchemaID {
			return errPortableNetworkFlow
		}
		interpretationLimits := limits
		interpretationLimits.MaxRawCellScalarLength = table.SourceRawCellScalarLimit
		mapping, err := decodeApprovedMapping(envelope.OwnerMapping, interpretationLimits)
		if err != nil {
			return err
		}
		fingerprint, err := mappingFingerprint(mapping, source.ContentSHA256)
		if err != nil || fingerprint != table.MappingFingerprint || mapping.SourceProfileID != table.SourceProfileID || mapping.ParserProfileID != table.ParserProfileID {
			return errPortableNetworkFlow
		}
		sourceIDs[table.CommittedSourceID] = true
		table.UnmappedColumns = unmappedColumnsForMapping(mapping)
		table.DirectionEvidenceInputs = directionEvidenceInputsForMapping(mapping)
		if derivation, ok := sourceProfileDerivation(table.SourceProfileID); !ok || !table.DirectionEvidenceInputs.validFor(derivation) {
			return errPortableNetworkFlow
		}
		p.tables[table.TableID] = table
		p.counts["tables"]++
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(p.tables) == 0 {
		return nil, errPortableNetworkFlow
	}
	// Each validating walk stages its write-ready rows as it admits them
	// (Core 01 REQ-01-641), so no family is read again to stage it.
	p.diagnostics, err = incidentportability.StagePreparedRows(ctx, p.preparation, preparedDiagnosticsPath, diagnosticCodec{incidentID: p.incidentID}, func(emit func(portableDiagnostic) error) error {
		return p.validateDiagnostics(ctx, emit)
	})
	if err != nil {
		return nil, err
	}
	p.observations, err = incidentportability.StagePreparedRows(ctx, p.preparation, preparedObservationsPath, observationCodec{}, func(emit func(flowRow) error) error {
		return p.verifyCommittedObservations(ctx, dependencies.CommittedSources(), emit)
	})
	if err != nil {
		return nil, err
	}
	p.bindings, err = incidentportability.StagePreparedRows(ctx, p.preparation, preparedBindingsPath, bindingCodec{}, func(emit func(preparedBinding) error) error {
		return p.validateBindings(ctx, dependencies.IndicatorReferences(), emit)
	})
	if err != nil {
		return nil, err
	}
	if p.diagnostics.Rows != p.counts["diagnostics"] || p.observations.Rows != p.counts["observations"] || p.bindings.Rows != p.counts["indicator_bindings"] {
		return nil, fmt.Errorf("prepared family counts: %w", errPortableNetworkFlow)
	}
	if err := p.prepareGraphs(ctx, invocation.PreparationMembers); err != nil {
		return nil, err
	}
	return p, nil
}

func comparePortableRows(a, b flowRow) int {
	if value := strings.Compare(a.NetworkFlowTableID, b.NetworkFlowTableID); value != 0 {
		return value
	}
	if a.SourceRowNumber < b.SourceRowNumber {
		return -1
	}
	if a.SourceRowNumber > b.SourceRowNumber {
		return 1
	}
	return 0
}

func (p *preparedNetworkFlow) validateObservation(row flowRow, table tableRecord) error {
	if row.IncidentID != p.incidentID || row.MappingFingerprint != table.MappingFingerprint || !p.actor(row.CreatedByUserID) || !validPortableTime(row.CreatedAt) || !row.CreatedAt.Equal(table.CreatedAt) || !validLowerSHA256(row.SourceRowDigestSHA256) || !validLowerSHA256(row.NormalizedRowDigestSHA256) || row.RowID != rowID(row.IncidentID, row.NetworkFlowTableID, row.SourceRowNumber, row.SourceRowDigestSHA256, row.NormalizedRowDigestSHA256) || !validPortableTime(row.FlowStartUTC) || !validPortableTime(row.FlowEndUTC) || row.FlowEndUTC.Before(row.FlowStartUTC) || row.IPProtocol < 0 || row.IPProtocol > 255 {
		return fmt.Errorf("observation metadata: %w", errPortableNetworkFlow)
	}
	derivation, ok := sourceProfileDerivation(table.SourceProfileID)
	if !ok {
		return errPortableNetworkFlow
	}
	evidence, err := table.DirectionEvidenceInputs.storedFrom(derivation, row.DirectionEvidence)
	if err != nil {
		return err
	}
	if err := validateStoredDirection(flowEndpoint{row.EndpointAIP, row.EndpointAPort}, flowEndpoint{row.EndpointBIP, row.EndpointBPort}, row.Direction, evidence, derivation, len(table.DirectionEvidenceInputs)); err != nil {
		return err
	}
	for _, port := range []*int32{row.EndpointAPort, row.EndpointBPort} {
		if port != nil && (*port < 0 || *port > 65535) {
			return errPortableNetworkFlow
		}
	}
	for _, value := range []string{row.BytesCount, row.PacketsCount} {
		if !unsignedDecimalRE.MatchString(value) || len(value) > 20 || (len(value) == 20 && value > "18446744073709551615") {
			return errPortableNetworkFlow
		}
	}
	var retained retainedRawValues
	if json.Unmarshal(row.UnmappedRaw, &retained) != nil || retained == nil {
		return errPortableNetworkFlow
	}
	retainedCanonical, err := canonicalJSON(retained)
	if err != nil {
		return errPortableNetworkFlow
	}
	values := rowResource(row)
	values[fieldDirectionEvidence] = row.DirectionEvidence
	values[fieldEndpointAIP] = row.EndpointAIP
	values[fieldEndpointBIP] = row.EndpointBIP
	values[fieldEndpointAPort] = nullableInt32Value(row.EndpointAPort)
	values[fieldEndpointBPort] = nullableInt32Value(row.EndpointBPort)
	values[fieldObservationSourceRef] = nil
	digest, err := normalizedRowDigest(new(bytes.Buffer), row.MappingFingerprint, values, canonicalBytes(retainedCanonical))
	if err != nil || digest != row.NormalizedRowDigestSHA256 {
		return fmt.Errorf("normalized observation digest: %w", errPortableNetworkFlow)
	}
	want := map[string]any{"committed_source_id": table.CommittedSourceID.String(), "source_content_sha256": table.SourceContentSHA256, "source_profile_id": table.SourceProfileID, "parser_profile_id": table.ParserProfileID, "mapping_fingerprint": table.MappingFingerprint, "source_row_number": row.SourceRowNumber, "source_row_digest_sha256": row.SourceRowDigestSHA256}
	if !canonicalEqual(row.ObservationSourceRef, want) {
		return fmt.Errorf("observation source reference: %w", errPortableNetworkFlow)
	}
	return nil
}

func (p *preparedNetworkFlow) validateDiagnostics(ctx context.Context, emit func(portableDiagnostic) error) error {
	previous := ""
	counts := map[string]int64{}
	rejected := map[string]int64{}
	current := ""
	var ordinals []byte
	err := walkPortable(ctx, p.members, "diagnostics.ndjson", portableDiagnosticMembers, "", func(v portableDiagnostic) error {
		table, ok := p.tables[v.TableID]
		key := v.TableID + "\x00" + v.Diagnostic.DiagnosticID
		if !ok || v.IncidentID != p.incidentID || key <= previous || !validPortableTime(v.CreatedAt) || !v.CreatedAt.Equal(table.CreatedAt) || validateDiagnostic(v.Diagnostic, table.SourceContentSHA256, table.MappingFingerprint) != nil {
			return errPortableNetworkFlow
		}
		if current != v.TableID {
			current = v.TableID
			ordinals = make([]byte, (p.limits.MaxRowsPerCSV+9)/8)
		}
		n := v.Diagnostic.SourceRowNumber
		if n < 2 || n > p.limits.MaxRowsPerCSV+1 {
			return errPortableNetworkFlow
		}
		i, mask := n/8, byte(1<<uint(n%8))
		if ordinals[i]&mask == 0 {
			rejected[v.TableID]++
			ordinals[i] |= mask
		}
		previous = key
		counts[v.TableID]++
		if counts[v.TableID] > p.limits.MaxRejectedRowDiagnostics {
			return incidentbundles.ErrPortabilityLimit
		}
		p.counts["diagnostics"]++
		return emit(v)
	})
	if err != nil {
		return err
	}
	for id, t := range p.tables {
		if rejected[id] > t.RowCountRejected || (!t.DiagnosticsTruncated && rejected[id] != t.RowCountRejected) {
			return errPortableNetworkFlow
		}
	}
	return nil
}
func (p *preparedNetworkFlow) validateBindings(ctx context.Context, indicators portableIndicatorReferences, emit func(preparedBinding) error) error {
	previous := ""
	return walkPortable(ctx, p.members, "indicator_bindings.ndjson", portableBindingMembers, "", func(v portableBinding) error {
		if v.IncidentID != p.incidentID || v.BindingID <= previous || !linkBindingIDPattern.MatchString(v.BindingID) || !p.actor(v.CreatedByUserID) || !validPortableTime(v.CreatedAt) || !validBindingSelectorKind(v.SelectorKind) || len(v.SourceRowRefs) == 0 || int64(len(v.SourceRowRefs)) > p.limits.MaxBindingSourceRowRefs || v.SourceRowRefsTotalCount < int64(len(v.SourceRowRefs)) || v.SourceRowRefsTruncated != (v.SourceRowRefsTotalCount > int64(len(v.SourceRowRefs))) {
			return errPortableNetworkFlow
		}
		if v.SelectorKind == "row_field_value" && (len(v.SourceRowRefs) != 1 || v.SourceRowRefsTruncated) || v.SelectorKind == "row_refs" && v.SourceRowRefsTruncated {
			return errPortableNetworkFlow
		}
		target, err := indicators.FindIndicator(ctx, v.IndicatorID)
		if err != nil {
			return err
		}
		if target.IncidentID != p.incidentID || validateIndicatorTargetLogical(target, v.CandidateValue, v.IndicatorType) != nil {
			return errPortableNetworkFlow
		}
		wanted := map[string]networkFlowRowRef{}
		for _, ref := range v.SourceRowRefs {
			if !validLinkRowRef(ref) {
				return errPortableNetworkFlow
			}
			if _, exists := wanted[ref.NetworkFlowRowID]; exists {
				return errPortableNetworkFlow
			}
			wanted[ref.NetworkFlowRowID] = ref
		}
		err = walkPortable(ctx, p.members, "observations.ndjson", portableObservationMembers, portableObservationNullable, func(row portableObservation) error {
			ref, exists := wanted[row.RowID]
			if !exists {
				return nil
			}
			if row.NetworkFlowTableID != ref.NetworkFlowTableID || row.SourceRowNumber != ref.SourceRowNumber || row.MappingFingerprint != ref.MappingFingerprint || (row.EndpointAIP != v.CandidateValue && row.EndpointBIP != v.CandidateValue) {
				return errPortableNetworkFlow
			}
			delete(wanted, row.RowID)
			return nil
		})
		if err != nil {
			return err
		}
		if len(wanted) != 0 {
			return errPortableNetworkFlow
		}
		previous = v.BindingID
		p.counts["indicator_bindings"]++
		refs, err := json.Marshal(v.SourceRowRefs)
		if err != nil {
			return err
		}
		return emit(preparedBinding{BindingID: v.BindingID, IndicatorID: v.IndicatorID, IndicatorType: v.IndicatorType, CandidateValue: v.CandidateValue,
			SelectorKind: v.SelectorKind, SourceRowRefs: refs, SourceRowIDs: bindingSourceRowIDs(v.SourceRowRefs), Truncated: v.SourceRowRefsTruncated,
			TotalCount: v.SourceRowRefsTotalCount, CreatedAt: v.CreatedAt, HistoricalActor: v.CreatedByUserID})
	})
}
