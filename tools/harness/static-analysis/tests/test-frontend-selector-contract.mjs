import "../../test-support/standalone-environment.mjs";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { checkFrontendImportBoundaries } from "../frontend-import-boundary-check.mjs";
import { createFixture, repository } from "./fixtures.mjs";

// The repository's own policy block decides the sides and the contract here.
const owner = JSON.parse(readFileSync(path.join(repository, "tools/frontend_import_boundaries.json"), "utf8"));
const contract = "packages/ui-contracts/src/demoSelectors.ts";
const contractImport = "../../../packages/ui-contracts/src/demoSelectors";

function configuration(selectorContract = owner.selector_contract) {
  return {
    schema_id: owner.schema_id,
    scan_roots: ["apps/web/src", "apps/web/e2e", "packages/ui-contracts/src"],
    rules: [],
    selector_contract: selectorContract,
  };
}

// A contract of one union and three test-ID functions, with every name and
// function used on both sides. Each test adds its own defect.
function selectorFixture(t, names = []) {
  const fixture = createFixture(t);
  fixture.write("apps/web/tsconfig.json", {
    compilerOptions: { strict: true, target: "ES2022", module: "ESNext", moduleResolution: "Bundler", noEmit: true, types: [] },
  });
  const union = ["plain", "wrapped", "looped-a", "looped-b", "supplied", "listed", "optional", ...names];
  fixture.write(contract, [
    `export type DemoName =\n${union.map((name) => `  | "${name}"`).join("\n")};`,
    "export function demoTestId(name: DemoName): string { return `demo-${name}`; }",
    "function inner(): string { return demoTestId(\"supplied\"); }",
    "export function demoSuppliedTestId(): string { return inner(); }",
    "export const demoListed: readonly DemoName[] = [\"listed\"];",
    "export function demoRowTestId(row: string): string { return `demo-row-${row}`; }",
    "export function demoSelector(name: DemoName): string { return `[data-testid=\"${demoTestId(name)}\"]`; }",
    "export const demoTable: Record<DemoName, string> = {",
    ...union.map((name) => `  "${name}": "${name}",`),
    "};",
  ].join("\n"));
  // The contract's own test pins every name and counts for neither side.
  fixture.write("packages/ui-contracts/src/demo-selectors.test.ts", [
    'import { type DemoName, demoTestId } from "./demoSelectors";',
    `const pinned: DemoName[] = [${union.map((name) => `"${name}"`).join(", ")}];`,
    "export const ids = pinned.map(demoTestId);",
  ].join("\n"));
  const uses = [
    `import { type DemoName, demoListed, demoRowTestId, demoSuppliedTestId, demoTestId } from "${contractImport}";`,
    "function wrapper(name: DemoName, chosen?: DemoName): string { return demoTestId(chosen ?? name); }",
    "export const ids: string[] = [",
    '  demoTestId("plain"), wrapper("wrapped", "optional"), demoSuppliedTestId(), demoRowTestId("1"), ...demoListed.map(demoTestId),',
    "];",
    'for (const name of ["looped-a", "looped-b"] as const) ids.push(demoTestId(name));',
  ].join("\n");
  fixture.write("apps/web/src/panel.ts", uses);
  fixture.write("apps/web/src/panel.test.ts", uses);
  fixture.write("apps/web/e2e/panel.spec.ts", "export const none = 0;");
  return fixture;
}

function selectorDiagnostics(fixture, selectorContract) {
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: configuration(selectorContract) });
  return result.diagnostics.map(({ file, level, line, ruleID, specifier }) => ({ file, level, line, ruleID, specifier }));
}

test("selector contract: names and functions used on both sides pass", (t) => {
  assert.deepEqual(selectorDiagnostics(selectorFixture(t)), []);
});

test("selector contract: a name must be rendered and read where the contract type is expected", (t) => {
  const fixture = selectorFixture(t, ["unrendered", "unread", "worded", "whole", "cast", "keyed"]);
  fixture.write("apps/web/src/extra.ts", [
    `import { type DemoName, demoTable, demoTestId } from "${contractImport}";`,
    'export const ids = [demoTestId("unread"), demoTestId("worded"), demoTestId("whole"), demoTestId("cast"), demoTestId("keyed")];',
    "export const table = demoTable;",
    "export const names = Object.keys(demoTable) as DemoName[];",
  ].join("\n"));
  fixture.write("apps/web/e2e/extra.spec.ts", [
    `import { type DemoName, demoTestId } from "${contractImport}";`,
    'export const read = demoTestId("unrendered");',
    // The same word as plain text, and as a capture name, is not a read.
    'export const word = "worded";',
    'export const capture = { name: "worded" };',
    // A value of the whole union says nothing about which names pass.
    "export function every(names: readonly DemoName[]): string[] { return names.map((name) => demoTestId(name)); }",
    'export const whole = every(["whole"] as readonly string[] as readonly DemoName[]);',
    'export const cast = demoTestId("ca" + "st" as DemoName);',
    // A key of a table of every name is not a use of the name.
    'export const keyed: Partial<Record<DemoName, number>> = { "keyed": 1 };',
  ].join("\n"));
  assert.deepEqual(selectorDiagnostics(fixture), [
    { file: contract, level: "error", line: 9, ruleID: "frontend-selector-name-unrendered", specifier: "unrendered" },
    { file: contract, level: "error", line: 10, ruleID: "frontend-selector-name-unread", specifier: "unread" },
    { file: contract, level: "error", line: 11, ruleID: "frontend-selector-name-unread", specifier: "worded" },
    { file: contract, level: "error", line: 12, ruleID: "frontend-selector-name-unread", specifier: "whole" },
    { file: contract, level: "error", line: 13, ruleID: "frontend-selector-name-unread", specifier: "cast" },
    { file: contract, level: "error", line: 14, ruleID: "frontend-selector-name-unread", specifier: "keyed" },
  ]);
});

test("selector contract: a name shared by two functions counts for the one it is passed to", (t) => {
  const fixture = selectorFixture(t);
  const source = readFileSync(path.join(fixture.root, contract), "utf8");
  fixture.write(contract, [
    source,
    'export function demoOtherTestId(name: "plain" | "other"): string { return `demo-other-${name}`; }',
  ].join("\n"));
  // Both sides pass "other" here, and "plain" only to the first function.
  const uses = `import { demoOtherTestId } from "${contractImport}";\nexport const id = demoOtherTestId("other");`;
  fixture.write("apps/web/src/extra.ts", uses);
  fixture.write("apps/web/e2e/extra.spec.ts", uses);
  const line = source.split("\n").length + 1;
  assert.deepEqual(selectorDiagnostics(fixture), [
    { file: contract, level: "error", line, ruleID: "frontend-selector-name-unread", specifier: "plain" },
    { file: contract, level: "error", line, ruleID: "frontend-selector-name-unrendered", specifier: "plain" },
  ]);
});

test("selector contract: a test-ID function must be used on both sides", (t) => {
  const fixture = selectorFixture(t);
  const source = readFileSync(path.join(fixture.root, contract), "utf8");
  fixture.write(contract, [
    source,
    "export function demoOrphanTestId(row: string): string { return `demo-orphan-${row}`; }",
    "export function demoGhostTestId(row: string): string { return `demo-ghost-${row}`; }",
    "export function demoUnusedTestId(row: string): string { return `demo-unused-${row}`; }",
    // Not a test-ID function by name: no rule covers it.
    "export function demoRowSelector(row: string): string { return `[data-testid=\"${demoRowTestId(row)}\"]`; }",
  ].join("\n"));
  fixture.write("apps/web/src/extra.ts", `import { demoOrphanTestId } from "${contractImport}";\nexport const id = demoOrphanTestId("1");`);
  fixture.write("apps/web/e2e/extra.spec.ts", `import { demoGhostTestId } from "${contractImport}";\nexport const id = demoGhostTestId("1");`);
  const line = source.split("\n").length;
  assert.deepEqual(selectorDiagnostics(fixture), [
    { file: contract, level: "error", line: line + 1, ruleID: "frontend-selector-function-unread", specifier: "demoOrphanTestId" },
    { file: contract, level: "error", line: line + 2, ruleID: "frontend-selector-function-unrendered", specifier: "demoGhostTestId" },
    { file: contract, level: "error", line: line + 3, ruleID: "frontend-selector-function-unread", specifier: "demoUnusedTestId" },
    { file: contract, level: "error", line: line + 3, ruleID: "frontend-selector-function-unrendered", specifier: "demoUnusedTestId" },
  ]);
});

test("selector contract: production renders the test attribute and never reads it", (t) => {
  const fixture = selectorFixture(t);
  fixture.write("apps/web/src/focus.ts", [
    "export function render(element: HTMLElement, id: string): void {",
    "  element.dataset.testid = id;",
    '  element.setAttribute("data-testid", id);',
    '  element.removeAttribute("data-testid");',
    "}",
    'export const props = { "data-testid": "plain" };',
    "export function find(root: HTMLElement, id: string): Element | undefined {",
    "  if (root.dataset.testid === id) return root;",
    '  if (root.getAttribute("data-testid") === id) return root;',
    '  return root.querySelector(`[data-testid="${id}"]`) ?? root.querySelector("[data-testid]") ?? undefined;',
    "}",
    // A contract function that writes the selector is the same read.
    `import { demoSelector } from "${contractImport}";`,
    'export const built = demoSelector("plain");',
  ].join("\n"));
  // Tests read the attribute: that is what it is for.
  fixture.write("apps/web/src/focus.test.ts", [
    `import { demoSelector } from "${contractImport}";`,
    'export const read = (root: HTMLElement) => root.dataset.testid ?? root.querySelector("[data-testid]") ?? demoSelector("plain");',
  ].join("\n"));
  const read = { file: "apps/web/src/focus.ts", level: "error", ruleID: "frontend-selector-attribute-read", specifier: "data-testid" };
  assert.deepEqual(selectorDiagnostics(fixture), [
    { ...read, line: 8 }, { ...read, line: 9 }, { ...read, line: 10 }, { ...read, line: 10 }, { ...read, line: 13 },
  ]);
});

test("selector contract: a policy that finds no contract or no compiler options fails", (t) => {
  const fixture = selectorFixture(t);
  const block = owner.selector_contract;
  for (const [selectorContract, message] of [
    [{ ...block, contract_modules: ["packages/ui-contracts/src/*Absent.ts"] }, /selector_contract\.contract_modules matches no scanned source/],
    [{ ...block, compiler_options: "apps/web/absent.json" }, /selector_contract\.compiler_options does not exist: apps\/web\/absent\.json/],
    [{ ...block, contract_modules: [] }, /selector_contract\.contract_modules must be a non-empty array/],
    [{ ...block, test_sources: undefined }, /selector_contract\.test_sources must be a non-empty array/],
    [{ ...block, test_attribute: "id" }, /selector_contract\.test_attribute must be a one-word data attribute/],
    [[], /selector_contract must be an object/],
  ]) {
    assert.throws(() => selectorDiagnostics(fixture, selectorContract), message, JSON.stringify(selectorContract));
  }
});
