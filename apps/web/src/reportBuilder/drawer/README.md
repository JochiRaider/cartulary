# reportBuilder/drawer/

[Report builder / parent](../README.md)

Three of the drawer's contents (design §13.2): the Incident panel, the
screenshot picker and the export panel. The open deck's shell hosts them in
its drawer, with the heading, the close button and Escape.

The Incident panel finds the incident's events, hosts, accounts, findings,
notes and screenshots, one kind at a time, through the workbook query's text
and record-ID predicates. A result is dragged onto the canvas or inserted
from its Insert menu. In the Events view the analyst also selects up to 50
events, across searches, and drafts a map of them on a new slide: the hosts
and accounts the events name as boxes, each event as a numbered line or
circle, and a numbered key beside it (Report Composition REQ-RC-143).

The picker lists the incident's evidence through the Evidence view and
Evidence's preview metadata, and reads each small preview through the same
checked Evidence preview read as the slide view, only once its item scrolls
into view. The export panel follows a deck's export Job through the
workspace's export runs, so an export keeps going and announces its end while
the drawer shows something else.

## Files

| File | Responsibility |
| --- | --- |
| [IncidentPanel.tsx](IncidentPanel.tsx) | The kind and search, results with Insert menus and drags, the Screenshots view with the slide's events' screenshots first, and the Events view's map selection with `Select all shown` and `Draft map`. |
| [recordInsertion.ts](recordInsertion.ts) | What a record puts on a slide: its text, its one-line label and the `sources` entries naming each copied field. |
| [eventMap.ts](eventMap.ts) | A map drafted from events: map order, its box count and limits, the `Event map` slide with its key, and its counts for the announcement. |
| [ScreenshotPicker.tsx](ScreenshotPicker.tsx) | Image evidence with titles and lazy previews, Evidence's reason for ineligible items, hidden evidence of other kinds, and paging. |
| [ExportPanel.tsx](ExportPanel.tsx) | Editable decks offer page choice, start, progress and cancellation. Past exports supports Open and Download for all readers. Delete follows the current incident role (editor or higher), including on retired decks. Losing permission clears a pending confirmation. |
| [exportRuns.ts](exportRuns.ts) | One export run per deck without React: start under one transaction, follow the common Job, cancel, and the owner's failure reason by slide. |
| [drawerStyles.tsx](drawerStyles.tsx) | The picker's and panel's rules under the builder's root class, with design tokens only. |

## Tests

| File | Responsibility |
| --- | --- |
| [IncidentPanel.test.tsx](IncidentPanel.test.tsx) | Kinds and settled searches, Insert menus and drags, paging, retry and refusal, the Screenshots view, and map selection up to its limit and drafting. |
| [recordInsertion.node.test.ts](recordInsertion.node.test.ts) | Record copies, labels, sources and the slide's events. |
| [eventMap.node.test.ts](eventMap.node.test.ts) | The drafted map's boxes, lines, circles, sources and key, the same for any selection order; ordering by sort time; refusals past the limits; a key continued past a block. |
| [ScreenshotPicker.test.tsx](ScreenshotPicker.test.tsx) | Insertable and withheld items, hidden evidence, previews read only in view, paging past pages without images, and loading, failure and refusal states. |
| [ExportPanel.test.tsx](ExportPanel.test.tsx) | Past exports and rereads, start with the chosen pages, progress and Cancel, waiting for a save, failure by slide, viewers, opening a PDF from memory and deleting. |
| [exportRuns.node.test.ts](exportRuns.node.test.ts) | Start, progress and ready; failure messages by slide; lost and refused starts; cancel; Job verification; disposal. |
| [drawerTestSupport.tsx](drawerTestSupport.tsx) | A builder context of fakes, a PNG structure and an IntersectionObserver stand-in for these tests. |
