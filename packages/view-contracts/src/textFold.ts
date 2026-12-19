import { foldRanges } from "./generated/text-fold.js";

// Expand the compact runs once, on first text grouping. Case folding is
// context independent, including multi-scalar expansions.
const mappings = new Map<number, string>();
for (const [first, last, mapping] of foldRanges) {
  for (let cp = first; cp <= last; cp++)
    mappings.set(
      cp,
      typeof mapping === "number"
        ? String.fromCodePoint(cp + mapping)
        : mapping,
    );
}

export function foldText(value: string): string {
  let result = "";
  for (const scalar of value)
    result += mappings.get(scalar.codePointAt(0) ?? 0) ?? scalar;
  return result;
}
