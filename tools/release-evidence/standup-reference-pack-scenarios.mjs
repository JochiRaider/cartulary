// Exercises shipped entry points. SQL is test observation and explicit loss
// injection only; no alternate admission, verification, or recovery executor.
import assert from "node:assert/strict";
import {assertPackageQualificationSource, packageDestinationProject} from "./package-qualification-project.mjs";
import {clientProbe} from "./package-platform.mjs";
import {recordStage} from "../harness/runtime/unit-execution-record.mjs";
import { createHash, createHmac, randomUUID } from "node:crypto";
import { chmodSync, copyFileSync, mkdirSync, readFileSync, symlinkSync, unlinkSync, writeFileSync } from "node:fs";
import path from "node:path";
import { spawnSync } from "node:child_process";
import { setTimeout as delay } from "node:timers/promises";

const [, work, project, origin, artifacts] = process.argv.slice(2);
// The smoke generates the bootstrap password; this manifest is its only copy.
const bootstrapAdmin = JSON.parse(readFileSync(path.join(work, "bootstrap-admin.json"), "utf8"));
const adminCredentials = { username: bootstrapAdmin.email, password: bootstrapAdmin.initial_password };
assertPackageQualificationSource(work, project);
const checks = [];
// Each scenario is a stage of the unit's execution record: from the one before
// it, under its name without the characters a stage name cannot hold.
let scenarioStart = Date.now();
function completed(name) {
  recordStage(`scenario: ${name.replace(/[^A-Za-z0-9_.:/ -]/gu, "")}`, scenarioStart);
  scenarioStart = Date.now();
  checks.push(name);
  writeFileSync(path.join(artifacts, "scenarios.json"), JSON.stringify({ completed: checks }, null, 2));
  process.stdout.write(`package scenario passed: ${name}\n`);
}
function command(binary, args, options = {}) {
  const result = spawnSync(binary, args, { encoding: "utf8", timeout: 180000, maxBuffer: 16 * 1024 * 1024, ...options });
  if (result.status !== 0) {
    let reason = "";
    try { const value = JSON.parse(result.stdout); reason = `${value.error?.code ?? ""}/${value.error?.details?.reason_code ?? value.error?.reason_code ?? ""}`; } catch { /* never retain raw command output */ }
    const gates=[...`${result.stderr || ""}`.matchAll(/"gate":"([a-z_]+)"/g)].map(x=>x[1]);
    const reasons=[...`${result.stdout || ""}\n${result.stderr || ""}`.matchAll(/(?:"reason_code"\s*:\s*"|reason_code=)([a-z0-9_]+)/g)].map(x=>x[1]);
    throw new Error(`package command failed: ${path.basename(binary)} ${args[0] ?? ""} (status ${result.status}; ${reason}; gates=${gates.join(",")}; reasons=${[...new Set(reasons)].join(",")})`);
  }
  return result.stdout.trim();
}
function deployment(directory, name, url) {
  const composeArgs = ["compose", "--project-name", name, "--env-file", path.join(directory, ".env"), "-f", path.join(directory, "release/assets/docker-compose.yml"), "-f", path.join(directory, "release/assets/docker-compose.reference-packs.yml")];
  const compose = (...args) => command("docker", [...composeArgs, ...args], {env:{...process.env,CARTULARY_INSTALLATION_DIR:directory}});
  const operate = (...args) => command(path.join(directory,"release/assets/scripts/package.sh"),args,{env:{...process.env,CARTULARY_MVP_DIR:directory},timeout:300000});
  const sql = (query, database = "cartulary") => compose("exec", "-T", "--user", "postgres", "postgres", "psql", "-v", "ON_ERROR_STOP=1", "-U", "postgres", "-d", database, "-Atc", query);
  const cookies = new Map();
  async function request(route, body, { status = 200, bearer, upload } = {}) {
    const headers = {};
    if (bearer) headers.Authorization = `Bearer ${bearer}`;
    else if (cookies.size) {
      headers.Cookie = [...cookies].map(([key, value]) => `${key}=${value}`).join("; ");
      headers["X-CSRF-Token"] = cookies.get("cartulary_csrf");
    }
    let payload;
    if (upload) {
      const boundary = "cartulary-package-smoke-boundary";
      headers["Content-Type"] = `multipart/form-data; boundary=${boundary}`;
      payload = Buffer.concat([Buffer.from(`--${boundary}\r\nContent-Disposition: form-data; name="metadata"\r\nContent-Type: application/json\r\n\r\n${JSON.stringify(body)}\r\n--${boundary}\r\nContent-Disposition: form-data; name="file"; filename="bundle.${upload.zip ? "zip" : "tar"}"\r\nContent-Type: ${upload.zip ? "application/zip" : "application/x-tar"}\r\n\r\n`), upload.bytes, Buffer.from(`\r\n--${boundary}--\r\n`)]);
    } else if (body !== undefined) {
      headers["Content-Type"] = "application/json";
      payload = JSON.stringify(body);
    }
    const response = await fetch(url + route, { method: body === undefined ? "GET" : "POST", headers, body: payload, signal: AbortSignal.timeout(30000) });
    const value = await response.json();
    for (const cookie of response.headers.getSetCookie()) {
      const [key, ...rest] = cookie.split(";", 1)[0].split("=");
      cookies.set(key, rest.join("="));
    }
    assert.equal(response.status, status, `${route}: ${value.error?.code ?? "unexpected status"}/${value.error?.details?.reason_code ?? ""}`);
    return status < 400 ? value.data : value.error;
  }
  async function ready(want = 200) {
    for (let i = 0; i < 120; i++) {
      try { if ((await fetch(url + "/readyz", { signal: AbortSignal.timeout(2000) })).status === want) return; } catch { /* bounded startup wait */ }
      await delay(1000);
    }
    throw new Error(`package readiness did not reach ${want}`);
  }
  async function job(admitted, want = "succeeded") {
    for (let i = 0; i < 120; i++) {
      const value = await request(`/api/v1/jobs/${admitted.job_id}`);
      if (["succeeded", "failed", "canceled"].includes(value.status)) {
        if (value.status !== want) {
          const token = input => typeof input === "string" && /^[a-zA-Z0-9_.-]{1,160}$/.test(input) ? input : null;
          const failure = {job_id:token(admitted.job_id),status:token(value.status),expected_status:want,code:token(value.error_summary?.code),reason_code:token(value.error_summary?.details?.reason_code),source_family_id:token(value.error_summary?.details?.source_family_id),invariant_id:token(value.error_summary?.details?.invariant_id)};
          writeFileSync(path.join(artifacts,"unexpected-job-outcome.json"),JSON.stringify(failure,null,2));
          assert.fail(`Job: ${failure.code}/${failure.reason_code}; family=${failure.source_family_id}; invariant=${failure.invariant_id}`);
        }
        return value;
      }
      await delay(500);
    }
    throw new Error("package Job did not finish");
  }
  const post = (route, txn, extra = {}, options) => request(route, { client_txn_id: txn, ...extra }, options);
  const action = (version, operation, options) => post(`/api/v1/reference-packs/enrichment.tor/${version}/${operation}`, `${operation}-${version}`, { reason: "Disposable package qualification" }, options);
  return { directory, name, url, compose, operate, sql, request, ready, job, post, action, cookieHeader: () => [...cookies].map(([key,value]) => `${key}=${value}`).join("; ") };
}
function totp(secret, now = Date.now()) {
  assert.match(secret, /^[A-Z2-7]{52}$/u);
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const bits = [...secret].map((letter) => alphabet.indexOf(letter).toString(2).padStart(5, "0")).join("");
  const bytes = Buffer.from(bits.match(/.{8}/g).map((byte) => Number.parseInt(byte, 2)));
  assert.equal(bytes.length, 32);
  assert.match(bits.slice(256), /^0+$/u);
  const counter = Buffer.alloc(8); counter.writeBigUInt64BE(BigInt(Math.floor(now / 30000)));
  const hash = createHmac("sha256", bytes).update(counter).digest();
  return String((hash.readUInt32BE(hash.at(-1) & 15) & 0x7fffffff) % 1000000).padStart(6, "0");
}
// RFC 6238 SHA-256 vector, reduced to the current six-digit owner contract.
assert.equal(totp("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZA", 59000), "119246");
const retainedFactors=new WeakMap();
async function login(stack) {
  const credentials = adminCredentials;
  const rejection = await stack.request("/api/v1/auth/login", credentials, { status: 401 });
  assert.equal(rejection.code, "mfa_setup_required");
  const bearer = rejection.details.bootstrap_token;
  const setup = await stack.post("/api/v1/auth/mfa/totp/begin", "enroll-begin", {}, { bearer });
  await stack.post("/api/v1/auth/mfa/totp/complete", "enroll-complete", { enrollment_id: setup.enrollment_id, code: totp(setup.totp_setup.secret_base32) }, { bearer });
  await stack.request("/api/v1/auth/login", { ...credentials, second_factor: { kind: "totp", assertion: { code: totp(setup.totp_setup.secret_base32) } } });
  retainedFactors.set(stack,setup.totp_setup.secret_base32);
  return (await stack.request("/api/v1/auth/session")).user_id;
}
const source = deployment(work, project, origin);
const selection = (stack) => stack.sql("SELECT pack_set_id FROM reference_pack_current_set WHERE singleton");
const published = (stack) => stack.sql("SELECT json_build_array((SELECT count(*) FROM reference_pack_versions),(SELECT count(*) FROM reference_pack_envelopes),(SELECT count(*) FROM reference_pack_indexes),(SELECT count(*) FROM reference_pack_roots),(SELECT md5(string_agg(t::text,',' ORDER BY repository_id,pack_key,pack_version,role)) FROM reference_pack_metadata_versions t),(SELECT md5(string_agg(t::text,',' ORDER BY repository_id)) FROM reference_pack_repositories t),(SELECT pack_set_id FROM reference_pack_current_set WHERE singleton))");
const durable = (stack) => stack.sql("SELECT json_build_array((SELECT count(*) FROM reference_pack_candidates),(SELECT count(*) FROM reference_pack_operations),(SELECT count(*) FROM jobs),(SELECT count(*) FROM reference_pack_events))");
const file = (name) => readFileSync(path.join(work, "reference-pack-incoming", name));
const upload = (stack, name, txn, status = 202) => stack.post("/api/v1/reference-packs/import", txn, {}, { status, upload: { bytes: file(name) } });
const id = (value) => { assert.match(value, /^[a-zA-Z0-9_.-]+$/); return value; };

// Reporting is configured by the shipped package. Enable the additional
// portability consumer in this disposable deployment explicitly.
source.compose("stop", "app");
writeFileSync(path.join(work, "config.toml"), readFileSync(path.join(work, "config.toml"), "utf8") + "\n[incident_portability]\nclaimed = true\n");
source.compose("up", "-d", "--no-deps", "--force-recreate", "app");
await source.ready();
const actor = id(await login(source));
assert.equal(source.sql("SELECT count(*) FROM reference_pack_operations o JOIN jobs j USING(job_id) WHERE o.kind='import' AND o.actor_kind='local_operator' AND o.actor_user_id IS NULL AND o.terminal_at IS NOT NULL AND j.status='succeeded'"), "2");
assert.equal(source.sql("SELECT count(*) FROM reference_pack_current_set s JOIN reference_pack_set_members m USING(pack_set_id) WHERE m.pack_key='enrichment.tor'"), "0");
completed("operator actor and staged-only import");

// A symlink to a valid, already-admitted archive would replay successfully if
// followed. The shipped operator must reject it before reading archive bytes.
const confinedBefore = durable(source);
symlinkSync("valid.tar", path.join(work,"reference-pack-incoming/symlink.tar"));
const confined = spawnSync("docker", ["compose","--project-name",project,"--env-file",path.join(work,".env"),"-f",path.join(work,"release/assets/docker-compose.yml"),"-f",path.join(work,"release/assets/docker-compose.reference-packs.yml"),"run","--rm","--no-deps","reference-pack-operator","reference-pack","import","symlink.tar"], {encoding:"utf8",timeout:30000});
assert.equal(confined.status,3);
const confinedResult=JSON.parse(confined.stdout);
assert.equal(confinedResult.result,"failed");
assert.equal(confinedResult.container_sha256,null);
assert.equal(durable(source),confinedBefore);
completed("guest filesystem rejects symlink before import admission");


const beforeMalformed = durable(source);
await source.post("/api/v1/reference-packs/import", "invalid-metadata", { activation_policy: "activate" }, { status: 400, upload: { bytes: file("valid.tar") } });
assert.equal(durable(source), beforeMalformed, "pre-admission rejection mutated durable state");
completed("invalid transport metadata has no durable effects");
const beforeMalformedPublication = published(source);
const malformedJob = await upload(source, "malformed.tar", "malformed");
await source.job(malformedJob, "failed");
assert.equal(published(source), beforeMalformedPublication);
assert.equal(source.sql(`SELECT count(*) FROM reference_pack_operations WHERE job_id='${id(malformedJob.job_id)}' AND terminal_at IS NOT NULL AND final_outcome IS NOT NULL`), "1");
completed("malformed archive retains terminal failure without publication");

await source.action(2, "activate");
const selected = selection(source);
const incident = await source.post("/api/v1/incidents", "incident", { incident_key: "PACK-QUALIFICATION", title: "Package reference history" }, { status: 201 });
const incidentID = id(incident.incident_id);
const recipient = await source.post(`/api/v1/incidents/${incidentID}/views/cartulary.view.parties.v1/rows`, "report-recipient", {"party.display_name":"Qualification recipient", "party.party_kind":"organization", "party.primary_email":"recipient@example.test"}, {status:201});
const recipientPartition = `party:${id(recipient.row.record_id)}`;
writeFileSync(path.join(artifacts,"client-wss.json"), JSON.stringify(clientProbe(work,origin,{cookie:source.cookieHeader(),incident:incidentID}),null,2));
completed("client authenticated HTTPS/WSS with isolated trust and origin rejection");
const snapshotJob = await source.post("/api/v1/snapshots", "snapshot", { incident_id: incidentID }, { status: 202 });
const snapshot = id((await source.job(snapshotJob)).result_summary.resource_refs.find((ref) => ref.kind === "snapshot").id);
const bindingSQL = `SELECT p.request_json->'source_capture'->'reference_packs' FROM reporting_snapshots s JOIN reporting_job_payloads p ON p.job_id=s.create_job_id WHERE s.snapshot_id='${snapshot}'`;
const binding = source.sql(bindingSQL);
assert.equal(JSON.parse(binding).pack_set_id, selected);
completed("snapshot pins exact activated set");

const rotatedJob = await upload(source, "rotated.tar", "rotate-import");
await source.job(rotatedJob);
assert.equal((await upload(source, "rotated.tar", "rotate-import")).job_id, rotatedJob.job_id);
assert.equal(source.sql(`SELECT actor_kind||':'||actor_user_id FROM reference_pack_operations WHERE job_id='${id(rotatedJob.job_id)}'`), `user:${actor}`);
assert.equal(source.sql("SELECT root_version FROM reference_pack_repositories WHERE repository_id='package_smoke.repo'"), "2");
assert.equal(selection(source), selected, "import implicitly activated");
await source.action(3, "activate");
assert.notEqual(selection(source), selected);
const activeRemoval = await source.action(3, "remove", { status: 409 });
assert.equal(activeRemoval.details.reason_code, "active");
source.compose("restart", "app"); await source.ready();
assert.equal(source.sql("SELECT root_version FROM reference_pack_repositories WHERE repository_id='package_smoke.repo'"), "2");
completed("HTTP actor, idempotent replay, explicit activation, root rotation and restart");

for (const [name, reason] of [["rollback.tar", "metadata_rollback_detected"], ["bad-signature.tar", "signature_threshold_not_met"], ["incompatible.tar", "contract_incompatible"]]) {
  const state = published(source);
  const admitted = await upload(source, name, name);
  const terminal = await source.job(admitted, "failed");
  assert.equal(terminal.error_summary?.details?.reason_code, reason);
  assert.equal(published(source), state, `${name}: failed verification partially published`);
  assert.equal(source.sql(`SELECT count(*) FROM reference_pack_operations WHERE job_id='${id(admitted.job_id)}' AND terminal_at IS NOT NULL AND final_outcome IS NOT NULL`), "1");
  assert.equal(source.sql(`SELECT count(*) FROM reference_pack_events e JOIN reference_pack_operations o USING(operation_id) WHERE o.job_id='${id(admitted.job_id)}'`), "1");
}
completed("admitted failures retain terminal audit without partial publication");

// These are independent release admissions from the same historical snapshot,
// not a replay of one render identity. External release exercises the worker's
// determinism rerender; tokenized review exercises sensitive adjunct exclusion.
const renderedReleases = [];
function retainedPDF(stack, release) {
  const rows = JSON.parse(stack.sql(`SELECT coalesce(json_agg(json_build_object('sha256',file_sha256,'actual_sha256',encode(sha256(inline_bytes),'hex'),'bytes',size_bytes,'actual_bytes',octet_length(inline_bytes),'magic',encode(substring(inline_bytes from 1 for 5),'hex'),'storage',storage_kind)), '[]'::json) FROM reporting_render_bundle_files WHERE release_id='${id(release)}' AND bundle_path='deck.pdf' AND role='rendered_pdf' AND media_type='application/pdf'`));
  assert.equal(rows.length, 1, "release must retain exactly one PDF");
  const value = rows[0];
  assert.equal(value.storage, "database_inline");
  assert.equal(value.magic, "255044462d");
  assert.match(value.sha256, /^[0-9a-f]{64}$/);
  assert.equal(value.actual_sha256, value.sha256);
  assert.equal(value.actual_bytes, value.bytes);
  assert.ok(value.bytes > 1024);
  return {release_id: release, sha256: value.sha256, bytes: value.bytes};
}
for (const [txn, profile, scope] of [["render-review", "cartulary.redaction.tokenized_review", "internal_review"], ["render-external", "cartulary.redaction.external", "external_release"]]) {
  const admitted = await source.post("/api/v1/releases", txn, { snapshot_id: snapshot, template_id: "cartulary.report.default", template_version: "4", redaction_profile_id: profile, redaction_profile_version: "5", release_scope: scope, output_kind: "slidev", recipient_partition_refs:scope === "external_release" ? [recipientPartition] : [] }, { status: 202 });
  const terminal = await source.job(admitted);
  const release = id(terminal.result_summary.resource_refs.find((ref) => ref.kind === "release").id);
  assert.deepEqual(JSON.parse(source.sql(`SELECT bundle_manifest_json->'reference_packs' FROM reporting_render_bundles WHERE release_id='${release}'`)), JSON.parse(binding));
  renderedReleases.push(retainedPDF(source, release));
  writeFileSync(path.join(artifacts, "rendered-releases.json"), JSON.stringify({snapshot_id:snapshot, reference_pack_set_id:selected, releases:renderedReleases}, null, 2));
}
const pinned = await source.action(2, "remove", { status: 409 });
assert.equal(pinned.details.reason_code, "pinned");
completed("production worker renders historical review and external PDFs with pin-protected removal");

// A distinct disposable Compose project is the portability destination. It has
// its own database, bucket, volumes, trust bootstrap and bootstrap administrator.
const destinationWork = path.join(work, "destination");
command(path.join(work,"release/assets/scripts/install.sh"),[destinationWork]);
for (const name of ["config.toml", "bootstrap-admin.json", "revisions-conflict-token-key-ring.json", "restore-verification-target.toml", "reference-pack-trust.json"]) {
  copyFileSync(path.join(work, name), path.join(destinationWork, name));
  chmodSync(path.join(destinationWork,name),0o644);
}
mkdirSync(path.join(destinationWork, "reference-pack-incoming"), { mode: 0o755 });
const portServer = (await import("node:net")).createServer();
await new Promise((resolve) => portServer.listen(0, "127.0.0.1", resolve));
const destinationPort = portServer.address().port;
await new Promise((resolve) => portServer.close(resolve));
const destinationOrigin = `https://127.0.0.1:${destinationPort}`;
writeFileSync(path.join(destinationWork, ".env"), readFileSync(path.join(work, ".env"), "utf8").replace(/^CARTULARY_MVP_COMPOSE_PROJECT_NAME=.*$/m, `CARTULARY_MVP_COMPOSE_PROJECT_NAME=${packageDestinationProject(project)}`).replace(/^CARTULARY_HTTP_PORT=.*$/m, `CARTULARY_HTTP_PORT=${destinationPort}`).replace(/^CARTULARY_PUBLIC_ORIGIN=.*$/m, `CARTULARY_PUBLIC_ORIGIN=${destinationOrigin}`));
const destination = deployment(destinationWork, packageDestinationProject(project), destinationOrigin);
destination.operate("start"); await destination.ready(); await login(destination);
const destinationBase = selection(destination);
const exportJob = await source.post("/api/v1/incident-bundles/export", "export", { incident_id: incidentID, optional_sections: ["snapshots"], reference_pack_mode: "embedded" }, { status: 202 });
const exported = await source.job(exportJob);
const bundleID = id(exported.result_summary.resource_refs[0].id);
const bundleRef = source.sql(`SELECT bundle_storage_ref FROM incident_bundle_exports WHERE bundle_id='${bundleID}'`);
assert.match(bundleRef, /^[a-zA-Z0-9_./-]+$/); assert.ok(!bundleRef.startsWith("/") && !bundleRef.split("/").includes(".."));
source.compose("cp", `app:/var/lib/cartulary/exports/${bundleRef}`, path.join(work, "portable.zip"));
const imported = await destination.post("/api/v1/incident-bundles/import", "import", {}, { status: 202, upload: { zip: true, bytes: readFileSync(path.join(work, "portable.zip")) } });
await destination.job(imported);
assert.equal(selection(destination), destinationBase, "portability transported source activation");
assert.equal(destination.sql("SELECT count(*) FROM reporting_snapshots"), "0", "portability fabricated native snapshots");
function portableMember(bundlePath) {
  assert.match(bundlePath, /^[a-zA-Z0-9_./-]+$/);
  assert.ok(!bundlePath.startsWith("/") && !bundlePath.split("/").some(part => part === "." || part === ".."));
  const retained = JSON.parse(destination.sql(`SELECT json_build_object('sha256',f.sha256,'bytes',f.size_bytes,'content',encode((SELECT string_agg(c.content,''::bytea ORDER BY c.chunk_ordinal) FROM reporting_imported_artifact_chunks c WHERE c.incident_id=f.incident_id AND c.bundle_path=f.bundle_path),'base64')) FROM reporting_imported_artifact_files f WHERE f.incident_id='${id(incidentID)}' AND f.bundle_path='${bundlePath}'`));
  const bytes = Buffer.from(retained.content, "base64");
  assert.equal(bytes.length, retained.bytes);
  assert.equal(createHash("sha256").update(bytes).digest("hex"), retained.sha256);
  return bytes;
}
const portableCatalog = JSON.parse(portableMember("ext/snapshots/catalog.json").toString("utf8"));
assert.equal(portableCatalog.snapshots.length, 1);
assert.deepEqual(portableCatalog.releases.map(value => value.release_id).sort(), renderedReleases.map(value => value.release_id).sort());
for (const rendered of renderedReleases) {
  const portablePath = `ext/snapshots/releases/${id(rendered.release_id)}/files/deck.pdf`;
  const retained = portableMember(portablePath);
  assert.equal(createHash("sha256").update(retained).digest("hex"), rendered.sha256);
  assert.equal(retained.length, rendered.bytes);
}
assert.equal(destination.sql("SELECT count(*) FROM reporting_imported_artifact_files WHERE bundle_path LIKE 'ext/snapshots/releases/%/files/internal/%'"), "0");
assert.equal(portableCatalog.schema_id, "cartulary.reporting_portable_artifacts.v3");
assert.equal(portableCatalog.snapshots[0].snapshot_id, snapshot);
const portableCapturePath = portableCatalog.snapshots[0].source_capture_path;
assert.equal(portableCapturePath, `ext/snapshots/${snapshot}/source-capture.json`);
assert.deepEqual(JSON.parse(portableMember(portableCapturePath).toString("utf8")).reference_packs, JSON.parse(binding));
assert.equal(destination.sql("SELECT count(*) FROM reference_pack_candidates WHERE pack_key='enrichment.tor' AND pack_version='2' AND health='verified_available'"), "1");
completed("destination-trusted portability preserves history without activation");

// Capture and export the complete consumer state through installed entrypoints.
const backup = JSON.parse(source.operate("backup-create"));
assert.equal(backup.result,"succeeded"); await source.ready();
const verified = JSON.parse(source.operate("restore-verify-due"));
assert.equal(verified.result,"succeeded");assert.equal(verified.backup_set_id,backup.backup_set_id);
assert.equal(source.sql("SELECT count(*) FROM reporting_snapshots","cartulary_restore_verify"),"0");
const transfers=path.join(work,"independent-transfers");mkdirSync(transfers,{mode:0o777});chmodSync(transfers,0o777);
const exportedBackup=JSON.parse(source.operate("backup-export",path.join(transfers,"fresh")));
assert.equal(exportedBackup.backup_set_id,backup.backup_set_id);
completed("installed complete encrypted export and determinate verification reset");

// This version is created after backup and never pinned by a consumer.
await source.job(await upload(source, "collectable.tar", "collectable"));
const refs = source.sql("SELECT o.storage_ref FROM reference_pack_objects o JOIN reference_pack_object_refs r USING(object_id) JOIN reference_pack_versions v ON o.sha256=v.manifest_sha256 WHERE r.owner_kind='version' AND v.pack_key='enrichment.tor' AND v.pack_version='7'").split("\n");
assert.ok(refs.length > 0 && refs[0]);
await source.action(7, "remove"); source.compose("restart", "app"); await source.ready();
for (const ref of refs) {
  assert.match(ref, /^[a-zA-Z0-9_./-]+$/); assert.ok(!ref.startsWith("/") && !ref.split("/").includes(".."));
  assert.equal(source.sql(`SELECT available FROM reference_pack_objects WHERE storage_ref='${ref}'`), "f");
  const result = spawnSync("docker", ["cp", `${source.compose("ps", "-q", "app")}:/var/lib/cartulary/reference-packs/${ref}`, path.join(work, "unexpected-object")], { encoding: "utf8", timeout: 30000 });
  assert.notEqual(result.status, 0, "unreferenced extracted object survived collection");
}
completed("unpinned removal and physical collection");

// Inject definitive loss into this test allocation only, then exercise the
// consumer boundary and readiness. No retained deployment is selectable.
const lostRef = source.sql("SELECT o.storage_ref FROM reference_pack_objects o JOIN reference_pack_versions v ON o.sha256=v.manifest_sha256 WHERE v.pack_key='type_registry.host' AND o.available LIMIT 1");
assert.match(lostRef, /^[a-zA-Z0-9_./-]+$/); assert.ok(!lostRef.startsWith("/") && !lostRef.split("/").includes(".."));
const helperImage = command("docker", ["inspect", "--format", "{{.Config.Image}}", source.compose("ps", "-q", "postgres")]);
command("docker", ["run", "--rm", "--label", `com.docker.compose.project=${project}`, "--entrypoint", "sh", "-v", `${project}_cartulary-reference-packs:/data`, helperImage, "-c", 'rm -- "/data/$1"', "sh", lostRef]);
await source.post("/api/v1/snapshots", "loss", { incident_id: incidentID }, { status: 409 });
await source.ready(503);
assert.equal(source.sql("SELECT count(*) FROM reference_pack_current_set WHERE pack_set_id IS NULL"), "1");
completed("required-content loss fails consumer admission and readiness");

// Original services, original volumes and source configuration are unavailable.
// A new installation must not inherit the earlier target's host proof state.
const exportHash=createHash("sha256").update(readFileSync(path.join(work,"portable.zip"))).digest("hex");
source.compose("down","--volumes","--remove-orphans");
unlinkSync(path.join(work,"config.toml"));unlinkSync(path.join(work,".env"));
destination.compose("down","--volumes","--remove-orphans");
const recoveredWork=path.join(work,"recovered");
command(path.join(destinationWork,"release/assets/scripts/install.sh"),[recoveredWork]);
for(const name of [".env","config.toml","bootstrap-admin.json","restore-verification-target.toml","revisions-conflict-token-key-ring.json","reference-pack-trust.json"]) {
  copyFileSync(path.join(destinationWork,name),path.join(recoveredWork,name));
  chmodSync(path.join(recoveredWork,name),name===".env"?0o600:0o644);
}
mkdirSync(path.join(recoveredWork,"reference-pack-incoming"),{mode:0o755});
const recovered=deployment(recoveredWork,packageDestinationProject(project),destinationOrigin);
const retryID=randomUUID();
const restoreArgs=["restore-bundle",path.join(transfers,"fresh"),backup.backup_set_id,"--operation-id",retryID];
const restored=JSON.parse(recovered.operate(...restoreArgs));
assert.equal(restored.result,"succeeded");
assert.deepEqual(JSON.parse(recovered.operate(...restoreArgs)),restored,"exact terminal replay changed");
assert.deepEqual(JSON.parse(recovered.sql(bindingSQL)),JSON.parse(binding));
for (const rendered of renderedReleases) assert.deepEqual(retainedPDF(recovered, rendered.release_id), rendered);
assert.equal(recovered.sql("SELECT root_version FROM reference_pack_repositories WHERE repository_id='package_smoke.repo'"),"2");
assert.equal(recovered.sql("SELECT count(*) FROM backup_sets"),"0","restore fabricated backup freshness");
const restoredExportHash=command("docker",["run","--rm","--label",`com.docker.compose.project=${packageDestinationProject(project)}`,"--entrypoint","sha256sum","-v",`${packageDestinationProject(project)}_cartulary-exports:/data:ro`,helperImage,`/data/${bundleRef}`]).split(" ")[0];
assert.equal(restoredExportHash,exportHash);
recovered.operate("start");await recovered.ready();
assert.equal(recovered.sql("SELECT count(*) FROM backup_sets WHERE consistency_point_at > now()-interval '24 hours'"),"1");
assert.deepEqual(JSON.parse(recovered.sql(bindingSQL)),JSON.parse(binding));
copyFileSync(path.join(work,"client-probe"),path.join(recoveredWork,"client-probe"));
// The client probe uses the independent target's explicitly provisioned TLS trust.
mkdirSync(path.join(recoveredWork,"tls"));copyFileSync(path.join(work,"tls/ca.pem"),path.join(recoveredWork,"tls/ca.pem"));
// Auth's Recovery contribution invalidates operational sessions. Credentials
// and the separately held MFA factor establish a new post-restore session.
assert.equal((await fetch(destinationOrigin+"/api/v1/auth/session",{headers:{Cookie:source.cookieHeader()},signal:AbortSignal.timeout(10000)})).status,401);
await recovered.request("/api/v1/auth/login",{...adminCredentials,second_factor:{kind:"totp",assertion:{code:totp(retainedFactors.get(source))}}});
assert.equal((await recovered.request("/api/v1/auth/session")).user_id,actor);
writeFileSync(path.join(artifacts,"source-loss-client.json"),JSON.stringify(clientProbe(recoveredWork,destinationOrigin,{cookie:recovered.cookieHeader(),incident:incidentID}),null,2));
writeFileSync(path.join(artifacts,"recovery.json"),JSON.stringify({backup_set_id:backup.backup_set_id,restore_result:restored.result,snapshot_id:snapshot,pack_set_id:selected,rendered_releases:renderedReleases,source_services_destroyed:true,source_configuration_removed:true,exact_retry:true,fresh_backup_gate:true,prior_session_rejected:true,fresh_mfa_session:true}));
completed("source-loss restore preserves historical trust, pins, exports, workbook and exact retry");
