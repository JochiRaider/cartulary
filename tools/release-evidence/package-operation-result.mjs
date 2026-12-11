// A package operation's outcome is read from the package's own result line,
// cartulary.package_operation_result.v2, validated by its schema. Callers never
// search a child's raw output for reason codes: the line already carries the
// step's closed reason, and anything else a child writes stays unread.
import validatePackageOperationResult from "../harness/contract/generated/schema-validators/validateCartularyPackageOperationResult.cjs";

const code = /^[a-z][a-z0-9]*(?:_[a-z0-9]+)+$/u;

/** The validated result one line carries, or null. */
export function packageOperationResult(line) {
  if (!line.startsWith("{")) return null;
  try {
    const value = JSON.parse(line);
    return validatePackageOperationResult(value) ? value : null;
  } catch {
    return null;
  }
}

/**
 * A failed command's outcome for a diagnostic: the gate and reason of the last
 * valid package result on its standard error, else the closed error codes of a
 * single structured result on its standard output, else nothing.
 */
export function commandOutcome({ stdout = "", stderr = "" }) {
  const result = `${stderr}`.split("\n").map(packageOperationResult).filter(Boolean).at(-1);
  if (result) return `gate ${result.gate}; reason ${result.reason ?? "none"}`;
  let error;
  try { error = JSON.parse(`${stdout}`.trim())?.error; } catch { /* not one structured result */ }
  const errorCode = typeof error?.code === "string" && code.test(error.code) ? error.code : null;
  const reason = [error?.details?.reason_code, error?.reason_code].find(value => typeof value === "string" && code.test(value)) ?? null;
  return errorCode ? `error ${errorCode}; reason ${reason ?? "none"}` : "no structured outcome";
}
