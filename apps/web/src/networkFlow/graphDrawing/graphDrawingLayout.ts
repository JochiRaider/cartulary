import {
  type GraphDrawingArrangement,
  type GraphDrawingPositions,
  graphDrawingLayoutIterations,
  graphDrawingPositions,
} from "./graphDrawingArrangement";
import type { GraphDrawingLayoutJob } from "./graphDrawingLayoutSteps";

/**
 * Computes the positions of an arrangement in a worker of the page's own
 * origin, so that typing and selection stay free while it runs. `stop` ends
 * the worker; a stopped layout never answers.
 */
export function arrangeGraphDrawing(
  arrangement: GraphDrawingArrangement,
  done: (positions: GraphDrawingPositions) => void,
  failed: () => void,
): { readonly stop: () => void } {
  if (arrangement.joined.length === 0) {
    done(graphDrawingPositions(arrangement, new Float32Array(0)));
    return { stop: () => {} };
  }
  const worker = new Worker(
    new URL("./graphDrawingLayout.worker.ts", import.meta.url),
    { type: "module" },
  );
  worker.onmessage = (event: MessageEvent<Float32Array>) => {
    worker.terminate();
    done(graphDrawingPositions(arrangement, event.data));
  };
  worker.onerror = () => {
    worker.terminate();
    failed();
  };
  const job: GraphDrawingLayoutJob = {
    count: arrangement.joined.length,
    // The arrangement keeps its own pairs; the worker takes a copy.
    pairs: arrangement.pairs.slice(),
    iterations: graphDrawingLayoutIterations,
  };
  worker.postMessage(job, [job.pairs.buffer]);
  return { stop: () => worker.terminate() };
}
