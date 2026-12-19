package reporting

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	sqlc "github.com/JochiRaider/cartulary/internal/gen/sql"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/outputcontract"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/listquery"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// releaseListRoute binds a release list cursor to this route.
const releaseListRoute = "reporting.incident_releases.list"

const (
	cursorLastCreatedAt = "last_created_at"
	cursorLastReleaseID = "last_release_id"
)

// releaseListPosition is a release's place in REQ-01-478a's order:
// created_at descending, then release_id descending.
type releaseListPosition struct {
	CreatedAt time.Time
	ReleaseID uuid.UUID
}

func (position releaseListPosition) cursorPosition() map[string]string {
	return map[string]string{
		cursorLastCreatedAt: position.CreatedAt.UTC().Format(time.RFC3339Nano),
		cursorLastReleaseID: position.ReleaseID.String(),
	}
}

func releaseListPositionFromCursor(cursor pagination.Cursor) (releaseListPosition, bool) {
	if cursor.Mode != pagination.ModeKeyset || len(cursor.Position) != 2 {
		return releaseListPosition{}, false
	}
	createdAt, err := time.Parse(time.RFC3339Nano, cursor.Position[cursorLastCreatedAt])
	if err != nil {
		return releaseListPosition{}, false
	}
	releaseID, err := uuid.Parse(cursor.Position[cursorLastReleaseID])
	if err != nil || releaseID.String() != cursor.Position[cursorLastReleaseID] {
		return releaseListPosition{}, false
	}
	return releaseListPosition{CreatedAt: createdAt, ReleaseID: releaseID}, true
}

// handleListIncidentReleases serves REQ-01-478a: a Core cursor page of the
// incident's releases in every state, newest first.
func (s *Service) handleListIncidentReleases(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	incident, apiErr := admittedPathUUID(r, "incident_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.app.requireIncidentMembership(r.Context(), incident, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// Core 01 REQ-01-583 and REQ-01-707 step 5: the list query is route
	// handling, decided after the incident's visibility. The route declares
	// no list-query members.
	query, queryErr := listquery.Parse(r.URL.RawQuery, listquery.Config{})
	if queryErr != nil {
		if queryErr.Kind == listquery.ErrorKindPagination {
			writeAPIError(w, r, invalidReleaseListPagination(queryErr.ReasonCode))
			return
		}
		writeAPIError(w, r, &httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_list_query", Message: "invalid list query", Details: map[string]any{"reason_code": queryErr.ReasonCode}})
		return
	}
	binding, cursor, reason := s.cursorCodec.ResolveListRequest(query.Values, releaseListRoute, principal.User.ID.String(), map[string]string{"incident_id": incident.String()})
	if reason != "" {
		writeAPIError(w, r, invalidReleaseListPagination(reason))
		return
	}
	var after *releaseListPosition
	if cursor != nil {
		position, ok := releaseListPositionFromCursor(*cursor)
		if !ok {
			writeAPIError(w, r, invalidReleaseListPagination(pagination.ReasonInvalidCursorToken))
			return
		}
		after = &position
	}
	// One row past the page says whether another page follows.
	records, err := s.app.store.listIncidentReleases(r.Context(), incident, after, binding.Limit+1)
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	var next *string
	if len(records) > binding.Limit {
		records = records[:binding.Limit]
		last := records[len(records)-1]
		token, err := s.cursorCodec.Encode(pagination.Cursor{
			Version:     pagination.CursorVersion,
			Mode:        pagination.ModeKeyset,
			Route:       binding.Route,
			ActorUserID: binding.ActorUserID,
			Limit:       binding.Limit,
			Scope:       binding.Scope,
			Position:    releaseListPosition{CreatedAt: last.CreatedAt, ReleaseID: last.ReleaseID}.cursorPosition(),
		})
		if err != nil {
			writeAPIError(w, r, internalAPIError(err))
			return
		}
		next = &token
	}
	resources := make([]map[string]any, 0, len(records))
	for _, record := range records {
		resources = append(resources, releaseResource(record))
	}
	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccessWithPaging(w, r, http.StatusOK, map[string]any{"releases": resources}, httpapi.PagingMeta{Limit: binding.Limit, HasMore: next != nil, NextCursor: next})
}

func invalidReleaseListPagination(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_pagination_request", Details: map[string]any{"reason_code": reasonCode}}
}

// listIncidentReleases reads at most limit releases of the incident after
// the given position, in REQ-01-478a's order.
func (s *Store) listIncidentReleases(ctx context.Context, incident uuid.UUID, after *releaseListPosition, limit int) ([]ReleaseRecord, error) {
	params := sqlc.ListIncidentReportingReleasesParams{IncidentID: pgUUID(incident), PageLimit: int32(limit)}
	if after != nil {
		params.AfterCreatedAt = pgtype.Timestamptz{Time: after.CreatedAt, Valid: true}
		params.AfterReleaseID = pgUUID(after.ReleaseID)
	}
	rows, err := sqlc.New(s.pool).ListIncidentReportingReleases(ctx, params)
	if err != nil {
		return nil, err
	}
	records := make([]ReleaseRecord, 0, len(rows))
	for _, row := range rows {
		record, err := releaseRecordFromSQL(row)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

// releaseFileExtensions names the saved file of each rendered media type a
// release can have (REQ-01-478b).
var releaseFileExtensions = map[string]string{
	"application/pdf": ".pdf",
	"image/svg+xml":   ".svg",
}

// handleGetReleaseContent serves REQ-01-478b: the release's rendered file,
// streamed in chunks and checked against its record while it is sent.
// Authorization and file selection share one read transaction, which ends
// before the file streams; each chunk is then read in a statement of its own,
// so the stream holds no database connection while it waits on the client.
func (s *Service) handleGetReleaseContent(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	releaseID, apiErr := admittedPathUUID(r, "release_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	ctx := r.Context()
	tx, err := s.app.store.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	file, apiErr := s.app.admitReleaseContentTx(ctx, tx, principal.User.ID, releaseID, func() *httpapi.APIError {
		// REQ-01-707 step 5: the singleton-read query check is route
		// handling, after the release's visibility.
		return httpapi.ValidateSingletonReadQuery(r.URL.Query())
	})
	rollbackSnapshotTx(tx)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if err := s.slideSessionIfNeeded(ctx, &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	httpapi.WriteAttachment(w, httpapi.Attachment{
		MediaType: file.MediaType,
		Filename:  "release-" + releaseID.String() + releaseFileExtensions[file.MediaType],
		Size:      file.SizeBytes,
		Body:      openReleaseFile(ctx, s.app.store.pool, releaseID, file),
	})
}

// admitReleaseContentTx decides, in tx, whether the actor may read the
// release's rendered file, and returns its record. Visibility comes first;
// then the request query; then the release's state and output options.
func (s *ApplicationService) admitReleaseContentTx(ctx context.Context, tx pgx.Tx, actor, releaseID uuid.UUID, checkQuery func() *httpapi.APIError) (RenderBundleManifestFile, *httpapi.APIError) {
	record, err := getReleaseRecordTx(ctx, tx, releaseID)
	if errors.Is(err, ErrNotFound) {
		return RenderBundleManifestFile{}, &httpapi.APIError{Status: http.StatusNotFound, Code: "release_not_found", Details: map[string]any{}}
	}
	if err != nil {
		return RenderBundleManifestFile{}, internalAPIError(err)
	}
	grant, err := s.incidentAccess.CheckReadTx(ctx, tx, record.IncidentID, actor, admission.Requirement{AllowedRoles: admission.RolesMember, Lifecycle: admission.LifecycleAny})
	if _, apiErr := reportingAdmissionResult(grant, err, "member"); apiErr != nil {
		return RenderBundleManifestFile{}, releaseVisibilityError(apiErr)
	}
	if apiErr := checkQuery(); apiErr != nil {
		return RenderBundleManifestFile{}, apiErr
	}
	switch record.ReleaseState {
	case ReleaseStateRenderFailed:
		return RenderBundleManifestFile{}, releaseStateConflict("render_failed")
	case ReleaseStateInvalidated:
		return RenderBundleManifestFile{}, releaseStateConflict("already_invalidated")
	}
	options, optionsErr := outputcontract.DecodeAdmitted(record.OutputOptions, record.OutputKind, record.ReleaseScope)
	if optionsErr != nil {
		return RenderBundleManifestFile{}, internalAPIError(fmt.Errorf("reporting: release %s output options: %w", releaseID, optionsErr))
	}
	rendered, ok := renderedFileSelector(record.OutputKind, options)
	if !ok {
		return RenderBundleManifestFile{}, releaseStateConflict("no_rendered_file")
	}
	path := rendered.path
	if rendered.besidePrimary {
		var primary string
		if err := tx.QueryRow(ctx, `SELECT primary_bundle_path FROM reporting_render_bundles WHERE release_id=$1`, releaseID).Scan(&primary); err != nil {
			return RenderBundleManifestFile{}, internalAPIError(fmt.Errorf("reporting: release %s has no render bundle: %w", releaseID, err))
		}
		source, isDiagram := strings.CutSuffix(primary, ".mmd")
		if !isDiagram {
			return RenderBundleManifestFile{}, internalAPIError(fmt.Errorf("reporting: release %s primary path %q is not a diagram source", releaseID, primary))
		}
		path = source + ".svg"
	}
	var file RenderBundleManifestFile
	err = tx.QueryRow(ctx, `SELECT bundle_path,role,media_type,file_sha256,size_bytes FROM reporting_render_bundle_files WHERE release_id=$1 AND bundle_path=$2 AND role=$3 AND media_type=$4`,
		releaseID, path, rendered.role, rendered.mediaType).Scan(&file.Path, &file.Role, &file.MediaType, &file.SHA256, &file.SizeBytes)
	if err != nil {
		return RenderBundleManifestFile{}, internalAPIError(fmt.Errorf("reporting: release %s has no %s file at %q: %w", releaseID, rendered.role, path, err))
	}
	return file, nil
}

// renderedFile names the bundle member a release serves (Reporting
// REQ-RPT-107b, Table 22-B).
type renderedFile struct {
	role      string
	mediaType string
	// path is the member's fixed path; besidePrimary instead derives it from
	// the primary diagram's source path.
	path          string
	besidePrimary bool
}

// renderedFileSelector returns the member a release of this kind serves, or
// false when its output options left that output out.
func renderedFileSelector(kind string, options renderOutputOptions) (renderedFile, bool) {
	switch {
	case options.SourceOnly:
		return renderedFile{}, false
	case kind == OutputKindSlidev && options.PDF:
		return renderedFile{role: renderBundleRoleRenderedPDF, mediaType: "application/pdf", path: "deck.pdf"}, true
	case kind == OutputKindMermaid && options.SVG:
		return renderedFile{role: renderBundleRoleRenderedSVG, mediaType: "image/svg+xml", besidePrimary: true}, true
	}
	return renderedFile{}, false
}
