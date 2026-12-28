# reportBuilder/compare/

[Report builder / parent](../README.md)

What differs between two texts and between two versions of a slide, and the
marked text that shows it (design §13.2). The drawer's comparison of a changed
record and the conflict view's list both draw from here.

Words are what white space parts, so a host name, an address or a path is one
word; Mermaid text is compared by line. White space is never marked alone, and
marked units that follow one another form one run. Each side's runs join to
its text, character for character.

The comparison trims what both texts start and end with, marks every unit the
other text holds nowhere, and compares the rest in order through the `diff`
package. That last step is bounded by `differenceBudget` edits, because the
package's search grows with the square of the difference: past the bound the
stretch between is marked whole on both sides. With the bound a comparison at
the deck's size limits takes at most about 50 ms.

A mark is drawn in the text's own ink: struck through or underlined. Each
marked run is a group with an accessible name, so a mark is never told by its
drawing alone.

## Files

| File | Responsibility |
| --- | --- |
| [textDifference.ts](textDifference.ts) | Two texts as runs, each marked where the other text lacks it, by words or by lines. The only importer of `diff`. |
| [slideDifferences.ts](slideDifferences.ts) | What differs between two versions of a slide: the title, the notes, and each differing block in slide order, with both texts where a text block's characters or a diagram's Mermaid text differs. Layout is not listed. |
| [MarkedText.tsx](MarkedText.tsx) | A text's runs as one paragraph that keeps its line breaks, with each marked run struck through or underlined and named, or a muted line for a text that holds nothing. |

## Tests

| File | Covers |
| --- | --- |
| [textDifference.node.test.ts](textDifference.node.test.ts) | Marked words and lines, names and paths as one word, white space never marked, moved and repeated words, whole texts given back, and the budget. |
| [slideDifferences.node.test.ts](slideDifferences.node.test.ts) | The title, notes and blocks listed in slide order with their texts; blocks that differ another way or that one version holds; layout alone. |
