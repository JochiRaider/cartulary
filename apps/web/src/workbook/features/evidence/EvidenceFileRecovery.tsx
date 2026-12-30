import type { ReactNode } from "react";
import { Button, FieldGroup } from "../../../shared/controls/controls";
import { evidenceMessageStyle } from "./EvidenceAccessActions";
import type { EvidenceUploadSession } from "./EvidenceUploadSession";
import type { EvidenceWorkAttention } from "./evidenceWorkAttention";

/** Local recovery actions operate on retained identity, independent of selection. */
export function EvidenceFileRecovery({
  filename,
  verification,
  onCancelVerification,
  attention,
  presentation = "grid",
  source,
  message,
  busy,
  needsReview,
  canResume,
  canFreshSlot,
  canNewId,
  canDiscard,
  refreshRequired,
  onReview,
  onResume,
  onFreshSlot,
  onNewId,
  onDiscard,
  onRefresh,
  reviewText,
  reviewRowVersion,
  onConfirmReview,
}: {
  readonly attention?: EvidenceWorkAttention | null;
  readonly presentation?: "grid" | "inspector";
  readonly reviewText: string | null;
  readonly reviewRowVersion: number | null;
  readonly onConfirmReview: () => void;
  readonly filename: string;
  readonly verification: EvidenceUploadSession["status"]["verification"];
  readonly onCancelVerification: () => void;
  readonly source: ReactNode;
  readonly message: string;
  readonly busy: boolean;
  readonly needsReview: boolean;
  readonly canResume: boolean;
  readonly canFreshSlot: boolean;
  readonly canNewId: boolean;
  readonly canDiscard: boolean;
  readonly refreshRequired: boolean;
  readonly onReview: () => void;
  readonly onResume: () => void;
  readonly onFreshSlot: () => void;
  readonly onNewId: () => void;
  readonly onDiscard: () => void;
  readonly onRefresh: () => void;
}) {
  return (
    <FieldGroup
      tabIndex={-1}
      data-evidence-work-id={attention?.workId}
      aria-label={`${presentation === "inspector" ? "Inspector file recovery" : "File recovery"}: ${filename}`}
      style={{
        overflowWrap: "anywhere",
        display: "grid",
        gap: "var(--ct-spacing-xs)",
        padding: "var(--ct-spacing-xs)",
      }}
    >
      <legend>{filename}</legend>
      <span>Attachment to {source}</span>
      {/* Retained state can appear in two places; runtime owns live save acknowledgement. */}
      <span role="status" aria-live="off" style={evidenceMessageStyle}>
        {message}
      </span>
      <EvidenceVerificationProgress
        filename={filename}
        verification={verification}
        onCancel={onCancelVerification}
      />
      <div
        style={{
          display: "flex",
          flexWrap: "wrap",
          gap: "var(--ct-spacing-xs)",
          alignItems: "center",
        }}
      >
        {needsReview && canResume ? (
          <Button tone="secondary" onClick={onReview}>
            Review original source
          </Button>
        ) : null}
        {reviewText && canResume ? (
          <span data-reviewed-row-version={reviewRowVersion ?? undefined}>
            {reviewText}{" "}
            <Button tone="secondary" onClick={onConfirmReview}>
              Use reviewed source
            </Button>
          </span>
        ) : null}
        {canResume ? (
          <Button tone="secondary" onClick={onResume}>
            Resume
          </Button>
        ) : null}
        {canFreshSlot ? (
          <Button tone="secondary" onClick={onFreshSlot}>
            Start fresh upload
          </Button>
        ) : null}
        {canNewId ? (
          <Button tone="secondary" onClick={onNewId}>
            Send as a new request
          </Button>
        ) : null}
        {refreshRequired ? (
          <Button tone="secondary" disabled={busy} onClick={onRefresh}>
            Refresh
          </Button>
        ) : null}
        {canDiscard ? (
          <Button tone="secondary" onClick={onDiscard}>
            Discard this file
          </Button>
        ) : null}
      </div>
    </FieldGroup>
  );
}

/** One source-owned Job view, shared by expanded recovery and compact progress. */
export function EvidenceVerificationProgress({
  filename,
  verification,
  onCancel,
}: {
  readonly filename: string;
  readonly verification: EvidenceUploadSession["status"]["verification"];
  readonly onCancel: () => void;
}) {
  if (verification.phase === "idle" || verification.phase === "verified")
    return null;
  return (
    <FieldGroup
      aria-label={`File verification: ${filename}`}
      data-job-id={verification.job?.job_id}
      data-job-blob-id={verification.blobId ?? undefined}
      data-job-status={verification.job?.status}
      data-job-purpose="evidence_verification"
      data-job-cancelable={verification.canCancel ? "true" : "false"}
      style={{
        overflowWrap: "anywhere",
        display: "flex",
        flexWrap: "wrap",
        alignItems: "center",
        gap: "var(--ct-spacing-xs)",
        padding: "var(--ct-spacing-xs)",
      }}
    >
      <span role="status" data-job-progress="true">
        {filename}:{" "}
        {verification.phase === "admitting"
          ? "Starting file verification."
          : verification.phase === "uncertain"
            ? "The outcome of starting the verification is unknown. Choose Resume to check it."
            : verification.phase === "interrupted"
              ? "Verification updates stopped. Choose Resume to check its status."
              : verification.phase === "rejected"
                ? "Verification could not start. Review the file before retrying."
                : verification.phase === "failed"
                  ? "File verification failed. Review the file before retrying."
                  : verification.phase === "canceled"
                    ? "File verification canceled."
                    : verification.job?.status === "cancel_requested"
                      ? "Canceling file verification."
                      : "Verifying uploaded file."}
      </span>
      {verification.job &&
      !["succeeded", "failed", "canceled"].includes(verification.job.status) ? (
        <progress
          aria-label="File verification progress"
          max={verification.job.progress.total ?? undefined}
          value={
            verification.job.progress.total === null
              ? undefined
              : verification.job.progress.completed
          }
        />
      ) : null}
      {verification.canCancel || verification.cancelUncertain ? (
        <Button tone="secondary" data-job-cancel="true" onClick={onCancel}>
          {verification.cancelUncertain
            ? "Retry cancellation"
            : "Cancel verification"}
        </Button>
      ) : null}
    </FieldGroup>
  );
}
