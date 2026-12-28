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
 * The positions kept for the accepted result that has `identity`. They are
 * discarded in the render that replaces or clears that result.
 */
function useGraphDrawingMemory(identity: string | null): GraphDrawingMemory {
  const kept = useRef<{
    readonly identity: string;
    readonly positions: GraphDrawingPositions;
  } | null>(null);
  const current = useRef(identity);
  current.current = identity;
  if (kept.current !== null && kept.current.identity !== identity)
    kept.current = null;
  return useMemo<GraphDrawingMemory>(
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
}

/** The session of a panel whose accepted result has `identity`. */
export function useGraphDrawingSession(
  identity: string | null,
): GraphDrawingSession {
  const [chosen, choose] = useState<GraphPresentation | null>(null);
  const memory = useGraphDrawingMemory(identity);
  return useMemo(() => ({ chosen, choose, memory }), [chosen, memory]);
}

/**
 * The sessions of the Graph panel's two results: the exploration result and
 * the saved result its viewer shows. The panel shows one presentation at a
 * time, so the analyst's choice is one choice for both. Each result keeps
 * positions of its own, across the switch between the two.
 */
export function useGraphPanelDrawing(identities: {
  readonly exploration: string | null;
  readonly saved: string | null;
}): {
  readonly exploration: GraphDrawingSession;
  readonly saved: GraphDrawingSession;
} {
  const exploration = useGraphDrawingSession(identities.exploration);
  const savedMemory = useGraphDrawingMemory(identities.saved);
  const saved = useMemo(
    () => ({
      chosen: exploration.chosen,
      choose: exploration.choose,
      memory: savedMemory,
    }),
    [exploration, savedMemory],
  );
  return useMemo(() => ({ exploration, saved }), [exploration, saved]);
}
