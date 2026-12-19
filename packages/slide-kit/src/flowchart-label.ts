// Flowchart labels as Mermaid 12.2 shows them under the deck profile (SVG
// text, labels break only where typed), and the labels the drawing editor
// writes. A label passes through Mermaid's entity placeholders, DOMPurify,
// its line split and, for markdown strings, the marked lexer; the functions
// here follow that path for the labels they can follow exactly and return
// null for any other, so a caller never guesses what Mermaid shows.

import { htmlReferences } from "./generated/html-named-references.ts";

export type LabelKind = "box" | "arrow" | "group";
export type LabelType = "text" | "string" | "markdown";

// Mermaid's decodeEntities: the placeholders encodeEntities left for `#…;`
// codes become HTML character references.
export const decodeEntityPlaceholders = (text: string) =>
  text
    .replace(/ﬂ\xB0\xB0/g, "&#")
    .replace(/ﬂ\xB0/g, "&")
    .replace(/\xB6\xDF/g, ";");

// Characters an HTML parser rewrites or drops in text, which DOMPurify's
// round trip would change: controls other than tab and line feed.
function htmlControl(char: string): boolean {
  const code = char.charCodeAt(0);
  return (code < 0x20 && code !== 0x09 && code !== 0x0a) || code === 0x7f;
}

// DOMPurify's sanitize for the label texts the reader admits: text without
// `<` is returned untouched (DOMPurify's own fast path); otherwise only
// `<br>` tags, plain text and the character references below survive a
// parse and serialization unchanged in meaning.
export function purifiedLabel(text: string): string | null {
  if (!text.includes("<")) return text;
  let out = "";
  let at = 0;
  const br = /<br *\/?>/y;
  const numeric = /&#(?:[xX]([\da-fA-F]+)|(\d+));?/y;
  while (at < text.length) {
    br.lastIndex = at;
    const tag = br.exec(text);
    if (tag) {
      out += "<br>";
      at += tag[0].length;
      continue;
    }
    const char = text[at] as string;
    if (char === "&") {
      numeric.lastIndex = at;
      const number = numeric.exec(text);
      if (number) {
        const code = number[1]
          ? Number.parseInt(number[1], 16)
          : Number(number[2]);
        out += serialized(numericReference(code));
        at = numeric.lastIndex;
        continue;
      }
      // Text content uses the longest match, even when a legacy name
      // without a semicolon is followed by more letters.
      const name = referenceName(text, at + 1);
      if (name) {
        out += serialized(htmlReferences[name] as string);
        at += name.length + 1;
        continue;
      }
      out += "&amp;";
    } else if (char === "<") {
      if (/[A-Za-z/!?]/.test(text[at + 1] ?? "")) return null;
      out += "&lt;";
    } else if (htmlControl(char)) {
      return null;
    } else {
      out += serialized(char);
    }
    at += 1;
  }
  return out;
}

function referenceName(text: string, start: number): string | null {
  let end = start;
  while (end - start < 32 && /[A-Za-z0-9]/.test(text[end] ?? "")) end++;
  if (text[end] === ";") end++;
  for (; end > start; end--) {
    const candidate = text.slice(start, end);
    if (Object.hasOwn(htmlReferences, candidate)) return candidate;
  }
  return null;
}

// The numeric character reference end state remaps C1 codes using the
// Windows-1252 table. Unassigned positions retain their control code.
const c1 = "€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–—˜™š›œ\u009džŸ";

function numericReference(code: number): string {
  if (code === 0 || code > 0x10ffff || (code >= 0xd800 && code <= 0xdfff))
    return "\ufffd";
  if (code >= 0x80 && code <= 0x9f) return c1.charAt(code - 0x80);
  return String.fromCodePoint(code);
}

const serialized = (text: string) =>
  text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/\u00a0/g, "&nbsp;");

// What Mermaid's flowchart database keeps for a label written as `raw` (the
// text Mermaid's lexer read, entity placeholders included).
export function storedLabel(raw: string, kind: LabelKind): string | null {
  if (kind === "group") return purifiedLabel(raw)?.trim() ?? null;
  return purifiedLabel(raw.trim());
}

// The lines Mermaid draws for a stored label, joined with "\n"; null when
// the label is not one the reader follows exactly.
export function shownLabel(
  stored: string,
  kind: LabelKind,
  type: LabelType,
): string | null {
  // A box label is decoded and purified a second time before drawing.
  const drawn =
    kind === "box" ? purifiedLabel(decodeEntityPlaceholders(stored)) : stored;
  if (drawn === null) return null;
  const text = decodeEntityPlaceholders(drawn.replace(/<br\s*\/?>/g, "<br/>"));
  const lines =
    type === "markdown"
      ? markdownLines(text.replace("<br>", "<br/>"))
      : plainLines(text);
  return lines?.join("\n") ?? null;
}

// Mermaid's nonMarkdownToLines with Cartulary's patch, then the HTML entity
// decoding of updateTextContentAndStyles; words are drawn space-separated.
function plainLines(text: string): string[] {
  return text
    .split(/\\n|\n|<br\s*\/?>/gi)
    .map((line) =>
      (line.trim().match(/<[^>]+>|[^\s<>]+/g) ?? [])
        .map((word) =>
          decodeTextEntities(
            word.replace(/&#(32|34|35|37|38|39|59|92|96|124);/g, (_, code) =>
              String.fromCodePoint(Number(code)),
            ),
          ),
        )
        .join(" "),
    );
}

const decodeTextEntities = (text: string) =>
  text.replace(
    /&(amp|lt|gt);/g,
    (_, name: string) => htmlReferences[name + ";"] as string,
  );

// Markdown strings the marked lexer turns into one paragraph of plain words,
// with optional **strong** and *emphasis* runs between spaces: each line
// starts with a letter, digit or emoji that starts no block, and holds no
// character marked reads as a link, code, entity, escape or other inline
// syntax. Anything else is null.
const markdownCharacters =
  /^[\p{L}\p{N}\p{M}\p{Extended_Pictographic} .,;:!?'()/+=%#*_-]*$/u;
// The joiner and variation selector inside emoji sequences.
const emojiJoiners = /\u200d|\ufe0f/gu;
const markdownStart = /^[\p{L}\p{N}\p{Extended_Pictographic}]/u;
const emphasisRun = /(?<=^| )(\*\*?)([^ *](?:[^*]*[^ *])?)\1(?= |$)/gu;
const looseUnderscore = /(?<![\p{L}\p{N}])_|_(?![\p{L}\p{N}])/u;

function markdownLines(text: string): string[] | null {
  const lines = text.replace(/<br\/>/g, "\n").split("\n");
  const shown: string[] = [];
  for (const line of lines) {
    const plain = line.replace(emphasisRun, "$2");
    if (
      line !== line.trim() ||
      !markdownCharacters.test(line.replace(emojiJoiners, "")) ||
      !markdownStart.test(plain) ||
      plain.includes("*") ||
      /^\d{1,9}[.)](?: |$)/.test(plain) ||
      /:\/\/|www\./i.test(line) ||
      looseUnderscore.test(line)
    )
      return null;
    shown.push(plain.split(" ").filter(Boolean).join(" "));
  }
  return shown;
}

// Labels the editor writes: double-quoted, with the characters Mermaid would
// read as syntax, entity codes or HTML written as codes, and line breaks as
// `<br>`. `direction` followed by a space and a direction would end the
// statement (Mermaid's lexer reads the rest of the line as a direction).
const writtenCharacters: Readonly<Record<string, string>> = {
  '"': "#34;",
  "#": "#35;",
  "%": "#37;",
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  "\\": "#92;",
  "`": "#96;",
};

// A label the editor can write so that Mermaid shows exactly that text:
// lines without leading, trailing or doubled spaces, no other whitespace
// or control characters, and none of Mermaid's placeholder sequences. A
// box label of several lines cannot hold a backslash before `n`, because
// Mermaid decodes a box label's codes before it splits lines.
export function writableLabel(text: string): boolean {
  const lines = text.split("\n");
  return (
    lines.every((line) => !/^ | $| {2}|[^\S ]|[\p{Cc}\p{Cs}]/u.test(line)) &&
    !text.includes("ﬂ\xB0") &&
    !text.includes("\xB6\xDF") &&
    (lines.length === 1 || !text.includes("\\n"))
  );
}

export function writtenLabel(text: string): string {
  if (!writableLabel(text))
    throw new Error(`flowchart_label_unwritable: ${JSON.stringify(text)}`);
  // An empty box label is a space: Mermaid refuses empty quotes.
  if (text === "") return '" "';
  const lines = text
    .split("\n")
    .map((line) =>
      line
        .replace(/["#%&<>\\`]/g, (char) => writtenCharacters[char] as string)
        .replace(/direction (?=TB|BT|RL|LR|TD)/g, "direction#32;"),
    );
  return `"${lines.join("<br>")}"`;
}
