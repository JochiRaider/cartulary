// What an announced change of a deck (Report Composition REQ-RC-140, Core 01
// REQ-01-267A) means for the open deck. The collaboration session decodes
// the event; this function only decides.

/** A decoded `extension_resource_changed` event of a deck. */
export type DeckResourceChange = {
  readonly changeKind: "invalidate" | "remove";
  readonly reasonCode: string;
  /** The deck's `composition_id`. */
  readonly resourceId: string;
};

export type DeckChangeAction =
  /** The event is about another deck. */
  | { readonly kind: "ignore" }
  /** Read the deck again: nothing local waits to be saved. */
  | { readonly kind: "reload" }
  /** Local work waits: the next save meets the new version and merges. */
  | { readonly kind: "merge_on_save" }
  /** The export list changed. */
  | { readonly kind: "reload_exports" }
  /** The deck was retired: editing and exporting end (REQ-RC-027). */
  | { readonly kind: "retired" }
  /** Access was lost: hide the deck and keep unsaved work (Core 03 REQ-03-100). */
  | { readonly kind: "conceal" };

export function deckChangeAction(
  change: DeckResourceChange,
  compositionId: string,
  localWorkPending: boolean,
): DeckChangeAction {
  if (change.resourceId !== compositionId) return { kind: "ignore" };
  if (change.changeKind === "remove") {
    if (change.reasonCode === "soft_deleted") return { kind: "retired" };
    if (change.reasonCode === "authorization_lost") return { kind: "conceal" };
  }
  if (change.reasonCode === "exports_changed")
    return { kind: "reload_exports" };
  // `created`, `saved`, `renamed` and any later additive reason invalidate
  // (REQ-01-267A).
  return localWorkPending ? { kind: "merge_on_save" } : { kind: "reload" };
}
