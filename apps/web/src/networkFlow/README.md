# networkFlow/

[Source overview / parent](../README.md)

Network Analysis extension presentation, analytical tables, imports, graph exploration, and retained operations.

Network Flow is an extension feature, not a Base Profile workbook surface or
a `view_schema` owner. Workbook integration uses the
[feature entry points](../workbook/features/README.md): lazy
[NetworkFlowFeature.tsx](../workbook/features/NetworkFlowFeature.tsx) presentation
and [NetworkFlowOperations.ts](../workbook/features/NetworkFlowOperations.ts)
for persistent operation ownership.

The workspace requires a `workAreaFrame` supplied by Workbook composition. It
has no local host fallback and does not construct a query-navigation runtime.
Recovery uses the shell auxiliary dock and keeps operation state in its owner.

The status strip also comes from Workbook composition, complete: the workspace
calls `statusStrip` with its own status as typed items (the table count and
graph state as states, a finished table operation as a confirmation, an error)
and places the result as its last row. It passes no markup: the strip joins
the items, announces them and ends a confirmation on its clock, and the
workspace clears the notice when the strip says its time is up. It builds no
strip of its own, because the More views menu opens upward out of the strip
and a container that scrolls or clips would hide it.

Everything above the strip is the workspace body, a subgrid over the
workspace's own rows. What floats over the workspace is placed in the body, so
it ends where the strip starts. The filter editor is placed from its summary
there: under it when it fits, otherwise on the side with more room, scrolling
inside.

Extension availability comes from [extensions](../extensions/README.md);
the shared [collaboration session](../collaboration/README.md) owns the socket.
Measurement fixtures live in [measurement](../measurement/README.md).

## Graph exploration

| File | Responsibility |
| --- | --- |
| [explorationContinuity.test.tsx](explorationContinuity.test.tsx) | Tests exploration selection retention, hidden-read pausing, and stale contributor rejection. |
| [explorationDrawing.test.tsx](explorationDrawing.test.tsx) | Tests the panel's two presentations: which shows first, the kept choice and positions, the `Fit` command, the cases with no drawing, and selection from the drawing. |
| [explorationFocus.test.tsx](explorationFocus.test.tsx) | Tests safe focus withdrawal on graph removal and superseded semantic focus intents. |
| [explorationTestSupport.ts](explorationTestSupport.ts) | Deterministic graph exploration fixture for continuity and focus tests. |
| [networkFlowExplorationNavigation.node.test.ts](networkFlowExplorationNavigation.node.test.ts) | Tests bucket transitions, off-page selection, and semantic reveal/close focus planning. |
| [networkFlowExplorationNavigation.ts](networkFlowExplorationNavigation.ts) | Pure rules by which a graph result is navigated: its buckets, its vertex and edge pages, the selection, focus plans and notices, over one result's objects. Unsaved exploration and the saved result viewer both follow them. |
| [NetworkFlowExplorationLists.tsx](NetworkFlowExplorationLists.tsx) | The Lists presentation: the vertex and edge tables of one object set, with their paging. |
| [NetworkFlowExplorationPanel.tsx](NetworkFlowExplorationPanel.tsx) | Graph exploration presentation: the Drawing and Lists tabs over its lists, semantic selection, a line's edges, and contributor pages. It names a refused graph's reason and offers to send the query again only where that can help. |
| [NetworkFlowGraphLineEdges.tsx](NetworkFlowGraphLineEdges.tsx) | The edges of a line that stands for several, each with its Select control. The exploration panel and the saved result viewer show it in their drawers. |
| [networkFlowGraphObjects.ts](networkFlowGraphObjects.ts) | Pure reading of one graph result: its vertices and edges with their selectors and labels, the objects of each bucket, and the object a selection names. The exploration panel and the saved result viewer both read a result through it. |

The Drawing presentation (NF-REQ-054h, Design §13.1) is the
`graphDrawing/` folder, the only place that imports the drawing and layout
packages. It has two hosts, the exploration panel and the saved result
viewer, and a host loads the drawing's surface when a drawing is first
shown.

| File | Responsibility |
| --- | --- |
| [graphDrawing/forceAtlas2Iterate.d.ts](graphDrawing/forceAtlas2Iterate.d.ts) | Types for the layout package's iteration function, which it publishes without them. |
| [graphDrawing/graphDrawingArrangement.node.test.ts](graphDrawing/graphDrawingArrangement.node.test.ts) | Tests that a layout is repeatable, equals the package's own function, uses no random source, and places unjoined vertices. |
| [graphDrawing/graphDrawingArrangement.ts](graphDrawing/graphDrawingArrangement.ts) | Pure layout input and output: the joined pairs of a whole result, start positions from order, and positions for every vertex. |
| [graphDrawing/graphDrawingEmphasis.ts](graphDrawing/graphDrawingEmphasis.ts) | Pure selection emphasis: the selected mark of an object set and the marks joined to it. |
| [graphDrawing/graphDrawingLabels.ts](graphDrawing/graphDrawingLabels.ts) | Pure label choice: the order vertices are offered a label in, a label's box, and which labels are drawn without covering one another. |
| [graphDrawing/graphDrawingLayout.ts](graphDrawing/graphDrawingLayout.ts) | Starts the layout worker for one arrangement and ends it on completion, failure or stop. |
| [graphDrawing/graphDrawingLayout.worker.ts](graphDrawing/graphDrawingLayout.worker.ts) | Module worker that runs the layout steps off the page's thread. |
| [graphDrawing/graphDrawingLayoutSteps.ts](graphDrawing/graphDrawingLayoutSteps.ts) | The layout's settings by size and its fixed run of iterations over matrices it builds itself. |
| [graphDrawing/graphDrawingLineShapes.ts](graphDrawing/graphDrawingLineShapes.ts) | The two line shapes the library does not draw as Design has them: an arrowhead with its own hit area, and a loop with its reach and its place at its vertex. |
| [graphDrawing/graphDrawingMarks.node.test.ts](graphDrawing/graphDrawingMarks.node.test.ts) | Tests sizes by count, the row of sizes for a large drawing, selection emphasis, label choice, and that the library is given token colors alone for every state of a mark. |
| [graphDrawing/graphDrawingModel.node.test.ts](graphDrawing/graphDrawingModel.node.test.ts) | Tests the grouping of edges into lines, a line's row count, line labels, and the drawing's bound. |
| [graphDrawing/graphDrawingModel.ts](graphDrawing/graphDrawingModel.ts) | Pure drawing model of one object set: its vertices, its lines with the edges and the row count each stands for, and the bound. |
| [graphDrawing/GraphDrawingPending.tsx](graphDrawing/GraphDrawingPending.tsx) | The marker shown while positions are computed. |
| [graphDrawing/graphDrawingPointer.ts](graphDrawing/graphDrawingPointer.ts) | How far beyond its edge a mark answers the pointer, where the library's pointer layer lies so that the pixel under the pointer is the one that answers, and which vertex answers where several could: the uppermost circle under the pointer, else the nearest edge (Design §13.1). |
| [graphDrawing/GraphPresentations.tsx](graphDrawing/GraphPresentations.tsx) | What both hosts share of the two presentations: the Drawing and Lists tabs, which shows first, the cases with no drawing, what a press on a mark selects, what a drawer says of its selection and where that is when it is not shown, the polite announcements, the steps through a temporal result's buckets, and the `Fit` command, which each host places beside the tabs. |
| [graphDrawing/graphDrawingScale.ts](graphDrawing/graphDrawingScale.ts) | Pure sizes of one accepted result: the row of Design's table it takes, its greatest counts, and a vertex's diameter and a line's width from a count. |
| [graphDrawing/graphDrawingSession.ts](graphDrawing/graphDrawingSession.ts) | Session memory for the Graph panel's one chosen presentation and for the positions of each host's result, discarded when that result is replaced. |
| [graphDrawing/graphDrawingStyles.ts](graphDrawing/graphDrawingStyles.ts) | What the library draws a vertex and a line as in each state: size, token color, layer, arrowhead, label and ring. Imports the library's types only. |
| [graphDrawing/graphDrawingSupport.ts](graphDrawing/graphDrawingSupport.ts) | Whether this browser gives the graphics context a drawing needs. |
| [graphDrawing/GraphDrawingSurface.tsx](graphDrawing/GraphDrawingSurface.tsx) | The drawing itself: one canvas of marks at the result's positions, the selected, joined and pointed-at marks, the labels that fit the view, pointer and keyboard view movement, and context loss. It is the drawing's region alone, and hands its host the commands that center the selection and fit the view. |

## Indicator linking

| File | Responsibility |
| --- | --- |
| [IndicatorLinkDialog.tsx](IndicatorLinkDialog.tsx) | Indicator-link review dialog and retained-operation recovery presentation. |
| [IndicatorLinkTargetDiscovery.ts](IndicatorLinkTargetDiscovery.ts) | Paged compatible Indicator discovery with authority-bound snapshots and stale-read fencing. |
| [NetworkFlowIndicatorLinkController.ts](NetworkFlowIndicatorLinkController.ts) | Indicator-link draft, reviewed write, settlement, and recovery ownership. |
| [networkFlowIndicatorLinkModel.node.test.ts](networkFlowIndicatorLinkModel.node.test.ts) | Tests for semantic IP-cell/range selection, row-ref construction, and link-admission limits. |
| [networkFlowIndicatorLinkModel.ts](networkFlowIndicatorLinkModel.ts) | Semantic grid-selection validation and immutable row-selector construction for indicator links. |
| [networkFlowIndicatorLinkOperation.test.ts](networkFlowIndicatorLinkOperation.test.ts) | Tests Indicator target discovery, stale-read fencing, and captured link-operation recovery. |
| [networkFlowIndicatorLinkOperation.ts](networkFlowIndicatorLinkOperation.ts) | Indicator-link authority, immutable candidates and attempts, admission, and failure models. |
| [useNetworkFlowIndicatorLinkController.ts](useNetworkFlowIndicatorLinkController.ts) | React subscription and selection-context binding for the retained Indicator-link controller. |
| [useNetworkFlowIndicatorLinkOwner.ts](useNetworkFlowIndicatorLinkOwner.ts) | React lifetime binding for Indicator-link operation ownership and target discovery. |

## Workspace and collaboration

| File | Responsibility |
| --- | --- |
| [NetworkAnalysisWorkspace.test.tsx](NetworkAnalysisWorkspace.test.tsx) | Network Analysis workspace behavior tests. |
| [NetworkAnalysisWorkspace.tsx](NetworkAnalysisWorkspace.tsx) | Network Analysis presentation/composition facade over feature-specific controllers. Its table tabs, its three views (`Network Analysis views`) and the graph's two surfaces (`Graph workspace mode`) are tablists that select as the arrows move; the work area and the graph's surface are their named panels. Above the work area it has one row for its name, its table tabs and the commands on the active table, one for the views and, but for the Graph view, the table's import facts, and the view's query band. The commands take a second line where the first cannot hold them beside every table's tab, and the import facts likewise. The graph's two surfaces have no bar of their own: their tablist leads the query band's first row. The Graph view fills the work area, which does not scroll (Design §13.1). |
| [networkFlowBoundaryPolicy.node.test.ts](networkFlowBoundaryPolicy.node.test.ts) | Static enforcement for controller composition, generated-decoder ownership, and browser projection-input exclusion. |
| [networkFlowClient.test.ts](networkFlowClient.test.ts) | Tests for extension route admission, cancellation, CSRF, and generated response decoding at the client boundary. |
| [networkFlowClient.ts](networkFlowClient.ts) | Decoded Network Flow feature operations over the profile-and-route-scoped owner-neutral browser transport. |
| [networkFlowCollaborationInterpreter.node.test.ts](networkFlowCollaborationInterpreter.node.test.ts) | Network Flow collaboration event admission tests. |
| [networkFlowCollaborationInterpreter.ts](networkFlowCollaborationInterpreter.ts) | Feature-local interpreter for decoded Network Flow extension invalidation/removal events. |
| [networkFlowController.node.test.ts](networkFlowController.node.test.ts) | Network Flow controller lifecycle tests. |
| [networkFlowController.ts](networkFlowController.ts) | Pure Network Flow table selection and refresh/removal state reducer. |
| [networkFlowErrors.node.test.ts](networkFlowErrors.node.test.ts) | Tests that a failure keeps its typed code, reason and limit and takes its words from them, and lifecycle/access-loss classification. |
| [networkFlowErrors.ts](networkFlowErrors.ts) | The one typed failure of a Network Flow request (`NetworkFlowRequestError`), whether the server answered it or the browser found it, and the authorization-loss classification shared by query controllers. |
| [networkFlowFailureWords.node.test.ts](networkFlowFailureWords.node.test.ts) | Tests that every route code and reason has words of its own that show no code, reason token, limit key or server text, that a refused limit is named with its value and a way under it, and the words of a failed saved graph build. |
| [networkFlowFailureWords.ts](networkFlowFailureWords.ts) | What the page says of each failure: one table from typed code and reason to a sentence (`brief`) and what to do about it (`way`). A route code without words does not compile. |
| [NetworkFlowViewTabs.test.tsx](NetworkFlowViewTabs.test.tsx) | Tests by how much a strip scrolls to show its chosen tab whole between its paddings, that nothing else scrolls and no focus moves, and that the strip otherwise stays where it was scrolled to. |
| [NetworkFlowViewTabs.tsx](NetworkFlowViewTabs.tsx) | The tab list of the workspace: its tables, its views, the Graph view's surfaces and a graph's presentations. One tab stop, arrows that select, and, in a strip that scrolls, the chosen tab kept whole in view, with the room of its focus ring, by scrolling the strip alone (Design §13.1). |
| [networkFlowWorkspaceStatus.ts](networkFlowWorkspaceStatus.ts) | Derives Network Analysis workspace status from operation and query state. |
| [useNetworkFlowCollaborationController.ts](useNetworkFlowCollaborationController.ts) | Owner invalidation/removal effects over the shared collaboration session. A removal gets no message here: the table controller's notice states it. |

## Seeded entry

A Core record-context entry, such as Open in Network Analysis on an IP
Indicator, opens this workspace with a field-value seed. The seed arrives
through the shell's in-memory
[seed hand-off](../workbook/navigation/WorkbookWorkspaceSeedHandOff.ts), never
through the URL, history, storage or navigation intent. The workspace takes it
once on mount, admits it against its declared entry targets, and applies one
removable filter. Removing the filter returns the unseeded view.

| File | Responsibility |
| --- | --- |
| [networkAnalysisSeedOffer.ts](networkAnalysisSeedOffer.ts) | Seed and port types, and the entry targets this workspace implements with their filter field, operator and outcome. |
| [networkAnalysisSeededQuery.node.test.ts](networkAnalysisSeededQuery.node.test.ts) | Tests declared entry targets, seed admission and rejection, table scopes within and above the selected-table limit, and the seeded rows request. |
| [networkAnalysisSeededQuery.ts](networkAnalysisSeededQuery.ts) | Admits a seed into one filter and working query, and splits active tables into scopes in workspace order. |
| [useNetworkFlowSeededRowsController.ts](useNetworkFlowSeededRowsController.ts) | Seeded `nf.rows.query` results: one all-tables scope within the limit, otherwise consecutive selected-table scopes, with further scopes and pages only on explicit action. |

## Grid and control presentation

| File | Responsibility |
| --- | --- |
| [NetworkFlowControls.test.tsx](NetworkFlowControls.test.tsx) | Tests field and invalid input semantics, that the chrome's stylesheet paints no field of its own, and the scoped chrome rules, including the rules that close the query controls by size and, for the Graph view, at every size, and that one rule places every popover. |
| [NetworkFlowControls.tsx](NetworkFlowControls.tsx) | Network Flow's field frame (`NetworkFlowField`), action group and chrome stylesheet. Buttons, tabs, list entries, fields and choices are the shared control layer's; this file holds only their layout inside the chrome. It also names the workspace body's placed rows (`networkFlowWorkspaceRows`) and holds the one rule that closes the query controls to their first row below narrow width or base height (Design §13.1), where the opened fields take the work area's row and none of its block size. The same rule closes the Graph view's band at every size. The one placement of every popover is here too. |
| [NetworkFlowPopover.test.tsx](NetworkFlowPopover.test.tsx) | Tests that a popover takes focus when it opens, closes alone on Escape and gives focus back to its control, closes when a press or focus goes elsewhere, and leaves an Escape that was already used. |
| [NetworkFlowPopover.tsx](NetworkFlowPopover.tsx) | The one part for a list or an editor that a control opens over the view (Design §12.6 and §13.1): applied filters, applied diagnostic filters, advanced field filters and column choices. It is a `details` element whose summary is the control. The chrome's stylesheet places its surface from that control, in the nearest positioned box. |
| [networkFlowPresentation.node.test.ts](networkFlowPresentation.node.test.ts) | Tests for extension grid metadata, row identities, formatting, diagnostic localization, grouping, and projection reuse. |
| [networkFlowPresentation.tsx](networkFlowPresentation.tsx) | Extension-owned grid metadata, semantic row projections, value formatting, diagnostic localization, and column compilation. |
| [NetworkFlowSemanticGrid.test.tsx](NetworkFlowSemanticGrid.test.tsx) | Semantic-grid accessibility tests for the `Row` gutter header named `Source row`, the read-only description with no state drawn over the rows, focus recovery and keyboard column reordering announcements. |
| [NetworkFlowSemanticGrid.tsx](NetworkFlowSemanticGrid.tsx) | The accepted-row, rejected-row, contributor and seeded-result grids: one frame (`NetworkFlowGridFrame`: toolbar, viewport, grid) and one declaration per grid schema (name, read-only description, gutter, viewport ID). The accepted and rejected grids add selection, focus recovery and inspector presentation; the toolbar takes a view's own commands before the layout controls. |
| [useNetworkFlowGridLayout.test.tsx](useNetworkFlowGridLayout.test.tsx) | Tests for Network Flow session layout mutation, reset, and remount persistence. |
| [useNetworkFlowGridLayout.ts](useNetworkFlowGridLayout.ts) | Session-lifetime Network Flow column visibility, order, width, and reset state. |
| [useNetworkFlowModalFocus.ts](useNetworkFlowModalFocus.ts) | Saved-graph modal focus, Escape and return, coordinated with shell recovery; targets are refs and the shell's focus landmarks. |

## Import and mapping

| File | Responsibility |
| --- | --- |
| [networkFlowImportAdmission.node.test.ts](networkFlowImportAdmission.node.test.ts) | Tests analytical claim revalidation after shared queue admission and before upload dispatch. |
| [NetworkFlowImportController.node.test.ts](NetworkFlowImportController.node.test.ts) | Tests single upload admission, preview/approval separation, and stale preview rejection. |
| [NetworkFlowImportController.ts](NetworkFlowImportController.ts) | Network Flow import workflow owner for captured attempts, preview, approval, apply, and recovery. |
| [networkFlowImportModel.node.test.ts](networkFlowImportModel.node.test.ts) | Ordinal identity, registry suggestion, policy-accounting, and timestamp candidate tests. |
| [networkFlowImportModel.ts](networkFlowImportModel.ts) | Generated-registry mapping suggestions and candidate construction for discovered source ordinals. |
| [networkFlowImportState.ts](networkFlowImportState.ts) | Network Flow import stages, captured attempts, jobs, previews, approvals, and handoff state. |
| [NetworkFlowImportSurface.tsx](NetworkFlowImportSurface.tsx) | Network Flow import stage controls and retained-operation recovery presentation. |
| [NetworkFlowMappingPanel.tsx](NetworkFlowMappingPanel.tsx) | Owner-controlled ordinal mapping, preview and approval inside the shell recovery panel. |
| [useNetworkFlowImportController.ts](useNetworkFlowImportController.ts) | React presentation binding for the persistent Network Flow import workflow owner. |

## Queries and paging

| File | Responsibility |
| --- | --- |
| [networkFlowPageRecovery.test.tsx](networkFlowPageRecovery.test.tsx) | Tests contributor replacement fencing and consistent accepted/rejected-row page recovery. |
| [networkFlowQueryAuthoring.node.test.ts](networkFlowQueryAuthoring.node.test.ts) | Tests exact query predicate round trips, unsigned integer bounds, and scalar validation. |
| [NetworkFlowQueryControls.test.tsx](NetworkFlowQueryControls.test.tsx) | Tests unchanged Apply preserves protocol lists and complete counter predicates, that the `Query controls` command opens the fields and takes focus back on an accepted Apply and on Escape, and that the Graph view's band is closed at every size, names the applied graph query, and is entered closed, and that a failed query's reason stands below the row and claims an earlier query only where one applies. |
| [NetworkFlowQueryControls.tsx](NetworkFlowQueryControls.tsx) | Accepted-row and rejected-row filter, sort, time-window, and reset controls, each in one query band (`NetworkFlowQueryBand`): a first row that names the applied query, then the fields. Both forms of the band have the same content; the chrome's rules decide whether the fields are closed behind the row's `Query controls` command. The Graph view's band is closed at every size: the view's own tablist leads its first row, which names the applied graph scope and aggregation, and for saved graphs, which have queries of their own, the band is that tablist alone. A failed query's reason, with what still applies after it, stands below the row, so the row stays one line. |
| [networkFlowQueryModel.node.test.ts](networkFlowQueryModel.node.test.ts) | Tests for exact initial and continuation queries plus owner-identity reconciliation. |
| [networkFlowQueryModel.ts](networkFlowQueryModel.ts) | Accepted/rejected query request compilation, the aggregation the Graph view asks for (no example row references), continuation construction, and owner-identity result reconciliation. |
| [NetworkFlowQueryPagination.test.tsx](NetworkFlowQueryPagination.test.tsx) | Tests committed-page feedback and distinct destination, refresh, and recovery actions. |
| [NetworkFlowQueryPagination.tsx](NetworkFlowQueryPagination.tsx) | Paging controls and feedback that distinguish committed results from pending or failed destinations. |
| [networkFlowQueryValues.ts](networkFlowQueryValues.ts) | Strict query scalar, timestamp, and IP parsing with exact scalar comparison. |
| [useNetworkFlowGraphController.ts](useNetworkFlowGraphController.ts) | Graph and contributor query state, cancellation, selection, and stale-result rejection. It holds the last accepted graph and gives it back when a later query fails, as long as its authority and its source tables stand. |
| [useNetworkFlowPagedQuery.test.tsx](useNetworkFlowPagedQuery.test.tsx) | Tests for cursor history, invalid-cursor recovery, request cancellation, and late-response rejection. |
| [useNetworkFlowPagedQuery.ts](useNetworkFlowPagedQuery.ts) | Abortable cursor paging, previous/next history, invalid-cursor recovery, and protected-state clearing hook. |
| [useNetworkFlowQueryAuthoring.test.ts](useNetworkFlowQueryAuthoring.test.ts) | Tests captured query attempts, stale outcomes, rejection attribution without draft loss, and that a refused query leaves the one answered before it applied. |
| [useNetworkFlowQueryAuthoring.ts](useNetworkFlowQueryAuthoring.ts) | Binds query drafts, captured Apply attempts, accepted settings, and field feedback to React. |
| [useNetworkFlowRejectedRowsController.ts](useNetworkFlowRejectedRowsController.ts) | Rejected-row query state and cancellation controller. |
| [useNetworkFlowRowsController.ts](useNetworkFlowRowsController.ts) | Accepted table-row query state and cancellation controller. |

## Saved graphs

| File | Responsibility |
| --- | --- |
| [NetworkFlowSavedGraphPanel.tsx](NetworkFlowSavedGraphPanel.tsx) | Saved graph catalog, declaration editing, action review, and the result viewer: the Drawing and Lists tabs over its lists, selection from either, a line's edges, and contributor pages. The list of saved graphs with what their operations report, the result and the contributor drawer are three parts side by side that fill the work area; each scrolls inside itself (Design §13.1). The result's state is one line beside its name, so a build that begins or ends over a shown result changes no box below it. A build whose updates are paused adds the one row that does, a compact one with its command on the sentence's line where that fits. |
| [SavedGraphController.node.test.ts](SavedGraphController.node.test.ts) | Tests saved graph operation capture, duplicate admission, and bounded observation scheduling. |
| [SavedGraphController.ts](SavedGraphController.ts) | Saved graph catalog and captured lifecycle operations with job observation and explicit recovery. |
| [savedGraphDrawing.test.tsx](savedGraphDrawing.test.tsx) | Tests the saved result viewer's two presentations: which shows first, selection from the drawing and the lists alike, a line's edges, focus return, a selection's end with its bucket, its temporal context, its reveal on a list page, the bound, the kept choice and positions, the `Fit` command, and the order of the viewer's three parts. |
| [savedGraphObservation.node.test.ts](savedGraphObservation.node.test.ts) | Tests serial bounded job observation, scoped terminal references, and interrupted reads. |
| [savedGraphObservation.ts](savedGraphObservation.ts) | Validates saved graph job targets and performs bounded serial job observation. |
| [savedGraphOperation.ts](savedGraphOperation.ts) | Saved graph authority, intent, immutable attempts, and receipt correlation. |
| [savedGraphReadFailure.ts](savedGraphReadFailure.ts) | Classifies saved graph read failures by affected surface and recovery disposition. |
| [SavedGraphRecovery.node.test.ts](SavedGraphRecovery.node.test.ts) | Tests saved graph retirement during reads and definite cancellation before write dispatch. |
| [SavedGraphResultNavigation.node.test.ts](SavedGraphResultNavigation.node.test.ts) | Tests exact result continuity across rename, refresh, failed reads, and removed bindings, and that a selection ends with its bucket. |
| [SavedGraphResultNavigation.ts](SavedGraphResultNavigation.ts) | Reads a saved graph's result and the contributors of its selection, and retains both across refresh. It navigates the result by the rules of [networkFlowExplorationNavigation.ts](networkFlowExplorationNavigation.ts). |
| [savedGraphTestSupport.ts](savedGraphTestSupport.ts) | Saved graph authorities, resources, receipts, deferred reads, bindings, and result fixtures. |
| [savedGraphTransport.node.test.ts](savedGraphTransport.node.test.ts) | Tests exact saved graph replay, scoped job receipts, and malformed acknowledgement handling. |
| [useNetworkFlowSavedGraphController.ts](useNetworkFlowSavedGraphController.ts) | Workspace binding for saved graph discovery, selection, actions, and results. |
| [useNetworkFlowSavedGraphOwner.ts](useNetworkFlowSavedGraphOwner.ts) | React lifetime binding for persistent saved graph operation ownership. |

## Table lifecycle

| File | Responsibility |
| --- | --- |
| [NetworkFlowTableController.node.test.ts](NetworkFlowTableController.node.test.ts) | Tests table-operation role admission, duplicate suppression, captured bytes, and dispatch fencing. |
| [NetworkFlowTableController.ts](NetworkFlowTableController.ts) | Analytical table lifecycle draft, mutation, acknowledgement, and recovery ownership. States a removal once, in its notice, whichever path found it: by name for one listed table, by count for several. |
| [NetworkFlowTableLifecycle.tsx](NetworkFlowTableLifecycle.tsx) | Analytical table lifecycle controls, review surfaces, and operation recovery. |
| [networkFlowTableOperation.ts](networkFlowTableOperation.ts) | Table action authority, display-name validation, captured requests, and operation outcomes. |
| [tableConsumerContinuity.test.tsx](tableConsumerContinuity.test.tsx) | Tests graph continuity through table rename/removal and fresh source selection on recompute. |
| [tableLifecycleTestSupport.ts](tableLifecycleTestSupport.ts) | Analytical table resources and actor/incident authority fixtures for lifecycle tests. |
| [useNetworkFlowTableController.ts](useNetworkFlowTableController.ts) | Table discovery, active selection, load state, and access-loss controller. |
| [useNetworkFlowTableOwner.ts](useNetworkFlowTableOwner.ts) | React lifetime binding for analytical table lifecycle operations. |

## Shell recovery contributions

Import, table lifecycle and Indicator linking publish safe metadata through the
shared recovery boundary. Their existing controllers retain authorization,
captured requests, receipts and action eligibility. Import recovery sequence,
table dialog identity and Indicator-link work identity stay stable through their
captured attempts. `networkFlowTableRecoveryItems.ts` and
`networkFlowIndicatorRecoveryItems.ts` project those owner snapshots; the Workbook
imports extension contributions through its existing `NetworkFlowOperations`
facade. Saved-graph recovery remains local; its dialogs detach shell recovery.
Background grid refresh restores focus only while that grid owns focus.

Recovery detaches the graph contributor drawer without clearing the selected
endpoint or invalidating a newly opened Indicator link draft. Explicit graph
selection reattaches its drawer and closes recovery through the common boundary.
