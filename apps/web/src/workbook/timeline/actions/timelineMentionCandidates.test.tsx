import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
  waitFor,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, expect, it, vi } from "vitest";
import {
  mentionCreationReceipt,
  mentionInspector,
  mentionReview,
  mentionWorkbookRow,
} from "../../../testing/timelineMentionTestSupport";
import {
  createWorkbookEntityCandidateReader,
  workbookEntityCandidatePolicy,
} from "../../adapters/createWorkbookEntityCandidateReader";
import { WorkbookCandidateAuthorityContext } from "../../hooks/useWorkbookCandidateDiscovery";
import { useWorkbookEntityCandidates } from "../../hooks/useWorkbookEntityCandidates";
import type { WorkbookEntityCandidatePort } from "../../ports/WorkbookEntityCandidatePort";
import { TimelineMentionActionControls } from "../components/TimelineMentionActionControls";
import { useTimelineMentionActions } from "../hooks/useTimelineMentionActions";
import {
  initialMentionCreateDraft,
  mentionCreateRequest,
} from "./timelineMentionCreationModel";
import { WorkbookTimelineMentionOperationOwner } from "./WorkbookTimelineMentionOperationOwner";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
it("Mention server search invalidates selection and exposes keyboard reachable unresolved dismissal", async () => {
  const review = mentionReview(),
    row = mentionWorkbookRow(review);
  const owner = new WorkbookTimelineMentionOperationOwner(
    review.subject.incidentId,
    { create: () => "unused" },
    { revision: () => 0, reportUncertain: vi.fn() },
    { remember: vi.fn(), settle: vi.fn(), accepted: vi.fn() },
  );
  owner.setAuthority(review.authority);
  const port: WorkbookEntityCandidatePort = {
    policy: workbookEntityCandidatePolicy,
    page: async () => ({
      kind: "accepted",
      value: {
        candidates: [
          {
            recordId: "first",
            rowVersion: 1,
            displayText: "First",
            entityType: "host",
          },
          {
            recordId: "second",
            rowVersion: 2,
            displayText: "Second",
            entityType: "host",
          },
        ],
        hasMore: false,
        nextCursor: null,
      },
    }),
  };
  function Panel() {
    const [selectedTargetId, setSelectedTargetId] = useState("");
    const actions = useTimelineMentionActions({
      owner,
      candidatePort: port,
      rowsRef: { current: [row] },
      earlierSaves: { current: Promise.resolve() },
      selectedMention: mentionInspector(review),
      selectedMentionRef: review.subject.itemRef,
      selectedRowId: review.subject.sourceRecordId,
      inspectorReviewGeneration: 0,
      inspectorAttachmentGeneration: 0,
      refreshProjection: async () => {},
      reviewSurfaceKey: "picker",
      selectedTargetId,
      setSelectedTargetId,
      presentationKey: "picker",
      presentationActive: true,
      records: { committedRecord: async () => ({ row }) },
      setInspectorMessage: vi.fn(),
    });
    return <TimelineMentionActionControls actions={actions} />;
  }
  render(<Panel />);
  const chooser = screen.getByRole("combobox", {
    name: "Search targets",
  }) as HTMLInputElement;
  fireEvent.focus(chooser);
  await screen.findByRole("option", { name: "Second" });
  // A result that fits one page draws no paging command.
  expect(screen.queryByRole("button", { name: "Next" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Previous" })).toBeNull();
  expect(screen.getByText("2 targets.")).toBeTruthy();
  fireEvent.keyDown(chooser, { key: "ArrowDown" });
  const activeOption = screen.getByRole("option", {
    name: "First",
    selected: true,
  });
  expect(chooser.getAttribute("aria-activedescendant")).toBe(activeOption.id);
  expect(screen.queryByText("Selected: First")).toBeNull();
  expect(
    (screen.getByRole("button", { name: "Resolve" }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  fireEvent.keyDown(chooser, { key: "Enter" });
  expect(screen.getByText("Selected: First")).toBeTruthy();
  fireEvent.change(chooser, { target: { value: "no match" } });
  expect(screen.queryByText("Selected: First")).toBeNull();
  expect(
    (screen.getByRole("button", { name: "Resolve" }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  fireEvent.keyDown(chooser, { key: "Escape" });
  expect(
    (
      screen.getByText("Correction and resolution")
        .parentElement as HTMLDetailsElement
    ).open,
  ).toBe(true);
  fireEvent.keyDown(chooser, { key: "Escape" });
  expect(
    (
      screen.getByText("Correction and resolution")
        .parentElement as HTMLDetailsElement
    ).open,
  ).toBe(false);
  expect(chooser.value).toBe("no match");
  fireEvent.click(screen.getByText("Correction and resolution"));
  await waitFor(() =>
    expect(
      (screen.getByRole("button", { name: "Dismiss" }) as HTMLButtonElement)
        .disabled,
    ).toBe(false),
  );
});
it("Mention candidates query eligible targets independently with contract sorting and explicit cursor pages", async () => {
  const review = mentionReview();
  const receipt = mentionCreationReceipt({
    ...review,
    draft: initialMentionCreateDraft(review.subject),
  });
  const fetch = vi.fn().mockImplementation(
    async () =>
      new Response(
        JSON.stringify({
          data: {
            incident_id: review.subject.incidentId,
            entity_type: "host",
            candidates: [
              {
                record_id: receipt.data.row.record_id,
                row_version: receipt.data.row.row_version,
                entity_type: "host",
                display_name: "Target",
              },
            ],
          },
          meta: {
            request_id: "targets",
            paging: { limit: 100, has_more: true, next_cursor: "next-page" },
          },
        }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      ),
  );
  vi.stubGlobal("fetch", fetch);
  const reader = createWorkbookEntityCandidateReader({
    apiBase: "/service",
    incidentId: review.subject.incidentId,
  });
  const result = await reader.page(
    { entityType: "host", search: "ali", cursor: null },
    new AbortController().signal,
  );
  expect(result.kind).toBe("accepted");
  const request = new URL(fetch.mock.calls[0]?.[0], "http://localhost");
  expect(request.pathname).toBe(
    `/service/api/v1/incidents/${review.subject.incidentId}/entity-candidates`,
  );
  expect(request.searchParams.get("search")).toBe("ali");
  expect(request.searchParams.get("entity_type")).toBe("host");
  expect(request.searchParams.get("limit")).toBe("100");
  expect(fetch.mock.calls[0]?.[1].body).toBeUndefined();
  await reader.page(
    { entityType: "host", search: "ali", cursor: "requested-cursor" },
    new AbortController().signal,
  );
  expect(
    new URL(fetch.mock.calls[1]?.[0], "http://localhost").searchParams.get(
      "cursor_token",
    ),
  ).toBe("requested-cursor");
});
it("Mention candidate paging retains the current page through read failure and retries the missing page", async () => {
  const first = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "host" as const,
  };
  const second = { ...first, recordId: "second", displayText: "Second" };
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: true, nextCursor: "page-2" },
    })
    .mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "retryable", message: "Offline" },
    })
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [second], hasMore: false, nextCursor: null },
    });
  const port = { page, policy: workbookEntityCandidatePolicy };
  const hook = renderHook(() =>
    useWorkbookEntityCandidates(port, "host", "mention", true),
  );
  await waitFor(() => expect(hook.result.current.phase).toBe("ready"));
  expect(hook.result.current.page).toBe(1);
  await act(() => hook.result.current.next());
  expect(hook.result.current).toMatchObject({
    phase: "failed",
    candidates: [first],
    error: "Offline",
    page: 1,
  });
  await act(() => hook.result.current.retry());
  expect(hook.result.current.candidates).toEqual([second]);
  expect(hook.result.current.page).toBe(2);
  expect(page.mock.calls.map((call) => call[0].cursor)).toEqual([
    null,
    "page-2",
    "page-2",
  ]);
});
it("Mention failed cursor-free restart retries the first page rather than the old continuation", async () => {
  const first = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "host" as const,
  };
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: true, nextCursor: "page-2" },
    })
    .mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "retryable", message: "Offline" },
    })
    .mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "retryable", message: "Restart failed" },
    })
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: false, nextCursor: null },
    });
  const port = { page, policy: workbookEntityCandidatePolicy };
  const hook = renderHook(() =>
    useWorkbookEntityCandidates(port, "host", "mention", true),
  );
  await waitFor(() => expect(hook.result.current.phase).toBe("ready"));
  await act(() => hook.result.current.next());
  await act(() => hook.result.current.restart());
  await act(() => hook.result.current.retry());
  expect(page.mock.calls.map((call) => call[0].cursor)).toEqual([
    null,
    "page-2",
    null,
    null,
  ]);
});
it("Mention retry remains connected and focused while its response is held", async () => {
  const review = mentionReview();
  const row = mentionWorkbookRow(review);
  const owner = new WorkbookTimelineMentionOperationOwner(
    review.subject.incidentId,
    { create: () => "unused" },
    { revision: () => 0, reportUncertain: vi.fn() },
    { remember: vi.fn(), settle: vi.fn(), accepted: vi.fn() },
  );
  owner.setAuthority(review.authority);
  const first = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "host" as const,
  };
  let finish:
    | ((
        value: Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>,
      ) => void)
    | undefined;
  const held = new Promise<
    Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>
  >((resolve) => {
    finish = resolve;
  });
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: true, nextCursor: "page-2" },
    })
    .mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "retryable", message: "Offline" },
    })
    .mockImplementationOnce(() => held);
  const port = { page, policy: workbookEntityCandidatePolicy };
  function Panel() {
    const [selectedTargetId, setSelectedTargetId] = useState("");
    const actions = useTimelineMentionActions({
      owner,
      candidatePort: port,
      rowsRef: { current: [row] },
      earlierSaves: { current: Promise.resolve() },
      selectedMention: mentionInspector(review),
      selectedMentionRef: review.subject.itemRef,
      selectedRowId: review.subject.sourceRecordId,
      inspectorReviewGeneration: 0,
      inspectorAttachmentGeneration: 0,
      refreshProjection: async () => {},
      reviewSurfaceKey: "retry-focus",
      selectedTargetId,
      setSelectedTargetId,
      presentationKey: "retry-focus",
      presentationActive: true,
      records: { committedRecord: async () => ({ row }) },
      setInspectorMessage: vi.fn(),
    });
    return <TimelineMentionActionControls actions={actions} />;
  }
  render(<Panel />);
  await screen.findByRole("button", { name: "Next" });
  fireEvent.click(screen.getByRole("button", { name: "Next" }));
  const retry = await screen.findByRole("button", {
    name: "Retry target read",
  });
  retry.focus();
  fireEvent.click(retry);
  await waitFor(() => expect(page).toHaveBeenCalledTimes(3));
  expect(retry.isConnected).toBe(true);
  expect(document.activeElement).toBe(retry);
  const filter = screen.getByRole("combobox", { name: "Search targets" });
  filter.focus();
  fireEvent.wheel(document);
  await act(async () => {
    finish?.({
      kind: "accepted",
      value: { candidates: [first], hasMore: false, nextCursor: null },
    });
    await held;
  });
  expect(document.activeElement).toBe(filter);
});
it("Mention scope replacement hands a removed paging command's focus to the chooser once", async () => {
  const review = mentionReview();
  const row = mentionWorkbookRow(review);
  const owner = new WorkbookTimelineMentionOperationOwner(
    review.subject.incidentId,
    { create: () => "unused" },
    { revision: () => 0, reportUncertain: vi.fn() },
    { remember: vi.fn(), settle: vi.fn(), accepted: vi.fn() },
  );
  owner.setAuthority(review.authority);
  const first = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "host" as const,
  };
  let finish:
    | ((
        value: Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>,
      ) => void)
    | undefined;
  const held = new Promise<
    Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>
  >((resolve) => {
    finish = resolve;
  });
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: true, nextCursor: "page-2" },
    })
    .mockImplementationOnce(() => held)
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: false, nextCursor: null },
    });
  const port = { page, policy: workbookEntityCandidatePolicy };
  function Panel({ scope }: { scope: string }) {
    const [selectedTargetId, setSelectedTargetId] = useState("");
    const actions = useTimelineMentionActions({
      owner,
      candidatePort: port,
      rowsRef: { current: [row] },
      earlierSaves: { current: Promise.resolve() },
      selectedMention: mentionInspector(review),
      selectedMentionRef: review.subject.itemRef,
      selectedRowId: review.subject.sourceRecordId,
      inspectorReviewGeneration: 0,
      inspectorAttachmentGeneration: 0,
      refreshProjection: async () => {},
      reviewSurfaceKey: scope,
      selectedTargetId,
      setSelectedTargetId,
      presentationKey: scope,
      presentationActive: true,
      records: { committedRecord: async () => ({ row }) },
      setInspectorMessage: vi.fn(),
    });
    return <TimelineMentionActionControls actions={actions} />;
  }
  const view = render(<Panel scope="old" />);
  const loadMore = await screen.findByRole("button", {
    name: "Next",
  });
  loadMore.focus();
  fireEvent.click(loadMore);
  await waitFor(() => expect(page).toHaveBeenCalledTimes(2));
  const select = screen.getByRole("combobox", {
    name: "Search targets",
  }) as HTMLSelectElement;
  const focusSelect = vi.spyOn(select, "focus");
  view.rerender(<Panel scope="new" />);
  await waitFor(() => expect(page).toHaveBeenCalledTimes(3));
  // The new scope draws no paging, so the chooser takes the focus Next held.
  expect(loadMore.isConnected).toBe(false);
  expect(focusSelect).toHaveBeenCalledTimes(1);
  expect(document.activeElement).toBe(select);
  await act(async () => {
    finish?.({
      kind: "rejected",
      failure: { kind: "authorization_lost", message: "Old access" },
    });
    await held;
  });
  // The retired read moves focus no further.
  expect(focusSelect).toHaveBeenCalledTimes(1);
});
it("Mention initial retry and terminal paging admit one read per activation", async () => {
  const candidate = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "identity" as const,
  };
  let finish:
    | ((
        value: Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>,
      ) => void)
    | undefined;
  const held = new Promise<
    Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>
  >((resolve) => {
    finish = resolve;
  });
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "retryable", message: "Offline" },
    })
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [candidate], hasMore: true, nextCursor: "next" },
    })
    .mockImplementationOnce(() => held);
  const port = { page, policy: workbookEntityCandidatePolicy };
  const hook = renderHook(() =>
    useWorkbookEntityCandidates(port, "identity", "initial", true),
  );
  await waitFor(() => expect(hook.result.current.phase).toBe("failed"));
  expect(hook.result.current.failedRead).toMatchObject({
    kind: "initial",
    cursor: null,
  });
  await act(() => hook.result.current.retry());
  expect(hook.result.current.candidates).toEqual([candidate]);
  await act(async () => {
    void hook.result.current.next();
    void hook.result.current.next();
  });
  expect(page).toHaveBeenCalledTimes(3);
  expect(hook.result.current.candidates).toEqual([candidate]);
  await act(async () => {
    finish?.({
      kind: "accepted",
      value: { candidates: [], hasMore: false, nextCursor: null },
    });
    await held;
  });
  expect(hook.result.current.hasMore).toBe(false);
  await act(() => hook.result.current.next());
  expect(page).toHaveBeenCalledTimes(3);
  expect(page.mock.calls.map((call) => call[0].cursor)).toEqual([
    null,
    null,
    "next",
  ]);
});
it("Mention malformed and repeated continuations require an explicit fresh chain", async () => {
  const first = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "host" as const,
  };
  const second = { ...first, recordId: "second", displayText: "Second" };
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: true, nextCursor: "page-2" },
    })
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [second], hasMore: true, nextCursor: "page-2" },
    })
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [second], hasMore: false, nextCursor: null },
    });
  const port = { page, policy: workbookEntityCandidatePolicy };
  const hook = renderHook(() =>
    useWorkbookEntityCandidates(port, "host", "chain", true, "first"),
  );
  await waitFor(() => expect(hook.result.current.phase).toBe("ready"));
  await act(() => hook.result.current.next());
  expect(hook.result.current.failure).toBe("unusable_continuation");
  expect(hook.result.current.candidates).toEqual([first]);
  await act(() => hook.result.current.restart());
  expect(hook.result.current.candidates).toEqual([second]);
  expect(hook.result.current.selected).toBeNull();
  expect(page.mock.calls.map((call) => call[0].cursor)).toEqual([
    null,
    "page-2",
    null,
  ]);
});
it("Mention server-invalid continuation retains failed identity and requires Restart", async () => {
  const first = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "host" as const,
  };
  const invalid = {
    kind: "rejected" as const,
    failure: {
      kind: "validation" as const,
      message: "Invalid cursor",
      publicCode: "invalid_pagination_request" as const,
    },
  };
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: true, nextCursor: "page-2" },
    })
    .mockResolvedValueOnce(invalid)
    .mockResolvedValueOnce(invalid);
  const port = { page, policy: workbookEntityCandidatePolicy };
  const hook = renderHook(() =>
    useWorkbookEntityCandidates(port, "host", "invalid", true),
  );
  await waitFor(() => expect(hook.result.current.phase).toBe("ready"));
  await act(() => hook.result.current.next());
  expect(hook.result.current.failure).toBe("unusable_continuation");
  expect(hook.result.current.failedRead).toMatchObject({
    kind: "continuation",
    cursor: "page-2",
  });
  await act(() => hook.result.current.retry());
  expect(hook.result.current.failure).toBe("unusable_continuation");
  expect(page.mock.calls.map((call) => call[0].cursor)).toEqual([
    null,
    "page-2",
  ]);
});
it("Mention late scope results are fenced and current authority loss conceals candidates", async () => {
  const old = {
    recordId: "old",
    rowVersion: 1,
    displayText: "Old",
    entityType: "host" as const,
  };
  const fresh = { ...old, recordId: "fresh", displayText: "Fresh" };
  let releaseOld:
    | ((
        value: Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>,
      ) => void)
    | undefined;
  const held = new Promise<
    Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>
  >((resolve) => {
    releaseOld = resolve;
  });
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockImplementationOnce(() => held)
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [fresh], hasMore: true, nextCursor: "next" },
    })
    .mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "authorization_lost", message: "No access" },
    });
  const port = { page, policy: workbookEntityCandidatePolicy };
  const onAuthorityFailure = vi.fn();
  const wrapper = ({ children }: { children: React.ReactNode }) => (
    <WorkbookCandidateAuthorityContext.Provider
      value={{
        identity: "account-incident",
        canRead: true,
        onAuthorityFailure,
      }}
    >
      {children}
    </WorkbookCandidateAuthorityContext.Provider>
  );
  const hook = renderHook(
    ({ scope }) => useWorkbookEntityCandidates(port, "host", scope, true),
    { initialProps: { scope: "old" }, wrapper },
  );
  hook.rerender({ scope: "new" });
  await waitFor(() => expect(hook.result.current.candidates).toEqual([fresh]));
  await act(async () => {
    releaseOld?.({
      kind: "accepted",
      value: { candidates: [old], hasMore: false, nextCursor: null },
    });
    await held;
  });
  expect(hook.result.current.candidates).toEqual([fresh]);
  await act(() => hook.result.current.next());
  expect(hook.result.current.failure).toBe("authority");
  expect(hook.result.current.candidates).toEqual([]);
  expect(hook.result.current.failedRead).toBeNull();
  expect(onAuthorityFailure).toHaveBeenCalledTimes(1);
});
it("Mention obsolete authority failure cannot affect a replacement entity type", async () => {
  const identity = {
    recordId: "identity",
    rowVersion: 1,
    displayText: "Identity",
    entityType: "identity" as const,
  };
  let releaseOld:
    | ((
        value: Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>,
      ) => void)
    | undefined;
  const held = new Promise<
    Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>
  >((resolve) => {
    releaseOld = resolve;
  });
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockImplementationOnce(() => held)
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [identity], hasMore: false, nextCursor: null },
    });
  const port = { page, policy: workbookEntityCandidatePolicy };
  const onAuthorityFailure = vi.fn();
  const wrapper = ({ children }: { children: React.ReactNode }) => (
    <WorkbookCandidateAuthorityContext.Provider
      value={{ identity: "same-authority", canRead: true, onAuthorityFailure }}
    >
      {children}
    </WorkbookCandidateAuthorityContext.Provider>
  );
  const hook = renderHook(
    ({ entityType }) =>
      useWorkbookEntityCandidates(port, entityType, "mention", true),
    { initialProps: { entityType: "host" as "host" | "identity" }, wrapper },
  );
  hook.rerender({ entityType: "identity" });
  await waitFor(() =>
    expect(hook.result.current.candidates).toEqual([identity]),
  );
  await act(async () => {
    releaseOld?.({
      kind: "rejected",
      failure: { kind: "authorization_lost", message: "Old access" },
    });
    await held;
  });
  expect(hook.result.current.candidates).toEqual([identity]);
  expect(onAuthorityFailure).not.toHaveBeenCalled();
});
it("Mention restart retains selected observation and search without admitting an unvalidated target", async () => {
  const review = mentionReview();
  const row = mentionWorkbookRow(review);
  const create = vi.fn(() => "unused");
  const owner = new WorkbookTimelineMentionOperationOwner(
    review.subject.incidentId,
    { create },
    { revision: () => 0, reportUncertain: vi.fn() },
    { remember: vi.fn(), settle: vi.fn(), accepted: vi.fn() },
  );
  owner.setAuthority(review.authority);
  const first = {
    recordId: "first",
    rowVersion: 1,
    displayText: "First",
    entityType: "host" as const,
  };
  const second = { ...first, recordId: "second", displayText: "Second" };
  let finish:
    | ((
        value: Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>,
      ) => void)
    | undefined;
  const held = new Promise<
    Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>
  >((resolve) => {
    finish = resolve;
  });
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockResolvedValueOnce({
      kind: "accepted",
      value: { candidates: [first], hasMore: false, nextCursor: null },
    })
    .mockImplementationOnce(() => held);
  const port = { page, policy: workbookEntityCandidatePolicy };
  function Panel() {
    const [selectedTargetId, setSelectedTargetId] = useState("");
    const actions = useTimelineMentionActions({
      owner,
      candidatePort: port,
      rowsRef: { current: [row] },
      earlierSaves: { current: Promise.resolve() },
      selectedMention: mentionInspector(review),
      selectedMentionRef: review.subject.itemRef,
      selectedRowId: review.subject.sourceRecordId,
      inspectorReviewGeneration: 0,
      inspectorAttachmentGeneration: 0,
      refreshProjection: async () => {},
      reviewSurfaceKey: "stale-selection",
      selectedTargetId,
      setSelectedTargetId,
      presentationKey: "stale-selection",
      presentationActive: true,
      records: { committedRecord: async () => ({ row }) },
      setInspectorMessage: vi.fn(),
    });
    return <TimelineMentionActionControls actions={actions} />;
  }
  render(<Panel />);
  const chooser = screen.getByRole("combobox", {
    name: "Search targets",
  }) as HTMLInputElement;
  fireEvent.focus(chooser);
  await screen.findByRole("option", { name: "First" });
  fireEvent.click(screen.getByRole("option", { name: "First" }));
  fireEvent.click(
    screen.getByRole("button", { name: "Start the target list again" }),
  );
  expect(
    (screen.getByRole("button", { name: "Resolve" }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  expect(create).not.toHaveBeenCalled();
  await act(async () => {
    finish?.({
      kind: "accepted",
      value: { candidates: [second], hasMore: false, nextCursor: null },
    });
    await held;
  });
  expect(
    (screen.getByRole("button", { name: "Resolve" }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  fireEvent.focus(chooser);
  fireEvent.click(screen.getByRole("option", { name: "Second" }));
  expect(
    (screen.getByRole("button", { name: "Resolve" }) as HTMLButtonElement)
      .disabled,
  ).toBe(false);
  expect(create).not.toHaveBeenCalled();
});
it("Mention contextual authoring seeds only display name and requires reviewed identity fields", () => {
  for (const entityType of ["host", "identity"] as const) {
    const base = mentionReview(),
      subject = {
        ...base.subject,
        entityType,
        rawText: "user@machine.example",
      };
    const draft = initialMentionCreateDraft(subject);
    expect(Object.entries(draft).filter(([, value]) => value)).toEqual([
      [`${entityType}.display_name`, subject.rawText],
    ]);
    const request = mentionCreateRequest(
      { subject, authority: base.authority, draft },
      "reviewed-create",
    );
    expect(request).not.toBeNull();
    expect(JSON.stringify(request)).not.toContain('"' + entityType + '.fqdn"');
  }
});

it("Mention search defers composition fences late results and bounds page checkpoints independently of selection", async () => {
  const page = vi
    .fn<WorkbookEntityCandidatePort["page"]>()
    .mockImplementation(async (request) => {
      const n = Number(request.cursor ?? 0);
      return {
        kind: "accepted",
        value: {
          candidates: [
            {
              recordId: `record-${n}`,
              rowVersion: 1,
              entityType: "host",
              displayText: `Page ${n}`,
            },
          ],
          hasMore: true,
          nextCursor: String(n + 1),
        },
      };
    });
  const port = { page, policy: workbookEntityCandidatePolicy };
  const hook = renderHook(() =>
    useWorkbookEntityCandidates(port, "host", "bounded", true, "record-0"),
  );
  await waitFor(() => expect(hook.result.current.phase).toBe("ready"));
  for (let n = 1; n <= 12; n++) await act(() => hook.result.current.next());
  expect(hook.result.current.candidates).toHaveLength(1);
  expect(hook.result.current.previous).toHaveLength(10);
  expect(hook.result.current.selected?.recordId).toBe("record-0");
  await act(() => hook.result.current.previousPage());
  expect(hook.result.current.candidates[0]?.recordId).toBe("record-11");
  act(() => hook.result.current.setComposing(true));
  act(() => hook.result.current.changeSearch("composed"));
  const before = page.mock.calls.length;
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 280));
  });
  expect(page).toHaveBeenCalledTimes(before);
  expect(hook.result.current.selected).toBeNull();
  act(() => hook.result.current.setComposing(false));
  await waitFor(() =>
    expect(page.mock.calls.at(-1)?.[0].search).toBe("composed"),
  );
  expect(page.mock.calls.at(-1)?.[0].cursor).toBeNull();
  let completeOld!: (
    value: Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>,
  ) => void;
  const oldRead = new Promise<
    Awaited<ReturnType<WorkbookEntityCandidatePort["page"]>>
  >((resolve) => {
    completeOld = resolve;
  });
  page.mockImplementationOnce(() => oldRead);
  act(() => hook.result.current.changeSearch("obsolete"));
  await waitFor(() =>
    expect(page.mock.calls.at(-1)?.[0].search).toBe("obsolete"),
  );
  const oldSignal = page.mock.calls.at(-1)?.[1];
  act(() => hook.result.current.changeSearch("replacement"));
  expect(oldSignal?.aborted).toBe(true);
  await waitFor(() => expect(hook.result.current.phase).toBe("ready"));
  await act(async () =>
    completeOld({
      kind: "accepted",
      value: { candidates: [], hasMore: false, nextCursor: null },
    }),
  );
  expect(hook.result.current.search).toBe("replacement");
  expect(hook.result.current.candidates[0]?.recordId).toBe("record-0");
  expect(hook.result.current.nextCursor).toBe("1");
});
