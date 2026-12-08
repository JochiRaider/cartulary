import { requireViewContract } from "@cartulary/view-contracts";
import {
  decisionViewId,
  reviewedDecision,
} from "../workbook/features/coordination/decisionSupersessionModel";
import { buildMergePlan } from "../workbook/models/entityMergePlan";
import { timelineViewSchemaId } from "../workbook/models/workbookSurfaceRegistry";
import { decisionRow } from "./decisionSupersessionTestSupport";
import { mergeEntityRow } from "./entityMergeTestSupport";
import type {
  LifecycleConformanceContext,
  LifecycleConformanceProbes,
  LifecycleConformanceRoute,
} from "./lifecycleConformanceTestSupport";
import {
  errorEnvelope,
  fullWorkbookViewRow,
  successEnvelope,
} from "./workbookFixtureData";
import { historyDiffFixture } from "./workbookHistoryTestSupport";

// Records of their own, apart from the test's queued Timeline write.
const patchRecordId = "40000000-0000-4000-8000-000000000101";
const decisionTargetId = "40000000-0000-4000-8000-000000000201";
const decisionReplacementId = "40000000-0000-4000-8000-000000000202";
const historyRecordId = "40000000-0000-4000-8000-000000000301";
const batchRecordId = "40000000-0000-4000-8000-000000000401";
const mergeSurvivorId = "40000000-0000-4000-8000-000000000501";
const mergeLoserId = "40000000-0000-4000-8000-000000000502";
const commLogViewId = "cartulary.view.comm_log.v1";
const patchField = "comm_log.summary";
const json = { "Content-Type": "application/json" };

type Runtime = LifecycleConformanceContext["runtime"];
/** The server fails the write without saying whether it committed. */
function unknownOutcome(
  method: string,
  path: string,
): LifecycleConformanceRoute {
  return (request) =>
    request.method === method && request.url.endsWith(path)
      ? errorEnvelope("internal_error", 500)
      : undefined;
}

/** A retained write that can be replayed exactly: outcome unknown, nothing in flight. */
function replayable(entry: {
  readonly phase: string;
  readonly transportPending: boolean;
}) {
  return entry.phase === "uncertain" && !entry.transportPending;
}

function explicitPatchEntry(runtime: Runtime) {
  return runtime.explicitPatches
    .getSnapshot()
    .entries.find((entry) => entry.intent.baseline.record_id === patchRecordId);
}

function mergeEntry(runtime: Runtime) {
  return runtime.entityMerge
    .getSnapshot()
    .entries.find(
      (entry) => entry.attempt.review.survivor.recordId === mergeSurvivorId,
    );
}

function supersessionEntry(runtime: Runtime) {
  return runtime.decisionSupersession
    .getSnapshot()
    .entries.find(
      (entry) => entry.attempt.review.target.recordId === decisionTargetId,
    );
}

function historyEntry(runtime: Runtime) {
  return runtime.history
    .getSnapshot()
    .find((entry) => entry.attempt.subject.recordId === historyRecordId);
}

function batchEntry(runtime: Runtime) {
  return runtime.batches
    .getSnapshot()
    .entries.find((entry) => entry.plan.recordIds.includes(batchRecordId));
}

/** Record-level owners: explicit patches, entity merge, decision supersession, record history and batches. */
export const recordLifecycleProbes: LifecycleConformanceProbes = {
  // An inspector edit whose PATCH outcome is unknown: the owner retains the
  // exact request for "Retry original change", attached to its inspector field.
  explicitPatches: {
    seed: async ({ runtime, incidentId, route, settleWork }) => {
      const row = fullWorkbookViewRow(
        requireViewContract(commLogViewId),
        patchRecordId,
        3,
        { [patchField]: "Original summary" },
      );
      // The owner's source read finds the record through the public view.
      route(({ url, method }) =>
        method === "POST" && url.includes(`/views/${commLogViewId}/query`)
          ? successEnvelope({
              incident_id: incidentId,
              view_schema_id: commLogViewId,
              rows: [
                {
                  record_id: row.record_id,
                  row_version: row.row_version,
                  cells: row.cells,
                  group_values: row.group_values,
                },
              ],
            })
          : undefined,
      );
      route(unknownOutcome("PATCH", `/records/${patchRecordId}`));
      runtime.explicitPatches.attachInspectorResult(
        "lifecycle-conformance-inspector",
        commLogViewId,
        patchRecordId,
        patchField,
      );
      const result = await settleWork(
        runtime.explicitPatches.submit({
          viewSchemaId: commLogViewId,
          baseline: row,
          changes: [{ field_key: patchField, value: "Retained summary" }],
          purpose: "generic-patch",
          sheetRef: { kind: "view_schema", id: commLogViewId },
          surfaceLabel: "Communications Log",
        }),
        "The explicit patch",
      );
      if (result?.phase !== "uncertain")
        throw new Error(
          `The explicit patch ended ${result?.phase ?? "unadmitted"}.`,
        );
    },
    view: ({ runtime }) => {
      const entry = explicitPatchEntry(runtime);
      return {
        exposed: !!entry,
        value: entry,
        // "Retry original change".
        writable:
          entry?.phase === "uncertain" && runtime.explicitPatches.canSubmit(),
        attachment: entry
          ? runtime.explicitPatches.resultIsAttached(entry)
          : undefined,
      };
    },
  },
  // A reviewed Host merge whose outcome is unknown: the owner retains the
  // exact attempt for "Replay exact merge request". Its presentation binding
  // has no public reader, so the probe reports no attachment.
  entityMerge: {
    seed: async ({ runtime, route, settle, settleWork }) => {
      route(unknownOutcome("POST", `/records/${mergeSurvivorId}/merge`));
      const owner = runtime.entityMerge;
      const survivor = mergeEntityRow(mergeSurvivorId, 7);
      const loser = mergeEntityRow(mergeLoserId, 2);
      const { authority, generation } = owner.getSnapshot();
      if (!authority) throw new Error("The merge owner has no authority.");
      const record = (row: typeof survivor) => ({
        recordId: row.recordId,
        label: row.label,
        baseRowVersion: row.rowVersion,
      });
      const attempt = owner.admit(
        {
          survivor: record(survivor),
          loser: record(loser),
          entityType: survivor.entityType,
          authority,
          authorityGeneration: generation,
          originSurface: "cartulary.view.hosts.v1",
          presentationGeneration: 0,
          lifecycleKey: "lifecycle-conformance-merge",
          reason: "Merge duplicate entity",
          plan: buildMergePlan(survivor, loser),
        },
        {
          isCurrent: () => true,
          matchesReview: () => true,
          acknowledged: () => undefined,
          reconcile: async () => undefined,
        },
      );
      if (!attempt) throw new Error("The merge was not admitted.");
      await settleWork(owner.execute(attempt), "The merge");
      await settle(() => {
        const entry = mergeEntry(runtime);
        return !!entry && replayable(entry);
      }, "The uncertain merge");
    },
    view: ({ runtime }) => {
      const entry = mergeEntry(runtime);
      return {
        exposed: !!entry,
        value: entry,
        // "Replay exact merge request".
        writable:
          !!entry && replayable(entry) && runtime.entityMerge.canSubmit(),
      };
    },
  },
  // A reviewed Decision supersession whose outcome is unknown, reviewed from
  // candidates the owner read: the owner retains the exact attempt for
  // "Replay exact supersession request". Its presentation binding has no
  // public reader, so the probe reports no attachment.
  decisionSupersession: {
    seed: async ({ runtime, incidentId, route, settle, settleWork }) => {
      const contract = requireViewContract(decisionViewId);
      const row = (id: string, status: string, version: number) => {
        const { cells } = decisionRow(id, status, version);
        const full = fullWorkbookViewRow(
          contract,
          id,
          version,
          Object.fromEntries(
            Object.entries(cells).map(([key, cell]) => [key, cell.value]),
          ),
        );
        return {
          record_id: full.record_id,
          row_version: full.row_version,
          cells: full.cells,
          ...(full.group_values ? { group_values: full.group_values } : {}),
        };
      };
      route(({ url, method }) =>
        method === "POST" && url.includes(`/views/${decisionViewId}/query`)
          ? successEnvelope({
              incident_id: incidentId,
              view_schema_id: decisionViewId,
              rows: [
                row(decisionTargetId, "approved", 4),
                row(decisionReplacementId, "approved", 6),
              ],
            })
          : undefined,
      );
      route(unknownOutcome("POST", `/records/${decisionTargetId}/supersede`));
      const owner = runtime.decisionSupersession;
      // The editor's candidate read accepts each row into the owner.
      const page = await settleWork(
        owner.page(null, new AbortController().signal),
        "The Decision candidates",
      );
      if (page.kind !== "accepted")
        throw new Error("The Decision candidates were not read.");
      for (const candidate of page.value.rows) owner.acceptRow(candidate);
      const target = owner.latestRow(decisionTargetId);
      const replacement = owner.latestRow(decisionReplacementId);
      const { authority, generation } = owner.getSnapshot();
      if (!target || !replacement || !authority)
        throw new Error("The reviewed Decisions are unavailable.");
      const attempt = owner.admit(
        {
          target: reviewedDecision(target, incidentId),
          replacement: reviewedDecision(replacement, incidentId),
          reason: "Later evidence",
          authority: Object.freeze({ ...authority }),
          authorityGeneration: generation,
          originSurface: decisionViewId,
          lifecycleKey: "lifecycle-conformance-supersession",
        },
        {
          isCurrent: () => true,
          matchesReview: () => true,
          reconcile: async () => undefined,
        },
      );
      if (!attempt) throw new Error("The supersession was not admitted.");
      await settleWork(owner.execute(attempt), "The supersession");
      await settle(() => {
        const entry = supersessionEntry(runtime);
        return !!entry && replayable(entry);
      }, "The uncertain supersession");
    },
    view: ({ runtime }) => {
      const entry = supersessionEntry(runtime);
      return {
        exposed: !!entry,
        value: entry,
        // "Replay exact supersession request".
        writable:
          !!entry &&
          replayable(entry) &&
          runtime.decisionSupersession.canSubmit(),
      };
    },
  },
  // A soft delete from record History whose outcome is unknown, with the
  // analyst's "Review current history" comparison open on it. Its presentation
  // binding has no public reader, so the probe reports no attachment.
  history: {
    seed: async ({ runtime, incidentId, route, settle, settleWork }) => {
      const diff = historyDiffFixture("Updated text");
      const page = {
        record_id: historyRecordId,
        incident_id: incidentId,
        row_version: 4,
        deleted: false,
        representation_generation: "cartulary.history.1",
        items: [
          {
            actor_user_id: "40000000-0000-4000-8000-000000000303",
            committed_at: "2026-09-21T00:00:00Z",
            history_item_ref: "hitem_lifecycle_conformance",
            operation: "patch",
            change_set_id: "40000000-0000-4000-8000-000000000302",
            reversible: false,
            available_rollback_actions: [],
            diff_summary: {
              ...diff,
              units: diff.units.map((unit) => ({
                ...unit,
                record_ids: [historyRecordId],
              })),
            },
          },
        ],
      };
      route(({ url, method }) =>
        method === "GET" && url.includes(`/records/${historyRecordId}/history`)
          ? new Response(
              JSON.stringify({
                data: page,
                meta: {
                  request_id: "history",
                  paging: { limit: 100, has_more: false, next_cursor: null },
                },
              }),
              { status: 200, headers: json },
            )
          : undefined,
      );
      route(unknownOutcome("DELETE", `/records/${historyRecordId}`));
      const history = runtime.history;
      const opened = await settleWork(
        history.load(historyRecordId),
        "The History read",
      );
      if (opened.kind !== "accepted") throw new Error("History was not read.");
      const attempt = history.admit(
        {
          subject: {
            kind: "live",
            recordId: historyRecordId,
            rowVersion: 4,
            label: "Retained row",
            surfaceLabel: "Timeline",
            viewSchemaId: timelineViewSchemaId,
          },
          pending: {
            kind: "destructive",
            operation: "delete",
            recordId: historyRecordId,
            rowVersion: 4,
          },
        },
        {
          isCurrent: () => true,
          coordinate: (recordId, signal) =>
            runtime.coordinateHistory(recordId, signal),
          acknowledged: () => undefined,
          reconcile: async () => undefined,
        },
      );
      if (!attempt) throw new Error("The History delete was not admitted.");
      await settleWork(history.execute(attempt), "The History delete");
      await settle(() => {
        const entry = historyEntry(runtime);
        return !!entry && replayable(entry);
      }, "The uncertain History delete");
      await settleWork(history.review(attempt.id), "The History review");
      if (!historyEntry(runtime)?.currentHistory)
        throw new Error("The History review has no comparison.");
    },
    view: ({ runtime }) => {
      const entry = historyEntry(runtime);
      return {
        exposed: !!entry,
        value: entry && {
          attempt: entry.attempt,
          phase: entry.phase,
          failure: entry.failure,
          receipt: entry.receipt,
          comparison: entry.currentHistory,
        },
        // "Replay exact action".
        writable:
          !!entry &&
          replayable(entry) &&
          runtime.history.permitted(entry.attempt.operation),
      };
    },
  },
  // A Timeline fill-down batch whose outcome is unknown: the owner retains the
  // captured batch for retry.
  batches: {
    seed: async ({ runtime, route, settle }) => {
      route(({ method, body }) =>
        method === "POST" &&
        typeof body === "object" &&
        body !== null &&
        "targets" in body &&
        Array.isArray(body.targets) &&
        body.targets.some(
          (target: { record_id?: unknown }) =>
            target.record_id === batchRecordId,
        )
          ? errorEnvelope("internal_error", 500)
          : undefined,
      );
      const id = runtime.batches.admit(
        {
          operation: "applyWorkbookBulkMutation",
          request: {
            kind: "fill_down_v1",
            field_key: "timeline.activity_synopsis_text",
            value: "Retained fill",
            targets: [{ record_id: batchRecordId, base_row_version: 2 }],
            view_schema_id: timelineViewSchemaId,
          },
          recordIds: [batchRecordId],
        },
        { delivery: {} },
      );
      if (!id) throw new Error("The batch was not admitted.");
      await settle(() => {
        const entry = batchEntry(runtime);
        return !!entry && replayable(entry);
      }, "The uncertain batch");
    },
    view: ({ runtime }) => {
      const entry = batchEntry(runtime);
      return {
        exposed: !!entry,
        value: entry,
        // Retry of the uncertain batch.
        writable: !!entry && replayable(entry) && runtime.batches.canWrite(),
      };
    },
  },
};
