import {
  genericEditSubmitTestId,
  timelineScalarEditorTestId,
} from "@cartulary/ui-contracts";
import { requireViewContract } from "@cartulary/view-contracts";
import { useId, useMemo, useState, useSyncExternalStore } from "react";
import type { SheetRef } from "../../../shared/sheetRef";
import { inspectorDetailsUpdateFeature } from "../../inspector/inspectorCapabilityResolver";
import { WorkbookInspectorActionButton as Button } from "../../inspector/presentation/WorkbookInspectorActions";
import { WorkbookInspectorPublicError } from "../../inspector/presentation/WorkbookInspectorFeedback";
import { ownerInspectorDisabledReason } from "../../inspector/presentation/workbookInspectorPresentationModel";
import { useWorkbookInspectorEditDraft } from "../../inspector/useWorkbookInspectorEditDraft";
import { useWorkbookInspectorFieldFeedback } from "../../inspector/useWorkbookInspectorFieldFeedback";
import { WorkbookExplicitPatchRecovery } from "../../inspector/WorkbookExplicitPatchRecovery";
import { WorkbookInspectorDetails } from "../../inspector/WorkbookInspectorDetails";
import { WorkbookInspectorDraftFeedback } from "../../inspector/WorkbookInspectorDraftFeedback";
import type { WorkbookInspectorDraftStore } from "../../inspector/WorkbookInspectorDraftStore";
import { WorkbookInspectorEditControl } from "../../inspector/WorkbookInspectorEditControl";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import type { WorkbookPendingMutationAccepted } from "../../ports/WorkbookPendingMutationPort";
import type { WorkbookExplicitPatchOwner } from "../../runtime/WorkbookExplicitPatchOwner";
import {
  normalizeTimelineFullRow,
  type WorkbookRow,
} from "../models/timelineRowModel";

const contract = requireViewContract(timelineViewSchemaId);
// Ordinary submission is the `details.update` binding; without it Details
// stays readable and offers no editor (Core 03 REQ-03-320).
const editableFields =
  inspectorDetailsUpdateFeature(contract.inspectorConfig) === null
    ? []
    : contract.fields.filter(
        (field) => field.patchWritable && field.writeKind === "direct_value",
      );

export type TimelineInspectorDetailsOwner = {
  readonly patches: WorkbookExplicitPatchOwner;
  readonly drafts: WorkbookInspectorDraftStore;
  readonly sheetRef: SheetRef;
  readonly presentation: string;
  readonly accepted: (
    rowKey: string,
    mutation: Pick<WorkbookPendingMutationAccepted, "row" | "viewSchemaId">,
  ) => unknown;
};

/** Timeline supplies normalization and source-row effects to the retained PATCH owner. */
export function TimelineInspectorDetails({
  row,
  owner,
  collectionDestinations,
}: {
  readonly row: WorkbookRow;
  readonly owner: TimelineInspectorDetailsOwner;
  readonly collectionDestinations?:
    | Readonly<Record<string, (() => void) | undefined>>
    | undefined;
}) {
  const [fieldKey, setFieldKey] = useState("");
  const readPatchState = useMemo(() => {
    let previous:
      | {
          authority: ReturnType<typeof owner.patches.getSnapshot>["authority"];
          latest: ReturnType<typeof owner.patches.latestRow>;
          blocked: boolean;
        }
      | undefined;
    return () => {
      const authority = owner.patches.getSnapshot().authority;
      const latest = row.recordId
        ? owner.patches.latestRow(row.recordId)
        : null;
      const blocked = row.recordId
        ? owner.patches.blocksRecord(row.recordId)
        : false;
      if (
        previous?.authority === authority &&
        previous.latest === latest &&
        previous.blocked === blocked
      )
        return previous;
      previous = { authority, latest, blocked };
      return previous;
    };
  }, [owner.patches, row.recordId]);
  const patchState = useSyncExternalStore(
    owner.patches.subscribe,
    readPatchState,
  );
  const latest = patchState.latest;
  const saved =
    latest && latest.row_version > (row.rawRow?.row_version ?? 0)
      ? latest
      : row.rawRow;
  const field =
    editableFields.find((candidate) => candidate.fieldKey === fieldKey) ?? null;
  const edit = useWorkbookInspectorEditDraft({
    store: owner.drafts,
    retainedSelection: {
      fields: editableFields,
      select: (identity) => setFieldKey(identity.fieldKey),
    },
    row: saved,
    field,
    viewSchemaId: timelineViewSchemaId,
    presentation: owner.presentation,
    active: !!saved,
  });
  const feedback = useWorkbookInspectorFieldFeedback(edit);
  const feedbackId = useId();
  if (!saved || !patchState.authority || !owner.drafts.canRead()) return null;
  const blocked = patchState.blocked;
  const canSubmit = edit.canSubmit && !blocked;
  const submit = async () => {
    if (
      !field ||
      !edit.canSubmit ||
      owner.patches.blocksRecord(saved.record_id)
    )
      return;
    // Timeline visible text preserves source bytes, whitespace and empty text.
    // Its owner contract intentionally differs from normalized ordinary titles.
    const change = { field_key: field.fieldKey, value: edit.value };
    const captured = edit.capture(),
      failure = feedback.capture();
    feedback.clear();
    const accept = (mutation: WorkbookPendingMutationAccepted | null) => {
      if (!mutation) return;
      const normalized = normalizeTimelineFullRow(
        mutation.row,
        "Timeline inspector accepted row",
      );
      owner.accepted(row.key, {
        row: normalized,
        viewSchemaId: timelineViewSchemaId,
      });
    };
    const result = await owner.patches.submit(
      {
        viewSchemaId: timelineViewSchemaId,
        baseline: edit.baseline ?? saved,
        changes: [change],
        purpose: "timeline-inspector-scalar",
        sheetRef: owner.sheetRef,
        surfaceLabel: "Timeline",
        presentationIdentity: captured.attachment,
        ...(captured.draft
          ? { authoringRevision: captured.draft.revision }
          : {}),
      },
      [
        {
          prepare: async () => {
            if (!edit.isCurrent(captured))
              throw new Error(
                "The inspector changed before dispatch. Resume the original field to submit it.",
              );
          },
          acknowledged: (entry) => {
            edit.complete(captured);
            accept(entry.receipt);
          },
          conflictResolved: (entry, _kind, resolvedRow) => {
            edit.complete(captured);
            if (resolvedRow) {
              owner.accepted(row.key, {
                row: normalizeTimelineFullRow(
                  resolvedRow,
                  "Timeline inspector conflict resolution",
                ),
                viewSchemaId: timelineViewSchemaId,
              });
            } else accept(entry.receipt);
          },
        },
      ],
    );
    if (result?.failure) failure(result.failure);
    else if (!result && edit.isCurrent(captured))
      feedback.rejectLocal(
        "This change cannot be submitted while an earlier operation needs recovery.",
        false,
      );
  };
  return (
    <WorkbookInspectorDetails
      contract={contract}
      row={saved}
      editableFields={editableFields}
      activeField={fieldKey}
      activeAction={edit.identity.action}
      attachmentId={edit.attachment}
      controlRef={edit.controlRef}
      onEdit={setFieldKey}
      onDetach={() => setFieldKey("")}
      onSubmit={() => void submit()}
      canSubmit={canSubmit}
      disabledReason={
        owner.drafts.canAuthor()
          ? null
          : ownerInspectorDisabledReason(
              "timeline",
              "authoring_unavailable",
              "Current access permits reading only.",
            )
      }
      retainedWork={edit.retainedWork}
      collectionDestinations={collectionDestinations}
      editor={{
        content: field ? (
          <WorkbookInspectorEditControl
            edit={edit}
            field={field}
            collectionMode="add"
            ariaLabel={field.label}
            invalid={feedback.message !== null}
            describedBy={feedback.message ? feedbackId : undefined}
            testId={timelineScalarEditorTestId({
              fieldKey,
              recordId: saved.record_id,
              surface: "inspector",
            })}
          />
        ) : null,
        actions: field ? (
          <Button
            tone="primary"
            data-testid={genericEditSubmitTestId(timelineViewSchemaId)}
            disabled={!canSubmit}
            onClick={() => void submit()}
          >
            Update
          </Button>
        ) : null,
        feedback: (
          <>
            {feedback.message ? (
              <p role="alert" id={feedbackId}>
                {feedback.message}
              </p>
            ) : null}
            {feedback.actionError ? (
              <WorkbookInspectorPublicError error={feedback.actionError} />
            ) : null}
            <WorkbookExplicitPatchRecovery
              owner={owner.patches}
              viewSchemaId={timelineViewSchemaId}
              recordId={saved.record_id}
              fieldKey={fieldKey}
            />
          </>
        ),
        retainedDraft: (
          <WorkbookInspectorDraftFeedback
            edit={edit}
            contract={contract}
            row={saved}
          />
        ),
      }}
    />
  );
}
