// Computes traceability findings and counts over a parsed corpus.

import { checkAppendixF } from "./appendix-f.mjs";
import { DeclaredIdentifiers, identifierParts, parseReferenceList, profileGateToken } from "./identifiers.mjs";

export const findingClasses = Object.freeze([
  "missing_trailer",
  "reference_syntax",
  "unknown_identifier",
  "unknown_profile",
  "gate_in_trailer",
  "statement_mismatch",
  "unverified_criterion",
  "claim_line",
  "verifies_line",
  "range_list",
  "manifest",
  "appendix_f",
]);

const profilePattern = /^[a-z][a-z0-9_]*$/;
const notStated = new Set(["", "—", "-", "not stated"]);

function sameSet(left, right) {
  return left.size === right.size && [...left].every((value) => right.has(value));
}

function parseProfiles(text) {
  const values = text
    .split(",")
    .map((value) => value.replaceAll("`", "").trim())
    .filter((value) => value !== "");
  return { profiles: values.filter((value) => profilePattern.test(value)), invalid: values.filter((value) => !profilePattern.test(value)) };
}

export function traceCorpus(corpus) {
  const findings = [];
  const add = (findingClass, location, detail) => {
    findings.push({ class: findingClass, document: location.document, line: location.line, detail });
  };

  const blockIds = new Set(corpus.requirements.map((requirement) => requirement.id));
  const requirements = [...corpus.requirements.map((requirement) => ({ ...requirement, declaration: "block" }))];
  const matrixOnly = new Map();
  for (const statement of corpus.matrixStatements) {
    if (!blockIds.has(statement.id) && !matrixOnly.has(statement.id)) {
      const requirement = {
        id: statement.id,
        document: statement.document,
        line: statement.line,
        section: statement.section,
        profilesText: notStated.has(statement.profilesText) ? null : statement.profilesText,
        verifiedByText: notStated.has(statement.verifiedByText) ? null : statement.verifiedByText,
        verifiedByLine: statement.line,
        declaration: "matrix",
      };
      matrixOnly.set(statement.id, requirement);
      requirements.push(requirement);
    }
  }
  const documentOrder = new Map(corpus.coreDocuments.map((path, index) => [path, index]));
  requirements.sort(
    (a, b) => documentOrder.get(a.document) - documentOrder.get(b.document) || a.line - b.line,
  );

  const manifestsByProfile = new Map();
  const manifestsByName = new Map();
  for (const manifest of corpus.manifests) {
    if (manifest.profile === null) {
      add("manifest", manifest, `claim manifest "${manifest.name}" has no requirement selector`);
      continue;
    }
    manifestsByProfile.set(manifest.profile, manifest);
    manifestsByName.set(manifest.name.toLowerCase(), manifest);
    if (manifest.legacyLists.length > 0) {
      add("range_list", manifest, `claim manifest ${manifest.profile} lists criteria instead of a claim selector`);
    } else if (manifest.criterionSelector === null) {
      add("manifest", manifest, `claim manifest ${manifest.profile} has no criterion selector`);
    } else if (manifest.criterionSelector !== manifest.profile) {
      add("manifest", manifest, `claim manifest ${manifest.profile} selects the criteria of claim ${manifest.criterionSelector}`);
    }
  }

  const gates = new Map();
  for (const criterion of corpus.criteria) {
    if (criterion.manifest?.profile) {
      gates.set(criterion.id, criterion.manifest.profile);
    }
  }

  const known = new DeclaredIdentifiers([
    ...requirements.map((requirement) => requirement.id),
    ...corpus.criteria.map((criterion) => criterion.id),
    ...corpus.externalIdentifiers,
  ]);
  const criterionDocument = new Map(corpus.criteria.map((criterion) => [criterion.id, criterion.document]));

  const references = (text, location) => {
    const parsed = parseReferenceList(text);
    for (const token of parsed.invalid) {
      add("reference_syntax", location, `"${token}" is not an identifier, range or selector`);
    }
    const ids = [];
    const selectors = [];
    for (const item of parsed.items) {
      if (item.kind === "selector") {
        selectors.push(item);
        continue;
      }
      const expanded = known.expand(item);
      for (const id of expanded.unknown) {
        add("unknown_identifier", location, `${id} is declared by no document of the set`);
      }
      ids.push(...expanded.ids);
    }
    return { ids, selectors };
  };

  const statementCriteria = (text, location) => {
    if (text.trim() === profileGateToken) {
      return new Set();
    }
    const { ids, selectors } = references(text, location);
    for (const selector of selectors) {
      add("reference_syntax", location, `trailer holds the selector ${selector.selector}:${selector.value}`);
    }
    return new Set(ids);
  };

  const trailerPairs = new Set();
  const namedByTrailer = new Set();
  const effective = new Map();
  let crossDocumentTrailers = 0;
  const statements = { block: 0, matrix: corpus.matrixStatements.length, duplicate: 0 };

  for (const requirement of requirements) {
    const location = { document: requirement.document, line: requirement.line };
    const missing = [];
    if (requirement.profilesText === null) {
      missing.push("Profiles");
    }
    if (requirement.verifiedByText === null) {
      missing.push("Verified by");
    }
    if (missing.length > 0) {
      add("missing_trailer", location, `${requirement.id} has no ${missing.join(" or ")} statement`);
    }
    if (requirement.declaration === "block" && missing.length < 2) {
      statements.block += 1;
    }
    const { profiles, invalid } = parseProfiles(requirement.profilesText ?? "");
    for (const value of invalid) {
      add("reference_syntax", location, `${requirement.id} names the profile "${value}"`);
    }
    for (const profile of profiles) {
      if (!manifestsByProfile.has(profile)) {
        add("unknown_profile", location, `${requirement.id} names ${profile}, which has no claim manifest`);
      }
    }
    const criteria = statementCriteria(requirement.verifiedByText ?? "", {
      document: requirement.document,
      line: requirement.verifiedByLine ?? requirement.line,
    });
    effective.set(requirement.id, { profiles: new Set(profiles), criteria });
    let crossDocument = false;
    for (const id of criteria) {
      if (gates.has(id)) {
        add("gate_in_trailer", location, `${requirement.id} names the aggregate gate ${id}`);
        continue;
      }
      namedByTrailer.add(id);
      trailerPairs.add(`${requirement.id} ${id}`);
      // Core 04 criteria are the trailers' own target. A trailer that names a
      // subsystem criterion, or a companion criterion of another document,
      // links across documents.
      const { family } = identifierParts(id);
      if (family !== "AC-" && /(?:AC|PC)-$/.test(family) && criterionDocument.get(id) !== requirement.document) {
        crossDocument = true;
      }
    }
    if (crossDocument) {
      crossDocumentTrailers += 1;
    }
  }

  for (const statement of corpus.matrixStatements) {
    if (!blockIds.has(statement.id)) {
      continue;
    }
    statements.duplicate += 1;
    const own = effective.get(statement.id);
    const location = { document: statement.document, line: statement.line };
    const { profiles } = parseProfiles(statement.profilesText);
    const criteria = notStated.has(statement.verifiedByText)
      ? new Set()
      : statementCriteria(statement.verifiedByText, location);
    for (const id of criteria) {
      if (!gates.has(id)) {
        namedByTrailer.add(id);
        trailerPairs.add(`${statement.id} ${id}`);
      }
    }
    if (!sameSet(own.profiles, new Set(profiles)) || !sameSet(own.criteria, criteria)) {
      add("statement_mismatch", location, `${statement.id}: the matrix row and the requirement trailer differ`);
    }
  }

  // A row naming several requirements repeats the union of their statements.
  for (const group of corpus.matrixGroups) {
    const location = { document: group.document, line: group.line };
    const named = references(group.idText, location).ids;
    const statementsOf = named.filter((id) => effective.has(id)).map((id) => effective.get(id));
    for (const id of named.filter((id) => !effective.has(id))) {
      add("reference_syntax", location, `the row's requirement cell names ${id}, which is not a requirement`);
    }
    if (statementsOf.length === 0) {
      continue;
    }
    const { profiles } = parseProfiles(group.profilesText);
    const criteria = notStated.has(group.verifiedByText) ? new Set() : statementCriteria(group.verifiedByText, location);
    for (const id of criteria) {
      if (!gates.has(id)) {
        namedByTrailer.add(id);
        for (const requirementId of named) {
          trailerPairs.add(`${requirementId} ${id}`);
        }
      }
    }
    const unionProfiles = new Set(statementsOf.flatMap((statement) => [...statement.profiles]));
    const unionCriteria = new Set(statementsOf.flatMap((statement) => [...statement.criteria]));
    if (!sameSet(unionProfiles, new Set(profiles)) || !sameSet(unionCriteria, criteria)) {
      add("statement_mismatch", location, `${group.idText}: the table row and the union of the requirement statements differ`);
    }
  }

  let claimed = 0;
  for (const criterion of corpus.criteria) {
    const location = { document: criterion.document, line: criterion.line };
    for (const verifies of criterion.verifies) {
      add("verifies_line", { document: criterion.document, line: verifies.line }, `${criterion.id} keeps a Verifies line`);
    }
    if (criterion.claims.length !== 1) {
      add("claim_line", location, `${criterion.id} has ${criterion.claims.length} Claim lines; one is required`);
    } else if (!manifestsByProfile.has(criterion.claims[0].text)) {
      add("claim_line", location, `${criterion.id} claims ${criterion.claims[0].text}, which has no claim manifest`);
    } else {
      claimed += 1;
    }
    if (!gates.has(criterion.id) && !namedByTrailer.has(criterion.id)) {
      add("unverified_criterion", location, `${criterion.id} is named by no requirement trailer`);
    }
  }

  const appendix = corpus.appendixF
    ? checkAppendixF(corpus.appendixF, { requirements, effective, criteria: corpus.criteria, gates, manifests: corpus.manifests, manifestsByName, known })
    : { findings: [], projection: null };
  for (const finding of appendix.findings) {
    add("appendix_f", { document: corpus.appendixF.path, line: finding.line }, finding.detail);
  }

  const criteriaByFamily = {};
  for (const criterion of corpus.criteria) {
    const family = identifierParts(criterion.id).family.replace(/-$/, "");
    criteriaByFamily[family] = (criteriaByFamily[family] ?? 0) + 1;
  }
  const counts = Object.fromEntries(findingClasses.map((name) => [name, 0]));
  for (const finding of findings) {
    counts[finding.class] += 1;
  }

  return {
    findings,
    counts,
    projection: appendix.projection,
    metrics: {
      requirements: requirements.length,
      blockRequirements: requirements.length - matrixOnly.size,
      matrixRequirements: matrixOnly.size,
      duplicateStatements: statements.duplicate,
      groupStatements: corpus.matrixGroups.length,
      proposedDeclarations: corpus.proposed.length,
      criteria: corpus.criteria.length,
      criteriaByFamily,
      gates: gates.size,
      claimLines: claimed,
      pairs: trailerPairs.size,
      crossDocumentTrailers,
    },
  };
}
