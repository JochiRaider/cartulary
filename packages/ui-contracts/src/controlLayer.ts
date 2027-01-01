import {
  type CartularyDesignTokenVarName,
  cartularyDesignTokenReference,
  cartularyTypeRoleCssText,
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
  // A mention chip names the state of its mention, and a cell's conflict mark
  // is a chip of its own tone (Design §12.2).
  chip: [
    "neutral",
    "unresolved",
    "resolved",
    "auto_resolved",
    "dismissed",
    "conflict",
  ],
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

/**
 * A field group is a `fieldset` on the layer. It is read, not pressed, so it
 * is not a control: it names its frame in this attribute and takes its box,
 * its boundary and its legend's type from the layer, and no state. `plain`
 * groups fields under a name; `bounded` also draws the boundary.
 */
export const cartularyFieldGroupAttribute = "data-ct-field-group";
export const cartularyFieldGroupFrames = ["plain", "bounded"] as const;
export type CartularyFieldGroupFrame =
  (typeof cartularyFieldGroupFrames)[number];

export function cartularyFieldGroupAttributes(
  frame: CartularyFieldGroupFrame,
): {
  readonly "data-ct-field-group": CartularyFieldGroupFrame;
} {
  return { "data-ct-field-group": frame };
}

/**
 * The text that names a field. `field` is the label of a field in a form,
 * which a group's legend shares; `command` is the label of a field that sits
 * in a row of commands, where it takes the commands' type. The attribute sits
 * on the element that holds only that text: the `label`, or a part of it when
 * the `label` also holds its field.
 */
export const cartularyFieldLabelAttribute = "data-ct-field-label";
export const cartularyFieldLabelRows = ["field", "command"] as const;
export type CartularyFieldLabelRow = (typeof cartularyFieldLabelRows)[number];

export function cartularyFieldLabelAttributes(row: CartularyFieldLabelRow): {
  readonly "data-ct-field-label": CartularyFieldLabelRow;
} {
  return { "data-ct-field-label": row };
}

/**
 * A field is a text input, a multiline text field or a select that stands as
 * a control of its own (Design §12.1). It names its box in this attribute.
 * `field` is the family's box, which the layer paints from the `text_input`
 * rows of §12.2. `content` is the box of an editor that takes it from what it
 * edits, a grid cell's editor or an editor on the slide canvas: the layer
 * names it and paints nothing.
 */
export const cartularyFieldAttribute = "data-ct-field";
export type CartularyFieldBox = "field" | "content";
/** Present while the field holds a change that is not saved: the dirty row. */
const fieldDirtyAttribute = "data-ct-dirty";

export function cartularyFieldAttributes(
  box: CartularyFieldBox,
  dirty: boolean,
): {
  readonly "data-ct-field": CartularyFieldBox;
  readonly "data-ct-dirty": "" | undefined;
} {
  return { "data-ct-field": box, "data-ct-dirty": dirty ? "" : undefined };
}

/**
 * A host holds a field that a library draws inside it, such as an editor
 * view. The layer frames the host as a field at rest, focused and invalid, by
 * what stands inside it, and the library lays the text out.
 */
export const cartularyFieldHostAttributes = {
  "data-ct-field": "host",
} as const;

/**
 * A choice is a checkbox or a radio button. Design §12.1 keeps both out of
 * the field family and names no family for them, so the browser draws a
 * choice and the layer adds its focus indicator only.
 */
export const cartularyChoiceAttribute = "data-ct-choice";
export type CartularyChoiceKind = "checkbox" | "radio";

export function cartularyChoiceAttributes(kind: CartularyChoiceKind): {
  readonly "data-ct-choice": CartularyChoiceKind;
} {
  return { "data-ct-choice": kind };
}

/**
 * A file chooser is the native file input, which draws its own button and
 * the chosen file's name. It names itself in this attribute, and the layer
 * paints that button as a secondary button at rest and in every state.
 */
export const cartularyFileChooserAttribute = "data-ct-file-chooser";

/**
 * A menu's surface is the box that holds its items. The layer paints it,
 * scrolls its items inside it and draws a band at an edge that cuts them
 * (Design §12.6). The part that draws the surface says which edges cut.
 */
export const cartularyMenuSurfaceAttribute = "data-ct-menu-surface";
export const cartularyMenuCutAttributes = {
  start: "data-cut-start",
  end: "data-cut-end",
} as const;

export function cartularyMenuSurfaceAttributes(cut: {
  readonly start: boolean;
  readonly end: boolean;
}): {
  readonly [cartularyMenuSurfaceAttribute]: "";
  readonly "data-cut-start": "" | undefined;
  readonly "data-cut-end": "" | undefined;
} {
  return {
    [cartularyMenuSurfaceAttribute]: "",
    [cartularyMenuCutAttributes.start]: cut.start ? "" : undefined,
    [cartularyMenuCutAttributes.end]: cut.end ? "" : undefined,
  };
}

/**
 * A button that opens a menu under itself shows a mark after its label. The
 * menu it opens, and a context menu, lists its entries as rows of one height:
 * under the button (`trigger`) or at a point of the window (`point`).
 */
export const cartularyMenuButtonAttribute = "data-ct-menu-button";
export const cartularyMenuListAttribute = "data-ct-menu-list";

/** What a state changes: the three properties the layer owns. */
/**
 * A picture part is a native button that is a part of a picture and not a
 * command: a slide's thumbnail, a mark over the slide, a region of the slide
 * on its canvas. The surface that draws the picture lays the part out and
 * shows which one is chosen or focused. The layer paints it at rest and under
 * the pointer, so pointer states are declared once for every button of the
 * client (Design §12.2) and the check of those states walks each kind.
 *
 * A `fill` kind changes its background under the pointer and under a press.
 * An `outline` kind shows an outline under the pointer; a press on it begins
 * an edit, a selection or a drag, which its surface draws.
 */
export const cartularyPicturePartAttribute = "data-ct-picture-part";
export const cartularyPicturePartKinds = {
  thumbnail: {
    cue: "fill",
    reason:
      "A picture of a slide that selects it. The picture marks the current one, which no tab or menu item can hold.",
  },
  marker: {
    cue: "fill",
    reason:
      "A mark over the slide in the colour of its meaning, which no tone carries.",
  },
  region: {
    cue: "outline",
    reason:
      "A region of the slide on its canvas: it has the slide's own look and no paint of its own.",
  },
  image_part: {
    cue: "outline",
    reason:
      "A mark or a cover over an image on the canvas: it has no paint of its own.",
  },
} as const satisfies Record<
  string,
  { readonly cue: "fill" | "outline"; readonly reason: string }
>;
export type CartularyPicturePartKind = keyof typeof cartularyPicturePartKinds;

export function cartularyPicturePartAttributes(
  kind: CartularyPicturePartKind,
): {
  readonly [cartularyPicturePartAttribute]: CartularyPicturePartKind;
} {
  return { [cartularyPicturePartAttribute]: kind };
}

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
  chip(["conflict"], {
    background: token("--ct-colors-surface-2"),
    color: token("--ct-colors-semantic-conflict"),
    border: `1px solid ${token("--ct-colors-semantic-conflict")}`,
  }),
] as const;

type PicturePartPaint<Cue extends "fill" | "outline"> = {
  readonly rest: Paint;
} & (Cue extends "fill"
  ? { readonly hover: Paint; readonly pressed: Paint }
  : {
      /** The outline a part shows under the pointer. */ readonly hover: string;
    });

// A kind's paint has the form its cue names, so a kind cannot be listed
// without its pointer states.
const picturePartPaints: {
  readonly [Kind in CartularyPicturePartKind]: PicturePartPaint<
    (typeof cartularyPicturePartKinds)[Kind]["cue"]
  >;
} = {
  // An entry of the slide list takes the pointer states of a list's item.
  thumbnail: {
    rest: { background: "transparent" },
    hover: {
      background: token("--ct-component-menu-item-hoverBackgroundColor"),
    },
    pressed: {
      background: token("--ct-component-menu-item-pressedBackgroundColor"),
    },
  },
  // A marker sits on the slide, so it is opaque. Its ink and its ring are
  // the caution colour in every state.
  marker: {
    rest: {
      background: token("--ct-colors-surface-1"),
      color: token("--ct-colors-semantic-caution"),
      border: `2px solid ${token("--ct-colors-semantic-caution")}`,
    },
    hover: {
      background: token("--ct-component-button-secondary-hoverBackgroundColor"),
    },
    pressed: {
      background: token(
        "--ct-component-button-secondary-pressedBackgroundColor",
      ),
    },
  },
  // Drawn over the slide's light ground.
  region: {
    rest: { background: "transparent" },
    hover: `1px dashed ${token("--ct-colors-canvas")}`,
  },
  // Drawn over a picture of any colour.
  image_part: {
    rest: { background: "transparent" },
    hover: `1px dashed ${token("--ct-colors-accent")}`,
  },
};
const picturePartKinds = Object.keys(
  picturePartPaints,
) as CartularyPicturePartKind[];
const picturePart = (kind: CartularyPicturePartKind, state = "") =>
  `[${cartularyPicturePartAttribute}="${kind}"]${state}`;

const disabled = ':is(:disabled, [aria-disabled="true"])';
const loading = '[aria-busy="true"]';
// Only a button and an icon button wait for a request (Design §12.2).
const waitingCommand = `:is([data-ct-control="button"], [data-ct-control="icon_button"])${loading}`;
// Hover and pressed belong to an enabled control that is not loading.
const responsive = `:not(:disabled, [aria-disabled="true"], ${loading})`;
// A control is the chosen one by the attribute its role calls for: a tab or
// an option is selected, a choice is checked, a toggle is pressed, and a
// location or navigation entry is current.
// Every arm weighs one attribute, so a chosen rule never outweighs the
// disabled rule that follows it: the aria-current arm sits in :where().
const chosen =
  ':is([aria-selected="true"], [aria-checked="true"], [aria-pressed="true"], :where([aria-current]:not([aria-current="false"])))';
// A tab is selected in a tablist, or current as a location button. A toggle
// is a button, so a tab that says it is pressed or checked is not painted.
const chosenTab =
  ':is([aria-selected="true"], :where([aria-current]:not([aria-current="false"])))';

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

// A part's surface shows the chosen and the focused part by rules of its
// own. Those name the part's class as well, and the guard here weighs
// nothing, so they outweigh a pointer state wherever the sheets are mounted.
function picturePartPointer(
  kind: CartularyPicturePartKind,
  state: "hover" | "pressed",
) {
  const declared = picturePartPaints[kind];
  const target = picturePart(
    kind,
    `${state === "hover" ? ":hover" : ":active"}:where(${responsive})`,
  );
  if (typeof declared.hover === "string")
    return state === "hover"
      ? [`${target} {\n  outline: ${declared.hover};\n}`]
      : [];
  return [
    rule(
      target,
      state === "hover"
        ? declared.hover
        : (declared as PicturePartPaint<"fill">).pressed,
    ),
  ];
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
// A toggle button that is on is `button.selected`, whatever its tone.
const selectedButton = `${selector("button", cartularyControlTones.button)}[aria-pressed="true"]`;
const selectedIconButton = `${selector("icon_button", ["default"])}${chosen}`;
const selectedMenuItem = `${selector("menu_item", ["default"])}${chosen}`;
const selectedChip = `${selector("chip", cartularyControlTones.chip)}${chosen}`;

/**
 * The block size of a default control (Design §8.3A). A padded button has it
 * at least and a field of one line exactly, so the two stand level in a row
 * whatever their type's line height makes of their text.
 */
const defaultControlBlockSize = "32px";

function padded(tone: "primary" | "secondary" | "danger") {
  return `  padding: ${token(`--ct-component-button-${tone}-padding`)};
  border-radius: ${token(`--ct-component-button-${tone}-rounded`)};
  min-block-size: ${defaultControlBlockSize};`;
}

/**
 * The layout a control has when its component sets none. These rules have no
 * specificity, so any rule or inline style of the component replaces them.
 */
const menuListEntry = `[${cartularyMenuListAttribute}] > [data-ct-control="menu_item"]`;

const layoutRules = `:where([data-ct-control]) {
  box-sizing: border-box;
  margin: 0;
  border: ${noBorder};
  max-inline-size: 100%;
  overflow-wrap: anywhere;
  cursor: pointer;
}
:where([data-ct-control="button"], [data-ct-control="icon_button"], [data-ct-control="chip"]) {
${cartularyTypeRoleCssText("button")}
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: ${token("--ct-spacing-xs")};
}
:where([data-ct-control="tab"], [data-ct-control="menu_item"]) {
${cartularyTypeRoleCssText("ui")}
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
}
/* A picture part has none of the browser's button: its surface gives it its
   box and its text. */
:where([${cartularyPicturePartAttribute}]) {
  border: 0;
  padding: 0;
  color: inherit;
  font: inherit;
}
/* A field group replaces the browser's frame: no margin, no inset and no
   boundary, unless its frame is bounded. */
:where(fieldset[${cartularyFieldGroupAttribute}]) {
  box-sizing: border-box;
  min-inline-size: 0;
  margin: 0;
  border: 0;
  padding: 0;
}
:where(fieldset[${cartularyFieldGroupAttribute}="bounded"]) {
  border: ${hairline};
  padding: ${token("--ct-spacing-sm")};
}
:where(fieldset[${cartularyFieldGroupAttribute}] > legend) {
  padding: 0;
}
:where(fieldset[${cartularyFieldGroupAttribute}="bounded"] > legend) {
  padding-inline: ${token("--ct-spacing-xs")};
}
/* The legend of a group and the label of a field take the compact metadata
   role whole, in the muted ink (Design §12.5). */
:where(fieldset[${cartularyFieldGroupAttribute}] > legend, [${cartularyFieldLabelAttribute}="field"]) {
  color: ${token("--ct-colors-ink-muted")};
${cartularyTypeRoleCssText("compact-metadata")}
}
:where([${cartularyFieldLabelAttribute}="command"]) {
${cartularyTypeRoleCssText("button")}
}
/* A field's box, and its type: the value of a field is default interface
   text (Design §6.2). A field shrinks with its place. */
:where([${cartularyFieldAttribute}="field"]) {
  box-sizing: border-box;
  margin: 0;
  min-inline-size: 0;
  max-inline-size: 100%;
  padding: ${token("--ct-component-text-input-padding")};
  border-radius: ${token("--ct-component-text-input-rounded")};
${cartularyTypeRoleCssText("ui")}
}
/* A field of one line is as high as a default control, whichever element
   draws it: a text input's line and a select's own line differ. A multiline
   field and a select that lists its options grow with their rows; a select
   lists its options when it has the multiple attribute or a size above
   one. */
:where(input[${cartularyFieldAttribute}="field"], select[${cartularyFieldAttribute}="field"]:not([multiple]):not([size]), select[${cartularyFieldAttribute}="field"][size="1"]:not([multiple])) {
  block-size: ${defaultControlBlockSize};
}
/* The host of a field that a library draws has the field's box alone. What
   it holds stands a pixel inside the border, where the focused and the
   invalid row draw their ring: content with a fill would cover it. */
:where([${cartularyFieldAttribute}="host"]) {
  box-sizing: border-box;
  padding: 1px;
  border-radius: ${token("--ct-component-text-input-rounded")};
}
/* A file chooser is as large as its button. The part that holds it shows the
   chosen file's name from the form's own state, so the input's text, which
   can differ from that state, is not drawn. */
:where([${cartularyFileChooserAttribute}]) {
  box-sizing: border-box;
  max-inline-size: 100%;
  font-size: 0;
  border-radius: ${token("--ct-component-button-secondary-rounded")};
}
:where([${cartularyFileChooserAttribute}])::file-selector-button {
${cartularyTypeRoleCssText("button")}
${padded("secondary")}
  margin: 0;
  cursor: pointer;
}
/* A menu's surface scrolls its own items and nothing under it. Its owner
   places it and gives it its room as a block-size limit. Its text has the
   colour of the place it opens from, which a browser's popover would not. */
:where([${cartularyMenuSurfaceAttribute}]) {
  box-sizing: border-box;
  overflow-y: auto;
  overscroll-behavior: contain;
  color: inherit;
}
/* A menu button's mark, and the menu it opens. */
[${cartularyMenuButtonAttribute}]::after {
  content: "";
  inline-size: 0;
  block-size: 0;
  margin-inline-start: ${token("--ct-spacing-xxs")};
  border-inline: 4px solid transparent;
  border-block-start: 4px solid currentColor;
}
[${cartularyMenuButtonAttribute}]:empty::after {
  margin-inline-start: 0;
}
/* The mark alone stands beside the button it belongs to. It takes the least
   width a dense target has (Design §8.3A), with the mark in its middle. */
:where([${cartularyMenuButtonAttribute}]:empty) {
  inline-size: 24px;
  padding-inline: 0;
}
:where([${cartularyMenuListAttribute}]) {
  z-index: 30;
  display: flex;
  flex-direction: column;
  min-inline-size: 12rem;
  padding: ${token("--ct-spacing-xxs")};
}
:where([${cartularyMenuListAttribute}="trigger"]) {
  position: absolute;
  inset-block-start: calc(100% + 2px);
  inset-inline-start: 0;
}
/* A menu at a point has the window for its room. */
:where([${cartularyMenuListAttribute}="point"]) {
  position: fixed;
  max-block-size: 100dvh;
}
:where(${menuListEntry}) {
  min-block-size: 32px;
  padding: ${token("--ct-spacing-xxs")} ${token("--ct-spacing-sm")};
  white-space: nowrap;
}
/* A choice among several shows a check mark on the current one, and an entry
   that turns something on and off shows one while it is on. */
${menuListEntry}[aria-checked]::before {
  content: "";
  flex: none;
  inline-size: 1.25rem;
}
${menuListEntry}[aria-checked="true"]::before {
  content: "\\2713";
}
/* The command of a disclosure keeps the browser's marker, which is drawn on
   a list item only. Its box is as wide as its label, its label wraps, and a
   block container centres it as a button's flex box does. This rule follows
   the button's rules, which weigh as little and set the same properties. */
:where(summary[data-ct-control="button"]) {
  display: list-item;
  align-content: center;
  inline-size: fit-content;
  white-space: normal;
}`;

// The file chooser's button takes the secondary button's paint in each state.
const secondaryButton = controlPaints.find(
  (row) =>
    row.family === "button" &&
    (row.tones as readonly string[]).includes("secondary"),
);
if (secondaryButton === undefined)
  throw new Error("The control layer has no secondary button.");
const fileChooser = `[${cartularyFileChooserAttribute}]`;
const fileChooserButton = (state = "", pointer = "") =>
  `${fileChooser}${state}::file-selector-button${pointer}`;

// The `text_input` rows of Design §12.2. A row whose border is two pixels
// wide is drawn as the field's one-pixel border and a one-pixel ring inside
// it in the same colour: a border that changed its width would move the
// field's text by a pixel in that state.
type FieldPaint = {
  readonly background: string;
  readonly color: string;
  readonly border: string;
  /** The colour of the ring that makes a one-pixel border two. */
  readonly ring?: string;
};
const field = `[${cartularyFieldAttribute}="field"]`;
const fieldRest = {
  background: token("--ct-component-text-input-backgroundColor"),
  color: token("--ct-component-text-input-textColor"),
} as const;
const fieldHost = `[${cartularyFieldAttribute}="host"]`;
/**
 * One row for a field in `state`, and for a host in `hostState` where a host
 * can show the row: a host reads the state from what stands inside it.
 */
function fieldRule(
  state: string,
  row: FieldPaint,
  more: readonly string[],
  hostState?: string,
) {
  const paint = (selector: string) => `${selector} {
  background-color: ${row.background};
  color: ${row.color};
  border: ${row.border};
  box-shadow: ${row.ring === undefined ? "none" : `inset 0 0 0 1px ${row.ring}`};${more.map((line) => `\n  ${line}`).join("")}
}`;
  return [
    paint(`${field}${state}`),
    ...(hostState === undefined ? [] : [paint(`${fieldHost}${hostState}`)]),
  ];
}
// Every state sets the same four properties and weighs the same, so the
// order below is the rows' precedence, lowest first: default, read-only,
// dirty, focused, invalid, disabled. A content box is named by no rule.
const fieldRules = [
  fieldRule(
    "",
    { ...fieldRest, border: token("--ct-component-text-input-border") },
    [],
    "",
  ),
  // A placeholder is read, so it takes the subtle ink at full strength.
  `${field}::placeholder {
  color: ${token("--ct-colors-ink-subtle")};
  opacity: 1;
}`,
  fieldRule(
    ':is([readonly], [aria-readonly="true"])',
    {
      background: token("--ct-colors-surface-2"),
      color: token("--ct-colors-ink-muted"),
      border: hairline,
    },
    [],
  ),
  fieldRule(
    `[${fieldDirtyAttribute}]`,
    {
      ...fieldRest,
      border: `1px dashed ${token("--ct-colors-semantic-caution")}`,
    },
    [],
  ),
  // The focus indicator stands outside the border, and stays on a field that
  // is held unavailable or is invalid: those rows change the paint only.
  fieldRule(
    ":focus-visible",
    {
      ...fieldRest,
      border: `1px solid ${token("--ct-colors-hairline-focus")}`,
      ring: token("--ct-colors-hairline-focus"),
    },
    [
      `outline: ${token("--ct-component-focus-ring-border")};`,
      `outline-offset: ${token("--ct-component-focus-ring-offset")};`,
    ],
    ":focus-within",
  ),
  fieldRule(
    '[aria-invalid="true"]',
    {
      background: fieldRest.background,
      color: token("--ct-colors-ink"),
      border: `1px solid ${token("--ct-colors-semantic-conflict")}`,
      ring: token("--ct-colors-semantic-conflict"),
    },
    [],
    ':has([aria-invalid="true"])',
  ),
  fieldRule(
    disabled,
    {
      background: token("--ct-colors-surface-2"),
      color: disabledInk,
      border: hairline,
    },
    ["cursor: not-allowed;"],
  ),
].flat();

const menuSurface = `[${cartularyMenuSurfaceAttribute}]`;
const menuElevation = token("--ct-elevation-popover");
const menuCutBand = (offset: string) =>
  `inset 0 ${offset} 0.6rem -0.5rem color-mix(in srgb, ${token("--ct-colors-ink")} 45%, transparent)`;

const stateRules = [
  `[data-ct-control], [${cartularyPicturePartAttribute}] {
  transition-property: background-color, border-color, color;
  transition-duration: ${token("--ct-motion-duration-fast")};
  transition-timing-function: ${token("--ct-motion-easing-standard")};
}`,
  `${fileChooserButton()} {
  transition-property: background-color, border-color, color;
  transition-duration: ${token("--ct-motion-duration-fast")};
  transition-timing-function: ${token("--ct-motion-easing-standard")};
}`,
  rule(fileChooserButton(), secondaryButton.rest),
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
  ...picturePartKinds.map((kind) =>
    rule(picturePart(kind), picturePartPaints[kind].rest),
  ),
  // The selected indicator takes the tab's lower edge in every state, so
  // selecting a tab does not move its label.
  `${selector("tab", ["default"])} {
  border: 0;
  border-block-end: 2px solid transparent;
}`,
  `${selector("tab", ["default"])}${chosenTab} {
  color: ${token("--ct-component-tab-selectedTextColor")};
  border-block-end: ${token("--ct-component-tab-selectedIndicator")};
}`,
  rule(selectedButton, selectedFill),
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
    rule(`${selectedButton}:hover${responsive}`, selectedPointer),
    rule(`${selectedIconButton}:hover${responsive}`, selectedPointer),
    rule(`${selectedMenuItem}:hover${responsive}`, selectedPointer),
    rule(`${selectedChip}:hover${responsive}`, selectedPointer),
    rule(fileChooserButton(responsive, ":hover"), secondaryButton.hover),
    ...picturePartKinds.flatMap((kind) => picturePartPointer(kind, "hover")),
  ].join("\n")}\n}`,
  // Pressed follows hover, so a pressed control under the pointer shows
  // pressed.
  ...controlPaints.map((row) =>
    rule(selector(row.family, row.tones, `:active${responsive}`), row.pressed),
  ),
  rule(`${selectedButton}:active${responsive}`, selectedPointer),
  rule(`${selectedIconButton}:active${responsive}`, selectedPointer),
  rule(`${selectedMenuItem}:active${responsive}`, selectedPointer),
  rule(`${selectedChip}:active${responsive}`, selectedPointer),
  rule(fileChooserButton(responsive, ":active"), secondaryButton.pressed),
  ...picturePartKinds.flatMap((kind) => picturePartPointer(kind, "pressed")),
  // Disabled follows the pointer states and selected, so its fill and ink win
  // over theirs. A chosen control keeps the cue that does not depend on colour
  // (a tab its indicator, a menu item its weight), so it still reads as the
  // chosen one.
  ...controlPaints.map((row) =>
    rule(selector(row.family, row.tones, disabled), row.disabled),
  ),
  `[data-ct-control]${disabled} {
  cursor: not-allowed;
}`,
  rule(fileChooserButton(disabled), secondaryButton.disabled),
  `${fileChooserButton(disabled)} {
  cursor: not-allowed;
}`,
  // Loading comes last: a command that waits for its own request also says
  // that it is unavailable, and it is drawn as waiting until the request ends
  // (Design §12.3).
  ...controlPaints.flatMap((row) =>
    row.loading === undefined
      ? []
      : [rule(selector(row.family, row.tones, loading), row.loading)],
  ),
  `${waitingCommand} {
  cursor: progress;
}`,
  // Its pending marker stands before its label. It is static, so it needs no
  // reduced-motion form.
  `${waitingCommand}::before {
  content: "";
  flex: none;
  inline-size: 0.55em;
  block-size: 0.55em;
  border: ${token("--ct-border-strong")};
  border-color: currentColor;
  transform: rotate(45deg);
}`,
  ...fieldRules,
  // A menu's surface (Design §12.2), and the band of an edge that cuts its
  // items. The band lies inside the box beside the surface's elevation, stays
  // at the edge while the items scroll and leaves the surface its colour.
  `${menuSurface} {
  background-color: ${token("--ct-colors-surface-1")};
  border: ${hairline};
  border-radius: ${token("--ct-rounded-md")};
  box-shadow: ${menuElevation};
}`,
  `${menuSurface}[${cartularyMenuCutAttributes.start}] {
  box-shadow: ${menuCutBand("0.7rem")}, ${menuElevation};
}`,
  `${menuSurface}[${cartularyMenuCutAttributes.end}] {
  box-shadow: ${menuCutBand("-0.7rem")}, ${menuElevation};
}`,
  `${menuSurface}[${cartularyMenuCutAttributes.start}][${cartularyMenuCutAttributes.end}] {
  box-shadow: ${menuCutBand("0.7rem")}, ${menuCutBand("-0.7rem")}, ${menuElevation};
}`,
  // The one focus ring of the client. A place that is no part of the layer, a
  // link, a disclosure or a region that scrolls, takes it with no
  // specificity, so a surface that clips the ring can draw it inside an edge.
  // The ring is not among the transitioned properties: it appears at once.
  `:where(:focus-visible), [data-ct-control]:focus-visible, ${fileChooser}:focus-visible, [${cartularyChoiceAttribute}]:focus-visible {
  outline: ${token("--ct-component-focus-ring-border")};
  outline-offset: ${token("--ct-component-focus-ring-offset")};
}`,
  // The ring of a menu's entry sits inside the entry, and the ring of a menu
  // that has none to focus inside the menu, where the menu does not clip it.
  `${menuListEntry}:focus-visible, [${cartularyMenuListAttribute}]:focus-visible {
  outline: ${token("--ct-component-focus-ring-border")};
  outline-offset: -2px;
}`,
  `@media (prefers-reduced-motion: reduce) {
  [data-ct-control], [${cartularyPicturePartAttribute}], ${fileChooserButton()} {
    transition-duration: min(${token("--ct-motion-duration-fast")}, ${token("--ct-motion-duration-reduced-max")});
  }
}`,
];

/** The one stylesheet of the control layer. The application mounts it once. */
export const cartularyControlLayerCssText = `${layoutRules}\n${stateRules.join("\n")}\n`;
