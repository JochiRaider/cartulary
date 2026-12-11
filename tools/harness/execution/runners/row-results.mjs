import path from "node:path";
import { assertSchema } from "../../contract/schema-validation.mjs";
import validateRowResult from "../../contract/generated/schema-validators/validateCartularyHarnessRowResult.cjs";
import { semanticJSONDigest } from "../../contract/semantic-json.mjs";
import { parseStrictJSON } from "../../contract/strict-json.mjs";

import { atomicLocalFile, readReplacedLocalFile } from "../../runtime/secure-local-files.mjs";

// A row whose invocation ended by a signal, or with an interrupt status, has
// no outcome of its own: it was interrupted. Every runner records it so, with
// SIGTERM's conventional status, and never with the missing exit status.
export function interruptedRowResult(rowID, { signal = null, status = null } = {}) {
  return {
    row_id: rowID,
    terminal_state: "cancelled",
    duration_ms: 0,
    exit_code: signal === "SIGTERM" || status === 143 ? 143 : 130,
    failure_class: "interrupted",
    failure_reason: "cancelled_or_interrupted",
    failure_diagnostic: null,
  };
}

// Coordinator checkpoints and the final row adapter use the same canonical
// publication boundary. The native finalizer preserves already settled rows.
export function publishRowResult(runRoot, result, { preserveEquivalent = false } = {}) {
  assertSchema(validateRowResult, result);
  const file = path.join(runRoot, "rows", `${result.row_id}.json`);
  if (preserveEquivalent) {
    try {
      const previous = parseStrictJSON(readReplacedLocalFile(file).toString("utf8"));
      assertSchema(validateRowResult, previous);
      const semantic = ({ started_at, finished_at, wall_duration_ms, ...value }) => semanticJSONDigest(value);
      if (semantic(previous) === semantic(result)) return;
    } catch (error) { if (error.code !== "ENOENT") throw error; }
  }
  atomicLocalFile(file, `${JSON.stringify(result, null, 2)}\n`, { replace: true });
}
