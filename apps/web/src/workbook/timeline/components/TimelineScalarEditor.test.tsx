import { timelineScalarEditorTestId } from "@cartulary/ui-contracts";
import {
  act,
  createEvent,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { createTimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import { TimelineScalarEditor } from "./TimelineScalarEditor";

it("TimelineScalarEditor preserves controlled draft read-only presence and commit behavior", () => {
  const onBlurCommit = vi.fn();
  const registry = createTimelineEditorDraftRegistry();
  const onDraftChange = vi.fn((rowKey, field, surface, value, input) =>
    registry.setDraft(
      { rowKey, field, surface },
      value,
      undefined,
      input !== undefined,
    ),
  );
  const onEditModeChange = vi.fn();
  const registerInput = vi.fn();
  const dataTestId = timelineScalarEditorTestId({
    fieldKey: "timeline.activity_synopsis_text",
    recordId: "record-1",
    surface: "grid",
  });
  const props = {
    committedValue: "Committed",
    shownValue: "Committed",
    editorDraftRegistry: registry,
    controlId: "timeline-editor-test",
    dataTestId,
    field: "activitySynopsisText" as const,
    onBlurCommit,
    onDraftChange,
    onEditModeChange,
    onFocusAnchor: vi.fn(),
    onFocusRecord: vi.fn(),
    onKeyCommit: vi.fn(),
    presenceFieldKey: "timeline.activity_synopsis_text",
    registerInput,
    rowKey: "record-1",
    rowRecordId: "record-1",
  };
  const { rerender } = render(<TimelineScalarEditor {...props} />);
  const input = screen.getByTestId(dataTestId) as HTMLTextAreaElement;

  fireEvent.focus(input);
  fireEvent.input(input, { target: { value: "Draft" } });
  fireEvent.blur(input);
  expect(onDraftChange).toHaveBeenCalledWith(
    "record-1",
    "activitySynopsisText",
    "grid",
    "Draft",
    { composing: false, pasteCompleted: false },
  );
  expect(onBlurCommit).toHaveBeenCalledWith(
    "record-1",
    "activitySynopsisText",
    "grid",
    "Draft",
  );
  expect(onEditModeChange).toHaveBeenCalledWith(
    "record-1",
    "timeline.activity_synopsis_text",
    true,
  );
  expect(onEditModeChange).toHaveBeenCalledWith(
    "record-1",
    "timeline.activity_synopsis_text",
    false,
  );

  const findInput = document.createElement("input");
  findInput.dataset.gridEditorExternalAction = "true";
  document.body.append(findInput);
  onBlurCommit.mockClear();
  fireEvent.focus(input);
  fireEvent.input(input, { target: { value: "Unfinished exact draft" } });
  fireEvent.blur(input, { relatedTarget: findInput });
  expect(onBlurCommit).not.toHaveBeenCalled();
  expect(input.value).toBe("Unfinished exact draft");
  findInput.remove();
  fireEvent.input(input, { target: { value: "Draft" } });
  fireEvent.focus(input);
  input.setSelectionRange(0, input.value.length);
  const pasteEvent = new Event("paste", {
    bubbles: true,
    cancelable: true,
  });
  Object.defineProperty(pasteEvent, "clipboardData", {
    value: { getData: () => "Native paste" },
  });
  fireEvent(input, pasteEvent);
  expect(pasteEvent.defaultPrevented).toBe(false);
  expect(input.value).toBe("Draft");
  // This only verifies the notification boundary. Real insertion, caret and
  // browser history are asserted by the production clipboard regression.
  fireEvent.input(input, {
    target: { value: "Native paste" },
    inputType: "insertFromPaste",
  });
  expect(onDraftChange).toHaveBeenLastCalledWith(
    "record-1",
    "activitySynopsisText",
    "grid",
    "Native paste",
    { composing: false, pasteCompleted: true },
  );
  const copy = new Event("copy", { bubbles: true, cancelable: true });
  fireEvent(input, copy);
  expect(copy.defaultPrevented).toBe(false);
  const cut = new Event("cut", { bubbles: true, cancelable: true });
  fireEvent(input, cut);
  expect(cut.defaultPrevented).toBe(false);
  const oversized = new Event("paste", { bubbles: true, cancelable: true });
  Object.defineProperty(oversized, "clipboardData", {
    value: { getData: () => "x".repeat(8 * 1024 * 1024 + 1) },
  });
  fireEvent(input, oversized);
  expect(oversized.defaultPrevented).toBe(true);
  expect(screen.getByRole("alert").textContent).toContain("8 MiB");
  fireEvent.blur(input);

  registry.setDraft(
    { rowKey: "record-1", field: "activitySynopsisText", surface: "grid" },
    "Controlled",
  );
  rerender(<TimelineScalarEditor {...props} readOnly />);
  expect(input.value).toBe("Controlled");
  onDraftChange.mockClear();
  fireEvent.input(input, { target: { value: "Ignored" } });
  expect(onDraftChange).not.toHaveBeenCalled();
  expect(input.readOnly).toBe(true);

  // Opened on a cell whose write is on its way, an editor starts with the
  // text the cell shows. The refusal of that write leaves the text alone; a
  // newly saved value replaces it while nothing is typed.
  const pendingTestId = `${dataTestId}-pending`;
  const opened = {
    ...props,
    dataTestId: pendingTestId,
    rowKey: "record-3",
    rowRecordId: "record-3",
  };
  const pending = render(
    <TimelineScalarEditor {...opened} shownValue="On its way" />,
  );
  const open = screen.getByTestId(pendingTestId) as HTMLTextAreaElement;
  expect(open.value).toBe("On its way");
  pending.rerender(<TimelineScalarEditor {...opened} />);
  expect(open.value).toBe("On its way");
  pending.rerender(
    <TimelineScalarEditor
      {...opened}
      committedValue="From a peer"
      shownValue="From a peer"
    />,
  );
  expect(open.value).toBe("From a peer");
  pending.unmount();

  // Once edited, the editor does not go back to the text it opened with: a
  // settled draft leaves the saved value.
  const draft = {
    rowKey: opened.rowKey,
    field: "activitySynopsisText" as const,
    surface: "grid" as const,
  };
  render(<TimelineScalarEditor {...opened} shownValue="On its way" />);
  const edited = screen.getByTestId(pendingTestId) as HTMLTextAreaElement;
  fireEvent.input(edited, { target: { value: "Typed" } });
  expect(edited.value).toBe("Typed");
  act(() => registry.deleteDraft(draft));
  expect(edited.value).toBe("Committed");
});

it("TimelineScalarEditor leaves managed departure to the grid owner", () => {
  const onCloseGridEditor = vi.fn();
  const onDraftChange = vi.fn();
  const onKeyCommit = vi.fn();
  const registry = createTimelineEditorDraftRegistry();
  const dataTestId = timelineScalarEditorTestId({
    fieldKey: "timeline.analyst_text",
    recordId: "record-2",
    surface: "grid",
  });
  render(
    <TimelineScalarEditor
      committedValue={"Saved\r\nsecond line"}
      shownValue={"Saved\r\nsecond line"}
      controlId="managed-editor"
      dataTestId={dataTestId}
      editorDraftRegistry={registry}
      field="analystText"
      onBlurCommit={vi.fn()}
      onCloseGridEditor={onCloseGridEditor}
      onDraftChange={onDraftChange}
      onEditModeChange={vi.fn()}
      onFocusAnchor={vi.fn()}
      onFocusRecord={vi.fn()}
      onKeyCommit={onKeyCommit}
      presenceFieldKey="timeline.analyst_text"
      registerInput={vi.fn()}
      rowKey="record-2"
      rowRecordId="record-2"
    />,
  );
  const input = screen.getByTestId(dataTestId) as HTMLTextAreaElement;
  // Every Timeline text field stores line endings exactly. Its control holds
  // them, and Alt+Enter adds one where the caret is.
  expect(input.tagName).toBe("TEXTAREA");
  expect(input.rows).toBe(1);
  expect(input.value).toBe("Saved\nsecond line");
  input.focus();
  input.setSelectionRange(input.value.length, input.value.length);
  const lineBreak = createEvent.keyDown(input, { key: "Enter", altKey: true });
  fireEvent(input, lineBreak);
  expect(lineBreak.defaultPrevented).toBe(true);
  expect(onKeyCommit).not.toHaveBeenCalled();
  expect(onDraftChange).toHaveBeenLastCalledWith(
    "record-2",
    "analystText",
    "grid",
    "Saved\r\nsecond line\n",
    { composing: false, pasteCompleted: false },
  );
  // Every other chord goes to the key owner, Shift+Enter among them.
  fireEvent.keyDown(input, { key: "Enter", shiftKey: true });
  for (const key of ["Enter", "Tab"] as const)
    for (const modifier of ["ctrlKey", "metaKey"] as const)
      fireEvent.keyDown(input, { key, [modifier]: true });
  fireEvent.keyDown(input, { key: "Tab", altKey: true });
  expect(onCloseGridEditor).not.toHaveBeenCalled();
  expect(onKeyCommit).toHaveBeenCalledTimes(6);
  expect(input.value).toBe("Saved\nsecond line");
  // The control holds line feeds only. What the editor reports keeps the
  // stored line ending that the edit did not change.
  expect(onKeyCommit).toHaveBeenLastCalledWith(
    expect.anything(),
    "record-2",
    "analystText",
    "grid",
    "Saved\r\nsecond line",
  );
  fireEvent.input(input, { target: { value: "Saved\nsecond line!" } });
  expect(onDraftChange).toHaveBeenLastCalledWith(
    "record-2",
    "analystText",
    "grid",
    "Saved\r\nsecond line!",
    { composing: false, pasteCompleted: false },
  );
});
