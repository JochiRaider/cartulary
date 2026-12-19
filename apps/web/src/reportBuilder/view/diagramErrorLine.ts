// The line of a diagram's text that Mermaid's parser stopped at (Report
// Composition REQ-RC-141; design §13.2 shows the error with its line). The
// pinned Mermaid parses the text after normalizing line ends, taking out
// comment lines and trimming leading white space (mermaid 12.2.0
// src/preprocess.ts and src/diagram-api/comments.ts), and numbers lines in
// what remains; this maps its number back to the analyst's text. Directives
// and front matter, which Mermaid also takes out, are refused before parsing.

const commentLine = /^\s*%%(?!{)[^\n]+\n?/gm;

export function diagramErrorLine(text: string, error: unknown): number | null {
  const message = error instanceof Error ? error.message : "";
  const reported = /\bon line (\d+)\b/.exec(message)?.[1];
  if (reported === undefined) return null;
  const parsedLine = Number(reported);
  const normalized = text.replace(/\r\n?/g, "\n");
  // Offsets in the normalized text of the characters Mermaid parses.
  const kept: number[] = [];
  let from = 0;
  for (const comment of normalized.matchAll(commentLine)) {
    for (let offset = from; offset < comment.index; offset += 1)
      kept.push(offset);
    from = comment.index + comment[0].length;
  }
  for (let offset = from; offset < normalized.length; offset += 1)
    kept.push(offset);
  let start = 0;
  while (start < kept.length && /\s/.test(normalized[kept[start] ?? 0] ?? ""))
    start += 1;
  const lineAt = (offset: number) =>
    normalized.slice(0, offset).split("\n").length;
  let line = 1;
  for (let index = start; index < kept.length; index += 1) {
    const offset = kept[index] ?? 0;
    if (line === parsedLine) return lineAt(offset);
    if (normalized[offset] === "\n") line += 1;
  }
  // Mermaid parses the text with a line end added, so an error at its end
  // names the line after the last; that is the text's last line.
  const last = kept.at(-1);
  return parsedLine >= line && last !== undefined ? lineAt(last) : null;
}
