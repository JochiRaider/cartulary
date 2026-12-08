import {
  commLogViewSchemaId,
  notesViewSchemaId,
  requireViewContract,
  taskRequestsViewSchemaId,
} from "@cartulary/view-contracts";
import type { WorkbookAssessmentAuthoringOwner } from "../workbook/features/assessments/WorkbookAssessmentAuthoringOwner";
import {
  coordinationFeature,
  coordinationSourceViews,
} from "../workbook/features/coordination/coordinationCreateModel";
import { relatedCreationFlow } from "../workbook/inspector/inspectorCapabilityResolver";
import type { WorkbookInspectorLiveRowBinding } from "../workbook/inspector/workbookInspectorSubject";
import { timelineViewSchemaId } from "../workbook/models/workbookSurfaceRegistry";
import type { WorkbookMutationRuntime } from "../workbook/runtime/WorkbookMutationRuntime";
import type { LifecycleConformanceProbes } from "./lifecycleConformanceTestSupport";
import {
  errorEnvelope,
  fullWorkbookViewRow,
  successEnvelope,
  viewRowsEnvelopeForView,
} from "./workbookFixtureData";
import { publicWorkbookSchema } from "./workbookSchemaTestSupport";

const evidenceView = "cartulary.view.evidence.v1";
const noteAttachment = Symbol("lifecycle conformance Note form");
const coordinationAttachment = Symbol(
  "lifecycle conformance coordination form",
);
const contextualAttachment = Symbol("lifecycle conformance contextual form");

// Records distinct from the test's queued write and from other probes.
const associatedNoteId = "20000000-0000-4000-8000-000000000401";
const citedNoteId = "20000000-0000-4000-8000-000000000402";
const coordinationSourceId = "20000000-0000-4000-8000-000000000403";
const contextualSourceId = "20000000-0000-4000-8000-000000000404";

/** The inspector subject a create command starts from, as the inspector binds it. */
function liveSubject(
  recordId: string,
  viewSchemaId: string,
  label: string,
): WorkbookInspectorLiveRowBinding {
  return {
    cells: {},
    subject: {
      kind: "live",
      recordId,
      viewSchemaId,
      rowVersion: 1,
      label,
      surfaceLabel: requireViewContract(viewSchemaId).title,
    },
  };
}

function required<T>(value: T | null | undefined, what: string): T {
  if (value === null || value === undefined)
    throw new Error(`Lifecycle conformance needs ${what}.`);
  return value;
}

/** The association attempt the probe submitted, as the owner exposes it. */
function associationEntry(runtime: WorkbookMutationRuntime) {
  return runtime.noteAssociations
    .getSnapshot()
    .entries.find(
      (entry) =>
        entry.attempt.review.row.record_id === associatedNoteId &&
        entry.attempt.review.kind === "related_note",
    );
}

/**
 * The review revision an Assessments form attached at, as its controller
 * keeps it: a form whose review was revised detaches and must be resumed
 * before it submits.
 */
const assessmentAttachedReview = new WeakMap<
  WorkbookAssessmentAuthoringOwner,
  number
>();

/** Authoring owners that hold a draft in an inspector or inline form. */
export const authoringLifecycleProbes: LifecycleConformanceProbes = {
  ordinaryCreate: {
    seed: ({ runtime }) => {
      runtime.ordinaryCreate.update(
        evidenceView,
        "evidence.title",
        "Retained ordinary draft",
      );
    },
    view: ({ runtime }) => {
      const schema = runtime.ordinaryCreate.getSnapshot().schemas[evidenceView];
      return {
        exposed: !!schema,
        value: schema?.values["evidence.title"],
        writable: runtime.ordinaryCreate.canAuthor(),
      };
    },
  },
  noteCreate: {
    seed: ({ runtime }) => {
      runtime.noteCreate.beginSheet(
        { kind: "view_schema", id: timelineViewSchemaId },
        noteAttachment,
      );
      runtime.noteCreate.update("note.title", "Retained Note draft");
    },
    view: ({ runtime }) => {
      const { draft, attachment, needsReview } =
        runtime.noteCreate.getSnapshot();
      return {
        exposed: !!draft,
        value: draft?.values,
        writable: runtime.noteCreate.canSubmit() && !needsReview,
        attachment,
      };
    },
  },
  // As the Note inspector's related-Note region does: submit an association
  // for the Note it shows. The write's outcome is lost (a server error), so
  // the owner retains an uncertain attempt that recovery offers to replay.
  noteAssociations: {
    seed: async ({ runtime, incidentId, route }) => {
      const owner = runtime.noteAssociations;
      const contract = requireViewContract(notesViewSchemaId);
      const row = fullWorkbookViewRow(contract, associatedNoteId, 1, {
        "note.title": "Associated Note",
      });
      route(({ url, method }) => {
        const path = new URL(url, "http://localhost").pathname;
        if (
          method === "GET" &&
          path.endsWith(`/view-schemas/${notesViewSchemaId}`)
        )
          return successEnvelope(publicWorkbookSchema(contract));
        if (
          method === "POST" &&
          path.endsWith(
            `/incidents/${incidentId}/views/${notesViewSchemaId}/query`,
          )
        )
          return viewRowsEnvelopeForView(
            notesViewSchemaId,
            { [notesViewSchemaId]: [row] },
            incidentId,
          );
        if (
          method === "POST" &&
          path.endsWith(`/records/${associatedNoteId}/note-associations`)
        )
          return errorEnvelope("internal_error", 500);
        return undefined;
      });
      await owner.submit({
        row,
        kind: "related_note",
        actions: [{ op: "add", counterpart_record_id: citedNoteId }],
        sheetRef: { kind: "view_schema", id: notesViewSchemaId },
        label: "Associated Note",
      });
      const entry = associationEntry(runtime);
      if (entry?.phase !== "uncertain" || entry.transportPending)
        throw new Error(
          `The association attempt settled ${entry?.phase ?? "nowhere"}${
            JSON.stringify(owner.getSnapshot().errors) ?? ""
          }.`,
        );
    },
    view: ({ runtime }) => {
      const owner = runtime.noteAssociations;
      const entry = associationEntry(runtime);
      return {
        exposed: !!entry,
        value: entry && {
          clientTxnId: entry.attempt.clientTxnId,
          request: entry.attempt.request,
          label: entry.attempt.review.label,
          sheetRef: entry.attempt.review.sheetRef,
          phase: entry.phase,
          receipt: entry.receipt,
          failure: entry.failure,
        },
        // The "Recover submission" command recovery offers for it.
        writable:
          !!entry &&
          owner.canReplay() &&
          !owner.getSnapshot().preparing.includes(associatedNoteId) &&
          !entry.transportPending,
      };
    },
  },
  // As the inspector's coordination command does: begin a Communication log
  // from a source row, then fill a field.
  coordinationCreate: {
    seed: ({ runtime }) => {
      const owner = runtime.coordinationCreate;
      const view = required(
        coordinationSourceViews(commLogViewSchemaId)[0],
        "a Communication log source surface",
      );
      const feature = required(
        coordinationFeature(view, commLogViewSchemaId),
        "a Communication log command",
      );
      if (
        !owner.begin(
          liveSubject(coordinationSourceId, view, "Coordination source"),
          feature,
          { kind: "view_schema", id: view },
          coordinationAttachment,
        )
      )
        throw new Error("The coordination draft did not open.");
      owner.update("comm_log.summary", "Retained coordination summary");
      if (
        owner.getSnapshot().draft?.values["comm_log.summary"] !==
        "Retained coordination summary"
      )
        throw new Error("The coordination draft did not take the edit.");
    },
    view: ({ runtime }) => {
      const owner = runtime.coordinationCreate;
      const { draft, attachment, needsReview } = owner.getSnapshot();
      return {
        exposed: !!draft,
        value: draft?.values,
        writable: owner.canSubmit() && !needsReview,
        attachment,
      };
    },
  },
  // As the Timeline inspector's related-Task command does: begin the
  // contextual draft from the row, then fill its title.
  contextualCreate: {
    seed: ({ runtime }) => {
      const owner = runtime.contextualCreate;
      const feature = required(
        requireViewContract(
          timelineViewSchemaId,
        ).inspectorConfig.featureGroups.find(
          (group) =>
            relatedCreationFlow(group) === "contextual" &&
            group.routeBinding.targetViewSchemaId === taskRequestsViewSchemaId,
        ),
        "the Timeline related-Task command",
      );
      if (
        !owner.begin(
          liveSubject(
            contextualSourceId,
            timelineViewSchemaId,
            "Contextual source",
          ),
          feature,
          { kind: "view_schema", id: timelineViewSchemaId },
          contextualAttachment,
        )
      )
        throw new Error("The contextual draft did not open.");
      owner.update("task.title", "Retained contextual Task");
      if (
        owner.getSnapshot().draft?.values["task.title"] !==
        "Retained contextual Task"
      )
        throw new Error("The contextual draft did not take the edit.");
    },
    view: ({ runtime }) => {
      const owner = runtime.contextualCreate;
      const { draft, attachment, needsReview } = owner.getSnapshot();
      return {
        exposed: !!draft,
        value: draft?.values,
        writable: owner.canSubmit() && !needsReview,
        attachment,
      };
    },
  },
  // As the Assessments inspector does: open a standalone draft, attaching the
  // form at the current review, then write its rationale.
  assessmentAuthoring: {
    seed: ({ runtime }) => {
      const owner = runtime.assessmentAuthoring;
      if (!owner.openStandalone())
        throw new Error("The assessment draft did not open.");
      assessmentAttachedReview.set(owner, owner.getSnapshot().reviewRevision);
      owner.updateDraft((draft) => ({
        ...draft,
        rationale: "Retained assessment rationale",
      }));
      if (
        owner.getSnapshot().draft?.values.rationale !==
        "Retained assessment rationale"
      )
        throw new Error("The assessment draft did not take the edit.");
    },
    view: ({ runtime }) => {
      const owner = runtime.assessmentAuthoring;
      const { draft, reviewRevision } = owner.getSnapshot();
      return {
        exposed: !!draft,
        value: draft?.values,
        writable:
          owner.canSubmit() &&
          assessmentAttachedReview.get(owner) === reviewRevision,
      };
    },
  },
};
