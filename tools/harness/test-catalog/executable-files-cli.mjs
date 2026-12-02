import path from "node:path";
import { executableRepositoryPaths, inspectExecutableRepositoryPath, restrictedExecutableInputRoots } from "./restricted-input-boundary.mjs";
import { generatedArtifactPolicy } from "./source-discovery.mjs";

// Internal file admission shared by static-analysis consumers. Read the policy
// from the tool's repository even when inspecting an isolated fixture checkout.
// --authored leaves out the paths the generated-artifact policy covers, so a
// consumer of authored sources opens no file to classify it.
const policyRoot = path.resolve(import.meta.dirname, "../../..");
const args = process.argv.slice(2);
const authored = args[0] === "--authored";
const [root, ...includes] = authored ? args.slice(1) : args;
if (!root || includes.length === 0) throw new Error("repository root and include pathspec required");
const generated = authored ? generatedArtifactPolicy(policyRoot) : () => false;
const files = executableRepositoryPaths(root, {
  restrictedRoots: restrictedExecutableInputRoots(policyRoot),
  untracked: true,
  includes,
}).filter((relative) => {
  if (generated(relative)) return false;
  const admitted = inspectExecutableRepositoryPath(root, relative);
  if (!admitted) return false;
  if (admitted.stat.isSymbolicLink()) throw new Error("static analysis input traverses a symbolic link");
  return admitted.stat.isFile();
});
if (files.length) process.stdout.write(`${files.join("\0")}\0`);
