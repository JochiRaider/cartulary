import { isFailureCode } from "../../../shared/publicError";
import type { SheetRef } from "../../../shared/sheetRef";
import type { WorkbookOperationFailure } from "../../mutations/workbookOperationOutcome";
import {
  type PendingReplaySettlementCode,
  refusesSubmittedValue,
  workbookEditRecoveryPresentation,
} from "../../utils/workbookEditRecoveryPresentation";
import {
  parseSameFieldConflictFields,
  type SameFieldConflictFields,
} from "../workbookConflictModel";

export const pendingReplayCapacity = 64;

export type PendingReplayKind = "create" | "patch";
export type PendingReplaySource = "autosave" | "paste";
export type PendingReplayStatus = "queued" | "in_flight";
export type PendingReplayPayloadIntent = Record<string, unknown>;
export type PendingReplayPrimarySaveState = "Conflict" | "Saved" | "Syncing";
export type WorkbookSaveStatePrimaryLabel = PendingReplayPrimarySaveState;
export type WorkbookSaveStateSecondaryKind =
  | "auth_paused"
  | "overflow"
  | "queued"
  | "replay_halted"
  | "same_field_conflict";

export type PendingReplayScope = {
  incidentId: string;
  clientInstanceId: string;
};

export type PendingReplayPresentationHint = {
  sheetRef?: SheetRef;
  label?: string;
  recordType?: string;
  sortRank?: number;
  visibleRowIndex?: number;
};

export type PendingReplayOperationClass =
  | "conflict_resolution"
  | "destructive"
  | "hot_path"
  | "non_hot_path";

export type PendingReplayUnitBase = {
  id: string;
  kind: PendingReplayKind;
  source: PendingReplaySource;
  incidentId: string;
  clientInstanceId: string;
  viewSchemaId: string;
  rowKey: string;
  recordId: string | null;
  payloadIntent: PendingReplayPayloadIntent;
  clientTxnId: string;
  coalesceKey: string;
  enqueueOrder: number;
  presentationHint?: PendingReplayPresentationHint;
};

export type PendingReplayUnitInput = PendingReplayUnitBase & {
  mutationSignature?: string;
  operationClass?: PendingReplayOperationClass;
  status?: PendingReplayStatus;
};

export type PendingReplayCanonicalChange = Record<string, unknown> & {
  field_key: string;
};

export type PendingReplayCreateIdentity = {
  kind: "create";
  route_scope: {
    incident_id: string;
    view_schema_id: string;
  };
  client_txn_id: string;
};

export type PendingReplayPatchIdentity = {
  kind: "patch";
  route_scope: {
    record_id: string;
  };
  record_id: string;
  client_txn_id: string;
  view_schema_id: string;
  base_row_version: number | null;
  changes: PendingReplayCanonicalChange[];
};

export type PendingReplayMutationIdentity =
  | PendingReplayCreateIdentity
  | PendingReplayPatchIdentity;

export type PendingReplayUnitState = PendingReplayUnitBase & {
  mutationSignature: string;
  operationClass: PendingReplayOperationClass;
  status: PendingReplayStatus;
  identity: PendingReplayMutationIdentity;
};

/**
 * A settled replay failure. `code` is the queue's settlement classification;
 * `publicCode` is the decoded server code, when one exists, typed from the
 * generated operation bindings.
 */
export type PendingReplayPublicError = {
  code: PendingReplaySettlementCode;
  publicCode?: WorkbookOperationFailure["publicCode"];
  message?: string;
  retryable?: boolean;
  conflict?: PendingReplayPublicSameFieldConflict;
  details?: Record<string, unknown>;
};

export type PendingReplayPublicSameFieldConflict = SameFieldConflictFields;

type PendingReplayPublicResult =
  | {
      ok: true;
      row: {
        record_id: string;
        row_version: number;
      };
      change_set_id?: string;
      followOnCreatePatches?: Readonly<
        Record<string, PendingReplayPayloadIntent | null>
      >;
    }
  | {
      ok: false;
      status: number;
      error: PendingReplayPublicError;
    };

export type PendingReplayPublicAnchor =
  | {
      kind: "cell";
      record_id: string | null;
      field_key: string;
    }
  | {
      kind: "mutation";
      client_txn_id: string;
      route_scope: PendingReplayMutationIdentity;
    }
  | {
      kind: "record";
      record_id: string | null;
    }
  | {
      kind: "surface";
    };

export type PendingReplaySameFieldConflict = {
  sheetRef?: SheetRef;
  key: string;
  conflict_token: string;
  record_id: string;
  field_key: string;
  conflict_resolution_class: string;
  base_row_version: number;
  current_row_version: number;
  view_schema_id?: string;
};

export type WorkbookSaveStateConflictAnchor = {
  record_id: string;
  field_key: string;
  base_row_version: number;
  current_row_version?: number;
};

export function sameFieldConflictQueueKey(
  anchor: Pick<WorkbookSaveStateConflictAnchor, "field_key" | "record_id">,
): string {
  return `${anchor.record_id}:${anchor.field_key}`;
}

export function workbookSaveStateConflictAnchorIdentity(
  anchor: WorkbookSaveStateConflictAnchor,
): string {
  return `${anchor.record_id}\u0000${anchor.field_key}\u0000${anchor.base_row_version}`;
}

export type WorkbookSaveStateDerivationInput = {
  queuedCount: number;
  inFlightCount: number;
  authPaused?: boolean;
  refreshPaused?: boolean;
  pendingMutationCount?: number;
  halted?: PendingReplayHalt | null;
  overflow?: PendingReplayOverflow | null;
  sameFieldConflicts?: readonly PendingReplaySameFieldConflict[];
  localDraftConflicts?: readonly WorkbookSaveStateConflictAnchor[];
};

export type WorkbookSaveStatePresentation = {
  primaryLabel: WorkbookSaveStatePrimaryLabel;
  secondaryKind: WorkbookSaveStateSecondaryKind | null;
  secondaryMessage: string | null;
  conflictAnchors: WorkbookSaveStateConflictAnchor[];
};

export type PendingReplayHalt = {
  unit_id: string;
  error_code: PendingReplaySettlementCode;
  /** What to do about the blocked unit, for Recovery. */
  message: string;
  /**
   * Why the value was refused, for its cell. Only a validation failure states
   * a reason written for the analyst; every other failure leaves this null,
   * so no other server text reaches the halt.
   */
  rejection: string | null;
  anchor: PendingReplayPublicAnchor;
};

export type PendingReplayOverflow = {
  message: string;
  refused_unit_id: string;
  view_schema_id?: string;
};

export type PendingQueueSnapshot = {
  scope: PendingReplayScope;
  capacity: number;
  units: PendingReplayUnitState[];
  queuedCount: number;
  inFlightCount: number;
  halted: PendingReplayHalt | null;
  authPaused: boolean;
  overflow: PendingReplayOverflow | null;
  sameFieldConflicts: PendingReplaySameFieldConflict[];
  primarySaveStateInput: PendingReplayPrimarySaveState;
  saveStatePresentation: WorkbookSaveStatePresentation;
};

/** Presentation facts exclude executable units and their captured payloads. */
export type PendingQueueStatusFacts = Readonly<
  Pick<
    PendingQueueSnapshot,
    "queuedCount" | "inFlightCount" | "halted" | "authPaused" | "overflow"
  >
> & { readonly sameFieldConflicts: readonly PendingReplaySameFieldConflict[] };

type PendingUnitFact = Readonly<
  Pick<PendingReplayUnitState, "id" | "status" | "enqueueOrder">
>;

/**
 * What the queue knows about one committed cell. Its write is waiting
 * (`pending`); or the server rejected the write that carried it and replay is
 * halted on it (`rejected`); or the full queue refused it, so nothing will
 * send it until its analyst edits or discards the cell (`refused`).
 * `submitted` holds the value of a scalar change and is null for an action
 * payload. A same-field conflict leaves the queue and is not here.
 */
export type PendingCellWriteFact = Readonly<{
  viewSchemaId: string;
  recordId: string;
  fieldKey: string;
  unitId: string;
  state: "pending" | "rejected" | "refused";
  message: string | null;
  submitted: Readonly<{ value: unknown }> | null;
}>;

export function pendingCellWriteKey(
  viewSchemaId: string,
  recordId: string,
  fieldKey: string,
): string {
  return `${viewSchemaId}\u0000${recordId}\u0000${fieldKey}`;
}

/** Whether a key of `pendingCellWriteKey` names a cell of the surface. */
export function pendingCellWriteKeyIsOn(
  key: string,
  viewSchemaId: string,
): boolean {
  return key.startsWith(`${viewSchemaId}\u0000`);
}

/**
 * The changes a halted patch unit's rejection is shown on: the one the
 * failure names when the unit carries it, otherwise every change it carries.
 * An uncertain transaction is not a rejection of the value.
 */
function rejectedChanges(
  unit: PendingReplayUnitState,
  halted: PendingReplayHalt,
): readonly PendingReplayCanonicalChange[] {
  if (
    unit.identity.kind !== "patch" ||
    halted.error_code === "client_txn_conflict"
  )
    return [];
  const changes = unit.identity.changes;
  const named =
    halted.anchor.kind === "cell" &&
    (halted.anchor.record_id === null ||
      halted.anchor.record_id === unit.recordId)
      ? halted.anchor.field_key
      : null;
  const namedChanges = changes.filter((change) => change.field_key === named);
  return namedChanges.length > 0 ? namedChanges : changes;
}

/** One fact for each cell a patch unit writes, by `pendingCellWriteKey`. */
function patchCellFacts(
  unit: PendingReplayUnitState,
  state: PendingCellWriteFact["state"],
  message: string | null,
): ReadonlyMap<string, PendingCellWriteFact> {
  const facts = new Map<string, PendingCellWriteFact>();
  const { recordId } = unit;
  if (unit.identity.kind !== "patch" || recordId === null) return facts;
  for (const change of unit.identity.changes) {
    if (change.field_key === "") continue;
    facts.set(
      pendingCellWriteKey(unit.viewSchemaId, recordId, change.field_key),
      Object.freeze({
        viewSchemaId: unit.viewSchemaId,
        recordId,
        fieldKey: change.field_key,
        unitId: unit.id,
        state,
        message,
        submitted: Object.hasOwn(change, "value")
          ? Object.freeze({ value: change.value })
          : null,
      }),
    );
  }
  return facts;
}

/** The wording for a rejected value whose failure states no reason. */
export const unexplainedRejectionMessage = "This edit was not saved.";

type PendingCellIdentity = {
  readonly viewSchemaId: string;
  readonly recordId: string;
  readonly fieldKey: string;
};

/** The rejected write replay is halted on for one cell, if there is one. */
export function rejectedCellWrite(
  facts: ReadonlyMap<string, PendingCellWriteFact>,
  cell: PendingCellIdentity,
): PendingCellWriteFact | null {
  const fact = facts.get(
    pendingCellWriteKey(cell.viewSchemaId, cell.recordId, cell.fieldKey),
  );
  return fact?.state === "rejected" ? fact : null;
}

/** Whether a cell's write waits for its analyst, and not for the server. */
export function cellWriteAwaitsAnalyst(
  facts: ReadonlyMap<string, PendingCellWriteFact>,
  cell: PendingCellIdentity,
): boolean {
  const fact = facts.get(
    pendingCellWriteKey(cell.viewSchemaId, cell.recordId, cell.fieldKey),
  );
  return fact !== undefined && fact.state !== "pending";
}

/**
 * True when a change would send the value its cell's rejection refused. An
 * action payload is new work each time and never matches.
 */
export function resubmitsRejectedValue(
  fact: PendingCellWriteFact,
  change: Readonly<Record<string, unknown>>,
): boolean {
  return (
    fact.submitted !== null &&
    Object.hasOwn(change, "value") &&
    stableStringify(fact.submitted.value) === stableStringify(change.value)
  );
}

type PendingRejectedChangeWithdrawal =
  | {
      withdrawn: false;
      reason: "invalid_client_txn_id" | "not_rejected";
    }
  | {
      withdrawn: true;
      /** The halted unit before the change left it. */
      unit: PendingReplayUnitState;
      /** The unit as it stays queued; null when this was its last change. */
      remaining: PendingReplayUnitState | null;
      /** True while another rejected change still halts replay on the unit. */
      halted: boolean;
    };

export type PendingQueueAdmissionResult =
  | {
      accepted: true;
      status: "accepted";
      unit: PendingReplayUnitState;
      snapshot: PendingQueueSnapshot;
    }
  | {
      accepted: true;
      status: "coalesced";
      coalescedIntoUnitId: string;
      unit: PendingReplayUnitState;
      snapshot: PendingQueueSnapshot;
    }
  | {
      accepted: false;
      status: "duplicate";
      refusedReason: "duplicate";
      unit: PendingReplayUnitState;
      snapshot: PendingQueueSnapshot;
    }
  | {
      accepted: false;
      status: "refused";
      refusedReason: "capacity" | "scope_mismatch" | "runtime_retired";
      refusedUnit: PendingReplayUnitState;
      primarySaveStateInput: PendingReplayPrimarySaveState;
      overflowMessage: string | null;
      snapshot: PendingQueueSnapshot;
    };

type PendingReplayDispatch = {
  unit: PendingReplayUnitState;
  identity: PendingReplayMutationIdentity;
  payloadIntent: PendingReplayPayloadIntent;
  snapshot: PendingQueueSnapshot;
};

export type PendingReplaySettlement =
  | {
      outcome: "auth_paused";
      unit: PendingReplayUnitState;
      snapshot: PendingQueueSnapshot;
    }
  | {
      outcome: "halted";
      unit: PendingReplayUnitState;
      halt: PendingReplayHalt;
      snapshot: PendingQueueSnapshot;
    }
  | {
      outcome: "no_dispatched_unit";
      snapshot: PendingQueueSnapshot;
    }
  | {
      outcome: "retryable_failure";
      unit: PendingReplayUnitState;
      snapshot: PendingQueueSnapshot;
    }
  | {
      outcome: "same_field_conflict";
      unit: PendingReplayUnitState;
      conflict: PendingReplaySameFieldConflict;
      snapshot: PendingQueueSnapshot;
    }
  | {
      outcome: "success";
      unit: PendingReplayUnitState;
      acknowledgedFollowOnUnits?: readonly PendingReplayUnitState[];
      row: {
        record_id: string;
        row_version: number;
      };
      snapshot: PendingQueueSnapshot;
    };

export type PendingReplayRecoveryRefusal =
  | "in_flight"
  | "invalid_client_txn_id"
  | "not_halted"
  | "same_client_txn_id"
  | "unsupported_error"
  | "wrong_unit";

type PendingReplayRetryRecoveryResult =
  | {
      recovered: true;
      status: "retried";
      unit: PendingReplayUnitState;
      snapshot: PendingQueueSnapshot;
    }
  | {
      recovered: false;
      status: "refused";
      reason: PendingReplayRecoveryRefusal;
      snapshot: PendingQueueSnapshot;
    };

type PendingReplayDiscardRecoveryResult =
  | {
      recovered: true;
      status: "discarded";
      unit: PendingReplayUnitState;
      snapshot: PendingQueueSnapshot;
    }
  | {
      recovered: false;
      status: "refused";
      reason: Exclude<
        PendingReplayRecoveryRefusal,
        "invalid_client_txn_id" | "same_client_txn_id" | "unsupported_error"
      >;
      snapshot: PendingQueueSnapshot;
    };

function isRecord(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function stableJSONValue(value: unknown): unknown {
  if (Array.isArray(value)) {
    return value.map((entry) => stableJSONValue(entry));
  }
  if (!isRecord(value)) {
    return value;
  }
  return stableJSONRecord(value);
}

function stableJSONRecord(
  value: Readonly<Record<string, unknown>>,
): Record<string, unknown> {
  const output: Record<string, unknown> = {};
  for (const key of Object.keys(value).sort()) {
    output[key] = stableJSONValue(value[key]);
  }
  return output;
}

function cloneJSONRecord(
  value: Record<string, unknown>,
): Record<string, unknown> {
  return stableJSONRecord(value);
}

function clonePresentationHint(
  value: PendingReplayPresentationHint,
): PendingReplayPresentationHint {
  return {
    ...value,
    ...(value.sheetRef === undefined
      ? {}
      : { sheetRef: { ...value.sheetRef } }),
  };
}

function stableStringify(value: unknown): string {
  return JSON.stringify(stableJSONValue(value));
}

// Dedup queued autosaves by the logical mutation payload, not per-request metadata.
export function buildStableMutationSignature(payload: unknown): string {
  if (!isRecord(payload)) {
    return JSON.stringify(payload);
  }

  const {
    client_txn_id: _clientTxnID,
    base_row_version: _baseRowVersion,
    ...stablePayload
  } = payload;
  return stableStringify(stablePayload);
}

function mergePendingCollectionActionPayload(
  existing: unknown,
  next: unknown,
): unknown {
  if (
    isRecord(existing) &&
    isRecord(next) &&
    existing.kind === "collection_actions_v1" &&
    next.kind === "collection_actions_v1" &&
    Array.isArray(existing.actions) &&
    Array.isArray(next.actions)
  ) {
    return {
      kind: "collection_actions_v1",
      actions: [...existing.actions, ...next.actions],
    };
  }
  return next;
}

function mergePendingReplayPayload(
  existing: PendingReplayPayloadIntent,
  next: PendingReplayPayloadIntent,
  kind: PendingReplayKind,
): PendingReplayPayloadIntent {
  if (kind === "create") {
    const merged: PendingReplayPayloadIntent = { ...existing };
    for (const [key, value] of Object.entries(next)) {
      if (key === "client_txn_id") {
        continue;
      }
      merged[key] = mergePendingCollectionActionPayload(merged[key], value);
    }
    return merged;
  }

  const existingChanges = Array.isArray(existing.changes)
    ? existing.changes.filter(isRecord)
    : [];
  const nextChanges = Array.isArray(next.changes)
    ? next.changes.filter(isRecord)
    : [];
  const mergedByField = new Map<string, Record<string, unknown>>();
  for (const change of existingChanges) {
    const fieldKey = change.field_key;
    if (typeof fieldKey === "string") {
      mergedByField.set(fieldKey, { ...change });
    }
  }
  for (const change of nextChanges) {
    const fieldKey = change.field_key;
    if (typeof fieldKey !== "string") {
      continue;
    }
    const existingChange = mergedByField.get(fieldKey);
    if (
      existingChange &&
      "action_payload" in existingChange &&
      "action_payload" in change
    ) {
      mergedByField.set(fieldKey, {
        ...existingChange,
        action_payload: mergePendingCollectionActionPayload(
          existingChange.action_payload,
          change.action_payload,
        ),
      });
      continue;
    }
    mergedByField.set(fieldKey, { ...change });
  }
  return {
    ...existing,
    changes: Array.from(mergedByField.values()).sort((left, right) =>
      String(left.field_key).localeCompare(String(right.field_key)),
    ),
  };
}

function canonicalizePendingReplayChanges(
  payloadIntent: PendingReplayPayloadIntent,
): PendingReplayCanonicalChange[] {
  const rawChanges = Array.isArray(payloadIntent.changes)
    ? payloadIntent.changes.filter(isRecord)
    : [];
  return rawChanges
    .map((change) => {
      const canonical = stableJSONRecord(change);
      return {
        ...canonical,
        field_key: typeof change.field_key === "string" ? change.field_key : "",
      };
    })
    .sort((left, right) => left.field_key.localeCompare(right.field_key));
}

function buildPendingReplayMutationIdentity(
  unit: Pick<
    PendingReplayUnitState,
    | "clientTxnId"
    | "incidentId"
    | "kind"
    | "payloadIntent"
    | "recordId"
    | "viewSchemaId"
  >,
): PendingReplayMutationIdentity {
  if (unit.kind === "create") {
    return {
      kind: "create",
      route_scope: {
        incident_id: unit.incidentId,
        view_schema_id: unit.viewSchemaId,
      },
      client_txn_id: unit.clientTxnId,
    };
  }

  const baseRowVersion = unit.payloadIntent.base_row_version;
  return {
    kind: "patch",
    route_scope: {
      record_id: unit.recordId ?? "",
    },
    record_id: unit.recordId ?? "",
    client_txn_id: unit.clientTxnId,
    view_schema_id: unit.viewSchemaId,
    base_row_version:
      typeof baseRowVersion === "number" ? baseRowVersion : null,
    changes: canonicalizePendingReplayChanges(unit.payloadIntent),
  };
}

function cloneIdentity(
  identity: PendingReplayMutationIdentity,
): PendingReplayMutationIdentity {
  if (identity.kind === "create") {
    return {
      kind: "create",
      route_scope: { ...identity.route_scope },
      client_txn_id: identity.client_txn_id,
    };
  }
  return {
    kind: "patch",
    route_scope: { ...identity.route_scope },
    record_id: identity.record_id,
    client_txn_id: identity.client_txn_id,
    view_schema_id: identity.view_schema_id,
    base_row_version: identity.base_row_version,
    changes: identity.changes.map((change) => ({
      ...cloneJSONRecord(change),
      field_key: change.field_key,
    })),
  };
}

function cloneUnit(unit: PendingReplayUnitState): PendingReplayUnitState {
  const output: PendingReplayUnitState = {
    id: unit.id,
    kind: unit.kind,
    source: unit.source,
    incidentId: unit.incidentId,
    clientInstanceId: unit.clientInstanceId,
    viewSchemaId: unit.viewSchemaId,
    rowKey: unit.rowKey,
    recordId: unit.recordId,
    payloadIntent: cloneJSONRecord(unit.payloadIntent),
    clientTxnId: unit.clientTxnId,
    mutationSignature: unit.mutationSignature,
    coalesceKey: unit.coalesceKey,
    enqueueOrder: unit.enqueueOrder,
    operationClass: unit.operationClass,
    status: unit.status,
    identity: cloneIdentity(unit.identity),
  };
  if (unit.presentationHint !== undefined) {
    output.presentationHint = clonePresentationHint(unit.presentationHint);
  }
  return output;
}

function normalizeUnit(input: PendingReplayUnitInput): PendingReplayUnitState {
  const unit: PendingReplayUnitState = {
    id: input.id,
    kind: input.kind,
    source: input.source,
    incidentId: input.incidentId,
    clientInstanceId: input.clientInstanceId,
    viewSchemaId: input.viewSchemaId,
    rowKey: input.rowKey,
    recordId: input.recordId,
    payloadIntent:
      input.kind === "create"
        ? Object.fromEntries(
            Object.entries(input.payloadIntent).filter(
              ([key]) => key !== "client_txn_id",
            ),
          )
        : {
            base_row_version:
              typeof input.payloadIntent.base_row_version === "number"
                ? input.payloadIntent.base_row_version
                : null,
            changes: canonicalizePendingReplayChanges(input.payloadIntent),
          },
    clientTxnId: input.clientTxnId,
    mutationSignature:
      input.mutationSignature ??
      buildStableMutationSignature(input.payloadIntent),
    coalesceKey: input.coalesceKey,
    enqueueOrder: input.enqueueOrder,
    operationClass: input.operationClass ?? "hot_path",
    status: input.status ?? "queued",
    identity: {
      kind: "create",
      route_scope: {
        incident_id: input.incidentId,
        view_schema_id: input.viewSchemaId,
      },
      client_txn_id: input.clientTxnId,
    },
  };
  if (input.presentationHint !== undefined) {
    unit.presentationHint = clonePresentationHint(input.presentationHint);
  }
  unit.identity = buildPendingReplayMutationIdentity(unit);
  return unit;
}

function cloneHalt(value: PendingReplayHalt): PendingReplayHalt {
  return {
    unit_id: value.unit_id,
    error_code: value.error_code,
    message: value.message,
    rejection: value.rejection,
    anchor: cloneAnchor(value.anchor),
  };
}

function cloneAnchor(
  anchor: PendingReplayPublicAnchor,
): PendingReplayPublicAnchor {
  if (anchor.kind === "cell") {
    return {
      kind: "cell",
      record_id: anchor.record_id,
      field_key: anchor.field_key,
    };
  }
  if (anchor.kind === "mutation") {
    return {
      kind: "mutation",
      client_txn_id: anchor.client_txn_id,
      route_scope: cloneIdentity(anchor.route_scope),
    };
  }
  if (anchor.kind === "record") {
    return {
      kind: "record",
      record_id: anchor.record_id,
    };
  }
  return { kind: "surface" };
}

function cloneConflict(
  value: PendingReplaySameFieldConflict,
): PendingReplaySameFieldConflict {
  return {
    ...(value.sheetRef === undefined
      ? {}
      : { sheetRef: { ...value.sheetRef } }),
    key: value.key,
    conflict_token: value.conflict_token,
    record_id: value.record_id,
    field_key: value.field_key,
    conflict_resolution_class: value.conflict_resolution_class,
    base_row_version: value.base_row_version,
    current_row_version: value.current_row_version,
    ...(value.view_schema_id === undefined
      ? {}
      : { view_schema_id: value.view_schema_id }),
  };
}

function cloneOverflow(value: PendingReplayOverflow): PendingReplayOverflow {
  return {
    message: value.message,
    refused_unit_id: value.refused_unit_id,
    ...(value.view_schema_id === undefined
      ? {}
      : { view_schema_id: value.view_schema_id }),
  };
}

function conflictAnchorFromSameFieldConflict(
  conflict: PendingReplaySameFieldConflict,
): WorkbookSaveStateConflictAnchor {
  return {
    record_id: conflict.record_id,
    field_key: conflict.field_key,
    base_row_version: conflict.base_row_version,
    current_row_version: conflict.current_row_version,
  };
}

function cloneSaveStateConflictAnchor(
  anchor: WorkbookSaveStateConflictAnchor,
): WorkbookSaveStateConflictAnchor {
  const output: WorkbookSaveStateConflictAnchor = {
    record_id: anchor.record_id,
    field_key: anchor.field_key,
    base_row_version: anchor.base_row_version,
  };
  if (anchor.current_row_version !== undefined) {
    output.current_row_version = anchor.current_row_version;
  }
  return output;
}

function normalizeSaveStateConflictAnchors(
  value: readonly WorkbookSaveStateConflictAnchor[] | undefined,
): WorkbookSaveStateConflictAnchor[] {
  return (value ?? []).map((anchor) => cloneSaveStateConflictAnchor(anchor));
}

function dedupeSaveStateConflictAnchors(
  value: readonly WorkbookSaveStateConflictAnchor[],
): WorkbookSaveStateConflictAnchor[] {
  const seen = new Set<string>();
  const output: WorkbookSaveStateConflictAnchor[] = [];
  for (const anchor of value) {
    const identity = workbookSaveStateConflictAnchorIdentity(anchor);
    if (seen.has(identity)) {
      continue;
    }
    seen.add(identity);
    output.push(anchor);
  }
  return output;
}

function sameFieldConflictSecondaryMessage(conflictCount: number): string {
  return conflictCount === 1
    ? "1 same-field conflict needs review."
    : `${conflictCount} same-field conflicts need review.`;
}

export function deriveWorkbookSaveState(
  input: WorkbookSaveStateDerivationInput,
): WorkbookSaveStatePresentation {
  const sameFieldConflictAnchors = (input.sameFieldConflicts ?? []).map(
    (conflict) => conflictAnchorFromSameFieldConflict(conflict),
  );
  const conflictAnchors = dedupeSaveStateConflictAnchors([
    ...sameFieldConflictAnchors,
    ...normalizeSaveStateConflictAnchors(input.localDraftConflicts),
  ]);

  if (input.halted?.error_code === "client_txn_conflict") {
    return {
      primaryLabel: "Conflict",
      secondaryKind: "replay_halted",
      secondaryMessage: input.halted.message,
      conflictAnchors,
    };
  }

  if (input.overflow !== null && input.overflow !== undefined) {
    return {
      primaryLabel: "Conflict",
      secondaryKind: "overflow",
      secondaryMessage: input.overflow.message,
      conflictAnchors,
    };
  }

  if (conflictAnchors.length > 0) {
    return {
      primaryLabel: "Conflict",
      secondaryKind: "same_field_conflict",
      secondaryMessage: sameFieldConflictSecondaryMessage(
        conflictAnchors.length,
      ),
      conflictAnchors,
    };
  }

  if (input.halted !== null && input.halted !== undefined) {
    return {
      primaryLabel: "Conflict",
      secondaryKind: "replay_halted",
      secondaryMessage: input.halted.message,
      conflictAnchors,
    };
  }

  if (input.authPaused === true) {
    return {
      primaryLabel: "Syncing",
      secondaryKind: "auth_paused",
      secondaryMessage:
        input.queuedCount + input.inFlightCount > 0
          ? "Sign in again to send the waiting edits."
          : "Sign in again to continue the waiting work.",
      conflictAnchors,
    };
  }

  if (input.refreshPaused === true) {
    return {
      primaryLabel: "Syncing",
      secondaryKind: "queued",
      secondaryMessage:
        input.queuedCount + input.inFlightCount > 0
          ? "Queued edits are waiting for workbook refresh."
          : "Pending work is waiting for workbook refresh.",
      conflictAnchors,
    };
  }

  const pendingMutationCount = input.pendingMutationCount ?? 0;
  const activeMutationCount =
    input.queuedCount + input.inFlightCount + pendingMutationCount;
  if (activeMutationCount > 0) {
    return {
      primaryLabel: "Syncing",
      secondaryKind: "queued",
      secondaryMessage:
        input.queuedCount + input.inFlightCount > 0
          ? "Edits are waiting to be sent."
          : "Workbook edits are syncing.",
      conflictAnchors,
    };
  }

  return {
    primaryLabel: "Saved",
    secondaryKind: null,
    secondaryMessage: null,
    conflictAnchors,
  };
}

function stringDetail(
  details: Record<string, unknown> | undefined,
  keys: string[],
): string | null {
  if (details === undefined) {
    return null;
  }
  for (const key of keys) {
    const value = details[key];
    if (typeof value === "string" && value.trim() !== "") {
      return value;
    }
  }
  return null;
}

function failureAnchor(
  unit: PendingReplayUnitState,
  error: PendingReplayPublicError,
): PendingReplayPublicAnchor {
  const details = error.details;
  const fieldKey = stringDetail(details, ["field_key", "field", "fieldKey"]);
  const recordId =
    stringDetail(details, ["record_id", "recordId"]) ?? unit.recordId;

  if (fieldKey !== null) {
    return {
      kind: "cell",
      record_id: recordId,
      field_key: fieldKey,
    };
  }
  if (error.publicCode === "row_version_conflict") {
    return {
      kind: "record",
      record_id: recordId,
    };
  }
  return {
    kind: "mutation",
    client_txn_id: unit.clientTxnId,
    route_scope: cloneIdentity(unit.identity),
  };
}

function sameFieldConflictAnchor(
  error: PendingReplayPublicError,
  viewSchemaId: string,
  sheetRef?: SheetRef,
): PendingReplaySameFieldConflict | null {
  const conflict = parseSameFieldConflictFields(error.conflict);
  if (conflict === null) {
    return null;
  }
  return {
    ...(sheetRef === undefined ? {} : { sheetRef: { ...sheetRef } }),
    key: sameFieldConflictQueueKey(conflict),
    conflict_token: conflict.conflict_token,
    record_id: conflict.record_id,
    field_key: conflict.field_key,
    conflict_resolution_class: conflict.conflict_resolution_class,
    base_row_version: conflict.base_row_version,
    current_row_version: conflict.current_row_version,
    view_schema_id: viewSchemaId,
  };
}

function isRetryableStatus(status: number): boolean {
  return status === 0 || status === 408 || status === 425 || status >= 500;
}

/** Drivers report authentication and access loss with their 401/403 settlement statuses. */
function isAuthFailure(status: number): boolean {
  return status === 401 || status === 403;
}

function shouldRetryPendingFailure(
  status: number,
  error: PendingReplayPublicError,
): boolean {
  if (isRetryableStatus(status)) {
    return true;
  }
  return (
    error.retryable === true &&
    error.code !== "client_txn_conflict" &&
    error.code !== "same_field_conflict" &&
    !isFailureCode(error.publicCode, [
      "invalid_mutation_payload",
      "row_version_conflict",
    ])
  );
}

type PendingReplayCoalescingUnit = {
  readonly status: PendingReplayStatus;
  readonly operationClass: PendingReplayOperationClass;
  readonly kind: PendingReplayKind;
  readonly incidentId: string;
  readonly clientInstanceId: string;
  readonly coalesceKey: string;
  readonly recordId: string | null;
};

function canCoalescePendingReplayUnits(
  existing: PendingReplayCoalescingUnit,
  next: PendingReplayCoalescingUnit,
): boolean {
  if (
    existing.status !== "queued" ||
    existing.operationClass !== "hot_path" ||
    next.operationClass !== "hot_path" ||
    existing.kind !== next.kind ||
    existing.incidentId !== next.incidentId ||
    existing.clientInstanceId !== next.clientInstanceId ||
    existing.coalesceKey !== next.coalesceKey
  ) {
    return false;
  }
  return (
    next.kind === "create" ||
    (next.recordId !== null && existing.recordId === next.recordId)
  );
}

class WorkbookPendingQueueState {
  readonly scope: PendingReplayScope;

  private units: PendingReplayUnitState[] = [];
  private readonly dispatchedUnits = new WeakSet<PendingReplayUnitState>();
  private readonly boundaryUnits = new WeakSet<PendingReplayUnitState>();
  private dispatchGuard: (unit: PendingReplayUnitState) => boolean = () => true;
  private halted: PendingReplayHalt | null = null;
  private authPaused = false;
  private lifecycle:
    | "open"
    | "closed"
    | "reopened_with_retained_work"
    | "retired" = "open";
  private overflow: PendingReplayOverflow | null = null;
  /** By `pendingCellWriteKey`, until the cell's next edit or its discard. */
  private readonly refusedCellWrites = new Map<string, PendingCellWriteFact>();
  private sameFieldConflicts: readonly PendingReplaySameFieldConflict[] = [];
  private statusObservation: {
    readonly source: PendingQueueStatusFacts;
    readonly snapshot: PendingQueueStatusFacts;
  } | null = null;
  private pendingUnitObservation: readonly PendingUnitFact[] = [];
  private cellWriteObservation: {
    readonly signature: string;
    readonly facts: ReadonlyMap<string, PendingCellWriteFact>;
  } = { signature: "", facts: new Map() };

  constructor(scope: PendingReplayScope) {
    this.scope = { ...scope };
  }

  sealPending(): void {
    for (const unit of this.units) this.boundaryUnits.add(unit);
  }

  setDispatchGuard(guard: (unit: PendingReplayUnitState) => boolean): void {
    this.dispatchGuard = guard;
  }

  snapshot(): PendingQueueSnapshot {
    const queuedCount = this.units.filter(
      (unit) => unit.status === "queued",
    ).length;
    const inFlightCount = this.units.filter(
      (unit) => unit.status === "in_flight",
    ).length;
    const saveStatePresentation = deriveWorkbookSaveState({
      authPaused: this.authPaused,
      halted: this.halted,
      overflow: this.overflow,
      sameFieldConflicts: this.sameFieldConflicts,
      queuedCount,
      inFlightCount,
    });
    return {
      scope: { ...this.scope },
      capacity: pendingReplayCapacity,
      units: this.units.map((unit) => cloneUnit(unit)),
      queuedCount,
      inFlightCount,
      halted: this.halted === null ? null : cloneHalt(this.halted),
      authPaused: this.authPaused,
      overflow: this.overflow === null ? null : cloneOverflow(this.overflow),
      sameFieldConflicts: this.sameFieldConflicts.map((conflict) =>
        cloneConflict(conflict),
      ),
      primarySaveStateInput: saveStatePresentation.primaryLabel,
      saveStatePresentation: {
        primaryLabel: saveStatePresentation.primaryLabel,
        secondaryKind: saveStatePresentation.secondaryKind,
        secondaryMessage: saveStatePresentation.secondaryMessage,
        conflictAnchors: saveStatePresentation.conflictAnchors.map((anchor) =>
          cloneSaveStateConflictAnchor(anchor),
        ),
      },
    };
  }

  statusFacts(): PendingQueueStatusFacts {
    const source: PendingQueueStatusFacts = {
      queuedCount: this.units.filter((unit) => unit.status === "queued").length,
      inFlightCount: this.units.filter((unit) => unit.status === "in_flight")
        .length,
      halted: this.halted,
      authPaused: this.authPaused,
      overflow: this.overflow,
      sameFieldConflicts: this.sameFieldConflicts,
    };
    const observation = this.statusObservation;
    const previous = observation?.source;
    if (
      previous &&
      previous.queuedCount === source.queuedCount &&
      previous.inFlightCount === source.inFlightCount &&
      previous.halted === source.halted &&
      previous.authPaused === source.authPaused &&
      previous.overflow === source.overflow &&
      previous.sameFieldConflicts === source.sameFieldConflicts
    )
      return observation.snapshot;
    const snapshot: PendingQueueStatusFacts = Object.freeze({
      ...source,
      halted: source.halted === null ? null : cloneHalt(source.halted),
      overflow:
        source.overflow === null ? null : cloneOverflow(source.overflow),
      sameFieldConflicts: Object.freeze(
        source.sameFieldConflicts.map(cloneConflict),
      ),
    });
    this.statusObservation = { source, snapshot };
    return snapshot;
  }

  pendingUnitFacts(): readonly PendingUnitFact[] {
    if (
      this.units.length !== this.pendingUnitObservation.length ||
      this.units.some((unit, index) => {
        const previous = this.pendingUnitObservation[index];
        return (
          previous?.id !== unit.id ||
          previous.status !== unit.status ||
          previous.enqueueOrder !== unit.enqueueOrder
        );
      })
    )
      this.pendingUnitObservation = Object.freeze(
        this.units.map(({ id, status, enqueueOrder }) =>
          Object.freeze({ id, status, enqueueOrder }),
        ),
      );
    return this.pendingUnitObservation;
  }

  /** Per-cell state of queued, refused and rejected patch writes. */
  cellWriteFacts(): ReadonlyMap<string, PendingCellWriteFact> {
    // A later unit's change to the same cell is the newer pending value, and
    // a refused one is newer than every write the queue already held.
    const facts = new Map<string, PendingCellWriteFact>();
    for (const unit of this.units)
      for (const [key, fact] of patchCellFacts(unit, "pending", null))
        facts.set(key, fact);
    for (const [key, fact] of this.refusedCellWrites) facts.set(key, fact);
    // The rejection blocks replay, so it stays on its cell over newer work.
    const halted = this.halted;
    const haltedUnit =
      halted === null
        ? undefined
        : this.units.find((unit) => unit.id === halted.unit_id);
    if (halted !== null && haltedUnit !== undefined) {
      const rejected = rejectedChanges(haltedUnit, halted);
      for (const [key, fact] of patchCellFacts(
        haltedUnit,
        "rejected",
        halted.rejection,
      ))
        if (rejected.some((change) => change.field_key === fact.fieldKey))
          facts.set(key, fact);
    }
    const signature = JSON.stringify(
      [...facts].map(([key, fact]) => [
        key,
        fact.unitId,
        fact.state,
        fact.message,
        fact.submitted,
      ]),
    );
    if (signature !== this.cellWriteObservation.signature)
      this.cellWriteObservation = { signature, facts };
    return this.cellWriteObservation.facts;
  }

  private isReplayBlocked(): boolean {
    return (
      this.authPaused ||
      this.lifecycle !== "open" ||
      this.halted !== null ||
      this.sameFieldConflicts.length > 0 ||
      this.units.some((unit) => unit.status === "in_flight")
    );
  }

  admit(input: PendingReplayUnitInput): PendingQueueAdmissionResult {
    this.overflow = null;
    const unit = normalizeUnit(input);
    if (
      this.lifecycle === "retired" ||
      unit.incidentId !== this.scope.incidentId ||
      unit.clientInstanceId !== this.scope.clientInstanceId
    ) {
      return {
        accepted: false,
        status: "refused",
        refusedReason:
          this.lifecycle === "retired" ? "runtime_retired" : "scope_mismatch",
        refusedUnit: cloneUnit(unit),
        primarySaveStateInput: this.snapshot().primarySaveStateInput,
        overflowMessage: null,
        snapshot: this.snapshot(),
      };
    }

    const latestForRow = [...this.units]
      .reverse()
      .find((candidate) => candidate.rowKey === unit.rowKey);
    const duplicate =
      latestForRow?.mutationSignature === unit.mutationSignature
        ? latestForRow
        : undefined;
    if (duplicate && !this.boundaryUnits.has(duplicate)) {
      this.endRefusals(unit);
      return {
        accepted: false,
        status: "duplicate",
        refusedReason: "duplicate",
        unit: cloneUnit(duplicate),
        snapshot: this.snapshot(),
      };
    }

    const lastUnit = this.units[this.units.length - 1];
    if (
      lastUnit !== undefined &&
      !this.boundaryUnits.has(lastUnit) &&
      !this.dispatchedUnits.has(lastUnit) &&
      canCoalescePendingReplayUnits(lastUnit, unit)
    ) {
      lastUnit.payloadIntent = mergePendingReplayPayload(
        lastUnit.payloadIntent,
        unit.payloadIntent,
        unit.kind,
      );
      lastUnit.mutationSignature = buildStableMutationSignature(
        lastUnit.payloadIntent,
      );
      lastUnit.identity = buildPendingReplayMutationIdentity(lastUnit);
      this.endRefusals(unit);
      return {
        accepted: true,
        status: "coalesced",
        coalescedIntoUnitId: lastUnit.id,
        unit: cloneUnit(lastUnit),
        snapshot: this.snapshot(),
      };
    }

    if (this.units.length >= pendingReplayCapacity) {
      this.overflow = {
        message: "Too many edits are waiting. This edit is not saved yet.",
        refused_unit_id: unit.id,
        view_schema_id: unit.viewSchemaId,
      };
      this.refuseCellWrites(unit, this.overflow.message);
      return {
        accepted: false,
        status: "refused",
        refusedReason: "capacity",
        refusedUnit: cloneUnit(unit),
        primarySaveStateInput: "Conflict",
        overflowMessage: this.overflow.message,
        snapshot: this.snapshot(),
      };
    }

    this.units.push(unit);
    this.endRefusals(unit);
    this.describeIncidentClosureWork();
    return {
      accepted: true,
      status: "accepted",
      unit: cloneUnit(unit),
      snapshot: this.snapshot(),
    };
  }

  /**
   * Keeps what a refused write would have stored, for its cells. A change the
   * queue already holds with the same value is not lost, so it stays pending.
   */
  private refuseCellWrites(
    unit: PendingReplayUnitState,
    message: string,
  ): void {
    const held = this.cellWriteFacts();
    for (const [key, fact] of patchCellFacts(unit, "refused", message)) {
      const waiting = held.get(key);
      if (
        waiting?.state === "pending" &&
        fact.submitted !== null &&
        stableStringify(waiting.submitted) === stableStringify(fact.submitted)
      )
        continue;
      this.refusedCellWrites.set(key, fact);
    }
  }

  /** A newer edit of these cells was taken, so their refusal is answered. */
  private endRefusals(unit: PendingReplayUnitState): void {
    for (const key of patchCellFacts(unit, "pending", null).keys())
      this.refusedCellWrites.delete(key);
  }

  /** The analyst discarded the value the full queue refused for one cell. */
  discardRefusedWrite(cell: PendingCellIdentity): boolean {
    return this.refusedCellWrites.delete(
      pendingCellWriteKey(cell.viewSchemaId, cell.recordId, cell.fieldKey),
    );
  }

  peekNextQueued(): PendingReplayDispatch | null {
    if (this.isReplayBlocked()) {
      return null;
    }
    const unit = this.units.find((candidate) => candidate.status === "queued");
    if (unit === undefined || !this.dispatchGuard(unit)) {
      return null;
    }
    return {
      unit: cloneUnit(unit),
      identity: cloneIdentity(unit.identity),
      payloadIntent: cloneJSONRecord(unit.payloadIntent),
      snapshot: this.snapshot(),
    };
  }

  wasDispatched(unitId: string): boolean {
    const unit = this.units.find((candidate) => candidate.id === unitId);
    return unit !== undefined && this.dispatchedUnits.has(unit);
  }

  /** The source owner verified that this unsent head needs no authoritative change. */
  settleUnchanged(unitId: string): PendingReplayUnitState | null {
    if (this.isReplayBlocked()) return null;
    const unit = this.units.find((candidate) => candidate.status === "queued");
    if (
      !unit ||
      unit.id !== unitId ||
      this.dispatchedUnits.has(unit) ||
      !this.dispatchGuard(unit)
    )
      return null;
    this.units = this.units.filter((candidate) => candidate !== unit);
    return cloneUnit(unit);
  }

  /** Source normalization may replace only the never-dispatched head create. */
  prepareUnsentCreate(
    unitId: string,
    payload: PendingReplayPayloadIntent,
  ): boolean {
    if (this.isReplayBlocked()) return false;
    const unit = this.units.find((candidate) => candidate.status === "queued");
    if (
      !unit ||
      unit.id !== unitId ||
      unit.kind !== "create" ||
      this.dispatchedUnits.has(unit) ||
      !this.dispatchGuard(unit)
    )
      return false;
    unit.payloadIntent = cloneJSONRecord({
      ...payload,
      client_txn_id: unit.clientTxnId,
    });
    unit.identity = buildPendingReplayMutationIdentity(unit);
    return true;
  }

  /** Preparation is synchronous and runs exactly once, before capture. */
  markDispatched(
    unitId: string,
    prepareBase?: (unit: PendingReplayUnitState) => number | null,
  ): PendingReplayDispatch | null {
    if (this.isReplayBlocked()) {
      return null;
    }
    const unit = this.units.find((candidate) => candidate.status === "queued");
    if (unit === undefined || unit.id !== unitId || !this.dispatchGuard(unit)) {
      return null;
    }
    if (
      unit.kind === "patch" &&
      !this.dispatchedUnits.has(unit) &&
      prepareBase
    ) {
      const base = prepareBase(cloneUnit(unit));
      if (base === null) return null;
      unit.payloadIntent = { ...unit.payloadIntent, base_row_version: base };
      // Admission identity remains stable for duplicate editor completions.
      // Only the captured request receives the prepared committed base.
      unit.identity = buildPendingReplayMutationIdentity(unit);
    }
    this.dispatchedUnits.add(unit);
    unit.status = "in_flight";
    return {
      unit: cloneUnit(unit),
      identity: cloneIdentity(unit.identity),
      payloadIntent: cloneJSONRecord(unit.payloadIntent),
      snapshot: this.snapshot(),
    };
  }

  dispatchNext(): PendingReplayDispatch | null {
    const next = this.peekNextQueued();
    return next === null ? null : this.markDispatched(next.unit.id);
  }

  haltBeforeDispatch(unitId: string, message: string): boolean {
    const unit = this.units.find((candidate) => candidate.id === unitId);
    if (unit?.status !== "queued" || this.dispatchedUnits.has(unit))
      return false;
    this.halted = {
      unit_id: unit.id,
      error_code: "stale_target",
      message,
      rejection: message,
      anchor: failureAnchor(unit, {
        code: "stale_target",
        message,
        retryable: false,
      }),
    };
    return true;
  }

  settleDispatched(result: PendingReplayPublicResult): PendingReplaySettlement {
    const unit = this.units.find(
      (candidate) => candidate.status === "in_flight",
    );
    if (unit === undefined) {
      return {
        outcome: "no_dispatched_unit",
        snapshot: this.snapshot(),
      };
    }

    if (result.ok) {
      const completedUnit = cloneUnit(unit);
      const acknowledgedFollowOnUnits: PendingReplayUnitState[] = [];
      this.units = this.units.filter((candidate) => candidate !== unit);
      if (
        unit.kind === "create" &&
        result.followOnCreatePatches !== undefined
      ) {
        this.units = this.units.flatMap((candidate) => {
          const payloadIntent = result.followOnCreatePatches?.[candidate.id];
          if (
            payloadIntent === undefined ||
            candidate.kind !== "create" ||
            candidate.status !== "queued" ||
            this.dispatchedUnits.has(candidate) ||
            candidate.rowKey !== unit.rowKey ||
            candidate.viewSchemaId !== unit.viewSchemaId
          )
            return [candidate];
          if (payloadIntent === null) {
            acknowledgedFollowOnUnits.push(cloneUnit(candidate));
            return [];
          }
          return [
            normalizeUnit({
              ...candidate,
              kind: "patch",
              recordId: result.row.record_id,
              rowKey: result.row.record_id,
              coalesceKey: `record:${result.row.record_id}`,
              payloadIntent,
              mutationSignature: buildStableMutationSignature(payloadIntent),
            }),
          ];
        });
      }
      this.authPaused = false;
      this.halted = null;
      this.describeIncidentClosureWork();
      return {
        outcome: "success",
        unit: completedUnit,
        ...(acknowledgedFollowOnUnits.length === 0
          ? {}
          : { acknowledgedFollowOnUnits }),
        row: {
          record_id: result.row.record_id,
          row_version: result.row.row_version,
        },
        snapshot: this.snapshot(),
      };
    }

    unit.status = "queued";
    if (isAuthFailure(result.status)) {
      this.authPaused = true;
      this.halted = null;
      return {
        outcome: "auth_paused",
        unit: cloneUnit(unit),
        snapshot: this.snapshot(),
      };
    }

    if (result.error.code === "same_field_conflict") {
      const conflict = sameFieldConflictAnchor(
        result.error,
        unit.viewSchemaId,
        unit.presentationHint?.sheetRef,
      );
      if (conflict !== null) {
        this.units = this.units.filter((candidate) => candidate !== unit);
        this.sameFieldConflicts = [...this.sameFieldConflicts, conflict];
        this.describeIncidentClosureWork();
        return {
          outcome: "same_field_conflict",
          unit: cloneUnit(unit),
          conflict: cloneConflict(conflict),
          snapshot: this.snapshot(),
        };
      }
    }

    if (shouldRetryPendingFailure(result.status, result.error)) {
      this.describeIncidentClosureWork();
      return {
        outcome: "retryable_failure",
        unit: cloneUnit(unit),
        snapshot: this.snapshot(),
      };
    }

    const recoveryPresentation = workbookEditRecoveryPresentation({
      errorCode: result.error.code,
      status: result.status,
    });
    this.halted = {
      unit_id: unit.id,
      error_code: result.error.code,
      message: recoveryPresentation.message,
      rejection: refusesSubmittedValue(result.error.code)
        ? (result.error.message ?? null)
        : null,
      anchor: failureAnchor(unit, result.error),
    };
    return {
      outcome: "halted",
      unit: cloneUnit(unit),
      halt: cloneHalt(this.halted),
      snapshot: this.snapshot(),
    };
  }

  retryHaltedWithNewClientTxnId(
    unitId: string,
    newClientTxnId: string,
  ): PendingReplayRetryRecoveryResult {
    const snapshot = this.snapshot();
    if (snapshot.inFlightCount > 0) {
      return {
        recovered: false,
        status: "refused",
        reason: "in_flight",
        snapshot,
      };
    }
    if (this.halted === null) {
      return {
        recovered: false,
        status: "refused",
        reason: "not_halted",
        snapshot,
      };
    }
    if (this.halted.unit_id !== unitId) {
      return {
        recovered: false,
        status: "refused",
        reason: "wrong_unit",
        snapshot,
      };
    }
    if (this.halted.error_code !== "client_txn_conflict") {
      return {
        recovered: false,
        status: "refused",
        reason: "unsupported_error",
        snapshot,
      };
    }
    const replacement = newClientTxnId.trim();
    if (replacement === "") {
      return {
        recovered: false,
        status: "refused",
        reason: "invalid_client_txn_id",
        snapshot,
      };
    }
    const unit = this.units.find((candidate) => candidate.id === unitId);
    if (unit === undefined) {
      return {
        recovered: false,
        status: "refused",
        reason: "wrong_unit",
        snapshot,
      };
    }
    if (unit.clientTxnId === replacement) {
      return {
        recovered: false,
        status: "refused",
        reason: "same_client_txn_id",
        snapshot,
      };
    }

    unit.clientTxnId = replacement;
    this.dispatchedUnits.delete(unit);
    unit.identity = buildPendingReplayMutationIdentity(unit);
    this.halted = null;
    return {
      recovered: true,
      status: "retried",
      unit: cloneUnit(unit),
      snapshot: this.snapshot(),
    };
  }

  /**
   * Takes one cell's rejected change out of the halted unit, because its
   * analyst corrected or discarded it at the cell. A rejected value is never
   * sent again: replay resumes only when no rejected change is left, and the
   * unit's other changes then go under a new transaction identity, since the
   * server has seen the old one with a different body.
   */
  withdrawRejectedChange(
    cell: PendingCellIdentity,
    newClientTxnId: string,
  ): PendingRejectedChangeWithdrawal {
    const halted = this.halted;
    const unit =
      halted === null
        ? undefined
        : this.units.find((candidate) => candidate.id === halted.unit_id);
    if (
      halted === null ||
      unit === undefined ||
      unit.viewSchemaId !== cell.viewSchemaId ||
      unit.recordId !== cell.recordId
    )
      return { withdrawn: false, reason: "not_rejected" };
    const rejected = rejectedChanges(unit, halted);
    if (!rejected.some((change) => change.field_key === cell.fieldKey))
      return { withdrawn: false, reason: "not_rejected" };
    const replacement = newClientTxnId.trim();
    if (replacement === "" || replacement === unit.clientTxnId)
      return { withdrawn: false, reason: "invalid_client_txn_id" };
    const before = cloneUnit(unit);
    const changes = (
      Array.isArray(unit.payloadIntent.changes)
        ? unit.payloadIntent.changes.filter(isRecord)
        : []
    ).filter((change) => change.field_key !== cell.fieldKey);
    if (changes.length === 0) {
      this.units = this.units.filter((candidate) => candidate !== unit);
      this.halted = null;
      this.describeIncidentClosureWork();
      return { withdrawn: true, unit: before, remaining: null, halted: false };
    }
    unit.payloadIntent = { ...unit.payloadIntent, changes };
    unit.mutationSignature = buildStableMutationSignature(unit.payloadIntent);
    const stillHalted = rejected.some(
      (change) => change.field_key !== cell.fieldKey,
    );
    if (!stillHalted) {
      unit.clientTxnId = replacement;
      this.dispatchedUnits.delete(unit);
      this.halted = null;
    }
    unit.identity = buildPendingReplayMutationIdentity(unit);
    return {
      withdrawn: true,
      unit: before,
      remaining: cloneUnit(unit),
      halted: stillHalted,
    };
  }

  discardHaltedUnit(unitId: string): PendingReplayDiscardRecoveryResult {
    const snapshot = this.snapshot();
    if (snapshot.inFlightCount > 0) {
      return {
        recovered: false,
        status: "refused",
        reason: "in_flight",
        snapshot,
      };
    }
    if (this.halted === null) {
      return {
        recovered: false,
        status: "refused",
        reason: "not_halted",
        snapshot,
      };
    }
    if (this.halted.unit_id !== unitId) {
      return {
        recovered: false,
        status: "refused",
        reason: "wrong_unit",
        snapshot,
      };
    }
    const unitIndex = this.units.findIndex(
      (candidate) => candidate.id === unitId,
    );
    if (unitIndex < 0) {
      return {
        recovered: false,
        status: "refused",
        reason: "wrong_unit",
        snapshot,
      };
    }
    const [unit] = this.units.splice(unitIndex, 1);
    if (unit === undefined) {
      return {
        recovered: false,
        status: "refused",
        reason: "wrong_unit",
        snapshot,
      };
    }
    this.halted = null;
    this.describeIncidentClosureWork();
    return {
      recovered: true,
      status: "discarded",
      unit: cloneUnit(unit),
      snapshot: this.snapshot(),
    };
  }

  resumeAfterAuthRecovery(): PendingQueueSnapshot {
    this.authPaused = false;
    this.describeIncidentClosureWork();
    return this.snapshot();
  }

  pauseForAuthRecovery(): PendingQueueSnapshot {
    this.authPaused = true;
    this.halted = null;
    return this.snapshot();
  }

  /** Describes retained work through the existing discard recovery, independently of auth. */
  private describeIncidentClosureWork(): void {
    if (
      this.lifecycle !== "closed" &&
      this.lifecycle !== "reopened_with_retained_work"
    )
      return;
    if (
      this.units.length === 0 &&
      this.lifecycle === "reopened_with_retained_work"
    )
      this.lifecycle = "open";
    if (this.halted === null || this.halted.error_code === "incident_closed") {
      const unit = this.units.find(
        (candidate) => candidate.status === "queued",
      );
      // A late failure can return the in-flight head or transfer it to conflicts.
      // Reconcile closure recovery only after that settlement changes the queue.
      if (!unit) this.halted = null;
      else if (this.halted?.unit_id !== unit.id)
        this.halted = {
          unit_id: unit.id,
          error_code: "incident_closed",
          message: workbookEditRecoveryPresentation({
            errorCode: "incident_closed",
          }).message,
          rejection: null,
          anchor: failureAnchor(unit, {
            code: "incident_closed",
            message: "Incident closed",
          }),
        };
    }
  }

  pauseForIncidentClosure(): PendingQueueSnapshot {
    if (this.lifecycle === "retired") return this.snapshot();
    this.lifecycle = "closed";
    this.describeIncidentClosureWork();
    return this.snapshot();
  }

  /** Current state may permit new work, but never replays terminally retained work. */
  resumeAfterIncidentReopen(): PendingQueueSnapshot {
    if (this.lifecycle !== "closed") return this.snapshot();
    this.lifecycle = "reopened_with_retained_work";
    this.describeIncidentClosureWork();
    return this.snapshot();
  }

  retire(): PendingQueueSnapshot {
    this.lifecycle = "retired";
    this.authPaused = true;
    this.units = [];
    this.halted = null;
    this.overflow = null;
    this.refusedCellWrites.clear();
    this.sameFieldConflicts = [];
    return this.snapshot();
  }

  clearSameFieldConflict(key: string): PendingQueueSnapshot {
    const conflictIndex = this.sameFieldConflicts.findIndex(
      (conflict) => conflict.key === key,
    );
    if (conflictIndex >= 0) {
      this.sameFieldConflicts = this.sameFieldConflicts.filter(
        (_, index) => index !== conflictIndex,
      );
    }
    return this.snapshot();
  }
}

export function createWorkbookPendingQueueModel(scope: PendingReplayScope) {
  const state = new WorkbookPendingQueueState(scope);
  const listeners = new Set<() => void>();
  const publish = <T>(change: () => T): T => {
    const result = change();
    for (const listener of listeners) listener();
    return result;
  };
  return {
    scope: state.scope,
    subscribe: (listener: () => void) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    sealPending: () => publish(() => state.sealPending()),
    setDispatchGuard: (guard: (unit: PendingReplayUnitState) => boolean) =>
      publish(() => state.setDispatchGuard(guard)),
    retire: () => publish(() => state.retire()),
    snapshot: () => state.snapshot(),
    statusFacts: () => state.statusFacts(),
    pendingUnitFacts: () => state.pendingUnitFacts(),
    cellWriteFacts: () => state.cellWriteFacts(),
    admit: (input: PendingReplayUnitInput) => publish(() => state.admit(input)),
    peekNextQueued: () => state.peekNextQueued(),
    wasDispatched: (unitId: string) => state.wasDispatched(unitId),
    settleUnchanged: (unitId: string) =>
      publish(() => state.settleUnchanged(unitId)),
    prepareUnsentCreate: (id: string, payload: PendingReplayPayloadIntent) =>
      publish(() => state.prepareUnsentCreate(id, payload)),
    markDispatched: (
      unitId: string,
      prepareBase?: (unit: PendingReplayUnitState) => number | null,
    ) => publish(() => state.markDispatched(unitId, prepareBase)),
    haltBeforeDispatch: (unitId: string, message: string) =>
      publish(() => state.haltBeforeDispatch(unitId, message)),
    dispatchNext: () => publish(() => state.dispatchNext()),
    settleDispatched: (result: PendingReplayPublicResult) =>
      publish(() => state.settleDispatched(result)),
    retryHaltedWithNewClientTxnId: (unitId: string, newClientTxnId: string) =>
      publish(() =>
        state.retryHaltedWithNewClientTxnId(unitId, newClientTxnId),
      ),
    discardRefusedWrite: (cell: PendingCellIdentity) =>
      publish(() => state.discardRefusedWrite(cell)),
    withdrawRejectedChange: (
      cell: PendingCellIdentity,
      newClientTxnId: string,
    ) => publish(() => state.withdrawRejectedChange(cell, newClientTxnId)),
    discardHaltedUnit: (unitId: string) =>
      publish(() => state.discardHaltedUnit(unitId)),
    resumeAfterAuthRecovery: () =>
      publish(() => state.resumeAfterAuthRecovery()),
    pauseForAuthRecovery: () => publish(() => state.pauseForAuthRecovery()),
    resumeAfterIncidentReopen: () =>
      publish(() => state.resumeAfterIncidentReopen()),
    pauseForIncidentClosure: () =>
      publish(() => state.pauseForIncidentClosure()),
    clearSameFieldConflict: (key: string) =>
      publish(() => state.clearSameFieldConflict(key)),
  };
}

export type WorkbookPendingQueueModel = ReturnType<
  typeof createWorkbookPendingQueueModel
>;
