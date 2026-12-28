import type { GraphDrawingModel } from "./graphDrawingModel";

/**
 * What a selection picks out of one drawing (Design §13.1): the selected
 * vertex and line, and the marks joined to them. For a vertex those are its
 * lines and the vertices at their other ends; for a line, its two endpoints.
 * Every other mark of the drawing is muted.
 */
export type GraphDrawingEmphasis = {
  readonly vertex: string | null;
  readonly line: string | null;
  readonly joinedVertices: ReadonlySet<string>;
  readonly joinedLines: ReadonlySet<string>;
};

/**
 * The emphasis a selection gives a drawing, or null where the drawing holds
 * neither the selected vertex nor the selected line: a selection made in
 * another bucket mutes nothing here.
 */
export function graphDrawingEmphasis(
  model: GraphDrawingModel,
  selectedVertex: string | null,
  selectedLine: string | null,
): GraphDrawingEmphasis | null {
  const vertex =
    selectedVertex !== null &&
    model.vertices.some((each) => each.object.vertex_id === selectedVertex)
      ? selectedVertex
      : null;
  const line =
    selectedLine === null
      ? undefined
      : model.lines.find((each) => each.key === selectedLine);
  if (vertex === null && line === undefined) return null;
  const joinedVertices = new Set<string>();
  const joinedLines = new Set<string>();
  if (line !== undefined) joinedVertices.add(line.first).add(line.second);
  if (vertex !== null)
    for (const each of model.lines) {
      if (each.first !== vertex && each.second !== vertex) continue;
      joinedLines.add(each.key);
      joinedVertices.add(each.first).add(each.second);
    }
  // A selected mark is selected, not joined to itself.
  if (vertex !== null) joinedVertices.delete(vertex);
  if (line !== undefined) joinedLines.delete(line.key);
  return { vertex, line: line?.key ?? null, joinedVertices, joinedLines };
}
