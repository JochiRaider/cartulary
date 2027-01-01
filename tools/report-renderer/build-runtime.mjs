import { execFileSync } from "node:child_process";
import { chmod, copyFile, lstat, mkdir, mkdtemp, open, readFile, readdir, realpath, rename, rm, writeFile } from "node:fs/promises";
import path from "node:path";
import { createRequire } from "node:module";
import { pathToFileURL } from "node:url";

import { recordWork } from "../harness/runtime/unit-execution-record.mjs";
import { restrictedExecutableInputRoots } from "../harness/test-catalog/restricted-input-boundary.mjs";
import { assertDeckFace, deckFaceLicense, deckFacePath, deckFaces, fontManifestPath, fontsRoot } from "./deck-faces.mjs";
import { filesWithElk, removeElk } from "./elk.mjs";
import { collect, fileDigest, inventory, publishReceipt, recordKey, reusableInstallation, seal, sha } from "./installation-store.mjs";
import { browserLicensePath, installedEntries, nodeLicensePath, noticePath, noticeText, packagesWithoutLicense, systemCopyrightPath } from "./notices.mjs";
import { prepareSystemRoot, systemPackages } from "./system-packages.mjs";

// Packaging is an explicit build operation. Rendering never invokes a package
// manager, discovers host libraries, or copies files from the application tree.
// The build takes no system file from its host either: the namespace tool, the
// fonts, the loader and the libraries come from the pinned system packages
// (TH-HARNESS-REQ-886), which the producer acquires and names here. The one
// exception is the report deck's vendored faces, which no pinned package
// provides: they come from the repository's vendored files (deck-faces.mjs).
const repository = process.cwd();
if (process.platform !== "linux" || process.arch !== "x64") throw new Error("renderer installation requires linux/amd64");
const pins = JSON.parse(await readFile("tools/toolchain_pins.json", "utf8"));
if (process.versions.node !== pins.node_version) throw new Error("renderer Node pin mismatch");
const excluded = new Set([...restrictedExecutableInputRoots(repository), ".git", ".bin", ".modules.yaml", ".pnpm-workspace-state-v1.json"]);
const omit = (name) => excluded.has(name) || /(?:\.md|\.markdown)$/iu.test(name) || /^readme(?:\.|$)/iu.test(name);
// The renderer package's runtime sources: no installed modules or tests.
const omitPackage = (name) => omit(name) || name === "node_modules" || /\.(?:test|spec)\.[cm]?[jt]sx?$/u.test(name);
// The confinement launcher is built by the harness artifact store, which keys
// it by its import closure, module files and Go settings; its root names it.
const sandbox = process.env.RENDER_SANDBOX_BIN;
const sandboxRoot = process.env.RENDER_SANDBOX_ROOT;
if (!sandbox || !/^[a-f0-9]{64}$/u.test(sandboxRoot ?? "")) throw new Error("the renderer installation needs the launcher from the artifact store; run it through harnessbuild produce report-renderer");
const systemPins = systemPackages(pins);
// The font files the pinned packages provide, by the name each is installed
// under.
const packagedFonts = ["Sans", "Serif", "Mono"].flatMap((family) => ["Regular", "Bold", "Italic", "BoldItalic"].map((style) => `Liberation${family}-${style}.ttf`));
// The report deck's other faces, with each family's license file.
const vendoredFaces = deckFaces(JSON.parse(await readFile(fontManifestPath, "utf8")), new Set(packagedFonts));
const vendoredLicenses = [];
for (const directory of [...new Set(vendoredFaces.map((face) => face.directory))]) vendoredLicenses.push(deckFaceLicense(directory, await readdir(path.join(fontsRoot, directory))));
const systemArchives = process.env.RENDER_SYSTEM_PACKAGES;
if (!systemArchives) throw new Error("the renderer installation needs the pinned system packages its producer acquires; run it through harnessbuild produce report-renderer");
const output = path.join(repository, "build/report-renderer");
await mkdir(output, { recursive: true });
let root;
const nativeFiles = new Set();
const run = (program, args, options = {}) => execFileSync(program, args, { encoding: "utf8", maxBuffer: 8 << 20, ...options });

async function copyRegular(source, destination) {
  const info = await lstat(source);
  if (!info.isFile()) throw new Error("runtime source must be a regular file");
  await mkdir(path.dirname(destination), { recursive: true });
  await copyFile(source, destination); // Never carry package-store hard links.
  await chmod(destination, info.mode & 0o111 ? 0o555 : 0o444);
  const file = await open(destination, "r");
  try {
    const prefix = Buffer.alloc(4);
    await file.read(prefix, 0, 4, 0);
    if (prefix.equals(Buffer.from([0x7f, 0x45, 0x4c, 0x46]))) nativeFiles.add(destination);
  } finally { await file.close(); }
}

async function copyTree(source, destination, omitModules = false) {
  await mkdir(destination, { recursive: true });
  // The entries are chosen by name alone, before stat, traversal or content
  // access; a license published as Markdown is kept under its plain name.
  for (const { entry, name } of installedEntries(await readdir(source, { withFileTypes: true }), omitModules ? omitPackage : omit)) {
    if (entry.isDirectory()) await copyTree(path.join(source, entry.name), path.join(destination, entry.name), omitModules);
    else if (entry.isFile()) await copyRegular(path.join(source, entry.name), path.join(destination, name));
    else throw new Error("runtime tree contains a link or special entry");
  }
}

async function copyHostFile(source, destination) {
  // The pinned Node runtime's executable and its release's license are the
  // files taken by path.
  await copyRegular(await realpath(source), path.join(root, destination));
}

// The system files come from the pinned packages; a path no package holds is
// an error. Links become independent regular files in the installation.
let system;
async function copySystemFile(source, destination) {
  const file = system.file(source);
  if (!file) throw new Error(`no pinned system package provides ${source}`);
  await copyRegular(file, path.join(root, destination));
}

// Build-artifact cache (Testing Harness build cache profiles). An installation
// is a pure function of its inputs: this script and its store, the
// confinement launcher's store root, the renderer package's and the slide
// kit's runtime sources, the lockfile, the pins it reads, the pinned system
// packages, the vendored font manifest with the deck's vendored faces, and
// the Node executable and Chromium directory it copies. When
// those inputs match a recorded key whose installation still has its seal,
// the installation is reused instead of rebuilt (installation-store.mjs). The
// producer passes the store's controls:
// --no-cache neither reads nor records keys; --force rebuilds and records.
const cacheDisabled = process.argv.includes("--no-cache");
const forceRebuild = process.argv.includes("--force");
const require = createRequire(path.join(repository, "packages/report-renderer/package.json"));
const { registry: { registry } } = require("playwright-core/lib/coreBundle");
const chromiumBinary = registry.findExecutable("chromium-headless-shell").executablePathOrDie("javascript");

async function treeDigests(directory, label, skip = () => false) {
  const entries = [];
  const walk = async (current) => {
    for (const entry of (await readdir(current, { withFileTypes: true })).sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0))) {
      const absolute = path.join(current, entry.name);
      if (skip(entry.name)) continue;
      if (entry.isDirectory()) await walk(absolute);
      else if (entry.isFile()) entries.push(`${label}\t${path.relative(directory, absolute)}\t${await fileDigest(absolute)}`);
      else entries.push(`${label}\t${path.relative(directory, absolute)}\tspecial`);
    }
  };
  await walk(directory);
  return entries;
}

async function inputKey() {
  const material = [];
  const file = async (label, name) => material.push(`${label}\t${name}\t${await fileDigest(name)}`);
  for (const name of ["tools/report-renderer/build-runtime.mjs", "tools/report-renderer/installation-store.mjs",
    "tools/report-renderer/deck-faces.mjs", "tools/report-renderer/elk.mjs", "tools/report-renderer/notices.mjs", "tools/report-renderer/system-packages.mjs", "tools/harness/test-catalog/restricted-input-boundary.mjs", "pnpm-lock.yaml"]) await file("repository", name);
  // The vendored font manifest and every vendored face, with its license.
  await file("font_manifest", fontManifestPath);
  for (const face of vendoredFaces) await file("deck_face", `${fontsRoot}/${face.path}`);
  for (const license of vendoredLicenses) await file("deck_face_license", `${fontsRoot}/${license.source}`);
  material.push(`pins\t${JSON.stringify({ node_version: pins.node_version, pnpm_version: pins.pnpm_version, bubblewrap_version: pins.bubblewrap_version, report_renderer: pins.report_renderer })}`);
  material.push(`render_sandbox_root\t${sandboxRoot}`);
  material.push(...await treeDigests("packages/report-renderer", "renderer_package", omitPackage));
  material.push(...await treeDigests("packages/slide-kit", "slide_kit_package", omitPackage));
  material.push(`node\t${await fileDigest(await realpath(process.execPath))}`);
  material.push(...await treeDigests(path.dirname(chromiumBinary), "chromium"));
  // Every system package with its digest: the tool, the fonts and the whole
  // library closure are a function of this pin, whatever the host has.
  material.push(`system_packages\t${JSON.stringify(pins.reporting_runtime_system)}`);
  return sha(material.join("\n"));
}

const key = cacheDisabled ? null : await inputKey();
// Why this build reuses or builds goes to the unit's execution record: a
// passing unit keeps no output, and the reason is the answer to "why did
// this run build the runtime again" (G160).
const reuse = cacheDisabled ? { identity: null, reason: "cache_disabled" }
  : forceRebuild ? { identity: null, reason: "forced" }
    : await reusableInstallation(output, key);
if (reuse.identity) {
  const staging = await mkdtemp(path.join(output, ".receipt-"));
  try { await publishReceipt(output, reuse.identity, staging); }
  finally { await rm(staging, { recursive: true, force: true }); }
  await collect(output);
  recordWork("report-renderer", "reused", reuse.reason);
  process.stdout.write(`report renderer installation: ${reuse.identity} (reused)\n`);
  process.exit(0);
}

const work = await mkdtemp(path.join(output, ".build-"));
root = path.join(work, "root");
try {
  await mkdir(root);
  system = prepareSystemRoot(systemPins, systemArchives, path.join(work, "system"));
  await copyRegular(sandbox, path.join(root, "bin/cartulary-render-sandbox"));

  // Stage only executable package inputs before pnpm inspects its workspace.
  // New deploy mode derives a frozen dedicated lock; legacy resolution is not used.
  const workspace = path.join(work, "workspace");
  await mkdir(path.join(workspace, "packages/report-renderer"), { recursive: true });
  await copyTree("packages/report-renderer", path.join(workspace, "packages/report-renderer"), true);
  // Deploy rewrites the copied manifest to the frozen dependency projection.
  // Only this disposable workspace is writable; final installed files are not.
  await chmod(path.join(workspace, "packages/report-renderer/package.json"), 0o644);
  await copyRegular("pnpm-lock.yaml", path.join(workspace, "pnpm-lock.yaml"));
  await writeFile(path.join(workspace, "package.json"), JSON.stringify({ private: true, packageManager: `pnpm@${pins.pnpm_version}` }));
  // The packages that are left out are the lockfile's own list. Deploy refuses
  // a workspace whose overrides are not the lockfile's.
  const overrides = /^overrides:\n(?: {2}.+\n)+/mu.exec(await readFile("pnpm-lock.yaml", "utf8"))?.[0] ?? "";
  await writeFile(path.join(workspace, "pnpm-workspace.yaml"), `packages:\n  - packages/report-renderer\n${overrides}patchedDependencies:\n  mermaid@12.2.0: packages/report-renderer/patches/mermaid@12.2.0.patch\n`);
  const deployed = path.join(work, "deployed");
  run(process.env.PNPM, ["--filter", "@cartulary/report-renderer", "deploy", "--prod", "--frozen-lockfile", "--ignore-scripts", "--config.inject-workspace-packages=true", "--config.node-linker=hoisted", `--store-dir=${path.join(repository, ".pnpm-store")}`, deployed], {
    cwd: workspace, env: { ...process.env, CI: "true", PATH: `${path.dirname(process.execPath)}:${process.env.PATH}` },
  });
  removeElk(path.join(deployed, "node_modules"));
  const withElk = filesWithElk(path.join(deployed, "node_modules"));
  if (withElk.length > 0) throw new Error(`the renderer's packages hold ELK, which is not under a permissive license: ${withElk.join(", ")}`);
  for (const directory of ["src", "node_modules", "patches"]) {
    await copyTree(path.join(deployed, directory), path.join(root, "runtime/renderer", directory));
  }
  // Package-manager deployment metadata contains disposable source paths and
  // is not a runtime input. Retain the authored package identity and full source
  // lock separately; runtime resolution uses only the copied installed tree.
  await copyRegular("packages/report-renderer/package.json", path.join(root, "runtime/renderer/package.json"));
  // The slide kit has no run-time dependencies: the renderer imports its
  // sources by relative path, so they keep the repository's layout beside
  // the renderer. Node strips their types itself, which it refuses to do
  // under node_modules.
  await copyTree("packages/slide-kit/src", path.join(root, "runtime/slide-kit/src"), true);
  const installedPackages = {};
  for (const [name, pin] of Object.entries(pins.report_renderer)) {
    const identity = JSON.parse(await readFile(path.join(root, "runtime/renderer/node_modules", name, "package.json"), "utf8"));
    if (identity.name !== name || identity.version !== pin) throw new Error("installed renderer package identity mismatch");
    installedPackages[name] = identity.version;
  }
  // Check packaged module loading on trusted build inputs before publication.
  // This does not execute a stage or establish native sandbox qualification.
  for (const entry of ["stage.ts", "deck-stage.ts"])
    run(process.execPath, ["--input-type=module", "--eval", "await import(process.argv[1])", pathToFileURL(path.join(root, "runtime/renderer/src", entry)).href]);
  await copyHostFile(process.execPath, "runtime/node/bin/node");
  // The license comes with the verified release the executable is from, so
  // the Node pin in the key covers it.
  await copyHostFile(path.join(path.dirname(path.dirname(await realpath(process.execPath))), "LICENSE"), nodeLicensePath);
  await copyRegular("pnpm-lock.yaml", path.join(root, "runtime/workspace-lock.yaml"));

  // The pinned Playwright headless profile uses its separate headless shell
  // (chromiumBinary above). chromium.executablePath() selects full Chromium,
  // which adds profile IPC and a different rendering implementation; the
  // installed renderer receives only the bound binary path.
  await copyTree(path.dirname(chromiumBinary), path.join(root, "runtime/browser"));
  const browserPath = `runtime/browser/${path.basename(chromiumBinary)}`;
  // The package is the pinned release of the tool; it is not executed here.
  if (!systemPins.find((entry) => entry.package === "bubblewrap")?.version.startsWith(`${pins.bubblewrap_version}-`)) throw new Error("renderer bubblewrap pin mismatch");
  await copySystemFile("/usr/bin/bwrap", "bin/bwrap");

  // The installed profile declares a closed local font set and configuration.
  for (const name of packagedFonts) await copySystemFile(`/usr/share/fonts/truetype/liberation/${name}`, deckFacePath(name));
  // A vendored face is written from the bytes that were checked, so what is
  // installed is what the manifest names.
  for (const face of vendoredFaces) {
    const data = await readFile(path.join(fontsRoot, face.path));
    assertDeckFace(face, data);
    await writeFile(path.join(root, deckFacePath(face.name)), data, { mode: 0o444, flag: "wx" });
  }
  for (const license of vendoredLicenses) await copyRegular(path.join(fontsRoot, license.source), path.join(root, license.installed));
  await writeFile(path.join(root, "runtime/fonts/fonts.conf"), '<?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd"><fontconfig><dir>/runtime/fonts</dir><cachedir>/work/font-cache</cachedir><alias><family>sans-serif</family><prefer><family>Liberation Sans</family></prefer></alias><alias><family>serif</family><prefer><family>Liberation Serif</family></prefer></alias><alias><family>monospace</family><prefer><family>Liberation Mono</family></prefer></alias></fontconfig>\n');

  // Read ELF metadata; never execute ldd or the selected binary to discover its
  // dependencies. Bind the complete copied library closure by content below.
  const copiedLibraries = new Set();
  for (const file of nativeFiles) {
    const programHeaders = run("readelf", ["--program-headers", "--wide", file]);
    const interpreter = programHeaders.match(/Requesting program interpreter: ([^\]]+)\]/u)?.[1];
    if (interpreter && interpreter !== "/lib64/ld-linux-x86-64.so.2") throw new Error("unsupported renderer ELF interpreter");
    if (interpreter && !copiedLibraries.has(interpreter)) {
      copiedLibraries.add(interpreter);
      await copySystemFile(interpreter, interpreter.slice(1));
    }
    const dynamic = run("readelf", ["--dynamic", "--wide", file]);
    for (const match of dynamic.matchAll(/\(NEEDED\).*Shared library: \[([^\]]+)\]/gu)) {
      const library = match[1];
      if (!/^[A-Za-z0-9_.+-]+$/u.test(library)) throw new Error("invalid ELF dependency");
      if (copiedLibraries.has(library)) continue;
      const source = system.library(library);
      if (!source) throw new Error(`no pinned system package provides the renderer ELF dependency ${library}`);
      copiedLibraries.add(library);
      await copyRegular(source, path.join(root, "lib/x86_64-linux-gnu", library));
    }
  }
  // Every system package has its copyright file at the path the distribution
  // gives it, taken from the pinned package that holds it. A package with
  // none is named in the notice.
  const systemWithoutText = [];
  for (const entry of systemPins) {
    const copyright = system.copyright(entry.package);
    if (copyright.file) await copyRegular(copyright.file, path.join(root, systemCopyrightPath(entry.package)));
    else systemWithoutText.push({ name: entry.package, version: entry.version, heldBy: copyright.heldBy });
  }
  // The pin is exactly what the installation is made from: a file it runs,
  // or the copyright file of a package that provides one.
  const unused = system.unused();
  if (unused.length > 0) throw new Error(`pinned system packages provide nothing to the renderer installation: ${unused.join(", ")}`);
  if (!(await lstat(path.join(root, browserLicensePath)).catch(() => null))?.isFile()) throw new Error("the pinned Chromium distribution holds no license file");
  await writeFile(path.join(root, noticePath), noticeText({
    nodeVersion: pins.node_version, packages: packagesWithoutLicense(path.join(root, "runtime/renderer/node_modules")), systemPackages: systemWithoutText,
  }));
  for (const mountpoint of ["proc", "dev", "tmp", "work", "diagnostics", "etc"]) await mkdir(path.join(root, mountpoint), { recursive: true });
  await writeFile(path.join(root, "etc/hosts"), "127.0.0.1 localhost\n::1 localhost\n");
  await writeFile(path.join(root, "etc/nsswitch.conf"), "hosts: files\n");
  const files = await inventory(root);
  const contentManifestDigest = (entries) => sha(JSON.stringify(entries));
  const manifest = {
    schema_id: "cartulary.reporting_runtime_installation.v1",
    platform: "linux/amd64",
    node_version: pins.node_version,
    package_manager: `pnpm@${pins.pnpm_version}`,
    lockfile_sha256: await fileDigest("pnpm-lock.yaml"),
    package_store_digest: contentManifestDigest(files.filter((file) => file.path.startsWith("runtime/renderer/")).map((file) => ({ ...file, path: file.path.slice("runtime/renderer/".length) }))),
    font_manifest_sha256: contentManifestDigest(files.filter((file) => file.path.startsWith("runtime/fonts/")).map((file) => ({ ...file, path: file.path.slice("runtime/fonts/".length) }))),
    chromium_executable_path: browserPath,
    chromium_executable_sha256: await fileDigest(path.join(root, browserPath)),
    chromium_version: run(chromiumBinary, ["--version"]).trim(),
    bubblewrap_version: pins.bubblewrap_version,
    packages: installedPackages,
    files,
  };
  const bytes = JSON.stringify(manifest);
  const identity = sha(bytes);
  await writeFile(path.join(work, "manifest.json"), bytes);
  const destination = path.join(output, identity);
  const installed = path.join(output, `${identity}.root`);
  try { await rename(root, installed); }
  catch (error) {
    if (!["EEXIST", "ENOTEMPTY"].includes(error.code)) throw error;
    // An existing root with these files is this installation. One altered
    // after sealing is set aside, never reused, and collected later.
    if (JSON.stringify(await inventory(installed)) !== JSON.stringify(files)) {
      await rename(installed, path.join(output, `.altered-${identity}-${path.basename(work)}`));
      await rename(root, installed);
    }
  }
  // Immutable content-addressed roots; the receipt is the sole mutable pointer.
  try { await writeFile(`${destination}.json`, bytes, { flag: "wx" }); }
  catch (error) { if (error.code !== "EEXIST" || await readFile(`${destination}.json`, "utf8") !== bytes) throw error; }
  await publishReceipt(output, identity, work);
  if (key) await recordKey(output, key, identity, await seal(installed), work);
  await collect(output);
  recordWork("report-renderer", "built", reuse.reason);
  process.stdout.write(`report renderer installation: ${identity}\n`);
} finally {
  await rm(work, { recursive: true, force: true });
}
