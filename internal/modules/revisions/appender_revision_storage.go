package revisions

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (a *Appender) AppendLiveRevisionTx(ctx context.Context, tx pgx.Tx, params LiveRevisionInput) error {
	return a.AppendLiveRevisionsTx(ctx, tx, []LiveRevisionInput{params})
}

// AppendLiveRevisionsTx appends record revisions and their conflict facts with
// one statement each. Revision identifiers follow the given order. Every input
// is validated before anything is written.
func (*Appender) AppendLiveRevisionsTx(ctx context.Context, tx pgx.Tx, inputs []LiveRevisionInput) error {
	if len(inputs) == 0 {
		return nil
	}
	var revisions revisionRows
	var facts conflictFactRows
	for index, params := range inputs {
		if err := revisions.add(params); err != nil {
			return err
		}
		if err := facts.add(index, params.ConflictFacts); err != nil {
			return err
		}
	}
	revisionIDs, err := revisions.insertTx(ctx, tx)
	if err != nil {
		return err
	}
	return facts.insertTx(ctx, tx, revisionIDs)
}

// revisionRows holds validated record revisions as statement columns.
type revisionRows struct {
	changeSetIDs []uuid.UUID
	recordIDs    []uuid.UUID
	rowVersions  []int64
	beforeValues [][]byte
	afterValues  [][]byte
}

func (rows *revisionRows) add(params LiveRevisionInput) error {
	beforeValue, afterValue, err := recordSnapshotPair(params.RecordID, params.BeforeSnapshot, params.AfterSnapshot)
	if err != nil {
		return err
	}
	if !revisionSnapshotPairMatches(beforeValue, afterValue, params.RowVersion) {
		return fmt.Errorf("%w: record %s revision version %d disagrees with captured pair", errInvalidRecordSnapshot, params.RecordID, params.RowVersion)
	}
	// An absent snapshot is a nil map, which is stored as JSON null.
	before, err := json.Marshal(beforeValue)
	if err != nil {
		return fmt.Errorf("encode record revision before value: %w", err)
	}
	after, err := json.Marshal(afterValue)
	if err != nil {
		return fmt.Errorf("encode record revision after value: %w", err)
	}
	rows.changeSetIDs = append(rows.changeSetIDs, params.ChangeSetID)
	rows.recordIDs = append(rows.recordIDs, params.RecordID)
	rows.rowVersions = append(rows.rowVersions, params.RowVersion)
	rows.beforeValues = append(rows.beforeValues, before)
	rows.afterValues = append(rows.afterValues, after)
	return nil
}

// insertTx inserts the revisions in order and returns their identifiers in the
// same order.
func (rows revisionRows) insertTx(ctx context.Context, tx pgx.Tx) ([]int64, error) {
	result, err := tx.Query(ctx, `
INSERT INTO record_revisions (
    change_set_id,
    record_id,
    row_version,
    before_json,
    after_json
)
SELECT revision.change_set_id, revision.record_id, revision.row_version, revision.before_json, revision.after_json
  FROM unnest($1::uuid[], $2::uuid[], $3::bigint[], $4::jsonb[], $5::jsonb[])
       WITH ORDINALITY AS revision(change_set_id, record_id, row_version, before_json, after_json, ordinal)
 ORDER BY revision.ordinal
RETURNING revision_id, record_id, row_version
`, rows.changeSetIDs, rows.recordIDs, rows.rowVersions, rows.beforeValues, rows.afterValues)
	if err != nil {
		return nil, fmt.Errorf("append record revision: %w", err)
	}
	defer result.Close()
	type revisionKey struct {
		recordID   uuid.UUID
		rowVersion int64
	}
	inserted := make(map[revisionKey]int64, len(rows.recordIDs))
	for result.Next() {
		var key revisionKey
		var revisionID int64
		if err := result.Scan(&revisionID, &key.recordID, &key.rowVersion); err != nil {
			return nil, fmt.Errorf("append record revision: %w", err)
		}
		inserted[key] = revisionID
	}
	if err := result.Err(); err != nil {
		return nil, fmt.Errorf("append record revision: %w", err)
	}
	revisionIDs := make([]int64, len(rows.recordIDs))
	for index := range rows.recordIDs {
		revisionID, ok := inserted[revisionKey{recordID: rows.recordIDs[index], rowVersion: rows.rowVersions[index]}]
		if !ok {
			return nil, fmt.Errorf("append record revision: record %s version %d was not inserted", rows.recordIDs[index], rows.rowVersions[index])
		}
		revisionIDs[index] = revisionID
	}
	return revisionIDs, nil
}

// conflictFactRows holds validated conflict facts as statement columns, each
// naming the index of its revision.
type conflictFactRows struct {
	revisions      []int
	fieldKeys      []string
	beforePresents []bool
	beforeValues   [][]byte
	afterPresents  []bool
	afterValues    [][]byte
}

func (rows *conflictFactRows) add(revision int, input []RevisionConflictFact) error {
	facts, err := canonicalRevisionConflictFacts(input)
	if err != nil {
		return fmt.Errorf("validate record revision conflict facts: %w", err)
	}
	for _, fact := range facts {
		beforeValue, err := revisionConflictFactValue(fact.BeforeValue, fact.BeforePresent)
		if err != nil {
			return fmt.Errorf("encode record revision conflict fact before value: %w", err)
		}
		afterValue, err := revisionConflictFactValue(fact.AfterValue, fact.AfterPresent)
		if err != nil {
			return fmt.Errorf("encode record revision conflict fact after value: %w", err)
		}
		rows.revisions = append(rows.revisions, revision)
		rows.fieldKeys = append(rows.fieldKeys, fact.FieldKey)
		rows.beforePresents = append(rows.beforePresents, fact.BeforePresent)
		rows.beforeValues = append(rows.beforeValues, beforeValue)
		rows.afterPresents = append(rows.afterPresents, fact.AfterPresent)
		rows.afterValues = append(rows.afterValues, afterValue)
	}
	return nil
}

func (rows conflictFactRows) insertTx(ctx context.Context, tx pgx.Tx, revisionIDs []int64) error {
	if len(rows.fieldKeys) == 0 {
		return nil
	}
	ids := make([]int64, len(rows.revisions))
	for index, revision := range rows.revisions {
		ids[index] = revisionIDs[revision]
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO record_revision_conflict_facts (
    revision_id,
    field_key,
    before_present,
    before_value,
    after_present,
    after_value
)
SELECT fact.revision_id, fact.field_key, fact.before_present, fact.before_value, fact.after_present, fact.after_value
  FROM unnest($1::bigint[], $2::text[], $3::boolean[], $4::jsonb[], $5::boolean[], $6::jsonb[])
       AS fact(revision_id, field_key, before_present, before_value, after_present, after_value)
`, ids, rows.fieldKeys, rows.beforePresents, rows.beforeValues, rows.afterPresents, rows.afterValues); err != nil {
		return fmt.Errorf("append record revision conflict fact: %w", err)
	}
	return nil
}

func revisionConflictFactValue(value any, present bool) ([]byte, error) {
	if !present {
		return nil, nil
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return payload, nil
}

func canonicalRevisionConflictFacts(input []RevisionConflictFact) ([]RevisionConflictFact, error) {
	facts := append([]RevisionConflictFact(nil), input...)
	slices.SortFunc(facts, func(left RevisionConflictFact, right RevisionConflictFact) int {
		return strings.Compare(left.FieldKey, right.FieldKey)
	})
	for index, fact := range facts {
		if strings.TrimSpace(fact.FieldKey) == "" || fact.FieldKey != strings.TrimSpace(fact.FieldKey) {
			return nil, fmt.Errorf("field key %q is invalid", fact.FieldKey)
		}
		if index > 0 && facts[index-1].FieldKey == fact.FieldKey {
			return nil, fmt.Errorf("field key %q is duplicated", fact.FieldKey)
		}
		facts[index].BeforeValue = conflictFactCell(fact.BeforeValue)
		facts[index].AfterValue = conflictFactCell(fact.AfterValue)
	}
	return facts, nil
}

// conflictFactCell keeps the one cell member a conflict compares. A cell may
// also carry the label and base surface of a record it references; those
// describe another record, are read fresh with every row, and are never
// stored, so a stored fact cannot reveal a target that has since gone.
func conflictFactCell(value any) any {
	cell, ok := value.(map[string]any)
	if !ok {
		return value
	}
	stored, present := cell["value"]
	if !present || len(cell) == 1 {
		return value
	}
	return map[string]any{"value": stored}
}
