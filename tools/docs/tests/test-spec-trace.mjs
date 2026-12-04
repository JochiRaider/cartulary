import assert from "node:assert/strict";
import test from "node:test";
import { DeclaredIdentifiers, parseReferenceList } from "../spec-trace/identifiers.mjs";
import { parseCorpus } from "../spec-trace/corpus.mjs";
import { runSpecTrace } from "../spec-trace/run.mjs";
import { traceCorpus } from "../spec-trace/trace.mjs";
import { adoptedSet, fixtures } from "./spec-trace-fixtures.mjs";

function regenerated(options) {
  const set = adoptedSet(options);
  const result = runSpecTrace(set, { mode: "regenerate" });
  assert.equal(result.exitCode, 0, result.stderr.join("\n"));
  return adoptedSet({ ...options, appendix: result.appendixF });
}

function findingsOf(set) {
  return traceCorpus(parseCorpus(set)).findings;
}

function classes(set) {
  return findingsOf(set).map((finding) => finding.class);
}

test("reads every requirement declaration shape and skips fenced examples", () => {
  const corpus = parseCorpus(adoptedSet());
  assert.deepEqual(
    corpus.requirements.map((requirement) => requirement.id),
    ["REQ-00-001", "REQ-00-002", "REQ-00-002.1", "REQ-00-003"],
  );
  assert.deepEqual(
    corpus.matrixStatements.map((statement) => [statement.id, statement.profilesText, statement.verifiedByText]),
    [["REQ-00-004", "base", "AC-002"]],
  );
  const result = traceCorpus(corpus);
  assert.equal(result.metrics.requirements, 5);
  assert.equal(result.metrics.matrixRequirements, 1);
  assert.equal(result.metrics.gates, 2);
});

test("leaves proposed declarations out of the adopted statements", () => {
  const core00Text = `${fixtures.core00}\n**REQ-00-001 — proposed amendment**\n\nProfiles: import\nVerified by: AC-009\n`;
  const core04Text = `${fixtures.core04Adopted}- **AC-004** (proposed): Not adopted yet.\n`;
  const set = regenerated({ core00Text, core04Text });
  assert.deepEqual(classes(set), []);
  assert.equal(traceCorpus(parseCorpus(set)).metrics.proposedDeclarations, 2);
});

test("the adopted form has no findings and regeneration is stable", () => {
  const set = regenerated();
  const enforced = runSpecTrace(set, { mode: "enforce" });
  assert.equal(enforced.exitCode, 0, enforced.stderr.join("\n"));
  assert.match(enforced.stdout[0], /findings 0$/);
  const again = runSpecTrace(set, { mode: "regenerate" });
  assert.equal(again.appendixF, set[3].text);
});

test("projects Appendix F from trailers and Claim lines", () => {
  const appendix = regenerated()[3].text;
  assert.ok(appendix.includes("| REQ-00-002 | Core 00 §3 Normative language | base, import | AC-001..AC-003 |"));
  assert.ok(appendix.includes("| REQ-00-003 | Core 00 §3 Normative language | base | profile gate |"));
  assert.ok(appendix.includes("| REQ-00-004 | Core 00 §3.1 Contract owners | base | AC-002 |"));
  assert.ok(appendix.includes("| AC-002A | REQ-00-002 |"));
  assert.ok(appendix.includes("| AC-100 | REQ-00-001..REQ-00-002, REQ-00-003..REQ-00-004 |"));
  assert.ok(appendix.includes("| import | base | REQ-00-001..REQ-00-004 | AC-001..AC-101 |"));
  assert.ok(appendix.includes("| base | — | REQ-00-001..REQ-00-002, REQ-00-003..REQ-00-004 | AC-001..AC-002A, AC-100 |"));
});

test("parses identifiers, ranges and selectors", () => {
  const parsed = parseReferenceList("AC-001–003, AC-002 through AC-003, `profile:base`, REQ-01-151.1, AC-1; prose");
  assert.deepEqual(parsed.items, [
    { kind: "range", start: "AC-001", end: "AC-003" },
    { kind: "range", start: "AC-002", end: "AC-003" },
    { kind: "selector", selector: "profile", value: "base" },
    { kind: "id", id: "REQ-01-151.1" },
  ]);
  assert.deepEqual(parsed.invalid, ["AC-1; prose"]);
  const known = new DeclaredIdentifiers(["AC-001", "AC-002", "AC-002A", "AC-003", "AC-005"]);
  assert.deepEqual(known.expand({ kind: "range", start: "AC-001", end: "AC-003" }).ids, ["AC-001", "AC-002", "AC-002A", "AC-003"]);
  assert.deepEqual(known.expand({ kind: "range", start: "AC-001", end: "AC-004" }).unknown, ["AC-004"]);
  assert.equal(known.compress(["AC-005", "AC-001", "AC-002", "AC-002A"]), "AC-001..AC-002A, AC-005");
});

const replace = (text, from, to) => {
  assert.ok(text.includes(from), `fixture lacks ${from}`);
  return text.replace(from, to);
};

const cases = [
  ["missing_trailer", { core00Text: replace(fixtures.core00, "Profiles: base\nVerified by: AC-001\n", "Profiles: base\n") }],
  ["reference_syntax", { core00Text: replace(fixtures.core00, "Verified by: AC-001\n", "Verified by: AC-001; prose\n") }],
  ["unknown_identifier", { core00Text: replace(fixtures.core00, "Verified by: AC-001\n", "Verified by: AC-001, AC-009\n") }],
  ["unknown_profile", { core00Text: replace(fixtures.core00, "Profiles: base\nVerified by: AC-001\n", "Profiles: base, network_flow_activity\nVerified by: AC-001\n") }],
  ["gate_in_trailer", { core00Text: replace(fixtures.core00, "Verified by: AC-001\n", "Verified by: AC-001, AC-100\n") }],
  ["statement_mismatch", { core00Text: `${fixtures.core00}| Duplicate row | REQ-00-001 | base | AC-002 |\n` }],
  ["unverified_criterion", { core04Text: `${fixtures.core04Adopted}- **AC-004**: Named by no trailer.\n  - Claim: \`base\`\n` }],
  ["claim_line", { core04Text: replace(fixtures.core04Adopted, "- **AC-001**: The first criterion.\n  - Claim: `base`\n", "- **AC-001**: The first criterion.\n") }],
  ["claim_line", { core04Text: replace(fixtures.core04Adopted, "- **AC-002**: The second criterion.\n  - Claim: `base`\n", "- **AC-002**: The second criterion.\n  - Claim: `base`\n  - Claim: `import`\n") }],
  ["claim_line", { core04Text: replace(fixtures.core04Adopted, "- **AC-003**: The third criterion.\n  - Claim: `import`", "- **AC-003**: The third criterion.\n  - Claim: `network_flow_activity`") }],
  ["verifies_line", { core04Text: replace(fixtures.core04Adopted, "- **AC-001**: The first criterion.\n", "- **AC-001**: The first criterion.\n  - Verifies: REQ-00-001,\n    REQ-00-002\n") }],
  ["range_list", { core04Text: replace(fixtures.core04Adopted, "- criterion selector: `claim:base`\n", "- criterion selector: `claim:base`\n- required acceptance criteria: `AC-001..AC-003`\n") }],
  ["manifest", { core04Text: `${fixtures.core04Adopted}\n#### 9.0.3 Orphan claim manifest\n\nNo selector.\n` }],
  ["manifest", { core04Text: replace(fixtures.core04Adopted, "- criterion selector: `claim:base`\n", "") }],
  ["manifest", { core04Text: replace(fixtures.core04Adopted, "- criterion selector: `claim:import`\n", "- criterion selector: `claim:base`\n") }],
  ["statement_mismatch", { core00Text: `${fixtures.core00}| Group row | REQ-00-001, REQ-00-002 | base | AC-001 |\n` }],
];

for (const [findingClass, options] of cases) {
  test(`reports ${findingClass}`, () => {
    const found = classes(regenerated(options));
    assert.ok(found.includes(findingClass), `expected ${findingClass}, got ${found.join(", ") || "none"}`);
  });
}

test("reports Appendix F without markers or out of date", () => {
  const unmarked = findingsOf(adoptedSet({ appendix: "# Appendix F\n" })).filter((finding) => finding.class === "appendix_f");
  assert.equal(unmarked.length, 3);
  const stale = regenerated();
  stale[3] = { ...stale[3], text: stale[3].text.replace("| AC-002A | REQ-00-002 |", "| AC-002A | REQ-00-001 |") };
  assert.deepEqual(
    findingsOf(stale).map((finding) => finding.detail),
    ["§F.5 differs from its projection in 1 rows"],
  );
});

test("matrix rows that repeat a trailer exactly are not a mismatch", () => {
  const set = regenerated({ core00Text: `${fixtures.core00}| Duplicate row | REQ-00-001 | base | AC-001 |\n` });
  assert.deepEqual(classes(set), []);
});

test("a row naming several requirements repeats the union of their statements", () => {
  const set = regenerated({ core00Text: `${fixtures.core00}| Group row | REQ-00-001, REQ-00-003 | base | AC-001 |\n` });
  assert.deepEqual(classes(set), []);
  assert.equal(traceCorpus(parseCorpus(set)).metrics.groupStatements, 1);
});

test("a manifest with several prerequisite claims expands all of them", () => {
  const third = [
    "#### 9.0.3 Third claim manifest",
    "",
    "Definition of Done:",
    "",
    "- prerequisite claim: Base, Import",
    "- additional requirement selector: `profile:third`",
    "- additional criterion selector: `claim:third`",
    "- **AC-102**: A Third claim passes when Base and Import claims pass.",
    "  - Claim: `third`",
    "",
    "### 9.1 Base criteria",
  ].join("\n");
  const set = regenerated({ core04Text: replace(fixtures.core04Adopted, "### 9.1 Base criteria", third) });
  assert.deepEqual(classes(set), []);
  assert.ok(set[3].text.includes("| third | base, import | REQ-00-001..REQ-00-004 | AC-001..AC-102 |"));
});

test("modes decide the exit code and output", () => {
  const set = adoptedSet({ core00Text: replace(fixtures.core00, "Verified by: AC-001\n", "Verified by: AC-001, AC-100\n") });
  const report = runSpecTrace(set, { mode: "report" });
  assert.equal(report.exitCode, 0);
  assert.equal(report.stdout.length, 1);
  assert.ok(Buffer.byteLength(report.stdout[0]) < 500);
  assert.match(report.stdout[0], /^spec-trace report: requirements 5 \(block 4, matrix 1\); criteria 6 \(AC 6\)/);
  const enforce = runSpecTrace(set, { mode: "enforce" });
  assert.equal(enforce.exitCode, 1);
  assert.ok(enforce.stderr.some((line) => line.includes("gate_in_trailer: REQ-00-001 names the aggregate gate AC-100")));
  assert.equal(runSpecTrace(set, { mode: "other" }).exitCode, 2);
  const noMarkers = runSpecTrace(adoptedSet({ appendix: "# Appendix F\n" }), { mode: "regenerate" });
  assert.equal(noMarkers.exitCode, 1);
  assert.match(noMarkers.stderr[0], /§F\.4 has no spec-trace markers/);
});

test("fix regenerates Appendix F and enforces the rest", () => {
  const fixed = runSpecTrace(adoptedSet(), { mode: "fix" });
  assert.equal(fixed.exitCode, 0, fixed.stderr.join("\n"));
  assert.match(fixed.stdout[0], /^spec-trace fix: .*findings 0$/);
  assert.equal(fixed.appendixF, regenerated()[3].text);
  const broken = runSpecTrace(adoptedSet({ core00Text: replace(fixtures.core00, "Verified by: AC-001\n", "Verified by: AC-001, AC-100\n") }), { mode: "fix" });
  assert.equal(broken.exitCode, 1);
  assert.ok(broken.appendixF.includes("<!-- spec-trace:F.4 begin -->"));
  assert.ok(broken.stderr.some((line) => line.startsWith("spec-trace fix:")));
});

test("enforce lists at most thirty findings", () => {
  const many = Array.from({ length: 40 }, (_, index) => `**REQ-00-${String(index + 100).padStart(3, "0")}**\n\nNo trailer.\n`).join("\n");
  const result = runSpecTrace(adoptedSet({ core00Text: `${fixtures.core00}\n## 4. More\n\n${many}` }), { mode: "enforce" });
  assert.equal(result.exitCode, 1);
  assert.equal(result.stderr.length, 32);
  assert.match(result.stderr.at(-1), /and \d+ more findings$/);
});
