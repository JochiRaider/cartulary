import {
  type RefCallback,
  type RefObject,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
} from "react";
import { revealLocalFocus } from "../../components/useSelectedReferenceRemovalFocus";
import { useWorkbookInspectorReadingPositionOwner } from "../../layout/workbookInspectorReadingPosition";
import { type PartyMode, partyModes } from "./partyLinkModel";

/**
 * A Party control by its role, which survives the keyed remount of the
 * controls on each row revision. `review` is the Party creation review and
 * `confirmation` the Clear both confirmation; the remount drops both, and each
 * answers for the mode that opened it. `selection` is the staged target, which
 * the remount resets.
 */
type PartyControl =
  | PartyMode
  | "review"
  | "confirmation"
  | "filter"
  | "selection"
  | "retry"
  | "load_more"
  | "reload";
/** A control, or a loaded candidate by its record ID. */
type PartyFocusTarget = PartyControl | `candidate:${string}`;

type PartyFocusClaim = {
  readonly target: PartyFocusTarget;
  /** The element that held focus; a remount disconnects it. */
  readonly source: HTMLElement;
  readonly context: string;
  /** The user's own submission, as opposed to focus a remount displaced. */
  readonly submitted: boolean;
  /** The controls have been unavailable since the claim began. */
  waited: boolean;
  /** No mounted controls hold the claim since they last unmounted. */
  detached: boolean;
  readonly listeners: AbortController;
};

/**
 * Carries one focus claim across the keyed remount of the controls. A claim
 * that no remounted controls take up in the same commit, as when the panel
 * hides, is discarded; unmounting the holder retires it.
 */
export type PartyControlFocusHandoff = Readonly<{
  claim: RefObject<PartyFocusClaim | null>;
  context: string;
}>;

export function usePartyControlFocusHandoff(
  context: string,
): PartyControlFocusHandoff {
  const claim = useRef<PartyFocusClaim | null>(null);
  // The holder's layout effect runs after its children's in each commit.
  useLayoutEffect(() => {
    if (!claim.current?.detached) return;
    claim.current.listeners.abort();
    claim.current = null;
  });
  useEffect(
    () => () => {
      claim.current?.listeners.abort();
      claim.current = null;
    },
    [],
  );
  return { claim, context };
}

const isMode = (target: PartyFocusTarget): target is PartyMode =>
  (partyModes as readonly string[]).includes(target);
const candidatePrefix = "candidate:";
const isCandidate = (
  target: PartyFocusTarget,
): target is `candidate:${string}` => target.startsWith(candidatePrefix);
/** These controls are disabled or absent until the candidate read settles. */
const readsCandidates = (target: PartyFocusTarget) =>
  isCandidate(target) ||
  ["link_existing", "selection", "retry", "load_more", "reload"].includes(
    target,
  );
const usable = (element: HTMLElement | null | undefined) =>
  !!element?.isConnected && !element.matches(":disabled");

/**
 * Presentation-only focus for the Party controls. A focus claim restores the
 * focused control after the controls remount, and after the user's own
 * submission settles:
 *
 * - The same control, or for a dropped review or confirmation the mode that
 *   opened it.
 * - After the user's own submission removed its mode, the nearest surviving
 *   mode (next, then previous). Background changes never move focus to
 *   another mode, so a mode the new values remove is not replaced.
 * - Where the remount reset the control's state (Link existing party without
 *   its staged target, the staged target itself, a candidate missing from the
 *   reloaded list), the first enabled candidate or the loaded-Party filter.
 *
 * A claim acts only when focus would otherwise be lost, and it waits while the
 * controls are transiently unavailable or the candidates it needs are being
 * read. Newer interaction, concealment or a different record, pair or
 * authority context retires it. A requested restore resolves the mode ladder
 * at the next commit.
 */
export function usePartyControlFocus({
  unavailable,
  candidatesLoading,
  concealed,
  candidateRef,
  groupRef,
  handoff,
}: {
  readonly unavailable: boolean;
  readonly candidatesLoading: boolean;
  readonly concealed: boolean;
  /** The first enabled candidate, when one is loaded. */
  readonly candidateRef: RefObject<HTMLElement | null>;
  readonly groupRef: RefObject<HTMLElement | null>;
  readonly handoff?: PartyControlFocusHandoff | undefined;
}) {
  const readingPosition = useWorkbookInspectorReadingPositionOwner();
  const controls = useRef(new Map<PartyControl, HTMLElement>());
  const refs = useRef(new Map<PartyControl, RefCallback<HTMLElement>>());
  const owned = useRef<PartyFocusClaim | null>(null);
  const restoring = useRef<PartyMode | null>(null);
  const pending = handoff?.claim ?? owned;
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

  const fallback = () => candidateRef.current ?? controls.current.get("filter");
  const candidate = (recordId: string) =>
    [
      ...(groupRef.current?.querySelectorAll<HTMLInputElement>(
        '[data-workbook-single-candidates] input[type="radio"]',
      ) ?? []),
    ].find((radio) => radio.value === recordId);
  const modeLadder = (mode: PartyMode) => {
    const index = partyModes.indexOf(mode);
    return [
      mode,
      ...partyModes.slice(index + 1),
      ...partyModes.slice(0, index).reverse(),
    ].map((entry) => controls.current.get(entry));
  };
  const ladder = ({
    target,
    source,
    submitted,
  }: Pick<PartyFocusClaim, "target" | "source" | "submitted">) => {
    const control = (key: PartyControl) => controls.current.get(key);
    if (isCandidate(target))
      return [candidate(target.slice(candidatePrefix.length)), fallback()];
    const mode =
      target === "review"
        ? "create_from_text"
        : target === "confirmation"
          ? "clear_both"
          : isMode(target)
            ? target
            : null;
    if (!mode)
      return target === "filter"
        ? [control("filter")]
        : target === "selection"
          ? [fallback()]
          : [control(target), control("reload"), fallback()];
    if (mode === "link_existing")
      return [submitted ? source : null, control(mode), fallback()];
    if (!submitted) return [control(mode)];
    return [source, ...modeLadder(mode), fallback(), groupRef.current];
  };
  const focusFirst = (
    elements: readonly (HTMLElement | null | undefined)[],
  ) => {
    const target = elements.find(usable);
    if (!target) return;
    target.focus({ preventScroll: true });
    if (document.activeElement === target)
      revealLocalFocus(target, readingPosition);
  };
  const identify = (active: HTMLElement): PartyFocusTarget | null => {
    if (!groupRef.current?.contains(active)) return null;
    if (
      active instanceof HTMLInputElement &&
      active.type === "radio" &&
      active.closest("[data-workbook-single-candidates]")
    )
      return `${candidatePrefix}${active.value}`;
    for (
      let node: HTMLElement | null = active;
      node && node !== groupRef.current;
      node = node.parentElement
    )
      for (const [key, element] of controls.current)
        if (element === node) return key;
    return null;
  };
  const claim = (
    target: PartyFocusTarget,
    source: HTMLElement,
    submitted: boolean,
  ) => {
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
    pending.current = {
      target,
      source,
      context,
      submitted,
      waited: false,
      detached: false,
      listeners,
    };
  };

  const latest = useRef({
    pending,
    held: !!handoff,
    concealed,
    identify,
    claim,
  });
  latest.current = { pending, held: !!handoff, concealed, identify, claim };
  // React runs this cleanup before it detaches the unmounting controls, so
  // the control that a remount displaces still holds focus here.
  useLayoutEffect(
    () => () => {
      const unmounting = latest.current;
      const active = document.activeElement;
      const target =
        !unmounting.pending.current &&
        unmounting.held &&
        !unmounting.concealed &&
        active instanceof HTMLElement
          ? unmounting.identify(active)
          : null;
      if (target && active instanceof HTMLElement)
        unmounting.claim(target, active, false);
      if (unmounting.pending.current)
        unmounting.pending.current.detached = true;
    },
    [],
  );

  useLayoutEffect(() => {
    const requested = restoring.current;
    restoring.current = null;
    if (requested && !concealed)
      focusFirst([...modeLadder(requested), fallback(), groupRef.current]);
    const current = pending.current;
    if (!current) return;
    current.detached = false;
    if (concealed || current.context !== context) {
      cancel();
      return;
    }
    const active = document.activeElement;
    if (active !== current.source && active !== document.body) {
      cancel();
      return;
    }
    if (unavailable || (candidatesLoading && readsCandidates(current.target))) {
      current.waited = true;
      return;
    }
    if (active === current.source && usable(current.source)) {
      // A submission that has not yet made the controls unavailable is
      // still pending; otherwise focus never left.
      if (current.submitted && !current.waited) return;
      cancel();
      return;
    }
    cancel();
    focusFirst(ladder(current));
  });

  /** Register a control's element under its role. */
  const ref = (key: PartyControl): RefCallback<HTMLElement> => {
    let callback = refs.current.get(key);
    if (!callback) {
      callback = (element) => {
        if (element) controls.current.set(key, element);
        else controls.current.delete(key);
      };
      refs.current.set(key, callback);
    }
    return callback;
  };
  /** Record a submission from the focused mode or creation review. */
  const activate = (target: PartyMode | "review") => {
    cancel();
    const origin = controls.current.get(target);
    const active = document.activeElement;
    if (
      concealed ||
      !origin ||
      !(active instanceof HTMLElement) ||
      !origin.contains(active)
    )
      return;
    claim(target, active, true);
  };
  /** Focus the mode's mounted button now, as before closing its own child. */
  const focus = (mode: PartyMode) =>
    controls.current.get(mode)?.focus({ preventScroll: true });
  /** Focus the mode, or its nearest surviving neighbour, after the next commit. */
  const restore = (mode: PartyMode) => {
    restoring.current = mode;
  };
  const element = useCallback(
    (key: PartyControl) => controls.current.get(key) ?? null,
    [],
  );
  return {
    ref,
    element,
    fallback: () => fallback() ?? null,
    activate,
    focus,
    restore,
  };
}
