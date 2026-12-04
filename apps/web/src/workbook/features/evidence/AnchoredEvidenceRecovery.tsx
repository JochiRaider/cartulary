import { useRef, useSyncExternalStore } from "react";
import {
  useWorkbookRecoverySource,
  WorkbookRecoveryDetail,
} from "../../../shared/WorkbookRecoveryBoundary";
import type { WorkbookRecoveryItem } from "../../../shared/workbookRecoveryNavigation";
import { WorkbookInspectorActionButton as Button } from "../../inspector/presentation/WorkbookInspectorActions";
import { AnchoredEvidenceForm } from "./AnchoredEvidenceForm";
import { AnchoredEvidenceOutcome } from "./AnchoredEvidenceOutcome";
import type { WorkbookAnchoredEvidenceOwner } from "./WorkbookAnchoredEvidenceOwner";

export function anchoredEvidenceRecoveryItems(
  state: ReturnType<WorkbookAnchoredEvidenceOwner["getSnapshot"]>,
): readonly WorkbookRecoveryItem[] {
  if (!state.authority) return [];
  const items = new Map<string, WorkbookRecoveryItem>();
  const draft = state.draft;
  if (draft)
    items.set(String(draft.id), {
      id: String(draft.id),
      label: "Evidence draft",
      summary: state.preparing
        ? "Preparing submission"
        : state.needsReview
          ? "Review retained authoring"
          : "Draft retained",
      origin: draft.origin.subject.label,
      sheetRef: draft.origin.sheetRef,
      order: draft.id,
      attention: state.preparing
        ? "progress"
        : state.needsReview
          ? "attention"
          : "draft",
    });
  for (const entry of state.entries) {
    if (entry.phase === "rejected" || entry.refresh === "complete") continue;
    const original = entry.attempt.review.draft;
    items.set(String(original.id), {
      id: String(original.id),
      label: "Evidence creation",
      summary: entry.receipt
        ? "Saved; refresh required"
        : entry.phase === "uncertain"
          ? "Outcome unconfirmed"
          : "Creating Evidence",
      origin: original.origin.subject.label,
      sheetRef: original.origin.sheetRef,
      refreshViews: entry.receipt
        ? [
            original.target.viewSchemaId,
            ...(original.anchor ? [original.anchor.viewSchemaId] : []),
          ]
        : [],
      order: original.id,
      attention:
        entry.phase === "uncertain" || entry.receipt ? "attention" : "progress",
    });
  }
  return [...items.values()];
}

export function AnchoredEvidenceRecovery({
  owner,
}: {
  readonly owner: WorkbookAnchoredEvidenceOwner;
}) {
  const current = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const token = useRef(Symbol("anchored-evidence-recovery")).current;
  const selected = useWorkbookRecoverySource(
    "anchored-evidence",
    anchoredEvidenceRecoveryItems(current),
    { detach: () => owner.detach(token) },
  );
  const draft =
    current.draft && String(current.draft.id) === selected
      ? current.draft
      : null;
  const entries = current.entries.filter(
    (entry) =>
      entry.phase !== "rejected" &&
      entry.refresh !== "complete" &&
      String(entry.attempt.review.draft.id) === selected,
  );
  return (
    <WorkbookRecoveryDetail source="anchored-evidence" item={selected}>
      <section aria-label="Retained Evidence creation">
        {draft && current.attachment === token ? (
          <AnchoredEvidenceForm
            owner={owner}
            attachment={token}
            onSubmit={() => void owner.submit(token)}
            onReview={() => void owner.review()}
          />
        ) : draft ? (
          <div>
            <p>Evidence metadata is retained.</p>
            <Button
              type="button"
              tone="secondary"
              onClick={() => owner.resume(token)}
            >
              Resume Evidence draft
            </Button>
            <Button
              type="button"
              tone="secondary"
              disabled={owner.busy}
              onClick={() => owner.discard()}
            >
              Discard Evidence draft
            </Button>
          </div>
        ) : null}
        {entries.map((entry) => (
          <AnchoredEvidenceOutcome
            key={entry.attempt.clientTxnId}
            owner={owner}
            entry={entry}
            preparing={current.preparing}
          />
        ))}
      </section>
    </WorkbookRecoveryDetail>
  );
}
