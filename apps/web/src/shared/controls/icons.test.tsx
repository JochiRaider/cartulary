import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Icon, type IconId, registeredIconGlyphs } from "./icons";

afterEach(cleanup);

type RegisteredIconId = keyof typeof registeredIconGlyphs;

/**
 * The design registry's required context of each registered meaning the
 * client draws. A meaning added to the glyph map without a row here fails to
 * compile.
 */
const registeredIconContexts: Record<RegisteredIconId, readonly string[]> = {
  add_row: ["view_bar", "draft_row_gutter"],
  clear_contents: ["view_bar"],
  close_editor: ["inspector_field_editor"],
  columns: ["view_bar"],
  copy_value: ["inspector_field", "value_reader"],
  delete: ["row_action", "inspector"],
  edit_field: ["inspector_field"],
  evidence_attach: ["row", "inspector"],
  filter: ["view_bar"],
  find: ["view_bar"],
  group: ["view_bar"],
  inspect_value: ["view_bar"],
  inspector_close: ["inspector"],
  inspector_open: ["view_bar", "row_action"],
  return: ["view_bar"],
  saved_view: ["view_bar"],
  sort: ["view_bar"],
};

describe("semantic icon map", () => {
  it("draws every meaning as hidden decoration that names its meaning", () => {
    // Every registered meaning, and one the registry does not name: both
    // kinds are drawn by the one component.
    const ids: readonly IconId[] = [
      ...(Object.keys(registeredIconGlyphs) as RegisteredIconId[]),
      "refresh",
    ];
    for (const id of ids) {
      const { container } = render(<Icon id={id} size={14} />);
      const drawn = container.querySelector("svg");
      expect(drawn, id).not.toBeNull();
      expect(drawn?.getAttribute("aria-hidden"), id).toBe("true");
      expect(drawn?.getAttribute("data-icon"), id).toBe(id);
      expect(drawn?.getAttribute("width"), id).toBe("14");
      cleanup();
    }
    // The size has one default, the dense control size.
    const { container } = render(<Icon id="refresh" />);
    expect(container.querySelector("svg")?.getAttribute("width")).toBe("16");
  });

  it("gives two registered meanings of one context different glyphs", () => {
    const ids = Object.keys(registeredIconGlyphs) as RegisteredIconId[];
    const contexts = new Set(ids.flatMap((id) => registeredIconContexts[id]));
    for (const context of contexts) {
      const drawnHere = ids.filter((id) =>
        registeredIconContexts[id].includes(context),
      );
      const glyphsHere = new Set(
        drawnHere.map((id) => registeredIconGlyphs[id]),
      );
      expect(glyphsHere.size, `${context}: ${drawnHere.join(", ")}`).toBe(
        drawnHere.length,
      );
    }
  });
});
