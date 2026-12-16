package reportcomposition

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// listResourcePage reads at most limit resources of the incident after the
// position, in REQ-RC-031a order, each with its release-bound versions, in one
// statement on one connection. Text keys compare in code point order whatever
// the database's default collation.
func (s *compositionStore) listResourcePage(ctx context.Context, incidentID uuid.UUID, after *listPosition, limit int) ([]resourceView, []listPosition, error) {
	var retired *bool
	var templateID, templateVersion *string
	var compositionID *uuid.UUID
	if after != nil {
		retired, templateID, templateVersion, compositionID = &after.Retired, &after.TemplateID, &after.TemplateVersion, &after.CompositionID
	}
	rows, err := s.db.Query(ctx, `
SELECT c.composition_id, c.incident_id, c.created_by_user_id, c.template_id, c.template_version,
       c.draft_version, c.authored_against_snapshot_id, c.deck_ops, c.diagram_decls, c.authored_texts,
       c.latest_composition_version, c.retired_at, c.created_at, c.updated_at,
       ARRAY(
           SELECT DISTINCT b.composition_version
             FROM report_composition_release_bindings b
            WHERE b.composition_id = c.composition_id
            ORDER BY b.composition_version
       ) AS release_bound_versions
  FROM report_compositions c
 WHERE c.incident_id = $1
   AND ($2::boolean IS NULL
        OR ((c.retired_at IS NOT NULL), c.template_id COLLATE "C", c.template_version COLLATE "C", c.composition_id)
           > ($2::boolean, $3::text COLLATE "C", $4::text COLLATE "C", $5::uuid))
 ORDER BY (c.retired_at IS NOT NULL) ASC, c.template_id COLLATE "C" ASC, c.template_version COLLATE "C" ASC, c.composition_id ASC
 LIMIT $6
`, incidentID, retired, templateID, templateVersion, compositionID, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	views := []resourceView{}
	positions := []listPosition{}
	for rows.Next() {
		var bound []int64
		record, err := scanResource(rows, &bound)
		if err != nil {
			return nil, nil, err
		}
		views = append(views, newResourceView(record, bound))
		positions = append(positions, listPositionOf(record))
	}
	return views, positions, rows.Err()
}

// readResource reads a composition resource in the incident.
func (s *compositionStore) readResource(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID) (resourceRecord, error) {
	return selectResource(ctx, s.db, incidentID, compositionID)
}

// readResourceView is the resource read route's view: the resource in the
// incident and the versions a release binds.
func (s *compositionStore) readResourceView(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID) (resourceView, error) {
	record, err := selectResource(ctx, s.db, incidentID, compositionID)
	if err != nil {
		return resourceView{}, err
	}
	bound, err := releaseBoundVersions(ctx, s.db, compositionID)
	if err != nil {
		return resourceView{}, err
	}
	return newResourceView(record, bound), nil
}

// readIncidentVersion reads an immutable version of a composition in the
// incident. ErrNotFound means the incident holds no such composition
// (REQ-RC-033); errVersionNotFound means the composition holds no such
// version. Versions start at 1, so 0 names none.
func (s *compositionStore) readIncidentVersion(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, compositionVersion int64) (versionRecord, error) {
	return selectIncidentVersion(ctx, s.db, incidentID, compositionID, compositionVersion)
}

// selectIncidentVersion is the one version lookup: the version route,
// validate and preview (in its transaction) all read a version through it.
func selectIncidentVersion(ctx context.Context, q queryer, incidentID uuid.UUID, compositionID uuid.UUID, compositionVersion int64) (versionRecord, error) {
	record, err := scanVersion(q.QueryRow(ctx, versionSelectSQL()+`
  JOIN report_compositions c ON c.composition_id = v.composition_id
 WHERE c.incident_id = $1
   AND v.composition_id = $2
   AND v.composition_version = $3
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
