// Projects Appendix F §F.4 to §F.6 from the requirement trailers and Claim
// lines, compares the appendix with the projection, and rewrites the tables
// between their markers.

import { compareIdentifiers, profileGateToken } from "./identifiers.mjs";

export const appendixSections = Object.freeze(["F.4", "F.5", "F.6"]);

const beginMarker = (section) => `<!-- spec-trace:${section} begin -->`;
const endMarker = (section) => `<!-- spec-trace:${section} end -->`;
const notStated = "not stated";

function row(cells) {
  return `| ${cells.join(" | ")} |`;
}

function table(header, rows) {
  return [row(header), row(header.map(() => "---")), ...rows.map(row)].join("\n");
}

function claimOf(criterion) {
  return criterion.claims.length === 1 ? criterion.claims[0].text : null;
}

// prerequisiteProfiles resolves a manifest's comma-separated prerequisite
// claims to the profiles of the manifests they name, or null when any name
// matches no manifest.
function prerequisiteProfiles(manifest, manifestsByName) {
  if (!manifest.prerequisite) {
    return [];
  }
  const profiles = manifest.prerequisite
    .split(",")
    .map((name) => manifestsByName.get(name.trim().toLowerCase())?.profile ?? null);
  return profiles.includes(null) ? null : profiles;
}

export function projectAppendixF({ requirements, effective, criteria, gates, manifests, manifestsByName, known }) {
  const requirementRows = requirements.map((requirement) => {
    const statement = effective.get(requirement.id);
    const direct = [...statement.criteria].filter((id) => !gates.has(id));
    return [
      requirement.id,
      requirement.section ?? notStated,
      requirement.profilesText === null ? notStated : [...statement.profiles].join(", "),
      requirement.verifiedByText === null ? notStated : known.compress(direct) || profileGateToken,
    ];
  });

  const citing = new Map();
  for (const requirement of requirements) {
    for (const id of effective.get(requirement.id).criteria) {
      if (!citing.has(id)) {
        citing.set(id, []);
      }
      citing.get(id).push(requirement.id);
    }
  }
  const tagged = (profile) =>
    requirements.filter((requirement) => effective.get(requirement.id).profiles.has(profile)).map((requirement) => requirement.id);
  const criterionRows = [...criteria]
    .sort((a, b) => compareIdentifiers(a.id, b.id))
    .map((criterion) => {
      const ids = gates.has(criterion.id) ? tagged(gates.get(criterion.id)) : (citing.get(criterion.id) ?? []);
      return [criterion.id, known.compress(ids) || notStated];
    });

  const claimRows = manifests
    .filter((manifest) => manifest.profile !== null)
    .map((manifest) => {
      const prerequisites = prerequisiteProfiles(manifest, manifestsByName);
      const profiles = [manifest.profile, ...(prerequisites ?? [])];
      const requirementIds = requirements
        .filter((requirement) => profiles.some((profile) => effective.get(requirement.id).profiles.has(profile)))
        .map((requirement) => requirement.id);
      const criterionIds = criteria.filter((criterion) => profiles.includes(claimOf(criterion))).map((criterion) => criterion.id);
      return [
        manifest.profile,
        manifest.prerequisite === null ? "—" : (prerequisites?.join(", ") ?? manifest.prerequisite),
        known.compress(requirementIds) || "—",
        known.compress(criterionIds) || "—",
      ];
    });

  return {
    "F.4": table(["Requirement ID", "Owner section", "Profiles", "Acceptance criteria"], requirementRows),
    "F.5": table(["Acceptance criterion", "Requirements"], criterionRows),
    "F.6": table(["Profile or companion claim", "Prerequisite claim", "Required REQs", "Required ACs"], claimRows),
  };
}

function locate(text, section) {
  const begin = text.indexOf(beginMarker(section));
  const end = text.indexOf(endMarker(section));
  if (begin < 0 || end < 0 || end < begin) {
    return null;
  }
  const start = begin + beginMarker(section).length;
  return { start, end, line: text.slice(0, begin).split("\n").length };
}

export function checkAppendixF(document, model) {
  const projection = projectAppendixF(model);
  const findings = [];
  for (const section of appendixSections) {
    const place = locate(document.text, section);
    if (place === null) {
      findings.push({ line: 1, detail: `§${section} has no spec-trace markers` });
      continue;
    }
    const current = document.text.slice(place.start, place.end).trim();
    if (current !== projection[section]) {
      const currentRows = new Set(current.split("\n"));
      const differing = projection[section].split("\n").filter((line) => !currentRows.has(line)).length;
      findings.push({ line: place.line, detail: `§${section} differs from its projection in ${differing} rows` });
    }
  }
  return { findings, projection };
}

// regenerateAppendixF returns the appendix text with each projected table
// written between its markers, or throws when a marker pair is missing.
export function regenerateAppendixF(text, projection) {
  let next = text;
  for (const section of appendixSections) {
    const place = locate(next, section);
    if (place === null) {
      throw new Error(`Appendix F §${section} has no spec-trace markers`);
    }
    next = `${next.slice(0, place.start)}\n${projection[section]}\n${next.slice(place.end)}`;
  }
  return next;
}
