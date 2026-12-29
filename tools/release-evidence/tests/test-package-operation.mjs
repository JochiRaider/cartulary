import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { spawn } from "node:child_process";
import { mkdtempSync, mkdirSync, copyFileSync, writeFileSync, readFileSync, readdirSync, rmSync, existsSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import validatePackageOperationResult from "../../harness/contract/generated/schema-validators/validateCartularyPackageOperationResult.cjs";
import { assertSchema } from "../../harness/contract/schema-validation.mjs";

const root = path.resolve(import.meta.dirname, "../../..");
const realTimeout = spawnSync("bash", ["-c", "command -v timeout"], { encoding: "utf8" }).stdout.trim();
const backupID = "00000000-0000-4000-8000-000000000001";

// An installed package whose children are fakes. The fake Docker logs every
// call; FAIL_MATCH makes the FAIL_NTH call containing it fail with the given
// output, and TIMEOUT_FAIL_MATCH does the same for a bounded readiness wait.
function packageFixture() {
  const work = mkdtempSync(path.join(tmpdir(), "cartulary-package-operation-"));
  try {
    mkdirSync(path.join(work, "bin"));
    mkdirSync(path.join(work, "release/assets/scripts"), {recursive:true});
    mkdirSync(path.join(work, "tls"));
    for (const name of ["ca.pem", "postgres.crt", "postgres.key", "seaweed.crt", "seaweed.key", "migration.crt", "migration.key", "recovery.crt", "recovery.key", "runtime.crt", "runtime.key", "restore-migration.crt", "restore-migration.key", "restore-recovery.crt", "restore-recovery.key", "application.crt", "application.key"]) writeFileSync(path.join(work, "tls", name), "isolated fixture");
    const validSettings = readFileSync(path.join(root, "deploy/mvp/.env.example"), "utf8")
      .replaceAll(/replace-[^\n]+/g, "fixture-value")
      .replace("/etc/cartulary/tls", path.join(work, "tls"))
      .replace("CARTULARY_MVP_COMPOSE_PROJECT_NAME=cartulary-mvp", "CARTULARY_MVP_COMPOSE_PROJECT_NAME=isolated-operator");
    writeFileSync(path.join(work, ".env"), validSettings);
    writeFileSync(path.join(work, "release/assets/docker-compose.yml"), "services: {}\n");
    writeFileSync(path.join(work, "restore-verification-target.toml"), "# fixture\n");
    writeFileSync(path.join(work, "config.toml"), "# supplied to the fake container boundary\n");
    const log = path.join(work, "operations.log");
    writeFileSync(path.join(work, "bin/docker"), `#!/usr/bin/env bash
set -eu
printf '%s\\n' "$*" >>"$OPERATION_LOG"
if [[ -n "\${FAIL_MATCH:-}" && "$*" == *"$FAIL_MATCH"* ]]; then
  count=$(( $(cat "$FAIL_COUNT" 2>/dev/null || echo 0) + 1 ))
  echo "$count" >"$FAIL_COUNT"
  if (( count == \${FAIL_NTH:-1} )); then
    if [[ -n "\${FAIL_STDOUT:-}" ]]; then printf '%s\\n' "$FAIL_STDOUT"; fi
    if [[ -n "\${FAIL_STDERR:-}" ]]; then printf '%s\\n' "$FAIL_STDERR" >&2; fi
    exit "\${FAIL_STATUS:-1}"
  fi
fi
if [[ "$1" == info ]]; then
  if [[ "$*" == *--format* ]]; then echo "$FIXTURE_DAEMON"; fi
  exit "\${DAEMON_STATUS:-0}"
fi
if [[ "$1" == ps ]]; then
  if [[ "\${LIVE_OWNED:-0}" == 1 ]]; then echo cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc; fi
elif [[ "$*" == *'ps --status running -q app'* ]]; then
  if [[ "\${WAS_RUNNING:-1}" == 1 || -f "$STARTED_FILE" ]]; then echo aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa; fi
elif [[ "$*" == *'up -d --wait --force-recreate postgres seaweedfs-s3'* ]]; then
  exit "\${DEPENDENCY_STATUS:-0}"
elif [[ "$*" == *'run'* && "$*" == *' object-store-init' ]]; then
  if [[ "\${OBJECT_FAILURE:-}" == transient && ! -f "$OBJECT_READY" ]]; then touch "$OBJECT_READY"; printf ' Container cartulary-object-store-init-run Creating\\nretry_exhausted\\n\\n' >&2; exit 1; fi
  if [[ "\${OBJECT_FAILURE:-}" == fatal ]]; then echo invalid_deployment_config >&2; exit 1; fi
  if [[ "\${OBJECT_FAILURE:-}" == sentence ]]; then echo 'object-store init failed: reason_code=retry_exhausted' >&2; exit 1; fi
elif [[ "$*" == *'backup inspect latest'* ]]; then
  if [[ "\${INSPECT_STATUS:-0}" != 0 ]]; then echo '{"error":{"code":"backup_set_not_found","reason_code":"no_successful_retained_backup"}}'; fi
  exit "\${INSPECT_STATUS:-0}"
elif [[ "$*" == *'backup create'* ]]; then
  if [[ -n "\${BACKUP_RELEASE:-}" ]]; then
    touch "$BACKUP_READY"
    for ((attempt=0; attempt<600; attempt++)); do
      [[ ! -f "$BACKUP_RELEASE" ]] || break
      sleep 0.1
    done
    [[ -f "$BACKUP_RELEASE" ]] || exit 1
  fi
  exit "\${BACKUP_STATUS:-0}"
elif [[ "$*" == *'cartulary.package.bootstrap=true app'* ]]; then
  echo bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
elif [[ "$*" == *'up -d --no-deps --force-recreate app'* ]]; then
  touch "$STARTED_FILE"
  exit "\${START_STATUS:-0}"
elif [[ "$1" == start ]]; then exit "\${RESTART_STATUS:-0}"
elif [[ "$*" == *'package readiness'* ]]; then exit "\${READY_STATUS:-0}"
elif [[ "$1" == inspect ]]; then echo false
elif [[ "$*" == *'goose_db_version'* ]]; then echo "\${TARGET_INITIALIZED:-t}"
elif [[ "$*" == *'FROM pg_database'* ]]; then echo "\${TARGET_DB_PRESENT:-1}"
elif [[ "$*" == *'restore-verify due'* ]]; then exit "\${DUE_STATUS:-0}"
fi
`, { mode: 0o700 });
    writeFileSync(path.join(work, "bin/curl"), '#!/usr/bin/env bash\nexit 0\n', { mode: 0o700 });
    writeFileSync(path.join(work, "bin/timeout"), `#!/usr/bin/env bash
if [[ "\${2:-}" == bash ]]; then
  printf 'timeout %s\\n' "$(printf '%s' "$*" | tr '\\n' ' ')" >>"$OPERATION_LOG"
  if [[ -n "\${TIMEOUT_FAIL_MATCH:-}" && "$*" == *"$TIMEOUT_FAIL_MATCH"* ]]; then exit 124; fi
fi
exec ${realTimeout} "$@"
`, { mode: 0o700 });
    for (const name of ["package.sh", "package-common.sh", "package-verification.sh"]) copyFileSync(path.join(root, "deploy/mvp/scripts", name), path.join(work, "release/assets/scripts", name));
    writeFileSync(path.join(work,"release/assets/scripts/release-verify.sh"),"#!/usr/bin/env bash\nexit 0\n",{mode:0o755});
    mkdirSync(path.join(work, "tmp"));
    mkdirSync(path.join(work, "bundle"));
    const fixtureEnv = {
      PATH: `${path.join(work, "bin")}:${process.env.PATH}`, CARTULARY_MVP_DIR: work, TMPDIR: path.join(work, "tmp"),
      OPERATION_LOG: log, FIXTURE_DAEMON: path.basename(work), STARTED_FILE: path.join(work, "started"), BACKUP_READY: path.join(work, "backup-ready"), OBJECT_READY:path.join(work,"object-ready"),
      FAIL_COUNT: path.join(work, "fail-count"),
    };
    function run(operation, extra = {}, args = []) {
      writeFileSync(log, "");
      rmSync(fixtureEnv.STARTED_FILE, { force: true });
      rmSync(fixtureEnv.FAIL_COUNT, { force: true });
      const before = readdirSync(fixtureEnv.TMPDIR);
      const result = spawnSync("bash", [path.join(work, "release/assets/scripts/package.sh"), operation, ...args], {
        encoding: "utf8", timeout: 10000, env: { ...fixtureEnv, ...extra },
      });
      assert.equal(result.error, undefined);
      assert.deepEqual(readdirSync(fixtureEnv.TMPDIR), before, "step capture is removed");
      return { status: result.status, calls: readFileSync(log, "utf8"), stdout: result.stdout, stderr: result.stderr };
    }
    return { work, log, fixtureEnv, validSettings, run, dispose: () => disposeFixture(work) };
  } catch (error) {
    disposeFixture(work);
    throw error;
  }
}
function disposeFixture(work) {
  const lock = createHash("sha256").update(`${path.basename(work)}\nisolated-operator\n`).digest("hex");
  rmSync(`/tmp/cartulary-package-operations/${lock}.lock`, { force: true });
  rmSync(`/tmp/cartulary-package-operations/${lock}.pending`, { force: true });
  rmSync(work, { recursive: true, force: true });
}
// The one result line, which must be the last line and valid by its schema.
function resultOf(stderr) {
  const lines = stderr.trimEnd().split("\n");
  assert.equal(lines.filter(line => line.includes('"schema_id":"cartulary.package_operation_result')).length, 1, stderr);
  const result = JSON.parse(lines.at(-1));
  assertSchema(validatePackageOperationResult, result);
  return result;
}

// A registered test, so the runner never interleaves another test's
// synchronous work with this scenario's release barrier.
test("package operations hold host exclusion and settle cleanup and restart", async () => {
  const fixture = packageFixture();
  const { work, log, fixtureEnv, validSettings, run } = fixture;
  try {
    for (const invalid of [
      validSettings + "POSTGRES_DB=other\n",
      validSettings.replace("RESTORE_VERIFY_POSTGRES_DB=cartulary_restore_verify", "RESTORE_VERIFY_POSTGRES_DB=cartulary"),
      validSettings + "BASH_ENV=/tmp/never\n",
      validSettings.replace("POSTGRES_DB=cartulary", "POSTGRES_DB=$(touch injected)"),
      validSettings.replace("CARTULARY_S3_RESTORE_VERIFY_BUCKET=cartulary-restore-verify", "CARTULARY_S3_RESTORE_VERIFY_BUCKET=cartulary"),
    ]) {
      writeFileSync(path.join(work, ".env"), invalid);
      const result = run("backup-create");
      assert.notEqual(result.status, 0);
      assert.equal(result.calls, "", "unsafe settings reject before Docker or provisioning");
      const rejected = resultOf(result.stderr);
      assert.deepEqual([rejected.gate, rejected.reason, rejected.operation_exit_code], ["admitted", "unclassified", 2]);
    }
    writeFileSync(path.join(work, ".env"), validSettings);
    for (const script of ["start", "backup-create"]) {
      const unavailable = run(script, { DAEMON_STATUS: "1" });
      assert.notEqual(unavailable.status, 0);
      assert.doesNotMatch(unavailable.calls, /up -d|stop app|backup (inspect|create)|restore-verify due/);
    }
    const exported = run("backup-export", {}, [path.join(work,"export")]);
    assert.equal(exported.status, 0);
    assert.match(exported.calls, /backup export latest.*--output-directory \/transfer-output\/export/);
    assert.match(exported.calls, /--project-name isolated-operator/);
    assert.doesNotMatch(exported.calls, /stop |up -d/, "export leaves serving lifecycle unchanged");
    const restored=run("restore-bundle",{WAS_RUNNING:"0"},[path.join(work,"bundle"),backupID,"--acknowledge-stale-backup",backupID]);
    assert.equal(restored.status,0,restored.stderr);
    const restoreLog=readFileSync(log,"utf8");
    assert.match(restoreLog,/restore bundle --bundle-directory \/transfer-input --target-config-file \/etc\/cartulary\/config.toml/);
    assert.doesNotMatch(restoreLog,/up -d --no-deps --force-recreate app|restore-verify due|backup create/);
    const replay=run("restore-bundle",{WAS_RUNNING:"0"},[path.join(work,"bundle"),backupID,"--operation-id",backupID]);
    assert.equal(replay.status,0,replay.stderr);
    assert.equal((replay.calls.match(/--operation-id/g)||[]).length,1);
    for (const flag of ["--operation-id","--acknowledge-stale-backup"]) {
      const duplicate=run("restore-bundle",{WAS_RUNNING:"0"},[path.join(work,"bundle"),backupID,flag,backupID,flag,backupID]);
      assert.notEqual(duplicate.status,0);
      assert.equal(duplicate.calls,"");
    }
    const servingRestore=run("restore-bundle",{},[path.join(work,"bundle"),backupID]);
    assert.notEqual(servingRestore.status,0);
    assert.doesNotMatch(readFileSync(log,"utf8"),/up -d --wait|restore bundle --/);
    const relativeExport = run("backup-export", {}, ["relative"]);
    assert.notEqual(relativeExport.status,0);
    assert.equal(relativeExport.calls,"");
    const failedDependencies=run("start",{DEPENDENCY_STATUS:"1"});
    assert.notEqual(failedDependencies.status,0);
    assert.doesNotMatch(failedDependencies.calls,/backup create|up -d --no-deps --force-recreate app|cartulary.package.bootstrap=true/);
    const transient=run("start",{OBJECT_FAILURE:"transient"});
    assert.equal(transient.status,0,transient.stderr);
    assert.equal((transient.calls.match(/ object-store-init/g)||[]).length,2);
    const fatal=run("start",{OBJECT_FAILURE:"fatal"});
    assert.notEqual(fatal.status,0);
    assert.equal((fatal.calls.match(/ object-store-init/g)||[]).length,1);
    assert.deepEqual([resultOf(fatal.stderr).gate, resultOf(fatal.stderr).reason], ["object_initialization", "invalid_deployment_config"]);
    // Only the exact retry_exhausted line is retried, never text that contains it.
    const sentence=run("start",{OBJECT_FAILURE:"sentence"});
    assert.notEqual(sentence.status,0);
    assert.equal((sentence.calls.match(/ object-store-init/g)||[]).length,1);
    assert.deepEqual([resultOf(sentence.stderr).gate, resultOf(sentence.stderr).reason], ["object_initialization", "unclassified"]);
    assert.doesNotMatch(fatal.calls,/cartulary.package.bootstrap=true|backup create|up -d --no-deps --force-recreate app/);
    const renewed=run("start");
    assert.equal(renewed.status,0,renewed.stderr);
    assert.match(renewed.calls,/up -d --wait --force-recreate postgres seaweedfs-s3/);
    assert.ok(renewed.calls.indexOf("--force-recreate postgres") < renewed.calls.indexOf("backup inspect latest"));
    const failedStart = run("start", { READY_STATUS: "1" });
    assert.notEqual(failedStart.status, 0);
    assert.doesNotMatch(failedStart.calls, /backup inspect|restore-verify due|up -d --no-deps --force-recreate app/);
    assert.match(failedStart.calls, /rm -f b{64}/, "private bootstrap is cleaned on failed readiness");
    for (const extra of [{ DUE_STATUS: "1" }, { INSPECT_STATUS: "1", BACKUP_STATUS: "1" }, {}]) {
      const restarted = run("start", extra);
      assert.equal(restarted.status === 0, Object.keys(extra).length === 0);
      assert.match(restarted.calls, /--project-name isolated-operator/);
      assert.match(restarted.calls, /backup inspect latest/);
      if (extra.BACKUP_STATUS !== "1") assert.match(restarted.calls, /restore-verify due/);
      assert.doesNotMatch(restarted.calls, /systemctl|wsl|--service-ports/);
      if (Object.keys(extra).length) assert.doesNotMatch(restarted.calls, /up -d --no-deps --force-recreate app/);
    }
    const repaired = run("start", { INSPECT_STATUS: "1", WAS_RUNNING: "0" });
    assert.equal(repaired.status, 0);
    assert.match(repaired.calls, /backup create/);
    assert.ok(repaired.calls.indexOf("backup create") < repaired.calls.indexOf("restore-verify due"));
    assert.ok(repaired.calls.indexOf("restore-verify due") < repaired.calls.indexOf("up -d --no-deps --force-recreate app"));
    const restartFailed = run("backup-create", { RESTART_STATUS: "1" });
    assert.notEqual(restartFailed.status, 0);
    assert.match(restartFailed.stderr, /"restart":"failed"/);
    for (const running of ["0", "1"]) for (const backupStatus of ["0", "1"]) {
      const captured = run("backup-create", { WAS_RUNNING: running, BACKUP_STATUS: backupStatus });
      assert.equal(captured.status, Number(backupStatus));
      assert.match(captured.calls, /backup create/);
      assert.equal(/^start [a-f0-9]{64}$/m.test(captured.calls), running === "1", "cleanup restores only an app that was already running");
      assert.doesNotMatch(captured.calls, /up -d --no-deps --force-recreate app/, "cleanup must not create a replacement or initialize dependencies");
    }
    const incomplete = run("backup-create", { LIVE_OWNED: "1" });
    assert.notEqual(incomplete.status, 0);
    assert.match(incomplete.stderr, /"restart":"blocked"/);
    assert.doesNotMatch(incomplete.calls, /^start /m, "live interrupted children prevent restart");
    const interruptedRetry = run("start", { LIVE_OWNED: "1" });
    assert.notEqual(interruptedRetry.status, 0);
    assert.doesNotMatch(interruptedRetry.calls, /stop |up -d|package preflight/);
    const recovered = run("backup-create");
    assert.equal(recovered.status, 0, "quiescent interrupted operation permits fresh admission");
    writeFileSync(log, "");
    const release = path.join(work, "backup-release");
    const running = spawn("bash", [path.join(work, "release/assets/scripts/package.sh"), "backup-create"], {
      env: { ...fixtureEnv, BACKUP_RELEASE: release }, stdio: "ignore",
    });
    const finished = new Promise((resolve, reject) => { running.on("error", reject); running.on("exit", resolve); });
    // The child is always released and reaped; a failure before the barrier
    // stays the reported failure.
    let contention;
    try {
      const deadline = Date.now() + 10000;
      while (!existsSync(fixtureEnv.BACKUP_READY) && Date.now() < deadline && running.exitCode === null) {
        await new Promise((resolve) => setTimeout(resolve, 10));
      }
      assert.ok(existsSync(fixtureEnv.BACKUP_READY), "first operation acquired exclusion");
      const contested = run("start");
      assert.notEqual(contested.status, 0);
      assert.doesNotMatch(contested.calls, /stop |up -d|package preflight/, "contender cannot change services before exclusion");
    } catch (error) {
      contention = error;
    }
    writeFileSync(release, "release\n");
    const exitCode = await finished;
    if (contention) throw contention;
    assert.equal(exitCode, 0, "capture child exits and is reaped after the barrier");
    assert.deepEqual(readdirSync(fixtureEnv.TMPDIR), [], "step capture is removed");
    // A signal during a step that runs a shell function still settles the
    // step's streams and reports that step, on the operation's own stderr.
    rmSync(fixtureEnv.BACKUP_READY, { force: true });
    const interruptRelease = path.join(work, "interrupt-release");
    const interrupted = spawn("bash", [path.join(work, "release/assets/scripts/package.sh"), "start"], {
      env: { ...fixtureEnv, INSPECT_STATUS: "1", BACKUP_RELEASE: interruptRelease }, stdio: ["ignore", "ignore", "pipe"],
    });
    let interruptedStderr = "";
    interrupted.stderr.on("data", chunk => { interruptedStderr += chunk; });
    const settled = new Promise((resolve, reject) => { interrupted.on("error", reject); interrupted.on("close", (code, signal) => resolve({ code, signal })); });
    let outcome;
    try {
      const deadline = Date.now() + 10000;
      while (!existsSync(fixtureEnv.BACKUP_READY) && Date.now() < deadline && interrupted.exitCode === null) {
        await new Promise((resolve) => setTimeout(resolve, 10));
      }
      assert.ok(existsSync(fixtureEnv.BACKUP_READY), "start reached its backup freshness step");
      interrupted.kill("SIGTERM");
      writeFileSync(interruptRelease, "release\n");
      outcome = await Promise.race([settled, new Promise(resolve => setTimeout(() => resolve(null), 10000))]);
    } finally {
      if (!outcome) { interrupted.kill("SIGKILL"); await settled; }
    }
    assert.ok(outcome, "an interrupted operation settles its step and exits");
    assert.deepEqual(outcome, { code: 143, signal: null });
    const interruptedResult = resultOf(interruptedStderr);
    assert.deepEqual([interruptedResult.gate, interruptedResult.operation_exit_code, interruptedResult.cleanup], ["backup_freshness", 143, "succeeded"]);
    assert.deepEqual(readdirSync(fixtureEnv.TMPDIR), [], "interrupted step capture is removed");
  } finally {
    fixture.dispose();
  }
});

const recoveryFailure = (reason, schemaID = "cartulary.operator_recovery_result.v2") =>
  JSON.stringify({ schema_id: schemaID, result: "failed", error: { code: "operation_failed", reason_code: reason, message: "fixture failure" } });
const remediationReport = (reasons) =>
  JSON.stringify({ schema_id: "cartulary.migration_remediation_report.v1", boundary: "prod_ddl_rebaseline_v5", from_version: 30, to_version: 29,
    findings: reasons.map(reason => ({ field: "schema_migration_lineage", raw_value: "cartulary.prod_ddl_rebaseline.v1", reason_code: reason, remediation_hint: "Recreate the database." })) });
const secret = "postgres://cartulary:fixture-secret-7f3a@postgres:5432/cartulary";
// Calls that only cleanup may make after a step fails.
const cleanupCalls = [
  /^ps -q --filter label=cartulary\.package\.operation=[0-9a-f-]{36}$/u,
  /^rm -f [0-9a-f]{64}$/u,
  /^(?:start|stop) [0-9a-f]{64}$/u,
  / ps --status running -q app$/u,
  /^timeout .*readyz/u,
];
function verificationSteps(operation, extra = {}) {
  return [
    { operation, env: extra, freshTargetRoot: true, match: "--entrypoint /bin/sh postgres", gate: "verification_target" },
    { operation, env: extra, match: "FROM pg_database", gate: "verification_target" },
    { operation, env: { ...extra, TARGET_DB_PRESENT: "0" }, match: "createdb -U postgres", gate: "verification_target" },
    { operation, env: { ...extra, TARGET_DB_PRESENT: "0" }, match: "010-cartulary-provision.sh", gate: "verification_target" },
    { operation, env: extra, match: "restore-verify-migrate up", stderr: "schema_version_ahead", gate: "verification_target", reason: "schema_version_ahead" },
    { operation, env: extra, match: "object-store init -config", stderr: "invalid_deployment_config", gate: "verification_object_initialization", reason: "invalid_deployment_config" },
    { operation, env: extra, match: "restore-verify due", stdout: recoveryFailure("workbook_probe_failed"), gate: "verification", reason: "workbook_probe_failed", published: operation === "restore-verify-due" },
  ];
}
function stepFailures(work) {
  const restore = { operation: "restore-bundle", args: [path.join(work, "bundle"), backupID], env: { WAS_RUNNING: "0" } };
  const steps = [
    { operation: "start", match: "ps --status running -q app", gate: "quiesce" },
    { operation: "start", match: "stop aaaaaaaa", gate: "quiesce" },
    { operation: "start", match: "up -d --wait --force-recreate postgres seaweedfs-s3", gate: "dependencies" },
    { operation: "start", match: "--no-deps migrate up", stderr: "postgres_admission_failed", gate: "migration", reason: "postgres_admission_failed" },
    { operation: "start", match: "--no-deps object-store-init", stderr: "credential_denied", gate: "object_initialization", reason: "credential_denied" },
    { operation: "start", match: "cartulary.package.bootstrap=true app", gate: "private_bootstrap" },
    { operation: "start", match: "package readiness", sameStep: /^inspect --format \{\{\.State\.Running\}\} b{64}$/u, gate: "private_bootstrap" },
    { operation: "start", match: "stop bbbbbbbb", gate: "private_bootstrap" },
    { operation: "start", match: "rm bbbbbbbb", gate: "private_bootstrap" },
    { operation: "start", match: "backup inspect latest", stdout: recoveryFailure("artifact_missing"), gate: "backup_freshness", reason: "artifact_missing" },
    { operation: "start", env: { INSPECT_STATUS: "1" }, match: "backup create", stdout: recoveryFailure("postgres_backup_failed"), gate: "backup_freshness", reason: "postgres_backup_failed" },
    ...verificationSteps("start"),
    { operation: "start", match: "up -d --no-deps --force-recreate app", gate: "serving" },
    { operation: "start", match: "ps --status running -q app", nth: 2, gate: "serving" },
    { operation: "start", timeoutMatch: "readyz", gate: "public_readiness" },
    { ...restore, match: "ps --status running -q app", gate: "admitted" },
    { ...restore, match: "up -d --wait --force-recreate postgres seaweedfs-s3", gate: "dependencies" },
    { ...restore, match: "goose_db_version", gate: "target_inspection" },
    { ...restore, env: { WAS_RUNNING: "0", TARGET_INITIALIZED: "f" }, match: "--no-deps migrate up", stderr: remediationReport(["historical_migration_lineage"]), gate: "migration", reason: "historical_migration_lineage" },
    { ...restore, match: "--no-deps object-store-init", stderr: "cryptographic_state_incompatible", gate: "object_initialization", reason: "cryptographic_state_incompatible" },
    { ...restore, match: "restore bundle", stdout: recoveryFailure("stale_backup_unacknowledged"), gate: "restore", reason: "stale_backup_unacknowledged", published: true },
    { operation: "backup-create", match: "ps --status running -q app", gate: "quiesce" },
    { operation: "backup-create", match: "stop aaaaaaaa", gate: "quiesce" },
    { operation: "backup-create", match: "backup create", stdout: recoveryFailure("postgres_backup_failed"), gate: "capture", reason: "postgres_backup_failed", published: true },
    { operation: "backup-export", args: [path.join(work, "export")], match: "backup export latest", stdout: recoveryFailure("transfer_copy_failed"), gate: "export", reason: "transfer_copy_failed", published: true },
    ...verificationSteps("restore-verify-due"),
    { operation: "stop", match: "ps --status running -q app", gate: "quiesce" },
    { operation: "stop", match: "stop aaaaaaaa", gate: "quiesce" },
  ];
  // Preflight is the last admission check of every operation.
  for (const operation of ["start", "restore-bundle", "backup-create", "backup-export", "restore-verify-due", "stop"]) {
    const base = steps.find(step => step.operation === operation);
    steps.push({ operation, args: base.args, env: base.env, match: "package preflight", gate: "admitted" });
  }
  return steps;
}
// Child output a step's declared source does not admit is never a reason.
function reasonForms(work) {
  const restore = { operation: "restore-bundle", args: [path.join(work, "bundle"), backupID] };
  return [
    { operation: "start", match: "--no-deps migrate up", stderr: [" Container cartulary-migrate-run Creating", secret, "schema_version_ahead"].join("\n"), gate: "migration", reason: "schema_version_ahead" },
    { operation: "start", match: "--no-deps migrate up", stderr: `load config: ${secret}`, gate: "migration" },
    { operation: "start", match: "--no-deps object-store-init", stderr: [" Container cartulary-object-store-init-run Creating", secret, "bucket_missing", ""].join("\n"), gate: "object_initialization", reason: "bucket_missing" },
    { operation: "start", match: "--no-deps object-store-init", stderr: "object-store init failed: reason_code=bucket_missing", gate: "object_initialization" },
    { operation: "start", match: "--no-deps object-store-init", stderr: remediationReport(["schema_version_ahead"]), gate: "object_initialization" },
    { operation: "start", match: "--no-deps object-store-init", gate: "object_initialization" },
    { operation: "start", match: "--no-deps migrate up", stderr: "fixture_secret_value\nmigration failed", gate: "migration" },
    { operation: "start", match: "--no-deps migrate up", stderr: remediationReport(["historical_migration_lineage", "schema_version_ahead"]), gate: "migration" },
    { operation: "start", match: "--no-deps migrate up", stderr: remediationReport(["historical_migration_lineage"]).replace("report.v1", "report.v9"), gate: "migration" },
    { operation: "start", match: "--no-deps migrate up", stderr: "postgres_admission_failed", stdout: recoveryFailure("artifact_missing"), status: "3", gate: "migration", reason: "postgres_admission_failed", exit: 3 },
    { operation: "start", match: "up -d --wait --force-recreate postgres seaweedfs-s3", stderr: "postgres_admission_failed", gate: "dependencies" },
    { ...restore, env: { WAS_RUNNING: "0" }, match: "restore bundle", stdout: recoveryFailure("stale_backup_unacknowledged", "cartulary.operator_recovery_result.v1"), gate: "restore", published: true },
    { ...restore, env: { WAS_RUNNING: "0" }, match: "restore bundle", stdout: recoveryFailure(secret), gate: "restore", published: true },
    { ...restore, env: { WAS_RUNNING: "0" }, match: "restore bundle", stdout: `${recoveryFailure("stale_backup_unacknowledged")}\nfixture_secret_value`, gate: "restore", published: true },
    { operation: "backup-create", match: "backup create", stdout: recoveryFailure("x".repeat(40) + "_" + "y".repeat(40)), gate: "capture", published: true },
  ];
}
function assertStepFailure(fixture, step) {
  if (step.freshTargetRoot) rmSync(path.join(fixture.work, "runtime/restore-verification-target"), { recursive: true, force: true });
  const injected = step.timeoutMatch ? { TIMEOUT_FAIL_MATCH: step.timeoutMatch } : {
    FAIL_MATCH: step.match, FAIL_NTH: String(step.nth ?? 1), FAIL_STATUS: step.status ?? "1", FAIL_STDOUT: step.stdout ?? "", FAIL_STDERR: step.stderr ?? "",
  };
  const label = `${step.operation} ${step.match ?? step.timeoutMatch} #${step.nth ?? 1}`;
  const { status, calls, stdout, stderr } = fixture.run(step.operation, { ...step.env, ...injected }, step.args ?? []);
  const result = resultOf(stderr);
  assert.deepEqual(
    { operation: result.operation, gate: result.gate, reason: result.reason, operation_exit_code: result.operation_exit_code, status },
    { operation: step.operation, gate: step.gate, reason: step.reason ?? "unclassified", operation_exit_code: step.exit ?? (step.timeoutMatch ? 124 : 1), status: result.exit_code },
    label);
  // The failing call is the last step call; only cleanup follows it.
  const lines = calls.trimEnd().split("\n");
  const needle = step.match ?? step.timeoutMatch;
  const bounded = line => line.startsWith("timeout ");
  const failing = lines.map((line, index) => line.includes(needle) && bounded(line) === Boolean(step.timeoutMatch) ? index : -1).filter(index => index >= 0)[(step.nth ?? 1) - 1];
  assert.ok(failing !== undefined, `${label}: injected call ran`);
  for (const later of lines.slice(failing + 1)) {
    assert.ok(cleanupCalls.some(pattern => pattern.test(later)) || step.sameStep?.test(later), `${label}: a later step ran: ${later}`);
  }
  // Child output beyond the reason never reaches the result line.
  const line = stderr.trimEnd().split("\n").at(-1);
  for (const forbidden of ["fixture-secret", "fixture_secret_value", "load config", "Container", "fixture failure"]) assert.ok(!line.includes(forbidden), `${label}: ${forbidden}`);
  // A published step's own output is the operation's output; a private one's never is.
  if (step.published) assert.equal(stdout, `${step.stdout}\n`, label);
  else assert.equal(stdout, "", label);
  return result;
}

test("every package step fails under its own gate with only its declared reason", () => {
  const fixture = packageFixture();
  try {
    const schema = JSON.parse(readFileSync(path.join(root, "tools/schemas", `${validatePackageOperationResult.schemaID}.schema.json`), "utf8"));
    const declared = Object.fromEntries(schema.allOf.filter(rule => rule.if.properties.operation).map(rule => [rule.if.properties.operation.const, rule.then.properties.gate.enum]));
    const exercised = {};
    for (const step of stepFailures(fixture.work)) {
      const result = assertStepFailure(fixture, step);
      (exercised[result.operation] ??= new Set(["complete"])).add(result.gate);
    }
    for (const step of reasonForms(fixture.work)) assertStepFailure(fixture, step);
    // Every declared gate is a step that can fail, and every step's gate is declared.
    assert.deepEqual(Object.fromEntries(Object.entries(exercised).map(([operation, gates]) => [operation, [...gates].sort()])),
      Object.fromEntries(Object.entries(declared).map(([operation, gates]) => [operation, [...gates].sort()])));
    // Success: the gate is complete, there is no reason, and only published steps write output.
    const successes = [
      ["start", {}, [], ""],
      ["stop", {}, [], ""],
      ["backup-create", {}, [], null],
      ["backup-export", {}, [path.join(fixture.work, "export")], null],
      ["restore-verify-due", {}, [], null],
      ["restore-bundle", { WAS_RUNNING: "0" }, [path.join(fixture.work, "bundle"), backupID], null],
    ];
    for (const [operation, env, args, stdout] of successes) {
      const passed = fixture.run(operation, env, args);
      assert.equal(passed.status, 0, passed.stderr);
      const result = resultOf(passed.stderr);
      assert.deepEqual([result.gate, result.reason, result.exit_code], ["complete", null, 0], operation);
      if (stdout !== null) assert.equal(passed.stdout, stdout, operation);
    }
    // An initialized restore target is admitted without migration.
    const initialized = fixture.run("restore-bundle", { WAS_RUNNING: "0" }, [path.join(fixture.work, "bundle"), backupID]);
    assert.doesNotMatch(initialized.calls, /migrate up/u);
    const uninitialized = fixture.run("restore-bundle", { WAS_RUNNING: "0", TARGET_INITIALIZED: "f" }, [path.join(fixture.work, "bundle"), backupID]);
    assert.ok(uninitialized.calls.indexOf("goose_db_version") < uninitialized.calls.indexOf("--no-deps migrate up"));
    assert.ok(uninitialized.calls.indexOf("--no-deps migrate up") < uninitialized.calls.indexOf("restore bundle"));
    // The package keeps its verification database between verifications, and
    // Recovery restores only into a target at this release's migration
    // position. So every verification migrates the database, whether this
    // run created it or an earlier release's run did.
    for (const present of ["1", "0"]) {
      const verified = fixture.run("restore-verify-due", { TARGET_DB_PRESENT: present }, []);
      assert.equal(verified.status, 0, verified.stderr);
      assert.equal(verified.calls.includes("createdb -U postgres"), present === "0", `created when absent only (present=${present})`);
      assert.ok(verified.calls.includes("restore-verify-migrate up"), `verification database migrated (present=${present})`);
      assert.ok(verified.calls.indexOf("FROM pg_database") < verified.calls.indexOf("restore-verify-migrate up"));
      assert.ok(verified.calls.indexOf("restore-verify-migrate up") < verified.calls.indexOf("restore-verify due"));
    }
  } finally {
    fixture.dispose();
  }
});

// Operation level holds only steps, their stdout, flags and authored
// messages: a child command written there would run under a stale gate.
test("package operations run every child through package_step", () => {
  const statements = (text) => text.replaceAll(/\\\n\s*/gu, " ").split("\n").map(line => line.trim()).filter(line => line && !line.startsWith("#"));
  const packageText = readFileSync(path.join(root, "deploy/mvp/scripts/package.sh"), "utf8");
  const dispatch = packageText.slice(packageText.indexOf("# Operation level"));
  const verificationText = readFileSync(path.join(root, "deploy/mvp/scripts/package-verification.sh"), "utf8");
  const verify = verificationText.slice(verificationText.indexOf("package_verify() {"), verificationText.indexOf("\n}\n") + 3);
  const allowed = [
    /^package_step (?:--publish |"\$\{publish\[@\]\}" )?[a-z_]+ (?:none|migrate|objects|recovery) \S/u,
    /^package_verify(?: --publish)?$/u,
    /^package_complete(?:;;)?$/u,
    /^case "\$operation" in$|^esac$|^[a-z-]+\)$|^fi$/u,
    /^\[\[ (?:[^$]|\$(?!\()|\$\(package_step_stdout\))+ \]\] \|\| package_fail "[a-z ]+"$/u,
    /^[a-z_]+="\$\(package_step_stdout\)"$/u,
    /^[a-z_]+=(?:true|false)$/u,
    /^if \[\[ "\$\(package_step_stdout\)" [!=]= [a-z0-9]+ \]\]; then$/u,
    /^echo '[a-z ;,]+' >&2$/u,
    /^package_verify\(\) \{$|^\}$|^local publish=\(\)$|^if \[\[ "\$\{1:-\}" == --publish \]\]; then publish=\(--publish\); fi$/u,
  ];
  for (const statement of [...statements(dispatch), ...statements(verify)]) {
    assert.ok(allowed.some(pattern => pattern.test(statement)), `operation-level statement outside a step: ${statement}`);
  }
  // A gate changes only through package_step and package_complete.
  const scripts = ["package.sh", "package-common.sh", "package-verification.sh"].map(name => readFileSync(path.join(root, "deploy/mvp/scripts", name), "utf8")).join("\n");
  assert.deepEqual(scripts.match(/\bgate=[^\s;]*/gu).sort(), ['gate="$1"', "gate=admitted", "gate=complete"]);
});
