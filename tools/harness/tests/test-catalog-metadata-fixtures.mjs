import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import { syncBuiltinESMExports } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { executableInputPathspec, goRunnerBuildContext, isDocumentationOnlyPath, loadTestCatalog, playwrightSelection, restrictedExecutableInputRoots, validateExecutableInputPolicy } from "../test-catalog/index.mjs";
import { classifyRepositoryPath } from "../contract/documentation-paths.mjs";
import { createContractTestContext } from "./contract-test-context.mjs";
import { readCatalogRoutes, validateCatalogRoutes } from "../test-catalog/catalog-routes.mjs";
import { loadCatalogMetadata, sourceExclusionPolicy } from "../test-support/owner-fixtures.mjs";
import { createScratch } from "../test-support/scratch.mjs";
import validateInputPolicy from "../contract/generated/schema-validators/validateCartularyExecutableInputPolicy.cjs";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");

test("metadata admission rejects linked files and ancestors before reading through them", (t) => {
  const fixture = createScratch(t, "catalog-metadata-boundary-");
  const outside = createScratch(t, "catalog-metadata-external-");
  const read = fs.readFileSync;
  const inputs = new Set();
  let catalog;
  fs.readFileSync = (file, ...args) => {
    if (typeof file === "string" && file.startsWith(`${root}/`) && file.endsWith(".json")) inputs.add(file);
    return read(file, ...args);
  };
  syncBuiltinESMExports();
  try { catalog = loadCatalogMetadata(root); }
  finally { fs.readFileSync = read; syncBuiltinESMExports(); }
  // Copy only admitted machine inputs. Their contents construct the valid
  // fixture; the rejection expectations below are independently authored.
  inputs.add(path.join(root, "tools/performance_fixture_snapshot_owner.json"));
  for (const profile of catalog.fixtureProfiles.registry.profiles) {
    for (const ref of profile.source_contract_refs) inputs.add(path.join(root, ref.path));
  }
  for (const runner of catalog.runners.runners) inputs.add(path.join(root, runner.adapter_path));
  for (const input of inputs) {
    const destination = path.join(fixture, path.relative(root, input));
    fs.mkdirSync(path.dirname(destination), { recursive: true });
    fs.copyFileSync(input, destination);
  }
  assert.ok(loadCatalogMetadata(fixture).rowByID.has("harness.test_catalog.behavior.routing_contract"));

  for (const relative of [
    "tools/test_catalog_owner.json", "tools/test_runner_registry.json",
    "tools/execution_topology_manifest.json", "tools/scheduler_resource_registry.json",
    "tools/harness_work_graph_owner.json", "tools/test_catalog_row_migrations.json",
    "tools/task_surface_owner.json", "contracts/verification/registry.json",
    "tools/postgres_fixture_policy_registry.json",
    "tools/test_families/app.migrate.json", "contracts/verification/owners/app.migrate.json",
    "internal/testutil/harnessrows/events.go", "tools/test_families",
    "contracts/verification/owners", "contracts/verification", "tools",
  ]) {
    const candidate = path.join(fixture, relative);
    const target = path.join(outside, "moved-input");
    const directory = fs.lstatSync(candidate).isDirectory();
    fs.renameSync(candidate, target);
    const originals = new Map(["readFileSync", "lstatSync", "statSync", "realpathSync"].map((name) => [name, fs[name]]));
    const forbiddenProbes = [];
    try {
      fs.symlinkSync(target, candidate, directory ? "dir" : "file");
      for (const [name, original] of originals) fs[name] = (file, ...args) => {
        if (typeof file === "string" && (
          file === target || file.startsWith(`${target}/`) || file.startsWith(`${candidate}/`) ||
          (file === candidate && name !== "lstatSync")
        )) forbiddenProbes.push(`${name}:${file}`);
        return original(file, ...args);
      };
      syncBuiltinESMExports();
      assert.throws(() => loadCatalogMetadata(fixture), directory ? /ancestor is not a directory/u : /non-symlink regular file/u, relative);
      assert.deepEqual(forbiddenProbes, [], relative);
    } finally {
      for (const [name, original] of originals) fs[name] = original;
      syncBuiltinESMExports();
      fs.rmSync(candidate, { force: true });
      fs.renameSync(target, candidate);
    }
  }

  const registryPath = path.join(fixture, "contracts/verification/registry.json");
  const registryBytes = fs.readFileSync(registryPath);
  const registry = JSON.parse(registryBytes);
  for (const contractPath of [
    "contracts/verification/owners/../app.migrate.json",
    "tools/test_families/app.migrate.json",
    "contracts/verification/owners/readme.json",
  ]) {
    fs.writeFileSync(registryPath, JSON.stringify({ ...registry, owners: [{ ...registry.owners[0], contract_path: contractPath }] }));
    const original = fs.lstatSync;
    const probes = [];
    fs.lstatSync = (file, ...args) => {
      if (String(file).startsWith(path.join(fixture, "contracts/verification/owners"))) probes.push(String(file));
      return original(file, ...args);
    };
    syncBuiltinESMExports();
    try {
      assert.throws(() => loadCatalogMetadata(fixture), /validation failed|documentation|human|prose/iu);
      assert.deepEqual(probes, [], contractPath);
    } finally {
      fs.lstatSync = original;
      syncBuiltinESMExports();
      fs.writeFileSync(registryPath, registryBytes);
    }
  }
  assert.ok(loadCatalogMetadata(fixture).rowByID.has("harness.test_catalog.behavior.routing_contract"));
});

test("support metadata uses the same strict admission as catalog owner inputs", (t) => {
  const fixture = createScratch(t, "catalog-support-metadata-");
  const outside = createScratch(t, "catalog-support-external-");
  fs.mkdirSync(path.join(fixture, "tools"));
  for (const name of ["toolchain_pins", "go_modules", "generated_artifact_policy", "executable_input_policy", "test_runner_registry"]) {
    fs.copyFileSync(path.join(root, `tools/${name}.json`), path.join(fixture, `tools/${name}.json`));
  }
  assert.equal(goRunnerBuildContext(fixture).environment.GOOS, "linux");
  assert.equal(sourceExclusionPolicy(fixture)("internal/gen/example.go"), true);
  assert.ok(restrictedExecutableInputRoots(fixture).length > 0);
  assert.deepEqual(playwrightSelection([]), []);

  for (const [name, consume] of [
    ["toolchain_pins", () => goRunnerBuildContext(fixture)],
    ["go_modules", () => goRunnerBuildContext(fixture)],
    ["generated_artifact_policy", () => sourceExclusionPolicy(fixture)],
    ["executable_input_policy", () => restrictedExecutableInputRoots(fixture)],
  ]) {
    const file = path.join(fixture, `tools/${name}.json`);
    const original = fs.readFileSync(file);
    const target = path.join(outside, "metadata.json");
    fs.renameSync(file, target);
    const read = fs.readFileSync;
    const reads = [];
    try {
      fs.symlinkSync(target, file);
      fs.readFileSync = (input, ...args) => {
        if (input === file || input === target) reads.push(input);
        return read(input, ...args);
      };
      syncBuiltinESMExports();
      assert.throws(consume, /non-symlink regular file/u, name);
      assert.deepEqual(reads, [], name);
    } finally {
      fs.readFileSync = read;
      syncBuiltinESMExports();
      fs.rmSync(file, { force: true });
      fs.renameSync(target, file);
    }
    const [key, value] = Object.entries(JSON.parse(original))[0];
    try {
      fs.writeFileSync(file, original.toString().replace("{", `{${JSON.stringify(key)}:${JSON.stringify(value)},`));
      assert.throws(consume, /duplicate/iu, name);
    } finally { fs.writeFileSync(file, original); }
  }

  // Optional module metadata is absent only when the isolated root has no
  // independent module tree. A dangling link is invalid, never absence.
  const modules = path.join(fixture, "tools/go_modules.json");
  fs.rmSync(modules);
  assert.deepEqual(goRunnerBuildContext(fixture).modules, []);
  fs.symlinkSync(path.join(outside, "missing.json"), modules);
  assert.throws(() => goRunnerBuildContext(fixture), /non-symlink regular file/u);
  fs.rmSync(modules);
  fs.mkdirSync(path.join(fixture, "referencepacks"));
  assert.throws(() => goRunnerBuildContext(fixture), /missing independent Go module registry/u);

  fs.renameSync(path.join(fixture, "tools"), path.join(outside, "tools"));
  fs.symlinkSync(path.join(outside, "tools"), path.join(fixture, "tools"), "dir");
  assert.throws(() => goRunnerBuildContext(fixture), /ancestor is not a directory/u);
  assert.throws(() => sourceExclusionPolicy(fixture), /ancestor is not a directory/u);
  assert.throws(() => restrictedExecutableInputRoots(fixture), /ancestor is not a directory/u);
});

test("restricted-root scan admits only literal paths under another top-level directory", (t) => {
  const fixture = createScratch(t, "restricted-input-scan-");
  const write = (relative, text) => {
    fs.mkdirSync(path.dirname(path.join(fixture, relative)), { recursive: true });
    fs.writeFileSync(path.join(fixture, relative), text);
  };
  const policy = {
    schema_id: validateInputPolicy.schemaID,
    restricted_roots: ["manuals"],
    documentation_maintenance_roots: ["tools/notes"],
    machine_evidence_roots: ["contracts"],
  };
  const writePolicy = (value) => write("tools/executable_input_policy.json", `${JSON.stringify(value, null, 2)}\n`);
  writePolicy(policy);
  fs.mkdirSync(path.join(fixture, "contracts"));
  write("manuals/guide.txt", "prose\n");
  write("tools/notes/reader.mjs", "read(\"manuals/guide.txt\");\n");
  write("tools/admitted.sh", [
    "node tools/manuals/check.mjs",
    "cat \"tools/manuals/a b\"",
    "run(['tools/manuals/x'])",
  ].join("\n") + "\n");
  write("tools/refused.sh", [
    "cat absent/manuals/x",
    "cat $tools/manuals/x",
    "cat \"${root}/manuals/x\"",
    "cat tools/../manuals/x",
    "cat ./manuals/x",
    "cat \"manuals/x\"",
  ].join("\n") + "\n");
  assert.equal(spawnSync("git", ["init", "--quiet", fixture]).status, 0);
  assert.throws(() => validateExecutableInputPolicy(fixture), (error) => {
    assert.equal(error.message, `unauthorized executable inputs: ${[1, 2, 3, 4, 5, 6]
      .map((line) => `tools/refused.sh:${line} references restricted root manuals`).join("; ")}`);
    return true;
  });
  fs.rmSync(path.join(fixture, "tools/refused.sh"));
  assert.deepEqual(validateExecutableInputPolicy(fixture), []);

  // A documentation-maintenance root lies outside the restricted roots, is no
  // documentation file, and exists. A v1 policy has no reader.
  for (const [roots, pattern] of [
    [["tools/absent"], /tools\/absent does not exist/u],
    [["manuals/tools"], /manuals\/tools is restricted or documentation/u],
  ]) {
    writePolicy({ ...policy, documentation_maintenance_roots: roots });
    assert.throws(() => validateExecutableInputPolicy(fixture), pattern);
  }
  for (const evidence of [["manuals"], ["tools"], ["guide.md"]]) {
    writePolicy({ ...policy, machine_evidence_roots: evidence });
    assert.throws(() => validateExecutableInputPolicy(fixture), /machine-evidence root .* overlaps/u, evidence[0]);
  }
  writePolicy({ ...policy, documentation_maintenance_roots: ["tools/zeta", "tools/notes"] });
  assert.throws(() => validateExecutableInputPolicy(fixture), /must be ASCII-sorted/u);
  const { documentation_maintenance_roots: _omitted, ...version1 } = policy;
  writePolicy({ ...version1, schema_id: "cartulary.executable_input_policy.v1", documentation_only_sources: ["tools/notes/reader.mjs"] });
  assert.throws(() => validateExecutableInputPolicy(fixture), /executable_input_policy\.v2 validation failed/u);
  writePolicy(policy);

  // The JavaScript and Go classifiers agree on one shared corpus
  // (TH-HARNESS-REQ-607); the Go half is checked by TestSourceSnapshot.
  const corpus = JSON.parse(fs.readFileSync(path.join(root, "tools/harness/tests/fixtures/documentation-path-corpus.json"), "utf8"));
  for (const [relative, expected] of corpus.paths) {
    assert.equal(classifyRepositoryPath(relative, corpus.policy), expected, relative);
    assert.equal(isDocumentationOnlyPath(relative, corpus.policy), expected !== "admitted", relative);
  }
  assert.deepEqual(executableInputPathspec(corpus.policy), corpus.pathspec);
});

test("renderer context rejects missing browser capacity and unrelated service fixtures before selection", () => {
  const read = fs.readFileSync;
  const manifestPath = path.join(root, "tools/test_families/module.reporting.json");
  let mutation = {};
  fs.readFileSync = (file, ...args) => {
    const value = read(file, ...args);
    if (String(file) !== manifestPath) return value;
    const manifest = JSON.parse(value);
    const row = manifest.rows.find((entry) => entry.row_id === "module.reporting.integration.renderer_slidev");
    Object.assign(row, mutation);
    return JSON.stringify(manifest);
  };
  syncBuiltinESMExports();
  try {
    for (const entry of [
      { resource_profile_id: "standard" },
      { process_isolation: undefined },
      { runtime_profile_id: "default" },
      { evidence_class: "security" },
      { evidence_class: "unit" },
    ]) {
      mutation = entry;
      assert.throws(() => createContractTestContext(root).catalogMetadata, /renderer-node|installed renderer preparation/u);
    }
    mutation = {};
    assert.ok(createContractTestContext(root).catalogMetadata.rows.some((row) => row.row_id === "module.reporting.integration.renderer_slidev" && row.preparation_operations.includes("harness.build_report_renderer")));
  } finally {
    fs.readFileSync = read;
    syncBuiltinESMExports();
  }
});

test("catalog preparation is closed and Go browser preparation requires owned capacity", () => {
  const read = fs.readFileSync;
  const manifestPath = path.join(root, "tools/test_families/module.reporting.json");
  let mutation = {};
  let schemaID;
  fs.readFileSync = (file, ...args) => {
    const value = read(file, ...args);
    if (String(file) !== manifestPath) return value;
    const manifest = JSON.parse(value);
    if (schemaID) manifest.schema_id = schemaID;
    const row = manifest.rows.find((entry) => entry.row_id === "module.reporting.integration.renderer_stage_boundary");
    Object.assign(row, mutation);
    return JSON.stringify(manifest);
  };
  syncBuiltinESMExports();
  try {
    for (const entry of [
      { preparation_operations: ["arbitrary-command"] },
      { preparation_operations: ["harness.frontend_install", "harness.frontend_install"] },
      { preparation_operations: ["harness.playwright_install", "harness.frontend_install"] },
      { preparation_operations: ["harness.playwright_install"] },
      { preparation_operations: ["harness.build_report_renderer"], resource_profile_id: "standard" },
      { preparation_operations: ["harness.build_report_renderer"], process_isolation: undefined },
      { resource_profile_id: "standard" },
      { process_isolation: undefined },
    ]) {
      mutation = entry;
      assert.throws(() => createContractTestContext(root).catalogMetadata);
    }
    mutation = {};
    schemaID = "cartulary.test_family_manifest.v7";
    assert.throws(() => createContractTestContext(root).catalogMetadata);
  } finally {
    fs.readFileSync = read;
    syncBuiltinESMExports();
  }
});

test("metadata fixtures preserve current catalog facts without acquiring source selectors", () => {
  const read = fs.readFileSync;
  const ownerPath = path.join(root, "tools/test_catalog_owner.json");
  const owners = JSON.parse(read(ownerPath, "utf8"));
  const rows = owners.owners.flatMap((owner) => JSON.parse(read(path.join(root, owner.manifest_path), "utf8")).rows);
  const sourceReads = [];
  let rejectMetadata = false;
  fs.readFileSync = (file, ...args) => {
    const name = String(file);
    if (/\.(?:go|tsx?)$/u.test(name) && !name.includes("node_modules")) sourceReads.push(name);
    if (rejectMetadata && name === ownerPath) return '{"schema_id":"invalid"}';
    return read(file, ...args);
  };
  syncBuiltinESMExports();
  try {
    const complete = loadTestCatalog(root);
    assert.ok(sourceReads.some((name) => name.endsWith(".go")));
    // The harness does not parse TypeScript or JavaScript test sources.
    assert.ok(!sourceReads.some((name) => /\.tsx?$/u.test(name)));
    sourceReads.length = 0;
    const first = createContractTestContext(root);
    const metadata = first.catalogMetadata;
    assert.deepEqual(metadata.registry, owners);
    assert.deepEqual(metadata.rows, rows);
    assert.deepEqual(metadata.postgresFixturePolicy, complete.postgresFixturePolicy);
    assert.equal(metadata.test_catalog_digest, complete.test_catalog_digest);
    assert.equal(Object.hasOwn(metadata, "summary"), false);
    assert.deepEqual(sourceReads, []);
    assert.equal(first.catalogMetadata, metadata);
    assert.notEqual(createContractTestContext(root).catalogMetadata, metadata);

    // A fresh case revalidates current metadata; a completed case owns its
    // existing value. No global cache or successful partial-preflight summary.
    rejectMetadata = true;
    assert.equal(first.catalogMetadata, metadata);
    assert.throws(() => createContractTestContext(root).catalogMetadata, /schema|owners/u);
    rejectMetadata = false;
    assert.deepEqual(createContractTestContext(root).catalogMetadata.rows, rows);
    assert.deepEqual(sourceReads, []);
  } finally {
    fs.readFileSync = read;
    syncBuiltinESMExports();
  }
});

test("catalog package closure rejects a silently removed helper test", () => {
  const read = fs.readFileSync;
  const manifestPath = path.join(root, "tools/test_families/harness.command_surface.json");
  fs.readFileSync = (file, ...args) => {
    const value = read(file, ...args);
    if (String(file) !== manifestPath) return value;
    const manifest = JSON.parse(value);
    const row = manifest.rows.find((entry) => entry.row_id === "harness.command_surface.unit.configtest_helper_contract");
    row.selector.tests = row.selector.tests.filter((name) => name !== "TestLoadFixture");
    return JSON.stringify(manifest);
  };
  syncBuiltinESMExports();
  try {
    assert.throws(() => loadTestCatalog(root), /go:.\/internal\/testutil\/configtest:TestLoadFixture/u);
  } finally {
    fs.readFileSync = read;
    syncBuiltinESMExports();
  }
  assert.equal(loadTestCatalog(root).summary.status, "pass", "TestMain is not a missing catalog assertion");
});

// TH-HARNESS-REQ-865: a Go row must fit one packed cohort, so its estimate plus
// the Go startup and cleanup allowance may not exceed the packing bound.
test("catalog validation rejects a Go row estimate that cannot fit one packed cohort", () => {
  const read = fs.readFileSync;
  const manifestPath = path.join(root, "tools/test_families/harness.command_surface.json");
  const owner = JSON.parse(read(path.join(root, "tools/harness_work_graph_owner.json"), "utf8"));
  const { startup_ms: startup, cleanup_ms: cleanup } = owner.invocation_policies.go;
  const fits = owner.go_cohort_packing_bound_ms - startup - cleanup;
  let estimate = fits + 1;
  fs.readFileSync = (file, ...args) => {
    const value = read(file, ...args);
    if (String(file) !== manifestPath) return value;
    const manifest = JSON.parse(value);
    const row = manifest.rows.find((entry) => entry.row_id === "harness.command_surface.unit.configtest_helper_contract");
    assert.equal(row.runner, "go");
    row.estimated_work_ms = estimate;
    return JSON.stringify(manifest);
  };
  syncBuiltinESMExports();
  try {
    assert.throws(() => loadTestCatalog(root), /configtest_helper_contract|harness\.command_surface\.json.*exceeds the packing bound/u);
    estimate = fits;
    assert.equal(loadTestCatalog(root).summary.status, "pass", "an estimate that exactly fills the bound is admitted");
  } finally {
    fs.readFileSync = read;
    syncBuiltinESMExports();
  }
});

test("catalog entry rejects legacy and hybrid topology before selector work", () => {
  const read = fs.readFileSync;
  const topologyPath = path.join(root, "tools/execution_topology_manifest.json");
  let legacy = true;
  fs.readFileSync = (file, ...args) => {
    const value = read(file, ...args);
    if (String(file) !== topologyPath) return value;
    const topology = JSON.parse(value);
    if (legacy) topology.schema_id = "cartulary.execution_topology.v9";
    else topology.go_targets = { family_runtime_binaries: [] };
    return JSON.stringify(topology);
  };
  syncBuiltinESMExports();
  try {
    assert.throws(() => loadTestCatalog(root), /validation failed/u);
    legacy = false;
    assert.throws(() => loadTestCatalog(root), /validation failed/u);
  } finally {
    fs.readFileSync = read;
    syncBuiltinESMExports();
  }
});


test("runtime binary declarations are row-owned, registered and sorted for process consumers", () => {
  const read = fs.readFileSync;
  const manifestPath = path.join(root, "tools/test_families/module.reporting.json");
  let ids = ["operator"], runner = "go";
  fs.readFileSync = (file, ...args) => {
    const value = read(file, ...args);
    if (String(file) !== manifestPath) return value;
    const manifest = JSON.parse(value);
    const row = manifest.rows.find((entry) => entry.runner === runner);
    assert.ok(row);
    row.runtime_binary_ids = ids;
    return JSON.stringify(manifest);
  };
  syncBuiltinESMExports();
  try {
    assert.ok(createContractTestContext(root).catalogMetadata.rows.some((row) => row.runtime_binary_ids?.includes("operator")));
    for (const invalid of [[], ["unknown"], ["operator", "operator"], ["server-harness", "operator"], ["INVALID"]]) {
      ids = invalid;
      assert.throws(() => createContractTestContext(root).catalogMetadata, /runtime_binary|runtime binary|ASCII|validation/u);
    }
    ids = ["operator"]; runner = "playwright";
    assert.ok(createContractTestContext(root).catalogMetadata.rows.some((row) => row.runner === "playwright" && row.runtime_binary_ids?.includes("operator")));
    runner = "vitest";
    assert.throws(() => createContractTestContext(root).catalogMetadata, /runtime_binary|validation/u);
  } finally {
    fs.readFileSync = read;
    syncBuiltinESMExports();
  }
});

// TH-HARNESS-REQ-807: the routes a product boundary depends on are catalog
// routes the catalog check holds, since no product test reads the catalog.
// Each assertion the product tests made is seeded to fail here.
test("catalog routes hold their rows' selection, verification and posture, and route claims their rows", () => {
  const catalog = loadCatalogMetadata(root);
  const routes = readCatalogRoutes(root);
  assert.deepEqual(validateCatalogRoutes(root, catalog, routes), { routes: routes.routes.length, claims: routes.route_claims.length });
  const routed = (subject) => routes.routes.find((route) => route.subject === subject);
  const changed = (rowID, change) => {
    const row = structuredClone(catalog.rowByID.get(rowID));
    change(row);
    return { ...catalog, rowByID: new Map([...catalog.rowByID, [rowID, row]]) };
  };
  const boundary = routed("module.extensions.BC-001");
  const moved = routed("module.extensions.BC-013");
  const browser = routes.routes.find((route) => route.subject === "module.extensions.BC-015" && route.selector.stage);
  for (const [label, mutated, failure] of [
    ["a routed test leaves its row", changed(boundary.row_id, (row) => { row.selector.tests = row.selector.tests.filter((test) => test !== boundary.selector.tests[0]); }), /does not select its test TestExtensionBC001EmptyStatePolicy_Unit/u],
    ["a moved boundary's test leaves another owner's row", changed(moved.row_id, (row) => { row.selector.tests = row.selector.tests.slice(1); }), /route module\.extensions\.BC-013: .* does not select its test/u],
    ["a routed row changes its verification", changed(boundary.row_id, (row) => { row.verification_ids = ["module.extensions.verification.source_contracts"]; }), /does not carry module\.extensions\.verification\.behavior_contract/u],
    ["a routed row stops being implementation evidence", changed(boundary.row_id, (row) => { row.claim_posture = "informative"; }), /not implementation evidence/u],
    ["a routed browser row changes its stage", changed(browser.row_id, (row) => { row.selector.stage = "stateless"; }), /does not select its selector\.stage/u],
    ["a routed row is removed", { ...catalog, rowByID: new Map([...catalog.rowByID].filter(([id]) => id !== boundary.row_id)) }, /names no active row module\.extensions\.unit\.bc001/u],
  ]) assert.throws(() => validateCatalogRoutes(root, mutated, routes), failure, label);

  // A route claim: an owner fixture names the row and test that execute it.
  const claimed = JSON.parse(fs.readFileSync(path.join(root, "contracts/reference-pack-fixtures/fixtures/owner_entra_lifecycle.v1.json"), "utf8"));
  assert.throws(() => validateCatalogRoutes(root, changed(claimed.row_id, (row) => { row.selector.tests = row.selector.tests.filter((test) => test !== claimed.test_name); }), routes),
    /route claim contracts\/reference-pack-fixtures\/fixtures\/owner_entra_lifecycle\.v1\.json: .* does not select TestEntraCanonicalProductionLifecycle_Integration/u);
  assert.throws(() => validateCatalogRoutes(root, changed(claimed.row_id, (row) => { row.owner_id = "module.reporting"; }), routes), /is owned by module\.reporting, not module\.reference_data/u);
  assert.throws(() => validateCatalogRoutes(root, catalog, { ...routes, route_claims: [{ directory: "contracts/verification", schema_id: routes.route_claims[0].schema_id }] }), /holds no cartulary\.reference_pack_owner_fixture\.v1 document/u);
  assert.throws(() => validateCatalogRoutes(root, catalog, { ...routes, routes: [...routes.routes].reverse() }), /must be sorted by subject and row/u);
});
