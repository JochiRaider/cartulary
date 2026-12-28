import type { GridSemanticStateInput } from "./core";

export type GridSemanticPrimaryState =
  | "conflicted"
  | "invalid"
  | "pending"
  | "active"
  | "bulk-selected"
  | "read-only"
  | "saved";

export type GridSemanticMarker = {
  readonly accessibleLabel: string;
  readonly glyph: string;
  readonly kind:
    | "conflicted"
    | "invalid"
    | "pending"
    | "read-only"
    | "stale"
    | "find-match";
};

export type GridResolvedSemanticState = {
  readonly description: string | undefined;
  readonly markers: readonly GridSemanticMarker[];
  readonly primary: GridSemanticPrimaryState;
  readonly stateIds: readonly string[];
};

/**
 * A cell's state as the adapter holds it: what its owner supplies, and the
 * one state only the adapter knows, a cell whose open editor was refused as a
 * stale target. An owner has no stale cell; a stale block is the grid's data
 * state.
 */
export type GridAdapterSemanticState = GridSemanticStateInput & {
  readonly stale?: boolean | undefined;
};

export function mergeGridSemanticState(
  owner: GridSemanticStateInput | undefined,
  adapter: GridAdapterSemanticState,
): GridAdapterSemanticState {
  return {
    findMatch: owner?.findMatch ?? adapter.findMatch,
    active: owner?.active === true || adapter.active === true,
    bulkSelected: owner?.bulkSelected === true || adapter.bulkSelected === true,
    conflicted: owner?.conflicted === true || adapter.conflicted === true,
    inspectorActive:
      owner?.inspectorActive === true || adapter.inspectorActive === true,
    invalid:
      owner?.invalid !== undefined && owner.invalid !== false
        ? owner.invalid
        : adapter.invalid,
    pending: owner?.pending === true || adapter.pending === true,
    readOnlyOrDerived:
      owner?.readOnlyOrDerived === true || adapter.readOnlyOrDerived === true,
    saved: owner?.saved !== false && adapter.saved !== false,
    stale: adapter.stale === true,
  };
}

export function resolveGridSemanticState(
  input: GridAdapterSemanticState,
  label: string,
): GridResolvedSemanticState {
  const invalid = input.invalid === false ? undefined : input.invalid;
  const primary = resolvePrimaryState(input, invalid !== undefined);
  const markers = primaryMarker(primary, invalid?.message, label);
  const descriptions = markers.map((marker) => marker.accessibleLabel);
  if (input.stale) {
    const accessibleLabel = `Stale ${label}; refresh required`;
    markers.push({ accessibleLabel, glyph: "↻", kind: "stale" });
    descriptions.push(accessibleLabel);
  }
  if (input.findMatch) {
    const accessibleLabel =
      input.findMatch === "current" ? "Current Find match" : "Find match";
    markers.push({ accessibleLabel, glyph: "⌕", kind: "find-match" });
    descriptions.push(accessibleLabel);
  }
  if (input.inspectorActive)
    descriptions.push(`${label} is open in the inspector`);
  if (input.bulkSelected)
    descriptions.push(`${label} is selected for bulk actions`);

  return {
    description:
      descriptions.length === 0 ? undefined : descriptions.join(". "),
    markers,
    primary,
    stateIds: resolveStateIds(input, primary),
  };
}

/**
 * The marker a new row shows in its gutter while its creation is in flight.
 * It is the only state a gutter marks: a saved row's states belong to its
 * cells, and a stale block is told by the grid's body state.
 */
export function gridPendingRowMarkers(
  pending: boolean | undefined,
  label: string,
): readonly GridSemanticMarker[] {
  return pending ? [marker(`Pending ${label}`, "…", "pending")] : [];
}

/**
 * What a data row shows of itself: the selection the adapter owns. Write,
 * validity, read-only and stale state belong to a cell or to the grid, so a
 * row carries none of them.
 */
export type GridRowSelectionState = {
  readonly bulkSelected: boolean;
  readonly inspectorActive: boolean;
};

export function gridRowSelectionClassNames(
  state: GridRowSelectionState,
): string {
  const names = ["cartulary-grid-row"];
  if (state.bulkSelected) names.push("cartulary-grid-row-is-bulk-selected");
  if (state.inspectorActive)
    names.push("cartulary-grid-row-is-inspector-active");
  return names.join(" ");
}

export function gridRowSelectionAttributes(state: GridRowSelectionState) {
  const descriptions: string[] = [];
  if (state.inspectorActive)
    descriptions.push("data row is open in the inspector");
  if (state.bulkSelected)
    descriptions.push("data row is selected for bulk actions");
  return {
    "aria-current": state.inspectorActive || undefined,
    "aria-description":
      descriptions.length === 0 ? undefined : descriptions.join(". "),
    "aria-selected": state.bulkSelected || undefined,
  } as const;
}

function resolvePrimaryState(
  input: GridSemanticStateInput,
  invalid: boolean,
): GridSemanticPrimaryState {
  const ordered: readonly [boolean | undefined, GridSemanticPrimaryState][] = [
    [input.conflicted, "conflicted"],
    [invalid, "invalid"],
    [input.pending, "pending"],
    [input.active, "active"],
    [input.bulkSelected, "bulk-selected"],
    [input.readOnlyOrDerived, "read-only"],
  ];
  return ordered.find(([enabled]) => enabled === true)?.[1] ?? "saved";
}

function primaryMarker(
  primary: GridSemanticPrimaryState,
  invalidMessage: string | undefined,
  label: string,
): GridSemanticMarker[] {
  if (primary === "conflicted") {
    return [marker(`Conflict on ${label}`, "!", "conflicted")];
  }
  if (primary === "invalid" && invalidMessage !== undefined) {
    return [marker(`Invalid ${label}: ${invalidMessage}`, "×", "invalid")];
  }
  if (primary === "pending") {
    return [marker(`Pending ${label}`, "…", "pending")];
  }
  if (primary === "read-only") {
    return [marker(`Read-only ${label}`, "◇", "read-only")];
  }
  return [];
}

function marker(
  accessibleLabel: string,
  glyph: string,
  kind: GridSemanticMarker["kind"],
): GridSemanticMarker {
  return { accessibleLabel, glyph, kind };
}

function resolveStateIds(
  input: GridAdapterSemanticState,
  primary: GridSemanticPrimaryState,
): readonly string[] {
  const stateIds: string[] = [primary];
  if (input.active && primary !== "active") stateIds.push("active");
  if (input.bulkSelected && primary !== "bulk-selected") {
    stateIds.push("bulk-selected");
  }
  if (input.inspectorActive) stateIds.push("inspector-active");
  if (input.readOnlyOrDerived && primary !== "read-only") {
    stateIds.push("read-only");
  }
  if (input.stale) stateIds.push("stale");
  if (input.findMatch) stateIds.push(`find-${input.findMatch}`);
  return stateIds;
}

export function gridCellStateClassNames(
  state: GridResolvedSemanticState,
): string {
  return [
    "cartulary-grid-cell",
    `cartulary-grid-cell-state-${state.primary}`,
    ...state.stateIds.map((stateId) => `cartulary-grid-cell-is-${stateId}`),
  ].join(" ");
}
