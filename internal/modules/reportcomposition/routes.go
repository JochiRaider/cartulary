package reportcomposition

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
	"github.com/JochiRaider/cartulary/internal/platform/listquery"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// Route keys: each names a route's idempotency scope, or the list's cursor
// binding.
const (
	routeKeyList         = "report_compositions.list"
	routeKeyCreate       = "report_compositions.create"
	routeKeyUpdate       = "report_compositions.update"
	routeKeyRetire       = "report_compositions.retire"
	routeKeyExportList   = "report_compositions.exports.list"
	routeKeyExportStart  = "report_compositions.exports.start"
	routeKeyExportDelete = "report_compositions.exports.delete"
)

// minimumRole is a Table 6-A minimum incident role.
type minimumRole struct {
	roles admission.RoleSet
	name  string
}

var (
	viewerRole = minimumRole{roles: admission.RolesMember, name: "member"}
	// editorRole is editor or higher: Table 6-A's editor, with reviewer and
	// admin above it (AC-689).
	editorRole = minimumRole{roles: admission.RolesEditorReviewerAdmin, name: "editor|reviewer|admin"}
)

// operation is one Table 6-A route: its minimum role, whether its path names
// a composition and an export, whether it takes a JSON body, and what it
// does once admitted. serve takes every operation through the same steps.
type operation struct {
	role        minimumRole
	composition bool
	export      bool
	download    bool
	body        bool
	run         func(*routeService, *call) (answer, error)
}

var operations = map[string]operation{
	"listReportCompositions":            {role: viewerRole, run: (*routeService).list},
	"createReportComposition":           {role: editorRole, body: true, run: (*routeService).create},
	"getReportComposition":              {role: viewerRole, composition: true, run: (*routeService).get},
	"updateReportCompositionDraft":      {role: editorRole, composition: true, body: true, run: (*routeService).save},
	"retireReportComposition":           {role: editorRole, composition: true, body: true, run: (*routeService).retire},
	"startReportCompositionExport":      {role: editorRole, composition: true, body: true, run: (*routeService).startExport},
	"listReportCompositionExports":      {role: viewerRole, composition: true, run: (*routeService).listExports},
	"getReportCompositionExport":        {role: viewerRole, composition: true, export: true, run: (*routeService).getExport},
	"getReportCompositionExportContent": {role: viewerRole, composition: true, export: true, download: true, run: (*routeService).downloadExport},
	"deleteReportCompositionExport":     {role: editorRole, composition: true, export: true, body: true, run: (*routeService).deleteExport},
}

// call is an admitted request.
type call struct {
	request       *http.Request
	readTx        pgx.Tx
	actor         uuid.UUID
	incidentID    uuid.UUID
	compositionID uuid.UUID
	exportID      uuid.UUID
	body          requestBody
	// clientTxnID is a mutation's idempotency key, which its decoder sets,
	// for a client_txn_conflict answer.
	clientTxnID string
}

func (c *call) context() context.Context { return c.request.Context() }

// answer is an operation's success: its status and payload, and the list's
// paging; or a file to stream.
type answer struct {
	status     int
	payload    any
	paging     *httpapi.PagingMeta
	attachment *httpapi.Attachment
}

func mutated(result mutationResult, err error) (answer, error) {
	return answer{status: result.status, payload: result.payload}, err
}

type routeService struct {
	store          *compositionStore
	incidentAccess *admission.Checker
	authStore      *authn.Store
	cursorCodec    *pagination.Codec
	runner         ExportJobRunner
	now            func() time.Time
}

// Options are what the deck routes and the export worker use besides the
// route dependency set. Every member is required.
type Options struct {
	// Intents announces every committed change (REQ-RC-140).
	Intents ResourceIntentAppender
	// JobAdmission admits export Jobs in the start route's transaction.
	JobAdmission interface {
		exportJobAdmission
		ExportJobTransactions
	}
	// JobManager reports on a running export Job.
	JobManager ExportJobManager
	// JobRunner runs the export worker and is woken for each new Job.
	JobRunner ExportJobRunner
	// JobFinalizer ends export Jobs with their owner state.
	JobFinalizer ExportJobFinalizer
	// Images reads the evidence files of image blocks.
	Images ImageReader
	// Renderer is the installed renderer under the render sandbox.
	Renderer DeckRenderRuntime
}

func (o Options) validate() error {
	if o.Intents == nil || o.JobAdmission == nil || o.JobManager == nil || o.JobRunner == nil ||
		o.JobFinalizer == nil || o.Images == nil || o.Renderer == nil {
		return errors.New("report composition routes require every option")
	}
	return nil
}

// RegisterRoutes binds the deck routes for central admission (Core 01
// REQ-01-707), and registers the export worker with the Job runner. The
// registry authenticates by each operation's declared security and admits
// incident_id, composition_id and export_id before a handler runs. A
// malformed value receives the parameter's declared not-found response,
// which carries its validation code.
func RegisterRoutes(options Options) httpapi.RouteRegistrar {
	return func(mux *http.ServeMux, deps httpapi.DependencySet) error {
		if err := options.validate(); err != nil {
			return err
		}
		if deps.CursorCodec == nil {
			return errors.New("report composition routes require the pagination cursor codec")
		}
		now := deps.Now
		if now == nil {
			now = func() time.Time { return time.Now().UTC() }
		}
		db := deps.PostgresHandle()
		worker := &exportWorker{
			db: db, intents: options.Intents, transactions: options.JobAdmission, manager: options.JobManager,
			finalizer: options.JobFinalizer, images: options.Images, renderer: options.Renderer, now: now, ticks: everySecond,
		}
		if err := options.JobRunner.RegisterHandler(ExportWorkerKind, worker.handle); err != nil {
			return err
		}
		service := &routeService{
			store:          newCompositionStore(db, options.Intents, options.JobAdmission),
			incidentAccess: admission.NewChecker(db),
			authStore:      authn.NewStore(db),
			cursorCodec:    deps.CursorCodec,
			runner:         options.JobRunner,
			now:            now,
		}
		handlers := make(map[string]http.HandlerFunc, len(operations))
		for operationID, op := range operations {
			handlers[operationID] = service.handler(op)
		}
		return httpapi.BindAdmittedOwnerRoutes(mux, deps, "module.reportcomposition", handlers)
	}
}

func (s *routeService) handler(op operation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := s.serve(r, op)
		switch {
		case err != nil:
			httpapi.WriteAPIError(w, r, failure(err))
		case result.attachment != nil:
			httpapi.WriteAttachment(w, *result.attachment)
		case result.paging != nil:
			_ = httpapi.WriteSuccessWithPaging(w, r, result.status, result.payload, *result.paging)
		default:
			_ = httpapi.WriteSuccess(w, r, result.status, result.payload)
		}
	}
}

// serve runs an operation. Central admission has authenticated the caller
// and admitted the path (REQ-01-707 steps 2 and 3); their absence is a
// binding error. The incident's visibility and the route's minimum role come
// next, then the body, then the operation, and a success slides the session.
func (s *routeService) serve(r *http.Request, op operation) (answer, error) {
	principal, authenticated := httpauth.AdmittedPrincipal(r)
	incidentID, identified := httpapi.PathUUID(r, "incident_id")
	c := &call{request: r, actor: principal.User.ID, incidentID: incidentID}
	if op.composition {
		var named bool
		c.compositionID, named = httpapi.PathUUID(r, "composition_id")
		identified = identified && named
	}
	if op.export {
		var named bool
		c.exportID, named = httpapi.PathUUID(r, "export_id")
		identified = identified && named
	}
	if !authenticated || !identified {
		return answer{}, errors.New("report composition route was not admitted centrally")
	}
	result, err := s.execute(c, op)
	if errors.Is(err, authn.ErrClientTxnConflict) {
		return answer{}, core(httpapi.ClientTxnConflictError(c.clientTxnID))
	}
	if err != nil {
		return answer{}, err
	}
	if err := httpauth.SlideSessionIfNeeded(r.Context(), s.authStore, &principal, s.now); err != nil {
		// A download opened for this answer is not written, so it closes here.
		if result.attachment != nil {
			_ = result.attachment.Body.Close()
		}
		return answer{}, err
	}
	return result, nil
}

// execute scopes the selection snapshot to the operation. Session renewal
// can then acquire a connection even when the pool has only one slot.
func (s *routeService) execute(c *call, op operation) (answer, error) {
	// For a download, hold one snapshot from the visibility gate through
	// file selection. The attachment itself only borrows the pool.
	if op.download {
		tx, err := s.store.db.BeginTx(c.context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
		if err != nil {
			return answer{}, err
		}
		defer tx.Rollback(context.WithoutCancel(c.context()))
		c.readTx = tx
	}
	if err := s.requireRole(c, op.role); err != nil {
		return answer{}, err
	}
	if op.body {
		raw, apiErr := httpapi.AdmitJSONBody(c.request)
		if apiErr != nil {
			return answer{}, core(apiErr)
		}
		body, rejected := admitBody(raw)
		if rejected != nil {
			return answer{}, rejected
		}
		c.body = body
	}
	return op.run(s, c)
}

// requireRole is the incident gate (Core 01 REQ-01-704): an incident the
// caller cannot see is not found, and a role below the route's minimum is
// denied.
func (s *routeService) requireRole(c *call, role minimumRole) error {
	requirement := admission.Requirement{AllowedRoles: role.roles, Lifecycle: admission.LifecycleAny}
	var err error
	if c.readTx != nil {
		_, err = s.incidentAccess.CheckReadTx(c.context(), c.readTx, c.incidentID, c.actor, requirement)
	} else {
		_, err = s.incidentAccess.Check(c.context(), c.incidentID, c.actor, requirement)
	}
	switch {
	case admission.IsDenied(err, admission.DenialNotVisible):
		return core(httpapi.NotFound("incident_not_found"))
	case admission.IsDenied(err, admission.DenialInsufficientRole):
		return core(&httpapi.APIError{Status: http.StatusForbidden, Code: "authorization_denied", Details: map[string]any{"required_role": role.name}})
	}
	return err
}

// readQuery checks a singleton read's query. REQ-01-704 and REQ-01-707 step 5
// make it route handling, decided after the incident's visibility
// (REQ-RC-031a).
func readQuery(c *call) error {
	return core(httpapi.ValidateSingletonReadQuery(c.request.URL.Query()))
}

func (s *routeService) list(c *call) (answer, error) {
	binding, cursor, err := s.pageRequest(c, routeKeyList, map[string]string{"incident_id": c.incidentID.String()})
	if err != nil {
		return answer{}, err
	}
	var after *listPosition
	if cursor != nil {
		position, ok := listPositionFromCursor(*cursor)
		if !ok {
			return answer{}, core(invalidPaginationRequest(pagination.ReasonInvalidCursorToken))
		}
		after = &position
	}
	// One row past the page says whether another page follows.
	views, positions, err := s.store.listResourcePage(c.context(), c.incidentID, after, binding.Limit+1)
	if err != nil {
		return answer{}, err
	}
	paging, more, err := s.nextPage(binding, len(views), func() map[string]string { return positions[binding.Limit-1].cursorPosition() })
	if more {
		views = views[:binding.Limit]
	}
	return answer{status: http.StatusOK, payload: listView{CompositionResources: views}, paging: paging}, err
}

// pageRequest reads a list route's query and cursor. Core 01 REQ-01-583:
// the list query is the platform's, checked after the incident's
// visibility like any route handling.
func (s *routeService) pageRequest(c *call, routeKey string, scope map[string]string) (pagination.Binding, *pagination.Cursor, error) {
	query, queryErr := listquery.Parse(c.request.URL.RawQuery, listquery.Config{})
	if queryErr != nil {
		if queryErr.Kind == listquery.ErrorKindPagination {
			return pagination.Binding{}, nil, core(invalidPaginationRequest(queryErr.ReasonCode))
		}
		return pagination.Binding{}, nil, core(&httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_list_query", Message: "invalid list query", Details: map[string]any{"reason_code": queryErr.ReasonCode}})
	}
	binding, cursor, reason := s.cursorCodec.ResolveListRequest(query.Values, routeKey, c.actor.String(), scope)
	if reason != "" {
		return pagination.Binding{}, nil, core(invalidPaginationRequest(reason))
	}
	return binding, cursor, nil
}

// nextPage is a page's paging, given how many rows were read for it: one
// row past the limit says another page follows, whose cursor carries the
// page's last position.
func (s *routeService) nextPage(binding pagination.Binding, read int, lastPosition func() map[string]string) (*httpapi.PagingMeta, bool, error) {
	if read <= binding.Limit {
		return &httpapi.PagingMeta{Limit: binding.Limit}, false, nil
	}
	token, err := s.cursorCodec.Encode(pagination.Cursor{
		Version:     pagination.CursorVersion,
		Mode:        pagination.ModeKeyset,
		Route:       binding.Route,
		ActorUserID: binding.ActorUserID,
		Limit:       binding.Limit,
		Scope:       binding.Scope,
		Position:    lastPosition(),
	})
	if err != nil {
		return nil, true, err
	}
	return &httpapi.PagingMeta{Limit: binding.Limit, HasMore: true, NextCursor: &token}, true, nil
}

func (s *routeService) create(c *call) (answer, error) {
	request, err := decodeCreateRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.createDeck(c.context(), c.incidentID, c.actor, request, s.routeTime()))
}

func (s *routeService) get(c *call) (answer, error) {
	if err := readQuery(c); err != nil {
		return answer{}, err
	}
	view, err := s.store.readResourceView(c.context(), c.incidentID, c.compositionID)
	return answer{status: http.StatusOK, payload: view}, err
}

func (s *routeService) save(c *call) (answer, error) {
	request, err := decodeSaveRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.saveDeck(c.context(), c.incidentID, c.compositionID, c.actor, request, s.routeTime()))
}

func (s *routeService) retire(c *call) (answer, error) {
	request, err := decodeRetireRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.retireDeck(c.context(), c.incidentID, c.compositionID, c.actor, request, s.routeTime()))
}

// routeTime is the server's route time at the resolution PostgreSQL stores,
// so a timestamp reads back as it was written.
func (s *routeService) routeTime() time.Time {
	return s.now().UTC().Truncate(time.Microsecond)
}

func invalidPaginationRequest(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_pagination_request",
		Message: "invalid pagination request",
		Details: map[string]any{"reason_code": reasonCode},
	}
}
