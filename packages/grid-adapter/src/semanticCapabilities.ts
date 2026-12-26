import type {
  GridColumn,
  GridInteractionMode,
  GridSurfaceIdentity,
  SemanticDataGridProps,
} from "./core";
import { isGridColumnEditable } from "./core";

export type SemanticGridCapabilities<Row> = {
  readonly allowPasteCreateRows: boolean;
  readonly bulkSelection:
    | SemanticDataGridProps<Row>["coreRecordBulkSelection"]
    | undefined;
  readonly draftRow: SemanticDataGridProps<Row>["draftRow"] | undefined;
  readonly editable: boolean;
  /** What an edit attempt is told; null exactly when the grid can edit. */
  readonly editRefusal: string | null;
  /**
   * Null on a surface that never edits: such a grid declares no interaction
   * mode, and its description says so instead (Design §12.8).
   */
  readonly interactionMode: GridInteractionMode | null;
  readonly readOnlyDescription: string | null;
};

type SemanticGridCapabilityInput<Row> = Pick<
  SemanticDataGridProps<Row>,
  | "actionsColumn"
  | "allowPasteCreateRows"
  | "clipboardPaste"
  | "coreRecordBulkSelection"
  | "draftRow"
  | "interactionMode"
  | "onFillCells"
  | "onClearCells"
  | "readOnlyDescription"
  | "surface"
>;

export function resolveSemanticGridCapabilities<Row>(
  input: SemanticGridCapabilityInput<Row>,
): SemanticGridCapabilities<Row> {
  assertAdmittedCapabilities(input);
  if (input.surface.kind === "extension_grid") {
    const readOnlyDescription = input.readOnlyDescription?.trim() ?? "";
    if (readOnlyDescription === "") {
      throw new Error(
        "Extension grid surfaces never edit and must describe their rows as read-only.",
      );
    }
    return {
      allowPasteCreateRows: false,
      bulkSelection: undefined,
      draftRow: undefined,
      editable: false,
      editRefusal: readOnlyDescription,
      interactionMode: null,
      readOnlyDescription,
    };
  }
  const interactionMode = input.interactionMode ?? {
    kind: "editable" as const,
  };
  const editable = interactionMode.kind === "editable";
  return {
    allowPasteCreateRows: editable && input.allowPasteCreateRows === true,
    bulkSelection: editable ? input.coreRecordBulkSelection : undefined,
    draftRow: editable ? input.draftRow : undefined,
    editable,
    editRefusal:
      interactionMode.kind === "read_only" ? interactionMode.label : null,
    interactionMode,
    readOnlyDescription: null,
  };
}

/** Presentation only: scalar mutation continues to use isGridColumnEditable. */
export function isGridCellReadOnlyForPresentation<Row>(
  column: GridColumn<Row>,
  interactionEditable: boolean,
): boolean {
  return (
    !interactionEditable ||
    (!isGridColumnEditable(column) &&
      column.authoringPresentation !== "explicit_action")
  );
}

function assertAdmittedCapabilities<Row>(
  input: SemanticGridCapabilityInput<Row>,
): void {
  if (
    input.surface.kind !== "extension_grid" ||
    !hasCoreMutationCapability(input)
  ) {
    return;
  }
  throw new Error(
    "Extension grid surfaces cannot enable Core mutation or bulk-selection capabilities.",
  );
}

function hasCoreMutationCapability<Row>(
  input: SemanticGridCapabilityInput<Row>,
): boolean {
  return (
    input.actionsColumn !== undefined ||
    input.allowPasteCreateRows === true ||
    input.coreRecordBulkSelection !== undefined ||
    input.draftRow !== undefined ||
    input.interactionMode?.kind === "editable" ||
    input.onFillCells !== undefined ||
    input.onClearCells !== undefined ||
    input.clipboardPaste !== undefined
  );
}

export function isSameViewSchemaSurface(
  left: GridSurfaceIdentity,
  right: GridSurfaceIdentity,
): boolean {
  return (
    left.kind === "view_schema" &&
    right.kind === "view_schema" &&
    left.viewSchemaId === right.viewSchemaId
  );
}
