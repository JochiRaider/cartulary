import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { lstatSync, mkdirSync, readFileSync, readlinkSync } from "node:fs";
import path from "node:path";

// The reporting runtime's system files (TH-HARNESS-REQ-886): its namespace
// tool, fonts, loader and shared libraries come from distribution packages
// pinned in tools/toolchain_pins.json, never from the build host. The pin is
// one snapshot date of the distribution's archive and, for each package, its
// version, path in the archive, size and digest; an archive stays reachable
// at its snapshot date after a newer build replaces it in the live archive.

const archive = "https://snapshot.ubuntu.com/ubuntu";
const packagePath = /^pool\/main\/[a-z0-9][a-z0-9+.-]*\/[a-z0-9][a-z0-9+.-]*\/([a-z0-9][a-z0-9+.-]*)_([A-Za-z0-9.+~-]+)_(?:amd64|all)\.deb$/u;
// Where a package of a merged-/usr distribution holds its libraries, and the
// same places as the system names them.
const libraryDirectories = ["/usr/lib/x86_64-linux-gnu", "/lib/x86_64-linux-gnu", "/usr/lib64", "/lib64"];

// systemPackages validates the pin and returns its packages, each with its
// archive's file name and URL.
export function systemPackages(pins) {
  const pin = pins?.reporting_runtime_system;
  const fail = (message) => { throw new Error(`tools/toolchain_pins.json: reporting_runtime_system ${message}`); };
  if (!pin || typeof pin !== "object" || Array.isArray(pin)) fail("is missing");
  if (pin.distribution !== "ubuntu" || !/^[a-z]+$/u.test(pin.release ?? "") || pin.platform !== "linux/amd64") fail("names an unsupported distribution, release or platform");
  if (pin.archive !== archive) fail(`archive must be ${archive}`);
  if (!/^[0-9]{8}T[0-9]{6}Z$/u.test(pin.snapshot ?? "")) fail("snapshot must be a UTC date such as 20261202T000000Z");
  if (!Array.isArray(pin.packages) || pin.packages.length === 0 || pin.packages.length > 256) fail("packages must be a list of 1 to 256 packages");
  let previous = "";
  return pin.packages.map((entry) => {
    const name = entry?.package;
    const match = packagePath.exec(entry?.path ?? "");
    if (typeof name !== "string" || !match || match[1] !== name) fail(`package ${name} has an invalid path`);
    // An archive's name carries the version without its epoch.
    if (typeof entry.version !== "string" || !/^(?:[0-9]+:)?[A-Za-z0-9.+~-]+$/u.test(entry.version) || match[2] !== entry.version.replace(/^[0-9]+:/u, "")) fail(`package ${name} has a version its path does not carry`);
    if (!Number.isSafeInteger(entry.bytes) || entry.bytes < 1 || entry.bytes > 64 * 1024 * 1024 || !/^[a-f0-9]{64}$/u.test(entry.sha256 ?? "")) fail(`package ${name} has an invalid size or digest`);
    if (name <= previous) fail("packages must be unique and sorted by name");
    previous = name;
    return { package: name, version: entry.version, bytes: entry.bytes, sha256: entry.sha256, file: path.basename(entry.path), url: `${pin.archive}/${pin.snapshot}/${entry.path}` };
  });
}

// resolveInside returns the regular file that relative names inside tree,
// following links one component at a time so that none is followed on the
// host: an absolute target is the system's path and is resolved from the
// tree's root. It returns null when the tree has no such path, and refuses a
// path that leaves the tree or does not end at a regular file.
function resolveInside(tree, relative) {
  let pending = relative.split("/").filter(Boolean);
  let resolved = [];
  let links = 0;
  while (pending.length > 0) {
    const part = pending.shift();
    if (part === ".") continue;
    if (part === "..") {
      if (resolved.length === 0) throw new Error(`system file ${relative} leaves its package`);
      resolved.pop();
      continue;
    }
    let info;
    try { info = lstatSync(path.join(tree, ...resolved, part)); }
    catch (error) {
      if (error.code === "ENOENT" || error.code === "ENOTDIR") return null;
      throw error;
    }
    if (!info.isSymbolicLink()) {
      resolved.push(part);
      continue;
    }
    links += 1;
    if (links > 16) throw new Error(`system file ${relative} has too many links`);
    const target = readlinkSync(path.join(tree, ...resolved, part));
    if (path.isAbsolute(target)) resolved = [];
    pending = [...target.split("/").filter(Boolean), ...pending];
  }
  const file = path.join(tree, ...resolved);
  if (!lstatSync(file).isFile()) throw new Error(`system file ${relative} is not a regular file`);
  return file;
}

// prepareSystemRoot verifies every pinned archive kept in archives and
// extracts each package, without installing it, into its own directory under
// destination. A missing or altered archive stops it before anything is
// extracted. It returns the lookups the build copies through:
//
//   file(path)       the file a package holds for an absolute system path;
//   library(name)    the file a package holds for a shared library's name;
//   copyright(name)  a pinned package's copyright file;
//   unused()         the packages nothing has been taken from.
//
// A lookup returns the file's path, or null when no package holds it; two
// packages that hold the same path are an error. A package's own copyright
// file is not what it is pinned for: taking it leaves the package unused. A
// package whose file is taken for another is used by that.
export function prepareSystemRoot(packages, archives, destination) {
  const verified = packages.map((entry) => {
    const file = path.join(archives, entry.file);
    let bytes;
    try { bytes = readFileSync(file); }
    catch (error) {
      if (error.code !== "ENOENT") throw error;
      throw new Error(`system package ${entry.package} has not been acquired; build the report renderer through its producer`);
    }
    if (bytes.length !== entry.bytes || createHash("sha256").update(bytes).digest("hex") !== entry.sha256) throw new Error(`system package ${entry.package} does not have its pinned digest`);
    return { name: entry.package, file };
  });
  mkdirSync(destination, { recursive: true });
  const trees = verified.map(({ name, file }) => {
    const tree = path.join(destination, name);
    mkdirSync(tree);
    execFileSync("dpkg-deb", ["--extract", file, tree], { stdio: ["ignore", "ignore", "pipe"] });
    return { name, tree };
  });
  const used = new Set();
  const lookup = (candidates, label) => {
    const found = [];
    for (const { name, tree } of trees) {
      for (const candidate of candidates) {
        const file = resolveInside(tree, candidate);
        if (file) {
          found.push({ name, file });
          break;
        }
      }
    }
    if (found.length > 1) throw new Error(`system file ${label} is held by more than one pinned package: ${found.map((entry) => entry.name).join(", ")}`);
    if (found.length === 0) return null;
    used.add(found[0].name);
    return found[0].file;
  };
  // A package holds /lib and /lib64 paths under /usr; the system names both.
  const forms = (absolute) => (absolute.startsWith("/usr/") ? [absolute] : [`/usr${absolute}`, absolute]);
  return {
    file(absolute) {
      if (!path.isAbsolute(absolute) || path.normalize(absolute) !== absolute) throw new Error(`invalid system path ${absolute}`);
      return lookup(forms(absolute), absolute);
    },
    library(name) {
      if (!/^[A-Za-z0-9_.+-]+$/u.test(name)) throw new Error(`invalid library name ${name}`);
      return lookup(libraryDirectories.map((directory) => `${directory}/${name}`), name);
    },
    // The distribution keeps a package's copyright file in its documentation
    // directory. Some packages hold a link to another package's directory
    // there instead, and heldBy names that package. Its file is this
    // package's too when it is pinned, and is taken from its own tree: the
    // link names the package and is not followed. The file is null when the
    // holder is not pinned.
    copyright(name) {
      const tree = trees.find((entry) => entry.name === name)?.tree;
      if (!tree) throw new Error(`no pinned system package is named ${name}`);
      const own = resolveInside(tree, `usr/share/doc/${name}/copyright`);
      if (own) return { file: own, heldBy: null };
      let heldBy = null;
      try { heldBy = path.basename(readlinkSync(path.join(tree, "usr/share/doc", name))); }
      catch (error) { if (!["EINVAL", "ENOENT", "ENOTDIR"].includes(error.code)) throw error; }
      const holder = trees.find((entry) => entry.name === heldBy);
      const file = holder ? resolveInside(holder.tree, `usr/share/doc/${heldBy}/copyright`) : null;
      if (file) used.add(heldBy);
      return { file, heldBy };
    },
    unused: () => trees.map(({ name }) => name).filter((name) => !used.has(name)),
  };
}
