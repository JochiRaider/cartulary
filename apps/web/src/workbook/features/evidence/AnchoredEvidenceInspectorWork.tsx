import { useEffect, useRef, useSyncExternalStore } from "react";
import { Button } from "../../../shared/controls/controls";
import { AnchoredEvidenceForm } from "./AnchoredEvidenceForm";
import { AnchoredEvidenceOutcome } from "./AnchoredEvidenceOutcome";
import type { WorkbookAnchoredEvidenceOwner } from "./WorkbookAnchoredEvidenceOwner";

/** Local attachment to the existing owner; global recovery retains its own navigation. */
export function AnchoredEvidenceInspectorWork({
  owner,
  recordId,
}: {
  readonly owner: WorkbookAnchoredEvidenceOwner;
  readonly recordId: string;
}) {
  const state = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const token = useRef(Symbol("anchored-evidence-local-recovery")).current;
  useEffect(() => () => owner.detach(token), [owner, token]);
  if (!state.authority) return null;
  const draft =
    state.draft?.origin.subject.recordId === recordId ? state.draft : null;
  return (
    <>
      {draft && (state.attachment === null || state.attachment === token) ? (
        <div
          tabIndex={-1}
          data-evidence-work-id={`anchored-evidence-draft:${owner.incidentId}:${draft.id}`}
        >
          {state.attachment === null ? (
            <>
              <p>Evidence metadata started from this record is retained.</p>
              <Button tone="secondary" onClick={() => owner.resume(token)}>
                Resume Evidence draft
              </Button>
              <Button
                tone="secondary"
                disabled={owner.busy}
                onClick={() => owner.discard()}
              >
                Discard Evidence draft
              </Button>
            </>
          ) : (
            <AnchoredEvidenceForm
              owner={owner}
              attachment={token}
              onSubmit={() => void owner.submit(token)}
              onReview={() => void owner.review()}
            />
          )}
        </div>
      ) : null}
      {state.entries
        .filter(
          (entry) =>
            entry.phase !== "rejected" &&
            entry.attempt.review.draft.origin.subject.recordId === recordId,
        )
        .map((entry) => (
          <AnchoredEvidenceOutcome
            key={entry.attempt.clientTxnId}
            owner={owner}
            entry={entry}
            preparing={state.preparing}
          />
        ))}
    </>
  );
}
