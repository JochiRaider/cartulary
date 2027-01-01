package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi/webassets"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry"
)

const RequestIDHeader = "X-Request-Id"

// The report builder draws diagrams with Mermaid in this frame only. Its
// response policy bans every network source and sandboxes it into an opaque
// origin, so it reaches neither the network nor the application's cookies,
// storage or document, also when it is opened outside its iframe (Core 04
// REQ-04-046e). The browser build authors those headers and emits them beside
// the frame (apps/web/vite.config.ts); this server sends exactly that file's
// headers, as the preview server does, so no second copy can differ.
const (
	diagramFramePath        = "/assets/report-builder/diagram-frame.html"
	diagramFrameHeadersPath = "assets/report-builder/diagram-frame.headers.json"
)

// diagramFrameHeaders is the closed set of headers the build emits for the
// frame.
type diagramFrameHeaders struct {
	ContentSecurityPolicy string `json:"Content-Security-Policy"`
	ContentTypeOptions    string `json:"X-Content-Type-Options"`
}

// staticFileSource is the browser build as this server answers it: its static
// files, each with the digest of its manifest row.
type staticFileSource interface {
	StaticFile(logicalPath string) (webassets.StaticFile, bool)
}

// registerAssets answers the browser build's static files under /assets/, and
// the diagram frame with the headers its build emitted. Any other address
// under /assets/ is not found. A build that holds the frame without valid
// headers, or headers without the frame, is refused.
func registerAssets(mux *http.ServeMux, build staticFileSource) error {
	frameHeaders, err := readDiagramFrameHeaders(build)
	if err != nil {
		return err
	}
	mux.Handle("/assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, ok := build.StaticFile(strings.TrimPrefix(r.URL.Path, "/"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		// A build that holds the frame holds its headers, or it was refused.
		if r.URL.Path == diagramFramePath {
			w.Header().Set("Content-Security-Policy", frameHeaders.ContentSecurityPolicy)
			w.Header().Set("X-Content-Type-Options", frameHeaders.ContentTypeOptions)
		}
		serveStaticFile(w, r, file)
	}))
	return nil
}

// serveStaticFile answers one static file as Core 01 REQ-01-722 and
// REQ-01-726 require. Its validator is the digest of its manifest row, and a
// browser is told to ask before it reuses a copy. The file has no date: every
// build's files carry the same one, so a date cannot tell one build's file
// from another's. http.ServeContent answers a matching If-None-Match with 304
// from the ETag set here, and with the zero time it sends no Last-Modified and
// reads no If-Modified-Since.
//
// A request that prefers gzip receives the form that packaging made, where
// there is one. The two forms share one digest, so the coded one's tag is
// weak: it names the same file and not the same bytes (RFC 9110 §8.8.1).
func serveStaticFile(w http.ResponseWriter, r *http.Request, file webassets.StaticFile) {
	contentType, err := staticContentType(file)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	tag := `"sha256:` + file.SHA256 + `"`
	content := &staticContent{length: file.ByteLength, open: file.Open}
	if file.Gzip != nil {
		w.Header().Set("Vary", "Accept-Encoding")
		if prefersGzip(r) {
			tag = "W/" + tag
			content = &staticContent{length: file.Gzip.ByteLength, open: file.Gzip.Open}
			w = gzipAnswer{w}
		}
	}
	w.Header().Set("ETag", tag)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", contentType)
	defer content.close()
	http.ServeContent(w, r, path.Base(file.LogicalPath), time.Time{}, content)
}

// staticContentType is the file's type from its name, or else from its first
// bytes. It reads the file and never its gzip form, so both are answered with
// one type.
func staticContentType(file webassets.StaticFile) (string, error) {
	if named := mime.TypeByExtension(path.Ext(file.LogicalPath)); named != "" {
		return named, nil
	}
	reader, err := file.Open()
	if err != nil {
		return "", err
	}
	defer reader.Close()
	start := make([]byte, 512) // all that http.DetectContentType considers
	n, err := io.ReadFull(reader, start)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", err
	}
	return http.DetectContentType(start[:n]), nil
}

// staticContent is a static file's bytes for http.ServeContent, which seeks to
// learn a length and to answer a byte range. The build opens a file only from
// its start, so a read behind the opened position opens the file again, and a
// read ahead of it reads up to there first.
type staticContent struct {
	length int64
	open   func() (io.ReadCloser, error)
	offset int64         // where the next Read starts
	reader io.ReadCloser // the opened file, nil until the first Read
	opened int64         // how far reader has read
}

func (c *staticContent) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		offset += c.offset
	case io.SeekEnd:
		offset += c.length
	default:
		return 0, errors.New("static file: unknown seek origin")
	}
	if offset < 0 {
		return 0, errors.New("static file: seek before the start")
	}
	c.offset = offset
	return offset, nil
}

func (c *staticContent) Read(p []byte) (int, error) {
	if c.offset >= c.length {
		return 0, io.EOF
	}
	if c.reader == nil || c.opened > c.offset {
		c.close()
		reader, err := c.open()
		if err != nil {
			return 0, err
		}
		c.reader, c.opened = reader, 0
	}
	if ahead := c.offset - c.opened; ahead > 0 {
		skipped, err := io.CopyN(io.Discard, c.reader, ahead)
		c.opened += skipped
		if err != nil {
			return 0, err
		}
	}
	n, err := c.reader.Read(p)
	c.offset += int64(n)
	c.opened += int64(n)
	return n, err
}

func (c *staticContent) close() {
	if c.reader != nil {
		_ = c.reader.Close()
		c.reader = nil
	}
}

// readDiagramFrameHeaders reads the frame's emitted headers; nil when the
// build holds neither the frame nor its headers.
func readDiagramFrameHeaders(build staticFileSource) (*diagramFrameHeaders, error) {
	_, hasFrame := build.StaticFile(strings.TrimPrefix(diagramFramePath, "/"))
	headersFile, hasHeaders := build.StaticFile(diagramFrameHeadersPath)
	switch {
	case !hasFrame && !hasHeaders:
		return nil, nil
	case !hasFrame || !hasHeaders:
		return nil, errors.New("browser build: the diagram frame and its headers come together")
	}
	reader, err := headersFile.Open()
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(reader)
	if closeErr := reader.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	var headers diagramFrameHeaders
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&headers); err != nil || decoder.More() {
		return nil, errors.New("browser build: the diagram frame's headers are not one object of its two headers")
	}
	if !validHeaderValue(headers.ContentSecurityPolicy) || !validHeaderValue(headers.ContentTypeOptions) {
		return nil, errors.New("browser build: a diagram frame header is empty or not printable ASCII")
	}
	return &headers, nil
}

func validHeaderValue(value string) bool {
	if value == "" || len(value) > 4096 {
		return false
	}
	for i := range len(value) {
		if value[i] < 0x20 || value[i] > 0x7e {
			return false
		}
	}
	return true
}

type DependencySet struct {
	BrowserBuild        *webassets.Build
	Telemetry           TelemetrySettings
	Env                 map[string]string
	Postgres            *pgxpool.Pool
	PostgresDB          dbport.DB
	ObjectStore         objectstore.Store
	CursorCodec         *pagination.Codec
	ExtensionDiscovery  ExtensionDiscoveryProvider
	ExtensionClaims     ExtensionClaimProvider
	ExtensionRoutes     ExtensionRouteProvider
	ExtensionWorkspaces ExtensionWorkspaceProvider
	Readiness           ReadinessChecker
	Admission           AdmissionGate
	PublicRoutes        *RouteRegistry
	// Authenticator authenticates centrally admitted operations by their
	// declared security (Core 01 REQ-01-707 step 2).
	Authenticator      Authenticator
	TestResetBootstrap func(context.Context, pgx.Tx) error
	ModuleOverrides    map[string]any
	Now                func() time.Time
}

type TelemetrySettings struct {
	Enabled        bool
	ServiceVersion string
}

func (deps DependencySet) PostgresHandle() dbport.DB {
	if deps.PostgresDB != nil {
		return deps.PostgresDB
	}
	return deps.Postgres
}

type RouteRegistrar func(*http.ServeMux, DependencySet) error

type Options struct {
	Dependencies         DependencySet
	AdditionalRoutes     []RouteRegistrar
	RequestIDSequence    func() string
	ValidatePublicRoutes bool
	// ErrorCodeGuard enforces Core 01 REQ-01-702 for resolved operations
	// (TH-HARNESS-REQ-858). Only harness builds and test servers set it.
	ErrorCodeGuard *ErrorCodeGuard
	// SecurityGuard enforces Core 01 REQ-01-703 for resolved operations
	// (TH-HARNESS-REQ-859). Only harness builds and test servers set it.
	SecurityGuard *SecurityGuard
}

// ErrorCodeGuard checks that a resolved operation writes only declared error
// codes. Report observes each violation; Enforce replaces the response with
// 500 internal_error. Observe sees every error a resolved operation writes,
// declared or not, with the code the operation wrote and the status it is
// emitted with, before any enforcement replaces it (TH-HARNESS-REQ-862).
type ErrorCodeGuard struct {
	Enforce bool
	Report  func(operationID string, status int, code string)
	Observe func(operationID string, status int, code string)
}

type errorCodeGuardContextKey struct{}

func withErrorCodeGuard(next http.Handler, guard *ErrorCodeGuard) http.Handler {
	if guard == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), errorCodeGuardContextKey{}, guard)))
	})
}

type EnvelopeMeta struct {
	RequestID string      `json:"request_id"`
	Paging    *PagingMeta `json:"paging,omitempty"`
	Query     any         `json:"query,omitempty"`
}

type PagingMeta struct {
	Limit      int     `json:"limit"`
	HasMore    bool    `json:"has_more"`
	NextCursor *string `json:"next_cursor"`
}

type SuccessEnvelope struct {
	Data any          `json:"data"`
	Meta EnvelopeMeta `json:"meta"`
}

type ErrorEnvelope struct {
	Error ErrorPayload `json:"error"`
}

type ErrorPayload struct {
	Code      string         `json:"code"`
	Status    int            `json:"status"`
	RequestID string         `json:"request_id"`
	Retryable bool           `json:"retryable"`
	Message   string         `json:"message,omitempty"`
	Details   map[string]any `json:"details"`
	Conflict  any            `json:"conflict,omitempty"`
}

// AdmissionGate is the process lifecycle's admission state. AdmissionState
// returns one consistent snapshot: AdmissionStateOpen, or the closed state
// that selects the gate's reason and the /readyz status.
type AdmissionGate interface {
	AdmissionState() string
}

// Admission states reported by an AdmissionGate. They match the process
// lifecycle's states.
const (
	AdmissionStateOpen     = "open"
	AdmissionStatePending  = "pending"
	AdmissionStatePaused   = "paused"
	AdmissionStateStopping = "stopping"
	AdmissionStateFatal    = "fatal"
)

// admissionRefusal is a closed gate's service_unavailable reason (Core 01
// §3.3.6.2) and the /readyz status for the same state (Core 04 REQ-04-078).
type admissionRefusal struct {
	reasonCode string
	readiness  string
}

// admissionRefusals maps each closed state; the lifecycle's snapshot already
// applies the precedence integrity failure, shutdown, pause, pending.
var admissionRefusals = map[string]admissionRefusal{
	AdmissionStatePending:  {reasonCode: "extension_publication_pending", readiness: ReadinessStatusStartingDependencyProbe},
	AdmissionStatePaused:   {reasonCode: "admission_paused", readiness: ReadinessStatusAdmissionPaused},
	AdmissionStateStopping: {reasonCode: "shutdown_in_progress", readiness: ReadinessStatusShutdownInProgress},
	AdmissionStateFatal:    {reasonCode: "extension_integrity_failure", readiness: ReadinessStatusFatalIntegrityFailure},
}

// closedAdmission reports whether the gate refuses work, and why. An
// unrecognized state fails closed as pending.
func closedAdmission(admission AdmissionGate) (admissionRefusal, bool) {
	if admission == nil {
		return admissionRefusal{}, false
	}
	state := admission.AdmissionState()
	if state == AdmissionStateOpen {
		return admissionRefusal{}, false
	}
	refusal, known := admissionRefusals[state]
	if !known {
		refusal = admissionRefusals[AdmissionStatePending]
	}
	return refusal, true
}

type requestIDContextKey struct{}

var requestIDSequence uint64

func NewHandler(options ...Options) (http.Handler, error) {
	var option Options
	if len(options) > 0 {
		option = options[0]
	}
	if err := requireExtensionProjections(option.Dependencies); err != nil {
		return nil, err
	}
	browser := option.Dependencies.BrowserBuild
	if browser == nil {
		var err error
		browser, err = webassets.LoadEmbedded()
		if err != nil {
			return nil, err
		}
	}
	rootHTML := browser.RootHTML()
	if len(rootHTML) == 0 {
		return nil, fmt.Errorf("admitted browser build is required")
	}
	readiness := option.Dependencies.Readiness
	if readiness == nil {
		readiness = NewDependencyReadinessChecker(option.Dependencies.Postgres, option.Dependencies.ObjectStore)
	}
	if option.Dependencies.PublicRoutes == nil {
		var err error
		option.Dependencies.PublicRoutes, err = NewRouteRegistry(ExtensionClaimsFromDependencies(option.Dependencies))
		if err != nil {
			return nil, fmt.Errorf("initialize public route registry: %w", err)
		}
	}
	mux := http.NewServeMux()
	if err := registerAssets(mux, browser); err != nil {
		return nil, err
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// The root document names the current build's files, so a browser
		// asks for it at each load (Core 01 REQ-01-722).
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(rootHTML))
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		// A closed gate reports its own state instead of probing dependencies
		// (Core 04 REQ-04-078).
		if refusal, closed := closedAdmission(option.Dependencies.Admission); closed {
			_ = writeJSON(w, http.StatusServiceUnavailable, ReadinessState{SchemaID: ReadinessSchemaID, Status: refusal.readiness})
			return
		}
		state := readiness.CheckReadiness(r.Context())
		status := http.StatusServiceUnavailable
		if state.Status == ReadinessStatusReady {
			status = http.StatusOK
		}
		_ = writeJSON(w, status, state)
	})

	for _, registrar := range option.AdditionalRoutes {
		if registrar != nil {
			if err := registrar(mux, option.Dependencies); err != nil {
				return nil, err
			}
		}
	}
	if option.ValidatePublicRoutes {
		if err := option.Dependencies.PublicRoutes.ValidateActive(); err != nil {
			return nil, err
		}
	}

	// Route resolution (REQ-01-707 step 1) for /api paths runs after the
	// reserved and claimed families, which keep their own order (REQ-01-548).
	handler, err := option.Dependencies.PublicRoutes.withOwnerFamilies(
		option.Dependencies.PublicRoutes.Handler(mux),
		extensionRoutesFromDependencies(option.Dependencies),
	)
	if err != nil {
		return nil, err
	}
	handler = withUnclaimedReservedExtensionFamilies(handler, extensionRoutesFromDependencies(option.Dependencies))
	if option.Dependencies.Telemetry.Enabled {
		handler = telemetry.HTTPMiddleware(handler, option.Dependencies.Telemetry.ServiceVersion)
	}
	handler = withAdmissionGate(handler, option.Dependencies.Admission)

	handler = withErrorCodeGuard(withSecurityGuard(handler, option.SecurityGuard), option.ErrorCodeGuard)
	return withRequestID(withAPICacheControl(handler), option.RequestIDSequence), nil
}

// withAPICacheControl gives every answer to a request for /api or an address
// under it the one Cache-Control of Core 01 REQ-01-730. no-store keeps the
// answer out of every cache, and no-transform keeps a proxy from coding it. It
// runs before the admission gate, so whatever answers the request answers with
// the field and no other code writes it. It reads the decoded path, because
// the mux selects an operation by decoded segments.
func withAPICacheControl(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store, no-transform")
		}
		next.ServeHTTP(w, r)
	})
}

// withAdmissionGate answers retryable 503 service_unavailable while the
// process admits no work, before route resolution (Core 01 REQ-01-707), with
// the Core 01 service_unavailable reason for its state:
// extension_integrity_failure once it is fatal (EXT-REQ-193),
// shutdown_in_progress after an ordinary stop request (Core 04 REQ-04-146a),
// admission_paused while lease ownership is uncertain (Core 04 REQ-04-145,
// EXT-REQ-213), and extension_publication_pending before startup publication
// opens admission.
func withAdmissionGate(next http.Handler, admission AdmissionGate) http.Handler {
	if admission == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}
		refusal, closed := closedAdmission(admission)
		if !closed {
			next.ServeHTTP(w, r)
			return
		}
		_ = WriteErrorWithOptions(w, r, http.StatusServiceUnavailable, "service_unavailable", "service unavailable", map[string]any{
			"reason_code": refusal.reasonCode,
		}, ErrorOptions{Retryable: true})
	})
}

func withUnclaimedReservedExtensionFamilies(next http.Handler, routes []ExtensionRoute) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, route := range routes {
			if !route.Claimed && routeFamilyMatchesRequest(route.RouteFamily, r) {
				_ = WriteError(w, r, http.StatusNotFound, "extension_profile_not_claimed", "extension profile not claimed", map[string]any{
					"profile_id":   route.ProfileID,
					"route_family": route.RouteFamily,
				})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func ExtensionDiscoveryFromDependencies(deps DependencySet) []ExtensionProfile {
	if deps.ExtensionDiscovery == nil {
		return nil
	}
	return cloneExtensionProfiles(deps.ExtensionDiscovery.ExtensionDiscoveryProfiles())
}

func ExtensionClaimsFromDependencies(deps DependencySet) []ExtensionClaim {
	if deps.ExtensionClaims == nil {
		return nil
	}
	return cloneExtensionClaims(deps.ExtensionClaims.ExtensionClaims())
}

func extensionRoutesFromDependencies(deps DependencySet) []ExtensionRoute {
	if deps.ExtensionRoutes == nil {
		return nil
	}
	return cloneExtensionRoutes(deps.ExtensionRoutes.ExtensionRoutes())
}

func ExtensionWorkspacesFromDependencies(deps DependencySet) []ExtensionWorkspacePublication {
	if deps.ExtensionWorkspaces == nil {
		return nil
	}
	return cloneExtensionWorkspaces(deps.ExtensionWorkspaces.ExtensionWorkspaces())
}

func requireExtensionProjections(deps DependencySet) error {
	missing := make([]string, 0, 4)
	if deps.ExtensionDiscovery == nil {
		missing = append(missing, "discovery")
	}
	if deps.ExtensionClaims == nil {
		missing = append(missing, "claims")
	}
	if deps.ExtensionRoutes == nil {
		missing = append(missing, "routes")
	}
	if deps.ExtensionWorkspaces == nil {
		missing = append(missing, "workspaces")
	}
	if len(missing) != 0 {
		return fmt.Errorf("http extension projections must be explicit: missing %s", strings.Join(missing, ", "))
	}
	return nil
}

func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey{}).(string)
	return requestID
}

func WriteSuccess(w http.ResponseWriter, r *http.Request, status int, data any) error {
	return WriteSuccessWithMeta(w, r, status, data, EnvelopeMeta{
		RequestID: RequestIDFromContext(r.Context()),
	})
}

func WriteSuccessWithPaging(w http.ResponseWriter, r *http.Request, status int, data any, paging PagingMeta) error {
	return WriteSuccessWithMeta(w, r, status, data, EnvelopeMeta{
		RequestID: RequestIDFromContext(r.Context()),
		Paging:    &paging,
	})
}

func WriteSuccessWithMeta(w http.ResponseWriter, r *http.Request, status int, data any, meta EnvelopeMeta) error {
	envelope := SuccessEnvelope{Data: data, Meta: meta}
	if metadata, resolved := OperationMetadataFromContext(r.Context()); resolved && metadata.GzipSuccess && status == http.StatusOK {
		w.Header().Set("Vary", "Accept-Encoding")
		if prefersGzip(r) {
			return writeGzipJSON(w, envelope)
		}
	}
	return writeJSON(w, status, envelope)
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, code string, message string, details map[string]any) error {
	return WriteErrorWithConflict(w, r, status, code, message, details, nil)
}

func WriteErrorWithConflict(w http.ResponseWriter, r *http.Request, status int, code string, message string, details map[string]any, conflict any) error {
	return WriteErrorWithOptions(w, r, status, code, message, details, ErrorOptions{
		Conflict:  conflict,
		Retryable: status == http.StatusConflict && code == "record_locked",
	})
}

type ErrorOptions struct {
	Conflict  any
	Retryable bool
}

func WriteErrorWithOptions(w http.ResponseWriter, r *http.Request, status int, code string, message string, details map[string]any, options ErrorOptions) error {
	if guard, guarded := r.Context().Value(errorCodeGuardContextKey{}).(*ErrorCodeGuard); guarded {
		// An operation whose codes an owner registry governs instead of Core 01
		// REQ-01-702 declarations is outside the guard and its coverage.
		if metadata, resolved := OperationMetadataFromContext(r.Context()); resolved && metadata.GovernedByDeclaredErrorCodes() {
			// internal_error is always emitted as 500, whatever status the
			// caller passed, so it is observed and checked at 500.
			emitted := status
			if code == "internal_error" {
				emitted = http.StatusInternalServerError
			}
			if guard.Observe != nil {
				guard.Observe(metadata.OperationID, emitted, code)
			}
			if !metadata.DeclaresErrorCode(emitted, code) {
				if guard.Report != nil {
					guard.Report(metadata.OperationID, emitted, code)
				}
				if guard.Enforce {
					code = "internal_error"
				}
			}
		}
	}
	if code == "internal_error" {
		status = http.StatusInternalServerError
		message = "internal_error"
		details = map[string]any{}
		options = ErrorOptions{}
	}
	if details == nil {
		details = map[string]any{}
	}
	return writeJSON(w, status, ErrorEnvelope{
		Error: ErrorPayload{
			Code:      code,
			Status:    status,
			RequestID: RequestIDFromContext(r.Context()),
			Retryable: options.Retryable,
			Message:   message,
			Details:   details,
			Conflict:  options.Conflict,
		},
	})
}

func withRequestID(next http.Handler, generator func() string) http.Handler {
	if generator == nil {
		generator = nextRequestID
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(RequestIDHeader)
		if requestID == "" {
			requestID = generator()
		}

		w.Header().Set(RequestIDHeader, requestID)
		ctx := context.WithValue(r.Context(), requestIDContextKey{}, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func nextRequestID() string {
	value := atomic.AddUint64(&requestIDSequence, 1)
	return "req-" + strconv.FormatUint(value, 10)
}

func writeJSON(w http.ResponseWriter, status int, payload any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return encodeJSON(w, payload)
}

func encodeJSON(w io.Writer, payload any) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(payload)
}
