import { browserCompatibility } from "./browser-compatibility.mjs";
import { semanticJSONDigest } from "../contract/semantic-json.mjs";

// The generated group is a compatibility partition. Only selected catalog rows
// become executable cohorts, so selection never inherits an obsolete file split.
// The Go planner packs cohorts; a group runner validates the cohort its
// command names against the partition.
//
// A cohort's rows come from the plan's bindings (TH-HARNESS-REQ-807): their
// selection, and nothing of the catalog. A row the generator placed in the
// partition shares its compatibility, so the cohort holds to the partition
// by membership, spec file and project.
export function browserCohort(partition, rows, policy) {
  const ordered = [...rows].sort((a, b) => a.row_id < b.row_id ? -1 : a.row_id > b.row_id ? 1 : 0);
  const available = new Set(partition.selectedRowIDs);
  const compatibility = browserCompatibility(partition, policy);
  if (ordered.length === 0 || new Set(ordered.map((row) => row.row_id)).size !== ordered.length ||
      (partition.stateScope !== "test_owned" && ordered.length !== 1) ||
      ordered.some((row) => !available.has(row.row_id) || row.runner !== "playwright" ||
        row.selector.project_id !== partition.project || !partition.specs.includes(row.selector.file))) {
    throw new Error(`browser cohort violates compatibility partition ${partition.name}`);
  }
  const digest = semanticJSONDigest({
    compatibility,
    selections: ordered.map((row) => ({
      row_id: row.row_id, file: row.selector.file,
      cases: row.selector.titles.map((title, index) => ({
        title, scenario_id: row.selector.scenario_ids?.[index] ?? null,
      })).sort((a, b) => a.title < b.title ? -1 : a.title > b.title ? 1 : 0),
    })),
  }).replace(/^sha256:/u, "");
  return {
    ...partition,
    partitionName: partition.name,
    name: `cohort-${digest}`,
    selectedRowIDs: ordered.map((row) => row.row_id),
    specs: [...new Set(ordered.map((row) => row.selector.file))].sort(),
  };
}

// A test-owned cohort runs to completion: each test owns its state, so one
// failure cannot poison the next, and every failing test is reported. A cohort
// whose tests share state stops at its first failure (A27).
export function playwrightFailureArguments(cohort) {
  return cohort.stateScope === "test_owned" ? [] : ["--max-failures=1"];
}

const bindingMembers = new Set(["file", "project_id", "row_id", "runner", "scenario_ids", "selectors"]);
const text = (value) => typeof value === "string" && value !== "";

// The rows of a browser group, from the Playwright bindings the plan states
// for it: each row's file, project, exact titles and, for a visual row, the
// scenario of each title. The runtime hands them to the group runner on its
// standard input; the runner passes them to its reporter. Anything else is
// refused.
export function playwrightBindingRows(bindings) {
  if (!Array.isArray(bindings) || bindings.length === 0) throw new Error("browser group requires its Playwright bindings");
  const rows = bindings.map((binding) => {
    if (binding === null || typeof binding !== "object" || Array.isArray(binding) ||
        !Object.keys(binding).every((key) => bindingMembers.has(key)) || binding.runner !== "playwright" ||
        !text(binding.row_id) || !text(binding.file) || !text(binding.project_id) ||
        !Array.isArray(binding.selectors) || binding.selectors.length === 0 || !binding.selectors.every(text) ||
        (binding.scenario_ids !== undefined && (!Array.isArray(binding.scenario_ids) ||
          binding.scenario_ids.length !== binding.selectors.length || !binding.scenario_ids.every(text)))) {
      throw new Error("malformed Playwright binding");
    }
    return { row_id: binding.row_id, runner: "playwright", selector: {
      file: binding.file, project_id: binding.project_id, titles: [...binding.selectors],
      ...(binding.scenario_ids ? { scenario_ids: [...binding.scenario_ids] } : {}),
    } };
  });
  if (new Set(rows.map((row) => row.row_id)).size !== rows.length) throw new Error("duplicate Playwright binding");
  return rows;
}

// The bindings of rows, as the plan states them.
export function playwrightBindings(rows) {
  return rows.map((row) => ({ row_id: row.row_id, runner: "playwright", selectors: row.selector.titles,
    project_id: row.selector.project_id, file: row.selector.file,
    ...(row.selector.scenario_ids ? { scenario_ids: row.selector.scenario_ids } : {}) }));
}
