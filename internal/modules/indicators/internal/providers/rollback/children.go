package rollback

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/indicators/internal/intervalhistory"
	"github.com/JochiRaider/cartulary/internal/modules/indicators/internal/observationhistory"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type ChildProvider struct{}

var _ rollbackcontract.NonRowTargetProvider = ChildProvider{}

func NewChildProvider() ChildProvider { return ChildProvider{} }

type childIdentity struct {
	targetKind       string
	targetID         uuid.UUID
	incidentID       uuid.UUID
	sourceRecordID   uuid.UUID
	sourceFieldKey   string
	indicatorID      uuid.UUID
	resolvedIDs      []uuid.UUID
	expectedVersion  int64
	resolutionStatus string
	resolvedID       *uuid.UUID
	resolvedBy       *uuid.UUID
	resolvedAt       *time.Time
	resolutionMethod *string
	deletedAt        *time.Time
	deletedBy        *uuid.UUID
}

// childTarget is one target with what its checks found.
type childTarget struct {
	target                  rollbackcontract.NonRowTarget
	identity, before, after childIdentity
	descriptor              rollbackcontract.TargetDescriptor
	// err is the precondition the target meets; once set, later checks skip
	// the target.
	err     error
	current map[string]any
}

// storedChild is a stored observation or interval value, or the
// precondition its stored form meets.
type storedChild struct {
	value map[string]any
	err   error
}

// prepareChildTargetsTx runs each target's description checks in order,
// reading the affected records and the stored children with one statement
// each.
func prepareChildTargetsTx(ctx context.Context, tx pgx.Tx, targets []rollbackcontract.NonRowTarget) ([]childTarget, error) {
	prepared := make([]childTarget, len(targets))
	var recordIDs, observationIDs, intervalIDs []uuid.UUID
	for index, target := range targets {
		prepared[index].target = target
		identity, before, after, err := parseChildTarget(target)
		if err != nil {
			prepared[index].err = err
			continue
		}
		prepared[index].identity, prepared[index].before, prepared[index].after = identity, before, after
		prepared[index].descriptor = rollbackcontract.TargetDescriptor{AffectedRecordIDs: affectedChildRecords(identity, before, after)}
		if target.IncidentID != identity.incidentID {
			prepared[index].err = rollbackcontract.ErrTargetNotFound
			continue
		}
		recordIDs = append(recordIDs, prepared[index].descriptor.AffectedRecordIDs...)
		if identity.targetKind == "indicator_observation" {
			observationIDs = append(observationIDs, identity.targetID)
		} else {
			intervalIDs = append(intervalIDs, identity.targetID)
		}
	}
	records, err := loadChildRecordsTx(ctx, tx, recordIDs)
	if err != nil {
		return nil, err
	}
	observations, err := loadChildValuesTx(ctx, tx, "indicator_observation", observationIDs)
	if err != nil {
		return nil, err
	}
	intervals, err := loadChildValuesTx(ctx, tx, "indicator_state_interval", intervalIDs)
	if err != nil {
		return nil, err
	}
	for index := range prepared {
		target := &prepared[index]
		if target.err != nil {
			continue
		}
		if target.err = validateAffectedRecords(records, target.identity, target.descriptor.AffectedRecordIDs); target.err != nil {
			continue
		}
		stored := observations
		if target.identity.targetKind == "indicator_state_interval" {
			stored = intervals
		}
		child, ok := stored[target.identity.targetID]
		switch {
		case !ok:
			target.err = rollbackcontract.ErrTargetNotFound
		case child.err != nil:
			target.err = child.err
		case !sameCompleteChildState(target.identity.targetKind, child.value, target.target.AfterValue):
			target.err = rollbackcontract.ErrStaleTarget
		default:
			target.current = child.value
		}
	}
	return prepared, nil
}

func (ChildProvider) DescribeTargetsTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.DescribeTargetsRequest) ([]rollbackcontract.DescribeResult, error) {
	prepared, err := prepareChildTargetsTx(ctx, tx, request.Targets)
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.DescribeResult, len(prepared))
	for index, target := range prepared {
		results[index] = rollbackcontract.DescribeResult{Descriptor: target.descriptor, Err: target.err}
	}
	return results, nil
}

// ApplyInversesTx reverses a creation by a tombstone and an observation
// resolution by restoring the retained resolution, each guarded by the row
// version the mutation left, with one statement per table and operation.
// Children hold no unique entry but their own key.
func (ChildProvider) ApplyInversesTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.ApplyInversesRequest) ([]rollbackcontract.ApplyInverseResult, error) {
	prepared, err := prepareChildTargetsTx(ctx, tx, request.Targets)
	if err != nil {
		return nil, err
	}
	var observationTombstones, intervalTombstones, resolutions [][]any
	for _, target := range prepared {
		if target.err != nil {
			return nil, target.err
		}
		switch {
		case target.target.OperationKind == "create" && target.identity.targetKind == "indicator_observation":
			observationTombstones = append(observationTombstones, []any{target.identity.targetID, target.identity.expectedVersion})
		case target.target.OperationKind == "create":
			intervalTombstones = append(intervalTombstones, []any{target.identity.targetID, target.identity.expectedVersion})
		case target.target.OperationKind == "resolve":
			retained := target.before
			resolutions = append(resolutions, []any{target.after.targetID, target.after.expectedVersion, retained.resolutionStatus,
				retained.resolvedID, retained.resolvedBy, retained.resolvedAt, retained.resolutionMethod})
		default:
			return nil, rollbackcontract.ErrTargetNotReversible
		}
	}
	// Each write must change every row it names.
	now := request.Now.UTC()
	if len(observationTombstones) > 0 {
		columns, err := rollbackcontract.RestoreColumns(observationTombstones)
		if err != nil {
			return nil, err
		}
		tag, err := tx.Exec(ctx, `
UPDATE indicator_observations o
   SET deleted_at = $3,
       deleted_by_user_id = $4,
       row_version = o.row_version + 1
  FROM unnest($1::uuid[], $2::bigint[]) AS v(indicator_observation_id, row_version)
 WHERE o.indicator_observation_id = v.indicator_observation_id
   AND o.row_version = v.row_version
   AND o.deleted_at IS NULL
`, append(columns, now, request.ActorUserID)...)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() != int64(len(observationTombstones)) {
			return nil, rollbackcontract.ErrStaleTarget
		}
	}
	if len(intervalTombstones) > 0 {
		columns, err := rollbackcontract.RestoreColumns(intervalTombstones)
		if err != nil {
			return nil, err
		}
		tag, err := tx.Exec(ctx, `
UPDATE indicator_state_intervals i
   SET deleted_at = $3,
       deleted_by_user_id = $4,
       row_version = i.row_version + 1
  FROM unnest($1::uuid[], $2::bigint[]) AS v(indicator_state_interval_id, row_version)
 WHERE i.indicator_state_interval_id = v.indicator_state_interval_id
   AND i.row_version = v.row_version
   AND i.deleted_at IS NULL
`, append(columns, now, request.ActorUserID)...)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() != int64(len(intervalTombstones)) {
			return nil, rollbackcontract.ErrStaleTarget
		}
	}
	if len(resolutions) > 0 {
		columns, err := rollbackcontract.RestoreColumns(resolutions)
		if err != nil {
			return nil, err
		}
		tag, err := tx.Exec(ctx, `
UPDATE indicator_observations o
   SET resolution_status = v.resolution_status,
       resolved_indicator_record_id = v.resolved_indicator_record_id,
       resolved_by_user_id = v.resolved_by_user_id,
       resolved_at = v.resolved_at,
       resolution_method = v.resolution_method,
       deleted_at = NULL,
       deleted_by_user_id = NULL,
       row_version = o.row_version + 1
  FROM unnest($1::uuid[], $2::bigint[], $3::text[], $4::uuid[], $5::uuid[], $6::timestamptz[], $7::text[])
       AS v(indicator_observation_id, row_version, resolution_status, resolved_indicator_record_id, resolved_by_user_id,
            resolved_at, resolution_method)
 WHERE o.indicator_observation_id = v.indicator_observation_id
   AND o.row_version = v.row_version
   AND o.deleted_at IS NULL
`, columns...)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() != int64(len(resolutions)) {
			return nil, rollbackcontract.ErrStaleTarget
		}
	}
	var observationIDs, intervalIDs []uuid.UUID
	for _, target := range prepared {
		if target.identity.targetKind == "indicator_observation" {
			observationIDs = append(observationIDs, target.identity.targetID)
		} else {
			intervalIDs = append(intervalIDs, target.identity.targetID)
		}
	}
	observations, err := loadChildValuesTx(ctx, tx, "indicator_observation", observationIDs)
	if err != nil {
		return nil, err
	}
	intervals, err := loadChildValuesTx(ctx, tx, "indicator_state_interval", intervalIDs)
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.ApplyInverseResult, len(prepared))
	for index, target := range prepared {
		stored := observations
		if target.identity.targetKind == "indicator_state_interval" {
			stored = intervals
		}
		child, ok := stored[target.identity.targetID]
		if !ok {
			return nil, rollbackcontract.ErrTargetNotFound
		}
		if child.err != nil {
			return nil, child.err
		}
		results[index] = rollbackcontract.ApplyInverseResult{
			AffectedRecordIDs: target.descriptor.AffectedRecordIDs,
			BeforeValue:       target.current,
			AfterValue:        child.value,
		}
	}
	return results, nil
}

func parseChildTarget(target rollbackcontract.NonRowTarget) (childIdentity, childIdentity, childIdentity, error) {
	if target.TargetKind == "indicator_observation" && ((target.OperationKind != "create" && target.OperationKind != "resolve") || observationhistory.ValidateMutation(target.TargetID, target.OperationKind, target.BeforeValue, target.AfterValue) != nil) {
		return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	if target.TargetKind == "indicator_state_interval" && (target.OperationKind != "create" || intervalhistory.ValidateMutation(target.TargetID, target.OperationKind, target.BeforeValue, target.AfterValue) != nil) {
		return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
	}

	if target.TargetKind != "indicator_observation" && target.TargetKind != "indicator_state_interval" {
		return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	targetID, err := uuid.Parse(target.TargetID)
	if err != nil {
		return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotFound
	}
	switch target.OperationKind {
	case "create":
		if target.AfterValue == nil {
			return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
		}
		after, err := parseChildValue(target.TargetKind, target.AfterValue)
		if err != nil || after.targetID != targetID {
			return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
		}
		return after, childIdentity{}, after, nil
	case "resolve":
		if target.TargetKind != "indicator_observation" || target.BeforeValue == nil || target.AfterValue == nil {
			return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
		}
		before, err := parseChildValue(target.TargetKind, target.BeforeValue)
		if err != nil {
			return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
		}
		after, err := parseChildValue(target.TargetKind, target.AfterValue)
		if err != nil || before.targetID != targetID || after.targetID != targetID || !sameChildIdentity(before, after) {
			return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
		}
		return after, before, after, nil
	default:
		return childIdentity{}, childIdentity{}, childIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
}

func parseChildValue(targetKind string, value map[string]any) (childIdentity, error) {
	if targetKind == "indicator_state_interval" {
		v, err := intervalhistory.Decode(value)
		if err != nil {
			return childIdentity{}, rollbackcontract.ErrTargetNotReversible
		}
		return childIdentity{targetKind: targetKind, targetID: v.IntervalID, incidentID: v.IncidentID, indicatorID: v.IndicatorRecordID,
			expectedVersion: v.RowVersion, deletedAt: v.DeletedAt, deletedBy: v.DeletedByUserID, resolvedIDs: []uuid.UUID{v.IndicatorRecordID}}, nil
	}

	if targetKind != "indicator_observation" {
		return childIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	v, err := observationhistory.Decode(value)
	if err != nil {
		return childIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	identity := childIdentity{targetKind: targetKind, targetID: v.ObservationID, incidentID: v.IncidentID, sourceRecordID: v.SourceRecordID, sourceFieldKey: v.SourceFieldKey,
		expectedVersion: v.RowVersion, resolutionStatus: v.ResolutionStatus, resolvedID: v.ResolvedIndicatorRecordID, resolvedBy: v.ResolvedByUserID, resolvedAt: v.ResolvedAt, resolutionMethod: v.ResolutionMethod, deletedAt: v.DeletedAt, deletedBy: v.DeletedByUserID}
	if v.ResolvedIndicatorRecordID != nil {
		identity.resolvedIDs = []uuid.UUID{*v.ResolvedIndicatorRecordID}
	}
	return identity, nil
}

func affectedChildRecords(identity childIdentity, before childIdentity, after childIdentity) []uuid.UUID {
	set := map[uuid.UUID]struct{}{}
	if identity.sourceRecordID != uuid.Nil {
		set[identity.sourceRecordID] = struct{}{}
	}
	if identity.indicatorID != uuid.Nil {
		set[identity.indicatorID] = struct{}{}
	}
	for _, candidate := range append(append([]uuid.UUID(nil), before.resolvedIDs...), after.resolvedIDs...) {
		if candidate != uuid.Nil {
			set[candidate] = struct{}{}
		}
	}
	result := make([]uuid.UUID, 0, len(set))
	for recordID := range set {
		result = append(result, recordID)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].String() < result[j].String() })
	return result
}

// childRecord is a record's incident and type.
type childRecord struct {
	incidentID uuid.UUID
	recordType string
}

func loadChildRecordsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]childRecord, error) {
	found := map[uuid.UUID]childRecord{}
	if len(recordIDs) == 0 {
		return found, nil
	}
	rows, err := tx.Query(ctx, `SELECT record_id, incident_id, record_type FROM records WHERE record_id = ANY($1::uuid[])`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var recordID uuid.UUID
		var record childRecord
		if err := rows.Scan(&recordID, &record.incidentID, &record.recordType); err != nil {
			return nil, err
		}
		found[recordID] = record
	}
	return found, rows.Err()
}

// validateAffectedRecords requires every affected record to exist in the
// target's incident and every one but an observation's source to be an
// indicator.
func validateAffectedRecords(records map[uuid.UUID]childRecord, identity childIdentity, recordIDs []uuid.UUID) error {
	for _, recordID := range recordIDs {
		record, ok := records[recordID]
		if !ok || record.incidentID != identity.incidentID {
			return rollbackcontract.ErrTargetNotFound
		}
	}
	for _, recordID := range recordIDs {
		if identity.sourceRecordID != uuid.Nil && recordID == identity.sourceRecordID {
			continue
		}
		if records[recordID].recordType != "indicator" {
			return rollbackcontract.ErrTargetNotFound
		}
	}
	return nil
}

// keyedScanner scans a leading key column before the columns a history
// Scan reads, so a row whose value is invalid can still be named.
type keyedScanner struct {
	rows pgx.Rows
	key  *uuid.UUID
}

func (s keyedScanner) Scan(dest ...any) error {
	return s.rows.Scan(append([]any{s.key}, dest...)...)
}

// loadChildValuesTx reads the named observations or intervals with one
// statement; a row that does not exist is absent from the result.
func loadChildValuesTx(ctx context.Context, tx pgx.Tx, targetKind string, targetIDs []uuid.UUID) (map[uuid.UUID]storedChild, error) {
	result := make(map[uuid.UUID]storedChild, len(targetIDs))
	if len(targetIDs) == 0 {
		return result, nil
	}
	statement := `SELECT indicator_observation_id, indicator_observation_id, incident_id, source_record_id, source_field_key, origin_kind, origin_locator, observed_text, parsed_indicator_type, normalized_candidate, resolution_status, resolved_indicator_record_id, row_version, created_by_user_id, created_at, resolved_by_user_id, resolved_at, resolution_method, deleted_at, deleted_by_user_id FROM indicator_observations WHERE indicator_observation_id = ANY($1::uuid[])`
	if targetKind == "indicator_state_interval" {
		statement = `SELECT indicator_state_interval_id, indicator_state_interval_id,incident_id,indicator_record_id,lifecycle_state,
valid_from,valid_to,confidence,rationale,support_refs,assessor,assessed_at,row_version,
created_by_user_id,created_at,deleted_at,deleted_by_user_id
FROM indicator_state_intervals WHERE indicator_state_interval_id = ANY($1::uuid[])`
	}
	rows, err := tx.Query(ctx, statement, targetIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key uuid.UUID
		scanner := keyedScanner{rows: rows, key: &key}
		var value map[string]any
		var err error
		if targetKind == "indicator_state_interval" {
			var v intervalhistory.Value
			if v, err = intervalhistory.Scan(scanner); err == nil {
				value = v.Map()
			}
		} else {
			var v observationhistory.Value
			if v, err = observationhistory.Scan(scanner); err == nil {
				value = v.Map()
			}
		}
		switch {
		case errors.Is(err, intervalhistory.ErrInvalidValue) || errors.Is(err, observationhistory.ErrInvalidValue):
			// The row scanned, so its key is set; only its value is invalid.
			result[key] = storedChild{err: rollbackcontract.ErrTargetNotReversible}
		case err != nil:
			return nil, err
		default:
			result[key] = storedChild{value: value}
		}
	}
	return result, rows.Err()
}

func sameChildIdentity(left childIdentity, right childIdentity) bool {
	return left.targetKind == right.targetKind && left.targetID == right.targetID && left.incidentID == right.incidentID && left.sourceRecordID == right.sourceRecordID && left.sourceFieldKey == right.sourceFieldKey && left.indicatorID == right.indicatorID
}

func sameCompleteChildState(kind string, current, expected map[string]any) bool {
	switch kind {
	case "indicator_observation":
		left, leftErr := observationhistory.Decode(current)
		right, rightErr := observationhistory.Decode(expected)
		return leftErr == nil && rightErr == nil && reflect.DeepEqual(left, right)
	case "indicator_state_interval":
		left, leftErr := intervalhistory.Decode(current)
		right, rightErr := intervalhistory.Decode(expected)
		return leftErr == nil && rightErr == nil && reflect.DeepEqual(left, right)
	default:
		return false
	}
}

func equalStringPointers(left *string, right *string) bool {
	return (left == nil && right == nil) || (left != nil && right != nil && *left == *right)
}
