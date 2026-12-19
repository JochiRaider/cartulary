package queryengine

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	entityports "github.com/JochiRaider/cartulary/internal/modules/entities/projectionports"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

const identitiesViewSchemaID = "cartulary.view.identities.v1"

type IdentityReader struct {
	db dbport.DB
}

func NewIdentityReader(db dbport.DB) *IdentityReader {
	return &IdentityReader{db: db}
}

func (reader *IdentityReader) SelectIdentityQueryProjections(
	ctx context.Context,
	incidentID uuid.UUID,
	query viewschema.QueryMeta,
	window querypage.Window,
) ([]entityports.IdentityQueryProjection, error) {
	if reader == nil || reader.db == nil {
		return nil, fmt.Errorf("query identity projections: database is required")
	}
	sqlText, args, err := buildIdentityQueryPageSQL(incidentID, query, window)
	if err != nil {
		return nil, err
	}
	rows, err := reader.db.Query(ctx, sqlshape.Text(sqlText), args...)
	if err != nil {
		return nil, fmt.Errorf("query identity projections: %w", err)
	}
	defer rows.Close()

	result := make([]entityports.IdentityQueryProjection, 0)
	for rows.Next() {
		row, scanErr := scanIdentityQueryProjection(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate identity projections: %w", err)
	}
	return result, nil
}

func (reader *IdentityReader) SelectIdentityQueryProjectionsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	query viewschema.QueryMeta,
	window querypage.Window,
) ([]entityports.IdentityQueryProjection, error) {
	if reader == nil || tx == nil {
		return nil, fmt.Errorf("query identity projections: database is required")
	}
	sqlText, args, err := buildIdentityQueryPageSQL(incidentID, query, window)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, sqlshape.Text(sqlText), args...)
	if err != nil {
		return nil, fmt.Errorf("query identity projections: %w", err)
	}
	defer rows.Close()

	result := make([]entityports.IdentityQueryProjection, 0)
	for rows.Next() {
		row, scanErr := scanIdentityQueryProjection(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate identity projections: %w", err)
	}
	return result, nil
}

func (reader *IdentityReader) CollectIdentityDerivedFactsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
) ([]entityports.DerivedFact, error) {
	rows, err := tx.Query(ctx, `
SELECT i.record_id, jsonb_build_object(
       'record_id', i.record_id,
       'row_version', i.row_version,
       'display_name', i.display_name,
       'upn', i.upn,
       'email', i.email,
       'sam_account_name', i.sam_account_name,
       'identity_state', i.identity_state,
       'linked_event_count', i.linked_event_count,
       'evidence_count', i.evidence_count,
       'privilege_level', i.privilege_level,
       'mfa_state', i.mfa_state,
       'reset_status', i.reset_status,
       'edited_at', i.edited_at
   )
  FROM identity_grid_projection i
  JOIN records r
    ON r.incident_id = i.incident_id
   AND r.record_id = i.record_id
   AND r.deleted_at IS NULL
 WHERE i.incident_id = $1
 ORDER BY i.record_id
`, incidentID)
	if err != nil {
		return nil, fmt.Errorf("collect identity projection facts: %w", err)
	}
	defer rows.Close()

	facts := make([]entityports.DerivedFact, 0)
	for rows.Next() {
		var (
			recordID uuid.UUID
			raw      []byte
		)
		if err := rows.Scan(&recordID, &raw); err != nil {
			return nil, fmt.Errorf("scan identity projection fact: %w", err)
		}
		value, err := decodeReportingFactObject(raw)
		if err != nil {
			return nil, fmt.Errorf("decode identity projection fact: %w", err)
		}
		facts = append(facts, entityports.DerivedFact{
			RecordID:     recordID,
			RecordType:   "identity",
			ContentClass: "derived_analytic",
			Value:        value,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate identity projection facts: %w", err)
	}
	return facts, nil
}

var identitySortExpressions = map[string]sqlshape.Fragment{
	"record_id":                   sqlshape.Literal("p.record_id"),
	"identity.display_name":       sqlshape.Literal("p.display_name"),
	"identity.upn":                sqlshape.Literal("p.upn"),
	"identity.email":              sqlshape.Literal("p.email"),
	"identity.sam_account_name":   sqlshape.Literal("p.sam_account_name"),
	"identity.identity_state":     sqlshape.Literal("p.identity_state"),
	"identity.linked_event_count": sqlshape.Literal("p.linked_event_count"),
	"identity.evidence_count":     sqlshape.Literal("p.evidence_count"),
	"identity.privilege_level":    sqlshape.Literal("p.privilege_level"),
	"identity.mfa_state":          sqlshape.Literal("p.mfa_state"),
	"identity.reset_status":       sqlshape.Literal("p.reset_status"),
	"identity.edited_at":          sqlshape.Literal("p.edited_at"),
}

// identityTextExpr resolves an identity field the text predicate reads (Core
// 01 REQ-01-719) to its row-local expression in the identity projection.
func identityTextExpr(fieldKey string) (sqlshape.Fragment, bool) {
	expression, ok := identitySortExpressions[fieldKey]
	return expression, ok
}

func buildIdentityQueryPageSQL(
	incidentID uuid.UUID,
	query viewschema.QueryMeta,
	window querypage.Window,
) (sqlshape.Fragment, []any, error) {
	var builder sqlshape.Builder
	builder.Write(sqlshape.Literal(`
SELECT
    p.record_id,
    p.identity_state,
    p.linked_event_count,
    p.evidence_count,
    p.privilege_level,
    p.mfa_state,
    p.reset_status
  FROM identity_grid_projection p
  JOIN records r
    ON r.record_id = p.record_id
   AND r.incident_id = p.incident_id
 WHERE p.incident_id = $1
   AND r.deleted_at IS NULL
   AND p.identity_state IN ('stub', 'canonical')`))
	args := []any{incidentID}
	if len(window.TargetRecordIDs) > 0 {
		args = append(args, window.TargetRecordIDs)
		builder.Write(sqlshape.Literal(" AND p.record_id = ANY($2::uuid[])"))
	}

	for _, filter := range querypage.ComparisonFilters(identitiesViewSchemaID, query.Filters) {
		if viewschema.IsRelatedRecordPredicate(filter.FieldKey) {
			if err := appendRelatedRecordFilter(&builder, &args, sqlshape.Literal("p.record_id"), nil, filter); err != nil {
				return sqlshape.Fragment{}, nil, err
			}
			continue
		}
		if viewschema.IsFullTextPredicate(filter.FieldKey) {
			sources, err := fullTextSourceExprs(identitiesViewSchemaID, filter.FieldKey, identityTextExpr)
			if err != nil {
				return sqlshape.Fragment{}, nil, err
			}
			if err := appendFullTextFilter(&builder, &args, sources, filter); err != nil {
				return sqlshape.Fragment{}, nil, err
			}
			continue
		}
		if viewschema.IsRecordIDPredicate(filter.FieldKey) {
			if err := appendRecordIDFilter(&builder, &args, sqlshape.Literal("p.record_id"), filter); err != nil {
				return sqlshape.Fragment{}, nil, err
			}
			continue
		}
		var expression sqlshape.Fragment
		switch filter.FieldKey {
		case "identity.identity_state":
			expression = sqlshape.Literal("p.identity_state")
		case "identity.privilege_level":
			expression = sqlshape.Literal("p.privilege_level")
		case "identity.mfa_state":
			expression = sqlshape.Literal("p.mfa_state")
		case "identity.reset_status":
			expression = sqlshape.Literal("p.reset_status")
		default:
			return sqlshape.Fragment{}, nil, fmt.Errorf("identity query filter field %q not mapped", filter.FieldKey)
		}
		if err := appendScalarFilter(&builder, &args, identitiesViewSchemaID, Field{Key: filter.FieldKey, Kind: FieldKindText, Expr: expression}, filter); err != nil {
			return sqlshape.Fragment{}, nil, err
		}
	}

	fields := entityPageFields(identitiesViewSchemaID, identitySortExpressions)
	if err := querypage.AppendWindow(&builder, &args, query.Sort, fields, window); err != nil {
		return sqlshape.Fragment{}, nil, err
	}
	return builder.Fragment(), args, nil
}

func scanIdentityQueryProjection(scanner interface{ Scan(...any) error }) (entityports.IdentityQueryProjection, error) {
	var (
		row              entityports.IdentityQueryProjection
		privilegeLevel   pgtype.Text
		mfaState         pgtype.Text
		resetStatus      pgtype.Text
		linkedEventCount int32
		evidenceCount    int32
	)
	if err := scanner.Scan(
		&row.RecordID,
		&row.IdentityState,
		&linkedEventCount,
		&evidenceCount,
		&privilegeLevel,
		&mfaState,
		&resetStatus,
	); err != nil {
		return entityports.IdentityQueryProjection{}, fmt.Errorf("scan identity projection query row: %w", err)
	}
	row.LinkedEventCount = int(linkedEventCount)
	row.EvidenceCount = int(evidenceCount)
	row.PrivilegeLevel = queryTextPointer(privilegeLevel)
	row.MFAState = queryTextPointer(mfaState)
	row.ResetStatus = queryTextPointer(resetStatus)
	return row, nil
}
