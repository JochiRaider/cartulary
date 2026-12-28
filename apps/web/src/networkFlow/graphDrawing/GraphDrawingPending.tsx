import { countNoun } from "../../shared/countNoun";

/** The static marker shown while a result's positions are computed. */
export function GraphDrawingPending({ count }: { readonly count: number }) {
  return (
    <p className="network-flow-status">
      Arranging {countNoun(count, "vertex", "vertices")}
    </p>
  );
}
