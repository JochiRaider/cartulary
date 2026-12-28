import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  Button,
  ButtonLink,
  Checkbox,
  Chip,
  DisclosureSummary,
  FieldGroup,
  FieldLabel,
  FieldLabelText,
  FileInput,
  IconButton,
  InformationChip,
  Menu,
  MenuItem,
  MenuItems,
  MenuPanel,
  PicturePart,
  Radio,
  Select,
  Tab,
  TextArea,
  TextField,
  tabListKeyTarget,
} from "./controls";

afterEach(cleanup);

describe("control layer components", () => {
  it("move a tablist's keys over its available tabs", () => {
    const all = [true, true, true];
    expect(
      ["ArrowRight", "ArrowLeft", "Home", "End", "Enter", "ArrowDown"].map(
        (key) => tabListKeyTarget(key, 2, all),
      ),
    ).toEqual([0, 1, 0, 2, null, null]);
    // A disabled tab is passed over, by the arrows and at both ends.
    expect(tabListKeyTarget("ArrowRight", 0, [true, false, true])).toBe(2);
    expect(tabListKeyTarget("ArrowLeft", 0, [true, true, false])).toBe(1);
    expect(tabListKeyTarget("Home", 2, [false, true, true])).toBe(1);
    expect(tabListKeyTarget("End", 0, [true, true, false])).toBe(1);
    // With one available tab the keys stay on it, and with none they do nothing.
    expect(tabListKeyTarget("ArrowRight", 0, [true, false])).toBe(0);
    expect(tabListKeyTarget("Home", 0, [false, false])).toBeNull();
  });

  it("name their family and tone, default to a plain button and keep the caller's layout", () => {
    render(
      <>
        <Button tone="primary" style={{ minInlineSize: "8rem" }}>
          Save
        </Button>
        <Button tone="danger" type="submit">
          Delete
        </Button>
        <IconButton label="Copy Analyst" tone="danger">
          x
        </IconButton>
        <IconButton label="Edit Analyst">y</IconButton>
        <Tab role="tab" aria-selected="true">
          Timeline
        </Tab>
        <MenuItem role="menuitem">Rename</MenuItem>
        <MenuItem role="menuitem" tone="destructive">
          Delete view
        </MenuItem>
        <Button tone="secondary" size="compact">
          Fit
        </Button>
        <Chip>Analyst: Mira</Chip>
        <Chip tone="unresolved">Unresolved host: srv-01</Chip>
        <InformationChip tone="dismissed" role="note" aria-label="Alias">
          srv-old
        </InformationChip>
        <InformationChip role="note" aria-label="Tag">
          phishing
        </InformationChip>
        <ButtonLink tone="secondary" href="/sources/1">
          Download source
        </ButtonLink>
        <details>
          <DisclosureSummary>Technical details</DisclosureSummary>
        </details>
      </>,
    );
    const paint = (name: string, role = "button") => {
      const element = screen.getByRole(role, { name });
      return [
        element.getAttribute("data-ct-control"),
        element.getAttribute("data-ct-tone"),
        element.getAttribute("type"),
      ];
    };
    expect(paint("Save")).toEqual(["button", "primary", "button"]);
    expect(paint("Delete")).toEqual(["button", "danger", "submit"]);
    expect(paint("Copy Analyst")).toEqual(["icon_button", "danger", "button"]);
    expect(paint("Edit Analyst")).toEqual(["icon_button", "default", "button"]);
    expect(paint("Timeline", "tab")).toEqual(["tab", "default", "button"]);
    // A tab is selected or current. A toggle is a button, and the compiler
    // keeps the tab family from serving as one.
    // @ts-expect-error A tab takes no aria-pressed.
    const pressedTab = <Tab aria-pressed="true">Bold</Tab>;
    expect(pressedTab.type).toBe(Tab);
    expect(paint("Rename", "menuitem")).toEqual([
      "menu_item",
      "default",
      "button",
    ]);
    expect(paint("Delete view", "menuitem")).toEqual([
      "menu_item",
      "destructive",
      "button",
    ]);
    expect(paint("Analyst: Mira")).toEqual(["chip", "neutral", "button"]);
    expect(paint("Unresolved host: srv-01")).toEqual([
      "chip",
      "unresolved",
      "button",
    ]);
    // A chip that is read names its tone and is not a control.
    for (const [name, tone] of [
      ["Alias", "dismissed"],
      ["Tag", "neutral"],
    ] as const) {
      const read = screen.getByRole("note", { name });
      expect([
        read.tagName,
        read.getAttribute("data-ct-chip"),
        read.hasAttribute("data-ct-control"),
        read.hasAttribute("data-ct-tone"),
      ]).toEqual(["SPAN", tone, false, false]);
    }
    // A size is named beside the tone and only when one is asked for.
    expect(
      screen.getByRole("button", { name: "Fit" }).getAttribute("data-ct-size"),
    ).toBe("compact");
    expect(
      screen.getByRole("button", { name: "Save" }).hasAttribute("data-ct-size"),
    ).toBe(false);
    // A link and a disclosure take a button's paint and keep their own element.
    const link = screen.getByRole("link", { name: "Download source" });
    expect([
      link.tagName,
      link.getAttribute("data-ct-control"),
      link.getAttribute("data-ct-tone"),
      link.hasAttribute("type"),
    ]).toEqual(["A", "button", "secondary", false]);
    const summary = screen.getByText("Technical details");
    expect([
      summary.tagName,
      summary.getAttribute("data-ct-control"),
      summary.getAttribute("data-ct-tone"),
    ]).toEqual(["SUMMARY", "button", "quiet"]);
    expect(
      screen.getByRole("button", { name: "Save" }).style.minInlineSize,
    ).toBe("8rem");
    expect(
      screen
        .getByRole("button", { name: "Copy Analyst" })
        .getAttribute("title"),
    ).toBe("Copy Analyst");
    // A picture part is a plain button of its kind and of no family, and
    // keeps the caller's layout and class.
    cleanup();
    const stray = { "data-ct-picture-part": "marker" };
    render(
      <PicturePart
        kind="thumbnail"
        aria-label="Slide 1"
        className="entry"
        style={{ inlineSize: "4rem" }}
        {...stray}
      />,
    );
    const part = screen.getByRole("button", { name: "Slide 1" });
    expect([
      part.getAttribute("data-ct-picture-part"),
      part.hasAttribute("data-ct-control"),
      part.getAttribute("type"),
      part.className,
      part.style.inlineSize,
    ]).toEqual(["thumbnail", false, "button", "entry", "4rem"]);
  });

  it("do not let a caller's attributes replace the family or tone", () => {
    const stray = { "data-ct-control": "tab", "data-ct-tone": "primary" };
    render(
      <Button tone="quiet" {...stray}>
        Columns
      </Button>,
    );
    const button = screen.getByRole("button", { name: "Columns" });
    expect(button.getAttribute("data-ct-control")).toBe("button");
    expect(button.getAttribute("data-ct-tone")).toBe("quiet");
  });

  it("hold a pending command in place: busy, unavailable, a tab stop and deaf to activation", () => {
    const pressed: string[] = [];
    render(
      <form
        onSubmit={(event) => {
          event.preventDefault();
          pressed.push("form");
        }}
      >
        {/* Its own request outranks any other reason to be unavailable. */}
        <Button
          tone="primary"
          type="submit"
          pending
          disabled
          onClick={() => pressed.push("save")}
        >
          Save
        </Button>
        <IconButton label="Refresh" pending onClick={() => pressed.push("r")}>
          r
        </IconButton>
        <Button tone="secondary" onClick={() => pressed.push("idle")}>
          Idle
        </Button>
        <Button tone="secondary" disabled pending={false}>
          Unavailable
        </Button>
        {/* @ts-expect-error A caller says `pending`; only the layer writes the busy state. */}
        <Button tone="quiet" aria-busy={true}>
          Stray
        </Button>
        {/* @ts-expect-error Design gives a menu item no loading state. */}
        <MenuItem role="menuitem" pending>
          Rename
        </MenuItem>
      </form>,
    );
    const save = screen.getByRole<HTMLButtonElement>("button", {
      name: "Save",
    });
    const held = [
      save,
      screen.getByRole<HTMLButtonElement>("button", { name: "Refresh" }),
    ];
    for (const command of held) {
      expect([
        command.disabled,
        command.getAttribute("aria-busy"),
        command.getAttribute("aria-disabled"),
        command.hasAttribute("pending"),
      ]).toEqual([false, "true", "true", false]);
      command.focus();
      expect(document.activeElement).toBe(command);
      fireEvent.click(command);
    }
    // Neither its handler ran nor, for the submit button, its form's.
    expect(pressed).toEqual([]);
    const idle = screen.getByRole<HTMLButtonElement>("button", {
      name: "Idle",
    });
    expect([
      idle.disabled,
      idle.hasAttribute("aria-busy"),
      idle.hasAttribute("aria-disabled"),
    ]).toEqual([false, false, false]);
    fireEvent.click(idle);
    expect(pressed).toEqual(["idle"]);
    const unavailable = screen.getByRole<HTMLButtonElement>("button", {
      name: "Unavailable",
    });
    expect([
      unavailable.disabled,
      unavailable.hasAttribute("aria-busy"),
    ]).toEqual([true, false]);
  });

  it("hold a control that becomes unavailable while focused until focus departs", () => {
    const pressed: string[] = [];
    function Probe({ off }: { readonly off: boolean }) {
      return (
        <>
          <Button
            tone="primary"
            disabled={off}
            onClick={() => pressed.push("Save")}
          >
            Save
          </Button>
          <IconButton
            label="Refresh"
            disabled={off}
            onClick={() => pressed.push("Refresh")}
          >
            r
          </IconButton>
          <Tab role="tab" disabled={off} onClick={() => pressed.push("Hosts")}>
            Hosts
          </Tab>
          <MenuItem
            role="menuitem"
            disabled={off}
            onClick={() => pressed.push("Rename")}
          >
            Rename
          </MenuItem>
          <Chip disabled={off} onClick={() => pressed.push("Tag")}>
            Tag
          </Chip>
          <Button tone="secondary">Elsewhere</Button>
          {/* @ts-expect-error A caller says `disabled`; only the layer writes the unavailable state. */}
          <Button tone="quiet" aria-disabled={true}>
            Stray
          </Button>
        </>
      );
    }
    const { container, rerender } = render(<Probe off={false} />);
    const controls = [
      screen.getByRole<HTMLButtonElement>("button", { name: "Save" }),
      screen.getByRole<HTMLButtonElement>("button", { name: "Refresh" }),
      screen.getByRole<HTMLButtonElement>("tab", { name: "Hosts" }),
      screen.getByRole<HTMLButtonElement>("menuitem", { name: "Rename" }),
      screen.getByRole<HTMLButtonElement>("button", { name: "Tag" }),
    ];
    const elsewhere = screen.getByRole<HTMLButtonElement>("button", {
      name: "Elsewhere",
    });
    const state = (control: HTMLButtonElement) => [
      control.disabled,
      control.getAttribute("aria-disabled"),
    ];
    for (const control of controls) {
      // Available: a tab stop that says nothing about being unavailable.
      expect(state(control)).toEqual([false, null]);
      act(() => control.focus());
      rerender(<Probe off />);
      // It holds focus, so it stays focusable, says unavailable and acts on nothing.
      expect(document.activeElement).toBe(control);
      expect(state(control)).toEqual([false, "true"]);
      fireEvent.click(control);
      // The others do not hold focus: their row applies in full.
      for (const other of controls) {
        if (other !== control) expect(state(other)).toEqual([true, "true"]);
      }
      // A window that loses focus sends a blur and leaves the active element.
      fireEvent.focusOut(control);
      expect(state(control)).toEqual([false, "true"]);
      // Focus departs: from then the control is no tab stop.
      act(() => elsewhere.focus());
      expect(state(control)).toEqual([true, "true"]);
      rerender(<Probe off={false} />);
    }
    // Focus also departs with no blur event, when the document moves the
    // control. The hold ends at the next commit.
    const moved = screen.getByRole<HTMLButtonElement>("button", {
      name: "Save",
    });
    act(() => moved.focus());
    rerender(<Probe off />);
    expect(state(moved)).toEqual([false, "true"]);
    const blurred = vi.fn();
    moved.addEventListener("blur", blurred);
    container.parentElement?.append(container);
    expect(document.activeElement).toBe(document.body);
    expect(blurred).not.toHaveBeenCalled();
    rerender(<Probe off />);
    expect(state(moved)).toEqual([true, "true"]);
    rerender(<Probe off={false} />);
    expect(pressed).toEqual([]);
    // Available again, each acts.
    for (const control of controls) fireEvent.click(control);
    expect(pressed).toEqual(["Save", "Refresh", "Hosts", "Rename", "Tag"]);
  });

  it("draw a field group as a named fieldset with its frame and a label with its row's type", () => {
    render(
      <>
        <FieldGroup style={{ display: "grid" }}>
          <legend>Pages</legend>
          <FieldLabel htmlFor="rows">Rows</FieldLabel>
          <input id="rows" />
        </FieldGroup>
        <FieldGroup frame="bounded" data-ct-field-group="plain">
          <legend>Graph scope</legend>
          <FieldLabel htmlFor="height" row="command">
            Row height
          </FieldLabel>
          <input id="height" />
          <label style={{ display: "grid" }}>
            <FieldLabelText>Width</FieldLabelText>
            <input />
            <span>Between 1 and 40.</span>
          </label>
        </FieldGroup>
      </>,
    );
    const plain = screen.getByRole("group", { name: "Pages" });
    expect(plain.tagName).toBe("FIELDSET");
    expect(plain.getAttribute("data-ct-field-group")).toBe("plain");
    expect(plain.style.display).toBe("grid");
    // A caller's attribute does not replace the frame.
    expect(
      screen
        .getByRole("group", { name: "Graph scope" })
        .getAttribute("data-ct-field-group"),
    ).toBe("bounded");
    const rows = screen.getByText("Rows");
    expect(rows.tagName).toBe("LABEL");
    expect(rows.getAttribute("data-ct-field-label")).toBe("field");
    expect(screen.getByLabelText("Rows").id).toBe("rows");
    expect(
      screen.getByText("Row height").getAttribute("data-ct-field-label"),
    ).toBe("command");
    // A label that also holds its field keeps its own element. Only the text
    // that names the field takes the label's type, so the field and a
    // message inside the label do not inherit it.
    const width = screen.getByText("Width");
    expect(width.tagName).toBe("SPAN");
    expect(width.getAttribute("data-ct-field-label")).toBe("field");
    expect(width.parentElement?.tagName).toBe("LABEL");
    expect(width.parentElement?.hasAttribute("data-ct-field-label")).toBe(
      false,
    );
    expect(screen.getByLabelText(/^Width/u).tagName).toBe("INPUT");
  });

  it("draw a field in either box, a choice and a file chooser as parts of the layer", () => {
    render(
      <>
        <TextField
          aria-label="Name"
          defaultValue="a"
          style={{ inlineSize: "100%" }}
        />
        <TextField aria-label="Secret" type="password" dirty />
        <TextArea aria-label="Notes" aria-invalid readOnly defaultValue="a" />
        <TextArea aria-label="Cell" box="content" className="cell-editor" />
        <Select aria-label="Role" defaultValue="viewer" dirty>
          <option value="viewer">Viewer</option>
        </Select>
        <Checkbox aria-label="Wrap" defaultChecked />
        <Radio aria-label="Compact" name="density" />
        <FileInput aria-label="Workbook file" accept=".xlsx" />
        <FileInput aria-label="Attachment" hidden />
        {/* @ts-expect-error The layer paints a field: its style has no place for a border. */}
        <TextField aria-label="Stray paint" style={{ border: "1px solid" }} />
        {/* @ts-expect-error A choice is its own part: a text field is no checkbox. */}
        <TextField aria-label="Stray kind" type="checkbox" />
        {/* @ts-expect-error A caller says `disabled`; only the layer writes the unavailable state. */}
        <Select aria-label="Stray state" aria-disabled={true} />
      </>,
    );
    const named = <Part extends HTMLElement = HTMLElement>(label: string) =>
      screen.getByLabelText<Part>(label);
    const marks = (label: string) => {
      const part = named(label);
      return [
        part.tagName,
        part.getAttribute("type"),
        part.getAttribute("data-ct-field"),
        part.hasAttribute("data-ct-dirty"),
      ];
    };
    // A field names its box, and says dirty only when it is.
    expect(marks("Name")).toEqual(["INPUT", "text", "field", false]);
    expect(marks("Secret")).toEqual(["INPUT", "password", "field", true]);
    expect(marks("Notes")).toEqual(["TEXTAREA", null, "field", false]);
    expect(marks("Role")).toEqual(["SELECT", null, "field", true]);
    // A content box is the caller's: the layer names it and paints nothing.
    expect(marks("Cell")).toEqual(["TEXTAREA", null, "content", false]);
    expect(named("Cell").className).toBe("cell-editor");
    // The caller's layout and states reach the element.
    expect(named("Name").style.inlineSize).toBe("100%");
    expect(named("Notes").getAttribute("aria-invalid")).toBe("true");
    expect(named<HTMLTextAreaElement>("Notes").readOnly).toBe(true);
    // An available field says nothing about being unavailable.
    expect(named("Name").hasAttribute("aria-disabled")).toBe(false);
    // A choice and a file chooser are named, and are no fields.
    expect(
      ["Wrap", "Compact"].map((label) => [
        named(label).getAttribute("type"),
        named(label).getAttribute("data-ct-choice"),
        named(label).hasAttribute("data-ct-field"),
      ]),
    ).toEqual([
      ["checkbox", "checkbox", false],
      ["radio", "radio", false],
    ]);
    expect(named<HTMLInputElement>("Wrap").checked).toBe(true);
    const chooser = named("Workbook file");
    expect(chooser.getAttribute("type")).toBe("file");
    expect(chooser.hasAttribute("data-ct-file-chooser")).toBe(true);
    expect(chooser.getAttribute("accept")).toBe(".xlsx");
    expect(named<HTMLInputElement>("Attachment").hidden).toBe(true);
  });

  it("hold a field or a choice that becomes unavailable while focused: focusable, unavailable and deaf to a change", () => {
    const changed: string[] = [];
    function Probe({ off }: { readonly off: boolean }) {
      return (
        <>
          <TextField
            aria-label="Name"
            value="a"
            disabled={off}
            onChange={() => changed.push("Name")}
          />
          <TextArea
            aria-label="Notes"
            value="a"
            disabled={off}
            onChange={() => changed.push("Notes")}
          />
          <Select
            aria-label="Role"
            value="viewer"
            disabled={off}
            onChange={() => changed.push("Role")}
          >
            <option value="viewer">Viewer</option>
            <option value="editor">Editor</option>
          </Select>
          <Checkbox
            aria-label="Wrap"
            checked={false}
            disabled={off}
            onChange={() => changed.push("Wrap")}
          />
          <Radio
            aria-label="Compact"
            checked={false}
            disabled={off}
            onChange={() => changed.push("Compact")}
          />
          <Button tone="secondary">Elsewhere</Button>
        </>
      );
    }
    const { rerender } = render(<Probe off={false} />);
    type Field = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;
    const parts = ["Name", "Notes", "Role", "Wrap", "Compact"].map((label) =>
      screen.getByLabelText<Field>(label),
    );
    const elsewhere = screen.getByRole("button", { name: "Elsewhere" });
    const state = (part: Field) => [
      part.disabled,
      part.getAttribute("aria-disabled"),
    ];
    let available = true;
    // What an analyst can do to a part: type, choose, or press.
    const actOn = (part: Field) => {
      if (part instanceof HTMLSelectElement) {
        // A press would open the list and a key would move in it: the
        // browser does either only while the select is available.
        expect(fireEvent.mouseDown(part)).toBe(available);
        expect(fireEvent.keyDown(part, { key: "ArrowDown" })).toBe(available);
        // Tab still leaves the field.
        expect(fireEvent.keyDown(part, { key: "Tab" })).toBe(true);
        fireEvent.change(part, { target: { value: "editor" } });
      } else if (part.type === "checkbox" || part.type === "radio") {
        fireEvent.click(part);
      } else fireEvent.change(part, { target: { value: "b" } });
    };
    for (const part of parts) {
      expect(state(part)).toEqual([false, null]);
      act(() => part.focus());
      rerender(<Probe off />);
      available = false;
      // It holds focus, so it stays focusable and says it is unavailable.
      expect(document.activeElement).toBe(part);
      expect(state(part)).toEqual([false, "true"]);
      // A held text field is read and not written.
      if (!(part instanceof HTMLSelectElement) && part.type !== "checkbox")
        expect(part.type === "radio" || part.readOnly).toBe(true);
      actOn(part);
      expect(changed).toEqual([]);
      // The others do not hold focus: their row applies in full.
      for (const other of parts)
        if (other !== part) expect(state(other)).toEqual([true, "true"]);
      // A window that loses focus sends a blur and leaves the active element.
      fireEvent.focusOut(part);
      expect(state(part)).toEqual([false, "true"]);
      // Focus departs: from then the part is natively disabled.
      act(() => elsewhere.focus());
      expect(state(part)).toEqual([true, "true"]);
      rerender(<Probe off={false} />);
      available = true;
    }
    // Available again, each hears a change, and no text field stays read-only.
    for (const part of parts) {
      expect(state(part)).toEqual([false, null]);
      if (part instanceof HTMLInputElement && part.type === "text")
        expect(part.readOnly).toBe(false);
      actOn(part);
    }
    expect(changed).toEqual(["Name", "Notes", "Role", "Wrap", "Compact"]);

    // A group that goes unavailable tells the parts inside it, so the one
    // that holds focus keeps it by the same rule. A natively disabled
    // `fieldset` would disable it too, and the browser would drop focus.
    function Group({ off }: { readonly off: boolean }) {
      return (
        <>
          <FieldGroup aria-label="Outer" disabled={off}>
            <TextField aria-label="Inside" defaultValue="a" />
            <FieldGroup aria-label="Inner">
              <Checkbox aria-label="Nested" defaultChecked={false} />
            </FieldGroup>
            <Button tone="secondary">Command</Button>
          </FieldGroup>
          <Button tone="secondary">Outside</Button>
        </>
      );
    }
    const grouped = render(<Group off={false} />);
    const group = screen.getByRole("group", { name: "Outer" });
    const inside = screen.getByLabelText<HTMLInputElement>("Inside");
    const nested = screen.getByLabelText<HTMLInputElement>("Nested");
    const command = screen.getByRole<HTMLButtonElement>("button", {
      name: "Command",
    });
    const outside = screen.getByRole("button", { name: "Outside" });
    act(() => inside.focus());
    grouped.rerender(<Group off />);
    expect(group.hasAttribute("disabled")).toBe(false);
    expect(group.getAttribute("aria-disabled")).toBe("true");
    expect(document.activeElement).toBe(inside);
    expect(state(inside)).toEqual([false, "true"]);
    expect(inside.readOnly).toBe(true);
    // Every other part inside it, at any depth, is unavailable in full.
    expect(state(nested)).toEqual([true, "true"]);
    expect([command.disabled, command.getAttribute("aria-disabled")]).toEqual([
      true,
      "true",
    ]);
    expect(
      screen
        .getByRole("group", { name: "Inner" })
        .getAttribute("aria-disabled"),
    ).toBe("true");
    act(() => outside.focus());
    expect(state(inside)).toEqual([true, "true"]);
    grouped.rerender(<Group off={false} />);
    expect(group.hasAttribute("aria-disabled")).toBe(false);
    for (const part of [inside, nested])
      expect(state(part)).toEqual([false, null]);
    expect(command.disabled).toBe(false);
  });

  it("draw a menu on a surface that marks an edge cutting its items, keeps the focused item inside it and takes the room beside its control", () => {
    const rect = (top: number, bottom: number, width: number) =>
      ({
        x: 0,
        y: top,
        top,
        bottom,
        left: 0,
        right: width,
        width,
        height: bottom - top,
      }) as DOMRect;
    /** Gives an element the box a layout engine would. */
    const box = (
      element: Element,
      top: number,
      bottom: number,
      width = 200,
    ) => {
      Object.defineProperty(element, "getBoundingClientRect", {
        configurable: true,
        value: () => rect(top, bottom, width),
      });
      Object.defineProperty(element, "offsetWidth", {
        configurable: true,
        value: width,
      });
    };
    const scrolls = (element: Element, content: number, shown: number) => {
      Object.defineProperty(element, "scrollHeight", {
        configurable: true,
        value: content,
      });
      Object.defineProperty(element, "clientHeight", {
        configurable: true,
        value: shown,
      });
    };
    const owner = { current: null as HTMLDivElement | null };
    render(
      <>
        <Menu
          aria-label="Views"
          ref={owner}
          style={{ display: "grid", maxBlockSize: "70dvh" }}
          tabIndex={-1}
          {...{ role: "list", "data-ct-menu-surface": "no" }}
        >
          <MenuItem role="menuitem">First</MenuItem>
          <MenuItem role="menuitem">Middle</MenuItem>
          <MenuItem role="menuitem">Last</MenuItem>
        </Menu>
        <MenuPanel data-testid="panel">
          <p>Signed in</p>
          <MenuItems aria-label="Account" {...{ role: "list" }}>
            <MenuItem role="menuitem">Settings</MenuItem>
          </MenuItems>
        </MenuPanel>
      </>,
    );
    // The surface is the menu, and a caller's attributes replace neither.
    const menu = screen.getByRole("menu", { name: "Views" });
    expect(owner.current).toBe(menu);
    expect(menu.getAttribute("data-ct-menu-surface")).toBe("");
    expect(menu.style.display).toBe("grid");
    expect(menu.style.maxBlockSize).toBe("70dvh");
    // A panel is a surface and no menu; the menu on it has no surface.
    const panel = screen.getByTestId("panel");
    expect(panel.getAttribute("data-ct-menu-surface")).toBe("");
    expect(panel.getAttribute("role")).toBeNull();
    const account = screen.getByRole("menu", { name: "Account" });
    expect(panel.contains(account)).toBe(true);
    expect(account.hasAttribute("data-ct-menu-surface")).toBe(false);

    // An edge is marked while it cuts items, and only then.
    const cut = () => [
      menu.hasAttribute("data-cut-start"),
      menu.hasAttribute("data-cut-end"),
    ];
    expect(cut()).toEqual([false, false]);
    scrolls(menu, 300, 100);
    fireEvent.scroll(menu);
    expect(cut()).toEqual([false, true]);
    menu.scrollTop = 80;
    fireEvent.scroll(menu);
    expect(cut()).toEqual([true, true]);
    menu.scrollTop = 200;
    fireEvent.scroll(menu);
    expect(cut()).toEqual([true, false]);

    // The item that takes focus is brought inside the box by the surface's
    // own scroll: the first and the last show the menu's start and end, and
    // one between them moves the surface by what the box cuts of it.
    const [first, middle, last] = screen
      .getAllByRole("menuitem")
      .slice(0, 3) as [HTMLElement, HTMLElement, HTMLElement];
    box(menu, 100, 200);
    act(() => last.focus());
    expect(menu.scrollTop).toBe(300);
    act(() => first.focus());
    expect(menu.scrollTop).toBe(0);
    box(middle, 180, 230);
    act(() => middle.focus());
    expect(menu.scrollTop).toBe(30);
    cleanup();

    // A surface that its owner places beside a control takes the room on
    // that side, less the gap it keeps to the control, in place of a limit
    // of the owner's.
    const control = document.createElement("button");
    document.body.append(control);
    box(control, 400, 430);
    const anchor = { current: control };
    const placed = (side: "above" | "below", top: number, bottom: number) => {
      // The surface is measured as it mounts, so its box is its prototype's.
      Object.defineProperty(HTMLDivElement.prototype, "getBoundingClientRect", {
        configurable: true,
        value: () => rect(top, bottom, 0),
      });
      const { unmount } = render(
        <Menu
          aria-label={side}
          room={{ side, anchor }}
          style={{ maxBlockSize: "70dvh" }}
        />,
      );
      const size = screen.getByRole("menu", { name: side }).style.maxBlockSize;
      unmount();
      Reflect.deleteProperty(HTMLDivElement.prototype, "getBoundingClientRect");
      return size;
    };
    // Above: from the surface's lower edge at 394 up to the window's top.
    expect(placed("above", 300, 394)).toBe("388px");
    // Below: from its upper edge at 436 down to the window's lower edge.
    expect(placed("below", 436, 500)).toBe(`${window.innerHeight - 442}px`);
    control.remove();
  });
});
