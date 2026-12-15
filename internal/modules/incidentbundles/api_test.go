package incidentbundles

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/contracttest"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func TestOpenAPIAndErrorRegistryContainIncidentBundleContracts_Unit(t *testing.T) {
	t.Run("production export surface is closed", func(t *testing.T) {
		actual := incidentBundleExportedDeclarations(t)
		unapproved := incidentBundleExportDifference(actual, incidentBundleExportAllowlist)
		stale := incidentBundleExportDifference(incidentBundleExportAllowlist, actual)
		if len(unapproved) != 0 || len(stale) != 0 {
			t.Fatalf("Incident Bundles exported surface mismatch: unapproved=%v stale=%v", unapproved, stale)
		}
	})

	t.Run("internal errors use one value-free response tuple", func(t *testing.T) {
		sentinels := []string{
			"SELECT secret_value FROM deployment_credentials",
			"/var/lib/cartulary/private/archive.zip",
			"s3://private-bucket/object?token=storage-secret",
			"postgres://operator:credential@database/cartulary",
			"upstream unauthorized: api_key=credential-secret",
		}
		for _, sentinel := range sentinels {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/incident-bundles/00000000-0000-4000-8000-000000000001", nil)
			writeAPIError(recorder, request, &httpapi.APIError{
				Status: http.StatusTeapot, Code: "internal_error", Message: sentinel,
				Details: map[string]any{"raw": sentinel}, Conflict: sentinel, Retryable: true,
			})
			if recorder.Code != http.StatusInternalServerError {
				t.Fatalf("internal error status = %d", recorder.Code)
			}
			var envelope map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("decode internal error response: %v", err)
			}
			payload, ok := envelope["error"].(map[string]any)
			if !ok || payload["code"] != "internal_error" || payload["message"] != "internal_error" || payload["retryable"] != false {
				t.Fatalf("internal error payload = %#v", envelope)
			}
			details, ok := payload["details"].(map[string]any)
			if !ok || len(details) != 0 || payload["conflict"] != nil || strings.Contains(recorder.Body.String(), sentinel) {
				t.Fatalf("internal error disclosed sentinel: %s", recorder.Body.String())
			}
		}
		apiErr := internalAPIError()
		if apiErr.Status != http.StatusInternalServerError || apiErr.Code != "internal_error" ||
			apiErr.Message != "internal_error" || len(apiErr.Details) != 0 {
			t.Fatalf("internal error constructor = %#v", apiErr)
		}
	})

	openAPIDoc := contracttest.OpenAPIDocument(t)
	optionalSections := openAPIObjectAt(t, openAPIDoc, "components", "schemas", "IncidentBundleResource", "properties", "optional_sections")
	if optionalSections["type"] != "array" || optionalSections["uniqueItems"] != true {
		t.Fatalf("optional_sections must remain a unique array schema: %#v", optionalSections)
	}
	optionalItems, ok := optionalSections["items"].(map[string]any)
	if !ok {
		t.Fatalf("optional_sections items schema missing: %#v", optionalSections)
	}
	enumValues, ok := optionalItems["enum"].([]any)
	if !ok || !slices.Equal(enumStrings(enumValues), []string{"reference_packs", "snapshots"}) {
		t.Fatalf("optional_sections enum tokens mismatch: %#v", optionalItems["enum"])
	}

	resourceCapabilities := openAPIObjectAt(t, openAPIDoc, "components", "schemas", "IncidentBundleResource", "properties", "required_capabilities")
	if resourceCapabilities["type"] != "array" || resourceCapabilities["maxItems"] != float64(0) {
		t.Fatalf("successful descriptor capabilities must be an empty-only array: %#v", resourceCapabilities)
	}
	resourceItems, ok := resourceCapabilities["items"].(map[string]any)
	if !ok || resourceItems["type"] != "string" || resourceItems["enum"] != nil {
		t.Fatalf("descriptor capabilities must not publish obsolete capability tokens: %#v", resourceItems)
	}
	exportRequiredCapabilities := openAPIObjectAt(t, openAPIDoc, "components", "schemas", "IncidentBundleExportRequest", "properties", "required_capabilities")
	exportItems, ok := exportRequiredCapabilities["items"].(map[string]any)
	if !ok || exportRequiredCapabilities["maxItems"] != nil || exportRequiredCapabilities["uniqueItems"] != nil || exportItems["type"] != "string" || exportItems["enum"] != nil {
		t.Fatalf("export required_capabilities must admit any structurally valid string array for semantic rejection: %#v", exportRequiredCapabilities)
	}
	paths := openAPIObjectAt(t, openAPIDoc, "paths")
	for _, path := range []string{
		"/api/v1/incident-bundles/export",
		"/api/v1/incident-bundles/{bundle_id}",
		"/api/v1/incident-bundles/import",
	} {
		if _, ok := paths[path]; !ok {
			t.Fatalf("openapi missing path %q", path)
		}
	}
	exportConflict := openAPIObjectAt(t, openAPIDoc, "paths", "/api/v1/incident-bundles/export", "post", "responses", "409")
	exportCodes, ok := exportConflict["x-cartulary-error-codes"].([]any)
	if !ok || !slices.Contains(enumStrings(exportCodes), "extension_capability_not_supported") {
		t.Fatalf("export 409 contract omits shared capability error: %#v", exportConflict)
	}
	descriptorInvalid := openAPIObjectAt(t, openAPIDoc, "paths", "/api/v1/incident-bundles/{bundle_id}", "get", "responses", "400")
	descriptorCodes, ok := descriptorInvalid["x-cartulary-error-codes"].([]any)
	if !ok || !slices.Equal(enumStrings(descriptorCodes), []string{"invalid_pagination_request"}) {
		t.Fatalf("descriptor 400 contract must use only invalid_pagination_request: %#v", descriptorInvalid)
	}
	_ = openAPIObjectAt(t, openAPIDoc, "components", "schemas", "IncidentBundleResource")
	for code, status := range map[string]int{
		"extension_capability_not_supported": http.StatusConflict,
		"incident_bundle_export_rejected":    http.StatusConflict,
		"incident_bundle_import_rejected":    http.StatusConflict,
		"incident_bundle_not_found":          http.StatusNotFound,
		"invalid_incident_bundle_request":    http.StatusBadRequest,
	} {
		contracttest.RequireErrorContract(t, code, status)
	}
}

var incidentBundleExportAllowlist = map[string]struct{}{
	"ArchiveContent":                   {},
	"ArchiveLimits":                    {},
	"ArchiveSource":                    {},
	"ErrArchiveBytesExceeded":          {},
	"ImportDependencyAccess":           {},
	"ImportDependencyFactory":          {},
	"NewImportedAttributionRecorder":   {},
	"PortableSourceAttributions":       {},
	"PreparationMembers":               {},
	"PublishedBundle":                  {},
	"RequiredStructuredPathsByVersion": {},
	"StagedBundle":                     {},
	"StoredBundle":                     {},
	"StoredStaging":                    {},
	// The assembly's telemetry observer implements the reconciliation port
	// (OpenTelemetry NLSpec OTEL-REQ-060).
	"ReconciliationObserver":  {},
	"ReconciliationResult":    {},
	"ReconciliationResults":   {},
	"ReconciliationSucceeded": {},
	"ReconciliationFailed":    {},
	"ReconciliationTimedOut":  {},
	"ReconciliationCanceled":  {},
	// The storage assembly names the entries it did not write; the
	// reconciler reports them without refusing the start (OQ-007).
	"UnexpectedStoredObjectsError":       {},
	"UnexpectedStoredObjectsError.Error": {},

	"ArtifactReferenceSource":                     {},
	"BlobPortability":                             {},
	"BundleStagingRef":                            {},
	"BundleStagingRef.String":                     {},
	"BundleStorage":                               {},
	"BundleStorageRef":                            {},
	"BundleStorageRef.String":                     {},
	"BundlesRouteContributionID":                  {},
	"ClaimStateClaimed":                           {},
	"ClaimStateRecognizedUnclaimable":             {},
	"ClaimStateUnclaimed":                         {},
	"ErrJobFinalizationIndeterminate":             {},
	"ErrPortabilityLimit":                         {},
	"ErrPortabilityPayload":                       {},
	"ErrPortabilityUnavailable":                   {},
	"ExportInvocation":                            {},
	"ExportResult":                                {},
	"ExtensionExportResultSchema":                 {},
	"ExtensionImportResultSchema":                 {},
	"ExtensionParticipant":                        {},
	"ExportSnapshotQuery":                         {},
	"ExportReadCapability":                        {},
	"ExportReadFactory":                           {},
	"PortabilityImportContext":                    {},
	"PreparedSourceValues":                        {},
	"MemberReadObserver":                          {},
	"PortabilityOptions":                          {},
	"PortabilityStagedOutputScope.AllocateStream": {},
	"ExtensionPolicy":                             {},
	"ImportInvocation":                            {},
	"ImportPreparation":                           {},
	"ImportProjectionRebuilder":                   {},
	"ValidateImportTransactionInput":              {},
	"ImportTransactionDescriptor":                 {},
	"ImportTransactionParticipantID":              {},
	"ImportedAttributionResolver":                 {},
	"IncidentBundleLimits":                        {},
	"IncidentPublicationLock":                     {},
	"JobCancellationFinalization":                 {},
	"JobFailureFinalization":                      {},
	"JobOperations":                               {},
	"JobRunner":                                   {},
	"JobSuccessFinalization":                      {},
	"JobSuccessFinalizer":                         {},
	"JobFinalizationMutation":                     {},
	"JobTransactions":                             {},
	"Limits":                                      {},
	"Module":                                      {},
	"Module.InstallCrossOwnerCoordinator":         {},
	"Module.Maintenance":                          {},
	"Module.ReconcileStorage":                     {},
	"Module.RegisterBundleWorker":                 {},
	"Module.RegisterRoutes":                       {},
	"Module.TransactionCapabilities":              {},
	"ModuleDependencies":                          {},
	"NewModule":                                   {},
	"NewPortabilityOrchestrator":                  {},
	"ParseBundleStagingRef":                       {},
	"ParseBundleStorageRef":                       {},
	"PortabilityOrchestrator":                     {},
	"PortabilityOperationPolicy":                  {},
	"PortabilityStagedOutputScope":                {},
	"PortabilityStagedOutputScope.Allocate":       {},
	"PortabilityStagedOutputScope.Refs":           {},
	"ProfileID":                                   {},
	"RecoveryObjectInventory":                     {},
	"RecoveryStateContribution":                   {},
	"StatePresence":                               {},
	"StatePresenceQuery":                          {},
}

func incidentBundleExportedDeclarations(t testing.TB) map[string]struct{} {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read Incident Bundles package: %v", err)
	}
	fileSet := token.NewFileSet()
	result := map[string]struct{}{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, filepath.Clean(entry.Name()), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		for _, declaration := range file.Decls {
			switch typed := declaration.(type) {
			case *ast.GenDecl:
				for _, specification := range typed.Specs {
					switch spec := specification.(type) {
					case *ast.TypeSpec:
						if ast.IsExported(spec.Name.Name) {
							result[spec.Name.Name] = struct{}{}
						}
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							if ast.IsExported(name.Name) {
								result[name.Name] = struct{}{}
							}
						}
					}
				}
			case *ast.FuncDecl:
				if !ast.IsExported(typed.Name.Name) {
					continue
				}
				name := typed.Name.Name
				if typed.Recv != nil {
					receiver := incidentBundleExportedReceiver(typed.Recv.List[0].Type)
					if receiver == "" {
						continue
					}
					name = receiver + "." + name
				}
				result[name] = struct{}{}
			}
		}
	}
	return result
}

func incidentBundleExportedReceiver(expression ast.Expr) string {
	switch typed := expression.(type) {
	case *ast.Ident:
		if ast.IsExported(typed.Name) {
			return typed.Name
		}
	case *ast.StarExpr:
		return incidentBundleExportedReceiver(typed.X)
	}
	return ""
}

func incidentBundleExportDifference(left map[string]struct{}, right map[string]struct{}) []string {
	var result []string
	for name := range left {
		if _, ok := right[name]; !ok {
			result = append(result, name)
		}
	}
	sort.Strings(result)
	return result
}

func TestErrorRegistryUsesExactClosedIncidentBundleSets_Unit(t *testing.T) {
	var registry struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
		ReasonRegistries []struct {
			ErrorCode   string `json:"error_code"`
			ReasonCodes []struct {
				Code string `json:"code"`
			} `json:"reason_codes"`
		} `json:"reason_registries"`
	}
	if err := json.Unmarshal([]byte(contracttest.ErrorRegistryArtifactJSON(t)), &registry); err != nil {
		t.Fatalf("decode errors registry: %v", err)
	}

	var incidentBundleCodes []string
	for _, entry := range registry.Errors {
		if strings.Contains(entry.Code, "incident_bundle") {
			incidentBundleCodes = append(incidentBundleCodes, entry.Code)
		}
	}
	slices.Sort(incidentBundleCodes)
	wantTopLevel := []string{
		"incident_bundle_export_rejected",
		"incident_bundle_import_rejected",
		"incident_bundle_not_found",
		"invalid_incident_bundle_request",
	}
	if !slices.Equal(incidentBundleCodes, wantTopLevel) {
		t.Fatalf("incident-bundle top-level errors changed: got %#v want %#v", incidentBundleCodes, wantTopLevel)
	}

	wantReasons := map[string][]string{
		"invalid_incident_bundle_request": {
			"blob_mode_not_supported",
			"duplicate_part",
			"field_not_nullable",
			"history_mode_not_supported",
			"invalid_metadata_encoding",
			"invalid_optional_sections",
			"invalid_part_content_type",
			"invalid_reference_pack_mode",
			"invalid_required_capabilities",
			"invalid_value",
			"malformed_metadata_json",
			"missing_required_field",
			"missing_required_part",
			"request_not_object",
			"unexpected_part",
			"unknown_field",
			"unsupported_upload_envelope",
		},
		"incident_bundle_export_rejected": {
			"archive_extracted_bytes_exceeded",
			"archive_member_count_exceeded",
			"extension_state_not_portable",
			"extension_state_unavailable_for_portability",
			"missing_required_blob",
			"source_family_invalid",
		},
		"incident_bundle_import_rejected": {
			"archive_bytes_exceeded",
			"archive_compression_ratio_exceeded",
			"archive_extracted_bytes_exceeded",
			"archive_member_count_exceeded",
			"blob_hash_mismatch",
			"checksum_mismatch",
			"duplicate_incident_id",
			"initial_admin_unavailable",
			"invalid_member_path",
			"malformed_manifest",
			"missing_required_blob",
			"missing_required_file",
			"reversible_change_set_limit_exceeded",
			"signature_mismatch",
			"source_family_invalid",
			"staged_upload_unavailable",
			"unsupported_bundle_version",
			"unsupported_member_type",
		},
	}
	gotReasons := map[string][]string{}
	for _, entry := range registry.ReasonRegistries {
		if _, ok := wantReasons[entry.ErrorCode]; !ok {
			continue
		}
		for _, reason := range entry.ReasonCodes {
			gotReasons[entry.ErrorCode] = append(gotReasons[entry.ErrorCode], reason.Code)
		}
		slices.Sort(gotReasons[entry.ErrorCode])
	}
	for errorCode, want := range wantReasons {
		if !slices.Equal(gotReasons[errorCode], want) {
			t.Fatalf("%s reason registry changed: got %#v want %#v", errorCode, gotReasons[errorCode], want)
		}
	}
}

func TestIncidentBundlePortabilityFailuresUseClosedRedactedDetails_Unit(t *testing.T) {
	tests := []struct {
		name          string
		err           error
		wantInvariant string
	}{
		{name: "participant admission", err: newPortabilityFailure(ErrPortabilityUnavailable, "secret-profile"), wantInvariant: "extension_payload.participant_admitted"},
		{name: "blocked participant", err: newPortabilityFailure(errPortabilityBlocked, "secret-profile"), wantInvariant: "extension_payload.participant_admitted"},
		{name: "resource bound", err: newPortabilityFailure(ErrPortabilityLimit, "secret-profile"), wantInvariant: "extension_payload.resource_bounded"},
		{name: "schema digest", err: newPortabilityFailure(ErrPortabilityPayload, "secret-profile"), wantInvariant: "extension_payload.schema_digest_valid"},
		{name: "contract", err: newPortabilityFailure(errPortabilityResult, "secret-profile"), wantInvariant: "extension_payload.contract_compatible"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			details := importRejection(test.err)
			if details["reason_code"] != "source_family_invalid" ||
				details["source_family_id"] != "extension_payload" ||
				details["invariant_id"] != test.wantInvariant {
				t.Fatalf("failure details = %#v", details)
			}
			if len(details) != 3 {
				t.Fatalf("failure details exposed an unregistered field: %#v", details)
			}
		})
	}
}

func openAPIObjectAt(t testing.TB, root map[string]any, path ...string) map[string]any {
	t.Helper()
	current := any(root)
	for _, key := range path {
		object, ok := current.(map[string]any)
		if !ok {
			t.Fatalf("openapi path %v reached non-object %#v", path, current)
		}
		current, ok = object[key]
		if !ok {
			t.Fatalf("openapi path %v missing key %q", path, key)
		}
	}
	object, ok := current.(map[string]any)
	if !ok {
		t.Fatalf("openapi path %v reached non-object %#v", path, current)
	}
	return object
}

func enumStrings(values []any) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		text, ok := value.(string)
		if !ok {
			return nil
		}
		result = append(result, text)
	}
	return result
}
