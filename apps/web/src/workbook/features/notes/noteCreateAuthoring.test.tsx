import { requireViewContract } from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
} from "@testing-library/react";
import { useSyncExternalStore } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import type { WorkbookMutationAuthority } from "../../mutations/workbookMutationAuthority";
import { useGenericCreateDraft } from "../generic/useGenericCreateDraft";
import { NoteCreateContext } from "./NoteCreateContext";
import { NoteCreateForm } from "./NoteCreateForm";
import { NoteSourceControl } from "./NoteSourceControl";
import {
  type NoteCreateReader,
  noteCreateView,
  noteFeature,
  noteSourceViews,
  prepareNote,
} from "./noteCreateModel";
import { useNoteCreateAttachment } from "./useNoteCreateAttachment";
import { WorkbookNoteCreateOwner } from "./WorkbookNoteCreateOwner";

// The registry declares the record-linked Note command on several surfaces.
const firstNoteSource = required(noteSourceViews[0]);
const secondNoteSource = required(noteSourceViews[1]);

afterEach(cleanup);
const authority: WorkbookMutationAuthority = {
  actorId: "actor",
  incidentId: "incident",
  sessionIdentity: "session",
  role: "editor",
  closed: false,
};
const token = Symbol("test");
const confirmedAuthority = () =>
  ownerAuthorityPortFake({ read: async () => authority });
function fixture(view = firstNoteSource) {
  const owner = new WorkbookNoteCreateOwner(
    "incident",
    { create: () => "txn" },
    confirmedAuthority(),
  );
  owner.setAuthority(authority);
  const reader: NoteCreateReader = {
    verifyNote: vi.fn(async () => {}),
    availableViews: vi.fn(async () => ({
      kind: "accepted" as const,
      value: noteSourceViews,
    })),
    page: vi.fn(async () => ({
      kind: "accepted" as const,
      value: { candidates: [], hasMore: false, nextCursor: null },
    })),
  };
  owner.configure(reader);
  const subject = {
    subject: {
      kind: "live" as const,
      recordId: "source",
      viewSchemaId: view,
      rowVersion: 1,
      label: "Original source",
      surfaceLabel: requireViewContract(view).title,
    },
    cells: {},
  };
  const feature = noteFeature(view);
  if (!feature) throw new Error("Expected Note feature");
  expect(
    owner.begin(subject, feature, { kind: "view_schema", id: view }, token),
  ).toBe(true);
  return { owner, reader, subject, feature };
}
describe("Note authoring", () => {
  it("detaches inspector presentations without retargeting and shares retained fields with the Notes grid", () => {
    const { owner, subject, feature } = fixture();
    owner.discard();
    let sheet = {
      kind: "view_schema" as const,
      id: firstNoteSource,
    };
    const hook = renderHook(
      ({ source, open }) => ({
        attachment: useNoteCreateAttachment(source, open),
        grid: useGenericCreateDraft(
          requireViewContract(noteCreateView),
          authority.actorId,
        ),
      }),
      {
        initialProps: { source: subject, open: true },
        wrapper: ({ children }) => (
          <NoteCreateContext.Provider value={{ owner, sheetRef: sheet }}>
            {children}
          </NoteCreateContext.Provider>
        ),
      },
    );
    act(() => {
      hook.result.current.attachment.begin(feature);
      owner.update("note.body", "unfinished");
    });
    hook.rerender({
      source: { ...subject, subject: { ...subject.subject, rowVersion: 2 } },
      open: true,
    });
    expect(hook.result.current.attachment.workflow).not.toBeNull();
    expect(owner.getSnapshot().draft?.source?.rowVersion).toBe(1);
    hook.rerender({
      source: {
        ...subject,
        subject: { ...subject.subject, recordId: "other" },
      },
      open: true,
    });
    expect(hook.result.current.attachment.workflow).toBeNull();
    expect(owner.getSnapshot().draft?.source?.recordId).toBe("source");
    sheet = { kind: "view_schema", id: noteCreateView };
    hook.rerender({ source: subject, open: false });
    expect(hook.result.current.grid[0]).toEqual({ "note.body": "unfinished" });
    act(() =>
      hook.result.current.grid[1]((draft) => ({ ...draft, "note.title": "" })),
    );
    expect(owner.getSnapshot().draft?.values).toEqual({
      "note.title": "",
      "note.body": "unfinished",
    });
    hook.unmount();
    expect(owner.getSnapshot().draft?.source?.recordId).toBe("source");
  });
  it("captures all four contextual sources and preserves the ordinary sheet draft boundary", () => {
    for (const view of noteSourceViews) {
      const { owner } = fixture(view);
      expect(owner.getSnapshot().draft?.source).toMatchObject({
        recordId: "source",
        viewSchemaId: view,
        rowVersion: 1,
      });
      expect(owner.getSnapshot().draft?.values).toEqual({});
    }
    const owner = new WorkbookNoteCreateOwner(
      "incident",
      { create: () => "txn" },
      confirmedAuthority(),
    );
    owner.setAuthority(authority);
    expect(
      owner.beginSheet({ kind: "view_schema", id: noteCreateView }, token),
    ).toBe(true);
    expect(owner.getSnapshot().draft?.source).toBeNull();
  });
  it("retains raw fields and source across versions, detach, source replacement, and explicit clearing", () => {
    const { owner, subject, feature } = fixture();
    owner.update("note.title", "Draft");
    owner.update("note.body", "unfinished\nbody");
    owner.update("note.tags", "local");
    owner.observe("source", 2);
    owner.detach(token);
    expect(owner.getSnapshot().draft?.source?.rowVersion).toBe(1);
    expect(
      owner.begin(
        { ...subject, subject: { ...subject.subject, recordId: "other" } },
        feature,
        { kind: "view_schema", id: firstNoteSource },
        Symbol(),
      ),
    ).toBe(false);
    owner.resume(token);
    owner.changeSource({
      recordId: "replacement",
      viewSchemaId: secondNoteSource,
      rowVersion: 4,
      label: "Replacement",
    });
    expect(owner.getSnapshot().draft?.source?.recordId).toBe("replacement");
    owner.changeSource(null);
    expect(owner.getSnapshot().draft?.values).toEqual({
      "note.title": "Draft",
      "note.body": "unfinished\nbody",
      "note.tags": "local",
    });
    expect(owner.getSnapshot().draft?.source).toBeNull();
    owner.discard();
    expect(
      owner.beginSheet({ kind: "view_schema", id: noteCreateView }, token),
    ).toBe(true);
  });
  it("normalizes title body and tags while preserving omission and explicit clearing", () => {
    const { owner } = fixture();
    owner.update("note.title", "\u2003Cafe\u0301\u2003");
    let draft = required(owner.getSnapshot().draft);
    expect(prepareNote(draft, "txn").request).toEqual({
      client_txn_id: "txn",
      "note.title": "Café",
    });
    owner.update("note.title", "");
    owner.update("note.body", " \r\nBody\rtext\t \u2003");
    owner.update("note.tags", " e\u0301 \n second ");
    draft = required(owner.getSnapshot().draft);
    expect(prepareNote(draft, "txn").request).toEqual({
      client_txn_id: "txn",
      "note.title": "",
      "note.body": "Body\ntext",
      "note.tags": {
        kind: "collection_actions_v1",
        actions: [
          { op: "add_tag", tag_name: "é" },
          { op: "add_tag", tag_name: "second" },
        ],
      },
    });
    owner.update("note.tags", "");
    expect(
      prepareNote(required(owner.getSnapshot().draft), "txn").request,
    ).not.toHaveProperty("note.tags");
    expect(owner.getSnapshot().draft?.values["note.body"]).toContain("\r");
  });
  it("rejects source-only tags-only whitespace controls and scalar overflow without destroying raw input", () => {
    const { owner } = fixture();
    expect(owner.validate()).toBe(false);
    owner.update("note.tags", "tag");
    owner.update("note.body", "\u2003 \n");
    expect(owner.validate()).toBe(false);
    for (const raw of [
      "title\u0000",
      "\tTitle",
      "x".repeat(513),
      "😀".repeat(513),
    ]) {
      owner.update("note.title", raw);
      expect(owner.validate()).toBe(false);
      expect(owner.getSnapshot().draft?.values["note.title"]).toBe(raw);
    }
    owner.update("note.title", "😀".repeat(512));
    expect(owner.validate()).toBe(true);
    owner.update("note.body", "x".repeat(16385));
    expect(owner.validate()).toBe(false);
    owner.update("note.body", "ok");
    owner.update("note.tags", "x".repeat(65));
    expect(owner.validate()).toBe(false);
  });
  it("conceals retained work on suspension and retires it on account replacement", () => {
    const { owner } = fixture();
    owner.update("note.title", "private");
    owner.suspend();
    expect(owner.getSnapshot().draft).toBeNull();
    owner.update("note.title", "obsolete callback");
    owner.setAuthority({ ...authority, sessionIdentity: "renewed" });
    expect(owner.getSnapshot().draft?.values["note.title"]).toBe("private");
    owner.closeIncident();
    expect(owner.canSubmit()).toBe(false);
    owner.setAuthority({ ...authority, role: "viewer" });
    expect(owner.getSnapshot().draft?.values["note.title"]).toBe("private");
    owner.setAuthority({ ...authority, actorId: "replacement" });
    expect(owner.getSnapshot().draft).toBeNull();
  });
  it("restores a suspended form in place without moving focus and focuses only an explicit open", () => {
    const { owner } = fixture();
    owner.update("note.title", "Retained");
    function Host() {
      const state = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
      return (
        <>
          <button type="button">Elsewhere</button>
          {state.draft && state.attachment === token ? (
            <NoteCreateForm
              owner={owner}
              attachment={token}
              onSubmit={vi.fn()}
            />
          ) : null}
        </>
      );
    }
    render(<Host />);
    const form = () =>
      required(
        screen.getByDisplayValue("Retained").closest("section[aria-label]"),
      );
    expect(form().contains(document.activeElement)).toBe(true);
    const elsewhere = screen.getByRole("button", { name: "Elsewhere" });
    elsewhere.focus();
    act(() => owner.suspend());
    expect(screen.queryByDisplayValue("Retained")).toBeNull();
    act(() => owner.setAuthority(authority));
    expect(owner.getSnapshot().attachment).toBe(token);
    expect(
      form().querySelector("fieldset")?.getAttribute("aria-disabled"),
    ).toBeNull();
    expect(document.activeElement).toBe(elsewhere);
    act(() => owner.suspend());
    act(() => owner.setAuthority({ ...authority, role: "viewer" }));
    expect(
      form().querySelector("fieldset")?.getAttribute("aria-disabled"),
    ).toBe("true");
    expect(document.activeElement).toBe(elsewhere);
    // Resuming a detached draft is an explicit open, so focus follows it.
    act(() => owner.setAuthority(authority));
    act(() => owner.detach(token));
    expect(screen.queryByDisplayValue("Retained")).toBeNull();
    act(() => owner.resume(token));
    expect(form().contains(document.activeElement)).toBe(true);
  });
  it("exposes invalid input accessibly in the shared Note form", () => {
    const { owner } = fixture();
    render(
      <NoteCreateForm
        owner={owner}
        attachment={token}
        onSubmit={() => owner.validate()}
      />,
    );
    fireEvent.change(screen.getByLabelText("Title"), {
      target: { value: "invalid\u0001" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Create linked note" }));
    expect(screen.getByLabelText("Title").getAttribute("aria-invalid")).toBe(
      "true",
    );
    expect(screen.getByRole("alert").textContent).toContain("control");
    fireEvent.click(screen.getByRole("button", { name: "Close draft" }));
    expect(owner.getSnapshot().draft?.values["note.title"]).toBe(
      "invalid\u0001",
    );
  });
  it("stages paged source selection, retains off-page identity, and restores focus on cancel", async () => {
    const { owner, reader } = fixture();
    vi.mocked(reader.page).mockImplementation(async (input) => ({
      kind: "accepted" as const,
      value: {
        candidates: [
          {
            recordId: input.cursor ? "second" : "first",
            displayText: input.cursor
              ? "Second"
              : "First long source label with complete retained investigation context and an unbroken_identifier_that_must_wrap_in_the_inspector",
            viewSchemaId: input.source.viewSchemaId ?? null,
            row: {
              record_id: input.cursor ? "second" : "first",
              row_version: 3,
              cells: {},
            },
          },
        ],
        hasMore: !input.cursor,
        nextCursor: input.cursor ? null : "page2",
      },
    }));
    const onChange = vi.fn();
    const picker = render(
      <NoteSourceControl
        targetKey={"note-test"}
        source={required(owner.getSnapshot().draft).source}
        reader={reader}
        revision={0}
        disabled={false}
        onChange={onChange}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Choose source" }));
    await screen.findByRole("radio", {
      name: "First long source label with complete retained investigation context and an unbroken_identifier_that_must_wrap_in_the_inspector (first)",
    });
    expect(
      screen.getByRole("button", {
        name: "Remove selected Note source Original source",
      }),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    await screen.findByRole("radio", { name: "Second (second)" });
    fireEvent.click(screen.getByRole("radio", { name: /\(second\)$/ }));
    fireEvent.change(screen.getByLabelText("Source sheet"), {
      target: { value: secondNoteSource },
    });
    picker.rerender(
      <NoteSourceControl
        targetKey={"note-test"}
        source={required(owner.getSnapshot().draft).source}
        reader={reader}
        revision={1}
        disabled={false}
        onChange={onChange}
      />,
    );
    await screen.findByRole("radio", {
      name: "First long source label with complete retained investigation context and an unbroken_identifier_that_must_wrap_in_the_inspector (first)",
    });
    expect(
      (screen.getByLabelText("Source sheet") as HTMLSelectElement).value,
    ).toBe(secondNoteSource);
    expect(onChange).not.toHaveBeenCalled();
    fireEvent.keyDown(screen.getByLabelText("Note source"), { key: "Escape" });
    expect(onChange).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Choose source" }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Choose source" }));
    await screen.findByRole("radio", {
      name: "First long source label with complete retained investigation context and an unbroken_identifier_that_must_wrap_in_the_inspector (first)",
    });
    fireEvent.click(screen.getByRole("radio", { name: /\(first\)$/ }));
    fireEvent.click(screen.getByRole("button", { name: "Apply source" }));
    expect(onChange).toHaveBeenCalledWith({
      recordId: "first",
      viewSchemaId: firstNoteSource,
      rowVersion: 3,
      label:
        "First long source label with complete retained investigation context and an unbroken_identifier_that_must_wrap_in_the_inspector",
    });
  });
  it("distinguishes discovery failures from successful empty pages and supports retry", async () => {
    const { reader } = fixture();
    vi.mocked(reader.availableViews).mockRejectedValueOnce(
      new Error("offline"),
    );
    render(
      <NoteSourceControl
        targetKey={"note-test"}
        source={null}
        reader={reader}
        revision={0}
        disabled={false}
        onChange={() => {}}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Choose source" }));
    await screen.findByRole("button", { name: "Retry surfaces" });
    expect(screen.queryByText("No available source sheets.")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Retry surfaces" }));
    await screen.findByText("No candidates match this query.");
    expect(reader.availableViews).toHaveBeenCalledTimes(2);
  });
});

function required<T>(value: T | null | undefined): T {
  if (value == null) throw new Error("Required fixture value");
  return value;
}
