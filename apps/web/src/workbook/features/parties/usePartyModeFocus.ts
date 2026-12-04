import {
  type RefCallback,
  type RefObject,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
} from "react";
import { revealLocalFocus } from "../../components/useSelectedReferenceRemovalFocus";
import { type PartyMode, partyModes } from "./partyLinkModel";

type PartyModeFocusIntent = {
  readonly mode: PartyMode;
  readonly source: HTMLButtonElement;
  readonly context: string;
  readonly listeners: AbortController;
};

/**
 * Carries an activated mode's focus intention across the keyed remount of the
 * controls on each row revision. A different record, pair or authority context
 * discards it; unmounting the holder retires it.
 */
export type PartyModeFocusHandoff = Readonly<{
  intent: RefObject<PartyModeFocusIntent | null>;
  context: string;
}>;

export function usePartyModeFocusHandoff(
  context: string,
): PartyModeFocusHandoff {
  const intent = useRef<PartyModeFocusIntent | null>(null);
  useEffect(
    () => () => {
      intent.current?.listeners.abort();
      intent.current = null;
    },
    [],
  );
  return { intent, context };
}

/**
 * Presentation-only focus for the pair modes. A mode the current values make
 * meaningless is not rendered, so a focused mode that its own submission
 * removes hands focus to the nearest surviving mode (next, then previous),
 * then the fallback, then the region. While the controls are transiently
 * unavailable, as when the accepted patch still holds the record, the
 * intention waits for them. Any newer interaction or concealment retires it;
 * background changes alone never move focus. A requested restore resolves the
 * same ladder at the next commit.
 */
export function usePartyModeFocus({
  offered,
  unavailable,
  concealed,
  fallback,
  groupRef,
  handoff,
}: {
  readonly offered: readonly PartyMode[];
  readonly unavailable: boolean;
  readonly concealed: boolean;
  readonly fallback: () => HTMLElement | null;
  readonly groupRef: RefObject<HTMLElement | null>;
  readonly handoff?: PartyModeFocusHandoff | undefined;
}) {
  const buttons = useRef(new Map<PartyMode, HTMLButtonElement>());
  const owned = useRef<PartyModeFocusIntent | null>(null);
  const restoring = useRef<PartyMode | null>(null);
  const pending = handoff?.intent ?? owned;
  const context = handoff?.context ?? "";
  const cancel = useCallback(() => {
    pending.current?.listeners.abort();
    pending.current = null;
  }, [pending]);
  useEffect(
    () => () => {
      owned.current?.listeners.abort();
      owned.current = null;
    },
    [],
  );

  const focusNearest = (mode: PartyMode) => {
    const index = partyModes.indexOf(mode);
    const button = [
      mode,
      ...partyModes.slice(index + 1),
      ...partyModes.slice(0, index).reverse(),
    ]
      .map((candidate) => buttons.current.get(candidate))
      .find((candidate) => candidate?.isConnected && !candidate.disabled);
    const selector = fallback();
    const target =
      button ??
      (selector?.isConnected && !selector.matches(":disabled")
        ? selector
        : groupRef.current);
    if (!target?.isConnected) return;
    target.focus({ preventScroll: true });
    if (document.activeElement === target) revealLocalFocus(target);
  };

  useLayoutEffect(() => {
    const requested = restoring.current;
    restoring.current = null;
    if (requested && !concealed) focusNearest(requested);
    const intent = pending.current;
    if (!intent) return;
    if (concealed || intent.context !== context) {
      cancel();
      return;
    }
    if (offered.includes(intent.mode)) return;
    const active = document.activeElement;
    if (active !== intent.source && active !== document.body) {
      cancel();
      return;
    }
    if (unavailable) return;
    cancel();
    focusNearest(intent.mode);
  });

  const buttonRef =
    (mode: PartyMode): RefCallback<HTMLButtonElement> =>
    (element) => {
      if (element) buttons.current.set(mode, element);
      else buttons.current.delete(mode);
    };
  /** Record that a focused mode was activated, before its submission. */
  const activate = (mode: PartyMode) => {
    cancel();
    const source = buttons.current.get(mode);
    if (!source || concealed || document.activeElement !== source) return;
    const listeners = new AbortController();
    const options = { capture: true, signal: listeners.signal };
    document.addEventListener(
      "focusin",
      (event) => {
        if (event.target !== source && event.target !== document.body) cancel();
      },
      options,
    );
    document.addEventListener("pointerdown", cancel, options);
    document.addEventListener("keydown", cancel, options);
    pending.current = { mode, source, context, listeners };
  };
  /** Focus the mode's mounted button now, as before closing its own child. */
  const focus = (mode: PartyMode) =>
    buttons.current.get(mode)?.focus({ preventScroll: true });
  /** Focus the mode, or its nearest surviving neighbour, after the next commit. */
  const restore = (mode: PartyMode) => {
    restoring.current = mode;
  };
  return { buttonRef, activate, focus, restore };
}
