import {
  type GraphDrawingLayoutJob,
  graphDrawingLayoutOutcome,
} from "./graphDrawingLayoutSteps";

// The layout of one result, off the page's thread. It receives one job and
// answers once; the page ends the worker when it has the answer or no longer
// wants it.
const scope = globalThis as unknown as {
  onmessage: ((event: MessageEvent<GraphDrawingLayoutJob>) => void) | null;
  postMessage(outcome: Float32Array, transfer: Transferable[]): void;
};

scope.onmessage = (event) => {
  const outcome = graphDrawingLayoutOutcome(event.data);
  scope.postMessage(outcome, [outcome.buffer]);
};
