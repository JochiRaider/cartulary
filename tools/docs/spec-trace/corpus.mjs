// Parses the specification document set into requirements, criteria, claim
// manifests and declared identifiers. Documents are passed in as text, so
// this module never reads the file system.

import { identifierSource, isIdentifier } from "./identifiers.mjs";

const coreRequirementSource = String.raw`REQ-\d{2}-\d+[A-Za-z]?(?:\.\d+)*`;
// The four requirement declaration shapes: a bare `**REQ-…**` line, a titled
// `**REQ-… — title**` line, a dotted identifier in either, and a bold
// identifier followed by text on the same line. Matrix rows are the fourth
// shape the table parser reads.
const blockRequirementPattern = new RegExp(`^\\*\\*(${coreRequirementSource})(?:\\*\\*|\\s+[—-]\\s)`);
const criterionPattern = /^- \*\*((?:AC|PC)-\d+[A-Z]?)\*\*/;
// A declaration whose title or mark says "proposed" is unadopted text: it is
// counted, and its trailers and lines join no adopted statement.
const proposedPattern = /\bproposed\b/i;
const headingPattern = /^(#{1,6})\s+(.*?)\s*$/;
const numberedHeadingPattern = /^(\d+(?:\.\d+)*[A-Z]?)\.?\s+(.*)$/;
const manifestHeadingPattern = /^(?:\d+(?:\.\d+)*[A-Z]?\.?\s+)?(.*?)\s+claim manifest$/i;
const indentedVerifiesPattern = /^\s+- Verifies:\s*(.*)$/;
const indentedClaimPattern = /^\s+- Claim:\s*(.*)$/;
const requirementSelectorPattern = /^- (?:additional )?requirement selector:\s*`?profile:([a-z][a-z0-9_]*)`?\s*$/;
const criterionSelectorPattern = /^- (?:additional )?criterion selector:\s*`?claim:([a-z][a-z0-9_]*)`?\s*$/;
const prerequisitePattern = /^- prerequisite claim:\s*(.*?)\s*$/;
const legacyListPattern = /^- (?:required|additional) (?:acceptance|publication) criteria:\s*(.*)$/;
const declaredBoldPattern = new RegExp(`^\\s*(?:- )?\\*\\*(${identifierSource})`);
const declaredCellPattern = new RegExp(`^\\|\\s*\`?(${identifierSource})\`?\\s*\\|`);
const matrixHeader = ["Requirement ID", "Profiles", "Verified by"];
const singleRequirementPattern = new RegExp(`^${coreRequirementSource}$`);

function tableCells(line) {
  return line
    .trim()
    .replace(/^\|/, "")
    .replace(/\|$/, "")
    .split("|")
    .map((cell) => cell.trim());
}

function continued(lines, index, first) {
  let text = first;
  let next = index;
  while (text.trimEnd().endsWith(",") && next + 1 < lines.length && lines[next + 1].trim() !== "") {
    next += 1;
    text += ` ${lines[next].trim()}`;
  }
  return { text, last: next };
}

export function parseCoreDocument(document) {
  const lines = document.text.split("\n");
  const requirements = [];
  const matrixStatements = [];
  const matrixGroups = [];
  const criteria = [];
  const manifests = [];
  const proposed = [];
  let section = null;
  let requirement = null;
  let criterion = null;
  let manifest = null;
  let table = null;
  let fenced = false;

  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index];
    const lineNumber = index + 1;
    if (line.trimStart().startsWith("```")) {
      fenced = !fenced;
      continue;
    }
    if (fenced) {
      continue;
    }

    const heading = headingPattern.exec(line);
    if (heading) {
      const numbered = numberedHeadingPattern.exec(heading[2]);
      if (numbered) {
        section = `${document.label} §${numbered[1]} ${numbered[2]}`;
      }
      const manifestHeading = manifestHeadingPattern.exec(heading[2]);
      manifest = manifestHeading
        ? {
            document: document.path,
            line: lineNumber,
            name: manifestHeading[1],
            profile: null,
            prerequisite: null,
            criterionSelector: null,
            legacyLists: [],
          }
        : null;
      if (manifest) {
        manifests.push(manifest);
      }
      requirement = null;
      criterion = null;
      table = null;
      continue;
    }

    if (line.startsWith("|")) {
      if (table === null) {
        const cells = tableCells(line);
        table = { matrix: cells.slice(-3).join("|") === matrixHeader.join("|"), header: true };
        continue;
      }
      if (table.header) {
        table.header = false;
        continue;
      }
      if (table.matrix) {
        const cells = tableCells(line);
        const id = cells.at(-3).replaceAll("`", "");
        const statement = { document: document.path, line: lineNumber, section, profilesText: cells.at(-2), verifiedByText: cells.at(-1) };
        if (proposedPattern.test(line)) {
          proposed.push({ id, document: document.path, line: lineNumber });
        } else if (singleRequirementPattern.test(id)) {
          matrixStatements.push({ id, ...statement });
        } else if (id !== "") {
          // A row naming several requirements, as a list or a range.
          matrixGroups.push({ idText: id, ...statement });
        }
      }
      continue;
    }
    table = null;

    const block = blockRequirementPattern.exec(line);
    if (block) {
      requirement = {
        id: block[1],
        document: document.path,
        line: lineNumber,
        section,
        profilesText: null,
        verifiedByText: null,
        verifiedByLine: null,
      };
      (proposedPattern.test(line) ? proposed : requirements).push(requirement);
      criterion = null;
      continue;
    }

    const declared = criterionPattern.exec(line);
    if (declared) {
      criterion = {
        id: declared[1],
        document: document.path,
        line: lineNumber,
        manifest,
        verifies: [],
        claims: [],
      };
      const mark = line.slice(declared[0].length).trimStart();
      (/^\(proposed\b/i.test(mark) ? proposed : criteria).push(criterion);
      requirement = null;
      continue;
    }

    if (criterion) {
      const verifies = indentedVerifiesPattern.exec(line);
      if (verifies) {
        const { text, last } = continued(lines, index, verifies[1]);
        criterion.verifies.push({ line: lineNumber, text });
        index = last;
        continue;
      }
      const claim = indentedClaimPattern.exec(line);
      if (claim) {
        criterion.claims.push({ line: lineNumber, text: claim[1].replaceAll("`", "").trim() });
        continue;
      }
      if (line.trim() === "" || /^\s/.test(line)) {
        continue;
      }
      criterion = null;
    }

    if (requirement) {
      if (line.startsWith("Profiles:")) {
        requirement.profilesText = line.slice("Profiles:".length).trim();
        continue;
      }
      if (line.startsWith("Verified by:")) {
        const { text, last } = continued(lines, index, line.slice("Verified by:".length).trim());
        requirement.verifiedByText = text;
        requirement.verifiedByLine = lineNumber;
        index = last;
        continue;
      }
    }

    if (manifest) {
      const selector = requirementSelectorPattern.exec(line);
      if (selector) {
        manifest.profile = selector[1];
        continue;
      }
      const criterionSelector = criterionSelectorPattern.exec(line);
      if (criterionSelector) {
        manifest.criterionSelector = criterionSelector[1];
        continue;
      }
      const prerequisite = prerequisitePattern.exec(line);
      if (prerequisite) {
        manifest.prerequisite = prerequisite[1];
        continue;
      }
      const legacy = legacyListPattern.exec(line);
      if (legacy) {
        let text = legacy[1];
        let next = index;
        while (next + 1 < lines.length && /^\s+\S/.test(lines[next + 1])) {
          next += 1;
          text += ` ${lines[next].trim()}`;
        }
        manifest.legacyLists.push({ line: lineNumber, text });
        index = next;
      }
    }
  }

  return { requirements, matrixStatements, matrixGroups, criteria, manifests, proposed };
}

// declaredIdentifiers lists the identifiers a document declares: a bold
// identifier at the start of a line or list item, or the first cell of a
// table row.
export function declaredIdentifiers(document) {
  const ids = new Set();
  let fenced = false;
  for (const line of document.text.split("\n")) {
    if (line.trimStart().startsWith("```")) {
      fenced = !fenced;
      continue;
    }
    if (fenced) {
      continue;
    }
    const match = declaredBoldPattern.exec(line) ?? declaredCellPattern.exec(line);
    if (match && isIdentifier(match[1])) {
      ids.add(match[1]);
    }
  }
  return ids;
}

export function parseCorpus(documents) {
  const corpus = {
    requirements: [],
    matrixStatements: [],
    matrixGroups: [],
    criteria: [],
    manifests: [],
    proposed: [],
    externalIdentifiers: new Set(),
    appendixF: null,
    coreDocuments: [],
  };
  for (const document of documents) {
    if (document.kind === "core") {
      const parsed = parseCoreDocument(document);
      corpus.requirements.push(...parsed.requirements);
      corpus.matrixStatements.push(...parsed.matrixStatements);
      corpus.matrixGroups.push(...parsed.matrixGroups);
      corpus.criteria.push(...parsed.criteria);
      corpus.manifests.push(...parsed.manifests);
      corpus.proposed.push(...parsed.proposed);
      corpus.coreDocuments.push(document.path);
    } else if (document.kind === "subsystem") {
      for (const id of declaredIdentifiers(document)) {
        corpus.externalIdentifiers.add(id);
      }
    } else if (document.kind === "appendix_f") {
      corpus.appendixF = document;
    }
  }
  return corpus;
}
