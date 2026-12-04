import {
  type InspectorDisabledCondition,
  listWorkbookSurfaceContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { workbookRecordReferencePolicy } from "../adapters/createWorkbookRecordReferenceReader";
import {
  type WorkbookWorkbench,
  WorkbookWorkbenchContext,
} from "../navigation/WorkbookWorkbenchContext";
import type { WorkbookPortResult } from "../ports/WorkbookPortResult";
import type {
  WorkbookRecordReference,
  WorkbookRecordReferencePage,
  WorkbookRecordReferencePort,
} from "../ports/WorkbookRecordReferencePort";
import { WorkbookRecordReferenceChangeSignal } from "../runtime/WorkbookRecordReferenceChangeSignal";
import {
  inspectorRecordReferenceFeature,
  recordReferenceScopeSentence,
  WorkbookInspectorReferencedByRegion,
} from "./WorkbookInspectorReferencedByRegion";
import {
  WorkbookRecordReferenceContext,
  WorkbookRecordReferenceExpansion,
} from "./WorkbookRecordReferenceContext";

const timeline = "cartulary.view.timeline.v2";
const hosts = "cartulary.view.hosts.v1";
const tasks = "cartulary.view.task_requests.v1";
const config = requireViewContract(timeline).inspectorConfig;

type Call = {
  readonly recordId: string;
  readonly cursor: string | null;
  readonly signal: AbortSignal;
  readonly resolve: (
    result: WorkbookPortResult<WorkbookRecordReferencePage>,
  ) => void;
};

function subject(index: number): string {
  return `00000000-0000-4000-8000-${index.toString(16).padStart(12, "0")}`;
}

function reference(
  index: number,
  overrides: Partial<WorkbookRecordReference> = {},
): WorkbookRecordReference {
  return {
    itemRef: `item-${index}`,
    direction: "incoming",
    fieldKey: null,
    recordId: subject(1000 + index),
    displayText: `Record ${index}`,
    viewSchemaId: hosts,
    ...overrides,
  };
}

function page(
  items: readonly WorkbookRecordReference[],
  nextCursor: string | null = null,
): WorkbookPortResult<WorkbookRecordReferencePage> {
  return { kind: "accepted", value: { items, nextCursor } };
}

function harness(initialSubject: string) {
  const calls: Call[] = [];
  const port: WorkbookRecordReferencePort = {
    policy: workbookRecordReferencePolicy,
    page: (recordId, cursor, signal) =>
      new Promise((resolve) => {
        calls.push({ recordId, cursor, signal, resolve });
      }),
  };
  const changes = new WorkbookRecordReferenceChangeSignal();
  const expansion = new WorkbookRecordReferenceExpansion();
  const open = vi.fn(() => true);
  const workbench = {
    open,
    inspectValue: null,
  } as unknown as WorkbookWorkbench;
  const feature = inspectorRecordReferenceFeature(config);
  if (feature === null) throw new Error("Timeline has no Referenced by group");
  const ui = (
    subjectId: string,
    tokens: ReadonlySet<InspectorDisabledCondition> = new Set(),
  ) => (
    <WorkbookRecordReferenceContext
      value={{ reader: port, changes, expansion }}
    >
      <WorkbookWorkbenchContext value={workbench}>
        <WorkbookInspectorReferencedByRegion
          config={config}
          feature={feature}
          subjectId={subjectId}
          currentIncidentRole="viewer"
          disabledTokens={tokens}
        />
      </WorkbookWorkbenchContext>
    </WorkbookRecordReferenceContext>
  );
  const view = render(ui(initialSubject));
  const disclosure = () =>
    screen.getByRole("button", { name: "Referenced by" });
  return {
    calls,
    changes,
    expansion,
    open,
    disclosure,
    rerender: (
      subjectId: string,
      tokens?: ReadonlySet<InspectorDisabledCondition>,
    ) => view.rerender(ui(subjectId, tokens)),
  };
}

async function settle(
  call: Call | undefined,
  result: Parameters<Call["resolve"]>[0],
) {
  if (call === undefined) throw new Error("No read was issued");
  await act(async () => {
    call.resolve(result);
  });
}

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("Referenced by region", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  it("is declared on every workbook surface and reads nothing while collapsed across twenty selections", () => {
    for (const surface of listWorkbookSurfaceContracts())
      expect(
        inspectorRecordReferenceFeature(surface.contract.inspectorConfig)
          ?.panelId,
        surface.viewSchemaId,
      ).toBe("relationships");
    const region = harness(subject(0));
    for (let index = 1; index <= 20; index += 1) {
      region.rerender(subject(index));
      act(() => vi.advanceTimersByTime(300));
    }
    expect(region.calls).toEqual([]);
    expect(region.disclosure().getAttribute("aria-expanded")).toBe("false");
    // The row carries no count and no badge.
    expect(region.disclosure().textContent).toBe("Referenced by");
    expect(screen.queryByText(/Loading references/u)).toBeNull();
  });

  it("reads on expansion, aborts on retarget and never renders an earlier subject's response", async () => {
    const region = harness(subject(1));
    fireEvent.click(region.disclosure());
    expect(region.disclosure().getAttribute("aria-expanded")).toBe("true");
    expect(region.calls.map((call) => [call.recordId, call.cursor])).toEqual([
      [subject(1), null],
    ]);
    region.rerender(subject(2));
    expect(region.calls[0]?.signal.aborted).toBe(true);
    await settle(region.calls[0], page([reference(1)]));
    expect(screen.queryByText(/Record 1/u)).toBeNull();
    // A new subject is read once the selection has been stable for 250 ms.
    act(() => vi.advanceTimersByTime(249));
    region.rerender(subject(3));
    act(() => vi.advanceTimersByTime(249));
    expect(region.calls).toHaveLength(1);
    act(() => vi.advanceTimersByTime(1));
    expect(region.calls.map((call) => call.recordId)).toEqual([
      subject(1),
      subject(3),
    ]);
    await settle(
      region.calls[1],
      page([
        reference(2, {
          fieldKey: "task.linked_record_ids",
          viewSchemaId: tasks,
        }),
        reference(3, { direction: "outgoing" }),
      ]),
    );
    const incoming = screen.getByRole("region", { name: "Referenced by" });
    const outgoing = screen.getByRole("region", {
      name: "Linked from this record",
    });
    expect(within(incoming).getByText(/Record 2/u)).toBeTruthy();
    expect(
      within(incoming).getByText(
        `${requireViewContract(tasks).title}, ${requireViewContract(tasks).fieldMap["task.linked_record_ids"]?.label}`,
      ),
    ).toBeTruthy();
    expect(within(outgoing).getByText(/Record 3/u)).toBeTruthy();
    // Collapsed again, a new selection reads nothing.
    fireEvent.click(region.disclosure());
    region.rerender(subject(4));
    act(() => vi.advanceTimersByTime(1000));
    expect(region.calls).toHaveLength(2);
  });

  it("opens an item through the related-record control and marks an item without a surface unavailable", async () => {
    const region = harness(subject(1));
    fireEvent.click(region.disclosure());
    await settle(
      region.calls[0],
      page([reference(1), reference(2, { viewSchemaId: null })]),
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: `Open Record 1 in ${requireViewContract(hosts).title}`,
      }),
    );
    expect(region.open).toHaveBeenCalledWith(
      {
        sheetRef: { kind: "view_schema", id: hosts },
        recordId: subject(1001),
      },
      false,
      undefined,
    );
    expect(screen.getByText("Record 2: unavailable")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Open Record 2/u })).toBeNull();
  });

  it("follows the next page only on Show more and keeps at most one hundred items", async () => {
    const region = harness(subject(1));
    fireEvent.click(region.disclosure());
    const size = workbookRecordReferencePolicy.pageSize;
    for (let pageIndex = 0; pageIndex < 5; pageIndex += 1) {
      const call = region.calls[pageIndex];
      expect(call?.cursor).toBe(pageIndex === 0 ? null : `cursor-${pageIndex}`);
      await settle(
        call,
        page(
          Array.from({ length: size }, (_, index) =>
            reference(pageIndex * size + index),
          ),
          `cursor-${pageIndex + 1}`,
        ),
      );
      act(() => vi.advanceTimersByTime(1000));
      expect(region.calls).toHaveLength(pageIndex + 1);
      const more = screen.queryByRole("button", { name: "Show more" });
      if (pageIndex === 3) {
        expect(more).toBeNull();
        break;
      }
      if (more === null) throw new Error("Show more is missing");
      fireEvent.click(more);
    }
    expect(screen.getAllByRole("listitem").length).toBe(
      workbookRecordReferencePolicy.retainedLimit,
    );
  });

  it("offers Retry and Refresh without running them, and focus stays on the disclosure row", async () => {
    const region = harness(subject(1));
    fireEvent.click(region.disclosure());
    await settle(region.calls[0], {
      kind: "rejected",
      failure: {
        kind: "retryable",
        message: "References could not be loaded.",
      },
    });
    act(() => vi.advanceTimersByTime(10_000));
    expect(region.calls).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(document.activeElement).toBe(region.disclosure());
    expect(region.calls).toHaveLength(2);
    await settle(region.calls[1], page([]));
    expect(screen.getByText("No listed references")).toBeTruthy();
    expect(screen.getByText(recordReferenceScopeSentence(config))).toBeTruthy();
    // A change of another record leaves the listing alone; one of the
    // subject marks it stale and offers Refresh, which reads only on use.
    act(() => region.changes.mark(subject(9)));
    expect(screen.queryByRole("button", { name: "Refresh" })).toBeNull();
    act(() => {
      region.changes.mark(subject(1));
      region.changes.markReceipt({ data: { source_record_id: subject(1) } });
    });
    act(() => vi.advanceTimersByTime(10_000));
    expect(region.calls).toHaveLength(2);
    fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
    expect(document.activeElement).toBe(region.disclosure());
    expect(region.calls.map((call) => call.cursor)).toEqual([null, null, null]);
  });

  it("marks the anchor of an anchored Evidence receipt stale without reading", async () => {
    const region = harness(subject(1));
    fireEvent.click(region.disclosure());
    await settle(region.calls[0], page([]));
    act(() =>
      region.changes.markReceipt({ data: { anchor_record_id: subject(9) } }),
    );
    expect(screen.queryByRole("button", { name: "Refresh" })).toBeNull();
    act(() =>
      region.changes.markReceipt({
        data: {
          anchor_record_id: subject(1),
          link_type: "attached_evidence",
          field_key: null,
        },
      }),
    );
    expect(screen.getByRole("button", { name: "Refresh" })).toBeTruthy();
    expect(region.calls).toHaveLength(1);
  });

  it("names the Show related commands that reach what the list omits", () => {
    let named = 0;
    for (const surface of listWorkbookSurfaceContracts()) {
      const surfaceConfig = surface.contract.inspectorConfig;
      const sentence = recordReferenceScopeSentence(surfaceConfig);
      expect(sentence, surface.viewSchemaId).toMatch(/not every relationship/u);
      for (const feature of surfaceConfig.featureGroups)
        if (feature.routeBinding.kind === "surface_pivot") {
          expect(sentence, surface.viewSchemaId).toContain(feature.label);
          named += 1;
        }
    }
    expect(named).toBeGreaterThan(0);
  });

  it("is unavailable without reading while authorization is lost, and expansion outlives the subject", () => {
    const region = harness(subject(1));
    act(() => region.expansion.set(true));
    expect(region.calls).toHaveLength(1);
    region.rerender(subject(1), new Set(["authorization_lost"]));
    act(() => vi.advanceTimersByTime(1000));
    expect(region.calls.at(-1)?.signal.aborted).toBe(true);
    const reads = region.calls.length;
    fireEvent.click(region.disclosure());
    expect(region.disclosure().getAttribute("aria-disabled")).toBe("true");
    expect(region.expansion.getSnapshot()).toBe(true);
    region.rerender(subject(2), new Set(["authorization_lost"]));
    act(() => vi.advanceTimersByTime(1000));
    expect(region.calls).toHaveLength(reads);
  });
});
