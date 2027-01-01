import type {
  GridCellAnchor,
  GridCellNavigationOptions,
} from "@cartulary/grid-adapter";
import { useCallback, useRef } from "react";
import {
  useWorkbookFind,
  type WorkbookFindFocusLoan,
} from "../../find/useWorkbookFind";
import type { WorkbookQueryBrowser } from "../../query/WorkbookQueryBrowser";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import type {
  TimelineQueueCollectionSave,
  TimelineQueueScalarSave,
} from "../models/timelineControllerPorts";
import { timelineCollectionBindings } from "../models/timelineFieldRegistry";
import { timelineFindText } from "../models/timelineFindText";
import type { WorkbookRow } from "../models/timelineRowModel";
import type { TimelineWorkbookSurfaceRuntime } from "../models/timelineWorkbookSurfaceRuntime";

/** Timeline supplies authority, accepted membership, text and source editor settlement. */
export function useTimelineFindSource(input: {
  runtime: {
    incident: Pick<
      TimelineWorkbookSurfaceRuntime["incident"],
      "id" | "continuityResetKey" | "sheetRef" | "currentRole"
    >;
    query: Pick<TimelineWorkbookSurfaceRuntime["query"], "state">;
    layout: {
      snapshot: Pick<
        TimelineWorkbookSurfaceRuntime["layout"]["snapshot"],
        "state"
      >;
    };
    entities: Pick<TimelineWorkbookSurfaceRuntime["entities"], "index">;
    collaborationProjection: Pick<
      TimelineWorkbookSurfaceRuntime["collaborationProjection"],
      "subscribe" | "getReadAuthorization"
    >;
  };
  browser: WorkbookQueryBrowser | undefined;
  rows: readonly WorkbookRow[];
  registry: TimelineEditorDraftRegistry;
  accessLost: boolean;
  stale: boolean;
  interruptViewportContinuity: () => void;
  queueScalarSave: TimelineQueueScalarSave;
  queueCollectionSave: TimelineQueueCollectionSave;
}) {
  const latest = useRef(input);
  latest.current = input;
  const captureFocus = useCallback(
    (target?: EventTarget | null): WorkbookFindFocusLoan | null => {
      if (
        target instanceof HTMLElement &&
        target.closest("[data-inspector-editor-field]")
      ) {
        return {
          ownsFocus: (focused) => target === focused && target.isConnected,
          restore: () => {
            if (!target.isConnected) return false;
            target.focus({ preventScroll: true });
            return document.activeElement === target;
          },
          settle: async () => "accepted",
        };
      }
      const editor = latest.current.registry.activeInput(target);
      if (!editor) return null;
      return {
        ownsFocus: (focused) =>
          latest.current.registry.inputElementForFocusKey(editor.focusKey) ===
          focused,
        restore: () => {
          const element = latest.current.registry.inputElementForFocusKey(
            editor.focusKey,
          );
          if (!element) return false;
          element.focus();
          return document.activeElement === element;
        },
        settle: async (options: GridCellNavigationOptions) => {
          const current = latest.current;
          const row =
            editor &&
            current.rows.find(
              (row) =>
                row.key === current.registry.resolveRowKey(editor.rowKey),
            );
          // Recordless authoring stays retained; Find must never be its creation trigger.
          if (editor && row?.recordId) {
            const collection = timelineCollectionBindings.find(
              (binding) => binding.draftKey === editor.field,
            );
            if (collection) {
              const element = current.registry.inputElementForFocusKey(
                editor.focusKey,
              );
              const value =
                current.registry.draftValue(editor) ?? element?.value ?? "";
              if (options.signal?.aborted || options.isCurrent?.() === false)
                return "cancelled";
              // Find leaves on local admission; a refused edit keeps its
              // input and its focus (Core 03 REQ-03-300).
              if (
                value !== "" &&
                current.queueCollectionSave(
                  editor.surface === "grid"
                    ? { surface: "grid", rowKey: editor.rowKey }
                    : { surface: "inspector", recordId: row.recordId },
                  collection.fieldKey,
                  collection.draftKey,
                  value,
                  { callerDeparts: true },
                ).kind !== "admitted"
              ) {
                current.registry
                  .inputElementForFocusKey(editor.focusKey)
                  ?.focus();
                return "rejected";
              }
            }
          }
          if (options.signal?.aborted || options.isCurrent?.() === false)
            return "cancelled";
          return "accepted";
        },
      };
    },
    [],
  );
  const readText = useCallback(
    (anchor: GridCellAnchor) => {
      if (anchor.rowIdentity.kind !== "core_record") return [];
      const id = anchor.rowIdentity.recordId;
      const row = input.rows.find((row) => row.recordId === id);
      return row
        ? timelineFindText(row, anchor.fieldKey, input.runtime.entities.index)
        : [];
    },
    [input.rows, input.runtime.entities.index],
  );
  return useWorkbookFind({
    lifetimeKey: `${input.runtime.incident.id}:timeline`,
    configurationKey: JSON.stringify([
      input.runtime.incident.continuityResetKey,
      input.runtime.incident.sheetRef,
      input.runtime.query.state,
      input.runtime.layout.snapshot.state,
    ]),
    browser: input.browser,
    authorization: input.runtime.collaborationProjection,
    readable: !input.accessLost && !!input.runtime.incident.currentRole,
    stale: input.stale,
    readText,
    captureFocus,
    beforeFocus: input.interruptViewportContinuity,
  });
}
