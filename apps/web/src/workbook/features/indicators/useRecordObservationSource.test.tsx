import { requireViewContract } from "@cartulary/view-contracts";
import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { WorkbookInspectorDraftStore } from "../../inspector/WorkbookInspectorDraftStore";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import type { WorkbookExplicitPatchOwner } from "../../runtime/WorkbookExplicitPatchOwner";
import { observationSourceFields } from "./observationModel";
import { useRecordObservationSource } from "./useRecordObservationSource";

const recordId = "00000000-0000-4000-8000-000000000b01";

function fixture(viewSchemaId: string) {
  const contract = requireViewContract(viewSchemaId);
  const row: WorkbookQueryRow = {
    record_id: recordId,
    row_version: 4,
    cells: Object.fromEntries(
      contract.fields.map((field) => [
        field.fieldKey,
        {
          value: field.readKind === "text" ? `Text of ${field.fieldKey}` : null,
        },
      ]),
    ),
  };
  const state = { drafted: false, blocked: false, latest: 4 as number | null };
  const listeners = {
    drafts: new Set<() => void>(),
    patches: new Set<() => void>(),
  };
  const subscribeTo = (owner: Set<() => void>) => (listener: () => void) => {
    owner.add(listener);
    return () => owner.delete(listener);
  };
  const drafts = {
    subscribe: subscribeTo(listeners.drafts),
    hasRecords: (ids: readonly string[]) =>
      state.drafted && ids.includes(recordId),
  } as unknown as WorkbookInspectorDraftStore;
  const patches = {
    subscribe: subscribeTo(listeners.patches),
    blocksRecord: () => state.blocked,
    latestVersion: () => state.latest,
  } as unknown as WorkbookExplicitPatchOwner;
  const hook = renderHook(
    (props: { available: boolean; pending: boolean; row: WorkbookQueryRow }) =>
      useRecordObservationSource({
        viewSchemaId,
        incidentId: "incident-1",
        row: props.row,
        available: props.available,
        drafts,
        patches,
        mutationPending: props.pending,
      }),
    { initialProps: { available: true, pending: false, row } },
  );
  return { contract, row, state, hook, listeners };
}

describe("record observation source", () => {
  it("offers exactly the committed text fields the observation model admits for Notes and Evidence", () => {
    for (const viewSchemaId of [
      "cartulary.view.notes.v1",
      "cartulary.view.evidence.v1",
    ]) {
      const f = fixture(viewSchemaId);
      const expected = observationSourceFields(viewSchemaId, f.row);
      expect(expected.length, viewSchemaId).toBeGreaterThan(0);
      expect(f.hook.result.current.fields).toEqual(expected);
      for (const field of expected)
        expect(f.hook.result.current.source(field.fieldKey)).toEqual({
          incidentId: "incident-1",
          viewSchemaId,
          recordId,
          rowVersion: 4,
          fieldKey: field.fieldKey,
          text: field.value,
        });
      // A field the model does not admit is never a source.
      expect(f.hook.result.current.source("record_id")).toBeNull();
      f.hook.unmount();
    }
  });

  it("is ready only for the committed row, with no unfinished edit and no newer known version", async () => {
    const f = fixture("cartulary.view.notes.v1");
    const field = f.hook.result.current.fields[0];
    if (!field) throw new Error("no source field");
    const expected = f.hook.result.current.source(field.fieldKey);
    if (!expected) throw new Error("no source");
    const signal = new AbortController().signal;
    expect(f.hook.result.current.ready()).toBe(true);
    await expect(f.hook.result.current.prepare(expected, signal)).resolves.toBe(
      true,
    );

    for (const block of [
      () => {
        f.state.drafted = true;
      },
      () => {
        f.state.blocked = true;
      },
      () => {
        f.state.latest = 5;
      },
    ]) {
      block();
      expect(f.hook.result.current.ready()).toBe(false);
      await expect(
        f.hook.result.current.prepare(expected, signal),
      ).resolves.toBe(false);
      Object.assign(f.state, { drafted: false, blocked: false, latest: 4 });
    }
    f.hook.rerender({ available: true, pending: true, row: f.row });
    expect(f.hook.result.current.ready()).toBe(false);
    f.hook.rerender({ available: false, pending: false, row: f.row });
    expect(f.hook.result.current.fields).toEqual([]);
    expect(f.hook.result.current.source(field.fieldKey)).toBeNull();

    // A changed committed text or version no longer matches the reviewed span.
    const changed: WorkbookQueryRow = {
      ...f.row,
      row_version: 5,
      cells: { ...f.row.cells, [field.fieldKey]: { value: "Rewritten" } },
    };
    f.state.latest = 5;
    f.hook.rerender({ available: true, pending: false, row: changed });
    expect(f.hook.result.current.ready()).toBe(true);
    await expect(f.hook.result.current.prepare(expected, signal)).resolves.toBe(
      false,
    );
    const aborted = new AbortController();
    aborted.abort();
    const current = f.hook.result.current.source(field.fieldKey);
    if (!current) throw new Error("no current source");
    await expect(
      f.hook.result.current.prepare(current, aborted.signal),
    ).resolves.toBe(false);
  });

  it("notifies when either the draft store or the patch owner changes", () => {
    const f = fixture("cartulary.view.evidence.v1");
    const listener = vi.fn();
    const release = f.hook.result.current.subscribe(listener);
    expect(f.listeners.drafts.size).toBe(1);
    expect(f.listeners.patches.size).toBe(1);
    act(() => {
      for (const notify of f.listeners.drafts) notify();
      for (const notify of f.listeners.patches) notify();
    });
    expect(listener).toHaveBeenCalledTimes(2);
    release();
    expect(f.listeners.drafts.size + f.listeners.patches.size).toBe(0);
  });
});
