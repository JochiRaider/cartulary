import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  lazy,
  type ReactNode,
  Suspense,
  useRef,
  useState,
} from "react";
import { Button } from "../../shared/controls/controls";
import { countNoun } from "../../shared/countNoun";
import { ViewTabs } from "../NetworkFlowViewTabs";
import type { NetworkFlowGraphSelector } from "../networkFlowClient";
import type { GraphResultIndex } from "../networkFlowGraphObjects";
import { GraphDrawingPending } from "./GraphDrawingPending";
import {
  type GraphDrawingLine,
  type GraphDrawingModel,
  graphDrawingEdgeBound,
  graphDrawingLineLabel,
  graphDrawingOverBound,
  graphDrawingVertexBound,
} from "./graphDrawingModel";
import type {
  GraphDrawingSession,
  GraphPresentation,
} from "./graphDrawingSession";
import { graphDrawingSupported } from "./graphDrawingSupport";

// The drawing brings its library with it, so it is a module of its own that
// loads when a drawing is first shown.
const GraphDrawingSurface = lazy(() => import("./GraphDrawingSurface"));

const panelId = "network-flow-graph-presentation-panel";
const tabId = (presentation: GraphPresentation) =>
  `network-flow-graph-presentation-tab-${presentation}`;
const wholeNumber = (value: number) => value.toLocaleString("en-US");

/**
 * The two presentations of one accepted graph result (NF-REQ-054h) as their
 * host holds them: which one is shown, and why the drawing is withheld when
 * it is. The exploration panel and the saved result viewer are the hosts.
 */
export function useGraphPresentations({
  session,
  identity,
  counts,
}: {
  /** The host's memory of its drawing, which outlives the host. */
  readonly session: GraphDrawingSession;
  /** The identity of the host's accepted result, or null without one. */
  readonly identity: string | null;
  /** The vertices and edges of the whole result. */
  readonly counts: { readonly vertices: number; readonly edges: number };
}) {
  // Why the current result's canvas is not drawing, when it is not.
  const [fault, setFault] = useState<{
    readonly identity: string | null;
    readonly kind: "stopped" | "unavailable";
  } | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [selectionInView, setSelectionInView] = useState(true);
  const region = useRef<HTMLDivElement | null>(null);
  const centerPort = useRef<(() => void) | null>(null);
  const fitPort = useRef<(() => void) | null>(null);
  const supported = graphDrawingSupported();
  const overBound = graphDrawingOverBound(counts);
  // The drawing is shown first where one can be shown (NF-REQ-054h).
  const shown: GraphPresentation =
    session.chosen ?? (supported && !overBound ? "drawing" : "lists");
  return {
    session,
    identity,
    counts,
    supported,
    overBound,
    shown,
    fault: fault !== null && fault.identity === identity ? fault.kind : null,
    attempt,
    /** Whether the selection is inside the shown part of the drawing. */
    selectionInView,
    /**
     * The drawing's region while a drawing is mounted. A stopped drawing
     * keeps its region out of sight, so focus goes there only without a
     * fault.
     */
    region,
    centerPort,
    fitPort,
    setFault,
    setAttempt,
    setSelectionInView,
  };
}
export type GraphPresentations = ReturnType<typeof useGraphPresentations>;

/** The tablist that chooses between `Drawing` and `Lists` (Design §13.1). */
export function GraphPresentationTabs({
  presentations,
}: {
  readonly presentations: GraphPresentations;
}) {
  return (
    <ViewTabs
      label="Graph presentation"
      panelId={panelId}
      selected={presentations.shown}
      style={tabsStyle}
      tabId={tabId}
      tabs={[
        {
          value: "drawing",
          testId: networkAnalysisTestId("graph-presentation-drawing"),
          enabled: true,
          content: "Drawing",
        },
        {
          value: "lists",
          testId: networkAnalysisTestId("graph-presentation-lists"),
          enabled: true,
          content: "Lists",
        },
      ]}
      onSelect={(presentation) => {
        // Leaving a stopped drawing ends it; returning draws anew.
        presentations.setFault((current) =>
          current?.kind === "stopped" ? null : current,
        );
        presentations.session.choose(presentation);
      }}
    />
  );
}

/**
 * The command that fits every mark in the region (Design §13.1), for the
 * host's bar. It is offered while a drawing is shown. The host places it
 * beside the tabs, before what the bar says of the result, so that a narrow
 * bar gives it no line of its own. Under `Lists` it keeps its place out of
 * sight and out of reach, so that choosing a tab moves nothing beside it.
 */
export function GraphDrawingFit({
  presentations,
  drawn,
}: {
  readonly presentations: GraphPresentations;
  /** Whether the host's result has an object to draw. */
  readonly drawn: boolean;
}) {
  if (
    !drawn ||
    presentations.identity === null ||
    !presentations.supported ||
    presentations.overBound ||
    presentations.fault !== null
  )
    return null;
  return (
    <Button
      size="compact"
      tone="secondary"
      style={presentations.shown === "drawing" ? undefined : outOfSightStyle}
      onClick={() => presentations.fitPort.current?.()}
    >
      Fit
    </Button>
  );
}

/**
 * The steps through a temporal result's buckets, for the rows above its
 * presentations. The two commands and the bucket's number hold one line in
 * the narrowest result column. The bucket's range and counts follow them
 * where that line has room, and stand below it otherwise.
 */
export function GraphBucketNavigation({
  label,
  buckets,
  bucketIndex,
  style,
  onSelect,
}: {
  readonly label: string;
  readonly buckets: GraphResultIndex["buckets"];
  readonly bucketIndex: number;
  /** The inset of the host's rows, where the host has none itself. */
  readonly style?: CSSProperties;
  readonly onSelect: (bucketIndex: number) => void;
}) {
  const bucket = buckets[bucketIndex];
  if (bucket === undefined) return null;
  return (
    <nav aria-label={label} style={{ ...bucketNavigationStyle, ...style }}>
      <Button
        aria-label="Previous bucket"
        size="compact"
        tone="secondary"
        disabled={bucketIndex === 0}
        onClick={() => onSelect(bucketIndex - 1)}
      >
        Previous
      </Button>
      <strong>
        Bucket {bucketIndex + 1} of {buckets.length}
      </strong>
      <Button
        aria-label="Next bucket"
        size="compact"
        tone="secondary"
        disabled={bucketIndex + 1 >= buckets.length}
        onClick={() => onSelect(bucketIndex + 1)}
      >
        Next
      </Button>
      <span style={bucketExtentStyle}>
        [{bucket.start_utc}, {bucket.end_utc}) ·{" "}
        {countNoun(bucket.unique_vertex_count, "vertex", "vertices")} ·{" "}
        {countNoun(bucket.edge_count, "edge", "edges")} ·{" "}
        {countNoun(bucket.contributing_row_count, "row", "rows")}
      </span>
    </nav>
  );
}

/** What a host asks the drawing to show of its result. */
export type GraphDrawingRequest = {
  readonly index: GraphResultIndex;
  /** The objects the host's lists show, gathered into marks. */
  readonly model: GraphDrawingModel;
  /** The projected identifier of the selected vertex, when it is drawn. */
  readonly selectedVertex: string | null;
  /** The key of the selected line, when it is drawn. */
  readonly selectedLine: string | null;
  /** The selection in words, such as `vertex 192.0.2.1`. */
  readonly selected: string | null;
  /** Selects an object as its Select control in the lists does. */
  readonly onSelect: (selector: NetworkFlowGraphSelector) => void;
  /** Lists the edges of a line that stands for several. */
  readonly onOpenLine: (line: GraphDrawingLine) => void;
};

/**
 * The panel of the presentation tablist. Under `Lists` it holds the host's
 * lists. Under `Drawing` it holds the drawing, or the statement of why there
 * is none; `drawing` is null while the result has no object to draw, and the
 * host then shows its own empty state.
 */
export function GraphPresentationPanel({
  presentations,
  style,
  lists,
  drawing,
}: {
  readonly presentations: GraphPresentations;
  /** The panel's box. A statement takes its own height in it. */
  readonly style: CSSProperties;
  readonly lists: ReactNode;
  readonly drawing: GraphDrawingRequest | null;
}) {
  const { identity, counts, fault, shown } = presentations;
  // A press on a vertex or on a line of one edge selects that object; a
  // press on a line of several edges lists them (NF-REQ-054h).
  const pressVertex = (vertexId: string) => {
    const entry = drawing?.model.vertices.find(
      (vertex) => vertex.object.vertex_id === vertexId,
    );
    if (entry) drawing?.onSelect(entry.selector);
  };
  const pressLine = (key: string) => {
    const line = drawing?.model.lines.find((each) => each.key === key);
    const [only, ...others] = line?.edges ?? [];
    if (line === undefined || only === undefined) return;
    if (others.length === 0) drawing?.onSelect(only.selector);
    else drawing?.onOpenLine(line);
  };
  return (
    <div
      aria-labelledby={tabId(shown)}
      id={panelId}
      role="tabpanel"
      style={style}
    >
      {shown === "lists" ? (
        lists
      ) : drawing === null ||
        identity === null ? null : !presentations.supported ||
        fault === "unavailable" ? (
        <p className="network-flow-status">
          This browser cannot draw the graph. Lists shows the same result.
        </p>
      ) : presentations.overBound ? (
        <p className="network-flow-status">
          This result has {wholeNumber(counts.vertices)} vertices and{" "}
          {wholeNumber(counts.edges)} edges. A drawing holds at most{" "}
          {wholeNumber(graphDrawingVertexBound)} vertices and{" "}
          {wholeNumber(graphDrawingEdgeBound)} edges. Lists shows the whole
          result.
        </p>
      ) : (
        <>
          {fault === "stopped" ? (
            <div className="network-flow-status" style={statementStyle}>
              <span>The drawing stopped. Lists shows the same result.</span>
              <Button
                tone="secondary"
                onClick={() => {
                  presentations.setFault(null);
                  presentations.setAttempt((current) => current + 1);
                }}
              >
                Draw again
              </Button>
            </div>
          ) : null}
          {/* A stopped drawing keeps its canvas out of sight: the browser
              may restore its graphics context, and the drawing then
              returns as it was. */}
          <div style={fault === "stopped" ? withheldStyle : presentationStyle}>
            <Suspense
              fallback={
                <GraphDrawingPending count={drawing.index.vertices.length} />
              }
            >
              <GraphDrawingSurface
                key={`${identity}:${presentations.attempt}`}
                identity={identity}
                result={drawing.index}
                model={drawing.model}
                memory={presentations.session.memory}
                selectedVertex={drawing.selectedVertex}
                selectedLine={drawing.selectedLine}
                description={`${countNoun(drawing.model.vertices.length, "vertex", "vertices")} and ${countNoun(
                  drawing.model.lines.reduce(
                    (count, line) => count + line.edges.length,
                    0,
                  ),
                  "edge",
                  "edges",
                )} drawn. ${
                  drawing.selected === null
                    ? ""
                    : `Selected: ${drawing.selected}. `
                }Lists holds the same objects.`}
                regionRef={presentations.region}
                centerPort={presentations.centerPort}
                fitPort={presentations.fitPort}
                onPressVertex={pressVertex}
                onPressLine={pressLine}
                onSelectionInView={presentations.setSelectionInView}
                onStopped={() =>
                  presentations.setFault({ identity, kind: "stopped" })
                }
                onRestored={() => presentations.setFault(null)}
                onUnavailable={() =>
                  presentations.setFault({ identity, kind: "unavailable" })
                }
              />
            </Suspense>
          </div>
        </>
      )}
    </div>
  );
}

/**
 * What a host's drawer says of its selection below its title (Design §13.1):
 * the time the contributors cover, or what a line stands for; and where the
 * selection is, when the shown presentation does not show it, with the
 * command that brings it into view.
 */
export function GraphSelectionContext({
  presentations,
  line,
  selection,
  offPage,
  onReveal,
}: {
  readonly presentations: GraphPresentations;
  /** The line whose edges the drawer lists, while it lists them. */
  readonly line: GraphDrawingLine | null;
  readonly selection: NetworkFlowGraphSelector | null;
  /** Whether the selected object is on a list page that is not shown. */
  readonly offPage: boolean;
  readonly onReveal: () => void;
}) {
  return (
    <>
      <p style={contextStyle}>
        {line !== null
          ? `This line stands for ${countNoun(line.edges.length, "edge", "edges")}. Select one to see its contributors.`
          : selection?.kind === "time_bucket_edge"
            ? `Contributors in bucket [${selection.bucket_start_utc}, ${selection.bucket_end_utc}).`
            : "Contributors across the full query range."}
      </p>
      {presentations.shown === "drawing" && !presentations.selectionInView ? (
        <div>
          <span>Selected object is outside the view. </span>
          <Button
            tone="secondary"
            onClick={() => presentations.centerPort.current?.()}
          >
            Center selected object
          </Button>
        </div>
      ) : null}
      {presentations.shown === "lists" && offPage ? (
        <div>
          <span>Selected object is off-page. </span>
          <Button tone="secondary" onClick={onReveal}>
            Reveal selected object
          </Button>
        </div>
      ) : null}
    </>
  );
}

/**
 * The host's polite announcements (Design §13.1): the edges a pressed line
 * lists, and otherwise what the host has to say of its result.
 */
export function GraphAnnouncement({
  line,
  children,
}: {
  readonly line: GraphDrawingLine | null;
  readonly children: string;
}) {
  return (
    <span
      aria-live="polite"
      data-testid={networkAnalysisTestId("graph-live-region")}
      style={visuallyHiddenStyle}
    >
      {line === null
        ? children
        : `${countNoun(line.edges.length, "edge", "edges")} listed for the line ${graphDrawingLineLabel(line)}.`}
    </span>
  );
}

const tabsStyle = {
  display: "flex",
  alignItems: "center",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

const outOfSightStyle = { visibility: "hidden" } satisfies CSSProperties;

const bucketNavigationStyle = {
  alignItems: "center",
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs) var(--ct-spacing-sm)",
} satisfies CSSProperties;

const bucketExtentStyle = {
  fontSize: "var(--ct-typography-metadata-fontSize)",
  overflowWrap: "anywhere",
} satisfies CSSProperties;

const presentationStyle = {
  flex: "1 1 0",
  display: "flex",
  flexDirection: "column",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const withheldStyle = { display: "none" } satisfies CSSProperties;

const statementStyle = {
  display: "flex",
  alignItems: "center",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
} satisfies CSSProperties;

const contextStyle = {
  margin: 0,
  padding: "var(--ct-spacing-xs)",
  overflowWrap: "anywhere",
  fontSize: "var(--ct-typography-metadata-fontSize)",
} satisfies CSSProperties;

const visuallyHiddenStyle = {
  blockSize: 1,
  clip: "rect(0 0 0 0)",
  clipPath: "inset(50%)",
  inlineSize: 1,
  overflow: "hidden",
  position: "absolute",
  whiteSpace: "nowrap",
} satisfies CSSProperties;
