import { timelineCaptureActionTestId } from "@cartulary/ui-contracts";
import { useSyncExternalStore } from "react";
import { Button } from "../../../shared/controls/controls";
import {
  useWorkbookRecoverySource,
  WorkbookRecoveryDetail,
} from "../../../shared/WorkbookRecoveryBoundary";
import type { WorkbookRecoveryItem } from "../../../shared/workbookRecoveryNavigation";
import type { TimelineCaptureOperation } from "../ports/TimelineRecordActionPort";
import type { WorkbookTimelineCaptureActionOwner } from "./WorkbookTimelineCaptureActionOwner";

export function TimelineCaptureRecovery({
  owner,
}: {
  readonly owner: WorkbookTimelineCaptureActionOwner;
}) {
  const snapshot = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const items: readonly WorkbookRecoveryItem[] = snapshot.authority
    ? snapshot.entries.map((entry, order) => ({
        id: String(entry.key),
        refreshViews:
          entry.receipt && entry.reconciliation !== "complete"
            ? ["cartulary.view.timeline.v2"]
            : [],
        label: "Timeline action",
        origin: entry.review.target.label,
        sheetRef: { kind: "view_schema", id: "cartulary.view.timeline.v2" },
        order,
        summary: entry.receipt
          ? entry.reconciliation === "complete"
            ? "Completed"
            : "Saved. The view still needs a refresh."
          : entry.phase === "uncertain"
            ? "Outcome unknown"
            : entry.phase === "rejected" || entry.phase === "preparation_failed"
              ? "Review required"
              : "In progress",
        attention:
          entry.receipt && entry.reconciliation === "complete"
            ? "completed"
            : entry.receipt ||
                entry.phase === "uncertain" ||
                entry.phase === "rejected" ||
                entry.phase === "preparation_failed"
              ? "attention"
              : "progress",
      }))
    : [];
  const selected = useWorkbookRecoverySource("timeline-capture", items);
  return (
    <WorkbookRecoveryDetail source="timeline-capture" item={selected}>
      <section aria-label="Timeline action recovery">
        {snapshot.entries
          .filter((entry) => String(entry.key) === selected)
          .map((entry) => (
            <article
              key={entry.key}
              aria-label={`Timeline action for ${entry.review.target.label}`}
              data-reviewed-row-version={entry.review.target.rowVersion}
              data-row-version={entry.receipt?.data.row_version}
              style={{ marginBlock: "var(--ct-spacing-md)" }}
            >
              <strong>
                {entry.review.action === "mark-reviewed"
                  ? "Mark reviewed"
                  : "Supersede"}
                : {entry.review.target.label}
              </strong>
              <p>
                <span data-generated-metadata="supersession-record-reference">
                  {entry.review.target.recordId}
                </span>
              </p>
              {entry.review.reason ? (
                <p style={{ whiteSpace: "pre-wrap" }}>{entry.review.reason}</p>
              ) : null}
              {entry.review.action === "supersede" ? (
                <p>
                  Replacement:{" "}
                  {entry.review.replacement ? (
                    <>
                      {entry.review.replacement.label} ·{" "}
                      {entry.review.replacement.context} ·{" "}
                      <span data-generated-metadata="supersession-record-reference">
                        {entry.review.replacement.recordId}
                      </span>
                    </>
                  ) : (
                    "No replacement"
                  )}
                </p>
              ) : null}
              <p
                data-testid={timelineCaptureActionTestId(
                  "result",
                  entry.review.target.recordId,
                )}
              >
                {status(entry)}
              </p>
              {entry.failure ? (
                <p role="alert">{entry.failure.message}</p>
              ) : null}
              {entry.receipt ? (
                <p>
                  Change set:{" "}
                  <span data-generated-metadata="supersession-change-set">
                    {entry.receipt.data.change_set_id}
                  </span>
                  . Your selection and filters are kept; the row may leave the
                  current results.
                </p>
              ) : null}
              {entry.phase === "uncertain" ? (
                <>
                  <p>
                    The outcome is unknown. Send again repeats the original
                    request.
                  </p>
                  <Button
                    tone="secondary"
                    disabled={!owner.canSubmit()}
                    title={owner.unavailableReason() ?? undefined}
                    data-testid={timelineCaptureActionTestId(
                      "retry",
                      entry.review.target.recordId,
                    )}
                    onClick={() => {
                      void owner.replay(entry.key);
                    }}
                  >
                    Send again
                  </Button>
                </>
              ) : null}
              {entry.receipt && entry.reconciliation !== "complete" ? (
                <Button
                  tone="secondary"
                  disabled={entry.reconciliation === "refreshing"}
                  data-testid={timelineCaptureActionTestId(
                    "refresh",
                    entry.review.target.recordId,
                  )}
                  onClick={() => {
                    void owner.refresh(entry.key);
                  }}
                >
                  Refresh result
                </Button>
              ) : null}
              {["preparation_failed", "rejected"].includes(entry.phase) ||
              entry.reconciliation === "complete" ? (
                <Button
                  tone="secondary"
                  disabled={entry.transportPending}
                  onClick={() => owner.dismiss(entry.key)}
                >
                  Dismiss action
                </Button>
              ) : null}
            </article>
          ))}
      </section>
    </WorkbookRecoveryDetail>
  );
}
function status(entry: TimelineCaptureOperation) {
  if (entry.receipt)
    return `Timeline ${entry.review.action === "mark-reviewed" ? "review" : "supersession"} completed.${entry.reconciliation === "complete" ? "" : " The view still needs a refresh."}`;
  if (entry.phase === "uncertain")
    return "The outcome of the Timeline action is unknown.";
  if (entry.phase === "preparation_failed")
    return "Timeline action needs another review. No action was sent.";
  if (entry.phase === "rejected") return "Timeline action rejected.";
  return "Timeline action in progress.";
}
