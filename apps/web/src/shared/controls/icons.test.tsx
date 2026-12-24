import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import {
  Icon,
  iconIds,
  registeredIconContexts,
  registeredIconGlyphs,
} from "./icons";

afterEach(cleanup);

describe("semantic icon map", () => {
  it("draws every meaning as hidden decoration that names its meaning", () => {
    expect(iconIds.length).toBeGreaterThan(20);
    for (const id of iconIds) {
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
    const ids = Object.keys(
      registeredIconGlyphs,
    ) as readonly (keyof typeof registeredIconGlyphs)[];
    expect(Object.keys(registeredIconContexts).sort()).toEqual([...ids].sort());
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
