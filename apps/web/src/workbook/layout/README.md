# workbook/layout/

[Parent](../README.md) · [Source overview](../../README.md)

Workbook density, responsive layout, column geometry, surface sizing, and shared style slots.

Surface owners consume semantic layout snapshots and commands. Viewport and
column geometry belong here rather than being inferred from row counts or
repeated viewport subtraction in surface components.

## Files

| File | Responsibility |
| --- | --- |
| [useWorkbookColumnLayoutController.ts](useWorkbookColumnLayoutController.ts) | React subscription and active-schema commands for the sole working-layout owner. |
| [WorkbookColumnLayoutController.ts](WorkbookColumnLayoutController.ts) | Sole working-layout store, sparse width and semantic freeze commands, mounted measurement capabilities and cancellation across configuration replacement. |
| [useWorkbookColumnSizingBinding.ts](useWorkbookColumnSizingBinding.ts) | Supplies source defaults and the mounted neutral GridHandle sizing capability; never owns widths or vendor nodes. |
| [useWorkbookLayoutFacade.ts](useWorkbookLayoutFacade.ts) | Composition facade for effective density, responsive mode, interaction mode, column state, and surface layout commands. |
| [useWorkbookResponsiveLayout.ts](useWorkbookResponsiveLayout.ts) | Viewport subscription and semantic responsive-layout snapshot. |
| [useWorkbookMenuPlacement.ts](useWorkbookMenuPlacement.ts) | Explicit anchor and visual-viewport placement for native manual top-layer panels; preserves command-owned focus/dismissal and escapes nested scroll clipping. |
| [workbookColumnLayout.ts](workbookColumnLayout.ts) | Contract-normalized column ordering, visibility, width, semantic frozen prefix, movement, and materialization helpers. |
| [workbookDensity.ts](workbookDensity.ts) | Account density preference resolution. |
| [workbookResponsiveLayout.ts](workbookResponsiveLayout.ts) | Responsive layout classification and surface-band helpers. |
| [workbookShellStyles.ts](workbookShellStyles.ts) | Shared shell chrome, work-area, viewport-overlay, and responsive style slots. |
| [WorkbookAuxiliaryDock.tsx](WorkbookAuxiliaryDock.tsx) | One presentation attachment for Record, Work and Recovery, hosted by the shared frame; and the footer's navigation host. |
| [WorkbookSurfaceLayout.tsx](WorkbookSurfaceLayout.tsx) | Shared work-area, bounded contextual feedback above the grid, a notice band at the block end for notices that arrive while the analyst works, independently scrolling grid/inspector slots, overlay geometry, resize behavior, and focus restoration. |
| [workbookInspectorCapacity.ts](workbookInspectorCapacity.ts) | Decides from rendered boxes whether inspector section labels fit as direct buttons or fold into the Sections chooser; writes no scroll position. |
| [workbookInspectorNavigation.ts](workbookInspectorNavigation.ts) | Inspector section navigation state: current and retained section, explicit navigation, the Sections chooser, passive selection and focus transfer between presentations; observes no geometry. |
| [workbookInspectorReadingPosition.ts](workbookInspectorReadingPosition.ts) | Sole owner of an inspector body's scroll position: the body top, a placed or held target, the focused control, or the element a reader scrolled to, kept in place through later layout change and restored in the turn of a content change. While a press on an element in the body lasts, that element keeps its place first, so content that commits inside the press cannot move it from under the pointer. A held place is the one content gives the element, so a scroll inside a scrollport nested in the body is not restored against. Content that arrives inside such a scrollport above a held element is taken by that scrollport's own scroll offset, so the element stays in its view and the body does not move for it. It stands back while an attached field editor holds focus, and reveals other focused controls for their owners. |
| [WorkbookQuerySummarySlot.tsx](WorkbookQuerySummarySlot.tsx) | Presentation destination for the conditional query strip. The existing query control retains its reducer and command ownership across responsive changes. The slot is the strip's size container, so the strip appears, disappears and changes its chips in the layout that changes the window, and not one render later. |

Optional work-area event callbacks retain surface-owned menu admission; the
frame forwards them without deciding editor ownership or committing authoring.

The shared frame places query details between the main view bar and work area.
Browsing controls occupy a footer inside the primary grid slot, outside its
scrollport, and inherit that slot's inert overlay state. The shell save strip
remains independent of query read status.

## Tests

`WorkbookColumnLayoutController.node.test.ts` covers portable bounds, sparse
restoration, numeric validation and obsolete measurement rejection.

| File | Responsibility |
| --- | --- |
| [useWorkbookResponsiveLayout.test.tsx](useWorkbookResponsiveLayout.test.tsx) | Tests viewport fallbacks and effective root width under zoom. |
| [workbookDensity.node.test.ts](workbookDensity.node.test.ts) | Tests for effective Workbook density. |
| [workbookLayoutPolicy.node.test.ts](workbookLayoutPolicy.node.test.ts) | Architecture checks prohibiting viewport-subtraction, row-count geometry, synthetic rows, and surface-private minimum-height workarounds. |
| [workbookResponsiveLayout.node.test.ts](workbookResponsiveLayout.node.test.ts) | Tests for responsive classification and query-control capacity. |

A new Workbook surface builds all semantic columns with its declared defaults,
marks committed presentation eligibility, and calls `useWorkbookColumnSizingBinding`
with its existing GridHandle ref and layout commands. Apply the working layout
through `applyWorkbookLayoutToColumns` and send header intents to
`onColumnSizingIntent`. The view bar consumes `commands.sizing`; it does not
import vendor coordinates or retain a second width map.


Freezing is authored only as a nullable boundary field in the complete semantic
order. All shared Core-grid surfaces project its visible prefix to Grid Adapter.
The existing mounted capability binding also subscribes to effective placement;
viewport suspension is never written back into authored state or saved-view dirty
comparison. Reset Columns clears the boundary; saved-view Reset restores it.

## Composition contract

`WorkbookSurfaceLayout` is reusable without query browsing or Workbench
providers. It accepts optional query controls and a presentation binding that
publishes committed readiness and navigation detachment with mount-token
cleanup. It owns geometry and inertness, never query state. It tells the
surface's `useWorkbookInspectorReturn` when the inspector's region opens and
closes; that owner returns focus to the invoker. An `Esc` close is declared to
it as a dismissal before the close is requested.

`WorkbookQuerySurfaceLayout` in [query](../query/README.md) connects standardized
Workbook surfaces to the required browsing provider. `WorkbookExtensionWorkArea`
uses the reusable frame; Network Flow receives that frame explicitly from shell
composition. Auxiliary destinations require the dock provider; a temporarily
unmounted host is allowed while the frame commits the attachment.

That frame has no status strip. An extension workspace receives its strip
complete from shell composition (`WorkbookExtensionStatusStrip` in
[components](../components/README.md)), in the container the layout uses for
its own, and places it below the frame.

User dismissal restores inspector focus through the layout's existing semantic
restoration port. Surface compositions close the source inspector without a
second restoration side effect. Explicit action-completion focus remains a
separate use of the same source continuity port. Coordinated navigation departure
suppresses restoration of the old record anchor; it must not compete with the
pending destination attachment.

Placement acquires and restores only its physical position, margin and viewport
bounds. Retirement preserves the panel owner’s current display and other authored
styles, including a dismissal committed while placement is active. Native panels
inherit the existing foreground explicitly; browser defaults do not supply palette
policy.
