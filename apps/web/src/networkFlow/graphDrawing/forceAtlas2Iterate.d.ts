// The layout package declares types for its main function and its own worker
// only. This is the one file of it the drawing imports: a single iteration
// over the package's node and edge matrices.
declare module "graphology-layout-forceatlas2/iterate.js" {
  import type { ForceAtlas2Settings } from "graphology-layout-forceatlas2";

  export default function iterate(
    settings: Required<ForceAtlas2Settings>,
    nodeMatrix: Float32Array,
    edgeMatrix: Float32Array,
  ): void;
}
