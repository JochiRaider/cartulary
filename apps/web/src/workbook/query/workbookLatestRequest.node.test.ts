import { describe, expect, it } from "vitest";
import {
  abortLatestQuery,
  beginLatestQuery,
  type LatestQueryRuntime,
} from "./workbookLatestRequest";

describe("workbookLatestRequest", () => {
  it("keeps requests exclusive and aborts superseded controllers", () => {
    const runtime: { current: LatestQueryRuntime } = {
      current: { controller: null, sequence: 0 },
    };

    const first = beginLatestQuery(runtime);
    const second = beginLatestQuery(runtime);

    expect(first.signal.aborted).toBe(true);
    expect(first.isCurrent()).toBe(false);
    expect(second.signal.aborted).toBe(false);
    expect(second.isCurrent()).toBe(true);
  });

  it("follows a read replaced before it settled to the outcome of its successors", async () => {
    const runtime: { current: LatestQueryRuntime } = {
      current: { controller: null, sequence: 0 },
    };
    const accepted = { kind: "accepted", value: undefined } as const;
    const rejected = {
      kind: "rejected",
      failure: { kind: "invalid_contract", message: "Malformed" },
    } as const;

    const replaced = beginLatestQuery(runtime);
    const middle = beginLatestQuery(runtime);
    const outcome = replaced.successorOutcome();
    const last = beginLatestQuery(runtime);
    middle.settle({ kind: "aborted" });
    replaced.settle({ kind: "aborted" });
    let settled = false;
    void outcome.then(() => {
      settled = true;
    });
    await Promise.resolve();
    expect(settled).toBe(false);
    last.settle(rejected);
    last.settle(accepted);
    await expect(outcome).resolves.toEqual(rejected);

    // A settled read has no successor, and a cancellation ends the chain.
    const settledFirst = beginLatestQuery(runtime);
    settledFirst.settle(accepted);
    beginLatestQuery(runtime).settle(rejected);
    await expect(settledFirst.successorOutcome()).resolves.toEqual({
      kind: "aborted",
    });
    const cancelled = beginLatestQuery(runtime);
    abortLatestQuery(runtime);
    beginLatestQuery(runtime).settle(accepted);
    await expect(cancelled.successorOutcome()).resolves.toEqual({
      kind: "aborted",
    });
  });
});
