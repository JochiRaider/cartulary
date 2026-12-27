// One Make-owned producer. Qualification consumes its immutable archive verbatim.
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { spawnSync } from "node:child_process";
import { chmodSync, copyFileSync, lstatSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, renameSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";

import { publicExitCodeForFailure } from "../harness/contract/failure-taxonomy.mjs";
import { validateSchemaSync } from "../harness/contract/schema-registry.mjs";
import { assertSchema } from "../harness/contract/schema-validation.mjs";
import { beginStage, recordWork } from "../harness/runtime/unit-execution-record.mjs";
import { CommandFailure, reportCommandFailure } from "../harness/runtime/command-failure.mjs";
import { borrowRuntime } from "../harness/runtime/session-client.mjs";
import { containerRoles, imageRoles, reservePackageResources } from "./package-resources.mjs";
import { stageRendererInstallation } from "../report-renderer/stage-installation.mjs";
import { stageGoLicenseTexts } from "./go-license-texts.mjs";
import { packageReceiptRoot, packageRunContext, publishPackageEvidence, readPackageJSON, readPackageReceipt } from "./package-identity.mjs";
import { collectPackageArchives, hashPackageFile as hashFile, preparePackageArchiveDirectory, publishPackageArchive, withVerifiedPackageArchive } from "./package-archive.mjs";
import validateApplicationImageReceipt from "../harness/contract/generated/schema-validators/validateCartularyApplicationImageReceipt.cjs";
import validateCryptographicBuildReceipt from "../harness/contract/generated/schema-validators/validateCartularyCryptographicBuildReceipt.cjs";
import validateDistributionNotices from "../harness/contract/generated/schema-validators/validateCartularyDistributionNotices.cjs";
import validateImageInventoryTool from "../harness/contract/generated/schema-validators/validateCartularyImageInventoryTool.cjs";
import validateLocalReleaseInspection from "../harness/contract/generated/schema-validators/validateCartularyLocalReleaseInspection.cjs";
import validateLocalReleaseManifest from "../harness/contract/generated/schema-validators/validateCartularyLocalReleaseManifest.cjs";
import validateLocalReleaseReceipt from "../harness/contract/generated/schema-validators/validateCartularyLocalReleaseReceipt.cjs";

const root = path.resolve(import.meta.dirname, "../..");
const packageArchiveRoot = path.join(root, ".cartulary/release-artifacts/packages");
const sha = (bytes) => createHash("sha256").update(bytes).digest("hex");
function run(command, args, options = {}) {
  const result = spawnSync(command, args, { cwd: root, encoding: "utf8", timeout: 600000, maxBuffer: 64 * 1024 * 1024, ...options });
  assert.equal(result.status, 0, `${path.basename(command)} failed: ${String(result.stderr || result.error || "").slice(-2000)}`);
  return result.stdout.trim();
}
function write(file, value) { if(value.schema_id?.startsWith("cartulary.")) validateSchemaSync(value.schema_id,value); mkdirSync(path.dirname(file), { recursive: true }); writeFileSync(file, JSON.stringify(value, null, 2) + "\n", { mode: 0o644 }); chmodSync(file,0o644); }
function copy(source, destination) { mkdirSync(path.dirname(destination), { recursive: true }); copyFileSync(source, destination); chmodSync(destination, source.endsWith(".sh") ? 0o755 : 0o644); }
function files(directory, prefix = "") {
  return readdirSync(directory).sort().flatMap((name) => {
    const rel = prefix ? `${prefix}/${name}` : name;
    const file = path.join(directory, name), info = lstatSync(file);
    assert.ok(!info.isSymbolicLink() && info.nlink === (info.isDirectory() ? info.nlink : 1));
    return info.isDirectory() ? files(file, rel) : [{ path: rel, size_bytes: info.size, sha256: hashFile(file), mode: (info.mode & 0o777).toString(8) }];
  });
}
function imageInfo(reference) {
  const [image] = JSON.parse(run("docker", ["image", "inspect", reference]));
  assert.equal(`${image.Os}/${image.Architecture}`, "linux/amd64");
  assert.match(image.Id, /^sha256:[a-f0-9]{64}$/);
  return image;
}

export function finalizePackageResources({ allocation, stage, runtime }, primary) {
  const failures = allocation?.releaseAll() ?? [];
  const attempt = (step, action) => {
    try { action(); }
    catch (cause) {
      failures.push(Object.assign(new CommandFailure("package producer cleanup failed", {
        failure_class: "harness", failure_reason: "cleanup_error",
      }, { cause }), { cleanup_step: step }));
    }
  };
  if (stage) attempt("stage", () => rmSync(stage, { recursive: true, force: true }));
  if (runtime) attempt("runtime_handle", () => runtime.close());
  if (failures.length) {
    if (primary) (primary.cleanupFailures ??= []).push(...failures);
    else throw Object.assign(new CommandFailure("package producer cleanup failed", {
      failure_class: "harness", failure_reason: "cleanup_error",
    }, { cause: new AggregateError(failures) }), { cleanupFailures: failures });
  }
}

// The application image has its own producer (TH-HARNESS-REQ-884, G156, G157).
// It is a function of its inputs: the Containerfile, the three binaries, the
// license texts of the Go binaries it holds, the reporting-runtime
// installation and the build's fixed options. The texts follow from the
// binaries, the Go module cache and the Go distribution, so the key holds the
// code that stages them (go-license-texts.mjs) and not the texts. The build
// attaches no attestation and rewrites every timestamp to one epoch, so two
// builds of one context give one image ID whether or not a layer was cached.
// The receipt names the image those inputs gave; the package producer reads
// it and builds nothing.
const applicationImageReceipt = ".cartulary/release-artifacts/application-image.json";
const imageBuildEpoch = "0";
const imageRuntimeRoots = Object.freeze(["backups", "exports", "reference-packs", "tmp"]);

function applicationImageKey(sourceRoot) {
  const runtime = JSON.parse(readFileSync(path.join(sourceRoot, "build/report-renderer/installation.json"), "utf8"));
  return sha(JSON.stringify({
    platform: "linux/amd64", epoch: imageBuildEpoch, attestations: false,
    containerfile: hashFile(path.join(sourceRoot, "deploy/mvp/Containerfile")),
    binaries: ["server", "migrate", "operator"].map((binary) => [binary, hashFile(path.join(sourceRoot, "build/bin", binary))]),
    license_texts: hashFile(path.join(import.meta.dirname, "go-license-texts.mjs")),
    reporting_runtime: runtime.manifest_sha256, runtime_roots: imageRuntimeRoots,
  }));
}

// The producer bounds what it leaves in the engine (TH-HARNESS-REQ-885): the
// images of its last three sets of inputs, newest first. recentImages is the
// list after `reference` is built, and the references it drops.
const recentImageBound = 3;
export function recentImages(previous, reference) {
  const recent = [reference, ...previous.filter((earlier) => earlier !== reference)];
  return { recent: recent.slice(0, recentImageBound), dropped: recent.slice(recentImageBound) };
}

// The receipt the image producer left, or null when there is none to trust.
function readApplicationImage(sourceRoot) {
  let receipt;
  try { receipt = JSON.parse(readFileSync(path.join(sourceRoot, applicationImageReceipt), "utf8")); }
  catch { return null; }
  return validateApplicationImageReceipt(receipt) ? receipt : null;
}
const presentImage = (reference) => {
  const found = spawnSync("docker", ["image", "inspect", "--format", "{{.Id}}", reference], { encoding: "utf8" });
  return found.status === 0 ? found.stdout.trim() : null;
};

export function produceImage({ sourceRoot = root } = {}) {
  const { runRoot } = packageRunContext();
  const runtime = borrowRuntime({ repoRoot: root, runRoot });
  let allocation, stage, primary;
  try {
    const key = applicationImageKey(sourceRoot), prior = readApplicationImage(sourceRoot);
    // Why the image is built again goes to the unit's execution record (G160).
    let reason = "receipt_absent";
    if (prior) {
      if (prior.input_key !== key) reason = "inputs_changed";
      else if (presentImage(prior.reference) !== prior.image_id) reason = "image_absent";
      else {
        recordWork("application-image", "reused", "image_present");
        return prior;
      }
    }
    const workspace = runtime.producerPath("application-image");
    mkdirSync(workspace, { recursive: true, mode: 0o700 });
    stage = mkdtempSync(path.join(workspace, "stage-"));
    let endStage = beginStage("stage context");
    const context = path.join(stage, "image-context");
    mkdirSync(path.join(context, "build/bin"), { recursive: true });
    for (const binary of ["server", "migrate", "operator"]) copy(path.join(sourceRoot, "build/bin", binary), path.join(context, "build/bin", binary));
    copy(path.join(sourceRoot, "deploy/mvp/Containerfile"), path.join(context, "Containerfile"));
    for (const directory of imageRuntimeRoots) mkdirSync(path.join(context, "deploy/mvp/runtime-roots", directory), { recursive: true });
    const installation = stageRendererInstallation(path.join(sourceRoot, "build/report-renderer"), path.join(context, "build/report-renderer"));
    // The texts are those of the bytes the image will hold: the staged
    // binaries, and the sandbox launcher of the staged installation.
    stageGoLicenseTexts({
      go: process.env.GO || "go", moduleCache: process.env.GO_MOD_CACHE_DIR, destination: path.join(context, "build/licenses"),
      binaries: [...["server", "migrate", "operator"].map((binary) => path.join(context, "build/bin", binary)), path.join(context, "build/report-renderer", `${installation}.root`, "bin/cartulary-render-sandbox")],
    });
    allocation = reservePackageResources(runtime, imageRoles);
    const appTag = allocation.identity("build_tag").name;
    endStage();
    endStage = beginStage("build image");
    run("docker", ["buildx", "build", "--platform", "linux/amd64", "--provenance=false", "--sbom=false", "--build-arg", `SOURCE_DATE_EPOCH=${imageBuildEpoch}`,
      "--output", `type=docker,name=${appTag},rewrite-timestamp=true`, "--file", path.join(context, "Containerfile"), context]);
    const application = imageInfo(appTag);
    const reference = `cartulary/local:sha256-${application.Id.slice(7)}`;
    const existing = presentImage(reference);
    assert.ok(existing === null || existing === application.Id, "immutable application tag contaminated");
    run("docker", ["tag", application.Id, reference]);
    endStage();
    const { recent, dropped } = recentImages(prior?.recent ?? [], reference);
    const receipt = { schema_id: validateApplicationImageReceipt.schemaID, input_key: key, image_id: application.Id, reference, recent };
    assertSchema(validateApplicationImageReceipt, receipt);
    const receiptFile = path.join(sourceRoot, applicationImageReceipt);
    mkdirSync(path.dirname(receiptFile), { recursive: true });
    writeFileSync(`${receiptFile}.${process.pid}`, `${JSON.stringify(receipt, null, 2)}\n`, { mode: 0o644 });
    renameSync(`${receiptFile}.${process.pid}`, receiptFile);
    recordWork("application-image", "built", reason);
    // Only a tag this producer recorded is removed; one that is already gone
    // or still in use stays as it is.
    for (const stale of dropped) spawnSync("docker", ["image", "rm", stale], { encoding: "utf8" });
    return receipt;
  } catch (error) { primary = error; throw error; }
  finally { finalizePackageResources({ allocation, stage, runtime }, primary); }
}

export function produce({ sourceRoot = root, archiveRoot = packageArchiveRoot } = {}) {
  const { runRoot } = packageRunContext();
  const runtime = borrowRuntime({ repoRoot: root, runRoot });
  let allocation, stage, primary;
  try {
    preparePackageArchiveDirectory(archiveRoot);
    const workspace = runtime.producerPath("package-production");
    mkdirSync(workspace, { recursive: true, mode: 0o700 });
    stage = mkdtempSync(path.join(workspace, "stage-"));
    // The producer's stages go to the unit's execution record (G160).
    let endStage = beginStage("stage inputs");
    const payload = path.join(stage, "release"); mkdirSync(payload);
    const scanner = process.env.SYFT_BIN;
    assert.ok(scanner && path.isAbsolute(scanner), "Make must supply the pinned inventory tool");
    const scannerBuild = run(process.env.GO || "go", ["version", "-m", scanner]);
    assert.match(scannerBuild, /mod\s+github\.com\/anchore\/syft\s+v1\.44\.0\s/);
    write(path.join(payload,"inventories/scanner.json"), {schema_id:validateImageInventoryTool.schemaID, module:"github.com/anchore/syft", version:"v1.44.0", binary_sha256:hashFile(scanner)});
    // The image is its producer's: this one packages the image built from
    // exactly these inputs, and builds nothing.
    const image = readApplicationImage(sourceRoot);
    assert.ok(image && image.input_key === applicationImageKey(sourceRoot), "the application image was not built from these inputs");
    allocation = reservePackageResources(runtime, containerRoles);
    const application = imageInfo(image.reference);
    assert.equal(application.Id, image.image_id, "the application image changed after its producer ran");
    const immutableTag = image.reference;
    endStage();
    const source = path.join(sourceRoot, "deploy/mvp");
    const compose = readFileSync(path.join(source, "docker-compose.yml"), "utf8");
    const references = [...compose.matchAll(/^ {4}image: (docker\.io\/[^\n]+)$/gm)].map((m) => m[1]);
    assert.equal(references.length, 2);
    const images = [];
    const binaries = {};
    const notices = { schema_id: validateDistributionNotices.schemaID, review_disposition: "unestablished", images: [] };
    for (const [role, reference] of [["application", immutableTag], ["postgres", references[0]], ["seaweedfs", references[1]]]) {
      // A companion image is pinned by digest: the registry is asked only
      // when the image is absent.
      if (role !== "application" && presentImage(reference) === null) {
        endStage = beginStage(`${role} pull`);
        run("docker", ["pull", "--platform", "linux/amd64", reference]);
        endStage();
      }
      const info = imageInfo(reference);
      const archive = `images/${role}.tar`, inventory = `inventories/${role}.syft.json`;
      mkdirSync(path.join(payload, "images"), { recursive: true });
      mkdirSync(path.join(payload, "inventories"), { recursive: true });
      endStage = beginStage(`${role} save`);
      run("docker", ["image", "save", "--output", path.join(payload, archive), reference]);
      endStage();
      chmodSync(path.join(payload, archive), 0o644);
      const entries=JSON.parse(run("tar",["-xOf",path.join(payload,archive),"manifest.json"]));
      assert.equal(entries.length,1,"image archive must contain one selected image");
      assert.match(entries[0].Config,/^(?:blobs\/sha256\/)?[a-f0-9]{64}(?:\.json)?$/);
      const configBytes=spawnSync("tar",["-xOf",path.join(payload,archive),entries[0].Config],{maxBuffer:16*1024*1024,timeout:30000});
      assert.equal(configBytes.status,0);
      const configSHA256=sha(configBytes.stdout), config=JSON.parse(configBytes.stdout);
      assert.equal(`${config.os}/${config.architecture}`,"linux/amd64");
      assert.deepEqual(config.rootfs.diff_ids,info.RootFS.Layers);
      // Scan the exact shipped archive. Docker's manifest ID and the OCI config
      // digest are distinct identities; Syft reports the latter as imageID.
      endStage = beginStage(`${role} scan`);
      const scan = run(scanner, ["scan", `docker-archive:${archive}`, "--output", "syft-json", "--quiet"], { cwd: payload, env: { ...process.env, SYFT_CHECK_FOR_APP_UPDATE: "false" } });
      endStage();
      const inventoryData = JSON.parse(scan);
      assert.equal(inventoryData.descriptor.name, "syft");
      assert.ok(["1.44.0", "[not provided]"].includes(inventoryData.descriptor.version));
      assert.equal(inventoryData.source.metadata.imageID, `sha256:${configSHA256}`);
      assert.ok(inventoryData.artifacts.length > 0, "empty shipped-content inventory");
      write(path.join(payload, inventory), inventoryData);
      endStage = beginStage(`${role} export`);
      const identity = allocation.identity(role);
      const temporaryContainer = run("docker", ["create", "--name", identity.name,
        ...Object.entries(identity.labels).flatMap(([key, value]) => ["--label", `${key}=${value}`]), reference]);
      assert.match(temporaryContainer, /^[a-f0-9]{64}$/u);
      if (role === "application") for (const binary of ["migrate", "operator", "server"]) {
        const output = path.join(stage, binary);
        run("docker", ["cp", `${temporaryContainer}:/usr/local/bin/cartulary-${binary}`, output]);
        const receipt = readPackageJSON(sourceRoot, `build/bin/${binary}.crypto.json`, validateCryptographicBuildReceipt);
        assert.equal(receipt.binary_sha256, hashFile(output), "shipped binary differs from admitted receipt");
        write(path.join(payload, "receipts", `${binary}.crypto.json`), receipt);
        binaries[binary] = { sha256: receipt.binary_sha256, receipt: `receipts/${binary}.crypto.json` };
      }
      const exported = path.join(stage, `${role}-filesystem.tar`);
      run("docker", ["export", "--output", exported, temporaryContainer]);
      allocation.release(role);
      const candidates = run("tar", ["-tf", exported]).split("\n").filter((entry) => /(^|\/)(copyright|licen[cs]e[^/]*|notice[^/]*)$/i.test(entry) && /^[A-Za-z0-9_./+@ -]+$/.test(entry) && !entry.split("/").includes("..") && !entry.startsWith("/"));
      const noticeFiles = [];
      for (const [index, member] of candidates.entries()) {
        const content = spawnSync("tar", ["-xOf", exported, member], { maxBuffer: 1048576, timeout: 30000 });
        if (content.status !== 0 || !content.stdout?.length) continue;
        const relative = `notices/${role}/${index}.txt`;
        mkdirSync(path.dirname(path.join(payload, relative)), { recursive: true });
        writeFileSync(path.join(payload, relative), content.stdout, { mode: 0o644 });
        chmodSync(path.join(payload,relative),0o644);
        noticeFiles.push({ source_path: member, path: relative, sha256: sha(content.stdout) });
      }
      rmSync(exported);
      endStage();
      notices.images.push({ image_id: info.Id, role, notice_files: noticeFiles, components: inventoryData.artifacts.map((component) => ({ id: component.id, name: component.name, version: component.version || null, type: component.type, licenses: component.licenses || [], review_disposition: "unestablished", findings: [...(!component.version ? ["version_metadata_missing"] : []), ...(!component.licenses?.length ? ["license_metadata_missing"] : []), "component_notice_association_requires_review"] })) });
      images.push({ role, reference, id: info.Id, config_sha256: configSHA256, archive, inventory });
    }
    endStage = beginStage("assets and manifest");
    write(path.join(payload, "inventories/notices.json"), notices);
    const assets = ["application-seccomp.v1.json", ".env.example", "config.toml.example", "bootstrap-admin.json.example", "revisions-conflict-token-key-ring.json.example", "restore-verification-target.toml.example", "reference-pack-administration.toml.example", "docker-compose.yml", "docker-compose.reference-packs.yml", "postgres-entrypoint.sh", "postgres-hba.conf", "postgres-ident.conf", "postgres-provision.sh", "postgres-provision.sql", "seaweed-entrypoint.sh"];
    for (const name of assets) copy(path.join(source, name), path.join(payload, "assets", name));
    for (const directory of ["scripts", "systemd"]) for (const name of readdirSync(path.join(source, directory))) copy(path.join(source, directory, name), path.join(payload, "assets", directory, name));
    for (const name of ["docker-compose.yml","docker-compose.reference-packs.yml"]) {
      let shippedCompose = readFileSync(path.join(payload, "assets",name), "utf8").replaceAll("${CARTULARY_PACKAGE_APPLICATION_IMAGE:?immutable release required}", application.Id);
      for (const image of images.slice(1)) shippedCompose = shippedCompose.replaceAll(image.reference, image.id);
      assert.ok(!/^\s+build:|context:|cartulary\/mvp:local/m.test(shippedCompose));
      for (const match of shippedCompose.matchAll(/^ {4}image: (.+)$/gm)) assert.ok(images.some(image=>image.id===match[1]),"Compose image is outside the immutable release");
      writeFileSync(path.join(payload, "assets",name), shippedCompose);
    }
    const manifest = { schema_id: validateLocalReleaseManifest.schemaID, platform: "linux/amd64", binaries, images, assets: files(payload).sort((a, b) => a.path.localeCompare(b.path, "en", { sensitivity: "variant" })) };
    manifest.assets.sort((a,b) => a.path < b.path ? -1 : a.path > b.path ? 1 : 0);
    validateSchemaSync(manifest.schema_id, manifest);
    write(path.join(payload, "release-manifest.json"), manifest);
    const digest = run(path.join(payload, "assets/scripts/release-verify.sh"), [payload, "images"]);
    endStage();
    endStage = beginStage("archive");
    const archive = path.join(stage, "package.tar");
    run("tar", ["--sort=name", "--mtime=@0", "--owner=0", "--group=0", "--numeric-owner", "-cf", archive, "-C", stage, "release"]);
    const published = publishPackageArchive(archiveRoot, digest, archive);
    collectPackageArchives(archiveRoot, { keep: published.archive, resultsRoot: path.dirname(runRoot) });
    endStage();
    const receipt = { schema_id: validateLocalReleaseReceipt.schemaID, manifest_sha256: digest, ...published, images: images.map(({role,id}) => ({role,id})), operator_sha256: binaries.operator.sha256, inventory_disposition: "content_complete_review_unestablished" };
    publishPackageEvidence(runRoot, "package", receipt);
    return receipt;
  } catch (error) { primary = error; throw error; }
  finally { finalizePackageResources({ allocation, stage, runtime }, primary); }
}

function extractPackage(destination, receipt, runtime, archiveRoot) {
  // This proves receipt-bound bytes, not the publisher's authenticity.
  withVerifiedPackageArchive(archiveRoot, receipt, runtime.producerPath("package-snapshots"), archive =>
    run("tar", ["--no-same-owner", "--same-permissions", "-xf", archive, "-C", destination]));
  const release = path.join(destination, "release");
  assert.equal(run(path.join(release, "assets/scripts/release-verify.sh"), [release, "images"]), receipt.manifest_sha256);
  return { release, receipt };
}
export function unpack(destination, { archiveRoot = packageArchiveRoot } = {}) {
  const { runRoot } = packageRunContext(), receipt = readPackageReceipt(packageReceiptRoot());
  const runtime = borrowRuntime({ repoRoot: root, runRoot });
  let primary;
  try { return extractPackage(destination, receipt, runtime, archiveRoot); }
  catch (error) { primary = error; throw error; }
  finally { finalizePackageResources({ runtime }, primary); }
}
export function inspect({ archiveRoot = packageArchiveRoot } = {}) {
  const { runRoot } = packageRunContext();
  const runtime = borrowRuntime({ repoRoot: root, runRoot });
  let scratch, primary;
  try {
    const workspace = runtime.producerPath("package-inspection");
    mkdirSync(workspace, { recursive: true, mode: 0o700 });
    scratch = mkdtempSync(path.join(workspace, "inspect-"));
    const { release, receipt } = extractPackage(scratch, readPackageReceipt(runRoot), runtime, archiveRoot);
    const installation = path.join(scratch, "installation");
    run(path.join(release, "assets/scripts/install.sh"), [installation]);
    assert.equal(run(path.join(installation, "release/assets/scripts/release-verify.sh"), [path.join(installation, "release"), "images"]), receipt.manifest_sha256);
    assert.notEqual(spawnSync(path.join(release, "assets/scripts/install.sh"), [installation], { encoding:"utf8" }).status, 0);
    publishPackageEvidence(runRoot, "inspection", { ...receipt, schema_id: validateLocalReleaseInspection.schemaID, installed_without_build_toolchain: true, occupied_destination_rejected: true });
  } catch (error) { primary = error; throw error; }
  finally { finalizePackageResources({ stage: scratch, runtime }, primary); }
}
if (process.argv[1] && path.resolve(process.argv[1]) === path.resolve(import.meta.filename)) {
  try {
    const command = process.argv[2];
    if (command === "produce") produce();
    else if (command === "image") produceImage();
    else if (command === "inspect") inspect();
    else if (command === "unpack") { const {receipt} = unpack(process.argv[3]); process.stdout.write(JSON.stringify(receipt)+"\n"); }
    else throw new CommandFailure("unsupported package operation", { failure_class: "config", failure_reason: "usage_error" });
  } catch (error) {
    const failure = reportCommandFailure(root, error, { failure_class: "artifact", failure_reason: "artifact_error" });
    console.error(`Package release failed: ${failure.failure_class}/${failure.failure_reason}`);
    if (error.license_module) console.error(`No license text for Go module ${error.license_module}`);
    if (error.cleanupFailures?.length) console.error(`Package producer cleanup failed: ${error.cleanupFailures.length} steps`);
    process.exitCode = publicExitCodeForFailure(failure);
  }
}
