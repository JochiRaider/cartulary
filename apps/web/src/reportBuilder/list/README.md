# reportBuilder/list/

[Report builder / parent](../README.md)

The deck list (Design §13.2) preserves server order across `Show more`
pages. Each row shows the title and last change. Active decks precede
retired decks, including when a page contains only retired decks.
Every reader can Open. Editors and higher incident roles can Create and
can Rename, Copy or Retire an active deck. A row marked Retired offers
only Open. The deck remains readable, with Present and Past exports.

Create offers an empty deck, a starter deck or a single starter slide
and opens the new deck. Rename edits the title in its row with a save
that names only the title (Table 6-C). Copy reads the deck and creates
a new one from its document. Retire asks in a
destructive-confirmation dialog (§12.8). On `composition_draft_version_conflict`
a rename reads the deck and tries once more on its current version, and a
retire shows that the deck changed and waits for a second confirmation. A
request whose answer was lost goes again unchanged, with the same
`client_txn_id`, so a retry cannot make a second deck. The list is read again
once announced deck changes pause, keeping the rows shown until the new page
arrives and saying it is refreshing only when a read takes more than a moment;
lost access clears them at once. After a copy, focus moves to the copy's Open.

## Files

| File | Responsibility |
| --- | --- |
| [DeckList.tsx](DeckList.tsx) | The list: loading, unavailable, no-permission and empty states, paging, reading again on deck changes, the four actions and focus after each. |
| [DeckRow.tsx](DeckRow.tsx) | One row: title and last change, its actions, and the in-row rename editor. |
| [DeckDialogs.tsx](DeckDialogs.tsx) | The Create dialog with its starting points and its request, and the Retire confirmation; Escape cancels and Tab stays inside. |
| [deckListRequests.ts](deckListRequests.ts) | Answers to deck requests by outcome, replay of requests whose answer was lost, starting documents, copy titles and list paging. |
| [deckListStyles.ts](deckListStyles.ts) | The list's and dialogs' rules under the builder's root class, from design tokens. |

## Tests

| File | Responsibility |
| --- | --- |
| [DeckList.test.tsx](DeckList.test.tsx) | Rows and paging, controls by role, create from each starting point and its replay, rename and its conflict, copy, retire and its conflict with focus after it, refused changes, empty, loading, unavailable and no-permission states, and reading again on a deck change. |
