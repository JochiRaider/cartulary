// Synthetic image/tool boundaries for the real package producer and native owner.
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { createHash } from "node:crypto";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { cryptographicBuildReceipt } from "../../harness/test-support/documents.mjs";

const repoRoot = path.resolve(import.meta.dirname, "../../..");
const hash = bytes => createHash("sha256").update(bytes).digest("hex");
export const imageIDs = ["1", "2", "3"].map(value => `sha256:${value.repeat(64)}`);
export const borrowedContainer = "f".repeat(64);
export const borrowedTags = { "borrowed:stable": `sha256:${"b".repeat(64)}`, [`cartulary/local:sha256-${"b".repeat(64)}`]: `sha256:${"b".repeat(64)}` };
function write(file, value, mode = 0o600) {
 fs.mkdirSync(path.dirname(file), { recursive: true });
 fs.writeFileSync(file, typeof value === "object" && !Buffer.isBuffer(value) ? JSON.stringify(value) : value, { mode });
}
export function createPackageProducerFixture(directory, scenario) {
 const source = path.join(directory, "source"), bin = path.join(directory, "bin"), data = path.join(directory, "data");
 for (const name of [source, bin, data]) fs.mkdirSync(name, { recursive: true });
 for (const name of ["server", "migrate", "operator"]) {
  const bytes = Buffer.from(`independent ${name} binary fixture\n`);
  write(path.join(source, "build/bin", name), bytes);
  write(path.join(source, "build/bin", `${name}.crypto.json`), cryptographicBuildReceipt({
   binary_sha256: hash(bytes), toolchain: "go1.27.3", selector: "v1.0.0-c2097c7c", service_version: "v1.0.0", archive_sha256: "a".repeat(64),
   build_info: { GoVersion: "go1.27.3", Path: `example.test/${name}`, Main: { Path: "example.test/module", Version: "(devel)" }, Settings: [{ Key: "GOFIPS140", Value: "v1.0.0-c2097c7c" }] } }));
 }
 const renderer = path.join(source, "build/report-renderer"), bytes = Buffer.from("renderer fixture"), launcher = Buffer.from("sandbox launcher fixture");
 const manifest = { schema_id: "cartulary.reporting_runtime_installation.v1", platform: "linux/amd64", node_version: "1.0.0", package_manager: "pnpm@1.0.0", chromium_version: "synthetic", bubblewrap_version: "1.0.0",
  lockfile_sha256: hash(bytes), package_store_digest: hash(bytes), font_manifest_sha256: hash(bytes), chromium_executable_sha256: hash(bytes), chromium_executable_path: "runtime/browser/chrome-headless-shell",
  packages: Object.fromEntries(["@slidev/cli", "@slidev/theme-default", "markdown-it", "mermaid", "pdf-lib", "playwright-chromium"].map(name => [name, "1.0.0"])),
  files: [{ path: "bin/cartulary-render-sandbox", sha256: hash(launcher) }, { path: "runtime/executable", sha256: hash(bytes) }] };
 const encoded = Buffer.from(JSON.stringify(manifest)), digest = hash(encoded);
 write(path.join(renderer, `${digest}.json`), encoded);
 write(path.join(renderer, `${digest}.root/bin/cartulary-render-sandbox`), launcher, 0o555);
 write(path.join(renderer, `${digest}.root/runtime/executable`), bytes, 0o555);
 write(path.join(renderer, "installation.json"), { schema_id: "cartulary.reporting_runtime_receipt.v1", manifest_sha256: digest, root: `${digest}.root`, manifest: `${digest}.json` });
 const deploy = path.join(source, "deploy/mvp");
 for (const name of ["Containerfile", "application-seccomp.v1.json", ".env.example", "config.toml.example", "bootstrap-admin.json.example", "revisions-conflict-token-key-ring.json.example", "restore-verification-target.toml.example", "reference-pack-administration.toml.example", "postgres-entrypoint.sh", "postgres-hba.conf", "postgres-ident.conf", "postgres-provision.sh", "postgres-provision.sql", "seaweed-entrypoint.sh"]) write(path.join(deploy, name), "fixture\n");
 for (const name of ["docker-compose.yml", "docker-compose.reference-packs.yml"]) write(path.join(deploy, name), "services:\n  app:\n    image: ${CARTULARY_PACKAGE_APPLICATION_IMAGE:?immutable release required}\n  postgres:\n    image: docker.io/library/postgres:fixture\n  seaweed:\n    image: docker.io/seaweedfs/seaweedfs:fixture\n");
 for (const name of ["release-verify.sh", "install.sh"]) write(path.join(deploy, "scripts", name), fs.readFileSync(path.join(repoRoot, "deploy/mvp/scripts", name)), 0o755);
 fs.mkdirSync(path.join(deploy, "systemd"));
 const tar = (directory, archive, names) => {
  const result = spawnSync("tar", ["-cf", archive, "-C", directory, ...names], { encoding: "utf8", timeout: 10000 });
  assert.ifError(result.error); assert.equal(result.status, 0, result.stderr);
 };
 const configs = {};
 for (const [index, role] of ["application", "postgres", "seaweedfs"].entries()) {
  const config = JSON.stringify({ os: "linux", architecture: "amd64", rootfs: { diff_ids: [`sha256:${String(index + 4).repeat(64)}`] } });
  const configID = hash(config), staging = path.join(data, role);
  write(path.join(staging, `${configID}.json`), config);
  write(path.join(staging, "manifest.json"), [{ Config: `${configID}.json`, Layers: [] }]);
  tar(staging, path.join(data, `${role}.tar`), ["manifest.json", `${configID}.json`]);
  configs[role] = configID;
 }
 write(path.join(data, "filesystem/LICENSE"), "fixture copyright and permission\n");
 tar(path.join(data, "filesystem"), path.join(data, "filesystem.tar"), ["LICENSE"]);
 const state = path.join(directory, "state.json"), control = path.join(directory, "control.json"), log = path.join(directory, "calls.jsonl");
 // The Go command's side of the fixture: a distribution, a module cache and
 // each binary's build information. Each binary names one module that no
 // other names. An upper-case letter of a module's path is written in the
 // cache as "!" and its lower-case form. The module under the main module's
 // path is the fixture repository's own, and a replaced module is the one
 // that replaced it: neither is in the cache under its own name.
 const goroot = path.join(data, "goroot"), moduleCache = path.join(data, "modcache");
 for (const [file, text] of Object.entries({
  "LICENSE": "distribution license\n", "PATENTS": "distribution patents\n", "VERSION": "go1.27.3\n",
 })) write(path.join(goroot, file), text, 0o444);
 for (const [file, text] of Object.entries({
  "example.test/!fixture/lib@v1.2.3/LICENSE": "lib license\n", "example.test/!fixture/lib@v1.2.3/NOTICE.txt": "lib notice\n",
  "example.test/!fixture/lib@v1.2.3/lib.go": "package lib\n", "example.test/!fixture/lib@v1.2.3/license.go": "package lib\n",
  "example.test/!fixture/lib@v1.2.3/internal/LICENSE": "a nested file is not the module's\n",
  "example.test/second@v0.1.0/COPYING": "second copying\n", "example.test/second@v0.1.0/PATENTS": "second patents\n",
  "example.test/second@v0.2.0/LICENSE-MIT": "another version's license\n",
  "example.test/third@v2.0.0+incompatible/LICENCE-APACHE": "third licence\n", "example.test/third@v2.0.0+incompatible/AUTHORS": "third authors\n",
  "example.test/x/sys@v0.50.0/LICENSE": "sys license\n",
  "example.test/bare@v1.0.0/bare.go": "package bare\n",
 })) write(path.join(moduleCache, file), text, 0o444);
 fs.symlinkSync("bare.go", path.join(moduleCache, "example.test/bare@v1.0.0/LICENSE"));
 const dependency = (modulePath, version) => ({ Path: modulePath, Version: version, Sum: "h1:fixture" });
 const lib = dependency("example.test/Fixture/lib", "v1.2.3"), own = dependency("example.test/module/inner", "v0.0.1");
 const replaced = { ...dependency("example.test/replaced", "v9.9.9"), Replace: dependency("example.test/second", "v0.1.0") };
 const builds = { server: [lib, own], migrate: [lib, replaced], operator: [own, dependency("example.test/third", "v2.0.0+incompatible")], "cartulary-render-sandbox": [dependency("example.test/x/sys", "v0.50.0")] };
 write(state, { tags: { ...borrowedTags }, containers: { [borrowedContainer]: { Id: borrowedContainer, Name: "/borrowed", Config: { Labels: {} } } }, source, data, configs, stages: [], goroot, builds, licenses: null });
 write(control, { scenario }); write(log, "");
 const program = fileURLToPath(import.meta.url);
 for (const name of ["docker", "syft", "go"]) write(path.join(bin, name), `#!${process.execPath}\nimport { runPackageFixtureTool } from ${JSON.stringify(`file://${program}`)};\nrunPackageFixtureTool(${JSON.stringify(name)});\n`, 0o700);
 return { source, state, control, log, archiveRoot: path.join(directory, "archives"), environment: { PATH: `${bin}:${process.env.PATH}`, GO: path.join(bin, "go"), GO_MOD_CACHE_DIR: moduleCache, SYFT_BIN: path.join(bin, "syft"), PACKAGE_FIXTURE_STATE: state, PACKAGE_FIXTURE_CONTROL: control, PACKAGE_FIXTURE_LOG: log } };
}
// What the image producer stages for the fixture's binaries: the
// distribution's two texts, and each license file at the root of a module a
// binary names. A Go source file, a nested file, a file of another name,
// another version of a module and the fixture repository's own module give
// nothing.
export const stagedLicenseTexts = Object.freeze({
 "go/LICENSE": "distribution license\n", "go/PATENTS": "distribution patents\n",
 "modules/example.test/Fixture/lib@v1.2.3/LICENSE": "lib license\n", "modules/example.test/Fixture/lib@v1.2.3/NOTICE.txt": "lib notice\n",
 "modules/example.test/second@v0.1.0/COPYING": "second copying\n", "modules/example.test/second@v0.1.0/PATENTS": "second patents\n",
 "modules/example.test/third@v2.0.0+incompatible/LICENCE-APACHE": "third licence\n",
 "modules/example.test/x/sys@v0.50.0/LICENSE": "sys license\n",
});
// Every file under directory, by its path, with its content and mode.
export function tree(directory, prefix = "") {
 return Object.fromEntries(fs.readdirSync(directory, { withFileTypes: true }).sort((a, b) => (a.name < b.name ? -1 : 1)).flatMap(entry => {
  const relative = prefix ? `${prefix}/${entry.name}` : entry.name, file = path.join(directory, entry.name);
  assert.equal(fs.statSync(file).mode & 0o777, entry.isDirectory() ? 0o755 : 0o644, `${relative} is readable by the image's users`);
  return entry.isDirectory() ? Object.entries(tree(file, relative)) : [[relative, fs.readFileSync(file, "utf8")]];
 }));
}
export function runPackageFixtureTool(tool) {
 const args = process.argv.slice(2), state = JSON.parse(fs.readFileSync(process.env.PACKAGE_FIXTURE_STATE)), { scenario } = JSON.parse(fs.readFileSync(process.env.PACKAGE_FIXTURE_CONTROL));
 if (tool === "go") {
  // The Go command reads a binary's build information and names its own
  // distribution. Its calls are not the engine's and are not logged.
  if (args.join(" ") === "env -json GOROOT") { process.stdout.write(JSON.stringify({ GOROOT: state.goroot }) + "\n"); return; }
  if (args[0] === "version" && args[1] === "-m" && args[2] === "-json" && args.length === 4) {
   const name = path.basename(args[3]), dependencies = [...state.builds[name]];
   // A binary built from a module that holds no license file, and from one
   // the module cache does not hold.
   if (name === "server" && scenario === "module_without_license") dependencies.push({ Path: "example.test/bare", Version: "v1.0.0", Sum: "h1:fixture" });
   if (name === "cartulary-render-sandbox" && scenario === "module_not_cached") dependencies.push({ Path: "example.test/absent", Version: "v3.0.0", Sum: "h1:fixture" });
   process.stdout.write(JSON.stringify({ GoVersion: "go1.27.3", Path: `example.test/module/cmd/${name}`, Main: { Path: "example.test/module", Version: "(devel)" }, Deps: dependencies, Settings: [{ Key: "GOFIPS140", Value: "v1.0.0-c2097c7c" }] }) + "\n");
   return;
  }
  if (args[0] === "version" && args[1] === "-m" && args.length === 3) { process.stdout.write("mod github.com/anchore/syft v1.44.0 fixture\n"); return; }
  throw new Error("unhandled fixture Go command");
 }
 fs.appendFileSync(process.env.PACKAGE_FIXTURE_LOG, JSON.stringify([tool, ...args]) + "\n");
 const save = () => write(process.env.PACKAGE_FIXTURE_STATE, state);
 const output = value => process.stdout.write(typeof value === "string" ? value + "\n" : JSON.stringify(value) + "\n");
 const die = () => { process.kill(process.ppid, "SIGKILL"); process.exit(0); };
 const fail = () => { process.stderr.write("private fixture failure\n"); process.exit(1); };
 const referenceID = reference => state.tags[reference] ?? (imageIDs.includes(reference) ? reference : reference.includes("postgres") ? imageIDs[1] : reference.includes("seaweedfs") ? imageIDs[2] : null);
 if (tool === "syft") {
  const role = path.basename(args[1], ".tar");
  output({ descriptor: { name: "syft", version: "1.44.0" }, source: { type: "image", metadata: { imageID: `sha256:${state.configs[role]}` } }, artifacts: [{ id: role, name: role, version: "1.0.0", type: "binary", licenses: [] }] }); return;
 }
 if (args[0] === "info") { output(args.at(-1) === "{{.ID}}" ? "fixture-package-engine" : "linux/amd64"); return; }
 if (args[0] === "ps") {
  const expression = args[args.indexOf("--filter") + 1];
  const name = expression.slice("name=^/".length, -1);
  output(Object.values(state.containers).filter(value => value.Name === `/${name}`).map(value => value.Id).join("\n")); return;
 }
 if (args[0] === "image" && args[1] === "ls") { output(state.tags[args.at(-1).slice("reference=".length)] ?? ""); return; }
 if (args[0] === "buildx" && args[1] === "build") {
  // The build is reproducible by its options: no attestations, one epoch,
  // rewritten timestamps (TH-HARNESS-REQ-884).
  const output = args[args.indexOf("--output") + 1];
  assert.deepEqual(args.slice(2, 8), ["--platform", "linux/amd64", "--provenance=false", "--sbom=false", "--build-arg", "SOURCE_DATE_EPOCH=0"]);
  assert.match(output, /^type=docker,name=cartulary\/package-build:[a-f0-9-]{36},rewrite-timestamp=true$/u);
  // What the context holds for the image file to copy as license texts.
  state.stages.push(path.dirname(args.at(-1))); state.licenses = tree(path.join(args.at(-1), "build/licenses")); save();
  if (scenario === "death_pending") die();
  state.tags[output.slice("type=docker,name=".length, -",rewrite-timestamp=true".length)] = imageIDs[0]; save();
  if (scenario === "death_build") die();
  if (scenario === "lost_build") fail();
  return;
 }
 if (args[0] === "tag") { assert.equal(referenceID(args[1]), imageIDs[0]); state.tags[args[2]] = args[1]; save(); return; }
 if (args[0] === "pull" || args[0] === "image" && args[1] === "load") return;
 if (args[0] === "image" && args[1] === "inspect") {
  const id = referenceID(args.at(-1)); if (!id) fail();
  if (args.includes("--format")) { output(args.includes("{{.Id}}") ? id : `${id} linux/amd64`); return; }
  output([{ Id: id, Os: "linux", Architecture: "amd64", RootFS: { Layers: [`sha256:${String(imageIDs.indexOf(id) + 4).repeat(64)}`] } }]); return;
 }
 if (args[0] === "image" && args[1] === "save") {
  const role = ["application", "postgres", "seaweedfs"][imageIDs.indexOf(referenceID(args.at(-1)))];
  fs.copyFileSync(path.join(state.data, `${role}.tar`), args[args.indexOf("--output") + 1]); return;
 }
 if (args[0] === "create") {
  const labels = {};
  for (let index = 0; index < args.length; index++) if (args[index] === "--label") { const [key, value] = args[++index].split("="); labels[key] = value; }
  const role = labels["cartulary.package.role"], id = String(["application", "postgres", "seaweedfs"].indexOf(role) + 7).repeat(64);
  assert.match(id, /^[789]{64}$/u);
  state.containers[id] = { Id: id, Name: `/${args[args.indexOf("--name") + 1]}`, Config: { Labels: labels } }; save();
  if (scenario === "death_create") die();
  if (["lost_create", "all_cleanup_fail"].includes(scenario)) fail();
  output(scenario === "malformed_create" ? "--all" : id); return;
 }
 if (args[0] === "inspect") { output(state.containers[args.at(-1)]); return; }
 if (args[0] === "cp") { fs.copyFileSync(path.join(state.source, "build/bin", args[1].split("cartulary-").at(-1)), args[2]); return; }
 if (args[0] === "export") { fs.copyFileSync(path.join(state.data, "filesystem.tar"), args[args.indexOf("--output") + 1]); return; }
 if (args[0] === "rm") {
  const id = args.at(-1); assert.notEqual(id, borrowedContainer);
  if (["cleanup_fail", "all_cleanup_fail"].includes(scenario)) fail();
  delete state.containers[id]; save(); return;
 }
 if (args[0] === "image" && args[1] === "rm") {
  assert.match(args[2], /^cartulary\/(?:package-build:|local:sha256-)/u);
  assert.equal(Object.hasOwn(borrowedTags, args[2]), false, "a borrowed tag is never removed");
  if (scenario === "all_cleanup_fail") fail();
  delete state.tags[args[2]]; save(); return;
 }
 throw new Error("unhandled fixture command");
}

// The worker owns the actual native runtime; forced death bypasses all JS cleanup.
export const packageWorkerScript = `
import fs from "node:fs";
import { createRuntime } from ${JSON.stringify(new URL("../../harness/runtime/session-client.mjs", import.meta.url).href)};
import { produce, produceImage, inspect, unpack } from ${JSON.stringify(new URL("../package-release.mjs", import.meta.url).href)};
const options = JSON.parse(process.env.PACKAGE_FIXTURE_OPTIONS);
const runtime = createRuntime(options.runtime);
fs.writeFileSync(options.identity, JSON.stringify({root:runtime.root,leaseID:runtime.leaseID}));
Object.assign(process.env, runtime.producerEnvironment());
let failure;
try {
 if(options.operation === "inspect") inspect(options.producer);
 else if(options.operation === "unpack") unpack(options.destination, options.producer);
 else if(options.operation === "image") produceImage({ sourceRoot: options.producer.sourceRoot });
 else produce(options.producer);
}
catch(error) { failure = error; }
try { runtime.close(); } catch(error) { if(!failure) failure=error; }
fs.writeFileSync(options.result, JSON.stringify({failed:!!failure,reason:failure?.failure_reason??null,module:failure?.license_module??null,
 cleanup:failure?.cleanupFailures?.map(value=>value.cleanup_step)??[]}));
process.exitCode=failure?1:0;
`;
