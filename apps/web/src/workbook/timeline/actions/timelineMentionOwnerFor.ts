import type { WorkbookMutationRuntime } from "../../runtime/WorkbookMutationRuntime";
import { timelineMentionAuthority } from "./timelineMentionAuthority";
import { WorkbookTimelineMentionOperationOwner } from "./WorkbookTimelineMentionOperationOwner";

/** Timeline constructs its concrete owner; the workbook runtime retains only its lifecycle bridge. */
export function timelineMentionOwnerFor(runtime: WorkbookMutationRuntime) {
  return runtime.retainTimelineMentionOperations(
    (ids, authority) =>
      new WorkbookTimelineMentionOperationOwner(
        runtime.scope.incidentId,
        ids,
        authority,
        {
          remember: (id) => runtime.rememberClientTransaction(id),
          settle: (id) => {
            runtime.resolveSocketClientTxn(id);
          },
          accepted: (id, version) =>
            runtime.observeTimelineVersion(id, version),
          entityAccepted: (id, version) =>
            runtime.acceptEntityVersion(id, version),
        },
      ),
    (owner, authority) =>
      owner.setAuthority(timelineMentionAuthority(authority)),
  );
}
