import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { useLayoutEffect, useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type {
  NetworkFlowSavedGraph,
  NetworkFlowSavedGraphResult,
} from "../services/networkFlowContractAdapter";
import { explorationFixture } from "./explorationTestSupport";
import type { GraphDrawingSurfaceProps } from "./graphDrawing/GraphDrawingSurface";
import { graphDrawingLineKey } from "./graphDrawing/graphDrawingModel";
import { useGraphPanelDrawing } from "./graphDrawing/graphDrawingSession";
import { NetworkFlowSavedGraphPanel } from "./NetworkFlowSavedGraphPanel";
import type { NetworkFlowGraphSelector } from "./networkFlowClient";
import { graphResultIndex, graphSelectorId } from "./networkFlowGraphObjects";
import { SavedGraphController } from "./SavedGraphController";
import {
  savedGraphBindingFixture,
  savedGraphFixture,
  savedGraphResultFixture,
  savedGraphTestAuthority,
} from "./savedGraphTestSupport";
import { useNetworkFlowSavedGraphController } from "./useNetworkFlowSavedGraphController";

// jsdom supplies no graphics context, so the canvas itself is proven in the
// browser rows. Here the viewer is given a surface that records what it is
// asked to draw and lets a test press its marks.
const surface = vi.hoisted(() => ({
  supported: false,
  mounts: 0,
  props: null as GraphDrawingSurfaceProps | null,
  shown: null as object | null,
}));
vi.mock("./graphDrawing/graphDrawingSupport", () => ({
  graphDrawingSupported: () => surface.supported,
}));
vi.mock("./graphDrawing/GraphDrawingSurface", async () => {
  const { useEffect, useRef } = await import("react");
  return {
    default: (props: GraphDrawingSurfaceProps) => {
      const instance = useRef({}).current;
      surface.props = props;
      surface.shown = instance;
      useEffect(() => {
        surface.mounts += 1;
        return () => {
          // A drawing that replaced this one is already the one shown.
          if (surface.shown === instance) surface.props = null;
        };
      }, [instance]);
      return (
        <div
          ref={props.regionRef}
          role="application"
          aria-label="Graph drawing"
          // biome-ignore lint/a11y/noNoninteractiveTabindex: stands for the drawing's one tab stop.
          tabIndex={0}
        >
          {props.description}
        </div>
      );
    },
  };
});

/** A saved graph whose selected result is built from an exploration result. */
function savedResult(
  vertexCount: number,
  edgeCount: number,
  { temporal = false, binding = savedGraphBindingFixture } = {},
): NetworkFlowSavedGraphResult {
  const base = savedGraphResultFixture(
    savedGraphFixture({
      selected_result_binding: binding,
      latest_job_id: null,
    }),
  );
  const result = explorationFixture(vertexCount, edgeCount, temporal);
  return {
    ...base,
    result: {
      ...result,
      graph_projection_result: {
        ...result.graph_projection_result,
        ...binding,
      },
    },
  };
}

const contributors = vi.fn(
  async (graph: NetworkFlowSavedGraph, selector: NetworkFlowGraphSelector) => ({
    schema_id:
      "cartulary.network_flow.graph_view_contributor_query_result.v3" as const,
    graph_view_id: graph.graph_view_id,
    projection_result_id:
      graph.selected_result_binding?.projection_result_id ?? "",
    selector,
    contributors: [],
    meta: {
      paging: { limit: 100, returned_count: 0, next_cursor_token: null },
    },
  }),
);
/** The result the saved graph's reads return; a test may replace it. */
let served: NetworkFlowSavedGraphResult = savedResult(0, 0);
let showPanel: (shown: boolean) => void = () => {};
let session: ReturnType<typeof useGraphPanelDrawing> | null = null;

/** The workspace's part: it holds the controller and the drawing's memory. */
function Subject() {
  const [controller] = useState(() => new SavedGraphController());
  const [panelShown, setPanelShown] = useState(true);
  showPanel = setPanelShown;
  useLayoutEffect(() => {
    controller.bind(
      {
        list: async () => [served.graph_view],
        get: async () => served.graph_view,
        observationLimit: async () => 4,
        submit: async () => {
          throw new Error("This test submits nothing.");
        },
        readJob: async () => {
          throw new Error("This test observes no job.");
        },
        navigation: { result: async () => served, contributors },
      },
      () => savedGraphTestAuthority,
    );
    return () => controller.dispose();
  }, [controller]);
  const saved = useNetworkFlowSavedGraphController({
    controller,
    enabled: panelShown,
  });
  const drawing = useGraphPanelDrawing({
    exploration: null,
    saved: saved.identity,
  });
  session = drawing;
  return panelShown ? (
    <NetworkFlowSavedGraphPanel
      canCreate={false}
      canRetire={false}
      controller={saved}
      currentGraph={null}
      drawing={drawing.saved}
      tables={[]}
    />
  ) : null;
}
/** Shows the viewer on a saved graph and waits for its result. */
async function show(result: NetworkFlowSavedGraphResult) {
  served = result;
  render(<Subject />);
  fireEvent.click(await screen.findByRole("button", { name: /Graph A/u }));
  await screen.findByText(/^Result ·/u);
}
const tab = (name: "Drawing" | "Lists") => screen.getByRole("tab", { name });
const selectedTab = () =>
  screen
    .getAllByRole("tab")
    .filter((entry) => entry.getAttribute("aria-selected") === "true")
    .map((entry) => entry.textContent);
function drawn(): GraphDrawingSurfaceProps {
  if (surface.props === null) throw new Error("No drawing is shown");
  return surface.props;
}
const listed = (name: "Saved graph vertices" | "Saved graph edges") =>
  within(screen.getByRole("list", { name })).getAllByRole("button");
const pressedEntries = () =>
  [...listed("Saved graph vertices"), ...listed("Saved graph edges")]
    .filter((entry) => entry.getAttribute("aria-pressed") === "true")
    .map((entry) => entry.textContent);
const drawer = (name: "Saved graph contributors" | "Edges of the line") =>
  screen.queryByRole("complementary", { name });
/** The Select control of an object in the lists, while its page is shown. */
const selectControl = (selector: NetworkFlowGraphSelector) =>
  document.querySelector<HTMLElement>(
    `[data-graph-selector-id="${graphSelectorId(selector)}"]`,
  );
const announced = () =>
  screen.getByTestId(networkAnalysisTestId("graph-live-region")).textContent;
/** The selector of the latest contributors request. */
const asked = () => contributors.mock.lastCall?.[1];

afterEach(() => {
  cleanup();
  contributors.mockClear();
  surface.supported = false;
  surface.mounts = 0;
  surface.props = null;
  surface.shown = null;
  session = null;
});

describe("Saved result presentations", () => {
  it("shows a saved result's lists first where the browser cannot draw, states why under Drawing, and loads no drawing", async () => {
    await show(savedResult(3, 4));
    expect(
      within(
        screen.getByRole("tablist", { name: "Graph presentation" }),
      ).getAllByRole("tab"),
    ).toHaveLength(2);
    expect(selectedTab()).toEqual(["Lists"]);
    expect(listed("Saved graph vertices")).toHaveLength(3);
    expect(listed("Saved graph edges")).toHaveLength(4);

    fireEvent.click(tab("Drawing"));
    expect(selectedTab()).toEqual(["Drawing"]);
    expect(
      screen.getByText(
        "This browser cannot draw the graph. Lists shows the same result.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("list", { name: "Saved graph vertices" })).toBe(
      null,
    );
    expect(screen.queryByRole("application")).toBeNull();
    expect(surface.mounts).toBe(0);
    // The saved graph's own states stay above both presentations.
    expect(screen.getByRole("heading", { name: "Graph A" })).toBeTruthy();
  });

  it("shows a saved result's drawing first where one can be made, with exactly the objects of its lists", async () => {
    surface.supported = true;
    await show(savedResult(3, 5));
    expect(selectedTab()).toEqual(["Drawing"]);
    await screen.findByRole("application", { name: "Graph drawing" });
    expect(drawn().identity).not.toBeNull();
    expect(drawn().description).toBe(
      "3 vertices and 5 edges drawn. Lists holds the same objects.",
    );
    const vertices = drawn().model.vertices.map((vertex) => vertex.label);
    const edges = drawn()
      .model.lines.flatMap((line) => line.edges)
      .map((edge) => edge.label);
    expect(screen.queryByRole("list", { name: "Saved graph edges" })).toBe(
      null,
    );
    // The presentations' bar offers Fit while the drawing is shown, before
    // the region in focus order, and Fit is the surface's own command.
    const fit = vi.fn();
    drawn().fitPort.current = fit;
    const fitCommand = screen.getByRole("button", { name: "Fit" });
    expect(
      fitCommand.compareDocumentPosition(screen.getByRole("application")) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    // It stands beside the tabs, so a narrow bar gives it no line of its own.
    expect(fitCommand.previousElementSibling).toBe(
      tab("Drawing").parentElement,
    );
    fireEvent.click(fitCommand);
    expect(fit).toHaveBeenCalledTimes(1);

    fireEvent.click(tab("Lists"));
    expect(screen.queryByRole("application")).toBeNull();
    expect(screen.queryByRole("button", { name: "Fit" })).toBeNull();
    // Out of reach, it keeps its place: nothing beside the tabs moves.
    expect(fitCommand.isConnected).toBe(true);
    expect(
      listed("Saved graph vertices").map((entry) => entry.textContent),
    ).toEqual(vertices);
    expect(
      listed("Saved graph edges")
        .map((entry) => entry.textContent)
        .sort(),
    ).toEqual([...edges].sort());
  });

  it("makes a selection in either presentation the selection of both and asks for contributors by the object's selector", async () => {
    surface.supported = true;
    await show(savedResult(3, 5));
    await screen.findByRole("application", { name: "Graph drawing" });
    const [vertex] = drawn().model.vertices;
    if (!vertex) throw new Error("Missing vertex");
    act(() => drawn().onPressVertex(vertex.object.vertex_id));
    await waitFor(() =>
      expect(drawer("Saved graph contributors")).toBeTruthy(),
    );
    // The request names the object by its selector and nothing of a mark.
    expect(asked()).toEqual(vertex.selector);
    // Design §13.1: the list of saved graphs, the result and the drawer are
    // the viewer's parts, in that order.
    const viewerParts = Array.from(
      screen.getByTestId(networkAnalysisTestId("saved-graphs")).children,
    );
    expect(viewerParts).toHaveLength(3);
    expect(viewerParts[0]).toBe(
      screen.getByRole("navigation", { name: "Saved graphs" }),
    );
    expect(
      viewerParts[1]?.contains(
        screen.getByTestId(networkAnalysisTestId("saved-graph-result")),
      ),
    ).toBe(true);
    expect(viewerParts[2]).toBe(drawer("Saved graph contributors"));
    expect(drawn().selectedVertex).toBe(vertex.object.vertex_id);
    expect(drawn().selectedLine).toBeNull();
    expect(drawn().description).toContain(`Selected: vertex ${vertex.label}.`);
    // A press that names no object of the set shown selects nothing.
    act(() => drawn().onPressVertex("no-such-vertex"));
    act(() => drawn().onPressLine("no-such-line"));
    expect(contributors).toHaveBeenCalledTimes(1);

    fireEvent.click(tab("Lists"));
    expect(pressedEntries()).toEqual([vertex.label]);

    // An edge selected in the lists is the drawing's selected line.
    const [entry] = listed("Saved graph edges");
    if (!entry) throw new Error("Missing edge entry");
    fireEvent.click(entry);
    await waitFor(() => expect(pressedEntries()).toEqual([entry.textContent]));
    const selector = asked();
    if (!selector || selector.kind === "vertex")
      throw new Error("Expected an edge's selector");
    fireEvent.click(tab("Drawing"));
    await screen.findByRole("application", { name: "Graph drawing" });
    const edge = drawn()
      .model.lines.flatMap((line) => line.edges)
      .find((each) => each.selector.source_edge_id === selector.source_edge_id);
    if (!edge) throw new Error("The selected edge is not drawn");
    expect(edge.label).toBe(entry.textContent);
    expect(drawn().selectedVertex).toBeNull();
    expect(drawn().selectedLine).toBe(graphDrawingLineKey(edge));
    expect(drawn().description).toContain(`Selected: edge ${edge.label}.`);
  });

  it("lists the edges of a pressed line of several in the drawer, selects none meanwhile, and selects the one chosen", async () => {
    surface.supported = true;
    // 0→1 twice, 1→2 twice, 2→0 once.
    await show(savedResult(3, 5));
    await screen.findByRole("application", { name: "Graph drawing" });
    const single = drawn().model.lines.find((line) => line.edges.length === 1);
    const [onlyEdge] = single?.edges ?? [];
    if (!single || !onlyEdge) throw new Error("Missing line of one edge");
    act(() => drawn().onPressLine(single.key));
    await waitFor(() =>
      expect(drawer("Saved graph contributors")).toBeTruthy(),
    );
    expect(asked()).toEqual(onlyEdge.selector);
    expect(drawn().selectedLine).toBe(single.key);

    const several = drawn().model.lines.find((line) => line.edges.length === 2);
    if (!several) throw new Error("Missing line of several edges");
    act(() => drawn().onPressLine(several.key));
    await waitFor(() => expect(drawer("Edges of the line")).toBeTruthy());
    // No object is selected while the line's edges are listed.
    expect(drawer("Saved graph contributors")).toBeNull();
    expect(contributors).toHaveBeenCalledTimes(1);
    expect(drawn().selectedVertex).toBeNull();
    expect(drawn().selectedLine).toBe(several.key);
    expect(drawn().description).toContain("Selected: line ");
    const lineDrawer = drawer("Edges of the line");
    if (!lineDrawer) throw new Error("Missing the line's drawer");
    expect(lineDrawer.textContent).toContain(
      `Line ${several.firstLabel} → ${several.secondLabel} · source → destination`,
    );
    const choices = within(lineDrawer).getAllByRole("button", {
      name: /^Select edge/u,
    });
    expect(choices).toHaveLength(2);
    const chosen = several.edges[1];
    if (!chosen || !choices[1]) throw new Error("Missing listed edge");
    fireEvent.click(choices[1]);
    await waitFor(() =>
      expect(drawer("Saved graph contributors")).toBeTruthy(),
    );
    expect(drawer("Edges of the line")).toBeNull();
    expect(asked()).toEqual(chosen.selector);
    expect(drawn().selectedLine).toBe(several.key);
  });

  it("returns focus from the drawer to the drawing's region under Drawing and to the selected entry under Lists, and leaves focus alone when a reload clears the selection", async () => {
    surface.supported = true;
    await show(savedResult(3, 5));
    const region = await screen.findByRole("application", {
      name: "Graph drawing",
    });
    const [vertex] = drawn().model.vertices;
    const several = drawn().model.lines.find((line) => line.edges.length === 2);
    if (!vertex || !several) throw new Error("Missing marks");
    const close = () => {
      const open =
        drawer("Saved graph contributors") ?? drawer("Edges of the line");
      if (!open) throw new Error("No drawer is open");
      return within(open).getByRole("button", { name: "Close" });
    };

    act(() => drawn().onPressVertex(vertex.object.vertex_id));
    await waitFor(() =>
      expect(drawer("Saved graph contributors")).toBeTruthy(),
    );
    close().focus();
    fireEvent.click(close());
    await waitFor(() => expect(drawer("Saved graph contributors")).toBeNull());
    expect(document.activeElement).toBe(region);

    // The list of a line's edges closes by Escape, to the region as well.
    act(() => drawn().onPressLine(several.key));
    await waitFor(() => expect(drawer("Edges of the line")).toBeTruthy());
    close().focus();
    fireEvent.keyDown(close(), { key: "Escape" });
    await waitFor(() => expect(drawer("Edges of the line")).toBeNull());
    expect(document.activeElement).toBe(region);
    expect(drawn().selectedLine).toBeNull();

    fireEvent.click(tab("Lists"));
    const [entry] = listed("Saved graph vertices");
    if (!entry) throw new Error("Missing vertex entry");
    fireEvent.click(entry);
    await waitFor(() =>
      expect(drawer("Saved graph contributors")).toBeTruthy(),
    );
    close().focus();
    // The lists stay where they are scrolled when focus comes back to them.
    const returned = vi.spyOn(entry, "focus");
    fireEvent.keyDown(close(), { key: "Escape" });
    await waitFor(() => expect(drawer("Saved graph contributors")).toBeNull());
    expect(document.activeElement).toBe(entry);
    expect(returned.mock.calls).toEqual([[{ preventScroll: true }]]);

    // A reload that brings another result clears the selection. No command
    // of the drawer closed it, so focus stays where the analyst put it.
    fireEvent.click(entry);
    await waitFor(() =>
      expect(drawer("Saved graph contributors")).toBeTruthy(),
    );
    served = savedResult(2, 1, {
      binding: {
        ...savedGraphBindingFixture,
        projection_result_id: `gpres_${"e".repeat(64)}`,
      },
    });
    const reload = screen.getByRole("button", { name: "Reload" });
    reload.focus();
    // Reload is also where focus goes last, so the place of focus would not
    // tell a return from none. Nothing may ask for focus at all.
    const focused = vi.spyOn(HTMLElement.prototype, "focus");
    try {
      fireEvent.click(reload);
      await waitFor(() =>
        expect(listed("Saved graph vertices")).toHaveLength(2),
      );
      expect(drawer("Saved graph contributors")).toBeNull();
      expect(focused).not.toHaveBeenCalled();
    } finally {
      focused.mockRestore();
    }
    expect(document.activeElement).toBe(reload);
  });

  it("ends a selection, its drawer and a line's list of edges when the bucket changes, and states an empty bucket without a canvas", async () => {
    surface.supported = true;
    // Buckets one and three hold flows between the same four vertices, and
    // bucket two holds none.
    await show(savedResult(4, 5, { temporal: true }));
    const shown = () =>
      screen.findByRole("application", { name: "Graph drawing" });
    await shown();
    expect(screen.getByText("Bucket 1 of 3")).toBeTruthy();
    const resultEdges = served.result.graph_projection_result.edges.map(
      (edge) => edge.edge_id,
    );
    const drawnEdges = () =>
      drawn()
        .model.lines.flatMap((line) => line.edges)
        .map((edge) => edge.object.edge_id)
        .sort();
    expect(drawnEdges()).toEqual(resultEdges.slice(0, 5).sort());
    const next = () => screen.getByRole("button", { name: "Next bucket" });
    const previous = () =>
      screen.getByRole("button", { name: "Previous bucket" });

    // The list of a line's edges belongs to the bucket it was pressed in.
    const several = drawn().model.lines.find((line) => line.edges.length === 2);
    if (!several) throw new Error("Missing line of several edges");
    act(() => drawn().onPressLine(several.key));
    await waitFor(() => expect(drawer("Edges of the line")).toBeTruthy());
    expect(announced()).toContain("2 edges listed for the line ");
    fireEvent.click(next());
    expect(drawer("Edges of the line")).toBeNull();
    expect(screen.getByText("No flows start in this bucket.")).toBeTruthy();
    expect(screen.queryByRole("application")).toBeNull();
    expect(announced()).toBe("Bucket 2 of 3.");
    fireEvent.click(previous());
    await shown();
    expect(drawer("Edges of the line")).toBeNull();
    expect(drawn().selectedLine).toBeNull();

    // So does a selection, with its drawer. Focus stays on the command that
    // changed the bucket.
    const [vertex] = drawn().model.vertices;
    if (!vertex) throw new Error("Missing vertex");
    act(() => drawn().onPressVertex(vertex.object.vertex_id));
    await waitFor(() =>
      expect(drawer("Saved graph contributors")).toBeTruthy(),
    );
    expect(drawn().selectedVertex).toBe(vertex.object.vertex_id);
    next().focus();
    fireEvent.click(next());
    expect(drawer("Saved graph contributors")).toBeNull();
    expect(announced()).toBe("Bucket 2 of 3. Selection cleared.");
    expect(document.activeElement).toBe(next());
    fireEvent.click(next());
    await shown();
    expect(screen.getByText("Bucket 3 of 3")).toBeTruthy();
    // The drawing holds the edges of the bucket shown and no other's. The
    // vertex that was selected is one of its vertices, and is not selected.
    expect(drawnEdges()).toEqual(resultEdges.slice(5).sort());
    expect(
      drawn().model.vertices.map((entry) => entry.object.vertex_id),
    ).toContain(vertex.object.vertex_id);
    expect(drawer("Saved graph contributors")).toBeNull();
    expect(drawn().selectedVertex).toBeNull();
    expect(drawn().description).not.toContain("Selected:");
    fireEvent.click(tab("Lists"));
    expect(pressedEntries()).toEqual([]);
    expect(contributors).toHaveBeenCalledTimes(1);
  });

  it("names the selected object with its temporal context, states that it is on a list page not shown, and reveals it at its Select control", async () => {
    // Two pages of vertices and two of edges in buckets one and three.
    await show(savedResult(501, 1_001, { temporal: true }));
    const [bucket] = graphResultIndex(served.result).bucketObjects;
    const vertex = bucket?.vertices[500];
    const edge = bucket?.edges[1_000];
    const firstVertex = bucket?.vertices[0];
    if (!vertex || !edge || !firstVertex) throw new Error("Missing objects");
    const paging = (kind: "vertices" | "edges") => {
      const nav = document.querySelector<HTMLElement>(
        `nav[aria-label="${kind} navigation"]`,
      );
      if (!nav) throw new Error(`Missing ${kind} navigation`);
      return nav;
    };
    const go = (kind: "vertices" | "edges", to: "Previous" | "Next") =>
      fireEvent.click(within(paging(kind)).getByText(to));
    const words = () => {
      const open = drawer("Saved graph contributors");
      if (!open) throw new Error("No contributors are shown");
      return open.textContent ?? "";
    };
    const offPage = "Selected object is off-page.";

    for (const [kind, entry, title, context] of [
      [
        "vertices",
        vertex,
        `Vertex ${vertex.label}`,
        "Contributors across the full query range.",
      ],
      [
        "edges",
        edge,
        `Edge ${edge.label}`,
        "Contributors in bucket [2026-07-10T00:00:00.000Z, 2026-07-10T01:00:00.000Z).",
      ],
    ] as const) {
      expect(selectControl(entry.selector)).toBeNull();
      go(kind, "Next");
      const control = selectControl(entry.selector);
      if (!control) throw new Error("The second page lacks the object");
      fireEvent.click(control);
      await waitFor(() => expect(asked()).toEqual(entry.selector));
      expect(words()).toContain(title);
      expect(words()).toContain(context);
      expect(words()).not.toContain(offPage);

      // Another page keeps the selection, says where it is and offers it.
      go(kind, "Previous");
      expect(selectControl(entry.selector)).toBeNull();
      expect(words()).toContain(title);
      expect(words()).toContain(offPage);
      expect(announced()).toContain(offPage);
      // Revealing brings the control into view, unlike a return of focus.
      const focused = vi.spyOn(HTMLElement.prototype, "focus");
      try {
        fireEvent.click(screen.getByText("Reveal selected object"));
        expect(focused.mock.calls).toEqual([[{ preventScroll: false }]]);
      } finally {
        focused.mockRestore();
      }
      const revealed = selectControl(entry.selector);
      expect(revealed?.getAttribute("aria-pressed")).toBe("true");
      expect(document.activeElement).toBe(revealed);
      expect(words()).not.toContain(offPage);
    }
    // Neither paging nor revealing asked for contributors again.
    expect(contributors).toHaveBeenCalledTimes(2);

    // Another bucket starts on the first page of both lists.
    expect(paging("vertices").textContent).toContain("Page 2 of 2");
    expect(paging("edges").textContent).toContain("Page 2 of 2");
    fireEvent.click(screen.getByRole("button", { name: "Next bucket" }));
    fireEvent.click(screen.getByRole("button", { name: "Next bucket" }));
    expect(paging("vertices").textContent).toContain("Page 1 of 2");
    expect(paging("edges").textContent).toContain("Page 1 of 2");
    expect(selectControl(firstVertex.selector)).not.toBeNull();
    expect(drawer("Saved graph contributors")).toBeNull();
  });

  it("withholds the drawing of a saved result over its bound and states the counts and the bounds", async () => {
    surface.supported = true;
    await show(savedResult(5_001, 2_501));
    expect(selectedTab()).toEqual(["Lists"]);
    fireEvent.click(tab("Drawing"));
    expect(
      screen.getByText(
        "This result has 5,001 vertices and 2,501 edges. A drawing holds at most 5,000 vertices and 10,000 edges. Lists shows the whole result.",
      ),
    ).toBeTruthy();
    expect(surface.mounts).toBe(0);
  });

  it("keeps the saved result's positions and the panel's one choice while the viewer is away", async () => {
    surface.supported = true;
    await show(savedResult(3, 4));
    await screen.findByRole("application", { name: "Graph drawing" });
    const identity = drawn().identity;
    const kept = new Map([["a", { x: 1, y: 2 }]]);
    drawn().memory.keep(identity, kept);
    fireEvent.click(tab("Lists"));
    expect(session?.exploration.chosen).toBe("lists");
    // The viewer leaves on the switch to Explore and returns as it was.
    act(() => showPanel(false));
    act(() => showPanel(true));
    await screen.findByText(/^Result ·/u);
    expect(selectedTab()).toEqual(["Lists"]);
    fireEvent.click(tab("Drawing"));
    await screen.findByRole("application", { name: "Graph drawing" });
    expect(drawn().identity).toBe(identity);
    expect(drawn().memory.positions(identity)).toBe(kept);
  });
});

describe("Graph panel drawing sessions", () => {
  it("holds one choice of presentation for both results and positions for each", () => {
    type Identities = { exploration: string | null; saved: string | null };
    const first: Identities = { exploration: "explored", saved: "saved" };
    const { result, rerender } = renderHook(
      (identities: Identities) => useGraphPanelDrawing(identities),
      { initialProps: first },
    );
    expect(result.current.exploration.chosen).toBeNull();
    expect(result.current.saved.chosen).toBeNull();
    act(() => result.current.saved.choose("lists"));
    expect(result.current.exploration.chosen).toBe("lists");
    expect(result.current.saved.chosen).toBe("lists");
    act(() => result.current.exploration.choose("drawing"));
    expect(result.current.saved.chosen).toBe("drawing");

    const explored = new Map([["a", { x: 1, y: 2 }]]);
    const saved = new Map([["b", { x: 3, y: 4 }]]);
    result.current.exploration.memory.keep("explored", explored);
    result.current.saved.memory.keep("saved", saved);
    // Neither result's positions are the other's.
    expect(result.current.exploration.memory.positions("saved")).toBeNull();
    expect(result.current.saved.memory.positions("explored")).toBeNull();
    // Replacing one result discards its positions and keeps the other's.
    rerender({ exploration: "explored again", saved: "saved" });
    expect(result.current.exploration.memory.positions("explored")).toBeNull();
    expect(result.current.saved.memory.positions("saved")).toBe(saved);
    rerender({ exploration: "explored again", saved: null });
    expect(result.current.saved.memory.positions("saved")).toBeNull();
    expect(result.current.saved.chosen).toBe("drawing");
  });
});
