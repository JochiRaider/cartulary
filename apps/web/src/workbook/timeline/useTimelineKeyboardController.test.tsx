import type {
  GridCellAnchor,
  GridEditCommitResult,
} from "@cartulary/grid-adapter";
import { requireViewContract } from "@cartulary/view-contracts";
import { act, renderHook } from "@testing-library/react";
import type { KeyboardEvent as ReactKeyboardEvent } from "react";
import { describe, expect, it, vi } from "vitest";
import { fullWorkbookViewRow } from "../../testing/workbookFixtureData";
import { initialWorkbookRecordHistoryState } from "../inspector/workbookRecordHistoryModel";
import { timelineViewSchemaId } from "../models/workbookSurfaceRegistry";
import { useTimelineKeyboardController } from "./hooks/useTimelineKeyboardController";
import {
  normalizeTimelineFullRow,
  rowFromApi,
} from "./models/timelineRowModel";

const recordId = "11111111-1111-4111-8111-111111111111";
const summaryFieldKey = "timeline.activity_synopsis_text";
const timelineContract = requireViewContract(timelineViewSchemaId);
const anchor: GridCellAnchor = {
  fieldKey: summaryFieldKey,
  rowIdentity: { kind: "core_record", recordId },
  surface: { kind: "view_schema", viewSchemaId: timelineViewSchemaId },
};

function workbookRow() {
  return rowFromApi(
    normalizeTimelineFullRow(
      fullWorkbookViewRow(timelineContract, recordId, 3, {
        [summaryFieldKey]: "Keyboard row",
      }),
      "keyboard controller fixture",
    ),
  );
}

function keyboardEvent<ElementType extends HTMLElement>({
  altKey = false,
  ctrlKey = false,
  currentTarget,
  key,
  metaKey = false,
  shiftKey = false,
  target = currentTarget,
}: {
  readonly altKey?: boolean;
  readonly ctrlKey?: boolean;
  readonly currentTarget: ElementType;
  readonly key: string;
  readonly metaKey?: boolean;
  readonly shiftKey?: boolean;
  readonly target?: EventTarget;
}) {
  const event = {
    altKey,
    ctrlKey,
    currentTarget,
    defaultPrevented: false,
    nativeEvent: new KeyboardEvent("keydown", { key }),
    key,
    metaKey,
    preventDefault: vi.fn(() => {
      event.defaultPrevented = true;
    }),
    shiftKey,
    stopPropagation: vi.fn(),
    target,
  };
  return event as unknown as ReactKeyboardEvent<ElementType>;
}

function controller(
  overrides: {
    /** What the save commands answer; the queue takes the write by default. */
    readonly admission?: GridEditCommitResult;
    readonly currentTimelineAnchorFor?: () => GridCellAnchor | null;
    readonly row?: ReturnType<typeof workbookRow> | null;
    readonly selectedRowId?: string | null;
    readonly workbookFocusAnchor?: {
      readonly viewSchemaId: string;
      readonly recordId: string;
      readonly fieldKey: string;
    } | null;
  } = {},
) {
  const calls: string[] = [];
  const mocks = {
    clearRowHistory: vi.fn(() => calls.push("clear-history")),
    currentTimelineAnchorFor: vi.fn(
      overrides.currentTimelineAnchorFor ?? (() => anchor),
    ),
    elementRegistry: {
      containsActiveElement: vi.fn(() => false),
      focusMention: vi.fn(() => true),
      focusPanel: vi.fn(() => true),
      focusEvidenceList: vi.fn(() => true),
      cancelPendingFocus: vi.fn(),
      registerMention: vi.fn(),
      registerPanel: vi.fn(),
      registerRoot: vi.fn(),
      updateScope: vi.fn(),
    },
    handleTimelineGridContextKeyDown: vi.fn(),
    navigateTimelineFocusAnchor: vi.fn((_anchor, intent) =>
      calls.push(`navigate-${intent.key}-${intent.shiftKey}`),
    ),
    navigateTimelineDraftFocus: vi.fn((_rowKey, _fieldKey, intent) =>
      calls.push(`navigate-${intent.key}-${intent.shiftKey}`),
    ),
    onSpaceEvidence: vi.fn(() => calls.push("space-evidence")),
    prepareTimelineCollectionNavigation: vi.fn(
      () => () => calls.push("collection-navigate"),
    ),
    discardRejectedCollectionEdit: vi.fn(() =>
      calls.push("discard-rejected-collection"),
    ),
    queueCollectionSave: vi.fn<
      Parameters<typeof useTimelineKeyboardController>[0]["queueCollectionSave"]
    >(() => {
      calls.push("save-collection");
      return overrides.admission ?? { kind: "admitted" };
    }),
    queueScalarSave: vi.fn<
      Parameters<typeof useTimelineKeyboardController>[0]["queueScalarSave"]
    >(() => {
      calls.push("save-scalar");
      return overrides.admission ?? { kind: "admitted" };
    }),
    recordTiming: vi.fn(() => calls.push("timing")),
    restoreTimelineFocusAnchor: vi.fn(() => calls.push("restore-focus")),
    setInspectorMessage: vi.fn((feedback) =>
      calls.push(
        `message-${
          feedback === null
            ? "null"
            : feedback.kind === "message"
              ? feedback.message
              : feedback.error.primaryMessage
        }`,
      ),
    ),
    setIsInspectorOpen: vi.fn((isOpen) => calls.push(`inspector-${isOpen}`)),
    setSelectedMentionRef: vi.fn((itemRef) => calls.push(`mention-${itemRef}`)),
    setSelectedRowId: vi.fn((selectedRecordId) =>
      calls.push(`row-${selectedRecordId}`),
    ),
    timelineRowForEventTarget: vi.fn(() => overrides.row ?? null),
  };
  const rendered = renderHook(() =>
    useTimelineKeyboardController({
      ...mocks,
      rowHistory: initialWorkbookRecordHistoryState(),
      selectedRowId: overrides.selectedRowId ?? null,
      workbookFocusAnchorRef: {
        current: overrides.workbookFocusAnchor ?? null,
      },
    }),
  );
  return { calls, mocks, result: rendered.result };
}

describe("useTimelineKeyboardController", () => {
  it("owns scalar commit, navigation, range, draft, unavailable, and inspector focus order", () => {
    const input = document.createElement("input");
    input.value = "Edited summary";
    document.body.append(input);
    input.focus();
    const { calls, mocks, result } = controller();
    const enter = keyboardEvent({ currentTarget: input, key: "Enter" });
    act(() =>
      result.current.commands.onScalarEditorKeyDown(
        enter,
        "row-key",
        "activitySynopsisText",
        "grid",
        input.value,
      ),
    );
    expect(enter.preventDefault).toHaveBeenCalledOnce();
    expect(enter.stopPropagation).toHaveBeenCalledOnce();
    // Departure follows local admission in the same dispatch.
    expect(calls).toEqual(["save-scalar", "navigate-Enter-false"]);
    expect(mocks.queueScalarSave).toHaveBeenCalledWith(
      "row-key",
      "activitySynopsisText",
      {
        continueOnFreshDraft: false,
        departsToNextCreationRow: false,
        preserveInputFocus: false,
        surface: "grid",
      },
      "Edited summary",
    );

    calls.length = 0;
    const tab = keyboardEvent({ currentTarget: input, key: "Tab" });
    act(() =>
      result.current.commands.onScalarEditorKeyDown(
        tab,
        "row-key",
        "activitySynopsisText",
        "grid",
        input.value,
      ),
    );
    expect(calls).toEqual(["save-scalar", "navigate-Tab-false"]);

    // A refused commit stays where it is.
    const refused = controller({
      admission: { kind: "validation_error", message: "Refused" },
    });
    act(() =>
      refused.result.current.commands.onScalarEditorKeyDown(
        keyboardEvent({ currentTarget: input, key: "Enter" }),
        "row-key",
        "activitySynopsisText",
        "grid",
        input.value,
      ),
    );
    expect(refused.calls).toEqual(["save-scalar"]);

    calls.length = 0;
    const range = keyboardEvent({
      currentTarget: input,
      key: "ArrowDown",
      shiftKey: true,
    });
    act(() =>
      result.current.commands.onScalarEditorKeyDown(
        range,
        "row-key",
        "activitySynopsisText",
        "grid",
        input.value,
      ),
    );
    expect(range.preventDefault).not.toHaveBeenCalled();
    expect(range.stopPropagation).toHaveBeenCalledOnce();
    expect(calls).toEqual([]);

    const draftController = controller({
      currentTimelineAnchorFor: () => null,
    });
    const draftEnter = keyboardEvent({ currentTarget: input, key: "Enter" });
    act(() =>
      draftController.result.current.commands.onScalarEditorKeyDown(
        draftEnter,
        "draft-1",
        "activitySynopsisText",
        "grid",
        input.value,
      ),
    );
    // The creation row has no row below it until its create is accepted: the
    // accepted create hands Enter's destination to the next new row, and
    // nothing moves at admission.
    expect(draftController.calls).toEqual(["save-scalar"]);
    expect(draftController.mocks.queueScalarSave).toHaveBeenCalledWith(
      "draft-1",
      "activitySynopsisText",
      {
        continueOnFreshDraft: false,
        departsToNextCreationRow: true,
        preserveInputFocus: false,
        surface: "grid",
      },
      "Edited summary",
    );
    const draftTab = keyboardEvent({ currentTarget: input, key: "Tab" });
    act(() =>
      draftController.result.current.commands.onScalarEditorKeyDown(
        draftTab,
        "draft-1",
        "activitySynopsisText",
        "grid",
        input.value,
      ),
    );
    expect(
      draftController.mocks.queueScalarSave.mock.calls.at(-1)?.[2],
    ).toMatchObject({
      continueOnFreshDraft: false,
      departsToNextCreationRow: false,
    });

    calls.length = 0;
    const unavailable = keyboardEvent({
      ctrlKey: true,
      currentTarget: input,
      key: "k",
    });
    act(() =>
      result.current.commands.onScalarEditorKeyDown(
        unavailable,
        "row-key",
        "activitySynopsisText",
        "grid",
        input.value,
      ),
    );
    expect(unavailable.preventDefault).not.toHaveBeenCalled();
    expect(unavailable.stopPropagation).not.toHaveBeenCalled();
    expect(calls).toEqual([]);

    const focusAnchor = {
      fieldKey: summaryFieldKey,
      recordId,
      viewSchemaId: timelineViewSchemaId,
    };
    const inspectorController = controller({
      workbookFocusAnchor: focusAnchor,
    });
    const escapeEvent = keyboardEvent({
      currentTarget: input,
      key: "Escape",
    });
    act(() =>
      inspectorController.result.current.commands.onScalarEditorKeyDown(
        escapeEvent,
        "row-key",
        "activitySynopsisText",
        "inspector",
        input.value,
      ),
    );
    expect(escapeEvent.preventDefault).not.toHaveBeenCalled();
    expect(escapeEvent.stopPropagation).not.toHaveBeenCalled();
    expect(
      inspectorController.mocks.restoreTimelineFocusAnchor,
    ).not.toHaveBeenCalled();
  });

  it("rejects modified scalar departure with production draft navigation wired", () => {
    const input = document.createElement("input");
    input.value = "  exact raw draft  ";
    document.body.append(input);
    input.focus();
    const committed = controller();
    const draft = controller({ currentTimelineAnchorFor: () => null });
    for (const owner of [committed, draft]) {
      for (const key of ["Enter", "Tab"] as const) {
        for (const modifier of ["ctrlKey", "metaKey", "altKey"] as const) {
          for (const shiftKey of [false, true]) {
            const event = keyboardEvent({
              currentTarget: input,
              key,
              shiftKey,
              [modifier]: true,
            });
            act(() =>
              owner.result.current.commands.onScalarEditorKeyDown(
                event,
                "row-key",
                "activitySynopsisText",
                "grid",
                input.value,
              ),
            );
            expect(
              owner.mocks.queueScalarSave,
              `${modifier}+${key}+shift:${shiftKey}`,
            ).not.toHaveBeenCalled();
            expect(
              owner.mocks.navigateTimelineDraftFocus,
            ).not.toHaveBeenCalled();
            expect(event.preventDefault).not.toHaveBeenCalled();
            expect(input.value).toBe("  exact raw draft  ");
          }
        }
      }
    }
    input.remove();
  });

  it("owns collection departure and cancellation without unreachable editor shortcuts", () => {
    const input = document.createElement("input");
    input.value = "host mention";
    const { calls, mocks, result } = controller({ selectedRowId: recordId });
    const enter = keyboardEvent({ currentTarget: input, key: "Enter" });
    act(() =>
      result.current.commands.onCollectionEditorKeyDown(
        enter,
        "row-key",
        "timeline.host_refs",
        "hostRefs",
      ),
    );
    expect(enter.preventDefault).toHaveBeenCalledOnce();
    expect(enter.stopPropagation).toHaveBeenCalledOnce();
    expect(calls).toEqual(["save-collection", "collection-navigate"]);
    expect(mocks.queueCollectionSave).toHaveBeenCalledWith(
      "row-key",
      "timeline.host_refs",
      "hostRefs",
      "host mention",
      "grid",
      { callerDeparts: true, departsToNextCreationRow: false },
    );
    // Enter from the creation row moves nothing at admission either.
    const creationRow = controller({ currentTimelineAnchorFor: () => null });
    act(() =>
      creationRow.result.current.commands.onCollectionEditorKeyDown(
        keyboardEvent({ currentTarget: input, key: "Enter" }),
        "draft-1",
        "timeline.host_refs",
        "hostRefs",
      ),
    );
    expect(creationRow.calls).toEqual(["save-collection"]);
    expect(creationRow.mocks.queueCollectionSave).toHaveBeenCalledWith(
      "draft-1",
      "timeline.host_refs",
      "hostRefs",
      "host mention",
      "grid",
      { callerDeparts: true, departsToNextCreationRow: true },
    );
    // A refused commit keeps the input and its focus.
    const refused = controller({
      admission: { kind: "validation_error", message: "Refused" },
      selectedRowId: recordId,
    });
    const focus = vi.spyOn(input, "focus");
    act(() =>
      refused.result.current.commands.onCollectionEditorKeyDown(
        keyboardEvent({ currentTarget: input, key: "Enter" }),
        "row-key",
        "timeline.host_refs",
        "hostRefs",
      ),
    );
    expect(refused.calls).toEqual(["save-collection"]);
    expect(focus).toHaveBeenCalledOnce();

    calls.length = 0;
    const escapeEvent = keyboardEvent({
      currentTarget: input,
      key: "Escape",
    });
    act(() =>
      result.current.commands.onCollectionEditorKeyDown(
        escapeEvent,
        "row-key",
        "timeline.host_refs",
        "hostRefs",
      ),
    );
    expect(escapeEvent.preventDefault).toHaveBeenCalledOnce();
    expect(escapeEvent.stopPropagation).toHaveBeenCalledOnce();
    // Escape also discards an action the cell's rejection refused.
    expect(calls).toEqual(["discard-rejected-collection", "restore-focus"]);

    calls.length = 0;
    const quickLink = keyboardEvent({
      ctrlKey: true,
      currentTarget: input,
      key: "k",
    });
    act(() =>
      result.current.commands.onCollectionEditorKeyDown(
        quickLink,
        "row-key",
        "timeline.host_refs",
        "hostRefs",
      ),
    );
    expect(quickLink.preventDefault).not.toHaveBeenCalled();
    expect(quickLink.stopPropagation).not.toHaveBeenCalled();
    expect(calls).toEqual([]);
  });

  it("owns work-area shortcuts and leaves controls, menus, dialogs, and unavailable actions unconsumed", () => {
    const target = document.createElement("div");
    target.dataset.gridFieldKey = "timeline.host_refs";
    const row = workbookRow();
    const { calls, mocks, result } = controller({ row });
    const quickLink = keyboardEvent({
      ctrlKey: true,
      currentTarget: target,
      key: "k",
    });
    act(() => result.current.commands.onWorkAreaKeyDown(quickLink));
    expect(quickLink.preventDefault).toHaveBeenCalledOnce();
    expect(quickLink.stopPropagation).toHaveBeenCalledOnce();
    expect(calls).toEqual([
      `row-${recordId}`,
      "inspector-true",
      "message-No unresolved mention is available for quick link.",
    ]);

    calls.length = 0;
    const space = keyboardEvent({ currentTarget: target, key: " " });
    act(() => result.current.commands.onWorkAreaKeyDown(space));
    expect(space.preventDefault).toHaveBeenCalledOnce();
    expect(space.stopPropagation).toHaveBeenCalledOnce();
    expect(calls).toEqual([
      `row-${recordId}`,
      "inspector-true",
      "message-null",
      "space-evidence",
    ]);
    expect(mocks.elementRegistry.focusEvidenceList).toHaveBeenCalledWith({
      recordId,
      rowVersion: 3,
      viewSchemaId: timelineViewSchemaId,
    });

    calls.length = 0;
    const history = keyboardEvent({
      altKey: true,
      currentTarget: target,
      key: "h",
    });
    act(() => result.current.commands.onWorkAreaKeyDown(history));
    expect(history.preventDefault).toHaveBeenCalledOnce();
    expect(history.stopPropagation).toHaveBeenCalledOnce();
    expect(calls).toEqual([
      `row-${recordId}`,
      "inspector-true",
      "message-null",
    ]);
    expect(mocks.elementRegistry.focusPanel).toHaveBeenCalledWith(
      {
        recordId,
        rowVersion: 3,
        viewSchemaId: timelineViewSchemaId,
      },
      "history",
    );

    const menu = document.createElement("div");
    menu.setAttribute("role", "menu");
    const dialog = document.createElement("div");
    dialog.setAttribute("role", "dialog");
    for (const owner of [
      document.createElement("input"),
      document.createElement("button"),
      menu,
      dialog,
    ]) {
      const owned = keyboardEvent({
        altKey: true,
        currentTarget: owner,
        key: "h",
      });
      act(() =>
        result.current.commands.onWorkAreaKeyDown(
          owned as unknown as ReactKeyboardEvent<HTMLDivElement>,
        ),
      );
      expect(owned.preventDefault).not.toHaveBeenCalled();
      expect(owned.stopPropagation).not.toHaveBeenCalled();
    }

    target.dataset.gridFieldKey = summaryFieldKey;
    const unavailable = keyboardEvent({
      ctrlKey: true,
      currentTarget: target,
      key: "k",
    });
    act(() => result.current.commands.onWorkAreaKeyDown(unavailable));
    expect(unavailable.preventDefault).not.toHaveBeenCalled();
    expect(unavailable.stopPropagation).not.toHaveBeenCalled();
    expect(mocks.setSelectedMentionRef).not.toHaveBeenCalled();
  });
});
