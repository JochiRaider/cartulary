// Reading a code block's text into tokens (Report Composition REQ-RC-100a).
// A token is a run of the text and the kind it is colored as; text outside
// every token is drawn as in a block with no language. The kit reads the
// text itself, with one table of rules for each language of `codeLanguages`
// and one pass over the text.
//
// Two rules hold for every step of the pass, and together they keep the
// work in proportion to the text:
//
// - A step that reads ahead consumes what it read. The scanners below are
//   loops that stop at the first character outside a class, or searches
//   whose whole span becomes the token; none reads a long run and then
//   gives it back.
// - A step that consumes nothing has read a bounded number of characters,
//   and the pass then moves on by one.
//
// The pass keeps nothing it has read: it hands each token to its caller as
// it finds it, so a long text costs no more memory than a short one.
//
// A reader names kinds and nothing else. It reports no error and marks no
// text as wrong: text it does not know is left out of every token.

import type { CodeLanguage } from "./document.ts";

export const tokenKinds = [
  "comment",
  "string",
  "constant",
  "keyword",
  "variable",
  "command",
] as const;
export type TokenKind = (typeof tokenKinds)[number];

type Test = (code: number) => boolean;
const isDigit: Test = (code) => code >= 0x30 && code <= 0x39;
const isHexDigit: Test = (code) =>
  isDigit(code) ||
  (code >= 0x41 && code <= 0x46) ||
  (code >= 0x61 && code <= 0x66);
const isASCIILetter: Test = (code) =>
  (code >= 0x41 && code <= 0x5a) || (code >= 0x61 && code <= 0x7a);
const isBlank: Test = (code) => code === 0x20 || code === 0x09;
const isLineEnd: Test = (code) => code === 0x0a;
// A character that is drawn as part of the one before it: a combining mark,
// a joiner, a skin tone. A token never ends before one and no word starts
// with one, so a color never divides what a font draws as one shape.
const continues = /^[\p{Grapheme_Extend}\p{Emoji_Modifier}\u200d]/u;
const letterBeyondASCII = /^\p{L}/u;
const wordPartBeyondASCII = /^[\p{L}\p{M}\p{N}]/u;
const unit = (code: number) => String.fromCharCode(code);
const isWordStart: Test = (code) =>
  isASCIILetter(code) ||
  code === 0x5f ||
  (code >= 0x80 &&
    letterBeyondASCII.test(unit(code)) &&
    !continues.test(unit(code)));
const isWordPart: Test = (code) =>
  isASCIILetter(code) ||
  isDigit(code) ||
  code === 0x5f ||
  (code >= 0x80 && wordPartBeyondASCII.test(unit(code)));
const isSuffix: Test = (code) => isASCIILetter(code) || code === 0x25;
const isOptionPart: Test = (code) => isWordPart(code) || code === 0x2d;

/** The end of the longest run from `from` whose code units pass `test`. */
function run(text: string, from: number, test: Test): number {
  let end = from;
  while (end < text.length && test(text.charCodeAt(end))) end += 1;
  return end;
}

/**
 * The end of the text at `from` when it has the given shape, and `from`
 * otherwise. In a shape `0` stands for a digit and any other character for
 * itself.
 */
function shaped(text: string, from: number, shape: string): number {
  for (let index = 0; index < shape.length; index += 1) {
    const code = text.charCodeAt(from + index);
    const wanted = shape.charCodeAt(index);
    if (wanted === 0x30 ? !isDigit(code) : code !== wanted) return from;
  }
  return from + shape.length;
}

/** Whether `part` stands in `text` at `at`. Most characters fail on the first. */
const stands = (text: string, at: number, part: string) =>
  text.charCodeAt(at) === part.charCodeAt(0) && text.startsWith(part, at);

/** The first index at or after `at` whose character starts a shape of its own. */
function shapeEnd(text: string, at: number): number {
  let end = at;
  while (end < text.length && text.charCodeAt(end) >= 0x300) {
    const point = String.fromCodePoint(text.codePointAt(end) ?? 0);
    if (!continues.test(point)) break;
    end += point.length;
  }
  return end;
}

// A number: digits in groups joined by full stops, so that a version and an
// address are one token; or `0x` and hexadecimal digits. An exponent and a
// unit such as `ms`, `GB` or `%` belong to it.
function numberEnd(text: string, from: number): number {
  const second = text.charCodeAt(from + 1);
  if (
    text.charCodeAt(from) === 0x30 &&
    (second === 0x78 || second === 0x58) &&
    isHexDigit(text.charCodeAt(from + 2))
  )
    return run(text, from + 2, isHexDigit);
  let end = run(text, from, isDigit);
  while (text.charCodeAt(end) === 0x2e && isDigit(text.charCodeAt(end + 1)))
    end = run(text, end + 1, isDigit);
  const exponent = text.charCodeAt(end);
  if (exponent === 0x65 || exponent === 0x45) {
    const sign = text.charCodeAt(end + 1);
    const digits = sign === 0x2b || sign === 0x2d ? end + 2 : end + 1;
    if (isDigit(text.charCodeAt(digits))) end = run(text, digits, isDigit);
  }
  return run(text, end, isSuffix);
}

// A date as ISO 8601 writes it, with its time, fraction and zone when they
// follow, or a time of day alone. Every part has a fixed length.
function stampEnd(text: string, from: number): number {
  const date = shaped(text, from, "0000-00-00");
  let end = shaped(text, from, "00:00:00");
  if (date !== from) {
    // `T` or a space joins the time of day to its date.
    const separator = text.charCodeAt(date);
    const joined = separator === 0x54 || separator === 0x20;
    end = joined ? shaped(text, date + 1, "00:00:00") : date + 1;
    if (end === date + 1) return date;
  } else if (end === from) return from;
  const point = text.charCodeAt(end);
  if ((point === 0x2e || point === 0x2c) && isDigit(text.charCodeAt(end + 1))) {
    const fraction = end + 1;
    end = fraction;
    while (end < fraction + 9 && isDigit(text.charCodeAt(end))) end += 1;
  }
  if (text.charCodeAt(end) === 0x5a) return end + 1;
  for (const zone of ["+00:00", "-00:00", "+0000", "-0000"]) {
    const zoned = shaped(text, end, zone);
    if (zoned !== end) return zoned;
  }
  return end;
}

/** The end of a variable that starts with `$` at `from`, or `from`. */
type VariableReader = (text: string, from: number) => number;

// `${...}` up to its brace: the brace is taken when it is there, so a
// missing one costs no second pass.
function bracedEnd(text: string, from: number): number {
  const end = run(text, from + 2, (code) => code !== 0x7d && code !== 0x0a);
  return text.charCodeAt(end) === 0x7d ? end + 1 : end;
}

const shellSpecial = new Set(
  [..."0123456789@#?*!$-"].map((c) => c.charCodeAt(0)),
);
const shellVariable: VariableReader = (text, from) => {
  const next = text.charCodeAt(from + 1);
  if (next === 0x7b) return bracedEnd(text, from);
  if (isWordStart(next)) return run(text, from + 1, isWordPart);
  return shellSpecial.has(next) ? from + 2 : from;
};

// `$name`, `${name}` and a name behind its scope, as in `$env:PATH`.
const powershellVariable: VariableReader = (text, from) => {
  const next = text.charCodeAt(from + 1);
  if (next === 0x7b) return bracedEnd(text, from);
  if (!isWordStart(next)) return from;
  const end = run(text, from + 1, isWordPart);
  return text.charCodeAt(end) === 0x3a && isWordStart(text.charCodeAt(end + 1))
    ? run(text, end + 1, isWordPart)
    : end;
};

interface Comment {
  readonly open: string;
  /** The text that ends the comment; a line end ends it and stays outside. */
  readonly close: string;
  /** The opening counts only at the start of a word, as `#` in a shell. */
  readonly atWordStart?: true;
}

interface Quote {
  readonly open: string;
  readonly close: string;
  /** The character that takes the next one out of play. */
  readonly escape?: string;
  /** The closing written twice stands for itself, as `''` in SQL. */
  readonly doubled?: true;
  /** The string runs over line ends; otherwise it ends with its line. */
  readonly lines?: true;
  /** Variables inside the string are tokens of their own. */
  readonly variables?: VariableReader;
}

interface Language {
  readonly comments: readonly Comment[];
  readonly strings: readonly Quote[];
  readonly keywords: ReadonlySet<string>;
  readonly constants: ReadonlySet<string>;
  /** Keywords and constants are written in any letter case. */
  readonly anyCase?: true;
  readonly variable?: VariableReader;
  /** `-name` and `--name` after a space is an option. */
  readonly options?: true;
  /** A minus sign before a digit belongs to the number. */
  readonly signedNumbers?: true;
  /** A date, a time of day, and an address with its port or prefix. */
  readonly stamps?: true;
  /**
   * Words joined by `-`: `all` reads `Get-Item` as one word, and `keywords`
   * joins two words only when the pair is a keyword, as `project-away`.
   */
  readonly hyphens?: "all" | "keywords";
  /**
   * A word before `(` names a command: `first` even when the word is a
   * keyword, `last` only when it is none.
   */
  readonly calls?: "first" | "last";
  /** A word before `=` names a variable. */
  readonly assignments?: true;
  /** A hyphenated word that is no keyword names a command. */
  readonly hyphenatedCommands?: true;
  /** A string before `:` names a variable, as a key in JSON. */
  readonly keys?: true;
  /**
   * Where a command name stands: first in the text and after `|`, and with
   * `lines` also first on a line, after `;`, `&`, `(` and `{`, and after the
   * keywords of `opening`.
   */
  readonly commands?: "pipes" | "lines";
  readonly opening?: ReadonlySet<string>;
}

const words = (list: string): ReadonlySet<string> =>
  new Set(list.split(/\s+/).filter(Boolean));
const none: ReadonlySet<string> = new Set();
/** The length of the longest word a language's tables hold. */
const longest = (rules: Language) =>
  Math.max(
    0,
    ...[...rules.keywords, ...rules.constants].map((word) => word.length),
  );

const languages: Readonly<Record<CodeLanguage, Language>> = {
  powershell: {
    comments: [
      { open: "<#", close: "#>" },
      { open: "#", close: "\n", atWordStart: true },
    ],
    strings: [
      { open: '@"', close: '"@', lines: true, variables: powershellVariable },
      { open: "@'", close: "'@", lines: true },
      { open: '"', close: '"', escape: "`", variables: powershellVariable },
      { open: "'", close: "'", doubled: true },
    ],
    keywords: words(`begin break catch class continue do else elseif end enum
      filter finally for foreach function if in param process return switch
      throw trap try until using while
      -and -as -band -bor -contains -eq -f -ge -gt -in -is -isnot -join -le
      -like -lt -match -ne -not -notcontains -notin -notlike -notmatch -or
      -replace -split -xor`),
    constants: words("$true $false $null"),
    anyCase: true,
    variable: powershellVariable,
    options: true,
    hyphens: "all",
    hyphenatedCommands: true,
  },
  shell: {
    comments: [{ open: "#", close: "\n", atWordStart: true }],
    strings: [
      {
        open: '"',
        close: '"',
        escape: "\\",
        lines: true,
        variables: shellVariable,
      },
      { open: "'", close: "'", lines: true },
    ],
    keywords: words(`break case continue declare do done elif else esac exit
      export fi for function if in local readonly return select shift then
      unset until while`),
    constants: none,
    variable: shellVariable,
    options: true,
    commands: "lines",
    opening: words("do elif else if then until while"),
  },
  kql: {
    comments: [{ open: "//", close: "\n" }],
    strings: [
      { open: '"', close: '"', escape: "\\" },
      { open: "'", close: "'", escape: "\\" },
    ],
    keywords: words(`and as asc between by contains count desc distinct
      endswith evaluate extend find from fullouter has has_any in inner
      innerunique invoke join kind leftouter let limit make-series mv-apply
      mv-expand not on or order parse project project-away project-keep
      project-rename project-reorder range render rightouter search sort
      startswith step summarize take to top union where with`),
    constants: words("true false null"),
    hyphens: "keywords",
    calls: "first",
  },
  spl: {
    comments: [{ open: "```", close: "```" }],
    strings: [{ open: '"', close: '"', escape: "\\" }],
    keywords: words(
      "AND AS BY IN NOT OR OUTPUT OUTPUTNEW OVER WHERE as by over",
    ),
    constants: words("true false null"),
    calls: "first",
    assignments: true,
    commands: "pipes",
  },
  log: {
    comments: [],
    strings: [{ open: '"', close: '"', escape: "\\" }],
    keywords: words(`CRIT CRITICAL DEBUG ERR ERROR FATAL INFO NOTICE TRACE
      WARN WARNING`),
    constants: none,
    stamps: true,
    assignments: true,
  },
  json: {
    comments: [],
    strings: [{ open: '"', close: '"', escape: "\\" }],
    keywords: none,
    constants: words("true false null"),
    signedNumbers: true,
    keys: true,
  },
  sql: {
    comments: [
      { open: "--", close: "\n" },
      { open: "/*", close: "*/" },
    ],
    strings: [
      { open: "'", close: "'", doubled: true, lines: true },
      { open: '"', close: '"' },
    ],
    keywords: words(`all alter and as asc between by case create cross delete
      desc distinct drop else end exists fetch first from full group having
      in index inner insert into is join left like limit not null offset on
      only or order outer over partition right rows select set table then
      top union update values view when where with`),
    constants: words("true false"),
    anyCase: true,
    calls: "last",
  },
};

const longestWord: Readonly<Record<CodeLanguage, number>> = {
  powershell: longest(languages.powershell),
  shell: longest(languages.shell),
  kql: longest(languages.kql),
  spl: longest(languages.spl),
  log: longest(languages.log),
  json: longest(languages.json),
  sql: longest(languages.sql),
};

/**
 * Reads `text` as `language` and hands each token to `token`: where it
 * starts and ends in the text, in UTF-16 code units, and its kind. Tokens
 * come in order and apart from each other; the text between them has no
 * kind.
 */
export function readCode(
  text: string,
  language: CodeLanguage,
  token: (start: number, end: number, kind: TokenKind) => void,
): void {
  const rules = languages[language];
  const length = text.length;
  const wordLimit = longestWord[language];
  // In JSON, a string that a colon after it would make a key: it is handed
  // on when the next character tells which it is.
  let heldStart = 0;
  let heldEnd = 0;
  const settle = (kind: TokenKind) => {
    if (heldEnd > heldStart) token(heldStart, heldEnd, kind);
    heldEnd = heldStart;
  };
  // Hands a token on and gives where the pass goes on: a token takes the
  // marks that are drawn as part of its last character.
  const add = (start: number, end: number, kind: TokenKind): number => {
    const whole = shapeEnd(text, end);
    settle("string");
    if (rules.keys && kind === "string") {
      heldStart = start;
      heldEnd = whole;
    } else token(start, whole, kind);
    return whole;
  };
  // The word from `start` to `end` as the language's tables write it. A
  // word longer than any they hold is in none of them, and is not copied.
  const word = (start: number, end: number): string => {
    if (end - start > wordLimit) return "";
    const written = text.slice(start, end);
    return rules.anyCase ? written.toLowerCase() : written;
  };
  const startsWord = (at: number) =>
    at === 0 ||
    isBlank(text.charCodeAt(at - 1)) ||
    isLineEnd(text.charCodeAt(at - 1));

  // A string from its opening at `from`: one token, or with variables a
  // token for each stretch between them. It gives the string's end.
  const readString = (from: number, quote: Quote): number => {
    let at = from + quote.open.length;
    let stretch = from;
    while (at < length) {
      const code = text.charCodeAt(at);
      if (
        quote.escape !== undefined &&
        stands(text, at, quote.escape) &&
        at + 1 < length &&
        !isLineEnd(text.charCodeAt(at + 1))
      ) {
        at += 2;
      } else if (stands(text, at, quote.close)) {
        at += quote.close.length;
        if (!quote.doubled || !stands(text, at, quote.close)) break;
        at += quote.close.length;
      } else if (isLineEnd(code) && !quote.lines) {
        break;
      } else if (quote.variables && code === 0x24) {
        const end = quote.variables(text, at);
        if (end === at) {
          at += 1;
        } else {
          if (at > stretch) add(stretch, at, "string");
          at = add(at, end, "variable");
          stretch = at;
        }
      } else at += 1;
    }
    return at > stretch ? add(stretch, at, "string") : at;
  };

  // The kind of the word from `start` to `end`, by what follows it, by
  // whether it is words joined by `-`, and by whether a command name stands
  // here.
  const wordKind = (
    start: number,
    end: number,
    hyphenated: boolean,
    command: boolean,
  ): TokenKind | null => {
    const written = word(start, end);
    const after = text.charCodeAt(end);
    if (rules.calls === "first" && after === 0x28) return "command";
    if (rules.keywords.has(written)) return "keyword";
    if (rules.constants.has(written)) return "constant";
    const assigned = after === 0x3d && text.charCodeAt(end + 1) !== 0x3d;
    if (rules.assignments && assigned) return "variable";
    if (rules.calls === "last" && after === 0x28) return "command";
    if (rules.hyphenatedCommands && hyphenated) return "command";
    return command && !assigned ? "command" : null;
  };

  let at = 0;
  // Whether the next word names a command.
  let command = rules.commands !== undefined;
  scan: while (at < length) {
    const code = text.charCodeAt(at);
    if (isLineEnd(code)) {
      if (rules.commands === "lines") command = true;
      at += 1;
      continue;
    }
    if (isBlank(code)) {
      at = run(text, at, isBlank);
      continue;
    }
    for (const comment of rules.comments) {
      if (!stands(text, at, comment.open)) continue;
      if (comment.atWordStart && !startsWord(at)) continue;
      const found = text.indexOf(comment.close, at + comment.open.length);
      const end =
        found === -1
          ? length
          : comment.close === "\n"
            ? found
            : found + comment.close.length;
      at = add(at, end, "comment");
      continue scan;
    }
    for (const quote of rules.strings) {
      if (!stands(text, at, quote.open)) continue;
      at = readString(at, quote);
      command = false;
      continue scan;
    }
    settle(code === 0x3a ? "variable" : "string");
    if (rules.stamps && isDigit(code)) {
      const end = stampEnd(text, at);
      if (end !== at) {
        at = add(at, end, "constant");
        continue;
      }
    }
    if (rules.variable && code === 0x24) {
      const end = rules.variable(text, at);
      if (end !== at) {
        const constant = rules.constants.has(word(at, end));
        at = add(at, end, constant ? "constant" : "variable");
        command = false;
        continue;
      }
    }
    if (rules.options && code === 0x2d && startsWord(at)) {
      const name = text.charCodeAt(at + 1) === 0x2d ? at + 2 : at + 1;
      if (isASCIILetter(text.charCodeAt(name))) {
        const end = run(text, name, isOptionPart);
        const operator = rules.keywords.has(word(at, end));
        at = add(at, end, operator ? "keyword" : "constant");
        continue;
      }
    }
    const signed =
      rules.signedNumbers === true &&
      code === 0x2d &&
      isDigit(text.charCodeAt(at + 1));
    if (isDigit(code) || signed) {
      let end = numberEnd(text, signed ? at + 1 : at);
      // An address keeps its port or its prefix length.
      const joint = text.charCodeAt(end);
      if (
        rules.stamps &&
        (joint === 0x3a || joint === 0x2f) &&
        isDigit(text.charCodeAt(end + 1))
      )
        end = run(text, end + 1, isDigit);
      at = add(at, end, "constant");
      command = false;
      continue;
    }
    if (isWordStart(code)) {
      // The word and, where the language joins words by `-`, the words
      // joined to it. All of them are read once and consumed here.
      const ends = [run(text, at, isWordPart)];
      while (
        rules.hyphens &&
        text.charCodeAt(ends.at(-1) ?? 0) === 0x2d &&
        isWordStart(text.charCodeAt((ends.at(-1) ?? 0) + 1))
      )
        ends.push(run(text, (ends.at(-1) ?? 0) + 1, isWordPart));
      const last = ends.at(-1) ?? at;
      let start = at;
      let part = 0;
      while (part < ends.length) {
        // How many of the joined words make the next word: all of them, the
        // two that are a keyword together, or one.
        const pair = ends[part + 1];
        const taken =
          rules.hyphens === "all"
            ? ends.length - part
            : pair !== undefined && rules.keywords.has(word(start, pair))
              ? 2
              : 1;
        const end = ends[part + taken - 1] ?? last;
        const kind = wordKind(start, end, taken > 1, command);
        if (kind) add(start, end, kind);
        command =
          kind === "keyword" && rules.opening?.has(word(start, end)) === true;
        part += taken;
        start = end + 1;
      }
      at = shapeEnd(text, last);
      continue;
    }
    if (
      code === 0x7c ||
      (rules.commands === "lines" &&
        (code === 0x3b || code === 0x26 || code === 0x28 || code === 0x7b))
    )
      command = rules.commands !== undefined;
    at += 1;
  }
  settle("string");
}
