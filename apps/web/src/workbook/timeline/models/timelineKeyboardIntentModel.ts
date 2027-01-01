import {
  decideWorkbookApplicationShortcut,
  type WorkbookApplicationShortcutEvent,
} from "../../policies/workbookApplicationShortcuts";
import type { WorkbookRow } from "./timelineRowModel";

export type TimelineKeyboardEvent = WorkbookApplicationShortcutEvent;

type TimelineKeyboardRow = {
  readonly collectionValues: {
    readonly hostRefs: readonly {
      readonly itemKind: string;
      readonly itemRef: string;
    }[];
    readonly identityRefs: readonly {
      readonly itemKind: string;
      readonly itemRef: string;
    }[];
  };
  readonly recordId: WorkbookRow["recordId"];
  readonly rowVersion: WorkbookRow["rowVersion"];
};

export type TimelineWorkAreaInspectorIntent<Row extends TimelineKeyboardRow> =
  | {
      readonly kind: "none";
      readonly preventDefault: false;
      readonly stopPropagation: false;
    }
  | {
      readonly kind: "open_panel";
      readonly panelId: "evidence" | "history";
      readonly preventDefault: true;
      readonly row: Row;
      readonly stopPropagation: true;
    }
  | {
      readonly itemRef: string | null;
      readonly kind: "quick_link";
      readonly preventDefault: true;
      readonly row: Row;
      readonly stopPropagation: true;
    };

export function mapTimelineWorkAreaInspectorIntent<
  Row extends TimelineKeyboardRow,
>({
  event,
  fieldKey,
  row,
}: {
  readonly event: TimelineKeyboardEvent;
  readonly fieldKey: string | undefined;
  readonly row: Row | null;
}): TimelineWorkAreaInspectorIntent<Row> {
  const recordId = row?.recordId ?? null;
  const command = decideWorkbookApplicationShortcut(event, {
    capabilities: {
      history: true,
      linkedEvidence: true,
      quickLink:
        fieldKey === "timeline.host_refs" ||
        fieldKey === "timeline.identity_refs",
    },
    focusOwner: "grid_navigation",
    rowKind: recordId === null ? "none" : "committed",
    selectionIdentity: recordId,
  });
  if (row === null || recordId === null) {
    return {
      kind: "none",
      preventDefault: false,
      stopPropagation: false,
    };
  }
  if (command.kind === "open_history") {
    return {
      kind: "open_panel",
      panelId: "history",
      preventDefault: true,
      row,
      stopPropagation: true,
    };
  }
  if (command.kind === "preview_linked_evidence") {
    return {
      kind: "open_panel",
      panelId: "evidence",
      preventDefault: true,
      row,
      stopPropagation: true,
    };
  }
  if (command.kind !== "quick_link") {
    return {
      kind: "none",
      preventDefault: false,
      stopPropagation: false,
    };
  }
  const mention = [
    ...row.collectionValues.hostRefs,
    ...row.collectionValues.identityRefs,
  ].find((item) => item.itemKind !== "resolved_ref");
  return {
    itemRef: mention?.itemRef ?? null,
    kind: "quick_link",
    preventDefault: true,
    row,
    stopPropagation: true,
  };
}
