# reportBuilder/deck/

[Report builder / parent](../README.md)

An open deck (design §13.2, tracker BW-6.5 and BW-6.10). [OpenDeck.tsx](OpenDeck.tsx)
borrows the deck's `DeckController` from the incident's open decks
([openDecks.ts](../model/openDecks.ts)) for as long as it is mounted, and reads
it with `useSyncExternalStore`. Closing the view hands the controller back,
which saves the last edits without it. The view passes announced deck changes to
the controller, with a change for every deck (`*`) addressed to this one. The
open decks follow the incident's authority themselves (Core 03 REQ-03-100):
saving stops while the shell confirms access, and the deck resumes under the
confirmed role, or at once when the shell drops a report as obsolete; a role
change while the deck is shown applies at once.
The canvas and the drawer show their own refused edits; the ribbon's end
shows refusals of the deck's own actions until a change goes through.

The deck has four regions, laid out so the slide has the room: a header band,
whose second row is the ribbon of slide and canvas tools; the slide rail of
thumbnails in presentation order; the canvas, which is the slide editor with
the slide's notes, filling the rest; and a drawer on the right that holds one
thing at a time: the selected block's controls, the screenshot picker or the
export panel. The slide editor puts its tools in the ribbon through a portal,
so their state stays with the canvas. The canvas, the rail and the save state
stay usable while the drawer is open or an export runs. The selection follows the selected block when a change moves it to
another slide; when the block is on no slide, the drawer closes and focus goes
to the slide's entry in the list.

A slide changed here and in the saved deck shows both versions side by side
at the same scale, each with one action to keep it. Under them a list names
what differs: the title, the speaker notes and each differing block, with
both texts and the words, or Mermaid lines, that one version alone holds
underlined and named for it. A deck renamed here and in the saved deck shows
both titles side by side. Presenting covers the
screen from the selected slide at its first step, through the Fullscreen API
when the browser allows it and as a window-covering layer otherwise. While it
is shown it hears its keys on the document, so they work wherever focus is,
and Tab and Shift+Tab leave focus on the slide.

Escape follows the design §8.5 Report builder rows: it leaves presenting and
returns focus to Present, leaves the title editor keeping its text, and closes
the drawer, returning focus to the control that opened it or to the selected
block. Announcements are the §14.2 save-state rows, slide moves, the slides with
changed records once per opening, `Updated` and `Kept`, a drafted map's
counts, and slides while presenting.

## Files

| File | Responsibility |
| --- | --- |
| [ConflictView.tsx](ConflictView.tsx) | Both versions of a conflicted slide side by side, with Keep mine and Keep theirs, the list of what differs between them, and both titles of a deck renamed on both sides. |
| [DeckHeader.tsx](DeckHeader.tsx) | Back to decks, the title edited in place, the deck's save state, named `Deck` so it reads apart from the status strip's workbook label, with what awaits a pick, Undo, Redo and Present (announced as unavailable, never removed from the Tab order), and Export PDF or Past exports. Undo and Redo are icon buttons, named and tipped by their labels. |
| [deckNavigation.ts](deckNavigation.ts) | The slide list's entries, with slides the saved deck deleted at their place; presenting's next and previous step; the announced slide position. |
| [OpenDeck.tsx](OpenDeck.tsx) | The borrowed controller, the deck's states, the four regions and the ribbon, the drawer, focus return, keyboard undo and redo, the title pick, `Update` and `Keep mine` for changed records, Incident panel insertions with an arrow's other end picked from a menu, and announcements. |
| [openDeckStyles.tsx](openDeckStyles.tsx) | The open deck's layout, ribbon, menus, thumbnail rail and presenting layer, from design tokens. A thumbnail is a picture part, so the control layer paints it at rest and under the pointer; this sheet keeps its layout, selected and focus rules. |
| [recordChecks.ts](recordChecks.ts) | The change check when a deck opens: which records to read, by kind and at most 100 a request; which blocks' copies changed since the deck opened, with each text `Update` would change beside the text it would put; `Keep mine` and `Update` as deck edits, `Update` only where the text now has a place. |
| [Presenting.tsx](Presenting.tsx) | Full screen presenting with step and slide keys and Escape, heard on the document for as long as it is shown, Tab kept on the slide, and one announcement per slide change. |
| [SlideList.tsx](SlideList.tsx) | The slide rail: numbered thumbnails with the title for assistive technology, conflict text and the changed-record mark; reorder by drag or Control and an arrow; Up and Down between slides; the context menu and the Slide menu's items. |
| [useRecordChecks.ts](useRecordChecks.ts) | Reads the deck's copied records once as it first shows, keeps their text's digests, says when that check is done, and follows the changed blocks and slides as the deck is edited. |

## Tests

| File | Responsibility |
| --- | --- |
| [deckNavigation.node.test.ts](deckNavigation.node.test.ts) | Entry order with deleted slides, steps across slides in both directions, and the position text. |
| [ConflictView.test.tsx](ConflictView.test.tsx) | The list of what differs: its items in slide order, both texts, underlined and named runs, blocks named without marks, layout alone, and no list for a deleted slide. |
| [recordChecks.node.test.ts](recordChecks.node.test.ts) | Reads by kind in 100s, offers only blocks whose copy changed since opening, `Update` only where the text has a place, and `Keep mine`, `Update` and Undo as edits. |
| [OpenDeck.test.tsx](OpenDeck.test.tsx) | Each deck state, editor and viewer headers, rename in place, save-state labels and announcements, undo and redo, slide list actions with focus and announcements, conflicts and the title pick, the drawer and its focus return, following the selected block, screenshot insert and replace, change checks with their announcement, `Update` and `Keep mine`, drawing insertions with an arrow from the focused or dropped-on box, presenting keys and focus, announced changes, access returning, and the last edit saved when the view closes. |
