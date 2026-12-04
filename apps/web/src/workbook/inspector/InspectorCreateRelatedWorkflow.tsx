import { useContext, useSyncExternalStore } from "react";
import { ContextualCreateContext } from "../features/coordination/ContextualCreateContext";
import { ContextualCreateForm } from "../features/coordination/ContextualCreateForm";
import { CoordinationCreateContext } from "../features/coordination/CoordinationCreateContext";
import { CoordinationCreateForm } from "../features/coordination/CoordinationCreateForm";
import { AnchoredEvidenceContext } from "../features/evidence/AnchoredEvidenceContext";
import { AnchoredEvidenceForm } from "../features/evidence/AnchoredEvidenceForm";
import { NoteCreateContext } from "../features/notes/NoteCreateContext";
import { NoteCreateForm } from "../features/notes/NoteCreateForm";
import { relatedCreationFlow } from "./inspectorCapabilityResolver";
import type { InspectorRelatedRecordWorkflowState } from "./inspectorRelatedRecordModel";

export function InspectorCreateRelatedWorkflow({
  state,
}: {
  readonly state: InspectorRelatedRecordWorkflowState;
}) {
  const note = useContext(NoteCreateContext);
  const coordination = useContext(CoordinationCreateContext);
  const context = useContext(ContextualCreateContext);
  const evidence = useContext(AnchoredEvidenceContext);
  const flow = relatedCreationFlow(state.featureGroup);
  if (flow === "coordination")
    return coordination ? (
      <CoordinationCreateForm
        owner={coordination.owner}
        attachment={state.workflowId}
        onSubmit={() => void coordination.owner.submit(state.workflowId)}
      />
    ) : null;
  if (flow === "note")
    return note ? (
      <NoteCreateForm
        owner={note.owner}
        attachment={state.workflowId}
        onSubmit={() => void note.owner.submit(state.workflowId)}
      />
    ) : null;
  if (flow === "anchored_evidence")
    return evidence ? (
      <AnchoredEvidenceForm
        owner={evidence.owner}
        attachment={state.workflowId}
        onSubmit={() => void evidence.owner.submit(state.workflowId)}
        onReview={() => void evidence.owner.review()}
      />
    ) : null;
  if (flow === "contextual")
    return context ? (
      <RetainedContextualForm
        owner={context.owner}
        attachment={state.workflowId}
      />
    ) : null;
  return null;
}

function RetainedContextualForm({
  owner,
  attachment,
}: {
  readonly owner: NonNullable<
    React.ContextType<typeof ContextualCreateContext>
  >["owner"];
  readonly attachment: symbol;
}) {
  useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  return (
    <ContextualCreateForm
      owner={owner}
      attachment={attachment}
      disabled={owner.busy}
      onSubmit={() => void owner.submit(attachment)}
    />
  );
}
