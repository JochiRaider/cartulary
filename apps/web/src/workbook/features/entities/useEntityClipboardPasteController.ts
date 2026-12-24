import type {
  GridCellPasteIntent,
  GridEditCommitResult,
} from "@cartulary/grid-adapter";
import { useCallback } from "react";
import type { WorkbookClipboardPastePort } from "../../adapters/WorkbookClipboardPastePort";
import {
  type WorkbookInspectorErrorPresentation,
  type WorkbookInspectorFeedback,
  workbookInspectorLocalErrorPresentation,
} from "../../inspector/workbookInspectorErrorModel";
import {
  type EntityClipboardPastePlan,
  entityClipboardPastePlan,
} from "../../models/entityClipboardPastePlan";
import type { EntityRow } from "../../models/entityWorkbookModel";

type CommitEntityGridEdit = (
  fieldKey: string,
  value: string,
  target: Extract<
    EntityClipboardPastePlan,
    { readonly kind: "scalar" }
  >["target"],
) => GridEditCommitResult;

export function useEntityClipboardPasteController({
  canCreateRows,
  clipboardPaste,
  commitGridEdit,
  grouped,
  rows,
  setActionFeedback,
  setMutationError,
  viewSchemaId,
  writableFieldKeys,
}: {
  readonly canCreateRows: boolean;
  readonly clipboardPaste: WorkbookClipboardPastePort;
  readonly commitGridEdit: CommitEntityGridEdit;
  readonly grouped: boolean;
  readonly rows: readonly EntityRow[];
  readonly setActionFeedback: (value: WorkbookInspectorFeedback | null) => void;
  readonly setMutationError: (
    value: WorkbookInspectorErrorPresentation | null,
  ) => void;
  readonly viewSchemaId: string;
  readonly writableFieldKeys: ReadonlySet<string>;
}) {
  const rejectLocally = useCallback(
    (message: string) => {
      setMutationError(workbookInspectorLocalErrorPresentation(message));
    },
    [setMutationError],
  );

  const executeScalarPlan = useCallback(
    (plan: Extract<EntityClipboardPastePlan, { kind: "scalar" }>) => {
      const outcome = commitGridEdit(plan.fieldKey, plan.value, plan.target);
      if (outcome.kind !== "admitted") rejectLocally(outcome.message);
      return outcome.kind === "admitted";
    },
    [commitGridEdit, rejectLocally],
  );

  const handlePaste = useCallback(
    (intent: GridCellPasteIntent) => {
      const plan = entityClipboardPastePlan(intent, {
        canCreateRows,
        grouped,
        rows,
        viewSchemaId,
        writableFieldKeys,
      });
      switch (plan.kind) {
        case "rejected":
          rejectLocally(plan.message);
          return false;
        case "scalar":
          return executeScalarPlan(plan);
        case "batch":
          setActionFeedback(null);
          return (
            clipboardPaste.paste(plan.input, { delivery: intent }) !== null
          );
      }
    },
    [
      canCreateRows,
      clipboardPaste,
      setActionFeedback,
      executeScalarPlan,
      grouped,
      rejectLocally,
      rows,
      viewSchemaId,
      writableFieldKeys,
    ],
  );

  return { handlePaste };
}
