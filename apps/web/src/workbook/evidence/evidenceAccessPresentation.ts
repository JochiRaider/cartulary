import { cartularyErrorPresentation } from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  requireViewContract,
} from "@cartulary/view-contracts";
import type { EvidenceAccessReasonCode } from "../../services/publicErrorIdentity";
import { temporaryUnavailabilityText } from "../../shared/publicError";
import type {
  EvidenceLifecycleViewModel,
  EvidenceRecordLifecycleState,
} from "../models/evidenceLifecycleViewModel";
import { buildEvidenceLifecycleViewModel } from "../models/evidenceLifecycleViewModel";
import type { WorkbookOperationFailure } from "../mutations/workbookOperationOutcome";
import { isWorkbookTemporaryUnavailability } from "../ports/WorkbookPortResult";
import type { EvidenceMetadata } from "./WorkbookEvidenceMetadataPort";

export type EvidenceOperationKind = "preview" | "download" | "attach";
export type EvidenceOperationState =
  | { readonly kind: "pending"; readonly operation: EvidenceOperationKind }
  | { readonly kind: "deadline"; readonly operation: "preview" | "download" }
  | { readonly kind: "accepted"; readonly operation: EvidenceOperationKind }
  | {
      readonly kind: "rejected";
      readonly operation: EvidenceOperationKind;
      readonly failure: WorkbookOperationFailure;
    };
export type EvidenceAccessStateKey =
  | EvidenceRecordLifecycleState
  | "inconsistent"
  | "pending_upload"
  | "failed"
  | "blocked"
  | "preview_blocked"
  | "public_error";
export type EvidenceFeedback = {
  readonly label: string;
  readonly message: string;
  readonly tone: "neutral" | "success" | "warning" | "danger";
  readonly announcement: "none" | "polite" | "assertive";
};
export type EvidenceAccessPresentation = EvidenceFeedback & {
  readonly stateKey: EvidenceAccessStateKey;
  readonly lifecycleLabel: string;
  readonly uploadLabel: string;
  readonly canPreview: boolean;
  readonly canDownload: boolean;
  readonly retryKind: "preview" | "download" | null;
  readonly busyKind: "preview" | "download" | null;
};

const lifecycleLabels = {
  requested: "Requested",
  pending_receipt: "Pending receipt",
  received: "Received",
  available: "Available",
  quarantined: "Quarantined",
  released: "Released",
} satisfies Record<EvidenceRecordLifecycleState, string>;

/** The Evidence field an inconsistent row's corrective edit changes. */
export const evidenceLifecycleFieldLabel = (() => {
  const field =
    requireViewContract(evidenceViewSchemaId).fieldMap[
      "evidence.lifecycle_state"
    ];
  if (!field) throw new Error("The Evidence contract has no lifecycle field");
  return field.label;
})();

// REQ-03-327: an inconsistent row is corrected by an ordinary Lifecycle edit
// whose result matches the linked file, or by attaching the file again. The
// current profile has no repair command, so the message names the edit and
// offers nothing else. Where the file's own state settles the result, the
// message names it; the server still decides the transition.
function inconsistentCorrection(lifecycle: EvidenceLifecycleViewModel) {
  return lifecycle.blobState === "available" ||
    lifecycle.blobState === "quarantined"
    ? `To correct it, edit ${evidenceLifecycleFieldLabel} to ${lifecycleLabels[lifecycle.blobState]}.`
    : `To correct it, edit ${evidenceLifecycleFieldLabel} to a state that does not need an available file, or attach the file again.`;
}

const accessBlockers = {
  no_visible_blob: {
    label: "No file",
    message: "No file is available for this evidence.",
    stateKey: "blocked",
  },
  blob_pending: {
    label: "Upload pending",
    message: "The evidence upload is not complete.",
    stateKey: "pending_upload",
  },
  blob_failed: {
    label: "Upload failed",
    message: "The evidence file upload failed.",
    stateKey: "failed",
  },
  blob_missing: {
    label: "File unavailable",
    message: "The evidence file is unavailable.",
    stateKey: "blocked",
  },
  evidence_quarantined: {
    label: "Quarantined",
    message: "This evidence is quarantined. Preview and download are blocked.",
    stateKey: "quarantined",
  },
  evidence_inconsistent: {
    label: "Inconsistent",
    message:
      "This evidence has inconsistent file information. Preview and download are blocked.",
    stateKey: "inconsistent",
  },
  unsupported_preview: {
    label: "No preview",
    message: "This file type cannot be previewed.",
    stateKey: "preview_blocked",
  },
  preview_payload_too_large: {
    label: "Preview too large",
    message: "This file is too large to preview.",
    stateKey: "preview_blocked",
  },
} as const satisfies Record<
  EvidenceAccessReasonCode,
  { label: string; message: string; stateKey: EvidenceAccessStateKey }
>;

function accessBlocker(failure: WorkbookOperationFailure) {
  if (
    failure.kind === "authentication_required" ||
    failure.kind === "authorization_lost" ||
    failure.presentation?.family === "permission_or_incident_access_loss" ||
    failure.publicCode !== "evidence_access_unavailable" ||
    failure.publicReason === undefined
  )
    return null;
  return (
    Object.entries(accessBlockers).find(
      ([reason]) => reason === failure.publicReason,
    )?.[1] ?? null
  );
}

function operationBlocker(
  failure: WorkbookOperationFailure,
  operation: EvidenceOperationKind,
) {
  const blocked = accessBlocker(failure);
  return operation === "download" && blocked?.stateKey === "preview_blocked"
    ? null
    : blocked;
}

function transientObjectStoreFailure(
  failure: WorkbookOperationFailure,
): boolean {
  return (
    failure.kind === "retryable" &&
    failure.publicCode === "object_store_unavailable" &&
    failure.publicReason !== undefined &&
    ["endpoint_unreachable", "bucket_missing", "retry_exhausted"].includes(
      failure.publicReason,
    )
  );
}

function transientAccessFailure(failure: WorkbookOperationFailure): boolean {
  return (
    transientObjectStoreFailure(failure) ||
    isWorkbookTemporaryUnavailability(failure)
  );
}

function evidenceAccessActionAvailability(
  operation: EvidenceOperationState | null,
  lifecycleEligible: boolean,
): {
  readonly canPreview: boolean;
  readonly canDownload: boolean;
  readonly retryKind: "preview" | "download" | null;
  readonly busyKind: "preview" | "download" | null;
} {
  let canPreview = lifecycleEligible;
  let canDownload = lifecycleEligible;
  let retryKind: "preview" | "download" | null = null;
  let busyKind: "preview" | "download" | null = null;
  if (operation?.kind === "pending" && operation.operation !== "attach") {
    busyKind = operation.operation;
    if (busyKind === "preview") canPreview = false;
    else canDownload = false;
  } else if (operation?.kind === "deadline") {
    retryKind = lifecycleEligible ? operation.operation : null;
  } else if (
    operation?.kind === "rejected" &&
    operation.operation !== "attach"
  ) {
    const blocked = operationBlocker(operation.failure, operation.operation);
    if (blocked !== null) {
      if (blocked.stateKey === "preview_blocked") canPreview = false;
      else {
        canPreview = false;
        canDownload = false;
      }
    } else if (transientAccessFailure(operation.failure)) {
      retryKind = lifecycleEligible ? operation.operation : null;
    } else if (
      operation.failure.kind === "authentication_required" ||
      operation.failure.kind === "authorization_lost" ||
      operation.failure.presentation?.family ===
        "permission_or_incident_access_loss"
    ) {
      canPreview = false;
      canDownload = false;
    } else if (operation.operation === "preview") canPreview = false;
    else canDownload = false;
  }
  return { canPreview, canDownload, retryKind, busyKind };
}

export function evidenceAccessFailureIsDefinitiveBlocker(
  failure: WorkbookOperationFailure,
): boolean {
  return accessBlocker(failure) !== null;
}

/** All Evidence copy is authored here; no server prose or exception text is rendered. */
export function evidenceOperationFeedback(
  state: EvidenceOperationState,
): EvidenceFeedback {
  if (state.kind === "deadline") {
    const label =
      state.operation === "preview" ? "Retry Preview" : "Retry Download";
    return {
      label,
      message: `The ${state.operation} request took too long to confirm. Choose ${label} to try again.`,
      tone: "warning",
      announcement: "assertive",
    };
  }
  if (state.kind === "pending") {
    const message =
      state.operation === "preview"
        ? "Opening preview…"
        : state.operation === "download"
          ? "Requesting download…"
          : "Uploading evidence…";
    return {
      label: state.operation === "attach" ? "Uploading" : "Pending",
      message,
      tone: "neutral",
      announcement: "polite",
    };
  }
  if (state.kind === "accepted") {
    const message =
      state.operation === "preview"
        ? "Preview opened."
        : state.operation === "download"
          ? "Download requested."
          : "Evidence attached.";
    return {
      label:
        state.operation === "preview"
          ? "Preview open"
          : state.operation === "download"
            ? "Download requested"
            : "Attached",
      message,
      tone: "success",
      announcement: "polite",
    };
  }
  const failure = state.failure;
  const presentation =
    failure.presentation ?? cartularyErrorPresentation("unknown_future_error");
  const announcement = presentation.live === "polite" ? "polite" : "assertive";
  const blocked = operationBlocker(failure, state.operation);
  if (blocked !== null) return { ...blocked, tone: "warning", announcement };
  if (state.operation !== "attach" && transientAccessFailure(failure)) {
    const label =
      state.operation === "preview" ? "Retry Preview" : "Retry Download";
    return {
      label,
      message: transientObjectStoreFailure(failure)
        ? `Object storage is temporarily unavailable. Choose ${label} to try again.`
        : temporaryUnavailabilityText(label),
      tone: "warning",
      announcement: "assertive",
    };
  }
  let message: string;
  if (failure.kind === "authentication_required")
    message = "Sign in again to access evidence.";
  else if (
    failure.kind === "authorization_lost" ||
    presentation.family === "permission_or_incident_access_loss"
  )
    message = "You no longer have access to this evidence.";
  else if (failure.publicCode === "incident_closed")
    message = "This incident is closed. Evidence attachment is unavailable.";
  else if (
    failure.kind === "same_field_conflict" ||
    failure.publicCode === "row_version_conflict"
  )
    message = "The evidence record changed before the attachment completed.";
  else if (failure.kind === "client_txn_conflict")
    message = "The evidence change needs transaction recovery.";
  else if (failure.uploadFailure !== undefined)
    message = "The evidence file could not be uploaded.";
  else
    message =
      state.operation === "attach"
        ? "Evidence attachment failed."
        : state.operation === "preview"
          ? "The preview could not be opened."
          : "The download could not be requested.";
  return {
    label:
      state.operation === "attach"
        ? "Attach failed"
        : state.operation === "preview"
          ? "Preview unavailable"
          : "Download unavailable",
    message,
    tone: "danger",
    announcement,
  };
}

export function buildEvidenceMetadataPresentation(
  metadata: EvidenceMetadata,
  operation: EvidenceOperationState | null = null,
): EvidenceAccessPresentation {
  const result = buildEvidenceAccessPresentation(
    buildEvidenceLifecycleViewModel({
      evidenceLifecycleState: metadata.lifecycleState,
      objectBlobUploadState: metadata.uploadState,
    }),
    operation,
  );
  const reason = metadata.previewEligibility.reasonCode;
  const downloadEligible =
    metadata.previewEligibility.eligible ||
    reason === "unsupported_preview" ||
    reason === "preview_payload_too_large";
  return {
    ...result,
    ...(operation === null && reason !== null ? accessBlockers[reason] : {}),
    canPreview: result.canPreview && metadata.previewEligibility.eligible,
    canDownload: result.canDownload && metadata.hasBlob && downloadEligible,
  };
}

export function buildEvidenceAccessPresentation(
  lifecycle: EvidenceLifecycleViewModel,
  operation: EvidenceOperationState | null = null,
): EvidenceAccessPresentation {
  const lifecycleLabel =
    lifecycle.recordState === null
      ? "Unavailable"
      : lifecycleLabels[lifecycle.recordState];
  const uploadLabel =
    lifecycle.uploadOverlay === "pending_upload_slot"
      ? "Upload pending"
      : lifecycle.uploadOverlay === "failed_upload_slot"
        ? "Upload failed"
        : lifecycle.uploadOverlay === "quarantined_upload_slot"
          ? "File quarantined"
          : lifecycle.blobState === "available"
            ? "File available"
            : lifecycle.blobState === "pending"
              ? "File pending"
              : "No file attached";
  let stateKey: EvidenceAccessStateKey =
    lifecycle.recordState ?? "inconsistent";
  let message = lifecycle.accessEligible
    ? "Preview and download are available."
    : lifecycle.recordState === "requested"
      ? "Evidence has been requested and is not yet available for access."
      : lifecycle.recordState === "pending_receipt"
        ? "Evidence receipt is pending."
        : "Evidence is not yet available for access.";
  let tone: EvidenceFeedback["tone"] = lifecycle.accessEligible
    ? "success"
    : "neutral";
  let label = lifecycleLabel;
  if (lifecycle.consistency === "inconsistent") {
    stateKey = "inconsistent";
    label = "Inconsistent";
    message = `${accessBlockers.evidence_inconsistent.message} ${inconsistentCorrection(lifecycle)}`;
    tone = "danger";
  } else if (
    lifecycle.recordState === "quarantined" ||
    lifecycle.blobState === "quarantined"
  ) {
    stateKey = "quarantined";
    label = "Quarantined";
    message = accessBlockers.evidence_quarantined.message;
    tone = "warning";
  } else if (lifecycle.blobState === "failed") {
    stateKey = "failed";
    label = "Upload failed";
    message = accessBlockers.blob_failed.message;
    tone = "danger";
  } else if (lifecycle.uploadOverlay === "pending_upload_slot") {
    stateKey = "pending_upload";
    label = "Upload pending";
    message = accessBlockers.blob_pending.message;
  }
  const availability = evidenceAccessActionAvailability(
    operation,
    lifecycle.accessEligible,
  );
  let feedback: EvidenceFeedback = {
    label,
    message,
    tone,
    announcement: "none",
  };
  if (operation !== null) {
    feedback = evidenceOperationFeedback(operation);
    if (
      operation.kind === "rejected" &&
      operation.operation !== "attach" &&
      !transientAccessFailure(operation.failure)
    )
      stateKey =
        operationBlocker(operation.failure, operation.operation)?.stateKey ??
        "public_error";
  }
  return {
    ...feedback,
    stateKey,
    lifecycleLabel,
    uploadLabel,
    ...availability,
  };
}
