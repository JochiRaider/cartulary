import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { pathToFileURL } from "node:url";
import { validateContractFamilyRegistryShape, validateSecurityThreatModel } from "../check-json-shapes.mjs";
import validateSecurityThreatModelSchema from "../../contract/generated/schema-validators/validateCartularySecurityThreatModel.cjs";
import validateHarnessRunManifestSchema from "../../contract/generated/schema-validators/validateCartularyHarnessRunManifest.cjs";
import { findHandBuiltDocuments, findSchemaIdentifierLiterals, findValidationStyleViolations, findVitestBoundaryViolations } from "../schema-identifier-literals.mjs";
import { registeredFamilies, validatorFilename, versionedValidatorFilename } from "../schema-validator-compiler.mjs";
import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import validateBrowserE2eBatchManifest from "../../contract/generated/schema-validators/validateCartularyBrowserE2eBatchManifest.cjs";
import validateExecutionTopology from "../../contract/generated/schema-validators/validateCartularyExecutionTopology.cjs";
import validateHarnessCacheProbes from "../../contract/generated/schema-validators/validateCartularyHarnessCacheProbes.cjs";
import validateHarnessProducers from "../../contract/generated/schema-validators/validateCartularyHarnessProducers.cjs";
import validateHarnessWorkGraphOwner from "../../contract/generated/schema-validators/validateCartularyHarnessWorkGraphOwner.cjs";
import validateSchedulerManifest from "../../contract/generated/schema-validators/validateCartularySchedulerManifest.cjs";
// Run directly, this test launches tools as a user would, so it clears the
// unit's run context and presentation inputs. An aggregator that imports it
// keeps its own environment.
if (process.argv[1] === import.meta.filename) await import("../../test-support/standalone-environment.mjs");
const root = path.resolve(import.meta.dirname, "../../../..");
export function registerJSONShapeTests() {
  test("schema families: one version of each family, and generated names without versions", () => {
    const { families, packages } = registeredFamilies(JSON.parse(readFileSync(path.join(root, "tools/harness_schema_attachments.json"), "utf8")).attachments);
    assert.equal(families.get("cartulary.harness_run_manifest"), validateHarnessRunManifestSchema.schemaID);
    assert.equal(packages.get("harnessrunmanifest"), validateHarnessRunManifestSchema.schemaID);
    assert.equal(validatorFilename("cartulary.example_report.v4"), "validateCartularyExampleReport.cjs");
    assert.equal(versionedValidatorFilename("cartulary.example_report.v4"), "validateCartularyExampleReportV4.cjs");
    assert.throws(() => registeredFamilies([{ schema_id: "cartulary.example.v1" }, { schema_id: "cartulary.example.v2" }]), /registered as cartulary\.example\.v1 and cartulary\.example\.v2/u);
    assert.throws(() => registeredFamilies([{ schema_id: "cartulary.a_b.v1" }, { schema_id: "cartulary.ab.v1" }]), /share the Go package ab/u);
  });
  test("schema identifier literals: harness code names a registered schema through generated names", () => {
    assert.deepEqual(findSchemaIdentifierLiterals(root), [], "the repository's harness code writes no registered schema ID as a string");
    const fixture = mkdtempSync(path.join(os.tmpdir(), "cartulary-schema-literals-"));
    try {
      const write = (relative, content) => {
        mkdirSync(path.dirname(path.join(fixture, relative)), { recursive: true });
        writeFileSync(path.join(fixture, relative), content);
      };
      write("tools/harness_schema_attachments.json", JSON.stringify({ attachments: [{ schema_id: "cartulary.example_report.v2" }] }));
      write("tools/generated_artifact_policy.json", JSON.stringify({ generated_roots: [{ path: "tools/generated" }], generated_files: ["tools/made.go"] }));
      write("tools/a.go", 'package a\n// cartulary.example_report.v2 in a comment\nconst id = "cartulary.example_report.v2"\nvar raw = `{"schema_id":"cartulary.example_report.v2"}`\nvar other = "cartulary.example_report.v1"\n');
      write("tools/b.mjs", 'const pattern = /cartulary.example_report.v2/u;\n// "cartulary.example_report.v2"\nexport const path = `tools/schemas/cartulary.example_report.v2.schema.json`;\nexport const id = \'cartulary.example_report.v2\';\n');
      write("tools/c.ts", "export const ok = validate.schemaID;\n");
      write("tools/generated/d.mjs", 'export const id = "cartulary.example_report.v2";\n');
      write("tools/made.go", 'package a\nconst id = "cartulary.example_report.v2"\n');
      write("tools/nested/go.mod", "module example.com/nested\n");
      write("tools/nested/e.go", 'package nested\nconst id = "cartulary.example_report.v2"\n');
      // Shell has no tokens to tell apart: an ID anywhere in a script is
      // refused, and the script asks cartulary_schema_id instead.
      write("tools/f.sh", '#!/usr/bin/env bash\n# cartulary.example_report.v2 in a comment\nid="$(cartulary_schema_id example_report)"\nprintf \'{"schema_id":"cartulary.example_report.v2"}\'\n');
      write("tools/g.sh", 'id="$(cartulary_schema_id example_report)"\n');
      const files = ["tools/a.go", "tools/b.mjs", "tools/c.ts", "tools/generated/d.mjs", "tools/made.go", "tools/nested/go.mod", "tools/nested/e.go", "tools/f.sh", "tools/g.sh"];
      assert.deepEqual(findSchemaIdentifierLiterals(fixture, { files }), [
        "tools/a.go:3 cartulary.example_report.v2", "tools/a.go:4 cartulary.example_report.v2",
        "tools/b.mjs:3 cartulary.example_report.v2", "tools/b.mjs:4 cartulary.example_report.v2",
        "tools/f.sh:2 cartulary.example_report.v2", "tools/f.sh:4 cartulary.example_report.v2",
      ]);
      // One validation style: no facade, and no registry call on an
      // imported validator's own schemaID; a document's own schema_id is data.
      write("tools/harness/x/style.mjs", [
        'import { parseStrictJSON } from "../contract/index.mjs";',
        'import validateReport from "../contract/generated/schema-validators/validateCartularyExampleReport.cjs";',
        'import { validateSchemaSync } from "../contract/schema-registry.mjs";',
        "const reportID = validateReport.schemaID;",
        "export function check(document, value) {",
        "  validateSchemaSync(validateReport.schemaID, value);",
        "  validateSchemaSync(reportID, value);",
        "  validateSchemaSync(document.schema_id, document);",
        "}",
      ].join("\n"));
      assert.deepEqual(findValidationStyleViolations(fixture, { files: ["tools/harness/x/style.mjs"] }), [
        "tools/harness/x/style.mjs:1 imports the deleted contract facade; import the module that defines the name",
        "tools/harness/x/style.mjs:6 validates by ID with validateReport's own schemaID; call assertSchema(validateReport, value)",
        "tools/harness/x/style.mjs:7 validates by ID with validateReport's own schemaID; call assertSchema(validateReport, value)",
      ]);
      // A helper that validates by ID hides the registry call from its
      // caller, so a validator's own schemaID may not be passed to one: not
      // by position, not as a property of a destructured parameter, and not
      // through a wrapper that passes the parameter on. An ID read from a
      // document or a policy may, and a helper that takes the validator is
      // the form a known schema uses.
      const report = 'import validateReport from "../contract/generated/schema-validators/validateCartularyExampleReport.cjs";';
      write("tools/harness/x/by-id.mjs", [
        'import { validateSchemaSync } from "../contract/schema-registry.mjs";',
        'import { assertSchema } from "../contract/schema-validation.mjs";',
        "export function readByID(file, schemaID) {",
        "  const value = load(file);",
        "  validateSchemaSync(schemaID, value);",
        "  return value;",
        "}",
        "export const collect = ({ files, reportSchemaID }) => files.map((file) => readByID(file, reportSchemaID));",
        "export function readKnown(file, validate) {",
        "  const value = load(file);",
        "  assertSchema(validate, value);",
        "  return value;",
        "}",
      ].join("\n"));
      write("tools/harness/x/wrapper.mjs", [
        'import { readByID } from "./by-id.mjs";',
        "export const readReferenced = (root, reference, id) => readByID(`${root}/${reference.path}`, id);",
      ].join("\n"));
      write("tools/harness/x/forwarding.mjs", [
        report,
        'import { collect, readByID, readKnown } from "./by-id.mjs";',
        "const reportID = validateReport.schemaID;",
        "export function load(policy, document) {",
        '  readByID("a.json", validateReport.schemaID);',
        '  readByID("a.json", reportID);',
        '  collect({ files: ["a.json"], reportSchemaID: validateReport.schemaID });',
        '  readByID("b.json", policy.report_schema_id);',
        '  readByID("c.json", document.schema_id);',
        '  collect({ files: ["b.json"], reportSchemaID: policy.report_schema_id });',
        '  readKnown("a.json", validateReport);',
        "}",
      ].join("\n"));
      write("tools/harness/x/chain.mjs", [
        report,
        'import { readReferenced } from "./wrapper.mjs";',
        "export const known = (root, reference) => readReferenced(root, reference, validateReport.schemaID);",
        "export const referenced = (root, reference) => readReferenced(root, reference, reference.schema_id);",
      ].join("\n"));
      // A script's own function of a name is the one it calls.
      write("tools/harness/x/own.mjs", [
        report,
        "const readByID = (file, id) => lookup(file, id);",
        'export const found = readByID("a.json", validateReport.schemaID);',
      ].join("\n"));
      assert.deepEqual(findValidationStyleViolations(fixture, { files: ["tools/harness/x/by-id.mjs", "tools/harness/x/chain.mjs",
        "tools/harness/x/forwarding.mjs", "tools/harness/x/own.mjs", "tools/harness/x/wrapper.mjs"] }), [
        "tools/harness/x/chain.mjs:3 passes validateReport's own schemaID to readReferenced, which validates by ID; pass validateReport and call assertSchema(validateReport, value)",
        "tools/harness/x/forwarding.mjs:5 passes validateReport's own schemaID to readByID, which validates by ID; pass validateReport and call assertSchema(validateReport, value)",
        "tools/harness/x/forwarding.mjs:6 passes validateReport's own schemaID to readByID, which validates by ID; pass validateReport and call assertSchema(validateReport, value)",
        "tools/harness/x/forwarding.mjs:7 passes validateReport's own schemaID to collect, which validates by ID; pass validateReport and call assertSchema(validateReport, value)",
      ]);
      assert.deepEqual(findValidationStyleViolations(root), [], "the repository's harness code keeps one validation style");
      // Vitest is reached through its adapter alone (G128): its Node API and
      // worker interface are named there and nowhere else; a path into
      // Vitest's test API, as a fixture test file imports it, is not.
      write("tools/harness/x/runner.mjs", [
        'const node = await import(require.resolve("vitest/node"));',
        "// vitest/worker in a comment names nothing",
        'const api = "apps/web/node_modules/vitest/dist/index.js";',
        'const worker = "vitest/worker";',
      ].join("\n"));
      write("tools/harness/execution/vitest/adapter.mjs", 'const node = await import(require.resolve("vitest/node"));\n');
      assert.deepEqual(findVitestBoundaryViolations(fixture, { files: ["tools/harness/x/runner.mjs", "tools/harness/execution/vitest/adapter.mjs"] }), [
        "tools/harness/x/runner.mjs:1 vitest/node", "tools/harness/x/runner.mjs:4 vitest/worker",
      ]);
      assert.deepEqual(findVitestBoundaryViolations(root), [], "the repository reaches Vitest through its adapter alone");
      // One builder per document family (G131): a family's documents are
      // written by hand in one test module at most; a production writer, a
      // literal whose schema_id is data, and two literals in one module are
      // not findings.
      const other = 'import validateOther from "../contract/generated/schema-validators/validateCartularyExampleOther.cjs";';
      write("tools/harness/x/tests/test-one.mjs", [report, other,
        "export const a = { schema_id: validateReport.schemaID, rows: [] };",
        "export const b = { nested: { schema_id: validateReport.schemaID } };",
        "export const c = { schema_id: validateOther.schemaID };"].join("\n"));
      write("tools/harness/x/tests/test-two.mjs", [report, "export const d = { ...base, schema_id: validateReport.schemaID };",
        "export const e = { schema_id: document.schema_id };"].join("\n"));
      write("tools/harness/test-support/x-documents.mjs", [report, "export const f = () => ({ schema_id: validateReport.schemaID });"].join("\n"));
      write("tools/harness/x/writer.mjs", [report, "export const g = { schema_id: validateReport.schemaID };"].join("\n"));
      // A builder module's document(validateX) builds family X.
      write("tools/harness/test-support/y-documents.mjs", [other, "const document = (validator) => () => ({ schema_id: validator.schemaID });",
        "export const exampleOther = document(validateOther);"].join("\n"));
      assert.deepEqual(findHandBuiltDocuments(fixture, { files: ["tools/harness/x/tests/test-one.mjs", "tools/harness/x/tests/test-two.mjs",
        "tools/harness/test-support/x-documents.mjs", "tools/harness/test-support/y-documents.mjs", "tools/harness/x/writer.mjs"] }), [
        "ExampleOther: tools/harness/test-support/y-documents.mjs, tools/harness/x/tests/test-one.mjs",
        "ExampleReport: tools/harness/test-support/x-documents.mjs, tools/harness/x/tests/test-one.mjs, tools/harness/x/tests/test-two.mjs",
      ]);
      assert.deepEqual(findHandBuiltDocuments(root), [], "each document family is built by hand in one test module at most");
    } finally {
      rmSync(fixture, { recursive: true, force: true });
    }
  });
  test("public_timezone_projection_boundary: packaged timezone projection excludes backend-only artifacts", () => {
    validateContractFamilyRegistryShape("contracts/index.json");
    const scratch = mkdtempSync(path.join(os.tmpdir(), "cartulary-projection-boundary-"));
    try {
      const registry = JSON.parse(readFileSync(path.join(root, "contracts/index.json"), "utf8"));
      const timezoneProjection = registry.families.find((family) => family.family_id === "string-contracts").typescript_projections[0];
      assert.equal(timezoneProjection.artifact_path, "contracts/string-contracts/timezone_name_registry.v1.json");
      for (const [familyID, artifactPath, expected] of [
        ["string-contracts", "contracts/string-contracts/timezone_name_registry_provenance.v1.json", "permits only the public timezone-name registry"],
        ["string-contracts", "contracts/string-contracts/index.json", "permits only the public timezone-name registry"],
        ["parties", "contracts/parties/index.json", "must stay empty for protected backend-only inputs"],
      ]) {
        const candidate = structuredClone(registry);
        const family = candidate.families.find((entry) => entry.family_id === familyID);
        family.typescript_projections = [{ ...timezoneProjection, artifact_path: artifactPath }];
        const fixture = path.join(scratch, `${familyID}-${path.basename(artifactPath)}`);
        writeFileSync(fixture, JSON.stringify(candidate));
        assert.throws(() => validateContractFamilyRegistryShape(fixture), new RegExp(expected, "u"));
        // Keep one real CLI witness for option parsing and native rejection.
        if (familyID !== "parties")
          continue;
        const rejected = spawnSync(process.execPath, ["tools/harness/generated-artifacts/check-json-shapes.mjs", "--kind", "contract-family-registry", "--file", fixture], { cwd: root, encoding: "utf8" });
        assert.notEqual(rejected.status, 0);
        assert.ok(rejected.stderr.includes(expected), rejected.stderr || rejected.stdout);
      }
    }
    finally {
      rmSync(scratch, { recursive: true, force: true });
    }
  });

  test("security threat model: hooks name active catalog rows and the tests those rows select", () => {
    const row = { row_id: "harness.example.unit.threat_hook_0123456789", status: "active", runner: "go", aggregate_placement: "standard", selector: { package: "./internal/example", tests: ["TestControl"] } };
    const shell = { row_id: "harness.example.behavior.operation", status: "active", runner: "shell", aggregate_placement: "full", selector: { operation_id: "harness.example" } };
    const manual = { row_id: "harness.example.behavior.manual", status: "active", runner: "shell", aggregate_placement: "explicit_only", selector: { operation_id: "harness.example.manual" } };
    const catalog = { rowByID: new Map([[row.row_id, row], [shell.row_id, shell], [manual.row_id, manual]]) };
    const model = (entry = {}) => ({
      schema_id: validateSecurityThreatModelSchema.schemaID,
      reviewed_on: "2026-12-08",
      boundaries: [{ boundary_id: "B01", name: "Client edge", crossing: "Requests" }],
      entries: [{ entry_id: "B01-S1", boundary_id: "B01", stride: ["spoofing"], threat: "Session theft", controls: ["Opaque sessions"], verification_hooks: [{ row_id: row.row_id, tests: ["TestControl"] }], status: "mitigated", ...entry }],
      scope_coverage: [{ scope: "Analyst sessions", entry_ids: ["B01-S1"] }],
    });
    validateSecurityThreatModel(model(), catalog);
    validateSecurityThreatModel(model({ verification_hooks: [{ row_id: shell.row_id }] }), catalog);
    validateSecurityThreatModel(model({ status: "gap", severity: "low", controls: [], verification_hooks: [] }), catalog);
    assert.throws(() => validateSecurityThreatModel(model({ verification_hooks: [{ row_id: "harness.example.unit.absent_0123456789" }] }), catalog), /not an active catalog row/u);
    assert.throws(() => validateSecurityThreatModel(model({ verification_hooks: [{ row_id: row.row_id, tests: ["TestOther"] }] }), catalog), /does not select/u);
    assert.throws(() => validateSecurityThreatModel(model({ verification_hooks: [{ row_id: shell.row_id, tests: ["TestControl"] }] }), catalog), /does not select/u);
    // A mitigated entry needs a hook on a row that an aggregate selects.
    validateSecurityThreatModel(model({ verification_hooks: [{ row_id: manual.row_id }, { row_id: row.row_id }] }), catalog);
    validateSecurityThreatModel(model({ status: "partial", severity: "low", verification_hooks: [{ row_id: manual.row_id }] }), catalog);
    assert.throws(() => validateSecurityThreatModel(model({ verification_hooks: [{ row_id: manual.row_id }] }), catalog), /every hook names an explicit_only row/u);
    // The schema decides these: a mitigated entry needs a hook and has no
    // severity, an open entry needs one, and an accepted entry names the
    // requirement that accepts it.
    assert.throws(() => validateSecurityThreatModel(model({ verification_hooks: [] }), catalog), /verification_hooks must NOT have fewer than 1 items/u);
    assert.throws(() => validateSecurityThreatModel(model({ status: "gap", controls: [], verification_hooks: [] }), catalog), /must have required property 'severity'/u);
    assert.throws(() => validateSecurityThreatModel(model({ severity: "high" }), catalog), /validation failed:\s+\/entries\/0 must NOT be valid/u);
    assert.throws(() => validateSecurityThreatModel(model({ status: "accepted" }), catalog), /must have required property 'requirement_refs'/u);
    assert.throws(() => validateSecurityThreatModel(model({ boundary_id: "B02" }), catalog), /does not belong/u);
    assert.throws(() => validateSecurityThreatModel({ ...model(), scope_coverage: [{ scope: "Sessions", entry_ids: ["B01-S2"] }] }, catalog), /unknown entry B01-S2/u);
  });

  test("current structured harness inputs have exact schema identities and valid shapes", () => {
    for (const [file, schemaID] of [
      ["tools/execution_topology_manifest.json", validateExecutionTopology.schemaID],
      ["tools/scheduler_manifest.json", validateSchedulerManifest.schemaID],
      ["tools/browser_e2e_batch_manifest.json", validateBrowserE2eBatchManifest.schemaID],
      ["tools/harness_work_graph_owner.json", validateHarnessWorkGraphOwner.schemaID],
      ["tools/harness_producers.json", validateHarnessProducers.schemaID],
      ["tools/harness_cache_probes.json", validateHarnessCacheProbes.schemaID],
    ]) {
      const value = JSON.parse(readFileSync(path.join(root, file), "utf8"));
      assert.equal(value.schema_id, schemaID);
      validateSchemaSync(schemaID, value);
    }
  });

  test("retired schema attachments are not admitted as current inputs", () => {
    const attachments = JSON.parse(readFileSync(path.join(root, "tools/harness_schema_attachments.json"), "utf8"));
    for (const retired of [
      "cartulary.test_family_manifest.v9", "cartulary.postgres_fixture_policy_registry.v2",
      "cartulary.task_guide_summary.v4", "cartulary.task_guide_summary.v6", "cartulary.performance_evidence_inspector_contract.v1", "cartulary.performance_evidence_verification_contract.v1", "cartulary.harness_target_plan.v5",
      "cartulary.harness_work_graph_owner.v4", "cartulary.execution_topology.v13",
      "cartulary.harness_runtime_plan.v5", "cartulary.harness_renderer_event.v1",
      "cartulary.scheduler_resource_registry.v6",
      "cartulary.scheduler_resource_registry.v7",
      "cartulary.scheduler_resource_registry.v8",
      "cartulary.test_family_manifest.v2",
      "cartulary.execution_topology.v5",
      "cartulary.execution_topology.v8",
      "cartulary.scheduler_manifest.v2",
      "cartulary.harness_work_graph_owner.v8",
      "cartulary.harness_work_graph_owner.v9",
      "cartulary.harness_work_graph_owner.v10",
      "cartulary.harness_work_graph_owner.v11",
      "cartulary.harness_work_graph_owner.v14",
      "cartulary.harness_run_manifest.v3",
      "cartulary.harness_cache_registry.v2",
      "cartulary.harness_cache_registry.v4",
      "cartulary.harness_estimate_audit.v1",
      "cartulary.test_family_manifest.v13",
      "cartulary.postgres_fixture_policy_registry.v6",
      "cartulary.harness_host_admission_record.v2",
      "cartulary.harness_resident_allocation.v1",
      "cartulary.harness_execution_index.v5",
      "cartulary.harness_critical_path.v3",
      "cartulary.harness_runtime_plan.v6",
      "cartulary.test_services.local_session.v3",
    ]) {
      assert.equal(attachments.attachments.some((entry) => entry.schema_id === retired), false, `${retired} must be rejected as current input`);
      assert.throws(() => validateSchemaSync(retired, { schema_id: retired }), { message: `unregistered schema attachment ${retired}` });
    }
  });
}

if (process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href) {
  registerJSONShapeTests();
}
