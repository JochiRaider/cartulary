import { loadExecutionTopology } from "../generated-artifacts/execution-topology.mjs";
import { impactInvocation, planCommand } from "../runtime/harness-binary.mjs";

// The text form stays inside the command's output budget.
const maximumLines = 110;
const maximumBytes = 7400;

/**
 * The cache-impact report of public command target: which of its cached units
 * a change-set would re-run. The change-set is the paths listed in input, each
 * first-parent commit of range, or, with neither, the working tree's
 * difference from HEAD.
 */
export function buildCacheImpact(root, target, { input = "", range = "" } = {}, {
  impact = impactInvocation, surface = loadExecutionTopology({ root }).taskSurface,
} = {}) {
  const entry = surface.targets.find((candidate) => candidate.name === target && candidate.target_class === "public");
  if (!entry) throw new Error(`unknown public target ${target}`);
  if (input && range) throw new Error("INPUT and RANGE are alternatives");
  const changes = [...(input ? ["--paths-file", input] : []), ...(range ? ["--range", range] : [])];
  return planCommand({ root, surface, target, plan: (args, options) => impact([...args, ...changes], options) });
}

const seconds = (milliseconds) => (milliseconds / 1000).toFixed(milliseconds < 10000 ? 1 : 0);

function changeSetLine(set, eligible) {
  return `${set.label} class=${set.class} units=${set.invalidated_units}/${eligible} work_s=${seconds(set.invalidated_work_ms)} paths=${set.paths} outside=${set.outside_paths} roots=${set.roots.join(",") || "-"}`;
}

/** The report as bounded text: one change-set in detail, or a range as a summary and one line per change-set. */
export function renderCacheImpact(report) {
  const lines = [`target=${report.target} units=${report.units} eligible=${report.eligible_units} eligible_work_s=${seconds(report.eligible_work_ms)} change_sets=${report.change_sets.length}`];
  if (report.change_sets.length === 1) {
    const [set] = report.change_sets;
    lines.push(changeSetLine(set, report.eligible_units));
    for (const unit of set.units) {
      const rows = unit.rows === 0 ? "" : ` ${unit.first_row}${unit.rows > 1 ? ` (+${unit.rows - 1} rows)` : ""}`;
      lines.push(`  ${seconds(unit.estimated_work_ms)}s ${unit.unit_id}${rows} ${unit.paths.map((entry) => entry.path).join(" ")}`);
    }
    if (set.invalidated_units > set.units.length) lines.push(`  ${set.invalidated_units - set.units.length} more units`);
    // Why the units hold what changed, heaviest first.
    for (const origin of set.origins) {
      lines.push(`  origin units=${origin.units} work_s=${seconds(origin.estimated_work_ms)} kind=${origin.kind}${origin.path ? ` path=${origin.path}` : ""}${origin.file ? ` file=${origin.file}` : ""}`);
    }
    if (set.origins_omitted > 0) lines.push(`  ${set.origins_omitted} more origins`);
    return lines.join("\n");
  }
  const { summary } = report;
  lines.push(`summary none=${summary.none} some=${summary.some} all=${summary.all} median_work_s=${seconds(summary.median_invalidated_work_ms)} p90_work_s=${seconds(summary.p90_invalidated_work_ms)}`);
  let bytes = lines.join("\n").length;
  for (const [index, set] of report.change_sets.entries()) {
    const line = changeSetLine(set, report.eligible_units);
    if (lines.length >= maximumLines || bytes + line.length + 1 > maximumBytes) {
      lines.push(`${report.change_sets.length - index} more change-sets; JSON=1 lists every one`);
      break;
    }
    lines.push(line);
    bytes += line.length + 1;
  }
  return lines.join("\n");
}
