import type {
  GridCellAnchor,
  GridCellTarget,
  GridEditorActivation,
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
