import type { ViewFieldContract } from "@cartulary/view-contracts";
import {
  type GenericCollectionMode,
  isMultilineGenericField,
} from "../models/genericWorkbookModel";
/**
 * Where the control is laid out. `form` is a labelled form field, `grid` a
 * cell editor, and `property` an inspector compact property row, which holds
 * the same one-line control as the cell with a form field's box. The kind of
 * control never depends on the surface.
 */
export type GenericMutationControlSurface = "form" | "grid" | "property";

type GenericMutationControlOption = {
  readonly label: string;
  readonly value: string;
};

type GenericMutationControlContext = {
  readonly ariaLabel: string;
  readonly surface: GenericMutationControlSurface;
};

export type GenericMutationControlDescriptor =
  | (GenericMutationControlContext & {
      readonly kind: "collection_removal";
      readonly options: readonly GenericMutationControlOption[];
      readonly size: number;
    })
  | (GenericMutationControlContext & {
      readonly kind: "enumerated_value";
      readonly options: readonly string[];
    })
  | (GenericMutationControlContext & { readonly kind: "boolean" })
  | (GenericMutationControlContext & {
      readonly inputType: "number" | "text";
      readonly kind: "number";
    })
  | (GenericMutationControlContext & {
      readonly kind: "multiline_text";
      readonly rows: number;
    })
  | (GenericMutationControlContext & {
      readonly kind: "text";
      readonly placeholder?: "Timestamp with time zone" | undefined;
    });

export function resolveGenericMutationControl({
  collectionItems,
  collectionMode,
  field,
  surface,
}: {
  readonly collectionItems: readonly {
    readonly displayText: string;
    readonly itemRef: string;
  }[];
  readonly collectionMode: GenericCollectionMode;
  readonly field: ViewFieldContract;
  readonly surface: GenericMutationControlSurface;
}): GenericMutationControlDescriptor {
  const context = { ariaLabel: `${field.label} value`, surface };
  if (field.writeKind === "action_payload" && collectionMode === "remove") {
    const options = collectionItems.map((item) => ({
      label: item.displayText,
      value: item.itemRef,
    }));
    return {
      ...context,
      kind: "collection_removal",
      options,
      size: collectionSelectSize(options.length, surface),
    };
  }

  if (field.enumValues !== null && field.enumValues.length > 0) {
    return { ...context, kind: "enumerated_value", options: field.enumValues };
  }
  if (field.readKind === "boolean") return { ...context, kind: "boolean" };
  if (field.readKind === "number") {
    return {
      ...context,
      inputType: surface === "form" ? "number" : "text",
      kind: "number",
    };
  }
  if (
    field.writeKind === "action_payload" ||
    isMultilineGenericField(field) ||
    keepsSourceLineBreaks(field)
  ) {
    return {
      ...context,
      kind: "multiline_text",
      rows: surface === "form" ? 3 : 1,
    };
  }
  return {
    ...context,
    kind: "text",
    placeholder:
      field.directScalarContractId === "timestamp_instant_v1"
        ? "Timestamp with time zone"
        : undefined,
  };
}

/**
 * Source-preserving text keeps its line breaks exactly, and a single-line
 * input cannot hold one, so its control is multiline on every surface.
 */
function keepsSourceLineBreaks(field: ViewFieldContract): boolean {
  return field.stringContractId === "timeline_visible_text_v1";
}

function collectionSelectSize(
  optionCount: number,
  surface: GenericMutationControlSurface,
): number {
  return surface === "grid" ? 1 : Math.min(Math.max(optionCount, 2), 6);
}
