import { loadExecutionTopology } from "../generated-artifacts/execution-topology.mjs";
import { impactInvocation, planCommand } from "../runtime/harness-binary.mjs";

// The text form stays inside the command's output budget.
const maximumLines = 110;
const maximumBytes = 7400;

/**
 * The cache-impact report of public command target: which of its cached units
 * a change-set would re-run, whether it touches source a product owner
 * owns, and what each candidate kind would re-run if its results were reused
 * (G112). The change-set is the paths listed in input, each first-parent
 * commit of range, the commits that hold the last window product change-sets,
 * or, with none, the working tree's difference from HEAD.
 */
export function buildCacheImpact(root, target, { input = "", range = "", window = "" } = {}, {
  impact = impactInvocation, surface = loadExecutionTopology({ root }).taskSurface,
} = {}) {
  const entry = surface.targets.find((candidate) => candidate.name === target && candidate.target_class === "public");
  if (!entry) throw new Error(`unknown public target ${target}`);
  if ([input, range, window].filter(Boolean).length > 1) throw new Error("INPUT, RANGE and WINDOW are alternatives");
  const changes = [...(input ? ["--paths-file", input] : []), ...(range ? ["--range", range] : []), ...(window ? ["--window", String(window)] : [])];
  return planCommand({ root, surface, target, plan: (args, options) => impact([...args, ...changes], options) });
}

const seconds = (milliseconds) => (milliseconds / 1000).toFixed(milliseconds < 10000 ? 1 : 0);
const permille = (value) => `${(value / 10).toFixed(1)}%`;

function changeSetLine(set, eligible) {
  return `${set.label} class=${set.class} reach=${set.reach} units=${set.invalidated_units}/${eligible} work_s=${seconds(set.invalidated_work_ms)} longest_s=${seconds(set.longest.estimated_work_ms)} paths=${set.paths} outside=${set.outside_paths} roots=${set.roots.join(",") || "-"}`;
}

function candidateLine(candidate) {
  return `  candidate kind=${candidate.kind} items=${candidate.invalidated_items} fresh=${candidate.fresh_items} units=${candidate.invalidated_units} work_s=${seconds(candidate.invalidated_work_ms)} today_s=${seconds(candidate.current_work_ms)}`;
}

/** The report as bounded text: one change-set in detail, or many as a summary and one line per change-set. */
export function renderCacheImpact(report) {
  const lines = [`target=${report.target} units=${report.units} eligible=${report.eligible_units} eligible_work_s=${seconds(report.eligible_work_ms)} always_run=${report.always_run_units} always_run_work_s=${seconds(report.always_run_work_ms)} longest_always=${report.longest_always_run.unit_id || "-"}:${seconds(report.longest_always_run.estimated_work_ms)}s fresh=${report.fresh_units} fresh_work_s=${seconds(report.fresh_work_ms)} longest_fresh=${report.longest_fresh.unit_id || "-"}:${seconds(report.longest_fresh.estimated_work_ms)}s change_sets=${report.change_sets.length}`];
  for (const candidate of report.candidates) {
    lines.push(`candidates kind=${candidate.kind} units=${candidate.units} items=${candidate.items} fresh=${candidate.fresh_items} work_s=${seconds(candidate.work_ms)}`);
  }
  if (report.change_sets.length === 1) {
    const [set] = report.change_sets;
    lines.push(changeSetLine(set, report.eligible_units));
    for (const unit of set.units) {
      const rows = unit.rows === 0 ? "" : ` ${unit.first_row}${unit.rows > 1 ? ` (+${unit.rows - 1} rows)` : ""}`;
      lines.push(`  ${seconds(unit.estimated_work_ms)}s ${unit.unit_id}${rows} ${unit.paths.map((entry) => entry.path).join(" ")}`);
    }
    if (set.invalidated_units > set.units.length) lines.push(`  ${set.invalidated_units - set.units.length} more units`);
    // Why the units hold what changed, heaviest first, and what each origin
    // alone accounts for.
    for (const origin of set.origins) {
      lines.push(`  origin units=${origin.units} work_s=${seconds(origin.estimated_work_ms)} exclusive_units=${origin.exclusive_units} exclusive_work_s=${seconds(origin.exclusive_work_ms)} kind=${origin.kind}${origin.path ? ` path=${origin.path}` : ""}${origin.file ? ` file=${origin.file}` : ""}`);
    }
    if (set.origins_omitted > 0) lines.push(`  ${set.origins_omitted} more origins`);
    for (const candidate of set.candidates) lines.push(candidateLine(candidate));
    return lines.join("\n");
  }
  const { summary } = report;
  if (report.window) {
    lines.push(`window product_change_sets=${report.window.product_change_sets} commits=${report.window.commits} limit_reached=${report.window.limit_reached}`);
  }
  lines.push(`summary classes none=${summary.none} harness=${summary.harness} product=${summary.product} reach none=${summary.reach_none} some=${summary.reach_some} all=${summary.reach_all} median_work_s=${seconds(summary.median_invalidated_work_ms)} p90_work_s=${seconds(summary.p90_invalidated_work_ms)}`);
  const product = summary.product_distribution;
  lines.push(`product change_sets=${product.change_sets} median_work_s=${seconds(product.median_invalidated_work_ms)} p90_work_s=${seconds(product.p90_invalidated_work_ms)} median_longest_s=${seconds(product.median_longest_ms)} p90_longest_s=${seconds(product.p90_longest_ms)}`);
  for (const candidate of summary.candidates) {
    lines.push(`candidate kind=${candidate.kind} affected=${candidate.affected} mean_rerun=${permille(candidate.mean_rerun_permille)} median_rerun=${permille(candidate.median_rerun_permille)} reusing_all=${candidate.reusing_all} product_reusing_all=${candidate.product_reusing_all}`);
  }
  // What the product change-sets re-run, by origin: the hub packages and
  // declarations whose changes cost most (G125).
  for (const driver of summary.drivers.slice(0, 10)) {
    lines.push(`driver change_sets=${driver.change_sets} work_s=${seconds(driver.work_ms)} exclusive_work_s=${seconds(driver.exclusive_work_ms)} kind=${driver.kind}${driver.path ? ` path=${driver.path}` : ""}${driver.file ? ` file=${driver.file}` : ""}`);
  }
  if (summary.drivers.length + summary.drivers_omitted > 10) lines.push(`${summary.drivers.length + summary.drivers_omitted - 10} more drivers; JSON=1 lists ${summary.drivers.length}`);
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
