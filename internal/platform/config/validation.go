package config

import (
	"fmt"
	"net/url"
	"os"
	pathpkg "path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

type filesystemRoot struct {
	Path       string
	ConfigPath string
}

const limitRegistryMaxInt64 = int64(^uint64(0) >> 1)

func validateConfigStructure(cfg *document, presence configPresence) []Diagnostic {
	diagnostics := make([]Diagnostic, 0)
	cfg.presence = presence

	applyDefaultLimitValues(cfg, presence)

	switch {
	case cfg.ConfigSchemaID == "":
		diagnostics = append(diagnostics, Diagnostic{
			Path:       "config_schema_id",
			ReasonCode: "missing_required_key",
			Message:    "config_schema_id is required",
		})
	case cfg.ConfigSchemaID != expectedConfigSchemaID:
		diagnostics = append(diagnostics, Diagnostic{
			Path:       "config_schema_id",
			ReasonCode: "unsupported_config_schema_id",
			Message:    fmt.Sprintf("unsupported config_schema_id %q", cfg.ConfigSchemaID),
		})
	}

	if cfg.DeploymentProfile == "" {
		diagnostics = append(diagnostics, Diagnostic{
			Path:       "deployment_profile",
			ReasonCode: "missing_required_key",
			Message:    "deployment_profile is required",
		})
	} else if !isValidDeploymentProfile(cfg.DeploymentProfile) {
		diagnostics = append(diagnostics, Diagnostic{
			Path:       "deployment_profile",
			ReasonCode: "invalid_enum",
			Message:    fmt.Sprintf("deployment_profile %q is not supported", cfg.DeploymentProfile),
		})
	}

	validateApplication(&cfg.Application, &diagnostics)
	validateRootBinding(&cfg.Roots.DatabaseStorage, "roots.database_storage", cfg.DeploymentProfile, true, true, &diagnostics)
	validateRootBinding(&cfg.Roots.ObjectStorage, "roots.object_storage", cfg.DeploymentProfile, true, true, &diagnostics)
	validateRootBinding(&cfg.Roots.BackupStorage, "roots.backup_storage", cfg.DeploymentProfile, true, true, &diagnostics)
	validateRootBinding(&cfg.Roots.ReferencePackStorage, "roots.reference_pack_storage", cfg.DeploymentProfile, false, false, &diagnostics)
	validateRootBinding(&cfg.Roots.TemporaryWork, "roots.temporary_work", cfg.DeploymentProfile, false, false, &diagnostics)
	validateRootBinding(&cfg.Roots.ExportOutputs, "roots.export_outputs", cfg.DeploymentProfile, false, false, &diagnostics)
	validateDistinctManagedServiceRefs(cfg.Roots, &diagnostics)
	validateBootstrapManifestPath(&cfg.Bootstrap, presence, &diagnostics)
	applyDefaultExtensionRuntimeValues(cfg, presence)
	validateLimitRegistry(cfg.Limits, &diagnostics)
	validateExtensionRuntimeValues(*cfg, &diagnostics)
	if len(diagnostics) > 0 {
		return diagnostics
	}

	roots := collectFilesystemRoots(cfg.Roots)
	diagnostics = append(diagnostics, detectBackupStorageRootSubstitution(roots)...)
	diagnostics = append(diagnostics, detectFilesystemRootOverlap(roots)...)
	return diagnostics
}

func validateApplication(application *ApplicationConfig, diagnostics *[]Diagnostic) {
	for _, binding := range []struct {
		path  string
		value *string
	}{
		{"application.tls_certificate_path", &application.TLSCertificatePath},
		{"application.tls_private_key_path", &application.TLSPrivateKeyPath},
	} {
		if *binding.value == "" {
			*diagnostics = append(*diagnostics, Diagnostic{Path: binding.path, ReasonCode: "missing_required_key", Message: "application TLS binding is required"})
		} else if normalized, diagnostic := validateConfiguredAbsolutePOSIXPath(*binding.value, binding.path, "application TLS binding"); diagnostic != nil {
			*diagnostics = append(*diagnostics, *diagnostic)
		} else {
			*binding.value = normalized
		}
	}
	if strings.TrimSpace(application.PublicOrigin) == "" {
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       "application.public_origin",
			ReasonCode: "missing_required_key",
			Message:    "application public origin is required",
		})
		return
	}

	parsed, err := url.Parse(application.PublicOrigin)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       "application.public_origin",
			ReasonCode: "invalid_origin",
			Message:    "application public origin must be an absolute https origin",
		})
		return
	}
	if parsed.Scheme != "https" || parsed.Hostname() == "" {
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       "application.public_origin",
			ReasonCode: "invalid_origin",
			Message:    "application public origin scheme must be https",
		})
		return
	}
	if parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || strings.Contains(application.PublicOrigin, "#") {
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       "application.public_origin",
			ReasonCode: "invalid_origin",
			Message:    "application public origin must not include userinfo, path, query, or fragment",
		})
		return
	}
	// Core 04 REQ-04-110: the configured text must already be the browser's
	// ASCII Origin serialization, and it is never rewritten, so the WebSocket
	// Origin comparison and the derived OIDC redirect and SAML ACS URLs use
	// exactly the configured text.
	if serialized, ok := browserOriginSerialization(parsed); !ok || serialized != application.PublicOrigin {
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       "application.public_origin",
			ReasonCode: "invalid_origin",
			Message:    "application public origin must be written as a browser sends it in Origin",
		})
	}
}

// browserOriginSerialization returns the ASCII serialization of an https
// origin (RFC 6454 §6.2): the lowercase scheme and host, an ASCII host (an
// internationalized name in its A-label form), and the port only when it is
// not the default 443, in decimal without leading zeros.
func browserOriginSerialization(parsed *url.URL) (string, bool) {
	host := parsed.Hostname()
	for index := 0; index < len(host); index++ {
		if character := host[index]; character >= utf8.RuneSelf || 'A' <= character && character <= 'Z' {
			return "", false
		}
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	serialized := "https://" + host
	if port := parsed.Port(); port != "" || strings.HasSuffix(parsed.Host, ":") {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 || strconv.Itoa(number) != port || number == 443 {
			return "", false
		}
		serialized += ":" + port
	}
	return serialized, true
}

func validateStartupFilesystemRoots(bindings RootBindings) []Diagnostic {
	return validateFilesystemRoots(bindings, unix.W_OK|unix.X_OK)
}

func validateInspectionFilesystemRoots(bindings RootBindings) []Diagnostic {
	return validateFilesystemRoots(bindings, unix.R_OK|unix.X_OK)
}

func validateFilesystemRoots(bindings RootBindings, access uint32) []Diagnostic {
	roots := collectFilesystemRoots(bindings)
	for i := range roots {
		canonicalPath, diagnostic := canonicalizeFilesystemRoot(roots[i].Path, roots[i].ConfigPath, access)
		if diagnostic != nil {
			return []Diagnostic{*diagnostic}
		}
		roots[i].Path = canonicalPath
	}

	diagnostics := detectBackupStorageRootSubstitution(roots)
	diagnostics = append(diagnostics, detectFilesystemRootOverlap(roots)...)
	if len(diagnostics) > 0 {
		return diagnostics
	}

	return nil
}

func validateRootBinding(binding *RootBinding, path string, deploymentProfile string, allowManagedService bool, managedServiceDependsOnProfile bool, diagnostics *[]Diagnostic) {
	if binding.BindingKind == "" && binding.Path == "" && binding.ServiceRef == "" {
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       path,
			ReasonCode: "missing_required_key",
			Message:    "required runtime root is missing",
		})
		return
	}

	if binding.BindingKind == "" {
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       path + ".binding_kind",
			ReasonCode: "missing_required_key",
			Message:    "binding_kind is required",
		})
		return
	}

	switch binding.BindingKind {
	case "filesystem_root":
		if binding.Path == "" {
			*diagnostics = append(*diagnostics, Diagnostic{
				Path:       path + ".path",
				ReasonCode: "missing_required_key",
				Message:    "path is required for filesystem_root bindings",
			})
		} else if normalized, diagnostic := validateConfiguredPath(binding.Path, path+".path"); diagnostic != nil {
			*diagnostics = append(*diagnostics, *diagnostic)
		} else {
			binding.Path = normalized
		}

		if binding.ServiceRef != "" {
			*diagnostics = append(*diagnostics, Diagnostic{
				Path:       path + ".service_ref",
				ReasonCode: "type_mismatch",
				Message:    "service_ref is not allowed for filesystem_root bindings",
			})
		}

	case "managed_service":
		if !allowManagedService || (managedServiceDependsOnProfile && deploymentProfile == "disconnected") {
			*diagnostics = append(*diagnostics, Diagnostic{
				Path:       path + ".binding_kind",
				ReasonCode: "profile_incompatible_binding",
				Message:    fmt.Sprintf("binding_kind %q is not allowed for deployment_profile %q", binding.BindingKind, deploymentProfile),
			})
		}

		if binding.ServiceRef == "" {
			*diagnostics = append(*diagnostics, Diagnostic{
				Path:       path + ".service_ref",
				ReasonCode: "missing_required_key",
				Message:    "service_ref is required for managed_service bindings",
			})
		}

		if binding.Path != "" {
			*diagnostics = append(*diagnostics, Diagnostic{
				Path:       path + ".path",
				ReasonCode: "type_mismatch",
				Message:    "path is not allowed for managed_service bindings",
			})
		}

	default:
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       path + ".binding_kind",
			ReasonCode: "invalid_enum",
			Message:    fmt.Sprintf("binding_kind %q is not supported", binding.BindingKind),
		})
	}
}

// validateDistinctManagedServiceRefs rejects a managed backup binding that
// names the object-storage service: both would resolve the same
// CARTULARY_S3_<REF>_* variables (Core 04 REQ-04-108). It reads no
// environment, so the server applies it without resolving the backup binding.
func validateDistinctManagedServiceRefs(roots RootBindings, diagnostics *[]Diagnostic) {
	object, backup := roots.ObjectStorage, roots.BackupStorage
	if object.BindingKind != "managed_service" || backup.BindingKind != "managed_service" {
		return
	}
	normalized := normalizeServiceRef(backup.ServiceRef)
	if normalized == "" || normalized != normalizeServiceRef(object.ServiceRef) {
		return
	}
	*diagnostics = append(*diagnostics, Diagnostic{
		Path:       "roots.backup_storage.service_ref",
		ReasonCode: "managed_service_ref_invalid",
		Message:    "backup storage service_ref must differ from roots.object_storage.service_ref after normalization",
	})
}

// normalizeServiceRef maps a managed-service reference to the <REF> segment of
// its service-binding variables (Core 04): letters are upper-cased, digits
// kept, and every other run of bytes becomes one underscore, trimmed at both
// ends. The objectstore and postgres adapters apply the same rule to name
// their variables; they keep their own copies because adapter construction
// must not import deployment configuration.
func normalizeServiceRef(value string) string {
	var builder strings.Builder
	previousUnderscore := false
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= 'a' && c <= 'z':
			builder.WriteByte(c - ('a' - 'A'))
			previousUnderscore = false
		case c >= 'A' && c <= 'Z' || c >= '0' && c <= '9':
			builder.WriteByte(c)
			previousUnderscore = false
		case !previousUnderscore:
			builder.WriteByte('_')
			previousUnderscore = true
		}
	}
	return strings.Trim(builder.String(), "_")
}

func validateConfiguredPath(raw string, path string) (string, *Diagnostic) {
	return validateConfiguredAbsolutePOSIXPath(raw, path, "filesystem root paths")
}

func validateConfiguredManifestPath(raw string, path string) (string, *Diagnostic) {
	return validateConfiguredAbsolutePOSIXPath(raw, path, "bootstrap manifest path")
}

func validateConfiguredAbsolutePOSIXPath(raw string, path string, subject string) (string, *Diagnostic) {
	if !isPOSIXAbsolutePath(raw) {
		return "", &Diagnostic{
			Path:       path,
			ReasonCode: "path_not_absolute",
			Message:    subject + " must be an absolute POSIX path",
		}
	}

	if strings.ContainsRune(raw, '\x00') {
		return "", &Diagnostic{
			Path:       path,
			ReasonCode: "path_forbidden_segment",
			Message:    subject + " must not contain NUL",
		}
	}

	if strings.HasPrefix(raw, "~") || strings.Contains(raw, "$") {
		return "", &Diagnostic{
			Path:       path,
			ReasonCode: "path_forbidden_segment",
			Message:    subject + " must not use shell expansion segments",
		}
	}

	for _, segment := range strings.Split(raw, "/") {
		if segment == "." || segment == ".." {
			return "", &Diagnostic{
				Path:       path,
				ReasonCode: "path_forbidden_segment",
				Message:    subject + " must not contain . or .. segments",
			}
		}
	}

	return cleanPOSIXPath(raw), nil
}

func validateBootstrapManifestPath(bootstrap *BootstrapConfig, presence configPresence, diagnostics *[]Diagnostic) {
	if bootstrap.FirstAdminManifestPath == "" {
		if presence.isDefined("bootstrap", "first_admin_manifest_path") {
			*diagnostics = append(*diagnostics, Diagnostic{
				Path:       "bootstrap.first_admin_manifest_path",
				ReasonCode: "path_not_absolute",
				Message:    "bootstrap manifest path must be an absolute POSIX path when configured",
			})
		}
		return
	}

	if normalized, diagnostic := validateConfiguredManifestPath(bootstrap.FirstAdminManifestPath, "bootstrap.first_admin_manifest_path"); diagnostic != nil {
		*diagnostics = append(*diagnostics, *diagnostic)
	} else {
		bootstrap.FirstAdminManifestPath = normalized
	}
}

func applyDefaultLimitValues(cfg *document, presence configPresence) {
	applyDefaultInt64(&cfg.Limits.ObjectBlobs.MaxDeclaredByteSize, defaultObjectBlobMaxDeclaredByteSize, presence, "limits", "object_blobs", "max_declared_byte_size")
	applyDefaultInt64(&cfg.Limits.Imports.MaxCSVSourceBytes, defaultImportMaxCSVSourceBytes, presence, "limits", "imports", "max_csv_source_bytes")
	applyDefaultInt64(&cfg.Limits.Imports.MaxXLSXSourceBytes, defaultImportMaxXLSXSourceBytes, presence, "limits", "imports", "max_xlsx_source_bytes")
	applyDefaultInt64(&cfg.Limits.Imports.MaxRows, defaultImportMaxRows, presence, "limits", "imports", "max_rows")
	applyDefaultInt64(&cfg.Limits.Imports.MaxColumns, defaultImportMaxColumns, presence, "limits", "imports", "max_columns")
	applyDefaultInt64(&cfg.Limits.Imports.MaxCells, defaultImportMaxCells, presence, "limits", "imports", "max_cells")
	applyDefaultInt64(&cfg.Limits.Imports.MaxUnitsPerSession, defaultImportMaxUnitsPerSession, presence, "limits", "imports", "max_units_per_session")
	applyDefaultInt64(&cfg.Limits.Imports.MaxDiscoveredCellsPerSession, defaultImportMaxDiscoveredCellsPerSession, presence, "limits", "imports", "max_discovered_cells_per_session")
	applyDefaultInt64(&cfg.Limits.Archives.DefaultMaxExtractedBytes, defaultArchiveMaxExtractedBytes, presence, "limits", "archives", "default_max_extracted_bytes")
	applyDefaultInt64(&cfg.Limits.Archives.MaxCompressionRatio, defaultArchiveMaxCompressionRatio, presence, "limits", "archives", "max_compression_ratio")
	applyDefaultInt64(&cfg.Limits.Archives.MaxMembers, defaultArchiveMaxMembers, presence, "limits", "archives", "max_members")
	applyDefaultInt64(&cfg.Limits.ReferencePacks.MaxExtractedBytes, defaultReferencePackMaxExtractedBytes, presence, "limits", "reference_packs", "max_extracted_bytes")
	applyDefaultInt64(&cfg.Limits.ReferencePacks.MaxContainerBytes, defaultReferencePackMaxContainerBytes, presence, "limits", "reference_packs", "max_container_bytes")
	applyDefaultInt64(&cfg.Limits.ReferencePacks.MaxVerificationSeconds, defaultReferencePackMaxVerificationSeconds, presence, "limits", "reference_packs", "max_verification_seconds")
	applyDefaultInt64(&cfg.Limits.IncidentBundles.MaxExtractedBytes, defaultIncidentBundleMaxExtractedBytes, presence, "limits", "incident_bundles", "max_extracted_bytes")
	applyDefaultInt64(&cfg.Limits.Previews.MaxPreviewablePayloadBytes, defaultPreviewMaxPreviewablePayloadBytes, presence, "limits", "previews", "max_previewable_payload_bytes")
	applyDefaultInt64(&cfg.Limits.Previews.MaxTextInlineBytes, defaultPreviewMaxTextInlineBytes, presence, "limits", "previews", "max_text_inline_bytes")
	applyDefaultInt64(&cfg.Limits.Database.MaxRuntimePoolConnections, defaultDatabaseMaxRuntimePoolConnections, presence, "limits", "database", "max_runtime_pool_connections")
}

// extensionRuntimeSetting binds one admitted configuration field to its complete
// integer domain. Defaulting and validation share this closed inventory.
type extensionRuntimeSetting struct {
	value                          *int64
	path                           string
	defaultValue, minimum, maximum int64
}

func extensionRuntimeSettings(cfg *document) []extensionRuntimeSetting {
	timeouts := &cfg.Timeouts.Extensions
	return []extensionRuntimeSetting{
		{&timeouts.MigrationLockSeconds, "timeouts.extensions.migration_lock_seconds", 30, 1, 300},
		{&timeouts.MigrationStepSeconds, "timeouts.extensions.migration_step_seconds", 900, 1, 3600},
		{&timeouts.ProfileMigrationSeconds, "timeouts.extensions.profile_migration_seconds", 3600, 60, 14400},
		{&timeouts.ValidationSeconds, "timeouts.extensions.validation_seconds", 60, 1, 600},
		{&timeouts.DependencyProbeSeconds, "timeouts.extensions.dependency_probe_seconds", 30, 1, 300},
		{&timeouts.ReconciliationSeconds, "timeouts.extensions.reconciliation_seconds", 300, 1, 3600},
		{&timeouts.ShutdownDrainSeconds, "timeouts.extensions.shutdown_drain_seconds", 30, 1, 300},
		{&timeouts.ProcessLeaseAcquireSeconds, "timeouts.extensions.process_lease_acquire_seconds", 30, 1, 300},
		{&timeouts.ProcessLeaseLossDetectionSeconds, "timeouts.extensions.process_lease_loss_detection_seconds", 5, 1, 30},
		{&timeouts.PublicationSeconds, "timeouts.extensions.publication_seconds", 30, 1, 300},
		{&timeouts.TransactionParticipantSeconds, "timeouts.extensions.transaction_participant_seconds", 30, 1, 300},
		{&timeouts.CancellationGraceSeconds, "timeouts.extensions.cancellation_grace_seconds", 2, 0, 30},
		{&timeouts.StagedObjectCleanupSeconds, "timeouts.extensions.staged_object_cleanup_seconds", 300, 30, 3600},
		{&timeouts.PortabilityParticipantSeconds, "timeouts.extensions.portability_participant_seconds", 300, 1, 3600},
		{&cfg.Intervals.Extensions.StagedObjectSweepSeconds, "intervals.extensions.staged_object_sweep_seconds", 300, 30, 3600},
		{&cfg.Limits.Extensions.StagedObjectCleanupBatch, "limits.extensions.staged_object_cleanup_batch", defaultExtensionStagedObjectCleanupBatch, 1, 10000},
		{&cfg.Limits.Extensions.MaxNonterminalJobsPerProfile, "limits.extensions.max_nonterminal_jobs_per_profile", defaultExtensionMaxNonterminalJobsPerProfile, 1, 1000000},
	}
}

func applyDefaultExtensionRuntimeValues(cfg *document, presence configPresence) {
	for _, setting := range extensionRuntimeSettings(cfg) {
		applyDefaultInt64(setting.value, setting.defaultValue, presence, strings.Split(setting.path, ".")...)
	}
}

func validateExtensionRuntimeValues(cfg document, diagnostics *[]Diagnostic) {
	for _, setting := range extensionRuntimeSettings(&cfg) {
		validateLimitValue(*setting.value, setting.path, setting.minimum, setting.maximum, diagnostics)
	}
}

func applyDefaultInt64(target *int64, defaultValue int64, presence configPresence, path ...string) {
	if *target != 0 || presence.isDefined(path...) {
		return
	}
	*target = defaultValue
}

func validateLimitRegistry(limits LimitConfig, diagnostics *[]Diagnostic) {
	validateLimitValue(limits.ObjectBlobs.MaxDeclaredByteSize, "limits.object_blobs.max_declared_byte_size", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Imports.MaxCSVSourceBytes, "limits.imports.max_csv_source_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Imports.MaxXLSXSourceBytes, "limits.imports.max_xlsx_source_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Imports.MaxRows, "limits.imports.max_rows", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Imports.MaxColumns, "limits.imports.max_columns", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Imports.MaxCells, "limits.imports.max_cells", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Imports.MaxUnitsPerSession, "limits.imports.max_units_per_session", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Imports.MaxDiscoveredCellsPerSession, "limits.imports.max_discovered_cells_per_session", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Archives.DefaultMaxExtractedBytes, "limits.archives.default_max_extracted_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Archives.MaxCompressionRatio, "limits.archives.max_compression_ratio", 1, 1000, diagnostics)
	validateLimitValue(limits.Archives.MaxMembers, "limits.archives.max_members", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.ReferencePacks.MaxExtractedBytes, "limits.reference_packs.max_extracted_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.ReferencePacks.MaxContainerBytes, "limits.reference_packs.max_container_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.ReferencePacks.MaxVerificationSeconds, "limits.reference_packs.max_verification_seconds", 60, 86400, diagnostics)
	validateLimitValue(limits.IncidentBundles.MaxExtractedBytes, "limits.incident_bundles.max_extracted_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Previews.MaxPreviewablePayloadBytes, "limits.previews.max_previewable_payload_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Previews.MaxTextInlineBytes, "limits.previews.max_text_inline_bytes", 1, limitRegistryMaxInt64, diagnostics)
	validateLimitValue(limits.Database.MaxRuntimePoolConnections, "limits.database.max_runtime_pool_connections", minimumDatabaseMaxRuntimePoolConnections, maximumDatabaseMaxRuntimePoolConnections, diagnostics)
}

func validateLimitValue(value int64, path string, min int64, max int64, diagnostics *[]Diagnostic) {
	switch {
	case value < min:
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       path,
			ReasonCode: "value_below_minimum",
			Message:    fmt.Sprintf("value must be at least %d", min),
		})
	case value > max:
		*diagnostics = append(*diagnostics, Diagnostic{
			Path:       path,
			ReasonCode: "value_above_maximum",
			Message:    fmt.Sprintf("value must be at most %d", max),
		})
	}
}

func detectFilesystemRootOverlap(roots []filesystemRoot) []Diagnostic {
	diagnostics := make([]Diagnostic, 0)
	for i := 0; i < len(roots); i++ {
		for j := i + 1; j < len(roots); j++ {
			switch {
			case roots[i].Path == roots[j].Path:
				diagnostics = append(diagnostics, Diagnostic{
					Path:       roots[j].ConfigPath,
					ReasonCode: "path_overlap",
					Message:    fmt.Sprintf("filesystem root %q overlaps %q", roots[j].Path, roots[i].ConfigPath),
				})
			case pathWithinRoot(roots[i].Path, roots[j].Path):
				diagnostics = append(diagnostics, Diagnostic{
					Path:       roots[j].ConfigPath,
					ReasonCode: "path_overlap",
					Message:    fmt.Sprintf("filesystem root %q overlaps %q", roots[j].Path, roots[i].ConfigPath),
				})
			case pathWithinRoot(roots[j].Path, roots[i].Path):
				diagnostics = append(diagnostics, Diagnostic{
					Path:       roots[i].ConfigPath,
					ReasonCode: "path_overlap",
					Message:    fmt.Sprintf("filesystem root %q overlaps %q", roots[i].Path, roots[j].ConfigPath),
				})
			}
		}
	}

	sortDiagnostics(diagnostics)
	return diagnostics
}

func detectBackupStorageRootSubstitution(roots []filesystemRoot) []Diagnostic {
	var backupRoot *filesystemRoot
	for i := range roots {
		if roots[i].ConfigPath == "roots.backup_storage.path" {
			backupRoot = &roots[i]
			break
		}
	}
	if backupRoot == nil {
		return nil
	}

	diagnostics := make([]Diagnostic, 0, 2)
	for _, root := range roots {
		switch root.ConfigPath {
		case "roots.export_outputs.path", "roots.temporary_work.path":
			if filesystemRootsOverlap(backupRoot.Path, root.Path) {
				diagnostics = append(diagnostics, Diagnostic{
					Path:       backupRoot.ConfigPath,
					ReasonCode: "path_overlap",
					Message:    fmt.Sprintf("backup storage root %q must remain distinct from %s", backupRoot.Path, strings.TrimSuffix(root.ConfigPath, ".path")),
				})
			}
		}
	}

	sortDiagnostics(diagnostics)
	return diagnostics
}

func filesystemRootsOverlap(left string, right string) bool {
	return left == right || pathWithinRoot(left, right) || pathWithinRoot(right, left)
}

func collectFilesystemRoots(bindings RootBindings) []filesystemRoot {
	roots := make([]filesystemRoot, 0, 6)
	if bindings.DatabaseStorage.BindingKind == "filesystem_root" {
		roots = append(roots, filesystemRoot{Path: bindings.DatabaseStorage.Path, ConfigPath: "roots.database_storage.path"})
	}
	if bindings.ObjectStorage.BindingKind == "filesystem_root" {
		roots = append(roots, filesystemRoot{Path: bindings.ObjectStorage.Path, ConfigPath: "roots.object_storage.path"})
	}
	if bindings.BackupStorage.BindingKind == "filesystem_root" {
		roots = append(roots, filesystemRoot{Path: bindings.BackupStorage.Path, ConfigPath: "roots.backup_storage.path"})
	}
	if bindings.ReferencePackStorage.BindingKind == "filesystem_root" {
		roots = append(roots, filesystemRoot{Path: bindings.ReferencePackStorage.Path, ConfigPath: "roots.reference_pack_storage.path"})
	}
	if bindings.TemporaryWork.BindingKind == "filesystem_root" {
		roots = append(roots, filesystemRoot{Path: bindings.TemporaryWork.Path, ConfigPath: "roots.temporary_work.path"})
	}
	if bindings.ExportOutputs.BindingKind == "filesystem_root" {
		roots = append(roots, filesystemRoot{Path: bindings.ExportOutputs.Path, ConfigPath: "roots.export_outputs.path"})
	}

	return roots
}

func canonicalizeFilesystemRoot(root string, configPath string, access uint32) (string, *Diagnostic) {
	reason := "path_not_readable"
	capability := "readable"
	if access&unix.W_OK != 0 {
		reason = "path_not_writable"
		capability = "writable"
	}
	cleaned := cleanPOSIXPath(root)
	existingPrefix, exists, err := nearestExistingPath(cleaned)
	if err != nil {
		return "", &Diagnostic{
			Path:       configPath,
			ReasonCode: reason,
			Message:    fmt.Sprintf("inspect filesystem root: %v", err),
		}
	}

	if !exists {
		return "", &Diagnostic{
			Path:       configPath,
			ReasonCode: reason,
			Message:    "filesystem root must resolve under an existing " + capability + " parent",
		}
	}

	info, err := os.Stat(existingPrefix)
	if err != nil {
		return "", &Diagnostic{
			Path:       configPath,
			ReasonCode: reason,
			Message:    fmt.Sprintf("stat filesystem root: %v", err),
		}
	}
	if !info.IsDir() {
		return "", &Diagnostic{
			Path:       configPath,
			ReasonCode: "type_mismatch",
			Message:    "filesystem root must resolve to a directory",
		}
	}

	resolvedPrefix, err := filepath.EvalSymlinks(existingPrefix)
	if err != nil {
		return "", &Diagnostic{
			Path:       configPath,
			ReasonCode: reason,
			Message:    fmt.Sprintf("resolve filesystem root symlinks: %v", err),
		}
	}

	resolvedPrefix = cleanPOSIXPath(resolvedPrefix)
	if unix.Access(resolvedPrefix, access) != nil {
		return "", &Diagnostic{
			Path:       configPath,
			ReasonCode: reason,
			Message:    "filesystem root is not " + capability + " for this operation",
		}
	}

	if existingPrefix == cleaned {
		return resolvedPrefix, nil
	}

	suffix := strings.TrimPrefix(cleaned, existingPrefix)
	return cleanPOSIXPath(resolvedPrefix + suffix), nil
}

func nearestExistingPath(root string) (string, bool, error) {
	current := root
	for {
		_, err := os.Stat(current)
		if err == nil {
			return current, true, nil
		}
		if !os.IsNotExist(err) {
			return "", false, err
		}

		parent := pathpkg.Dir(current)
		if parent == current {
			return "", false, nil
		}
		current = parent
	}
}

func pathWithinRoot(root string, target string) bool {
	if root == target {
		return true
	}
	if root == "/" {
		return strings.HasPrefix(target, "/")
	}
	return strings.HasPrefix(target, root+"/")
}

func cleanPOSIXPath(value string) string {
	cleaned := pathpkg.Clean(value)
	if cleaned == "." {
		return value
	}
	return cleaned
}

func isPOSIXAbsolutePath(value string) bool {
	return strings.HasPrefix(value, "/")
}

func isValidDeploymentProfile(profile string) bool {
	switch profile {
	case "disconnected", "on_prem", "cloud":
		return true
	default:
		return false
	}
}
