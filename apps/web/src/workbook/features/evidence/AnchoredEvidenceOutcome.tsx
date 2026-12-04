import { WorkbookInspectorActionButton as Button } from "../../inspector/presentation/WorkbookInspectorActions";
import { anchoredEvidenceFieldLabel } from "./anchoredEvidenceModel";
import type { AnchoredEvidenceEntry } from "./anchoredEvidenceOperation";
import type { WorkbookAnchoredEvidenceOwner } from "./WorkbookAnchoredEvidenceOwner";

/** One retained submission, shown alike in the inspector and in Recovery. */
export function AnchoredEvidenceOutcome({
  owner,
  entry,
  preparing,
}: {
  readonly owner: WorkbookAnchoredEvidenceOwner;
  readonly entry: AnchoredEvidenceEntry;
  readonly preparing: boolean;
}) {
  const anchor = entry.attempt.review.draft.anchor;
  const field =
    anchor && entry.receipt
      ? anchoredEvidenceFieldLabel(anchor, entry.receipt.data)
      : null;
  const status = entry.receipt
    ? anchor
      ? field
        ? `Evidence created and added to ${field} on ${anchor.label}.`
        : `Evidence created and linked to ${anchor.label}.`
      : "Evidence created."
    : entry.phase === "rejected"
      ? "Evidence creation rejected."
      : entry.phase === "uncertain"
        ? "Evidence creation outcome unconfirmed."
        : "Creating Evidence…";
  return (
    <section
      aria-label="Evidence creation result"
      tabIndex={-1}
      data-evidence-work-id={`anchored-evidence:${owner.incidentId}:${entry.attempt.clientTxnId}`}
      style={{
        borderBlockStart: "var(--ct-border-hairline)",
        paddingBlock: "var(--ct-spacing-sm)",
      }}
    >
      <p style={{ overflowWrap: "anywhere" }}>
        {anchor
          ? `Anchor: ${anchor.label} (${anchor.surfaceLabel})`
          : "No anchor"}
      </p>
      <p role="status" aria-live="off">
        {status}
      </p>
      {entry.message ? <p>{entry.message}</p> : null}
      {entry.phase === "uncertain" ? (
        <Button
          type="button"
          tone="primary"
          disabled={preparing || entry.transportPending || !owner.canReplay()}
          onClick={() => void owner.replay(entry.attempt.clientTxnId)}
        >
          Recover Evidence creation
        </Button>
      ) : null}
      {entry.receipt && entry.refresh !== "complete" ? (
        <Button
          type="button"
          tone="secondary"
          disabled={entry.refresh === "refreshing"}
          onClick={() => void owner.retryRefresh(entry.attempt.clientTxnId)}
        >
          Refresh Evidence result
        </Button>
      ) : null}
      <details>
        <summary>Submission details</summary>
        <p style={{ overflowWrap: "anywhere" }}>
          Transaction: {entry.attempt.clientTxnId}
        </p>
        {entry.receipt ? (
          <p style={{ overflowWrap: "anywhere" }}>
            Evidence: {entry.receipt.data.row.record_id}. Change set:{" "}
            {entry.receipt.data.change_set_id}. Request:{" "}
            {entry.receipt.meta.request_id}.
          </p>
        ) : null}
      </details>
    </section>
  );
}
