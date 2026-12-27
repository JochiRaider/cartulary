// How a unit test reaches the diagram text field. jsdom has no layout, so a
// click cannot put the caret anywhere but the text's start; a test places
// the caret through the editor and then types with the keyboard.

import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { EditorView } from "@codemirror/view";
import { fireEvent, screen } from "@testing-library/react";
import type { UserEvent } from "@testing-library/user-event";

/** The field, once the module that holds the editor has loaded. */
export const diagramTextField = () =>
  screen.findByTestId(reportBuilderTestId("diagram-text"));

function viewOf(field: HTMLElement): EditorView {
  const view = EditorView.findFromDOM(field);
  if (view === null) throw new Error("The element holds no diagram text");
  return view;
}

/** The text the field shows. */
export const diagramTextOf = (field: HTMLElement) =>
  viewOf(field).state.doc.toString();

/**
 * Moves focus to the field with the caret at an offset, the text's end when
 * none is given, or with the text from the offset to `head` selected.
 */
export function placeDiagramCaret(
  field: HTMLElement,
  offset?: number,
  head?: number,
) {
  const view = viewOf(field);
  const anchor = offset ?? view.state.doc.length;
  view.focus();
  view.dispatch({ selection: { anchor, head: head ?? anchor } });
}

/** Where the caret stands, as an offset into the text. */
export const diagramCaretOf = (field: HTMLElement) =>
  viewOf(field).state.selection.main.head;

/** Presses the mouse in the frame's blank part, outside the text. */
export function pressDiagramFrame(field: HTMLElement) {
  fireEvent.mouseDown(viewOf(field).dom);
}

/** Types at the text's end, in user-event's keyboard syntax. */
export async function typeDiagramText(
  user: UserEvent,
  field: HTMLElement,
  keys: string,
) {
  placeDiagramCaret(field);
  await user.keyboard(keys);
}

/** Replaces the whole text with a pasted one, as one change. */
export async function pasteDiagramText(
  user: UserEvent,
  field: HTMLElement,
  text: string,
) {
  placeDiagramCaret(field, 0, viewOf(field).state.doc.length);
  await user.paste(text);
}

/** The lines the field marks, as `kind:line`, top to bottom. */
export const diagramLineMarks = () =>
  screen
    .queryAllByTestId(reportBuilderTestId("diagram-line-mark"))
    .map((mark) => `${mark.dataset.kind}:${mark.dataset.line}`);
