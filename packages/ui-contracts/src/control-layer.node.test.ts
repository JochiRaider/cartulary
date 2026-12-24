import { describe, expect, it } from "vitest";
import {
  type CartularyControlFamily,
  cartularyControlAttributes,
  cartularyControlLayerCssText,
  cartularyControlTones,
  cartularyDesignTokenVars,
  cartularyInformationChipAttributes,
} from ".";

const css = cartularyControlLayerCssText;
const controls = (
  Object.keys(cartularyControlTones) as CartularyControlFamily[]
).flatMap((family) =>
  cartularyControlTones[family].map((tone) => ({ family, tone })),
);

/** The rules whose selector names this family, tone and state. */
function rules(family: string, tone: string, state: string) {
  return [...css.matchAll(/^ *(\[data-ct-control[^{]*) \{/gmu)]
    .map((match) => match[1] ?? "")
    .filter(
      (selector) =>
        selector.startsWith(`[data-ct-control="${family}"]`) &&
        selector.includes(`[data-ct-tone="${tone}"]`) &&
        selector.includes(state),
    );
}

const surfaces = [
  "--ct-colors-canvas",
  "--ct-colors-surface-1",
  "--ct-colors-surface-2",
  "--ct-colors-surface-3",
  "--ct-colors-surface-4",
] as const;

const destructiveText = "--ct-colors-semantic-destructive";
const raisedSurfaces: readonly string[] = [
  cartularyDesignTokenVars["--ct-colors-surface-3"],
  cartularyDesignTokenVars["--ct-colors-surface-4"],
];

/** The hex value a declaration resolves to, or null for `transparent`. */
function resolved(declared: string) {
  const name = /^var\((--ct-[A-Za-z0-9-]+)\)$/u.exec(declared)?.[1];
  const value = name
    ? (cartularyDesignTokenVars as Record<string, string>)[name]
    : declared;
  if (value === "transparent") return null;
  if (!value || !/^#[0-9A-F]{6}$/iu.test(value))
    throw new Error(`Unresolved colour ${declared}`);
  return value;
}

/** The text colour and the fills behind it that the last matching rules give. */
function paint(family: string, tone: string, state: string) {
  const declared = (property: string) => {
    const values = [
      ...css.matchAll(/^ *(\[data-ct-control[^{]*) \{\n([^}]*)\}/gmu),
    ]
      .filter(
        ([, selector = ""]) =>
          selector.startsWith(`[data-ct-control="${family}"]`) &&
          selector.includes(`[data-ct-tone="${tone}"]`) &&
          !/:hover|:active/u.test(selector) &&
          (selector.includes(state) || !/aria-|:disabled/u.test(selector)),
      )
      .map(
        ([, , body = ""]) =>
          new RegExp(`^ *${property}: ([^;]+);`, "mu").exec(body)?.[1],
      )
      .filter((value) => value !== undefined);
    const last = values.at(-1);
    if (last === undefined)
      throw new Error(`No ${property} for ${family}.${tone} ${state}`);
    return last;
  };
  const color = resolved(declared("color"));
  if (!color) throw new Error(`${family}.${tone} ${state} has no text colour`);
  const fill = resolved(declared("background-color"));
  return {
    color,
    backgrounds: fill
      ? [fill]
      : surfaces.map((name) => cartularyDesignTokenVars[name]),
  };
}

function luminance(hex: string) {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((at) => {
    const channel = Number.parseInt(hex.slice(at, at + 2), 16) / 255;
    return channel <= 0.04045
      ? channel / 12.92
      : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(foreground: string, background: string) {
  const [light = 0, dark = 0] = [
    luminance(foreground),
    luminance(background),
  ].sort((a, b) => b - a);
  return (light + 0.05) / (dark + 0.05);
}

describe("Cartulary control layer", () => {
  it("declares rest, hover, pressed and disabled paint for every family and tone", () => {
    expect(controls).toHaveLength(15);
    for (const tone of cartularyControlTones.chip)
      expect(cartularyInformationChipAttributes(tone)).toEqual({
        "data-ct-chip": tone,
      });
    // A menu item draws no surface of its own unless it is hovered, pressed
    // or chosen, so an entry is never a box on its menu or its list.
    for (const tone of cartularyControlTones.menu_item) {
      const rest = new RegExp(
        `^\\[data-ct-control="menu_item"\\]\\[data-ct-tone="${tone}"\\] \\{\\n([^}]*)\\}`,
        "mu",
      ).exec(css)?.[1];
      expect(rest, `menu_item.${tone} rest`).toContain(
        "background-color: transparent;",
      );
      expect(
        paint("menu_item", tone, ":is(:disabled").backgrounds,
        `menu_item.${tone} disabled`,
      ).toHaveLength(surfaces.length);
    }
    for (const { family, tone } of controls) {
      expect(cartularyControlAttributes(family, tone)).toEqual({
        "data-ct-control": family,
        "data-ct-tone": tone,
      });
      for (const state of ["", ":hover", ":active", ":is(:disabled"])
        expect(
          rules(family, tone, state),
          `${family}.${tone} ${state || "rest"}`,
        ).not.toEqual([]);
      // A control with a chosen state is chosen by whichever attribute its
      // role calls for.
      if (
        family === "chip" ||
        (tone === "default" &&
          (family === "tab" ||
            family === "menu_item" ||
            family === "icon_button"))
      ) {
        const chosenRule = css
          .split("\n")
          .find(
            (line) =>
              line.startsWith(`[data-ct-control="${family}"]`) &&
              line.includes(`[data-ct-tone="${tone}"]`) &&
              line.includes(':is([aria-selected="true"]') &&
              !/:hover|:active/u.test(line),
          );
        for (const chosen of [
          '[aria-selected="true"]',
          '[aria-checked="true"]',
          '[aria-pressed="true"]',
          '[aria-current]:not([aria-current="false"])',
        ])
          expect(chosenRule, `${family} chosen by ${chosen}`).toContain(chosen);
      }
      // An information-only chip has its tone's rest paint and nothing else:
      // one rule names it, and no state rule does.
      if (family === "chip") {
        const body = (selector: string) =>
          [...css.matchAll(/^([^\n{]*) \{\n([^}]*)\}/gmu)]
            .filter(([, named = ""]) => named.includes(selector))
            .map(([, named = "", declared = ""]) => ({ named, declared }));
        const read = body(`[data-ct-chip="${tone}"]`);
        expect(read, `chip.${tone} read`).toHaveLength(1);
        expect(read[0]?.named).not.toMatch(/:hover|:active|aria-|:disabled/u);
        const pressed = body(`[data-ct-tone="${tone}"]`).filter(
          ({ named }) =>
            named.startsWith('[data-ct-control="chip"]') &&
            !/:hover|:active|aria-|:disabled/u.test(named),
        );
        expect(pressed, `chip.${tone} rest`).toHaveLength(1);
        expect(read[0]?.declared).toBe(pressed[0]?.declared);
      }
      // A control that holds more than a label spaces its parts: a tab with
      // a count arranges them as a button arranges an icon and a label.
      if (family === "tab" || family === "button") {
        const defaults = css
          .split("}")
          .filter(
            (block) =>
              block.includes(":where(") &&
              block.includes(`[data-ct-control="${family}"]`) &&
              block.includes("display: inline-flex;"),
          );
        expect(defaults, `${family} content arrangement`).toHaveLength(1);
        expect(defaults[0]).toContain("gap: var(--ct-spacing-xs);");
      }
      // A loading button carries a pending marker, which is not a colour cue.
      if (family === "button" || family === "icon_button")
        expect(css).toContain(
          ':is([data-ct-control="button"], [data-ct-control="icon_button"])[aria-busy="true"]::before {',
        );
      // A blocked control's label is still read, so it keeps the text
      // contrast target on its own fill, or on every surface when it has none.
      for (const state of [":is(:disabled", '[aria-busy="true"]']) {
        const shown = paint(family, tone, state);
        // Design pairs destructive text with the first two surfaces only
        // (cp.destructive.surface, cp.destructive.surface2), so a destructive
        // label with no fill of its own is read there, not on a raised one.
        const readOn =
          shown.color === cartularyDesignTokenVars[destructiveText]
            ? shown.backgrounds.filter(
                (surface) => !raisedSurfaces.includes(surface),
              )
            : shown.backgrounds;
        expect(readOn, `${family}.${tone} ${state} surfaces`).not.toEqual([]);
        for (const surface of readOn)
          expect(
            contrast(shown.color, surface),
            `${family}.${tone} ${state} on ${surface}`,
          ).toBeGreaterThanOrEqual(4.5);
      }
    }
  });

  it("keeps pointer states off disabled and loading controls and hover off inputs that cannot hover", () => {
    const guard = ':not(:disabled, [aria-disabled="true"], [aria-busy="true"])';
    const pointer = [
      ...css.matchAll(/^ *([^\n{]*:(?:hover|active)[^{]*) \{/gmu),
    ].map((match) => match[1] ?? "");
    expect(pointer.length).toBeGreaterThan(20);
    for (const selector of pointer) expect(selector).toContain(guard);
    // Every hover rule sits inside the one hover media block, which pressed
    // rules follow so that a pressed control under the pointer shows pressed.
    const block = css.indexOf("@media (hover: hover)");
    // Its rules each end in a brace; the block ends at the first doubled one.
    const blockEnd = css.indexOf("}\n}", block);
    const hovers = [...css.matchAll(/:hover/gu)].map((match) => match.index);
    expect(hovers.every((at) => at > block && at < blockEnd)).toBe(true);
    expect(css.indexOf(":active")).toBeGreaterThan(blockEnd);
  });

  it("transitions only paint, caps it under reduced motion and names no colour of its own", () => {
    expect(css).toContain(
      "transition-property: background-color, border-color, color;",
    );
    expect(css).toContain(
      "transition-duration: var(--ct-motion-duration-fast);",
    );
    expect(css).toContain(
      "transition-duration: min(var(--ct-motion-duration-fast), var(--ct-motion-duration-reduced-max));",
    );
    // Every value comes from a token, and every token it names exists.
    expect(css).not.toMatch(/#[0-9a-f]{3,8}\b|rgba?\(/iu);
    for (const match of css.matchAll(/var\((--ct-[A-Za-z0-9-]+)\)/gu))
      expect(cartularyDesignTokenVars).toHaveProperty([match[1] ?? ""]);
  });
});
