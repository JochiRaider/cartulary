import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { pathToFileURL } from "node:url";
import { validateContractFamilyRegistryShape } from "../check-json-shapes.mjs";
import { validateSchemaSync } from "../../contract/index.mjs";
// Run directly, this test launches tools as a user would, so it clears the
// unit's run context and presentation inputs. An aggregator that imports it
// keeps its own environment.
if (process.argv[1] === import.meta.filename) await import("../../test-support/standalone-environment.mjs");
const root = path.resolve(import.meta.dirname, "../../../..");
export function registerJSONShapeTests() {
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

  test("current structured harness inputs have exact schema identities and valid shapes", () => {
    for (const [file, schemaID] of [
      ["tools/execution_topology_manifest.json", "cartulary.execution_topology.v17"],
      ["tools/scheduler_manifest.json", "cartulary.scheduler_manifest.v3"],
      ["tools/browser_e2e_batch_manifest.json", "cartulary.browser_e2e_batch_manifest.v16"],
      ["tools/harness_work_graph_owner.json", "cartulary.harness_work_graph_owner.v15"],
      ["tools/harness_producers.json", "cartulary.harness_producers.v1"],
      ["tools/harness_cache_probes.json", "cartulary.harness_cache_probes.v1"],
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
