import { workbookLayoutMetrics } from "@cartulary/ui-contracts";
import type {
  CSSProperties,
  KeyboardEvent,
  KeyboardEventHandler,
  MouseEventHandler,
  PointerEventHandler,
  ReactNode,
} from "react";
import { useLayoutEffect, useRef, useState } from "react";
import { useWorkbookSecondaryPanel } from "../../shared/WorkbookRecoveryBoundary";
import {
  WorkbookShellSlotRegion,
  WorkbookStatusStripRegion,
} from "../components/WorkbookShellSlots";
import {
  useWorkbookAuxiliaryDock,
  WorkbookWorkAreaAttentionHost,
} from "./WorkbookAuxiliaryDock";
import { WorkbookQuerySummaryHost } from "./WorkbookQuerySummarySlot";
import {
  WorkbookInspectorNavigationContext,
  type WorkbookInspectorNavigationSelection,
} from "./workbookInspectorNavigation";
import {
  selectWorkbookChromeMode,
  type WorkbookChromeMode,
} from "./workbookResponsiveLayout";

const inspectorKeyboardStepCssPx = 16;

export function WorkbookSurfaceLayout({
  chromeMode = "base",
  workAreaOnly = false,
  inspector,
  onRequestInspectorClose,
  restoreInspectorFocus,
  onRequestPreviewClose,
  primaryGrid,
  queryControls,
  presentationBinding,
  queryObservation,
  workAreaFeedback,
  workAreaNotices,
  statusStrip,
  testId,
  viewBar,
  viewSchemaId,
  workAreaAriaLabel = "Workbook work area",
  workAreaOverlays,
  workAreaAnnouncements,
  onWorkAreaContextMenu,
  onWorkAreaPointerDown,
  onWorkAreaKeyDown,
}: {
  readonly chromeMode?: WorkbookChromeMode | undefined;
  readonly workAreaOnly?: boolean;
  readonly inspector?: ReactNode | undefined;
  readonly onRequestPreviewClose?: (() => void) | undefined;
  readonly onRequestInspectorClose?: (() => void) | undefined;
  readonly restoreInspectorFocus?:
    | (() => boolean | Promise<boolean>)
    | undefined;
  readonly primaryGrid: ReactNode;
  readonly queryControls?: ReactNode;
  readonly queryObservation?: {
    readonly acceptedRevision: number;
    readonly pending: boolean;
    readonly filterCount: number;
    readonly sortCount: number;
    readonly groupField: string;
  };
  readonly presentationBinding?: {
    readonly bind: (token: symbol) => void;
    readonly update: (
      token: symbol,
      ready: boolean,
      detach: () => void,
    ) => void;
    readonly unbind: (token: symbol) => void;
  };
  /** Contextual actions for the analyst's selection, above the grid. */
  readonly workAreaFeedback?: ReactNode;
  /**
   * Notices that arrive while the analyst works. They sit at the block end
   * of the work area, with the shell's recovery notice, so their arrival
   * moves no row.
   */
  readonly workAreaNotices?: ReactNode;
  readonly statusStrip: ReactNode;
  readonly testId?: string | undefined;
  readonly viewBar: ReactNode;
  readonly viewSchemaId: string;
  readonly workAreaAriaLabel?: string | undefined;
  readonly workAreaAnnouncements?: ReactNode | undefined;
  readonly workAreaOverlays?: ReactNode | undefined;
  readonly onWorkAreaPointerDown?: PointerEventHandler<HTMLElement> | undefined;
  readonly onWorkAreaContextMenu?: MouseEventHandler<HTMLElement> | undefined;
  readonly onWorkAreaKeyDown?: KeyboardEventHandler<HTMLElement> | undefined;
}) {
  const dock = useWorkbookAuxiliaryDock();
  const inspectorOpen = inspector !== undefined || !!dock?.attachment;
  const closeDestination = dock?.attachment
    ? () => dock.attachment?.close()
    : onRequestInspectorClose;
  const [querySummaryHost, setQuerySummaryHost] = useState<HTMLElement | null>(
    null,
  );
  const inspectorNavigation =
    useRef<WorkbookInspectorNavigationSelection | null>(null);
  const coordinatedClose = useWorkbookSecondaryPanel(
    inspector !== undefined,
    () => onRequestInspectorClose?.(),
  );
  const presentationToken = useRef(Symbol("surface presentation")).current;
  useLayoutEffect(() => {
    presentationBinding?.bind(presentationToken);
    return () => presentationBinding?.unbind(presentationToken);
  }, [presentationBinding, presentationToken]);
  useLayoutEffect(() => {
    presentationBinding?.update(presentationToken, !inspectorOpen, () => {
      coordinatedClose.current = true;
      if (dock?.attachment) dock.attachment.close("navigation");
      else onRequestInspectorClose?.();
    });
  });
  const inspectorIsAdjacent = chromeMode === "base";
  const backgroundIsInert = inspectorOpen && !inspectorIsAdjacent;
  const [viewportWidth, setViewportWidth] = useState(
    () => window.visualViewport?.width ?? window.innerWidth,
  );
  useLayoutEffect(() => {
    const viewport = window.visualViewport;
    const updateWidth = () =>
      setViewportWidth(viewport?.width ?? window.innerWidth);
    updateWidth();
    window.addEventListener("resize", updateWidth);
    viewport?.addEventListener("resize", updateWidth);
    return () => {
      window.removeEventListener("resize", updateWidth);
      viewport?.removeEventListener("resize", updateWidth);
    };
  }, []);
  const layoutMetrics = workbookLayoutMetrics(viewportWidth);
  // Only separator input chooses a width. The default and the effective
  // maximum both depend on the viewport, including when we start in overlay.
  const [preferredInspectorWidth, setPreferredInspectorWidth] = useState<
    number | null
  >(null);
  const pointerResizeRef = useRef<{
    readonly startClientX: number;
    readonly startWidth: number;
  } | null>(null);
  const inspectorWasOpenRef = useRef(false);
  const inspectorSlot = useRef<HTMLElement>(null);
  const returnFocusRef = useRef<HTMLElement | null>(null);
  const restoreInspectorFocusRef = useRef(restoreInspectorFocus);
  restoreInspectorFocusRef.current = restoreInspectorFocus;

  useLayoutEffect(() => {
    let cancelled = false;
    if (inspectorOpen && !inspectorWasOpenRef.current) {
      returnFocusRef.current =
        document.activeElement instanceof HTMLElement
          ? document.activeElement
          : null;
    }
    if (
      !inspectorOpen &&
      inspectorWasOpenRef.current &&
      !coordinatedClose.current
    ) {
      const returnFocus = returnFocusRef.current;
      void Promise.resolve(restoreInspectorFocusRef.current?.()).then(
        (restored) => {
          if (!cancelled && !restored && returnFocus?.isConnected) {
            returnFocus.focus({ preventScroll: true });
          }
        },
      );
      returnFocusRef.current = null;
    }
    inspectorWasOpenRef.current = inspectorOpen;
    return () => {
      cancelled = true;
    };
  }, [inspectorOpen, coordinatedClose]);

  // Capture the invoker above before moving focus. Entering overlay mode can
  // also remove the focused separator or make the focused grid cell inert.
  const inspectorOverlay = backgroundIsInert && !dock?.attachment;
  useLayoutEffect(() => {
    const slot = inspectorSlot.current;
    if (!inspectorOverlay || !slot) return;
    const active = slot.ownerDocument.activeElement;
    if (slot.contains(active)) return;
    // A higher-priority popup keeps its own dismissal and focus return.
    if (
      active?.closest(
        "dialog, [role='dialog'], [role='alertdialog'], [popover]",
      ) &&
      !active.closest("[inert]")
    )
      return;
    slot
      .querySelector<HTMLElement>("[data-inspector-overlay-entry]")
      ?.focus({ preventScroll: true });
  }, [inspectorOverlay]);

  const clampInspectorWidth = (width: number) =>
    Math.min(
      layoutMetrics.inspectorEffectiveMaxWidthCssPx,
      Math.max(layoutMetrics.inspectorMinWidthCssPx, width),
    );
  const effectiveInspectorWidth = clampInspectorWidth(
    preferredInspectorWidth ?? layoutMetrics.inspectorDefaultWidthCssPx,
  );
  const resizeInspectorFromKeyboard = (event: KeyboardEvent<HTMLElement>) => {
    let nextWidth: number | null = null;
    if (event.key === "ArrowLeft") {
      nextWidth = effectiveInspectorWidth + inspectorKeyboardStepCssPx;
    } else if (event.key === "ArrowRight") {
      nextWidth = effectiveInspectorWidth - inspectorKeyboardStepCssPx;
    } else if (event.key === "Home") {
      nextWidth = layoutMetrics.inspectorMinWidthCssPx;
    } else if (event.key === "End") {
      nextWidth = layoutMetrics.inspectorEffectiveMaxWidthCssPx;
    }
    if (nextWidth === null) return;
    event.preventDefault();
    setPreferredInspectorWidth(clampInspectorWidth(nextWidth));
  };
  const beginPointerResize: PointerEventHandler<HTMLElement> = (event) => {
    pointerResizeRef.current = {
      startClientX: event.clientX,
      startWidth: effectiveInspectorWidth,
    };
    event.currentTarget.setPointerCapture(event.pointerId);
    event.preventDefault();
  };
  const continuePointerResize: PointerEventHandler<HTMLElement> = (event) => {
    const resize = pointerResizeRef.current;
    if (
      resize === null ||
      !event.currentTarget.hasPointerCapture(event.pointerId)
    )
      return;
    setPreferredInspectorWidth(
      clampInspectorWidth(
        resize.startWidth + resize.startClientX - event.clientX,
      ),
    );
  };
  const finishPointerResize: PointerEventHandler<HTMLElement> = (event) => {
    pointerResizeRef.current = null;
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }
  };
  const closePreviewFromEscape: KeyboardEventHandler<HTMLElement> = (event) => {
    if (
      event.key === "Escape" &&
      !event.defaultPrevented &&
      !event.nativeEvent.isComposing &&
      onRequestPreviewClose &&
      !(
        event.target instanceof Element &&
        event.target.closest(
          "input, textarea, select, [contenteditable='true'], [role='menu'], [role='dialog'], [role='alertdialog'], [role='listbox']",
        )
      )
    ) {
      event.preventDefault();
      event.stopPropagation();
      onRequestPreviewClose();
    }
  };
  const closeInspectorFromEscape: KeyboardEventHandler<HTMLElement> = (
    event,
  ) => {
    if (
      event.key === "Escape" &&
      !event.defaultPrevented &&
      inspectorOpen &&
      !event.nativeEvent.isComposing &&
      (!inspectorIsAdjacent ||
        (event.target instanceof Element &&
          !!event.target.closest('[data-workbook-slot="inspector"]'))) &&
      closeDestination
    ) {
      event.preventDefault();
      closeDestination();
    }
  };
  const workAreaStyle = {
    ...workbookSurfaceWorkAreaStyle,
    gridRow: 2,
    gridTemplateColumns:
      inspectorOpen && inspectorIsAdjacent
        ? `minmax(0, 1fr) ${effectiveInspectorWidth}px`
        : "minmax(0, 1fr)",
  } satisfies CSSProperties;
  const inspectorSlotStyle = {
    ...workbookSurfaceInspectorSlotStyle,
    ...(inspectorIsAdjacent
      ? {
          position: "relative" as const,
          gridArea: "1 / 2",
          inlineSize: `${effectiveInspectorWidth}px`,
          minInlineSize: `${layoutMetrics.inspectorMinWidthCssPx}px`,
          maxInlineSize: `${layoutMetrics.inspectorEffectiveMaxWidthCssPx}px`,
          boxShadow: "none",
        }
      : chromeMode === "narrow_desktop"
        ? workbookSurfaceNarrowInspectorSlotStyle
        : workbookSurfaceCompactInspectorSlotStyle),
  } satisfies CSSProperties;

  return (
    <WorkbookInspectorNavigationContext value={inspectorNavigation}>
      <section
        aria-label={`${workAreaAriaLabel} frame`}
        data-inspector-layout={
          inspectorOpen
            ? inspectorIsAdjacent
              ? "adjacent"
              : chromeMode === "narrow_desktop"
                ? "right_overlay"
                : "full_overlay"
            : "closed"
        }
        data-testid={testId}
        data-workbook-view-schema-id={viewSchemaId}
        data-workbook-query-revision={queryObservation?.acceptedRevision}
        data-workbook-query-pending={queryObservation?.pending}
        data-workbook-query-filter-count={queryObservation?.filterCount}
        data-workbook-query-sort-count={queryObservation?.sortCount}
        data-workbook-query-group-field={queryObservation?.groupField}
        data-workbook-responsive-band={chromeMode}
        style={{
          ...workbookSurfaceFrameStyle,
          ...(workAreaOnly
            ? { gridTemplateRows: "0px 0px minmax(0, 1fr) 0px" }
            : {}),
        }}
        onKeyDownCapture={closePreviewFromEscape}
        onKeyDown={closeInspectorFromEscape}
      >
        {workAreaAnnouncements}
        <WorkbookShellSlotRegion
          slot="view-bar"
          style={{
            ...workbookSurfaceViewBarStyle,
            ...(workAreaOnly ? { display: "none" } : {}),
          }}
          viewSchemaId={viewSchemaId}
        >
          <WorkbookQuerySummaryHost.Provider value={querySummaryHost}>
            {viewBar}
          </WorkbookQuerySummaryHost.Provider>
        </WorkbookShellSlotRegion>
        <section
          ref={setQuerySummaryHost}
          className="workbook-query-summary"
          aria-label="Active query summary"
          style={{ gridRow: 2, minWidth: 0, position: "relative", zIndex: 8 }}
        />
        <div
          style={{
            ...workbookSurfaceWorkAreaStyle,
            gridTemplateRows: "auto minmax(0, 1fr) auto",
            containerType: "size",
          }}
        >
          {workAreaFeedback}
          <section
            aria-label={workAreaAriaLabel}
            style={workAreaStyle}
            tabIndex={-1}
            onContextMenu={onWorkAreaContextMenu}
            onPointerDown={onWorkAreaPointerDown}
            onKeyDownCapture={onWorkAreaKeyDown}
          >
            <WorkbookShellSlotRegion
              inert={backgroundIsInert}
              slot="primary-grid"
              style={workbookSurfacePrimaryGridSlotStyle}
              viewSchemaId={viewSchemaId}
            >
              <div style={{ minHeight: 0, flex: "1 1 0" }}>{primaryGrid}</div>
              {queryControls}
            </WorkbookShellSlotRegion>
            <div
              aria-hidden={
                (backgroundIsInert && onRequestPreviewClose === undefined) ||
                undefined
              }
              inert={
                (backgroundIsInert && onRequestPreviewClose === undefined) ||
                undefined
              }
              style={workbookSurfaceOverlayLayerStyle}
            >
              {workAreaOverlays}
            </div>
            {!inspectorOpen ? null : (
              <WorkbookShellSlotRegion
                ref={inspectorSlot}
                onKeyDown={(event) => {
                  if (
                    inspectorIsAdjacent ||
                    event.key !== "Tab" ||
                    event.defaultPrevented
                  )
                    return;
                  const controls = Array.from(
                    event.currentTarget.querySelectorAll<HTMLElement>(
                      "button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), a[href], summary, [contenteditable='true'], [tabindex]",
                    ),
                  ).filter(
                    (element) =>
                      element.tabIndex >= 0 &&
                      !element.matches(":disabled") &&
                      !element.closest("[hidden],[inert]") &&
                      element.getClientRects().length > 0,
                  );
                  const first = controls[0],
                    last = controls.at(-1);
                  // A section heading can own focus between tab stops. Let the
                  // browser traverse from it and wrap only at the two ends.
                  if (event.shiftKey && document.activeElement === first) {
                    event.preventDefault();
                    last?.focus();
                  } else if (
                    !event.shiftKey &&
                    document.activeElement === last
                  ) {
                    event.preventDefault();
                    first?.focus();
                  }
                }}
                slot="inspector"
                style={inspectorSlotStyle}
                viewSchemaId={viewSchemaId}
              >
                {inspectorIsAdjacent ? (
                  <hr
                    aria-label="Resize inspector"
                    aria-orientation="vertical"
                    aria-valuemax={
                      layoutMetrics.inspectorEffectiveMaxWidthCssPx
                    }
                    aria-valuemin={layoutMetrics.inspectorMinWidthCssPx}
                    aria-valuenow={effectiveInspectorWidth}
                    aria-valuetext={`${effectiveInspectorWidth} pixels`}
                    style={workbookSurfaceInspectorSeparatorStyle}
                    tabIndex={0}
                    onKeyDown={resizeInspectorFromKeyboard}
                    onPointerCancel={finishPointerResize}
                    onPointerDown={beginPointerResize}
                    onPointerMove={continuePointerResize}
                    onPointerUp={finishPointerResize}
                  />
                ) : null}
                {dock?.attachment ? (
                  <div
                    ref={dock.setHost}
                    style={{ minHeight: 0, height: "100%" }}
                  />
                ) : (
                  inspector
                )}
              </WorkbookShellSlotRegion>
            )}
          </section>
          <div style={workbookSurfaceNoticeBandStyle}>
            {workAreaNotices}
            <WorkbookWorkAreaAttentionHost />
          </div>
        </div>
        {workAreaOnly ? null : (
          <WorkbookStatusStripRegion
            style={workbookSurfaceStatusStripPlacement}
            viewSchemaId={viewSchemaId}
          >
            {statusStrip}
          </WorkbookStatusStripRegion>
        )}
      </section>
    </WorkbookInspectorNavigationContext>
  );
}

export const workbookSurfaceGridShellStyle = {
  boxSizing: "border-box" as const,
  inlineSize: "100%",
  blockSize: "100%",
  minBlockSize: 0,
  minWidth: 0,
  overflow: "hidden",
  overflowAnchor: "none" as const,
  borderRadius: 0,
  border: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

/** The work area's block end: the surface's notices, then the shell's. */
const workbookSurfaceNoticeBandStyle = {
  gridRow: 3,
  minWidth: 0,
} satisfies CSSProperties;

/** Bounds contextual actions without taking over grid scrolling. */
export const workbookSurfaceFeedbackStyle = {
  display: "flex",
  flexDirection: "column",
  minHeight: 0,
  minWidth: 0,
  maxBlockSize: "25cqh",
  overflowY: "auto",
  overflowX: "hidden",
} satisfies CSSProperties;

export const workbookSurfaceInspectorPanelStyle = {
  boxSizing: "border-box" as const,
  inlineSize: "100%",
  blockSize: "100%",
  minBlockSize: 0,
  overflow: "auto",
  overflowAnchor: "none" as const,
  borderRadius: "var(--ct-rounded-sm)",
  border: "var(--ct-component-inspector-border)",
  background: "var(--ct-component-inspector-backgroundColor)",
  color: "var(--ct-component-inspector-textColor)",
  padding: "var(--ct-spacing-panel-padding)",
} satisfies CSSProperties;

export const workbookSurfaceOverlayPanelStyle = {
  position: "absolute" as const,
  zIndex: 7,
  top: "var(--ct-spacing-sm)",
  left: "var(--ct-spacing-sm)",
  inlineSize: "min(34rem, calc(100% - var(--ct-spacing-xl)))",
  maxBlockSize: "min(28rem, calc(100% - var(--ct-spacing-xl)))",
  overflow: "auto",
  boxSizing: "border-box" as const,
} satisfies CSSProperties;

const workbookSurfaceFrameStyle = {
  position: "relative" as const,
  display: "grid",
  gridTemplateRows:
    "var(--ct-layout-viewBarHeight) auto minmax(0, 1fr) var(--ct-layout-statusStripHeight)",
  blockSize: "100%",
  minBlockSize: 0,
  minHeight: 0,
  minWidth: 0,
  overflow: "hidden",
  background: "var(--ct-colors-canvas)",
} satisfies CSSProperties;

const workbookSurfaceViewBarStyle = {
  position: "relative" as const,
  zIndex: 9,
  gridRow: 1,
  display: "block",
  minBlockSize: "var(--ct-layout-viewBarHeight)",
  minWidth: 0,
  margin: 0,
  padding: 0,
  border: 0,
  borderRadius: 0,
  background: "var(--ct-colors-surface-1)",
  overflow: "visible",
} satisfies CSSProperties;

const workbookSurfaceWorkAreaStyle = {
  position: "relative" as const,
  gridRow: 3,
  display: "grid",
  gridTemplateRows: "minmax(0, 1fr)",
  inlineSize: "100%",
  blockSize: "100%",
  minBlockSize: 0,
  minHeight: 0,
  minWidth: 0,
  overflow: "hidden",
} satisfies CSSProperties;

const workbookSurfacePrimaryGridSlotStyle = {
  display: "flex",
  flexDirection: "column",
  gridArea: "1 / 1",
  inlineSize: "100%",
  blockSize: "100%",
  minBlockSize: 0,
  minHeight: 0,
  minWidth: 0,
  overflow: "hidden",
} satisfies CSSProperties;

const workbookSurfaceOverlayLayerStyle = {
  display: "contents",
} satisfies CSSProperties;

const workbookSurfaceInspectorSlotStyle = {
  background: "var(--ct-colors-surface-1)",
  position: "absolute" as const,
  zIndex: 8,
  insetBlock: 0,
  insetInlineEnd: 0,
  inlineSize:
    "min(var(--ct-layout-inspectorDefaultWidth), calc(100% - var(--ct-spacing-xl)))",
  minInlineSize:
    "min(var(--ct-layout-inspectorMinWidth), calc(100% - var(--ct-spacing-xl)))",
  maxInlineSize: "var(--ct-layout-inspectorMaxWidth)",
  minBlockSize: 0,
  overflow: "hidden",
  boxShadow: "var(--ct-elevation-drawer)",
  boxSizing: "border-box" as const,
} satisfies CSSProperties;

// The narrow band's overlay takes the dock's one width rule (Design §7.4).
const workbookSurfaceNarrowInspectorSlotStyle = {
  position: "absolute" as const,
  gridArea: "1 / 1",
  insetBlock: 0,
  insetInlineEnd: 0,
  inlineSize: "var(--ct-layout-inspectorMaxWidth)",
  minInlineSize: 0,
  maxInlineSize: "100%",
  boxShadow: "var(--ct-elevation-drawer)",
} satisfies CSSProperties;

const workbookSurfaceCompactInspectorSlotStyle = {
  position: "absolute" as const,
  gridArea: "1 / 1",
  inset: 0,
  inlineSize: "100%",
  minInlineSize: 0,
  maxInlineSize: "none",
  boxShadow: "none",
} satisfies CSSProperties;

const workbookSurfaceInspectorSeparatorStyle = {
  position: "absolute" as const,
  zIndex: 2,
  insetBlock: 0,
  insetInlineStart: "-4px",
  inlineSize: "8px",
  blockSize: "100%",
  margin: 0,
  border: 0,
  borderInlineStart: "var(--ct-border-hairline)",
  background: "transparent",
  cursor: "col-resize",
  touchAction: "none",
} satisfies CSSProperties;

const workbookSurfaceStatusStripPlacement = { gridRow: 4 } as const;

/** Retains a notice slot above the grid without taking over its scrollport. */
export const workbookGridWithNoticeStyle = {
  display: "grid",
  gridTemplateRows: "auto minmax(0, 1fr)",
  minHeight: 0,
  height: "100%",
} satisfies CSSProperties;

/** The shell supplies the same auxiliary destination to extension work areas. */
export function WorkbookExtensionWorkArea({
  children,
}: {
  readonly children: ReactNode;
}) {
  const [mode, setMode] = useState(() =>
    selectWorkbookChromeMode(window.innerWidth),
  );
  useLayoutEffect(() => {
    const update = () =>
      setMode(
        selectWorkbookChromeMode(
          window.visualViewport?.width ?? window.innerWidth,
        ),
      );
    update();
    window.addEventListener("resize", update);
    window.visualViewport?.addEventListener("resize", update);
    return () => {
      window.removeEventListener("resize", update);
      window.visualViewport?.removeEventListener("resize", update);
    };
  }, []);
  return (
    <WorkbookSurfaceLayout
      workAreaOnly
      chromeMode={mode}
      viewSchemaId="extension"
      viewBar={null}
      statusStrip={null}
      primaryGrid={children}
    />
  );
}
