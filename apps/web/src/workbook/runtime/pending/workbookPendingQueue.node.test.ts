import { describe, expect, it } from "vitest";
import { classifyWorkbookOperationFailure } from "../../adapters/workbookOperationErrorPolicy";
import { workbookPendingMutationFailureResult } from "../workbookPendingMutationSettlement";
import {
  cellWriteAwaitsAnalyst,
  createWorkbookPendingQueueModel,
  deriveWorkbookSaveState,
  type PendingQueueAdmissionResult,
  type PendingReplayOperationClass,
  type PendingReplayPresentationHint,
  type PendingReplaySource,
  type PendingReplayUnitInput,
  type PendingReplayUnitState,
  pendingCellWriteKey,
  pendingReplayCapacity,
  rejectedCellWrite,
  resubmitsRejectedValue,
  sameFieldConflictQueueKey,
  workbookSaveStateConflictAnchorIdentity,
} from "./workbookPendingQueue";

const incidentId = "incident-mutation-lifecycle";
const clientInstanceId = "client-instance-mutation-lifecycle";
const viewSchemaId = "cartulary.view.timeline.v2";

function createQueue() {
  return createWorkbookPendingQueueModel({ incidentId, clientInstanceId });
}

it("preserves autosave FIFO and prevents coalescing across explicit batch boundaries", () => {
  const queue = createQueue();
  const first = expectAccepted(
    queue.admit(
      patchUnit({
        clientTxnId: "before",
        recordId: "row",
        order: 1,
        value: "before",
      }),
    ),
  );
  queue.sealPending();
  const later = expectAccepted(
    queue.admit(
      patchUnit({
        clientTxnId: "after",
        recordId: "row",
        order: 2,
        value: "after",
      }),
    ),
  );
  expect(later.id).not.toBe(first.id);
  expect(queue.snapshot().units).toHaveLength(2);
  const status = queue.statusFacts();
  const recovery = queue.pendingUnitFacts();
  expect(queue.statusFacts()).toBe(status);
  expect(queue.pendingUnitFacts()).toBe(recovery);
  queue.setDispatchGuard(() => false);
  expect(queue.statusFacts()).toBe(status);
  expect(queue.peekNextQueued()).toBeNull();
  expect(queue.markDispatched(first.id)).toBeNull();
  queue.setDispatchGuard((unit) => unit.id === first.id);
  expect(queue.peekNextQueued()?.unit.id).toBe(first.id);
  expect(queue.markDispatched(later.id)).toBeNull();
  queue.markDispatched(first.id);
  expect(queue.statusFacts()).not.toBe(status);
  expect(queue.pendingUnitFacts()).not.toBe(recovery);
  expect(status.queuedCount).toBe(2);
  expect(recovery[0]?.status).toBe("queued");
});

it("retires verified unchanged work only at an authorized never-dispatched FIFO head", () => {
  const queue = createQueue();
  const first = expectAccepted(
    queue.admit(patchUnit({ clientTxnId: "first", recordId: "a", order: 1 })),
  );
  const later = expectAccepted(
    queue.admit(patchUnit({ clientTxnId: "later", recordId: "b", order: 2 })),
  );
  expect(queue.settleUnchanged(later.id)).toBeNull();
  queue.setDispatchGuard(() => false);
  expect(queue.settleUnchanged(first.id)).toBeNull();
  queue.setDispatchGuard(() => true);
  queue.pauseForAuthRecovery();
  expect(queue.settleUnchanged(first.id)).toBeNull();
  queue.resumeAfterAuthRecovery();
  expect(queue.settleUnchanged(first.id)?.id).toBe(first.id);
  expect(queue.snapshot().units.map((unit) => unit.id)).toEqual([later.id]);
  queue.markDispatched(later.id);
  expect(queue.settleUnchanged(later.id)).toBeNull();
  queue.settleDispatched({
    ok: false,
    status: 503,
    error: {
      code: "retryable",
      message: "Uncertain",
      retryable: true,
      details: {},
    },
  });
  expect(queue.wasDispatched(later.id)).toBe(true);
  expect(queue.settleUnchanged(later.id)).toBeNull();
});

function expectAccepted(
  result: PendingQueueAdmissionResult,
): PendingReplayUnitState {
  expect(result.accepted).toBe(true);
  if (!result.accepted) {
    throw new Error(`expected accepted admission, got ${result.status}`);
  }
  return result.unit;
}

it("prepares only first dispatch and never prepares an uncertain replay", () => {
  const queue = createQueue();
  const unit = expectAccepted(
    queue.admit(
      patchUnit({
        clientTxnId: "captured",
        recordId: "row",
        order: 1,
        value: "A",
      }),
    ),
  );
  let preparations = 0;
  const prepare = () => ++preparations + 6;
  const first = queue.markDispatched(unit.id, prepare);
  expect(first?.identity).toMatchObject({ base_row_version: 7 });
  expect(first?.unit.mutationSignature).toBe(unit.mutationSignature);
  expect(
    queue.admit(
      patchUnit({
        clientTxnId: "duplicate",
        recordId: "row",
        order: 2,
        value: "A",
      }),
    ).status,
  ).toBe("duplicate");
  queue.settleDispatched({
    ok: false,
    status: 0,
    error: { code: "transport_failure", message: "Uncertain", retryable: true },
  });
  expect(queue.markDispatched(unit.id, prepare)?.identity).toEqual(
    first?.identity,
  );
  expect(preparations).toBe(1);
  queue.settleDispatched({
    ok: false,
    status: 409,
    error: { code: "client_txn_conflict", message: "Definitive rejection" },
  });
  expect(queue.retryHaltedWithNewClientTxnId(unit.id, "fresh").recovered).toBe(
    true,
  );
  expect(queue.markDispatched(unit.id, prepare)?.identity).toMatchObject({
    base_row_version: 8,
    client_txn_id: "fresh",
  });
  expect(preparations).toBe(2);
});

function createUnit(options: {
  readonly clientTxnId: string;
  readonly rowKey: string;
  readonly order: number;
  readonly source?: PendingReplaySource;
  readonly payloadIntent?: Record<string, unknown>;
  readonly operationClass?: PendingReplayOperationClass;
  readonly presentationHint?: PendingReplayPresentationHint;
}): PendingReplayUnitInput {
  const payloadIntent = options.payloadIntent ?? {
    client_txn_id: options.clientTxnId,
    "timeline.activity_synopsis_text": `${options.rowKey} summary`,
  };
  const unit: PendingReplayUnitInput = {
    id: `unit-${options.clientTxnId}`,
    kind: "create",
    source: options.source ?? "autosave",
    incidentId,
    clientInstanceId,
    viewSchemaId,
    rowKey: options.rowKey,
    recordId: null,
    payloadIntent,
    clientTxnId: options.clientTxnId,
    coalesceKey: `draft:${options.rowKey}`,
    enqueueOrder: options.order,
  };
  if (options.operationClass !== undefined) {
    unit.operationClass = options.operationClass;
  }
  if (options.presentationHint !== undefined) {
    unit.presentationHint = options.presentationHint;
  }
  return unit;
}

function patchUnit(options: {
  readonly clientTxnId: string;
  readonly recordId: string;
  readonly rowKey?: string;
  readonly order: number;
  readonly source?: PendingReplaySource;
  readonly baseRowVersion?: number;
  readonly fieldKey?: string;
  readonly value?: unknown;
  readonly actionPayload?: unknown;
  readonly operationClass?: PendingReplayOperationClass;
  readonly presentationHint?: PendingReplayPresentationHint;
}): PendingReplayUnitInput {
  const fieldKey = options.fieldKey ?? "timeline.activity_synopsis_text";
  const change =
    options.actionPayload === undefined
      ? { field_key: fieldKey, value: options.value ?? options.clientTxnId }
      : { field_key: fieldKey, action_payload: options.actionPayload };
  const unit: PendingReplayUnitInput = {
    id: `unit-${options.clientTxnId}`,
    kind: "patch",
    source: options.source ?? "autosave",
    incidentId,
    clientInstanceId,
    viewSchemaId,
    rowKey: options.rowKey ?? `row-${options.recordId}`,
    recordId: options.recordId,
    payloadIntent: {
      view_schema_id: viewSchemaId,
      base_row_version: options.baseRowVersion ?? 1,
      client_txn_id: options.clientTxnId,
      changes: [change],
    },
    clientTxnId: options.clientTxnId,
    coalesceKey: `record:${options.recordId}`,
    enqueueOrder: options.order,
  };
  if (options.operationClass !== undefined) {
    unit.operationClass = options.operationClass;
  }
  if (options.presentationHint !== undefined) {
    unit.presentationHint = options.presentationHint;
  }
  return unit;
}

function sameFieldConflictError(options: {
  readonly conflictToken: string;
  readonly recordId: string;
  readonly fieldKey: string;
  readonly baseRowVersion?: number;
  readonly currentRowVersion?: number;
}) {
  return {
    code: "same_field_conflict" as const,
    message: "Public same-field conflict",
    conflict: {
      conflict_token: options.conflictToken,
      record_id: options.recordId,
      field_key: options.fieldKey,
      conflict_resolution_class: "text_compare_merge" as const,
      base_row_version: options.baseRowVersion ?? 1,
      current_row_version: options.currentRowVersion ?? 2,
      client_value: "local draft",
      server_value: "server value",
      server_updated_by: "user-server",
      server_updated_at: "2026-06-02T00:00:00Z",
      base_value: "base value",
    },
  };
}

const allowedPrimarySaveStateLabels = ["Conflict", "Saved", "Syncing"];
const forbiddenPrimarySaveStateLabels = [
  "Failed",
  "Pending",
  "Queued",
  "Replay halted",
  "Retrying",
];

function expectCorePrimaryLabel(label: string) {
  expect(allowedPrimarySaveStateLabels).toContain(label);
  expect(forbiddenPrimarySaveStateLabels).not.toContain(label);
}

describe("pending queue unit model", () => {
  it("keeps closure and authentication independent across repeated transitions", () => {
    for (const pauseBeforeClosure of [false, true]) {
      const queue = createQueue();
      const unit = expectAccepted(
        queue.admit(
          patchUnit({ clientTxnId: "retained", recordId: "a", order: 1 }),
        ),
      );
      if (pauseBeforeClosure) queue.pauseForAuthRecovery();
      queue.pauseForIncidentClosure();
      queue.pauseForIncidentClosure();
      queue.resumeAfterIncidentReopen();
      queue.resumeAfterIncidentReopen();
      if (!pauseBeforeClosure) queue.pauseForAuthRecovery();
      expect(queue.snapshot().authPaused).toBe(true);
      expect(queue.dispatchNext()).toBeNull();
      queue.resumeAfterAuthRecovery();
      expect(queue.snapshot().authPaused).toBe(false);
      expect(queue.snapshot().halted?.unit_id).toBe(unit.id);
      expect(queue.dispatchNext()).toBeNull();

      // A new closure cancels the previous reopen, even after its last unit is discarded.
      queue.pauseForIncidentClosure();
      expect(queue.discardHaltedUnit(unit.id).recovered).toBe(true);
      const stillClosed = expectAccepted(
        queue.admit(
          patchUnit({ clientTxnId: "still-closed", recordId: "b", order: 2 }),
        ),
      );
      queue.resumeAfterAuthRecovery();
      expect(queue.dispatchNext()).toBeNull();
      expect(queue.snapshot().halted?.unit_id).toBe(stillClosed.id);
      expect(queue.discardHaltedUnit(stillClosed.id).recovered).toBe(true);
      queue.resumeAfterIncidentReopen();
      queue.pauseForAuthRecovery();
      const fresh = expectAccepted(
        queue.admit(
          patchUnit({ clientTxnId: "fresh", recordId: "c", order: 3 }),
        ),
      );
      expect(queue.dispatchNext()).toBeNull();
      queue.resumeAfterAuthRecovery();
      expect(queue.dispatchNext()?.unit.id).toBe(fresh.id);
    }
  });

  it("retains closure blocking through late success and failure settlement", () => {
    const results = [
      { ok: true, row: { record_id: "a", row_version: 2 } },
      {
        ok: false,
        status: 0,
        error: {
          code: "transport_failure",
          message: "Uncertain",
          retryable: true,
        },
      },
      {
        ok: false,
        status: 422,
        error: { code: "validation", message: "Rejected" },
      },
      {
        ok: false,
        status: 401,
        error: { code: "authentication_required", message: "Reauthenticate" },
      },
    ] as const;
    for (const result of results) {
      for (const reopenBeforeSettlement of [false, true]) {
        for (const hasSuccessor of [false, true]) {
          const queue = createQueue();
          const first = expectAccepted(
            queue.admit(
              patchUnit({ clientTxnId: "first", recordId: "a", order: 1 }),
            ),
          );
          queue.dispatchNext();
          const successor = hasSuccessor
            ? expectAccepted(
                queue.admit(
                  patchUnit({ clientTxnId: "later", recordId: "b", order: 2 }),
                ),
              )
            : null;
          queue.pauseForIncidentClosure();
          if (reopenBeforeSettlement) queue.resumeAfterIncidentReopen();
          const settlement = queue.settleDispatched(result);
          expect(settlement.outcome).not.toBe("no_dispatched_unit");
          const remaining = [
            ...(result.ok ? [] : [first]),
            ...(successor ? [successor] : []),
          ];
          expect(queue.snapshot().units.map((unit) => unit.id)).toEqual(
            remaining.map((unit) => unit.id),
          );
          expect(queue.snapshot().inFlightCount).toBe(0);
          if (queue.snapshot().authPaused) queue.resumeAfterAuthRecovery();
          for (const unit of remaining) {
            expect(queue.dispatchNext()).toBeNull();
            expect(queue.snapshot().halted?.unit_id).toBe(unit.id);
            expect(queue.discardHaltedUnit(unit.id).recovered).toBe(true);
          }
          if (!reopenBeforeSettlement) queue.resumeAfterIncidentReopen();
          expect(queue.snapshot().halted).toBeNull();
          expect(queue.snapshot().primarySaveStateInput).toBe("Saved");
          const fresh = expectAccepted(
            queue.admit(
              patchUnit({ clientTxnId: "fresh", recordId: "c", order: 3 }),
            ),
          );
          expect(queue.dispatchNext()?.unit.id).toBe(fresh.id);
        }
      }
    }
  });

  it("transfers late closure conflicts without stranding removed replay units", () => {
    for (const reopenBeforeSettlement of [false, true]) {
      for (const hasSuccessor of [false, true]) {
        const queue = createQueue();
        const first = expectAccepted(
          queue.admit(
            patchUnit({ clientTxnId: "first", recordId: "a", order: 1 }),
          ),
        );
        queue.dispatchNext();
        const successor = hasSuccessor
          ? expectAccepted(
              queue.admit(
                patchUnit({ clientTxnId: "later", recordId: "b", order: 2 }),
              ),
            )
          : null;
        queue.pauseForIncidentClosure();
        if (reopenBeforeSettlement) queue.resumeAfterIncidentReopen();
        const settlement = queue.settleDispatched({
          ok: false,
          status: 409,
          error: sameFieldConflictError({
            conflictToken: "conflict",
            recordId: "a",
            fieldKey: "timeline.activity_synopsis_text",
          }),
        });
        expect(settlement.outcome).toBe("same_field_conflict");
        expect(queue.snapshot().units.map((unit) => unit.id)).toEqual(
          successor ? [successor.id] : [],
        );
        expect(queue.snapshot().halted?.unit_id ?? null).toBe(
          successor?.id ?? null,
        );
        expect(queue.snapshot().primarySaveStateInput).toBe("Conflict");
        expect(queue.dispatchNext()).toBeNull();
        queue.clearSameFieldConflict("a:timeline.activity_synopsis_text");
        expect(queue.snapshot().sameFieldConflicts).toEqual([]);
        expect(queue.snapshot().halted?.unit_id).not.toBe(first.id);
        if (successor) {
          expect(queue.dispatchNext()).toBeNull();
          expect(queue.discardHaltedUnit(successor.id).recovered).toBe(true);
        }
        if (!reopenBeforeSettlement) queue.resumeAfterIncidentReopen();
        expect(queue.snapshot().primarySaveStateInput).toBe("Saved");
        const fresh = expectAccepted(
          queue.admit(
            patchUnit({ clientTxnId: "fresh", recordId: "c", order: 3 }),
          ),
        );
        expect(queue.dispatchNext()?.unit.id).toBe(fresh.id);
      }
    }
  });

  it("retires pending replay irreversibly across late outcomes", () => {
    for (const dispatched of [false, true]) {
      const queue = createQueue();
      const first = expectAccepted(
        queue.admit(
          patchUnit({ clientTxnId: "first", recordId: "a", order: 1 }),
        ),
      );
      if (dispatched) queue.dispatchNext();
      queue.admit(patchUnit({ clientTxnId: "later", recordId: "b", order: 2 }));
      expect(queue.retire()).toMatchObject({
        units: [],
        authPaused: true,
        halted: null,
        overflow: null,
        sameFieldConflicts: [],
      });
      queue.pauseForIncidentClosure();
      queue.resumeAfterIncidentReopen();
      queue.pauseForAuthRecovery();
      queue.resumeAfterAuthRecovery();
      expect(
        queue.settleDispatched({
          ok: true,
          row: { record_id: "a", row_version: 2 },
        }).outcome,
      ).toBe("no_dispatched_unit");
      expect(
        queue.settleDispatched({
          ok: false,
          status: 0,
          error: {
            code: "transport_failure",
            message: "Late failure",
            retryable: true,
          },
        }).outcome,
      ).toBe("no_dispatched_unit");
      expect(
        queue.admit(
          patchUnit({ clientTxnId: "fresh", recordId: "c", order: 3 }),
        ),
      ).toMatchObject({ accepted: false, refusedReason: "runtime_retired" });
      expect(queue.markDispatched(first.id)).toBeNull();
      expect(queue.dispatchNext()).toBeNull();
      expect(queue.retire().units).toEqual([]);
    }
  });

  it("keeps pending queues isolated by incident and client instance scope", () => {
    const queue = createQueue();
    const otherClientQueue = createWorkbookPendingQueueModel({
      incidentId,
      clientInstanceId: "client-instance-other",
    });

    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-scope-a",
          recordId: "record-scope-a",
          order: 1,
        }),
      ),
    );
    expectAccepted(
      otherClientQueue.admit({
        ...patchUnit({
          clientTxnId: "txn-scope-b",
          recordId: "record-scope-b",
          order: 1,
        }),
        clientInstanceId: "client-instance-other",
      }),
    );

    expect(queue.snapshot().queuedCount).toBe(1);
    expect(otherClientQueue.snapshot().queuedCount).toBe(1);
    expect(queue.dispatchNext()?.unit.clientTxnId).toBe("txn-scope-a");
    expect(otherClientQueue.dispatchNext()?.unit.clientTxnId).toBe(
      "txn-scope-b",
    );

    const foreignIncidentAdmission = queue.admit({
      ...patchUnit({
        clientTxnId: "txn-foreign-incident",
        recordId: "record-foreign-incident",
        order: 2,
      }),
      incidentId: "incident-other",
    });
    expect(foreignIncidentAdmission.accepted).toBe(false);
    expect(foreignIncidentAdmission.status).toBe("refused");
    if (foreignIncidentAdmission.status !== "refused") {
      throw new Error("expected scope mismatch refusal");
    }
    expect(foreignIncidentAdmission.refusedReason).toBe("scope_mismatch");
    // Only the full queue keeps a refused value for its cell.
    expect(
      [...queue.cellWriteFacts().values()].filter(
        (fact) => fact.state === "refused",
      ),
    ).toEqual([]);
  });

  it("admits row-create, row-patch, and paste-derived replay units with semantic mutation identity", () => {
    const queue = createQueue();

    const createAdmission = expectAccepted(
      queue.admit(
        createUnit({
          clientTxnId: "txn-create",
          rowKey: "draft-1",
          order: 1,
        }),
      ),
    );
    const patchAdmission = expectAccepted(
      queue.admit({
        ...patchUnit({
          clientTxnId: "txn-patch",
          recordId: "record-1",
          order: 2,
          baseRowVersion: 7,
          fieldKey: "timeline.activity_synopsis_text",
          value: "patched summary",
        }),
        payloadIntent: {
          view_schema_id: viewSchemaId,
          base_row_version: 7,
          client_txn_id: "txn-patch",
          changes: [
            {
              field_key: "timeline.activity_synopsis_text",
              value: "patched summary",
            },
            { field_key: "timeline.capture_state", value: "rough" },
          ],
        },
      }),
    );
    const pasteCreationAdmission = expectAccepted(
      queue.admit(
        createUnit({
          clientTxnId: "txn-paste-create",
          rowKey: "paste-draft-1",
          order: 3,
          source: "paste",
        }),
      ),
    );
    const pastePatchAdmission = expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-paste-patch",
          recordId: "record-2",
          order: 4,
          source: "paste",
          baseRowVersion: 4,
        }),
      ),
    );

    expect(createAdmission.identity).toEqual({
      kind: "create",
      route_scope: {
        incident_id: incidentId,
        view_schema_id: viewSchemaId,
      },
      client_txn_id: "txn-create",
    });
    expect(patchAdmission.identity).toMatchObject({
      kind: "patch",
      route_scope: {
        record_id: "record-1",
      },
      record_id: "record-1",
      client_txn_id: "txn-patch",
      view_schema_id: viewSchemaId,
      base_row_version: 7,
    });
    expect(
      patchAdmission.identity.kind === "patch"
        ? patchAdmission.identity.changes.map((change) => change.field_key)
        : [],
    ).toEqual(["timeline.activity_synopsis_text", "timeline.capture_state"]);
    expect(pasteCreationAdmission.source).toBe("paste");
    expect(pasteCreationAdmission.identity.kind).toBe("create");
    expect(pastePatchAdmission.source).toBe("paste");
    expect(pastePatchAdmission.identity.kind).toBe("patch");
    const snapshot = queue.snapshot();
    expect(snapshot.units.map((unit) => unit.clientTxnId)).toEqual([
      "txn-create",
      "txn-patch",
      "txn-paste-create",
      "txn-paste-patch",
    ]);
    expect(JSON.stringify(snapshot.units)).not.toContain('"method"');
    expect(JSON.stringify(snapshot.units)).not.toContain('"path"');
    expect(createAdmission.payloadIntent).not.toHaveProperty("client_txn_id");
    expect(patchAdmission.payloadIntent).not.toHaveProperty("client_txn_id");
    expect(patchAdmission.payloadIntent).not.toHaveProperty("view_schema_id");
  });

  it("preserves FIFO replay order and refuses the 65th non-coalescible unit without eviction", () => {
    const apiQueue = createQueue();
    expectAccepted(
      apiQueue.admit(
        patchUnit({
          clientTxnId: "txn-api-1",
          recordId: "record-api-1",
          order: 1,
        }),
      ),
    );
    expectAccepted(
      apiQueue.admit(
        patchUnit({
          clientTxnId: "txn-api-2",
          recordId: "record-api-2",
          order: 2,
        }),
      ),
    );
    const peeked = apiQueue.peekNextQueued();
    expect(peeked?.unit.clientTxnId).toBe("txn-api-1");
    expect(apiQueue.snapshot().inFlightCount).toBe(0);
    expect(apiQueue.markDispatched("unit-txn-api-2")).toBeNull();
    const marked = apiQueue.markDispatched(peeked?.unit.id ?? "");
    expect(marked?.unit.clientTxnId).toBe("txn-api-1");
    expect(
      apiQueue.snapshot().units.map((unit) => [unit.clientTxnId, unit.status]),
    ).toEqual([
      ["txn-api-1", "in_flight"],
      ["txn-api-2", "queued"],
    ]);
    expect(apiQueue.peekNextQueued()).toBeNull();
    apiQueue.settleDispatched({
      ok: true,
      row: { record_id: "record-api-1", row_version: 2 },
    });
    expect(apiQueue.peekNextQueued()?.unit.clientTxnId).toBe("txn-api-2");

    const materializationRetryQueue = createQueue();
    expectAccepted(
      materializationRetryQueue.admit(
        patchUnit({
          clientTxnId: "txn-materialize",
          recordId: "record-materialize",
          order: 1,
        }),
      ),
    );
    const materializationPeek = materializationRetryQueue.peekNextQueued();
    expect(materializationPeek?.unit.clientTxnId).toBe("txn-materialize");
    expect(materializationRetryQueue.snapshot().inFlightCount).toBe(0);
    expect(materializationRetryQueue.peekNextQueued()?.unit.clientTxnId).toBe(
      "txn-materialize",
    );

    const queue = createQueue();
    const admittedTxnIds: string[] = [];

    for (let index = 1; index <= pendingReplayCapacity; index += 1) {
      const txnId = `txn-${String(index).padStart(2, "0")}`;
      const admission = queue.admit(
        patchUnit({
          clientTxnId: txnId,
          recordId: `record-${index}`,
          order: index,
        }),
      );
      expectAccepted(admission);
      admittedTxnIds.push(txnId);
    }

    const overflow = queue.admit(
      patchUnit({
        clientTxnId: "txn-65",
        recordId: "record-65",
        order: 65,
        value: "visible overflow value",
      }),
    );
    expect(overflow.accepted).toBe(false);
    expect(overflow.status).toBe("refused");
    if (overflow.status !== "refused") {
      throw new Error("expected overflow refusal");
    }
    expect(overflow.refusedReason).toBe("capacity");
    expect(overflow.primarySaveStateInput).toBe("Conflict");
    expect(overflow.snapshot.overflow).toEqual({
      message: "Too many edits are waiting. This edit is not saved yet.",
      refused_unit_id: "unit-txn-65",
      view_schema_id: viewSchemaId,
    });
    const refusedCell = {
      viewSchemaId,
      recordId: "record-65",
      fieldKey: "timeline.activity_synopsis_text",
    };
    const fact = (cell = refusedCell) =>
      queue
        .cellWriteFacts()
        .get(
          pendingCellWriteKey(cell.viewSchemaId, cell.recordId, cell.fieldKey),
        );
    // The cell keeps the value nothing will send, and says why.
    const refusedFact = {
      ...refusedCell,
      unitId: "unit-txn-65",
      state: "refused",
      message: "Too many edits are waiting. This edit is not saved yet.",
      submitted: { value: "visible overflow value" },
    };
    expect(fact()).toEqual(refusedFact);
    expect(cellWriteAwaitsAnalyst(queue.cellWriteFacts(), refusedCell)).toBe(
      true,
    );
    // A write may carry a value the queue already holds for another cell of
    // its row. That one is waiting; only the new value was refused.
    const heldCell = { ...refusedCell, recordId: "record-1" };
    const newCell = { ...heldCell, fieldKey: "timeline.source_text" };
    const wider = patchUnit({
      clientTxnId: "txn-wider",
      recordId: "record-1",
      order: 66,
    });
    expect(
      queue.admit({
        ...wider,
        payloadIntent: {
          ...wider.payloadIntent,
          changes: [
            { field_key: heldCell.fieldKey, value: "txn-01" },
            { field_key: newCell.fieldKey, value: "new" },
          ],
        },
      }).status,
    ).toBe("refused");
    expect(fact(heldCell)?.state).toBe("pending");
    expect(cellWriteAwaitsAnalyst(queue.cellWriteFacts(), heldCell)).toBe(
      false,
    );
    expect(fact(newCell)?.state).toBe("refused");
    expect(queue.discardRefusedWrite(newCell)).toBe(true);
    expect(fact(newCell)).toBeUndefined();
    expect(queue.snapshot().units.map((unit) => unit.clientTxnId)).toEqual(
      admittedTxnIds,
    );

    const replayedTxnIds: string[] = [];
    for (let index = 1; index <= pendingReplayCapacity; index += 1) {
      const dispatch = queue.dispatchNext();
      expect(dispatch).not.toBeNull();
      if (dispatch === null) {
        throw new Error("expected replay dispatch");
      }
      replayedTxnIds.push(dispatch.unit.clientTxnId);
      queue.settleDispatched({
        ok: true,
        row: {
          record_id: dispatch.unit.recordId ?? "created-record",
          row_version: index + 1,
        },
      });
    }
    expect(replayedTxnIds).toEqual(admittedTxnIds);
    expect(queue.snapshot().units).toHaveLength(0);

    // Room in the queue sends nothing by itself: the refused value stays on
    // its cell until the cell's next edit is taken, or until its discard.
    expect(fact()).toEqual(refusedFact);
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-66",
          recordId: "record-65",
          order: 67,
          value: "second try",
        }),
      ),
    );
    expect(fact()).toMatchObject({
      state: "pending",
      submitted: { value: "second try" },
    });
    expect(queue.discardRefusedWrite(refusedCell)).toBe(false);
  });

  it("coalesces only same-draft creates and contiguous same-record patches", () => {
    const pendingCreate = createQueue();
    expectAccepted(
      pendingCreate.admit(
        createUnit({ clientTxnId: "first", rowKey: "draft", order: 1 }),
      ),
    );
    expect(
      pendingCreate.admit(
        createUnit({ clientTxnId: "duplicate", rowKey: "draft", order: 2 }),
      ),
    ).toMatchObject({
      status: "duplicate",
      unit: { id: "unit-first", clientTxnId: "first" },
    });
    pendingCreate.dispatchNext();
    const followOn = expectAccepted(
      pendingCreate.admit(
        createUnit({
          clientTxnId: "continued",
          rowKey: "draft",
          order: 2,
          payloadIntent: {
            "timeline.activity_synopsis_text": "continued text",
          },
        }),
      ),
    );
    const other = expectAccepted(
      pendingCreate.admit(
        createUnit({ clientTxnId: "unrelated", rowKey: "other", order: 3 }),
      ),
    );
    const patch = {
      view_schema_id: viewSchemaId,
      changes: [
        {
          field_key: "timeline.activity_synopsis_text",
          value: "continued text",
        },
      ],
    };
    pendingCreate.settleDispatched({
      ok: true,
      row: { record_id: "created", row_version: 1 },
      followOnCreatePatches: { [followOn.id]: patch, [other.id]: patch },
    });
    expect(
      pendingCreate
        .snapshot()
        .units.map((unit) => [unit.id, unit.kind, unit.recordId]),
    ).toEqual([
      [followOn.id, "patch", "created"],
      [other.id, "create", null],
    ]);
    expect(pendingCreate.snapshot().units[0]?.identity).toMatchObject({
      kind: "patch",
      route_scope: { record_id: "created" },
      changes: patch.changes,
    });
    pendingCreate.dispatchNext();
    expect(
      pendingCreate.admit(
        patchUnit({
          clientTxnId: "tab-after-create",
          recordId: "created",
          rowKey: "created",
          value: "continued text",
          order: 4,
          baseRowVersion: 2,
        }),
      ),
    ).toMatchObject({ status: "duplicate", unit: { id: followOn.id } });

    const revertedCapture = createQueue();
    expectAccepted(
      revertedCapture.admit(
        createUnit({ clientTxnId: "initial", rowKey: "draft", order: 1 }),
      ),
    );
    revertedCapture.dispatchNext();
    const continuedCapture = expectAccepted(
      revertedCapture.admit(
        createUnit({
          clientTxnId: "different",
          rowKey: "draft",
          order: 2,
          payloadIntent: { "timeline.activity_synopsis_text": "different" },
        }),
      ),
    );
    expect(
      revertedCapture.admit(
        createUnit({ clientTxnId: "reverted", rowKey: "draft", order: 3 }),
      ),
    ).toMatchObject({ status: "coalesced", unit: { id: continuedCapture.id } });
    expect(
      revertedCapture.settleDispatched({
        ok: true,
        row: { record_id: "created", row_version: 1 },
        followOnCreatePatches: { [continuedCapture.id]: null },
      }),
    ).toMatchObject({
      outcome: "success",
      acknowledgedFollowOnUnits: [{ id: continuedCapture.id }],
      snapshot: { units: [] },
    });
    const createQueueModel = createQueue();
    const createFirst = expectAccepted(
      createQueueModel.admit(
        createUnit({
          clientTxnId: "txn-create-1",
          rowKey: "draft-a",
          order: 1,
          payloadIntent: {
            client_txn_id: "txn-create-1",
            "timeline.activity_synopsis_text": "first draft",
            "timeline.evidence": {
              kind: "collection_actions_v1",
              actions: [{ op: "add_record_ref", linked_record_id: "e1" }],
            },
          },
        }),
      ),
    );
    expect(createFirst.clientTxnId).toBe("txn-create-1");
    const createSecond = createQueueModel.admit(
      createUnit({
        clientTxnId: "txn-create-2",
        rowKey: "draft-a",
        order: 2,
        payloadIntent: {
          client_txn_id: "txn-create-2",
          "timeline.activity_synopsis_text": "second draft",
          "timeline.evidence": {
            kind: "collection_actions_v1",
            actions: [{ op: "add_record_ref", linked_record_id: "e2" }],
          },
        },
      }),
    );
    expect(createSecond.status).toBe("coalesced");
    const coalescedCreate = createQueueModel.snapshot().units[0];
    expect(coalescedCreate?.payloadIntent).toEqual({
      "timeline.evidence": {
        kind: "collection_actions_v1",
        actions: [
          { op: "add_record_ref", linked_record_id: "e1" },
          { op: "add_record_ref", linked_record_id: "e2" },
        ],
      },
      "timeline.activity_synopsis_text": "second draft",
    });

    const patchQueueModel = createQueue();
    expectAccepted(
      patchQueueModel.admit(
        patchUnit({
          clientTxnId: "txn-action-1",
          recordId: "record-a",
          order: 1,
          fieldKey: "timeline.evidence",
          actionPayload: {
            kind: "collection_actions_v1",
            actions: [{ op: "add_record_ref", linked_record_id: "e1" }],
          },
        }),
      ),
    );
    const patchSecond = patchQueueModel.admit(
      patchUnit({
        clientTxnId: "txn-action-2",
        recordId: "record-a",
        order: 2,
        fieldKey: "timeline.evidence",
        actionPayload: {
          kind: "collection_actions_v1",
          actions: [{ op: "add_record_ref", linked_record_id: "e2" }],
        },
      }),
    );
    expect(patchSecond.status).toBe("coalesced");
    const coalescedPatch = patchQueueModel.snapshot().units[0];
    expect(coalescedPatch?.payloadIntent.changes).toEqual([
      {
        field_key: "timeline.evidence",
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            { op: "add_record_ref", linked_record_id: "e1" },
            { op: "add_record_ref", linked_record_id: "e2" },
          ],
        },
      },
    ]);

    const interleavedQueue = createQueue();
    expectAccepted(
      interleavedQueue.admit(
        patchUnit({
          clientTxnId: "txn-a1",
          recordId: "record-a",
          order: 1,
          value: "A1",
        }),
      ),
    );
    expectAccepted(
      interleavedQueue.admit(
        patchUnit({
          clientTxnId: "txn-b1",
          recordId: "record-b",
          order: 2,
          value: "B1",
        }),
      ),
    );
    expectAccepted(
      interleavedQueue.admit(
        patchUnit({
          clientTxnId: "txn-a2",
          recordId: "record-a",
          order: 3,
          value: "A2",
        }),
      ),
    );
    expect(
      interleavedQueue.snapshot().units.map((unit) => unit.clientTxnId),
    ).toEqual(["txn-a1", "txn-b1", "txn-a2"]);

    for (const operationClass of [
      "destructive",
      "conflict_resolution",
      "non_hot_path",
    ] as const) {
      const forbiddenQueue = createQueue();
      expectAccepted(
        forbiddenQueue.admit(
          patchUnit({
            clientTxnId: `txn-${operationClass}-1`,
            recordId: `record-${operationClass}`,
            order: 1,
            operationClass,
          }),
        ),
      );
      const secondAdmission = forbiddenQueue.admit(
        patchUnit({
          clientTxnId: `txn-${operationClass}-2`,
          recordId: `record-${operationClass}`,
          order: 2,
          operationClass,
        }),
      );
      expect(secondAdmission.status).toBe("accepted");
      expect(
        forbiddenQueue.snapshot().units.map((unit) => unit.clientTxnId),
      ).toEqual([`txn-${operationClass}-1`, `txn-${operationClass}-2`]);
    }
  });

  it("preserves same-runtime retryable failures and does not survive a new page instance", () => {
    const retryQueue = createQueue();
    expectAccepted(
      retryQueue.admit(
        patchUnit({
          clientTxnId: "txn-retry",
          recordId: "record-retry",
          order: 1,
        }),
      ),
    );

    const firstDispatch = retryQueue.dispatchNext();
    expect(firstDispatch?.unit.clientTxnId).toBe("txn-retry");
    const retryResult = retryQueue.settleDispatched({
      ok: false,
      status: 503,
      error: {
        code: "retryable",
        message: "Temporary public failure",
      },
    });
    expect(retryResult.outcome).toBe("retryable_failure");
    expect(retryQueue.snapshot().queuedCount).toBe(1);
    expect(retryQueue.snapshot().primarySaveStateInput).toBe("Syncing");
    const following = retryQueue.admit(
      patchUnit({
        clientTxnId: "txn-after-loss",
        recordId: "record-retry",
        order: 2,
        value: "Later input",
      }),
    );
    expect(following.status).toBe("accepted");
    expect(retryQueue.snapshot().queuedCount).toBe(2);
    expect(retryQueue.dispatchNext()?.payloadIntent).toEqual(
      firstDispatch?.payloadIntent,
    );

    const unknownRetryableQueue = createQueue();
    expectAccepted(
      unknownRetryableQueue.admit(
        patchUnit({
          clientTxnId: "txn-unknown-retryable",
          recordId: "record-unknown-retryable",
          order: 1,
        }),
      ),
    );
    expectAccepted(
      unknownRetryableQueue.admit(
        patchUnit({
          clientTxnId: "txn-behind-unknown-retryable",
          recordId: "record-behind-unknown-retryable",
          order: 2,
        }),
      ),
    );
    expect(unknownRetryableQueue.dispatchNext()?.unit.clientTxnId).toBe(
      "txn-unknown-retryable",
    );
    const unknownRetryableResult = unknownRetryableQueue.settleDispatched({
      ok: false,
      status: 409,
      error: {
        code: "retryable",
        message: "Future public error",
        retryable: true,
      },
    });
    expect(unknownRetryableResult.outcome).toBe("retryable_failure");
    expect(
      unknownRetryableResult.snapshot.units.map((unit) => unit.clientTxnId),
    ).toEqual(["txn-unknown-retryable", "txn-behind-unknown-retryable"]);
    expect(unknownRetryableQueue.dispatchNext()?.unit.clientTxnId).toBe(
      "txn-unknown-retryable",
    );

    const authQueue = createQueue();
    expectAccepted(
      authQueue.admit(
        patchUnit({
          clientTxnId: "txn-session",
          recordId: "record-session",
          order: 1,
        }),
      ),
    );
    expect(authQueue.dispatchNext()?.unit.clientTxnId).toBe("txn-session");
    const authResult = authQueue.settleDispatched({
      ok: false,
      status: 401,
      error: {
        code: "authentication_required",
        message: "Session revoked",
      },
    });
    expect(authResult.outcome).toBe("auth_paused");
    expect(authQueue.snapshot().authPaused).toBe(true);
    expect(authQueue.snapshot().queuedCount).toBe(1);
    expect(authQueue.dispatchNext()).toBeNull();
    authQueue.resumeAfterAuthRecovery();
    expect(authQueue.dispatchNext()?.unit.clientTxnId).toBe("txn-session");

    const closedIncidentQueue = createQueue();
    expectAccepted(
      closedIncidentQueue.admit(
        patchUnit({
          clientTxnId: "txn-closed-incident",
          recordId: "record-closed-incident",
          order: 1,
        }),
      ),
    );
    closedIncidentQueue.pauseForIncidentClosure();
    expectAccepted(
      closedIncidentQueue.admit(
        patchUnit({
          clientTxnId: "txn-second-retained",
          recordId: "record-second-retained",
          order: 2,
        }),
      ),
    );
    expect(closedIncidentQueue.snapshot().authPaused).toBe(false);
    expect(closedIncidentQueue.snapshot().halted?.error_code).toBe(
      "incident_closed",
    );
    closedIncidentQueue.pauseForAuthRecovery();
    closedIncidentQueue.resumeAfterAuthRecovery();
    expect(closedIncidentQueue.snapshot().authPaused).toBe(false);
    expect(closedIncidentQueue.snapshot().halted?.error_code).toBe(
      "incident_closed",
    );
    expect(closedIncidentQueue.snapshot().queuedCount).toBe(2);
    expect(closedIncidentQueue.dispatchNext()).toBeNull();

    // Reopening does not release retained units. Explicit discard precedes a fresh action.
    closedIncidentQueue.resumeAfterIncidentReopen();
    expect(closedIncidentQueue.dispatchNext()).toBeNull();
    expect(closedIncidentQueue.snapshot().halted?.error_code).toBe(
      "incident_closed",
    );
    const retained = closedIncidentQueue.snapshot().units[0];
    if (!retained) throw new Error("Expected retained closed-incident edit");
    expect(closedIncidentQueue.discardHaltedUnit(retained.id).recovered).toBe(
      true,
    );
    expect(closedIncidentQueue.dispatchNext()).toBeNull();
    expect(closedIncidentQueue.snapshot().halted?.error_code).toBe(
      "incident_closed",
    );
    const second = closedIncidentQueue.snapshot().units[0];
    if (!second) throw new Error("Expected second retained edit");
    expect(closedIncidentQueue.discardHaltedUnit(second.id).recovered).toBe(
      true,
    );
    expectAccepted(
      closedIncidentQueue.admit(
        patchUnit({
          clientTxnId: "txn-fresh-after-reopen",
          recordId: "record-new",
          order: 2,
        }),
      ),
    );
    expect(closedIncidentQueue.dispatchNext()?.unit.clientTxnId).toBe(
      "txn-fresh-after-reopen",
    );

    const emptyClosedQueue = createQueue();
    emptyClosedQueue.pauseForIncidentClosure();
    expect(emptyClosedQueue.snapshot().authPaused).toBe(false);
    emptyClosedQueue.resumeAfterIncidentReopen();
    expectAccepted(
      emptyClosedQueue.admit(
        patchUnit({
          clientTxnId: "txn-empty-fresh",
          recordId: "record-empty-fresh",
          order: 1,
        }),
      ),
    );
    expect(emptyClosedQueue.dispatchNext()?.unit.clientTxnId).toBe(
      "txn-empty-fresh",
    );
    emptyClosedQueue.pauseForIncidentClosure();
    emptyClosedQueue.settleDispatched({
      ok: false,
      status: 503,
      error: {
        code: "retryable",
        message: "Transport unavailable",
        retryable: true,
      },
    });
    expect(emptyClosedQueue.snapshot().halted?.error_code).toBe(
      "incident_closed",
    );
    emptyClosedQueue.resumeAfterIncidentReopen();
    expect(emptyClosedQueue.dispatchNext()).toBeNull();

    const recreatedPageInstance = createQueue();
    expect(recreatedPageInstance.snapshot().units).toHaveLength(0);
    expect(recreatedPageInstance.snapshot().primarySaveStateInput).toBe(
      "Saved",
    );
  });

  it("halts non-retryable public failures with Table G anchors and queued units behind the blocker", () => {
    const validationQueue = createQueue();
    expectAccepted(
      validationQueue.admit(
        patchUnit({
          clientTxnId: "txn-invalid",
          recordId: "record-invalid",
          order: 1,
        }),
      ),
    );
    expectAccepted(
      validationQueue.admit(
        patchUnit({
          clientTxnId: "txn-behind-invalid",
          recordId: "record-behind",
          order: 2,
        }),
      ),
    );
    expect(validationQueue.dispatchNext()?.unit.clientTxnId).toBe(
      "txn-invalid",
    );
    const validationResult = validationQueue.settleDispatched({
      ok: false,
      status: 400,
      error: {
        code: "validation",
        publicCode: "invalid_mutation_payload",
        message: "Summary is required",
        details: {
          record_id: "record-invalid",
          field_key: "timeline.activity_synopsis_text",
        },
      },
    });
    expect(validationResult.outcome).toBe("halted");
    if (validationResult.outcome !== "halted") {
      throw new Error("expected validation halt");
    }
    expect(validationResult.halt).toMatchObject({
      unit_id: "unit-txn-invalid",
      error_code: "validation",
      message:
        "A queued edit was not saved. Correct it in its cell, or discard the blocked edit to continue with later queued edits.",
      anchor: {
        kind: "cell",
        record_id: "record-invalid",
        field_key: "timeline.activity_synopsis_text",
      },
    });
    expect(
      validationResult.snapshot.units.map((unit) => unit.clientTxnId),
    ).toEqual(["txn-invalid", "txn-behind-invalid"]);
    expect(validationQueue.dispatchNext()).toBeNull();
    expect(validationQueue.snapshot().primarySaveStateInput).toBe("Conflict");
    const blocked = validationQueue.statusFacts();
    const blockedUnits = validationQueue.pendingUnitFacts();
    validationQueue.discardHaltedUnit("unit-txn-invalid");
    expectAccepted(
      validationQueue.admit(
        patchUnit({
          clientTxnId: "txn-replacement",
          recordId: "record-replacement",
          order: 3,
        }),
      ),
    );
    validationQueue.dispatchNext();
    validationQueue.settleDispatched({
      ok: false,
      status: 400,
      error: {
        code: "validation",
        publicCode: "invalid_mutation_payload",
        message: "Second rejection",
      },
    });
    expect(validationQueue.snapshot().primarySaveStateInput).toBe("Conflict");
    expect(validationQueue.statusFacts()).not.toBe(blocked);
    expect(validationQueue.statusFacts().queuedCount).toBe(blocked.queuedCount);
    expect(validationQueue.pendingUnitFacts()).not.toBe(blockedUnits);
    expect(blockedUnits[0]?.id).toBe("unit-txn-invalid");
    expect(validationQueue.statusFacts().halted?.unit_id).toBe(
      "unit-txn-behind-invalid",
    );
    expect(blocked.halted?.unit_id).toBe("unit-txn-invalid");

    const unknownTerminalQueue = createQueue();
    expectAccepted(
      unknownTerminalQueue.admit(
        patchUnit({
          clientTxnId: "txn-unknown-terminal",
          recordId: "record-unknown-terminal",
          order: 1,
        }),
      ),
    );
    expectAccepted(
      unknownTerminalQueue.admit(
        patchUnit({
          clientTxnId: "txn-behind-unknown-terminal",
          recordId: "record-behind-unknown-terminal",
          order: 2,
        }),
      ),
    );
    unknownTerminalQueue.dispatchNext();
    const unknownTerminalResult = unknownTerminalQueue.settleDispatched({
      ok: false,
      status: 409,
      error: {
        code: "terminal",
        message: "Future terminal public error",
      },
    });
    expect(unknownTerminalResult.outcome).toBe("halted");
    if (unknownTerminalResult.outcome !== "halted") {
      throw new Error("expected unknown terminal public error halt");
    }
    expect(
      unknownTerminalResult.snapshot.units.map((unit) => unit.clientTxnId),
    ).toEqual(["txn-unknown-terminal", "txn-behind-unknown-terminal"]);
    expect(unknownTerminalQueue.dispatchNext()).toBeNull();
    expect(unknownTerminalResult.halt.error_code).toBe("terminal");
    expect(unknownTerminalResult.halt.message).toBe(
      "A queued edit was not saved. Correct it in its cell, or discard the blocked edit to continue with later queued edits.",
    );

    const unsafeUnknownTerminalQueue = createQueue();
    expectAccepted(
      unsafeUnknownTerminalQueue.admit(
        patchUnit({
          clientTxnId: "txn-unsafe-unknown-terminal",
          recordId: "record-unsafe-unknown-terminal",
          order: 1,
        }),
      ),
    );
    unsafeUnknownTerminalQueue.dispatchNext();
    const unsafeUnknownTerminalResult =
      unsafeUnknownTerminalQueue.settleDispatched({
        ok: false,
        status: 418,
        error: {
          code: "terminal",
          message:
            "stack trace at handler (/home/cartulary/internal/private.go:42)",
          details: {
            private_path: "/home/cartulary/internal/private.go",
            reason_code: "future_terminal_public_error",
          },
        },
      });
    expect(unsafeUnknownTerminalResult.outcome).toBe("halted");
    if (unsafeUnknownTerminalResult.outcome !== "halted") {
      throw new Error("expected unsafe unknown terminal public error halt");
    }
    expect(unsafeUnknownTerminalResult.halt.error_code).toBe("terminal");
    expect(unsafeUnknownTerminalResult.halt.message).toBe(
      "A queued edit was not saved. Correct it in its cell, or discard the blocked edit to continue with later queued edits.",
    );
    expect(JSON.stringify(unsafeUnknownTerminalResult.halt)).not.toContain(
      "/home/cartulary",
    );

    const clientTxnConflictQueue = createQueue();
    expectAccepted(
      clientTxnConflictQueue.admit(
        patchUnit({
          clientTxnId: "txn-client-conflict",
          recordId: "record-client-conflict",
          order: 1,
        }),
      ),
    );
    clientTxnConflictQueue.dispatchNext();
    const clientTxnConflict = clientTxnConflictQueue.settleDispatched({
      ok: false,
      status: 409,
      error: {
        code: "client_txn_conflict",
        details: { client_txn_id: "txn-client-conflict" },
      },
    });
    expect(clientTxnConflict.outcome).toBe("halted");
    if (clientTxnConflict.outcome !== "halted") {
      throw new Error("expected client transaction conflict halt");
    }
    expect(clientTxnConflict.halt.anchor.kind).toBe("mutation");

    const rowVersionConflictQueue = createQueue();
    expectAccepted(
      rowVersionConflictQueue.admit(
        patchUnit({
          clientTxnId: "txn-row-version",
          recordId: "record-row-version",
          order: 1,
        }),
      ),
    );
    rowVersionConflictQueue.dispatchNext();
    // Settle exactly as the mutation drivers do: the decoded patchRecord
    // error is classified, then reported with its kind and public code.
    const rowVersionConflict = rowVersionConflictQueue.settleDispatched({
      ok: false,
      ...workbookPendingMutationFailureResult(
        classifyWorkbookOperationFailure(
          {
            code: "row_version_conflict",
            status: 409,
            details: {},
            message: "Row changed",
            request_id: "request-row-version",
            retryable: false,
          },
          "patchRecord",
        ),
      ),
    });
    expect(rowVersionConflict.outcome).toBe("halted");
    if (rowVersionConflict.outcome !== "halted") {
      throw new Error("expected row-version conflict halt");
    }
    expect(rowVersionConflict.halt.anchor).toEqual({
      kind: "record",
      record_id: "record-row-version",
    });

    const sameFieldQueue = createQueue();
    expectAccepted(
      sameFieldQueue.admit(
        patchUnit({
          clientTxnId: "txn-same-field",
          recordId: "record-same-field",
          order: 1,
        }),
      ),
    );
    expectAccepted(
      sameFieldQueue.admit(
        patchUnit({
          clientTxnId: "txn-behind-same-field",
          recordId: "record-behind-same-field",
          order: 2,
        }),
      ),
    );
    sameFieldQueue.dispatchNext();
    const sameFieldConflict = sameFieldQueue.settleDispatched({
      ok: false,
      status: 409,
      error: sameFieldConflictError({
        conflictToken: "conflict-token-same-field",
        recordId: "record-same-field",
        fieldKey: "timeline.activity_synopsis_text",
        baseRowVersion: 7,
        currentRowVersion: 8,
      }),
    });
    expect(sameFieldConflict.outcome).toBe("same_field_conflict");
    if (sameFieldConflict.outcome !== "same_field_conflict") {
      throw new Error("expected same-field conflict");
    }
    expect(sameFieldConflict.conflict).toEqual({
      key: "record-same-field:timeline.activity_synopsis_text",
      conflict_token: "conflict-token-same-field",
      record_id: "record-same-field",
      field_key: "timeline.activity_synopsis_text",
      conflict_resolution_class: "text_compare_merge",
      base_row_version: 7,
      current_row_version: 8,
      view_schema_id: viewSchemaId,
    });
    expect(
      sameFieldConflict.snapshot.units.map((unit) => unit.clientTxnId),
    ).toEqual(["txn-behind-same-field"]);
    expect(sameFieldQueue.dispatchNext()).toBeNull();
    expect(sameFieldQueue.snapshot().primarySaveStateInput).toBe("Conflict");
    sameFieldQueue.clearSameFieldConflict(
      "record-same-field:timeline.activity_synopsis_text",
    );
    expect(sameFieldQueue.snapshot().sameFieldConflicts).toEqual([]);
    expect(sameFieldQueue.dispatchNext()?.unit.clientTxnId).toBe(
      "txn-behind-same-field",
    );

    const detailsOnlySameFieldQueue = createQueue();
    expectAccepted(
      detailsOnlySameFieldQueue.admit(
        patchUnit({
          clientTxnId: "txn-details-only-same-field",
          recordId: "record-details-only-same-field",
          order: 1,
        }),
      ),
    );
    detailsOnlySameFieldQueue.dispatchNext();
    const detailsOnlySameField = detailsOnlySameFieldQueue.settleDispatched({
      ok: false,
      status: 409,
      error: {
        code: "same_field_conflict",
        details: {
          record_id: "record-details-only-same-field",
          field_key: "timeline.activity_synopsis_text",
        },
      },
    });
    expect(detailsOnlySameField.outcome).toBe("halted");
    if (detailsOnlySameField.outcome !== "halted") {
      throw new Error("expected details-only same-field conflict halt");
    }
    expect(detailsOnlySameField.snapshot.sameFieldConflicts).toEqual([]);
    expect(
      detailsOnlySameField.snapshot.units.map((unit) => unit.clientTxnId),
    ).toEqual(["txn-details-only-same-field"]);
  });

  it("rekeys only a client transaction blocker and preserves FIFO intent", () => {
    const queue = createQueue();
    const blocker = expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-client-conflict",
          recordId: "record-client-conflict",
          order: 1,
          value: "local intent",
        }),
      ),
    );
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-later",
          recordId: "record-later",
          order: 2,
        }),
      ),
    );
    const originalSignature = blocker.mutationSignature;

    queue.dispatchNext();
    queue.settleDispatched({
      ok: false,
      status: 409,
      error: { code: "client_txn_conflict" },
    });

    expect(
      queue.retryHaltedWithNewClientTxnId(blocker.id, "txn-client-rekeyed"),
    ).toMatchObject({
      recovered: true,
      status: "retried",
      unit: {
        id: blocker.id,
        clientTxnId: "txn-client-rekeyed",
        mutationSignature: originalSignature,
        enqueueOrder: 1,
        payloadIntent: {
          base_row_version: 1,
          changes: [
            {
              field_key: "timeline.activity_synopsis_text",
              value: "local intent",
            },
          ],
        },
        identity: { client_txn_id: "txn-client-rekeyed" },
      },
    });
    expect(queue.snapshot().halted).toBeNull();
    expect(queue.snapshot().units.map((unit) => unit.clientTxnId)).toEqual([
      "txn-client-rekeyed",
      "txn-later",
    ]);
    expect(queue.dispatchNext()?.unit.id).toBe(blocker.id);
  });

  it("rejects invalid recovery transitions without changing queue state", () => {
    const queue = createQueue();
    const blocker = expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-terminal",
          recordId: "record-terminal",
          order: 1,
        }),
      ),
    );

    expect(
      queue.retryHaltedWithNewClientTxnId(blocker.id, "txn-replacement"),
    ).toMatchObject({ recovered: false, reason: "not_halted" });
    queue.dispatchNext();
    expect(
      queue.retryHaltedWithNewClientTxnId(blocker.id, "txn-replacement"),
    ).toMatchObject({ recovered: false, reason: "in_flight" });
    queue.settleDispatched({
      ok: false,
      status: 400,
      error: { code: "validation", publicCode: "invalid_mutation_payload" },
    });
    expect(
      queue.retryHaltedWithNewClientTxnId(blocker.id, "txn-replacement"),
    ).toMatchObject({ recovered: false, reason: "unsupported_error" });
    expect(queue.snapshot().units).toHaveLength(1);

    const clientConflictQueue = createQueue();
    const clientBlocker = expectAccepted(
      clientConflictQueue.admit(
        patchUnit({
          clientTxnId: "txn-client-conflict",
          recordId: "record-client-conflict",
          order: 1,
        }),
      ),
    );
    clientConflictQueue.dispatchNext();
    clientConflictQueue.settleDispatched({
      ok: false,
      status: 409,
      error: { code: "client_txn_conflict" },
    });
    expect(
      clientConflictQueue.retryHaltedWithNewClientTxnId(
        "stale-unit",
        "txn-replacement",
      ),
    ).toMatchObject({ recovered: false, reason: "wrong_unit" });
    expect(
      clientConflictQueue.retryHaltedWithNewClientTxnId(clientBlocker.id, " "),
    ).toMatchObject({ recovered: false, reason: "invalid_client_txn_id" });
    expect(
      clientConflictQueue.retryHaltedWithNewClientTxnId(
        clientBlocker.id,
        clientBlocker.clientTxnId,
      ),
    ).toMatchObject({ recovered: false, reason: "same_client_txn_id" });
    expect(clientConflictQueue.snapshot().halted?.unit_id).toBe(
      clientBlocker.id,
    );
  });

  it("discards exactly the halted blocker and resumes later FIFO work", () => {
    const queue = createQueue();
    const blocker = expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-blocker",
          recordId: "record-blocker",
          order: 1,
        }),
      ),
    );
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-later",
          recordId: "record-later",
          order: 2,
        }),
      ),
    );
    queue.dispatchNext();
    queue.settleDispatched({
      ok: false,
      status: 400,
      error: { code: "validation", publicCode: "invalid_mutation_payload" },
    });

    expect(queue.discardHaltedUnit("stale-unit")).toMatchObject({
      recovered: false,
      reason: "wrong_unit",
    });
    const discarded = queue.discardHaltedUnit(blocker.id);
    expect(discarded).toMatchObject({
      recovered: true,
      status: "discarded",
      unit: { id: blocker.id, clientTxnId: "txn-blocker" },
    });
    expect(queue.snapshot().halted).toBeNull();
    expect(queue.snapshot().units.map((unit) => unit.clientTxnId)).toEqual([
      "txn-later",
    ]);
    expect(queue.dispatchNext()?.unit.clientTxnId).toBe("txn-later");
  });

  it("projects queued and rejected patch writes onto their cells", () => {
    const queue = createQueue();
    const key = (recordId: string, fieldKey: string) =>
      pendingCellWriteKey(viewSchemaId, recordId, fieldKey);
    const states = () =>
      Object.fromEntries(
        [...queue.cellWriteFacts().values()].map((fact) => [
          `${fact.recordId}/${fact.fieldKey}`,
          fact.state,
        ]),
      );
    expect(queue.cellWriteFacts().size).toBe(0);

    // A create has no committed cell; a patch marks each field it changes.
    expectAccepted(
      queue.admit(createUnit({ clientTxnId: "create", rowKey: "d", order: 1 })),
    );
    const first = expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "first",
          recordId: "a",
          order: 2,
          fieldKey: "f.one",
        }),
      ),
    );
    const merged = queue.admit(
      patchUnit({
        clientTxnId: "merged",
        recordId: "a",
        order: 3,
        fieldKey: "f.two",
      }),
    );
    expect(merged.status).toBe("coalesced");
    expect(states()).toEqual({ "a/f.one": "pending", "a/f.two": "pending" });
    expect(queue.cellWriteFacts().get(key("a", "f.one"))).toEqual({
      viewSchemaId,
      recordId: "a",
      fieldKey: "f.one",
      unitId: first.id,
      state: "pending",
      message: null,
      submitted: { value: "first" },
    });

    // Dispatch changes no fact, so observers keep the same projection.
    const waiting = queue.cellWriteFacts();
    expect(queue.dispatchNext()?.unit.clientTxnId).toBe("create");
    queue.settleDispatched({
      ok: true,
      row: { record_id: "created", row_version: 1 },
    });
    expect(queue.dispatchNext()?.unit.id).toBe(first.id);
    expect(queue.cellWriteFacts()).toBe(waiting);

    // Newer work behind the dispatched unit, one change on the same cell.
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "newer",
          recordId: "a",
          order: 4,
          fieldKey: "f.two",
        }),
      ),
    );
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "other",
          recordId: "b",
          order: 5,
          fieldKey: "f.one",
        }),
      ),
    );

    // A rejection that names a field marks that field; it stays marked over
    // the newer queued value, and the unit's other field keeps waiting.
    const named = queue.settleDispatched({
      ok: false,
      status: 400,
      error: {
        code: "validation",
        publicCode: "invalid_mutation_payload",
        message: "Enter a shorter value.",
        details: { record_id: "a", field_key: "f.two" },
      },
    });
    if (named.outcome !== "halted") throw new Error("expected a halt");
    expect(states()).toEqual({
      "a/f.one": "pending",
      "a/f.two": "rejected",
      "b/f.one": "pending",
    });
    // The cell gives the validation's own reason, not the Recovery step.
    expect(queue.cellWriteFacts().get(key("a", "f.two"))).toMatchObject({
      unitId: first.id,
      message: "Enter a shorter value.",
    });
    expect(named.halt.message).not.toBe("Enter a shorter value.");

    // Discarding the rejected unit leaves the newer value waiting.
    queue.discardHaltedUnit(first.id);
    expect(states()).toEqual({ "a/f.two": "pending", "b/f.one": "pending" });

    // A rejection that names no field marks every field of its unit. Only a
    // validation states a reason: other server text never reaches the cell.
    queue.dispatchNext();
    queue.settleDispatched({
      ok: false,
      status: 422,
      error: { code: "terminal", message: "trace at /srv/private.go:42" },
    });
    expect(states()).toEqual({ "a/f.two": "rejected", "b/f.one": "pending" });
    expect(queue.cellWriteFacts().get(key("a", "f.two"))?.message).toBeNull();
    expect(JSON.stringify(queue.snapshot())).not.toContain("/srv/private.go");
    queue.discardHaltedUnit("unit-newer");

    // An uncertain transaction is not a rejection of the value.
    queue.dispatchNext();
    queue.settleDispatched({
      ok: false,
      status: 409,
      error: { code: "client_txn_conflict", message: "duplicate request" },
    });
    expect(queue.snapshot().halted?.error_code).toBe("client_txn_conflict");
    expect(states()).toEqual({ "b/f.one": "pending" });

    // Acceptance clears the cell.
    queue.retryHaltedWithNewClientTxnId("unit-other", "other-rekeyed");
    queue.dispatchNext();
    queue.settleDispatched({
      ok: true,
      row: { record_id: "b", row_version: 2 },
    });
    expect(queue.cellWriteFacts().size).toBe(0);
  });

  it("withdraws one rejected cell change from the halted unit and never resends it", () => {
    const queue = createQueue();
    const cell = (recordId: string, fieldKey: string) => ({
      viewSchemaId,
      recordId,
      fieldKey,
    });
    const admitPair = (clientTxnId: string, order: number) => {
      const first = expectAccepted(
        queue.admit(
          patchUnit({
            clientTxnId,
            recordId: "a",
            order,
            fieldKey: "f.one",
          }),
        ),
      );
      expect(
        queue.admit(
          patchUnit({
            clientTxnId: `${clientTxnId}-two`,
            recordId: "a",
            order: order + 1,
            fieldKey: "f.two",
            value: "too long",
          }),
        ).status,
      ).toBe("coalesced");
      return first;
    };
    const reject = (details: { record_id: string; field_key: string } | null) =>
      queue.settleDispatched({
        ok: false,
        status: 400,
        error: {
          code: "validation",
          publicCode: "invalid_mutation_payload",
          message: "Enter a shorter value.",
          ...(details === null ? {} : { details }),
        },
      });

    // Nothing is rejected yet.
    const pair = admitPair("pair", 1);
    expect(queue.withdrawRejectedChange(cell("a", "f.two"), "next")).toEqual({
      withdrawn: false,
      reason: "not_rejected",
    });
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "later",
          recordId: "b",
          order: 3,
          fieldKey: "f.one",
        }),
      ),
    );

    // The rejection names one field of a two-field unit.
    queue.dispatchNext();
    reject({ record_id: "a", field_key: "f.two" });
    const rejected = rejectedCellWrite(
      queue.cellWriteFacts(),
      cell("a", "f.two"),
    );
    if (rejected === null) throw new Error("expected a rejected cell");
    expect(rejectedCellWrite(queue.cellWriteFacts(), cell("a", "f.one"))).toBe(
      null,
    );
    expect(
      resubmitsRejectedValue(rejected, {
        field_key: "f.two",
        value: "too long",
      }),
    ).toBe(true);
    expect(
      resubmitsRejectedValue(rejected, { field_key: "f.two", value: "short" }),
    ).toBe(false);
    expect(
      resubmitsRejectedValue(rejected, {
        field_key: "f.two",
        action_payload: { kind: "collection_actions_v1", actions: [] },
      }),
    ).toBe(false);

    // Only the rejected cell can be withdrawn, and only under a new identity.
    for (const other of [cell("a", "f.one"), cell("b", "f.one")])
      expect(queue.withdrawRejectedChange(other, "next")).toEqual({
        withdrawn: false,
        reason: "not_rejected",
      });
    for (const id of [" ", "pair"])
      expect(queue.withdrawRejectedChange(cell("a", "f.two"), id)).toEqual({
        withdrawn: false,
        reason: "invalid_client_txn_id",
      });
    expect(queue.snapshot().halted?.unit_id).toBe(pair.id);

    // The unit's other change goes on under a new transaction identity: the
    // server saw the old one with a different body.
    const withdrawal = queue.withdrawRejectedChange(
      cell("a", "f.two"),
      "pair-rekeyed",
    );
    if (!withdrawal.withdrawn) throw new Error("expected a withdrawal");
    expect(withdrawal.halted).toBe(false);
    expect(withdrawal.unit.clientTxnId).toBe("pair");
    expect(withdrawal.remaining?.clientTxnId).toBe("pair-rekeyed");
    expect(queue.snapshot().halted).toBeNull();
    expect(
      queue
        .cellWriteFacts()
        .has(pendingCellWriteKey(viewSchemaId, "a", "f.two")),
    ).toBe(false);
    const resumed = queue.dispatchNext();
    expect(resumed?.unit.id).toBe(pair.id);
    expect(resumed?.identity).toMatchObject({
      client_txn_id: "pair-rekeyed",
      changes: [{ field_key: "f.one", value: "pair" }],
    });
    expect(JSON.stringify(resumed)).not.toContain("too long");
    queue.settleDispatched({
      ok: true,
      row: { record_id: "a", row_version: 2 },
    });

    // A unit whose only change is withdrawn leaves the queue, and later work
    // resumes in its original order.
    queue.dispatchNext();
    reject({ record_id: "b", field_key: "f.one" });
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "tail",
          recordId: "c",
          order: 4,
          fieldKey: "f.one",
        }),
      ),
    );
    expect(
      queue.withdrawRejectedChange(cell("b", "f.one"), "unused"),
    ).toMatchObject({ withdrawn: true, remaining: null, halted: false });
    expect(queue.snapshot().units.map((unit) => unit.id)).toEqual([
      "unit-tail",
    ]);
    expect(queue.dispatchNext()?.unit.id).toBe("unit-tail");
    queue.settleDispatched({
      ok: true,
      row: { record_id: "c", row_version: 2 },
    });

    // A rejection that names no field rejects every change of its unit: the
    // unit stays halted, unsent, until each one is corrected or discarded.
    const whole = admitPair("whole", 5);
    queue.dispatchNext();
    reject(null);
    const partial = queue.withdrawRejectedChange(cell("a", "f.one"), "whole-2");
    expect(partial).toMatchObject({ withdrawn: true, halted: true });
    if (!partial.withdrawn) throw new Error("expected a withdrawal");
    expect(partial.remaining?.clientTxnId).toBe("whole");
    expect(queue.snapshot().halted?.unit_id).toBe(whole.id);
    expect(queue.dispatchNext()).toBeNull();
    expect(
      rejectedCellWrite(queue.cellWriteFacts(), cell("a", "f.two")),
    ).not.toBeNull();
    expect(
      queue.withdrawRejectedChange(cell("a", "f.two"), "whole-3"),
    ).toMatchObject({ withdrawn: true, remaining: null });
    expect(queue.snapshot().units).toEqual([]);

    // An uncertain transaction rejected no value, so no cell can withdraw it.
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "uncertain",
          recordId: "a",
          order: 7,
          fieldKey: "f.one",
        }),
      ),
    );
    queue.dispatchNext();
    queue.settleDispatched({
      ok: false,
      status: 409,
      error: { code: "client_txn_conflict", message: "duplicate request" },
    });
    expect(queue.withdrawRejectedChange(cell("a", "f.one"), "next")).toEqual({
      withdrawn: false,
      reason: "not_rejected",
    });
  });

  it("applies successful replay without retargeting by visible row order or labels", () => {
    const queue = createQueue();
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-record-a",
          recordId: "record-a",
          order: 1,
          value: "A mutation",
          presentationHint: {
            label: "Z visible label",
            recordType: "later-visible-type",
            sortRank: 99,
            visibleRowIndex: 20,
          },
        }),
      ),
    );
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-record-b",
          recordId: "record-b",
          order: 2,
          value: "B mutation",
          presentationHint: {
            label: "A visible label",
            recordType: "earlier-visible-type",
            sortRank: 1,
            visibleRowIndex: 0,
          },
        }),
      ),
    );

    const firstDispatch = queue.dispatchNext();
    expect(firstDispatch?.unit.recordId).toBe("record-a");
    expect(firstDispatch?.identity.kind).toBe("patch");
    expect(JSON.stringify(firstDispatch?.identity)).not.toContain(
      "visible label",
    );
    const firstSuccess = queue.settleDispatched({
      ok: true,
      row: {
        record_id: "record-a",
        row_version: 12,
      },
    });
    expect(firstSuccess.outcome).toBe("success");
    if (firstSuccess.outcome !== "success") {
      throw new Error("expected successful replay");
    }
    expect(firstSuccess.unit.recordId).toBe("record-a");
    expect(firstSuccess.row).toEqual({
      record_id: "record-a",
      row_version: 12,
    });
    expect(queue.dispatchNext()?.unit.recordId).toBe("record-b");
  });
});

describe("save-state unit model", () => {
  it("derives exactly one primary save-state label for every Table C input condition", () => {
    const sameFieldConflict = {
      key: "record-conflict:timeline.activity_synopsis_text",
      conflict_token: "conflict-token",
      record_id: "record-conflict",
      field_key: "timeline.activity_synopsis_text",
      conflict_resolution_class: "text_compare_merge",
      base_row_version: 7,
      current_row_version: 8,
    };
    const overflow = {
      message: "Too many edits are waiting. This edit is not saved yet.",
      refused_unit_id: "unit-overflow",
    } as const;
    const halted = {
      unit_id: "unit-halted",
      error_code: "validation",
      rejection: null,
      message: "Summary is required",
      anchor: {
        kind: "cell",
        record_id: "record-halted",
        field_key: "timeline.activity_synopsis_text",
      },
    } as const;

    const cases = [
      {
        name: "unresolved same-field conflict",
        input: {
          queuedCount: 1,
          inFlightCount: 1,
          sameFieldConflicts: [sameFieldConflict],
          overflow,
          halted,
        },
        expected: "Conflict",
        secondaryKind: "overflow",
      },
      {
        name: "queue overflow",
        input: {
          queuedCount: pendingReplayCapacity,
          inFlightCount: 0,
          overflow,
        },
        expected: "Conflict",
        secondaryKind: "overflow",
      },
      {
        name: "replay halted",
        input: {
          queuedCount: 1,
          inFlightCount: 0,
          halted,
        },
        expected: "Conflict",
        secondaryKind: "replay_halted",
      },
      {
        name: "mutation in flight",
        input: { queuedCount: 0, inFlightCount: 1 },
        expected: "Syncing",
        secondaryKind: "queued",
      },
      {
        name: "non-empty pending queue",
        input: { queuedCount: 1, inFlightCount: 0 },
        expected: "Syncing",
        secondaryKind: "queued",
      },
      {
        name: "paused replay awaiting authentication",
        input: { queuedCount: 1, inFlightCount: 0, authPaused: true },
        expected: "Syncing",
        secondaryKind: "auth_paused",
      },
      {
        name: "paused replay awaiting refresh",
        input: { queuedCount: 1, inFlightCount: 0, refreshPaused: true },
        expected: "Syncing",
        secondaryKind: "queued",
      },
      {
        name: "legacy direct mutation in progress",
        input: { queuedCount: 0, inFlightCount: 0, pendingMutationCount: 1 },
        expected: "Syncing",
        secondaryKind: "queued",
      },
      {
        name: "fully saved",
        input: { queuedCount: 0, inFlightCount: 0 },
        expected: "Saved",
        secondaryKind: null,
      },
      {
        name: "ambient presence-only update",
        input: { queuedCount: 0, inFlightCount: 0 },
        expected: "Saved",
        secondaryKind: null,
      },
    ] as const;

    for (const entry of cases) {
      const presentation = deriveWorkbookSaveState(entry.input);
      expect(presentation.primaryLabel, entry.name).toBe(entry.expected);
      expectCorePrimaryLabel(presentation.primaryLabel);
      expect(presentation.secondaryKind, entry.name).toBe(entry.secondaryKind);
      expect(
        allowedPrimarySaveStateLabels.filter(
          (label) => label === presentation.primaryLabel,
        ),
        entry.name,
      ).toHaveLength(1);
    }
  });

  it("keeps failure, overflow, validation, and replay details as same-surface secondary status messages", () => {
    const overflowPresentation = deriveWorkbookSaveState({
      queuedCount: pendingReplayCapacity,
      inFlightCount: 0,
      overflow: {
        message: "Too many edits are waiting. This edit is not saved yet.",
        refused_unit_id: "unit-overflow",
      },
    });
    expect(overflowPresentation.primaryLabel).toBe("Conflict");
    expect(overflowPresentation.secondaryKind).toBe("overflow");
    expect(overflowPresentation.secondaryMessage).toContain(
      "This edit is not saved yet",
    );

    const validationPresentation = deriveWorkbookSaveState({
      queuedCount: 1,
      inFlightCount: 0,
      halted: {
        unit_id: "unit-validation",
        error_code: "validation",
        rejection: null,
        message: "Summary is required",
        anchor: {
          kind: "cell",
          record_id: "record-validation",
          field_key: "timeline.activity_synopsis_text",
        },
      },
    });
    expect(validationPresentation.primaryLabel).toBe("Conflict");
    expect(validationPresentation.secondaryKind).toBe("replay_halted");
    expect(validationPresentation.secondaryMessage).toBe("Summary is required");

    const replayFailurePresentation = deriveWorkbookSaveState({
      queuedCount: 2,
      inFlightCount: 0,
      halted: {
        unit_id: "unit-failure",
        error_code: "terminal",
        rejection: null,
        message: "Future terminal public error",
        anchor: {
          kind: "mutation",
          client_txn_id: "txn-failure",
          route_scope: {
            kind: "patch",
            route_scope: {
              record_id: "record-failure",
            },
            record_id: "record-failure",
            client_txn_id: "txn-failure",
            view_schema_id: viewSchemaId,
            base_row_version: 1,
            changes: [
              {
                field_key: "timeline.activity_synopsis_text",
                value: "failure",
              },
            ],
          },
        },
      },
    });
    expect(replayFailurePresentation.primaryLabel).toBe("Conflict");
    expect(replayFailurePresentation.secondaryKind).toBe("replay_halted");
    expect(replayFailurePresentation.secondaryMessage).toBe(
      "Future terminal public error",
    );

    for (const presentation of [
      overflowPresentation,
      validationPresentation,
      replayFailurePresentation,
    ]) {
      expectCorePrimaryLabel(presentation.primaryLabel);
      expect(forbiddenPrimarySaveStateLabels).not.toContain(
        presentation.secondaryMessage,
      );
    }
  });

  it("preserves same-field conflict anchors by record_id, field_key, and base_row_version", () => {
    const sameFieldQueue = createQueue();
    expectAccepted(
      sameFieldQueue.admit(
        patchUnit({
          clientTxnId: "txn-save-state-conflict",
          recordId: "record-save-state-conflict",
          order: 1,
          baseRowVersion: 11,
          fieldKey: "timeline.activity_synopsis_text",
        }),
      ),
    );
    sameFieldQueue.dispatchNext();
    const settlement = sameFieldQueue.settleDispatched({
      ok: false,
      status: 409,
      error: sameFieldConflictError({
        conflictToken: "conflict-token-save-state",
        recordId: "record-save-state-conflict",
        fieldKey: "timeline.activity_synopsis_text",
        baseRowVersion: 11,
        currentRowVersion: 12,
      }),
    });
    expect(settlement.outcome).toBe("same_field_conflict");
    expect(sameFieldQueue.snapshot().saveStatePresentation).toEqual({
      primaryLabel: "Conflict",
      secondaryKind: "same_field_conflict",
      secondaryMessage: "1 same-field conflict needs review.",
      conflictAnchors: [
        {
          record_id: "record-save-state-conflict",
          field_key: "timeline.activity_synopsis_text",
          base_row_version: 11,
          current_row_version: 12,
        },
      ],
    });
    expect(
      sameFieldQueue.snapshot().saveStatePresentation.secondaryMessage,
    ).not.toContain("record-save-state-conflict");
    expect(
      sameFieldQueue.snapshot().saveStatePresentation.secondaryMessage,
    ).not.toContain("timeline.activity_synopsis_text");

    const localDraftPresentation = deriveWorkbookSaveState({
      queuedCount: 0,
      inFlightCount: 0,
      localDraftConflicts: [
        {
          record_id: "record-local-draft",
          field_key: "timeline.raw_activity_text",
          base_row_version: 4,
          current_row_version: 5,
        },
      ],
    });
    expect(localDraftPresentation).toEqual({
      primaryLabel: "Conflict",
      secondaryKind: "same_field_conflict",
      secondaryMessage: "1 same-field conflict needs review.",
      conflictAnchors: [
        {
          record_id: "record-local-draft",
          field_key: "timeline.raw_activity_text",
          base_row_version: 4,
          current_row_version: 5,
        },
      ],
    });

    const duplicateSourcePresentation = deriveWorkbookSaveState({
      queuedCount: 0,
      inFlightCount: 0,
      sameFieldConflicts: [
        {
          key: "record-duplicate:timeline.activity_synopsis_text",
          conflict_token: "conflict-duplicate",
          record_id: "record-duplicate",
          field_key: "timeline.activity_synopsis_text",
          conflict_resolution_class: "text_compare_merge",
          base_row_version: 9,
          current_row_version: 10,
        },
      ],
      localDraftConflicts: [
        {
          record_id: "record-duplicate",
          field_key: "timeline.activity_synopsis_text",
          base_row_version: 9,
          current_row_version: 10,
        },
      ],
    });
    expect(duplicateSourcePresentation.secondaryMessage).toBe(
      "1 same-field conflict needs review.",
    );
    expect(duplicateSourcePresentation.conflictAnchors).toEqual([
      {
        record_id: "record-duplicate",
        field_key: "timeline.activity_synopsis_text",
        base_row_version: 9,
        current_row_version: 10,
      },
    ]);

    const multiConflictPresentation = deriveWorkbookSaveState({
      queuedCount: 3,
      inFlightCount: 1,
      sameFieldConflicts: [
        {
          key: "record-a:timeline.activity_synopsis_text",
          conflict_token: "conflict-a",
          record_id: "record-a",
          field_key: "timeline.activity_synopsis_text",
          conflict_resolution_class: "text_compare_merge",
          base_row_version: 1,
          current_row_version: 2,
        },
        {
          key: "record-b:timeline.raw_activity_text",
          conflict_token: "conflict-b",
          record_id: "record-b",
          field_key: "timeline.raw_activity_text",
          conflict_resolution_class: "text_compare_merge",
          base_row_version: 3,
          current_row_version: 4,
        },
      ],
      localDraftConflicts: [
        {
          record_id: "record-c",
          field_key: "timeline.tags",
          base_row_version: 5,
        },
      ],
    });
    expect(multiConflictPresentation.primaryLabel).toBe("Conflict");
    expect(multiConflictPresentation.secondaryKind).toBe("same_field_conflict");
    expect(multiConflictPresentation.secondaryMessage).toBe(
      "3 same-field conflicts need review.",
    );
    expect(multiConflictPresentation.conflictAnchors).toEqual([
      {
        record_id: "record-a",
        field_key: "timeline.activity_synopsis_text",
        base_row_version: 1,
        current_row_version: 2,
      },
      {
        record_id: "record-b",
        field_key: "timeline.raw_activity_text",
        base_row_version: 3,
        current_row_version: 4,
      },
      {
        record_id: "record-c",
        field_key: "timeline.tags",
        base_row_version: 5,
      },
    ]);
    expect(multiConflictPresentation.secondaryMessage).not.toContain("record-");
    expect(multiConflictPresentation.secondaryMessage).not.toContain(
      "timeline.",
    );
  });
});

describe("conflict anchoring and resolver state unit model", () => {
  it("keeps same-field conflict queue identity separate from pending replay and visible order", () => {
    const queue = createQueue();
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-visible-late",
          recordId: "record-anchor",
          order: 1,
          baseRowVersion: 41,
          fieldKey: "timeline.activity_synopsis_text",
          value: "Local anchored draft",
          presentationHint: {
            label: "Visible row 99",
            recordType: "timeline-visible-label",
            sortRank: 99,
            visibleRowIndex: 99,
          },
        }),
      ),
    );
    expectAccepted(
      queue.admit(
        patchUnit({
          clientTxnId: "txn-behind-conflict",
          recordId: "record-behind",
          order: 2,
          baseRowVersion: 3,
          fieldKey: "timeline.raw_activity_text",
          value: "Behind conflict",
          presentationHint: {
            label: "Visible row 1",
            recordType: "timeline-visible-label",
            sortRank: 1,
            visibleRowIndex: 1,
          },
        }),
      ),
    );

    queue.dispatchNext();
    const settlement = queue.settleDispatched({
      ok: false,
      status: 409,
      error: sameFieldConflictError({
        conflictToken: "conflict-token-anchor",
        recordId: "record-anchor",
        fieldKey: "timeline.activity_synopsis_text",
        baseRowVersion: 41,
        currentRowVersion: 42,
      }),
    });

    expect(settlement.outcome).toBe("same_field_conflict");
    if (settlement.outcome !== "same_field_conflict") {
      throw new Error("expected same-field conflict settlement");
    }
    expect(settlement.conflict.key).toBe(
      sameFieldConflictQueueKey({
        record_id: "record-anchor",
        field_key: "timeline.activity_synopsis_text",
      }),
    );
    expect(settlement.conflict).toMatchObject({
      record_id: "record-anchor",
      field_key: "timeline.activity_synopsis_text",
      base_row_version: 41,
      current_row_version: 42,
    });
    expect(settlement.conflict.key).not.toContain("99");
    expect(settlement.conflict.key).not.toContain("Visible row");
    const [conflictAnchor] =
      settlement.snapshot.saveStatePresentation.conflictAnchors;
    if (conflictAnchor === undefined) {
      throw new Error("expected same-field conflict save-state anchor");
    }
    expect(workbookSaveStateConflictAnchorIdentity(conflictAnchor)).toBe(
      "record-anchor\u0000timeline.activity_synopsis_text\u000041",
    );
    expect(settlement.snapshot.units.map((unit) => unit.clientTxnId)).toEqual([
      "txn-behind-conflict",
    ]);
    expect(queue.dispatchNext()).toBeNull();

    queue.clearSameFieldConflict(settlement.conflict.key);
    expect(queue.snapshot().sameFieldConflicts).toEqual([]);
    expect(queue.dispatchNext()?.unit.clientTxnId).toBe("txn-behind-conflict");
  });

  it("derives save-state conflict anchors from record_id field_key and base_row_version", () => {
    const presentation = deriveWorkbookSaveState({
      queuedCount: 5,
      inFlightCount: 1,
      sameFieldConflicts: [
        {
          key: "record-a:timeline.activity_synopsis_text",
          conflict_token: "conflict-a",
          record_id: "record-a",
          field_key: "timeline.activity_synopsis_text",
          conflict_resolution_class: "text_compare_merge",
          base_row_version: 7,
          current_row_version: 8,
        },
        {
          key: "record-a:timeline.activity_synopsis_text",
          conflict_token: "conflict-a-refresh",
          record_id: "record-a",
          field_key: "timeline.activity_synopsis_text",
          conflict_resolution_class: "text_compare_merge",
          base_row_version: 9,
          current_row_version: 10,
        },
      ],
      localDraftConflicts: [
        {
          record_id: "record-a",
          field_key: "timeline.activity_synopsis_text",
          base_row_version: 7,
          current_row_version: 8,
        },
        {
          record_id: "record-b",
          field_key: "timeline.raw_activity_text",
          base_row_version: 2,
          current_row_version: 5,
        },
      ],
    });

    expect(presentation.primaryLabel).toBe("Conflict");
    expect(presentation.secondaryKind).toBe("same_field_conflict");
    expect(presentation.secondaryMessage).toBe(
      "3 same-field conflicts need review.",
    );
    expect(
      presentation.conflictAnchors.map((anchor) =>
        workbookSaveStateConflictAnchorIdentity(anchor),
      ),
    ).toEqual([
      "record-a\u0000timeline.activity_synopsis_text\u00007",
      "record-a\u0000timeline.activity_synopsis_text\u00009",
      "record-b\u0000timeline.raw_activity_text\u00002",
    ]);
    expect(presentation.secondaryMessage).not.toContain("record-a");
    expect(presentation.secondaryMessage).not.toContain(
      "timeline.activity_synopsis_text",
    );
    expect(presentation.secondaryMessage).not.toContain("conflict-a");
    expect(presentation.secondaryMessage).not.toContain("/api/v1");
  });
});

it("normalizes only authorized never-dispatched head creates without changing replay identity", () => {
  const queue = createQueue();
  const first = expectAccepted(
    queue.admit(
      createUnit({ clientTxnId: "first", rowKey: "draft-1", order: 1 }),
    ),
  );
  const later = expectAccepted(
    queue.admit(
      createUnit({ clientTxnId: "later", rowKey: "draft-2", order: 2 }),
    ),
  );
  expect(queue.prepareUnsentCreate(later.id, {})).toBe(false);
  queue.setDispatchGuard(() => false);
  expect(queue.prepareUnsentCreate(first.id, {})).toBe(false);
  queue.setDispatchGuard(() => true);
  queue.pauseForAuthRecovery();
  expect(queue.prepareUnsentCreate(first.id, {})).toBe(false);
  queue.resumeAfterAuthRecovery();
  expect(
    queue.prepareUnsentCreate(first.id, { client_txn_id: "must-not-rekey" }),
  ).toBe(true);
  const captured = queue.markDispatched(first.id);
  expect(captured?.payloadIntent).toEqual({ client_txn_id: "first" });
  expect(
    queue.prepareUnsentCreate(first.id, {
      "timeline.activity_synopsis_text": "B",
    }),
  ).toBe(false);
  queue.settleDispatched({
    ok: false,
    status: 503,
    error: { code: "retryable", message: "Uncertain", retryable: true },
  });
  expect(queue.prepareUnsentCreate(first.id, {})).toBe(false);
  expect(queue.markDispatched(first.id)?.identity).toEqual(captured?.identity);
});
