import {
  cartularyControlAttributes,
  cartularyDesignPresentation,
} from "@cartulary/ui-contracts";
import {
  type MouseEvent as ReactMouseEvent,
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";

import {
  type GridDataState,
  type GridDataStateAction,
  type GridHandle,
  type GridInteractionMode,
  type GridSurfaceIdentity,
  gridSurfaceIdentityKey,
} from "./core";
import {
  type GridInitialLoadingPhase,
  resolveGridDataStatePresentation,
  resolveGridInteractionModePresentation,
} from "./semanticDataState";

export type GridOperationalStatePlaneProps = {
  readonly accessibleLabel?: string | undefined;
  readonly dataState: GridDataState;
  readonly requestFocus: GridHandle["requestFocus"];
  /** Null for a grid that never edits: it draws no interaction state. */
  readonly interactionMode: GridInteractionMode | null;
  readonly surface: GridSurfaceIdentity;
};

export function GridOperationalStatePlane({
  accessibleLabel,
  dataState,
  requestFocus,
  interactionMode,
  surface,
}: GridOperationalStatePlaneProps) {
  const loadingPhase = useInitialLoadingPhase(dataState, surface);
  const dataPresentation = resolveGridDataStatePresentation(
    dataState,
    loadingPhase,
  );
  const interactionPresentation =
    interactionMode === null
      ? null
      : resolveGridInteractionModePresentation(interactionMode);
  const suppressInteraction =
    cartularyDesignPresentation.gridStateComposition.suppressInteractionForDataStates.some(
      (state) => state === dataState.kind,
    );
  const interactionMessage =
    interactionPresentation?.visible === true && !suppressInteraction
      ? interactionPresentation.message
      : null;
  const visible =
    dataPresentation.message !== null || interactionMessage !== null;
  const live =
    dataPresentation.live !== "none"
      ? dataPresentation.live
      : (interactionPresentation?.live ?? "none");
  const role =
    dataPresentation.role !== "none"
      ? dataPresentation.role
      : (interactionPresentation?.role ?? "none");
  const [actionPending, setActionPending] = useState(false);
  const actionOrigin = useRef<HTMLButtonElement | null>(null);
  const activatedAction = useRef<GridDataStateAction | null>(null);
  const focusAbort = useRef<AbortController | null>(null);
  const surfaceKey = gridSurfaceIdentityKey(surface);
  const action = dataPresentation.action;

  // A surface identity change ends the focus lifetime even if the plane survives.
  // biome-ignore lint/correctness/useExhaustiveDependencies: surface identity owns this cancellation lifetime.
  useEffect(() => {
    return () => {
      focusAbort.current?.abort();
      focusAbort.current = null;
    };
  }, [surfaceKey]);

  useEffect(() => {
    const previous = activatedAction.current;
    if (
      previous === null ||
      dataState.kind === "initial_loading" ||
      dataState.kind === "refreshing" ||
      (previous.label === action?.label &&
        previous.onInvoke === action.onInvoke)
    )
      return undefined;
    const origin = actionOrigin.current;
    activatedAction.current = null;
    actionOrigin.current = null;
    setActionPending(false);
    const activeElement = document.activeElement;
    if (
      origin !== null &&
      (activeElement === origin ||
        activeElement === document.body ||
        activeElement === null ||
        !activeElement.isConnected)
    ) {
      focusAbort.current?.abort();
      const abort = new AbortController();
      focusAbort.current = abort;
      void requestFocus({ kind: "root" }, { signal: abort.signal });
    }
    // Presentation callbacks may be recreated while the semantic root mounts.
    // Only a new action, surface departure or user navigation ends this request.
    return undefined;
  }, [action, dataState.kind, requestFocus]);

  const invokeAction = useCallback(
    (event: ReactMouseEvent<HTMLButtonElement>) => {
      if (action === undefined || actionPending) return;
      focusAbort.current?.abort();
      actionOrigin.current = event.currentTarget;
      activatedAction.current = action;
      setActionPending(true);
      try {
        action.onInvoke();
      } catch (error) {
        activatedAction.current = null;
        actionOrigin.current = null;
        setActionPending(false);
        throw error;
      }
      window.setTimeout(() => {
        const active = document.activeElement;
        if (
          active !== actionOrigin.current &&
          active !== document.body &&
          active?.isConnected
        ) {
          activatedAction.current = null;
          actionOrigin.current = null;
          setActionPending(false);
        }
      }, 0);
    },
    [action, actionPending],
  );

  if (!visible) return null;

  return (
    <section
      aria-label={`${accessibleLabel ?? "Grid"} operational state`}
      className="cartulary-grid-operational-state-plane"
      data-grid-blocking={dataPresentation.blocking ? "true" : "false"}
      data-grid-data-state={dataState.kind}
      data-grid-placement={dataPresentation.placement}
      data-grid-posture={dataPresentation.posture}
    >
      <div className="cartulary-grid-operational-state-content">
        {role === "none" ? null : (
          <div
            aria-atomic="true"
            aria-live={live === "none" ? "off" : live}
            role={role}
          >
            {dataPresentation.message === null ? null : (
              <span>{dataPresentation.message}</span>
            )}
            {interactionMessage === null ? null : (
              <span
                className="cartulary-grid-interaction-state"
                data-grid-interaction-mode="read_only"
              >
                {interactionMessage}
              </span>
            )}
          </div>
        )}
        {action === undefined ? null : (
          <button
            {...cartularyControlAttributes("button", "secondary")}
            disabled={actionPending}
            type="button"
            onClick={invokeAction}
          >
            {action.label}
          </button>
        )}
      </div>
    </section>
  );
}

function useInitialLoadingPhase(
  state: GridDataState,
  surface: GridSurfaceIdentity,
): GridInitialLoadingPhase {
  const loadingIdentity =
    state.kind === "initial_loading"
      ? `${gridSurfaceIdentityKey(surface)}\u0000${String(state.generationKey)}`
      : null;
  const [delayedIdentity, setDelayedIdentity] = useState<string | null>(null);

  useEffect(() => {
    setDelayedIdentity(null);
    if (loadingIdentity === null) return;
    const startedAt = performance.now();
    let timeout = 0;
    const markDelayed = () => {
      const remaining =
        cartularyDesignPresentation.initialLoading.delayMs -
        (performance.now() - startedAt);
      if (remaining > 0) {
        timeout = window.setTimeout(markDelayed, remaining);
        return;
      }
      setDelayedIdentity(loadingIdentity);
    };
    timeout = window.setTimeout(
      markDelayed,
      cartularyDesignPresentation.initialLoading.delayMs,
    );
    return () => window.clearTimeout(timeout);
  }, [loadingIdentity]);

  return loadingIdentity !== null && delayedIdentity === loadingIdentity
    ? "delayed"
    : "immediate";
}
