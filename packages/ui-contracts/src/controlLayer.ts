import {
  type CartularyDesignTokenVarName,
  cartularyDesignTokenReference,
} from "./designTokens";

/**
 * The control layer (Design §12.2). An interactive control names a family and
 * a tone in two attributes, and this one stylesheet paints it at rest and in
 * every state. A control on the layer sets no background, text colour or
 * border of its own: an inline value would hide the state rules.
 */
export const cartularyControlFamilyAttribute = "data-ct-control";
export const cartularyControlToneAttribute = "data-ct-tone";
/** Geometry only: a compact control keeps its tone's paint. */
export const cartularyControlSizeAttribute = "data-ct-size";

export const cartularyControlTones = {
  button: ["primary", "secondary", "quiet", "ghost", "danger"],
  icon_button: ["default", "danger"],
  tab: ["default"],
  menu_item: ["default", "destructive"],
  // A mention chip names the state of its mention (Design §12.2).
  chip: ["neutral", "unresolved", "resolved", "auto_resolved", "dismissed"],
} as const;

export type CartularyControlFamily = keyof typeof cartularyControlTones;
export type CartularyControlTone<Family extends CartularyControlFamily> =
  (typeof cartularyControlTones)[Family][number];

/**
 * `compact` gives a control the quiet command's box, for a bar, a panel
 * header or a grid row, whatever its tone.
 */
export type CartularyControlSize = "compact";

export type CartularyControlAttributes<Family extends CartularyControlFamily> =
  {
    readonly "data-ct-control": Family;
    readonly "data-ct-tone": CartularyControlTone<Family>;
    readonly "data-ct-size"?: CartularyControlSize;
  };

export function cartularyControlAttributes<
  Family extends CartularyControlFamily,
>(
  family: Family,
  tone: CartularyControlTone<Family>,
  size?: CartularyControlSize,
): CartularyControlAttributes<Family> {
  return size === undefined
    ? { "data-ct-control": family, "data-ct-tone": tone }
    : { "data-ct-control": family, "data-ct-tone": tone, "data-ct-size": size };
}

/**
 * An information-only chip is read, not pressed, so it is not a control. It
 * names its tone in this attribute and takes the tone's rest paint and box,
 * and no state.
 */
export const cartularyInformationChipAttribute = "data-ct-chip";

export function cartularyInformationChipAttributes(
  tone: CartularyControlTone<"chip">,
): { readonly "data-ct-chip": CartularyControlTone<"chip"> } {
  return { "data-ct-chip": tone };
}

/** What a state changes: the three properties the layer owns. */
type Paint = {
  readonly background?: string;
  readonly color?: string;
  readonly border?: string;
};

type ControlPaint<Family extends CartularyControlFamily> = {
  readonly family: Family;
  readonly tones: readonly CartularyControlTone<Family>[];
  readonly rest: Paint;
  readonly hover: Paint;
  readonly pressed: Paint;
  readonly disabled: Paint;
  /** Omitted for a family with no loading state. */
  readonly loading?: Paint;
};

const token = (name: CartularyDesignTokenVarName) =>
  cartularyDesignTokenReference(name);

// Every control keeps a one-pixel border in every state, so a state that
// draws one does not move the control's content.
const noBorder = "1px solid transparent";
const hairline = token("--ct-border-hairline");

// A disabled label still has to be read: it tells the analyst that a command
// exists and is blocked. The subtle ink keeps the text contrast target on
// every surface a control sits on; the tertiary ink does not.
const disabledInk = token("--ct-colors-ink-subtle");
const buttonDisabled = {
  background: token("--ct-colors-surface-2"),
  color: disabledInk,
  border: hairline,
} satisfies Paint;
const buttonLoading = {
  background: token("--ct-colors-surface-2"),
  color: token("--ct-colors-ink-muted"),
  border: hairline,
} satisfies Paint;
const quietRest = {
  background: token("--ct-component-button-quiet-backgroundColor"),
  color: token("--ct-component-button-quiet-textColor"),
  border: noBorder,
} satisfies Paint;
const quietHover = {
  background: token("--ct-component-button-quiet-hoverBackgroundColor"),
  color: token("--ct-component-button-quiet-hoverTextColor"),
} satisfies Paint;
const quietPressed = {
  background: token("--ct-component-button-quiet-pressedBackgroundColor"),
  color: token("--ct-component-button-quiet-hoverTextColor"),
} satisfies Paint;
const dangerHover = {
  background: token("--ct-component-button-danger-hoverBackgroundColor"),
} satisfies Paint;
const dangerPressed = {
  background: token("--ct-component-button-danger-pressedBackgroundColor"),
  color: token("--ct-component-button-danger-pressedTextColor"),
} satisfies Paint;

function paint<Family extends CartularyControlFamily>(
  row: ControlPaint<Family>,
) {
  return row;
}

// A chip's tone changes its rest paint only. An action-bearing chip of any
// tone takes the secondary button's pointer states.
function chip(tones: readonly CartularyControlTone<"chip">[], rest: Paint) {
  return paint({
    family: "chip",
    tones,
    rest,
    hover: {
      background: token("--ct-component-button-secondary-hoverBackgroundColor"),
      color: token("--ct-colors-ink"),
    },
    pressed: {
      background: token(
        "--ct-component-button-secondary-pressedBackgroundColor",
      ),
      color: token("--ct-colors-ink"),
    },
    disabled: {
      background: token("--ct-colors-surface-2"),
      color: disabledInk,
      border: hairline,
    },
  });
}

const controlPaints = [
  paint({
    family: "button",
    tones: ["primary"],
    rest: {
      background: token("--ct-component-button-primary-backgroundColor"),
      color: token("--ct-component-button-primary-textColor"),
      border: noBorder,
    },
    hover: {
      background: token("--ct-component-button-primary-hoverBackgroundColor"),
    },
    pressed: {
      background: token("--ct-component-button-primary-pressedBackgroundColor"),
    },
    disabled: buttonDisabled,
    loading: buttonLoading,
  }),
  paint({
    family: "button",
    tones: ["secondary"],
    rest: {
      background: token("--ct-component-button-secondary-backgroundColor"),
      color: token("--ct-component-button-secondary-textColor"),
      border: token("--ct-component-button-secondary-border"),
    },
    hover: {
      background: token("--ct-component-button-secondary-hoverBackgroundColor"),
      color: token("--ct-colors-ink"),
    },
    pressed: {
      background: token(
        "--ct-component-button-secondary-pressedBackgroundColor",
      ),
      color: token("--ct-colors-ink"),
    },
    disabled: buttonDisabled,
    loading: buttonLoading,
  }),
  paint({
    family: "button",
    tones: ["quiet", "ghost"],
    rest: quietRest,
    hover: quietHover,
    pressed: quietPressed,
    // A quiet command stays transparent when it is unavailable (Design §12.4).
    disabled: {
      background: token("--ct-component-button-quiet-backgroundColor"),
      color: token("--ct-component-button-quiet-disabledTextColor"),
      border: noBorder,
    },
    loading: buttonLoading,
  }),
  paint({
    family: "button",
    tones: ["danger"],
    rest: {
      background: token("--ct-component-button-danger-backgroundColor"),
      color: token("--ct-component-button-danger-textColor"),
      border: noBorder,
    },
    hover: dangerHover,
    pressed: dangerPressed,
    disabled: buttonDisabled,
    loading: buttonLoading,
  }),
  paint({
    family: "icon_button",
    tones: ["default"],
    rest: quietRest,
    hover: quietHover,
    pressed: quietPressed,
    disabled: {
      background: "transparent",
      color: disabledInk,
      border: noBorder,
    },
    loading: {
      background: "transparent",
      color: token("--ct-colors-ink-muted"),
      border: noBorder,
    },
  }),
  paint({
    family: "icon_button",
    tones: ["danger"],
    rest: {
      background: "transparent",
      color: token("--ct-colors-semantic-destructive"),
      border: noBorder,
    },
    hover: dangerHover,
    pressed: dangerPressed,
    disabled: {
      background: "transparent",
      color: disabledInk,
      border: noBorder,
    },
    loading: {
      background: "transparent",
      color: token("--ct-colors-ink-muted"),
      border: noBorder,
    },
  }),
  paint({
    family: "tab",
    tones: ["default"],
    rest: {
      background: "transparent",
      color: token("--ct-component-tab-textColor"),
    },
    hover: {
      background: token("--ct-component-tab-hoverBackgroundColor"),
      color: token("--ct-component-tab-selectedTextColor"),
    },
    pressed: {
      background: token("--ct-component-tab-pressedBackgroundColor"),
      color: token("--ct-component-tab-selectedTextColor"),
    },
    disabled: {
      background: "transparent",
      color: disabledInk,
    },
  }),
  // An item draws no surface of its own at rest or when unavailable: its menu
  // paints {colors.surface-1} (Design §12.2), and an entry of a list in a
  // panel or a table sits on that container. A fill here would box every
  // entry whose container is on another surface.
  paint({
    family: "menu_item",
    tones: ["default"],
    rest: {
      background: "transparent",
      color: token("--ct-colors-ink"),
      border: noBorder,
    },
    hover: {
      background: token("--ct-component-menu-item-hoverBackgroundColor"),
    },
    pressed: {
      background: token("--ct-component-menu-item-pressedBackgroundColor"),
    },
    disabled: {
      background: "transparent",
      color: disabledInk,
      border: noBorder,
    },
  }),
  paint({
    family: "menu_item",
    tones: ["destructive"],
    rest: {
      background: "transparent",
      color: token("--ct-colors-semantic-destructive"),
      border: noBorder,
    },
    hover: dangerHover,
    pressed: dangerPressed,
    disabled: {
      background: "transparent",
      color: disabledInk,
      border: noBorder,
    },
  }),
  chip(["neutral"], {
    background: token("--ct-component-chip-backgroundColor"),
    color: token("--ct-component-chip-textColor"),
    border: token("--ct-component-chip-border"),
  }),
  // The dashed caution border is the unresolved mention's cue, with its `?`.
  chip(["unresolved"], {
    background: token("--ct-component-chip-backgroundColor"),
    color: token("--ct-component-chip-textColor"),
    border: `1px dashed ${token("--ct-colors-semantic-caution")}`,
  }),
  chip(["resolved", "auto_resolved"], {
    background: token("--ct-component-chip-backgroundColor"),
    color: token("--ct-colors-ink"),
    border: token("--ct-component-chip-border"),
  }),
  chip(["dismissed"], {
    background: "transparent",
    color: token("--ct-colors-ink-muted"),
    border: hairline,
  }),
] as const;

const disabled = ':is(:disabled, [aria-disabled="true"])';
const loading = '[aria-busy="true"]';
// Hover and pressed belong to an enabled control that is not loading.
const responsive = `:not(:disabled, [aria-disabled="true"], ${loading})`;
// A control is the chosen one by the attribute its role calls for: a tab or
// an option is selected, a choice is checked, a toggle is pressed, and a
// location or navigation entry is current.
// Every arm weighs one attribute, so a chosen rule never outweighs the
// disabled rule that follows it: the aria-current arm sits in :where().
const chosen =
  ':is([aria-selected="true"], [aria-checked="true"], [aria-pressed="true"], :where([aria-current]:not([aria-current="false"])))';

function selector(
  family: CartularyControlFamily,
  tones: readonly string[],
  state = "",
) {
  const tone =
    tones.length === 1
      ? `[data-ct-tone="${tones[0]}"]`
      : `:is(${tones.map((name) => `[data-ct-tone="${name}"]`).join(", ")})`;
  return `[data-ct-control="${family}"]${tone}${state}`;
}

function rule(target: string, declared: Paint) {
  const lines = [
    declared.background === undefined
      ? ""
      : `  background-color: ${declared.background};`,
    declared.color === undefined ? "" : `  color: ${declared.color};`,
    declared.border === undefined ? "" : `  border: ${declared.border};`,
  ].filter((line) => line !== "");
  return `${target} {\n${lines.join("\n")}\n}`;
}

const selectedFill = {
  background: token("--ct-colors-surface-3"),
  color: token("--ct-colors-ink"),
  border: hairline,
} satisfies Paint;
// A selected control already rests on the hover fill, so both pointer states
// take the next one.
const selectedPointer = {
  background: token("--ct-colors-surface-4"),
} satisfies Paint;
const selectedIconButton = `${selector("icon_button", ["default"])}${chosen}`;
const selectedMenuItem = `${selector("menu_item", ["default"])}${chosen}`;
const selectedChip = `${selector("chip", cartularyControlTones.chip)}${chosen}`;

function typography(role: "button" | "ui") {
  return (
    [
      "fontFamily",
      "fontSize",
      "fontWeight",
      "lineHeight",
      "letterSpacing",
    ] as const
  )
    .map(
      (property) =>
        `  ${property.replace(/[A-Z]/gu, (letter) => `-${letter.toLowerCase()}`)}: ${token(`--ct-typography-${role}-${property}`)};`,
    )
    .join("\n");
}

function padded(tone: "primary" | "secondary" | "danger") {
  return `  padding: ${token(`--ct-component-button-${tone}-padding`)};
  border-radius: ${token(`--ct-component-button-${tone}-rounded`)};`;
}

/**
 * The layout a control has when its component sets none. These rules have no
 * specificity, so any rule or inline style of the component replaces them.
 */
const layoutRules = `:where([data-ct-control]) {
  box-sizing: border-box;
  margin: 0;
  border: ${noBorder};
  max-inline-size: 100%;
  overflow-wrap: anywhere;
  cursor: pointer;
}
:where([data-ct-control="button"], [data-ct-control="icon_button"], [data-ct-control="chip"]) {
${typography("button")}
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: ${token("--ct-spacing-xs")};
}
:where([data-ct-control="tab"], [data-ct-control="menu_item"]) {
${typography("ui")}
}
:where(${selector("button", ["primary"])}) {
${padded("primary")}
}
:where(${selector("button", ["secondary", "ghost"])}) {
${padded("secondary")}
}
:where(${selector("button", ["danger"])}) {
${padded("danger")}
}
:where(${selector("button", ["quiet"])}, [data-ct-control="button"][data-ct-size="compact"], [data-ct-control="icon_button"]) {
  padding: ${token("--ct-component-button-quiet-padding")};
  border-radius: ${token("--ct-component-button-quiet-rounded")};
  min-block-size: ${token("--ct-component-button-quiet-minBlockSize")};
  white-space: nowrap;
}
:where([data-ct-control="icon_button"]) {
  padding: 0;
  min-inline-size: ${token("--ct-component-button-quiet-minBlockSize")};
}
/* An icon button sits on a line of text as a labelled button does. A glyph has
   no baseline, so an empty label's line box gives the button a label's. It
   takes no inline room, and its line is shorter than the least block size. */
:where([data-ct-control="icon_button"])::after {
  content: "\\200b";
  order: -1;
  inline-size: 0;
  margin-inline-end: calc(-1 * ${token("--ct-spacing-xs")});
}
:where([data-ct-control="chip"], [${cartularyInformationChipAttribute}]) {
  padding: ${token("--ct-component-chip-padding")};
  border-radius: ${token("--ct-component-chip-rounded")};
}
:where([data-ct-control="tab"]) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: ${token("--ct-spacing-xs")};
  padding: ${token("--ct-spacing-xs")} ${token("--ct-spacing-sm")};
  border-radius: 0;
}
:where([data-ct-control="menu_item"]) {
  display: flex;
  align-items: center;
  inline-size: 100%;
  padding: ${token("--ct-spacing-sm")};
  border-radius: ${token("--ct-rounded-xs")};
  text-align: start;
}`;

const stateRules = [
  `[data-ct-control] {
  transition-property: background-color, border-color, color;
  transition-duration: ${token("--ct-motion-duration-fast")};
  transition-timing-function: ${token("--ct-motion-easing-standard")};
}`,
  ...controlPaints.map((row) =>
    rule(selector(row.family, row.tones), row.rest),
  ),
  // An information-only chip has its tone's rest paint and no state.
  ...controlPaints.flatMap((row) =>
    row.family === "chip"
      ? [
          rule(
            row.tones
              .map((tone) => `[${cartularyInformationChipAttribute}="${tone}"]`)
              .join(", "),
            row.rest,
          ),
        ]
      : [],
  ),
  // The selected indicator takes the tab's lower edge in every state, so
  // selecting a tab does not move its label.
  `${selector("tab", ["default"])} {
  border: 0;
  border-block-end: 2px solid transparent;
}`,
  `${selector("tab", ["default"])}${chosen} {
  color: ${token("--ct-component-tab-selectedTextColor")};
  border-block-end: ${token("--ct-component-tab-selectedIndicator")};
}`,
  rule(selectedIconButton, selectedFill),
  rule(selectedMenuItem, selectedFill),
  // Weight is the selected item's cue that does not depend on colour.
  `${selectedMenuItem} {
  font-weight: 700;
}`,
  rule(selectedChip, {
    background: token("--ct-colors-surface-3"),
    color: token("--ct-colors-ink"),
    border: token("--ct-border-strong"),
  }),
  rule(`${selector("menu_item", ["default"])}:focus-visible`, {
    background: token("--ct-colors-surface-3"),
    color: token("--ct-colors-ink"),
  }),
  `@media (hover: hover) {\n${[
    ...controlPaints.map((row) =>
      rule(selector(row.family, row.tones, `:hover${responsive}`), row.hover),
    ),
    rule(`${selectedIconButton}:hover${responsive}`, selectedPointer),
    rule(`${selectedMenuItem}:hover${responsive}`, selectedPointer),
    rule(`${selectedChip}:hover${responsive}`, selectedPointer),
  ].join("\n")}\n}`,
  // Pressed follows hover, so a pressed control under the pointer shows
  // pressed.
  ...controlPaints.map((row) =>
    rule(selector(row.family, row.tones, `:active${responsive}`), row.pressed),
  ),
  rule(`${selectedIconButton}:active${responsive}`, selectedPointer),
  rule(`${selectedMenuItem}:active${responsive}`, selectedPointer),
  rule(`${selectedChip}:active${responsive}`, selectedPointer),
  ...controlPaints.flatMap((row) =>
    row.loading === undefined
      ? []
      : [rule(selector(row.family, row.tones, loading), row.loading)],
  ),
  `[data-ct-control]${loading} {
  cursor: progress;
}`,
  // A loading button shows a pending marker before its label. It is static,
  // so it needs no reduced-motion form.
  `:is([data-ct-control="button"], [data-ct-control="icon_button"])${loading}::before {
  content: "";
  flex: none;
  inline-size: 0.55em;
  block-size: 0.55em;
  border: ${token("--ct-border-strong")};
  border-color: currentColor;
  transform: rotate(45deg);
}`,
  // Disabled comes last: its fill and ink win over loading and over
  // selected. A chosen control keeps the cue that does not depend on colour
  // (a tab its indicator, a menu item its weight), so it still reads as the
  // chosen one.
  ...controlPaints.map((row) =>
    rule(selector(row.family, row.tones, disabled), row.disabled),
  ),
  `[data-ct-control]${disabled} {
  cursor: not-allowed;
}`,
  // The focus indicator is not among the transitioned properties, so it
  // appears at once.
  `[data-ct-control]:focus-visible {
  outline: ${token("--ct-component-focus-ring-border")};
  outline-offset: ${token("--ct-component-focus-ring-offset")};
}`,
  `@media (prefers-reduced-motion: reduce) {
  [data-ct-control] {
    transition-duration: min(${token("--ct-motion-duration-fast")}, ${token("--ct-motion-duration-reduced-max")});
  }
}`,
];

/** The one stylesheet of the control layer. The application mounts it once. */
export const cartularyControlLayerCssText = `${layoutRules}\n${stateRules.join("\n")}\n`;
