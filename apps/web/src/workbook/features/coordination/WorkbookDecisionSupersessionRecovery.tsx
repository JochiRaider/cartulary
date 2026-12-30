import { decisionSupersessionTestId } from "@cartulary/ui-contracts";
import { useSyncExternalStore } from "react";
import { Button, DisclosureSummary } from "../../../shared/controls/controls";
import {
  useWorkbookRecoverySource,
  WorkbookRecoveryDetail,
} from "../../../shared/WorkbookRecoveryBoundary";
import type { WorkbookRecoveryItem } from "../../../shared/workbookRecoveryNavigation";
import type { WorkbookMutationRuntime } from "../../runtime/WorkbookMutationRuntime";
import type { DecisionSupersessionOperation } from "./decisionSupersessionOperation";

export function WorkbookDecisionSupersessionRecovery({
  runtime,
}: {
  readonly runtime: WorkbookMutationRuntime;
}) {
  const owner = runtime.decisionSupersession;
  const snapshot = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const items: readonly WorkbookRecoveryItem[] = snapshot.authority
    ? snapshot.entries.map((entry, order) => ({
        id: entry.attempt.id,
        label: "Decision supersession",
        origin: entry.attempt.review.target.label,
        sheetRef: { kind: "view_schema", id: "cartulary.view.decisions.v1" },
        refreshViews:
          entry.receipt && entry.reconciliation !== "complete"
            ? ["cartulary.view.decisions.v1"]
            : [],
        order,
        summary: entry.receipt
          ? entry.reconciliation === "complete"
            ? "Completed"
            : "Saved. The view still needs a refresh."
          : entry.phase === "uncertain"
            ? "Outcome unknown"
            : entry.phase === "rejected"
              ? "Review required"
              : "In progress",
        attention:
          entry.receipt && entry.reconciliation === "complete"
            ? "completed"
            : entry.receipt ||
                entry.phase === "uncertain" ||
                entry.phase === "rejected"
              ? "attention"
              : "progress",
      }))
    : [];
  const selected = useWorkbookRecoverySource("decision-supersession", items);
  return (
    <WorkbookRecoveryDetail source="decision-supersession" item={selected}>
      <section
        data-testid={decisionSupersessionTestId("recovery")}
        aria-label="Decision action recovery"
      >
        {snapshot.entries
          .filter((entry) => entry.attempt.id === selected)
          .map((entry) => (
            <DecisionRecoveryEntry
              key={entry.attempt.id}
              entry={entry}
              runtime={runtime}
            />
          ))}
      </section>
    </WorkbookRecoveryDetail>
  );
}

function DecisionRecoveryEntry({
  entry,
  runtime,
}: {
  readonly entry: DecisionSupersessionOperation;
  readonly runtime: WorkbookMutationRuntime;
}) {
  const owner = runtime.decisionSupersession;
  const { review } = entry.attempt;
  const pending =
    entry.transportPending ||
    entry.phase === "preparing" ||
    entry.phase === "submitting";
  return (
    <article
      aria-label={`Supersession of ${review.target.label}`}
      style={{
        display: "grid",
        gap: "var(--ct-spacing-sm)",
        paddingBlock: "var(--ct-spacing-md)",
        borderBlockStart: "var(--ct-border-hairline)",
      }}
    >
      <strong>Decision supersession</strong>
      <p>
        Target: {review.target.label} (
        <span data-generated-metadata="supersession-record-reference">
          {review.target.recordId}
        </span>
        )<br />
        Replacement: {review.replacement.label} (
        <span data-generated-metadata="supersession-record-reference">
          {review.replacement.recordId}
        </span>
        )
      </p>
      <p style={{ whiteSpace: "pre-wrap" }}>Reason: {review.reason}</p>
      <p role="status">
        {entry.receipt
          ? entry.reconciliation === "complete"
            ? "Decision superseded. The views are up to date."
            : entry.reconciliation === "refreshing"
              ? "Decision superseded. Refreshing the views…"
              : "Decision superseded. The views still need a refresh."
          : entry.phase === "preparing"
            ? "Waiting for earlier changes and checking your review."
            : entry.phase === "submitting"
              ? "Supersession sent. Waiting for the server…"
              : entry.phase === "uncertain"
                ? "The outcome is unknown; the supersession may have been saved. Send again repeats the original request."
                : "Supersession rejected. Refresh and review again before a new attempt."}
      </p>
      {entry.failure ? <p>{entry.failure.message}</p> : null}
      {entry.phase === "uncertain" ? (
        <Button
          tone="secondary"
          disabled={pending || !owner.canSubmit()}
          onClick={() => void owner.replay(entry.attempt.id)}
        >
          Send again
        </Button>
      ) : null}
      {entry.transportPending && entry.phase === "uncertain" ? (
        <p>
          The request has not finished. Closing this panel does not cancel it.
        </p>
      ) : null}
      {entry.receipt ? (
        <>
          <p>
            Change set:{" "}
            <span data-generated-metadata="supersession-change-set">
              {entry.receipt.change_set_id}
            </span>
            . Target status: {entry.receipt.target_status}.
          </p>
          <details>
            <DisclosureSummary>Supersession result</DisclosureSummary>
            <p>
              View: {entry.receipt.view_schema_id}
              <br />
              Target:{" "}
              <span data-generated-metadata="supersession-record-reference">
                {entry.receipt.target_record_id}
              </span>
              , version {entry.receipt.target_row_version}
              <br />
              Replacement:{" "}
              <span data-generated-metadata="supersession-record-reference">
                {entry.receipt.superseding_record_id}
              </span>
              , version {entry.receipt.superseding_row_version}
            </p>
            <p style={{ whiteSpace: "pre-wrap" }}>
              Recorded reason: {entry.receipt.reason}
            </p>
          </details>
          {entry.reconciliation !== "complete" ? (
            <Button
              tone="secondary"
              disabled={pending || entry.reconciliation === "refreshing"}
              onClick={() => void owner.refresh(entry.attempt.id)}
            >
              Retry refresh
            </Button>
          ) : null}
          <p>Review or reverse this change through existing record History.</p>
        </>
      ) : null}
      {!pending &&
      (entry.phase === "rejected" ||
        (entry.receipt && entry.reconciliation === "complete")) ? (
        <Button
          tone="secondary"
          onClick={() => owner.dismiss(entry.attempt.id)}
        >
          Dismiss Decision action
        </Button>
      ) : null}
    </article>
  );
}
