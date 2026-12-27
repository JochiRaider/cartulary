import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, constants, copyFileSync, lstatSync, mkdirSync, readdirSync } from "node:fs";
import path from "node:path";

import { CommandFailure } from "../harness/runtime/command-failure.mjs";

// The license texts of the Go binaries an application image holds
// (TH-HARNESS-REQ-884). The image producer stages them as one directory of
// its build context, and the image file copies it:
//
//   go/LICENSE, go/PATENTS             the pinned Go distribution's own;
//   modules/<module>@<version>/<name>  each license file of a module a
//                                      binary was built from.
//
// The modules are the ones each binary's own build information names, other
// than this repository's. A module's license files are the regular files at
// its root in the Go module cache whose name marks a license, copying, notice
// or patents file. A module the cache does not hold, or that has no such
// file, fails the staging and names the module: no text is written here on a
// module's behalf.

// A Go source file is no text, whatever it is named.
const textName = /^(?:licen[cs]e|copying|notice|patents)(?:[._-].*)?$/iu;
const isText = (name) => textName.test(name) && !name.endsWith(".go");
// A module path's element and a version, as the Go command admits them. The
// staged path is made of both, so neither may hold a separator or a bare dot.
const pathElement = /^[A-Za-z0-9_~-](?:[A-Za-z0-9._~-]*[A-Za-z0-9_~-])?$/u;
const moduleVersion = /^v[0-9][0-9A-Za-z.+-]*$/u;
// The module cache writes an upper-case letter as "!" and its lower-case form.
const cached = (value) => value.replace(/[A-Z]/gu, (letter) => `!${letter.toLowerCase()}`);

// A failure that names the module is the producer's to print: a module's
// path and version are public.
function unlicensed(module, message) {
  return Object.assign(new CommandFailure(message, { failure_class: "artifact", failure_reason: "artifact_error" }), { license_module: `${module.path} ${module.version}` });
}

function goJSON(go, args, env) {
  const result = spawnSync(go, args, { env, encoding: "utf8", maxBuffer: 16 * 1024 * 1024, timeout: 120000 });
  assert.ok(!result.error && result.status === 0, `go ${args[0]} failed: ${String(result.stderr || result.error || "").slice(-2000)}`);
  return JSON.parse(result.stdout);
}

/**
 * The modules the binaries were built from, as each binary's own build
 * information names them: each once, sorted by path and version. A module of
 * the binary's own repository, which is the main module and every module
 * under its path, is left out. A replaced module is the one that replaced it.
 */
export function binaryModules(go, binaries, env = process.env) {
  const found = new Map();
  for (const binary of binaries) {
    const info = goJSON(go, ["version", "-m", "-json", binary], env);
    const own = info?.Main?.Path;
    assert.ok(typeof own === "string" && own.length > 0, `${path.basename(binary)} names no main module`);
    for (const dependency of info.Deps ?? []) {
      if (dependency.Path === own || String(dependency.Path).startsWith(`${own}/`)) continue;
      const module = { path: (dependency.Replace ?? dependency).Path, version: (dependency.Replace ?? dependency).Version };
      assert.ok(typeof module.path === "string" && module.path.length <= 512 && module.path.split("/").every((element) => pathElement.test(element)), `${path.basename(binary)} names a module with an invalid path`);
      // A module replaced by a directory has no version, and no place in the cache.
      if (typeof module.version !== "string" || !moduleVersion.test(module.version)) throw unlicensed({ path: module.path, version: String(module.version ?? "(no version)") }, "a Go module has no version the module cache holds");
      found.set(`${module.path}@${module.version}`, module);
    }
  }
  return [...found.values()].sort((a, b) => (a.path < b.path ? -1 : a.path > b.path ? 1 : a.version < b.version ? -1 : a.version > b.version ? 1 : 0));
}

/**
 * stageGoLicenseTexts creates destination and writes the license texts of
 * the binaries under it. It returns the staged files' paths under
 * destination, sorted.
 */
export function stageGoLicenseTexts({ go, moduleCache, binaries, destination, env = process.env }) {
  assert.ok(typeof moduleCache === "string" && path.isAbsolute(moduleCache), "Make must supply the Go module cache");
  const { GOROOT: distribution } = goJSON(go, ["env", "-json", "GOROOT"], env);
  assert.ok(typeof distribution === "string" && path.isAbsolute(distribution), "the Go command names no distribution");
  const staged = [];
  const place = (source, relative) => {
    assert.ok(lstatSync(source).isFile(), `${relative} is not a regular file`);
    const target = path.join(destination, relative);
    mkdirSync(path.dirname(target), { recursive: true });
    copyFileSync(source, target, constants.COPYFILE_EXCL);
    chmodSync(target, 0o644);
    staged.push(relative);
  };
  mkdirSync(destination);
  for (const name of ["LICENSE", "PATENTS"]) place(path.join(distribution, name), `go/${name}`);
  for (const module of binaryModules(go, binaries, env)) {
    const directory = path.join(moduleCache, `${cached(module.path)}@${cached(module.version)}`);
    let entries;
    try { entries = readdirSync(directory, { withFileTypes: true }); }
    catch (error) {
      if (error.code !== "ENOENT" && error.code !== "ENOTDIR") throw error;
      throw unlicensed(module, "the Go module cache does not hold a module a binary names");
    }
    const texts = entries.filter((entry) => entry.isFile() && isText(entry.name)).map((entry) => entry.name).sort();
    if (texts.length === 0) throw unlicensed(module, "a Go module a binary names has no license file");
    for (const name of texts) place(path.join(directory, name), `modules/${module.path}@${module.version}/${name}`);
  }
  // A build host may use a private umask; the image's readers are not root.
  const admit = (directory) => {
    for (const entry of readdirSync(directory, { withFileTypes: true })) if (entry.isDirectory()) admit(path.join(directory, entry.name));
    chmodSync(directory, 0o755);
  };
  admit(destination);
  return staged.sort();
}
