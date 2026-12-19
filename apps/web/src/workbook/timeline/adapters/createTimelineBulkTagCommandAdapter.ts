import { blankTagLabel } from "../../models/workbookAuthoringValues";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import type { WorkbookBatchOperationOwner } from "../../runtime/WorkbookBatchOperationOwner";
import type { TimelineBulkTagCommandPort } from "../ports/TimelineBulkTagCommandPort";
export function createTimelineBulkTagCommandAdapter(
  owner: Pick<
    WorkbookBatchOperationOwner,
    "admit" | "subscribe" | "getSnapshot"
  >,
): TimelineBulkTagCommandPort {
  return {
    subscribe: owner.subscribe,
    getSnapshot: owner.getSnapshot,
    assignTag(input, admission) {
      const [first, ...rest] = input.targets;
      if (!first || blankTagLabel(input.tagName))
        return {
          kind: "rejected",
          message: "Select records and enter a tag. Nothing was sent.",
        };
      const operationId = owner.admit(
        {
          operation: "applyWorkbookBulkMutation",
          request: {
            view_schema_id: timelineViewSchemaId,
            kind: "multi_row_tag_assignment_v1",
            tag_name: input.tagName,
            targets: [first, ...rest].map((target) => ({
              record_id: target.recordId,
              base_row_version: target.baseRowVersion,
            })) as [
              { record_id: string; base_row_version: number },
              ...{ record_id: string; base_row_version: number }[],
            ],
          },
          recordIds: input.targets.map((target) => target.recordId),
        },
        admission,
      );
      return operationId === null
        ? {
            kind: "rejected",
            message:
              owner.getSnapshot().admissionError ??
              "Tag assignment could not be admitted. Nothing was sent.",
          }
        : { kind: "admitted", operationId };
    },
  };
}
