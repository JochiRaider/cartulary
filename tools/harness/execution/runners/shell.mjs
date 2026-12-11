import { publicExitCodeForFailure } from "../../contract/failure-taxonomy.mjs";
import { interruptedRowResult } from "./row-results.mjs";

// A shell row selects one operation, which its binding names. Planning
// resolved the operation; the operation runner loads its definition.
export function buildShellInvocations(rows) {
  return rows.map((row) => {
    const [operation] = row.selectors;
    if (row.selectors.length !== 1 || !/^harness\.[a-z][a-z0-9_]*$/u.test(operation)) {
      throw new Error(`shell row ${row.row_id} has no canonical operation`);
    }
    return {
      command: process.execPath,
      args: ["tools/harness/execution/operation-runner-cli.mjs", operation],
      rows: [{ row_id: row.row_id, selectors: [operation] }],
    };
  });
}

export function adaptShellInvocation(invocation, result) {
  const failure = result.commandFailure;
  // A child ended by a signal has no exit status. Unless the operation
  // reported its own failure first, its row was interrupted.
  if (result.signal && (!failure || failure.failure_class === "interrupted")) {
    return invocation.rows.map((row) => interruptedRowResult(row.row_id, result));
  }
  const terminalState = result.status === 0 && !failure ? "passed" : "failed";
  return invocation.rows.map((row) => ({
    row_id: row.row_id,
    terminal_state: terminalState,
    duration_ms: 0,
    exit_code: result.status ?? publicExitCodeForFailure(failure),
    failure_class: terminalState === "passed" ? null : result.status === 0 ? "harness" : failure?.failure_class ?? "product",
    failure_reason: terminalState === "passed" ? null : result.status === 0 ? "scheduler_accounting_error" : failure?.failure_reason ?? "test_assertion_failure",
    failure_diagnostic: null,
  }));
}
