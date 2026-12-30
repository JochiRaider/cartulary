import { describe, expect, it, vi } from "vitest";
import type {
  NetworkFlowSavedGraphContributorResult,
  NetworkFlowSavedGraphResult,
} from "../services/networkFlowContractAdapter";
import { explorationFixture } from "./explorationTestSupport";
import {
  initialSavedGraphResultState,
  SavedGraphResultNavigation,
  type SavedGraphResultPort,
} from "./SavedGraphResultNavigation";
import {
  deferredSavedGraph,
  savedGraphBindingFixture,
  savedGraphFixture,
  savedGraphResultFixture,
  savedGraphSelectorFixture,
} from "./savedGraphTestSupport";

const selected = () =>
  savedGraphFixture({ selected_result_binding: savedGraphBindingFixture });
const page = (
  graph = selected(),
  cursor: string | null = null,
  selector: NetworkFlowSavedGraphContributorResult["selector"] = savedGraphSelectorFixture,
): NetworkFlowSavedGraphContributorResult => ({
  schema_id: "cartulary.network_flow.graph_view_contributor_query_result.v3",
  graph_view_id: graph.graph_view_id,
  projection_result_id: savedGraphBindingFixture.projection_result_id,
  selector,
  contributors: [],
  meta: {
    paging: { limit: 100, returned_count: 0, next_cursor_token: cursor },
  },
});
/** The selected binding's result with the objects of an exploration result. */
const resultOf = (
  objects: NetworkFlowSavedGraphResult["result"],
): NetworkFlowSavedGraphResult => ({
  ...savedGraphResultFixture(),
  result: {
    ...objects,
    graph_projection_result: {
      ...objects.graph_projection_result,
      ...savedGraphBindingFixture,
    },
  },
});
function setup() {
  let state = initialSavedGraphResultState(),
    current = true;
  const port: SavedGraphResultPort = {
    result: vi.fn(async () => savedGraphResultFixture()),
    contributors: vi.fn(async () => page()),
  };
  const navigation = new SavedGraphResultNavigation((next) => {
    state = next;
  });
  navigation.bind(port);
  navigation.authorize(selected(), () => current);
  return {
    navigation,
    port,
    state: () => state,
    /** Loads the result and shows the viewer, which alone navigates it. */
    open: async () => {
      await navigation.loadResult();
      navigation.setActive(true);
    },
    loseAuthority: () => {
      current = false;
      navigation.clear();
    },
  };
}
describe("Saved graph semantic result continuity", () => {
  it("retains the exact result and contributor context through rename and unchanged declaration polling", async () => {
    const { navigation, port, state, open } = setup();
    vi.mocked(port.result).mockResolvedValue(
      resultOf(explorationFixture(501, 2)),
    );
    await open();
    const first = state().view.result;
    const selector = state().view.index?.vertices[0]?.selector;
    if (!first || !selector) throw new Error("Missing result");
    vi.mocked(port.contributors).mockResolvedValue(
      page(selected(), null, selector),
    );
    await navigation.navigate({ type: "page", kind: "vertices", page: 1 });
    await navigation.navigate({ type: "select", selector });
    navigation.authorize(
      { ...selected(), display_name: "Renamed", graph_view_version: 2 },
      () => true,
    );
    navigation.authorize(structuredClone(selected()), () => true);
    expect(state().view.result).toBe(first);
    expect(state().view.vertexPage).toBe(1);
    expect(state().view.selection).toEqual(selector);
    expect(port.result).toHaveBeenCalledTimes(1);
    expect(port.contributors).toHaveBeenCalledTimes(1);
  });
  it("keeps a prior result during pending refresh and failed reads but clears removed bindings immediately", async () => {
    const { navigation, port, state } = setup();
    await navigation.loadResult();
    const first = state().view.result;
    navigation.authorize(
      {
        ...selected(),
        latest_job_id: "00000000-0000-4000-8000-000000000099",
        graph_view_version: 2,
        materialization_generation: 2,
      },
      () => true,
    );
    vi.mocked(port.result).mockRejectedValueOnce(new Error("unavailable"));
    await navigation.loadResult();
    expect(state().resultState).toBe("error");
    expect(state().view.result).toBe(first);
    navigation.authorize(
      {
        ...selected(),
        last_failure_code: "network_flow_graph_materialization_timeout",
        last_failed_at: "2026-09-09T12:00:01Z",
      },
      () => true,
    );
    expect(state().view.result).toBe(first);
    navigation.authorize(savedGraphFixture(), () => true);
    expect(state().view.result).toBeNull();
    expect(state().view.selection).toBeNull();
  });
  it("fences deferred results across A to B to A and protected-scope replacement", async () => {
    const { navigation, port, state, loseAuthority } = setup();
    const a = deferredSavedGraph<NetworkFlowSavedGraphResult>();
    vi.mocked(port.result).mockReturnValueOnce(a.promise);
    const loading = navigation.loadResult();
    const b = { ...selected(), graph_view_id: `nfgv_${"b".repeat(32)}` };
    navigation.authorize(b, () => true);
    navigation.authorize(selected(), () => true);
    a.resolve(savedGraphResultFixture());
    await loading;
    expect(state().view.result).toBeNull();
    const late = deferredSavedGraph<NetworkFlowSavedGraphResult>();
    vi.mocked(port.result).mockReturnValueOnce(late.promise);
    const next = navigation.loadResult();
    loseAuthority();
    late.resolve(savedGraphResultFixture());
    await next;
    expect(state().view.result).toBeNull();
  });
  it("fences contributors by graph binding selector and request generation and keeps only one page", async () => {
    const { navigation, port, state, open } = setup();
    await open();
    const late = deferredSavedGraph<NetworkFlowSavedGraphContributorResult>();
    vi.mocked(port.contributors).mockReturnValueOnce(late.promise);
    const selecting = navigation.navigate({
      type: "select",
      selector: savedGraphSelectorFixture,
    });
    navigation.authorize(
      { ...selected(), graph_view_id: `nfgv_${"b".repeat(32)}` },
      () => true,
    );
    late.resolve(page());
    await selecting;
    expect(state().view.selection).toBeNull();
    expect(state().contributors).toEqual([]);
    navigation.authorize(selected(), () => true);
    await navigation.loadResult();
    vi.mocked(port.contributors).mockResolvedValueOnce(
      page(selected(), "opaque-next"),
    );
    await navigation.navigate({
      type: "select",
      selector: savedGraphSelectorFixture,
    });
    await navigation.loadContributors(true);
    expect(vi.mocked(port.contributors).mock.calls.at(-1)?.[2]).toBe(
      "opaque-next",
    );
    expect(state().contributorPage).toBe(1);
    await navigation.loadContributors();
    expect(vi.mocked(port.contributors).mock.calls.at(-1)?.[2]).toBeUndefined();
    expect(state().contributorPage).toBe(0);
  });
  it("ends a selection and its contributors with its bucket and keeps them across the list pages of one", async () => {
    const { navigation, port, state, open } = setup();
    vi.mocked(port.result).mockResolvedValue(
      resultOf(explorationFixture(501, 501, true)),
    );
    await open();
    const selector =
      state().view.index?.bucketObjects[0]?.vertices[0]?.selector;
    if (!selector) throw new Error("Missing vertex");
    const late = deferredSavedGraph<NetworkFlowSavedGraphContributorResult>();
    vi.mocked(port.contributors).mockReturnValueOnce(late.promise);
    const selecting = navigation.navigate({ type: "select", selector });
    await navigation.navigate({ type: "page", kind: "vertices", page: 1 });
    expect(state().view).toMatchObject({ vertexPage: 1, selection: selector });
    expect(state().contributorState).toBe("loading");
    const signal = vi.mocked(port.contributors).mock.lastCall?.[3];
    expect(signal?.aborted).toBe(false);

    // Bucket three holds the same vertex, and the selection ends all the same.
    await navigation.navigate({ type: "bucket", index: 2 });
    expect(state().view).toMatchObject({
      bucketIndex: 2,
      vertexPage: 0,
      selection: null,
      notice: "Bucket 3 of 3. Selection cleared.",
    });
    expect(signal?.aborted).toBe(true);
    late.resolve(page(selected(), "opaque-next", selector));
    await selecting;
    expect(state().contributorState).toBe("idle");
    expect(state().nextContributorCursor).toBeNull();
    expect(port.contributors).toHaveBeenCalledTimes(1);
  });
  it("distinguishes initial failure from a failed reread and rejects cross-binding result labeling", async () => {
    const { navigation, port, state } = setup();
    const other = savedGraphResultFixture({
      ...selected(),
      selected_result_binding: {
        ...savedGraphBindingFixture,
        canonical_output_sha256: "e".repeat(64),
      },
    });
    vi.mocked(port.result).mockResolvedValueOnce(other);
    await navigation.loadResult();
    expect(state().resultState).toBe("error");
    expect(state().view.result).toBeNull();
    navigation.authorize(selected(), () => true);
    await navigation.loadResult();
    expect(state().view.result?.graph_projection_result.graph_view_id).toBe(
      selected().graph_view_id,
    );
  });
});
