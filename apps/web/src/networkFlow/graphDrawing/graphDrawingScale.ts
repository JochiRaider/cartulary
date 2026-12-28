import type { ExplorationIndex } from "../networkFlowExplorationNavigation";
import { graphDrawingCount, graphDrawingModel } from "./graphDrawingModel";

/** A drawing with more lines than this takes the second row of Design §13.1's table. */
export const graphDrawingFaintAbove = 1_000;

/**
 * How the counts of one result become sizes (Design §13.1): one row of the
 * table, and the greatest counts of the result. One scale serves every
 * bucket, so a mark keeps its size from bucket to bucket. Sizes are in CSS px.
 */
export type GraphDrawingScale = {
  readonly vertexLeast: number;
  readonly vertexSpan: number;
  readonly lineLeast: number;
  readonly lineSpan: number;
  readonly lineOpacity: number;
  readonly greatestFlowCount: number;
  readonly greatestRowCount: number;
};

const atMost = {
  vertexLeast: 6,
  vertexSpan: 22,
  lineLeast: 1,
  lineSpan: 5,
  lineOpacity: 1,
};
const moreThan = {
  vertexLeast: 3,
  vertexSpan: 19,
  lineLeast: 1,
  lineSpan: 2,
  lineOpacity: 0.25,
};

/**
 * The scale of a whole result. The row is chosen by the drawing with the
 * most lines, the result's own or any one bucket's, and the greatest row
 * count is taken over the lines of every one of them.
 */
export function graphDrawingScale(
  result: Pick<
    ExplorationIndex,
    "vertices" | "edges" | "temporal" | "bucketObjects"
  >,
): GraphDrawingScale {
  let mostLines = 0;
  let greatestRowCount = 0;
  for (const objects of result.temporal ? result.bucketObjects : [result]) {
    const { lines } = graphDrawingModel(objects);
    mostLines = Math.max(mostLines, lines.length);
    for (const line of lines)
      greatestRowCount = Math.max(greatestRowCount, line.rowCount);
  }
  let greatestFlowCount = 0;
  for (const vertex of result.vertices)
    greatestFlowCount = Math.max(
      greatestFlowCount,
      graphDrawingCount(vertex.object.properties.flow_row_count),
    );
  return {
    ...(mostLines > graphDrawingFaintAbove ? moreThan : atMost),
    greatestFlowCount,
    greatestRowCount,
  };
}

/** The square root of a count's share of the greatest, so that area follows the count. */
const rootShare = (count: number, greatest: number) =>
  greatest > 0 ? Math.sqrt(Math.min(count, greatest) / greatest) : 0;

/** A vertex's diameter from its flow count. */
export function graphDrawingDiameter(
  scale: GraphDrawingScale,
  flowCount: number,
): number {
  return (
    scale.vertexLeast +
    scale.vertexSpan * rootShare(flowCount, scale.greatestFlowCount)
  );
}

/** A line's width from its row count. */
export function graphDrawingWidth(
  scale: GraphDrawingScale,
  rowCount: number,
): number {
  return (
    scale.lineLeast +
    scale.lineSpan * rootShare(rowCount, scale.greatestRowCount)
  );
}
