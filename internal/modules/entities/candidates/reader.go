// Package candidates owns non-mutating, incident-scoped entity discovery.
package candidates

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/listquery"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

type Candidate struct {
	RecordID    uuid.UUID `json:"record_id"`
	RowVersion  int64     `json:"row_version"`
	EntityType  string    `json:"entity_type"`
	DisplayName string    `json:"display_name"`
}
type Position struct {
	DisplayName string
	RecordID    uuid.UUID
}
type Request struct {
	IncidentID uuid.UUID
	EntityType string
	Search     string // canonical list_search_v1 tokens, validated by the route
	Limit      int
	After      *Position
}
type Page struct {
	Candidates []Candidate
	Next       *Position
}
type PageReader interface {
	Page(context.Context, Request) (Page, error)
}
type Reader struct{ db dbport.DB }

func NewReader(db dbport.DB) *Reader { return &Reader{db: db} }

// Page starts at the public keyset boundary. Browsing needs only one
// bounded statement. During search the forward-only cursor keeps one
// ordered scan between bounded fetches. Rollback closes the cursor before
// the route checks authority again, including after an early match.
func (r *Reader) Page(ctx context.Context, request Request) (Page, error) {
	if request.Limit < 1 || request.Limit > pagination.MaxLimit || (request.EntityType != "host" && request.EntityType != "identity") {
		return Page{}, errors.New("invalid candidate request")
	}
	if err := ctx.Err(); err != nil {
		return Page{}, err
	}
	var name *string
	var id *uuid.UUID
	if request.After != nil {
		name = &request.After.DisplayName
		id = &request.After.RecordID
	}
	tokens := strings.Fields(request.Search)
	statement := sourceStatement(request.EntityType, len(tokens) > 0)
	scan := candidateScan{request: request, tokens: tokens, matches: make([]Candidate, 0, request.Limit+1)}
	if len(tokens) == 0 {
		rows, err := r.db.Query(ctx, sqlshape.CommandText(statement), request.IncidentID, name, id, request.Limit+1)
		if err != nil {
			return Page{}, err
		}
		if err := scan.readBatch(ctx, rows); err != nil {
			return Page{}, err
		}
	} else {
		tx, err := r.db.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
		if err != nil {
			return Page{}, err
		}
		defer tx.Rollback(context.WithoutCancel(ctx))
		if _, err := tx.Exec(ctx, sqlshape.CommandText(statement), request.IncidentID, name, id); err != nil {
			return Page{}, err
		}
		for len(scan.matches) <= request.Limit {
			rows, err := tx.Query(ctx, "FETCH FORWARD 100 FROM candidate_scan")
			if err != nil {
				return Page{}, err
			}
			if err := scan.readBatch(ctx, rows); err != nil {
				return Page{}, err
			}
			if rows.CommandTag().RowsAffected() < 100 {
				break
			}
		}
	}
	matches := scan.matches
	if len(matches) <= request.Limit {
		return Page{Candidates: matches}, nil
	}
	last := matches[request.Limit-1]
	return Page{Candidates: matches[:request.Limit], Next: &Position{DisplayName: last.DisplayName, RecordID: last.RecordID}}, nil
}

// Source rows for one candidate are contiguous in (sort key, record ID)
// order, even across FETCH boundaries. A match is emitted at most once.
type candidateScan struct {
	request Request
	tokens  []string
	matches []Candidate
	current uuid.UUID
	matcher listquery.SearchMatcher
	matched bool
	started bool
}

func (s *candidateScan) readBatch(ctx context.Context, rows pgx.Rows) error {
	defer rows.Close()
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var c Candidate
		var values []string
		if err := rows.Scan(&c.RecordID, &c.RowVersion, &c.DisplayName, &values); err != nil {
			return err
		}
		if !s.started || s.current != c.RecordID {
			s.started = true
			s.current = c.RecordID
			s.matcher.Reset(s.tokens)
			s.matched = false
		}
		if !s.matched && s.matcher.Include(values...) {
			s.matched = true
			c.EntityType = s.request.EntityType
			s.matches = append(s.matches, c)
			if len(s.matches) > s.request.Limit {
				break
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	return ctx.Err()
}

// Sort only keys and the entity's own fields. Keep the membership check
// outside the single-row primary-key lookup, so even a freshly populated
// incident cannot induce one incident-wide record scan per candidate.
// The outer projection hydrates aliases and identifiers after the sort.
func sourceStatement(kind string, search bool) sqlshape.Statement {
	source := sqlshape.Literal("FROM hosts e")
	state := sqlshape.Literal("e.host_state")
	fields := sqlshape.Literal("ARRAY[e.display_name,e.hostname,e.fqdn,e.aad_device_id]")
	if kind == "identity" {
		source = sqlshape.Literal("FROM identities e")
		state = sqlshape.Literal("e.identity_state")
		fields = sqlshape.Literal("ARRAY[e.display_name,e.upn,e.email::text,e.sam_account_name,e.sid,e.aad_object_id]")
	}
	key := querypage.FoldSQL(sqlshape.Literal("e.display_name"))
	boundary := querypage.FoldSQL(sqlshape.Literal("$2::text"))
	eligible := sqlshape.Format(`%s JOIN LATERAL (
   SELECT incident_id,row_version,deleted_at FROM records WHERE record_id=e.record_id LIMIT 1
 ) r ON r.incident_id=e.incident_id
 WHERE e.incident_id=$1 AND r.deleted_at IS NULL
   AND %s IN ('stub','canonical') AND e.merged_into_record_id IS NULL
   AND ($2::text IS NULL OR (%s,e.record_id)>(%s,$3::uuid))
`, source, state, key, boundary)
	if !search {
		return sqlshape.Command(`SELECT e.record_id,r.row_version,e.display_name,NULL::text[]
 %s ORDER BY %s,e.record_id LIMIT $4`, eligible, key)
	}
	return sqlshape.Command(`DECLARE candidate_scan NO SCROLL CURSOR FOR WITH ordered AS (
 SELECT e.record_id,r.row_version,e.display_name,%s AS fields,%s AS sort_key
 %s ORDER BY sort_key,e.record_id
)
SELECT b.record_id,b.row_version,b.display_name,part.fields
 FROM ordered b CROSS JOIN LATERAL (
  SELECT array_remove(b.fields,NULL) AS fields
  UNION ALL
  SELECT ARRAY[raw_text] FROM entity_aliases WHERE incident_id=$1 AND record_id=b.record_id AND entity_type=%s AND deleted_at IS NULL
  UNION ALL
  SELECT ARRAY[raw_value] FROM entity_preserved_identifiers WHERE incident_id=$1 AND record_id=b.record_id AND entity_type=%s AND deleted_at IS NULL AND classification IN ('exact_match_reuse','suggestion_only')
 ) part ORDER BY b.sort_key,b.record_id`, fields, key, eligible, sqlshape.Quote(kind), sqlshape.Quote(kind))
}
