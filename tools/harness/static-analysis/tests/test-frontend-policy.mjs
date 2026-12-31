import "../../test-support/standalone-environment.mjs";
import assert from "node:assert/strict";
import { readFileSync, mkdirSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { checkFrontendImportBoundaries } from "../frontend-import-boundary-check.mjs";
import { createFixture, repository } from "./fixtures.mjs";
import validateProtocolTsFrontendEntrypoints from "../../contract/generated/schema-validators/validateCartularyProtocolTsFrontendEntrypoints.cjs";

const owner = JSON.parse(readFileSync(path.join(repository, "tools/frontend_import_boundaries.json"), "utf8"));
// These fixtures hold no selector contract; that pass has its own tests.
delete owner.selector_contract;

// Exact error-level diagnostics: count, rule and file. An expected entry
// without a file pins the rule alone.
function assertErrorDiagnostics(result, expected) {
  const describe = JSON.stringify(result.diagnostics);
  assert.equal(result.errorCount, expected.length, describe);
  const order = (left, right) => `${left.ruleID}\u0000${left.file ?? ""}`.localeCompare(`${right.ruleID}\u0000${right.file ?? ""}`);
  const actual = result.diagnostics.filter((entry) => entry.level === "error")
    .map((entry) => ({ ruleID: entry.ruleID, file: entry.file })).sort(order);
  const wanted = [...expected].sort(order);
  assert.deepEqual(actual.map((entry, index) => (wanted[index]?.file === undefined ? { ruleID: entry.ruleID } : entry)), wanted, describe);
}

function frontendFixture(t) {
  const fixture = createFixture(t);
  const roots = owner.rules.flatMap((rule) => (rule.restricted_imports ?? [])
    .filter((entry) => entry.kind === "workspace_package_facade")
    .flatMap((entry) => entry.package_roots));
  for (const directory of new Set(roots)) {
    const name = path.posix.basename(directory);
    fixture.write(`${directory}/package.json`, {
      name: `@cartulary/${name}`,
      exports: name === "test-utils" ? { "./grid": "./src/grid.ts" } : {
        ".": "./src/index.ts", ...(name === "grid-adapter" ? { "./test-support": "./src/test-support.tsx" } : {}),
      },
    });
  }
  mkdirSync(path.join(fixture.root, "apps/web/src"), { recursive: true });
  fixture.write("packages/grid-adapter/src/index.tsx", 'import "react-data-grid/lib/styles.css";');
  fixture.write("contracts/design/tokens.v1.json", readFileSync(path.join(repository, "contracts/design/tokens.v1.json"), "utf8"));
  return fixture;
}

test("frontend support boundaries distinguish executable dependencies from comments", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/workbook.spec.ts", '// page.locator(".rdg-cell");\npage.getByRole("grid");');
  fixture.write("packages/test-utils/src/grid.ts", '// /api/v1/ X-Cartulary-Test-Route-Token CARTULARY_TEST_ROUTE_TOKEN\nexport const role = "grid";');
  fixture.write("packages/grid-adapter/src/selectors.ts", 'export const cell = ".rdg-cell";');
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

for (const [name, file, source, ruleID] of [
  ["vendor selector", "apps/web/e2e/workbook.spec.ts", 'page.locator(".rdg-cell");', "web-e2e-grid-vendor-selector-boundary"],
  ["vendor template", "apps/web/e2e/workbook.spec.ts", 'page.locator(`.rdg-cell-${column}`);', "web-e2e-grid-vendor-selector-boundary"],
  ["application route", "packages/test-utils/src/grid.ts", 'fetch(`/api/v1/incidents/${id}`);', "frontend-test-utils-route-control-boundary"],
  ["control header", "packages/test-utils/src/grid.ts", 'const headers = { "X-Cartulary-Test-Route-Token": token };', "frontend-test-utils-route-control-boundary"],
  ["control environment", "packages/test-utils/src/grid.ts", 'const token = process.env.CARTULARY_TEST_ROUTE_TOKEN;', "frontend-test-utils-route-control-boundary"],
]) {
  test(`frontend support boundaries reject ${name}`, (t) => {
    const fixture = frontendFixture(t);
    fixture.write(file, source);
    const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
    const matches = result.diagnostics.filter((entry) => entry.ruleID === ruleID);
    assert.equal(matches.length, 1, JSON.stringify(result.diagnostics));
    assert.equal(matches[0].file, file);
    assert.equal(matches[0].line, 1);
  });
}

for (const [name, source, line] of [
  ["a presence branch", "if (await tab.isVisible()) await tab.click();", 1],
  ["a negated presence branch", "if (!(await panel.isVisible())) await open.click();", 1],
  ["a counted branch", "if ((await close.count()) > 0) await close.click();", 1],
  ["a presence choice", "const target = (await choose.count()) ? choose : other;", 1],
  ["a short-circuit action", "(await cancel.isEnabled()) && (await cancel.click());", 1],
  ["a presence loop", 'while (await dialog.isVisible()) await page.keyboard.press("Escape");', 1],
  ["a presence loop bound", "for (let moves = 0; moves < 40 && (await earlier.isEnabled()); moves++) await earlier.click();", 1],
  ["a counted loop bound", "const rows = await grid.count();\nfor (let index = 0; index < rows; index++) await grid.nth(index).click();", 2],
  ["a sampled presence", "const open = await options.isVisible();\nif (open) await options.click();", 2],
  ["a retried presence action", "await expect(async () => {\n  if (await more.isHidden()) await toggle.click();\n}).toPass();", 2],
]) {
  test(`frontend support boundaries reject ${name}`, (t) => {
    const fixture = frontendFixture(t);
    fixture.write("apps/web/e2e/workbook.spec.ts", source);
    const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
    const matches = result.diagnostics.filter((entry) => entry.ruleID === "web-e2e-presence-conditional-boundary");
    assert.equal(matches.length, 1, JSON.stringify(result.diagnostics));
    assert.equal(matches[0].file, "apps/web/e2e/workbook.spec.ts");
    assert.equal(matches[0].line, line);
  });
}

test("frontend support boundaries allow settled reads of presence", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/workbook.spec.ts", [
    "expect(await toast.isVisible()).toBe(false);",
    "for (const row of await grid.all()) await row.click();",
    'await expect.poll(async () => ((await main.isVisible()) ? "ready" : "loading")).toBe("ready");',
  ].join("\n"));
  fixture.write("apps/web/e2e/support/runtime/settledAlternative.ts", "if (await primary.isVisible()) chosen = primary;");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.deepEqual(result.diagnostics.filter((entry) => entry.ruleID === "web-e2e-presence-conditional-boundary"), []);
});

for (const [name, file, source, line] of [
  ["a direct size change", "workbook.spec.ts", "await page.setViewportSize({ width: 800, height: 600 });", 1],
  ["a size change in support code", "support/visual/study.ts", "export const narrow = (page) =>\n  page.setViewportSize({ width: 800, height: 600 });", 2],
  ["a size change of a second page", "workbook.spec.ts", "const viewer = await context.newPage();\nawait viewer.setViewportSize(size);", 2],
  ["an optional size change", "workbook.spec.ts", "await page?.setViewportSize(size);", 1],
  ["a size change by name", "workbook.spec.ts", 'await page["setViewportSize"](size);', 1],
  ["a size change taken from the page", "workbook.spec.ts", "const { setViewportSize } = page;", 1],
  ["a renamed size change taken from the page", "workbook.spec.ts", "const { setViewportSize: resize } = page;", 1],
]) {
  test(`frontend support boundaries reject ${name}`, (t) => {
    const fixture = frontendFixture(t);
    fixture.write(`apps/web/e2e/${file}`, source);
    const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
    const matches = result.diagnostics.filter((entry) => entry.ruleID === "web-e2e-viewport-size-boundary");
    assert.equal(matches.length, 1, JSON.stringify(result.diagnostics));
    assert.equal(matches[0].file, `apps/web/e2e/${file}`);
    assert.equal(matches[0].line, line);
  });
}

test("frontend support boundaries allow a size change that settles and a page's test double", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/workbook.spec.ts", [
    "await viewportSettlesAt(page, { width: 800, height: 600 });",
    "const page = await browser.newPage({ viewport: { width: 800, height: 600 } });",
  ].join("\n"));
  fixture.write("apps/web/e2e/support/runtime/viewportLayout.ts", "await page.setViewportSize(size);");
  fixture.write("apps/web/e2e/support/accessibility/presentation.test.ts", "const page = { setViewportSize: async (next) => resize(next) };");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.deepEqual(result.diagnostics.filter((entry) => entry.ruleID === "web-e2e-viewport-size-boundary"), []);
});

for (const [name, source, line] of [
  ["an attribute branch", 'if ((await menu.getAttribute("open")) === null) await summary.click();', 1],
  ["a text choice", 'const next = (await status.textContent()) === "Saved" ? done : pending;', 1],
  ["an attribute default", 'const id = (await tab.getAttribute("id")) ?? "";', 1],
  ["a caught text default", 'const state = (await saveState.textContent().catch(() => null)) ?? "unavailable";', 1],
  ["a field value branch", "if ((await filter.inputValue()) !== id) await filter.fill(id);", 1],
  ["a sampled attribute", 'const expanded = await trigger.getAttribute("aria-expanded");\nif (expanded === "true") await trigger.click();', 2],
  ["a focus loop exit", 'for (let step = 0; step < 9; step++) {\n  if (await button.evaluate((element) => element === document.activeElement)) break;\n  await page.keyboard.press("Tab");\n}', 2],
  ["a retried text action", "await expect(async () => {\n  if ((await count.innerText()) === \"0\") await add.click();\n}).toPass();", 2],
]) {
  test(`frontend support boundaries reject ${name}`, (t) => {
    const fixture = frontendFixture(t);
    fixture.write("apps/web/e2e/workbook.spec.ts", source);
    const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
    const matches = result.diagnostics.filter((entry) => entry.ruleID === "web-e2e-snapshot-conditional-boundary");
    assert.equal(matches.length, 1, JSON.stringify(result.diagnostics));
    assert.equal(matches[0].file, "apps/web/e2e/workbook.spec.ts");
    assert.equal(matches[0].line, line);
  });
}

test("frontend support boundaries allow settled reads of attributes, text and focus", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/workbook.spec.ts", [
    'await expect(trigger).toHaveAttribute("aria-expanded", "true");',
    'expect(await field.inputValue()).toBe("value");',
    'if ((await tab.getAttribute("id")) === null) throw new Error("the tab has no id");',
    'throw new Error(`state ${(await status.textContent()) ?? "unavailable"}`);',
    'await expect.poll(async () => (await status.textContent()) ?? "").toBe("Saved");',
    'const kind = await page.evaluate(() => document.body.getAttribute("data-kind") ?? "none");',
    'if ((await field.evaluate((element) => element.tagName)) === "SELECT") await field.selectOption("a");',
    'const mode = await bar.getAttribute("data-mode");',
    'expect(mode).toBe("base");',
    "await page.evaluate(() => {",
    "  const mode = document.body.dataset.mode;",
    '  if (mode === "base") document.body.focus();',
    "});",
  ].join("\n"));
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.deepEqual(result.diagnostics.filter((entry) => entry.ruleID === "web-e2e-snapshot-conditional-boundary"), []);
});

for (const [name, source] of [
  ["named import", 'import { requestPublicJsonObserved as raw } from "./support/transport/rawPublicJson";'],
  ["namespace import", 'import * as raw from "./support/transport/rawPublicJson";'],
  ["re-export", 'export * from "./support/transport/rawPublicJson";'],
  ["dynamic import", 'void import("./support/transport/rawPublicJson");'],
]) {
  test(`frontend transport boundary rejects raw ${name}`, (t) => {
    const fixture = frontendFixture(t);
    fixture.write("apps/web/e2e/workbook.spec.ts", source);
    const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
    assert.ok(result.diagnostics.some((entry) => entry.ruleID === "web-e2e-raw-json-transport-boundary"), JSON.stringify(result.diagnostics));
  });
}

test("frontend transport boundary admits operation and test consumers without exposing raw execution through context", (t) => {
  const fixture = frontendFixture(t);
  for (const file of ["publicHttpOperationClient.ts", "publicJsonClient.test.ts"]) {
    fixture.write(`apps/web/e2e/support/transport/${file}`, 'import { requestPublicJsonObserved } from "./rawPublicJson";');
  }
  fixture.write("apps/web/e2e/workbook.spec.ts", 'import { atJsonOrigin } from "./support/transport/publicJsonClient";');
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  assert.equal(checkFrontendImportBoundaries({ root: fixture.root, config }).errorCount, 0);
  fixture.write("apps/web/e2e/support/transport/publicJsonClient.ts", 'export * from "./rawPublicJson";');
  assert.ok(checkFrontendImportBoundaries({ root: fixture.root, config }).diagnostics.some((entry) => entry.ruleID === "web-e2e-raw-json-transport-boundary"));
});

for (const file of ["publicJsonClient.ts", "publicHttpOperationClient.ts", "rawPublicJson.ts"]) {
  test(`frontend transport boundary confines privileged control away from ${file}`, (t) => {
    const fixture = frontendFixture(t);
    fixture.write(`apps/web/e2e/support/transport/${file}`, 'import { TestControlClient } from "./testControlClient";');
    const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
    assert.ok(result.diagnostics.some((entry) => entry.ruleID === "web-e2e-public-control-transport-boundary"));
  });
}


test("frontend policy: allowed-grid", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/grid-adapter/src/index.tsx", "import { DataGrid } from \"react-data-grid\";\nimport \"react-data-grid/lib/styles.css\";\n\nexport const grid = DataGrid;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: blocked-grid", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/GridLeak.tsx", "import { DataGrid } from \"react-data-grid\";\n\nexport const grid = DataGrid;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-grid-vendor-boundary", file: "apps/web/src/GridLeak.tsx" }]);
});

test("frontend policy: blocked-assessment-timeline", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/workbook/components/AssessmentWorkbookSurface.tsx", "import { normalizeTimelineFullRow } from \"../timeline/models/timelineRowModel\";\n\nexport const leaked = normalizeTimelineFullRow;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-assessment-owner-no-timeline-imports", file: "apps/web/src/workbook/components/AssessmentWorkbookSurface.tsx" }]);
});

test("frontend policy: allowed-assessment-candidate", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/workbook/hooks/useAssessmentSupportCandidates.ts", "import { normalizeTimelineFullRow } from \"../timeline/models/timelineRowModel\";\n\nexport const candidateAdapter = normalizeTimelineFullRow;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: allowed-dom-unit", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/grid-adapter/src/domUnitBinding.test.tsx", "import { SemanticDataGrid } from \"./domUnitBinding\";\n\nexport const grid = SemanticDataGrid;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: blocked-dom-unit", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/GridDomUnitLeak.test.tsx", "import { SemanticDataGrid } from \"../../../packages/grid-adapter/src/domUnitBinding\";\n\nexport const grid = SemanticDataGrid;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-grid-dom-unit-binding-boundary", file: "apps/web/src/GridDomUnitLeak.test.tsx" }, { ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/src/GridDomUnitLeak.test.tsx" }]);
});

test("frontend policy: missing-stylesheet", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/grid-adapter/src/index.tsx", "export const gridStylesheetLoaded = false;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-rdg-stylesheet-singleton" }]);
  assert.ok(JSON.stringify(result.diagnostics).includes("expected exactly 1, found 0"));
});

test("frontend policy: duplicate-stylesheet", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/grid-adapter/src/duplicate.tsx", "import \"react-data-grid/lib/styles.css\";\n\nexport const duplicateGridStylesheetLoaded = true;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-rdg-stylesheet-singleton" }]);
  assert.ok(JSON.stringify(result.diagnostics).includes("expected exactly 1, found 2"));
});

test("frontend policy: outside-stylesheet", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/GridStylesheetLeak.tsx", "import \"react-data-grid/lib/styles.css\";\n\nexport const appGridStylesheetLoaded = true;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-grid-vendor-boundary", file: "apps/web/src/GridStylesheetLeak.tsx" }, { ruleID: "frontend-rdg-stylesheet-singleton", file: "apps/web/src/GridStylesheetLeak.tsx" }, { ruleID: "frontend-rdg-stylesheet-singleton", file: "tools/frontend_import_boundaries.json" }]);
});

test("frontend policy: generated-package", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/generatedProtocol.ts", "import { contractArtifactIndex } from \"@cartulary/protocol-ts/generated\";\n\nexport const contracts = contractArtifactIndex;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-boundary", file: "apps/web/src/generatedProtocol.ts" }, { ruleID: "frontend-protocol-facade-layer-boundary", file: "apps/web/src/generatedProtocol.ts" }, { ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/src/generatedProtocol.ts" }]);
});

test("frontend policy: generated-relative", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/support.ts", "import { contractArtifactIndex } from \"../../../packages/protocol-ts/src/generated/contracts\";\n\nexport const contracts = contractArtifactIndex;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-boundary", file: "apps/web/e2e/support.ts" }, { ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/e2e/support.ts" }]);
});

test("frontend policy: warning-fixture", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/warningFixture.ts", "import { fixture } from \"cartulary-warning-only-fixture/subpath\";\n\nexport const warningFixture = fixture;\n");
  const config = { schema_id: owner.schema_id, scan_roots: ["apps/web"], rules: [{ id: "synthetic-warning", level: "warning", message: "synthetic warning", applies_to: { include: ["**"] }, restricted_imports: [{ kind: "package", name: "cartulary-warning-only-fixture", include_subpaths: true }] }] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
  assert.equal(result.warningCount, 1);
});

test("frontend policy: family", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/package.json", "{\n  \"name\": \"@cartulary/protocol-ts\",\n  \"exports\": {\n    \"./http\": \"./src/entrypoints/http.ts\"\n  }\n}\n");
  fixture.write("apps/web/src/services/contracts.ts", "import { buildHTTPOperationPath } from \"@cartulary/protocol-ts/http\";\n\nexport const buildPath = buildHTTPOperationPath;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
  assert.equal(JSON.stringify(result.diagnostics).includes("frontend-generated-protocol-boundary"), false);
});

test("frontend policy: unsupported-root", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/package.json", "{\n  \"name\": \"@cartulary/protocol-ts\",\n  \"exports\": {\n    \"./http\": \"./src/entrypoints/http.ts\"\n  }\n}\n");
  fixture.write("apps/web/src/contracts.ts", "import { legacy } from \"@cartulary/protocol-ts\";\n\nexport const leaked = legacy;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-protocol-facade-layer-boundary", file: "apps/web/src/contracts.ts" }, { ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/src/contracts.ts" }]);
});

test("frontend policy: protocol-entrypoint", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/errors.ts", "import { errorRegistry } from \"../generated/error-registry.js\";\n\nexport { errorRegistry };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));

  // Raw generated client validators need independent owner conformance evidence;
  // this exact test is not a production entrypoint or a general test exemption.
  fixture.write("packages/protocol-ts/src/index.node.test.ts", 'import { validateCartularyWsHelloV1 } from "./generated/collaboration-validators.js";\nvalidateCartularyWsHelloV1({});\n');
  const conformance = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(conformance.errorCount, 0, JSON.stringify(conformance.diagnostics));
  for (const file of ["packages/protocol-ts/src/another.node.test.ts", "packages/protocol-ts/src/runtime.ts", "apps/web/src/ProtocolLeak.test.ts"]) {
    fixture.write(file, 'import { validateCartularyWsHelloV1 } from "@cartulary/protocol-ts/generated/collaboration-validators";\nvalidateCartularyWsHelloV1({});\n');
  }
  const leaks = checkFrontendImportBoundaries({ root: fixture.root, config }).diagnostics.filter((entry) => entry.ruleID === "frontend-generated-protocol-boundary");
  assert.deepEqual(leaks.map((entry) => entry.file).sort(), ["apps/web/src/ProtocolLeak.test.ts", "packages/protocol-ts/src/another.node.test.ts", "packages/protocol-ts/src/runtime.ts"]);
});

test("frontend policy: protocol-root-bypass", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/index.ts", "import { errorArtifacts } from \"./generated/errors-artifacts.js\";\n\nexport const artifacts = errorArtifacts;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-boundary", file: "packages/protocol-ts/src/index.ts" }, { ruleID: "frontend-generated-protocol-obsolete-artifact-projection-deny", file: "packages/protocol-ts/src/index.ts" }]);
});

test("frontend policy: protocol-wrong-entrypoint", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/collaboration.ts", "import { errorRegistry } from \"../generated/error-registry.js\";\n\nexport { errorRegistry };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-contract-artifact-owner" }]);
});

test("frontend policy: protocol-barrel", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/errors.ts", "import { errorArtifacts } from \"../generated/index.js\";\n\nexport const artifacts = errorArtifacts;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-barrel-deny" }]);
});

test("frontend policy: protocol-obsolete-artifact", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/errors.ts", "import { errorArtifacts } from \"../generated/errors-artifacts.js\";\n\nexport { errorArtifacts };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-obsolete-artifact-projection-deny" }]);
});

test("frontend policy: protocol-validator-barrel", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/http.ts", "export { validateCartularyCoreHttpErrorEnvelopeV1 } from \"../generated/protocol-validators.js\";\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-validator-barrel-deny" }]);
});

test("frontend policy: protocol-audit", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/errors.ts", "import { auditArtifacts } from \"../generated/audit-artifacts.js\";\n\nexport const artifacts = auditArtifacts;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-audit-deny" }]);
});

test("frontend policy: protocol-revisions", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/errors.ts", "import { revisionsArtifacts } from \"../generated/revisions-artifacts.js\";\n\nexport const artifacts = revisionsArtifacts;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-revisions-deny" }]);
});

test("frontend policy: design-token-owner", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/ui-contracts/src/designTokens.ts", "export { cartularyDesignTokenVars } from \"./generated/design-tokens\";\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: design-token-relative", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/designTokenBypass.ts", "import { cartularyDesignTokenVars } from \"../../../packages/ui-contracts/src/generated/design-tokens\";\n\nexport const vars = cartularyDesignTokenVars;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-design-token-boundary", file: "apps/web/src/designTokenBypass.ts" }, { ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/src/designTokenBypass.ts" }]);
});

test("frontend policy: raw-design-literal", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/rawDesignLiteral.tsx", "export const accent = \"#FACC15\";\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-runtime-raw-design-color-literals" }]);
  assert.ok(JSON.stringify(result.diagnostics).includes("#FACC15"));
});

test("frontend policy: node-runtime", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/nodeRuntimeLeak.ts", "import path from \"node:path\";\n\nexport const joined = path.join(\"browser\", \"runtime\");\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-runtime-node-boundary" }]);
  assert.ok(JSON.stringify(result.diagnostics).includes("node:path"));
});

test("frontend policy: test-utils-runtime-dependency", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/test-utils/src/grid.ts", "import type { Page } from \"@playwright/test\";\nimport path from \"node:path\";\n\nexport const leaked = { path, page: undefined as Page | undefined };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-test-utils-runtime-dependency-boundary", file: "packages/test-utils/src/grid.ts" }, { ruleID: "frontend-test-utils-runtime-dependency-boundary", file: "packages/test-utils/src/grid.ts" }]);
  assert.ok(JSON.stringify(result.diagnostics).includes("@playwright/test"));
  assert.ok(JSON.stringify(result.diagnostics).includes("node:path"));
});

test("frontend policy: test-utils-cycle", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/test-utils/src/grid.ts", "import { action } from \"./grid-actions\";\n\nexport const grid = action;\n");
  fixture.write("packages/test-utils/src/grid-actions.ts", "import { grid } from \"./grid\";\n\nexport const action = grid;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-test-utils-production-acyclic-import-graph" }]);
});

test("frontend policy: test-utils-observer-direction", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/test-utils/src/grid-actions.ts", "export const mutateGrid = true;\n");
  fixture.write("packages/test-utils/src/grid-setup.ts", "export const prepareGrid = true;\n");
  fixture.write("packages/test-utils/src/marker.ts", "import { mutateGrid } from \"./grid-actions\";\nimport { prepareGrid } from \"./grid-setup\";\n\nexport const observer = { mutateGrid, prepareGrid };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-test-utils-observer-direction", file: "packages/test-utils/src/marker.ts" }, { ruleID: "frontend-test-utils-observer-direction", file: "packages/test-utils/src/marker.ts" }]);
  assert.ok(JSON.stringify(result.diagnostics).includes("./grid-actions"));
  assert.ok(JSON.stringify(result.diagnostics).includes("./grid-setup"));
});

test("frontend policy: node-e2e", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/nodeHarness.ts", "import path from \"node:path\";\n\nexport const joined = path.join(\"e2e\", \"harness\");\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: package-subpath", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/viewContractBypass.ts", "import { internal } from \"@cartulary/view-contracts/src/index\";\n\nexport const leaked = internal;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-workspace-package-facade-boundary" }]);
  assert.ok(JSON.stringify(result.diagnostics).includes("@cartulary/view-contracts/src/index"));
});

test("frontend policy: relative-package", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/viewContractRelativeBypass.ts", "import { internal } from \"../../../packages/view-contracts/src/index\";\n\nexport const leaked = internal;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/src/viewContractRelativeBypass.ts" }]);
});

test("frontend policy: declared-package-export", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/GridAdapter.test.tsx", "import { SemanticDataGrid } from \"@cartulary/grid-adapter/test-support\";\nimport { render } from \"@testing-library/react\";\nimport { it } from \"vitest\";\n\nexport const testGrid = { SemanticDataGrid, render, it };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: test-helper-runtime", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/testing/timelineWorkbookTestSupport.ts", "export const support = true;\n");
  fixture.write("apps/web/src/runtimeHelperLeak.tsx", "import { helper } from \"@cartulary/test-utils\";\nimport { SemanticDataGrid } from \"@cartulary/grid-adapter/test-support\";\nimport { test } from \"@playwright/test\";\nimport { render } from \"@testing-library/react\";\nimport { describe } from \"vitest\";\nimport { support } from \"./testing/timelineWorkbookTestSupport\";\n\nexport const leaked = { SemanticDataGrid, describe, helper, render, support, test };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-runtime-test-helper-boundary", file: "apps/web/src/runtimeHelperLeak.tsx" }, { ruleID: "frontend-runtime-test-helper-boundary", file: "apps/web/src/runtimeHelperLeak.tsx" }, { ruleID: "frontend-runtime-test-helper-boundary", file: "apps/web/src/runtimeHelperLeak.tsx" }, { ruleID: "frontend-runtime-test-helper-boundary", file: "apps/web/src/runtimeHelperLeak.tsx" }, { ruleID: "frontend-runtime-test-helper-boundary", file: "apps/web/src/runtimeHelperLeak.tsx" }, { ruleID: "frontend-runtime-test-helper-boundary", file: "apps/web/src/runtimeHelperLeak.tsx" }, { ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/src/runtimeHelperLeak.tsx" }]);
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-runtime-test-helper-boundary" && item.specifier === "@cartulary/test-utils"));
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-runtime-test-helper-boundary" && item.specifier === "@cartulary/grid-adapter/test-support"));
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-runtime-test-helper-boundary" && item.specifier === "@playwright/test"));
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-runtime-test-helper-boundary" && item.specifier === "@testing-library/react"));
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-runtime-test-helper-boundary" && item.specifier === "vitest"));
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-runtime-test-helper-boundary" && item.specifier === "./testing/timelineWorkbookTestSupport"));
});

test("frontend policy: test-helper-allowed", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/runtimeHelperAllowed.test.tsx", "import { helper } from \"@cartulary/test-utils/grid\";\nimport { render } from \"@testing-library/react\";\nimport { describe } from \"vitest\";\n\nexport const allowed = { describe, helper, render };\n");
  fixture.write("apps/web/e2e/runtimeHarness.ts", "import { test } from \"@playwright/test\";\nimport { helper } from \"@cartulary/test-utils/grid\";\n\nexport const allowed = { helper, test };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: e2e-semantic-allowed", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/runtimeHarness.ts", "import { helper } from \"@cartulary/test-utils/grid\";\nimport { metadata } from \"./support/workbook/query\";\n\nexport const allowed = { helper, metadata };\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: e2e-root-test-utils", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/runtimeHarness.ts", "import { helper } from \"@cartulary/test-utils\";\n\nexport const leaked = helper;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-workspace-package-facade-boundary", file: "apps/web/e2e/runtimeHarness.ts" }, { ruleID: "web-e2e-test-utils-subpath-boundary", file: "apps/web/e2e/runtimeHarness.ts" }]);
});

test("frontend policy: e2e-removed-test-utils-alias", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/runtimeHarness.ts", "import { helper } from \"@cartulary/test-utils/visual\";\n\nexport const leaked = helper;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-workspace-package-facade-boundary" }]);
});

test("frontend policy: e2e-private-test-utils-path", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/runtimeHarness.ts", "import { helper } from \"@cartulary/test-utils/browser\";\n\nexport const leaked = helper;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-workspace-package-facade-boundary" }]);
});

test("frontend policy: e2e-app-registry", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/runtimeHarness.ts", "import { registry } from \"../src/workbook/models/workbookSurfaceRegistry\";\n\nexport const leaked = registry;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "web-e2e-production-source-boundary", file: "apps/web/e2e/runtimeHarness.ts" }, { ruleID: "web-e2e-workbook-contract-boundary", file: "apps/web/e2e/runtimeHarness.ts" }]);
});

test("frontend policy: e2e-production-source", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/runtimeHarness.ts", "import type { PrivateControllerState } from \"../src/app/privateController\";\n\nexport type Leaked = PrivateControllerState;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "web-e2e-production-source-boundary" }]);
});

test("frontend policy: e2e-public-control", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/support/transport/publicJsonClient.ts", "import { TestControlClient } from \"./testControlClient\";\n\nexport const leaked = TestControlClient;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "web-e2e-public-control-transport-boundary" }]);
});

test("frontend policy: e2e-semantic-visual", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/support/evidence/fixtures.ts", "import { visualFixture } from \"../visual/fixtures\";\n\nexport const leaked = visualFixture;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "web-e2e-semantic-fixture-direction" }]);
});

test("frontend policy: e2e-core-evidence", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/e2e/support/workbook/query.ts", "import { evidenceFixture } from \"../evidence/fixtures\";\n\nexport const leaked = evidenceFixture;\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "web-e2e-core-support-direction" }]);
});

test("frontend policy: protocol-entrypoint-allowed", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("contracts/protocol-ts/frontend-entrypoints.v2.json", `{\n  "schema_id": "${validateProtocolTsFrontendEntrypoints.schemaID}",\n  "entrypoints": [\n    {\n      "specifier": "@cartulary/protocol-ts/collaboration",\n      "authored_path": "packages/protocol-ts/src/entrypoints/collaboration.ts",\n      "generated_module_allowlist": [\n        "packages/protocol-ts/src/generated/collaboration-types.ts"\n      ]\n    }\n  ]\n}\n`);
  fixture.write("packages/protocol-ts/src/entrypoints/collaboration.ts", "export type { IncidentStreamMessage } from \"../generated/collaboration-types.js\";\n");
  fixture.write("packages/protocol-ts/package.json", "{\n  \"name\": \"@cartulary/protocol-ts\",\n  \"exports\": {\n    \"./collaboration\": \"./src/entrypoints/collaboration.ts\"\n  }\n}\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: protocol-entrypoint-forbidden", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/src/entrypoints/collaboration.ts", "export { validateCartularyCoreHttpErrorEnvelopeV1 } from \"../generated/core-http-validators.js\";\n");
  fixture.write("contracts/protocol-ts/frontend-entrypoints.v2.json", `{\n  "schema_id": "${validateProtocolTsFrontendEntrypoints.schemaID}",\n  "entrypoints": [\n    {\n      "specifier": "@cartulary/protocol-ts/collaboration",\n      "authored_path": "packages/protocol-ts/src/entrypoints/collaboration.ts",\n      "generated_module_allowlist": [\n        "packages/protocol-ts/src/generated/collaboration-types.ts"\n      ]\n    }\n  ]\n}\n`);
  fixture.write("packages/protocol-ts/package.json", "{\n  \"name\": \"@cartulary/protocol-ts\",\n  \"exports\": {\n    \"./collaboration\": \"./src/entrypoints/collaboration.ts\"\n  }\n}\n");
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-generated-protocol-http-owner", file: "packages/protocol-ts/src/entrypoints/collaboration.ts" }, { ruleID: "frontend-protocol-ts-entrypoint-generated-allowlist", file: "packages/protocol-ts/src/entrypoints/collaboration.ts" }]);
});

test("frontend policy: protocol-export-map-mismatch", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/protocol-ts/package.json", "{\n  \"name\": \"@cartulary/protocol-ts\",\n  \"exports\": {\n    \".\": \"./src/index.ts\",\n    \"./collaboration\": \"./src/entrypoints/collaboration.ts\"\n  }\n}\n");
  fixture.write("packages/protocol-ts/src/entrypoints/collaboration.ts", "export type { IncidentStreamMessage } from \"../generated/collaboration-types.js\";\n");
  fixture.write("contracts/protocol-ts/frontend-entrypoints.v2.json", `{\n  "schema_id": "${validateProtocolTsFrontendEntrypoints.schemaID}",\n  "entrypoints": [\n    {\n      "specifier": "@cartulary/protocol-ts/collaboration",\n      "authored_path": "packages/protocol-ts/src/entrypoints/collaboration.ts",\n      "generated_module_allowlist": [\n        "packages/protocol-ts/src/generated/collaboration-types.ts"\n      ]\n    }\n  ]\n}\n`);
  const config = { ...owner, scan_roots: ["apps/web", "packages"] };
  const result = checkFrontendImportBoundaries({ root: fixture.root, config });
  assertErrorDiagnostics(result, [{ ruleID: "frontend-protocol-ts-entrypoint-export-map" }]);
});

test("frontend owner: type alias", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/workbook/timeline/models/renamed.ts", "import type { AssessmentCreateDraft as Local } from \"../../models/assessmentWorkbookModel\"; export type Extracted = Local;");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-timeline-no-assessment-owner"));
});

test("frontend owner: re-export", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/workbook/components/AssessmentWorkbookSurface.tsx", "export { row as Renamed } from \"../timeline/models/row\";");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-assessment-owner-no-timeline-imports"));
});

test("frontend owner: dynamic import", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/networkFlow/renamed.ts", "export const load = () => import(\"react-data-grid\");");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-grid-vendor-boundary"));
});

test("frontend owner: transport alias", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/workbook/policies/renamed.ts", "import * as local from \"../../services/browserApi\"; export const capability = local;");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-workbook-policy-transport-boundary"));
});

test("frontend owner: comments", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/workbook/timeline/models/renamed.ts", "// AssessmentCreateDraft react-data-grid authorization\nimport type { Row as Local } from \"./row\"; export type Extracted = Local;");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.equal(result.errorCount, 0);
});

test("frontend policy: generated tokens reject same-package bypass", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/ui-contracts/src/index.ts", 'export { cartularyDesignTokenVars } from "./generated/design-tokens";');
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.ok(result.diagnostics.some((item) => item.ruleID === "frontend-generated-design-token-boundary"));
});

test("frontend policy: non-design generated contracts retain their owner", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("packages/ui-contracts/src/performanceContracts.ts", 'export { contract } from "./generated/performance-contracts";');
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

for (const source of [
  'import { request as alias } from "@transport/rawPublicJson";',
  'import * as transport from "@transport/rawPublicJson";',
  'export * from "@transport/rawPublicJson";',
  'void import("@transport/rawPublicJson");',
  'import type { Request } from "@transport/rawPublicJson";',
  'const transport = require("@transport/rawPublicJson");',
]) test(`frontend resolution: inherited paths preserve boundary for ${source}`, (t) => {
  const fixture = frontendFixture(t);
  fixture.write("tsconfig.base.json", {compilerOptions:{moduleResolution:"Bundler",baseUrl:"./apps/web",paths:{"@transport/*":["e2e/support/transport/*"]}}});
  fixture.write("apps/web/tsconfig.json", {extends:"../../tsconfig.base.json"});
  fixture.write("apps/web/e2e/support/transport/rawPublicJson.ts", "export type Request = {}; export const request = 1;");
  fixture.write("apps/web/e2e/workbook.spec.ts", source);
  const result=checkFrontendImportBoundaries({root:fixture.root,config:{...owner,scan_roots:["apps/web","packages"]}});
  assert.ok(result.diagnostics.some(entry=>entry.ruleID==="web-e2e-raw-json-transport-boundary"),JSON.stringify(result.diagnostics));
});

test("frontend resolution: aliases cannot hide private workspace sources or cycles",(t)=>{
  const fixture=frontendFixture(t);
  fixture.write("apps/web/tsconfig.json",{compilerOptions:{moduleResolution:"Bundler",baseUrl:".",paths:{"@private":["../../packages/protocol-ts/src/private.ts"]}}});
  fixture.write("packages/protocol-ts/src/private.ts","export const secret = 1;");
  fixture.write("apps/web/src/leak.ts",'import { secret } from "@private";');
  fixture.write("packages/test-utils/tsconfig.json",{compilerOptions:{moduleResolution:"Bundler",baseUrl:".",paths:{"@utils/*":["src/*"]}}});
  fixture.write("packages/test-utils/src/grid.ts",'import { action } from "@utils/actions"; export const grid=action;');
  fixture.write("packages/test-utils/src/actions.ts",'import { grid } from "@utils/grid"; export const action=grid;');
  const result=checkFrontendImportBoundaries({root:fixture.root,config:{...owner,scan_roots:["apps/web","packages"]}});
  assert.ok(result.diagnostics.some(entry=>entry.file==="apps/web/src/leak.ts"),JSON.stringify(result.diagnostics));
  assert.ok(result.diagnostics.some(entry=>entry.ruleID==="frontend-test-utils-production-acyclic-import-graph"),JSON.stringify(result.diagnostics));
});

test("frontend resolution: package aliases retain vendor restrictions",(t)=>{
  const fixture=frontendFixture(t);
  fixture.write("apps/web/tsconfig.json",{compilerOptions:{moduleResolution:"Bundler",baseUrl:".",paths:{"@vendor":["../../node_modules/react-data-grid/index.d.ts"]}}});
  fixture.write("node_modules/react-data-grid/package.json",{name:"react-data-grid",version:"1.0.0",types:"index.d.ts"});
  fixture.write("node_modules/react-data-grid/index.d.ts","export declare const Grid: unknown;");
  fixture.write("apps/web/src/leak.ts",'import { Grid } from "@vendor";');
  const result=checkFrontendImportBoundaries({root:fixture.root,config:{...owner,scan_roots:["apps/web","packages"]}});
  assert.ok(result.diagnostics.some(entry=>entry.ruleID==="frontend-grid-vendor-boundary"),JSON.stringify(result.diagnostics));
});

// A stored timestamp reaches text only through the shared timestamp parts.
// Each seeded form is one way a `_at` field becomes a text child.
test("frontend policy: stored timestamp rendered as text", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/app/StoredTimestamps.tsx", [
    "export function StoredTimestamps({ pack, binding }) {",
    "  return (",
    "    <p>",
    "      {pack.last_verified_at}",
    '      {binding.last_auth_at ?? "not recorded"}',
    '      {pack.ready ? `Verified ${pack.verified_at}` : "Never"}',
    '      {pack.ready && pack["closed_at"]}',
    "    </p>",
    "  );",
    "}",
    "",
  ].join("\n"));
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  const file = "apps/web/src/app/StoredTimestamps.tsx";
  assertErrorDiagnostics(result, [4, 5, 6, 7].map(() => ({ ruleID: "frontend-runtime-stored-timestamp-text", file })));
  assert.deepEqual(result.diagnostics.map((entry) => [entry.line, entry.specifier]), [
    [4, "pack.last_verified_at"],
    [5, "binding.last_auth_at"],
    [6, "pack.verified_at"],
    [7, 'pack["closed_at"]'],
  ]);
});

// Interface text describes the analyst's task. Each seeded form is one way a
// storage, transport or lifecycle term reaches the page.
test("frontend policy: interface text holding a system term", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/app/SystemTerms.tsx", [
    "export function SystemTerms({ name, done }) {",
    "  return (",
    '    <section aria-label="Durable results">',
    "      <p>The update is confirmed.</p>",
    "      <p>{done ? `${name} materialized. Read it again.` : \"Unconfirmed\"}</p>",
    "      <p>",
    "        One queue",
    "        unit is left.",
    "      </p>",
    '      <p>{done ? "confirmed." : "saved"}</p>',
    "    </section>",
    "  );",
    "}",
    "",
  ].join("\n"));
  fixture.write("apps/web/src/networkFlow/systemTermsModel.ts", [
    "export function status(kind: string) {",
    '  return kind === "confirmed" ? "Close confirmed." : "";',
    "}",
    "",
  ].join("\n"));
  fixture.write("apps/web/src/workbook/WorkbookTerms.tsx", "export const view = <p>Save confirmed.</p>;\n");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  const ruleID = "frontend-runtime-interface-system-terms";
  const panel = "apps/web/src/app/SystemTerms.tsx";
  const model = "apps/web/src/networkFlow/systemTermsModel.ts";
  const workbook = "apps/web/src/workbook/WorkbookTerms.tsx";
  assertErrorDiagnostics(result, [...[3, 4, 5, 5, 7, 10].map(() => ({ ruleID, file: panel })), { ruleID, file: model }, { ruleID, file: workbook }]);
  assert.deepEqual(result.diagnostics.map((entry) => [entry.file, entry.line, entry.specifier]), [
    [panel, 3, "durable"],
    [panel, 4, "confirmed"],
    [panel, 5, "materialized"],
    [panel, 5, "confirmed"],
    [panel, 7, "queue unit"],
    [panel, 10, "confirmed"],
    [model, 2, "confirmed"],
    [workbook, 1, "confirmed"],
  ]);
});

test("frontend policy: a system term as a code's own word, outside the rule's areas or in a test", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/app/systemTermTokens.ts", [
    'import { phase } from "./confirmed";',
    'export type Phase = "confirmed" | "durable";',
    "export function next(kind: Phase, table: Record<string, number>) {",
    '  if (kind === "confirmed") return { kind: "confirmed", code: "logout_confirmed" };',
    "  switch (kind) {",
    '    case "durable":',
    '      return { materialized: table["queue_unit"], phase };',
    "  }",
    "}",
    "",
  ].join("\n"));
  fixture.write("apps/web/src/app/confirmed.ts", "export const phase = 1;\n");
  fixture.write("packages/grid-adapter/src/GridTerms.tsx", "export const view = <p>Save confirmed.</p>;\n");
  fixture.write("apps/web/src/app/SystemTerms.test.tsx", "export const view = <p>Save confirmed.</p>;\n");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});

test("frontend policy: stored timestamp through a part, an attribute, a condition or a test", (t) => {
  const fixture = frontendFixture(t);
  fixture.write("apps/web/src/app/ShownTimestamps.tsx", [
    "export function ShownTimestamps({ pack, format }) {",
    "  return (",
    "    <p title={pack.created_at}>",
    "      <ListTimestamp value={pack.created_at} />",
    "      {format(pack.updated_at)}",
    '      {pack.closed_at ? "Closed" : "Open"}',
    "      {pack.created_by}",
    "    </p>",
    "  );",
    "}",
    "",
  ].join("\n"));
  fixture.write("apps/web/src/app/ShownTimestamps.test.tsx", "export const view = (pack) => <p>{pack.created_at}</p>;\n");
  const result = checkFrontendImportBoundaries({ root: fixture.root, config: { ...owner, scan_roots: ["apps/web", "packages"] } });
  assert.equal(result.errorCount, 0, JSON.stringify(result.diagnostics));
});
