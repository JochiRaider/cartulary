import type { WorkbookPortResult } from "../ports/WorkbookPortResult";

/** How one read ended for the owner that began it. */
export type LatestQueryOutcome = WorkbookPortResult<void>;

type LatestQueryRecord = {
  outcome: LatestQueryOutcome | null;
  successor: LatestQueryRecord | null;
  readonly settled: Promise<void>;
  readonly resolve: () => void;
};

export type LatestQueryRuntime = {
  controller: AbortController | null;
  sequence: number;
  /** The newest read; a cancellation without a successor clears it. */
  record?: LatestQueryRecord | null;
};

export type LatestQueryRequest = {
  generationKey: number;
  isCurrent: () => boolean;
  signal: AbortSignal;
  /** Records how this read ended. The first settlement stands. */
  settle: (outcome: LatestQueryOutcome) => void;
  /**
   * The outcome of the reads that replaced this one before it settled,
   * followed to the last of them. A read cancelled without a successor
   * resolves as aborted.
   */
  successorOutcome: () => Promise<LatestQueryOutcome>;
};

const aborted: LatestQueryOutcome = { kind: "aborted" };

function createRecord(): LatestQueryRecord {
  let resolve = () => {};
  const settled = new Promise<void>((done) => {
    resolve = done;
  });
  return { outcome: null, successor: null, settled, resolve };
}

async function finalOutcome(
  record: LatestQueryRecord | null,
): Promise<LatestQueryOutcome> {
  for (let next = record; next !== null; next = next.successor) {
    await next.settled;
    if (next.successor === null) return next.outcome ?? aborted;
  }
  return aborted;
}

export function beginLatestQuery(runtime: {
  current: LatestQueryRuntime;
}): LatestQueryRequest {
  const previousController = runtime.current.controller;
  const previousRecord = runtime.current.record ?? null;
  const controller = new AbortController();
  const record = createRecord();
  const sequence = runtime.current.sequence + 1;
  // A read replaced before it settles continues into this one.
  if (previousRecord !== null && previousRecord.outcome === null)
    previousRecord.successor = record;
  runtime.current = { controller, sequence, record };
  previousController?.abort();

  return {
    generationKey: sequence,
    signal: controller.signal,
    isCurrent: () =>
      runtime.current.sequence === sequence &&
      runtime.current.controller === controller &&
      !controller.signal.aborted,
    settle: (outcome) => {
      if (record.outcome !== null) return;
      record.outcome = outcome;
      record.resolve();
    },
    successorOutcome: () => finalOutcome(record.successor),
  };
}

export function abortLatestQuery(runtime: { current: LatestQueryRuntime }) {
  runtime.current.controller?.abort();
  runtime.current = {
    controller: null,
    sequence: runtime.current.sequence + 1,
    record: null,
  };
}
