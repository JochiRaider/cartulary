// A unit's execution record says how the unit executed, beyond whether it
// passed: what each producer in it did (reused, built or installed, and why)
// and how long each named stage of a long operation took (TH-HARNESS-REQ-881,
// G160). The runtime names a file in the invocation context; a unit's
// processes append one JSON line per fact and the runtime folds the lines
// into the unit's validated record when the unit ends. This is the Node form
// of the appenders in internal/testutil/runcontext/record.go.
//
// The record is an observation: an appender never fails its caller, and a
// process outside a unit, which has no file, records nothing.
import { appendFileSync } from "node:fs";

const recordName = "CARTULARY_UNIT_EXECUTION_RECORD";

function append(fact) {
  const file = process.env[recordName];
  if (!file) return;
  try {
    // One short write in append mode keeps concurrent appenders' lines whole.
    appendFileSync(file, `${JSON.stringify(fact)}\n`, { mode: 0o600 });
  } catch {
    // An observation: the unit's own outcome does not depend on it.
  }
}

// recordWork says what a producer did: mode is "reused", "built" or
// "installed", and reason a short lower-case word for why.
export function recordWork(producer, mode, reason) {
  append({ work: { producer, mode, reason } });
}

// recordStage records a stage that began at start (a Date.now() value) and
// ends now. It suits a script that names a step when the step is done.
export function recordStage(name, start) {
  append({ stage: { name, start_unix_ms: start, duration_ms: Date.now() - start } });
}

// beginStage starts a named stage and returns the function that ends it. It
// suits a long linear operation: each stage ends where the next begins. A
// stage that never ends, because its operation threw, is not recorded.
export function beginStage(name) {
  const start = Date.now();
  return () => recordStage(name, start);
}

// stageAsync times a named stage of an operation that returns a promise, and
// returns its value. The stage is recorded whether it resolves or rejects.
export async function stageAsync(name, operation) {
  const end = beginStage(name);
  try {
    return await operation();
  } finally {
    end();
  }
}
