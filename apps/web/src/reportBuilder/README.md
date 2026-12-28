# reportBuilder/

[Source overview / parent](../README.md)

The report builder: the incident workspace where analysts lay out a deck of
slides from evidence, diagrams and text, and export it as a PDF (Report
Composition REQ-RC-141; design §13.2). Deck transport is owned by
[reportCompositionClient](../services/reportCompositionClient.ts); the slide
kit (`@cartulary/slide-kit`) owns the deck document rules and slide drawing.

| Path | Responsibility |
| --- | --- |
| [ReportBuilderWorkspace.tsx](ReportBuilderWorkspace.tsx) | The workspace's entry surface inside the incident's collaboration session. |
| [blockNames.ts](blockNames.ts) | A block's name by its kind and place, as the canvas and the conflict list say it. |
| [compare/](compare/README.md) | What differs between two texts and between two versions of a slide, and the marked text that shows it. |
| [deck/](deck/README.md) | An open deck: its controller, header band and ribbon, slide rail, canvas, drawer, conflict view and presenting. |
| [drawer/](drawer/README.md) | The drawer's screenshot picker and export panel, and the workspace's export runs. |
| [editor/](editor/README.md) | The slide canvas and the drawer's block controls. |
| [MenuButton.tsx](MenuButton.tsx) | The builder's menus: a ribbon menu button, which draws its icon before its label, and a context menu, on the shell's overlay navigation, with unavailable items reached by the arrows and announced as unavailable. |
| [list/](list/README.md) | The paged deck list shows active decks first, then read-only retired decks. It handles creation, row actions, loading, empty results, unavailability and lost access. |
| [model/](model/README.md) | Framework-free deck state: document edits, starters, undo and redo, the save scheduler and merge, tab recovery and announced changes. |
| [exportRecovery.ts](exportRecovery.ts) | Tab memory for unresolved export starts, scoped to an account, incident and deck. A remount can recover the original request without retaining the old client or slide titles. |
| [focusTargets.ts](focusTargets.ts) | Keys of the controls that take focus after a change, the attribute that carries a key, and the lookup that finds a target once it is rendered. |
| [recoveryStorage.ts](recoveryStorage.ts) | Where unsaved deck work lives in the tab's `sessionStorage`, and its removal, with the open decks that hold such work, on sign-out or a change of account, and whether closing the tab would lose any, without loading the builder. |
| [view/](view/README.md) | Live slide drawing in the browser: the slide view on the slide kit, the sandboxed diagram frame with deck SVG admission, and evidence images through Evidence's preview. |
