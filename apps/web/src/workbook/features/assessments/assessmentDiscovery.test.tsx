import { assessmentCreateControlTestId } from "@cartulary/ui-contracts";
import {
  assessmentsViewSchemaId,
  requireViewContract,
} from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
  waitFor,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createAssessmentCandidateReader } from "../../adapters/createAssessmentCandidateReader";
import { useWorkbookCandidateDiscovery } from "../../hooks/useWorkbookCandidateDiscovery";
import {
  type AssessmentCreateDraft,
  initialAssessmentDraft,
} from "../../models/assessmentWorkbookModel";
import { emptyWorkbookQueryState } from "../../models/workbookQuery";
import {
  AssessmentSubjectPicker,
  AssessmentSupportPicker,
} from "./AssessmentDiscovery";
import type { AssessmentCandidateReadPort } from "./assessmentCandidatePort";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
const query = emptyWorkbookQueryState();
const candidate = (recordId: string) => ({
  recordId,
  displayText: `Record ${recordId}`,
});
const page = (ids: string[], nextCursor: string | null = null) => ({
  kind: "accepted" as const,
  value: {
    candidates: ids.map(candidate),
    hasMore: nextCursor !== null,
    nextCursor,
  },
});

function expectCandidatePageStatus(message: string | RegExp) {
  expect(
    screen
      .getAllByRole("status")
      .filter((node) =>
        typeof message === "string"
          ? node.textContent?.includes(message)
          : message.test(node.textContent ?? ""),
      ),
  ).toHaveLength(1);
}
// A result that fits one page states its count alone; a paged one says the
// count is of this page.
const onePage = /^\d+ candidates?\.$/u;
const onePageOfMore = /^\d+ candidates? on this page\.$/u;

describe("Assessment discovery", () => {
  it("updates only the exact equal-label subject draft and clears to query focus on an empty page", async () => {
    const user = userEvent.setup();
    const label = "Long subject label with complete authorized context ".repeat(
      6,
    );
    const subjects = vi
      .fn()
      .mockResolvedValueOnce({
        kind: "accepted",
        value: {
          candidates: ["a", "b"].map((recordId) => ({
            recordId,
            displayText: label,
          })),
          hasMore: true,
          nextCursor: "next",
        },
      })
      .mockResolvedValue(page([]));
    const update = vi.fn();
    const reader = { subjects, support: vi.fn() };
    function Subject() {
      const [draft, setDraft] = useState(
        initialAssessmentDraft(requireViewContract(assessmentsViewSchemaId)),
      );
      return (
        <AssessmentSubjectPicker
          reader={reader}
          draft={draft}
          disabled={false}
          revision={0}
          update={(change) => {
            update(change(draft));
            setDraft(change);
          }}
        />
      );
    }
    render(<Subject />);
    const b = await screen.findByRole("radio", { name: `${label.trim()} (b)` });
    await user.click(b);
    expect(update).toHaveBeenLastCalledWith(
      expect.objectContaining({
        subjectRecordId: "b",
        subjectDisplayText: label,
      }),
    );
    expect(subjects).toHaveBeenCalledTimes(1);
    await user.click(screen.getByRole("button", { name: "Next" }));
    await screen.findByText("No candidates match this query.");
    expect(screen.getByText("b")).toBeTruthy();
    const remove = screen.getByRole("button", {
      name: /^Remove selected Subject/,
    });
    remove.focus();
    await user.keyboard(" ");
    expect(update).toHaveBeenLastCalledWith(
      expect.objectContaining({ subjectRecordId: "" }),
    );
    expect(document.activeElement).toBe(
      screen.getByText("Subject ordering and filters"),
    );
  });
  it("stages typed boolean support filters without changing selected identities", async () => {
    const user = userEvent.setup();
    const support = vi
      .fn()
      .mockResolvedValueOnce(page(["a", "b"]))
      .mockResolvedValue(page(["b"]));
    const update = vi.fn();
    render(
      <AssessmentSupportPicker
        reader={{ subjects: vi.fn(async () => page([])), support }}
        draft={initialAssessmentDraft(
          requireViewContract(assessmentsViewSchemaId),
        )}
        disabled={false}
        revision={0}
        update={update}
      />,
    );
    await user.click(screen.getByRole("button", { name: "Choose support" }));
    await screen.findByRole("checkbox", { name: "Record a (a)" });
    await user.click(screen.getByRole("checkbox", { name: "Record a (a)" }));
    await user.click(
      screen.getByText("Timeline support candidates ordering and filters"),
    );
    await user.selectOptions(
      screen.getByLabelText("Timeline support candidates filter field"),
      "timeline.has_evidence",
    );
    await user.selectOptions(
      screen.getByLabelText("Timeline support candidates equality operand"),
      "values",
    );
    await user.click(screen.getByRole("checkbox", { name: "false" }));
    await user.click(screen.getByRole("button", { name: "Add filter" }));
    expect(support).toHaveBeenCalledTimes(1);
    expect(update).not.toHaveBeenCalled();
    await user.click(
      screen.getByRole("button", { name: "Apply candidate query" }),
    );
    await waitFor(() => expect(support).toHaveBeenCalledTimes(2));
    expect(support.mock.calls[1]?.[0].queryState.filters).toEqual([
      { fieldKey: "timeline.has_evidence", op: "eq", arg: { values: [false] } },
    ]);
    expect(
      screen.getByRole("button", {
        name: /Remove selected Timeline support candidates Record a/,
      }),
    ).toBeTruthy();
    await user.click(
      screen.getByRole("button", { name: "Apply support selection" }),
    );
    expect(
      update.mock.calls[0]?.[0](
        initialAssessmentDraft(requireViewContract(assessmentsViewSchemaId)),
      ).supportRecordIds,
    ).toEqual(["a"]);
  });
  it("keeps support identities independent from enum draft staging failed reads and cancellation", async () => {
    const user = userEvent.setup();
    const support = vi
      .fn()
      .mockResolvedValue(page([]))
      .mockResolvedValueOnce(page(["a", "b"], "next"))
      .mockResolvedValueOnce(page(["c"]))
      .mockResolvedValueOnce({
        kind: "rejected",
        failure: { kind: "retryable", message: "Unavailable" },
      })
      .mockResolvedValueOnce(page([]));
    const reader: AssessmentCandidateReadPort = {
      subjects: vi.fn(async () => page([])),
      support,
    };
    const update = vi.fn();
    const draft = {
      ...initialAssessmentDraft(requireViewContract(assessmentsViewSchemaId)),
      supportRecordIds: ["saved"],
      supportDisplayText: { saved: "Saved support" },
    };
    render(
      <AssessmentSupportPicker
        reader={reader}
        draft={draft}
        disabled={false}
        revision={0}
        update={update}
      />,
    );
    await user.click(screen.getByRole("button", { name: "Choose support" }));
    await screen.findByRole("checkbox", { name: "Record a (a)" });
    screen.getByRole("group", {
      name: "Timeline support candidates",
    });
    await user.click(screen.getByRole("checkbox", { name: "Record a (a)" }));
    await user.click(screen.getByRole("button", { name: "Next" }));
    await screen.findByRole("checkbox", { name: "Record c (c)" });
    await user.click(screen.getByRole("checkbox", { name: "Record c (c)" }));
    await user.click(
      screen.getByText("Timeline support candidates ordering and filters"),
    );
    await user.selectOptions(
      screen.getByLabelText("Timeline support candidates filter field"),
      "timeline.activity_time_pair_state",
    );
    await user.selectOptions(
      screen.getByLabelText("Timeline support candidates filter value"),
      "disabled",
    );
    await user.click(screen.getByRole("button", { name: "Add filter" }));
    expect(support).toHaveBeenCalledTimes(2);
    expect(update).not.toHaveBeenCalled();
    await user.click(
      screen.getByRole("button", { name: "Apply candidate query" }),
    );
    await waitFor(() => expect(support).toHaveBeenCalledTimes(3));
    expect(update).not.toHaveBeenCalled();
    expect(
      screen.getByRole("button", {
        name: /Remove selected Timeline support candidates Record a/,
      }),
    ).toBeTruthy();
    expect(
      screen.getByRole("button", {
        name: /Remove selected Timeline support candidates Record c/,
      }),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Retry candidates" }));
    await waitFor(() => expect(support).toHaveBeenCalledTimes(4));
    expect(
      screen.getByRole("button", {
        name: /Remove selected Timeline support candidates Record a/,
      }),
    ).toBeTruthy();
    await user.click(
      screen.getByRole("button", { name: "Cancel support selection" }),
    );
    expect(update).not.toHaveBeenCalled();
    expect(draft.supportRecordIds).toEqual(["saved"]);
    await user.click(screen.getByRole("button", { name: "Choose support" }));
    expect(
      screen.queryByRole("button", {
        name: /Remove selected Timeline support candidates Record a/,
      }),
    ).toBeNull();
    expect(update).not.toHaveBeenCalled();
  });
  it("keeps the direct shared support Refresh control focused during a held read", async () => {
    let finish!: (
      value: Awaited<ReturnType<AssessmentCandidateReadPort["support"]>>,
    ) => void;
    const held = new Promise<
      Awaited<ReturnType<AssessmentCandidateReadPort["support"]>>
    >((resolve) => {
      finish = resolve;
    });
    const support = vi
      .fn()
      .mockResolvedValueOnce(page(["a"], "next"))
      .mockImplementationOnce(() => held);
    const reader: AssessmentCandidateReadPort = {
      subjects: vi.fn(async () => page([])),
      support,
    };
    const update = vi.fn();
    const draft = initialAssessmentDraft(
      requireViewContract(assessmentsViewSchemaId),
    );
    const user = userEvent.setup();
    render(
      <AssessmentSupportPicker
        reader={reader}
        draft={draft}
        disabled={false}
        revision={0}
        update={update}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Choose support" }));
    await waitFor(() => expect(support).toHaveBeenCalledTimes(1));
    await screen.findByRole("checkbox", { name: "Record a (a)" });
    const refresh = screen.getByRole("button", { name: "Refresh candidates" });
    refresh.focus();
    await user.keyboard("{Enter}");
    expect(refresh.isConnected).toBe(true);
    expect(document.activeElement).toBe(refresh);
    expect(refresh.getAttribute("aria-busy")).toBe("true");
    expect(refresh.getAttribute("aria-disabled")).toBe("true");
    expect(refresh.hasAttribute("disabled")).toBe(false);
    expect(update).not.toHaveBeenCalled();
    await act(async () => finish(page(["a"])));
    expect(document.activeElement).toBe(refresh);
    expect(update).not.toHaveBeenCalled();
    fireEvent.click(
      screen.getByRole("button", { name: "Cancel support selection" }),
    );
    expect(update).not.toHaveBeenCalled();
  });
  it("reads only the authorized selected view and reduces minimal Timeline rows with opaque paging", async () => {
    const fetch = vi.fn(
      async (_url: unknown, _init: RequestInit) =>
        new Response(
          JSON.stringify({
            data: {
              incident_id: "00000000-0000-4000-8000-000000000001",
              view_schema_id: "cartulary.view.timeline.v2",
              rows: [
                {
                  record_id: "00000000-0000-4000-8000-000000000102",
                  row_version: 1,
                  cells: {
                    "timeline.activity_synopsis_text": {
                      value: "Readable support",
                    },
                  },
                },
              ],
            },
            meta: {
              request_id: "query",
              query: {
                filters: [],
                sort: [
                  ...requireViewContract("cartulary.view.timeline.v2")
                    .defaultSort,
                ].map((item) => ({
                  field_key: item.fieldKey,
                  direction: item.direction,
                })),
              },
              paging: {
                limit: 100,
                has_more: true,
                next_cursor: "opaque-next",
              },
            },
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        ),
    );
    vi.stubGlobal("fetch", fetch);
    const reader = createAssessmentCandidateReader({
      apiBase: undefined,
      incidentId: "00000000-0000-4000-8000-000000000001",
    });
    const result = await reader.support({
      queryState: query,
      cursor: "opaque-first",
      signal: new AbortController().signal,
    });
    expect(result).toEqual({
      kind: "accepted",
      value: {
        candidates: [
          {
            recordId: "00000000-0000-4000-8000-000000000102",
            displayText: "Readable support",
          },
        ],
        hasMore: true,
        nextCursor: "opaque-next",
        canonicalQuery: {
          filters: [],
          sort: [
            ...requireViewContract("cartulary.view.timeline.v2").defaultSort,
          ],
        },
      },
    });
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(String(fetch.mock.calls[0]?.[0])).toContain(
      "cartulary.view.timeline.v2/query",
    );
    expect(JSON.parse(String(fetch.mock.calls[0]?.[1].body))).toMatchObject({
      limit: 100,
      cursor_token: "opaque-first",
    });
    fetch.mockRejectedValueOnce(new TypeError("Network disconnected"));
    const failedInput = {
      queryState: query,
      cursor: "opaque-next",
      signal: new AbortController().signal,
    };
    expect(await reader.support(failedInput)).toMatchObject({
      kind: "rejected",
      failure: { kind: "retryable" },
    });
    expect(fetch.mock.calls.at(-1)?.[1].body).toContain("opaque-next");
  });

  it("keeps failed pages distinct from empty results and retries the same cursor without losing prior candidates", async () => {
    const read = vi
      .fn()
      .mockResolvedValueOnce(page(["a"], "next"))
      .mockResolvedValueOnce({
        kind: "rejected",
        failure: { kind: "retryable", message: "Read failed" },
      })
      .mockResolvedValueOnce(page(["b"]));
    const { result } = renderHook(() =>
      useWorkbookCandidateDiscovery(read, query, "assessment-test", 0),
    );
    await waitFor(() => expect(result.current.page).not.toBeNull());
    await act(() => result.current.controller.next());
    expect(result.current.failure).not.toBeNull();
    expect(result.current.page?.candidates).toEqual([candidate("a")]);
    await act(() => result.current.controller.retry());
    expect(read.mock.calls[1]?.[0].cursor).toBe("next");
    expect(read.mock.calls[2]?.[0].cursor).toBe("next");
    expect(result.current.page?.candidates).toEqual([candidate("b")]);
  });

  it("rejects cyclic paging and ignores an obsolete filter response", async () => {
    let finish!: (value: ReturnType<typeof page>) => void;
    const read = vi
      .fn()
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            finish = resolve;
          }),
      )
      .mockResolvedValueOnce(page(["new"], "cycle"))
      .mockResolvedValueOnce(page(["ignored"], "cycle"));
    const { result, rerender } = renderHook(
      ({ revision }) =>
        useWorkbookCandidateDiscovery(read, query, "assessment-test", revision),
      { initialProps: { revision: 0 } },
    );
    rerender({ revision: 1 });
    await waitFor(() => expect(result.current.page).not.toBeNull());
    await act(async () => finish(page(["old"])));
    expect(result.current.page?.candidates).toEqual([candidate("new")]);
    await act(() => result.current.controller.next());
    expect(result.current.failure).not.toBeNull();
    expect(result.current.failure?.message).toContain("paging changed");
  });

  it("preserves an explicitly selected subject absent from refreshed candidate pages", async () => {
    const reader: AssessmentCandidateReadPort = {
      subjects: vi.fn(async () => page(["other"])),
      support: vi.fn(async () => page([])),
    };
    const update = vi.fn();
    const draft = {
      ...initialAssessmentDraft(requireViewContract(assessmentsViewSchemaId)),
      subjectRecordId: "selected",
      subjectDisplayText: "Selected subject",
    };
    render(
      <AssessmentSubjectPicker
        reader={reader}
        draft={draft}
        disabled={false}
        revision={0}
        update={update}
      />,
    );
    await waitFor(() => expectCandidatePageStatus(onePage));
    expect(screen.queryByRole("radio", { checked: true })).toBeNull();
    expect(
      screen.getByRole("button", {
        name: "Remove selected Subject Selected subject",
      }),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Refresh candidates" }));
    await waitFor(() => expect(reader.subjects).toHaveBeenCalledTimes(2));
    expect(update).not.toHaveBeenCalled();
  });

  it("keeps subject intent across ordering filters paging and empty refreshes", async () => {
    const subjects = vi
      .fn()
      .mockResolvedValueOnce(page(["selected"], "next"))
      .mockResolvedValueOnce(page(["other"]))
      .mockResolvedValue(page([]));
    const reader: AssessmentCandidateReadPort = {
      subjects,
      support: vi.fn(async () => page([])),
    };
    const update = vi.fn();
    const draft = {
      ...initialAssessmentDraft(requireViewContract(assessmentsViewSchemaId)),
      subjectRecordId: "selected",
      subjectDisplayText: "Selected subject",
    };
    render(
      <AssessmentSubjectPicker
        reader={reader}
        draft={draft}
        disabled={false}
        revision={0}
        update={update}
      />,
    );
    await waitFor(() => expectCandidatePageStatus(onePageOfMore));
    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    await waitFor(() => expect(subjects).toHaveBeenCalledTimes(2));
    expect(subjects.mock.calls[1]?.[1].cursor).toBe("next");
    fireEvent.change(screen.getByLabelText("Subject order"), {
      target: { value: "host.display_name:desc" },
    });
    expect(subjects).toHaveBeenCalledTimes(2);
    fireEvent.click(
      screen.getByRole("button", { name: "Apply candidate query" }),
    );
    await waitFor(() => expectCandidatePageStatus("No candidates match"));
    expect(subjects.mock.calls[2]?.[1].queryState.sort).toEqual([
      { fieldKey: "host.display_name", direction: "desc" },
    ]);
    fireEvent.change(screen.getByLabelText("Subject filter field"), {
      target: { value: "host.host_state" },
    });
    const filter = screen.getByLabelText("Subject filter value");
    fireEvent.change(filter, { target: { value: "canonical" } });
    expect(subjects).toHaveBeenCalledTimes(3);
    fireEvent.click(screen.getByRole("button", { name: "Add filter" }));
    fireEvent.click(
      screen.getByRole("button", { name: "Apply candidate query" }),
    );
    await waitFor(() => expectCandidatePageStatus("No candidates match"));
    await waitFor(() => expect(subjects).toHaveBeenCalledTimes(4));
    await waitFor(() =>
      expect(
        screen
          .getByRole("button", { name: "Refresh candidates" })
          .hasAttribute("disabled"),
      ).toBe(false),
    );
    fireEvent.click(screen.getByRole("button", { name: "Refresh candidates" }));
    await waitFor(() => expect(subjects).toHaveBeenCalledTimes(5));
    expect(screen.queryByRole("radio", { checked: true })).toBeNull();
    expect(
      screen.getByRole("button", {
        name: "Remove selected Subject Selected subject",
      }),
    ).toBeTruthy();
    expect(update).not.toHaveBeenCalled();
  });

  it("stages support selection and cancels with Escape without changing the draft", async () => {
    const reader: AssessmentCandidateReadPort = {
      subjects: vi.fn(async () => page([])),
      support: vi.fn(async () => page(["a", "b"])),
    };
    const update = vi.fn();
    const draft: AssessmentCreateDraft = {
      ...initialAssessmentDraft(requireViewContract(assessmentsViewSchemaId)),
      supportRecordIds: ["a"],
    };
    // The picker sits inside a draft that closes on Escape.
    const draftKeyDown = vi.fn();
    render(
      // biome-ignore lint/a11y/noStaticElementInteractions: stands in for the draft's key handler.
      <div onKeyDown={draftKeyDown}>
        <AssessmentSupportPicker
          reader={reader}
          draft={draft}
          disabled={false}
          revision={0}
          update={update}
        />
      </div>,
    );
    const trigger = screen.getByRole("button", { name: "Choose support" });
    fireEvent.click(trigger);
    // The list says it is still being read until its first page arrives.
    expect(
      screen
        .getByTestId(assessmentCreateControlTestId("support-refs"))
        .getAttribute("aria-busy"),
    ).toBe("true");
    await waitFor(() => expectCandidatePageStatus(onePage));
    const select = screen.getByTestId(
      assessmentCreateControlTestId("support-refs"),
    );
    expect(select.hasAttribute("aria-busy")).toBe(false);
    const [first, second] = Array.from(select.querySelectorAll("input"));
    if (!first || !second) throw new Error("Expected two support candidates.");
    fireEvent.click(first);
    fireEvent.click(second);
    fireEvent.keyDown(select, { key: "Escape" });
    expect(update).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(trigger);
    expect(draftKeyDown).not.toHaveBeenCalled();
    // With the chooser open and focus still on its trigger, Escape closes the
    // chooser and never reaches the draft, even while the list is loading.
    fireEvent.click(trigger);
    fireEvent.keyDown(trigger, { key: "Escape" });
    expect(
      screen.queryByTestId(assessmentCreateControlTestId("support-refs")),
    ).toBeNull();
    expect(draftKeyDown).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(trigger);
    expect(update).not.toHaveBeenCalled();
    // With the chooser closed, the trigger leaves Escape to the draft.
    fireEvent.keyDown(trigger, { key: "Escape" });
    expect(draftKeyDown).toHaveBeenCalledTimes(1);
    fireEvent.click(trigger);
    await waitFor(() => expectCandidatePageStatus(onePage));
    fireEvent.click(
      screen.getByRole("button", { name: "Apply support selection" }),
    );
    expect(update.mock.calls[0]?.[0](draft).supportRecordIds).toEqual(["a"]);
  });
});
