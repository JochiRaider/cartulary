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
| [returnWorkbookGridFocus.ts](returnWorkbookGridFocus.ts) | A focus return to a grid cell and its fallback ladder: the cell, the row's first presented field, the grid, then the shell. The grid's scroll position stays as it is, and the return gives way to the analyst's next press, key or focus move. The row menu and the inspector's return use it. |
| [workbookContinuityPort.ts](workbookContinuityPort.ts) | Semantic focus, selection, clear, and disposal contract over stable schema, record, and field identities. |

## Tests

| File | Responsibility |
| --- | --- |
| [gridViewportContinuity.node.test.ts](gridViewportContinuity.node.test.ts) | Tests for viewport capture, restoration, and visibility helpers. |
| [workbookContinuityPort.node.test.ts](workbookContinuityPort.node.test.ts) | Tests for stable semantic identities, selection, and idempotent cleanup. |

A focus return gives its cell focus where the cell is. It does not
reveal the cell: a cell the grid's edge cuts off, or one scrolled out of view,
takes focus where it is, and the next navigation key reveals the active cell.

Pointer range gestures remain within Grid Adapter. Continuity does not retain
another selection model or editor draft. Explicit focus commands replace a range
when targeting a different endpoint; returning focus to the completed endpoint
preserves its anchor for Shift+Arrow, copy and eligible fill. Current source-owned
scope and membership determine whether deferred destinations remain available.
