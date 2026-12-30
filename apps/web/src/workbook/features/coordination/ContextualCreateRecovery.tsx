import { useRef, useSyncExternalStore } from "react";
import { Button, DisclosureSummary } from "../../../shared/controls/controls";
import {
  useWorkbookRecoverySource,
  WorkbookRecoveryDetail,
} from "../../../shared/WorkbookRecoveryBoundary";
import type { WorkbookRecoveryItem } from "../../../shared/workbookRecoveryNavigation";
import { ContextualCreateForm } from "./ContextualCreateForm";
import { contextualCreateSourceLabel } from "./contextualCreateModel";
import type { WorkbookContextualTaskDecisionCreateOwner } from "./WorkbookContextualTaskDecisionCreateOwner";
export function ContextualCreateRecovery({
  owner,
}: {
  readonly owner: WorkbookContextualTaskDecisionCreateOwner;
}) {
  const current = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const token = useRef(Symbol("contextual-create-recovery")).current;
  const items = new Map<string, WorkbookRecoveryItem>();
  if (current.authority) {
    if (current.draft) {
      const draft = current.draft;
      items.set(String(draft.id), {
        id: String(draft.id),
        label: `${draft.target.title} draft`,
        summary: current.preparing
          ? "Preparing submission"
          : "Unfinished draft",
        origin: contextualCreateSourceLabel(current.sourceLabel),
        sheetRef: draft.presentation.sheetRef,
        order: draft.id,
        attention: current.preparing ? "progress" : "draft",
      });
    }
    for (const entry of current.entries) {
      const draft = entry.attempt.review.draft;
      items.set(String(draft.id), {
        id: String(draft.id),
        label: `${draft.target.title} creation`,
        refreshViews:
          entry.receipt && entry.refresh !== "complete"
            ? [
                draft.source.viewSchemaId,
                draft.target.viewSchemaId,
                ...entry.observations.flatMap((event) =>
                  event.payload.affected_views.map(
                    (view) => view.view_schema_id,
                  ),
                ),
              ]
            : [],
        origin: contextualCreateSourceLabel(
          current.draft?.id === draft.id
            ? current.sourceLabel
            : entry.sourceLabel,
        ),
        sheetRef: draft.presentation.sheetRef,
        order: draft.id,
        summary: entry.receipt
          ? entry.refresh === "complete"
            ? "Completed"
            : "Saved. The view still needs a refresh."
          : entry.phase === "uncertain"
            ? "Outcome unknown"
            : entry.phase === "rejected"
              ? "Review draft"
              : "Creating",
        attention:
          entry.receipt && entry.refresh === "complete"
            ? "completed"
            : entry.receipt ||
                entry.phase === "uncertain" ||
                entry.phase === "rejected"
              ? "attention"
              : "progress",
      });
    }
  }
  const selected = useWorkbookRecoverySource(
    "contextual-create",
    [...items.values()],
    { detach: () => owner.detach(token) },
  );
  const snapshot = {
    ...current,
    draft:
      current.draft && String(current.draft.id) === selected
        ? current.draft
        : null,
    entries: current.entries.filter(
      (entry) => String(entry.attempt.review.draft.id) === selected,
    ),
  };
  return (
    <WorkbookRecoveryDetail source="contextual-create" item={selected}>
      <section aria-label="Records created from a source">
        {snapshot.draft && snapshot.attachment !== token ? (
          <div>
            <p>
              {snapshot.draft.target.title} draft kept from{" "}
              {snapshot.draft.presentation.surfaceLabel}.
            </p>
            <Button
              tone="secondary"
              type="button"
              onClick={() => owner.resume(token)}
            >
              Resume draft
            </Button>{" "}
            <Button
              tone="secondary"
              type="button"
              disabled={owner.busy}
              onClick={() => owner.discard()}
            >
              Discard draft
            </Button>
          </div>
        ) : null}
        {snapshot.draft ? (
          <ContextualCreateForm
            owner={owner}
            attachment={token}
            disabled={owner.busy}
            onSubmit={() => void owner.submit(token)}
          />
        ) : null}
        <ul>
          {snapshot.entries.map((entry) => (
            <li key={entry.attempt.clientTxnId}>
              <p>
                {entry.receipt
                  ? `${entry.attempt.review.draft.target.title} created.`
                  : entry.phase === "uncertain"
                    ? "The outcome of the creation is unknown."
                    : entry.phase === "rejected"
                      ? "Creation rejected. Your draft is kept."
                      : "Creating…"}{" "}
                {entry.message}
              </p>
              {entry.receipt ? (
                <details>
                  <DisclosureSummary>Creation result</DisclosureSummary>
                  <p>
                    Record: {entry.receipt.data.row.record_id}. Version:{" "}
                    {entry.receipt.data.row.row_version}. Change set:{" "}
                    {entry.receipt.data.change_set_id}. Request:{" "}
                    {entry.receipt.meta.request_id}.
                  </p>
                </details>
              ) : null}
              {entry.phase === "uncertain" ? (
                <Button
                  tone="secondary"
                  type="button"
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
                  tone="secondary"
                  type="button"
                  disabled={entry.refresh === "refreshing"}
                  onClick={() =>
                    void owner.retryRefresh(entry.attempt.clientTxnId)
                  }
                >
                  Retry creation refresh
                </Button>
              ) : null}
            </li>
          ))}
        </ul>
      </section>
    </WorkbookRecoveryDetail>
  );
}
