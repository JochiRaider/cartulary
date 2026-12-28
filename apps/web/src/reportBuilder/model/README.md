# reportBuilder/model/

[Report builder / parent](../README.md)

The builder's deck state without React (Report Composition REQ-RC-141). Every
edit is a pure function over the slide kit's `DeckDocument` that returns the
next document or a refusal the builder can show; no edit produces a document
the server would refuse. [DeckController.ts](DeckController.ts) composes the
rest behind `subscribe` and `getSnapshot`, for `useSyncExternalStore`.

Saving follows REQ-RC-141: about two seconds after the last change, one save
at a time, each naming the `draft_version` it started from with a fresh
`client_txn_id`. A save whose answer was lost goes again unchanged. On
`composition_draft_version_conflict` the controller reads the deck and merges
by slide against the version this browser last saw; a slide both sides
changed keeps the server's side in the deck and this browser's side as a
conflict until the analyst picks one. Unsaved work stays in the tab's
`sessionStorage` under `cartulary.report-builder.v1:<account>:<incident>:<deck>`
and nowhere else in the browser.

## Files

| File | Responsibility |
| --- | --- |
| [DeckController.ts](DeckController.ts) | Opens, edits, saves, merges, recovers and conceals one deck; this browser's title held for the analyst's pick when both sides renamed it; header save state; injectable client, clock, storage and IDs. |
| [deckEdits.ts](deckEdits.ts) | Slide, row, column and block edits, deck admission against the kit's checks and limits, and fresh slide and block IDs. |
| [deckMerge.ts](deckMerge.ts) | Three-way merge by slide, with slide order and deck title (a title both sides renamed differently is a clash), and picking a side of a conflicted slide. |
| [history.ts](history.ts) | Undo and redo of the last 100 changes; typing in one field joins one step, and so does a change that follows from it; steps apply by slide over later merges. |
| [recovery.ts](recovery.ts) | The tab's `sessionStorage` record of unsaved work and a title awaiting a pick, checked on read, and removal of one deck's or every builder record. |
| [remoteChange.ts](remoteChange.ts) | What an announced deck change (REQ-RC-140) asks of the controller. |
| [savePolicy.ts](savePolicy.ts) | Save answers by outcome, retry delays and the header's `Saved`, `Syncing` and `Conflict` state, which the header shows after the word `Deck`. |
| [sha256.ts](sha256.ts) | SHA-256 as the lowercase hex a deck keeps: a source's `text_sha256` and an image block's `file_sha256`. |
| [slideText.ts](slideText.ts) | What the canvas text box types and shows: typed marks read as the content a text block stores, stored content written back as text that reads to it, text that was not typed taken as its characters, and a block's characters for comparison. A deck stores no marks. |
| [starters.ts](starters.ts) | The seven starters as plain content, as a whole deck or one slide. |

## Tests

| File | Responsibility |
| --- | --- |
| [DeckController.node.test.ts](DeckController.node.test.ts) | Debounced single-flight saves, exact replay of lost saves, conflict merges and picks, the title pick, reload recovery, storage failure, announced changes, access loss and undo through the controller. |
| [deckEdits.node.test.ts](deckEdits.node.test.ts) | Every edit's result passes the kit's check; limits and invalid input are refused with a reason. |
| [deckMerge.node.test.ts](deckMerge.node.test.ts) | Merge outcomes by slide, order and title, block ID collisions, and conflict picks. |
| [deckModelTestSupport.ts](deckModelTestSupport.ts) | Deck builders, a counting ID source, a manual clock and a fake session storage for these tests. |
| [history.node.test.ts](history.node.test.ts) | History depth, typing steps with changes that follow them, and by-slide undo over other analysts' changes. |
| [recovery.node.test.ts](recovery.node.test.ts) | Record round trip, account keying, rejection of damaged records, storage failure and key removal. |
| [remoteChange.node.test.ts](remoteChange.node.test.ts) | The action for each REQ-RC-140 reason. |
| [savePolicy.node.test.ts](savePolicy.node.test.ts) | Outcome of each save answer, retry delays and save state labels. |
| [slideText.node.test.ts](slideText.node.test.ts) | Each typed form and the content it stores, markup and malformed forms kept as characters, the round trip from stored content to the box and back, and text that was not typed. |
| [starters.node.test.ts](starters.node.test.ts) | Starters pass the kit's check and take every ID from the ID source. |
