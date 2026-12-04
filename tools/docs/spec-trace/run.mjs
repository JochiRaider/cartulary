// Runs the traceability checker over a document set held in memory and
// returns what the command prints, its exit code and, in regeneration mode,
// the rewritten Appendix F.

import { regenerateAppendixF } from "./appendix-f.mjs";
import { parseCorpus } from "./corpus.mjs";
import { findingClasses, traceCorpus } from "./trace.mjs";

// fix regenerates Appendix F and then enforces over the regenerated set, the
// way a linter applies safe fixes and fails on what remains.
export const modes = Object.freeze(["report", "enforce", "regenerate", "fix"]);
const enforceListLimit = 30;

export function summaryLine(mode, result) {
  const { metrics, counts } = result;
  const total = result.findings.length;
  const families = Object.entries(metrics.criteriaByFamily)
    .map(([family, count]) => `${family} ${count}`)
    .join(", ");
  const classes = findingClasses
    .filter((name) => counts[name] > 0)
    .map((name) => `${name} ${counts[name]}`)
    .join(", ");
  return (
    `spec-trace ${mode}: requirements ${metrics.requirements} (block ${metrics.blockRequirements}, matrix ${metrics.matrixRequirements}); ` +
    `criteria ${metrics.criteria} (${families}), Claim lines ${metrics.claimLines}; pairs ${metrics.pairs}; ` +
    `findings ${total}${classes ? `: ${classes}` : ""}`
  );
}

function findingLine(finding) {
  return `${finding.document}:${finding.line}: ${finding.class}: ${finding.detail}`;
}

export function detailLines(result) {
  const { metrics } = result;
  return [
    `matrix statements also declared by a block: ${metrics.duplicateStatements}`,
    `table rows naming several requirements: ${metrics.groupStatements}`,
    `proposed declarations left out: ${metrics.proposedDeclarations}`,
    `aggregate gates: ${metrics.gates}`,
    `trailers naming a criterion of another document: ${metrics.crossDocumentTrailers}`,
    ...result.findings.map(findingLine),
  ];
}

export function runSpecTrace(documents, { mode = "report", details = false } = {}) {
  if (!modes.includes(mode)) {
    return { exitCode: 2, stdout: [], stderr: [`spec-trace: unknown mode "${mode}"; use ${modes.join(", ")}`] };
  }
  if (mode === "fix") {
    const regenerated = runSpecTrace(documents, { mode: "regenerate" });
    if (regenerated.exitCode !== 0) {
      return regenerated;
    }
    const next = documents.map((document) =>
      document.kind === "appendix_f" ? { ...document, text: regenerated.appendixF } : document,
    );
    const enforced = runSpecTrace(next, { mode: "enforce", details });
    const relabel = (line) => line.replace(/^spec-trace enforce:/, "spec-trace fix:");
    return {
      ...enforced,
      stdout: enforced.stdout.map(relabel),
      stderr: enforced.stderr.map(relabel),
      appendixF: regenerated.appendixF,
    };
  }
  const corpus = parseCorpus(documents);
  const result = traceCorpus(corpus);
  const stdout = [summaryLine(mode, result), ...(details ? detailLines(result) : [])];

  if (mode === "regenerate") {
    if (corpus.appendixF === null) {
      return { exitCode: 2, stdout: [], stderr: ["spec-trace: the document set holds no Appendix F"] };
    }
    try {
      return { exitCode: 0, stdout, stderr: [], appendixF: regenerateAppendixF(corpus.appendixF.text, result.projection) };
    } catch (error) {
      return { exitCode: 1, stdout: [], stderr: [`spec-trace: ${error.message}`] };
    }
  }
  if (mode === "enforce" && result.findings.length > 0) {
    const listed = result.findings.slice(0, enforceListLimit).map(findingLine);
    const more = result.findings.length - listed.length;
    return {
      exitCode: 1,
      stdout: [],
      stderr: [summaryLine(mode, result), ...listed, ...(more > 0 ? [`… and ${more} more findings`] : [])],
    };
  }
  return { exitCode: 0, stdout, stderr: [] };
}
