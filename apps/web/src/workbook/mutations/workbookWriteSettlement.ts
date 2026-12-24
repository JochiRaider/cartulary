import type { GridEditCommitRefusal } from "@cartulary/grid-adapter";

/**
 * How an admitted write ended. A settlement never reaches the grid adapter,
 * whose commit answers at admission: it reaches the write's cell through the
 * runtime's cell-write projection, and its draft through the draft owner.
 */
export type WorkbookWriteSettlement =
  | { readonly kind: "accepted" }
  | { readonly kind: "superseded"; readonly message: string }
  | GridEditCommitRefusal;
