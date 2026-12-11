import { spawnSync } from "node:child_process";
import { closeSync, constants, fstatSync, lstatSync, openSync, readFileSync, readdirSync } from "node:fs";
import path from "node:path";

import { classifyRepositoryPath, documentationPathspecExcludes, isDocumentationFileSegment } from "../contract/documentation-paths.mjs";
import { assertSchema } from "../contract/schema-validation.mjs";
import validateInputPolicy from "../contract/generated/schema-validators/validateCartularyExecutableInputPolicy.cjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";

const policyPath = "tools/executable_input_policy.json";
const sourceExtensions = new Set([
  ".cjs",
  ".go",
  ".js",
  ".mjs",
  ".sh",
  ".ts",
  ".tsx",
]);

function normalize(value) {
  return value.replaceAll("\\", "/").replace(/^\.\//u, "");
}

// The policy file's own path is fixed, so it is read without the classifier
// the policy defines.
function readPolicy(root) {
  const policy = readAdmittedJSON(root, policyPath);
  assertSchema(validateInputPolicy, policy);
  for (const key of [
    "restricted_roots",
    "documentation_maintenance_roots",
    "machine_evidence_roots",
  ]) {
    const sorted = [...policy[key]].sort();
    if (JSON.stringify(policy[key]) !== JSON.stringify(sorted)) {
      throw new Error(`${policyPath}.${key} must be ASCII-sorted`);
    }
  }
  return policy;
}

export function executableInputPolicy(root) {
  const policy = readPolicy(root);
  return Object.freeze({
    restricted_roots: Object.freeze([...policy.restricted_roots]),
    documentation_maintenance_roots: Object.freeze([...policy.documentation_maintenance_roots]),
    machine_evidence_roots: Object.freeze([...policy.machine_evidence_roots]),
  });
}

export function restrictedExecutableInputRoots(root) {
  return [...readPolicy(root).restricted_roots];
}

// Lexical admission must precede every filesystem probe, including ancestors of
// an explicitly requested file. Directory enumeration alone does not admit it.
export function isDocumentationOnlyPath(relativePath, policy) {
  return classifyRepositoryPath(relativePath, policy) !== "admitted";
}

// Git must prune human material before inspecting untracked directories. A
// filter applied only to Git's output is too late to enforce this boundary.
export function executableInputPathspec(policy, includes = ["."]) {
  return [...includes, ...documentationPathspecExcludes(policy)];
}

// The single Git enumeration of repository inputs. Git reports an untracked
// nested repository (a clone, or a worktree created inside the checkout) as one
// entry ending in "/"; its files belong to another repository, so it is neither
// admitted nor silently omitted.
export function executableRepositoryPaths(root, {
  policy = executableInputPolicy(root),
  untracked = false,
  includes = ["."],
} = {}) {
  const result = spawnSync("git", [
    "ls-files", "--cached", ...(untracked ? ["--others", "--exclude-standard"] : []),
    "-z", "--", ...executableInputPathspec(policy, includes),
  ], { cwd: root, encoding: "utf8", maxBuffer: 128 * 1024 * 1024 });
  if (result.status !== 0 || typeof result.stdout !== "string") throw new Error("cannot enumerate admitted repository inputs");
  const paths = [...new Set(result.stdout.split("\0").filter(Boolean))].sort();
  const nested = paths.filter((entry) => entry.endsWith("/"));
  if (nested.length > 0) {
    throw new Error(
      `nested Git repository inside the checkout: ${nested.join(", ")}; move it outside the checkout or add it to .gitignore`,
    );
  }
  return paths.filter((relative) => classifyRepositoryPath(relative, policy) === "admitted");
}

// Git can retain descendants of a directory replaced by a link. Inspect every
// ancestor before probing a descendant; lexical admission alone is insufficient.
// A final link is returned as data for snapshot consumers, never dereferenced.
export function inspectExecutableRepositoryPath(root, relative) {
  const segments = relative.split("/");
  if (path.isAbsolute(relative) || relative.includes("\\") || relative.includes("\0") ||
      segments.some((segment) => !segment || segment === "." || segment === "..")) {
    throw new Error("executable input path is not normalized");
  }
  let absolute = path.resolve(root);
  for (let index = 0; index < segments.length; index++) {
    absolute = path.join(absolute, segments[index]);
    let stat;
    try { stat = lstatSync(absolute); }
    catch (error) { if (error.code === "ENOENT") return null; throw error; }
    if (index === segments.length - 1) return { absolute, stat };
    if (!stat.isDirectory()) throw new Error("executable input ancestor is not a directory (symbolic links are forbidden)");
  }
}

// Catalog metadata is executable input too. Classify it with the policy and
// apply the same component admission before reading it, rather than trusting
// the realpath of a movable owner root.
export function readExecutableRepositoryJSON(root, relative) {
  assertRepositoryEvidencePath(root, relative);
  return readAdmittedJSON(root, relative);
}

// A repository read admits only what the policy's classifier admits, judged
// on the repository-relative path before any filesystem probe of it.
export function assertRepositoryEvidencePath(root, relative, policy = readPolicy(root)) {
  if (classifyRepositoryPath(relative, policy) !== "admitted") {
    throw new Error("documentation is not an executable evidence input");
  }
}

// A local file a command names (INPUTS, an OTLP headers file, a benchmark
// manifest, a capacity override, a review input) is judged before it is
// opened (TH-HARNESS-REQ-607). Its own file name is checked first, with no
// filesystem access; inside the checkout it is then classified
// repository-relative by the policy. The directories above a path outside the
// checkout are never classified.
export function localInputClass(root, file, policy) {
  const absolute = path.resolve(root, file);
  if (isDocumentationFileSegment(path.basename(absolute))) return "documentation_file";
  const relative = path.relative(path.resolve(root), absolute);
  if (relative === "" || relative === ".." || relative.startsWith(`..${path.sep}`) || path.isAbsolute(relative)) return "admitted";
  return classifyRepositoryPath(normalize(relative), policy ?? readPolicy(root));
}

export function assertLocalInputPath(root, file, policy) {
  if (localInputClass(root, file, policy) !== "admitted") {
    throw new Error("documentation is not an executable evidence input");
  }
  return path.resolve(root, file);
}

function readAdmittedJSON(root, relative) {
  const admitted = inspectExecutableRepositoryPath(root, relative);
  if (!admitted?.stat.isFile()) throw new Error("executable metadata must reference a non-symlink regular file");
  return parseStrictJSON(readFileSync(admitted.absolute, "utf8"), admitted.absolute);
}

function readExecutableSource(root, relative) {
  const admitted = inspectExecutableRepositoryPath(root, relative);
  if (!admitted) return null;
  if (!admitted.stat.isFile()) throw new Error("executable source must be a regular file (symbolic links are forbidden)");
  const descriptor = openSync(admitted.absolute, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK);
  try {
    const opened = fstatSync(descriptor);
    if (!opened.isFile() || opened.dev !== admitted.stat.dev || opened.ino !== admitted.stat.ino)
      throw new Error("executable source changed during admission");
    return readFileSync(descriptor, "utf8");
  } finally { closeSync(descriptor); }
}

function trackedExecutableSources(root, policy) {
  return executableRepositoryPaths(root, { policy, untracked: true })
    .filter((file) => {
      const normalized = normalize(file);
      const basename = path.posix.basename(normalized);
      return (
        basename === "Makefile" ||
        normalized.endsWith(".mk") ||
        basename === "package.json" ||
        (sourceExtensions.has(path.extname(normalized)) &&
          /^(?:cmd|internal|referencepacks|apps|packages|scripts|tools)\//u.test(normalized))
      );
    })
    .sort();
}

function lineForIndex(source, index) {
  return source.slice(0, index).split("\n").length;
}

// A literal repository-relative path whose first segment is another top-level
// directory names a descendant of that directory: tools/<root>/ is not <root>/.
// The token must start at a delimiter, so "$tools/<root>/" and
// "${base}/<root>/" still count, and it may not contain "." or ".." segments.
const repositoryPathToken = /(?:^|[\s"'\x60(=,:[])([A-Za-z0-9_@+-][A-Za-z0-9_.@+-]*(?:\/[A-Za-z0-9_.@+-]+)*)$/u;

function namesOtherTopLevelDirectory(source, slashIndex, restrictedRoots, isTopLevelDirectory) {
  const line = source.slice(source.lastIndexOf("\n", slashIndex - 1) + 1, slashIndex);
  const token = repositoryPathToken.exec(line)?.[1];
  if (token === undefined) return false;
  const segments = token.split("/");
  if (segments.some((segment) => segment === "." || segment === "..")) return false;
  return !restrictedRoots.includes(segments[0]) && isTopLevelDirectory(segments[0]);
}

function scanRestrictedReadSource(
  consumerPath,
  source,
  restrictedRoots,
  isTopLevelDirectory,
) {
  const findings = [];
  for (const root of restrictedRoots) {
    const escaped = root.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");
    const patterns = [
      new RegExp(`(?:^|["'\\x60/])${escaped}/`, "gmu"),
      new RegExp(
        `(?:filepath|path)\\.(?:Join|join|resolve)\\([^;\\n]{0,500}["'\x60]${escaped}["'\x60]`,
        "gmu",
      ),
    ];
    for (const pattern of patterns) {
      for (const match of source.matchAll(pattern)) {
        if (pattern === patterns[0] && match[0].startsWith("/") &&
            namesOtherTopLevelDirectory(source, match.index, restrictedRoots, isTopLevelDirectory)) {
          continue;
        }
        findings.push({
          consumer_path: normalize(consumerPath),
          restricted_root: root,
          line: lineForIndex(source, match.index),
        });
      }
    }
  }
  return findings;
}

function walkJSONFiles(root, relativeRoot) {
  const result = [];
  const fullRoot = path.join(root, relativeRoot);
  for (const entry of readdirSync(fullRoot, { withFileTypes: true })) {
    const relative = `${relativeRoot}/${entry.name}`;
    if (entry.isDirectory()) {
      result.push(...walkJSONFiles(root, relative));
    } else if (entry.isFile() && entry.name.endsWith(".json")) {
      result.push(relative);
    }
  }
  return result;
}

export function validateExecutableInputPolicy(root) {
  const policy = readPolicy(root);
  // A documentation-maintenance root lies outside every restricted root, is no
  // documentation file itself, and exists; its whole subtree then leaves
  // enumeration, so it needs no per-file exception in the scan below.
  for (const entry of policy.documentation_maintenance_roots) {
    if (classifyRepositoryPath(entry, { ...policy, documentation_maintenance_roots: [] }) !== "admitted") {
      throw new Error(`${policyPath} documentation-maintenance root ${entry} is restricted or documentation`);
    }
    if (!inspectExecutableRepositoryPath(root, entry)) {
      throw new Error(`${policyPath} documentation-maintenance root ${entry} does not exist`);
    }
  }
  // A machine-evidence root and its whole subtree are admitted: it is no
  // restricted, maintenance or documentation path and holds none, so a reader
  // pinned below it needs only the documentation file-type rule.
  for (const entry of policy.machine_evidence_roots) {
    const nested = [...policy.restricted_roots, ...policy.documentation_maintenance_roots]
      .some((other) => other.startsWith(`${entry}/`));
    if (nested || classifyRepositoryPath(entry, policy) !== "admitted") {
      throw new Error(`${policyPath} machine-evidence root ${entry} overlaps a restricted, maintenance or documentation path`);
    }
  }
  const topLevelDirectories = new Map();
  const isTopLevelDirectory = (segment) => {
    if (!topLevelDirectories.has(segment)) {
      topLevelDirectories.set(segment, inspectExecutableRepositoryPath(root, segment)?.stat.isDirectory() === true);
    }
    return topLevelDirectories.get(segment);
  };
  const findings = [];
  for (const file of trackedExecutableSources(root, policy)) {
    const source = readExecutableSource(root, file);
    if (source === null) continue;
    findings.push(
      ...scanRestrictedReadSource(file, source, policy.restricted_roots, isTopLevelDirectory).map(
        (finding) =>
          `${finding.consumer_path}:${finding.line} references restricted root ${finding.restricted_root}`,
      ),
    );
  }
  for (const evidenceRoot of policy.machine_evidence_roots) {
    for (const file of walkJSONFiles(root, evidenceRoot)) {
      const source = readFileSync(path.join(root, file), "utf8");
      for (const restrictedRoot of policy.restricted_roots) {
        if (
          source.includes(`"${restrictedRoot}"`) ||
          source.includes(`"${restrictedRoot}/`)
        ) {
          findings.push(`${file} references restricted root ${restrictedRoot}`);
        }
      }
    }
  }
  if (findings.length > 0) {
    findings.sort();
    throw new Error(`unauthorized executable inputs: ${findings.join("; ")}`);
  }
  return [];
}
