import { retentionInvocation } from "../runtime/harness-binary.mjs";

/** The value that confirms removal; only the Make command line can supply it. */
export const pruneConfirmation = "test-results-prune";

// The text form stays inside the command's output budget.
const maximumLines = 180;
const maximumBytes = 18000;
// Retained roots worth naming: the ones a reader may not expect to be kept.
const namedKeepReasons = new Set(["pinned", "incomplete", "unrecognized"]);

/**
 * Plan, and only when confirmed and not a dry run perform, the removal of
 * retained result roots under the authored retention policy.
 */
export function pruneTestResults({ dryRun = false, confirm = "", evidenceRoots = "" } = {}, { retention = retentionInvocation } = {}) {
  if (confirm && confirm !== pruneConfirmation) throw new Error(`CARTULARY_DESTRUCTIVE_CONFIRM must be ${pruneConfirmation}`);
  const apply = !dryRun && confirm === pruneConfirmation;
  return retention({ apply, evidenceRoots });
}

function size(bytes) {
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(1)}GiB`;
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(1)}MiB`;
  return `${Math.ceil(bytes / 1024)}KiB`;
}

/** The report as bounded text: totals, then removals oldest first, then the retained roots worth naming. */
export function renderRetention(report) {
  const { policy } = report;
  const kept = new Map();
  for (const root of report.roots) if (root.decision === "keep") kept.set(root.reason, (kept.get(root.reason) ?? 0) + 1);
  const keepCounts = ["recent", "within_policy", "pinned", "incomplete", "unrecognized"].map((reason) => `${reason}=${kept.get(reason) ?? 0}`).join(" ");
  const lines = [
    `[RETENTION] mode=${report.applied ? "applied" : "preview"} root=${report.results_root} roots=${report.roots.length} total=${size(report.total_bytes)} budget=${size(policy.maximum_total_bytes)} max_age_days=${policy.maximum_age_days} keep_recent=${policy.minimum_recent_per_target}`,
    `[RETENTION] remove=${report.remove_roots} (${size(report.remove_bytes)}) keep=${report.roots.length - report.remove_roots} ${keepCounts}` +
      `${report.unknown_pins ? ` unknown_pins=${report.unknown_pins}` : ""}${report.over_budget_by ? ` still_over_budget_by=${size(report.over_budget_by)}` : ""}`,
  ];
  let bytes = lines.join("\n").length;
  const verb = report.applied ? "REMOVED" : "DRY-RUN remove";
  const removals = report.roots.filter((root) => root.decision === "remove").sort((left, right) => right.age_days - left.age_days || (left.id < right.id ? -1 : 1));
  const retained = report.roots.filter((root) => root.decision === "keep" && namedKeepReasons.has(root.reason));
  const entries = [
    ...removals.map((root) => `${verb} ${report.results_root}/${root.id} ${root.reason} target=${root.target} age_days=${root.age_days} size=${size(root.bytes)}`),
    ...retained.map((root) => `${report.applied ? "KEPT" : "DRY-RUN keep"} ${report.results_root}/${root.id} ${root.reason}`),
  ];
  let shown = 0;
  for (const line of entries) {
    if (lines.length >= maximumLines || bytes + line.length + 1 > maximumBytes) break;
    lines.push(line);
    bytes += line.length + 1;
    shown += 1;
  }
  if (shown < entries.length) lines.push(`${entries.length - shown} more roots not listed`);
  if (!report.applied && report.remove_roots > 0) lines.push(`preview only; to remove, rerun with CARTULARY_DESTRUCTIVE_CONFIRM=${pruneConfirmation}`);
  return lines.join("\n");
}
