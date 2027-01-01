import type { GridEditCommitRefusal } from "@cartulary/grid-adapter";
import type { PendingReplayPayloadIntent } from "../../runtime/pending/workbookPendingQueue";
import { buildStableMutationSignature } from "../../runtime/pending/workbookPendingQueue";
import type { CollectionFieldKey, RowValues } from "./timelineFieldRegistry";
import {
  buildCollectionPatchIntent,
  buildCreatePayload,
  buildScalarPatchIntent,
} from "./timelineMutationIntents";
import type { WorkbookRow } from "./timelineRowModel";

export type TimelineMutationAdmission =
  | {
      readonly kind: "admit";
      readonly mutationSignature: string;
      readonly payloadIntent: PendingReplayPayloadIntent;
    }
  | { readonly kind: "accepted_no_change" }
  | {
      readonly kind: "rejected";
      readonly outcome: GridEditCommitRefusal;
    };

export function planTimelineScalarMutation({
  allowZeroFieldCreate,
  clientTxnId,
  hasConflict,
  row,
  waiting,
}: {
  readonly allowZeroFieldCreate: boolean;
  readonly clientTxnId: string;
  readonly hasConflict: boolean;
  readonly row: WorkbookRow;
  readonly waiting: Partial<RowValues>;
}): TimelineMutationAdmission {
  if (hasConflict) {
    return {
      kind: "rejected",
      outcome: {
        kind: "conflict",
        message: "Resolve the existing field conflict before editing.",
      },
    };
  }
  const payloadIntent =
    row.recordId === null
      ? buildCreatePayload(row, clientTxnId, { allowZeroFieldCreate })
      : buildScalarPatchIntent(row, clientTxnId, waiting);
  if (payloadIntent === null) return { kind: "accepted_no_change" };
  const mutationSignature = buildStableMutationSignature(payloadIntent);
  return { kind: "admit", mutationSignature, payloadIntent };
}

export function planTimelineCollectionMutation({
  clientTxnId,
  draftValue,
  effectiveRow,
  fieldKey,
}: {
  readonly clientTxnId: string;
  readonly draftValue: string;
  readonly effectiveRow: WorkbookRow;
  readonly fieldKey: CollectionFieldKey;
}): TimelineMutationAdmission {
  const payloadIntent =
    effectiveRow.recordId === null
      ? buildCreatePayload(effectiveRow, clientTxnId)
      : buildCollectionPatchIntent(fieldKey, draftValue, clientTxnId);
  if (payloadIntent === null) return { kind: "accepted_no_change" };
  const mutationSignature = buildStableMutationSignature(payloadIntent);
  return { kind: "admit", mutationSignature, payloadIntent };
}
