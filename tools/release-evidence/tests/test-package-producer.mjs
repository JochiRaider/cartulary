import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import test from "node:test";
import { spawnSync } from "node:child_process";
import { createScratch } from "../../harness/test-support/scratch.mjs";
import { buildReaderEvidence, writeEvidenceFile } from "../../harness/observability/tests/retained-fixture.mjs";
import { workspaceLayout } from "../../workspace_layout.generated.mjs";
import { collectPackageArchives } from "../package-archive.mjs";
import { binaryModules, stageGoLicenseTexts } from "../go-license-texts.mjs";
import { recentImages } from "../package-release.mjs";
import { createPackageProducerFixture, imageIDs, borrowedContainer, borrowedTags, packageWorkerScript, stagedLicenseTexts, tree } from "./package-producer-fixture.mjs";
const repoRoot = path.resolve(import.meta.dirname, "../../..");
const immutableTag = `cartulary/local:sha256-${imageIDs[0].slice(7)}`;
const receiptPath = ".cartulary/release-artifacts/application-image.json";

// One run of an operation of the real producer against the synthetic engine,
// under the real native runtime, with the recovery command that settles it.
function operate(directory, fixture, operation, name) {
 const resultParent = path.join(directory, "results"), runID = `${operation}-${name}`, runRoot = path.join(resultParent, runID);
 writeEvidenceFile(runRoot, "run-manifest.json", buildReaderEvidence({ runID, target: "package-release", commandID: "cartulary.harness.command.package_release.v1" }).manifest);
 const originalManifest = fs.readFileSync(path.join(runRoot, "run-manifest.json"));
 const identityFile = path.join(directory, `${operation}-identity.json`), resultFile = path.join(directory, `${operation}-result.json`);
 const environment = { ...process.env, ...fixture.environment, CARTULARY_TEST_RESULTS_DIR: resultParent, CARTULARY_TEST_RUN_ID: runID,
  PACKAGE_FIXTURE_OPTIONS: JSON.stringify({ runtime: { repoRoot, runRoot, runID, scratchRoot: path.join(directory, `${operation}-private`) }, identity: identityFile, result: resultFile,
   operation, producer: { sourceRoot: fixture.source, archiveRoot: fixture.archiveRoot } }) };
 const invocation = spawnSync(process.execPath, ["--input-type=module", "-e", packageWorkerScript], { cwd: repoRoot, env: environment, encoding: "utf8", timeout: 30000 });
 assert.ifError(invocation.error);
 const identity = JSON.parse(fs.readFileSync(identityFile));
 const recover = () => spawnSync(process.env.CARTULARY_HARNESS_RUNTIME_BIN || path.join(repoRoot, workspaceLayout.toolbin, "cartulary-harness"), ["recover"], {
  cwd: repoRoot, env: { ...environment, RESULTS_DIR: runRoot, RUNTIME_ROOT: identity.root, RUNTIME_LEASE_ID: identity.leaseID }, encoding: "utf8", timeout: 30000,
 });
 const result = () => JSON.parse(fs.readFileSync(resultFile));
 const unchangedManifest = () => assert.deepEqual(fs.readFileSync(path.join(runRoot, "run-manifest.json")), originalManifest);
 return { invocation, identity, recover, result, runRoot, runID, unchangedManifest };
}
const calls = fixture => fs.readFileSync(fixture.log, "utf8").split("\n").filter(Boolean).map(line => JSON.parse(line));
const state = fixture => JSON.parse(fs.readFileSync(fixture.state));

// The common close of every scenario: what the operation left pending is
// settled by native recovery, exactly, and borrowed resources are untouched.
function settle(fixture, run, scenario, pendingAfterDeath, pendingAfterCleanupFailure) {
 const death = scenario.startsWith("death_"), cleanupFailure = scenario.includes("cleanup_fail");
 assert.equal(run.invocation.signal, death ? "SIGKILL" : null, `${scenario}: ${run.invocation.stderr}`);
 assert.equal(run.invocation.status, death ? null : scenario === "success" ? 0 : 1, `${scenario}: ${run.invocation.stderr}`);
 assert.equal(run.invocation.stdout + run.invocation.stderr, "", "private boundary diagnostics remain private");
 assert.equal(fs.existsSync(run.identity.root), death || cleanupFailure);
 if (death || cleanupFailure) {
  if (cleanupFailure) {
   const failed = run.recover(); assert.ifError(failed.error); assert.equal(failed.status, 12, failed.stdout + failed.stderr);
   assert.ok(fs.existsSync(run.identity.root), "failed recovery preserves exact proof for a subsequent attempt");
  }
  fs.writeFileSync(fixture.control, JSON.stringify({ scenario: "success" }));
  const recovered = run.recover(); assert.ifError(recovered.error); assert.equal(recovered.status, 0, recovered.stdout + recovered.stderr);
  assert.match(recovered.stdout, /recovery complete; original execution result unchanged/u);
  const counts = JSON.parse(recovered.stdout.trim().split("\n").at(-1)).package_resource;
  assert.equal(Object.values(counts).reduce((sum, value) => sum + value, 0), death ? pendingAfterDeath : pendingAfterCleanupFailure, "native recovery observes exactly the still-pending resources");
 }
 assert.equal(fs.existsSync(run.identity.root), false, "successful closure purges owned private detail");
 const settled = state(fixture);
 assert.deepEqual(Object.keys(settled.containers), [borrowedContainer]);
 for (const [name, id] of Object.entries(borrowedTags)) assert.equal(settled.tags[name], id);
 assert.equal(Object.keys(settled.tags).some(name => name.startsWith("cartulary/package-build:")), false);
 run.unchangedManifest();
 return settled;
}
// Even a failed assertion must settle the synthetic external state through
// the same native owner before the fixture's private directory is removed.
function settleAnyway(fixture, run) {
 if (!fs.existsSync(run.identity.root)) return;
 fs.writeFileSync(fixture.control, JSON.stringify({ scenario: "success" }));
 const result = run.recover(); assert.ifError(result.error); assert.equal(result.status, 0, result.stdout + result.stderr);
}

test("the image producer builds reproducibly, reuses the image its inputs gave, and survives exact native recovery after owner death", t => {
 const scratch = createScratch(t, "cartulary-image-producer-");
 for (const scenario of ["success", "lost_build", "all_cleanup_fail", "death_pending", "death_build"]) {
  const directory = path.join(scratch, scenario); fs.mkdirSync(directory, { mode: 0o700 });
  const fixture = createPackageProducerFixture(directory, scenario);
  const run = operate(directory, fixture, "image", scenario);
  try {
   const death = scenario.startsWith("death_");
   const reached = state(fixture);
   assert.equal(reached.stages.length, 1, `${scenario}: producer reached the build`);
   assert.ok(reached.stages[0].startsWith(run.identity.root + path.sep), "stage belongs to the existing private runtime");
   assert.equal(fs.existsSync(reached.stages[0]), death, "ordinary finalization removes staging even when Docker cleanup fails");
   assert.deepEqual(reached.licenses, stagedLicenseTexts, "the context holds the license texts of the modules the four binaries name, and of the distribution");
   if (!death) {
    assert.equal(run.result().failed, scenario !== "success");
    assert.deepEqual(run.result().cleanup, scenario === "all_cleanup_fail" ? ["build_tag"] : []);
   }
   const observed = calls(fixture), build = observed.findIndex(call => call[1] === "buildx");
   assert.deepEqual(observed.slice(0, build).filter(call => call[1] === "ps" || call[1] === "image" && call[2] === "ls").map(call => call[1]), ["image"], "the build tag alone is reserved, and observed absent before the build");
   assert.equal(observed.some(call => call[1] === "create" || call[1] === "pull"), false, "the image producer creates no container and pulls nothing");
   const settled = settle(fixture, run, scenario, 1, 1);
   const built = !["lost_build", "death_pending", "death_build"].includes(scenario);
   assert.equal(settled.tags[immutableTag], built ? imageIDs[0] : undefined, "the immutable image survives the build tag's cleanup");
   const receiptFile = path.join(fixture.source, receiptPath);
   assert.equal(fs.existsSync(receiptFile), built);
   if (scenario !== "success") continue;
   const receipt = JSON.parse(fs.readFileSync(receiptFile));
   assert.deepEqual([receipt.image_id, receipt.reference, receipt.recent], [imageIDs[0], immutableTag, [immutableTag]]);
   // The same inputs with the image present: nothing is built or reserved.
   const before = calls(fixture).length;
   const again = operate(directory, fixture, "image", "again");
   assert.equal(again.invocation.status, 0, again.invocation.stderr);
   assert.deepEqual(calls(fixture).slice(before).map(call => call.slice(1, 3)), [["image", "inspect"]], "a present image of the same inputs is reused");
   assert.deepEqual(JSON.parse(fs.readFileSync(receiptFile)), receipt);
   // A changed input builds again.
   fs.appendFileSync(path.join(fixture.source, "build/bin/server"), "changed");
   const changed = operate(directory, fixture, "image", "changed");
   assert.equal(changed.invocation.status, 0, changed.invocation.stderr);
   assert.equal(calls(fixture).slice(before + 1).filter(call => call[1] === "buildx").length, 1, "a changed binary builds the image again");
   assert.notEqual(JSON.parse(fs.readFileSync(receiptFile)).input_key, receipt.input_key);
  } finally { settleAnyway(fixture, run); }
 }
});

test("the license texts are those of the modules the binaries' build information names, readable under a private umask", t => {
 const directory = createScratch(t, "cartulary-go-license-texts-");
 const fixture = createPackageProducerFixture(directory, "success"), environment = { ...process.env, ...fixture.environment };
 const installation = JSON.parse(fs.readFileSync(path.join(fixture.source, "build/report-renderer/installation.json"), "utf8")).root;
 const binaries = [...["server", "migrate", "operator"].map(name => path.join(fixture.source, "build/bin", name)), path.join(fixture.source, "build/report-renderer", installation, "bin/cartulary-render-sandbox")];
 // Each module once, by path and version: the repository's own is left out,
 // and a replaced module is the one that replaced it.
 assert.deepEqual(binaryModules(fixture.environment.GO, binaries, environment).map(module => `${module.path} ${module.version}`),
  ["example.test/Fixture/lib v1.2.3", "example.test/second v0.1.0", "example.test/third v2.0.0+incompatible", "example.test/x/sys v0.50.0"]);
 assert.deepEqual(binaryModules(fixture.environment.GO, binaries.slice(0, 1), environment).map(module => module.path), ["example.test/Fixture/lib"], "a binary gives the modules it names and no other's");
 const destination = path.join(directory, "licenses"), umask = process.umask(0o077);
 let staged;
 try { staged = stageGoLicenseTexts({ go: fixture.environment.GO, moduleCache: fixture.environment.GO_MOD_CACHE_DIR, binaries, destination, env: environment }); }
 finally { process.umask(umask); }
 assert.deepEqual(staged, Object.keys(stagedLicenseTexts).sort());
 // tree fails on a directory or file the image's users could not read.
 assert.deepEqual(tree(destination), stagedLicenseTexts);
 assert.equal(fs.statSync(destination).mode & 0o777, 0o755);
 const empty = path.join(directory, "empty"); fs.mkdirSync(empty);
 assert.throws(() => stageGoLicenseTexts({ go: fixture.environment.GO, moduleCache: fixture.environment.GO_MOD_CACHE_DIR, binaries, destination: empty, env: environment }), /EEXIST/u, "an existing directory is never added to");
 assert.deepEqual(fs.readdirSync(empty), []);
 assert.throws(() => stageGoLicenseTexts({ go: fixture.environment.GO, moduleCache: "relative/cache", binaries, destination: path.join(directory, "other"), env: environment }), /Make must supply the Go module cache/u);
});

test("the image producer names a module that has no license file, or that the module cache does not hold, and builds nothing", t => {
 const scratch = createScratch(t, "cartulary-image-license-texts-");
 for (const [scenario, module] of [["module_without_license", "example.test/bare v1.0.0"], ["module_not_cached", "example.test/absent v3.0.0"]]) {
  const directory = path.join(scratch, scenario); fs.mkdirSync(directory, { mode: 0o700 });
  const fixture = createPackageProducerFixture(directory, scenario);
  const run = operate(directory, fixture, "image", scenario);
  try {
   assert.equal(run.invocation.status, 1, `${scenario}: ${run.invocation.stderr}`);
   assert.deepEqual(run.result(), { failed: true, reason: "artifact_error", module, cleanup: [] }, `${scenario}: the failure names the module`);
   assert.deepEqual(calls(fixture), [], "nothing is observed, reserved or built for an image whose texts are incomplete");
   assert.equal(fs.existsSync(path.join(fixture.source, receiptPath)), false);
   assert.equal(fs.existsSync(run.identity.root), false, "the staged context is removed with the producer's private detail");
   run.unchangedManifest();
  } finally { settleAnyway(fixture, run); }
 }
});

test("actual package production packages the built image, settles partial effects and survives exact native recovery after owner death", t => {
 const scratch = createScratch(t, "cartulary-package-producer-");
 for (const scenario of ["success", "lost_create", "malformed_create", "cleanup_fail", "all_cleanup_fail", "death_create"]) {
  const directory = path.join(scratch, scenario); fs.mkdirSync(directory, { mode: 0o700 });
  const fixture = createPackageProducerFixture(directory, "success");
  const image = operate(directory, fixture, "image", scenario);
  assert.equal(image.invocation.status, 0, image.invocation.stderr);
  fs.writeFileSync(fixture.control, JSON.stringify({ scenario }));
  const before = calls(fixture).length;
  const run = operate(directory, fixture, "produce", scenario);
  try {
   const death = scenario.startsWith("death_");
   if (!death) {
    assert.equal(run.result().failed, scenario !== "success");
    assert.deepEqual(run.result().cleanup, scenario.includes("cleanup_fail") ? ["application"] : []);
    if (scenario === "cleanup_fail") assert.equal(run.result().reason, "cleanup_error");
   }
   const observed = calls(fixture).slice(before);
   assert.equal(observed.some(call => call[1] === "buildx" || call[1] === "build" || call[1] === "pull"), false, "the package producer builds nothing and pulls no image that is present");
   const firstCreate = observed.findIndex(call => call[1] === "create");
   assert.deepEqual(observed.slice(0, firstCreate).filter(call => call[1] === "ps" || call[1] === "image" && call[2] === "ls").map(call => call[1]), ["ps", "ps", "ps"], "the three container names are observed absent before effects");
   for (const call of observed.filter(call => call[1] === "create")) {
    const name = call[call.indexOf("--name") + 1], labels = Object.fromEntries(call.flatMap((arg, index) => arg === "--label" ? [call[index + 1].split("=")] : []));
    assert.match(name, /^cartulary-package-[a-f0-9-]{36}-(application|postgres|seaweedfs)$/u);
    assert.deepEqual(Object.keys(labels).sort(), ["cartulary.package.allocation", "cartulary.package.lease", "cartulary.package.role", "cartulary.package.run"]);
    assert.equal(labels["cartulary.package.run"], run.runID); assert.equal(labels["cartulary.package.lease"], run.identity.leaseID);
    assert.equal(name, `cartulary-package-${labels["cartulary.package.allocation"]}-${labels["cartulary.package.role"]}`);
   }
   const settled = settle(fixture, run, scenario, 3, 1);
   assert.equal(settled.tags[immutableTag], imageIDs[0], "the image is its producer's and stays");
   const receiptFile = path.join(run.runRoot, "package-release/artifacts/package.json");
   assert.equal(fs.existsSync(receiptFile), scenario === "success");
   if (scenario === "success") {
    const receipt = JSON.parse(fs.readFileSync(receiptFile));
    assert.deepEqual(receipt.images, ["application", "postgres", "seaweedfs"].map((role, index) => ({ role, id: imageIDs[index] })));
    assert.deepEqual(fs.readdirSync(fixture.archiveRoot), [receipt.archive], "only immutable archive survives production");
   }
  } finally { settleAnyway(fixture, run); }
 }
});

test("the package producer refuses an image its inputs did not give", t => {
 const scratch = createScratch(t, "cartulary-package-stale-image-");
 for (const scenario of ["no_image", "changed_inputs"]) {
  const directory = path.join(scratch, scenario); fs.mkdirSync(directory, { mode: 0o700 });
  const fixture = createPackageProducerFixture(directory, "success");
  if (scenario === "changed_inputs") {
   assert.equal(operate(directory, fixture, "image", scenario).invocation.status, 0);
   fs.appendFileSync(path.join(fixture.source, "build/bin/migrate"), "changed");
  }
  const before = calls(fixture).length;
  const run = operate(directory, fixture, "produce", scenario);
  try {
   assert.equal(run.invocation.status, 1);
   assert.equal(run.result().failed, true);
   assert.equal(calls(fixture).slice(before).some(call => call[1] === "create" || call[1] === "ps"), false, "nothing is reserved or created for a stale image");
  } finally { settleAnyway(fixture, run); }
 }
});

test("the producers bound what they leave: three recent images, and the archives a retained run names", t => {
 const reference = seed => `cartulary/local:sha256-${String(seed).repeat(64)}`;
 assert.deepEqual(recentImages([], reference(1)), { recent: [reference(1)], dropped: [] });
 assert.deepEqual(recentImages([reference(1), reference(2)], reference(1)), { recent: [reference(1), reference(2)], dropped: [] }, "the same image again moves to the front");
 assert.deepEqual(recentImages([reference(1), reference(2), reference(3)], reference(4)), { recent: [reference(4), reference(1), reference(2)], dropped: [reference(3)] });

 const scratch = createScratch(t, "cartulary-package-archives-");
 const archives = path.join(scratch, "archives"), results = path.join(scratch, "results");
 fs.mkdirSync(archives); fs.mkdirSync(results);
 const name = seed => `${String(seed).repeat(64)}.tar`;
 // Six archives, oldest first; a retained run names the oldest, and another
 // run's receipt cannot be read.
 for (const seed of [1, 2, 3, 4, 5, 6]) {
  fs.writeFileSync(path.join(archives, name(seed)), `archive ${seed}`);
  fs.utimesSync(path.join(archives, name(seed)), 1000 + seed, 1000 + seed);
 }
 fs.writeFileSync(path.join(archives, "not-an-archive.txt"), "kept: not the store's name");
 for (const [run, receipt] of [["kept-run", JSON.stringify({ archive: name(1) })], ["broken-run", "not JSON"]]) {
  fs.mkdirSync(path.join(results, run, "package-release/artifacts"), { recursive: true });
  fs.writeFileSync(path.join(results, run, "package-release/artifacts/package.json"), receipt);
 }
 fs.mkdirSync(path.join(results, "run-without-a-package"));
 assert.deepEqual(collectPackageArchives(archives, { keep: name(2), resultsRoot: results }).sort(), [name(3)], "all but the newest three, the one just published and the one a retained run names");
 assert.deepEqual(fs.readdirSync(archives).sort(), [name(1), name(2), name(4), name(5), name(6), "not-an-archive.txt"].sort());
 assert.deepEqual(collectPackageArchives(archives, { keep: name(6), resultsRoot: path.join(scratch, "absent") }).sort(), [name(1), name(2)].sort(), "with no retained runs, the newest three remain");
});
