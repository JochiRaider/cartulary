#!/usr/bin/env node
import { projectOperationBindings, readOperationOwner } from "../execution/operations.mjs";
import { createHash } from "node:crypto";
import { existsSync, lstatSync, readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import {
  loadBrowserBatchManifest,
  validateBrowserBatchManifestShape,
} from "../browser/browser-batch-manifest.mjs";
import { validateSchemaSync } from "../contract/schema-registry.mjs";
import {
  executionTopologySchemaID,
  loadExecutionTopology,
  taskSurfaceOwnerSchemaID,
  taskSurfaceSchemaID,
} from "./execution-topology.mjs";
import {
  assertObjectKeys,
  assertRequiredKeys,
  assertUnique,
  readJsonObject,
  requireArray,
  requireBoolean,
  requireEnum,
  requireInteger,
  requireNullableEnum,
  requireObject,
  requireObjectArray,
  requirePositiveInteger,
  requireRepoRelativePath,
  requireRFC3339Timestamp,
  requireSchemaID,
  requireSorted,
  requireString,
  requireStringArray,
  validateObjectArray,
} from "../contract/json-shape.mjs";
import {
  validateMigrationHistory,
  validateMigrationHistoryEvidenceContracts,
  validateMigrationHistoryManifestShape,
  validateSchemaObjectOwnership,
  validateSchemaObjectOwnershipManifestShape,
} from "./database-contract-drift/index.mjs";
import {
  validateHarnessHelperOwnership,
  validateSchemaAttachmentPolicy,
} from "./schema-attachment-validation.mjs";
import { validateSchedulerManifestShape } from "../scheduler/scheduler-manifest.mjs";
import {
  loadSchedulerResourceRegistry,
  validateSchedulerResourceRegistrySemantics,
} from "../scheduler/scheduler-resources.mjs";
import {
  collectTaskSurfaceManifestErrors,
  loadTaskSurfaceManifest,
} from "./task-surface/index.mjs";
import { quickCheckRenderIndex } from "./render-execution-topology-artifacts.mjs";
import { createValidatedContext } from "../test-catalog/index.mjs";
import { validateTestCatalogImportBoundary } from "../test-catalog/index.mjs";
import { validateExecutableInputPolicy } from "../test-catalog/index.mjs";
import { validateSchemaIdentifierLiterals } from "./schema-identifier-literals.mjs";
import { validateTimelineRecipe } from "../fixtures/timeline-investigation/index.mjs";
import { renderInstrumentationDefinitions } from "./instrumentation-definitions.mjs";
import { validateFrontendVisualGoldenManifest } from "../browser/index.mjs";
import { validateStaticConfiguration } from "../static-analysis/index.mjs";


import { generateLayout } from "../workspace/layout.mjs";
import validateAgentFinalizeSummary from "../contract/generated/schema-validators/validateCartularyAgentFinalizeSummary.cjs";
import validateContractFamilyRegistry from "../contract/generated/schema-validators/validateCartularyContractFamilyRegistry.cjs";
import validateFallowReachabilityOwner from "../contract/generated/schema-validators/validateCartularyFallowReachabilityOwner.cjs";
import validateFrontendVisualFixtureRegistry from "../contract/generated/schema-validators/validateCartularyFrontendVisualFixtureRegistry.cjs";
import validateFrontendVisualGoldenManifestSchema from "../contract/generated/schema-validators/validateCartularyFrontendVisualGoldenManifest.cjs";
import validateFrontendVisualNormalization from "../contract/generated/schema-validators/validateCartularyFrontendVisualNormalization.cjs";
import validateFrontendVisualRendererProfile from "../contract/generated/schema-validators/validateCartularyFrontendVisualRendererProfile.cjs";
import validateFrontendVisualTimelineProfiles from "../contract/generated/schema-validators/validateCartularyFrontendVisualTimelineProfiles.cjs";
import validateHarnessInstrumentationDefinitions from "../contract/generated/schema-validators/validateCartularyHarnessInstrumentationDefinitions.cjs";
import validateNetworkFlowContractIndex from "../contract/generated/schema-validators/validateCartularyNetworkFlowContractIndex.cjs";
import validateNetworkFlowFixtureManifest from "../contract/generated/schema-validators/validateCartularyNetworkFlowFixtureManifest.cjs";
import validateNetworkFlowFixtureScenario from "../contract/generated/schema-validators/validateCartularyNetworkFlowFixtureScenario.cjs";
import validateNetworkFlowGraphSemantics from "../contract/generated/schema-validators/validateCartularyNetworkFlowGraphSemantics.cjs";
import validateNetworkFlowOperationPolicy from "../contract/generated/schema-validators/validateCartularyNetworkFlowOperationPolicy.cjs";
import validateNetworkFlowResourceLimits from "../contract/generated/schema-validators/validateCartularyNetworkFlowResourceLimits.cjs";
import validateNetworkFlowTimezoneRulesetProvenance from "../contract/generated/schema-validators/validateCartularyNetworkFlowTimezoneRulesetProvenance.cjs";
import validateProjectionProviderManifest from "../contract/generated/schema-validators/validateCartularyProjectionProviderManifest.cjs";
import validateSecurityThreatModelSchema from "../contract/generated/schema-validators/validateCartularySecurityThreatModel.cjs";
import validateTestSupportInventory from "../contract/generated/schema-validators/validateCartularyTestSupportInventory.cjs";
import validateToolRunSummary from "../contract/generated/schema-validators/validateCartularyToolRunSummary.cjs";
import validateHarnessInstrumentationDefs from "../contract/generated/schema-validators/validateCartularyHarnessInstrumentationDefs.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "..", "..", "..");
const generatedArtifactPolicySchemaID =
  "cartulary.generated_artifact_policy.v1";
const contractFamilyRegistrySchemaID = validateContractFamilyRegistry.schemaID;
const frontendImportBoundariesSchemaID =
  "cartulary.frontend_import_boundaries.v2";
const bootstrapAdminSchemaID = "cartulary.bootstrap_admin.v1";
const toolRunSummarySchemaID = validateToolRunSummary.schemaID;
const fallowStaticSummarySchemaID = "cartulary.fallow_static_summary.v2";
const projectionProviderManifestSchemaID =
  validateProjectionProviderManifest.schemaID;
const networkFlowFixtureManifestSchemaID =
  validateNetworkFlowFixtureManifest.schemaID;
const networkFlowContractIndexSchemaID =
  validateNetworkFlowContractIndex.schemaID;
const networkFlowTimezoneRulesetProvenanceSchemaID =
  validateNetworkFlowTimezoneRulesetProvenance.schemaID;
const frontendVisualDesignContractIDs = Object.freeze(
  Array.from(
    { length: 14 },
    (_, index) => `D-VFIX-${String(index + 1).padStart(3, "0")}`,
  ),
);

const makeTargetPattern = /^[A-Za-z0-9_.-]+$/;
const snakeIDPattern = /^[a-z][a-z0-9_]*$/;
const sha256Pattern = /^[a-f0-9]{64}$/;
const networkFlowFixtureIDPattern = /^NF-FIX-\d{3}-[a-z0-9][a-z0-9-]*$/;
const manifestRelativePathPattern =
  /^(?!\/)(?!.*(?:^|\/)\.\.(?:\/|$))(?!.*\/\/)[A-Za-z0-9._@+-]+(?:\/[A-Za-z0-9._@+-]+)*$/;
const topologyTopLevelKeys = new Set([
  "schema_id",
  "runtime_profiles",
  "resource_profiles",
  "physical_resource_claims",
  "browser_reset_policy",
  "browser_lane_policy",
  "service_resource_minimums",
  "generated_outputs",
  "runtime_binaries",
  "execution_dependencies",
  "task_surface_owner",
  "browser_e2e_batch",
]);
const generatedArtifactPolicyKeys = new Set([
  "schema_id",
  "ignored_sentinel_filenames",
  "generated_roots",
  "generated_files",
  "lint_scope_checks",
]);
const contractFamilyRegistryKeys = new Set([
  "$schema",
  "schema_id",
  "registry_id",
  "note",
  "families",
]);
const contractFamilyRegistryRequiredKeys = new Set([
  "$schema",
  "schema_id",
  "registry_id",
  "note",
  "families",
]);
const contractFamilyEntryKeys = new Set([
  "family_id",
  "contract_root",
  "generation_status",
  "go_name",
  "output_order",
  "generated_outputs",
  "typescript_projections",
  "activation_dependency_ids",
  "description",
]);
const testSupportInventoryKeys = new Set([
  "schema_id",
  "go_support_roots",
  "shared_data_roots",
]);
const goSupportRootKeys = new Set([
  "path",
  "owner",
  "posture",
  "runtime_scan",
  "support_scan",
  "service_starting",
  "rationale",
]);
const sharedDataRootKeys = new Set([
  "path",
  "owner",
  "posture",
  "data_kind",
  "file_roles",
  "owner_semantic_data_policy",
  "retained_path_policy",
  "rationale",
]);
const networkFlowContractIndexKeys = new Set([
  "$schema",
  "schema_id",
  "profile_id",
  "contract_major",
  "family_id",
  "owner_id",
  "contract_files",
  "public_schema_ids",
  "closure_policy",
]);
const networkFlowContractFilesKeys = new Set([
  "routes",
  "schemas",
  "errors",
  "import_facade_binding",
  "import_owner_error",
  "timezone_provenance",
  "key_rings",
  "mapping_registry",
  "presentation",
  "reporting_graph_source",
  "resource_limits",
  "resource_limits_configuration_schema",
  "graph_semantics",
  "operation_policy",
]);
const networkFlowClosurePolicyKeys = new Set([
  "objects_closed_by_default",
  "dynamic_maps_must_name_key_pattern",
  "raw_source_values_forbidden_outside_diagnostics",
]);
const networkFlowRouteContractKeys = new Set([
  "schema_id",
  "profile_id",
  "contract_major",
  "route_root",
  "path_parameters",
  "import_integration",
  "routes",
]);
const networkFlowPathParameterKeys = new Set(["format", "schema_def", "admission_stage", "not_found"]);
const networkFlowNotFoundKeys = new Set(["code", "http_status", "details"]);
// The admission projection of NF NLSpec Table 6-B and Table 21-C (Core 01
// REQ-01-707): each path placeholder's format, admission stage and the
// not-found response a malformed value receives.
const expectedNetworkFlowPathParameters = {
  graph_view_id: {
    schema_def: "GraphViewID",
    admission_stage: "resource_path",
    not_found: {
      code: "network_flow_graph_view_not_found",
      http_status: 404,
      details: { field: "graph_view_id", reason_code: "not_found", retry_action: "refresh_resource" },
    },
  },
  incident_id: {
    format: "uuid",
    admission_stage: "incident_visibility_role_lifecycle",
    not_found: { code: "incident_not_found", http_status: 404, details: {} },
  },
  network_flow_table_id: {
    schema_def: "TableID",
    admission_stage: "resource_path",
    not_found: {
      code: "network_flow_table_not_found",
      http_status: 404,
      details: {
        allowed_states: ["active"],
        network_flow_table_id: null,
        reason_code: "not_found",
        retry_action: "refresh_resource",
        table_status: null,
      },
    },
  },
};
// Declared security by idempotency class: every Network Flow operation
// requires a session, and a cookie session pairs CSRF on mutating routes.
const expectedNetworkFlowRouteSecurity = {
  read_route: [["bearerSession"], ["sessionCookie"]],
  client_txn_id_required: [["bearerSession"], ["csrfCookie", "csrfHeader", "sessionCookie"]],
};
const networkFlowImportIntegrationKeys = new Set([
  "target_kind",
  "target_table_schema_id",
  "resource_ref_kind",
  "default_source_profile_id",
  "default_parser_profile_id",
  "default_unknown_column_policy",
  "owner_facade",
  "mapping_preview_route",
  "source_inspection_route",
  "owner_facade_operations",
]);
const networkFlowFacadeOperationKeys = new Set([
  "operation",
  "request_schema_id",
  "success_schema_id",
]);
const networkFlowRouteEntryKeys = new Set([
  "route_id",
  "method",
  "path",
  "auth_context",
  "security",
  "request_schema_id",
  "continuation_schema_id",
  "success_schema_id",
  "success_http_statuses",
  "idempotency",
  "primary_errors",
  "audit_event",
]);
const networkFlowErrorContractKeys = new Set([
  "schema_id",
  "profile_id",
  "contract_major",
  "errors",
  "reason_registries",
  "retry_actions",
]);
const networkFlowErrorEntryKeys = new Set([
  "code",
  "contexts",
  "http_status",
  "retry_action",
]);
const networkFlowReasonRegistryKeys = new Set(["error_code", "reason_codes"]);
const frontendBoundaryKeys = new Set([
  "schema_id",
  "scan_roots",
  "scan_excludes",
  "acyclic_import_graphs",
  "singleton_imports",
  "rules",
  "raw_design_token_literal_checks",
  "stored_timestamp_text_checks",
  "interface_text_term_checks",
  "selector_contract",
]);
const frontendBoundaryInterfaceTextTermCheckKeys = new Set([
  "id",
  "level",
  "message",
  "terms",
  "applies_to",
]);
const frontendBoundaryStoredTimestampTextCheckKeys = new Set([
  "id",
  "level",
  "message",
  "field_suffix",
  "applies_to",
]);
const frontendBoundarySelectorContractKeys = new Set([
  "compiler_options",
  "contract_modules",
  "contract_sources",
  "test_sources",
  "test_id_function_suffix",
  "test_attribute",
]);
const projectionProviderManifestKeys = new Set([
  "schema_id",
  "manifest_version",
  "authority",
  "source_registry",
  "import_policy",
  "providers",
]);
const projectionProviderImportPolicyKeys = new Set([
  "approved_root_importers",
  "approved_adapter_packages",
  "approved_contract_packages",
]);
const projectionProviderEntryKeys = new Set([
  "provider_id",
  "schema_version",
  "source_owner_module",
  "projection_storage_owner_module",
  "view_schema_ids",
  "projection_table_ids",
  "source_record_types",
  "source_authority_modules",
  "capabilities",
  "restore_rebuild",
  "status",
  "facade_packages",
  "rebuild_after",
  "characterization_refs",
]);
const projectionProviderCapabilityKeys = new Set([
  "query",
  "refresh_row",
  "restore_rebuild",
  "incident_rebuild",
]);
const projectionProviderAuthority =
  "validation_only_code_backed_registry_authoritative";
const projectionProviderDescriptorVersion =
  "projection_provider_descriptor.v3";
const projectionProviderSourceAuthorityModules = new Set([
  "assessments",
  "artifacts",
  "auth",
  "collaboration",
  "database_migrations",
  "deployment_admin",
  "entities",
  "evidence",
  "graphprojection",
  "harness_support",
  "imports",
  "incidentbundles",
  "incidents",
  "indicators",
  "jobapi",
  "links",
  "networkflow",
  "parties",
  "platform_jobs",
  "projections",
  "records",
  "recovery",
  "reference_data",
  "reportcomposition",
  "reporting",
  "revisions",
  "savedviews",
  "tasksdecisions",
  "timeline",
  "viewschemas",
  "workbook",
]);
const projectionProviderStatusValues = new Set([
  "active",
  "deprecated",
  "experimental",
]);
const projectionProviderRestoreRebuildValues = new Set([
  "required",
  "nonparticipating",
  "unsupported",
]);
const networkFlowFixtureManifestKeys = new Set([
  "schema_id",
  "manifest_version",
  "fixture_id",
  "profile_id",
  "freeze",
  "source_files",
  "expected_artifacts",
  "transcript_files",
  "source_bundle_sha256",
  "expected_bundle_sha256",
  "extensions",
]);
const networkFlowFixtureFreezeKeys = new Set([
  "status",
  "revision",
  "change_policy",
]);
const networkFlowTimezoneProvenanceKeys = new Set([
  "schema_id",
  "ruleset_id",
  "profile_id",
  "iana_version",
  "release",
  "source_archive",
  "detached_signature",
  "license",
  "embedded_file_hashes",
  "conformance_policy",
]);
const networkFlowTimezoneReleaseKeys = new Set([
  "released_at",
  "release_date",
  "release_index_url",
  "release_archive_index_url",
]);
const networkFlowTimezoneArchiveKeys = new Set([
  "distribution",
  "file_name",
  "url",
  "media_type",
  "size_bytes",
  "sha256",
]);
const networkFlowTimezoneSignatureKeys = new Set([
  "file_name",
  "url",
  "media_type",
  "size_bytes",
  "sha256",
  "openpgp_fingerprint",
  "openpgp_key_id",
  "signature_created_at",
]);
const networkFlowTimezoneLicenseKeys = new Set([
  "source_path",
  "summary",
  "sha256",
  "data_only_distribution_requires_bsd_3_clause_exception",
]);
const networkFlowTimezoneEmbeddedFileKeys = new Set([
  "path",
  "size_bytes",
  "sha256",
]);
const networkFlowTimezoneConformancePolicyKeys = new Set([
  "host_timezone_database_authoritative",
  "host_locale_authoritative",
  "latest_url_allowed",
  "verification_required_before_use",
  "allowed_internal_ruleset_substitution",
]);
const networkFlowFixtureSourceFileKeys = new Set([
  "logical_path",
  "media_type",
  "size_bytes",
  "sha256",
  "role",
  "newline_policy",
]);
const networkFlowFixtureExpectedArtifactKeys = new Set([
  "logical_path",
  "media_type",
  "size_bytes",
  "sha256",
  "role",
]);
const networkFlowFixtureTranscriptFileKeys = new Set([
  "logical_path",
  "media_type",
  "size_bytes",
  "sha256",
  "transcript_kind",
]);
const bootstrapAdminKeys = new Set([
  "bootstrap_schema_id",
  "bootstrap_artifact_id",
  "email",
  "display_name",
  "initial_password",
]);
const toolRunSummaryKeys = new Set([
  "schema_id",
  "target",
  "command",
  "status",
  "exit_code",
  "started_at",
  "completed_at",
  "duration_ms",
  "output_mode",
  "result_root",
  "run_id",
  "run_root",
  "summary_artifacts",
  "log_artifacts",
  "work_units",
  "evidence_targets",
  "helper_units",
  "counts",
  "step_accounting",
  "failure_class",
  "failure_reason",
  "failures",
  "slowest",
  "warnings",
  "rerun_commands",
  "scheduler_timing",
  "extensions",
]);
const toolRunCommandKeys = new Set(["cwd", "argv", "make_target", "env"]);
const toolRunFileArtifactKeys = new Set(["role", "path_kind", "format", "path"]);
const toolRunDirectoryArtifactKeys = new Set(["role", "path_kind", "path"]);
const toolRunArtifactPathKinds = new Set(["file", "directory"]);
const toolRunArtifactFormats = new Set([
  "json",
  "jsonl",
  "log",
  "markdown",
  "sarif",
  "text",
]);
const toolRunStatusValues = new Set(["pass", "fail"]);
const toolRunOutputModes = new Set([
  "quiet",
  "summary",
  "ci",
  "verbose",
  "debug",
  "machine",
]);
const toolRunFailureClasses = new Set([
  "product",
  "config",
  "infra",
  "harness",
  "artifact",
  "timing",
  "interrupted",
  "unknown",
]);
const toolRunFailureReasons = new Set([
  "usage_error",
  "configuration_error",
  "preflight_error",
  "service_start_error",
  "service_readiness_timeout",
  "fixture_error",
  "resource_conflict",
  "test_assertion_failure",
  "contract_violation",
  "server_fatal",
  "security_finding",
  "child_target_failure",
  "tool_diagnostic_failure",
  "scheduler_accounting_error",
  "test_accounting_unmapped",
  "artifact_error",
  "cleanup_error",
  "duration_baseline_drift",
  "timeout_failure",
  "cancelled_or_interrupted",
  "unknown_failure",
]);
const toolRunCountKeys = new Set([
  "steps",
  "tests",
  "failed",
  "non_test",
  "non_test_failed",
  "packages",
]);
const toolRunStepAccountingKeys = new Set([
  "authoritative",
  "support",
  "raw",
  "tooling_support",
  "unowned_regression",
  "unmapped",
  "authoritative_failed",
  "support_failed",
  "raw_failed",
  "tooling_support_failed",
  "unowned_regression_failed",
  "unmapped_failed",
  "missing",
]);
const toolRunWorkUnitKeys = new Set([
  "id",
  "completed",
  "total",
  "aborted_after",
  "status",
]);
const toolRunEvidenceTargetKeys = new Set(["target", "status", "run_root"]);
const toolRunHelperUnitKeys = new Set(["target", "status", "run_root"]);
const toolRunSlowestKeys = new Set(["id", "duration_ms", "kind"]);
const extensionKeyPattern =
  /^(?:cartulary\.[A-Za-z0-9_.-]+|[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+){2,})$/u;
const generatedArtifactEntryKeys = new Set([
  "path",
  "allowed_extensions",
  "required_marker",
]);
const lintScopeCheckKeys = new Set([
  "shell_sources",
  "biome",
  "frontend_import_boundaries",
]);
const lintShellSourceKeys = new Set([
  "path",
  "must_contain",
  "must_not_contain",
]);
const lintBiomeKeys = new Set([
  "path",
  "required_files_includes",
  "forbidden_files_includes",
  "required_override_includes",
]);
const lintFrontendBoundaryKeys = new Set([
  "path",
  "required_scan_excludes",
  "required_restricted_paths",
]);
const frontendBoundaryRuleKeys = new Set([
  "id",
  "level",
  "message",
  "applies_to",
  "allowed_importers",
  "restricted_imports",
]);
const frontendBoundaryAcyclicGraphKeys = new Set([
  "id",
  "level",
  "message",
  "applies_to",
]);
const frontendBoundaryAppliesToKeys = new Set(["include", "exclude"]);
const frontendBoundaryRawDesignLiteralCheckKeys = new Set([
  "id",
  "level",
  "message",
  "design_document",
  "token_namespaces",
  "applies_to",
]);
const restrictedImportKeys = new Set([
  "kind",
  "name",
  "names",
  "path",
  "package_roots",
  "include_subpaths",
]);
const singletonImportKeys = new Set([
  "id",
  "level",
  "message",
  "specifier",
  "required_count",
  "allowed_importers",
]);
const frontendBoundaryLevelValues = new Set(["error", "warning"]);
const restrictedImportKindValues = new Set([
  "package",
  "path_prefix",
  "node_builtin",
  "workspace_package_facade",
]);
const goSupportPostures = new Set(["shared", "owner_local", "platform_facade"]);
const scanTreatments = new Set(["included", "excluded"]);
const supportScanTreatments = new Set(["included", "not_applicable"]);
const sharedDataKinds = new Set([
  "bootstrap_manifest",
  "http_envelope",
  "otel_evidence",
  "platform_config",
  "platform_diagnostics",
  "websocket_protocol",
]);
const sharedDataPostures = new Set(["shared"]);
const sharedDataPolicies = new Set([
  "reject_unclassified",
  "adopted_external_evidence",
]);
const retainedPathPolicies = new Set([
  "stable",
  "move_only_with_owner_accounting",
]);
const sharedDataFileRoles = new Set(["fixture", "golden", "manifest", "placeholder"]);
const discoveredGoSupportRoots = Object.freeze([
  "internal/platform/contracttest",
  "internal/testutil",
  "tools",
]);
const sharedDataFacadeRoots = Object.freeze([
  "internal/testutil/fixtures",
  "internal/testutil/golden",
]);
const phaseShapedSupportPathPattern = /(?:^|\/)phase\d+(?:store)?test(?:\/|$)/;
function usage() {
  throw new Error(
    "usage: check-json-shapes.mjs [--root <path>] [--kind <kind> --file <path>]",
  );
}

function parseArgs(argv) {
  const options = {
    root: repoRoot,
    kind: "",
    file: "",
  };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--root") {
      options.root = argv[index + 1] ?? "";
      index += 1;
      continue;
    }
    if (arg === "--kind") {
      options.kind = argv[index + 1] ?? "";
      index += 1;
      continue;
    }
    if (arg === "--file") {
      options.file = argv[index + 1] ?? "";
      index += 1;
      continue;
    }
    usage();
  }
  if (!options.root) {
    usage();
  }
  if ((options.kind === "") !== (options.file === "")) {
    usage();
  }
  options.root = path.resolve(options.root);
  if (options.file) {
    options.file = path.isAbsolute(options.file)
      ? options.file
      : path.join(options.root, options.file);
  }
  return options;
}

function repoFile(root, relativePath) {
  return path.join(root, relativePath);
}

function readShapeFile(file, label = file) {
  return readJsonObject(file, label);
}

function validateExecutionTopologyShape(file) {
  const topology = readShapeFile(file, file);
  assertObjectKeys(topology, topologyTopLevelKeys, file);
  requireSchemaID(topology, executionTopologySchemaID, file);
  const dependencies = requireObjectArray(
    topology.execution_dependencies,
    `${file}.execution_dependencies`,
    { nonEmpty: true },
  );
  assertUnique(
    dependencies.map((entry, index) =>
      requireString(
        entry.id,
        `${file}.execution_dependencies[${index + 1}].id`,
        {
          pattern: snakeIDPattern,
        },
      ),
    ),
    `${file}.execution_dependencies.id`,
  );
  requireString(topology.task_surface_owner, `${file}.task_surface_owner`);
}

function validateTaskSurfaceOwnerShape(file) {
  const taskSurface = readShapeFile(file, file);
  validateSchemaSync(taskSurfaceOwnerSchemaID, taskSurface);
  const targets = requireObjectArray(
    taskSurface.targets,
    `${file}.targets`,
    {
      nonEmpty: true,
    },
  );
  assertUnique(
    targets.map((entry, index) =>
      requireString(
        entry.name,
        `${file}.targets[${index + 1}].name`,
        {
          pattern: makeTargetPattern,
        },
      ),
    ),
    `${file}.targets.name`,
  );
  const { schema_id: _schemaID, ...projection } = projectOperationBindings(taskSurface, readOperationOwner(repoRoot));
  const errors = collectTaskSurfaceManifestErrors({
    schema_id: taskSurfaceSchemaID,
    ...projection,
  }, { requireSequenceTopology: false });
  if (errors.length > 0) {
    throw new Error(
      `${file} is invalid:\n${errors.map((error) => `  - ${error}`).join("\n")}`,
    );
  }
}

function validateTaskSurfaceShape(file) {
  const manifest = readShapeFile(file, file);
  requireSchemaID(manifest, taskSurfaceSchemaID, file);
  const errors = collectTaskSurfaceManifestErrors(manifest);
  if (errors.length > 0) {
    throw new Error(
      `${file} is invalid:\n${errors.map((error) => `  - ${error}`).join("\n")}`,
    );
  }
}

function validateBrowserBatchShape(file) {
  validateBrowserBatchManifestShape(file, file);
}

function validateGeneratedArtifactEntry(entry, label) {
  requireRepoRelativePath(entry.path, `${label}.path`);
  requireStringArray(entry.allowed_extensions, `${label}.allowed_extensions`, {
    nonEmpty: true,
  });
  requireString(entry.required_marker, `${label}.required_marker`);
}

function validateGeneratedArtifactPolicyShape(file) {
  const policy = readShapeFile(file, file);
  assertObjectKeys(policy, generatedArtifactPolicyKeys, file);
  requireSchemaID(policy, generatedArtifactPolicySchemaID, file);
  requireStringArray(
    policy.ignored_sentinel_filenames ?? [],
    `${file}.ignored_sentinel_filenames`,
  );
  validateObjectArray(
    policy.generated_roots ?? [],
    `${file}.generated_roots`,
    { keys: generatedArtifactEntryKeys },
    validateGeneratedArtifactEntry,
  );
  validateObjectArray(
    policy.generated_files ?? [],
    `${file}.generated_files`,
    { keys: generatedArtifactEntryKeys },
    validateGeneratedArtifactEntry,
  );
  const lintScope = requireObject(
    policy.lint_scope_checks,
    `${file}.lint_scope_checks`,
  );
  assertObjectKeys(lintScope, lintScopeCheckKeys, `${file}.lint_scope_checks`);
  for (const [index, source] of requireObjectArray(
    lintScope.shell_sources,
    `${file}.lint_scope_checks.shell_sources`,
    { nonEmpty: true },
  ).entries()) {
    const label = `${file}.lint_scope_checks.shell_sources[${index + 1}]`;
    assertObjectKeys(source, lintShellSourceKeys, label);
    requireRepoRelativePath(source.path, `${label}.path`);
    requireStringArray(source.must_contain, `${label}.must_contain`, {
      nonEmpty: true,
    });
    requireStringArray(
      source.must_not_contain ?? [],
      `${label}.must_not_contain`,
    );
  }
  const biome = requireObject(
    lintScope.biome,
    `${file}.lint_scope_checks.biome`,
  );
  assertObjectKeys(biome, lintBiomeKeys, `${file}.lint_scope_checks.biome`);
  requireRepoRelativePath(biome.path, `${file}.lint_scope_checks.biome.path`);
  requireStringArray(
    biome.required_files_includes,
    `${file}.lint_scope_checks.biome.required_files_includes`,
  );
  requireStringArray(
    biome.forbidden_files_includes,
    `${file}.lint_scope_checks.biome.forbidden_files_includes`,
  );
  requireStringArray(
    biome.required_override_includes,
    `${file}.lint_scope_checks.biome.required_override_includes`,
  );
  const frontendBoundaries = requireObject(
    lintScope.frontend_import_boundaries,
    `${file}.lint_scope_checks.frontend_import_boundaries`,
  );
  assertObjectKeys(
    frontendBoundaries,
    lintFrontendBoundaryKeys,
    `${file}.lint_scope_checks.frontend_import_boundaries`,
  );
  requireRepoRelativePath(
    frontendBoundaries.path,
    `${file}.lint_scope_checks.frontend_import_boundaries.path`,
  );
  requireStringArray(
    frontendBoundaries.required_scan_excludes,
    `${file}.lint_scope_checks.frontend_import_boundaries.required_scan_excludes`,
  );
  requireStringArray(
    frontendBoundaries.required_restricted_paths,
    `${file}.lint_scope_checks.frontend_import_boundaries.required_restricted_paths`,
  );
}

export function validateContractFamilyRegistryShape(file) {
  const registry = readShapeFile(file, file);
  assertSchema(validateContractFamilyRegistry, registry);
  assertObjectKeys(registry, contractFamilyRegistryKeys, file);
  assertRequiredKeys(registry, contractFamilyRegistryRequiredKeys, file);
  requireSchemaID(registry, contractFamilyRegistrySchemaID, file);
  requireExact(
    requireString(registry.registry_id, `${file}.registry_id`),
    "cartulary.contract_families.v1",
    `${file}.registry_id`,
  );
  requireString(registry.note, `${file}.note`);
  const familyIDs = [];
  const contractRoots = [];
  const goNames = [];
  const outputOrders = [];
  const generatedOutputOwners = new Map();
  const projectionOutputOwners = new Map();
  const projectionIdentifierOwners = new Map();
  const activeIDsByOrder = [];
  const plannedIDs = [];
  validateObjectArray(
    registry.families,
    `${file}.families`,
    {
      nonEmpty: true,
      keys: contractFamilyEntryKeys,
      requiredKeys: contractFamilyEntryKeys,
    },
    (entry, label) => {
      const familyID = requireString(entry.family_id, `${label}.family_id`, {
        pattern: /^[a-z][a-z0-9-]*$/,
      });
      familyIDs.push(familyID);
      const contractRoot = requireRepoRelativePath(
        entry.contract_root,
        `${label}.contract_root`,
      );
      if (!contractRoot.startsWith("contracts/")) {
        throw new Error(`${label}.contract_root must start with contracts/`);
      }
      contractRoots.push(contractRoot);
      if (!existsSync(repoFile(repoRoot, contractRoot))) {
        throw new Error(`${label}.contract_root does not exist: ${contractRoot}`);
      }
      goNames.push(
        requireString(entry.go_name, `${label}.go_name`, {
          pattern: /^[A-Z][A-Za-z0-9]*$/,
        }),
      );
      const outputOrder = requireInteger(entry.output_order, `${label}.output_order`, {
        min: 0,
      });
      outputOrders.push(String(outputOrder).padStart(4, "0"));
      const generatedOutputs = requireStringArray(
        entry.generated_outputs,
        `${label}.generated_outputs`,
        { nonEmpty: true },
      );
      assertUnique(generatedOutputs, `${label}.generated_outputs`);
      for (const generatedOutput of generatedOutputs) {
        requireRepoRelativePath(generatedOutput, `${label}.generated_outputs[]`);
        if (
          !generatedOutput.startsWith("internal/gen/") &&
          !generatedOutput.startsWith("packages/protocol-ts/src/generated/") &&
          !generatedOutput.startsWith("packages/view-contracts/src/generated/") &&
          !generatedOutput.startsWith("packages/ui-contracts/src/generated/")
        ) {
          throw new Error(
            `${label}.generated_outputs[] must target the contract generated roots`,
          );
        }
        if (generatedOutputOwners.has(generatedOutput)) {
          throw new Error(`${label}.generated_outputs[] duplicates family ${generatedOutputOwners.get(generatedOutput)}`);
        }
        generatedOutputOwners.set(generatedOutput, familyID);
      }
      if (!Array.isArray(entry.typescript_projections)) {
        throw new Error(`${label}.typescript_projections must be an array`);
      }
      if (["openapi", "imports", "recovery", "tasksdecisions", "database-migrations", "parties"].includes(familyID) && entry.typescript_projections.length !== 0) {
        throw new Error(`${label}.typescript_projections must stay empty for protected backend-only inputs`);
      }
      // Workbook readiness consumes exact packaged timezone membership. Provenance
      // and other neutral string artifacts remain outside the frontend boundary.
      if (familyID === "string-contracts" && entry.typescript_projections.some((projection) =>
        projection?.artifact_path !== "contracts/string-contracts/timezone_name_registry.v1.json" ||
        projection?.output_path !== "packages/protocol-ts/src/generated/timezone-name-registry.ts" ||
        projection?.identifier !== "timezoneNameRegistry"
      )) {
        throw new Error(`${label}.typescript_projections permits only the public timezone-name registry projection`);
      }
      for (const [projectionIndex, rawProjection] of entry.typescript_projections.entries()) {
        const projectionLabel = `${label}.typescript_projections[${projectionIndex}]`;
        const projection = requireObject(rawProjection, projectionLabel);
        requireExact(
          projection.projection_kind,
          "json_value",
          `${projectionLabel}.projection_kind`,
        );
        const allowedKeys = new Set([
          "projection_kind",
          "output_path",
          "identifier",
          "artifact_path",
        ]);
        assertObjectKeys(projection, allowedKeys, projectionLabel);
        assertRequiredKeys(projection, allowedKeys, projectionLabel);
        const outputPath = requireRepoRelativePath(
          projection.output_path,
          `${projectionLabel}.output_path`,
        );
        if (!generatedOutputs.includes(outputPath)) {
          throw new Error(`${projectionLabel}.output_path must be declared in generated_outputs`);
        }
        if (!/^packages\/protocol-ts\/src\/generated\/[A-Za-z0-9._@+-]+\.ts$/u.test(outputPath)) {
          throw new Error(`${projectionLabel}.output_path must target the Protocol-TS generated root`);
        }
        if (projectionOutputOwners.has(outputPath)) {
          throw new Error(`${projectionLabel}.output_path duplicates family ${projectionOutputOwners.get(outputPath)}`);
        }
        projectionOutputOwners.set(outputPath, familyID);
        const identifiers = [
          requireString(projection.identifier, `${projectionLabel}.identifier`, {
            pattern: /^[a-z][A-Za-z0-9]*$/,
          }),
        ];
        const artifactPath = requireRepoRelativePath(
          projection.artifact_path,
          `${projectionLabel}.artifact_path`,
        );
        if (!artifactPath.startsWith(`${contractRoot}/`) || artifactPath.endsWith("/")) {
          throw new Error(`${projectionLabel}.artifact_path must select one exact artifact within ${contractRoot}`);
        }
        for (const identifier of identifiers) {
          if (projectionIdentifierOwners.has(identifier)) {
            throw new Error(`${projectionLabel} identifier ${identifier} duplicates family ${projectionIdentifierOwners.get(identifier)}`);
          }
          projectionIdentifierOwners.set(identifier, familyID);
        }
      }
      const activationDependencies = requireStringArray(
        entry.activation_dependency_ids,
        `${label}.activation_dependency_ids`,
      );
      requireString(entry.description, `${label}.description`);
      const generationStatus = requireEnum(
        entry.generation_status,
        `${label}.generation_status`,
        new Set(["active", "planned"]),
      );
      if (generationStatus === "active") {
        if (activationDependencies.length !== 0) {
          throw new Error(
            `${label}.activation_dependency_ids must be empty for active families`,
          );
        }
        activeIDsByOrder[outputOrder] = familyID;
      } else {
        if (activationDependencies.length === 0) {
          throw new Error(
            `${label}.activation_dependency_ids must not be empty for planned families`,
          );
        }
        plannedIDs.push(familyID);
      }
    },
  );

  assertUnique(familyIDs, `${file}.families.family_id`);
  assertUnique(contractRoots, `${file}.families.contract_root`);
  assertUnique(goNames, `${file}.families.go_name`);
  assertUnique(outputOrders, `${file}.families.output_order`);

  if (!familyIDs.includes("network-flow")) {
    throw new Error(`${file}.families must declare network-flow`);
  }
  if (!familyIDs.includes("audit")) {
    throw new Error(`${file}.families must declare audit`);
  }
  if (!familyIDs.includes("imports")) {
    throw new Error(`${file}.families must declare imports`);
  }
  if (!familyIDs.includes("graph-projection")) {
    throw new Error(`${file}.families must declare graph-projection`);
  }
  if (!familyIDs.includes("recovery")) {
    throw new Error(`${file}.families must declare recovery`);
  }
  if (!familyIDs.includes("collaboration")) {
    throw new Error(`${file}.families must declare collaboration`);
  }
  if (!familyIDs.includes("revisions")) {
    throw new Error(`${file}.families must declare revisions`);
  }
  if (!familyIDs.includes("view-inspector")) {
    throw new Error(`${file}.families must declare view-inspector`);
  }
  if (!familyIDs.includes("artifacts")) {
    throw new Error(`${file}.families must declare artifacts`);
  }
  if (!familyIDs.includes("tasksdecisions")) {
    throw new Error(`${file}.families must declare tasksdecisions`);
  }
  if (!familyIDs.includes("database-migrations")) {
    throw new Error(`${file}.families must declare database-migrations`);
  }
  if (!familyIDs.includes("performance")) {
    throw new Error(`${file}.families must declare performance`);
  }
  if (!familyIDs.includes("entities")) {
    throw new Error(`${file}.families must declare entities`);
  }
  if (!familyIDs.includes("parties")) {
    throw new Error(`${file}.families must declare parties`);
  }
  if (!familyIDs.includes("string-contracts")) {
    throw new Error(`${file}.families must declare string-contracts`);
  }
  const expectedActiveIDs = [
    "openapi",
    "ws",
    "view-schemas",
    "errors",
    "extensions",
    "graph-projection",
    "network-flow",
    "audit",
    "imports",
    "recovery",
    "collaboration",
    "revisions",
    "view-inspector",
    "artifacts",
    "tasksdecisions",
    "database-migrations",
    "performance",
    "entities",
    "parties",
    "string-contracts",
    "view-references",
    "reference-packs",
    "reporting",
    "reference-pack-fixtures",
    "cryptography",
    "jobs",
    "indicators",
    "evidence",
  ];
  if (activeIDsByOrder.filter(Boolean).join("\n") !== expectedActiveIDs.join("\n")) {
    throw new Error(
      `${file}.families active output_order must be ${expectedActiveIDs.join(", ")}`,
    );
  }
  if (plannedIDs.length !== 0) {
    throw new Error(`${file}.families has no planned family in v5`);
  }
}

function assertExactIDSet(actualIDs, expectedIDs, label) {
  const actual = [...actualIDs].sort();
  const expected = [...expectedIDs].sort();
  if (actual.join("\n") !== expected.join("\n")) {
    const missing = expected.filter((id) => !actualIDs.has(id));
    const extra = actual.filter((id) => !expectedIDs.has(id));
    throw new Error(
      `${label} mismatch; missing=${missing.join(",") || "none"} extra=${extra.join(",") || "none"}`,
    );
  }
}

function validateNetworkFlowContractIndexShape(file, root = repoRoot) {
  const contractIndex = readShapeFile(file, file);
  assertSchema(validateNetworkFlowContractIndex, contractIndex);
  assertObjectKeys(contractIndex, networkFlowContractIndexKeys, file);
  assertRequiredKeys(contractIndex, networkFlowContractIndexKeys, file);
  requireSchemaID(contractIndex, networkFlowContractIndexSchemaID, file);
  requireExact(contractIndex.profile_id, "network_flow_activity", `${file}.profile_id`);
  requireExact(contractIndex.family_id, "network-flow", `${file}.family_id`);
  requireExact(contractIndex.owner_id, "module.networkflow", `${file}.owner_id`);

  const contractFiles = requireObject(contractIndex.contract_files, `${file}.contract_files`);
  assertObjectKeys(contractFiles, networkFlowContractFilesKeys, `${file}.contract_files`);
  assertRequiredKeys(contractFiles, networkFlowContractFilesKeys, `${file}.contract_files`);
  requireExact(contractFiles.operation_policy, "contracts/network-flow/operation-policy.v3.json", `${file}.contract_files.operation_policy`);
  const operationPolicy = readShapeFile(contractFiles.operation_policy, contractFiles.operation_policy);
  assertSchema(validateNetworkFlowOperationPolicy, operationPolicy);
  const policyRoutes = new Set(operationPolicy.operations.map((operation) => operation.route_id));
  const routePolicies = readShapeFile(contractFiles.routes, contractFiles.routes).routes;
  assertExactIDSet(policyRoutes, routePolicies.map((route) => route.route_id), "Network Flow operation admission");
  if (policyRoutes.size !== operationPolicy.operations.length) throw new Error("duplicate Network Flow operation policy");
  const routeFile = networkFlowContractRepoPath(contractFiles.routes, `${file}.contract_files.routes`);
  const schemaFile = networkFlowContractRepoPath(contractFiles.schemas, `${file}.contract_files.schemas`);
  const errorFile = networkFlowContractRepoPath(contractFiles.errors, `${file}.contract_files.errors`);
  const importFacadeBindingFile = networkFlowContractRepoPath(
    contractFiles.import_facade_binding,
    `${file}.contract_files.import_facade_binding`,
  );
  const importOwnerErrorFile = networkFlowContractRepoPath(
    contractFiles.import_owner_error,
    `${file}.contract_files.import_owner_error`,
  );
  const timezoneFile = networkFlowContractRepoPath(
    contractFiles.timezone_provenance,
    `${file}.contract_files.timezone_provenance`,
  );
  const keyRingsFile = networkFlowContractRepoPath(
    contractFiles.key_rings,
    `${file}.contract_files.key_rings`,
  );
  const mappingRegistryFile = networkFlowContractRepoPath(
    contractFiles.mapping_registry,
    `${file}.contract_files.mapping_registry`,
  );
  const presentationFile = networkFlowContractRepoPath(
    contractFiles.presentation,
    `${file}.contract_files.presentation`,
  );
  const reportingGraphSourceFile = networkFlowContractRepoPath(
    contractFiles.reporting_graph_source,
    `${file}.contract_files.reporting_graph_source`,
  );
  const resourceLimitsFile = networkFlowContractRepoPath(
    contractFiles.resource_limits,
    `${file}.contract_files.resource_limits`,
  );
  const graphSemanticsFile = networkFlowContractRepoPath(
    contractFiles.graph_semantics,
    `${file}.contract_files.graph_semantics`,
  );
  const resourceLimitsConfigurationSchemaFile = networkFlowContractRepoPath(
    contractFiles.resource_limits_configuration_schema,
    `${file}.contract_files.resource_limits_configuration_schema`,
  );
  requireExact(
    contractFiles.import_facade_binding,
    "contracts/network-flow/import-facade-binding.v1.json",
    `${file}.contract_files.import_facade_binding`,
  );
  requireExact(
    contractFiles.import_owner_error,
    "contracts/network-flow/import-owner-error.v1.schema.json",
    `${file}.contract_files.import_owner_error`,
  );
  requireExact(
    contractFiles.timezone_provenance,
    "contracts/network-flow/timezone/tzdb-2026c.provenance.json",
    `${file}.contract_files.timezone_provenance`,
  );
  requireExact(
    contractFiles.key_rings,
    "contracts/network-flow/key-rings.v2.schema.json",
    `${file}.contract_files.key_rings`,
  );
  requireExact(
    contractFiles.mapping_registry,
    "contracts/network-flow/mapping-registry.v3.json",
    `${file}.contract_files.mapping_registry`,
  );
  requireExact(
    contractFiles.presentation,
    "contracts/network-flow/presentation.v3.json",
    `${file}.contract_files.presentation`,
  );
  requireExact(
    contractFiles.reporting_graph_source,
    "contracts/network-flow/reporting-graph-source.v3.schema.json",
    `${file}.contract_files.reporting_graph_source`,
  );
  requireExact(
    contractFiles.resource_limits,
    "contracts/network-flow/resource-limits.v2.json",
    `${file}.contract_files.resource_limits`,
  );
  requireExact(
    contractFiles.graph_semantics,
    "contracts/network-flow/graph-semantics.v3.json",
    `${file}.contract_files.graph_semantics`,
  );
  requireExact(
    contractFiles.resource_limits_configuration_schema,
    "contracts/network-flow/resource-limits-config.v2.schema.json",
    `${file}.contract_files.resource_limits_configuration_schema`,
  );
  for (const referencedPath of [routeFile, schemaFile, errorFile, importFacadeBindingFile, importOwnerErrorFile, timezoneFile, keyRingsFile, mappingRegistryFile, presentationFile, reportingGraphSourceFile, resourceLimitsFile, graphSemanticsFile, resourceLimitsConfigurationSchemaFile]) {
    if (!existsSync(repoFile(root, referencedPath))) {
      throw new Error(`${file} references missing Network Flow contract file ${referencedPath}`);
    }
  }

  const publicSchemaIDs = new Set(
    requireStringArray(contractIndex.public_schema_ids, `${file}.public_schema_ids`, {
      nonEmpty: true,
    }),
  );
  const closurePolicy = requireObject(contractIndex.closure_policy, `${file}.closure_policy`);
  assertObjectKeys(closurePolicy, networkFlowClosurePolicyKeys, `${file}.closure_policy`);
  assertRequiredKeys(closurePolicy, networkFlowClosurePolicyKeys, `${file}.closure_policy`);
  for (const [key, expected] of [
    ["objects_closed_by_default", true],
    ["dynamic_maps_must_name_key_pattern", true],
    ["raw_source_values_forbidden_outside_diagnostics", true],
  ]) {
    requireExact(closurePolicy[key], expected, `${file}.closure_policy.${key}`);
  }
  validateNetworkFlowRouteContractsShape(repoFile(root, routeFile), publicSchemaIDs, contractIndex.contract_major);
  const errorCodes = validateNetworkFlowErrorContractsShape(repoFile(root, errorFile), contractIndex.contract_major);
  validateNetworkFlowPublicSchemaBundle(repoFile(root, schemaFile), publicSchemaIDs, contractIndex.contract_major);
  validateNetworkFlowTimezoneRulesetProvenanceShape(repoFile(root, timezoneFile));
  validateNetworkFlowMappingRegistryShape(repoFile(root, mappingRegistryFile));
  validateNetworkFlowPresentationShape(repoFile(root, presentationFile));
  assertSchema(validateNetworkFlowResourceLimits, readShapeFile(repoFile(root, resourceLimitsFile), resourceLimitsFile),
  );
  assertSchema(validateNetworkFlowGraphSemantics, readShapeFile(repoFile(root, graphSemanticsFile), graphSemanticsFile),
  );

  const routes = readShapeFile(repoFile(root, routeFile), routeFile);
  for (const route of routes.routes) {
    for (const code of route.primary_errors) {
      if (!errorCodes.has(code)) {
        throw new Error(`${routeFile}.${route.route_id}.primary_errors includes unknown ${code}`);
      }
    }
  }
}

function networkFlowContractRepoPath(value, label) {
  const relativePath = requireRepoRelativePath(value, label, { extension: ".json" });
  if (!relativePath.startsWith("contracts/network-flow/")) {
    throw new Error(`${label} must be under contracts/network-flow`);
  }
  return relativePath;
}

function validateNetworkFlowPresentationShape(file) {
  const presentation = readShapeFile(file, file);
  const rootKeys = new Set(["$schema", "schema_id", "profile_id", "grid_schemas"]);
  assertObjectKeys(presentation, rootKeys, file);
  assertRequiredKeys(presentation, rootKeys, file);
  requireSchemaID(presentation, "cartulary.network_flow.presentation.v3", file);
  requireExact(presentation.profile_id, "network_flow_activity", `${file}.profile_id`);
  const grids = requireObjectArray(presentation.grid_schemas, `${file}.grid_schemas`);
  requireExactArrayLength(grids, 4, `${file}.grid_schemas`);
  const expectedIDs = [
    "network_flow.accepted_rows.v1",
    "network_flow.rejected_rows.v1",
    "network_flow.graph_contributors.v1",
    "network_flow.seeded_rows.v1",
  ];
  // Contributor rows and seeded flow results reuse accepted-row columns
  // (NF-REQ-054b, NF-REQ-054c).
  const derivedColumnGrids = new Set([
    "network_flow.graph_contributors.v1",
    "network_flow.seeded_rows.v1",
  ]);
  for (const [index, grid] of grids.entries()) {
    const label = `${file}.grid_schemas[${index + 1}]`;
    const derivedColumns = derivedColumnGrids.has(grid.grid_schema_id);
    const keys = new Set([
      "grid_schema_id",
      "resource_kind",
      "grouping",
      "server_order_only",
      derivedColumns ? "columns_from_grid_schema_id" : "columns",
    ]);
    assertObjectKeys(grid, keys, label);
    assertRequiredKeys(grid, keys, label);
    requireExact(grid.grid_schema_id, expectedIDs[index], `${label}.grid_schema_id`);
    requireString(grid.resource_kind, `${label}.resource_kind`);
    requireString(grid.grouping, `${label}.grouping`);
    requireBoolean(grid.server_order_only, `${label}.server_order_only`);
    if (derivedColumns) {
      requireExact(
        grid.columns_from_grid_schema_id,
        "network_flow.accepted_rows.v1",
        `${label}.columns_from_grid_schema_id`,
      );
      continue;
    }
    const columns = requireObjectArray(grid.columns, `${label}.columns`);
    const seenFields = new Set();
    const seenOrders = new Set();
    for (const [columnIndex, column] of columns.entries()) {
      const columnLabel = `${label}.columns[${columnIndex + 1}]`;
      const columnKeys = new Set([
        "field_key", "label_key", "value_kind", "renderer_kind",
        "filter_operators", "sortable", "copyable", "link_contexts",
        "default_visible", "default_order", "default_width_px",
        "minimum_width_px", "inspector_only",
      ]);
      assertObjectKeys(column, columnKeys, columnLabel);
      assertRequiredKeys(column, columnKeys, columnLabel);
      const fieldKey = requireString(column.field_key, `${columnLabel}.field_key`);
      if (seenFields.has(fieldKey)) {
        throw new Error(`${columnLabel}.field_key duplicates ${fieldKey}`);
      }
      seenFields.add(fieldKey);
      requireString(column.label_key, `${columnLabel}.label_key`);
      requireString(column.value_kind, `${columnLabel}.value_kind`);
      requireString(column.renderer_kind, `${columnLabel}.renderer_kind`);
      for (const [arrayKey, values] of [["filter_operators", column.filter_operators], ["link_contexts", column.link_contexts]]) {
        for (const [valueIndex, value] of requireArray(values, `${columnLabel}.${arrayKey}`).entries()) {
          requireString(value, `${columnLabel}.${arrayKey}[${valueIndex + 1}]`);
        }
      }
      for (const booleanKey of ["sortable", "copyable", "default_visible", "inspector_only"]) {
        requireBoolean(column[booleanKey], `${columnLabel}.${booleanKey}`);
      }
      const order = requireInteger(column.default_order, `${columnLabel}.default_order`);
      if (order < 0 || seenOrders.has(order)) {
        throw new Error(`${columnLabel}.default_order must be unique and non-negative`);
      }
      seenOrders.add(order);
      const width = requireInteger(column.default_width_px, `${columnLabel}.default_width_px`);
      const minimum = requireInteger(column.minimum_width_px, `${columnLabel}.minimum_width_px`);
      if (width < 0 || minimum < 0 || column.inspector_only === false && width < minimum) {
        throw new Error(`${columnLabel} has invalid width bounds`);
      }
    }
  }
}

function validateNetworkFlowMappingRegistryShape(file) {
  const registry = readShapeFile(file, file);
  const rootKeys = new Set([
    "$schema", "schema_id", "profile_id", "target_kind",
    "target_table_schema_id", "system_derivations", "source_profiles", "endpoint_derivations",
  ]);
  assertObjectKeys(registry, rootKeys, file);
  assertRequiredKeys(registry, rootKeys, file);
  requireSchemaID(registry, "cartulary.network_flow.mapping_registry.v3", file);
  requireExact(registry.profile_id, "network_flow_activity", `${file}.profile_id`);
  requireExact(registry.target_kind, "network_flow_table", `${file}.target_kind`);
  requireExact(registry.target_table_schema_id, "cartulary.network_flow_table.v2", `${file}.target_table_schema_id`);
  const endpointDerivations = requireObjectArray(registry.endpoint_derivations, `${file}.endpoint_derivations`);
  requireExactArrayLength(endpointDerivations, 2, `${file}.endpoint_derivations`);
  for (const [index, derivation] of endpointDerivations.entries()) {
    const keys = new Set(["derivation_id", "established_direction_kind", "required_inputs", "endpoint_order_algorithm", "role_normalization_algorithm"]);
    assertObjectKeys(derivation, keys, file);
    assertRequiredKeys(derivation, keys, file);
    requireExact(derivation.derivation_id, index === 0 ? "declared_source_destination_v1" : "cisco_flow_search_orientation_v1", file);
    requireExact(derivation.endpoint_order_algorithm, "ip_family_bytes_null_port_v1", file);
    requireExact(derivation.role_normalization_algorithm, index === 0 ? "none" : "ascii_space_case_client_server_v1", file);
    requireExact(derivation.established_direction_kind, index === 0 ? "source_to_destination" : "client_to_server", file);
    requireExactArrayLength(derivation.required_inputs, index === 0 ? 4 : 6, file);
  }
  const derivations = requireObjectArray(registry.system_derivations, `${file}.system_derivations`);
  requireExactArrayLength(derivations, 1, `${file}.system_derivations`);
  const profiles = requireObjectArray(registry.source_profiles, `${file}.source_profiles`);
  const expectedProfiles = ["cisco_sna_netflow_csv_v2", "cisco_sna_flow_search_csv_v2"];
  requireExactArrayLength(profiles, expectedProfiles.length, `${file}.source_profiles`);
  for (const [profileIndex, profile] of profiles.entries()) {
    const profileLabel = `${file}.source_profiles[${profileIndex + 1}]`;
    const profileKeys = new Set([
 "endpoint_derivation_id", "counter_semantics",
      "source_profile_id", "display_name", "conformance_status", "parser_profile_id",
      "default_unknown_column_policy", "supported_unknown_column_policies",
      "default_timestamp_profile", "supported_timestamp_modes", "fields",
    ]);
    assertObjectKeys(profile, profileKeys, `${profileLabel}`);
    assertRequiredKeys(profile, profileKeys, `${profileLabel}`);
    requireExact(profile.source_profile_id, expectedProfiles[profileIndex], `${profileLabel}.source_profile_id`);
    const fields = requireObjectArray(profile.fields, `${profileLabel}.fields`);
    requireExactArrayLength(fields, profileIndex === 1 ? 17 : 15, `${profileLabel}.fields`);
    const fieldKeys = new Set();
    for (const [index, field] of fields.entries()) {
      const label = `${profileLabel}.fields[${index + 1}]`;
      const keys = new Set(["field_key", "requirement", "transform_id", "empty_value_policy", "allowed_empty_value_policies", "aliases"]);
      assertObjectKeys(field, keys, label);
      assertRequiredKeys(field, keys, label);
      const fieldKey = requireString(field.field_key, `${label}.field_key`);
      if (fieldKeys.has(fieldKey)) {
        throw new Error(`${label}.field_key duplicates ${fieldKey}`);
      }
      fieldKeys.add(fieldKey);
      requireEnum(
        field.requirement,
        `${label}.requirement`,
        new Set(["required", "optional_map_when_present", "not_supported", "system_derived"]),
      );
      if (field.transform_id !== null) requireString(field.transform_id, `${label}.transform_id`);
      if (field.empty_value_policy !== null) requireString(field.empty_value_policy, `${label}.empty_value_policy`);
      const policies = requireArray(field.allowed_empty_value_policies, `${label}.allowed_empty_value_policies`);
      const knownPolicies = new Set(["empty_string_is_invalid", "empty_string_is_null"]);
      for (const policy of policies) requireEnum(policy, `${label}.allowed_empty_value_policies`, knownPolicies);
      if (new Set(policies).size !== policies.length) {
        throw new Error(`${label}.allowed_empty_value_policies must be unique`);
      }
      const sourceMappable = field.requirement === "required" || field.requirement === "optional_map_when_present";
      if (sourceMappable) {
        if (policies.length === 0 || !policies.includes(field.empty_value_policy)) {
          throw new Error(`${label}.empty_value_policy must belong to its nonempty permitted set`);
        }
      } else if (policies.length !== 0) {
        throw new Error(`${label}.allowed_empty_value_policies must be empty for non-source targets`);
      }
      for (const [aliasIndex, alias] of requireArray(field.aliases, `${label}.aliases`).entries()) {
        requireString(alias, `${label}.aliases[${aliasIndex + 1}]`);
      }
    }
  }
}

function validateNetworkFlowRouteContractsShape(file, publicSchemaIDs, contractMajor) {
  const routeContracts = readShapeFile(file, file);
  assertObjectKeys(routeContracts, networkFlowRouteContractKeys, file);
  assertRequiredKeys(routeContracts, networkFlowRouteContractKeys, file);
  requireSchemaID(routeContracts, "cartulary.network_flow_route_contracts.v1", file);
  requireExact(routeContracts.profile_id, "network_flow_activity", `${file}.profile_id`);
  requireExact(routeContracts.contract_major, contractMajor, `${file}.contract_major`);
  requireExact(
    routeContracts.route_root,
    "/api/v1/incidents/{incident_id}/network-flow",
    `${file}.route_root`,
  );
  const pathParameters = requireObject(routeContracts.path_parameters, `${file}.path_parameters`);
  assertObjectKeys(pathParameters, new Set(Object.keys(expectedNetworkFlowPathParameters)), `${file}.path_parameters`);
  assertRequiredKeys(pathParameters, new Set(Object.keys(expectedNetworkFlowPathParameters)), `${file}.path_parameters`);
  for (const [name, expected] of Object.entries(expectedNetworkFlowPathParameters)) {
    const label = `${file}.path_parameters.${name}`;
    const parameter = requireObject(pathParameters[name], label);
    assertObjectKeys(parameter, networkFlowPathParameterKeys, label);
    const notFound = requireObject(parameter.not_found, `${label}.not_found`);
    assertObjectKeys(notFound, networkFlowNotFoundKeys, `${label}.not_found`);
    assertRequiredKeys(notFound, networkFlowNotFoundKeys, `${label}.not_found`);
    requireObject(notFound.details, `${label}.not_found.details`);
    if (JSON.stringify(parameter) !== JSON.stringify(expected)) {
      throw new Error(`${label} must be ${JSON.stringify(expected)}`);
    }
  }

  const integration = requireObject(routeContracts.import_integration, `${file}.import_integration`);
  assertObjectKeys(integration, networkFlowImportIntegrationKeys, `${file}.import_integration`);
  assertRequiredKeys(integration, networkFlowImportIntegrationKeys, `${file}.import_integration`);
  requireExact(integration.target_kind, "network_flow_table", `${file}.import_integration.target_kind`);
  requireExact(
    integration.target_table_schema_id,
    "cartulary.network_flow_table.v2",
    `${file}.import_integration.target_table_schema_id`,
  );
  requireExact(
    integration.resource_ref_kind,
    "network_flow_table",
    `${file}.import_integration.resource_ref_kind`,
  );
  requireExact(
    integration.default_source_profile_id,
    "cisco_sna_netflow_csv_v2",
    `${file}.import_integration.default_source_profile_id`,
  );
  requireExact(
    integration.default_parser_profile_id,
    "rfc4180_headered_csv_v1",
    `${file}.import_integration.default_parser_profile_id`,
  );
  requireExact(
    integration.default_unknown_column_policy,
    "preserve_unmapped_raw",
    `${file}.import_integration.default_unknown_column_policy`,
  );
  requireExact(
    integration.owner_facade,
    "network_flow_import_facade_v1",
    `${file}.import_integration.owner_facade`,
  );
  requireExact(
    integration.mapping_preview_route,
    "/api/v1/import-sessions/{import_session_id}/units/{import_unit_id}/mapping-preview",
    `${file}.import_integration.mapping_preview_route`,
  );
  requireExact(
    integration.source_inspection_route,
    "/api/v1/import-sessions/{import_session_id}/units/{import_unit_id}/source-inspection",
    `${file}.import_integration.source_inspection_route`,
  );
  const facadeOperations = validateObjectArray(
    integration.owner_facade_operations,
    `${file}.import_integration.owner_facade_operations`,
    {
      nonEmpty: true,
      keys: networkFlowFacadeOperationKeys,
      requiredKeys: networkFlowFacadeOperationKeys,
    },
  );
  const expectedFacadeOperations = [
    [
      "source_inspection",
      "cartulary.network_flow.import_source_inspection_request.v1",
      "cartulary.network_flow.import_source_inspection_result.v2",
    ],
    [
      "preview",
      "cartulary.network_flow.import_preview_request.v2",
      "cartulary.network_flow.import_preview_result.v2",
    ],
    [
      "apply",
      "cartulary.network_flow.import_apply_request.v2",
      "cartulary.network_flow.import_unit_result.v2",
    ],
  ];
  requireExactArrayLength(
    facadeOperations,
    expectedFacadeOperations.length,
    `${file}.import_integration.owner_facade_operations`,
  );
  for (const [index, expected] of expectedFacadeOperations.entries()) {
    const operation = facadeOperations[index];
    const label = `${file}.import_integration.owner_facade_operations[${index + 1}]`;
    requireExact(operation.operation, expected[0], `${label}.operation`);
    requirePublicSchemaID(operation.request_schema_id, publicSchemaIDs, `${label}.request_schema_id`);
    requireExact(operation.request_schema_id, expected[1], `${label}.request_schema_id`);
    requirePublicSchemaID(operation.success_schema_id, publicSchemaIDs, `${label}.success_schema_id`);
    requireExact(operation.success_schema_id, expected[2], `${label}.success_schema_id`);
  }

  const expectedRoutes = [
    {
      route_id: "nf.source_profiles.list",
      method: "GET",
      path: "/api/v1/incidents/{incident_id}/network-flow/source-profiles",
      auth_context: "viewer",
      request_schema_id: null,
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.source_profile_list.v3",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: ["network_flow_invalid_request"],
      audit_event: null,
    },
    {
      route_id: "nf.tables.list",
      method: "GET",
      path: "/api/v1/incidents/{incident_id}/network-flow/tables",
      auth_context: "viewer",
      request_schema_id: null,
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow_table_list.v3",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: ["network_flow_invalid_request"],
      audit_event: null,
    },
    {
      route_id: "nf.tables.get",
      method: "GET",
      path: "/api/v1/incidents/{incident_id}/network-flow/tables/{network_flow_table_id}",
      auth_context: "viewer",
      request_schema_id: null,
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow_table_get.v3",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: ["network_flow_table_not_found", "network_flow_table_not_active"],
      audit_event: null,
    },
    {
      route_id: "nf.tables.patch",
      method: "PATCH",
      path: "/api/v1/incidents/{incident_id}/network-flow/tables/{network_flow_table_id}",
      auth_context: "editor",
      request_schema_id: "cartulary.network_flow.table_rename_request.v1",
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow_table_mutation_result.v3",
      success_http_statuses: [200],
      idempotency: "client_txn_id_required",
      primary_errors: ["network_flow_table_version_conflict", "network_flow_invalid_display_name"],
      audit_event: "network_flow_table_renamed",
    },
    {
      route_id: "nf.tables.delete",
      method: "DELETE",
      path: "/api/v1/incidents/{incident_id}/network-flow/tables/{network_flow_table_id}",
      auth_context: "reviewer",
      request_schema_id: "cartulary.network_flow.table_soft_delete_request.v1",
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow_table_mutation_result.v3",
      success_http_statuses: [200],
      idempotency: "client_txn_id_required",
      primary_errors: ["network_flow_table_version_conflict", "network_flow_table_not_active"],
      audit_event: "network_flow_table_soft_deleted",
    },
    {
      route_id: "nf.tables.query",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/tables/{network_flow_table_id}/query",
      auth_context: "viewer",
      request_schema_id: "cartulary.network_flow.table_query_request.v3",
      continuation_schema_id: "cartulary.network_flow.table_query_continuation.v3",
      success_schema_id: "cartulary.network_flow.table_query_result.v4",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: [
        "network_flow_invalid_filter",
        "network_flow_invalid_sort",
        "network_flow_cursor_invalid",
      ],
      audit_event: null,
    },
    {
      route_id: "nf.rejected_rows.query",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/tables/{network_flow_table_id}/rejected-rows/query",
      auth_context: "viewer",
      request_schema_id: "cartulary.network_flow.rejected_rows_query_request.v2",
      continuation_schema_id: "cartulary.network_flow.rejected_rows_query_continuation.v2",
      success_schema_id: "cartulary.network_flow.rejected_rows_query_result.v2",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: ["network_flow_invalid_filter", "network_flow_cursor_invalid"],
      audit_event: null,
    },
    {
      route_id: "nf.rows.query",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/rows/query",
      auth_context: "viewer",
      request_schema_id: "cartulary.network_flow.rows_query_request.v3",
      continuation_schema_id: "cartulary.network_flow.rows_query_continuation.v3",
      success_schema_id: "cartulary.network_flow.rows_query_result.v4",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: [
        "network_flow_invalid_table_scope",
        "network_flow_invalid_filter",
        "network_flow_invalid_sort",
        "network_flow_cursor_invalid",
      ],
      audit_event: null,
    },
    {
      route_id: "nf.graphs.query",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/graphs/query",
      auth_context: "viewer",
      request_schema_id: "cartulary.network_flow.graph_query_request.v3",
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.graph_query_result.v3",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: [
        "network_flow_invalid_table_scope",
        "network_flow_invalid_time_range",
        "network_flow_invalid_graph_aggregation",
        "network_flow_invalid_limit_override",
        "network_flow_graph_limit_exceeded",
        "network_flow_counter_sum_limit_exceeded",
        "network_flow_graph_projection_failed",
      ],
      audit_event: "network_flow_graph_query_executed",
    },
    {
      route_id: "nf.graphs.contributors.query",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/graphs/contributors/query",
      auth_context: "viewer",
      request_schema_id: "cartulary.network_flow.graph_contributor_query_request.v3",
      continuation_schema_id: "cartulary.network_flow.graph_contributor_query_continuation.v2",
      success_schema_id: "cartulary.network_flow.graph_contributor_query_result.v3",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: [
        "network_flow_graph_query_stale",
        "network_flow_invalid_table_scope",
        "network_flow_cursor_invalid",
        "network_flow_invalid_limit",
      ],
      audit_event: null,
    },
    {
      route_id: "nf.graph_views.list",
      method: "GET",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views",
      auth_context: "viewer",
      request_schema_id: null,
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.graph_view_list.v6",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: ["network_flow_invalid_request"],
      audit_event: null,
    },
    {
      route_id: "nf.graph_views.create",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views",
      auth_context: "editor",
      request_schema_id: "cartulary.network_flow.graph_view_create_request.v5",
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.graph_view_accepted.v6",
      success_http_statuses: [202],
      idempotency: "client_txn_id_required",
      primary_errors: [
        "network_flow_graph_view_limit_exceeded",
        "network_flow_graph_materialization_limit_exceeded",
        "network_flow_invalid_display_name",
        "network_flow_invalid_time_range",
        "network_flow_invalid_graph_aggregation",
        "network_flow_invalid_limit_override",
        "network_flow_invalid_request",
      ],
      audit_event: "network_flow_graph_view_created",
    },
    {
      route_id: "nf.graph_views.get",
      method: "GET",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views/{graph_view_id}",
      auth_context: "viewer",
      request_schema_id: null,
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.graph_view_get.v6",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: ["network_flow_graph_view_not_found"],
      audit_event: null,
    },
    {
      route_id: "nf.graph_views.patch",
      method: "PATCH",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views/{graph_view_id}",
      auth_context: "editor",
      request_schema_id: "cartulary.network_flow.graph_view_rename_request.v2",
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.graph_view_mutation_result.v6",
      success_http_statuses: [200],
      idempotency: "client_txn_id_required",
      primary_errors: [
        "network_flow_graph_view_not_found",
        "network_flow_graph_view_version_conflict",
        "network_flow_invalid_display_name",
      ],
      audit_event: "network_flow_graph_view_renamed",
    },
    {
      route_id: "nf.graph_views.delete",
      method: "DELETE",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views/{graph_view_id}",
      auth_context: "reviewer",
      request_schema_id: "cartulary.network_flow.graph_view_retire_request.v1",
      continuation_schema_id: null,
      success_schema_id: null,
      success_http_statuses: [204],
      idempotency: "client_txn_id_required",
      primary_errors: [
        "network_flow_graph_view_not_found",
        "network_flow_graph_view_version_conflict",
      ],
      audit_event: "network_flow_graph_view_retired",
    },
    {
      route_id: "nf.graph_views.refresh",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views/{graph_view_id}/refresh",
      auth_context: "editor",
      request_schema_id: "cartulary.network_flow.graph_view_refresh_request.v1",
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.graph_view_accepted.v6",
      success_http_statuses: [202],
      idempotency: "client_txn_id_required",
      primary_errors: [
        "network_flow_graph_view_not_found",
        "network_flow_graph_view_version_conflict",
        "network_flow_graph_materialization_limit_exceeded",
      ],
      audit_event: "network_flow_graph_view_refresh_requested",
    },
    {
      route_id: "nf.graph_views.result",
      method: "GET",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views/{graph_view_id}/result",
      auth_context: "viewer",
      request_schema_id: null,
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow.graph_view_result.v6",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: [
        "network_flow_graph_view_not_found",
        "network_flow_graph_view_not_materialized",
      ],
      audit_event: null,
    },
    {
      route_id: "nf.graph_views.contributors.query",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/graph-views/{graph_view_id}/contributors/query",
      auth_context: "viewer",
      request_schema_id: "cartulary.network_flow.graph_view_contributor_query_request.v3",
      continuation_schema_id: "cartulary.network_flow.graph_contributor_query_continuation.v2",
      success_schema_id: "cartulary.network_flow.graph_view_contributor_query_result.v3",
      success_http_statuses: [200],
      idempotency: "read_route",
      primary_errors: [
        "network_flow_graph_view_not_found",
        "network_flow_graph_view_not_materialized",
        "network_flow_graph_query_stale",
        "network_flow_invalid_limit",
      ],
      audit_event: null,
    },
    {
      route_id: "nf.indicator_links.create",
      method: "POST",
      path: "/api/v1/incidents/{incident_id}/network-flow/indicator-links",
      auth_context: "editor",
      request_schema_id: "cartulary.network_flow.indicator_link_request.v2",
      continuation_schema_id: null,
      success_schema_id: "cartulary.network_flow_indicator_link_result.v2",
      success_http_statuses: [200, 201],
      idempotency: "client_txn_id_required",
      primary_errors: [
        "network_flow_indicator_link_ambiguous",
        "network_flow_invalid_indicator_selector",
        "network_flow_invalid_indicator_target",
        "network_flow_indicator_link_forbidden",
      ],
      audit_event: "network_flow_indicator_binding_created_or_reused",
    },
  ];
  const routes = validateObjectArray(routeContracts.routes, `${file}.routes`, {
    nonEmpty: true,
    keys: networkFlowRouteEntryKeys,
    requiredKeys: networkFlowRouteEntryKeys,
  });
  requireExactArrayLength(routes, expectedRoutes.length, `${file}.routes`);
  for (const [index, expected] of expectedRoutes.entries()) {
    const route = routes[index];
    const label = `${file}.routes[${index + 1}]`;
    for (const key of ["route_id", "method", "path", "auth_context", "idempotency", "audit_event"]) {
      requireExact(route[key], expected[key], `${label}.${key}`);
    }
    const expectedSecurity = expectedNetworkFlowRouteSecurity[expected.idempotency];
    const security = requireArray(route.security, `${label}.security`, { nonEmpty: true });
    requireExactArrayLength(security, expectedSecurity.length, `${label}.security`);
    for (const [alternative, schemes] of expectedSecurity.entries()) {
      requireExactArray(
        requireStringArray(security[alternative], `${label}.security[${alternative + 1}]`, { nonEmpty: true }),
        schemes,
        `${label}.security[${alternative + 1}]`,
      );
    }
    requireNullOrPublicSchemaID(route.request_schema_id, publicSchemaIDs, `${label}.request_schema_id`);
    requireExact(route.request_schema_id, expected.request_schema_id, `${label}.request_schema_id`);
    requireNullOrPublicSchemaID(
      route.continuation_schema_id,
      publicSchemaIDs,
      `${label}.continuation_schema_id`,
    );
    requireExact(
      route.continuation_schema_id,
      expected.continuation_schema_id,
      `${label}.continuation_schema_id`,
    );
    requireNullOrPublicSchemaID(route.success_schema_id, publicSchemaIDs, `${label}.success_schema_id`);
    requireExact(route.success_schema_id, expected.success_schema_id, `${label}.success_schema_id`);
    requireExactArray(
      requireArray(route.success_http_statuses, `${label}.success_http_statuses`, { nonEmpty: true }),
      expected.success_http_statuses,
      `${label}.success_http_statuses`,
    );
    assertExactIDSet(
      new Set(requireStringArray(route.primary_errors, `${label}.primary_errors`, { nonEmpty: true })),
      new Set(expected.primary_errors),
      `${label}.primary_errors`,
    );
  }
}

function requirePublicSchemaID(value, publicSchemaIDs, label) {
  const schemaID = requireString(value, label);
  if (!publicSchemaIDs.has(schemaID)) {
    throw new Error(`${label} must reference a Network Flow public schema ID`);
  }
  return schemaID;
}

function requireNullOrPublicSchemaID(value, publicSchemaIDs, label) {
  if (value === null) {
    return null;
  }
  return requirePublicSchemaID(value, publicSchemaIDs, label);
}

function requireExactArrayLength(value, expected, label) {
  if (value.length !== expected) {
    throw new Error(`${label} must contain exactly ${expected} entries`);
  }
}

function requireExactArray(value, expected, label) {
  if (value.length !== expected.length) {
    throw new Error(`${label} must contain exactly ${expected.length} entries`);
  }
  for (const [index, expectedValue] of expected.entries()) {
    requireExact(value[index], expectedValue, `${label}[${index + 1}]`);
  }
}

function validateNetworkFlowErrorContractsShape(file, contractMajor) {
  const errorContracts = readShapeFile(file, file);
  assertObjectKeys(errorContracts, networkFlowErrorContractKeys, file);
  assertRequiredKeys(errorContracts, networkFlowErrorContractKeys, file);
  requireSchemaID(errorContracts, "cartulary.network_flow_error_contracts.v2", file);
  requireExact(errorContracts.profile_id, "network_flow_activity", `${file}.profile_id`);
  requireExact(errorContracts.contract_major, contractMajor, `${file}.contract_major`);
  assertExactIDSet(
    new Set(requireStringArray(errorContracts.retry_actions, `${file}.retry_actions`, { nonEmpty: true })),
    new Set([
      "correct_request",
      "refresh_resource",
      "restart_query",
      "reduce_scope_or_limits",
      "retry_with_backoff",
      "do_not_retry",
    ]),
    `${file}.retry_actions`,
  );

  const expectedErrors = new Map(
    [
      ["network_flow_invalid_request", ["route"], 400, "correct_request"],
      ["network_flow_unsupported_source_profile", ["import_unit"], null, "correct_request"],
      ["network_flow_invalid_utf8", ["import_unit"], null, "correct_request"],
      ["network_flow_csv_empty_file", ["import_unit"], null, "correct_request"],
      ["network_flow_invalid_header", ["import_unit"], null, "correct_request"],
      ["network_flow_no_data_rows", ["import_unit"], null, "correct_request"],
      ["network_flow_csv_malformed_quote", ["import_unit"], null, "correct_request"],
      ["network_flow_source_changed", ["import_unit"], null, "refresh_resource"],
      ["network_flow_csv_field_count_mismatch", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_mapping_required", ["import_unit"], null, "correct_request"],
      ["network_flow_mapping_conflict", ["import_unit"], null, "correct_request"],
      ["network_flow_invalid_timestamp", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_end_before_start", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_invalid_ip", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_invalid_orientation", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_orientation_conflict", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_invalid_port", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_invalid_protocol", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_invalid_counter", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_invalid_text", ["row_diagnostic"], null, "correct_request"],
      ["network_flow_all_rows_rejected", ["import_unit"], null, "correct_request"],
      ["network_flow_table_limit_exceeded", ["import_unit", "route"], 409, "reduce_scope_or_limits"],
      ["network_flow_resource_limit_exceeded", ["import_unit", "route", "row_diagnostic"], 413, "reduce_scope_or_limits"],
      ["network_flow_table_name_exhausted", ["import_unit"], null, "correct_request"],
      ["network_flow_table_not_found", ["route"], 404, "refresh_resource"],
      ["network_flow_table_not_active", ["route"], 409, "refresh_resource"],
      ["network_flow_table_version_conflict", ["route"], 409, "refresh_resource"],
      ["network_flow_invalid_display_name", ["import_unit", "route"], 400, "correct_request"],
      ["network_flow_invalid_table_scope", ["route"], 400, "correct_request"],
      ["network_flow_invalid_filter", ["route"], 400, "correct_request"],
      ["network_flow_invalid_sort", ["route"], 400, "correct_request"],
      ["network_flow_invalid_limit", ["route"], 400, "correct_request"],
      ["network_flow_cursor_invalid", ["route"], 400, "restart_query"],
      ["network_flow_invalid_time_range", ["route"], 400, "correct_request"],
      ["network_flow_invalid_graph_aggregation", ["route"], 400, "correct_request"],
      ["network_flow_invalid_limit_override", ["route"], 400, "correct_request"],
      ["network_flow_graph_limit_exceeded", ["route"], 413, "reduce_scope_or_limits"],
      ["network_flow_counter_sum_limit_exceeded", ["route"], 413, "reduce_scope_or_limits"],
      ["network_flow_graph_projection_failed", ["route"], 502, "do_not_retry"],
      ["network_flow_graph_query_stale", ["route"], 409, "refresh_resource"],
      ["network_flow_graph_view_not_found", ["route"], 404, "refresh_resource"],
      ["network_flow_graph_view_not_materialized", ["route"], 409, "retry_with_backoff"],
      ["network_flow_graph_view_version_conflict", ["route"], 409, "refresh_resource"],
      ["network_flow_graph_view_limit_exceeded", ["route"], 409, "reduce_scope_or_limits"],
      ["network_flow_graph_materialization_limit_exceeded", ["route"], 409, "retry_with_backoff"],
      ["network_flow_graph_materialization_failed", ["job", "route"], 500, "do_not_retry"],
      ["network_flow_indicator_link_ambiguous", ["route"], 400, "correct_request"],
      ["network_flow_invalid_indicator_selector", ["route"], 400, "correct_request"],
      ["network_flow_invalid_indicator_target", ["route"], 400, "correct_request"],
      ["network_flow_indicator_link_forbidden", ["route"], 403, "do_not_retry"],
      ["network_flow_external_enrichment_forbidden", ["route"], 400, "do_not_retry"],
      ["network_flow_id_generation_failed", ["route"], 500, "do_not_retry"],
    ].map(([code, contexts, httpStatus, retryAction]) => [
      code,
      { contexts, http_status: httpStatus, retry_action: retryAction },
    ]),
  );
  const errors = validateObjectArray(errorContracts.errors, `${file}.errors`, {
    nonEmpty: true,
    keys: networkFlowErrorEntryKeys,
    requiredKeys: networkFlowErrorEntryKeys,
  });
  requireExactArrayLength(errors, expectedErrors.size, `${file}.errors`);
  const errorCodes = new Set();
  for (const [index, error] of errors.entries()) {
    const label = `${file}.errors[${index + 1}]`;
    const code = requireString(error.code, `${label}.code`);
    if (errorCodes.has(code)) {
      throw new Error(`${file}.errors contains duplicate ${code}`);
    }
    errorCodes.add(code);
    const expected = expectedErrors.get(code);
    if (!expected) {
      throw new Error(`${label}.code is not a Network Flow Table 21-A error code`);
    }
    requireExactArray(requireArray(error.contexts, `${label}.contexts`), expected.contexts, `${label}.contexts`);
    requireExact(error.http_status, expected.http_status, `${label}.http_status`);
    requireExact(error.retry_action, expected.retry_action, `${label}.retry_action`);
  }
  assertExactIDSet(errorCodes, new Set(expectedErrors.keys()), `${file}.errors.code`);

  const reasonRegistries = validateObjectArray(
    errorContracts.reason_registries,
    `${file}.reason_registries`,
    {
      nonEmpty: true,
      keys: networkFlowReasonRegistryKeys,
      requiredKeys: networkFlowReasonRegistryKeys,
    },
  );
  const reasonFamilies = new Set();
  for (const [index, registry] of reasonRegistries.entries()) {
    const label = `${file}.reason_registries[${index + 1}]`;
    const errorCode = requireString(registry.error_code, `${label}.error_code`);
    if (reasonFamilies.has(errorCode)) {
      throw new Error(`${file}.reason_registries contains duplicate ${errorCode}`);
    }
    reasonFamilies.add(errorCode);
    requireStringArray(registry.reason_codes, `${label}.reason_codes`, { nonEmpty: true });
  }
  assertExactIDSet(
    new Set([...reasonFamilies].filter((entry) =>
      [
        "network_flow_invalid_request",
        "network_flow_source_changed",
        "network_flow_mapping_conflict",
        "network_flow_invalid_filter",
        "network_flow_cursor_invalid",
        "network_flow_graph_projection_failed",
        "network_flow_graph_view_not_found",
        "network_flow_graph_view_not_materialized",
        "network_flow_graph_view_version_conflict",
        "network_flow_graph_view_limit_exceeded",
        "network_flow_graph_materialization_limit_exceeded",
        "indicator-link errors",
        "network_flow_table_limit_exceeded,network_flow_resource_limit_exceeded",
      ].includes(entry),
    )),
    new Set([
      "network_flow_invalid_request",
      "network_flow_source_changed",
      "network_flow_mapping_conflict",
      "network_flow_invalid_filter",
      "network_flow_cursor_invalid",
      "network_flow_graph_projection_failed",
      "network_flow_graph_view_not_found",
      "network_flow_graph_view_not_materialized",
      "network_flow_graph_view_version_conflict",
      "network_flow_graph_view_limit_exceeded",
      "network_flow_graph_materialization_limit_exceeded",
      "indicator-link errors",
      "network_flow_table_limit_exceeded,network_flow_resource_limit_exceeded",
    ]),
    `${file}.reason_registries required families`,
  );
  return errorCodes;
}

function validateNetworkFlowPublicSchemaBundle(file, publicSchemaIDs, contractMajor) {
  const bundle = readShapeFile(file, file);
  const bundleKeys = new Set(["$schema", "$id", "schema_id", "profile_id", "contract_major", "$defs"]);
  assertObjectKeys(bundle, bundleKeys, file);
  assertRequiredKeys(bundle, bundleKeys, file);
  requireExact(bundle.$schema, "https://json-schema.org/draft/2020-12/schema", `${file}.$schema`);
  requireExact(bundle.$id, "cartulary.network_flow_public_schemas.v5", `${file}.$id`);
  requireSchemaID(bundle, "cartulary.network_flow_public_schemas.v5", file);
  requireExact(bundle.profile_id, "network_flow_activity", `${file}.profile_id`);
  requireExact(bundle.contract_major, contractMajor, `${file}.contract_major`);
  const defs = requireObject(bundle.$defs, `${file}.$defs`);
  const actualSchemaIDs = new Set();
  for (const [defName, def] of Object.entries(defs)) {
    const label = `${file}.$defs.${defName}`;
    requireObject(def, label);
    if (Object.hasOwn(def, "x_schema_id")) {
      const schemaID = requireString(def.x_schema_id, `${label}.x_schema_id`);
      if (!publicSchemaIDs.has(schemaID)) {
        throw new Error(`${label}.x_schema_id is not listed by the Network Flow contract index`);
      }
      if (actualSchemaIDs.has(schemaID)) {
        throw new Error(`${file} duplicates public schema ID ${schemaID}`);
      }
      actualSchemaIDs.add(schemaID);
      validateNetworkFlowPublicSchemaIDConstants(def, label, schemaID);
    }
    validateNetworkFlowSchemaClosure(def, label);
  }
  assertExactIDSet(actualSchemaIDs, publicSchemaIDs, `${file} public schema IDs`);
}

function validateNetworkFlowPublicSchemaIDConstants(node, label, schemaID) {
  if (Array.isArray(node)) {
    for (const [index, entry] of node.entries()) {
      validateNetworkFlowPublicSchemaIDConstants(entry, `${label}[${index + 1}]`, schemaID);
    }
    return;
  }
  if (!node || typeof node !== "object") {
    return;
  }
  const declaredSchemaID = node.properties?.schema_id?.const;
  if (declaredSchemaID !== undefined && declaredSchemaID !== schemaID) {
    throw new Error(`${label}.properties.schema_id.const must match ${schemaID}`);
  }
  for (const [key, value] of Object.entries(node)) {
    if (["x_schema_id", "$ref", "const", "enum"].includes(key)) {
      continue;
    }
    validateNetworkFlowPublicSchemaIDConstants(value, `${label}.${key}`, schemaID);
  }
}

function validateNetworkFlowSchemaClosure(node, label, enclosingObjectClosed = false) {
  if (Array.isArray(node)) {
    for (const [index, entry] of node.entries()) {
      validateNetworkFlowSchemaClosure(entry, `${label}[${index + 1}]`, enclosingObjectClosed);
    }
    return;
  }
  if (!node || typeof node !== "object") {
    return;
  }
  if (node.additionalProperties === true) {
    throw new Error(`${label}.additionalProperties must not be true`);
  }
  const objectLike =
    node.type === "object" ||
    Object.hasOwn(node, "properties") ||
    Object.hasOwn(node, "required") ||
    Object.hasOwn(node, "propertyNames");
  if (objectLike) {
    const closed =
      enclosingObjectClosed ||
      node.additionalProperties === false ||
      node.unevaluatedProperties === false ||
      (Object.hasOwn(node, "propertyNames") &&
        Object.hasOwn(node, "additionalProperties") &&
        node.additionalProperties !== true);
    if (!closed) {
      throw new Error(`${label} must be closed or declare an explicit dynamic-map key pattern`);
    }
  }
  for (const [key, value] of Object.entries(node)) {
    if (["x_schema_id", "$ref", "const", "enum"].includes(key)) {
      continue;
    }
    if (key === "properties" && value && typeof value === "object" && !Array.isArray(value)) {
      for (const [propertyKey, propertySchema] of Object.entries(value)) {
        validateNetworkFlowSchemaClosure(propertySchema, `${label}.properties.${propertyKey}`);
      }
      continue;
    }
    // Applicators constrain the same instance. A closed enclosing object also
    // closes its failure-pair alternatives; nested property objects remain
    // independently subject to closure above.
    if (["oneOf", "anyOf", "allOf", "if", "then", "else", "not"].includes(key)) {
      validateNetworkFlowSchemaClosure(
        value,
        `${label}.${key}`,
        enclosingObjectClosed || node.additionalProperties === false || node.unevaluatedProperties === false,
      );
      continue;
    }
    validateNetworkFlowSchemaClosure(value, `${label}.${key}`);
  }
}

function requireFrontendBoundaryLevel(value, label) {
  return requireEnum(value, label, frontendBoundaryLevelValues);
}

function validateFrontendBoundaryAppliesTo(value, label) {
  const appliesTo = requireObject(value, label);
  assertObjectKeys(appliesTo, frontendBoundaryAppliesToKeys, label);
  requireStringArray(appliesTo.include, `${label}.include`, {
    nonEmpty: true,
  });
  requireStringArray(appliesTo.exclude ?? [], `${label}.exclude`);
}

function validateRestrictedImport(restrictedImport, importLabel) {
  const kind = requireEnum(
    restrictedImport.kind,
    `${importLabel}.kind`,
    restrictedImportKindValues,
  );
  if (kind === "package") {
    requireString(restrictedImport.name, `${importLabel}.name`);
  }
  if (kind === "path_prefix") {
    requireRepoRelativePath(restrictedImport.path, `${importLabel}.path`);
  }
  if (kind === "node_builtin") {
    requireStringArray(restrictedImport.names ?? [], `${importLabel}.names`);
  }
  if (kind === "workspace_package_facade") {
    for (const [rootIndex, packageRoot] of requireStringArray(
      restrictedImport.package_roots,
      `${importLabel}.package_roots`,
      { nonEmpty: true },
    ).entries()) {
      requireRepoRelativePath(
        packageRoot,
        `${importLabel}.package_roots[${rootIndex + 1}]`,
      );
    }
  }
  if (
    restrictedImport.include_subpaths !== undefined &&
    typeof restrictedImport.include_subpaths !== "boolean"
  ) {
    throw new Error(`${importLabel}.include_subpaths must be a boolean`);
  }
}

function validateSingletonImport(singletonImport, label) {
  requireString(singletonImport.id, `${label}.id`);
  requireFrontendBoundaryLevel(singletonImport.level, `${label}.level`);
  requireString(singletonImport.message, `${label}.message`);
  requireString(singletonImport.specifier, `${label}.specifier`);
  requirePositiveInteger(
    singletonImport.required_count,
    `${label}.required_count`,
  );
  requireStringArray(
    singletonImport.allowed_importers,
    `${label}.allowed_importers`,
    { nonEmpty: true },
  );
}

function validateAcyclicImportGraph(graph, label) {
  requireString(graph.id, `${label}.id`);
  requireFrontendBoundaryLevel(graph.level, `${label}.level`);
  requireString(graph.message, `${label}.message`);
  validateFrontendBoundaryAppliesTo(graph.applies_to, `${label}.applies_to`);
}

function validateFrontendBoundaryRule(rule, label) {
  requireString(rule.id, `${label}.id`);
  requireFrontendBoundaryLevel(rule.level, `${label}.level`);
  requireString(rule.message, `${label}.message`);
  validateFrontendBoundaryAppliesTo(rule.applies_to, `${label}.applies_to`);
  requireStringArray(rule.allowed_importers, `${label}.allowed_importers`);
  validateObjectArray(
    rule.restricted_imports,
    `${label}.restricted_imports`,
    { nonEmpty: true, keys: restrictedImportKeys },
    validateRestrictedImport,
  );
}

function validateRawDesignTokenLiteralCheck(check, label) {
  requireString(check.id, `${label}.id`);
  requireFrontendBoundaryLevel(check.level, `${label}.level`);
  requireString(check.message, `${label}.message`);
  requireRepoRelativePath(check.design_document, `${label}.design_document`);
  requireStringArray(check.token_namespaces, `${label}.token_namespaces`, {
    nonEmpty: true,
  });
  validateFrontendBoundaryAppliesTo(check.applies_to, `${label}.applies_to`);
}

function validateStoredTimestampTextCheck(check, label) {
  requireString(check.id, `${label}.id`);
  requireFrontendBoundaryLevel(check.level, `${label}.level`);
  requireString(check.message, `${label}.message`);
  requireString(check.field_suffix, `${label}.field_suffix`, {
    pattern: /^_[a-z_]+$/u,
  });
  validateFrontendBoundaryAppliesTo(check.applies_to, `${label}.applies_to`);
}

function validateInterfaceTextTermCheck(check, label) {
  requireString(check.id, `${label}.id`);
  requireFrontendBoundaryLevel(check.level, `${label}.level`);
  requireString(check.message, `${label}.message`);
  requireStringArray(check.terms, `${label}.terms`, { nonEmpty: true });
  validateFrontendBoundaryAppliesTo(check.applies_to, `${label}.applies_to`);
}

function validateFrontendImportBoundariesShape(file) {
  const config = readShapeFile(file, file);
  assertObjectKeys(config, frontendBoundaryKeys, file);
  requireSchemaID(config, frontendImportBoundariesSchemaID, file);
  requireStringArray(config.scan_roots, `${file}.scan_roots`, {
    nonEmpty: true,
  });
  requireStringArray(config.scan_excludes ?? [], `${file}.scan_excludes`);
  validateObjectArray(
    config.acyclic_import_graphs ?? [],
    `${file}.acyclic_import_graphs`,
    { keys: frontendBoundaryAcyclicGraphKeys },
    validateAcyclicImportGraph,
  );
  validateObjectArray(
    config.singleton_imports ?? [],
    `${file}.singleton_imports`,
    { keys: singletonImportKeys },
    validateSingletonImport,
  );
  validateObjectArray(
    config.rules,
    `${file}.rules`,
    { nonEmpty: true, keys: frontendBoundaryRuleKeys },
    validateFrontendBoundaryRule,
  );
  validateObjectArray(
    config.raw_design_token_literal_checks ?? [],
    `${file}.raw_design_token_literal_checks`,
    { keys: frontendBoundaryRawDesignLiteralCheckKeys },
    validateRawDesignTokenLiteralCheck,
  );
  validateObjectArray(
    config.stored_timestamp_text_checks ?? [],
    `${file}.stored_timestamp_text_checks`,
    { keys: frontendBoundaryStoredTimestampTextCheckKeys },
    validateStoredTimestampTextCheck,
  );
  validateObjectArray(
    config.interface_text_term_checks ?? [],
    `${file}.interface_text_term_checks`,
    { keys: frontendBoundaryInterfaceTextTermCheckKeys },
    validateInterfaceTextTermCheck,
  );
  if (config.selector_contract !== undefined) {
    const label = `${file}.selector_contract`;
    const contract = requireObject(config.selector_contract, label);
    assertObjectKeys(contract, frontendBoundarySelectorContractKeys, label);
    requireString(contract.compiler_options, `${label}.compiler_options`);
    for (const key of ["contract_modules", "contract_sources", "test_sources"]) {
      requireStringArray(contract[key], `${label}.${key}`, { nonEmpty: true });
    }
    requireString(contract.test_id_function_suffix, `${label}.test_id_function_suffix`);
    requireString(contract.test_attribute, `${label}.test_attribute`, {
      pattern: /^data-[a-z]+$/u,
    });
  }
}

function validateSchedulerResourceRegistryShape(file) {
  validateSchedulerResourceRegistrySemantics(file, file);
}

function validateBootstrapAdminShape(file) {
  const manifest = readShapeFile(file, file);
  assertObjectKeys(manifest, bootstrapAdminKeys, file);
  if (manifest.bootstrap_schema_id !== bootstrapAdminSchemaID) {
    throw new Error(
      `${file}.bootstrap_schema_id must be ${bootstrapAdminSchemaID}`,
    );
  }
  requireString(
    manifest.bootstrap_artifact_id,
    `${file}.bootstrap_artifact_id`,
  );
  requireString(manifest.email, `${file}.email`, {
    pattern: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
  });
  requireString(manifest.display_name, `${file}.display_name`);
  requireString(manifest.initial_password, `${file}.initial_password`);
}

function artifactStableKey(artifact) {
  return `${artifact.role}\u0000${artifact.path_kind}\u0000${artifact.format ?? ""}\u0000${artifact.path}`;
}

function failureStableKey(failure) {
  return [
    failure.failure_class ?? "",
    failure.failure_reason ?? "",
    failure.target ?? "",
    failure.work_unit ?? "",
    failure.child_target ?? "",
    failure.label ?? "",
    failure.kind ?? "",
    failure.message ?? failure.headline ?? "",
  ].join("\u0000");
}

function validateToolRunArtifacts(value, label) {
  const artifacts = requireObjectArray(value, label);
  for (const [index, artifact] of artifacts.entries()) {
    const artifactLabel = `${label}[${index + 1}]`;
    requireEnum(
      artifact.path_kind,
      `${artifactLabel}.path_kind`,
      toolRunArtifactPathKinds,
    );
    const keys = artifact.path_kind === "file"
      ? toolRunFileArtifactKeys
      : toolRunDirectoryArtifactKeys;
    assertObjectKeys(artifact, keys, artifactLabel);
    assertRequiredKeys(artifact, keys, artifactLabel);
    requireString(artifact.role, `${artifactLabel}.role`);
    if (artifact.path_kind === "file") {
      requireEnum(artifact.format, `${artifactLabel}.format`, toolRunArtifactFormats);
    }
    requireRepoRelativePath(artifact.path, `${artifactLabel}.path`);
  }
  requireSorted(artifacts, label, artifactStableKey, "role, path kind, format, and path");
}

function validateNonNegativeIntegerObject(value, label, keys) {
  const object = requireObject(value, label);
  assertObjectKeys(object, keys, label);
  assertRequiredKeys(object, keys, label);
  for (const key of keys) {
    requireInteger(object[key], `${label}.${key}`, { min: 0 });
  }
}

function validateToolRunWorkUnits(value, label) {
  const units = requireObjectArray(value, label);
  for (const [index, unit] of units.entries()) {
    const unitLabel = `${label}[${index + 1}]`;
    assertObjectKeys(unit, toolRunWorkUnitKeys, unitLabel);
    requireString(unit.id, `${unitLabel}.id`);
    requireInteger(unit.completed, `${unitLabel}.completed`, { min: 0 });
    requireInteger(unit.total, `${unitLabel}.total`, { min: 0 });
    requireString(unit.status, `${unitLabel}.status`);
    if (unit.aborted_after !== undefined) {
      requireString(unit.aborted_after, `${unitLabel}.aborted_after`);
    }
  }
  requireSorted(units, label, (unit) => unit.id, "work unit id");
}

function validateToolRunTargetRefs(value, label, keys) {
  const targets = requireObjectArray(value, label);
  for (const [index, target] of targets.entries()) {
    const targetLabel = `${label}[${index + 1}]`;
    assertObjectKeys(target, keys, targetLabel);
    requireString(target.target, `${targetLabel}.target`);
    if (target.status !== undefined) {
      requireString(target.status, `${targetLabel}.status`);
    }
    if (target.run_root !== undefined) {
      requireString(target.run_root, `${targetLabel}.run_root`);
    }
  }
  requireSorted(targets, label, (target) => target.target, "target id");
}

function validateToolRunSlowest(value, label) {
  const entries = requireObjectArray(value, label);
  for (const [index, entry] of entries.entries()) {
    const entryLabel = `${label}[${index + 1}]`;
    assertObjectKeys(entry, toolRunSlowestKeys, entryLabel);
    requireString(entry.id, `${entryLabel}.id`);
    requireInteger(entry.duration_ms, `${entryLabel}.duration_ms`, { min: 0 });
    requireString(entry.kind, `${entryLabel}.kind`);
  }
  requireSorted(
    entries,
    label,
    (entry) =>
      `${String(Number.MAX_SAFE_INTEGER - entry.duration_ms).padStart(16, "0")}\u0000${entry.id}`,
    "descending duration and id",
  );
}

function validateToolRunSummaryShape(file) {
  const summary = readShapeFile(file, file);
  assertObjectKeys(summary, toolRunSummaryKeys, file);
  assertRequiredKeys(summary, toolRunSummaryKeys, file);
  requireSchemaID(summary, toolRunSummarySchemaID, file);
  requireString(summary.target, `${file}.target`, {
    pattern: makeTargetPattern,
  });
  const command = requireObject(summary.command, `${file}.command`);
  assertObjectKeys(command, toolRunCommandKeys, `${file}.command`);
  assertRequiredKeys(command, toolRunCommandKeys, `${file}.command`);
  requireString(command.cwd, `${file}.command.cwd`);
  for (const [index, arg] of requireArray(
    command.argv,
    `${file}.command.argv`,
  ).entries()) {
    requireString(arg, `${file}.command.argv[${index + 1}]`);
  }
  if (command.make_target !== null) {
    requireString(command.make_target, `${file}.command.make_target`, {
      pattern: makeTargetPattern,
    });
  }
  requireObject(command.env, `${file}.command.env`);
  requireEnum(summary.status, `${file}.status`, toolRunStatusValues);
  requireInteger(summary.exit_code, `${file}.exit_code`);
  requireRFC3339Timestamp(summary.started_at, `${file}.started_at`);
  requireRFC3339Timestamp(summary.completed_at, `${file}.completed_at`);
  requireInteger(summary.duration_ms, `${file}.duration_ms`, { min: 0 });
  requireEnum(summary.output_mode, `${file}.output_mode`, toolRunOutputModes);
  requireString(summary.result_root, `${file}.result_root`);
  requireString(summary.run_id, `${file}.run_id`);
  requireString(summary.run_root, `${file}.run_root`);
  validateToolRunArtifacts(
    summary.summary_artifacts,
    `${file}.summary_artifacts`,
  );
  validateToolRunArtifacts(summary.log_artifacts, `${file}.log_artifacts`);
  validateToolRunWorkUnits(summary.work_units, `${file}.work_units`);
  validateToolRunTargetRefs(
    summary.evidence_targets,
    `${file}.evidence_targets`,
    toolRunEvidenceTargetKeys,
  );
  validateToolRunTargetRefs(
    summary.helper_units,
    `${file}.helper_units`,
    toolRunHelperUnitKeys,
  );
  validateNonNegativeIntegerObject(
    summary.counts,
    `${file}.counts`,
    toolRunCountKeys,
  );
  validateNonNegativeIntegerObject(
    summary.step_accounting,
    `${file}.step_accounting`,
    toolRunStepAccountingKeys,
  );
  requireNullableEnum(
    summary.failure_class,
    `${file}.failure_class`,
    toolRunFailureClasses,
  );
  requireNullableEnum(
    summary.failure_reason,
    `${file}.failure_reason`,
    toolRunFailureReasons,
  );
  if (summary.status === "fail") {
    if (summary.failure_class === null) {
      throw new Error(`${file}.failure_class must be non-null when status is fail`);
    }
    if (summary.failure_reason === null) {
      throw new Error(`${file}.failure_reason must be non-null when status is fail`);
    }
  }
  if (summary.status === "pass") {
    if (summary.failure_class !== null) {
      throw new Error(`${file}.failure_class must be null when status is pass`);
    }
    if (summary.failure_reason !== null) {
      throw new Error(`${file}.failure_reason must be null when status is pass`);
    }
  }
  requireSorted(
    requireObjectArray(summary.failures, `${file}.failures`),
    `${file}.failures`,
    failureStableKey,
    "failure class and target",
  );
  validateToolRunSlowest(summary.slowest, `${file}.slowest`);
  requireObjectArray(summary.warnings, `${file}.warnings`);
  requireStringArray(summary.rerun_commands, `${file}.rerun_commands`);
  if (summary.scheduler_timing !== null) {
    requireObject(summary.scheduler_timing, `${file}.scheduler_timing`);
  }
  const extensions = requireObject(summary.extensions, `${file}.extensions`);
  for (const key of Object.keys(extensions)) {
    if (!extensionKeyPattern.test(key)) {
      throw new Error(`${file}.extensions has invalid extension key ${key}`);
    }
  }
  assertSchema(validateToolRunSummary, summary);
}

function validateTestSupportInventoryShape(file, root = repoRoot) {
  const inventory = readShapeFile(file, file);
  assertObjectKeys(inventory, testSupportInventoryKeys, file);
  assertRequiredKeys(inventory, testSupportInventoryKeys, file);
  assertSchema(validateTestSupportInventory, inventory);

  const goRootPaths = [];
  const goRoots = validateObjectArray(
    inventory.go_support_roots,
    `${file}.go_support_roots`,
    {
      nonEmpty: true,
      keys: goSupportRootKeys,
      requiredKeys: goSupportRootKeys,
    },
    (entry, label) => {
      const relative = requireRepoRelativePath(entry.path, `${label}.path`);
      requireString(entry.owner, `${label}.owner`);
      requireEnum(entry.posture, `${label}.posture`, goSupportPostures);
      const runtimeScan = requireEnum(entry.runtime_scan, `${label}.runtime_scan`, scanTreatments);
      const supportScan = requireEnum(
        entry.support_scan,
        `${label}.support_scan`,
        supportScanTreatments,
      );
      requireBoolean(entry.service_starting, `${label}.service_starting`);
      requireString(entry.rationale, `${label}.rationale`);
      requireDirectory(root, relative, `${label}.path`);
      if (phaseShapedSupportPathPattern.test(relative)) {
        throw new Error(`${label}.path must not use a phase-shaped helper root`);
      }
      if (runtimeScan === "excluded" && supportScan !== "included") {
        throw new Error(`${label} is excluded from runtime scans but not included in support scans`);
      }
      validateServiceStartingClassification(root, relative, entry.service_starting, label);
      goRootPaths.push(relative);
    },
  );
  requireSorted(goRoots, `${file}.go_support_roots`, (entry) => entry.path, "path");
  assertUnique(goRootPaths, `${file}.go_support_roots.path`);

  const registeredGoRootSet = new Set(goRootPaths);
  for (const discovered of discoverGoSupportRoots(root)) {
    if (!registeredGoRootSet.has(discovered)) {
      throw new Error(`${file}.go_support_roots missing discovered support root ${discovered}`);
    }
  }

  const sharedDataRootPaths = [];
  const sharedDataRoots = validateObjectArray(
    inventory.shared_data_roots,
    `${file}.shared_data_roots`,
    {
      nonEmpty: true,
      keys: sharedDataRootKeys,
      requiredKeys: sharedDataRootKeys,
    },
    (entry, label) => {
      const relative = requireRepoRelativePath(entry.path, `${label}.path`);
      requireString(entry.owner, `${label}.owner`);
      requireEnum(entry.posture, `${label}.posture`, sharedDataPostures);
      requireEnum(entry.data_kind, `${label}.data_kind`, sharedDataKinds);
      for (const role of requireStringArray(entry.file_roles, `${label}.file_roles`, {
        nonEmpty: true,
      })) {
        requireEnum(role, `${label}.file_roles`, sharedDataFileRoles);
      }
      requireEnum(
        entry.owner_semantic_data_policy,
        `${label}.owner_semantic_data_policy`,
        sharedDataPolicies,
      );
      requireEnum(
        entry.retained_path_policy,
        `${label}.retained_path_policy`,
        retainedPathPolicies,
      );
      requireString(entry.rationale, `${label}.rationale`);
      requireDirectory(root, relative, `${label}.path`);
      if (!sharedDataFacadeRoots.some((facadeRoot) => pathContains(facadeRoot, relative))) {
        throw new Error(`${label}.path must be under a shared fixture or golden facade root`);
      }
      sharedDataRootPaths.push(relative);
    },
  );
  requireSorted(sharedDataRoots, `${file}.shared_data_roots`, (entry) => entry.path, "path");
  assertUnique(sharedDataRootPaths, `${file}.shared_data_roots.path`);
  assertNoOverlappingRoots(sharedDataRootPaths, `${file}.shared_data_roots.path`);
  validateSharedDataCoverage(root, sharedDataRootPaths, file);
  validateAdoptedOtelRoot(sharedDataRoots, file);
}

function requireDirectory(root, relative, label) {
  const absolute = repoFile(root, relative);
  if (!existsSync(absolute)) {
    throw new Error(`${label} does not exist: ${relative}`);
  }
  const stat = lstatSync(absolute);
  if (!stat.isDirectory()) {
    throw new Error(`${label} must be a directory: ${relative}`);
  }
}

function pathContains(rootPath, candidatePath) {
  return candidatePath === rootPath || candidatePath.startsWith(`${rootPath}/`);
}

function repoRelativePath(root, absolute) {
  return path.relative(root, absolute).split(path.sep).join("/");
}

function discoverGoSupportRoots(root) {
  const roots = new Set(
    discoveredGoSupportRoots.filter((relative) => existsSync(repoFile(root, relative))),
  );
  const internalRoot = repoFile(root, "internal");
  if (existsSync(internalRoot)) {
    collectTestSupportDirs(root, internalRoot, roots);
  }
  return [...roots].sort((left, right) => left.localeCompare(right));
}

function collectTestSupportDirs(root, directory, roots) {
  for (const entry of readdirSync(directory, { withFileTypes: true }).sort((left, right) =>
    left.name.localeCompare(right.name),
  )) {
    const absolute = path.join(directory, entry.name);
    if (entry.isSymbolicLink()) {
      throw new Error(`${absolute} must not be a symlink`);
    }
    if (!entry.isDirectory()) {
      continue;
    }
    const relative = repoRelativePath(root, absolute);
    if (entry.name === "testsupport") {
      roots.add(relative);
      continue;
    }
    collectTestSupportDirs(root, absolute, roots);
  }
}

function validateServiceStartingClassification(root, relative, serviceStarting, label) {
  const files = collectFilesUnder(root, relative, { includeGoOnly: true });
  // A support root starts a service when it starts a cluster or a store, an
  // application runtime or a test server. The client packages only attach to
  // what a suite started, so their Start calls start nothing.
  const startsServices = files.some((file) =>
    /(?:pgservice|s3service)\.Start\b|apptestsupport\.StartRuntime\(|httptestx\.StartServer\(|func\s+Start(?:Runtime|Server|Store)\s*\(/.test(
      readFileSync(repoFile(root, file), "utf8"),
    ),
  );
  if (startsServices && !serviceStarting) {
    throw new Error(`${label}.service_starting must be true because ${relative} starts services`);
  }
}

function collectFilesUnder(root, relative, { includeGoOnly = false, skipGo = false } = {}) {
  const absolute = repoFile(root, relative);
  const files = [];
  collectFilesUnderDir(root, absolute, files, { includeGoOnly, skipGo });
  return files;
}

function collectFilesUnderDir(root, directory, files, options) {
  for (const entry of readdirSync(directory, { withFileTypes: true }).sort((left, right) =>
    left.name.localeCompare(right.name),
  )) {
    const absolute = path.join(directory, entry.name);
    if (entry.isSymbolicLink()) {
      throw new Error(`${absolute} must not be a symlink`);
    }
    if (entry.isDirectory()) {
      collectFilesUnderDir(root, absolute, files, options);
      continue;
    }
    if (!entry.isFile()) {
      continue;
    }
    const relative = repoRelativePath(root, absolute);
    if (options.includeGoOnly && !relative.endsWith(".go")) {
      continue;
    }
    if (options.skipGo && relative.endsWith(".go")) {
      continue;
    }
    files.push(relative);
  }
}

function assertNoOverlappingRoots(paths, label) {
  for (let index = 0; index < paths.length; index += 1) {
    for (let next = index + 1; next < paths.length; next += 1) {
      if (pathContains(paths[index], paths[next]) || pathContains(paths[next], paths[index])) {
        throw new Error(`${label} contains overlapping roots ${paths[index]} and ${paths[next]}`);
      }
    }
  }
}

function validateSharedDataCoverage(root, sharedDataRootPaths, file) {
  const files = sharedDataFacadeRoots.flatMap((facadeRoot) => {
    if (!existsSync(repoFile(root, facadeRoot))) {
      return [];
    }
    return collectFilesUnder(root, facadeRoot, { skipGo: true });
  });
  for (const relative of files) {
    const matches = sharedDataRootPaths.filter((rootPath) => pathContains(rootPath, relative));
    if (matches.length !== 1) {
      throw new Error(
        `${file}.shared_data_roots must classify ${relative} exactly once; matched ${matches.length}`,
      );
    }
  }
}

function validateAdoptedOtelRoot(sharedDataRoots, file) {
  const otel = sharedDataRoots.find((entry) => entry.path === "internal/testutil/golden/otel");
  if (!otel) {
    throw new Error(`${file}.shared_data_roots must retain internal/testutil/golden/otel`);
  }
  if (
    otel.data_kind !== "otel_evidence" ||
    otel.owner_semantic_data_policy !== "adopted_external_evidence" ||
    otel.retained_path_policy !== "stable"
  ) {
    throw new Error(`${file}.shared_data_roots OTel entry must preserve adopted stable evidence posture`);
  }
}

function validateProjectionProviderEntry(entry, label, seen) {
  const providerID = requireString(entry.provider_id, `${label}.provider_id`, {
    pattern: snakeIDPattern,
  });
  seen.providerIDs.push(providerID);

  const schemaVersion = requireString(
    entry.schema_version,
    `${label}.schema_version`,
  );
  if (schemaVersion !== projectionProviderDescriptorVersion) {
    throw new Error(
      `${label}.schema_version must be ${projectionProviderDescriptorVersion}`,
    );
  }

  const sourceOwnerModule = requireString(entry.source_owner_module, `${label}.source_owner_module`, {
    pattern: snakeIDPattern,
  });
  requireString(entry.projection_storage_owner_module, `${label}.projection_storage_owner_module`, {
    pattern: snakeIDPattern,
  });

  const viewSchemaIDs = requireStringArray(
    entry.view_schema_ids,
    `${label}.view_schema_ids`,
    {
      nonEmpty: true,
      pattern: /^cartulary\.view\.[a-z0-9_]+\.v[0-9]+$/,
    },
  );
  for (const viewSchemaID of viewSchemaIDs) {
    if (seen.viewSchemaIDs.has(viewSchemaID)) {
      throw new Error(
        `${label}.view_schema_ids duplicates view schema ${viewSchemaID}`,
      );
    }
    seen.viewSchemaIDs.add(viewSchemaID);
  }

  const projectionTableIDs = requireStringArray(
    entry.projection_table_ids,
    `${label}.projection_table_ids`,
    { nonEmpty: true, pattern: snakeIDPattern },
  );
  seen.projectionTableIDs.push(...projectionTableIDs);

  requireStringArray(
    entry.source_record_types,
    `${label}.source_record_types`,
    { nonEmpty: true, pattern: snakeIDPattern },
  );

  const sourceAuthorityModules = requireStringArray(
    entry.source_authority_modules,
    `${label}.source_authority_modules`,
    { nonEmpty: true, pattern: snakeIDPattern },
  );
  for (const module of sourceAuthorityModules) {
    if (!projectionProviderSourceAuthorityModules.has(module)) {
      throw new Error(`${label}.source_authority_modules contains unknown owner ${module}`);
    }
  }
  if (!sourceAuthorityModules.includes(sourceOwnerModule)) {
    throw new Error(
      `${label}.source_authority_modules must include source_owner_module ${sourceOwnerModule}`,
    );
  }

  const capabilities = requireObject(
    entry.capabilities,
    `${label}.capabilities`,
  );
  assertObjectKeys(
    capabilities,
    projectionProviderCapabilityKeys,
    `${label}.capabilities`,
  );
  assertRequiredKeys(
    capabilities,
    projectionProviderCapabilityKeys,
    `${label}.capabilities`,
  );
  for (const capability of projectionProviderCapabilityKeys) {
    requireBoolean(capabilities[capability], `${label}.capabilities.${capability}`);
  }

  const restoreRebuild = requireEnum(
    entry.restore_rebuild,
    `${label}.restore_rebuild`,
    projectionProviderRestoreRebuildValues,
  );
  if (capabilities.restore_rebuild !== (restoreRebuild === "required")) {
    throw new Error(
      `${label}.capabilities.restore_rebuild must match restore_rebuild`,
    );
  }

  requireEnum(
    entry.status,
    `${label}.status`,
    projectionProviderStatusValues,
  );

  for (const [index, facadePackage] of requireStringArray(
    entry.facade_packages,
    `${label}.facade_packages`,
    { nonEmpty: true },
  ).entries()) {
    requireRepoRelativePath(
      facadePackage,
      `${label}.facade_packages[${index + 1}]`,
    );
  }

  requireStringArray(entry.rebuild_after, `${label}.rebuild_after`, {
    pattern: snakeIDPattern,
  });

  for (const [index, ref] of requireStringArray(
    entry.characterization_refs,
    `${label}.characterization_refs`,
  ).entries()) {
    requireRepoRelativePath(ref, `${label}.characterization_refs[${index + 1}]`, {
      extension: ".go",
    });
  }
}

function validateProjectionProviderManifestShape(file) {
  const manifest = readShapeFile(file, file);
  assertObjectKeys(manifest, projectionProviderManifestKeys, file);
  assertRequiredKeys(manifest, projectionProviderManifestKeys, file);
  requireSchemaID(manifest, projectionProviderManifestSchemaID, file);
  requirePositiveInteger(manifest.manifest_version, `${file}.manifest_version`);

  const authority = requireString(manifest.authority, `${file}.authority`);
  if (authority !== projectionProviderAuthority) {
    throw new Error(`${file}.authority must be ${projectionProviderAuthority}`);
  }

  requireRepoRelativePath(manifest.source_registry, `${file}.source_registry`, {
    extension: ".go",
  });

  const importPolicy = requireObject(
    manifest.import_policy,
    `${file}.import_policy`,
  );
  assertObjectKeys(
    importPolicy,
    projectionProviderImportPolicyKeys,
    `${file}.import_policy`,
  );
  assertRequiredKeys(
    importPolicy,
    projectionProviderImportPolicyKeys,
    `${file}.import_policy`,
  );

  const approvedRootImporters = requireStringArray(
    importPolicy.approved_root_importers,
    `${file}.import_policy.approved_root_importers`,
  );
  for (const [index, importer] of approvedRootImporters.entries()) {
    requireRepoRelativePath(
      importer,
      `${file}.import_policy.approved_root_importers[${index}]`,
      { extension: ".go" },
    );
  }

  const approvedAdapterPackages = requireStringArray(
    importPolicy.approved_adapter_packages,
    `${file}.import_policy.approved_adapter_packages`,
  );
  validateProjectionImportPolicyPackages(
    approvedAdapterPackages,
    `${file}.import_policy.approved_adapter_packages`,
  );

  const approvedContractPackages = requireStringArray(
    importPolicy.approved_contract_packages,
    `${file}.import_policy.approved_contract_packages`,
    { nonEmpty: true },
  );
  validateProjectionImportPolicyPackages(
    approvedContractPackages,
    `${file}.import_policy.approved_contract_packages`,
  );

  const seen = {
    providerIDs: [],
    projectionTableIDs: [],
    viewSchemaIDs: new Set(),
  };
  validateObjectArray(
    manifest.providers,
    `${file}.providers`,
    {
      nonEmpty: true,
      keys: projectionProviderEntryKeys,
      requiredKeys: projectionProviderEntryKeys,
    },
    (entry, label) => validateProjectionProviderEntry(entry, label, seen),
  );
  assertUnique(seen.providerIDs, `${file}.providers.provider_id`);
  assertUnique(seen.projectionTableIDs, `${file}.providers.projection_table_ids`);
}

function validateProjectionImportPolicyPackages(packagePaths, label) {
  requireSorted(packagePaths, label, (entry) => entry, "repo-relative package");
  for (const [index, packagePath] of packagePaths.entries()) {
    requireRepoRelativePath(packagePath, `${label}[${index + 1}]`);
  }
}

function sha256Hex(buffer) {
  return createHash("sha256").update(buffer).digest("hex");
}

function requireSHA256(value, label) {
  return requireString(value, label, { pattern: sha256Pattern });
}

function requireManifestRelativePath(value, label) {
  return requireString(value, label, {
    pattern: manifestRelativePathPattern,
  });
}

function requireNetworkFlowFixtureFiles(entries, label, manifestDir, keys) {
  const logicalPaths = [];
  for (const [index, entry] of entries.entries()) {
    const entryLabel = `${label}[${index + 1}]`;
    assertObjectKeys(entry, keys, entryLabel);
    assertRequiredKeys(entry, keys, entryLabel);
    const logicalPath = requireManifestRelativePath(
      entry.logical_path,
      `${entryLabel}.logical_path`,
    );
    logicalPaths.push(logicalPath);
    requireString(entry.media_type, `${entryLabel}.media_type`);
    const expectedSize = requireInteger(entry.size_bytes, `${entryLabel}.size_bytes`, {
      min: 0,
    });
    const expectedDigest = requireSHA256(entry.sha256, `${entryLabel}.sha256`);
    const resolved = path.resolve(manifestDir, logicalPath);
    if (!resolved.startsWith(`${manifestDir}${path.sep}`)) {
      throw new Error(`${entryLabel}.logical_path escapes fixture directory`);
    }
    const stat = lstatSync(resolved);
    if (stat.isSymbolicLink()) {
      throw new Error(`${entryLabel}.logical_path must not be a symlink`);
    }
    if (!stat.isFile()) {
      throw new Error(`${entryLabel}.logical_path must reference a regular file`);
    }
    if (stat.size !== expectedSize) {
      throw new Error(
        `${entryLabel}.size_bytes ${expectedSize} does not match actual ${stat.size}`,
      );
    }
    const actualDigest = sha256Hex(readFileSync(resolved));
    if (actualDigest !== expectedDigest) {
      throw new Error(`${entryLabel}.sha256 does not match file bytes`);
    }
  }
  assertUnique(logicalPaths, `${label}.logical_path`);
  requireSorted(
    logicalPaths,
    `${label}.logical_path`,
    (entry) => entry,
    "manifest-relative path",
  );
  return logicalPaths;
}

function networkFlowFixtureBundleHash(entries) {
  const hash = createHash("sha256");
  for (const entry of entries) {
    hash.update(entry.logical_path, "utf8");
    hash.update(Buffer.from([0]));
    hash.update(entry.sha256, "utf8");
    hash.update(Buffer.from([0]));
    hash.update(String(entry.size_bytes), "utf8");
    hash.update("\n", "utf8");
  }
  return hash.digest("hex");
}

function collectNetworkFlowFixtureFiles(fixtureDir, currentDir = fixtureDir) {
  const relativeFiles = [];
  for (const entry of readdirSync(currentDir, { withFileTypes: true }).sort(
    (left, right) => left.name.localeCompare(right.name),
  )) {
    const absolutePath = path.join(currentDir, entry.name);
    if (entry.isSymbolicLink()) {
      throw new Error(`${absolutePath} must not be a symlink`);
    }
    if (entry.isDirectory()) {
      relativeFiles.push(
        ...collectNetworkFlowFixtureFiles(fixtureDir, absolutePath),
      );
      continue;
    }
    if (!entry.isFile()) {
      throw new Error(`${absolutePath} must be a regular file or directory`);
    }
    relativeFiles.push(
      path.relative(fixtureDir, absolutePath).split(path.sep).join("/"),
    );
  }
  return relativeFiles;
}

function validateNetworkFlowFixtureManifestShape(file) {
  const manifest = readShapeFile(file, file);
  assertSchema(validateNetworkFlowFixtureManifest, manifest);
  assertObjectKeys(manifest, networkFlowFixtureManifestKeys, file);
  assertRequiredKeys(
    manifest,
    new Set([...networkFlowFixtureManifestKeys].filter((key) => key !== "extensions")),
    file,
  );
  requireSchemaID(manifest, networkFlowFixtureManifestSchemaID, file);
  const fixtureID = requireString(manifest.fixture_id, `${file}.fixture_id`, {
    pattern: networkFlowFixtureIDPattern,
  });
  if (path.basename(path.dirname(file)) !== fixtureID) {
    throw new Error(`${file}.fixture_id must match its fixture directory name`);
  }
  if (path.basename(file) !== "manifest.json") {
    throw new Error(`${file} must be named manifest.json`);
  }
  requireExact(manifest.manifest_version, 2, `${file}.manifest_version`);
  if (manifest.profile_id !== "network_flow_activity") {
    throw new Error(`${file}.profile_id must be network_flow_activity`);
  }

  const freeze = requireObject(manifest.freeze, `${file}.freeze`);
  assertObjectKeys(freeze, networkFlowFixtureFreezeKeys, `${file}.freeze`);
  assertRequiredKeys(freeze, networkFlowFixtureFreezeKeys, `${file}.freeze`);
  requireEnum(freeze.status, `${file}.freeze.status`, new Set(["draft", "frozen"]));
  requirePositiveInteger(freeze.revision, `${file}.freeze.revision`);
  if (freeze.change_policy !== "new_fixture_revision_required") {
    throw new Error(
      `${file}.freeze.change_policy must be new_fixture_revision_required`,
    );
  }

  const manifestDir = path.dirname(file);
  const sourceFiles = requireObjectArray(manifest.source_files, `${file}.source_files`, {
    nonEmpty: true,
  });
  const sourceLogicalPaths = requireNetworkFlowFixtureFiles(
    sourceFiles,
    `${file}.source_files`,
    manifestDir,
    networkFlowFixtureSourceFileKeys,
  );
  const scenarioFiles = sourceFiles.filter((sourceFile) =>
    sourceFile.logical_path.endsWith(".scenario.json")
  );
  requireExactArrayLength(scenarioFiles, 1, `${file}.source_files scenario files`);
  for (const sourceFile of scenarioFiles) {
    const scenarioPath = path.join(manifestDir, sourceFile.logical_path);
    const scenario = readShapeFile(scenarioPath, sourceFile.logical_path);
    assertSchema(validateNetworkFlowFixtureScenario, scenario);
    requireExact(
      scenario.fixture_id,
      fixtureID,
      `${sourceFile.logical_path}.fixture_id`,
    );
  }
  const expectedArtifacts = requireObjectArray(
    manifest.expected_artifacts,
    `${file}.expected_artifacts`,
    { nonEmpty: true },
  );
  const expectedLogicalPaths = requireNetworkFlowFixtureFiles(
    expectedArtifacts,
    `${file}.expected_artifacts`,
    manifestDir,
    networkFlowFixtureExpectedArtifactKeys,
  );
  const transcriptFiles = requireObjectArray(
    manifest.transcript_files,
    `${file}.transcript_files`,
    { nonEmpty: true },
  );
  const transcriptLogicalPaths = requireNetworkFlowFixtureFiles(
    transcriptFiles,
    `${file}.transcript_files`,
    manifestDir,
    networkFlowFixtureTranscriptFileKeys,
  );
  const listedPaths = new Set([
    ...sourceLogicalPaths,
    ...expectedLogicalPaths,
    ...transcriptLogicalPaths,
    "manifest.json",
  ]);
  for (const actualPath of collectNetworkFlowFixtureFiles(manifestDir)) {
    if (!listedPaths.has(actualPath)) {
      throw new Error(`${file} contains unlisted fixture file ${actualPath}`);
    }
  }

  const sourceBundleDigest = requireSHA256(
    manifest.source_bundle_sha256,
    `${file}.source_bundle_sha256`,
  );
  const expectedBundleDigest = requireSHA256(
    manifest.expected_bundle_sha256,
    `${file}.expected_bundle_sha256`,
  );
  const actualSourceDigest = networkFlowFixtureBundleHash(sourceFiles);
  if (actualSourceDigest !== sourceBundleDigest) {
    throw new Error(`${file}.source_bundle_sha256 does not match source files`);
  }
  const actualExpectedDigest = networkFlowFixtureBundleHash([
    ...expectedArtifacts,
    ...transcriptFiles,
  ]);
  if (actualExpectedDigest !== expectedBundleDigest) {
    throw new Error(
      `${file}.expected_bundle_sha256 does not match expected artifacts and transcripts`,
    );
  }
}

function validateNetworkFlowFixtureManifests(root) {
  const fixtureRoot = repoFile(root, "fixtures/network-flow");
  if (!existsSync(fixtureRoot)) {
    return;
  }
  for (const entry of readdirSync(fixtureRoot, { withFileTypes: true }).sort(
    (left, right) => left.name.localeCompare(right.name),
  )) {
    if (!entry.isDirectory()) {
      continue;
    }
    const manifestPath = path.join(fixtureRoot, entry.name, "manifest.json");
    if (existsSync(manifestPath)) {
      validateNetworkFlowFixtureManifestShape(manifestPath);
    }
  }
}

function requireExact(value, expected, label) {
  if (value !== expected) {
    throw new Error(`${label} must be ${expected}`);
  }
}

function validateNetworkFlowTimezoneRulesetProvenanceShape(file) {
  const provenance = readShapeFile(file, file);
  assertSchema(validateNetworkFlowTimezoneRulesetProvenance, provenance);
  assertObjectKeys(provenance, networkFlowTimezoneProvenanceKeys, file);
  assertRequiredKeys(provenance, networkFlowTimezoneProvenanceKeys, file);
  requireSchemaID(provenance, networkFlowTimezoneRulesetProvenanceSchemaID, file);
  requireExact(provenance.ruleset_id, "tzdb-2026c", `${file}.ruleset_id`);
  requireExact(
    provenance.profile_id,
    "network_flow_activity",
    `${file}.profile_id`,
  );
  requireExact(provenance.iana_version, "2026c", `${file}.iana_version`);

  const release = requireObject(provenance.release, `${file}.release`);
  assertObjectKeys(release, networkFlowTimezoneReleaseKeys, `${file}.release`);
  assertRequiredKeys(release, networkFlowTimezoneReleaseKeys, `${file}.release`);
  requireRFC3339Timestamp(release.released_at, `${file}.release.released_at`);
  requireExact(
    release.released_at,
    "2026-07-08T17:23:58Z",
    `${file}.release.released_at`,
  );
  requireExact(release.release_date, "2026-07-08", `${file}.release.release_date`);
  requireExact(
    release.release_index_url,
    "https://www.iana.org/time-zones",
    `${file}.release.release_index_url`,
  );
  requireExact(
    release.release_archive_index_url,
    "https://ftp.iana.org/tz/releases/",
    `${file}.release.release_archive_index_url`,
  );

  const sourceArchive = requireObject(
    provenance.source_archive,
    `${file}.source_archive`,
  );
  assertObjectKeys(
    sourceArchive,
    networkFlowTimezoneArchiveKeys,
    `${file}.source_archive`,
  );
  assertRequiredKeys(
    sourceArchive,
    networkFlowTimezoneArchiveKeys,
    `${file}.source_archive`,
  );
  requireExact(
    sourceArchive.distribution,
    "data_only",
    `${file}.source_archive.distribution`,
  );
  requireExact(
    sourceArchive.file_name,
    "tzdata2026c.tar.gz",
    `${file}.source_archive.file_name`,
  );
  requireExact(
    sourceArchive.url,
    "https://data.iana.org/time-zones/releases/tzdata2026c.tar.gz",
    `${file}.source_archive.url`,
  );
  requireExact(
    sourceArchive.media_type,
    "application/gzip",
    `${file}.source_archive.media_type`,
  );
  const sourceSize = requireInteger(
    sourceArchive.size_bytes,
    `${file}.source_archive.size_bytes`,
    { min: 1 },
  );
  if (sourceSize !== 475694) {
    throw new Error(`${file}.source_archive.size_bytes must be 475694`);
  }
  requireExact(
    requireSHA256(sourceArchive.sha256, `${file}.source_archive.sha256`),
    "e4a178a4477f3d0ea77cc31828ff72aa38feff8d61aa13e7e99e142e9d902be4",
    `${file}.source_archive.sha256`,
  );
  if (sourceArchive.url.includes("latest")) {
    throw new Error(`${file}.source_archive.url must not use a latest alias`);
  }

  const signature = requireObject(
    provenance.detached_signature,
    `${file}.detached_signature`,
  );
  assertObjectKeys(
    signature,
    networkFlowTimezoneSignatureKeys,
    `${file}.detached_signature`,
  );
  assertRequiredKeys(
    signature,
    networkFlowTimezoneSignatureKeys,
    `${file}.detached_signature`,
  );
  requireExact(
    signature.file_name,
    "tzdata2026c.tar.gz.asc",
    `${file}.detached_signature.file_name`,
  );
  requireExact(
    signature.url,
    "https://data.iana.org/time-zones/releases/tzdata2026c.tar.gz.asc",
    `${file}.detached_signature.url`,
  );
  requireExact(
    signature.media_type,
    "application/pgp-signature",
    `${file}.detached_signature.media_type`,
  );
  const signatureSize = requireInteger(
    signature.size_bytes,
    `${file}.detached_signature.size_bytes`,
    { min: 1 },
  );
  if (signatureSize !== 833) {
    throw new Error(`${file}.detached_signature.size_bytes must be 833`);
  }
  requireExact(
    requireSHA256(signature.sha256, `${file}.detached_signature.sha256`),
    "26cd02e034eed682aa911d224bca3247ff15914df317e3bb0b1a01dc557b46fe",
    `${file}.detached_signature.sha256`,
  );
  requireExact(
    signature.openpgp_fingerprint,
    "7E3792A9D8ACF7D633BC1588ED97E90E62AA7E34",
    `${file}.detached_signature.openpgp_fingerprint`,
  );
  requireExact(
    signature.openpgp_key_id,
    "ED97E90E62AA7E34",
    `${file}.detached_signature.openpgp_key_id`,
  );
  requireRFC3339Timestamp(
    signature.signature_created_at,
    `${file}.detached_signature.signature_created_at`,
  );
  requireExact(
    signature.signature_created_at,
    "2026-07-08T17:38:53Z",
    `${file}.detached_signature.signature_created_at`,
  );

  const license = requireObject(provenance.license, `${file}.license`);
  assertObjectKeys(license, networkFlowTimezoneLicenseKeys, `${file}.license`);
  assertRequiredKeys(license, networkFlowTimezoneLicenseKeys, `${file}.license`);
  requireExact(license.source_path, "LICENSE", `${file}.license.source_path`);
  requireExact(
    license.summary,
    "public_domain_except_optional_bsd_3_clause_code_files",
    `${file}.license.summary`,
  );
  requireExact(
    requireSHA256(license.sha256, `${file}.license.sha256`),
    "0613408568889f5739e5ae252b722a2659c02002839ad970a63dc5e9174b27cf",
    `${file}.license.sha256`,
  );
  if (license.data_only_distribution_requires_bsd_3_clause_exception !== false) {
    throw new Error(
      `${file}.license.data_only_distribution_requires_bsd_3_clause_exception must be false`,
    );
  }

  const embeddedPathKeys = [];
  validateObjectArray(
    provenance.embedded_file_hashes,
    `${file}.embedded_file_hashes`,
    {
      nonEmpty: true,
      keys: networkFlowTimezoneEmbeddedFileKeys,
      requiredKeys: networkFlowTimezoneEmbeddedFileKeys,
    },
    (entry, label) => {
      const logicalPath = requireEnum(
        entry.path,
        `${label}.path`,
        new Set(["LICENSE", "NEWS", "version"]),
      );
      embeddedPathKeys.push(logicalPath);
      requireInteger(entry.size_bytes, `${label}.size_bytes`, { min: 1 });
      requireSHA256(entry.sha256, `${label}.sha256`);
    },
  );
  requireSorted(
    embeddedPathKeys,
    `${file}.embedded_file_hashes.path`,
    (entry) => entry,
    "embedded file path",
  );
  const expectedEmbedded = new Map([
    [
      "LICENSE",
      {
        size_bytes: 252,
        sha256:
          "0613408568889f5739e5ae252b722a2659c02002839ad970a63dc5e9174b27cf",
      },
    ],
    [
      "NEWS",
      {
        size_bytes: 254018,
        sha256:
          "09bdfd57206fe221a3d71b15160b0ac0805209c757c258902a96b228961428c6",
      },
    ],
    [
      "version",
      {
        size_bytes: 6,
        sha256:
          "b8b066b540bc2870e6f1f3cd76f1b0e6c3629b2e3a12f14ba9e47085a1abb781",
      },
    ],
  ]);
  for (const entry of provenance.embedded_file_hashes) {
    const expected = expectedEmbedded.get(entry.path);
    if (!expected) {
      throw new Error(`${file}.embedded_file_hashes contains unexpected path`);
    }
    if (entry.size_bytes !== expected.size_bytes || entry.sha256 !== expected.sha256) {
      throw new Error(`${file}.embedded_file_hashes.${entry.path} does not match pinned bytes`);
    }
  }

  const policy = requireObject(
    provenance.conformance_policy,
    `${file}.conformance_policy`,
  );
  assertObjectKeys(
    policy,
    networkFlowTimezoneConformancePolicyKeys,
    `${file}.conformance_policy`,
  );
  assertRequiredKeys(
    policy,
    networkFlowTimezoneConformancePolicyKeys,
    `${file}.conformance_policy`,
  );
  if (
    policy.host_timezone_database_authoritative !== false ||
    policy.host_locale_authoritative !== false ||
    policy.latest_url_allowed !== false ||
    policy.verification_required_before_use !== true
  ) {
    throw new Error(`${file}.conformance_policy has invalid authority booleans`);
  }
  requireExact(
    policy.allowed_internal_ruleset_substitution,
    "later_ruleset_only_when_all_tzdb_2026c_fixture_transitions_are_byte_identical",
    `${file}.conformance_policy.allowed_internal_ruleset_substitution`,
  );
}

function validateFallowReachabilityOwnerShape(file) {
  assertSchema(validateFallowReachabilityOwner, readShapeFile(file, file),
  );
}

function validateKind(kind, file, root = repoRoot) {
  switch (kind) {
    case "execution-topology":
      validateExecutionTopologyShape(file);
      return;
    case "task-surface":
      validateTaskSurfaceShape(file);
      return;
    case "task-surface-owner":
      validateTaskSurfaceOwnerShape(file);
      return;
    case "scheduler-manifest":
      validateSchedulerManifestShape(file);
      return;
    case "browser-batch":
      validateBrowserBatchShape(file);
      return;
    case "generated-artifact-policy":
      validateGeneratedArtifactPolicyShape(file);
      return;
    case "contract-family-registry":
      validateContractFamilyRegistryShape(file);
      return;
    case "frontend-import-boundaries":
      validateFrontendImportBoundariesShape(file);
      return;
    case "scheduler-resource-registry":
      validateSchedulerResourceRegistryShape(file);
      return;
    case "bootstrap-admin":
      validateBootstrapAdminShape(file);
      return;
    case "tool-run-summary":
      validateToolRunSummaryShape(file);
      return;
    case "fallow-reachability-owner":
      validateFallowReachabilityOwnerShape(file);
      return;
    case "fallow-static-summary":
      validateSchemaSync(
        fallowStaticSummarySchemaID,
        readShapeFile(file, file),
      );
      return;
    case "agent-finalize-summary":
      assertSchema(validateAgentFinalizeSummary, readShapeFile(file, file),
      );
      return;
    case "test-support-inventory":
      validateTestSupportInventoryShape(file, root);
      return;
    case "projection-provider-manifest":
      validateProjectionProviderManifestShape(file);
      return;
    case "graph-projection-conformance-matrix":
      validateGraphProjectionConformanceMatrixShape(file);
      return;
    case "network-flow-fixture-manifest":
      validateNetworkFlowFixtureManifestShape(file);
      return;
    case "network-flow-contract-index":
      validateNetworkFlowContractIndexShape(file, root);
      return;
    case "network-flow-timezone-provenance":
      validateNetworkFlowTimezoneRulesetProvenanceShape(file);
      return;
    case "migration-history":
      validateMigrationHistoryManifestShape(file);
      return;
    case "schema-object-ownership":
      validateSchemaObjectOwnershipManifestShape(file);
      return;
    default:
      throw new Error(`unknown json shape kind ${kind}`);
  }
}

function validateSourceFacts(root, context) {
  generateLayout(root, { check: true });
  context.validate(validateStaticConfiguration);
  validateSchemaAttachmentPolicy(root);
  validateHarnessHelperOwnership(root);
  const testCatalog = context.catalog();
  validateTestCatalogImportBoundary(root);
  validateExecutableInputPolicy(root);
  validateSchemaIdentifierLiterals(root);
  validateSecurityThreatModel(
    readShapeFile(repoFile(root, "contracts/security/threat-model.v1.json")),
    testCatalog,
  );
  const visualFixtureRegistry = readShapeFile(
    repoFile(root, "tools/frontend_visual_fixture_registry.json"),
  );
  assertSchema(validateFrontendVisualFixtureRegistry, visualFixtureRegistry,
  );
  validateTimelineRecipe(readShapeFile(repoFile(root, "tools/harness/fixtures/timeline-investigation/recipe.json")), readShapeFile(repoFile(root, "tools/harness/fixtures/timeline-investigation/expectations.json")));
  const normalization = readShapeFile(repoFile(root, "tools/frontend_visual_normalization.json"));
  assertSchema(validateFrontendVisualNormalization, normalization);
  if (JSON.stringify(Object.keys(normalization.captures).sort()) !== JSON.stringify(Object.keys(normalization.bindings).sort())) throw new Error("normalization capture bindings mismatch");
  const goldenPaths = new Set(readShapeFile(repoFile(root, "tools/frontend_visual_golden_manifest.json")).goldens.map((golden) => golden.path));
  const boundIds = new Set();
  for (const [capture, binding] of Object.entries(normalization.bindings)) {
    if (!goldenPaths.has(binding.golden_path) || boundIds.has(binding.capture_id)) throw new Error(`invalid normalization binding ${capture}`);
    boundIds.add(binding.capture_id);
    const rules = normalization.captures[capture];
    if (new Set(rules.map((rule) => rule.id)).size !== rules.length || new Set(rules.map((rule) => rule.target)).size !== rules.length) throw new Error(`duplicate normalization rule ${capture}`);
  }
  const timelineProfiles = readShapeFile(repoFile(root, "tools/frontend_visual_timeline_profiles.json"));
  assertSchema(validateFrontendVisualTimelineProfiles, timelineProfiles);
  for (const [capture, profile] of Object.entries(timelineProfiles.captures)) {
    const binding = normalization.bindings[capture];
    if (!binding || binding.capture_id !== profile.capture_id || binding.golden_path !== profile.golden_path)
      throw new Error(`invalid Timeline capture binding ${capture}`);
  }
  const visualRendererProfile = readShapeFile(
    repoFile(root, "tools/frontend_visual_renderer_profile.json"),
  );
  assertSchema(validateFrontendVisualRendererProfile,
    visualRendererProfile,
  );
  const visualGoldenManifest = readShapeFile(
    repoFile(root, "tools/frontend_visual_golden_manifest.json"),
  );
  assertSchema(validateFrontendVisualGoldenManifestSchema,
    visualGoldenManifest,
  );
  const visualGoldenManifestErrors = validateFrontendVisualGoldenManifest(
    visualGoldenManifest,
    { root },
  );
  if (visualGoldenManifestErrors.length > 0) {
    throw new Error(visualGoldenManifestErrors.join("; "));
  }
  const fixtureIDs = new Set();
  const designFixtureCounts = new Map(
    frontendVisualDesignContractIDs.map((designContractID) => [
      designContractID,
      0,
    ]),
  );
  for (const fixture of visualFixtureRegistry.fixtures) {
    if (fixtureIDs.has(fixture.fixture_id)) {
      throw new Error(
        `frontend visual fixture registry duplicates fixture_id ${fixture.fixture_id}`,
      );
    }
    fixtureIDs.add(fixture.fixture_id);
    if (JSON.stringify(Object.keys(fixture.capture_profiles).sort()) !== JSON.stringify([...fixture.golden_artifacts].sort())) {
      throw new Error(`visual fixture ${fixture.fixture_id} must declare exactly one profile per golden`);
    }
    for (const artifact of fixture.golden_artifacts) {
      if (!goldenPaths.has(artifact)) throw new Error(`visual fixture ${fixture.fixture_id} golden ${artifact} is not in the golden manifest`);
    }
    for (const profile of Object.values(fixture.capture_profiles)) {
      if ((profile.surface_kind === "application_shell") !== (profile.density_id === null)) {
        throw new Error(`visual fixture ${fixture.fixture_id} has invalid density applicability`);
      }
    }

    if (fixture.design_contract_id !== undefined) {
      designFixtureCounts.set(
        fixture.design_contract_id,
        (designFixtureCounts.get(fixture.design_contract_id) ?? 0) + 1,
      );
    }
    for (const rowID of fixture.catalog_row_ids) {
      const row = testCatalog.rowByID.get(rowID);
      if (row?.runner !== "playwright" || row.evidence_class !== "visual") {
        throw new Error(
          `visual fixture ${fixture.fixture_id} references non-visual catalog row ${rowID}`,
        );
      }
    }
  }
  for (const designContractID of frontendVisualDesignContractIDs) {
    const count = designFixtureCounts.get(designContractID) ?? 0;
    if (count !== 1) {
      throw new Error(
        `frontend visual fixture registry must project ${designContractID} exactly once; found ${count}`,
      );
    }
  }

  validateExecutionTopologyShape(
    repoFile(root, "tools/execution_topology_manifest.json"),
  );
  const instrumentationDefinitions = readShapeFile(repoFile(root, "tools/harness_instrumentation_definitions.json"));
  assertSchema(validateHarnessInstrumentationDefinitions, instrumentationDefinitions);
  renderInstrumentationDefinitions(instrumentationDefinitions, validateHarnessInstrumentationDefs.schemaID);
  validateTaskSurfaceOwnerShape(repoFile(root, "tools/task_surface_owner.json"));
  loadExecutionTopology({
    root,
    manifestPath: repoFile(root, "tools/execution_topology_manifest.json"),
  });
  quickCheckRenderIndex({
    topology: repoFile(root, "tools/execution_topology_manifest.json"),
  });

  validateTaskSurfaceShape(repoFile(root, "tools/task_surface_manifest.json"));
  loadTaskSurfaceManifest(repoFile(root, "tools/task_surface_manifest.json"));
  validateSchedulerManifestShape(
    repoFile(root, "tools/scheduler_manifest.json"),
  );
  validateBrowserBatchShape(
    repoFile(root, "tools/browser_e2e_batch_manifest.json"),
  );
  loadBrowserBatchManifest(
    repoFile(root, "tools/browser_e2e_batch_manifest.json"),
  );

  validateGeneratedArtifactPolicyShape(
    repoFile(root, "tools/generated_artifact_policy.json"),
  );
  validateFallowReachabilityOwnerShape(
    repoFile(root, "tools/fallow/reachability_owner.json"),
  );
  validateContractFamilyRegistryShape(repoFile(root, "contracts/index.json"));
  validateFrontendImportBoundariesShape(
    repoFile(root, "tools/frontend_import_boundaries.json"),
  );
  validateSchedulerResourceRegistryShape(
    repoFile(root, "tools/scheduler_resource_registry.json"),
  );
  loadSchedulerResourceRegistry(
    repoFile(root, "tools/scheduler_resource_registry.json"),
  );
  validateBootstrapAdminShape(
    repoFile(root, "configs/dev/bootstrap-admin.json"),
  );
  validateTestSupportInventoryShape(
    repoFile(root, "tools/test_support_inventory.json"),
    root,
  );
  validateProjectionProviderManifestShape(
    repoFile(root, "contracts/projection-providers/index.json"),
  );
  validateNetworkFlowContractIndexShape(
    repoFile(root, "contracts/network-flow/index.json"),
    root,
  );
  validateNetworkFlowFixtureManifests(root);
  validateNetworkFlowTimezoneRulesetProvenanceShape(
    repoFile(root, "contracts/network-flow/timezone/tzdb-2026c.provenance.json"),
  );
  validateMigrationHistory(root);
  validateMigrationHistoryEvidenceContracts(root);
  validateSchemaObjectOwnership(root);
}

// The project-local STRIDE threat model (Core 04 §4.4, AC-048) maps each
// threat to controls and verification hooks. A hook names an active catalog
// row, and optionally tests or titles that row selects. An explicit_only row
// runs only on request, so a mitigated entry needs at least one hook on a row
// that an aggregate selects.
export function validateSecurityThreatModel(model, testCatalog) {
  assertSchema(validateSecurityThreatModelSchema, model);
  const boundaries = new Set();
  for (const boundary of model.boundaries) {
    if (boundaries.has(boundary.boundary_id)) {
      throw new Error(`threat model duplicates boundary ${boundary.boundary_id}`);
    }
    boundaries.add(boundary.boundary_id);
  }
  const entries = new Set();
  const covered = new Set();
  for (const entry of model.entries) {
    const label = `threat model entry ${entry.entry_id}`;
    if (entries.has(entry.entry_id)) throw new Error(`${label} is duplicated`);
    entries.add(entry.entry_id);
    if (!boundaries.has(entry.boundary_id) || !entry.entry_id.startsWith(`${entry.boundary_id}-`)) {
      throw new Error(`${label} does not belong to boundary ${entry.boundary_id}`);
    }
    covered.add(entry.boundary_id);
    let gated = false;
    for (const hook of entry.verification_hooks) {
      const row = testCatalog.rowByID.get(hook.row_id);
      if (row?.status !== "active") {
        throw new Error(`${label} names ${hook.row_id}, which is not an active catalog row`);
      }
      gated ||= row.aggregate_placement !== "explicit_only";
      const selected = new Set(row.runner === "go" ? row.selector.tests : (row.selector.titles ?? []));
      for (const name of hook.tests ?? []) {
        if (!selected.has(name)) throw new Error(`${label} names ${name}, which row ${hook.row_id} does not select`);
      }
    }
    if (entry.status === "mitigated" && !gated) {
      throw new Error(`${label} is mitigated, but every hook names an explicit_only row`);
    }
  }
  for (const boundary of boundaries) {
    if (!covered.has(boundary)) throw new Error(`threat model boundary ${boundary} has no entries`);
  }
  for (const scope of model.scope_coverage) {
    for (const entryID of scope.entry_ids) {
      if (!entries.has(entryID)) throw new Error(`threat model scope "${scope.scope}" names unknown entry ${entryID}`);
    }
  }
}

export function validateSourceShapes(context) {
  return context.validate(validateSourceFacts);
}

function main() {
  const options = parseArgs(process.argv.slice(2));
  if (options.kind) {
    validateKind(options.kind, options.file, options.root);
    console.log(`json shape check passed: ${options.kind}`);
    return;
  }
  validateSourceShapes(createValidatedContext(options.root));
  console.log("json shape check passed");
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main();
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    console.error(`json shape check failed: ${message}`);
    process.exitCode = 1;
  }
}
