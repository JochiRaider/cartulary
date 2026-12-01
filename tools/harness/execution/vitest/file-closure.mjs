import { realpathSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

// Each Vitest file the runtime keys apart is held to its own closure (G115,
// TH-HARNESS-REQ-876): the repository files its cache key holds. The unit's
// read boundary holds the whole unit to its own closure; inside it, two
// channels reach a file's result, and each is held here.
//
// - Its own reads. The file's fork starts confined, as the runtime starts a
//   confined unit: through the harness binary's confine command, with a read
//   list of the file's closure, the registered output and cache roots and the
//   harness modules the fork starts with. The domain stacks on the unit's,
//   every process the fork starts inherits it, and outside the checkout
//   nothing changes.
// - Its imports. Vitest's main process reads and transforms every module the
//   fork imports and serves it over RPC, so the fork never reads a module's
//   source. After the file runs, its fork reports the modules Vite's module
//   runner evaluated for it (G128: a public interface of Vitest and Vite);
//   one outside the file's closure fails the file, naming the module. An
//   installed package is bound by the lockfile and is not checked; a
//   workspace package linked into a store is checked by its real path.

// fileClosures are the request's files that are held to their own closures:
// each file's granted paths, relative to the checkout. A path stands for
// itself and everything beneath it.
export function fileClosures(request) {
  const closures = new Map();
  if (!request.reads) return closures;
  for (const file of request.files) {
    if (file.reads) closures.set(file.file, new Set(file.reads.map((position) => request.reads.paths[position])));
  }
  return closures;
}

function held(granted, relative) {
  for (let current = relative; current && current !== "."; current = path.posix.dirname(current)) {
    if (granted.has(current)) return true;
  }
  return false;
}

// readListHeader opens the confine command's read list.
const readListHeader = "cartulary.read_list.v1";

// confinedLaunch writes a held file's read list (its closure, the registered
// roots and the harness modules the fork starts with, in the confine
// command's encoding) to listFile and returns how its fork starts: the
// harness binary's confine command, which confines itself and becomes Node.
// The list travels in a file because a Node worker's descriptor 3 is its IPC
// channel.
export function confinedLaunch({ root, launcher, roots, granted, listFile, forkModules = [] }) {
  if (!launcher || !path.isAbsolute(launcher)) throw new Error("a held Vitest file needs the harness binary to confine its fork");
  const reads = [...new Set([...granted, ...roots, ...forkModules.map((file) => path.relative(root, file))])].sort();
  writeFileSync(listFile, `${readListHeader}\0${reads.map((entry) => `${entry}\0`).join("")}`, { mode: 0o600 });
  return { execPath: launcher, execArgv: ["confine", "--root", root, "--reads-from", listFile, "--", process.execPath] };
}

// outside is the checkout path of an evaluated module the file's closure
// does not hold, or "" for a module it holds, an installed package or a
// module outside the checkout.
export function outside(root, granted, source) {
  if (typeof source !== "string" || !source) return "";
  if (source.startsWith("file://")) source = fileURLToPath(source);
  source = source.split("?")[0];
  if (!path.isAbsolute(source)) return "";
  let relative = path.relative(root, source);
  if (relative.startsWith("..") || path.isAbsolute(relative)) return "";
  if (relative.split(path.sep).includes("node_modules")) {
    try { relative = path.relative(root, realpathSync(source)); } catch { return ""; }
    if (relative.startsWith("..") || path.isAbsolute(relative) || relative.split(path.sep).includes("node_modules")) return "";
  }
  relative = relative.split(path.sep).join("/");
  return held(granted, relative) ? "" : relative;
}

// violation is the failure a held file's out-of-closure modules give it.
export function violation(file, modules) {
  return {
    name: "ClosureViolation",
    message: modules.map((module) => `${file} imports ${module}, which its cache key does not hold: declare what it reads, or import it through a module the file reaches (TH-HARNESS-REQ-876)`).join("\n"),
    stack: "",
  };
}
