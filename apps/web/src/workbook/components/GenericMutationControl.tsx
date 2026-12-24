import {
  cartularyDesignPresentation,
  gridCellEditorControlClassName,
  gridCellEditorIndicatorClassName,
} from "@cartulary/ui-contracts";
import type { ViewFieldContract } from "@cartulary/view-contracts";
import type { CSSProperties, RefCallback } from "react";
import { Icon } from "../../shared/controls/icons";
import type { GenericCollectionMode } from "../models/genericWorkbookModel";
import {
  storedTextAfterEdit,
  textAreaText,
} from "../models/workbookLineEndings";
import {
  type GenericMutationControlDescriptor,
  type GenericMutationControlSurface,
  resolveGenericMutationControl,
} from "./genericMutationControlModel";
import { workbookFormInputStyle as inputStyle } from "./workbookFormStyles";

type GenericMutationControlRef = RefCallback<
  HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement | HTMLButtonElement
>;

type GenericMutationControlFeedback = {
  readonly disabled?: boolean | undefined;
  readonly readOnly?: boolean | undefined;
  readonly ariaLabel?: string | undefined;
  readonly describedBy?: string | undefined;
  readonly invalid?: boolean | undefined;
  /** The value is an unsaved change; a form or property text box marks it. */
  readonly dirty?: boolean | undefined;
};

type GenericMutationControlElementProps = GenericMutationControlFeedback & {
  readonly descriptor: GenericMutationControlDescriptor;
  readonly focusTargetRef?: GenericMutationControlRef | undefined;
  readonly id?: string | undefined;
  readonly prompt?: string | undefined;
  readonly testId: string;
  readonly value: string;
  readonly onChange: (value: string) => void;
};

export function GenericMutationControl({
  disabled,
  readOnly,
  ariaLabel,
  describedBy,
  invalid,
  dirty,
  collectionItems = [],
  collectionMode,
  field,
  focusTargetRef,
  id,
  prompt,
  retainedOptions = [],
  surface = "form",
  testId,
  value,
  onChange,
}: GenericMutationControlFeedback & {
  collectionItems?: readonly { itemRef: string; displayText: string }[];
  collectionMode: GenericCollectionMode;
  field: ViewFieldContract;
  focusTargetRef?: GenericMutationControlRef | undefined;
  id?: string;
  /**
   * What an empty text control or an unset single-value select shows in place
   * of a value. A grid's new row passes the field label.
   */
  prompt?: string | undefined;
  retainedOptions?: readonly { value: string; label: string }[] | undefined;
  surface?: GenericMutationControlSurface;
  testId: string;
  value: string;
  onChange: (value: string) => void;
}) {
  let descriptor = resolveGenericMutationControl({
    collectionItems,
    collectionMode,
    field,
    surface,
  });
  if (descriptor.kind === "collection_removal") {
    const selected = value ? value.split("\n") : [];
    const available = descriptor.options;
    descriptor = {
      ...descriptor,
      options: [
        ...available,
        ...selected
          .filter((id) => !available.some((option) => option.value === id))
          .map(
            (id) =>
              retainedOptions.find((option) => option.value === id) ?? {
                value: id,
                label:
                  surface === "grid"
                    ? id
                    : "Selected item (outside current options)",
              },
          ),
      ],
    };
  }
  const props = {
    disabled,
    readOnly,
    ariaLabel,
    describedBy,
    invalid,
    dirty,
    descriptor,
    focusTargetRef,
    id,
    prompt,
    testId,
    value,
    onChange,
  };
  switch (descriptor.kind) {
    case "collection_removal":
      return <GenericMultiSelectControl {...props} descriptor={descriptor} />;
    case "enumerated_value":
      return <GenericSingleSelectControl {...props} descriptor={descriptor} />;
    case "boolean":
      return <GenericBooleanControl {...props} descriptor={descriptor} />;
    case "number":
    case "text":
      return <GenericTextInputControl {...props} descriptor={descriptor} />;
    case "multiline_text":
      return <GenericTextareaControl {...props} descriptor={descriptor} />;
  }
}

function GenericMultiSelectControl({
  disabled,
  ariaLabel,
  describedBy,
  invalid,
  descriptor,
  focusTargetRef,
  id,
  testId,
  value,
  onChange,
}: GenericMutationControlElementProps & {
  readonly descriptor: Extract<
    GenericMutationControlDescriptor,
    { readonly kind: "collection_removal" }
  >;
}) {
  return (
    <select
      disabled={disabled}
      aria-label={ariaLabel ?? descriptor.ariaLabel}
      aria-describedby={describedBy}
      aria-invalid={invalid}
      data-testid={testId}
      id={id}
      multiple
      ref={focusTargetRef}
      size={descriptor.size}
      style={descriptor.surface === "grid" ? gridListboxStyle : selectStyle}
      value={value ? value.split("\n") : []}
      onChange={(event) => {
        onChange(
          Array.from(event.currentTarget.selectedOptions)
            .map((option) => option.value)
            .join("\n"),
        );
      }}
    >
      {descriptor.options.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </select>
  );
}

function GenericSingleSelectControl({
  disabled,
  ariaLabel,
  describedBy,
  invalid,
  dirty,
  descriptor,
  focusTargetRef,
  id,
  prompt,
  testId,
  value,
  onChange,
}: GenericMutationControlElementProps & {
  readonly descriptor: Extract<
    GenericMutationControlDescriptor,
    { readonly kind: "enumerated_value" }
  >;
}) {
  const options = descriptor.options.map((option) => ({
    label: option,
    value: option,
  }));
  const inGrid = descriptor.surface === "grid";
  return (
    <>
      <select
        disabled={disabled}
        aria-label={ariaLabel ?? descriptor.ariaLabel}
        aria-describedby={describedBy}
        aria-invalid={invalid}
        className={inGrid ? gridCellEditorControlClassName() : undefined}
        data-testid={testId}
        id={id}
        ref={focusTargetRef}
        style={
          inGrid ? undefined : boxStyle(descriptor.surface, selectStyle, dirty)
        }
        value={value}
        onChange={(event) => onChange(event.target.value)}
      >
        <option value="">{prompt ?? "Select"}</option>
        {inGrid &&
        value !== "" &&
        !options.some((option) => option.value === value) ? (
          <option value={value}>{value}</option>
        ) : null}
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      {inGrid ? (
        <Icon id="expand" className={gridCellEditorIndicatorClassName()} />
      ) : null}
    </>
  );
}

function GenericBooleanControl({
  disabled,
  ariaLabel,
  describedBy,
  invalid,
  descriptor,
  focusTargetRef,
  id,
  testId,
  value,
  onChange,
}: GenericMutationControlElementProps & {
  readonly descriptor: Extract<
    GenericMutationControlDescriptor,
    { readonly kind: "boolean" }
  >;
}) {
  return (
    <input
      disabled={disabled}
      aria-label={ariaLabel ?? descriptor.ariaLabel}
      aria-describedby={describedBy}
      aria-invalid={invalid}
      checked={value === "true"}
      data-testid={testId}
      id={id}
      ref={focusTargetRef}
      style={descriptor.surface === "grid" ? gridCheckboxStyle : inputStyle}
      type="checkbox"
      onChange={(event) => onChange(event.target.checked ? "true" : "false")}
    />
  );
}

function GenericTextInputControl({
  disabled,
  readOnly,
  ariaLabel,
  describedBy,
  invalid,
  dirty,
  descriptor,
  focusTargetRef,
  id,
  prompt,
  testId,
  value,
  onChange,
}: GenericMutationControlElementProps & {
  readonly descriptor: Extract<
    GenericMutationControlDescriptor,
    { readonly kind: "number" | "text" }
  >;
}) {
  return (
    <input
      disabled={disabled && !readOnly}
      readOnly={readOnly}
      aria-label={ariaLabel ?? descriptor.ariaLabel}
      aria-describedby={describedBy}
      aria-invalid={invalid}
      data-testid={testId}
      id={id}
      inputMode={descriptor.kind === "number" ? "numeric" : undefined}
      placeholder={
        prompt ??
        (descriptor.kind === "text" ? descriptor.placeholder : undefined)
      }
      className={gridEditorClassName(descriptor.surface)}
      ref={focusTargetRef}
      style={
        descriptor.surface === "grid"
          ? undefined
          : boxStyle(descriptor.surface, inputStyle, dirty)
      }
      type={descriptor.kind === "number" ? descriptor.inputType : "text"}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  );
}

function GenericTextareaControl({
  disabled,
  readOnly,
  ariaLabel,
  describedBy,
  invalid,
  dirty,
  descriptor,
  focusTargetRef,
  id,
  prompt,
  testId,
  value,
  onChange,
}: GenericMutationControlElementProps & {
  readonly descriptor: Extract<
    GenericMutationControlDescriptor,
    { readonly kind: "multiline_text" }
  >;
}) {
  return (
    <textarea
      disabled={disabled && !readOnly}
      readOnly={readOnly}
      aria-label={ariaLabel ?? descriptor.ariaLabel}
      aria-describedby={describedBy}
      aria-invalid={invalid}
      data-testid={testId}
      id={id}
      placeholder={prompt}
      ref={focusTargetRef}
      className={gridEditorClassName(descriptor.surface)}
      rows={descriptor.rows}
      style={
        descriptor.surface === "grid"
          ? undefined
          : boxStyle(descriptor.surface, textareaStyle, dirty)
      }
      // The control holds line feeds only; the value keeps every line ending
      // the edit did not change.
      value={textAreaText(value)}
      onChange={(event) =>
        onChange(storedTextAfterEdit(value, event.target.value))
      }
    />
  );
}

// The grid adapter's stylesheet owns the box of a text control in a cell.
function gridEditorClassName(surface: GenericMutationControlSurface) {
  return surface === "grid" ? gridCellEditorControlClassName() : undefined;
}

const textareaStyle = {
  ...inputStyle,
  resize: "vertical",
} satisfies CSSProperties;

// A property row's one-line box is as tall as the field actions beside it,
// so attaching the control leaves its row's height alone at any line height.
const propertyBoxStyle = {
  minBlockSize: cartularyDesignPresentation.inspector.fieldActionMinSizePx,
  paddingBlock: `max(1px, calc((${cartularyDesignPresentation.inspector.fieldActionMinSizePx}px - 1lh) / 2 - 1px))`,
  resize: "none",
} satisfies CSSProperties;

// Design's dirty text input: a dashed caution border, named by its group.
const dirtyBoxStyle = {
  border: "1px dashed var(--ct-colors-semantic-caution)",
} satisfies CSSProperties;

function boxStyle(
  surface: GenericMutationControlSurface,
  base: CSSProperties,
  dirty: boolean | undefined,
): CSSProperties {
  return {
    ...base,
    ...(surface === "property" ? propertyBoxStyle : {}),
    ...(dirty ? dirtyBoxStyle : {}),
  };
}

const selectStyle = {
  ...inputStyle,
  appearance: "auto",
} satisfies CSSProperties;

// A listbox or a checkbox fills its cell; it shows no line of text to hold
// in place.
const gridListboxStyle = {
  ...inputStyle,
  position: "absolute" as const,
  inset: 0,
  inlineSize: "100%",
  blockSize: "100%",
  minHeight: 0,
  width: "100%",
  border: "none",
  borderRadius: 0,
  background: "transparent",
  padding: "var(--cartulary-grid-cell-padding)",
  fontSize: "var(--cartulary-grid-font-size)",
  lineHeight: "var(--cartulary-grid-line-height)",
  color: "var(--ct-colors-ink)",
  appearance: "auto",
} satisfies CSSProperties;

const gridCheckboxStyle = {
  ...gridListboxStyle,
  inlineSize: "100%",
  margin: 0,
  padding: "calc(var(--cartulary-grid-row-height) / 4)",
} satisfies CSSProperties;
