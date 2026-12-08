import { buildHTTPOperationPath } from "@cartulary/protocol-ts/http";
import {
  evidenceViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { anchoredEvidenceFeature } from "../workbook/features/evidence/anchoredEvidenceModel";
import {
  type PartyReview,
  partyCreateDraft,
  partyPairs,
  partyViewId,
} from "../workbook/features/parties/partyLinkModel";
import type {
  LifecycleConformanceContext,
  LifecycleConformanceProbes,
  LifecycleConformanceRequest,
} from "./lifecycleConformanceTestSupport";
import {
  errorEnvelope,
  fullWorkbookViewRow,
  timelineRow,
  timelineRowsEnvelope,
  viewRowsEnvelopeForView,
} from "./workbookFixtureData";

const evidenceRecordId = "50000000-0000-4000-8000-000000000101";
const timelineRecordId = "50000000-0000-4000-8000-000000000102";
const anchorRecordId = "50000000-0000-4000-8000-000000000103";
const partySourceId = "50000000-0000-4000-8000-000000000104";
const evidenceFilename = "retained-evidence-attachment.txt";
const timelineFilename = "retained-timeline-attachment.txt";
const timelineFileKey = `timeline-file:${timelineRecordId}`;
const anchoredAttachment = Symbol("lifecycle conformance anchored Evidence");
const partyPair = partyPairs[0];
const partyPresentation = "lifecycle-conformance-party-sheet";
const partyName = "Retained Party name";

function stagedFile(name: string) {
  return new File([`Retained bytes for ${name}`], name, {
    type: "text/plain",
  });
}

function requestPath({ url }: LifecycleConformanceRequest) {
  return new URL(url, "http://lifecycle.invalid").pathname;
}

function queryPath(incidentId: string, viewSchemaId: string) {
  return buildHTTPOperationPath("queryWorkbookView", {
    incident_id: incidentId,
    view_schema_id: viewSchemaId,
  });
}

/** The server never answers the upload preparation: its outcome is unknown. */
function unansweredSlot(request: LifecycleConformanceRequest, file: string) {
  return request.method === "POST" &&
    requestPath(request) === buildHTTPOperationPath("createObjectBlobSlot") &&
    (request.body as { filename_hint?: unknown } | null)?.filename_hint === file
    ? errorEnvelope("internal_error", 500)
    : undefined;
}

function evidenceEntry({ runtime }: LifecycleConformanceContext) {
  return runtime.evidenceAttachments
    .getSnapshot()
    .find((entry) => entry.recordId === evidenceRecordId);
}

function timelineFileEntry({ runtime }: LifecycleConformanceContext) {
  return runtime.timelineFiles
    .getSnapshot()
    .find((entry) => entry.key === timelineFileKey);
}

function partyCreation({ runtime }: LifecycleConformanceContext) {
  return runtime.partyLinks
    .getSnapshot()
    .creations.find(
      (entry) => entry.attempt.review.presentation === partyPresentation,
    );
}

/** Evidence, Timeline file and Party link owners. */
export const evidenceLifecycleProbes: LifecycleConformanceProbes = {
  evidenceAttachments: {
    // A staged file whose upload preparation went unanswered: Resume
    // recovers the same request.
    seed: async (context) => {
      const { runtime, route } = context;
      route((request) => unansweredSlot(request, evidenceFilename));
      const refused = runtime.evidenceAttachments.begin(
        fullWorkbookViewRow(
          requireViewContract(evidenceViewSchemaId),
          evidenceRecordId,
          3,
          { "evidence.title": "Retained Evidence record" },
        ),
        [stagedFile(evidenceFilename)],
      );
      if (refused) throw new Error(refused);
      await context.settle(
        () => evidenceEntry(context)?.busy === false,
        "The staged Evidence file",
      );
    },
    view: (context) => {
      const entry = evidenceEntry(context);
      return {
        exposed: !!entry,
        value: entry && { recordId: entry.recordId, filename: entry.filename },
        // Resume completes the attachment only once no review is pending.
        writable: !!entry && entry.canResume && !entry.needsReview,
      };
    },
  },
  timelineFiles: {
    // A file staged for a Timeline row whose upload preparation went
    // unanswered: Resume recovers the same request.
    seed: async (context) => {
      const { runtime, route, incidentId } = context;
      let seeding = true;
      route((request) =>
        seeding &&
        request.method === "POST" &&
        requestPath(request) === queryPath(incidentId, timelineViewSchemaId)
          ? timelineRowsEnvelope(
              [
                timelineRow({
                  recordId: timelineRecordId,
                  rowVersion: 4,
                  captureState: "rough",
                  rawActivityText: "Retained Timeline row",
                }),
              ],
              incidentId,
            )
          : unansweredSlot(request, timelineFilename),
      );
      try {
        const refused = runtime.timelineFiles.begin(
          {
            key: timelineFileKey,
            label: "Retained Timeline row",
            recordId: timelineRecordId,
            rowVersion: 4,
          },
          [stagedFile(timelineFilename)],
        );
        if (refused) throw new Error(refused);
        await context.settle(
          () => timelineFileEntry(context)?.busy === false,
          "The staged Timeline file",
        );
      } finally {
        seeding = false;
      }
    },
    view: (context) => {
      const entry = timelineFileEntry(context);
      return {
        exposed: !!entry,
        value: entry && {
          key: entry.key,
          recordId: entry.recordId,
          filename: entry.filename,
          sourceLabel: entry.sourceLabel,
        },
        // Resume completes the Timeline link only once no review is pending.
        writable: !!entry && entry.canResume && !entry.needsReview,
      };
    },
  },
  anchoredEvidence: {
    seed: ({ runtime }) => {
      const feature = anchoredEvidenceFeature(timelineViewSchemaId);
      if (!feature) throw new Error("Timeline declares no anchored Evidence.");
      const opened = runtime.anchoredEvidence.begin(
        {
          subject: {
            kind: "live",
            recordId: anchorRecordId,
            rowVersion: 5,
            viewSchemaId: timelineViewSchemaId,
            label: "Retained anchor row",
            surfaceLabel: requireViewContract(timelineViewSchemaId).title,
          },
          cells: {},
        },
        feature,
        { kind: "view_schema", id: timelineViewSchemaId },
        anchoredAttachment,
      );
      if (!opened) throw new Error("The anchored Evidence form did not open.");
      runtime.anchoredEvidence.update(
        "evidence.title",
        "Retained anchored Evidence draft",
      );
    },
    view: ({ runtime }) => {
      const snapshot = runtime.anchoredEvidence.getSnapshot();
      const { draft, attachment } = snapshot;
      return {
        exposed: !!draft,
        value: draft && {
          values: draft.values,
          anchor: draft.anchor?.recordId ?? null,
        },
        writable: runtime.anchoredEvidence.canSubmit() && !snapshot.needsReview,
        attachment,
      };
    },
  },
  partyLinks: {
    // A Party creation whose outcome went unanswered: Replay sends the
    // retained request again.
    seed: async (context) => {
      const { runtime, route, incidentId } = context;
      const source = fullWorkbookViewRow(
        requireViewContract(partyPair.viewSchemaId),
        partySourceId,
        6,
        {
          [partyPair.textFieldKey]: "Retained collector wording",
          [partyPair.refFieldKey]: null,
        },
      );
      let seeding = true;
      route((request) => {
        if (!seeding || request.method !== "POST") return undefined;
        const path = requestPath(request);
        if (path === queryPath(incidentId, partyPair.viewSchemaId))
          return viewRowsEnvelopeForView(
            partyPair.viewSchemaId,
            { [partyPair.viewSchemaId]: [source] },
            incidentId,
          );
        return path ===
          buildHTTPOperationPath("createViewRow", {
            incident_id: incidentId,
            view_schema_id: partyViewId,
          }) && JSON.stringify(request.body).includes(partyName)
          ? errorEnvelope("internal_error", 500)
          : undefined;
      });
      try {
        const authority = runtime.partyLinks.getSnapshot().authority;
        if (!authority) throw new Error("Party links expose no authority.");
        runtime.partyLinks.setPresentation(partyPresentation);
        const review: PartyReview = {
          authority,
          pair: partyPair,
          source,
          sheetRef: { kind: "view_schema", id: partyPair.viewSchemaId },
          sourceLabel: "Retained Party source",
          presentation: partyPresentation,
        };
        await runtime.partyLinks.create(review, {
          ...partyCreateDraft("Retained collector wording"),
          "party.display_name": partyName,
          "party.party_kind": "team",
        });
        const phase = partyCreation(context)?.phase;
        if (phase !== "uncertain")
          throw new Error(`The Party creation settled as ${phase}.`);
      } finally {
        seeding = false;
      }
    },
    view: (context) => {
      const creation = partyCreation(context);
      return {
        exposed: !!creation,
        value: creation && {
          source: creation.attempt.review.source.record_id,
          pair: creation.attempt.review.pair.key,
          draft: creation.attempt.draft,
        },
        writable:
          creation?.phase === "uncertain" &&
          context.runtime.partyLinks.canSubmit(),
      };
    },
  },
};
