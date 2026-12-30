import {
  type CartularyChoiceKind,
  type CartularyControlFamily,
  type CartularyControlSize,
  type CartularyControlTone,
  type CartularyFieldBox,
  type CartularyFieldGroupFrame,
  type CartularyFieldLabelRow,
  type CartularyPicturePartKind,
  cartularyChoiceAttributes,
  cartularyControlAttributes,
  cartularyFieldAttributes,
  cartularyFieldGroupAttributes,
  cartularyFieldLabelAttributes,
  cartularyFileChooserAttribute,
  cartularyInformationChipAttributes,
  cartularyMenuSurfaceAttributes,
  cartularyPicturePartAttributes,
} from "@cartulary/ui-contracts";
import {
  type ComponentProps,
  type CSSProperties,
  createContext,
  type FocusEvent,
  type FocusEventHandler,
  type MouseEvent,
  type Ref,
  type RefObject,
  useCallback,
  useContext,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import {
  type MenuRoom,
  useMenuFocusInView,
  useMenuRoom,
  useMenuScrollCut,
} from "./menuRoom";

/** The properties the layer's stylesheet owns on a control. */
type ControlPaintProperty =
  | "background"
  | "backgroundColor"
  | "border"
  | "borderBlock"
  | "borderBlockEnd"
  | "borderBlockStart"
  | "borderBottom"
  | "borderColor"
  | "borderInline"
  | "borderInlineEnd"
  | "borderInlineStart"
  | "borderLeft"
  | "borderRight"
  | "borderStyle"
  | "borderTop"
  | "borderWidth"
  | "boxShadow"
  | "color"
  | "cursor"
  | "opacity"
  | "outline"
  | "outlineOffset";

/**
 * The style of a control on the layer: layout only. A background, a text
 * colour or a border set inline would hide the layer's hover, pressed,
 * selected, loading and disabled rules, so this type has no place for one.
 */
export type ControlLayoutStyle = CSSProperties & {
  readonly [Property in ControlPaintProperty]?: never;
};

type LayerProps<
  Element extends
    | "a"
    | "button"
    | "fieldset"
    | "input"
    | "label"
    | "span"
    | "summary",
> = Omit<ComponentProps<Element>, "style"> & {
  readonly style?: ControlLayoutStyle | undefined;
};

/**
 * A button of the layer takes no `aria-busy` and no `aria-disabled` from its
 * caller: a control says `pending` or `disabled`, and the layer writes each
 * state in its one form.
 */
type NativeButtonProps = Omit<
  LayerProps<"button">,
  "aria-busy" | "aria-disabled"
> & {
  readonly "aria-busy"?: never;
  readonly "aria-disabled"?: never;
};

/**
 * What a command adds to a native button. `pending` says that the command's
 * own request is running. `disabled` says that it is unavailable for any
 * other reason. Design gives a loading state to the button and the icon
 * button only, so only they take `pending`.
 */
type CommandProps = NativeButtonProps & {
  readonly pending?: boolean | undefined;
};

/** An unavailable control hears no activation: neither its handler nor its form. */
/**
 * True inside a field group that is unavailable. A natively disabled
 * `fieldset` disables everything inside it at once, the control that holds
 * keyboard focus included, and the browser then drops focus. So the group
 * tells the layer's parts instead, and each is unavailable by its own rule
 * (Design §12.2): the one that holds focus stays focusable until focus
 * departs.
 */
const GroupUnavailable = createContext(false);

/** Whether a part is unavailable: by its own word, or by its group's. */
function useUnavailable(own: boolean) {
  return useContext(GroupUnavailable) || own;
}

function ignoreActivation(event: MouseEvent<HTMLButtonElement>) {
  event.preventDefault();
}

/**
 * Whether a control holds keyboard focus, with the two handlers that follow
 * it. Only the document says where focus is: a window that loses focus sends
 * a blur and leaves the control the active element, and focus also departs
 * with no blur event when the control is moved in the document or hidden. So
 * a blur counts only once the control is no longer the active element, and
 * every commit checks again.
 */
export function useHoldsFocus<Control extends HTMLElement>() {
  const [focused, setFocused] = useState(false);
  const focusedControl = useRef<Control | null>(null);
  useLayoutEffect(() => {
    const control = focusedControl.current;
    if (focused && control?.ownerDocument.activeElement !== control)
      setFocused(false);
  });
  return [
    focused,
    {
      onBlur(event: FocusEvent<Control>) {
        const control = event.currentTarget;
        if (control.ownerDocument.activeElement !== control) setFocused(false);
      },
      onFocus(event: FocusEvent<Control>) {
        focusedControl.current = event.currentTarget;
        setFocused(true);
      },
    },
  ] as const;
}

/**
 * A native button on the control layer. The layer's stylesheet paints it, so
 * `style` is for layout only: a background, text colour or border set here
 * would hide the hover, pressed, selected, loading and disabled rules.
 *
 * An unavailable control says `aria-disabled="true"`, and a pending one
 * `aria-busy="true"` as well. A browser takes focus from a button that is
 * natively disabled, so the layer disables a control natively only while it
 * does not hold focus:
 *
 * - a pending command stays a tab stop for as long as its request runs;
 * - a control that becomes unavailable while it holds focus stays focusable
 *   until focus departs, and from then it is no tab stop.
 *
 * A control held this way acts on nothing. A place that returns focus to a
 * control reads `:disabled` to learn whether it can take focus.
 */
function ControlButton<Family extends CartularyControlFamily>({
  disabled: own = false,
  family,
  onBlur,
  onClick,
  onFocus,
  pending = false,
  size,
  tone,
  type = "button",
  ...props
}: CommandProps & {
  readonly family: Family;
  readonly size?: CartularyControlSize | undefined;
  readonly tone: CartularyControlTone<Family>;
}) {
  const disabled = useUnavailable(own);
  const [focused, focus] = useHoldsFocus<HTMLButtonElement>();
  const unavailable = disabled || pending;
  const held = unavailable && (pending || focused);
  return (
    <button
      {...props}
      {...cartularyControlAttributes(family, tone, size)}
      type={type}
      aria-busy={pending || undefined}
      aria-disabled={unavailable || undefined}
      disabled={unavailable && !held}
      onBlur={(event) => {
        focus.onBlur(event);
        onBlur?.(event);
      }}
      onClick={held ? ignoreActivation : onClick}
      onFocus={(event) => {
        focus.onFocus(event);
        onFocus?.(event);
      }}
    />
  );
}

/**
 * `size="compact"` gives any tone the quiet command's box, for a bar, a
 * panel header or a grid row. A quiet button is compact already.
 */
export function Button({
  size,
  tone,
  ...props
}: CommandProps & {
  readonly size?: CartularyControlSize | undefined;
  readonly tone: CartularyControlTone<"button">;
}) {
  return <ControlButton {...props} family="button" size={size} tone={tone} />;
}

/** An icon-only control. Its label is its accessible name and its tooltip. */
export function IconButton({
  label,
  tone = "default",
  ...props
}: Omit<CommandProps, "aria-label" | "title"> & {
  readonly label: string;
  readonly tone?: CartularyControlTone<"icon_button"> | undefined;
}) {
  return (
    <ControlButton
      {...props}
      aria-label={label}
      family="icon_button"
      title={label}
      tone={tone}
    />
  );
}

/**
 * A part of a picture: a native button that is not a command, such as a
 * slide's thumbnail or a region of the slide on its canvas. The layer paints
 * it at rest and under the pointer by its kind. Its surface lays it out and
 * shows which part is chosen or focused.
 */
export function PicturePart({
  disabled: own = false,
  kind,
  type = "button",
  ...props
}: NativeButtonProps & { readonly kind: CartularyPicturePartKind }) {
  return (
    <button
      {...props}
      {...cartularyPicturePartAttributes(kind)}
      type={type}
      disabled={useUnavailable(own)}
    />
  );
}

/**
 * A tab in a tablist, or a location button that names the current place. It
 * is chosen by `aria-selected` or `aria-current`. A control that switches
 * something on and off is a toggle button, so this type has no place for
 * `aria-pressed` or `aria-checked`, and the layer does not paint them.
 */
export function Tab(
  props: Omit<NativeButtonProps, "aria-checked" | "aria-pressed"> & {
    readonly "aria-checked"?: never;
    readonly "aria-pressed"?: never;
  },
) {
  return <ControlButton {...props} family="tab" tone="default" />;
}

/**
 * The tab a key moves to in a horizontal tablist, or null when the key is not
 * one of the tablist's keys. The arrows wrap, Home and End take the first and
 * the last tab, and a disabled tab is passed over.
 */
export function tabListKeyTarget(
  key: string,
  current: number,
  enabled: readonly boolean[],
): number | null {
  const count = enabled.length;
  const step =
    key === "ArrowRight" || key === "Home"
      ? 1
      : key === "ArrowLeft" || key === "End"
        ? -1
        : 0;
  if (step === 0 || count === 0) return null;
  // Home and End search from just outside the list, the arrows from the tab.
  const origin = key === "Home" ? -1 : key === "End" ? count : current;
  for (let moved = 1; moved <= count; moved += 1) {
    const index = (((origin + step * moved) % count) + count) % count;
    if (enabled[index]) return index;
  }
  return null;
}

/** An item of a menu or a listbox. */
export function MenuItem({
  tone = "default",
  ...props
}: NativeButtonProps & {
  readonly tone?: CartularyControlTone<"menu_item"> | undefined;
}) {
  return <ControlButton {...props} family="menu_item" tone={tone} />;
}

/**
 * The style of a menu's surface: its place and the layout of its items. The
 * layer's stylesheet paints the surface, rounds it and scrolls its items, so
 * this type has no place for those.
 */
export type MenuSurfaceStyle = ControlLayoutStyle & {
  readonly [Property in
    | "borderRadius"
    | "overflow"
    | "overflowY"
    | "overscrollBehavior"]?: never;
};

type MenuSurfaceProps = Omit<ComponentProps<"div">, "role" | "style"> & {
  /**
   * Where the owner places the surface. The surface then takes the room on
   * that side of its control and no more (Design §12.6). An owner that
   * places the surface by other means gives its room as `style.maxBlockSize`.
   */
  readonly room?: MenuRoom | undefined;
  readonly style?: MenuSurfaceStyle | undefined;
};

/** One element for the layer's hooks and for the ref its owner passes. */
function useSharedRef<Element>(
  inner: RefObject<Element | null>,
  outer: Ref<Element> | undefined,
) {
  return useCallback(
    (node: Element | null) => {
      inner.current = node;
      if (typeof outer === "function") {
        const release = outer(node);
        if (typeof release === "function")
          return () => {
            inner.current = null;
            release();
          };
      } else if (outer) outer.current = node;
      return undefined;
    },
    [inner, outer],
  );
}

/**
 * The surface of a menu, mounted while the menu is open. The layer paints it.
 * It scrolls its items alone, says which of its edges cut them, and brings
 * the item that takes focus inside its box.
 */
function MenuSurface({
  holds,
  ref,
  room,
  style,
  ...props
}: MenuSurfaceProps & { readonly holds: "items" | "menus" }) {
  const surface = useRef<HTMLDivElement | null>(null);
  const cut = useMenuScrollCut(surface);
  useMenuFocusInView(surface);
  const measured = useMenuRoom(surface, room?.side, room?.anchor);
  return (
    <div
      {...props}
      {...cartularyMenuSurfaceAttributes(cut)}
      {...(holds === "items" ? { role: "menu" } : null)}
      ref={useSharedRef(surface, ref)}
      style={measured === null ? style : { ...style, maxBlockSize: measured }}
    />
  );
}

/**
 * A menu whose items lie on its own surface. Render it while the menu is
 * open; its owner places it, opens and closes it and moves focus in it.
 */
export function Menu(props: MenuSurfaceProps) {
  return <MenuSurface {...props} holds="items" />;
}

/**
 * A surface that holds one or more menus beside text that is no item. Each
 * menu on it is a `MenuItems`.
 */
export function MenuPanel(props: MenuSurfaceProps) {
  return <MenuSurface {...props} holds="menus" />;
}

/** A menu on a `MenuPanel`: the items, with no surface of their own. */
export function MenuItems(props: Omit<ComponentProps<"div">, "role">) {
  return <div {...props} role="menu" />;
}

/**
 * A chip that acts when activated. A mention chip's tone is its state; the
 * tone `conflict` is a cell's conflict mark.
 */
export function Chip({
  tone = "neutral",
  ...props
}: NativeButtonProps & {
  readonly tone?: CartularyControlTone<"chip"> | undefined;
}) {
  return <ControlButton {...props} family="chip" tone={tone} />;
}

/**
 * A chip that is read and not pressed. It is not a control: it has its tone's
 * rest paint and no hover, pressed or selected state.
 */
export function InformationChip({
  tone = "neutral",
  ...props
}: LayerProps<"span"> & {
  readonly tone?: CartularyControlTone<"chip"> | undefined;
}) {
  return <span {...props} {...cartularyInformationChipAttributes(tone)} />;
}

/** A link that reads as a button, such as a download. It stays a link. */
export function ButtonLink({
  tone,
  ...props
}: LayerProps<"a"> & {
  readonly tone: CartularyControlTone<"button">;
}) {
  return <a {...props} {...cartularyControlAttributes("button", tone)} />;
}

/**
 * The summary of a disclosure, drawn as a command. A `details` element needs
 * a `summary`, which cannot be a button, so it takes the button's paint.
 */
export function DisclosureSummary({
  tone = "quiet",
  ...props
}: LayerProps<"summary"> & {
  readonly tone?: CartularyControlTone<"button"> | undefined;
}) {
  return <summary {...props} {...cartularyControlAttributes("button", tone)} />;
}

/**
 * A group of fields under one name: a `fieldset` whose box, boundary and
 * legend type come from the layer. Name it with a `legend` child or an
 * `aria-label`. `bounded` draws the group's boundary.
 *
 * `disabled` makes every part of the layer inside the group unavailable, at
 * any depth. The `fieldset` itself says `aria-disabled` and is not natively
 * disabled, so the part that holds keyboard focus keeps it by its own rule.
 */
export function FieldGroup({
  disabled: own = false,
  frame = "plain",
  ...props
}: LayerProps<"fieldset"> & {
  readonly frame?: CartularyFieldGroupFrame | undefined;
}) {
  const unavailable = useUnavailable(own);
  return (
    <GroupUnavailable value={unavailable}>
      <fieldset
        {...props}
        {...cartularyFieldGroupAttributes(frame)}
        aria-disabled={unavailable || undefined}
      />
    </GroupUnavailable>
  );
}

/**
 * The label of a field. `row="command"` is for a field that sits in a row of
 * commands: its label takes the commands' type, so the row reads as one line.
 */
export function FieldLabel({
  row = "field",
  ...props
}: LayerProps<"label"> & {
  readonly row?: CartularyFieldLabelRow | undefined;
}) {
  // biome-ignore lint/a11y/noLabelWithoutControl: the caller passes htmlFor or wraps the control.
  return <label {...props} {...cartularyFieldLabelAttributes(row)} />;
}

/**
 * The text of a label that also holds its field. The `label` stays the
 * caller's element, for its layout; this part gives the text that names the
 * field its type, so the field and a message inside the label do not take it.
 */
export function FieldLabelText({
  row = "field",
  ...props
}: LayerProps<"span"> & {
  readonly row?: CartularyFieldLabelRow | undefined;
}) {
  return <span {...props} {...cartularyFieldLabelAttributes(row)} />;
}

type FieldElement = "input" | "select" | "textarea";

/**
 * A field's box and the style that goes with it. `content` is for an editor
 * that takes its box from what it edits: a grid cell's editor or an editor on
 * the slide canvas (Design §12.1). The layer paints nothing of it, so its
 * style is its owner's. The layer paints a `field`, so that style is layout.
 */
type FieldBoxProps = {
  readonly [Box in CartularyFieldBox]: Box extends "content"
    ? {
        readonly box: Box;
        readonly style?: CSSProperties | undefined;
      }
    : {
        readonly box?: Box | undefined;
        readonly style?: ControlLayoutStyle | undefined;
      };
}[CartularyFieldBox];

/**
 * What a field adds to its native element. `dirty` says that the field holds
 * a change that is not saved. A caller says `disabled`; the layer writes the
 * unavailable state.
 */
type FieldProps<
  Element extends FieldElement,
  Left extends string = never,
> = Omit<ComponentProps<Element>, "aria-disabled" | "style" | Left> & {
  readonly "aria-disabled"?: never;
  readonly dirty?: boolean | undefined;
} & FieldBoxProps;

/**
 * The layout of a field that fills the inline size of its place. A field is
 * otherwise as wide as the browser makes it, and it shrinks with its place.
 */
export const fieldFillStyle = {
  display: "block",
  inlineSize: "100%",
} satisfies ControlLayoutStyle;

/** A held field or choice hears no change. */
function ignoreChange() {}

/**
 * The hold of a field, a choice or a file chooser: one that becomes
 * unavailable while it holds keyboard focus stays focusable until focus
 * departs, as a command does (Design §12.2). The part then blocks every
 * change itself, since the browser no longer does.
 */
function useHeldWhileFocused<Control extends HTMLElement>(
  disabled: boolean,
  onBlur: FocusEventHandler<Control> | undefined,
  onFocus: FocusEventHandler<Control> | undefined,
) {
  const [focused, focus] = useHoldsFocus<Control>();
  return {
    held: disabled && focused,
    handlers: {
      onBlur(event: FocusEvent<Control>) {
        focus.onBlur(event);
        onBlur?.(event);
      },
      onFocus(event: FocusEvent<Control>) {
        focus.onFocus(event);
        onFocus?.(event);
      },
    },
  };
}

/** The kinds of `input` that edit one line of text. */
type TextFieldType =
  | "date"
  | "datetime-local"
  | "email"
  | "number"
  | "password"
  | "search"
  | "tel"
  | "text"
  | "time"
  | "url";

/**
 * A single-line text field. The layer paints it in its six states: at rest,
 * focused, invalid by `aria-invalid`, read-only by `readOnly`, dirty and
 * disabled. A held field is read-only until focus departs.
 */
export function TextField({
  box = "field",
  dirty = false,
  disabled: own = false,
  onBlur,
  onChange,
  onFocus,
  readOnly = false,
  type = "text",
  ...props
}: FieldProps<"input", "type"> & {
  readonly type?: TextFieldType | undefined;
}) {
  const disabled = useUnavailable(own);
  const hold = useHeldWhileFocused<HTMLInputElement>(disabled, onBlur, onFocus);
  return (
    <input
      {...props}
      {...cartularyFieldAttributes(box, dirty)}
      {...hold.handlers}
      type={type}
      aria-disabled={disabled || undefined}
      disabled={disabled && !hold.held}
      readOnly={readOnly || hold.held}
      onChange={hold.held ? ignoreChange : onChange}
    />
  );
}

/** A multiline text field. Its states are the text field's. */
export function TextArea({
  box = "field",
  dirty = false,
  disabled: own = false,
  onBlur,
  onChange,
  onFocus,
  readOnly = false,
  ...props
}: FieldProps<"textarea">) {
  const disabled = useUnavailable(own);
  const hold = useHeldWhileFocused<HTMLTextAreaElement>(
    disabled,
    onBlur,
    onFocus,
  );
  return (
    <textarea
      {...props}
      {...cartularyFieldAttributes(box, dirty)}
      {...hold.handlers}
      aria-disabled={disabled || undefined}
      disabled={disabled && !hold.held}
      readOnly={readOnly || hold.held}
      onChange={hold.held ? ignoreChange : onChange}
    />
  );
}

/**
 * A native select. Its states are the text field's, but for read-only, which
 * a select does not have. A held select opens no list and takes no key but
 * the ones that leave it.
 */
export function Select({
  box = "field",
  dirty = false,
  disabled: own = false,
  onBlur,
  onChange,
  onFocus,
  onKeyDown,
  onMouseDown,
  ...props
}: FieldProps<"select">) {
  const disabled = useUnavailable(own);
  const hold = useHeldWhileFocused<HTMLSelectElement>(
    disabled,
    onBlur,
    onFocus,
  );
  return (
    <select
      {...props}
      {...cartularyFieldAttributes(box, dirty)}
      {...hold.handlers}
      aria-disabled={disabled || undefined}
      disabled={disabled && !hold.held}
      onChange={hold.held ? ignoreChange : onChange}
      onKeyDown={(event) => {
        if (hold.held && event.key !== "Tab" && event.key !== "Escape")
          event.preventDefault();
        onKeyDown?.(event);
      }}
      onMouseDown={(event) => {
        if (hold.held) event.preventDefault();
        onMouseDown?.(event);
      }}
    />
  );
}

/**
 * A choice names itself to the layer, which draws its focus indicator and
 * nothing else, so its style is its owner's. An owner that keeps an
 * unavailable choice a tab stop says so with `aria-disabled` and leaves
 * `disabled` out.
 */
type ChoiceProps = Omit<ComponentProps<"input">, "type">;

function Choice({
  disabled: own = false,
  kind,
  onBlur,
  onChange,
  onClick,
  onFocus,
  ...props
}: ChoiceProps & { readonly kind: CartularyChoiceKind }) {
  const disabled = useUnavailable(own);
  const hold = useHeldWhileFocused<HTMLInputElement>(disabled, onBlur, onFocus);
  return (
    <input
      aria-disabled={disabled || undefined}
      {...props}
      {...cartularyChoiceAttributes(kind)}
      {...hold.handlers}
      type={kind}
      disabled={disabled && !hold.held}
      onChange={hold.held ? ignoreChange : onChange}
      onClick={
        hold.held
          ? (event) => {
              event.preventDefault();
            }
          : onClick
      }
    />
  );
}

/** A checkbox. The browser draws it. */
export function Checkbox(props: ChoiceProps) {
  return <Choice {...props} kind="checkbox" />;
}

/** A radio button. The browser draws it. */
export function Radio(props: ChoiceProps) {
  return <Choice {...props} kind="radio" />;
}

/**
 * The native file input. Shown, the layer draws its button as a secondary
 * button (Design §12.5). With `hidden` it draws nothing, and a command of
 * its owner opens it.
 */
export function FileInput({
  disabled: own = false,
  onBlur,
  onClick,
  onFocus,
  ...props
}: Omit<LayerProps<"input">, "aria-disabled" | "type"> & {
  readonly "aria-disabled"?: never;
}) {
  const disabled = useUnavailable(own);
  const hold = useHeldWhileFocused<HTMLInputElement>(disabled, onBlur, onFocus);
  return (
    <input
      {...props}
      {...{ [cartularyFileChooserAttribute]: "" }}
      {...hold.handlers}
      type="file"
      aria-disabled={disabled || undefined}
      disabled={disabled && !hold.held}
      onClick={
        hold.held
          ? (event) => {
              event.preventDefault();
            }
          : onClick
      }
    />
  );
}
