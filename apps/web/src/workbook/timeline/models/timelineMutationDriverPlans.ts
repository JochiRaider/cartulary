import type { WorkbookOperationFailure } from "../../mutations/workbookOperationOutcome";
import type {
  PendingQueueSnapshot,
  PendingReplaySettlement,
  PendingReplayUnitInput,
  PendingReplayUnitState,
} from "../../runtime/pending/workbookPendingQueue";
import type { TimelineReplayAdmissionContext } from "./timelineControllerPorts";
import {
  type FocusFieldKey,
  inputFocusKey,
  type TimelineScalarEditorSurface,
  timelineFieldBinding,
  timelineScalarEditorSurfaces,
} from "./timelineFieldRegistry";

export type TimelinePendingReplayAdmission = PendingReplayUnitInput &
  TimelineReplayAdmissionContext;

export type TimelineReplayAdmissionPlan =
  | { readonly kind: "dispatch"; readonly committedRowVersion: number | null }
  | { readonly kind: "idle" }
  | { readonly kind: "reject_missing_metadata" }
  | { readonly kind: "retry_missing_committed_row" }
  | {
      readonly kind: "pause";
      readonly reason:
        | "authentication"
        | "conflict"
        | "halted"
        | "owner_mismatch"
        | "refresh";
    };

export function planTimelineReplayAdmission({
  candidate,
  currentRowVersion,
  envelopeViewSchemaId,
  expectedUnitId,
  hasLocalConflict,
  hasMetadata,
  refreshBlocked,
  snapshot,
}: {
  readonly candidate: PendingReplayUnitState | null;
  readonly currentRowVersion: number | null | undefined;
  readonly envelopeViewSchemaId: string;
  readonly expectedUnitId: string;
  readonly hasLocalConflict: boolean;
  readonly hasMetadata: boolean;
  readonly refreshBlocked: boolean;
  readonly snapshot: PendingQueueSnapshot;
}): TimelineReplayAdmissionPlan {
  if (snapshot.authPaused) return { kind: "pause", reason: "authentication" };
  if (snapshot.halted !== null) return { kind: "pause", reason: "halted" };
  if (snapshot.sameFieldConflicts.length > 0 || hasLocalConflict) {
    return { kind: "pause", reason: "conflict" };
  }
  if (candidate === null) return { kind: "idle" };
  if (
    candidate.id !== expectedUnitId ||
    candidate.viewSchemaId !== envelopeViewSchemaId
  ) {
    return { kind: "pause", reason: "owner_mismatch" };
  }
  if (refreshBlocked) return { kind: "pause", reason: "refresh" };
  if (!hasMetadata) return { kind: "reject_missing_metadata" };
  if (
    candidate.kind === "patch" &&
    (currentRowVersion === null || currentRowVersion === undefined)
  ) {
    return { kind: "retry_missing_committed_row" };
  }
  return {
    kind: "dispatch",
    committedRowVersion: currentRowVersion ?? null,
  };
}

export type TimelineConflictPlace = {
  readonly focusField: FocusFieldKey;
  readonly surface: TimelineScalarEditorSurface;
  /** The draft a resolved conflict settles; none for a collection. */
  readonly draftRevisions: ReadonlyMap<string, number>;
};

/**
 * A conflict belongs to its own field and is shown where the unit captured
 * that field's draft. Writes authored in different places join one unit, so
 * the unit cannot say where: only the field's draft can. A field the unit
 * wrote without a draft has no editor to return to and is shown in its grid
 * cell. A field Timeline does not edit has no place.
 */
export function planTimelineConflictPlace(
  rowKey: string,
  fieldKey: string,
  draftRevisions: ReadonlyMap<string, number>,
): TimelineConflictPlace | null {
  const binding = timelineFieldBinding(fieldKey);
  if (binding.kind === "readonly") return null;
  const focusField = binding.kind === "scalar" ? binding.key : binding.draftKey;
  for (const surface of timelineScalarEditorSurfaces) {
    const key = inputFocusKey(rowKey, focusField, surface);
    const revision = draftRevisions.get(key);
    if (revision !== undefined)
      return {
        focusField,
        surface,
        draftRevisions: new Map(
          binding.kind === "scalar" ? [[key, revision]] : [],
        ),
      };
  }
  return { focusField, surface: "grid", draftRevisions: new Map() };
}

export type TimelineRejectedSettlementPlan =
  | { readonly kind: "request_authorization" }
  | {
      readonly kind: "register_conflict";
      readonly conflict: Extract<
        WorkbookOperationFailure,
        { readonly kind: "same_field_conflict" }
      >["conflict"];
    }
  | { readonly kind: "retry" }
  | { readonly kind: "halt"; readonly message: string }
  | { readonly kind: "invalid_settlement"; readonly message: string };

export function planTimelineRejectedSettlement(
  settlement: PendingReplaySettlement,
  failure: WorkbookOperationFailure,
): TimelineRejectedSettlementPlan {
  switch (settlement.outcome) {
    case "auth_paused":
      return { kind: "request_authorization" };
    case "same_field_conflict":
      return failure.kind === "same_field_conflict"
        ? { kind: "register_conflict", conflict: failure.conflict }
        : {
            kind: "invalid_settlement",
            message: "Conflict settlement did not include an exact conflict.",
          };
    case "retryable_failure":
      return { kind: "retry" };
    case "halted":
      return { kind: "halt", message: settlement.halt.message };
    case "no_dispatched_unit":
      return {
        kind: "invalid_settlement",
        message: "Mutation settlement lost its dispatched unit.",
      };
    case "success":
      return {
        kind: "invalid_settlement",
        message: "A rejected mutation produced a success settlement.",
      };
  }
}

export type TimelineAcceptedProjectionPlan = {
  readonly kind: "apply_committed_result";
  readonly preserveKnownCommittedRow: boolean;
  readonly refreshAfterApply: boolean;
};

export function planTimelineAcceptedProjection({
  currentRowVersion,
  postMutationQueryRefreshRequired,
  responseRowVersion,
}: {
  readonly currentRowVersion: number | null | undefined;
  readonly postMutationQueryRefreshRequired: boolean;
  readonly responseRowVersion: number;
}): TimelineAcceptedProjectionPlan {
  return {
    kind: "apply_committed_result",
    preserveKnownCommittedRow:
      currentRowVersion !== null &&
      currentRowVersion !== undefined &&
      currentRowVersion > responseRowVersion,
    refreshAfterApply: postMutationQueryRefreshRequired,
  };
}

export type TimelineDiscardPlan =
  | { readonly kind: "refused" }
  | {
      readonly kind: "reconcile";
      readonly clearViewportContinuity: boolean;
    };

export function planTimelineDiscard({
  hasMetadata,
  recovered,
}: {
  readonly hasMetadata: boolean;
  readonly recovered: boolean;
}): TimelineDiscardPlan {
  return recovered
    ? { kind: "reconcile", clearViewportContinuity: hasMetadata }
    : { kind: "refused" };
}
