import type { InspectorFeatureGroup } from "@cartulary/view-contracts";
import {
  useCallback,
  useContext,
  useEffect,
  useRef,
  useSyncExternalStore,
} from "react";
import { isAnchoredEvidenceCreateFeature } from "../../inspector/inspectorCapabilityResolver";
import type { InspectorRelatedRecordWorkflowState } from "../../inspector/inspectorRelatedRecordModel";
import type { WorkbookInspectorLiveRowBinding } from "../../inspector/workbookInspectorSubject";
import { AnchoredEvidenceContext } from "./AnchoredEvidenceContext";

const noSubscribe = () => () => {},
  noSnapshot = () => null;
export function useAnchoredEvidenceAttachment(
  subject: WorkbookInspectorLiveRowBinding | null,
  open = true,
) {
  const context = useContext(AnchoredEvidenceContext),
    token = useRef(Symbol("anchored-evidence-inspector")).current;
  const current = useRef({ context, subject });
  current.current = { context, subject };
  const state = useSyncExternalStore(
    context?.owner.subscribe ?? noSubscribe,
    context?.owner.getSnapshot ?? noSnapshot,
  );
  const sourceId = subject?.subject.recordId,
    sourceVersion = subject?.subject.rowVersion,
    sourceView = subject?.subject.viewSchemaId,
    sheet = JSON.stringify(context?.sheetRef);
  useEffect(() => {
    if (!context) return;
    const origin = context.owner.getSnapshot().draft?.origin;
    if (
      !open ||
      (origin &&
        (origin.subject.recordId !== sourceId ||
          origin.subject.viewSchemaId !== sourceView ||
          JSON.stringify(origin.sheetRef) !== sheet))
    )
      context.owner.detach(token);
    if (sourceId && sourceVersion)
      context.owner.observe(sourceId, sourceVersion);
  }, [context, open, sourceId, sourceVersion, sourceView, sheet, token]);
  useEffect(() => () => context?.owner.detach(token), [context?.owner, token]);
  const draft = state?.draft;
  const workflow: InspectorRelatedRecordWorkflowState | null =
    draft && state?.attachment === token
      ? {
          workflowId: token,
          subject: draft.origin.subject,
          draft: { ...draft.values },
          targetContract: draft.target,
          featureGroup: draft.origin.feature,
          error: null,
          phase: "editing",
        }
      : null;
  const begin = useCallback(
    (feature: InspectorFeatureGroup) => {
      if (!isAnchoredEvidenceCreateFeature(feature)) return false;
      const { context, subject } = current.current;
      if (context && subject)
        context.owner.begin(subject, feature, context.sheetRef, token);
      return true;
    },
    [token],
  );
  const detach = useCallback(
    () => current.current.context?.owner.detach(token),
    [token],
  );
  const notice = useCallback(
    () => current.current.context?.owner.getSnapshot().message ?? null,
    [],
  );
  return { workflow, begin, detach, notice };
}
