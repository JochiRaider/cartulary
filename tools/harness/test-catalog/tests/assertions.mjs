import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import childProcess, { execFileSync } from "node:child_process";
import fs, { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readFileSync, readlinkSync, renameSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { syncBuiltinESMExports } from "node:module";
import { tmpdir } from "node:os";
import path from "node:path";
import { createRowSelectorResolver, discoverRunnerSources, loadSelectedTestRows, playwrightSelection, validatePostgresFixturePolicy } from "../../test-support/owner-fixtures.mjs";
import { buildSourceSnapshot, loadTestCatalog } from "../index.mjs";
import { HarnessConfigError } from "../../contract/harness-contract.mjs";

// A synthetic checkout carries the executable-input policy: every catalog read
// is classified by it (TH-HARNESS-REQ-607).
const checkoutPolicy = path.resolve(import.meta.dirname, "../../../../tools/executable_input_policy.json");
function writeCheckoutPolicy(root) {
  mkdirSync(path.join(root, "tools"), { recursive: true });
  copyFileSync(checkoutPolicy, path.join(root, "tools/executable_input_policy.json"));
}

export function assertSourceSnapshotIdentity() {
  const root = mkdtempSync(path.join(tmpdir(), "cartulary-source-identity."));
  const hash = (bytes) => `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
  const large = Buffer.from(Array.from({ length: 2 * 65536 + 17 }, (_, index) => index % 251));
  const contents = new Map([["empty", Buffer.alloc(0)], ["large", large], ["unicode", Buffer.from("α😀\0\r\n")]]);
  const target = path.join(root, "large");
  const originalRead = fs.readSync;
  try {
    execFileSync("git", ["init", "-q"], { cwd: root });
    for (const [name, bytes] of contents)
      writeFileSync(path.join(root, name), bytes, { mode: 0o600 });
    const link = "../absent-external-input";
    symlinkSync(link, path.join(root, "link"));
    const entries = [
      ...[...contents].map(([name, bytes]) => ({ byte_digest: hash(bytes), kind: "file", mode: "0600", path: name })),
      { byte_digest: hash(Buffer.from(link)), kind: "symlink", mode: "0777", path: "link" },
    ].sort((left, right) => left.path < right.path ? -1 : 1);
    const result = buildSourceSnapshot(root, { policy: { restricted_roots: [], documentation_maintenance_roots: [], machine_evidence_roots: ["contracts"] } });
    assert.deepEqual(result.entries, entries);
    // Keys are authored in canonical order, independently of the production
    // serializer. Binary, empty, multi-chunk and link bytes retain v2 identity.
    assert.equal(result.digest, hash(Buffer.from(JSON.stringify({ entries, schema_id: "cartulary.source_snapshot_digest.v2" }))));
    assert.equal(result.file_count, entries.length);
    // Check admission before Git enumeration, then prohibit filesystem probes
    // of excluded material. Include an executable-looking untracked file under
    // a restricted root and mixed-case Markdown beside ordinary source.
    const excludedRoot = "human-material";
    mkdirSync(path.join(root, excludedRoot, "untracked"), { recursive: true });
    writeFileSync(path.join(root, excludedRoot, "untracked", "hidden.test.ts"), "throw new Error('not executable');");
    writeFileSync(path.join(root, "owner.Md"), "not executable");
    writeFileSync(path.join(root, "README"), "not executable");
    const originalSpawn = childProcess.spawnSync;
    const originalStat = fs.lstatSync;
    const originalOpen = fs.openSync;
    const assertAdmitted = (file) => assert.ok(!String(file).startsWith(path.join(root, excludedRoot)) && !/\/(?:owner\.Md$|README$)/u.test(String(file)), `probed excluded input: ${file}`);
    let checkedEnumeration = false;
    childProcess.spawnSync = (command, args, options) => {
      if (command === "git" && args[0] === "ls-files") {
        const pathspec = args.slice(args.indexOf("--") + 1);
        for (const excluded of [`:(top,exclude,literal)${excludedRoot}`, ":(exclude,icase)*.md", ":(exclude,icase)README"])
          assert.ok(pathspec.includes(excluded), `missing pre-enumeration exclusion ${excluded}`);
        checkedEnumeration = true;
      }
      return originalSpawn(command, args, options);
    };
    fs.lstatSync = (file, ...args) => { assertAdmitted(file); return originalStat(file, ...args); };
    fs.openSync = (file, ...args) => { assertAdmitted(file); return originalOpen(file, ...args); };
    syncBuiltinESMExports();
    try {
      assert.deepEqual(buildSourceSnapshot(root, { policy: { restricted_roots: [excludedRoot], documentation_maintenance_roots: [], machine_evidence_roots: ["contracts"] } }), result);
      assert.equal(checkedEnumeration, true);
    }
    finally {
      childProcess.spawnSync = originalSpawn;
      fs.lstatSync = originalStat;
      fs.openSync = originalOpen;
      syncBuiltinESMExports();
      rmSync(path.join(root, excludedRoot), { recursive: true });
      rmSync(path.join(root, "owner.Md"));
      rmSync(path.join(root, "README"));
    }
    // Git lists a nested repository (a clone or an agent worktree) as one
    // "dir/" entry. Enumeration names it instead of admitting or skipping it,
    // and an ignored nested repository leaves the snapshot unchanged.
    const nestedRepository = path.join(root, "agent", "worktree");
    mkdirSync(nestedRepository, { recursive: true });
    execFileSync("git", ["init", "-q"], { cwd: nestedRepository });
    writeFileSync(path.join(nestedRepository, "copy.ts"), "export const copy = 1;");
    const exclude = path.join(root, ".git", "info", "exclude");
    const originalExclude = readFileSync(exclude, "utf8");
    try {
      assert.throws(
        () => buildSourceSnapshot(root, { policy: { restricted_roots: [], documentation_maintenance_roots: [], machine_evidence_roots: ["contracts"] } }),
        /nested Git repository inside the checkout: agent\/worktree\/; move it outside the checkout or add it to \.gitignore/u,
      );
      writeFileSync(exclude, `${originalExclude}/agent/worktree/\n`);
      assert.deepEqual(buildSourceSnapshot(root, { policy: { restricted_roots: [], documentation_maintenance_roots: [], machine_evidence_roots: ["contracts"] } }), result);
    }
    finally {
      writeFileSync(exclude, originalExclude);
      rmSync(path.join(root, "agent"), { recursive: true, force: true });
    }
    for (const mutate of [
      () => fs.appendFileSync(target, "growth"),
      () => fs.truncateSync(target, 1),
      () => { renameSync(target, `${target}.old`); writeFileSync(target, large, { mode: 0o600 }); },
      () => chmodSync(target, 0o644),
      () => { throw new Error("injected source read failure"); },
    ]) {
      let observedDescriptor, injected = false;
      fs.readSync = (...args) => {
        const count = originalRead(...args);
        if (!injected && readlinkSync(`/proc/self/fd/${args[0]}`) === target) {
          injected = true;
          observedDescriptor = args[0];
          mutate();
        }
        return count;
      };
      syncBuiltinESMExports();
      try {
        assert.throws(() => buildSourceSnapshot(root, { policy: { restricted_roots: [], documentation_maintenance_roots: [], machine_evidence_roots: ["contracts"] } }), /source snapshot file|injected source read/u);
        assert.equal(injected, true);
        assert.throws(() => fs.fstatSync(observedDescriptor), { code: "EBADF" });
      }
      finally {
        fs.readSync = originalRead;
        syncBuiltinESMExports();
        rmSync(`${target}.old`, { force: true });
        writeFileSync(target, large);
        chmodSync(target, 0o600);
      }
    }
    // A tracked descendant remains in Git's index after its directory becomes
    // a link. Reject the ancestor before any stat/open of that descendant.
    mkdirSync(path.join(root, "nested"));
    writeFileSync(path.join(root, "nested", "source.ts"), "export const value = 1;");
    execFileSync("git", ["add", "nested/source.ts"], { cwd: root });
    renameSync(path.join(root, "nested"), path.join(root, "original-nested"));
    symlinkSync("original-nested", path.join(root, "nested"));
    const ancestorOriginalStat = fs.lstatSync;
    fs.lstatSync = (file, ...args) => {
      assert.notEqual(String(file), path.join(root, "nested", "source.ts"), "probed a descendant through a symbolic link");
      return ancestorOriginalStat(file, ...args);
    };
    syncBuiltinESMExports();
    try {
      assert.throws(() => buildSourceSnapshot(root, { policy: { restricted_roots: [], documentation_maintenance_roots: [], machine_evidence_roots: ["contracts"] } }), /ancestor.*symbolic links/u);
    }
    finally {
      fs.lstatSync = ancestorOriginalStat;
      syncBuiltinESMExports();
    }
  }
  finally {
    fs.readSync = originalRead;
    syncBuiltinESMExports();
    rmSync(root, { recursive: true, force: true });
  }
}
export function assertSelectedRowResolution(context) {
  const catalog = context.catalog;
  const selected = ["go", "vitest", "shell"].map((runner) => catalog.rows.find((row) => row.runner === runner));
  assert.deepEqual(loadSelectedTestRows(context.root, selected.map((row) => row.row_id).reverse()), [...selected].sort((left, right) => left.row_id < right.row_id ? -1 : 1));
  // All metadata is real and complete. Only the selected Go source exists, so
  // full preflight must fail while resolving the selected rows can pass.
  const fixture = mkdtempSync(path.join(tmpdir(), "cartulary-selected-row-resolution."));
  const copy = (relative) => {
    const destination = path.join(fixture, relative);
    mkdirSync(path.dirname(destination), { recursive: true });
    copyFileSync(path.join(context.root, relative), destination);
  };
  const read = (relative) => JSON.parse(readFileSync(path.join(fixture, relative), "utf8"));
  const write = (relative, value) => writeFileSync(path.join(fixture, relative), JSON.stringify(value));
  try {
    for (const relative of [
      "tools/test_catalog_owner.json", "contracts/verification/registry.json",
      "tools/test_runner_registry.json", "tools/execution_topology_manifest.json",
      "tools/scheduler_resource_registry.json", "tools/performance_fixture_snapshot_owner.json",
      "tools/task_surface_owner.json",
      "tools/harness_work_graph_owner.json", "tools/test_catalog_row_migrations.json",
      "tools/postgres_fixture_policy_registry.json", "tools/toolchain_pins.json",
      "tools/executable_input_policy.json", "tools/generated_artifact_policy.json", "tools/go_modules.json",
      ...catalog.registry.owners.map((owner) => owner.manifest_path),
      ...catalog.verification.registry.owners.map((owner) => owner.contract_path),
      ...catalog.runners.runners.map((runner) => runner.adapter_path),
      ...catalog.fixtureProfiles.registry.profiles.flatMap((profile) => profile.source_contract_refs.map((ref) => ref.path)),
    ])
      copy(relative);
    for (const runner of catalog.runners.runners) {
      for (const approved of runner.approved_roots)
        mkdirSync(path.join(fixture, approved), { recursive: true });
    }
    const goRow = selected[0];
    const familyPath = `tools/test_families/${goRow.owner_id}.json`;
    const family = read(familyPath);
    const row = family.rows.find((entry) => entry.row_id === goRow.row_id);
    row.selector = { package: "./internal/fixture", tests: ["TestSelected"] };
    write(familyPath, family);
    const packageRoot = path.join(fixture, "internal/fixture");
    mkdirSync(packageRoot, { recursive: true });
    const source = path.join(packageRoot, "fixture_test.go");
    const sourceText = "package fixture\nfunc TestSelected() {}\n";
    writeFileSync(source, sourceText);
    const load = (ids = [row.row_id]) => loadSelectedTestRows(fixture, ids);
    assert.deepEqual(load(), [row]);
    for (const [mutate, error] of [
      [(candidate) => { candidate.rows.find((entry) => entry.row_id === row.row_id).aggregate_placement = "future_unknown"; }, /aggregate_placement|validation failed/u],
      [(candidate) => { candidate.rows.push(structuredClone(candidate.rows.find((entry) => entry.row_id === row.row_id))); candidate.rows.sort((a, b) => a.row_id < b.row_id ? -1 : a.row_id > b.row_id ? 1 : 0); }, /must not contain duplicates/u],
      [(candidate) => { candidate.rows = candidate.rows.filter((entry) => entry.row_id !== row.row_id); }, /unknown active row|verification|coverage/u],
      [(candidate) => { candidate.rows.find((entry) => entry.row_id === row.row_id).fixture_profile_id = "fixture.unknown"; }, /fixture_profile_id/u],
    ]) {
      const candidate = structuredClone(family);
      mutate(candidate);
      write(familyPath, candidate);
      assert.throws(() => load(), error);
      write(familyPath, family);
    }
    // Stable scenario identities follow their title association, not a second
    // independent sort order. Reversed lexical ID order remains admissible.
    const browserRow = structuredClone(catalog.rows.find((entry) => entry.runner === "playwright"));
    const browserFamilyPath = `tools/test_families/${browserRow.owner_id}.json`;
    const browserFamily = read(browserFamilyPath);
    const pairedFamily = structuredClone(browserFamily);
    browserRow.selector = { ...browserRow.selector, file: "apps/web/e2e/paired.spec.ts", titles: ["Alpha", "Zeta"], scenario_ids: ["scenario_z", "scenario_a"] };
    pairedFamily.rows[pairedFamily.rows.findIndex((entry) => entry.row_id === browserRow.row_id)] = browserRow;
    mkdirSync(path.join(fixture, "apps/web/e2e"), { recursive: true });
    writeFileSync(path.join(fixture, browserRow.selector.file), 'test("Alpha", async () => {}); test("Zeta", async () => {});');
    write(browserFamilyPath, pairedFamily);
    assert.deepEqual(load([browserRow.row_id])[0].selector.scenario_ids, ["scenario_z", "scenario_a"]);
    browserRow.selector.scenario_ids = ["scenario_z", "scenario_z"];
    write(browserFamilyPath, pairedFamily);
    assert.throws(() => load([browserRow.row_id]), /duplicates|unique|validation failed/u);
    write(browserFamilyPath, browserFamily);
    const verificationPath = catalog.verification.registry.owners[0].contract_path;
    const originalVerification = read(verificationPath);
    for (const publicTarget of ["test", "harness-runtime-contract", "unknown-public-command"]) {
      const invalidVerification = structuredClone(originalVerification);
      invalidVerification.verifications[0].public_target = publicTarget;
      write(verificationPath, invalidVerification);
      assert.throws(() => load(), /unknown active public command/u);
    }
    write(verificationPath, originalVerification);
    assert.throws(() => loadTestCatalog(fixture), /does not exist|ENOENT/u);
    for (const ids of [[], [row.row_id, row.row_id], [""], [null]]) {
      assert.throws(() => load(ids), /invalid exact row selection/u);
    }
    rmSync(source);
    assert.throws(() => load([row.row_id, "harness.unknown.row"]), /unknown active row/u);
    assert.throws(() => load(), /must resolve exactly once/u);
    writeFileSync(source, sourceText.replace("TestSelected", "TestChanged"));
    assert.throws(() => load(), /must resolve exactly once/u);
    writeFileSync(source, sourceText);
    const duplicate = path.join(packageRoot, "duplicate_test.go");
    writeFileSync(duplicate, sourceText);
    assert.throws(() => load(), /must resolve exactly once/u);
    rmSync(duplicate);
    renameSync(packageRoot, `${packageRoot}-original`);
    symlinkSync(`${packageRoot}-original`, packageRoot);
    assert.throws(() => load(), /symbolic link/u);
    rmSync(packageRoot);
    renameSync(`${packageRoot}-original`, packageRoot);
    const overlapping = family.rows.find((entry) => entry.runner === "go" && entry.row_id !== row.row_id);
    assert.ok(overlapping);
    const oldSelector = overlapping.selector;
    overlapping.selector = structuredClone(row.selector);
    write(familyPath, family);
    assert.throws(() => load([row.row_id, overlapping.row_id]), /selector overlaps/u);
    overlapping.selector = oldSelector;
    // Malformed metadata of a row outside the selection remains a hard failure.
    overlapping.runtime_profile_id = "unknown_profile";
    write(familyPath, family);
    assert.throws(() => load(), /runtime_profile_id/u);
  }
  finally {
    rmSync(fixture, { recursive: true, force: true });
  }
}
// fixtureGoPins is a pins file for a fixture checkout: this checkout's pinned
// Go environment and cryptographic module at version.
function fixtureGoPins(version) {
  const pins = JSON.parse(readFileSync(path.resolve(import.meta.dirname, "../../../../tools/toolchain_pins.json"), "utf8"));
  return JSON.stringify({ go_version: version, go_toolchain: `go${version}`, go_environment: pins.go_environment, cryptographic_module: pins.cryptographic_module });
}

export function assertSelectorResolutionScope() {
  const directory = mkdtempSync(path.join(tmpdir(), "cartulary-selector-scope."));
  const webDirectory = path.join(directory, "apps/web/src");
  try {
    mkdirSync(webDirectory, { recursive: true });
    const tools = path.join(directory, "tools"), packageRoot = path.join(directory, "internal/fixture");
    mkdirSync(tools);
    writeCheckoutPolicy(directory);
    mkdirSync(packageRoot, { recursive: true });
    const pins = path.join(tools, "toolchain_pins.json");
    writeFileSync(pins, fixtureGoPins("1.27.2"));
    writeFileSync(path.join(tools, "generated_artifact_policy.json"), JSON.stringify({ generated_roots: [], generated_files: [] }));
    const source = path.join(packageRoot, "fixture_test.go");
    writeFileSync(source, "//go:build go1.27\n\npackage fixture\nfunc TestCurrent() {}\n");
    const goSelection = { row: { row_id: "fixture.go", runner: "go", selector: { package: "./internal/fixture", tests: ["TestCurrent"] } }, runner: { approved_roots: ["internal"] }, taskSurfaceCommandIDs: new Set() };
    const resolveGo = createRowSelectorResolver(directory);
    assert.deepEqual(resolveGo(goSelection), ["go:./internal/fixture:TestCurrent"]);
    assert.deepEqual(resolveGo(goSelection), ["go:./internal/fixture:TestCurrent"]);
    for (const expression of ["cgo", "amd64.v2", "race", "private"]) {
      writeFileSync(source, `//go:build ${expression}\n\npackage fixture\nfunc TestCurrent() {}\n`);
      assert.throws(() => createRowSelectorResolver(directory)(goSelection), /excluded from the Go runner build context/u);
    }
    writeFileSync(source, "//go:build linux && amd64.v1 && gc && !cgo && !race\n\npackage fixture\nfunc TestCurrent() {}\n");
    assert.deepEqual(createRowSelectorResolver(directory)(goSelection), ["go:./internal/fixture:TestCurrent"]);
    for (const expression of ["goexperiment.jsonv2", "!goexperiment.jsonv2", "linux || goexperiment.jsonv2"]) {
      writeFileSync(source, `//go:build ${expression}\n\npackage fixture\nfunc TestCurrent() {}\n`);
      assert.throws(() => createRowSelectorResolver(directory)(goSelection), /unsupported experimental Go build context/u);
    }
    writeFileSync(source, "//go:build go1.27\n\npackage fixture\nfunc TestCurrent() {}\n");
    // A new load must observe pin changes, not a process-global build context.
    writeFileSync(pins, fixtureGoPins("1.26.0"));
    assert.throws(() => createRowSelectorResolver(directory)(goSelection), /excluded from the Go runner build context/u);
    writeFileSync(pins, fixtureGoPins("1.27.2"));
    writeFileSync(path.join(packageRoot, "duplicate_test.go"), "package fixture\nfunc TestCurrent() {}\n");
    assert.throws(() => createRowSelectorResolver(directory)(goSelection), /must resolve exactly once/u);
    rmSync(path.join(packageRoot, "duplicate_test.go"));
    writeFileSync(source, "package fixture\nfunc TestReplacement() {}\n");
    assert.throws(() => createRowSelectorResolver(directory)(goSelection), /must resolve exactly once/u);
    // Reusing facts must not bypass path checks on a later selector.
    renameSync(packageRoot, `${packageRoot}-original`);
    symlinkSync(`${packageRoot}-original`, packageRoot);
    assert.throws(() => resolveGo(goSelection), /symbolic link/u);
    // Vitest rows carry exact full titles; the catalog admits the file and
    // project without reading registrations, so a title passes through as is.
    const main = path.join(webDirectory, "scope.test.ts"), suite = path.join(webDirectory, "suite/register.ts");
    mkdirSync(path.dirname(suite));
    writeFileSync(main, 'import { registerFixtureSuite } from "./suite/register";\nregisterFixtureSuite();\n');
    writeFileSync(suite, 'export function registerFixtureSuite() { it(runtimeTitle(), () => {}); }\n');
    const webSelection = (title) => ({ row: { row_id: "fixture.web", runner: "vitest", selector: { file: path.relative(directory, main), project_id: "browser-unit", titles: [title] } }, runner: { approved_roots: ["apps/web"] }, taskSurfaceCommandIDs: new Set() });
    const resolveWeb = createRowSelectorResolver(directory);
    assert.deepEqual(resolveWeb(webSelection("suite registered title")), [`vitest:browser-unit:${path.relative(directory, main)}:suite registered title`]);
    rmSync(main);
    symlinkSync(suite, main);
    assert.throws(() => resolveWeb(webSelection("suite registered title")), /symbolic link/u);
  }
  finally {
    rmSync(directory, { recursive: true, force: true });
  }
  assertSourceDiscoveryBoundary();
  assertShellCoverage();
}
// Every operation that runs a repository test script is selected by a shell
// row, and no two operations run the same script for the same case.
function assertShellCoverage() {
  const root = mkdtempSync(path.join(tmpdir(), "cartulary-shell-coverage."));
  const operation = (...command) => ({ execution: { type: "step_command", command } });
  const owner = (operations) => {
    writeCheckoutPolicy(root);
    writeFileSync(path.join(root, "tools/harness_work_graph_owner.json"), JSON.stringify({ operations }));
  };
  const shell = new Map([["shell", { runner: "shell", approved_roots: ["tools"] }]]);
  try {
    owner({
      "harness.lint": operation("bash", "tools/lint.sh"),
      "harness.bound": operation("env", "CARTULARY_OUTPUT_MODE=summary", "bash", "tools/harness/tests/test-bound.sh"),
      "harness.case_a": operation("bash", "tools/harness/tests/test-cases.sh", "a"),
      "harness.case_b": operation("bash", "tools/harness/tests/test-cases.sh", "b"),
      "harness.profile_x": operation("env", "PROFILE=x", "$(NODE_BIN)", "--test", "./tools/harness/tests/test-profile.mjs"),
      "harness.profile_y": operation("env", "PROFILE=y", "$(NODE_BIN)", "--test", "./tools/harness/tests/test-profile.mjs"),
    });
    const selected = new Set(["shell:harness.bound", "shell:harness.case_a", "shell:harness.case_b", "shell:harness.profile_x", "shell:harness.profile_y"]);
    createRowSelectorResolver(root).assertSourceCoverage(shell, selected);
    selected.delete("shell:harness.case_b");
    assert.throws(() => createRowSelectorResolver(root).assertSourceCoverage(shell, selected), (error) => {
      assert.equal(error.diagnostic_cause, "catalog_coverage");
      assert.deepEqual(error.diagnostic_subjects, ["shell:harness.case_b"]);
      return true;
    });
    selected.add("shell:harness.case_b");
    // Runner flags and output presentation do not make a second case.
    owner({
      "harness.bound": operation("$(NODE_BIN)", "--test", "./tools/harness/tests/test-bound.mjs", "./tools/harness/tests/test-other.mjs"),
      "harness.again": operation("env", "VERBOSE=1", "CARTULARY_OUTPUT_MODE=summary", "$(NODE_BIN)", "tools/harness/tests/test-other.mjs"),
    });
    assert.throws(() => createRowSelectorResolver(root).assertSourceCoverage(shell, new Set(["shell:harness.bound", "shell:harness.again"])), (error) => {
      assert.deepEqual(error.diagnostic_subjects, ["shell:harness.bound"]);
      assert.match(error.message, /shell:harness\.bound repeats tools\/harness\/tests\/test-other\.mjs from shell:harness\.again/u);
      return true;
    });
  }
  finally {
    rmSync(root, { recursive: true, force: true });
  }
}
function assertSourceDiscoveryBoundary() {
  const root = mkdtempSync(path.join(tmpdir(), "cartulary-source-discovery."));
  const write = (relative, source) => {
    mkdirSync(path.dirname(path.join(root, relative)), { recursive: true });
    writeFileSync(path.join(root, relative), source);
  };
  const go = { runner: "go", approved_roots: ["internal"] };
  const web = { runner: "vitest", approved_roots: ["apps/web"] };
  const selection = { row: { row_id: "fixture.web", runner: "vitest", selector: { file: "apps/web/src/fixture.test.ts", project_id: "browser-unit", titles: ["suite row alpha", "suite row beta"] } }, runner: web, taskSurfaceCommandIDs: new Set() };
  try {
    write("tools/generated_artifact_policy.json", JSON.stringify({ generated_roots: [{ path: "internal/projected" }], generated_files: [{ path: "internal/fixture/generated_test.go" }] }));
    write("tools/toolchain_pins.json", fixtureGoPins("1.27.2"));
    writeCheckoutPolicy(root);
    write("internal/fixture/new_test.go", "package fixture\nfunc TestNew() {}\nfunc TestMain() {}\n");
    symlinkSync("/unreachable-discovery-sentinel", path.join(root, "internal/fixture/generated_test.go"));
    write("internal/fixture/excluded_windows_test.go", "package fixture\nfunc TestWindows() {}\n");
    write("internal/fixture/_ignored_test.go", "package fixture\nfunc TestIgnored() {}\n");
    write("internal/_ignored/unreachable_test.go", "package fixture\nfunc TestIgnoredPackage() {}\n");
    write("apps/web/src/fixture.test.ts", 'const rows = ["alpha", "beta"] as const satisfies readonly string[]; describe("suite", () => { it.each(rows)("row %s", () => {}); });');
    for (const excluded of ["docs", "README.md", "node_modules", "vendor", "generated", "projected"]) {
      symlinkSync("/unreachable-discovery-sentinel", path.join(root, "internal", excluded));
    }
    for (const excluded of ["dist", "dist-measurement", ".frontend-publish-fixture"]) {
      symlinkSync("/unreachable-discovery-sentinel", path.join(root, "apps/web", excluded));
    }
    assert.deepEqual(discoverRunnerSources(root, web), ["apps/web/src/fixture.test.ts"]);
    assert.deepEqual(discoverRunnerSources(root, go), ["internal/fixture/excluded_windows_test.go", "internal/fixture/new_test.go"]);
    const runners = new Map([["go", go], ["vitest", web]]);
    const resolver = createRowSelectorResolver(root);
    const keys = resolver(selection);
    assert.deepEqual(keys, ["vitest:browser-unit:apps/web/src/fixture.test.ts:suite row alpha", "vitest:browser-unit:apps/web/src/fixture.test.ts:suite row beta"]);
    assert.throws(() => resolver.assertSourceCoverage(runners, new Set(keys)), (error) => {
      assert.match(error.message, /go:.\/internal\/fixture:TestNew/u);
      assert.ok(error instanceof HarnessConfigError);
      assert.equal(error.diagnostic_cause, "catalog_coverage");
      assert.deepEqual(error.diagnostic_subjects, ["go:./internal/fixture:TestNew"]);
      return true;
    });
    const selected = new Set([...keys, "go:./internal/fixture:TestNew"]);
    resolver.assertSourceCoverage(runners, selected);
    write("internal/fixture/unicode_test.go", "package fixture\nfunc Test界() {}\n");
    assert.throws(() => createRowSelectorResolver(root).assertSourceCoverage(runners, selected), /unsupported Go test identity/u);
    rmSync(path.join(root, "internal/fixture/unicode_test.go"));
    write("internal/fixture/bare_test.go", "package fixture\nfunc Test() {}\nfunc TestlowerHelper() {}\n");
    assert.throws(() => createRowSelectorResolver(root).assertSourceCoverage(runners, selected), /go:.\/internal\/fixture:Test(?:\n|$)/u);
    rmSync(path.join(root, "internal/fixture/bare_test.go"));
    // Vitest coverage is per file: a file with any cataloged title is
    // covered, and a discovered file without a row is not.
    selected.delete(keys[1]);
    resolver.assertSourceCoverage(runners, selected);
    selected.delete(keys[0]);
    assert.throws(() => resolver.assertSourceCoverage(runners, selected), (error) => {
      assert.deepEqual(error.diagnostic_subjects, ["vitest:browser-unit:apps/web/src/fixture.test.ts"]);
      return true;
    });
    assert.throws(() => resolver({ ...selection, row: { ...selection.row, selector: { ...selection.row.selector, project_id: "node-unit" } } }), /does not run/u);
    const old = fs.lstatSync;
    fs.lstatSync = (file, ...args) => {
      if (String(file).includes("/docs") || String(file).endsWith(".md"))
        throw new Error("prohibited metadata read");
      return old(file, ...args);
    };
    syncBuiltinESMExports();
    try {
      discoverRunnerSources(root, go);
      // Negative selector values belong to the external scratch repository;
      // they are not executable input references to repository documentation.
      for (const file of [path.posix.join("apps/web", "docs", "missing.test.ts"), path.posix.join("apps/web", "README.md"), "../outside.test.ts"]) {
        assert.throws(() => resolver({ ...selection, row: { ...selection.row, selector: { ...selection.row.selector, file } } }), /excluded source|traversal/u);
      }
    }
    finally {
      fs.lstatSync = old;
      syncBuiltinESMExports();
    }
    const browserFile = "apps/web/e2e/fixture.spec.ts";
    const browserRunner = { runner: "playwright", approved_roots: ["apps/web/e2e"], project_ids: ["chromium"], stages: ["measurement"] };
    const browserSelection = { row: { row_id: "fixture.browser", runner: "playwright", selector: { file: browserFile, project_id: "chromium", stage: "measurement", titles: ["outer same"], scenario_ids: ["fixture_case"] } }, runner: browserRunner, taskSurfaceCommandIDs: new Set() };
    // Playwright titles are exact title paths ("suite › test"); the catalog
    // admits them without reading the spec source.
    write(browserFile, "test.describe(runtimeTitle(), () => {});\n");
    const resolveBrowser = (title) => createRowSelectorResolver(root)({ ...browserSelection, row: { ...browserSelection.row, selector: { ...browserSelection.row.selector, titles: [title] } } });
    assert.deepEqual(resolveBrowser("outer \u203a same"), [
      "playwright:chromium:measurement:fixture_case", `playwright-source:chromium:${browserFile}:outer \u203a same`,
    ]);
    assert.deepEqual(playwrightSelection([{ ...browserSelection.row, selector: { ...browserSelection.row.selector, titles: ["outer \u203a same"] } }]),
      [{ row_id: "fixture.browser", project_id: "chromium", file: browserFile, title_path: ["outer", "same"] }]);
    for (const title of [" leading", "trailing ", "line\nbreak", "delimiter\u203acomponent", "empty \u203a  \u203a part"]) {
      assert.throws(() => resolveBrowser(title), /exact Playwright title path/u);
    }
    // A cataloged path that is a suite prefix of another would select it too.
    const prefixResolver = createRowSelectorResolver(root);
    const prefixed = new Set([...resolveBrowser("outer"), ...resolveBrowser("outer \u203a child")]);
    assert.throws(() => prefixResolver.assertTitlePaths(prefixed), /suite prefix/u);
    prefixResolver.assertTitlePaths(new Set(resolveBrowser("outer \u203a same")));
    // Playwright coverage is per file.
    const browserRunners = new Map([["playwright", browserRunner]]);
    assert.throws(() => prefixResolver.assertSourceCoverage(browserRunners, new Set()), (error) => {
      assert.deepEqual(error.diagnostic_subjects, [`playwright-source:chromium:${browserFile}`]);
      return true;
    });
    prefixResolver.assertSourceCoverage(browserRunners, new Set(resolveBrowser("outer \u203a same")));
    symlinkSync("fixture", path.join(root, "internal/linked"));
    assert.throws(() => discoverRunnerSources(root, go), /symbolic link/u);
    assert.throws(() => discoverRunnerSources(root, { ...go, approved_roots: ["internal/../outside"] }), /invalid discovery root/u);
  }
  finally {
    rmSync(root, { recursive: true, force: true });
  }
}
export function assertPostgresCatalogClosure(context) {
  const { rows, postgresFixturePolicy: actual } = context.catalogMetadata;
  const active = rows.filter((row) => row.status === "active");
  const classified = new Set();
  for (const policy of actual.registry.capability_policies) {
    const members = active.filter((row) => row.fixture_capability === policy.capability);
    assert.equal(actual.counts[policy.capability], members.length, policy.capability);
    for (const row of members) {
      assert.equal(classified.has(row.row_id), false, row.row_id);
      classified.add(row.row_id);
    }
  }
  assert.deepEqual([...classified].sort(), active
    .filter((row) => row.fixture_capability.startsWith("postgres_"))
    .map((row) => row.row_id).sort());
  assert.equal(actual.row_count, classified.size);
  assert.deepEqual(actual.registry.transaction_row_approvals, active
    .filter((row) => row.fixture_capability === "postgres_transaction")
    .map((row) => row.row_id).sort());
}
export function assertPostgresPolicyFixtures(context) {
  const base = context.readJSON("tools/postgres_fixture_policy_registry.json");
  const directory = mkdtempSync(path.join(tmpdir(), "cartulary-postgres-policy."));
  const policyPath = path.join(directory, "tools/postgres_fixture_policy_registry.json");
  const row = (name, capability, status = "active") => ({
    row_id: `harness.test_catalog.fixture.${name}`,
    fixture_capability: capability,
    status,
    service_dependencies: capability === "none" ? [] : ["postgres"],
    postgres_isolation: capability === "none" ? "none" : ["browser_stack", "postgres_dedicated", "postgres_migration"].includes(capability) ? "exclusive" : "shared",
  });
  const transaction = row("transaction", "postgres_transaction");
  const rows = [
    row("dedicated", "postgres_dedicated"),
    row("migration", "postgres_migration"), transaction,
    row("inactive", "postgres_dedicated", "inactive"),
    row("browser", "browser_stack"), row("none", "none"),
  ];
  const validate = (input, approvals = [transaction.row_id], policy = base) => {
    writeFileSync(policyPath, JSON.stringify({ ...policy, transaction_row_approvals: approvals }));
    return validatePostgresFixturePolicy(directory, input);
  };
  try {
    mkdirSync(path.dirname(policyPath), { recursive: true });
    writeCheckoutPolicy(directory);
    assert.deepEqual(validate(rows).counts, {
      postgres_dedicated: 1, postgres_migration: 1, postgres_transaction: 1,
    });
    assert.equal(validate(rows).row_count, 3);
    const grown = [...rows, row("another_dedicated", "postgres_dedicated")];
    assert.deepEqual(validate(grown).counts, {
      postgres_dedicated: 2, postgres_migration: 1, postgres_transaction: 1,
    });
    assert.deepEqual(validate([], []).counts, {
      postgres_dedicated: 0, postgres_migration: 0, postgres_transaction: 0,
    });
    assert.throws(() => validate([{ ...rows[0], service_dependencies: [] }], []), /compatible postgres_isolation/u);
    const omitted = { ...rows[0] };
    delete omitted.postgres_isolation;
    assert.throws(() => validate([omitted], []), /postgres_isolation/u);
    for (const fixture of [rows[0], rows[1], rows[4]]) {
      assert.throws(() => validate([{ ...fixture, postgres_isolation: "shared" }], []), /exclusive cluster/u);
    }
    assert.equal(validate([{ ...transaction, postgres_isolation: "exclusive" }]).row_count, 1);
    assert.throws(() => validate(rows, [transaction.row_id], {
      ...base, schema_id: "cartulary.postgres_fixture_policy_registry.v4",
    }), /schema|const/u);
    for (const change of [
      (policies) => { policies[0].cluster_scopes = ["shared"]; },
      (policies) => { policies[2].cluster_scopes = ["unknown"]; },
      (policies) => { policies[2].cluster_scopes = ["shared", "exclusive"]; },
      (policies) => { policies[1] = { ...policies[0] }; },
      (policies) => { delete policies[0].cluster_scopes; },
    ]) {
      const invalid = structuredClone(base);
      change(invalid.capability_policies);
      assert.throws(() => validate(rows, [transaction.row_id], invalid), /validation failed|ASCII-sorted|duplicate/u);
    }
    assert.throws(() => validate(rows, []), /must exactly cover current transaction rows/u);
    assert.throws(() => validate(rows, ["harness.test_catalog.fixture.extra", transaction.row_id]), /must exactly cover current transaction rows/u);
    assert.throws(() => validate(rows, [transaction.row_id, transaction.row_id]), /duplicate|unique/u);
    const other = row("another_transaction", "postgres_transaction");
    assert.throws(() => validate([...rows, other], [transaction.row_id, other.row_id]), /ASCII-sorted/u);
    assert.deepEqual(validate([...rows, other], [other.row_id, transaction.row_id]).counts, {
      postgres_dedicated: 1, postgres_migration: 1, postgres_transaction: 2,
    });
  }
  finally {
    rmSync(directory, { recursive: true, force: true });
  }
}
export function assertFixtureBuilderClosure(context) {
  const { catalog, fixtureBuilderPolicy } = context;
  const activeProfiles = [...catalog.fixtureProfiles.profiles.values()]
    .filter((profile) => profile.status === "active");
  assert.deepEqual([...fixtureBuilderPolicy.byFixtureProfileID.keys()].sort(), activeProfiles.map((profile) => profile.fixture_profile_id).sort());
}

// TH-HARNESS-REQ-854: the diagnostic keeps only closed reasons and causes and
// bounded subjects; it never carries the error message.
