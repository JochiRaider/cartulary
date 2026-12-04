// Identifier grammar, ordering, reference lists and ranges for the
// specification traceability checker.

const coreRequirementSource = String.raw`REQ-\d{2}-\d+[A-Za-z]?(?:\.\d+)*`;
const generalSource = String.raw`(?:[A-Z][A-Z0-9]*-)*(?:REQ|AC|PC)(?:-[A-Z][A-Z0-9]*)*-\d+[A-Za-z]?(?:\.\d+)*`;

// A requirement verified only through its profiles' aggregate gates writes
// this token as its Verified by trailer: the Profiles trailer already names
// those gates.
export const profileGateToken = "profile gate";

export const identifierSource = `(?:${coreRequirementSource}|${generalSource})`;

const identifierPattern = new RegExp(`^${identifierSource}$`);
const partsPattern = /^(.*?-)(\d+)([A-Za-z]?(?:\.\d+)*)$/;
const rangePattern = new RegExp(
  `^(${identifierSource})\\s*(?:\\.\\.|–|—|\\s+through\\s+|\\s+to\\s+)\\s*(${identifierSource}|\\d+[A-Za-z]?(?:\\.\\d+)*)$`,
);
const selectorPattern = /^(profile|claim):([a-z][a-z0-9_]*)$/;

export function isIdentifier(text) {
  return identifierPattern.test(text);
}

export function identifierParts(id) {
  const match = partsPattern.exec(id);
  if (!match) {
    throw new Error(`not an identifier: ${id}`);
  }
  return { family: match[1], number: Number(match[2]), suffix: match[3] };
}

export function compareIdentifiers(left, right) {
  const a = identifierParts(left);
  const b = identifierParts(right);
  if (a.family !== b.family) {
    return a.family < b.family ? -1 : 1;
  }
  if (a.number !== b.number) {
    return a.number - b.number;
  }
  if (a.suffix === b.suffix) {
    return 0;
  }
  return a.suffix < b.suffix ? -1 : 1;
}

// parseReferenceList splits a trailer, matrix cell, Verifies line or manifest
// list into identifiers, ranges and selectors. Tokens that are none of these
// are returned as invalid.
export function parseReferenceList(text) {
  const items = [];
  const invalid = [];
  for (const raw of text.split(",")) {
    const token = raw.replaceAll("`", "").trim().replace(/\.$/, "");
    if (token === "") {
      continue;
    }
    if (identifierPattern.test(token)) {
      items.push({ kind: "id", id: token });
      continue;
    }
    const range = rangePattern.exec(token);
    if (range) {
      const start = range[1];
      const end = /^\d/.test(range[2]) ? `${identifierParts(start).family}${range[2]}` : range[2];
      if (identifierParts(start).family === identifierParts(end).family) {
        items.push({ kind: "range", start, end });
        continue;
      }
    }
    const selector = selectorPattern.exec(token);
    if (selector) {
      items.push({ kind: "selector", selector: selector[1], value: selector[2] });
      continue;
    }
    invalid.push(token);
  }
  return { items, invalid };
}

// DeclaredIdentifiers orders every declared identifier by family so ranges can
// be expanded and runs compressed.
export class DeclaredIdentifiers {
  constructor(ids) {
    this.known = new Set(ids);
    this.families = new Map();
    for (const id of this.known) {
      const { family } = identifierParts(id);
      if (!this.families.has(family)) {
        this.families.set(family, []);
      }
      this.families.get(family).push(id);
    }
    this.positions = new Map();
    for (const list of this.families.values()) {
      list.sort(compareIdentifiers);
      list.forEach((id, index) => {
        this.positions.set(id, index);
      });
    }
  }

  has(id) {
    return this.known.has(id);
  }

  // expand returns the declared identifiers an item names and the endpoints
  // or identifiers that are not declared. A range covers every declared
  // identifier between its ends, suffixed identifiers included.
  expand(item) {
    if (item.kind === "id") {
      return this.known.has(item.id) ? { ids: [item.id], unknown: [] } : { ids: [], unknown: [item.id] };
    }
    if (item.kind !== "range") {
      return { ids: [], unknown: [] };
    }
    const unknown = [item.start, item.end].filter((id) => !this.known.has(id));
    const list = this.families.get(identifierParts(item.start).family) ?? [];
    const ids = list.filter(
      (id) => compareIdentifiers(id, item.start) >= 0 && compareIdentifiers(id, item.end) <= 0,
    );
    return { ids, unknown };
  }

  // compress writes identifiers in order, a run of two or more identifiers
  // that are consecutive among the declared ones as a range.
  compress(ids) {
    const sorted = [...new Set(ids)].sort(compareIdentifiers);
    const parts = [];
    let index = 0;
    while (index < sorted.length) {
      let end = index;
      while (
        end + 1 < sorted.length &&
        this.positions.has(sorted[end]) &&
        identifierParts(sorted[end]).family === identifierParts(sorted[end + 1]).family &&
        this.positions.get(sorted[end + 1]) === this.positions.get(sorted[end]) + 1
      ) {
        end += 1;
      }
      parts.push(end > index ? `${sorted[index]}..${sorted[end]}` : sorted[index]);
      index = end + 1;
    }
    return parts.join(", ");
  }
}
