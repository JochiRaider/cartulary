# workbook/continuity/

[Parent](../README.md) · [Source overview](../../README.md)

Semantic grid focus, selection, and viewport continuity through workbook-private adapter bindings.

Public continuity contracts use stable schema, record, and field identities.
DOM nodes, grid coordinates, viewport geometry, and captured restore state stay
inside private continuity/grid-adapter implementations.

## Files

| File | Responsibility |
| --- | --- |
| [gridViewportContinuity.ts](gridViewportContinuity.ts) | Private viewport anchor capture, restoration, and rectangle visibility helpers used by Timeline continuity. |
| [useWorkbookGridContinuity.tsx](useWorkbookGridContinuity.tsx) | Workbook-private translation between the semantic continuity port and grid-adapter focus, scrolling, clipboard, and viewport behavior; its nonfocusable diagnostic marker stays outside accessible status content. |
| [workbookContinuityPort.ts](workbookContinuityPort.ts) | Semantic capture, focus, selection, clear, one-shot restore, and disposal contract over stable schema, record, and field identities. |

## Tests

| File | Responsibility |
| --- | --- |
| [gridViewportContinuity.node.test.ts](gridViewportContinuity.node.test.ts) | Tests for viewport capture, restoration, and visibility helpers. |
| [workbookContinuityPort.node.test.ts](workbookContinuityPort.node.test.ts) | Tests for opaque capture tokens, stable semantic identities, one-shot restoration, and idempotent cleanup. |

A restore returns focus to its cell at the captured scroll position. It does not
reveal the cell: a cell the grid's edge cuts off, or one scrolled out of view,
takes focus where it is, and the next navigation key reveals the active cell.

Pointer range gestures remain within Grid Adapter. Continuity does not retain
another selection model or editor draft. Explicit focus commands replace a range
when targeting a different endpoint; returning focus to the completed endpoint
preserves its anchor for Shift+Arrow, copy and eligible fill. Current source-owned
scope and membership determine whether deferred destinations remain available.
