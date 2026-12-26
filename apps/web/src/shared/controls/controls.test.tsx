import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import {
  Button,
  ButtonLink,
  Chip,
  DisclosureSummary,
  FieldGroup,
  FieldLabel,
  IconButton,
  InformationChip,
  MenuItem,
  PicturePart,
  Tab,
} from "./controls";

afterEach(cleanup);

describe("control layer components", () => {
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
  });
});
