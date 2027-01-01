import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import type { PendingReplayUnitState } from "./pending/workbookPendingQueue";
import type {
  WorkbookBatchAttempt,
  WorkbookBatchReceipt,
} from "./workbookBatchOperation";

export type WorkbookMutationOwnerEnvelope =
  | {
      readonly kind: "managed_patch";
      readonly viewSchemaId: string;
    }
  | {
      readonly kind: "timeline_row";
      readonly viewSchemaId: string;
    };

export type WorkbookMutationOwnerKind = WorkbookMutationOwnerEnvelope["kind"];

export type WorkbookManagedPatchMutationDriver = {
  readonly kind: "managed_patch";
  readonly drain: (
    unit: PendingReplayUnitState,
    envelope: Extract<
      WorkbookMutationOwnerEnvelope,
      { readonly kind: "managed_patch" }
    >,
  ) => Promise<void>;
};

/** A write of the analyst's own, made outside the queue, that was accepted. */
export type WorkbookAcceptedPredecessor = {
  readonly viewSchemaId: string;
  /** The saved row the write was authored on. */
  readonly previous: WorkbookQueryRow;
  readonly accepted: WorkbookQueryRow;
  readonly fieldKeys: readonly string[];
};

export type WorkbookTimelineRowMutationDriver = {
  readonly captureBatchSources?: (attempt: WorkbookBatchAttempt) => void;
  readonly kind: "timeline_row";
  readonly acceptBatchPredecessor?: (
    receipt: WorkbookBatchReceipt,
    attempt: WorkbookBatchAttempt,
  ) => void;
  readonly acceptPredecessor?: (write: WorkbookAcceptedPredecessor) => void;
  readonly drain: (
    unit: PendingReplayUnitState,
    envelope: Extract<
      WorkbookMutationOwnerEnvelope,
      { readonly kind: "timeline_row" }
    >,
  ) => Promise<void>;
};

export type WorkbookMutationDriver =
  | WorkbookManagedPatchMutationDriver
  | WorkbookTimelineRowMutationDriver;

export type WorkbookMutationDriverRegistration =
  | {
      readonly accepted: true;
      readonly status: "registered";
      readonly unregister: () => void;
    }
  | {
      readonly accepted: false;
      readonly status: "duplicate";
      readonly kind: WorkbookMutationOwnerKind;
    };

type WorkbookMutationDriverDispatch =
  | { readonly status: "dispatched" }
  | {
      readonly status: "driver_absent";
      readonly kind: WorkbookMutationOwnerKind;
    }
  | { readonly status: "owner_absent" };

/** Routes the FIFO head to its one exact owner without replacing live drivers. */
class WorkbookMutationDriverRegistryState {
  #managedPatchDriver: WorkbookManagedPatchMutationDriver | null = null;
  #timelineRowDriver: WorkbookTimelineRowMutationDriver | null = null;
  readonly #owners = new Map<string, WorkbookMutationOwnerEnvelope>();

  register(driver: WorkbookMutationDriver): WorkbookMutationDriverRegistration {
    if (driver.kind === "managed_patch") {
      if (this.#managedPatchDriver !== null) {
        return { accepted: false, status: "duplicate", kind: driver.kind };
      }
      this.#managedPatchDriver = driver;
    } else {
      if (this.#timelineRowDriver !== null) {
        return { accepted: false, status: "duplicate", kind: driver.kind };
      }
      this.#timelineRowDriver = driver;
    }
    let active = true;
    return {
      accepted: true,
      status: "registered",
      unregister: () => {
        if (!active) return;
        active = false;
        if (
          driver.kind === "managed_patch" &&
          this.#managedPatchDriver === driver
        ) {
          this.#managedPatchDriver = null;
        } else if (
          driver.kind === "timeline_row" &&
          this.#timelineRowDriver === driver
        ) {
          this.#timelineRowDriver = null;
        }
      },
    };
  }

  claim(unitId: string, envelope: WorkbookMutationOwnerEnvelope): void {
    this.#owners.set(unitId, envelope);
  }

  release(unitId: string): void {
    this.#owners.delete(unitId);
  }

  captureBatchSources(attempt: WorkbookBatchAttempt): void {
    this.#timelineRowDriver?.captureBatchSources?.(attempt);
  }

  acceptBatchPredecessor(
    receipt: WorkbookBatchReceipt,
    attempt: WorkbookBatchAttempt,
  ): void {
    this.#timelineRowDriver?.acceptBatchPredecessor?.(receipt, attempt);
  }

  /** Edits begun before the write's answer go on from the value it stored. */
  acceptPredecessor(write: WorkbookAcceptedPredecessor): void {
    this.#timelineRowDriver?.acceptPredecessor?.(write);
  }

  envelope(unitId: string): WorkbookMutationOwnerEnvelope | null {
    return this.#owners.get(unitId) ?? null;
  }

  async drain(
    unit: PendingReplayUnitState,
  ): Promise<WorkbookMutationDriverDispatch> {
    const envelope = this.#owners.get(unit.id);
    if (envelope === undefined) return { status: "owner_absent" };
    if (envelope.kind === "managed_patch") {
      const driver = this.#managedPatchDriver;
      if (driver === null) {
        return { status: "driver_absent", kind: envelope.kind };
      }
      await driver.drain(unit, envelope);
    } else {
      const driver = this.#timelineRowDriver;
      if (driver === null) {
        return { status: "driver_absent", kind: envelope.kind };
      }
      await driver.drain(unit, envelope);
    }
    return { status: "dispatched" };
  }
}

export function createWorkbookMutationDriverRegistry() {
  const state = new WorkbookMutationDriverRegistryState();
  return {
    register: (driver: WorkbookMutationDriver) => state.register(driver),
    claim: (unitId: string, envelope: WorkbookMutationOwnerEnvelope) =>
      state.claim(unitId, envelope),
    release: (unitId: string) => state.release(unitId),
    captureBatchSources: (attempt: WorkbookBatchAttempt) =>
      state.captureBatchSources(attempt),
    acceptBatchPredecessor: (
      receipt: WorkbookBatchReceipt,
      attempt: WorkbookBatchAttempt,
    ) => state.acceptBatchPredecessor(receipt, attempt),
    acceptPredecessor: (write: WorkbookAcceptedPredecessor) =>
      state.acceptPredecessor(write),
    envelope: (unitId: string) => state.envelope(unitId),
    drain: (unit: PendingReplayUnitState) => state.drain(unit),
  };
}

export type WorkbookMutationDriverRegistry = ReturnType<
  typeof createWorkbookMutationDriverRegistry
>;
