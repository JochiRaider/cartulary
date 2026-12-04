import type { ReferencePickerTarget } from "@cartulary/view-contracts";
import { useCallback, useMemo } from "react";
import { emptyWorkbookQueryState } from "../models/workbookQuery";
import type { WorkbookAuthoringReadPort } from "../ports/WorkbookAuthoringReadPort";
import type { WorkbookCandidateReader } from "../ports/WorkbookCandidateReadPort";
import { useWorkbookCandidateDiscovery } from "./useWorkbookCandidateDiscovery";

/** Finite implemented-surface inventory uses the same scoped read lifecycle. */
export function useWorkbookAuthoringInventory(
  reader: Pick<WorkbookAuthoringReadPort, "availableViews">,
  pickerTarget: ReferencePickerTarget,
  target: string,
  revision: number | string,
) {
  const membershipOnly = pickerTarget.identityKind === "incident_member";
  const allowedKey = JSON.stringify(
    pickerTarget.identityKind === "incident_member"
      ? []
      : pickerTarget.viewSchemaIds,
  );
  const read = useCallback<
    WorkbookCandidateReader<{ recordId: string; displayText: string }>
  >(
    async ({ signal, isCurrent }) => {
      const result = await reader.availableViews(signal);
      if (signal.aborted || isCurrent?.() === false) return { kind: "aborted" };
      if (result.kind !== "accepted") return result;
      const permitted = JSON.parse(allowedKey) as string[];
      return {
        kind: "accepted",
        value: {
          candidates: result.value
            .filter((view) => permitted.includes(view))
            .map((recordId) => ({ recordId, displayText: recordId })),
          hasMore: false,
          nextCursor: null,
        },
      };
    },
    [reader, allowedKey],
  );
  const query = useMemo(emptyWorkbookQueryState, []);
  const discovery = useWorkbookCandidateDiscovery(
    read,
    query,
    `${target}:surfaces`,
    revision,
    !membershipOnly,
  );
  // Implemented surfaces among the target's, in the target's workbook order;
  // a member list has none.
  const discovered = discovery.page?.candidates;
  const views: readonly string[] =
    pickerTarget.identityKind === "incident_member" || !discovered
      ? []
      : pickerTarget.viewSchemaIds.filter((view) =>
          discovered.some((item) => item.recordId === view),
        );
  return {
    discovery,
    membershipOnly,
    views,
  };
}
