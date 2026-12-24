import {
  cartularyDesignPresentation,
  savedViewActionMenuTestId,
  savedViewActionMenuTriggerTestId,
  savedViewCreateButtonTestId,
  savedViewDeleteButtonTestId,
  savedViewDuplicateButtonTestId,
  savedViewNameInputTestId,
  savedViewResetButtonTestId,
  savedViewScopeSelectTestId,
  savedViewSetDefaultButtonTestId,
  savedViewSetHomeButtonTestId,
  savedViewStartupToggleTestId,
  savedViewUpdateButtonTestId,
  workbookPreferenceTestId,
} from "@cartulary/ui-contracts";
import { type RefObject, useRef, useState, useSyncExternalStore } from "react";
import { Button, IconButton } from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { useRegisteredOverlayNavigation } from "../../shared/useRegisteredOverlayNavigation";
import type { SavedViewActionIntent } from "../hooks/useActiveSurfaceSavedViewActions";
import {
  parseSavedViewEditableScope,
  type SavedViewControlEvent,
  type SavedViewSurfaceControlState,
  type WorkbookSavedViewsResource,
} from "../models/workbookSavedViewControl";
import {
  canMutateSavedView,
  type SavedViewResource,
} from "../models/workbookSavedViews";
import type { WorkbookPreferenceController } from "../preferences/WorkbookPreferenceController";
import {
  preferenceOutcome,
  useWorkbookPreferencesSnapshot,
} from "../preferences/WorkbookPreferencesPanel";
import type { WorkbookSavedViewController } from "../savedviews/WorkbookSavedViewController";
import {
  SavedViewRecovery,
  type SavedViewRecoveryKey,
  savedViewRecoveryKeys,
} from "./SavedViewRecovery";

type SavedViewActionControlKey =
  | SavedViewRecoveryKey
  | "create"
  | "delete"
  | "duplicate"
  | "name"
  | "reset"
  | "scope"
  | "set_default"
  | "preferences"
  | "set_home"
  | "startup"
  | "update";

const savedViewActionControlKeys: readonly SavedViewActionControlKey[] = [
  "name",
  "scope",
  "create",
  "update",
  "reset",
  "duplicate",
  "startup",
  "set_home",
  "set_default",
  "preferences",
  "delete",
  ...savedViewRecoveryKeys,
];

export function SavedViewActionPanel({
  controller,
  activeViewSchemaId,
  control,
  currentIncidentRole,
  currentUserId,
  dispatch,
  fallbackFocusRef,
  isModified,
  resourceKind,
  runAction,
  preferenceController,
  onInspectPreferences,
  selectedSavedView,
}: {
  readonly controller: WorkbookSavedViewController;
  readonly activeViewSchemaId: string;
  readonly control: SavedViewSurfaceControlState;
  readonly currentIncidentRole: string | null;
  readonly currentUserId: string | null;
  readonly dispatch: (event: SavedViewControlEvent) => void;
  readonly fallbackFocusRef: RefObject<HTMLElement | null>;
  readonly isModified: boolean;
  readonly resourceKind: WorkbookSavedViewsResource["kind"];
  readonly runAction: (intent: SavedViewActionIntent) => void;
  readonly preferenceController?: WorkbookPreferenceController | undefined;
  readonly onInspectPreferences?:
    | ((target?: HTMLElement | null) => void)
    | undefined;
  readonly selectedSavedView: SavedViewResource | null;
}) {
  const [startupOpen, setStartupOpen] = useState<boolean>(
    cartularyDesignPresentation.workbookChrome.savedViewStartupInitiallyOpen,
  );
  const preferences = useWorkbookPreferencesSnapshot(preferenceController);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const panelId = savedViewActionMenuTestId(activeViewSchemaId);
  const titleId = `${panelId}-title`;
  const selectedSavedViewMutable = canMutateSavedView(
    selectedSavedView,
    currentUserId,
    currentIncidentRole,
  );
  const operationState = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const subject = {
    viewSchemaId: activeViewSchemaId,
    savedViewId: selectedSavedView?.saved_view_id ?? null,
    savedViewVersion: selectedSavedView?.saved_view_version ?? null,
  };
  const unavailable = (kind: SavedViewActionIntent["kind"]) =>
    controller.unavailableReason(kind, subject) !== null;
  const actionPending = control.busy;
  const operation = operationState.operation;
  const validation =
    operation.kind === "rejected" &&
    operation.problem.field === "display_name" &&
    operation.attempt.kind !== "duplicate" &&
    operation.attempt.subject.viewSchemaId === subject.viewSchemaId &&
    operation.attempt.subject.savedViewId === subject.savedViewId &&
    operation.attempt.definition.displayName === control.displayName
      ? operation.problem.message
      : null;
  const validationId = `${panelId}-name-error`;
  const resourceReady = resourceKind === "ready";

  const controls = useRef(new Map<SavedViewActionControlKey, HTMLElement>());
  const navigation = useRegisteredOverlayNavigation({
    fallbackFocusRef,
    initialItemKey: "name",
    isOpen: control.panelOpen,
    reconcileItems: true,
    itemKeys: startupOpen
      ? savedViewActionControlKeys
      : savedViewActionControlKeys.filter(
          (key) => !["set_home", "set_default", "preferences"].includes(key),
        ),
    onRequestClose: () => {
      setStartupOpen(false);
      dispatch({ type: "close_panel", surface: activeViewSchemaId });
    },
    subjectKey: `${activeViewSchemaId}:${control.selectionKey}`,
    trapTab: true,
    restoreFocusOnSubjectChange: false,
    triggerRef,
  });

  const registerControl =
    (key: SavedViewActionControlKey) => (element: HTMLElement | null) => {
      navigation.registerItem(key)(element);
      if (element) controls.current.set(key, element);
      else controls.current.delete(key);
    };
  return (
    <div style={actionPanelFrameStyle}>
      <IconButton
        ref={triggerRef}
        aria-controls={control.panelOpen ? panelId : undefined}
        aria-expanded={control.panelOpen}
        aria-haspopup="dialog"
        label="Saved view actions"
        data-testid={savedViewActionMenuTriggerTestId(activeViewSchemaId)}
        disabled={resourceKind === "loading" && operation.kind === "idle"}
        onClick={() => {
          setStartupOpen(false);
          if (!control.panelOpen) navigation.prepareOpen("name");
          dispatch({ type: "toggle_panel", surface: activeViewSchemaId });
        }}
      >
        <Icon id="more_actions" />
      </IconButton>
      {control.panelOpen ? (
        <div
          aria-busy={actionPending || undefined}
          aria-label="Saved view"
          data-testid={panelId}
          id={panelId}
          role="dialog"
          style={actionPanelStyle}
          tabIndex={-1}
          onBlur={navigation.onOverlayBlur}
          onFocusCapture={(event) => {
            const key = savedViewActionControlKeys.find(
              (candidate) => controls.current.get(candidate) === event.target,
            );
            if (key) navigation.onItemFocus(key);
          }}
          onKeyDown={(event) => {
            if (navigation.activeKey === null) return;
            if (
              (event.target instanceof HTMLInputElement ||
                event.target instanceof HTMLSelectElement) &&
              event.key !== "Escape" &&
              event.key !== "Tab"
            )
              return;
            navigation.onItemKeyDown(event, navigation.activeKey);
          }}
        >
          <strong id={titleId} style={panelTitleStyle}>
            {selectedSavedView === null
              ? "Base surface"
              : `Saved view: ${selectedSavedView.display_name}`}
          </strong>
          <section aria-label="Saved view configuration" style={sectionStyle}>
            <label style={panelLabelStyle}>
              Name
              <input
                ref={registerControl("name")}
                aria-label="Saved view name"
                aria-invalid={validation ? true : undefined}
                aria-describedby={validation ? validationId : undefined}
                data-testid={savedViewNameInputTestId(activeViewSchemaId)}
                style={inputStyle}
                type="text"
                value={control.displayName}
                onChange={(event) => {
                  dispatch({
                    type: "change_name",
                    surface: activeViewSchemaId,
                    displayName: event.currentTarget.value,
                  });
                }}
              />
            </label>
            {validation ? (
              <p id={validationId} role="alert" style={panelLabelStyle}>
                {validation}
              </p>
            ) : null}
            <label style={panelLabelStyle}>
              Scope
              <select
                ref={registerControl("scope")}
                aria-label="Saved view scope"
                data-testid={savedViewScopeSelectTestId(activeViewSchemaId)}
                style={inputStyle}
                value={control.scope}
                onChange={(event) => {
                  const scope = parseSavedViewEditableScope(
                    event.currentTarget.value,
                  );
                  if (scope === null) return;
                  dispatch({
                    type: "change_scope",
                    surface: activeViewSchemaId,
                    scope,
                  });
                }}
              >
                <option value="private">Private</option>
                <option value="shared">Shared</option>
              </select>
            </label>
          </section>
          <section aria-label="Save as new view" style={sectionStyle}>
            <Button
              tone={selectedSavedViewMutable ? "quiet" : "primary"}
              size="compact"
              ref={registerControl("create")}
              data-testid={savedViewCreateButtonTestId(activeViewSchemaId)}
              disabled={!resourceReady || unavailable("create")}
              style={panelActionStyle}
              onClick={() => {
                runAction({
                  kind: "create",
                });
              }}
            >
              Save current configuration as new view
            </Button>
          </section>
          {selectedSavedView === null ? (
            <Button
              tone="quiet"
              ref={registerControl("reset")}
              style={panelActionStyle}
              disabled={unavailable("reset")}
              onClick={() => runAction({ kind: "reset" })}
            >
              Reset to default configuration
            </Button>
          ) : (
            <>
              <section aria-label="Selected view actions" style={sectionStyle}>
                <Button
                  tone={selectedSavedViewMutable ? "primary" : "quiet"}
                  size="compact"
                  ref={registerControl("update")}
                  data-testid={savedViewUpdateButtonTestId(
                    activeViewSchemaId,
                    selectedSavedView.saved_view_id,
                  )}
                  disabled={unavailable("update") || !selectedSavedViewMutable}
                  style={panelActionStyle}
                  onClick={() => {
                    runAction({
                      kind: "update",
                    });
                  }}
                >
                  Update selected view
                </Button>
                <Button
                  tone="quiet"
                  ref={registerControl("reset")}
                  data-testid={savedViewResetButtonTestId(
                    activeViewSchemaId,
                    selectedSavedView.saved_view_id,
                  )}
                  disabled={unavailable("reset") || !isModified}
                  style={panelActionStyle}
                  onClick={() => runAction({ kind: "reset" })}
                >
                  Reset to saved configuration
                </Button>
              </section>
              <section aria-label="Duplicate view" style={sectionStyle}>
                <Button
                  tone="quiet"
                  ref={registerControl("duplicate")}
                  data-testid={savedViewDuplicateButtonTestId(
                    activeViewSchemaId,
                    selectedSavedView.saved_view_id,
                  )}
                  style={panelActionStyle}
                  onClick={() => runAction({ kind: "duplicate" })}
                >
                  Duplicate selected view
                </Button>
              </section>
            </>
          )}
          <SavedViewRecovery
            controller={controller}
            snapshot={operationState}
            registerItem={registerControl}
          />
          <section aria-label="Startup view references" style={sectionStyle}>
            <Button
              tone="quiet"
              ref={registerControl("startup")}
              style={panelActionStyle}
              data-testid={savedViewStartupToggleTestId(activeViewSchemaId)}
              aria-expanded={startupOpen}
              aria-controls={`${panelId}-startup`}
              onClick={() => setStartupOpen(!startupOpen)}
            >
              Startup
              {startupOpen ? <Icon id="collapse" /> : <Icon id="expand" />}
            </Button>
            {startupOpen ? (
              <div
                id={`${panelId}-startup`}
                style={{ display: "grid", gap: "var(--ct-spacing-xs)" }}
              >
                <Button
                  tone="quiet"
                  ref={registerControl("set_home")}
                  data-testid={savedViewSetHomeButtonTestId(activeViewSchemaId)}
                  aria-disabled={!preferenceController?.canSetCurrent("home")}
                  style={panelActionStyle}
                  onClick={() => {
                    if (preferenceController?.canSetCurrent("home")) {
                      preferenceController.setCurrent("home");
                    }
                  }}
                >
                  Set as my home
                </Button>
                <Button
                  tone="quiet"
                  ref={registerControl("set_default")}
                  data-testid={savedViewSetDefaultButtonTestId(
                    activeViewSchemaId,
                  )}
                  aria-disabled={
                    !preferenceController?.canSetCurrent("default")
                  }
                  style={panelActionStyle}
                  onClick={() => {
                    if (preferenceController?.canSetCurrent("default")) {
                      preferenceController.setCurrent("default");
                    }
                  }}
                >
                  Set as incident default
                </Button>
              </div>
            ) : null}
            {preferences ? (
              <>
                <p
                  data-testid={workbookPreferenceTestId(
                    "home",
                    "shortcut-outcome",
                  )}
                  style={panelLabelStyle}
                >
                  {preferenceOutcome("home", preferences.home)}
                </p>
                <p
                  data-testid={workbookPreferenceTestId(
                    "default",
                    "shortcut-outcome",
                  )}
                  style={panelLabelStyle}
                >
                  {preferenceOutcome("default", preferences.default)}
                </p>
              </>
            ) : (
              <p style={panelLabelStyle}>
                Workbook preference controls are unavailable.
              </p>
            )}
            {startupOpen && onInspectPreferences ? (
              <Button
                tone="quiet"
                ref={registerControl("preferences")}
                style={panelActionStyle}
                onClick={() => {
                  dispatch({
                    type: "close_panel",
                    surface: activeViewSchemaId,
                  });
                  onInspectPreferences(triggerRef.current);
                }}
              >
                Inspect and recover workbook preferences…
              </Button>
            ) : null}
          </section>
          {selectedSavedView === null ? null : (
            <section aria-label="Delete saved view" style={dangerSectionStyle}>
              <Button
                tone="danger"
                size="compact"
                ref={registerControl("delete")}
                data-testid={savedViewDeleteButtonTestId(
                  activeViewSchemaId,
                  selectedSavedView.saved_view_id,
                )}
                disabled={unavailable("delete") || !selectedSavedViewMutable}
                style={panelActionStyle}
                onClick={() => runAction({ kind: "delete" })}
              >
                Delete selected view
              </Button>
            </section>
          )}
        </div>
      ) : null}
    </div>
  );
}

const inputStyle = {
  boxSizing: "border-box" as const,
  display: "block",
  minWidth: 0,
  width: "100%",
  borderRadius: "var(--ct-component-text-input-rounded)",
  border: "var(--ct-component-text-input-border)",
  background: "var(--ct-component-text-input-backgroundColor)",
  padding: "var(--ct-component-text-input-padding)",
  font: "inherit",
  color: "var(--ct-component-text-input-textColor)",
};
const actionPanelFrameStyle = {
  position: "relative" as const,
  display: "inline-flex",
  flex: "0 0 auto",
};
const actionPanelStyle = {
  position: "absolute" as const,
  zIndex: 22,
  insetBlockStart: "calc(100% + var(--ct-spacing-xs))",
  insetInlineStart: 0,
  display: "grid",
  gap: "var(--ct-spacing-sm)",
  inlineSize: "min(var(--ct-layout-viewBarOverlayMaxInlineSize), 92vw)",
  maxBlockSize: "70dvh",
  overflowY: "auto" as const,
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-md)",
  background: "var(--ct-colors-surface-1)",
  boxShadow: "var(--ct-elevation-popover)",
  padding: "var(--ct-spacing-sm)",
};
const panelTitleStyle = {
  color: "var(--ct-colors-ink)",
  fontSize: "0.9rem",
  overflowWrap: "anywhere" as const,
};
const sectionStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
};
const dangerSectionStyle = {
  ...sectionStyle,
  borderBlockStart: "var(--ct-border-hairline)",
  paddingBlockStart: "var(--ct-spacing-xs)",
};
const panelLabelStyle = {
  margin: 0,
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  color: "var(--ct-colors-ink-muted)",
  fontSize: "0.82rem",
};
// Layout only: a panel command wraps and starts at the panel's edge.
const panelActionStyle = {
  whiteSpace: "normal" as const,
  justifyContent: "flex-start",
  textAlign: "start" as const,
};
