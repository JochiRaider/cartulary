// What the diagram text field suggests for the word at the caret (design
// §13.2): the word that begins a diagram of each allowed type (Report
// Composition REQ-RC-110), the names of the boxes, participants and states
// the text already holds, and, after `icon:` in a flowchart box's form, the
// names of the deck icon list (REQ-RC-119). An entry is offered while the
// word begins it; an entry the word already spells in full is not. No editor
// library is used here.

import {
  type DiagramType,
  deckIconNames,
  deckIconText,
  diagramHeaders,
  diagramHeaderType,
  diagramHeaderWord,
  diagramTypes,
  readFlowchart,
} from "@cartulary/slide-kit";

export interface DiagramTextEntry {
  /** What the list shows. */
  readonly label: string;
  /** What choosing the entry writes over the suggested part. */
  readonly insert: string;
}

export interface DiagramTextSuggestions {
  /** The part of the text an entry replaces. */
  readonly from: number;
  readonly to: number;
  readonly entries: readonly DiagramTextEntry[];
}

const begins = (entry: string, word: string) =>
  entry.length > word.length &&
  entry.toLowerCase().startsWith(word.toLowerCase());

const comment = /^\s*%%/;
const plainName = /^[\p{L}\p{N}_]+$/u;

// The lines of the text other than the caret's: the word being typed there
// is not yet a name the text holds.
function otherLines(text: string, caret: number): string[] {
  const from = text.lastIndexOf("\n", caret - 1) + 1;
  const end = text.indexOf("\n", caret);
  return (text.slice(0, from) + text.slice(end < 0 ? text.length : end)).split(
    "\n",
  );
}

// Participants: each `participant` or `actor` statement, and both ends of
// each message. A name of several words is not offered: the list completes
// one word.
function participants(lines: readonly string[]): string[] {
  const names: string[] = [];
  for (const line of lines) {
    if (comment.test(line)) continue;
    const declared =
      /^\s*(?:create\s+)?(?:participant|actor)\s+(.+?)(?:\s+as\s.*)?\s*$/i.exec(
        line,
      );
    if (declared?.[1] !== undefined) {
      names.push(declared[1]);
      continue;
    }
    const message =
      /^\s*([^:]+?)\s*(?:<<)?--?(?:>>|>|x|\))\s*[+-]?\s*([^:]+?)\s*:/.exec(
        line,
      );
    if (message?.[1] !== undefined && message[2] !== undefined)
      names.push(message[1], message[2]);
  }
  return names;
}

// States: each `state` statement, both ends of each transition, and each
// state given a description.
function states(lines: readonly string[]): string[] {
  const names: string[] = [];
  for (const line of lines) {
    if (comment.test(line)) continue;
    const declared = /^\s*state\s+(?:"[^"]*"\s+as\s+)?([^\s{:<]+)/i.exec(
      line,
    )?.[1];
    if (declared !== undefined) {
      names.push(declared);
      continue;
    }
    const transition = /^\s*(\S+)\s*-->\s*([^\s:]+)/.exec(line);
    if (transition?.[1] !== undefined && transition[2] !== undefined) {
      names.push(transition[1], transition[2]);
      continue;
    }
    const described = /^\s*([^\s:]+)\s*:\s*\S/.exec(line)?.[1];
    if (described !== undefined) names.push(described);
  }
  return names;
}

function names(type: DiagramType, text: string, caret: number): string[] {
  const lines = otherLines(text, caret);
  let found: string[];
  if (type === "flowchart") {
    // The slide kit's reader names the boxes; a text it cannot read without
    // the caret's line offers none.
    const reading = readFlowchart(lines.join("\n"));
    found = reading.ok ? reading.chart.boxes.map((box) => box.id) : [];
  } else if (type === "sequence") found = participants(lines);
  else if (type === "state") found = states(lines);
  else found = [];
  return [...new Set(found)].filter((name) => plainName.test(name));
}

// Whether the caret stands inside words the diagram shows and not among its
// names: a quoted text, a flowchart label, or the text after a statement's
// colon.
function insideWords(type: DiagramType, before: string): boolean {
  if ((before.match(/"/g)?.length ?? 0) % 2 === 1) return true;
  if (type !== "flowchart") return before.includes(":");
  if ((before.match(/\|/g)?.length ?? 0) % 2 === 1) return true;
  let open = 0;
  for (const character of before) {
    if ("[({".includes(character)) open += 1;
    else if ("])}".includes(character)) open = Math.max(0, open - 1);
  }
  return open > 0;
}

const iconMember = /@\{[^}]*\bicon:([ \t]*"?)([a-z:-]*)$/;

/**
 * The suggestions for the caret's place in the text, or null when there are
 * none. `asked` is true when the analyst asked for the list; unasked, the
 * list is offered only while a word is being typed.
 */
export function diagramTextSuggestions(
  text: string,
  caret: number,
  asked: boolean,
): DiagramTextSuggestions | null {
  const lineStart = text.lastIndexOf("\n", caret - 1) + 1;
  const before = text.slice(lineStart, caret);
  if (comment.test(before)) return null;
  // An entry replaces the whole word the caret stands in.
  const wordEnd = (rest: RegExp) =>
    rest.exec(text.slice(caret))?.[0].length ?? 0;
  const type = diagramHeaderType(text);
  const result = (
    from: number,
    to: number,
    entries: readonly DiagramTextEntry[],
  ) => (entries.length === 0 ? null : { from, to, entries });

  // After `icon:` in a flowchart box's form. An icon is known by its name
  // and by how the text writes it, `deck:` and the name. The entry writes
  // the whole value in quotes after one space: Mermaid reads the member only
  // then, so a bare name is still offered when it is typed in full.
  const icon = type === "flowchart" ? iconMember.exec(before) : null;
  if (icon?.[1] !== undefined && icon[2] !== undefined) {
    const typed = icon[2];
    if (typed === "" && !asked) return null;
    return result(
      caret - typed.length - icon[1].length,
      text[caret] === '"' ? caret + 1 : caret,
      deckIconNames
        .filter(
          (name) => name.startsWith(typed) || begins(deckIconText(name), typed),
        )
        .map((name) => ({
          label: name,
          insert: ` "${deckIconText(name)}"`,
        })),
    );
  }

  // The word that begins the diagram: the text's first word.
  const header = /[A-Za-z][A-Za-z0-9-]*$/.exec(before)?.[0] ?? "";
  const headerFrom = caret - header.length;
  const first = diagramHeaderWord(text);
  const beginsText =
    first === null
      ? text
          .slice(0, caret)
          .split("\n")
          .every((line) => {
            const kept = line.trim();
            return kept === "" || comment.test(line);
          })
      : first.from === headerFrom;
  if (beginsText) {
    if (header === "" && !asked) return null;
    return result(
      headerFrom,
      caret + wordEnd(/^[A-Za-z0-9-]*/),
      diagramTypes
        .map((each) => diagramHeaders[each][0] ?? "")
        .filter((entry) => header === "" || begins(entry, header))
        .map((entry) => ({ label: entry, insert: entry })),
    );
  }

  // A name the text already holds, on any line after the one that begins
  // the diagram.
  if (type === null || first === null || lineStart <= first.from) return null;
  if (insideWords(type, before)) return null;
  const word = /[\p{L}\p{N}_]+$/u.exec(before)?.[0] ?? "";
  if (word === "" && !asked) return null;
  return result(
    caret - word.length,
    caret + wordEnd(/^[\p{L}\p{N}_]*/u),
    names(type, text, caret)
      .filter((name) => word === "" || begins(name, word))
      .map((name) => ({ label: name, insert: name })),
  );
}
