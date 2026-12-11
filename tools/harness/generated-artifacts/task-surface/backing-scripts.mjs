import { existsSync, statSync } from "node:fs";
import path from "node:path";

import { classifyRepositoryPath } from "../../contract/documentation-paths.mjs";

// A backing script under a documentation-maintenance root, such as the
// documentation lint's checker, is named but never executable input
// (TH-HARNESS-REQ-607): generation does not copy it and no validator reads or
// stats it. Every other backing script must be a regular file.
export function backingScriptMissing(root, script, policy) {
  if (classifyRepositoryPath(script, policy) === "documentation_maintenance") return false;
  const file = path.join(root, script);
  return !existsSync(file) || !statSync(file).isFile();
}
