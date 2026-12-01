import { loadExecutionTopology } from "../generated-artifacts/execution-topology.mjs";
import { affectedInvocation, planCommand } from "../runtime/harness-binary.mjs";

// The text form stays inside the command's output budget.
const maximumLines = 110;
const maximumBytes = 7400;

// The aggregates whose affected work test-slice AFFECTED runs.
export const affectedAggregates = ["check", "ci"];

/**
 * The affected set of a change for aggregate target (TH-HARNESS-REQ-880):
 * the units whose selection closure holds a path the change touched, and
 * those every change affects. The change is the paths listed in changes, or
 * the working tree's difference from HEAD.
 */
export function buildAffectedSet(root, target, { changes = "" } = {}, {
  affected = affectedInvocation, surface = loadExecutionTopology({ root }).taskSurface,
} = {}) {
  if (!affectedAggregates.includes(target)) throw new Error(`TARGET must be one of ${affectedAggregates.join(", ")}`);
  const args = changes ? ["--changes-file", changes] : [];
  return planCommand({ root, surface, target, plan: (planArgs, options) => affected([...planArgs, ...args], options) });
}

const seconds = (milliseconds) => (milliseconds / 1000).toFixed(milliseconds < 10000 ? 1 : 0);

/** The report as bounded text: a summary, one line per affected unit, and the command that runs the set. */
export function renderAffectedSet(report, { changes = "" } = {}) {
  const lines = [`target=${report.target} change=${report.change_set.label} paths=${report.change_set.paths} outside=${report.change_set.outside_paths} units=${report.affected_units}/${report.units} always=${report.always_units} rows=${report.rows} operations=${report.operations} work_s=${seconds(report.estimated_work_ms)}`];
  let bytes = lines[0].length;
  for (const [index, unit] of report.affected.entries()) {
    const why = unit.always ? `always=${unit.always}` : `paths=${unit.paths.join(",")}`;
    const rows = unit.rows.length === 0 ? "" : ` ${unit.rows[0]}${unit.rows.length > 1 ? ` (+${unit.rows.length - 1} rows)` : ""}`;
    const line = `  ${seconds(unit.estimated_work_ms)}s ${unit.unit_id}${rows} ${why}`;
    if (lines.length >= maximumLines - 2 || bytes + line.length + 1 > maximumBytes - 200) {
      lines.push(`  ${report.affected.length - index} more units; JSON=1 lists every one`);
      break;
    }
    lines.push(line);
    bytes += line.length + 1;
  }
  if (report.affected.length !== 0) {
    lines.push(`run: make test-slice AFFECTED=${report.target}${changes ? ` CHANGES=${changes}` : ""}`);
  }
  return lines.join("\n");
}
