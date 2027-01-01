import { describe, expect, it } from "vitest";
import {
  type CartularyControlFamily,
  cartularyChoiceAttributes,
  cartularyControlAttributes,
  cartularyControlLayerCssText,
  cartularyControlTones,
  cartularyDesignTokenVars,
  cartularyFieldAttributes,
  cartularyFieldHostAttributes,
  cartularyInformationChipAttributes,
  cartularyPicturePartAttributes,
  cartularyPicturePartKinds,
} from ".";

const css = cartularyControlLayerCssText;
const menuListEntry = '[data-ct-menu-list] > [data-ct-control="menu_item"]';
const controls = (
  Object.keys(cartularyControlTones) as CartularyControlFamily[]
).flatMap((family) =>
  cartularyControlTones[family].map((tone) => ({ family, tone })),
);

/** Every rule of the stylesheet, comments left out. */
const rulesOf = [
  ...css
    .replace(/\/\*[\s\S]*?\*\//gu, "")
    .matchAll(/^ *([^\n{}]+) \{\n([^}]*)\}/gmu),
].map(([, selector = "", body = ""]) => ({
  selector: selector.trim(),
  body: body
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line !== ""),
}));

/** The declarations of every rule with exactly this selector. */
function declared(selector: string) {
  const found = rulesOf.filter((rule) => rule.selector === selector);
  expect(found.length, selector).toBeGreaterThan(0);
  return found.flatMap((rule) => rule.body);
}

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
    expect(controls).toHaveLength(16);
    for (const tone of cartularyControlTones.chip)
      expect(cartularyInformationChipAttributes(tone)).toEqual({
        "data-ct-chip": tone,
      });
    // Design §12.2, `chip.conflict`: the mark's text and border name the
    // conflict, and the text keeps the text contrast target on its fill.
    const conflictRest = rulesOf.find(
      ({ selector }) =>
        selector.startsWith('[data-ct-control="chip"]') &&
        selector.includes('[data-ct-tone="conflict"]') &&
        !/:hover|:active|aria-|:disabled/u.test(selector),
    );
    expect(conflictRest?.body).toEqual([
      "background-color: var(--ct-colors-surface-2);",
      "color: var(--ct-colors-semantic-conflict);",
      "border: 1px solid var(--ct-colors-semantic-conflict);",
    ]);
    expect(
      contrast(
        cartularyDesignTokenVars["--ct-colors-semantic-conflict"],
        cartularyDesignTokenVars["--ct-colors-surface-2"],
      ),
    ).toBeGreaterThanOrEqual(4.5);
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
        // A tab is selected in a tablist or current as a location button. A
        // toggle is a button, so a pressed or checked tab is never painted.
        const tab = family === "tab";
        for (const chosen of [
          '[aria-selected="true"]',
          ...(tab ? [] : ['[aria-checked="true"]', '[aria-pressed="true"]']),
          '[aria-current]:not([aria-current="false"])',
        ])
          expect(chosenRule, `${family} chosen by ${chosen}`).toContain(chosen);
        if (tab)
          for (const toggle of ["aria-checked", "aria-pressed"])
            expect(chosenRule, `tab not chosen by ${toggle}`).not.toContain(
              toggle,
            );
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
      // A command that waits also says that it is unavailable, and every rule
      // weighs the same, so its loading paint has to stand after the disabled.
      if (family === "button" || family === "icon_button")
        expect(
          css.lastIndexOf('[aria-busy="true"] {'),
          `${family}.${tone} waiting over unavailable`,
        ).toBeGreaterThan(
          css.lastIndexOf(
            `[data-ct-control]:is(:disabled, [aria-disabled="true"]) {`,
          ),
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
    // A toggle button that is on takes the selected fill in every tone, and
    // the next fill under the pointer and under a press.
    const toggle = `[data-ct-control="button"]:is(${cartularyControlTones.button
      .map((tone) => `[data-ct-tone="${tone}"]`)
      .join(", ")})[aria-pressed="true"]`;
    expect(css).toContain(
      `${toggle} {\n  background-color: var(--ct-colors-surface-3);\n  color: var(--ct-colors-ink);\n  border: var(--ct-border-hairline);\n}`,
    );
    for (const state of [":hover", ":active"])
      expect(css).toContain(
        `${toggle}${state}${guard} {\n  background-color: var(--ct-colors-surface-4);\n}`,
      );
    // Every kind of picture part has a rest rule and a hover rule, and a
    // kind that fills has a pressed rule. Their guard weighs nothing, so the
    // rules by which a surface shows the chosen part outweigh them.
    for (const [kind, { cue }] of Object.entries(cartularyPicturePartKinds)) {
      const part = `[data-ct-picture-part="${kind}"]`;
      expect(css, kind).toContain(`\n${part} {\n`);
      expect(css, `${kind} hover`).toContain(
        `${part}:hover:where(${guard}) {\n  ${cue === "fill" ? "background-color" : "outline"}: `,
      );
      expect(
        css.includes(`${part}:active:where(${guard}) {\n  background-color: `),
        `${kind} pressed`,
      ).toBe(cue === "fill");
    }
    expect(cartularyPicturePartAttributes("thumbnail")).toEqual({
      "data-ct-picture-part": "thumbnail",
    });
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

  it("frames a field group from the tokens, types its legend and labels, and paints the file chooser's button as a secondary button", () => {
    // A field group has no frame of the browser's, at no specificity.
    const group = declared(":where(fieldset[data-ct-field-group])");
    expect(group).toContain("border: 0;");
    expect(group).toContain("min-inline-size: 0;");
    expect(
      declared(':where(fieldset[data-ct-field-group="bounded"])'),
    ).toContain("border: var(--ct-border-hairline);");
    // The legend of a group and the label of a field take the compact
    // metadata role whole, in the muted ink (Design §12.5): the face and the
    // letter spacing too, so neither is left to what the form inherits.
    expect(
      declared(
        ':where(fieldset[data-ct-field-group] > legend, [data-ct-field-label="field"])',
      ),
    ).toEqual([
      "color: var(--ct-colors-ink-muted);",
      "font-family: var(--ct-typography-compact-metadata-fontFamily);",
      "font-size: var(--ct-typography-compact-metadata-fontSize);",
      "font-weight: var(--ct-typography-compact-metadata-fontWeight);",
      "line-height: var(--ct-typography-compact-metadata-lineHeight);",
      "letter-spacing: var(--ct-typography-compact-metadata-letterSpacing);",
    ]);
    expect(declared(':where([data-ct-field-label="command"])')).toContain(
      "font-size: var(--ct-typography-button-fontSize);",
    );

    // The chooser's button takes the secondary button's paint in each state,
    // under the guard every control's pointer states have.
    const guard = ':not(:disabled, [aria-disabled="true"], [aria-busy="true"])';
    const off = ':is(:disabled, [aria-disabled="true"])';
    const button = '[data-ct-control="button"][data-ct-tone="secondary"]';
    const chooser = (state = "", pointer = "") =>
      `[data-ct-file-chooser]${state}::file-selector-button${pointer}`;
    const painted = (selector: string) =>
      declared(selector).filter((line) =>
        /^(?:background-color|color|border):/u.test(line),
      );
    expect(painted(button).length).toBeGreaterThan(1);
    expect(painted(chooser())).toEqual(painted(button));
    expect(painted(chooser(guard, ":hover"))).toEqual(
      painted(`${button}:hover${guard}`),
    );
    expect(painted(chooser(guard, ":active"))).toEqual(
      painted(`${button}:active${guard}`),
    );
    expect(painted(chooser(off))).toEqual(painted(`${button}${off}`));
    expect(css).toContain(
      ":where(:focus-visible), [data-ct-control]:focus-visible, [data-ct-file-chooser]:focus-visible, [data-ct-choice]:focus-visible {",
    );
  });

  it("paints a field in its six states in the matrix's order of precedence and leaves a content box unpainted", () => {
    const field = '[data-ct-field="field"]';
    const paintOf = (selector: string) =>
      declared(selector).filter((line) =>
        /^(?:background-color|color|border|box-shadow):/u.test(line),
      );
    const ring = (color: string) => `box-shadow: inset 0 0 0 1px ${color};`;
    // Design §12.2, the `text_input` rows. A row that names a two-pixel
    // border is drawn as the field's one-pixel border and a one-pixel ring
    // inside it in the same colour, so no state moves the field's text.
    const rows = [
      [
        field,
        [
          "background-color: var(--ct-component-text-input-backgroundColor);",
          "color: var(--ct-component-text-input-textColor);",
          "border: var(--ct-component-text-input-border);",
          "box-shadow: none;",
        ],
      ],
      [
        `${field}:is([readonly], [aria-readonly="true"])`,
        [
          "background-color: var(--ct-colors-surface-2);",
          "color: var(--ct-colors-ink-muted);",
          "border: var(--ct-border-hairline);",
          "box-shadow: none;",
        ],
      ],
      [
        `${field}[data-ct-dirty]`,
        [
          "background-color: var(--ct-component-text-input-backgroundColor);",
          "color: var(--ct-component-text-input-textColor);",
          "border: 1px dashed var(--ct-colors-semantic-caution);",
          "box-shadow: none;",
        ],
      ],
      [
        `${field}:focus-visible`,
        [
          "background-color: var(--ct-component-text-input-backgroundColor);",
          "color: var(--ct-component-text-input-textColor);",
          "border: 1px solid var(--ct-colors-hairline-focus);",
          ring("var(--ct-colors-hairline-focus)"),
        ],
      ],
      [
        `${field}[aria-invalid="true"]`,
        [
          "background-color: var(--ct-component-text-input-backgroundColor);",
          "color: var(--ct-colors-ink);",
          "border: 1px solid var(--ct-colors-semantic-conflict);",
          ring("var(--ct-colors-semantic-conflict)"),
        ],
      ],
      [
        `${field}:is(:disabled, [aria-disabled="true"])`,
        [
          "background-color: var(--ct-colors-surface-2);",
          "color: var(--ct-colors-ink-subtle);",
          "border: var(--ct-border-hairline);",
          "box-shadow: none;",
        ],
      ],
    ] as const;
    for (const [selector, paint] of rows)
      expect(paintOf(selector), selector).toEqual(paint);
    // Later wins at equal weight, so the rows stand in rising precedence:
    // default, read-only, dirty, focused, invalid, disabled.
    const order = rows.map(([selector]) =>
      rulesOf.findIndex((rule) => rule.selector === selector),
    );
    expect(order).toEqual([...order].sort((left, right) => left - right));
    // Every state weighs the same, so the order alone decides.
    expect(new Set(order).size).toBe(rows.length);

    // A field's value is read in every state, a disabled one included
    // (Design §14.3), and so is its placeholder at rest.
    const shown = (lines: readonly string[], property: string) =>
      resolved(
        lines
          .find((line) => line.startsWith(`${property}: `))
          ?.slice(property.length + 2, -1) ?? "",
      ) ?? "";
    for (const [selector, paint] of rows)
      expect(
        contrast(shown(paint, "color"), shown(paint, "background-color")),
        `${selector} text`,
      ).toBeGreaterThanOrEqual(4.5);
    expect(
      contrast(
        shown(declared(`${field}::placeholder`), "color"),
        shown(rows[0][1], "background-color"),
      ),
      "placeholder",
    ).toBeGreaterThanOrEqual(4.5);

    // A field that is held unavailable still shows where focus is.
    expect(declared(`${field}:focus-visible`)).toContain(
      "outline: var(--ct-component-focus-ring-border);",
    );
    expect(declared(`${field}:is(:disabled, [aria-disabled="true"])`)).toEqual(
      expect.arrayContaining(["cursor: not-allowed;"]),
    );
    // A host holds a field that a library draws. It takes the rows it can
    // show, by what stands inside it, at the same places in the order, and
    // the library lays its text out: the host has a box and no padding.
    const host = '[data-ct-field="host"]';
    const hosted = [
      [field, host],
      [`${field}:focus-visible`, `${host}:focus-within`],
      [`${field}[aria-invalid="true"]`, `${host}:has([aria-invalid="true"])`],
    ] as const;
    for (const [of, at] of hosted) expect(paintOf(at), at).toEqual(paintOf(of));
    const hostOrder = hosted.map(([, at]) =>
      rulesOf.findIndex((rule) => rule.selector === at),
    );
    expect(hostOrder).toEqual(
      [...hostOrder].sort((left, right) => left - right),
    );
    expect(declared(`${host}:focus-within`)).toContain(
      "outline: var(--ct-component-focus-ring-border);",
    );
    // What it holds stands clear of the ring inside the border.
    expect(declared(`:where(${host})`)).toEqual([
      "box-sizing: border-box;",
      "padding: 1px;",
      "border-radius: var(--ct-component-text-input-rounded);",
    ]);
    expect(cartularyFieldHostAttributes).toEqual({ "data-ct-field": "host" });

    // The row's motion is none: a field has no transition.
    for (const rule of rulesOf)
      if (rule.selector.includes("data-ct-field="))
        expect(rule.body.join(" "), rule.selector).not.toContain("transition");
    // A placeholder is read, so it takes the subtle ink at full strength.
    expect(declared(`${field}::placeholder`)).toEqual([
      "color: var(--ct-colors-ink-subtle);",
      "opacity: 1;",
    ]);
    // The field's box and type, at no specificity.
    const box = declared(`:where(${field})`);
    expect(box).toEqual(
      expect.arrayContaining([
        "box-sizing: border-box;",
        "margin: 0;",
        "padding: var(--ct-component-text-input-padding);",
        "border-radius: var(--ct-component-text-input-rounded);",
        "font-family: var(--ct-typography-ui-fontFamily);",
        "font-size: var(--ct-typography-ui-fontSize);",
        "font-weight: var(--ct-typography-ui-fontWeight);",
        "line-height: var(--ct-typography-ui-lineHeight);",
        "letter-spacing: var(--ct-typography-ui-letterSpacing);",
      ]),
    );
    // A content box takes its box from what it edits: no rule names it, and
    // no rule reaches a field by its attribute alone.
    expect(css).not.toContain('data-ct-field="content"');
    expect(css).not.toMatch(/\[data-ct-field\](?!-)/u);
    // The browser draws a choice. The layer names it once, in the rule that
    // draws the focus indicator of every part.
    expect(css.match(/data-ct-choice/gu)).toHaveLength(1);
    expect(css).toContain(
      "[data-ct-choice]:focus-visible {\n  outline: var(--ct-component-focus-ring-border);",
    );
    expect(cartularyFieldAttributes("field", false)).toEqual({
      "data-ct-field": "field",
      "data-ct-dirty": undefined,
    });
    expect(cartularyFieldAttributes("content", true)).toEqual({
      "data-ct-field": "content",
      "data-ct-dirty": "",
    });
    expect(cartularyChoiceAttributes("radio")).toEqual({
      "data-ct-choice": "radio",
    });
  });

  it("paints a menu's surface, scrolls its items inside it and bands an edge that cuts them", () => {
    // The box scrolls its own items and nothing under it, at no specificity.
    const box = declared(":where([data-ct-menu-surface])");
    expect(box).toContain("box-sizing: border-box;");
    expect(box).toContain("overflow-y: auto;");
    expect(box).toContain("overscroll-behavior: contain;");
    // Design §12.2: a menu's surface paints surface-1.
    const surface = "[data-ct-menu-surface]";
    const paint = declared(surface);
    expect(paint).toContain("background-color: var(--ct-colors-surface-1);");
    expect(paint).toContain("border: var(--ct-border-hairline);");
    expect(paint).toContain("box-shadow: var(--ct-elevation-popover);");
    // An edge that cuts items shows a band inside the box, beside the
    // elevation, and the surface keeps its colour (Design §12.6).
    for (const [edges, bands] of [
      ["[data-cut-start]", 1],
      ["[data-cut-end]", 1],
      ["[data-cut-start][data-cut-end]", 2],
    ] as const) {
      const cut = declared(`${surface}${edges}`);
      expect(cut, edges).toHaveLength(1);
      const shadow = cut[0] ?? "";
      expect(shadow.match(/inset /gu) ?? [], edges).toHaveLength(bands);
      expect(shadow, edges).toMatch(/, var\(--ct-elevation-popover\);$/u);
    }
    // The mark alone is as wide as a dense target has to be, and no wider.
    expect(declared(":where([data-ct-menu-button]:empty)")).toEqual([
      "inline-size: 24px;",
      "padding-inline: 0;",
    ]);
    // A menu button's menu lies under it, one at a point has the window, and
    // the ring of what holds focus lies inside, where the menu cuts nothing.
    expect(declared(':where([data-ct-menu-list="trigger"])')).toContain(
      "position: absolute;",
    );
    expect(declared(':where([data-ct-menu-list="point"])')).toEqual([
      "position: fixed;",
      "max-block-size: 100dvh;",
    ]);
    expect(
      declared(
        `${menuListEntry}:focus-visible, [data-ct-menu-list]:focus-visible`,
      ),
    ).toEqual([
      "outline: var(--ct-component-focus-ring-border);",
      "outline-offset: -2px;",
    ]);
  });

  it("holds a one-line field and a padded button to the default control's block size", () => {
    // A default control is 32 pixels high (Design §8.3A). A field of one
    // line has that block size exactly, whatever element draws it. A select
    // lists its options, and is not of one line, when it has `multiple` or a
    // `size` above one (Design §12.5).
    const oneLine =
      ':where(input[data-ct-field="field"], select[data-ct-field="field"]:not([multiple]):not([size]), select[data-ct-field="field"][size="1"]:not([multiple]))';
    expect(declared(oneLine)).toEqual(["block-size: 32px;"]);
    // A padded button has it at least, and a label that wraps makes it
    // higher. The file chooser's button is a secondary button.
    const padded = [
      ':where([data-ct-control="button"][data-ct-tone="primary"])',
      ':where([data-ct-control="button"]:is([data-ct-tone="secondary"], [data-ct-tone="ghost"]))',
      ':where([data-ct-control="button"][data-ct-tone="danger"])',
    ];
    for (const rule of [
      ...padded,
      ":where([data-ct-file-chooser])::file-selector-button",
    ])
      expect(declared(rule), rule).toContain("min-block-size: 32px;");
    // A compact command keeps the quiet command's box: its rule weighs the
    // same as a padded button's and stands after it.
    const compact =
      ':where([data-ct-control="button"][data-ct-tone="quiet"], [data-ct-control="button"][data-ct-size="compact"], [data-ct-control="icon_button"])';
    expect(declared(compact)).toContain(
      "min-block-size: var(--ct-component-button-quiet-minBlockSize);",
    );
    const at = (rule: string) =>
      rulesOf.findIndex((found) => found.selector === rule);
    for (const rule of padded) expect(at(rule), rule).toBeLessThan(at(compact));
    // No other part takes the default control's size: a multiline field, a
    // select that lists its options, a content box and a host keep theirs.
    const sized = rulesOf
      .filter((rule) => rule.body.some((line) => line.endsWith(": 32px;")))
      .map((rule) => rule.selector);
    expect(sized.sort()).toEqual(
      [
        oneLine,
        ...padded,
        ":where([data-ct-file-chooser])::file-selector-button",
        // A menu lists its entries as rows of that height.
        `:where(${menuListEntry})`,
      ].sort(),
    );
  });

  it("keeps the browser's marker on the command of a disclosure", () => {
    // A marker is drawn on a list item only, so the summary keeps that
    // display, and its label is centred as a button's flex box centres it.
    const selector = ':where(summary[data-ct-control="button"])';
    const summary = declared(selector);
    expect(summary).toContain("display: list-item;");
    expect(summary).toContain("align-content: center;");
    expect(summary).toContain("inline-size: fit-content;");
    expect(summary).toContain("white-space: normal;");
    expect(summary.some((line) => line.startsWith("list-style"))).toBe(false);
    // The rule weighs nothing, as the button's own layout does, so it has to
    // follow every rule of the button that sets the same properties.
    const follows = (other: string) =>
      css.indexOf(`${selector} {`) > css.lastIndexOf(other);
    expect(follows("display: inline-flex;")).toBe(true);
    expect(follows("white-space: nowrap;")).toBe(true);
  });
});
