package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	defaultConfigPath           = "/etc/cartulary/config.toml"
	ConfigFileEnv               = "CARTULARY_CONFIG_FILE"
	InvalidDeploymentConfigCode = "invalid_deployment_config"
	overlayPrefix               = "CARTULARY__"
	expectedConfigSchemaID      = "cartulary.deployment_config.v3"

	defaultObjectBlobMaxDeclaredByteSize         int64 = 536870912
	defaultImportMaxCSVSourceBytes               int64 = 536870912
	defaultImportMaxXLSXSourceBytes              int64 = 67108864
	defaultImportMaxRows                         int64 = 100000
	defaultImportMaxColumns                      int64 = 256
	defaultImportMaxCells                        int64 = 5000000
	defaultImportMaxUnitsPerSession              int64 = 1000
	defaultImportMaxDiscoveredCellsPerSession    int64 = 5000000
	defaultArchiveMaxExtractedBytes              int64 = 2147483648
	defaultArchiveMaxCompressionRatio            int64 = 100
	defaultArchiveMaxMembers                     int64 = 10000
	defaultReferencePackMaxExtractedBytes        int64 = 536870912
	defaultReferencePackMaxContainerBytes        int64 = 536870912
	defaultReferencePackMaxVerificationSeconds   int64 = 1800
	defaultIncidentBundleMaxExtractedBytes       int64 = 68719476736
	defaultPreviewMaxPreviewablePayloadBytes     int64 = 33554432
	defaultPreviewMaxTextInlineBytes             int64 = 1048576
	defaultExtensionStagedObjectCleanupBatch     int64 = 1000
	defaultExtensionMaxNonterminalJobsPerProfile int64 = 100000

	// The runtime pool serves requests and job handlers (eight concurrent
	// attempts by default). Process and serving leases, the Collaboration
	// replay listener and Jobs supervision (lease renewal and execution
	// observation) use connections outside it (Core 04 REQ-04-145). 32 leaves
	// request headroom above that worst case and replaces the driver's
	// host-dependent max(4, NumCPU).
	defaultDatabaseMaxRuntimePoolConnections int64 = 32
	minimumDatabaseMaxRuntimePoolConnections int64 = 4
	maximumDatabaseMaxRuntimePoolConnections int64 = 1024
)

type LoadOptions struct {
	Path            string
	Env             map[string]string
	ExtensionPolicy ExtensionPolicy
}

type Diagnostic struct {
	Path       string            `json:"path,omitempty"`
	ReasonCode string            `json:"reason_code"`
	Message    string            `json:"message"`
	Details    map[string]string `json:"details,omitempty"`
}

type DiagnosticsError struct {
	Code        string       `json:"code"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

type document struct {
	ConfigSchemaID     string            `toml:"config_schema_id"`
	DeploymentProfile  string            `toml:"deployment_profile"`
	Application        ApplicationConfig `toml:"application"`
	Roots              RootBindings      `toml:"roots"`
	Bootstrap          BootstrapConfig   `toml:"bootstrap"`
	Timeouts           TimeoutConfig     `toml:"timeouts"`
	Intervals          IntervalConfig    `toml:"intervals"`
	Limits             LimitConfig       `toml:"limits"`
	presence           configPresence
	namespaces         map[string]any
	claims             map[string]registeredClaim
	inactiveNamespaces map[string]struct{}
}

type ApplicationConfig struct {
	PublicOrigin       string `toml:"public_origin"`
	TLSCertificatePath string `toml:"tls_certificate_path"`
	TLSPrivateKeyPath  string `toml:"tls_private_key_path"`
}

type RootBindings struct {
	DatabaseStorage      RootBinding `toml:"database_storage"`
	ObjectStorage        RootBinding `toml:"object_storage"`
	BackupStorage        RootBinding `toml:"backup_storage"`
	ReferencePackStorage RootBinding `toml:"reference_pack_storage"`
	TemporaryWork        RootBinding `toml:"temporary_work"`
	ExportOutputs        RootBinding `toml:"export_outputs"`
}

type RootBinding struct {
	BindingKind string `toml:"binding_kind"`
	Path        string `toml:"path"`
	ServiceRef  string `toml:"service_ref"`
}

type BootstrapConfig struct {
	FirstAdminManifestPath string `toml:"first_admin_manifest_path"`
}

type registeredClaim struct {
	id        string
	value     bool
	claimable bool
}

type TimeoutConfig struct {
	Extensions ExtensionTimeoutConfig `toml:"extensions"`
}

type ExtensionTimeoutConfig struct {
	MigrationLockSeconds             int64 `toml:"migration_lock_seconds"`
	MigrationStepSeconds             int64 `toml:"migration_step_seconds"`
	ProfileMigrationSeconds          int64 `toml:"profile_migration_seconds"`
	ValidationSeconds                int64 `toml:"validation_seconds"`
	DependencyProbeSeconds           int64 `toml:"dependency_probe_seconds"`
	ReconciliationSeconds            int64 `toml:"reconciliation_seconds"`
	ShutdownDrainSeconds             int64 `toml:"shutdown_drain_seconds"`
	ProcessLeaseAcquireSeconds       int64 `toml:"process_lease_acquire_seconds"`
	ProcessLeaseLossDetectionSeconds int64 `toml:"process_lease_loss_detection_seconds"`
	PublicationSeconds               int64 `toml:"publication_seconds"`
	TransactionParticipantSeconds    int64 `toml:"transaction_participant_seconds"`
	CancellationGraceSeconds         int64 `toml:"cancellation_grace_seconds"`
	StagedObjectCleanupSeconds       int64 `toml:"staged_object_cleanup_seconds"`
	PortabilityParticipantSeconds    int64 `toml:"portability_participant_seconds"`
}

type IntervalConfig struct {
	Extensions ExtensionIntervalConfig `toml:"extensions"`
}

type ExtensionIntervalConfig struct {
	StagedObjectSweepSeconds int64 `toml:"staged_object_sweep_seconds"`
}

type LimitConfig struct {
	ObjectBlobs     ObjectBlobLimits     `toml:"object_blobs"`
	Imports         ImportLimits         `toml:"imports"`
	Archives        ArchiveLimits        `toml:"archives"`
	ReferencePacks  ReferencePackLimits  `toml:"reference_packs"`
	IncidentBundles IncidentBundleLimits `toml:"incident_bundles"`
	Previews        PreviewLimits        `toml:"previews"`
	Database        DatabaseLimits       `toml:"database"`
	Extensions      ExtensionLimits      `toml:"extensions"`
}

type ObjectBlobLimits struct {
	MaxDeclaredByteSize int64 `toml:"max_declared_byte_size"`
}

type ImportLimits struct {
	MaxCSVSourceBytes            int64 `toml:"max_csv_source_bytes"`
	MaxXLSXSourceBytes           int64 `toml:"max_xlsx_source_bytes"`
	MaxRows                      int64 `toml:"max_rows"`
	MaxColumns                   int64 `toml:"max_columns"`
	MaxCells                     int64 `toml:"max_cells"`
	MaxUnitsPerSession           int64 `toml:"max_units_per_session"`
	MaxDiscoveredCellsPerSession int64 `toml:"max_discovered_cells_per_session"`
}

type ArchiveLimits struct {
	DefaultMaxExtractedBytes int64 `toml:"default_max_extracted_bytes"`
	MaxCompressionRatio      int64 `toml:"max_compression_ratio"`
	MaxMembers               int64 `toml:"max_members"`
}

type ReferencePackLimits struct {
	MaxExtractedBytes      int64 `toml:"max_extracted_bytes"`
	MaxContainerBytes      int64 `toml:"max_container_bytes"`
	MaxVerificationSeconds int64 `toml:"max_verification_seconds"`
}

type IncidentBundleLimits struct {
	MaxExtractedBytes int64 `toml:"max_extracted_bytes"`
}

type PreviewLimits struct {
	MaxPreviewablePayloadBytes int64 `toml:"max_previewable_payload_bytes"`
	MaxTextInlineBytes         int64 `toml:"max_text_inline_bytes"`
}

// DatabaseLimits bounds the server's runtime PostgreSQL connection pool. The
// application-process and recovery-serving leases each hold one additional
// dedicated session that this limit does not count.
type DatabaseLimits struct {
	MaxRuntimePoolConnections int64 `toml:"max_runtime_pool_connections"`
}

type ExtensionLimits struct {
	StagedObjectCleanupBatch     int64 `toml:"staged_object_cleanup_batch"`
	MaxNonterminalJobsPerProfile int64 `toml:"max_nonterminal_jobs_per_profile"`
}

type configPresence struct {
	fileMeta     toml.MetaData
	overlayPaths map[string]struct{}
}

func (e *DiagnosticsError) Error() string {
	parts := make([]string, 0, len(e.Diagnostics))
	for _, diagnostic := range e.Diagnostics {
		if diagnostic.Path == "" {
			parts = append(parts, fmt.Sprintf("%s: %s", diagnostic.ReasonCode, diagnostic.Message))
			continue
		}
		parts = append(parts, fmt.Sprintf("%s (%s): %s", diagnostic.Path, diagnostic.ReasonCode, diagnostic.Message))
	}

	return strings.Join(parts, "; ")
}

func (e *DiagnosticsError) JSON() string {
	items := append([]Diagnostic(nil), e.Diagnostics...)
	sortDiagnostics(items)

	payload := struct {
		Error struct {
			Code    string `json:"code"`
			Details struct {
				Items []Diagnostic `json:"items"`
			} `json:"details"`
		} `json:"error"`
	}{
		Error: struct {
			Code    string `json:"code"`
			Details struct {
				Items []Diagnostic `json:"items"`
			} `json:"details"`
		}{
			Code: e.Code,
			Details: struct {
				Items []Diagnostic `json:"items"`
			}{
				Items: items,
			},
		},
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return `{"error":{"code":"invalid_deployment_config","details":{"items":[{"reason_code":"diagnostic_render_failed","message":"failed to render diagnostics"}]}}}`
	}

	return string(data)
}

func DiagnosticsFromError(err error) ([]Diagnostic, bool) {
	var diagnosticsErr *DiagnosticsError
	if !errors.As(err, &diagnosticsErr) {
		return nil, false
	}

	return diagnosticsErr.Diagnostics, true
}

func resolvePathWithOptions(options LoadOptions) (string, error) {
	if options.Path != "" {
		return options.Path, nil
	}

	if override, ok := lookupEnv(options.Env, ConfigFileEnv); ok && override != "" {
		if !isPOSIXAbsolutePath(override) {
			return "", fmt.Errorf("%s must be an absolute path", ConfigFileEnv)
		}

		return override, nil
	}

	return defaultConfigPath, nil
}

func loadWithOptionsAndCatalog(options LoadOptions, catalog Catalog) (document, error) {
	claims, err := newClaimCatalog(options.ExtensionPolicy)
	if err != nil {
		return document{}, err
	}
	path, err := resolvePathWithOptions(options)
	if err != nil {
		return document{}, err
	}

	options.Path = path
	return loadFromOptions(options, catalog, claims)
}

func loadFromOptions(options LoadOptions, catalog Catalog, claims claimCatalog) (document, error) {
	data, err := os.ReadFile(options.Path)
	if err != nil {
		reasonCode := "config_parse_error"
		if errors.Is(err, os.ErrNotExist) {
			reasonCode = "config_file_not_found"
		}
		return document{}, newDiagnosticsError([]Diagnostic{{
			Path:       options.Path,
			ReasonCode: reasonCode,
			Message:    fmt.Sprintf("read config: %v", err),
		}})
	}
	return decodeDocumentWithCatalog(data, options, catalog, claims)
}

func decodeDocumentWithCatalog(data []byte, options LoadOptions, catalog Catalog, claims claimCatalog) (document, error) {
	var cfg document
	diagnostics := make([]Diagnostic, 0)
	md, err := toml.Decode(string(data), &cfg)
	if err != nil {
		diagnostics = append(diagnostics, Diagnostic{
			ReasonCode: "config_parse_error",
			Message:    err.Error(),
		})
		return document{}, newDiagnosticsError(diagnostics)
	}

	rawConfig := map[string]any{}
	if _, rawErr := toml.Decode(string(data), &rawConfig); rawErr != nil {
		return document{}, newDiagnosticsError([]Diagnostic{{
			ReasonCode: "config_parse_error",
			Message:    rawErr.Error(),
		}})
	}
	diagnostics = append(diagnostics, claims.collect(&cfg, rawConfig)...)

	overlayKeys := sortedOverlayKeys(options.Env)
	handledClaimOverlays := map[string]struct{}{}
	for _, key := range overlayKeys {
		path := strings.Join(overlaySegments(key), ".")
		if !strings.HasSuffix(path, ".claimed") {
			continue
		}
		segments := overlaySegments(key)
		handled, diagnostic := claims.applyOverlay(&cfg, segments, lookupEnvValue(options.Env, key))
		if !handled {
			continue
		}
		handledClaimOverlays[key] = struct{}{}
		if diagnostic != nil {
			diagnostics = append(diagnostics, *diagnostic)
		}
	}

	claims.prepareOwnerDecoding(&cfg, rawConfig)
	consumedInactivePaths, consumedInactiveOverlays, inactiveDiagnostics := admitInactiveConfigurationValues(
		&cfg,
		rawConfig,
		options.Env,
		options.ExtensionPolicy,
	)
	diagnostics = append(diagnostics, inactiveDiagnostics...)
	ownerUndecoded, ownerDecodeDiagnostics := catalog.decodeNamespaces(&cfg, rawConfig)
	diagnostics = append(diagnostics, ownerDecodeDiagnostics...)

	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		for _, key := range undecoded {
			path := strings.Join(key, ".")
			if (catalog.ownsNamespacePath(path) && !cfg.inactiveNamespacePath(path)) || claims.ownsPath(path) || claims.ownsNamespace(path) || pathIsConsumedInactive(path, consumedInactivePaths) {
				continue
			}
			diagnostics = append(diagnostics, Diagnostic{
				Path:       path,
				ReasonCode: "unknown_key",
				Message:    "unknown config key",
			})
		}
	}
	for _, path := range ownerUndecoded {
		if claims.ownsPath(path) || pathIsConsumedInactive(path, consumedInactivePaths) {
			continue
		}
		diagnostics = append(diagnostics, Diagnostic{
			Path:       path,
			ReasonCode: "unknown_key",
			Message:    "unknown config key",
		})
	}

	for _, key := range overlayKeys {
		if _, alreadyApplied := handledClaimOverlays[key]; alreadyApplied {
			continue
		}
		if _, consumed := consumedInactiveOverlays[key]; consumed {
			continue
		}
		path := strings.Join(overlaySegments(key), ".")
		if cfg.inactiveNamespacePath(path) {
			diagnostics = append(diagnostics, Diagnostic{Path: path, ReasonCode: "unknown_key", Message: "unknown config key"})
			continue
		}
		if diagnostic := applyOverlay(&cfg, catalog, key, lookupEnvValue(options.Env, key)); diagnostic != nil {
			diagnostics = append(diagnostics, *diagnostic)
		}
	}

	diagnostics = append(diagnostics, validateConfigStructure(&cfg, newConfigPresence(md, options.Env))...)
	if len(diagnostics) > 0 {
		return document{}, newDiagnosticsError(diagnostics)
	}

	return cfg, nil
}

func admitInactiveConfigurationValues(
	cfg *document,
	rawConfig map[string]any,
	env map[string]string,
	policy ExtensionPolicy,
) (map[string]struct{}, map[string]struct{}, []Diagnostic) {
	consumedPaths := map[string]struct{}{}
	consumedOverlays := map[string]struct{}{}
	diagnostics := make([]Diagnostic, 0)
	if policy == nil {
		return consumedPaths, consumedOverlays, diagnostics
	}
	for _, key := range policy.Keys() {
		claimKey, known := policy.ClaimKey(key)
		claim, claimExists := cfg.claims[claimKey]
		if !known || !claimExists || (claim.value && claim.claimable) {
			continue
		}
		if value, present := rawValueAtPath(rawConfig, key); present {
			consumedPaths[key] = struct{}{}
			diagnostics = append(diagnostics, inactiveFindingsToDiagnostics(policy.ValidateAndDiscard(map[string]any{key: value}), claimKey, policy)...)
		}
		overlayName := overlayPrefix + strings.ToUpper(strings.ReplaceAll(key, ".", "__"))
		if raw, present := lookupEnv(env, overlayName); present {
			consumedOverlays[overlayName] = struct{}{}
			value, parseErr := policy.ParseOverlay(key, raw)
			if parseErr != nil {
				diagnostics = append(diagnostics, Diagnostic{
					Path:       key,
					ReasonCode: "extension_validation_result_invalid",
					Message:    "Extension configuration is present while the profile is inactive.",
					Details:    inactiveDiagnosticDetails(key, claimKey, policy),
				})
				continue
			}
			diagnostics = append(diagnostics, inactiveFindingsToDiagnostics(policy.ValidateAndDiscard(map[string]any{key: value}), claimKey, policy)...)
		}
	}
	return consumedPaths, consumedOverlays, diagnostics
}

func inactiveFindingsToDiagnostics(findings [][2]string, claimKey string, policy ExtensionPolicy) []Diagnostic {
	diagnostics := make([]Diagnostic, len(findings))
	for index, finding := range findings {
		diagnostics[index] = Diagnostic{
			Path:       finding[0],
			ReasonCode: finding[1],
			Message:    "Extension configuration is present while the profile is inactive.",
			Details:    inactiveDiagnosticDetails(finding[0], claimKey, policy),
		}
	}
	return diagnostics
}

func inactiveDiagnosticDetails(path, claimKey string, policy ExtensionPolicy) map[string]string {
	// A configuration namespace need not equal its owning profile ID.
	// Identity comes from the admitted claim registration, never path parsing.
	details := map[string]string{"config_path": "$." + path}
	for _, registration := range policy.ClaimRegistrations() {
		if registration.Path == claimKey {
			details["profile_id"] = registration.ID
			break
		}
	}
	return details
}

func pathIsConsumedInactive(path string, consumed map[string]struct{}) bool {
	for root := range consumed {
		if path == root || strings.HasPrefix(path, root+".") || strings.HasPrefix(root, path+".") {
			return true
		}
	}
	return false
}

func rawValueAtPath(root map[string]any, path string) (any, bool) {
	var current any = root
	for _, segment := range strings.Split(path, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = object[segment]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func applyOverlay(cfg *document, catalog Catalog, envKey string, raw string) *Diagnostic {
	segments := overlaySegments(envKey)
	if handled, diagnostic := catalog.applyOverlay(cfg, segments, raw); handled {
		return diagnostic
	}

	value := reflect.ValueOf(cfg).Elem()
	for _, segment := range segments[:len(segments)-1] {
		field, ok := findTaggedField(value, segment)
		if !ok {
			return &Diagnostic{
				Path:       strings.Join(segments, "."),
				ReasonCode: "unknown_key",
				Message:    fmt.Sprintf("unknown overlay path segment %q", segment),
			}
		}
		value = field
	}

	field, ok := findTaggedField(value, segments[len(segments)-1])
	if !ok {
		return &Diagnostic{
			Path:       strings.Join(segments, "."),
			ReasonCode: "unknown_key",
			Message:    fmt.Sprintf("unknown overlay target %q", segments[len(segments)-1]),
		}
	}

	reasonCode, err := assignOverlayValue(field, raw)
	if err != nil {
		return &Diagnostic{
			Path:       strings.Join(segments, "."),
			ReasonCode: reasonCode,
			Message:    err.Error(),
		}
	}

	return nil
}

func assignOverlayValue(field reflect.Value, raw string) (string, error) {
	switch field.Kind() {
	case reflect.String:
		field.SetString(raw)
		return "", nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return "type_mismatch", fmt.Errorf("parse integer overlay: %w", err)
		}
		field.SetInt(value)
		return "", nil
	case reflect.Bool:
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return "type_mismatch", fmt.Errorf("parse boolean overlay: %w", err)
		}
		field.SetBool(value)
		return "", nil
	case reflect.Float32, reflect.Float64:
		value, err := strconv.ParseFloat(raw, field.Type().Bits())
		if err != nil {
			return "type_mismatch", fmt.Errorf("parse decimal overlay: %w", err)
		}
		field.SetFloat(value)
		return "", nil
	default:
		return "type_mismatch", fmt.Errorf("unsupported overlay target kind %s", field.Kind())
	}
}

func findTaggedField(value reflect.Value, segment string) (reflect.Value, bool) {
	valueType := value.Type()
	for i := 0; i < value.NumField(); i++ {
		structField := valueType.Field(i)
		tag := strings.Split(structField.Tag.Get("toml"), ",")[0]
		if tag == "" {
			tag = strings.ToLower(structField.Name)
		}
		if tag != segment {
			continue
		}
		return value.Field(i), true
	}

	return reflect.Value{}, false
}

func sortedOverlayKeys(env map[string]string) []string {
	keys := make([]string, 0)
	if env != nil {
		for key := range env {
			if strings.HasPrefix(key, overlayPrefix) {
				keys = append(keys, key)
			}
		}
	} else {
		for _, entry := range os.Environ() {
			key := entry
			if idx := strings.IndexByte(entry, '='); idx >= 0 {
				key = entry[:idx]
			}
			if strings.HasPrefix(key, overlayPrefix) {
				keys = append(keys, key)
			}
		}
	}

	sort.Strings(keys)
	return keys
}

func newConfigPresence(md toml.MetaData, env map[string]string) configPresence {
	overlayPaths := make(map[string]struct{})
	for _, key := range sortedOverlayKeys(env) {
		if strings.TrimPrefix(key, overlayPrefix) == "" {
			continue
		}
		if strings.HasPrefix(key, overlayPrefix+"TELEMETRY__") && lookupEnvValue(env, key) == "" {
			continue
		}
		overlayPaths[strings.Join(overlaySegments(key), ".")] = struct{}{}
	}

	return configPresence{
		fileMeta:     md,
		overlayPaths: overlayPaths,
	}
}

func (p configPresence) isDefined(path ...string) bool {
	if len(path) > 0 && p.fileMeta.IsDefined(path...) {
		return true
	}

	_, ok := p.overlayPaths[strings.Join(path, ".")]
	return ok
}

func (p configPresence) Defined(path ...string) bool {
	return p.isDefined(path...)
}

func overlaySegments(envKey string) []string {
	path := strings.TrimPrefix(envKey, overlayPrefix)
	segments := strings.Split(path, "__")
	for i := range segments {
		segments[i] = strings.ToLower(segments[i])
	}
	return segments
}

func sortDiagnostics(diagnostics []Diagnostic) {
	sort.Slice(diagnostics, func(i, j int) bool {
		if diagnostics[i].Path != diagnostics[j].Path {
			return diagnostics[i].Path < diagnostics[j].Path
		}
		if diagnostics[i].ReasonCode != diagnostics[j].ReasonCode {
			return diagnostics[i].ReasonCode < diagnostics[j].ReasonCode
		}
		return diagnostics[i].Message < diagnostics[j].Message
	})
}

func NewDiagnosticsError(diagnostics ...Diagnostic) *DiagnosticsError {
	normalized := append([]Diagnostic(nil), diagnostics...)
	sortDiagnostics(normalized)
	return &DiagnosticsError{
		Code:        InvalidDeploymentConfigCode,
		Diagnostics: normalized,
	}
}

func newDiagnosticsError(diagnostics []Diagnostic) *DiagnosticsError {
	return NewDiagnosticsError(diagnostics...)
}

func lookupEnv(env map[string]string, key string) (string, bool) {
	if env != nil {
		value, ok := env[key]
		return value, ok
	}

	return os.LookupEnv(key)
}

func lookupEnvValue(env map[string]string, key string) string {
	value, _ := lookupEnv(env, key)
	return value
}

func (cfg document) inactiveNamespacePath(path string) bool {
	for namespace := range cfg.inactiveNamespaces {
		if pathWithinNamespace(path, namespace) {
			return true
		}
	}
	return false
}
