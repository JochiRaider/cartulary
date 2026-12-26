import {
  type CartularyControlFamily,
  type CartularyControlSize,
  type CartularyControlTone,
  type CartularyFieldGroupFrame,
  type CartularyFieldLabelRow,
  type CartularyPicturePartKind,
  cartularyControlAttributes,
  cartularyFieldGroupAttributes,
  cartularyFieldLabelAttributes,
  cartularyInformationChipAttributes,
  cartularyPicturePartAttributes,
} from "@cartulary/ui-contracts";
import type { ComponentProps, CSSProperties } from "react";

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
  Element extends "a" | "button" | "fieldset" | "label" | "span" | "summary",
> = Omit<ComponentProps<Element>, "style"> & {
  readonly style?: ControlLayoutStyle | undefined;
};

type NativeButtonProps = LayerProps<"button">;

/**
 * A native button on the control layer. The layer's stylesheet paints it, so
 * `style` is for layout only: a background, text colour or border set here
 * would hide the hover, pressed, selected, loading and disabled rules.
 */
function control<Family extends CartularyControlFamily>(
  family: Family,
  tone: CartularyControlTone<Family>,
  { type = "button", ...props }: NativeButtonProps,
  size?: CartularyControlSize,
) {
  return (
    <button
      {...props}
      {...cartularyControlAttributes(family, tone, size)}
      type={type}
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
}: NativeButtonProps & {
  readonly size?: CartularyControlSize | undefined;
  readonly tone: CartularyControlTone<"button">;
}) {
  return control("button", tone, props, size);
}

/** An icon-only control. Its label is its accessible name and its tooltip. */
export function IconButton({
  label,
  tone = "default",
  ...props
}: Omit<NativeButtonProps, "aria-label" | "title"> & {
  readonly label: string;
  readonly tone?: CartularyControlTone<"icon_button"> | undefined;
}) {
  return control("icon_button", tone, {
    ...props,
    "aria-label": label,
    title: label,
  });
}

/**
 * A part of a picture: a native button that is not a command, such as a
 * slide's thumbnail or a region of the slide on its canvas. The layer paints
 * it at rest and under the pointer by its kind. Its surface lays it out and
 * shows which part is chosen or focused.
 */
export function PicturePart({
  kind,
  type = "button",
  ...props
}: NativeButtonProps & { readonly kind: CartularyPicturePartKind }) {
  return (
    <button {...props} {...cartularyPicturePartAttributes(kind)} type={type} />
  );
}

/** A tab in a tablist, or a location button that names the current place. */
export function Tab(props: NativeButtonProps) {
  return control("tab", "default", props);
}

/** An item of a menu or a listbox. */
export function MenuItem({
  tone = "default",
  ...props
}: NativeButtonProps & {
  readonly tone?: CartularyControlTone<"menu_item"> | undefined;
}) {
  return control("menu_item", tone, props);
}

/** A chip that acts when activated. A mention chip's tone is its state. */
export function Chip({
  tone = "neutral",
  ...props
}: NativeButtonProps & {
  readonly tone?: CartularyControlTone<"chip"> | undefined;
}) {
  return control("chip", tone, props);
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
 */
export function FieldGroup({
  frame = "plain",
  ...props
}: LayerProps<"fieldset"> & {
  readonly frame?: CartularyFieldGroupFrame | undefined;
}) {
  return <fieldset {...props} {...cartularyFieldGroupAttributes(frame)} />;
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
