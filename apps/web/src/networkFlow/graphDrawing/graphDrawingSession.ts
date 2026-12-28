import { useMemo, useRef, useState } from "react";
import type { GraphDrawingPositions } from "./graphDrawingArrangement";

export type GraphPresentation = "drawing" | "lists";

/**
 * What the Graph panel remembers about its drawing while the page lives
 * (NF-REQ-054h): the presentation the analyst chose, and the positions
 * computed for the accepted result. Neither is stored, sent, or kept across a
 * reload.
 */
/** The positions computed for the panel's accepted result, held in memory. */
export type GraphDrawingMemory = {
  /** The positions kept for a result, or null. */
  readonly positions: (identity: string) => GraphDrawingPositions | null;
  readonly keep: (identity: string, positions: GraphDrawingPositions) => void;
};

export type GraphDrawingSession = {
  /** The analyst's choice, or null while none has been made. */
  readonly chosen: GraphPresentation | null;
  readonly choose: (presentation: GraphPresentation) => void;
  readonly memory: GraphDrawingMemory;
};

/**
 * The session of the panel whose accepted result has `identity`. Positions
 * are discarded in the render that replaces or clears that result.
 */
export function useGraphDrawingSession(
  identity: string | null,
): GraphDrawingSession {
  const [chosen, choose] = useState<GraphPresentation | null>(null);
  const kept = useRef<{
    readonly identity: string;
    readonly positions: GraphDrawingPositions;
  } | null>(null);
  const current = useRef(identity);
  current.current = identity;
  if (kept.current !== null && kept.current.identity !== identity)
    kept.current = null;
  const memory = useMemo<GraphDrawingMemory>(
    () => ({
      positions: (of) =>
        kept.current?.identity === of ? kept.current.positions : null,
      keep: (of, positions) => {
        // A layout that ends after its result was replaced keeps nothing.
        if (current.current === of) kept.current = { identity: of, positions };
      },
    }),
    [],
  );
  return useMemo(() => ({ chosen, choose, memory }), [chosen, memory]);
}
