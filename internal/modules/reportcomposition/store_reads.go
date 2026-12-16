package reportcomposition

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The list page statements. Each reads resources of the incident in
// REQ-RC-031a order, each with its release-bound versions, in one statement
// on one connection. Text keys compare in code point order whatever the
// database's default collation. The order is the key of
// report_compositions_list_order_idx, so a page reads the index from its
// position: the next page's position is an index condition, which a
// "$n IS NULL OR" form would turn into a filter over every earlier row.
const (
	listPageSelect = `
SELECT ` + metadataColumns + `,` + releaseBoundColumn + `
  FROM report_compositions c
 WHERE c.incident_id = $1`
	listPageOrder = `
 ORDER BY (c.retired_at IS NOT NULL), c.template_id COLLATE "C", c.template_version COLLATE "C", c.composition_id
 LIMIT $2`
	listFirstPageQuery = listPageSelect + listPageOrder
	listNextPageQuery  = listPageSelect + `
   AND ((c.retired_at IS NOT NULL), c.template_id COLLATE "C", c.template_version COLLATE "C", c.composition_id)
       > ($3::boolean, $4::text COLLATE "C", $5::text COLLATE "C", $6::uuid)` + listPageOrder
)

// listResourcePage reads at most limit resources of the incident after the
// position, or from the start when it is nil.
func (s *compositionStore) listResourcePage(ctx context.Context, incidentID uuid.UUID, after *listPosition, limit int) ([]listItemView, []listPosition, error) {
	var rows pgx.Rows
	var err error
	if after == nil {
		rows, err = s.db.Query(ctx, listFirstPageQuery, incidentID, limit)
	} else {
		rows, err = s.db.Query(ctx, listNextPageQuery, incidentID, limit, after.Retired, after.TemplateID, after.TemplateVersion, after.CompositionID)
	}
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	views := []listItemView{}
	positions := []listPosition{}
	for rows.Next() {
		var bound []int64
		record, err := scanMetadata(rows, &bound)
		if err != nil {
			return nil, nil, err
		}
		views = append(views, newListItemView(record, bound))
		positions = append(positions, listPositionOf(record))
	}
	return views, positions, rows.Err()
}

// validateSource answers a validate request (Table 12-B). It reads what the
// request's source needs and nothing more: the resource with its draft for a
// draft source; for a version or an inline source, the resource's metadata,
// which binds the source, and for a version the selected version.
func (s *compositionStore) validateSource(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, request validateRequest) (validationSummary, error) {
	if request.SourceKind == sourceKindDraft {
		record, err := selectResource(ctx, s.db, incidentID, compositionID)
		if err != nil {
			return validationSummary{}, err
		}
		return validationSummaryForResource(record), nil
	}
	record, err := scanMetadata(s.db.QueryRow(ctx, `
SELECT `+metadataColumns+`
  FROM report_compositions
 WHERE incident_id = $1
   AND composition_id = $2`, incidentID, compositionID))
	if err != nil {
		return validationSummary{}, err
	}
	if request.SourceKind == sourceKindInline {
		return validateInlineComposition(record, request.InlineComposition)
	}
	version, err := selectIncidentVersion(ctx, s.db, incidentID, compositionID, *request.CompositionVersion)
	if err != nil {
		return validationSummary{}, err
	}
	return validationSummaryForVersion(record, version)
}

// releaseBoundColumn is the release-bound versions of the composition row
// aliased c, read in the statement that reads the row, so a binding that
// commits meanwhile is in both or in neither.
const releaseBoundColumn = `
       ARRAY(
           SELECT DISTINCT b.composition_version
             FROM report_composition_release_bindings b
            WHERE b.composition_id = c.composition_id
            ORDER BY b.composition_version
       ) AS release_bound_versions`

// readResourceView is the resource read route's view: the resource in the
// incident and the versions a release binds, in one statement (G-43 (d)).
func (s *compositionStore) readResourceView(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID) (resourceView, error) {
	var bound []int64
	record, err := scanResource(s.db.QueryRow(ctx, `
SELECT `+resourceColumns+`,`+releaseBoundColumn+`
  FROM report_compositions c
 WHERE c.incident_id = $1
   AND c.composition_id = $2`, incidentID, compositionID), &bound)
	if err != nil {
		return resourceView{}, err
	}
	return newResourceView(record, bound)
}

// readVersionView is the version route's view: the version in the incident
// and whether a release binds it.
func (s *compositionStore) readVersionView(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, compositionVersion int64) (versionView, error) {
	version, err := selectIncidentVersion(ctx, s.db, incidentID, compositionID, compositionVersion)
	if err != nil {
		return versionView{}, err
	}
	var bound bool
	if err := s.db.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM report_composition_release_bindings
     WHERE composition_id = $1
       AND composition_version = $2
       AND composition_sha256 = $3
)`, version.CompositionID, version.CompositionVersion, version.CompositionSHA256).Scan(&bound); err != nil {
		return versionView{}, err
	}
	return newVersionView(version, bound), nil
}

// selectIncidentVersion is the one version lookup: the version route,
// validate and preview (in its transaction) all read a version through it.
// ErrNotFound means the incident holds no such composition (REQ-RC-033);
// errVersionNotFound means the composition holds no such version. Versions
// start at 1, so 0 names none.
func selectIncidentVersion(ctx context.Context, q queryer, incidentID uuid.UUID, compositionID uuid.UUID, compositionVersion int64) (versionRecord, error) {
	record, err := scanVersion(q.QueryRow(ctx, `
SELECT `+versionColumns+`
  FROM report_composition_versions
 WHERE composition_id = $2
   AND composition_version = $3
   AND EXISTS (
       SELECT 1
         FROM report_compositions
        WHERE incident_id = $1
          AND composition_id = $2
   )
`, incidentID, compositionID, compositionVersion))
	if !errors.Is(err, ErrNotFound) {
		return record, err
	}
	var held bool
	if err := q.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM report_compositions
     WHERE incident_id = $1
       AND composition_id = $2
)`, incidentID, compositionID).Scan(&held); err != nil {
		return versionRecord{}, err
	}
	if held {
		return versionRecord{}, errVersionNotFound
	}
	return versionRecord{}, ErrNotFound
}
