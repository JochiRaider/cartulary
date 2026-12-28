import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ComponentProps, type KeyboardEvent, useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";

import DiagramTextField from "./DiagramTextField";
import {
  diagramCaretOf,
  diagramLineMarks,
  diagramTextField,
  diagramTextOf,
  placeDiagramCaret,
  pressDiagramFrame,
  typeDiagramText,
} from "./diagramTextTestSupport";

afterEach(cleanup);

type FieldProps = ComponentProps<typeof DiagramTextField>;

// The field as the drawer holds it: a name, a message that describes it, a
// control after it, and an owner that hears the keys the field leaves alone.
function renderField(options: {
  readonly text: string;
  readonly marks?: FieldProps["marks"];
  readonly invalid?: boolean;
  readonly refuses?: (text: string) => boolean;
}) {
  const changes: string[] = [];
  const left = vi.fn();
  const escapes: boolean[] = [];
  const controls: {
    setText: (text: string) => void;
    setMarks: (marks: FieldProps["marks"]) => void;
    setDescribed: (described: boolean) => void;
  } = { setText: () => {}, setMarks: () => {}, setDescribed: () => {} };
  function Owner() {
    const [text, setText] = useState(options.text);
    const [marks, setMarks] = useState(
      options.marks ?? { invalid: null, unread: null },
    );
    const [described, setDescribed] = useState(true);
    Object.assign(controls, { setText, setMarks, setDescribed });
    const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
      if (event.key === "Escape") escapes.push(event.defaultPrevented);
    };
    return (
      <aside onKeyDown={onKeyDown}>
        <span id="name">Mermaid text</span>
        <DiagramTextField
          describedBy={described ? "message" : null}
          invalid={options.invalid === true}
          labelledBy="name"
          marks={marks}
          onChange={(value) => {
            if (options.refuses?.(value)) return false;
            changes.push(value);
            setText(value);
            return true;
          }}
          onLeave={left}
          value={text}
        />
        <p id="message">Line 2 does not parse.</p>
        <button type="button">Next</button>
      </aside>
    );
  }
  const view = render(<Owner />);
  return { ...view, changes, left, escapes, controls };
}

const entries = () =>
  within(screen.getByRole("listbox"))
    .getAllByRole("option")
    .map((option) => option.textContent);
const chosen = () =>
  within(screen.getByRole("listbox"))
    .getAllByRole("option")
    .filter((option) => option.getAttribute("aria-selected") === "true")
    .map((option) => option.textContent);

describe("diagram text field", () => {
  it("is a named and described multiline text field that shows each line's number outside its text, and passes on typing, a refusal and the deck's own changes", async () => {
    const user = userEvent.setup();
    const field = renderField({
      text: "flowchart LR\n  A --> B\n  B --> C",
      invalid: true,
      refuses: (text) => text.includes("!"),
    });
    const text = await diagramTextField();
    expect(screen.getByLabelText("Mermaid text")).toBe(text);
    expect(text.getAttribute("role")).toBe("textbox");
    expect(text.getAttribute("aria-multiline")).toBe("true");
    expect(text.getAttribute("aria-describedby")).toBe("message");
    expect(text.getAttribute("aria-invalid")).toBe("true");
    // The control layer paints the frame around the library's view: the
    // element that holds the view is the field's host (Design §13.2).
    expect(text.closest("[data-ct-field]")?.getAttribute("data-ct-field")).toBe(
      "host",
    );
    expect(text.closest(".cm-editor")?.parentElement).toBe(
      text.closest("[data-ct-field]"),
    );
    field.controls.setDescribed(false);
    await vi.waitFor(() =>
      expect(text.hasAttribute("aria-describedby")).toBe(false),
    );

    // Each line's number, beside the lines and outside the field's text.
    const numbers = [
      ...field.container.querySelectorAll<HTMLElement>(
        ".cm-lineNumbers .cm-gutterElement",
      ),
    ]
      .filter((number) => number.style.visibility !== "hidden")
      .map((number) => number.textContent);
    expect(numbers).toEqual(["1", "2", "3"]);
    const gutters = field.container.querySelector(".cm-gutters");
    expect(gutters?.getAttribute("aria-hidden")).toBe("true");
    expect(text.contains(gutters)).toBe(false);
    expect(text.textContent).toBe("flowchart LR  A --> B  B --> C");
    expect(diagramTextOf(text)).toBe("flowchart LR\n  A --> B\n  B --> C");

    // A press in the frame's blank part moves focus to the text with the
    // caret at its end, as in any text box.
    expect(document.activeElement).not.toBe(text);
    pressDiagramFrame(text);
    expect(document.activeElement).toBe(text);
    expect(diagramCaretOf(text)).toBe(diagramTextOf(text).length);

    // The field's undo holds the analyst's typing only: with nothing typed
    // it takes nothing back, the deck's own change included.
    field.controls.setText("flowchart LR\n  A --> B\n  B --> X");
    await vi.waitFor(() => expect(diagramTextOf(text)).toMatch(/X$/));
    placeDiagramCaret(text);
    await user.keyboard("{Control>}z{/Control}");
    expect(diagramTextOf(text)).toMatch(/X$/);
    field.controls.setText("flowchart LR\n  A --> B\n  B --> C");
    await vi.waitFor(() => expect(diagramTextOf(text)).toMatch(/C$/));
    expect(field.changes).toEqual([]);

    // Typing reaches the owner one change at a time; a new line keeps the
    // indentation of the line it ends.
    await typeDiagramText(user, text, "D{Enter}C");
    expect(field.changes).toEqual([
      "flowchart LR\n  A --> B\n  B --> CD",
      "flowchart LR\n  A --> B\n  B --> CD\n  ",
      "flowchart LR\n  A --> B\n  B --> CD\n  C",
    ]);
    // A change the owner refuses is not shown.
    await user.keyboard("!");
    expect(diagramTextOf(text)).toBe(
      "flowchart LR\n  A --> B\n  B --> CD\n  C",
    );
    expect(field.changes).toHaveLength(3);

    // The deck's own change is shown without being reported back, and the
    // caret keeps its place before it.
    placeDiagramCaret(text, 9);
    field.controls.setText("flowchart LR\n  A --> B\n  B --> CD\n  C --> E");
    await vi.waitFor(() =>
      expect(diagramTextOf(text)).toBe(
        "flowchart LR\n  A --> B\n  B --> CD\n  C --> E",
      ),
    );
    expect(field.changes).toHaveLength(3);
    await user.keyboard("X");
    expect(field.changes.at(-1)).toBe(
      "flowchartX LR\n  A --> B\n  B --> CD\n  C --> E",
    );
    // The field's undo takes back the analyst's typing, not the deck's change.
    await user.keyboard("{Control>}z{/Control}");
    expect(field.changes.at(-1)).toBe(
      "flowchart LR\n  A --> B\n  B --> CD\n  C --> E",
    );

    // Focus leaving the text is reported; the field going away is not.
    expect(field.left).not.toHaveBeenCalled();
    await user.tab();
    expect(field.left).toHaveBeenCalledTimes(1);
    placeDiagramCaret(text);
    field.unmount();
    expect(field.left).toHaveBeenCalledTimes(1);
  });

  it("marks the line a fault names and the first line the drawing editor cannot read with a marker beside the line's number, one mark a line, and no line the text does not hold", async () => {
    const field = renderField({
      text: "flowchart LR\n  A --> B\n  B --x\n  C",
      marks: { invalid: 3, unread: null },
    });
    const text = await diagramTextField();
    const lines = () =>
      [...text.querySelectorAll(".cm-line")].map((line) =>
        [...line.classList].filter((name) => name.includes("--")).join(" "),
      );
    const numbers = () =>
      [
        ...field.container.querySelectorAll<HTMLElement>(
          ".cm-lineNumbers .cm-gutterElement",
        ),
      ]
        .filter((number) => number.style.visibility !== "hidden")
        .map((number) =>
          [...number.classList]
            .filter((name) => name.startsWith("rb-"))
            .join(" "),
        );
    expect(diagramLineMarks()).toEqual(["invalid:3"]);
    expect(lines()).toEqual(["", "", "rb-diagram-line--invalid", ""]);
    expect(numbers()).toEqual(["", "", "rb-diagram-number--invalid", ""]);
    // The marker stands in the gutter, outside the field's text.
    const mark = field.container.querySelector(".rb-diagram-mark");
    expect(mark?.closest(".cm-gutters")).not.toBeNull();
    expect(mark?.classList.contains("rb-diagram-mark--invalid")).toBe(true);

    const marked = async (
      marks: FieldProps["marks"],
      expected: readonly string[],
    ) => {
      field.controls.setMarks(marks);
      await vi.waitFor(() => expect(diagramLineMarks()).toEqual(expected));
    };
    await marked({ invalid: null, unread: 2 }, ["unread:2"]);
    expect(lines()).toEqual(["", "rb-diagram-line--unread", "", ""]);
    expect(numbers()).toEqual(["", "rb-diagram-number--unread", "", ""]);
    await marked({ invalid: 4, unread: 2 }, ["unread:2", "invalid:4"]);
    // One line takes one mark: the fault's.
    await marked({ invalid: 2, unread: 2 }, ["invalid:2"]);
    expect(lines()).toEqual(["", "rb-diagram-line--invalid", "", ""]);
    // A line the text does not hold takes none.
    await marked({ invalid: 5, unread: 0 }, []);
    await marked({ invalid: null, unread: null }, []);
    expect(lines()).toEqual(["", "", "", ""]);
    // A mark stays on its line number as the text changes above it.
    await marked({ invalid: 3, unread: null }, ["invalid:3"]);
    field.controls.setText("flowchart LR\n  A --> B");
    await vi.waitFor(() => expect(diagramLineMarks()).toEqual([]));
  });

  it("suggests in a list that leaves focus in the text: no entry is chosen on opening, the arrow keys choose, Enter then inserts and otherwise ends the line, Space types a space, and Escape closes the list and nothing else", async () => {
    const user = userEvent.setup();
    const field = renderField({ text: "" });
    const text = await diagramTextField();

    // Typing a word that begins an entry opens the list; typing narrows it.
    await typeDiagramText(user, text, "s");
    await screen.findByRole("listbox");
    expect(entries()).toEqual(["sequenceDiagram", "stateDiagram-v2", "sankey"]);
    expect(screen.getByRole("listbox").getAttribute("aria-label")).toBe(
      "Suggestions",
    );
    expect(chosen()).toEqual([]);
    expect(document.activeElement).toBe(text);
    await user.keyboard("t");
    await vi.waitFor(() => expect(entries()).toEqual(["stateDiagram-v2"]));
    // No entry is chosen, so Enter ends the line.
    await user.keyboard("{Enter}");
    expect(diagramTextOf(text)).toBe("st\n");
    await vi.waitFor(() => expect(screen.queryByRole("listbox")).toBeNull());

    // Deleting opens no list; typing does. The arrow keys choose an entry,
    // and focus stays in the text.
    await user.keyboard("{Backspace}{Backspace}{Backspace}");
    expect(diagramTextOf(text)).toBe("");
    await user.keyboard("s");
    await screen.findByRole("listbox");
    expect(entries()).toEqual(["sequenceDiagram", "stateDiagram-v2", "sankey"]);
    await user.keyboard("{ArrowDown}");
    expect(chosen()).toEqual(["sequenceDiagram"]);
    await user.keyboard("{ArrowDown}{ArrowDown}{ArrowUp}");
    expect(chosen()).toEqual(["stateDiagram-v2"]);
    expect(document.activeElement).toBe(text);
    expect(text.getAttribute("aria-activedescendant")).toBe(
      within(screen.getByRole("listbox")).getByRole("option", {
        name: "stateDiagram-v2",
      }).id,
    );
    await user.keyboard("{Enter}");
    expect(diagramTextOf(text)).toBe("stateDiagram-v2");
    await vi.waitFor(() => expect(screen.queryByRole("listbox")).toBeNull());

    // Space types a space even with an entry chosen.
    await user.keyboard("{Enter}  Idle --> Moving{Enter}M");
    await screen.findByRole("listbox");
    expect(entries()).toEqual(["Moving"]);
    await user.keyboard("{ArrowDown} ");
    expect(diagramTextOf(text)).toBe(
      "stateDiagram-v2\n  Idle --> Moving\n  M ",
    );
    await vi.waitFor(() => expect(screen.queryByRole("listbox")).toBeNull());

    // Escape closes the list and does nothing else; without a list it is
    // left for the field's owner.
    await user.keyboard("{Backspace}{Backspace}M");
    await screen.findByRole("listbox");
    expect(field.escapes).toEqual([]);
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("listbox")).toBeNull();
    expect(field.escapes).toEqual([true]);
    expect(diagramTextOf(text)).toBe("stateDiagram-v2\n  Idle --> Moving\n  M");
    expect(document.activeElement).toBe(text);
    await user.keyboard("{Escape}");
    expect(field.escapes).toEqual([true, false]);

    // Asked for with Ctrl+Space, the list opens on an empty word.
    await user.keyboard("{Backspace}");
    expect(screen.queryByRole("listbox")).toBeNull();
    await user.keyboard("{Control>} {/Control}");
    await screen.findByRole("listbox");
    expect(entries()).toEqual(["Idle", "Moving"]);
    expect(chosen()).toEqual([]);
    await user.keyboard("{Escape}");

    // After icon: in a flowchart box's form, the deck icon list.
    field.controls.setText("flowchart LR\n  ws[WS-207]@{ icon: se");
    await vi.waitFor(() => expect(diagramTextOf(text)).toMatch(/icon: se$/));
    await typeDiagramText(user, text, "r");
    await screen.findByRole("listbox");
    expect(entries()).toEqual(["server", "service-account"]);
    await user.keyboard("{ArrowDown}{Enter}");
    expect(diagramTextOf(text)).toBe(
      'flowchart LR\n  ws[WS-207]@{ icon: "deck:server"',
    );
  });

  it("leaves Tab and Shift+Tab to move focus and inserts nothing for them, with the suggestion list open or closed", async () => {
    const user = userEvent.setup();
    const field = renderField({ text: "fl" });
    const text = await diagramTextField();
    const next = screen.getByRole("button", { name: "Next" });
    placeDiagramCaret(text);
    await user.tab();
    expect(document.activeElement).toBe(next);
    expect(diagramTextOf(text)).toBe("fl");
    await user.tab({ shift: true });
    expect(document.activeElement).toBe(text);
    await user.tab({ shift: true });
    expect(document.activeElement).not.toBe(text);
    expect(diagramTextOf(text)).toBe("fl");

    // With the list open and an entry chosen, Tab still inserts nothing.
    placeDiagramCaret(text);
    await user.keyboard("o");
    await screen.findByRole("listbox");
    await user.keyboard("{ArrowDown}");
    expect(chosen()).toEqual(["flowchart"]);
    await user.tab();
    expect(document.activeElement).toBe(next);
    expect(diagramTextOf(text)).toBe("flo");
    expect(field.changes).toEqual(["flo"]);
  });
});
