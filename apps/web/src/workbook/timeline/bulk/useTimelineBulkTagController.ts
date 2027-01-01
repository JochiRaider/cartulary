import type { GridCoreRecordBulkSelection } from "@cartulary/grid-adapter";
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import { useWorkbookQueryPresentation } from "../../query/WorkbookQueryBrowsingContext";
import {
  planTimelineBulkTag,
  type TimelineBulkTagContext,
  timelineBulkTagMember,
} from "../models/timelineBulkTagPlan";
import type { WorkbookRow } from "../models/timelineRowModel";
import { timelineRecordSelectionPresentation } from "../models/timelineRowsModel";
import type {
  TimelineBulkTagAdmission,
  TimelineBulkTagCommandPort,
} from "../ports/TimelineBulkTagCommandPort";
import type { TimelineBulkTagAuthoring } from "./TimelineBulkTagAuthoring";

export type TimelineBulkTagReadiness = {
  readonly subscribe: (listener: () => void) => () => void;
  readonly blockingReason: (recordIds: ReadonlySet<string>) => string | null;
};

type TimelineBulkTagControllerInput = {
  readonly context: TimelineBulkTagContext;
  readonly port: TimelineBulkTagCommandPort;
  readonly authoring: Pick<TimelineBulkTagAuthoring, "bind">;
  readonly readiness: TimelineBulkTagReadiness;
  readonly precedingSaves: () => Promise<void>;
  readonly rows: readonly WorkbookRow[];
  readonly rowsRef: { readonly current: readonly WorkbookRow[] };
};

/** Selection is presentation identity. The batch owner captures execution identity. */
export function useTimelineBulkTagController(
  input: TimelineBulkTagControllerInput,
) {
  const authoring = useMemo(() => input.authoring.bind(), [input.authoring]);
  useLayoutEffect(() => authoring.attach(), [authoring]);
  const browsing = useWorkbookQueryPresentation();
  const acceptedRows = browsing.find(timelineViewSchemaId)?.getSnapshot()
    .accepted?.rows;
  const queryMembers = useMemo(
    () => new Set((acceptedRows ?? []).map((row) => row.record_id)),
    [acceptedRows],
  );
  const [selectedRecordIds, setSelectedRecordIds] = useState<
    ReadonlySet<string>
  >(() => new Set());
  // The selection an assignment sends is the one this render shows.
  const current = useRef({ input, browsing, selectedRecordIds });
  current.current = { input, browsing, selectedRecordIds };
  const canAssign =
    input.context.authorized && input.context.capabilityAvailable;

  useEffect(() => {
    const members = new Set(
      canAssign
        ? input.rows
            .filter((row) => timelineBulkTagMember(row, queryMembers))
            .map((row) => row.recordId)
        : [],
    );
    setSelectedRecordIds((previous) => {
      const next = new Set([...previous].filter((id) => members.has(id)));
      return next.size === previous.size ? previous : next;
    });
  }, [canAssign, input.rows, queryMembers]);

  const changeSelectedRecordIds = useCallback((ids: ReadonlySet<string>) => {
    setSelectedRecordIds(new Set(ids));
  }, []);
  const gridSelection = useMemo<GridCoreRecordBulkSelection<WorkbookRow>>(
    () => ({
      getRecordSelectionPresentation: (row) =>
        timelineRecordSelectionPresentation(row.data),
      isRecordSelectable: (row) =>
        canAssign && timelineBulkTagMember(row.data, queryMembers),
      onSelectedRecordIdsChange: changeSelectedRecordIds,
      selectedRecordIds,
    }),
    [canAssign, changeSelectedRecordIds, selectedRecordIds, queryMembers],
  );
  const getBlockingReason = useCallback(() => {
    const { input, selectedRecordIds } = current.current;
    if (
      !input.context.authorized ||
      !input.context.capabilityAvailable ||
      !authoring.getSnapshot()?.canEdit
    )
      return "Tag assignment is no longer available.";
    if (selectedRecordIds.size === 0)
      return "Select records to assign this tag.";
    return input.readiness.blockingReason(selectedRecordIds);
  }, [authoring]);
  const assignTag = useCallback(
    (
      tagName: string,
      delivery: object,
      generation = authoring.getSnapshot()?.generation,
    ): TimelineBulkTagAdmission => {
      if (!authoring.isCurrent(generation) || !authoring.getSnapshot()?.canEdit)
        return {
          kind: "rejected",
          message: "Tags can no longer be edited. Nothing was sent.",
        };
      const { input, browsing, selectedRecordIds } = current.current;
      const members = new Set(
        (
          browsing.find(timelineViewSchemaId)?.getSnapshot().accepted?.rows ??
          []
        ).map((row) => row.record_id),
      );
      const plan = planTimelineBulkTag({
        context: input.context,
        rows: input.rowsRef.current,
        queryMembers: members,
        selectedRecordIds,
        tagName,
      });
      if (plan.kind === "reject")
        return {
          kind: "rejected",
          message:
            plan.reason === "invalid_tag"
              ? "Use at most 64 characters and remove control characters."
              : plan.reason === "empty_tag"
                ? "Enter a tag to assign."
                : plan.reason === "empty_selection"
                  ? "Select records to assign this tag."
                  : plan.reason === "partial_selection" ||
                      plan.reason === "invalid_target"
                    ? "Selection changed before assignment. Review the selected records and try again."
                    : "Tag assignment is no longer available.",
        };
      const reason = getBlockingReason();
      if (reason) return { kind: "rejected", message: reason };
      return input.port.assignTag(
        { tagName: plan.normalizedTagName, targets: plan.targets },
        { delivery, ready: input.precedingSaves() },
      );
    },
    [authoring, getBlockingReason],
  );
  return {
    snapshot: { gridSelection },
    controls: {
      authoring,
      assignTag,
      canAssign,
      selectedRecordIds,
      getBlockingReason,
      subscribeReadiness: input.readiness.subscribe,
      operations: input.port,
    },
  };
}
