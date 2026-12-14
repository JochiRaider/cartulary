package rollbackprovider

import (
	"context"
	"reflect"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity/aliashistory"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity/preservedhistory"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type CollectionProvider struct{}

var _ rollbackcontract.NonRowTargetProvider = CollectionProvider{}
var _ rollbackcontract.IdentifierClaimNonRowProvider = CollectionProvider{}

func NewCollectionProvider() CollectionProvider { return CollectionProvider{} }

func (CollectionProvider) IdentifierClaimRecordTx(_ context.Context, _ pgx.Tx, target rollbackcontract.NonRowTarget) (uuid.UUID, error) {
	identity, err := parseCollectionTarget(target)
	if err != nil {
		return uuid.Nil, err
	}
	if identity.targetKind != "entity_preserved_identifier" || identity.classification != "exact_match_reuse" {
		return uuid.Nil, nil
	}
	return identity.recordID, nil
}

type collectionIdentity struct {
	targetKind                  string
	rowID, incidentID, recordID uuid.UUID
	entityType, classification  string
}

func sameCompleteCollectionState(kind string, current, expected map[string]any) bool {
	switch kind {
	case "entity_alias":
		left, leftErr := aliashistory.Decode(current)
		right, rightErr := aliashistory.Decode(expected)
		return leftErr == nil && rightErr == nil && reflect.DeepEqual(left, right)
	case "entity_preserved_identifier":
		left, leftErr := preservedhistory.Decode(current)
		right, rightErr := preservedhistory.Decode(expected)
		return leftErr == nil && rightErr == nil && reflect.DeepEqual(left, right)
	default:
		return false
	}
}

func parseCollectionTarget(target rollbackcontract.NonRowTarget) (collectionIdentity, error) {
	if target.TargetKind == "entity_preserved_identifier" {
		return parsePreservedTarget(target)
	}
	if target.TargetKind != "entity_alias" || (target.OperationKind != "create" && target.OperationKind != "delete") ||
		aliashistory.ValidateMutation(target.TargetID, target.OperationKind, target.BeforeValue, target.AfterValue) != nil {
		return collectionIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	value, err := aliashistory.Decode(target.AfterValue)
	if err != nil {
		return collectionIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	return collectionIdentity{targetKind: target.TargetKind, rowID: value.ID, incidentID: value.IncidentID, recordID: value.RecordID,
		entityType: value.EntityType, classification: value.Classification}, nil
}

func parsePreservedTarget(target rollbackcontract.NonRowTarget) (collectionIdentity, error) {
	if target.OperationKind != "create" || preservedhistory.ValidateMutation(target.TargetID, target.OperationKind, target.BeforeValue, target.AfterValue) != nil {
		return collectionIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	value, err := preservedhistory.Decode(target.AfterValue)
	if err != nil {
		return collectionIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	return collectionIdentity{targetKind: target.TargetKind, rowID: value.ID, incidentID: value.IncidentID, recordID: value.RecordID,
		entityType: value.EntityType, classification: value.Classification}, nil
}

// collectionTarget is one target with what its checks found.
type collectionTarget struct {
	target     rollbackcontract.NonRowTarget
	identity   collectionIdentity
	descriptor rollbackcontract.TargetDescriptor
	// err is the precondition the target meets; once set, later checks skip
	// the target.
	err error
	// current is the stored row; key is its active unique-index entry.
	current map[string]any
	key     string
}

// collectionRow is a stored alias or preserved identifier: its mutation value
// and its unique-index entry, or the precondition its stored form meets.
type collectionRow struct {
	value map[string]any
	key   string
	err   error
}

// prepareCollectionTargetsTx runs each target's checks in the order a
// description runs them, reading the owning records' envelopes and the
// stored rows with one statement each.
func prepareCollectionTargetsTx(ctx context.Context, tx pgx.Tx, targets []rollbackcontract.NonRowTarget) ([]collectionTarget, error) {
	prepared := make([]collectionTarget, len(targets))
	var recordIDs, aliasIDs, preservedIDs []uuid.UUID
	for index, target := range targets {
		prepared[index].target = target
		identity, err := parseCollectionTarget(target)
		if err != nil {
			prepared[index].err = err
			continue
		}
		prepared[index].identity = identity
		prepared[index].descriptor = rollbackcontract.TargetDescriptor{
			AffectedRecordIDs:      []uuid.UUID{identity.recordID},
			RequiresWholeChangeSet: true,
		}
		if target.IncidentID != identity.incidentID {
			prepared[index].err = rollbackcontract.ErrTargetNotFound
			continue
		}
		recordIDs = append(recordIDs, identity.recordID)
		if identity.targetKind == "entity_alias" {
			aliasIDs = append(aliasIDs, identity.rowID)
		} else {
			preservedIDs = append(preservedIDs, identity.rowID)
		}
	}
	envelopes := map[uuid.UUID]enveloperead.Envelope{}
	if len(recordIDs) > 0 {
		var err error
		if envelopes, err = records.NewStore().LoadEnvelopesTx(ctx, tx, recordIDs, false); err != nil {
			return nil, err
		}
	}
	aliases, err := loadAliasRowsTx(ctx, tx, aliasIDs)
	if err != nil {
		return nil, err
	}
	preserved, err := loadPreservedRowsTx(ctx, tx, preservedIDs)
	if err != nil {
		return nil, err
	}
	for index := range prepared {
		target := &prepared[index]
		if target.err != nil {
			continue
		}
		envelope, ok := envelopes[target.identity.recordID]
		if !ok || envelope.IncidentID != target.identity.incidentID || envelope.RecordType != target.identity.entityType {
			target.err = rollbackcontract.ErrTargetNotFound
			continue
		}
		rows := aliases
		if target.identity.targetKind == "entity_preserved_identifier" {
			rows = preserved
		}
		row, ok := rows[target.identity.rowID]
		switch {
		case !ok:
			target.err = rollbackcontract.ErrTargetNotFound
		case row.err != nil:
			target.err = row.err
		case !sameCompleteCollectionState(target.identity.targetKind, row.value, target.target.AfterValue):
			target.err = rollbackcontract.ErrStaleTarget
		default:
			target.current, target.key = row.value, row.key
		}
	}
	return prepared, nil
}

func (CollectionProvider) DescribeTargetsTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.DescribeTargetsRequest) ([]rollbackcontract.DescribeResult, error) {
	prepared, err := prepareCollectionTargetsTx(ctx, tx, request.Targets)
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.DescribeResult, len(prepared))
	for index, target := range prepared {
		results[index] = rollbackcontract.DescribeResult{Descriptor: target.descriptor, Err: target.err}
	}
	return results, nil
}

// ApplyInversesTx reverses an alias creation by a tombstone and an alias
// deletion by clearing its tombstone, and a preserved identifier creation by
// a tombstone. Each run of targets whose active unique-index entries do not
// meet is written with one statement per table and operation. An alias
// restore keeps the row's entry, so every target holds its stored row's
// entry before or after its write.
func (CollectionProvider) ApplyInversesTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.ApplyInversesRequest) ([]rollbackcontract.ApplyInverseResult, error) {
	prepared, err := prepareCollectionTargetsTx(ctx, tx, request.Targets)
	if err != nil {
		return nil, err
	}
	for _, target := range prepared {
		if target.err != nil {
			return nil, target.err
		}
		if target.target.OperationKind != "create" && target.target.OperationKind != "delete" {
			return nil, rollbackcontract.ErrTargetNotReversible
		}
	}
	runs := rollbackcontract.KeyDisjointRuns(len(prepared), func(index int) []string { return []string{prepared[index].key} })
	for _, run := range runs {
		var aliasTombstones, aliasRestores, preservedTombstones []uuid.UUID
		for _, target := range prepared[run[0]:run[1]] {
			switch {
			case target.identity.targetKind == "entity_preserved_identifier":
				preservedTombstones = append(preservedTombstones, target.identity.rowID)
			case target.target.OperationKind == "create":
				aliasTombstones = append(aliasTombstones, target.identity.rowID)
			default:
				aliasRestores = append(aliasRestores, target.identity.rowID)
			}
		}
		// Each write must change every row it names.
		if len(aliasTombstones) > 0 {
			tag, err := tx.Exec(ctx, `UPDATE entity_aliases SET deleted_at = $2 WHERE entity_alias_id = ANY($1::uuid[]) AND deleted_at IS NULL`, aliasTombstones, request.Now.UTC())
			if err != nil {
				return nil, err
			}
			if tag.RowsAffected() != int64(len(aliasTombstones)) {
				return nil, rollbackcontract.ErrStaleTarget
			}
		}
		if len(aliasRestores) > 0 {
			tag, err := tx.Exec(ctx, `UPDATE entity_aliases SET deleted_at = NULL WHERE entity_alias_id = ANY($1::uuid[]) AND deleted_at IS NOT NULL`, aliasRestores)
			if err != nil {
				return nil, err
			}
			if tag.RowsAffected() != int64(len(aliasRestores)) {
				return nil, rollbackcontract.ErrStaleTarget
			}
		}
		if len(preservedTombstones) > 0 {
			tag, err := tx.Exec(ctx, `UPDATE entity_preserved_identifiers SET deleted_at = $2 WHERE entity_preserved_identifier_id = ANY($1::uuid[]) AND deleted_at IS NULL`, preservedTombstones, request.Now.UTC())
			if err != nil {
				return nil, err
			}
			if tag.RowsAffected() != int64(len(preservedTombstones)) {
				return nil, rollbackcontract.ErrStaleTarget
			}
		}
	}
	var aliasIDs, preservedIDs []uuid.UUID
	for _, target := range prepared {
		if target.identity.targetKind == "entity_alias" {
			aliasIDs = append(aliasIDs, target.identity.rowID)
		} else {
			preservedIDs = append(preservedIDs, target.identity.rowID)
		}
	}
	aliases, err := loadAliasRowsTx(ctx, tx, aliasIDs)
	if err != nil {
		return nil, err
	}
	preserved, err := loadPreservedRowsTx(ctx, tx, preservedIDs)
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.ApplyInverseResult, len(prepared))
	for index, target := range prepared {
		rows := aliases
		if target.identity.targetKind == "entity_preserved_identifier" {
			rows = preserved
		}
		row, ok := rows[target.identity.rowID]
		if !ok {
			return nil, rollbackcontract.ErrTargetNotFound
		}
		if row.err != nil {
			return nil, row.err
		}
		results[index] = rollbackcontract.ApplyInverseResult{
			AffectedRecordIDs: target.descriptor.AffectedRecordIDs,
			BeforeValue:       target.current,
			AfterValue:        row.value,
		}
	}
	return results, nil
}

// loadPreservedRowsTx reads the named preserved identifiers with one
// statement; a row that does not exist is absent from the result.
func loadPreservedRowsTx(ctx context.Context, tx pgx.Tx, rowIDs []uuid.UUID) (map[uuid.UUID]collectionRow, error) {
	result := make(map[uuid.UUID]collectionRow, len(rowIDs))
	if len(rowIDs) == 0 {
		return result, nil
	}
	rows, err := tx.Query(ctx, `
SELECT entity_preserved_identifier_id,incident_id,record_id,entity_type,identifier_type,
       raw_value,normalized_value,classification,created_by_user_id,created_at,deleted_at
FROM entity_preserved_identifiers WHERE entity_preserved_identifier_id = ANY($1::uuid[])`, rowIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var value preservedhistory.Value
		if err := rows.Scan(&value.ID, &value.IncidentID, &value.RecordID, &value.EntityType, &value.IdentifierType,
			&value.RawValue, &value.NormalizedValue, &value.Classification, &value.CreatedByUserID, &value.CreatedAt, &value.DeletedAt); err != nil {
			return nil, err
		}
		encoded := value.Map()
		if _, err := preservedhistory.Decode(encoded); err != nil {
			result[value.ID] = collectionRow{err: rollbackcontract.ErrTargetNotReversible}
			continue
		}
		result[value.ID] = collectionRow{value: encoded, key: "preserved\x00" + value.RecordID.String() + "\x00" + value.EntityType + "\x00" +
			value.IdentifierType + "\x00" + value.NormalizedValue + "\x00" + value.Classification}
	}
	return result, rows.Err()
}

// loadAliasRowsTx reads the named aliases with one statement; a row that does
// not exist is absent from the result. normalized_text is citext, so the
// unique-index entry folds it with the database's own lower().
func loadAliasRowsTx(ctx context.Context, tx pgx.Tx, rowIDs []uuid.UUID) (map[uuid.UUID]collectionRow, error) {
	result := make(map[uuid.UUID]collectionRow, len(rowIDs))
	if len(rowIDs) == 0 {
		return result, nil
	}
	rows, err := tx.Query(ctx, `
SELECT entity_alias_id,incident_id,record_id,entity_type,raw_text,normalized_text::text,
       classification,created_by_user_id,created_at,deleted_at,lower(normalized_text::text)
FROM entity_aliases WHERE entity_alias_id = ANY($1::uuid[])`, rowIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var value aliashistory.Value
		var folded string
		if err := rows.Scan(&value.ID, &value.IncidentID, &value.RecordID, &value.EntityType, &value.RawText, &value.NormalizedText,
			&value.Classification, &value.CreatedByUserID, &value.CreatedAt, &value.DeletedAt, &folded); err != nil {
			return nil, err
		}
		encoded := value.Map()
		if _, err := aliashistory.Decode(encoded); err != nil {
			result[value.ID] = collectionRow{err: rollbackcontract.ErrTargetNotReversible}
			continue
		}
		result[value.ID] = collectionRow{value: encoded, key: "alias\x00" + value.RecordID.String() + "\x00" + value.EntityType + "\x00" + folded}
	}
	return result, rows.Err()
}
