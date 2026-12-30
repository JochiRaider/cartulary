import { useSyncExternalStore } from "react";
import { Button } from "../../../shared/controls/controls";
import {
  useWorkbookRecoverySource,
  WorkbookRecoveryDetail,
} from "../../../shared/WorkbookRecoveryBoundary";
import type { WorkbookRecoveryItem } from "../../../shared/workbookRecoveryNavigation";
import type { WorkbookAssessmentAuthoringOwner } from "./WorkbookAssessmentAuthoringOwner";
export function AssessmentAppendRecovery({
  owner,
}: {
  readonly owner: WorkbookAssessmentAuthoringOwner;
}) {
  const snapshot = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const items: readonly WorkbookRecoveryItem[] = snapshot.authority
    ? snapshot.entries.map((entry, order) => ({
        id: entry.attempt.clientTxnId,
        label: "Assessment append",
        origin:
          entry.attempt.review.draft.values.subjectDisplayText || "Assessments",
        sheetRef: entry.attempt.review.sheetRef,
        refreshViews:
          entry.receipt && entry.refresh !== "complete"
            ? ["cartulary.view.assessments.v1"]
            : [],
        order,
        summary: entry.receipt
          ? entry.refresh === "complete"
            ? "Completed"
            : "Saved. The view still needs a refresh."
          : entry.phase === "uncertain"
            ? "Outcome unknown"
            : entry.phase === "rejected"
              ? "Review required"
              : "Appending",
        attention:
          entry.receipt && entry.refresh === "complete"
            ? "completed"
            : entry.receipt ||
                entry.phase === "uncertain" ||
                entry.phase === "rejected"
              ? "attention"
              : "progress",
      }))
    : [];
  const selected = useWorkbookRecoverySource("assessment", items);
  return (
    <WorkbookRecoveryDetail source="assessment" item={selected}>
      <section aria-label="Assessments sent from the inspector">
        <p>
          Closing the inspector does not cancel an assessment already sent. Its
          result stays here until you leave the incident.
        </p>
        <ul>
          {snapshot.entries
            .filter((entry) => entry.attempt.clientTxnId === selected)
            .map((entry) => (
              <li key={entry.attempt.clientTxnId}>
                <p>
                  {entry.receipt
                    ? "Assessment created."
                    : entry.phase === "uncertain"
                      ? "The outcome of adding the assessment is unknown."
                      : entry.phase === "rejected"
                        ? "The assessment was rejected. Your draft is kept."
                        : "Appending assessment…"}{" "}
                  {entry.message}
                </p>
                {entry.receipt ? (
                  <p>
                    Record: {entry.receipt.data.row.record_id}. Version:{" "}
                    {entry.receipt.data.row.row_version}. Change set:{" "}
                    {entry.receipt.data.change_set_id}.
                  </p>
                ) : null}
                {entry.phase === "uncertain" ? (
                  <Button
                    tone="quiet"
                    disabled={
                      entry.transportPending ||
                      snapshot.preparing ||
                      !owner.canReplay()
                    }
                    onClick={() => void owner.replay(entry.attempt.clientTxnId)}
                  >
                    Send again
                  </Button>
                ) : null}
                {entry.receipt && entry.refresh !== "complete" ? (
                  <Button
                    tone="quiet"
                    disabled={entry.refresh === "refreshing"}
                    onClick={() =>
                      void owner.retryRefresh(entry.attempt.clientTxnId)
                    }
                  >
                    Retry assessment refresh
                  </Button>
                ) : null}
              </li>
            ))}
        </ul>
      </section>
    </WorkbookRecoveryDetail>
  );
}
