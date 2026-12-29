import { describe, expect, it } from "vitest";

import {
  type CodePiece,
  codeSamples,
  joinedPieces,
  pieceText,
  shapedCode,
  unfinishedCode,
} from "../test-support/code-samples.ts";
import { readCode, type TokenKind, tokenKinds } from "./code-readers.ts";
import { type CodeLanguage, codeLanguages, deckLimits } from "./document.ts";

interface CodeToken {
  readonly start: number;
  readonly end: number;
  readonly kind: TokenKind;
}
/** The tokens the reader hands on for a text, in the order it gives them. */
function tokensOf(text: string, language: CodeLanguage): CodeToken[] {
  const tokens: CodeToken[] = [];
  readCode(text, language, (start, end, kind) => {
    tokens.push({ start, end, kind });
  });
  return tokens;
}

/** What the reader made of a text, in the same form, plain text joined. */
function piecesOf(text: string, tokens: readonly CodeToken[]): CodePiece[] {
  const pieces: CodePiece[] = [];
  let at = 0;
  for (const token of tokens) {
    if (token.start > at) pieces.push(text.slice(at, token.start));
    pieces.push([token.kind, text.slice(token.start, token.end)]);
    at = token.end;
  }
  if (at < text.length) pieces.push(text.slice(at));
  return pieces;
}

// What a hostile text repeats: one character, each printable one of ASCII
// and four beyond it; or one pair of the characters that the languages'
// forms are built of.
const hostileCharacters: readonly string[] = [
  ...Array.from({ length: 95 }, (_, index) => String.fromCharCode(32 + index)),
  "\u00e9",
  "\u0301",
  "\u{1f600}",
  "\u200d",
];
const hostileParts = [..."a1 '\"`\\$({<-=|#/*.:"];
const hostilePairs: readonly string[] = hostileParts.flatMap((first) =>
  hostileParts
    .filter((second) => second !== first)
    .map((second) => first + second),
);
const hostileUnits = [...hostileCharacters, ...hostilePairs];

const fill = (unit: string, scalars: number) =>
  unit.repeat(Math.floor(scalars / [...unit].length));

// A small generator with a fixed seed, so every run reads the same texts.
function texts(count: number, length: number): string[] {
  const alphabet = [
    ..."abcXYZ019 \t\n\n'\"`\\$(){}[]<>-=|#/*.:;,@%&_",
    "\u00e9",
    "\u0301",
    "\u200d",
    "\u{1f600}",
    "\ud83d",
    "\ude00",
    "select",
    "where",
    "-and",
    "true",
    "2026-12-14T09:31:07Z",
    "${",
    "<#",
    "/*",
    "```",
  ];
  let state = 0x2545f491;
  const next = () => {
    state ^= state << 13;
    state ^= state >>> 17;
    state ^= state << 5;
    return (state >>> 0) / 0x100000000;
  };
  return Array.from({ length: count }, () =>
    Array.from(
      { length },
      () => alphabet[Math.floor(next() * alphabet.length)] ?? "",
    ).join(""),
  );
}

const continues = /^[\p{Grapheme_Extend}\p{Emoji_Modifier}\u200d]/u;
const isHigh = (code: number) => code >= 0xd800 && code <= 0xdbff;
const isLow = (code: number) => code >= 0xdc00 && code <= 0xdfff;

/** What holds for the tokens of any text: in order, apart, whole shapes. */
function expectSound(text: string, language: CodeLanguage) {
  const tokens = tokensOf(text, language);
  let at = 0;
  for (const token of tokens) {
    const where = `${language} ${JSON.stringify(text.slice(0, 60))} ${token.start}-${token.end}`;
    expect(tokenKinds, where).toContain(token.kind);
    expect(token.start, where).toBeGreaterThanOrEqual(at);
    expect(token.end, where).toBeGreaterThan(token.start);
    expect(token.end, where).toBeLessThanOrEqual(text.length);
    for (const edge of [token.start, token.end]) {
      // No edge parts the two halves of one character.
      expect(
        isHigh(text.charCodeAt(edge - 1)) && isLow(text.charCodeAt(edge)),
        where,
      ).toBe(false);
    }
    // No token ends before a mark that is drawn with its last character,
    // and none begins with one.
    expect(continues.test(text.slice(token.end)), where).toBe(false);
    expect(continues.test(text.slice(token.start)), where).toBe(false);
    at = token.end;
  }
  expect(tokensOf(text, language)).toEqual(tokens);
}

// RC-FIX-130's measure, for each language and each text at the text bound
// that repeats one of `units`, as one line and as a line for each: the text
// repeated sixteen times is read in less than sixty-four times the time of
// the text once. Both sides are timed over the same amount of text, sixteen
// readings of the text and one reading of the text repeated sixteen times,
// so that a busy host slows both alike: the one reading must take less than
// four times the sixteen. A reader whose work is in proportion takes as long
// for both, and one that rereads what it has read takes sixteen times as
// long.
function expectProportional(units: readonly string[]) {
  let tokens = 0;
  const count = () => {
    tokens += 1;
  };
  const timed = (text: string, language: CodeLanguage, readings: number) => {
    const from = performance.now();
    for (let reading = 0; reading < readings; reading += 1)
      readCode(text, language, count);
    return performance.now() - from;
  };
  const bound = deckLimits.textCharacters;
  let largest = 0;
  for (const language of codeLanguages)
    for (const unit of units)
      for (const text of [fill(unit, bound), fill(`${unit}\n`, bound)]) {
        const sixteen = text.repeat(16);
        // A repeated string is laid out as one piece when a character of it
        // is first asked for. That is no part of reading it.
        text.charCodeAt(0);
        sixteen.charCodeAt(0);
        let sixteenReadings = timed(text, language, 16);
        let oneReading = timed(sixteen, language, 1);
        // The least of more runs tells a slow reader from a busy host.
        for (
          let again = 0;
          again < 12 && oneReading >= 2 * sixteenReadings;
          again += 1
        ) {
          sixteenReadings = Math.min(
            sixteenReadings,
            timed(text, language, 16),
          );
          oneReading = Math.min(oneReading, timed(sixteen, language, 1));
        }
        largest = Math.max(largest, oneReading / sixteenReadings);
        expect(
          oneReading,
          `${language} ${JSON.stringify(text.slice(0, 8))}: sixteen readings took ${sixteenReadings} ms`,
        ).toBeLessThan(4 * sixteenReadings);
      }
  // The measure measured: the readings took time and found tokens.
  expect(largest).toBeGreaterThan(0.25);
  expect(tokens).toBeGreaterThan(0);
}

describe("slide kit code readers", () => {
  it("read a sample in each language into tokens of its kinds and leave the rest of the text plain", () => {
    expect(Object.keys(codeSamples).sort()).toEqual([...codeLanguages].sort());
    for (const language of codeLanguages) {
      const text = pieceText(codeSamples[language]);
      expect(piecesOf(text, tokensOf(text, language)), language).toEqual(
        joinedPieces(codeSamples[language]),
      );
      expectSound(text, language);
    }
    // Every kind the kit colors is shown by some sample.
    const shown = new Set(
      codeLanguages.flatMap((language) =>
        codeSamples[language].flatMap((piece) =>
          typeof piece === "string" ? [] : [piece[0]],
        ),
      ),
    );
    expect([...shown].sort()).toEqual([...tokenKinds].sort());
    for (const [language, pieces] of [...unfinishedCode, ...shapedCode]) {
      const text = pieceText(pieces);
      expect(
        piecesOf(text, tokensOf(text, language)),
        `${language} ${JSON.stringify(text)}`,
      ).toEqual(joinedPieces(pieces));
    }
    for (const language of codeLanguages) {
      expect(tokensOf("", language)).toEqual([]);
      expect(tokensOf(" \n\t\n", language)).toEqual([]);
    }
  });

  it("give tokens in order and apart for any text, and never part a character from the marks drawn with it", () => {
    const any = [
      ...texts(300, 40),
      ...texts(20, 400),
      ...hostileUnits.map((unit) => fill(unit, 64)),
      ...hostileUnits.map((unit) => fill(`${unit}\n`, 64)),
      ...shapedCode.map(([, pieces]) => pieceText(pieces)),
    ];
    for (const language of codeLanguages)
      for (const text of any) expectSound(text, language);
  });

  it("read a text at the text bound made of one character repeated, as one line and as many, in time that grows in proportion to it", () => {
    expectProportional(hostileCharacters);
  }, 120_000);

  it("read a text at the text bound made of one pair of characters repeated, as one line and as many, in time that grows in proportion to it", () => {
    expectProportional(hostilePairs);
  }, 240_000);
});
