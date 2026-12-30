import {
  rowHistoryActionTestId,
  rowHistoryDeleteButtonTestId,
  rowHistoryDestructiveCancelButtonTestId,
  rowHistoryDestructiveConfirmButtonTestId,
  rowHistoryItemTestId,
  rowHistoryPanelTestId,
  rowHistoryReadControlTestId,
  rowHistoryRestoreButtonTestId,
  rowHistoryRollbackCancelButtonTestId,
  rowHistoryRollbackConfirmButtonTestId,
  rowHistoryRollbackPreviewTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
  waitFor,
} from "@testing-library/react";
import { type ComponentProps, useMemo } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ownerAuthorityPortFake } from "../../testing/workbookAuthorizationTestSupport";
import { historyDiffFixture } from "../../testing/workbookHistoryTestSupport";
import type { RecordHistoryData } from "../adapters/workbookHistoryResponse";
import { WorkbookHistoryContext } from "../history/WorkbookHistoryContext";
import { WorkbookRecordHistoryOwner } from "../history/WorkbookRecordHistoryOwner";
import type { HistoryReceipt } from "../history/workbookHistoryOperation";

type RecordLifecycleAccepted = {
  readonly recordId: string;
  readonly rowVersion: number;
};

import type { RecordHistoryRollbackTarget } from "../history/workbookHistoryItem";

import {
  WorkbookInspectorReadingPosition,
  WorkbookInspectorReadingPositionContext,
} from "../layout/workbookInspectorReadingPosition";
import type { WorkbookOperationOutcome } from "../mutations/workbookOperationOutcome";

interface RecordRouteCommandPort {
  execute(input: {
    readonly action: "delete" | "restore";
    readonly baseRowVersion: number;
    readonly reason: string;
    readonly recordId: string;
  }): Promise<WorkbookOperationOutcome<RecordLifecycleAccepted>>;
  loadHistory(input: {
    readonly recordId: string;
  }): Promise<WorkbookOperationOutcome<RecordHistoryData>>;
  rollback(input: {
    readonly baseRowVersion: number;
    readonly reason: string;
    readonly recordId: string;
    readonly target: RecordHistoryRollbackTarget;
  }): Promise<WorkbookOperationOutcome<RecordLifecycleAccepted>>;
}

import {
  acceptHistoryPage,
  beginHistoryRead,
  initialHistoryBrowsing,
  rejectHistoryRead,
} from "../history/workbookHistoryBrowsing";
import { useWorkbookHistoryReadContinuity } from "./useWorkbookHistoryReadContinuity";
import {
  WorkbookInspectorRecordHistory,
  WorkbookRecordHistoryPanel,
} from "./WorkbookInspectorRecordHistory";

afterEach(cleanup);

const historyItemRef = "history-item-1";
const recordId = "20000000-0000-4000-8000-000000000001";

describe("WorkbookInspectorRecordHistory", () => {
  it("keeps each recovery control mounted through a held read", () => {
    for (const mode of [
      "initial",
      "refresh",
      "continuation",
      "restart",
    ] as const) {
      const subject = historySubject(recordId, 5);
      const scope = {
        incidentId: historyData().incident_id,
        actorId: "actor",
        epoch: 1,
        sessionIdentity: "session",
      };
      let browsing = initialHistoryBrowsing(
        scope,
        recordId,
        subject.viewSchemaId,
      );
      if (mode !== "initial") {
        browsing = beginHistoryRead(browsing, "initial");
        browsing = acceptHistoryPage(
          browsing,
          required(browsing.pending),
          {
            ...historyData(),
            paging: { limit: 100, has_more: true, next_cursor: "opaque-older" },
          },
          { rowVersion: 5, deleted: false },
        );
      }
      browsing = beginHistoryRead(
        browsing,
        mode === "initial"
          ? "initial"
          : mode === "refresh"
            ? "refresh"
            : "continuation",
      );
      const failedRequest = required(browsing.pending);
      browsing = rejectHistoryRead(browsing, failedRequest, {
        kind: "retryable",
        message: "Read failed",
        ...(mode === "restart"
          ? { publicCode: "invalid_pagination_request" }
          : {}),
      });
      const open = vi.fn();
      const retryRead = vi.fn();
      const controls = {
        open,
        retryRead,
        loadOlder: vi.fn(),
        continuePreview: vi.fn(),
        restartPreview: vi.fn(),
      };
      const renderPanel = (current: typeof browsing) => (
        <WorkbookRecordHistoryPanel
          actions={new Set()}
          canMutate={false}
          idleRecordId={recordId}
          state={{
            subject,
            browsing: current,
            phase: current.accepted || current.failure ? "ready" : "loading",
          }}
          browsingControls={controls}
          onOpenHistory={open}
          onCancelPendingAction={vi.fn()}
          onConfirmPendingAction={vi.fn()}
          onPreviewDeleteRestore={vi.fn()}
          onPreviewRollback={vi.fn()}
        />
      );
      const view = render(renderPanel(browsing));
      try {
        const testId = rowHistoryReadControlTestId(
          mode === "restart" ? "start-fresh" : "retry",
        );
        const button = screen.getByTestId(testId);
        button.focus();
        fireEvent.click(button);
        expect(mode === "restart" ? open : retryRead).toHaveBeenCalledOnce();
        browsing = beginHistoryRead(
          browsing,
          mode === "restart" ? "refresh" : mode,
          mode !== "restart",
        );
        expect(required(browsing.pending).request.cursorToken).toBe(
          mode === "continuation" ? "opaque-older" : undefined,
        );
        view.rerender(renderPanel(browsing));
        expect(button.isConnected).toBe(true);
        expect(document.activeElement).toBe(button);
        expect(button.getAttribute("aria-busy")).toBe("true");
        expect(button.getAttribute("aria-disabled")).toBe("true");
        fireEvent.click(button);
        expect(mode === "restart" ? open : retryRead).toHaveBeenCalledOnce();
        browsing = rejectHistoryRead(browsing, required(browsing.pending), {
          kind: "retryable",
          message: "Read failed again",
          ...(mode === "restart"
            ? { publicCode: "invalid_pagination_request" }
            : {}),
        });
        view.rerender(renderPanel(browsing));
        expect(button.isConnected).toBe(true);
        expect(document.activeElement).toBe(button);
        expect(button.getAttribute("aria-disabled")).toBeNull();
        fireEvent.click(button);
        browsing = beginHistoryRead(
          browsing,
          mode === "restart" ? "refresh" : mode,
          mode !== "restart",
        );
        view.rerender(renderPanel(browsing));
        browsing = acceptHistoryPage(
          browsing,
          required(browsing.pending),
          {
            ...historyData(),
            items: mode === "continuation" ? [] : historyData().items,
            paging: { limit: 100, has_more: false, next_cursor: null },
          },
          { rowVersion: 5, deleted: false },
        );
        view.rerender(renderPanel(browsing));
        if (mode === "continuation") {
          // The read took the last page, so Load older entries is no longer
          // drawn (Design §12.8). The recovery command held focus and keeps
          // it, unavailable, until focus departs.
          expect(button.isConnected).toBe(true);
          expect(document.activeElement).toBe(button);
          expect(button.textContent).toBe("Older entries loaded");
          expect(button.getAttribute("aria-disabled")).toBe("true");
          expect(browsing.accepted?.data.items).toHaveLength(1);
          expect(
            screen.queryByRole("button", { name: "Load older entries" }),
          ).toBeNull();
        } else {
          expect(button.isConnected).toBe(false);
          expect(document.activeElement).toBe(
            screen.getByRole("button", { name: "Refresh history" }),
          );
        }
      } finally {
        view.unmount();
      }
    }
  });

  it("binds read viewport and focus continuity to the current subject lifetime and request", () => {
    for (const mode of [
      "accepted",
      "retry",
      "retry-interaction",
      "retry-replacement",
      "retry-scope",
      "retry-authority",
      "retry-obsolete",
      "retry-detached",
      "interaction",
      "replacement",
      "scope",
      "obsolete",
      "detached",
    ] as const) {
      const scroller = document.createElement("div");
      scroller.style.overflowY = "auto";
      scroller.style.overflowAnchor = "auto";
      Object.defineProperties(scroller, {
        clientHeight: { configurable: true, value: 100 },
        scrollHeight: { configurable: true, value: 1000 },
      });
      scroller.scrollTop = 40;
      // The inspector body's reading position owns the scroller.
      const reading = new WorkbookInspectorReadingPosition();
      reading.bodyRef.current = scroller;
      const panel = document.createElement("section");
      const older = document.createElement("button");
      const retry = document.createElement("button");
      const refresh = document.createElement("button");
      const elsewhere = document.createElement("input");
      panel.append(older, retry, refresh);
      scroller.append(panel, elsewhere);
      document.body.append(scroller);
      let shift = 0;
      const standsAt = (control: HTMLElement, top: number) =>
        Object.defineProperty(control, "getBoundingClientRect", {
          value: () => ({ top: top + shift - scroller.scrollTop }) as DOMRect,
        });
      standsAt(older, 120);
      // The recovery command stands above Load older entries in one flow, so
      // entries that arrive move both: the pressed one is held in place.
      standsAt(retry, 96);
      const subject = historySubject(recordId, 5);
      const page = {
        ...historyData(),
        paging: {
          limit: 100,
          has_more: true as const,
          next_cursor: "older-page",
        },
      };
      let browsing = beginHistoryRead(
        initialHistoryBrowsing(
          {
            incidentId: page.incident_id,
            actorId: "actor",
            epoch: 1,
            sessionIdentity: "session",
          },
          recordId,
          subject.viewSchemaId,
        ),
        "initial",
      );
      if (!browsing.pending) throw new Error("Missing initial request");
      browsing = acceptHistoryPage(browsing, browsing.pending, page, {
        rowVersion: 5,
        deleted: false,
      });
      expect(browsing.failure).toBeNull();
      const refs = [
        { current: panel },
        { current: older },
        { current: refresh },
      ] as const;
      const initialProps: {
        browsing: typeof browsing;
        subject: typeof subject;
        readable?: boolean;
      } = { browsing, subject };
      const hook = renderHook(
        (value: {
          browsing: typeof browsing;
          subject: ReturnType<typeof historySubject>;
          readable?: boolean;
        }) =>
          useWorkbookHistoryReadContinuity(
            { phase: "ready", ...value },
            ...refs,
            value.readable,
          ),
        {
          initialProps,
          wrapper: ({ children }) => (
            <WorkbookInspectorReadingPositionContext value={reading}>
              {children}
            </WorkbookInspectorReadingPositionContext>
          ),
        },
      );
      try {
        older.focus();
        act(() => hook.result.current.captureRead(older, "continuation"));
        browsing = beginHistoryRead(browsing, "continuation");
        shift = 60;
        hook.rerender({ browsing, subject });
        expect(older.getBoundingClientRect().top).toBe(80);
        if (!browsing.pending) throw new Error("Missing continuation");
        let request = browsing.pending;
        if (mode === "retry" || mode.startsWith("retry-")) {
          browsing = rejectHistoryRead(browsing, request, {
            kind: "retryable",
            message: "Temporary failure",
          });
          shift = 90;
          hook.rerender({ browsing, subject });
          expect(older.getBoundingClientRect().top).toBe(80);
          retry.focus();
          act(() =>
            hook.result.current.captureRead(retry, "continuation", true, true),
          );
          browsing = beginHistoryRead(browsing, "continuation", true);
          if (!browsing.pending) throw new Error("Missing retry");
          expect(browsing.pending.request).toEqual(request.request);
          request = browsing.pending;
          shift = 60;
          hook.rerender({ browsing, subject });
          expect(hook.result.current.recovery?.request.kind).toBe(
            "continuation",
          );
        }
        const cancelled = mode !== "accepted" && mode !== "retry";
        if (mode === "interaction" || mode === "retry-interaction")
          fireEvent.wheel(scroller);
        if (mode === "replacement" || mode === "retry-replacement")
          hook.rerender({ browsing, subject: historySubject("other", 1) });
        if (mode === "scope" || mode === "retry-scope")
          hook.rerender({
            browsing: { ...browsing, scope: { ...browsing.scope, epoch: 2 } },
            subject,
          });
        if (mode === "retry-authority")
          hook.rerender({ browsing, subject, readable: false });
        if (mode === "obsolete" || mode === "retry-obsolete") {
          browsing = beginHistoryRead(browsing, "refresh");
          hook.rerender({ browsing, subject });
        }
        if (mode === "detached" || mode === "retry-detached") hook.unmount();
        if (
          mode.startsWith("retry-") &&
          mode !== "retry-detached" &&
          mode !== "retry-interaction"
        )
          expect(hook.result.current.recovery).toBeNull();
        if (cancelled) elsewhere.focus();
        const priorScroll = scroller.scrollTop;
        shift = 0;
        browsing = acceptHistoryPage(
          browsing,
          request,
          {
            ...page,
            items: [],
            paging: { limit: 100, has_more: false, next_cursor: null },
          },
          { rowVersion: 5, deleted: false },
        );
        if (mode !== "detached" && mode !== "retry-detached")
          hook.rerender({ browsing, subject });
        if (cancelled) {
          expect(scroller.scrollTop).toBe(priorScroll);
          expect(document.activeElement).toBe(elsewhere);
        } else {
          expect(browsing.failure).toBeNull();
          expect(older.getBoundingClientRect().top).toBe(80);
          expect(document.activeElement).toBe(older);
        }
        expect(scroller.style.overflowAnchor).toBe("auto");
      } finally {
        hook.unmount();
        scroller.remove();
      }
    }
  });

  it("cancels an event review while its read is pending without dispatching a write", async () => {
    const pending = deferred<WorkbookOperationOutcome<RecordHistoryData>>();
    const loadHistory = vi
      .fn()
      .mockResolvedValueOnce({ kind: "accepted", value: historyData() })
      .mockImplementationOnce(() => pending.promise)
      .mockResolvedValue({ kind: "accepted", value: historyData() });
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(),
      loadHistory,
      rollback: vi.fn(),
    };
    render(
      <HistoryTestSubject
        actions={new Set(["rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted: vi.fn(),
          restoreAccepted: vi.fn(),
          rollbackAccepted: vi.fn(),
        }}
        subject={historySubject(recordId, 5)}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    const action = await screen.findByTestId(
      rowHistoryActionTestId({ action: "history_entry", historyItemRef }),
    );
    const disclosure = action.closest("details");
    if (!disclosure) throw new Error("Missing event disclosure");
    disclosure.open = true;
    action.focus();
    fireEvent.click(action);
    await waitFor(() => expect(loadHistory).toHaveBeenCalledTimes(2));
    disclosure.open = false;
    fireEvent(disclosure, new Event("toggle"));
    pending.resolve({ kind: "accepted", value: historyData() });
    await waitFor(() =>
      expect(document.activeElement).toBe(
        disclosure.querySelector(":scope > summary"),
      ),
    );
    expect(screen.queryByRole("alertdialog", { hidden: true })).toBeNull();
    expect(commands.rollback).not.toHaveBeenCalled();
    disclosure.open = true;
    fireEvent.click(action);
    await screen.findByRole("alertdialog");
    expect(commands.rollback).not.toHaveBeenCalled();
  });
  it("loads advertised history and rolls back only through its stable selector", async () => {
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(),
      loadHistory: vi.fn(async () => ({
        kind: "accepted" as const,
        value: {
          deleted: false,
          incident_id: "10000000-0000-4000-8000-000000000001",
          representation_generation: "cartulary.history.1",
          items: [
            {
              actor_user_id: "40000000-0000-4000-8000-000000000001",
              available_rollback_actions: ["history_entry" as const],
              change_set_id: "30000000-0000-4000-8000-000000000001",
              committed_at: "2026-08-30T20:00:00Z",
              diff_summary: historyDiffFixture("Changed title"),
              history_entry_ref: "server-history-selector",
              history_item_ref: historyItemRef,
              operation: "patch",
              reversible: true,
            },
            {
              actor_user_id: "40000000-0000-4000-8000-000000000001",
              available_rollback_actions: [],
              change_set_id: "30000000-0000-4000-8000-000000000002",
              committed_at: "2026-08-30T20:00:00Z",
              diff_summary: historyDiffFixture("Earlier title"),
              history_item_ref: "same-instant",
              operation: "patch",
              reversible: false,
            },
          ],
          record_id: recordId,
          row_version: 5,
        },
      })),
      rollback: vi.fn(async () => ({
        kind: "accepted" as const,
        value: { recordId, rowVersion: 6 },
      })),
    };
    const rollbackAccepted = vi.fn(async () => undefined);
    render(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted: vi.fn(),
          restoreAccepted: vi.fn(),
          rollbackAccepted,
        }}
        subject={historySubject(recordId, 5)}
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    const historyItem = await screen.findByTestId(
      rowHistoryItemTestId({ historyItemRef }),
    );
    expect(historyItem.textContent).toContain(
      "Changed by Identifier 40000000-0000-4000-8000-000000000001",
    );
    expect(historyItem.textContent).toContain("Actor ID");
    expect(historyItem.textContent).toContain("2026-08-30 20:00:00 UTC +00:00");
    const other = screen.getByTestId(
      rowHistoryItemTestId({ historyItemRef: "same-instant" }),
    );
    expect(historyItem.textContent).toContain("UTC +00:00 · Event 1");
    expect(other.textContent).toContain("UTC +00:00 · Event 2");
    expect(
      historyItem.querySelector("summary")?.getAttribute("aria-label"),
    ).not.toBe(other.querySelector("summary")?.getAttribute("aria-label"));
    expect(other.querySelector("button")).toBeNull();
    expect(other.textContent).toContain(
      "No reversal is available for this event.",
    );
    expect(historyItem.textContent).not.toContain("current incident access");
    expect(screen.getByText("History request details").tagName).toBe("SUMMARY");
    expect(screen.getByText("Record version and deletion status").tagName).toBe(
      "SUMMARY",
    );
    const disclosure = historyItem.querySelector("details");
    expect(disclosure?.open).toBe(false);
    if (disclosure) disclosure.open = true;
    fireEvent.click(
      screen.getByTestId(
        rowHistoryActionTestId({
          action: "history_entry",
          historyItemRef,
        }),
      ),
    );
    expect(
      (
        await screen.findByTestId(
          rowHistoryRollbackPreviewTestId({
            action: "history_entry",
            historyItemRef,
          }),
        )
      ).textContent,
    ).toContain(recordId);
    expect(historyItem.querySelector('[role="alertdialog"]')).not.toBeNull();
    expect(
      screen
        .getByRole("region", { name: "Record actions" })
        .compareDocumentPosition(historyItem) &
        Node.DOCUMENT_POSITION_PRECEDING,
    ).toBeTruthy();
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryRollbackConfirmButtonTestId({
          action: "history_entry",
          historyItemRef,
        }),
      ),
    );

    await waitFor(() => {
      expect(commands.rollback).toHaveBeenCalledWith({
        baseRowVersion: 5,
        reason: "Rollback from workbook history",
        recordId,
        target: {
          history_entry_ref: "server-history-selector",
          kind: "history_entry",
        },
      });
    });
    await waitFor(() =>
      expect(rollbackAccepted).toHaveBeenCalledWith(
        expect.objectContaining({ recordId, rowVersion: 6 }),
      ),
    );
    expect(screen.getByText("Reverse history entry completed.")).not.toBeNull();
    expect(commands.loadHistory).toHaveBeenCalledTimes(4);

    cleanup();
    render(
      <HistoryTestSubject
        incidentRole="viewer"
        actions={new Set(["delete", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted: vi.fn(),
          restoreAccepted: vi.fn(),
          rollbackAccepted,
        }}
        subject={historySubject(recordId, 5)}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    const reversal = await screen.findByTestId(
      rowHistoryActionTestId({ action: "history_entry", historyItemRef }),
    );
    const description = (button: HTMLElement) =>
      button
        .getAttribute("aria-describedby")
        ?.split(" ")
        .map((id) => document.getElementById(id)?.textContent)
        .join(" ");
    for (const button of [
      reversal,
      screen.getByTestId(rowHistoryDeleteButtonTestId()),
    ]) {
      expect(button.hasAttribute("disabled")).toBe(true);
      expect(description(button)).toContain(
        "Your current incident access does not allow this action.",
      );
    }
    expect(description(reversal)).toContain(
      "Reverses only this entry's supported change.",
    );
  });

  it("retains a tombstone version for delete and restores from that exact version", async () => {
    let deleted = false;
    let rowVersion = 5;
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(async ({ action }) => {
        deleted = action === "delete";
        rowVersion += 1;
        return {
          kind: "accepted" as const,
          value: { recordId, rowVersion },
        };
      }),
      loadHistory: vi.fn(async () => ({
        kind: "accepted" as const,
        value: historyData({ deleted, rowVersion }),
      })),
      rollback: vi.fn(),
    };
    const deleteAccepted = vi.fn();
    const restoreAccepted = vi.fn();
    render(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted,
          restoreAccepted,
          rollbackAccepted: vi.fn(),
        }}
        subject={historySubject(recordId, 5)}
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    fireEvent.click(await screen.findByTestId(rowHistoryDeleteButtonTestId()));
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
      ),
    );
    await waitFor(() => expect(deleteAccepted).toHaveBeenCalledOnce());
    expect(commands.execute).toHaveBeenLastCalledWith({
      action: "delete",
      baseRowVersion: 5,
      reason: "Deleted from workbook history",
      recordId,
    });

    fireEvent.click(await screen.findByTestId(rowHistoryRestoreButtonTestId()));
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryDestructiveConfirmButtonTestId({ operation: "restore" }),
      ),
    );
    await waitFor(() => expect(restoreAccepted).toHaveBeenCalledOnce());
    expect(commands.execute).toHaveBeenLastCalledWith({
      action: "restore",
      baseRowVersion: 6,
      reason: "Restored from workbook history",
      recordId,
    });
    expect(screen.getByText("Restore deleted row completed.")).not.toBeNull();
  });

  it("finishes captured owner effects without committing a stale mutation result", async () => {
    const pendingRollback = deferred<{
      readonly kind: "accepted";
      readonly value: {
        readonly recordId: string;
        readonly rowVersion: number;
      };
    }>();
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(),
      loadHistory: vi.fn(async ({ recordId: activeRecordId }) => ({
        kind: "accepted" as const,
        value: historyData({ recordId: activeRecordId }),
      })),
      rollback: vi.fn(() => pendingRollback.promise),
    };
    const rollbackAccepted = vi.fn(async () => undefined);
    const newerRollbackAccepted = vi.fn(async () => undefined);
    const { rerender } = render(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted: vi.fn(),
          restoreAccepted: vi.fn(),
          rollbackAccepted,
        }}
        subject={historySubject(recordId, 5)}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryActionTestId({
          action: "history_entry",
          historyItemRef,
        }),
      ),
    );
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryRollbackConfirmButtonTestId({
          action: "history_entry",
          historyItemRef,
        }),
      ),
    );
    await waitFor(() => expect(commands.rollback).toHaveBeenCalledOnce());
    rerender(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted: vi.fn(),
          restoreAccepted: vi.fn(),
          rollbackAccepted: newerRollbackAccepted,
        }}
        subject={historySubject("record-b", 1)}
      />,
    );
    pendingRollback.resolve({
      kind: "accepted",
      value: { recordId, rowVersion: 6 },
    });

    await waitFor(() => expect(commands.rollback).toHaveBeenCalledOnce());
    expect(rollbackAccepted).not.toHaveBeenCalled();
    expect(newerRollbackAccepted).not.toHaveBeenCalled();
    expect(screen.queryByText("Reverse history entry completed.")).toBeNull();
    expect(screen.getByText("record-b")).not.toBeNull();
  });

  it("returns cancel, Escape, and rejected submissions to the same semantic action", async () => {
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(),
      loadHistory: vi.fn(async () => ({
        kind: "accepted" as const,
        value: historyData(),
      })),
      rollback: vi.fn(async () => ({
        failure: { kind: "retryable" as const, message: "Rollback rejected" },
        kind: "rejected" as const,
      })),
    };
    render(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted: vi.fn(),
          restoreAccepted: vi.fn(),
          rollbackAccepted: vi.fn(),
        }}
        subject={historySubject(recordId, 5)}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    const actionTestId = rowHistoryActionTestId({
      action: "history_entry",
      historyItemRef,
    });
    const action = await screen.findByTestId(actionTestId);
    const eventDisclosure = action.closest("details");
    if (!eventDisclosure) throw new Error("Missing History event disclosure");
    eventDisclosure.open = true;

    fireEvent.click(action);
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryRollbackCancelButtonTestId({
          action: "history_entry",
          historyItemRef,
        }),
      ),
    );
    await waitFor(() => expect(document.activeElement).toBe(action));

    fireEvent.click(action);
    fireEvent.keyDown(await screen.findByRole("alertdialog"), {
      key: "Escape",
    });
    await waitFor(() => expect(document.activeElement).toBe(action));

    fireEvent.click(action);
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryRollbackConfirmButtonTestId({
          action: "history_entry",
          historyItemRef,
        }),
      ),
    );
    await screen.findByText("Rollback rejected");
    await waitFor(() => expect(document.activeElement).toBe(action));
  });

  it("restores successful rollback focus only when the exact action identity survives", async () => {
    const loadHistory = vi
      .fn()
      .mockResolvedValueOnce({ kind: "accepted", value: historyData() })
      .mockResolvedValue({ kind: "accepted", value: historyData() });
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(),
      loadHistory,
      rollback: vi.fn(async () => ({
        kind: "accepted" as const,
        value: { recordId, rowVersion: 5 },
      })),
    };
    render(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted: vi.fn(),
          restoreAccepted: vi.fn(),
          rollbackAccepted: vi.fn(),
        }}
        subject={historySubject(recordId, 5)}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    const actionTestId = rowHistoryActionTestId({
      action: "history_entry",
      historyItemRef,
    });
    const action = await screen.findByTestId(actionTestId);
    const eventDisclosure = action.closest("details");
    if (!eventDisclosure) throw new Error("Missing History event disclosure");
    eventDisclosure.open = true;
    fireEvent.click(action);
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryRollbackConfirmButtonTestId({
          action: "history_entry",
          historyItemRef,
        }),
      ),
    );
    await waitFor(() => expect(loadHistory).toHaveBeenCalledTimes(4));
    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByTestId(actionTestId)),
    );
  });

  it("uses History as the success fallback and discards invalidated focus requests", async () => {
    let deleted = false;
    let rowVersion = 5;
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(async () => {
        deleted = true;
        rowVersion = 6;
        return {
          kind: "accepted" as const,
          value: { recordId, rowVersion },
        };
      }),
      loadHistory: vi.fn(async () => ({
        kind: "accepted" as const,
        value: historyData({ deleted, rowVersion }),
      })),
      rollback: vi.fn(),
    };
    const ownerEffects = {
      refresh: vi.fn(),
      deleteAccepted: vi.fn(),
      restoreAccepted: vi.fn(),
      rollbackAccepted: vi.fn(),
    };
    const { rerender } = render(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={ownerEffects}
        subject={historySubject(recordId, 5)}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    fireEvent.click(await screen.findByTestId(rowHistoryDeleteButtonTestId()));
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
      ),
    );
    await waitFor(() =>
      expect(document.activeElement).toBe(
        screen.getByTestId(rowHistoryPanelTestId()),
      ),
    );

    fireEvent.click(await screen.findByTestId(rowHistoryRestoreButtonTestId()));
    await screen.findByRole("alertdialog");
    rerender(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate={false}
        commands={commands}
        ownerEffects={ownerEffects}
        subject={{
          ...historySubject(recordId, 6),
          kind: "deleted",
          stateLabel: "Deleted",
        }}
      />,
    );
    await waitFor(() =>
      expect(
        screen.queryByTestId(
          rowHistoryDestructiveCancelButtonTestId({ operation: "restore" }),
        ),
      ).toBeNull(),
    );
    expect(document.activeElement).not.toBe(
      screen.getByTestId(rowHistoryPanelTestId()),
    );
  });

  it("rejects a server acceptance for the wrong record before owner effects", async () => {
    const deleteAccepted = vi.fn();
    const commands: RecordRouteCommandPort = {
      execute: vi.fn(async () => ({
        kind: "accepted" as const,
        value: { recordId: "record-b", rowVersion: 6 },
      })),
      loadHistory: vi.fn(async () => ({
        kind: "accepted" as const,
        value: historyData(),
      })),
      rollback: vi.fn(),
    };
    render(
      <HistoryTestSubject
        actions={new Set(["delete", "restore", "rollback"])}
        canMutate
        commands={commands}
        ownerEffects={{
          refresh: vi.fn(),
          deleteAccepted,
          restoreAccepted: vi.fn(),
          rollbackAccepted: vi.fn(),
        }}
        subject={historySubject(recordId, 5)}
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: "Open history" }));
    fireEvent.click(await screen.findByTestId(rowHistoryDeleteButtonTestId()));
    fireEvent.click(
      await screen.findByTestId(
        rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
      ),
    );

    expect(
      await screen.findByText(
        "The outcome is unknown. Open Recovery and choose Send again to check it.",
      ),
    ).not.toBeNull();
    expect(deleteAccepted).not.toHaveBeenCalled();
    expect(commands.loadHistory).toHaveBeenCalledTimes(3);
  });
});

function historyData({
  deleted = false,
  recordId: historyRecordId = recordId,
  rowVersion = 5,
}: {
  readonly deleted?: boolean;
  readonly recordId?: string;
  readonly rowVersion?: number;
} = {}) {
  return {
    deleted,
    incident_id: "10000000-0000-4000-8000-000000000001",
    representation_generation: "cartulary.history.1",
    items: [
      {
        actor_user_id: "40000000-0000-4000-8000-000000000001",
        available_rollback_actions: ["history_entry" as const],
        change_set_id: "30000000-0000-4000-8000-000000000001",
        committed_at: "2026-08-30T20:00:00Z",
        diff_summary: historyDiffFixture("Changed title"),
        history_entry_ref: "server-history-selector",
        history_item_ref: historyItemRef,
        operation: "patch",
        reversible: true,
      },
    ],
    record_id: historyRecordId,
    row_version: rowVersion,
  };
}

function historySubject(subjectRecordId: string, rowVersion: number) {
  return {
    kind: "live" as const,
    label: "Timeline row",
    recordId: subjectRecordId,
    rowVersion,
    surfaceLabel: "Timeline",
    viewSchemaId: "cartulary.view.timeline.v2",
  };
}

function required<T>(value: T | null | undefined): T {
  if (value === null || value === undefined)
    throw new Error("Missing History fixture");
  return value;
}

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((next) => {
    resolve = next;
  });
  return { promise, resolve };
}

function HistoryTestSubject({
  incidentRole = "reviewer",
  ...props
}: Omit<ComponentProps<typeof WorkbookInspectorRecordHistory>, "commands"> & {
  commands: RecordRouteCommandPort;
  incidentRole?: "viewer" | "reviewer";
}) {
  const runtime = useMemo(() => {
    const history = new WorkbookRecordHistoryOwner(
      "10000000-0000-4000-8000-000000000001",
      { create: () => crypto.randomUUID() },
      ownerAuthorityPortFake({ read: async () => null }),
    );
    history.setAuthority({
      actorId: "reviewer",
      incidentId: history.incidentId,
      role: incidentRole,
      closed: false,
    });
    let accepted: HistoryReceipt | null = null;
    const port: import("../history/workbookHistoryOperation").WorkbookRecordHistoryPort =
      {
        load: async (recordId) => {
          const outcome = await props.commands.loadHistory({ recordId });
          if (
            outcome.kind === "accepted" &&
            accepted?.recordId === recordId &&
            accepted.rowVersion > outcome.value.row_version
          )
            return {
              kind: "accepted",
              value: {
                ...outcome.value,
                paging: { limit: 100, has_more: false, next_cursor: null },
                row_version: accepted.rowVersion,
                deleted: accepted.kind === "delete",
              },
            };
          return outcome.kind === "accepted"
            ? {
                kind: "accepted",
                value: {
                  ...outcome.value,
                  paging: { limit: 100, has_more: false, next_cursor: null },
                },
              }
            : // The command fixture answers for getRecordHistory only.
              (outcome as Extract<
                Awaited<
                  ReturnType<
                    import("../history/workbookHistoryOperation").WorkbookRecordHistoryPort["load"]
                  >
                >,
                { kind: "rejected" }
              >);
        },
        send: async (attempt) => {
          const request = JSON.parse(attempt.body);
          const outcome =
            attempt.pending.kind === "rollback"
              ? await props.commands.rollback({
                  recordId: attempt.subject.recordId,
                  baseRowVersion: request.base_row_version,
                  reason: request.reason,
                  target: request.target,
                })
              : await props.commands.execute({
                  action: attempt.pending.operation,
                  recordId: attempt.subject.recordId,
                  baseRowVersion: request.base_row_version,
                  reason: request.reason,
                });
          if (outcome.kind === "rejected")
            // The command fixture answers for the History actions only.
            return outcome as Extract<
              Awaited<
                ReturnType<
                  import("../history/workbookHistoryOperation").WorkbookRecordHistoryPort["send"]
                >
              >,
              { kind: "rejected" }
            >;
          accepted = {
            ...outcome.value,
            incidentId: history.incidentId,
            changeSetId: "accepted-change-set",
            ...(attempt.pending.kind === "rollback"
              ? {
                  kind: "rollback" as const,
                  target: attempt.pending.target,
                  affectedRecordIds: [attempt.subject.recordId],
                }
              : {
                  kind: attempt.pending.operation,
                  deleted: attempt.operation === "delete",
                  deletedAt:
                    attempt.operation === "delete"
                      ? "2026-09-10T00:00:00Z"
                      : null,
                  deletedByUserId:
                    attempt.operation === "delete" ? "reviewer" : null,
                }),
          };
          return { kind: "acknowledged", receipt: accepted };
        },
      };
    history.configure(port);
    return {
      history,
      port,
      coordinateHistory: async (recordId: string) =>
        history.latestVersion(recordId),
    };
  }, [props.commands, incidentRole]);
  return (
    <WorkbookHistoryContext.Provider value={runtime}>
      <WorkbookInspectorRecordHistory {...props} />
    </WorkbookHistoryContext.Provider>
  );
}
