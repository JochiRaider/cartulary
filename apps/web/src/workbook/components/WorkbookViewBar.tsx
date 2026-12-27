import {
  workbookAddRowButtonTestId,
  workbookInspectorToggleTestId,
} from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type MouseEvent,
  type ReactNode,
  type Ref,
  type RefObject,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { Button } from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { useWorkbookCommand } from "../commands/WorkbookCommands";
import {
  WorkbookFindControl,
  type WorkbookFindControlBinding,
} from "../find/WorkbookFindControl";
import { useWorkbookMenuPlacement } from "../layout/useWorkbookMenuPlacement";
import type { WorkbookChromeMode } from "../layout/workbookResponsiveLayout";
import { useWorkbookWorkbench } from "../navigation/WorkbookWorkbenchContext";
import { WorkbookReturnControl } from "../navigation/WorkbookWorkPanel";
import { useWorkbookBrowsingRegistry } from "../query/WorkbookQueryBrowsingContext";
import {
  ActiveSurfaceSavedViewSelector,
  type ActiveSurfaceSavedViewSelectorProps,
} from "./ActiveSurfaceSavedViewSelector";
import {
  WorkbookGridControls,
  type WorkbookGridControlsProps,
} from "./WorkbookGridControls";
import { WorkbookTimelinePresets } from "./WorkbookTimelinePresets";

export type WorkbookViewBarWorkingSetBinding = {
  readonly query: Omit<
    WorkbookGridControlsProps,
    "chromeMode" | "composeControls"
  > | null;
  readonly savedView: Omit<
    ActiveSurfaceSavedViewSelectorProps,
    "chromeMode"
  > | null;
};

type WorkbookViewBarProps = {
  readonly addRowDisabled?: boolean | undefined;
  readonly addRowLabel?: string | undefined;
  readonly chromeMode?: WorkbookChromeMode | undefined;
  /** Workbook Find, on the surfaces that adopt it. */
  readonly find?: WorkbookFindControlBinding | undefined;
  readonly iconOnlyActions?: boolean | undefined;
  readonly inspectorButtonRef?: Ref<HTMLButtonElement> | undefined;
  readonly onAddRow?: (() => void) | undefined;
  /**
   * Timeline's Clear contents; absent on every other surface. `unavailable`
   * is the grid's own state label while the grid declares itself read-only,
   * and is the action's reason (Design 8.4).
   */
  readonly clearContents?:
    | {
        readonly run: (event: MouseEvent<HTMLButtonElement>) => void;
        readonly unavailable: string | null;
      }
    | undefined;
  readonly onInspectorOpen?: (() => void) | undefined;
  readonly surface: string;
  readonly workingSet?: WorkbookViewBarWorkingSetBinding | undefined;
};

export function WorkbookViewBar({
  addRowDisabled = false,
  addRowLabel = "Add row",
  chromeMode = "base",
  find,
  iconOnlyActions = false,
  inspectorButtonRef,
  onAddRow,
  clearContents,
  onInspectorOpen,
  surface,
  workingSet,
}: WorkbookViewBarProps) {
  const workbench = useWorkbookWorkbench();
  const browsing = useWorkbookBrowsingRegistry();
  const queryMenu = useRef<((focusTarget?: HTMLElement) => void) | null>(null);
  const viewMenu = useRef<((focusTarget?: HTMLElement) => void) | null>(null);
  const registerInspector = workbench?.registerInspector;
  useLayoutEffect(
    () =>
      onInspectorOpen
        ? registerInspector?.(surface, onInspectorOpen)
        : undefined,
    [registerInspector, surface, onInspectorOpen],
  );
  useWorkbookCommand(
    onAddRow
      ? {
          id: "capture.add_row",
          family: "Capture",
          label: addRowLabel,
          terms: ["capture", "new", "insert"],
          targetKind: "surface",
          availability: (target) =>
            target.kind !== "surface" || target.viewSchemaId !== surface
              ? "The selected surface changed."
              : addRowDisabled
                ? "This surface is read-only."
                : null,
          invoke: (target) => {
            if (
              target.kind !== "surface" ||
              target.viewSchemaId !== surface ||
              addRowDisabled
            )
              return false;
            onAddRow();
            return true;
          },
        }
      : null,
  );
  useWorkbookCommand(
    onInspectorOpen
      ? {
          id: "inspect.record",
          family: "Inspect",
          label: "Inspect selected record",
          terms: [
            "details",
            "full value",
            "source",
            "relationships",
            "evidence",
            "workflow",
            "history",
          ],
          targetKind: "record",
          availability: (target) =>
            target.kind === "record" && target.viewSchemaId === surface
              ? null
              : "Select a saved record on the current surface.",
          invoke: (target) => {
            if (target.kind !== "record" || target.viewSchemaId !== surface)
              return false;
            if (!browsing.selectLoadedRecord(surface, target.recordId))
              return false;
            onInspectorOpen();
            return true;
          },
        }
      : null,
  );
  useWorkbookCommand(
    onInspectorOpen && workbench
      ? {
          id: "inspect.value",
          family: "Inspect",
          label: "Inspect value",
          terms: ["source", "raw", "read", "full"],
          targetKind: "cell",
          availability: (target) =>
            target.kind === "cell" && target.viewSchemaId === surface
              ? null
              : "Select a committed cell.",
          invoke: () => {
            if (!workbench.requestInspectValue()) return false;
            onInspectorOpen();
            return true;
          },
        }
      : null,
  );
  const queryInMenu =
    chromeMode === "compact_desktop" ||
    chromeMode === "below_supported_minimum";
  const compactActions =
    iconOnlyActions ||
    chromeMode === "compact_desktop" ||
    chromeMode === "below_supported_minimum";
  return (
    <section
      aria-label="Workbook query and action controls"
      data-chrome-mode={chromeMode}
      style={viewBarStyle}
    >
      <div data-view-bar-group="leading" style={controlRailStyle}>
        {chromeMode === "base" ? <WorkbookReturnControl /> : null}
        {workingSet?.savedView && chromeMode !== "below_supported_minimum" ? (
          <div
            data-view-bar-allocation="saved_view"
            style={savedViewAllocationStyleFor(chromeMode)}
          >
            <ActiveSurfaceSavedViewSelector
              {...workingSet.savedView}
              chromeMode={chromeMode}
              presets={
                workingSet.query?.onApplyPreset ? (
                  <WorkbookTimelinePresets
                    onApply={workingSet.query.onApplyPreset}
                  />
                ) : undefined
              }
            />
          </div>
        ) : null}
        {workingSet?.query ? (
          <div style={queryAllocationStyle}>
            <WorkbookGridControls
              {...workingSet.query}
              chromeMode={chromeMode}
              menu={queryInMenu}
              onRequestMenu={(panel, focusTarget) => {
                if (panel === "columns") {
                  if (chromeMode !== "base") viewMenu.current?.(focusTarget);
                } else if (queryInMenu) queryMenu.current?.(focusTarget);
              }}
              composeControls={({ query, columns }) => (
                <>
                  <ViewBarMenu
                    label="Query"
                    enabled={queryInMenu}
                    menuRef={queryMenu}
                  >
                    {query}
                  </ViewBarMenu>
                  <ViewBarMenu
                    label="View options"
                    enabled={chromeMode !== "base"}
                    menuRef={viewMenu}
                  >
                    {chromeMode === "below_supported_minimum" &&
                    workingSet.savedView ? (
                      <ActiveSurfaceSavedViewSelector
                        {...workingSet.savedView}
                        chromeMode="base"
                        presets={
                          workingSet.query?.onApplyPreset ? (
                            <WorkbookTimelinePresets
                              onApply={workingSet.query.onApplyPreset}
                            />
                          ) : undefined
                        }
                      />
                    ) : null}
                    {chromeMode !== "base" ? <WorkbookReturnControl /> : null}
                    {columns}
                    {chromeMode !== "base" && onInspectorOpen && workbench ? (
                      <Button
                        tone="quiet"
                        data-grid-editor-external-action="true"
                        onClick={() => {
                          if (workbench.requestInspectValue())
                            onInspectorOpen();
                        }}
                      >
                        <Icon id="inspect_value" />
                        Inspect value
                      </Button>
                    ) : null}
                  </ViewBarMenu>
                </>
              )}
            />
          </div>
        ) : null}
      </div>
      <div data-view-bar-group="trailing" style={rightRailStyle}>
        {clearContents ? (
          <Button
            tone="quiet"
            data-grid-editor-external-action="true"
            aria-label="Clear contents"
            disabled={clearContents.unavailable !== null}
            title={clearContents.unavailable ?? "Clear selected cell contents"}
            onClick={clearContents.run}
          >
            <Icon id="clear_contents" />
            {chromeMode === "base" ? "Clear" : null}
          </Button>
        ) : null}
        {find ? (
          <WorkbookFindControl binding={find} chromeMode={chromeMode} />
        ) : null}
        {chromeMode === "base" && onInspectorOpen && workbench ? (
          <Button
            tone="quiet"
            data-grid-editor-external-action="true"
            onClick={() => {
              if (workbench.requestInspectValue()) onInspectorOpen();
            }}
          >
            <Icon id="inspect_value" />
            Inspect value
          </Button>
        ) : null}
        {onInspectorOpen ? (
          <Button
            tone="quiet"
            aria-label="Open inspector"
            data-testid={workbookInspectorToggleTestId(surface)}
            ref={inspectorButtonRef}
            title={compactActions ? "Open inspector" : undefined}
            onClick={() => {
              browsing.selectActiveRecord(surface);
              onInspectorOpen();
            }}
          >
            <Icon id="inspector_open" />
            {compactActions ? null : "Inspect"}
          </Button>
        ) : null}
        {onAddRow ? (
          <Button
            tone="primary"
            size="compact"
            aria-label={addRowLabel}
            data-testid={workbookAddRowButtonTestId(surface)}
            disabled={addRowDisabled}
            title={compactActions ? addRowLabel : undefined}
            onClick={onAddRow}
          >
            <Icon id="add_row" />
            {compactActions ? null : addRowLabel}
          </Button>
        ) : null}
      </div>
    </section>
  );
}

// Design §8.3: a leading group, one flexible gap and a trailing group. The
// leading group takes the spare inline size and starts its controls at the
// bar's start, so the gap is whatever those controls leave.
const viewBarStyle = {
  display: "grid",
  gridTemplateColumns: "minmax(0, 1fr) auto",
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
  blockSize: "var(--ct-layout-viewBarHeight)",
  minWidth: 0,
  padding: "0 var(--ct-spacing-sm)",
  borderBlockEnd: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
  overflow: "visible",
} satisfies CSSProperties;

const controlRailStyle = {
  display: "flex",
  alignItems: "center",
  gap: "var(--ct-spacing-xs)",
  inlineSize: "100%",
  maxInlineSize: "100%",
  minWidth: 0,
  overflow: "visible",
} satisfies CSSProperties;

const savedViewInlineSize = "var(--ct-layout-viewBarSavedViewInlineSize)";

function savedViewAllocationStyleFor(
  chromeMode: WorkbookChromeMode,
): CSSProperties {
  if (chromeMode === "below_supported_minimum") return { display: "none" };
  // One size in every band (Design §7.1): the group never grows with the
  // view's name, so the controls after it keep their offsets. It gives way
  // only when the bar's content cannot fit, as with text spacing at a band's
  // least width, and only after the query controls have given all they can.
  // Like them it stops at its own content, where only the name is cut.
  return {
    display: "flex",
    alignItems: "center",
    flex: "0 1 auto",
    inlineSize: savedViewInlineSize,
    maxInlineSize: savedViewInlineSize,
    overflow: "visible",
  };
}

// The order in which the leading group gives way when the bar is short of
// room: the query controls first, down to their content with the Group
// picker at its least size, then the view group. Nothing shrinks below its
// own content, so no control can come to lie over the next one.
const queryAllocationStyle = {
  display: "flex",
  alignItems: "center",
  flex: "0 1000 auto",
  overflow: "visible",
} satisfies CSSProperties;

const rightRailStyle = {
  display: "inline-flex",
  alignItems: "center",
  justifyContent: "end",
  gap: "var(--ct-spacing-xs)",
  flex: "0 0 auto",
  minInlineSize: "max-content",
} satisfies CSSProperties;

function ViewBarMenu({
  label,
  enabled,
  children,
  menuRef,
}: {
  readonly menuRef?: RefObject<((focusTarget?: HTMLElement) => void) | null>;
  readonly label: string;
  readonly enabled: boolean;
  readonly children: ReactNode;
}) {
  const root = useRef<HTMLFieldSetElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const [pendingFocus, setPendingFocus] = useState<HTMLElement | null>(null);
  const [open, setOpen] = useState(false);
  useWorkbookMenuPlacement(enabled && open, panel, root);
  useLayoutEffect(() => {
    if (menuRef)
      menuRef.current = (focusTarget) => {
        setPendingFocus(focusTarget ?? null);
        setOpen(true);
      };
    return () => {
      if (menuRef) menuRef.current = null;
    };
  }, [menuRef]);
  useLayoutEffect(() => {
    setOpen(
      (current) =>
        enabled &&
        (current || !!root.current?.contains(document.activeElement)),
    );
  }, [enabled]);
  useLayoutEffect(() => {
    if (!pendingFocus) return;
    const target = pendingFocus;
    setPendingFocus(null);
    if (!enabled || !open) return;
    if (target?.isConnected && panel.current?.contains(target))
      target.focus({ preventScroll: true });
  }, [enabled, open, pendingFocus]);
  useEffect(() => {
    if (!enabled) return;
    const closeOutside = (event: Event) => {
      if (event.target instanceof Node && !root.current?.contains(event.target))
        setOpen(false);
    };
    document.addEventListener("pointerdown", closeOutside, true);
    document.addEventListener("focusin", closeOutside, true);
    return () => {
      document.removeEventListener("pointerdown", closeOutside, true);
      document.removeEventListener("focusin", closeOutside, true);
    };
  }, [enabled]);
  return (
    <fieldset
      aria-label={`${label} commands`}
      ref={root}
      style={{
        overflow: "visible",
        position: "relative",
        display: enabled ? "block" : "contents",
        border: 0,
        margin: 0,
        padding: 0,
        minInlineSize: 0,
      }}
      data-grid-editor-external-action="true"
      onKeyDown={(event) => {
        if (
          enabled &&
          event.key === "Escape" &&
          !event.defaultPrevented &&
          !event.nativeEvent.isComposing
        ) {
          event.preventDefault();
          event.stopPropagation();
          setOpen(false);
          root.current?.querySelector("button")?.focus();
        }
      }}
    >
      <Button
        tone="quiet"
        aria-label={`${label} controls`}
        aria-expanded={open}
        onClick={() => setOpen((value) => !value)}
        style={{ display: enabled ? undefined : "none" }}
      >
        {label} ▾
      </Button>
      <div
        ref={panel}
        popover={enabled ? "manual" : undefined}
        style={
          enabled
            ? {
                color: "inherit",
                position: "absolute",
                insetBlockStart: "100%",
                insetInlineStart: 0,
                inlineSize:
                  "min(var(--ct-layout-viewBarOverlayMaxInlineSize), 85vw)",
                maxBlockSize: "70vh",
                overflow: "auto",
                boxSizing: "border-box",
                padding: "var(--ct-spacing-sm)",
                display: open ? "grid" : "none",
                gap: "var(--ct-spacing-sm)",
                border: "var(--ct-border-hairline)",
                background: "var(--ct-colors-surface-1)",
                boxShadow: "var(--ct-elevation-popover)",
                zIndex: 30,
              }
            : { display: "contents", overflow: "visible" }
        }
      >
        {children}
      </div>
    </fieldset>
  );
}
