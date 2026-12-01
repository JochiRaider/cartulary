import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { pathToFileURL } from "node:url";

import { createScratch } from "../../test-support/scratch.mjs";
import { ProbeUsageError, applyProbe, loadProbes, probeMarker, probeRegistryPath, recoverProbes, runProbes, selectProbes, warmUp } from "../cache-probe.mjs";
import { main } from "../cache-probe-cli.mjs";
import validateHarnessCacheProbes from "../../contract/generated/schema-validators/validateCartularyHarnessCacheProbes.cjs";

const repository = path.resolve(import.meta.dirname, "../../../..");
const leaf = "pkg/leaf/leaf.go";
const hub = "pkg/hub/hub.go";
const source = (name) => `package ${name}\n\n// Name is the package's name.\nconst Name = "${name}"\n`;
const edited = (bytes) => `${bytes}\n${probeMarker}\n`;

// A checkout with a probe registry and two probe files, committed, so Git
// holds every file's original.
function checkout(t, { probes } = {}) {
  const root = createScratch(t, "cache-probe-");
  const registry = { schema_id: validateHarnessCacheProbes.schemaID, command: "check", probes: probes ?? [
    { probe_id: "unchanged", description: "Nothing changes." },
    { probe_id: "leaf", path: leaf, description: "A leaf package." },
    { probe_id: "hub", path: hub, description: "A hub package." },
  ] };
  const files = { [probeRegistryPath]: `${JSON.stringify(registry, null, 2)}\n`, [leaf]: source("leaf"), [hub]: source("hub"), "untracked-later.go": source("later") };
  for (const [name, bytes] of Object.entries(files)) {
    mkdirSync(path.dirname(path.join(root, name)), { recursive: true });
    writeFileSync(path.join(root, name), bytes);
  }
  const git = (...args) => execFileSync("git", ["-c", "user.name=probe", "-c", "user.email=probe@example.invalid", "-c", "commit.gpgsign=false", ...args], { cwd: root, encoding: "utf8" });
  git("init", "--quiet");
  git("add", "--", probeRegistryPath, leaf, hub);
  git("commit", "--quiet", "--message", "fixture");
  const read = (name) => readFileSync(path.join(root, name), "utf8");
  // The tree is byte-identical to what was committed.
  const pristine = () => {
    assert.equal(git("status", "--porcelain=v1", "--", leaf, hub, probeRegistryPath), "");
    assert.equal(read(leaf), files[leaf]);
    assert.equal(read(hub), files[hub]);
  };
  return { root, files, git, read, pristine, registry: () => loadProbes(root) };
}

test("the registered probes are tracked Go, TypeScript or JavaScript files that hold no probe marker", () => {
  const registry = loadProbes(repository);
  assert.equal(registry.command, "check");
  assert.deepEqual(registry.probes.map((probe) => probe.probe_id), ["unchanged", "leaf", "hub", "tooling", "web_leaf"]);
  assert.equal(registry.probes[0].path, undefined);
  for (const probe of registry.probes.slice(1)) {
    const bytes = readFileSync(path.join(repository, probe.path), "utf8");
    assert.ok(bytes.endsWith("\n") && !bytes.includes(probeMarker), probe.path);
  }
  assert.deepEqual(selectProbes(registry, "all"), registry.probes);
  assert.deepEqual(selectProbes(registry, "hub"), [registry.probes[2]]);
  for (const selector of ["warm", "none", ""]) assert.throws(() => selectProbes(registry, selector), ProbeUsageError);
});

test("a probe registry names tracked files inside the checkout under distinct, unreserved IDs", (t) => {
  for (const probes of [
    [{ probe_id: "leaf", path: "untracked-later.go", description: "Not tracked." }],
    [{ probe_id: "leaf", path: "pkg/missing.go", description: "Missing." }],
    [{ probe_id: "leaf", path: leaf, description: "One." }, { probe_id: "leaf", path: hub, description: "Again." }],
    [{ probe_id: warmUp, description: "Reserved." }],
    [{ probe_id: "all", description: "Reserved." }],
    [{ probe_id: "leaf", path: "pkg/leaf/notes.txt", description: "No line comment." }],
    [{ probe_id: "leaf", path: "pkg/leaf/data.json", description: "No line comment." }],
    [{ probe_id: "leaf", path: "../outside.go", description: "Outside." }],
    [{ probe_id: "leaf", path: leaf }],
    [],
  ]) assert.throws(() => checkout(t, { probes }).registry(), undefined, JSON.stringify(probes));
});

test("each probe's file is edited for its own check only and the tree is restored after success", async (t) => {
  const fixture = checkout(t);
  const seen = [];
  const outcome = await runProbes({ root: fixture.root, probes: fixture.registry().probes,
    runCheck: async (stage) => { seen.push([stage, fixture.read(leaf), fixture.read(hub)]); return { status: 0 }; } });
  assert.deepEqual(outcome, { status: 0, failed: null, outcomes: [warmUp, "unchanged", "leaf", "hub"].map((id) => ({ probe_id: id, status: 0 })) });
  const { files } = fixture;
  assert.deepEqual(seen, [
    [warmUp, files[leaf], files[hub]],
    ["unchanged", files[leaf], files[hub]],
    ["leaf", edited(files[leaf]), files[hub]],
    ["hub", files[leaf], edited(files[hub])],
  ]);
  fixture.pristine();
});

test("a failed check and a thrown one both leave the tree restored and stop the sequence", async (t) => {
  const fixture = checkout(t);
  const probes = fixture.registry().probes;
  const ran = [];
  const failed = await runProbes({ root: fixture.root, probes, runCheck: async (stage) => { ran.push(stage); return { status: stage === "leaf" ? 10 : 0 }; } });
  assert.deepEqual([failed.status, failed.failed, ran], [10, "leaf", [warmUp, "unchanged", "leaf"]]);
  fixture.pristine();
  await assert.rejects(runProbes({ root: fixture.root, probes, runCheck: async (stage) => {
    if (stage === "hub") { assert.equal(fixture.read(hub), edited(fixture.files[hub])); throw new Error("interrupted"); }
    return { status: 0 };
  } }), /interrupted/u);
  fixture.pristine();
});

test("a modified probe file refuses the command before any check runs", async (t) => {
  for (const change of [
    (f) => writeFileSync(path.join(f.root, hub), `${f.files[hub]}// local work\n`),
    (f) => { writeFileSync(path.join(f.root, hub), `${f.files[hub]}// staged work\n`); f.git("add", "--", hub); },
    (f) => writeFileSync(path.join(f.root, hub), f.files[hub].trimEnd()),
  ]) {
    const fixture = checkout(t);
    change(fixture);
    const before = fixture.read(hub);
    const ran = [];
    await assert.rejects(runProbes({ root: fixture.root, probes: fixture.registry().probes, runCheck: async (stage) => { ran.push(stage); return { status: 0 }; } }), ProbeUsageError);
    assert.deepEqual(ran, []);
    // The developer's own change is untouched.
    assert.equal(fixture.read(hub), before);
    assert.equal(fixture.read(leaf), fixture.files[leaf]);
  }
});

test("a probe that never restored its file is undone by the next invocation", (t) => {
  const fixture = checkout(t);
  const registry = fixture.registry();
  // A probe killed outright leaves exactly its marker line behind.
  applyProbe(fixture.root, registry.probes[1]);
  assert.equal(fixture.read(leaf), edited(fixture.files[leaf]));
  assert.deepEqual(recoverProbes(fixture.root, registry), [leaf]);
  fixture.pristine();
  assert.deepEqual(recoverProbes(fixture.root, registry), []);
  // A marker beside other changes is not the probe's to undo.
  const mixed = edited(`${fixture.files[hub]}// local work\n`);
  writeFileSync(path.join(fixture.root, hub), mixed);
  assert.throws(() => recoverProbes(fixture.root, registry), ProbeUsageError);
  assert.equal(fixture.read(hub), mixed);
});

// A stand-in for Make: it records what the check saw and publishes the
// summary a real check would.
function fakeMake(fixture, body) {
  const script = path.join(fixture.root, "fake-make.sh");
  writeFileSync(script, `#!/bin/sh\nset -eu\nroot="$CARTULARY_TEST_RESULTS_DIR/$CARTULARY_TEST_RUN_ID"\nmkdir -p "$root"\n${body}\n`);
  chmodSync(script, 0o700);
  return script;
}
// The one unit that ran again ran two of its items (G127).
const summary = `printf '{"wall_duration_ms":1500,"cache":{"hit":3,"miss":1,"bypass":2}}' > "$root/run-summary.json"\nmkdir -p "$root/unit-results"\nprintf '{"items_run":["a","b"]}' > "$root/unit-results/u.json"\nprintf '{"items_run":[]}' > "$root/unit-results/v.json"`;
function environment(fixture, make, runID) {
  const results = path.join(fixture.root, "results");
  mkdirSync(results, { recursive: true });
  return { ...process.env, MAKE: make, CARTULARY_TEST_RESULTS_DIR: results, CARTULARY_TEST_RUN_ID: runID, CARTULARY_TEST_TARGET: "cache-probe", PROBE: "leaf", MAKEFLAGS: "-j9" };
}
function capture() {
  const chunks = [];
  return { write: (chunk) => { chunks.push(chunk); return true; }, text: () => chunks.join("") };
}

test("the command runs a warm-up and each probe as its own check and reports what each re-ran", async (t) => {
  const fixture = checkout(t);
  const make = fakeMake(fixture, `echo "$CARTULARY_TEST_RUN_ID args=$* flags=\${MAKEFLAGS-unset} probe=\${PROBE-unset} leaf=$(tail -n 1 ${leaf})" >> "$CARTULARY_TEST_RESULTS_DIR/calls"\n${summary}`);
  const stdout = capture();
  const stderr = capture();
  const status = await main({ root: fixture.root, argv: ["--probe", "leaf"], env: environment(fixture, make, "probe-run"), stdout, stderr });
  assert.equal(status, 0, stderr.text());
  // Each check is a fresh top-level invocation under its own run ID, with
  // none of this command's Make state or inputs.
  assert.deepEqual(readFileSync(path.join(fixture.root, "results/calls"), "utf8").trim().split("\n"), [
    `probe-run.warm args=--no-print-directory check flags=unset probe=unset leaf=const Name = "leaf"`,
    `probe-run.leaf args=--no-print-directory check flags=unset probe=unset leaf=${probeMarker}`,
  ]);
  assert.deepEqual(stdout.text().trim().split("\n"), [
    "[CACHE-PROBE] probe=warm status=pass graph_ms=1500 reran=1 items_reran=2 eligible=4 root=results/probe-run.warm",
    `[CACHE-PROBE] probe=leaf status=pass graph_ms=1500 reran=1 items_reran=2 eligible=4 file=${leaf} root=results/probe-run.leaf`,
  ]);
  assert.deepEqual(readdirSync(path.join(fixture.root, "results/probe-run/cache-probe")).sort(), ["leaf.log", "warm.log"]);
  fixture.pristine();

  // A failing check stops the command, restored.
  const failing = fakeMake(fixture, `case "$CARTULARY_TEST_RUN_ID" in *.leaf) exit 10;; esac\n${summary}`);
  const failure = capture();
  assert.equal(await main({ root: fixture.root, argv: ["--probe", "all"], env: environment(fixture, failing, "probe-fail"), stdout: capture(), stderr: failure }), 10);
  assert.match(failure.text(), /cache-probe stopped at leaf: check failed; every probe file is restored/u);
  assert.ok(!existsSync(path.join(fixture.root, "results/probe-fail.hub")));
  fixture.pristine();

  for (const argv of [["--probe", "nothing"], ["--probes", "leaf"], ["--probe"]]) {
    const usage = capture();
    assert.equal(await main({ root: fixture.root, argv, env: environment(fixture, make, "probe-usage"), stdout: capture(), stderr: usage }), 2);
    assert.match(usage.text(), /usage: make cache-probe/u);
  }
});

// The command in a process of its own, so it can be signalled.
function start(fixture, make, runID) {
  const program = `import { main } from ${JSON.stringify(pathToFileURL(path.join(repository, "tools/harness/diagnostics/cache-probe-cli.mjs")).href)};
process.exitCode = await main({ root: ${JSON.stringify(fixture.root)}, argv: ["--probe", "leaf"] });`;
  const child = spawn(process.execPath, ["--input-type=module", "--eval", program], { cwd: fixture.root, env: environment(fixture, make, runID), stdio: ["ignore", "pipe", "pipe"] });
  let output = "";
  child.stdout.on("data", (chunk) => { output += chunk; });
  child.stderr.on("data", (chunk) => { output += chunk; });
  const exited = new Promise((resolve) => child.once("exit", (code, signal) => resolve({ code, signal, output: () => output })));
  return { child, exited };
}
async function until(condition, what) {
  const deadline = Date.now() + 15000;
  while (!condition()) {
    if (Date.now() > deadline) throw new Error(`timed out waiting for ${what}`);
    await new Promise((resolve) => setTimeout(resolve, 20));
  }
}

test("an interrupted command stops its check and restores the file; a killed one is undone by the next", async (t) => {
  const fixture = checkout(t);
  // The probe's check announces itself and then runs until it is stopped.
  const slow = fakeMake(fixture, `case "$CARTULARY_TEST_RUN_ID" in *.leaf) echo $$ > "$CARTULARY_TEST_RESULTS_DIR/check.pid"; while :; do sleep 0.05; done;; esac\n${summary}`);
  const running = (file) => { try { process.kill(Number(readFileSync(file, "utf8")), 0); return true; } catch { return false; } };
  const pid = path.join(fixture.root, "results/check.pid");

  const interrupted = start(fixture, slow, "probe-term");
  await until(() => existsSync(pid) && fixture.read(leaf) === edited(fixture.files[leaf]), "the probe's check");
  interrupted.child.kill("SIGTERM");
  const ended = await interrupted.exited;
  assert.equal(ended.code, 130, ended.output());
  assert.match(ended.output(), /cache-probe stopped at leaf: interrupted by SIGTERM; every probe file is restored/u);
  await until(() => !running(pid), "the interrupted check to end");
  fixture.pristine();

  // Killed outright, the command restores nothing; its check is this
  // test's to stop.
  execFileSync("rm", ["-f", pid]);
  const killed = start(fixture, slow, "probe-kill");
  await until(() => existsSync(pid) && fixture.read(leaf) === edited(fixture.files[leaf]), "the probe's check");
  killed.child.kill("SIGKILL");
  assert.equal((await killed.exited).signal, "SIGKILL");
  process.kill(Number(readFileSync(pid, "utf8")), "SIGKILL");
  assert.equal(fixture.read(leaf), edited(fixture.files[leaf]));

  const quick = fakeMake(fixture, summary);
  const stdout = capture();
  const stderr = capture();
  assert.equal(await main({ root: fixture.root, argv: ["--probe", "unchanged"], env: environment(fixture, quick, "probe-after"), stdout, stderr }), 0, stderr.text());
  assert.match(stdout.text(), new RegExp(`^\\[CACHE-PROBE\\] restored=${leaf} `, "u"));
  fixture.pristine();
});
