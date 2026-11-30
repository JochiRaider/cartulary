import { readFileSync } from "node:fs";
import path from "node:path";
import { prepareBoundaryPolicy, evaluateBoundaryPolicy as evaluateParsedPolicy } from "../backend-module-boundary-check.mjs";
import { inspectGoImports, inspectGoSQL } from "../go-import-inspection.mjs";
import { repository } from "./fixtures.mjs";
import validateBackendModuleBoundaries from "../../contract/generated/schema-validators/validateCartularyBackendModuleBoundaries.cjs";

export function emptyPolicy(overrides = {}) {
  return {
    sql_forwarding_capabilities: [],sql_control_capabilities: [],
    schema_id: validateBackendModuleBoundaries.schemaID, scan_roots: [], scan_excludes: [], exact_file_sets: [],
    migration_source_boundary: { scan_roots: [], restricted_imports: [], forbidden_declarations: [], exact_calls: [] },
    owner_port_only_imports: [], raw_ndjson_targets: [], forbidden_route_dependencies: [], forbidden_go_imports: [],
    go_import_allowlists: [], source_table_access: [], forbidden_source_mappings: [], sql_table_allowlists: [],
    sql_table_access: [], forbidden_go_calls: [], command_root_shape: { root: "cmd", allowed_go_files: [] },
    forbidden_source_tokens: [], forbidden_test_build_tokens: [],
    generated_root_writes: { scan_roots: [], generated_roots: [], write_symbols: [], allowed_paths: [] },
    ...overrides,
  };
}

export function repositoryPolicyInput() {
  return JSON.parse(readFileSync(path.join(repository, "tools/backend_module_boundaries.json"), "utf8"));
}

export function repositoryPolicy() {
  return prepareBoundaryPolicy(repositoryPolicyInput());
}

export function inspect(files, overrides, inputs = {}) {
  return evaluateBoundaryPolicy({ ...prepareBoundaryPolicy(emptyPolicy()), ...overrides }, { files, ...inputs }).violations;
}

// Fixtures exercise the same batch adapter; only policy evaluation is pure.
export function evaluateBoundaryPolicy(policy, inputs = {}) {
  const needsImports = [policy.ownerPortOnlyImports, policy.forbiddenRouteDependencies,
    policy.forbiddenGoImports, policy.goImportAllowlists, policy.migrationSourceBoundary.restrictedImports].some((rules) => rules.length > 0);
  return evaluateParsedPolicy(policy, {
sqlByPath: (policy.sourceTableAccess.length || policy.sqlTableAllowlists.length || policy.sqlTableAccess.length || policy.sqlForwardingCapabilities.length || inputs.completeSourceSet || inputs.sqlAdditionalFiles?.length) ? inspectGoSQL([[...(inputs.files??[]),...(inputs.testSupportFiles??[]),...(inputs.sqlAdditionalFiles??[])].filter(file=>!file.relative.endsWith("_test.go"))]) : new Map(), ...inputs,
    importsByPath: needsImports ? inspectGoImports([inputs.files ?? [], inputs.migrationBoundaryFiles ?? []]) : new Map(),
  });
}
