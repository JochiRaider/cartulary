import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { WorkbookRecoveryFixture } from "../testing/WorkbookRecoveryFixture";
import { explorationFixture } from "./explorationTestSupport";
import type { GraphDrawingSurfaceProps } from "./graphDrawing/GraphDrawingSurface";
import { useGraphDrawingSession } from "./graphDrawing/graphDrawingSession";
import {
  type ExplorationContributorPage,
  NetworkFlowExplorationPanel,
} from "./NetworkFlowExplorationPanel";
import type { NetworkFlowGraphResult } from "./networkFlowClient";
import {
  type NetworkFlowRequestError,
  networkFlowClientError,
  networkFlowRequestError,
} from "./networkFlowErrors";
import {
  type ExplorationAction,
  type ExplorationNavigation,
  emptyExploration,
  explorationFocusCurrent,
  transitionExploration,
} from "./networkFlowExplorationNavigation";

// jsdom supplies no graphics context, so the canvas itself is proven in the
// browser rows. Here the panel is given a surface that records what it is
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

const page: ExplorationContributorPage = {
  items: [],
  loadState: "ready",
  loadGenerationKey: 0,
  error: null,
  pageNumber: 1,
  paged: false,
  canNext: false,
  canPrevious: false,
  pending: null,
  failed: null,
  notice: null,
  recovery: "none",
  nextPage: () => {},
  canRefresh: false,
  canRestart: false,
  refresh: () => {},
  previousPage: () => {},
  retry: () => {},
  restart: () => {},
};

const refresh = vi.fn();
let state: ExplorationNavigation | null = null;
let navigate: (action: ExplorationAction) => void = () => {};
let showPanel: (shown: boolean) => void = () => {};
/** The workspace's part: it holds the result and the drawing's memory. */
function Subject({
  result,
  stale,
  failure,
}: {
  readonly result: NetworkFlowGraphResult | null;
  readonly stale: boolean;
  readonly failure: NetworkFlowRequestError | null;
}) {
  const [navigation, setNavigation] = useState(() =>
    transitionExploration(
      emptyExploration("reader"),
      result === null ? { type: "clear" } : { type: "accept", result },
    ),
  );
  const [panelShown, setPanelShown] = useState(true);
  state = navigation;
  navigate = (action) =>
    setNavigation((current) => transitionExploration(current, action));
  showPanel = setPanelShown;
  const drawing = useGraphDrawingSession(navigation.identity);
  return panelShown ? (
    <NetworkFlowExplorationPanel
      navigation={navigation}
      contributorPage={page}
      status={{
        loadState: result === null ? "error" : "ready",
        stale,
        failure,
        validationMessage: null,
      }}
      tables={[]}
      canLink={false}
      drawing={drawing}
      onNavigate={navigate}
      onRefreshGraph={refresh}
      onLinkEdge={() => {}}
      onLinkVertex={() => {}}
      isFocusCurrent={(intent) => explorationFocusCurrent(navigation, intent)}
    />
  ) : null;
}
function show(
  result: NetworkFlowGraphResult | null,
  stale = false,
  failure: NetworkFlowRequestError | null = null,
) {
  return render(
    <WorkbookRecoveryFixture>
      <Subject result={result} stale={stale} failure={failure} />
    </WorkbookRecoveryFixture>,
  );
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

afterEach(() => {
  cleanup();
  surface.supported = false;
  surface.mounts = 0;
  surface.props = null;
  surface.shown = null;
  state = null;
  vi.clearAllMocks();
});

describe("Graph panel presentations", () => {
  it("names a refused graph's limit, offers a retry only where repeating can help, and names a graph that still applies", () => {
    const failure = (code: string, status: number, reason_code: string) =>
      networkFlowRequestError(status, {
        error: { code, message: "limit", details: { reason_code, limit: 5 } },
      });
    const refused = failure(
      "network_flow_graph_limit_exceeded",
      413,
      "vertex_limit_exceeded",
    );
    const button = (name: string) => screen.queryByRole("button", { name });
    const first = show(null, false, refused);
    expect(
      screen.getByText("The graph is over its limit of 5 vertices."),
    ).toBeTruthy();
    // A refused first graph has no totals, and none is called the earlier one.
    expect(screen.queryByText(/Query totals/u)).toBeNull();
    expect(screen.queryByText(/Earlier graph/u)).toBeNull();
    expect(button("Retry graph")).toBeNull();
    first.unmount();

    const later = show(explorationFixture(3, 4), false, refused);
    expect(screen.getByText("Earlier graph shown")).toBeTruthy();
    expect(screen.queryByText("Graph ready")).toBeNull();
    expect(screen.getByText(/3 vertices · 4 edges/u)).toBeTruthy();
    expect(button("Retry graph")).toBeNull();
    later.unmount();

    // A query that is wrong as it stands is changed, not repeated.
    const wrong = show(
      null,
      false,
      failure("network_flow_invalid_filter", 400, "invalid_value"),
    );
    expect(button("Retry graph")).toBeNull();
    wrong.unmount();
    const temporary = show(
      null,
      false,
      networkFlowClientError("network_flow_transport_failed"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Retry graph" }));
    expect(refresh).toHaveBeenCalledOnce();
    temporary.unmount();
    show(null, false, networkFlowClientError("network_flow_response_invalid"));
    expect(button("Retry graph")).toBeNull();
  });

  it("shows the lists first where the browser cannot draw, states why under Drawing, and loads no drawing", () => {
    show(explorationFixture(3, 4));
    expect(
      within(
        screen.getByRole("tablist", { name: "Graph presentation" }),
      ).getAllByRole("tab"),
    ).toHaveLength(2);
    expect(selectedTab()).toEqual(["Lists"]);
    expect(tab("Drawing").getAttribute("aria-disabled")).toBeNull();
    expect(
      screen.getAllByRole("button", { name: /^Select vertex/u }),
    ).toHaveLength(3);

    fireEvent.click(tab("Drawing"));
    expect(selectedTab()).toEqual(["Drawing"]);
    expect(
      screen.getByText(
        "This browser cannot draw the graph. Lists shows the same result.",
      ),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: /^Select vertex/u }),
    ).toBeNull();
    expect(screen.queryByRole("application")).toBeNull();
    expect(surface.mounts).toBe(0);

    fireEvent.click(tab("Lists"));
    expect(
      screen.getAllByRole("button", { name: /^Select edge/u }),
    ).toHaveLength(4);
  });

  it("shows the drawing first where one can be made, with the objects of the lists, and keeps the analyst's choice", async () => {
    surface.supported = true;
    show(explorationFixture(3, 4));
    expect(selectedTab()).toEqual(["Drawing"]);
    await screen.findByRole("application", { name: "Graph drawing" });
    expect(drawn().model.vertices).toHaveLength(3);
    expect(drawn().model.lines.flatMap((line) => line.edges)).toHaveLength(4);
    expect(drawn().description).toBe(
      "3 vertices and 4 edges drawn. Lists holds the same objects.",
    );
    expect(
      screen.queryByRole("button", { name: /^Select vertex/u }),
    ).toBeNull();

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

    // Positions are kept for the result while it remains the panel's.
    const identity = state?.identity ?? "";
    const kept = new Map([["a", { x: 1, y: 2 }]]);
    drawn().memory.keep(identity, kept);
    expect(drawn().memory.positions(identity)).toBe(kept);
    drawn().memory.keep("another result", new Map());
    expect(drawn().memory.positions("another result")).toBeNull();

    fireEvent.click(tab("Lists"));
    expect(screen.queryByRole("application")).toBeNull();
    expect(screen.queryByRole("button", { name: "Fit" })).toBeNull();
    // Out of reach, it keeps its place: nothing beside the tabs moves.
    expect(fitCommand.isConnected).toBe(true);
    // The choice and the positions are the workspace's memory: both hold
    // while the panel is away, as on the Saved/Explore switch.
    act(() => showPanel(false));
    act(() => showPanel(true));
    expect(selectedTab()).toEqual(["Lists"]);
    fireEvent.click(tab("Drawing"));
    await screen.findByRole("application", { name: "Graph drawing" });
    expect(drawn().memory.positions(identity)).toBe(kept);

    // A replaced result discards the positions and keeps the choice.
    act(() =>
      navigate({
        type: "accept",
        result: {
          ...explorationFixture(2, 1),
          graph_query_digest: "b".repeat(64),
        },
      }),
    );
    expect(state?.identity).not.toBe(identity);
    expect(selectedTab()).toEqual(["Drawing"]);
    expect(drawn().identity).toBe(state?.identity);
    expect(drawn().memory.positions(identity)).toBeNull();
    expect(drawn().memory.positions(state?.identity ?? "")).toBeNull();
  });

  it("states a stale graph and its recompute command above both presentations", async () => {
    surface.supported = true;
    show(explorationFixture(3, 2), true);
    await screen.findByRole("application", { name: "Graph drawing" });
    // The statement is shown in the panel's summary, beside its live copy.
    const stated = () =>
      screen
        .getAllByText("Graph sources changed. Recompute to continue.")
        .filter((entry) => entry.closest("[aria-live]") === null);
    expect(selectedTab()).toEqual(["Drawing"]);
    expect(stated()).toHaveLength(1);
    expect(
      screen.getByRole("button", { name: /Recompute graph/u }),
    ).toBeTruthy();
    fireEvent.click(tab("Lists"));
    expect(selectedTab()).toEqual(["Lists"]);
    expect(stated()).toHaveLength(1);
    expect(
      screen.getByRole("button", { name: /Recompute graph/u }),
    ).toBeTruthy();
  });

  it("withholds the drawing of a result over its bound and states the counts and the bounds", () => {
    surface.supported = true;
    show(explorationFixture(5_001, 2_501));
    expect(selectedTab()).toEqual(["Lists"]);
    fireEvent.click(tab("Drawing"));
    expect(
      screen.getByText(
        "This result has 5,001 vertices and 2,501 edges. A drawing holds at most 5,000 vertices and 10,000 edges. Lists shows the whole result.",
      ),
    ).toBeTruthy();
    expect(surface.mounts).toBe(0);
  });

  it("selects a pressed vertex and a pressed line of one edge, and lists the edges of a line of several", async () => {
    surface.supported = true;
    // 0→1 twice, 1→2 twice, 2→0 once.
    show(explorationFixture(3, 5));
    await screen.findByRole("application", { name: "Graph drawing" });
    const [vertex] = drawn().model.vertices;
    if (!vertex) throw new Error("Missing vertex");
    act(() => drawn().onPressVertex(vertex.object.vertex_id));
    expect(state?.selection).toEqual(vertex.selector);
    expect(drawn().selectedVertex).toBe(vertex.object.vertex_id);
    expect(drawn().description).toContain(`Selected: vertex ${vertex.label}.`);
    // A press that names no object of the set shown selects nothing.
    act(() => drawn().onPressVertex("no-such-vertex"));
    act(() => drawn().onPressLine("no-such-line"));
    expect(state?.selection).toEqual(vertex.selector);
    expect(
      screen.queryByRole("complementary", { name: "Edges of the line" }),
    ).toBeNull();

    // A line of one edge selects that edge, as its list control does.
    const single = drawn().model.lines.find((line) => line.edges.length === 1);
    const [onlyEdge] = single?.edges ?? [];
    if (!single || !onlyEdge) throw new Error("Missing line of one edge");
    act(() => drawn().onPressLine(single.key));
    expect(state?.selection).toEqual(onlyEdge.selector);
    expect(drawn().selectedVertex).toBeNull();
    expect(drawn().selectedLine).toBe(single.key);
    expect(
      screen.queryByRole("complementary", { name: "Edges of the line" }),
    ).toBeNull();

    const several = drawn().model.lines.find((line) => line.edges.length === 2);
    if (!several) throw new Error("Missing line of several edges");
    act(() => drawn().onPressLine(several.key));
    // No object is selected while the line's edges are listed.
    expect(state?.selection).toBeNull();
    expect(drawn().selectedVertex).toBeNull();
    expect(drawn().selectedLine).toBe(several.key);
    const drawer = screen.getByRole("complementary", {
      name: "Edges of the line",
    });
    expect(drawer.textContent).toContain(
      `Line ${several.firstLabel} → ${several.secondLabel} · source → destination`,
    );
    const choices = within(drawer).getAllByRole("button", {
      name: /^Select edge/u,
    });
    expect(choices).toHaveLength(2);
    const chosen = several.edges[1];
    if (!chosen || !choices[1]) throw new Error("Missing listed edge");
    fireEvent.click(choices[1]);
    expect(state?.selection).toEqual(chosen.selector);
    expect(
      screen.getByRole("complementary", { name: "Graph contributors" }),
    ).toBeTruthy();
    expect(drawn().selectedLine).toBe(several.key);

    // Closing a line's list selects nothing and returns to the drawing.
    act(() => drawn().onPressLine(several.key));
    fireEvent.click(
      screen.getByRole("button", { name: "Close the line's edges" }),
    );
    expect(screen.queryByRole("complementary")).toBeNull();
    expect(state?.selection).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByRole("application", { name: "Graph drawing" }),
    );
  });

  it("clears a selection and the list of a line's edges when the bucket changes", async () => {
    surface.supported = true;
    // The first and last buckets hold edges of the same endpoints, so both
    // draw lines of the same keys. The middle bucket holds nothing.
    show(explorationFixture(3, 5, true));
    await screen.findByRole("application", { name: "Graph drawing" });
    const step = (name: "Next bucket" | "Previous bucket") =>
      fireEvent.click(screen.getByRole("button", { name }));
    const [vertex] = drawn().model.vertices;
    if (!vertex) throw new Error("Missing vertex");
    act(() => drawn().onPressVertex(vertex.object.vertex_id));
    expect(drawn().selectedVertex).toBe(vertex.object.vertex_id);
    step("Next bucket");
    step("Next bucket");
    expect(state?.bucketIndex).toBe(2);
    expect(state?.selection).toBeNull();
    expect(drawn().selectedVertex).toBeNull();
    expect(drawn().selectedLine).toBeNull();
    expect(screen.queryByRole("complementary")).toBeNull();
    step("Previous bucket");
    step("Previous bucket");

    const several = drawn().model.lines.find((line) => line.edges.length === 2);
    if (!several) throw new Error("Missing line of several edges");
    act(() => drawn().onPressLine(several.key));
    expect(
      screen.getByRole("complementary", { name: "Edges of the line" }),
    ).toBeTruthy();
    step("Next bucket");
    step("Next bucket");
    expect(state?.bucketIndex).toBe(2);
    // The last bucket draws a line of the same key, and lists no edges.
    expect(drawn().model.lines.map((line) => line.key)).toContain(several.key);
    expect(drawn().model.lines).not.toContain(several);
    expect(drawn().selectedLine).toBeNull();
    expect(screen.queryByRole("complementary")).toBeNull();
    // Nor does the list return with the bucket it was opened in.
    step("Previous bucket");
    step("Previous bucket");
    expect(state?.bucketIndex).toBe(0);
    expect(drawn().model.lines.map((line) => line.key)).toContain(several.key);
    expect(drawn().selectedLine).toBeNull();
    expect(screen.queryByRole("complementary")).toBeNull();
  });

  it("closes the list of a line's edges when another result replaces the one it was opened in", async () => {
    surface.supported = true;
    const first = explorationFixture(3, 5);
    show(first);
    await screen.findByRole("application", { name: "Graph drawing" });
    const several = drawn().model.lines.find((line) => line.edges.length === 2);
    if (!several) throw new Error("Missing line of several edges");
    act(() => drawn().onPressLine(several.key));
    expect(
      screen.getByRole("complementary", { name: "Edges of the line" }),
    ).toBeTruthy();
    // Another result of the same endpoints, so with lines of the same keys.
    const identity = state?.identity;
    act(() =>
      navigate({
        type: "accept",
        result: { ...first, graph_query_digest: "f".repeat(64) },
      }),
    );
    expect(state?.identity).not.toBe(identity);
    expect(drawn().model.lines.map((line) => line.key)).toContain(several.key);
    expect(drawn().selectedLine).toBeNull();
    expect(screen.queryByRole("complementary")).toBeNull();
  });

  it("states a stopped drawing, draws again on command, and returns to the drawing when it is restored", async () => {
    surface.supported = true;
    show(explorationFixture(3, 4));
    await screen.findByRole("application", { name: "Graph drawing" });
    expect(surface.mounts).toBe(1);
    act(() => drawn().onStopped());
    expect(screen.queryByRole("application")).toBeNull();
    expect(
      screen.getByText("The drawing stopped. Lists shows the same result."),
    ).toBeTruthy();
    expect(selectedTab()).toEqual(["Drawing"]);
    // A restored context brings the same drawing back.
    act(() => drawn().onRestored());
    expect(
      screen.queryByText("The drawing stopped. Lists shows the same result."),
    ).toBeNull();
    expect(
      screen.getByRole("application", { name: "Graph drawing" }),
    ).toBeTruthy();
    expect(surface.mounts).toBe(1);

    act(() => drawn().onStopped());
    fireEvent.click(screen.getByRole("button", { name: "Draw again" }));
    await screen.findByRole("application", { name: "Graph drawing" });
    expect(surface.mounts).toBe(2);
    expect(
      screen.queryByText("The drawing stopped. Lists shows the same result."),
    ).toBeNull();

    // A browser that gives no context for the canvas is stated as one that
    // cannot draw.
    act(() => drawn().onUnavailable());
    expect(
      screen.getByText(
        "This browser cannot draw the graph. Lists shows the same result.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Draw again" })).toBeNull();
  });
});
