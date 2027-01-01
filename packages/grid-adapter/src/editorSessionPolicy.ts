import type {
  GridCellAnchor,
  GridCellTarget,
  GridEditCommitIntent,
  GridEditCommitResult,
  GridEditorActivation,
  GridEditorAdapter,
} from "./core";
import { sameGridCellAnchor } from "./semanticPresentation";

export type PendingEditorSeed = {
  readonly activation: GridEditorActivation;
  readonly anchor: GridCellAnchor;
  readonly baseRowVersion: number;
  readonly retained?: boolean;
  readonly focusOnAttach?: boolean;
  readonly hasValue: boolean;
  readonly value: unknown;
};

export type ActiveEditorSession = {
  readonly detach: () => void;
  readonly cancel: (shouldFocusCell?: boolean) => void;
  readonly focus: () => void;
  /** True when the owner took the write and the editor closed. */
  readonly requestCommit: () => boolean;
  readonly target: PendingEditorSeed["anchor"];
};

/**
 * Asks the owner to take an editor's edit. An editor nobody edited has nothing
 * to write, whatever text it opened with and whatever its cell became since,
 * so its owner is not asked (Core 03 REQ-03-300).
 */
export function commitEditorDraft<Row>(
  adapter: GridEditorAdapter<Row>,
  intent: GridEditCommitIntent<Row>,
): GridEditCommitResult {
  return adapter.hasEdit?.(intent.row) === false
    ? { kind: "admitted" }
    : adapter.commit(intent);
}

export function editorSeedForTarget(
  pending: PendingEditorSeed | null,
  target: GridCellTarget,
) {
  if (
    pending === null ||
    (!pending.retained &&
      pending.baseRowVersion !== target.mutationIdentity.baseRowVersion) ||
    !sameGridCellAnchor(pending.anchor, target)
  ) {
    return null;
  }
  return {
    retained: pending.retained === true,
    focusOnAttach: pending.focusOnAttach !== false,
    activation: pending.activation,
    hasValue: pending.hasValue,
    value: pending.value,
  };
}
