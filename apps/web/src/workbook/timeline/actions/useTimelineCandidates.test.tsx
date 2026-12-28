import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { TimelineCandidatePort } from "./TimelineCandidatePort";
import type { TimelineCaptureSubject } from "./timelineCaptureActionModel";
import { useTimelineCandidates } from "./useTimelineCandidates";

afterEach(cleanup);

type PageResult = Awaited<ReturnType<TimelineCandidatePort["page"]>>;

function row(recordId: string): TimelineCaptureSubject {
  return {
    recordId,
    incidentId: "incident",
    rowVersion: 1,
    label: recordId,
    context: recordId,
    captureState: "enriched",
    replacementRecordId: null,
  };
}

/** Three pages: the first has no cursor, then `page-2`, then `page-3`. */
const pages = new Map<string | null, PageResult>([
  [
    null,
    {
      kind: "accepted",
      value: { rows: [row("one")], hasMore: true, nextCursor: "page-2" },
    },
  ],
  [
    "page-2",
    {
      kind: "accepted",
      value: { rows: [row("two")], hasMore: true, nextCursor: "page-3" },
    },
  ],
  [
    "page-3",
    {
      kind: "accepted",
      value: { rows: [row("three")], hasMore: false, nextCursor: null },
    },
  ],
]);

function mount() {
  const page = vi.fn<TimelineCandidatePort["page"]>(async (cursor) => {
    const result = pages.get(cursor);
    if (!result) throw new Error(`no page at ${cursor}`);
    return result;
  });
  // One port for every render: a new one would restart the list each time.
  const port: TimelineCandidatePort = { page };
  const hook = renderHook(() => useTimelineCandidates(port, "scope"));
  const shown = () => ({
    rows: hook.result.current.rows.map((value) => value.recordId),
    state: hook.result.current.state,
    pageNumber: hook.result.current.pageNumber,
    canPrevious: hook.result.current.canPrevious,
    paged: hook.result.current.paged,
  });
  const settled = (state: "ready" | "failed", rows: readonly string[]) =>
    waitFor(() => {
      expect(hook.result.current.state).toBe(state);
      expect(shown().rows).toEqual(rows);
    });
  const lastCursor = () => page.mock.calls.at(-1)?.[0];
  return { hook, page, shown, settled, lastCursor };
}

it("Timeline replacement candidates keep the shown page and its earlier pages through a failed Next", async () => {
  const { hook, page, shown, settled, lastCursor } = mount();
  await settled("ready", ["one"]);
  act(() => hook.result.current.next());
  await settled("ready", ["two"]);
  expect(shown()).toMatchObject({ pageNumber: 2, canPrevious: true });

  page.mockResolvedValueOnce({
    kind: "rejected",
    failure: { kind: "retryable", message: "Offline" },
  });
  act(() => hook.result.current.next());
  await settled("failed", ["two"]);
  expect(lastCursor()).toBe("page-3");
  // The rows shown are still the second page's, so the position is too.
  expect(shown()).toMatchObject({
    pageNumber: 2,
    canPrevious: true,
    paged: true,
  });
  expect(hook.result.current.error).not.toBeNull();

  // Previous leaves the page that is shown, not the one that was asked for.
  act(() => hook.result.current.previous());
  await settled("ready", ["one"]);
  expect(lastCursor()).toBeNull();
  expect(shown()).toMatchObject({ pageNumber: 1, canPrevious: false });
});

it("Timeline replacement candidates keep the shown page and its earlier pages through a failed Previous", async () => {
  const { hook, page, shown, settled, lastCursor } = mount();
  await settled("ready", ["one"]);
  act(() => hook.result.current.next());
  await settled("ready", ["two"]);
  act(() => hook.result.current.next());
  await settled("ready", ["three"]);
  expect(shown()).toMatchObject({ pageNumber: 3, canPrevious: true });

  page.mockResolvedValueOnce({
    kind: "rejected",
    failure: { kind: "retryable", message: "Offline" },
  });
  act(() => hook.result.current.previous());
  await settled("failed", ["three"]);
  expect(lastCursor()).toBe("page-2");
  expect(shown()).toMatchObject({ pageNumber: 3, canPrevious: true });

  // Previous again asks for the same page: none is passed over.
  act(() => hook.result.current.previous());
  await settled("ready", ["two"]);
  expect(lastCursor()).toBe("page-2");
  expect(shown()).toMatchObject({ pageNumber: 2, canPrevious: true });
  act(() => hook.result.current.previous());
  await settled("ready", ["one"]);
  expect(lastCursor()).toBeNull();
  expect(shown()).toMatchObject({ pageNumber: 1, canPrevious: false });
});

it("Timeline replacement candidates retry the read that failed and forget their pages when the read is denied", async () => {
  const { hook, page, shown, settled, lastCursor } = mount();
  await settled("ready", ["one"]);
  act(() => hook.result.current.next());
  await settled("ready", ["two"]);

  page.mockResolvedValueOnce({
    kind: "rejected",
    failure: { kind: "retryable", message: "Offline" },
  });
  act(() => hook.result.current.next());
  await settled("failed", ["two"]);
  act(() => hook.result.current.retry());
  await settled("ready", ["three"]);
  expect(lastCursor()).toBe("page-3");
  expect(shown()).toMatchObject({ pageNumber: 3, canPrevious: true });

  page.mockResolvedValueOnce({
    kind: "rejected",
    failure: { kind: "retryable", message: "Offline" },
  });
  act(() => hook.result.current.previous());
  await settled("failed", ["three"]);
  act(() => hook.result.current.retry());
  await settled("ready", ["two"]);
  expect(lastCursor()).toBe("page-2");
  expect(shown()).toMatchObject({ pageNumber: 2, canPrevious: true });

  // A denied read conceals the rows, and no earlier page is offered.
  page.mockResolvedValueOnce({
    kind: "rejected",
    failure: { kind: "authorization_lost", message: "No access" },
  });
  act(() => hook.result.current.next());
  await settled("failed", []);
  expect(shown()).toMatchObject({
    pageNumber: 1,
    canPrevious: false,
    paged: false,
  });
  expect(hook.result.current.error).toBeNull();
  act(() => hook.result.current.retry());
  await settled("ready", ["one"]);
  expect(lastCursor()).toBeNull();
});
