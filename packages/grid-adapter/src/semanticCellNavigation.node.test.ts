import { describe, expect, it, vi } from "vitest";
import type {
  GridCellAnchor,
  GridCellRange,
  GridPresentationSnapshot,
} from "./core";
import type { ActiveEditorSession } from "./editorSessionPolicy";
import { createSemanticCellNavigation } from "./semanticCellNavigation";
import { createGridPresentationPort } from "./semanticPresentationPort";

const surface = { kind: "view_schema", viewSchemaId: "test" } as const;
const anchor: GridCellAnchor = {
  surface,
  fieldKey: "field",
  rowIdentity: { kind: "core_record", recordId: "record" },
};
const model = (): GridPresentationSnapshot => ({
  surface,
  fieldKeys: ["field"],
  rowIdentities: [anchor.rowIdentity],
  revision: 1,
});
function fixture(admitted = true) {
  const session: ActiveEditorSession = {
    target: anchor,
    detach: vi.fn(),
    cancel: vi.fn(),
    focus: vi.fn(),
    requestCommit: vi.fn(() => admitted),
  };
  const state = {
    available: true,
    authority: "editable",
    presentation: model(),
    editor: session as ActiveEditorSession | null,
  };
  const focus = vi.fn(async () => "focused" as const);
  const driver = { read: () => state, focus, cancelInteraction: vi.fn() };
  return {
    state,
    session,
    focus,
    owner: createSemanticCellNavigation(driver),
  };
}

describe("semantic cell navigation", () => {
  it("commits the open editor at once and passes the abort signal to virtualized focus", async () => {
    const { owner, session, focus } = fixture();
    const beforeFocus = vi.fn();
    const result = owner.navigate(anchor, { beforeFocus });
    // Nothing is awaited between the commit and the destination: departure
    // is gated on local admission alone.
    expect(session.requestCommit).toHaveBeenCalledOnce();
    expect(beforeFocus).toHaveBeenCalledOnce();
    expect(focus).toHaveBeenCalledWith(
      { kind: "cell", anchor },
      { signal: expect.any(AbortSignal) },
    );
    expect(await result).toBe("focused");
    expect(session.focus).not.toHaveBeenCalled();
  });
  it("retains the original editor on refusal and never reveals the destination", async () => {
    const { owner, session, focus } = fixture(false);
    const beforeFocus = vi.fn();
    expect(await owner.navigate(anchor, { beforeFocus })).toBe("rejected");
    expect(focus).not.toHaveBeenCalled();
    expect(beforeFocus).not.toHaveBeenCalled();
    expect(session.focus).toHaveBeenCalledOnce();
    expect(session.cancel).not.toHaveBeenCalled();
  });
  it("cancels an older intention without cancelling its admitted edit", async () => {
    const { owner, session, focus, state } = fixture();
    const abort = new AbortController();
    abort.abort();
    expect(await owner.navigate(anchor, { signal: abort.signal })).toBe(
      "cancelled",
    );
    expect(session.requestCommit).not.toHaveBeenCalled();
    const first = owner.navigate(anchor);
    state.editor = null;
    const second = owner.navigate(anchor);
    const signals = focus.mock.calls.map(
      (call) =>
        (call as unknown as [unknown, { signal: AbortSignal }])[1].signal,
    );
    expect(signals.map((signal) => signal.aborted)).toEqual([true, false]);
    await Promise.all([first, second]);
    expect(session.requestCommit).toHaveBeenCalledOnce();
    expect(session.cancel).not.toHaveBeenCalled();
    expect(session.detach).not.toHaveBeenCalled();
  });
  it("does not open the destination when the commit changes membership authority or source text", async () => {
    for (const change of ["membership", "authority", "source"] as const) {
      const { owner, state, session, focus } = fixture();
      let valid = true;
      vi.mocked(session.requestCommit).mockImplementation(() => {
        if (change === "membership")
          state.presentation = { ...model(), fieldKeys: [] };
        if (change === "authority") state.authority = "read_only";
        if (change === "source") valid = false;
        return true;
      });
      expect(await owner.navigate(anchor, { isCurrent: () => valid })).toBe(
        "unavailable",
      );
      expect(focus).not.toHaveBeenCalled();
    }
  });
  it("allows read-only navigation without an editor or mutation capability", async () => {
    const { owner, state, session } = fixture();
    state.editor = null;
    state.authority = "read_only";
    expect(await owner.navigate(anchor)).toBe("focused");
    expect(session.requestCommit).not.toHaveBeenCalled();
  });
});

describe("semantic presentation port", () => {
  it("publishes ordered identity-only membership without changing revision for value-only refresh", () => {
    const port = createGridPresentationPort();
    const listener = vi.fn();
    const unsubscribe = port.subscribe(listener);
    port.publish(model());
    const first = port.getSnapshot();
    port.publish(model());
    expect(port.getSnapshot()).toBe(first);
    expect(listener).toHaveBeenCalledOnce();
    port.publish({ ...model(), fieldKeys: ["other", "field"] });
    expect(port.getSnapshot()?.fieldKeys).toEqual(["other", "field"]);
    expect(port.getSnapshot()?.revision).toBe(2);
    port.publish({ ...model(), rowIdentities: [] });
    expect(port.getSnapshot()?.rowIdentities).toEqual([]);
    port.retire();
    expect(port.getSnapshot()).toBeNull();
    unsubscribe();
  });
});

it("retains a captured range across compatible appends and cancels changed membership scope or authority", async () => {
  for (const change of [
    "append",
    "reorder",
    "range",
    "scope",
    "authority",
    "unavailable",
  ] as const) {
    const second = {
      ...anchor,
      rowIdentity: { kind: "core_record" as const, recordId: "second" },
    };
    const range: GridCellRange = { start: anchor, end: second };
    let commitEffects: () => void = () => {};
    const session: ActiveEditorSession = {
      target: anchor,
      focus: vi.fn(),
      cancel: vi.fn(),
      detach: vi.fn(),
      requestCommit: () => {
        commitEffects();
        return true;
      },
    };
    const state = {
      available: true,
      authority: "editable",
      scope: "accepted",
      editor: session,
      range,
      presentation: {
        ...model(),
        rowIdentities: [anchor.rowIdentity, second.rowIdentity],
      },
    };
    const focus = vi.fn(async () => "focused" as const),
      changeRange = vi.fn();
    const owner = createSemanticCellNavigation({
      read: () => state,
      focus,
      changeRange,
      cancelInteraction: vi.fn(),
    });
    // The admitted commit's own local effects arrive before the destination.
    commitEffects = () => {
      if (change === "append")
        state.presentation = {
          ...state.presentation,
          rowIdentities: [
            ...state.presentation.rowIdentities,
            { kind: "core_record", recordId: "outside" },
          ],
        };
      if (change === "reorder")
        state.presentation = {
          ...state.presentation,
          rowIdentities: [second.rowIdentity, anchor.rowIdentity],
        };
      if (change === "range") state.range = { start: anchor, end: anchor };
      if (change === "scope") state.scope = "replacement";
      if (change === "authority") state.authority = "read_only";
      if (change === "unavailable") state.available = false;
      owner.reconcile();
    };
    const result = owner.depart({ kind: "cell", anchor: second }, { range });
    expect(await result).toBe(change === "append" ? "focused" : "cancelled");
    expect(focus).toHaveBeenCalledTimes(change === "append" ? 1 : 0);
    expect(changeRange).toHaveBeenCalledTimes(change === "append" ? 1 : 0);
    if (change === "append") expect(changeRange).toHaveBeenCalledWith(range);
    expect(session.cancel).not.toHaveBeenCalled();
  }
});
