import type { TimelineAcceptedProjection } from "./timelineAcceptedProjection";
import { type FocusFieldKey, inputFocusKey } from "./timelineFieldRegistry";
import type { WorkbookRow } from "./timelineRowModel";

export type TimelineAcceptedContinuity =
  | {
      readonly kind: "fresh_draft";
      readonly focusKey: string;
      readonly recordId: string;
    }
  | {
      readonly kind: "advance";
      readonly target:
        | { readonly kind: "input"; readonly focusKey: string }
        | { readonly kind: "row-inspect"; readonly recordId: string }
        | null;
    };

export type TimelineAcceptedMutationEffects = {
  readonly continuity: TimelineAcceptedContinuity;
  readonly createdRecordId: string | null;
  readonly selectionUpdate: { readonly recordId: string | null } | null;
};

export function planTimelineAcceptedMutationEffects({
  committed,
  continueOnFreshDraft,
  freshDraftFocusField,
  projection,
  promoteToCommittedRowInspect,
  selectedRowId,
}: {
  readonly committed: WorkbookRow;
  readonly continueOnFreshDraft: boolean;
  /** The field that takes focus in the next creation row; its first otherwise. */
  readonly freshDraftFocusField?: FocusFieldKey | undefined;
  readonly projection: TimelineAcceptedProjection;
  readonly promoteToCommittedRowInspect: boolean;
  readonly selectedRowId: string | null;
}): TimelineAcceptedMutationEffects {
  const recordId = committed.recordId;
  const selectionUpdate =
    selectedRowId !== null && projection.previousRow?.recordId === selectedRowId
      ? { recordId }
      : null;
  const draftFocusKey =
    projection.draftRowKey === null
      ? null
      : inputFocusKey(
          projection.draftRowKey,
          freshDraftFocusField ?? "activitySynopsisText",
        );
  const continuity: TimelineAcceptedContinuity =
    projection.createdFromDraft &&
    continueOnFreshDraft &&
    draftFocusKey !== null &&
    recordId !== null
      ? {
          kind: "fresh_draft",
          focusKey: draftFocusKey,
          recordId,
        }
      : {
          kind: "advance",
          target:
            continueOnFreshDraft && draftFocusKey !== null
              ? { kind: "input", focusKey: draftFocusKey }
              : promoteToCommittedRowInspect && recordId !== null
                ? { kind: "row-inspect", recordId }
                : null,
        };
  return {
    continuity,
    createdRecordId: projection.createdFromDraft ? recordId : null,
    selectionUpdate,
  };
}
