package incidentbundle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/indicators/internal/identity"
	indicatororigin "github.com/JochiRaider/cartulary/internal/modules/indicators/internal/origin"
)

func exportFiles(evaluate identity.Evaluator, ctx context.Context, input sourceport.ExportContext) error {
	if err := exportSourceMember(ctx, input, indicatorsBundlePath, func(ctx context.Context, input sourceport.ExportContext, after *uuid.UUID) ([]portableIndicatorRow, error) {
		return loadPortableIndicatorsPage(ctx, evaluate, input, after)
	}, func(row portableIndicatorRow) uuid.UUID { return row.RecordID }, encodePortableIndicators); err != nil {
		return err
	}
	if err := exportSourceMember(ctx, input, observationsBundlePath, func(ctx context.Context, input sourceport.ExportContext, after *uuid.UUID) ([]portableObservationRow, error) {
		return loadPortableObservationsPage(ctx, evaluate, input, after)
	}, func(row portableObservationRow) uuid.UUID { return row.ObservationID }, encodePortableObservations); err != nil {
		return err
	}
	if err := exportSourceMember(ctx, input, intervalsBundlePath, loadPortableIntervalsPage, func(row portableIntervalRow) uuid.UUID { return row.IntervalID }, encodePortableIntervals); err != nil {
		return err
	}
	return nil
}

func loadPortableIndicatorsPage(
	ctx context.Context,
	evaluate identity.Evaluator,
	exportContext sourceport.ExportContext,
	after *uuid.UUID) ([]portableIndicatorRow, error) {
	rows, err := exportContext.Query.Query(ctx, `
SELECT indicator.record_id, indicator.incident_id, indicator.indicator_type,
       indicator.value_kind, indicator.display_value, indicator.normalized_value,
       indicator.dedupe_key, indicator.defanged_value, indicator.hash_algorithm,
       indicator.hash_value, indicator.stix_pattern, envelope.row_version,
       envelope.created_at, envelope.updated_at, envelope.created_by_user_id,
       envelope.updated_by_user_id, envelope.deleted_at,
       envelope.deleted_by_user_id
  FROM indicators AS indicator
  JOIN records AS envelope
    ON envelope.record_id = indicator.record_id
   AND envelope.incident_id = indicator.incident_id
   AND envelope.record_type = 'indicator'
 WHERE indicator.incident_id = $1
 AND ($2::uuid IS NULL OR indicator.record_id > $2)
 ORDER BY indicator.record_id
 LIMIT 128
`, exportContext.IncidentID, after)
	if err != nil {
		return nil, errors.New("indicator portability export query failed")
	}
	defer rows.Close()
	result := make([]portableIndicatorRow, 0)
	for rows.Next() {
		var row portableIndicatorRow
		var normalized, defanged, hashAlgorithm, hashValue, stix pgtype.Text
		var deletedAt pgtype.Timestamptz
		var deletedBy pgtype.UUID
		if err := rows.Scan(
			&row.RecordID, &row.IncidentID, &row.IndicatorType, &row.ValueKind,
			&row.DisplayValue, &normalized, &row.DedupeKey, &defanged,
			&hashAlgorithm, &hashValue, &stix, &row.RowVersion, &row.CreatedAt,
			&row.UpdatedAt, &row.RuntimeCreatedByID, &row.RuntimeUpdatedByID,
			&deletedAt, &deletedBy,
		); err != nil {
			return nil, errors.New("indicator portability export scan failed")
		}
		row.NormalizedValue = textFromPG(normalized)
		row.DefangedValue = textFromPG(defanged)
		row.HashAlgorithm = textFromPG(hashAlgorithm)
		row.HashValue = textFromPG(hashValue)
		row.STIXPattern = textFromPG(stix)
		row.DeletedAt = timeFromPG(deletedAt)
		row.RuntimeDeletedByID = uuidFromPG(deletedBy)
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New("indicator portability export iteration failed")
	}
	rows.Close()
	// The evaluator may query the same guarded transaction. Finish the source
	// query before entering another owner; pgx permits only one live result set.
	for _, row := range result {
		if evaluate == nil {
			break
		}
		if err := validatePortableIndicatorForExport(evaluate, row, exportContext.IncidentID); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func loadPortableObservationsPage(
	ctx context.Context,
	evaluate identity.Evaluator,
	exportContext sourceport.ExportContext,
	after *uuid.UUID) ([]portableObservationRow, error) {
	rows, err := exportContext.Query.Query(ctx, `
SELECT indicator_observation_id, incident_id, source_record_id, source_field_key,
       origin_kind, origin_locator, observed_text, parsed_indicator_type,
       normalized_candidate, resolution_status, resolved_indicator_record_id,
       row_version, created_by_user_id, created_at, resolved_by_user_id,
       resolved_at, resolution_method, deleted_at, deleted_by_user_id
  FROM indicator_observations
 WHERE incident_id = $1
 AND ($2::uuid IS NULL OR indicator_observation_id > $2)
 ORDER BY indicator_observation_id
 LIMIT 128
`, exportContext.IncidentID, after)
	if err != nil {
		return nil, errors.New("indicator observation portability export query failed")
	}
	defer rows.Close()
	result := make([]portableObservationRow, 0)
	for rows.Next() {
		var row portableObservationRow
		var originText string
		var parsedType, normalizedCandidate, resolutionMethod pgtype.Text
		var resolvedIndicator, resolvedBy, deletedBy pgtype.UUID
		var resolvedAt, deletedAt pgtype.Timestamptz
		if err := rows.Scan(
			&row.ObservationID, &row.IncidentID, &row.SourceRecordID,
			&row.SourceFieldKey, &originText, &row.OriginLocator, &row.ObservedText,
			&parsedType, &normalizedCandidate, &row.ResolutionStatus,
			&resolvedIndicator, &row.RowVersion, &row.RuntimeCreatedByID,
			&row.CreatedAt, &resolvedBy, &resolvedAt, &resolutionMethod,
			&deletedAt, &deletedBy,
		); err != nil {
			return nil, errors.New("indicator observation portability export scan failed")
		}
		origin, err := indicatororigin.Parse(originText)
		if err != nil {
			return nil, errors.New("indicator observation portability export origin is invalid")
		}
		row.OriginKind = origin
		row.ParsedIndicatorType = textFromPG(parsedType)
		row.NormalizedCandidate = textFromPG(normalizedCandidate)
		row.ResolvedIndicatorID = uuidFromPG(resolvedIndicator)
		row.RuntimeResolvedByID = uuidFromPG(resolvedBy)
		row.ResolvedAt = timeFromPG(resolvedAt)
		row.ResolutionMethod = textFromPG(resolutionMethod)
		row.DeletedAt = timeFromPG(deletedAt)
		row.RuntimeDeletedByID = uuidFromPG(deletedBy)
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New("indicator observation portability export iteration failed")
	}
	rows.Close()
	for _, row := range result {
		if evaluate == nil {
			break
		}
		if err := validatePortableObservationForExport(evaluate, row, exportContext.IncidentID); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func loadPortableIntervalsPage(
	ctx context.Context,
	exportContext sourceport.ExportContext,
	after *uuid.UUID) ([]portableIntervalRow, error) {
	rows, err := exportContext.Query.Query(ctx, `
SELECT indicator_state_interval_id, incident_id, indicator_record_id,
       lifecycle_state, valid_from, valid_to, confidence, rationale,
       support_refs, assessor, assessed_at, row_version, created_by_user_id,
       created_at, deleted_at, deleted_by_user_id
  FROM indicator_state_intervals
 WHERE incident_id = $1
 AND ($2::uuid IS NULL OR indicator_state_interval_id > $2)
 ORDER BY indicator_state_interval_id
 LIMIT 128
`, exportContext.IncidentID, after)
	if err != nil {
		return nil, errors.New("indicator interval portability export query failed")
	}
	defer rows.Close()
	result := make([]portableIntervalRow, 0)
	for rows.Next() {
		var row portableIntervalRow
		var validTo, deletedAt pgtype.Timestamptz
		var confidence pgtype.Int4
		var rationale, assessor pgtype.Text
		var supportJSON []byte
		var deletedBy pgtype.UUID
		if err := rows.Scan(
			&row.IntervalID, &row.IncidentID, &row.IndicatorRecordID,
			&row.LifecycleState, &row.ValidFrom, &validTo, &confidence, &rationale,
			&supportJSON, &assessor, &row.AssessedAt, &row.RowVersion,
			&row.RuntimeCreatedByID, &row.CreatedAt, &deletedAt, &deletedBy,
		); err != nil {
			return nil, errors.New("indicator interval portability export scan failed")
		}
		row.ValidTo = timeFromPG(validTo)
		if confidence.Valid {
			value := int(confidence.Int32)
			row.Confidence = &value
		}
		row.Rationale = textFromPG(rationale)
		row.Assessor = textFromPG(assessor)
		row.DeletedAt = timeFromPG(deletedAt)
		row.RuntimeDeletedByID = uuidFromPG(deletedBy)
		var supportStrings []string
		if err := json.Unmarshal(supportJSON, &supportStrings); err != nil {
			return nil, errors.New("indicator interval portability support references are invalid")
		}
		row.SupportRefs = make([]uuid.UUID, 0, len(supportStrings))
		for _, raw := range supportStrings {
			parsed, err := uuid.Parse(raw)
			if err != nil || parsed.String() != raw {
				return nil, errors.New("indicator interval portability support reference is invalid")
			}
			row.SupportRefs = append(row.SupportRefs, parsed)
		}
		if err := validatePortableIntervalForExport(row, exportContext.IncidentID); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New("indicator interval portability export iteration failed")
	}
	return result, nil
}

func encodePortableIndicators(
	ctx context.Context,
	exportContext sourceport.ExportContext,
	rows []portableIndicatorRow,
	output io.Writer) error {
	created, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "records", "created_by_user_id", indicatorIDs(rows, false))
	if err != nil {
		return fmt.Errorf("indicator portability attribution resolution failed: %w", err)
	}
	updated, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "records", "updated_by_user_id", indicatorIDs(rows, false))
	if err != nil {
		return fmt.Errorf("indicator portability attribution resolution failed: %w", err)
	}
	deleted, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "records", "deleted_by_user_id", indicatorIDs(rows, true))
	if err != nil {
		return fmt.Errorf("indicator portability attribution resolution failed: %w", err)
	}
	for _, row := range rows {
		rowID := row.RecordID.String()
		createdBy, err := incidentportability.ExportActorID(exportContext.Actors, created[rowID], row.RuntimeCreatedByID)
		if err != nil {
			return err
		}
		updatedBy, err := incidentportability.ExportActorID(exportContext.Actors, updated[rowID], row.RuntimeUpdatedByID)
		if err != nil {
			return err
		}
		var deletedAt any
		var deletedBy any
		if row.DeletedAt != nil {
			deletedAt = formatPortableTimestamp(*row.DeletedAt)
			if row.RuntimeDeletedByID == nil {
				return errors.New("indicator portability export deletion tuple is invalid")
			}
			deletedBy, err = incidentportability.ExportActorID(exportContext.Actors, deleted[rowID], *row.RuntimeDeletedByID)
			if err != nil {
				return err
			}
		}
		if err := incidentportability.WriteNDJSONRecord(output, map[string]any{
			"record_id": rowID, "incident_id": row.IncidentID.String(),
			"indicator_type": row.IndicatorType, "value_kind": row.ValueKind,
			"display_value": row.DisplayValue, "normalized_value": row.NormalizedValue,
			"dedupe_key": row.DedupeKey, "defanged_value": row.DefangedValue,
			"hash_algorithm": row.HashAlgorithm, "hash_value": row.HashValue,
			"stix_pattern": row.STIXPattern, "row_version": row.RowVersion,
			"created_at":         formatPortableTimestamp(row.CreatedAt),
			"updated_at":         formatPortableTimestamp(row.UpdatedAt),
			"created_by_user_id": createdBy, "updated_by_user_id": updatedBy,
			"deleted_at": deletedAt, "deleted_by_user_id": deletedBy,
		}); err != nil {
			return err
		}
	}
	return nil
}

func encodePortableObservations(
	ctx context.Context,
	exportContext sourceport.ExportContext,
	rows []portableObservationRow,
	output io.Writer) error {
	created, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "indicator_observations", "created_by_user_id", observationIDs(rows, "created"))
	if err != nil {
		return fmt.Errorf("indicator observation portability attribution resolution failed: %w", err)
	}
	resolved, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "indicator_observations", "resolved_by_user_id", observationIDs(rows, "resolved"))
	if err != nil {
		return fmt.Errorf("indicator observation portability attribution resolution failed: %w", err)
	}
	deleted, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "indicator_observations", "deleted_by_user_id", observationIDs(rows, "deleted"))
	if err != nil {
		return fmt.Errorf("indicator observation portability attribution resolution failed: %w", err)
	}
	for _, row := range rows {
		rowID := row.ObservationID.String()
		createdBy, err := incidentportability.ExportActorID(exportContext.Actors, created[rowID], row.RuntimeCreatedByID)
		if err != nil {
			return err
		}
		var resolvedBy any
		if row.RuntimeResolvedByID != nil {
			resolvedBy, err = incidentportability.ExportActorID(exportContext.Actors, resolved[rowID], *row.RuntimeResolvedByID)
			if err != nil {
				return err
			}
		}
		var deletedBy any
		if row.RuntimeDeletedByID != nil {
			deletedBy, err = incidentportability.ExportActorID(exportContext.Actors, deleted[rowID], *row.RuntimeDeletedByID)
			if err != nil {
				return err
			}
		}
		if err := incidentportability.WriteNDJSONRecord(output, map[string]any{
			"indicator_observation_id": rowID, "incident_id": row.IncidentID.String(),
			"source_record_id": row.SourceRecordID.String(), "source_field_key": row.SourceFieldKey,
			"origin_kind": row.OriginKind.String(), "origin_locator": row.OriginLocator,
			"observed_text": row.ObservedText, "parsed_indicator_type": row.ParsedIndicatorType,
			"normalized_candidate": row.NormalizedCandidate, "resolution_status": row.ResolutionStatus,
			"resolved_indicator_record_id": nullableUUIDString(row.ResolvedIndicatorID),
			"row_version":                  row.RowVersion, "created_by_user_id": createdBy,
			"created_at": formatPortableTimestamp(row.CreatedAt), "resolved_by_user_id": resolvedBy,
			"resolved_at": nullableTimestampString(row.ResolvedAt), "resolution_method": row.ResolutionMethod,
			"deleted_at": nullableTimestampString(row.DeletedAt), "deleted_by_user_id": deletedBy,
		}); err != nil {
			return err
		}
	}
	return nil
}

func encodePortableIntervals(
	ctx context.Context,
	exportContext sourceport.ExportContext,
	rows []portableIntervalRow,
	output io.Writer) error {
	created, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "indicator_state_intervals", "created_by_user_id", intervalIDs(rows, false))
	if err != nil {
		return fmt.Errorf("indicator interval portability attribution resolution failed: %w", err)
	}
	deleted, err := sourceport.ResolveImportedActors(ctx, exportContext.PortableAttributions, exportContext.Query, exportContext.IncidentID, "indicator_state_intervals", "deleted_by_user_id", intervalIDs(rows, true))
	if err != nil {
		return fmt.Errorf("indicator interval portability attribution resolution failed: %w", err)
	}
	for _, row := range rows {
		rowID := row.IntervalID.String()
		createdBy, err := incidentportability.ExportActorID(exportContext.Actors, created[rowID], row.RuntimeCreatedByID)
		if err != nil {
			return err
		}
		var deletedBy any
		if row.RuntimeDeletedByID != nil {
			deletedBy, err = incidentportability.ExportActorID(exportContext.Actors, deleted[rowID], *row.RuntimeDeletedByID)
			if err != nil {
				return err
			}
		}
		if err := incidentportability.WriteNDJSONRecord(output, map[string]any{
			"indicator_state_interval_id": rowID, "incident_id": row.IncidentID.String(),
			"indicator_record_id": row.IndicatorRecordID.String(), "lifecycle_state": row.LifecycleState,
			"valid_from": formatPortableTimestamp(row.ValidFrom), "valid_to": nullableTimestampString(row.ValidTo),
			"confidence": row.Confidence, "rationale": row.Rationale,
			"support_refs": uuidStrings(row.SupportRefs), "assessor": row.Assessor,
			"assessed_at": formatPortableTimestamp(row.AssessedAt), "row_version": row.RowVersion,
			"created_by_user_id": createdBy, "created_at": formatPortableTimestamp(row.CreatedAt),
			"deleted_at": nullableTimestampString(row.DeletedAt), "deleted_by_user_id": deletedBy,
		}); err != nil {
			return err
		}
	}
	return nil
}

func validatePortableIndicatorForExport(evaluate identity.Evaluator, row portableIndicatorRow, incidentID uuid.UUID) error {
	if row.RecordID == uuid.Nil || row.IncidentID != incidentID || row.RowVersion < 1 ||
		row.RuntimeCreatedByID == uuid.Nil || row.RuntimeUpdatedByID == uuid.Nil ||
		row.UpdatedAt.Before(row.CreatedAt) ||
		(row.DeletedAt == nil) != (row.RuntimeDeletedByID == nil) {
		return errors.New("indicator portability export row is invalid")
	}
	canonical, err := identity.Canonicalize(evaluate, identity.Input{
		IndicatorType: row.IndicatorType, ValueKind: row.ValueKind,
		DisplayValue: row.DisplayValue, NormalizedValue: row.NormalizedValue,
		DefangedValue: row.DefangedValue, HashAlgorithm: row.HashAlgorithm,
		HashValue: row.HashValue, STIXPattern: row.STIXPattern,
	})
	if err != nil || canonical.DisplayValue != row.DisplayValue ||
		!portableStringPointersEqual(canonical.NormalizedValue, row.NormalizedValue) ||
		!portableStringPointersEqual(canonical.HashAlgorithm, row.HashAlgorithm) ||
		!portableStringPointersEqual(canonical.HashValue, row.HashValue) ||
		canonical.DedupeKey != row.DedupeKey {
		return errors.New("indicator portability export identity is invalid")
	}
	if row.DeletedAt != nil && (row.DeletedAt.Before(row.CreatedAt) || row.DeletedAt.After(row.UpdatedAt)) {
		return errors.New("indicator portability export deletion tuple is invalid")
	}
	return nil
}

func validatePortableObservationForExport(evaluate identity.Evaluator, row portableObservationRow, incidentID uuid.UUID) error {
	if row.ObservationID == uuid.Nil || row.IncidentID != incidentID || row.SourceRecordID == uuid.Nil ||
		row.RowVersion < 1 || row.RuntimeCreatedByID == uuid.Nil ||
		strings.TrimSpace(row.SourceFieldKey) == "" || strings.TrimSpace(row.OriginLocator) == "" ||
		strings.TrimSpace(row.ObservedText) == "" ||
		(row.DeletedAt == nil) != (row.RuntimeDeletedByID == nil) {
		return errors.New("indicator observation portability export row is invalid")
	}
	if row.ParsedIndicatorType == nil && row.NormalizedCandidate != nil {
		return errors.New("indicator observation portability export candidate is invalid")
	}
	if row.ParsedIndicatorType != nil {
		canonicalType, canonicalCandidate, err := identity.NormalizeObservationCandidate(evaluate,
			row.ParsedIndicatorType, row.NormalizedCandidate, row.ObservedText,
		)
		if err != nil || !portableStringPointersEqual(canonicalType, row.ParsedIndicatorType) ||
			!portableStringPointersEqual(canonicalCandidate, row.NormalizedCandidate) {
			return errors.New("indicator observation portability export normalization is invalid")
		}
	}
	switch row.ResolutionStatus {
	case "unresolved":
		if row.ResolvedIndicatorID != nil || row.RuntimeResolvedByID != nil ||
			row.ResolvedAt != nil || row.ResolutionMethod != nil {
			return errors.New("indicator observation portability export resolution is invalid")
		}
	case "resolved":
		if row.ResolvedIndicatorID == nil || row.RuntimeResolvedByID == nil ||
			row.ResolvedAt == nil || row.ResolutionMethod == nil || *row.ResolutionMethod == "" {
			return errors.New("indicator observation portability export resolution is invalid")
		}
	case "dismissed":
		if row.ResolvedIndicatorID != nil || row.RuntimeResolvedByID == nil ||
			row.ResolvedAt == nil || row.ResolutionMethod == nil || *row.ResolutionMethod == "" {
			return errors.New("indicator observation portability export resolution is invalid")
		}
	default:
		return errors.New("indicator observation portability export resolution is invalid")
	}
	if (row.ResolvedAt != nil && row.ResolvedAt.Before(row.CreatedAt)) ||
		(row.DeletedAt != nil && (row.DeletedAt.Before(row.CreatedAt) ||
			(row.ResolvedAt != nil && row.DeletedAt.Before(*row.ResolvedAt)))) {
		return errors.New("indicator observation portability export chronology is invalid")
	}
	return nil
}

func validatePortableIntervalForExport(row portableIntervalRow, incidentID uuid.UUID) error {
	if row.IntervalID == uuid.Nil || row.IncidentID != incidentID || row.IndicatorRecordID == uuid.Nil ||
		row.RowVersion < 1 || row.RuntimeCreatedByID == uuid.Nil ||
		strings.TrimSpace(row.LifecycleState) == "" || strings.TrimSpace(row.LifecycleState) != row.LifecycleState ||
		(row.DeletedAt == nil) != (row.RuntimeDeletedByID == nil) {
		return errors.New("indicator interval portability export row is invalid")
	}
	if (row.ValidTo != nil && row.ValidTo.Before(row.ValidFrom)) ||
		(row.Confidence != nil && (*row.Confidence < 0 || *row.Confidence > 100)) ||
		(row.DeletedAt != nil && row.DeletedAt.Before(row.CreatedAt)) {
		return errors.New("indicator interval portability export semantics are invalid")
	}
	return nil
}

func indicatorIDs(rows []portableIndicatorRow, deletedOnly bool) []string {
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		if !deletedOnly || row.DeletedAt != nil {
			result = append(result, row.RecordID.String())
		}
	}
	return result
}

func observationIDs(rows []portableObservationRow, kind string) []string {
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		include := kind == "created" || (kind == "resolved" && row.ResolvedAt != nil) ||
			(kind == "deleted" && row.DeletedAt != nil)
		if include {
			result = append(result, row.ObservationID.String())
		}
	}
	return result
}

func intervalIDs(rows []portableIntervalRow, deletedOnly bool) []string {
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		if !deletedOnly || row.DeletedAt != nil {
			result = append(result, row.IntervalID.String())
		}
	}
	return result
}

func nullableUUIDString(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return value.String()
}

func nullableTimestampString(value *time.Time) any {
	if value == nil {
		return nil
	}
	return formatPortableTimestamp(*value)
}

func textFromPG(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func timeFromPG(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time.UTC()
	return &result
}

func uuidFromPG(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	result, err := uuid.FromBytes(value.Bytes[:])
	if err != nil {
		return nil
	}
	return &result
}

func exportSourceMember[T any](ctx context.Context, input sourceport.ExportContext, path string,
	load func(context.Context, sourceport.ExportContext, *uuid.UUID) ([]T, error),
	identity func(T) uuid.UUID,
	encode func(context.Context, sourceport.ExportContext, []T, io.Writer) error,
) error {
	return incidentportability.WriteMemberFrom(ctx, input.Members, path, func(ctx context.Context, output io.Writer) error {
		var after *uuid.UUID
		for {
			rows, err := load(ctx, input, after)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				return nil
			}
			if err := encode(ctx, input, rows, output); err != nil {
				return err
			}
			last := identity(rows[len(rows)-1])
			after = &last
		}
	})
}
