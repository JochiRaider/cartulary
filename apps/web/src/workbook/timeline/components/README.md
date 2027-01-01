# workbook/timeline/components/

[Parent](../README.md) · [Source overview](../../../README.md)

Timeline grid, cells, editors, inspector sections, and renderer composition.

[TimelineWorkbook.tsx](TimelineWorkbook.tsx) delegates composition and rendering.
Focused cells, editors, inspector sections, and renderer factories consume
semantic models and commands. Surface layout regions live in
[presentation](../presentation/README.md).

## Files

| File | Responsibility |
| --- | --- |
| [TimelineAttachmentFeedback.tsx](TimelineAttachmentFeedback.tsx) | Leaf subscriptions, bounded attachment disclosure, shared source-specific detail/action binding, local focus fallback and outcome announcements; operations remain in the file owner. |
| [TimelineBulkTagControl.tsx](TimelineBulkTagControl.tsx) | Observes retained raw tag authoring and owns local feedback; observes captured batch outcomes without changing selection or grid focus. |
| [TimelineCollectionCell.tsx](TimelineCollectionCell.tsx) | Focused relationship/tag summary, overflow, and collection-draft cell presentation over discriminated models. |
| [TimelineDraftRowActions.tsx](TimelineDraftRowActions.tsx) | Timeline draft-row create and evidence-attachment actions. |
| [TimelineEvidencePanel.tsx](TimelineEvidencePanel.tsx) | Timeline inspector evidence panel and evidence actions UI. |
| [TimelineHistoryPanel.tsx](TimelineHistoryPanel.tsx) | Timeline row history, rollback, delete, restore, and history action presentation. |
| [TimelineMentionActionControls.tsx](TimelineMentionActionControls.tsx) | Mention action, Entity creation, and operation-recovery feedback controls. |
| [TimelineMentionsPanel.tsx](TimelineMentionsPanel.tsx) | Timeline mention-resolution inspector panel. |
| [TimelineRowActions.tsx](TimelineRowActions.tsx) | Timeline row menu item navigation, cause-specific dismissal, and measured viewport clamping. Admission and semantic restoration stay in the Timeline hook. |
| [TimelineScalarEditor.tsx](TimelineScalarEditor.tsx) | The grid's one editor of a Timeline text field, in a committed cell and in the new row, a one-row control that holds line breaks: commit, presence, clipboard, and grid-editor lifecycle behavior. It opens with the value its cell shows and keeps that text until the first edit, while the saved value under it stands. |
| [TimelineWorkbook.tsx](TimelineWorkbook.tsx) | Public Timeline facade that retains the collaboration boundary and delegates grouped composition, presentation derivation, and stateless rendering. |
| [TimelineWorkbookGrid.tsx](TimelineWorkbookGrid.tsx) | Timeline grid renderer and file-gesture admission: semantic local row/editor identity takes precedence over the scoped active grid target, then the pure resolver captures the source. Also owns hidden contract metadata cells and grid test-ID placement. |
| [TimelineWorkbookInspector.tsx](TimelineWorkbookInspector.tsx) | Timeline inspector shell, panel tabs, disabled-state presentation, selected-row state, and inspector messages. |
| [TimelineInspectorDetails.tsx](TimelineInspectorDetails.tsx) | Saved Timeline values and one explicit ordinary editor, using retained inspector drafts and PATCH contributions with source normalization and accepted-row effects. |
| [TimelineWorkbookInspectorSections.tsx](TimelineWorkbookInspectorSections.tsx) | Timeline inspector section factories for field editors, relationships, evidence attach, related-row creation, and row history. |
| [TimelineWorkbookNotices.tsx](TimelineWorkbookNotices.tsx) | Retained auto-resolution disclosure list and local actions in a bounded region at the block end of the work area, which takes its space from the grid's lower edge and moves no row. |
| [TimelineWorkbookRenderers.tsx](TimelineWorkbookRenderers.tsx) | Stable private facade composing scalar, collection, and column renderer owners. |
| [TimelineWorkbookRendererTypes.ts](TimelineWorkbookRendererTypes.ts) | Private renderer command and output types shared by the Timeline renderer workstreams. |
| [TimelineWorkbookStyles.ts](TimelineWorkbookStyles.ts) | Timeline-specific style constants shared by Timeline workbook components. |
| [useTimelineCollectionRenderer.tsx](useTimelineCollectionRenderer.tsx) | Narrow renderer factory that binds Timeline collection commands to the focused collection-cell component. |
| [useTimelineColumnAssembly.tsx](useTimelineColumnAssembly.tsx) | Timeline contract column ordering, widths, editors, clipboard values, and evidence/read-only cell assembly. |
| [useTimelineScalarRenderers.tsx](useTimelineScalarRenderers.tsx) | Timeline scalar grid controls, read cells, presence, and conflict markers. |

## Tests

| File | Responsibility |
| --- | --- |
| [TimelineAttachmentFeedback.test.tsx](TimelineAttachmentFeedback.test.tsx) | Collapsed completion, original-source commands, focus fallback, distinct announcements and leaf-only render propagation. |
| [TimelineCollectionCell.test.tsx](TimelineCollectionCell.test.tsx) | Tests hidden collection-item inspection without editing or committing pending text. |
| [TimelineInspectorDetails.test.tsx](TimelineInspectorDetails.test.tsx) | Tests production explicit submission, retained drafts, saved/unsaved separation and acknowledged read-only recovery. |
| [TimelineEvidencePanel.test.tsx](TimelineEvidencePanel.test.tsx) | Tests for Timeline evidence panel behavior. |
| [TimelineScalarEditor.test.tsx](TimelineScalarEditor.test.tsx) | Characterizes controlled scalar drafts, read-only behavior, presence publication, and commit lifecycle. |

Timeline enables Grid Adapter's optional cyclic range entry. The Adapter owns
semantic traversal, range retention, F2 activation and admission-gated departure.
Timeline retains field authorization and mutation ownership. Managed scalar
focus publishes its semantic anchor and presence without selecting Inspector
context; stationary pointer inspection remains explicit. All ten Timeline text
fields share one string contract, which stores line endings exactly, so they
share one editor: a one-row textarea, in committed cells and in the new row. A
single-line input drops every line break of the value it is given. Alt+Enter
enters a line break and composition remains local text input in that editor;
Shift+Enter commits and moves up, from the new row to the last row.
