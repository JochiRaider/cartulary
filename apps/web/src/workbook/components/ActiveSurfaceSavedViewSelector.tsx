import {
  savedViewModifiedTestId,
  savedViewStatusTestId,
} from "@cartulary/ui-contracts";
import {
  type Dispatch,
  type ReactNode,
  type RefObject,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import type { SheetRef } from "../../shared/sheetRef";
import {
  type SavedViewActionIntent,
  useActiveSurfaceSavedViewActions,
} from "../hooks/useActiveSurfaceSavedViewActions";
import type { WorkbookChromeMode } from "../layout/workbookResponsiveLayout";
import {
  type ActiveSurfaceSavedViewProjection,
  projectActiveSurfaceSavedViews,
  type SavedViewControlEvent,
  type SavedViewSurfaceControlState,
  type WorkbookSavedViewsResource,
} from "../models/workbookSavedViewControl";
import type { SavedViewResource } from "../models/workbookSavedViews";
import type { WorkbookNavigationActions } from "../navigation/WorkbookWorkbenchContext";
import type { WorkbookPreferenceController } from "../preferences/WorkbookPreferenceController";
import { savedViewOutcome } from "../savedviews/savedViewOperationModel";
import type { WorkbookSavedViewController } from "../savedviews/WorkbookSavedViewController";
import { visuallyHiddenStyle } from "../utils/workbookStyles";
import { SavedViewActionPanel } from "./SavedViewActionPanel";
import { SavedViewBrowser } from "./SavedViewBrowser";
import { workbookTypography } from "./workbookFormStyles";

export type ActiveSurfaceSavedViewSelectorProps = {
  readonly presets?: ReactNode;
  readonly activeViewSchemaId: string;
  readonly chromeMode: WorkbookChromeMode;
  readonly currentIncidentRole: string | null;
  readonly currentUserId: string | null;
  readonly isModified?: boolean | undefined;
  readonly savedViewsResource: WorkbookSavedViewsResource;
  readonly selectedSheetRef: SheetRef;
  readonly controller: WorkbookSavedViewController;
  readonly navigation: WorkbookNavigationActions;
  readonly preferenceController?: WorkbookPreferenceController | undefined;
  readonly onInspectPreferences?:
    | ((target?: HTMLElement | null) => void)
    | undefined;
};

export function ActiveSurfaceSavedViewSelector({
  activeViewSchemaId,
  presets,
  chromeMode,
  controller,
  currentIncidentRole,
  currentUserId,
  isModified = false,
  savedViewsResource,
  selectedSheetRef,
  navigation,
  preferenceController,
  onInspectPreferences,
}: ActiveSurfaceSavedViewSelectorProps) {
  const projection = useMemo(
    () =>
      projectActiveSurfaceSavedViews(
        savedViewsResource,
        activeViewSchemaId,
        selectedSheetRef,
      ),
    [activeViewSchemaId, savedViewsResource, selectedSheetRef],
  );
  const operationState = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const selected = projection.selectedSavedView;
  const subject = {
    viewSchemaId: activeViewSchemaId,
    savedViewId:
      selectedSheetRef.kind === "saved_view" ? selectedSheetRef.id : null,
    savedViewVersion: selected?.saved_view_version ?? null,
  };
  const selectionKey = `${activeViewSchemaId}:${subject.savedViewId ?? "base"}`;
  const [openSelection, setOpenSelection] = useState<string | null>(null);
  useEffect(
    () =>
      setOpenSelection((current) =>
        current === selectionKey ? current : null,
      ),
    [selectionKey],
  );
  const [notice, setNotice] = useState<string | null>(null);
  const draft = controller.draftFor(subject);
  const operation = operationState.operation;
  const message =
    operationState.notice ?? notice ?? savedViewOutcome(operation);
  const control: SavedViewSurfaceControlState = {
    selectionKey,
    displayName: draft.displayName,
    scope: draft.scope,
    panelOpen: openSelection === selectionKey,
    busy: operationState.transportPending || operation.kind === "pending",
    feedback: message
      ? {
          kind: ["conflict", "uncertain", "rejected"].includes(operation.kind)
            ? "error"
            : operation.kind === "confirmed"
              ? "success"
              : "notice",
          message,
        }
      : null,
  };
  const dispatch = (event: SavedViewControlEvent) => {
    if (event.surface !== activeViewSchemaId) return;
    switch (event.type) {
      case "toggle_panel":
        setOpenSelection(control.panelOpen ? null : selectionKey);
        break;
      case "close_panel":
        setOpenSelection(null);
        break;
      case "change_name":
        controller.changeDraft(subject, { displayName: event.displayName });
        break;
      case "change_scope":
        controller.changeDraft(subject, { scope: event.scope });
        break;
      case "publish_notice":
        setNotice(event.message);
        break;
      case "clear_feedback":
        setNotice(null);
        break;
    }
  };
  const selectorRef = useRef<HTMLButtonElement>(null);
  const { runAction } = useActiveSurfaceSavedViewActions(controller, subject);

  return (
    <SavedViewControlPresentation
      presets={presets}
      activeViewSchemaId={activeViewSchemaId}
      chromeMode={chromeMode}
      control={control}
      controller={controller}
      currentIncidentRole={currentIncidentRole}
      currentUserId={currentUserId}
      dispatch={dispatch}
      isModified={isModified}
      navigation={navigation}
      projection={projection}
      runAction={runAction}
      preferenceController={preferenceController}
      onInspectPreferences={onInspectPreferences}
      selectorRef={selectorRef}
    />
  );
}

function SavedViewControlPresentation({
  presets,
  activeViewSchemaId,
  chromeMode,
  control,
  controller,
  currentIncidentRole,
  currentUserId,
  dispatch,
  isModified,
  navigation,
  projection,
  runAction,
  preferenceController,
  onInspectPreferences,
  selectorRef,
}: {
  readonly presets?: ReactNode;
  readonly activeViewSchemaId: string;
  readonly chromeMode: WorkbookChromeMode;
  readonly control: SavedViewSurfaceControlState;
  readonly controller: WorkbookSavedViewController;
  readonly currentIncidentRole: string | null;
  readonly currentUserId: string | null;
  readonly dispatch: Dispatch<SavedViewControlEvent>;
  readonly isModified: boolean;
  readonly navigation: WorkbookNavigationActions;
  readonly projection: ActiveSurfaceSavedViewProjection;
  readonly runAction: (intent: SavedViewActionIntent) => void;
  readonly preferenceController?: WorkbookPreferenceController | undefined;
  readonly onInspectPreferences?:
    | ((target?: HTMLElement | null) => void)
    | undefined;
  readonly selectorRef: RefObject<HTMLButtonElement | null>;
}) {
  const condensedControls = chromeMode !== "base";
  const compactControls =
    chromeMode === "compact_desktop" ||
    chromeMode === "below_supported_minimum";
  return (
    <div
      style={{
        ...savedViewControlGroupStyle,
        ...(condensedControls ? condensedSavedViewControlGroupStyle : null),
        ...(compactControls ? compactSavedViewControlGroupStyle : null),
      }}
    >
      <SavedViewSelectionField
        presets={presets}
        controller={controller}
        activeViewSchemaId={activeViewSchemaId}
        condensedControls={condensedControls}
        dispatch={dispatch}
        navigation={navigation}
        projection={projection}
        selectorRef={selectorRef}
      />
      <SavedViewModifiedBadge
        activeViewSchemaId={activeViewSchemaId}
        condensed={condensedControls}
        isModified={isModified}
        selectedSavedView={projection.selectedSavedView}
      />
      <SavedViewActionPanel
        controller={controller}
        activeViewSchemaId={activeViewSchemaId}
        control={control}
        currentIncidentRole={currentIncidentRole}
        currentUserId={currentUserId}
        dispatch={dispatch}
        fallbackFocusRef={selectorRef}
        isModified={isModified}
        resourceKind={projection.resourceKind}
        runAction={runAction}
        preferenceController={preferenceController}
        onInspectPreferences={onInspectPreferences}
        selectedSavedView={projection.selectedSavedView}
      />
      <SavedViewStatus
        activeViewSchemaId={activeViewSchemaId}
        compact={condensedControls || projection.selectedSavedView !== null}
        control={control}
        resourceMessage={projection.resourceMessage}
      />
    </div>
  );
}

function SavedViewSelectionField({
  presets,
  activeViewSchemaId,
  condensedControls,
  navigation,
  projection,
  selectorRef,
  controller,
}: {
  readonly presets?: ReactNode;
  readonly activeViewSchemaId: string;
  readonly condensedControls: boolean;
  readonly dispatch: Dispatch<SavedViewControlEvent>;
  readonly navigation: WorkbookNavigationActions;
  readonly projection: ActiveSurfaceSavedViewProjection;
  readonly selectorRef: RefObject<HTMLButtonElement | null>;
  readonly controller: WorkbookSavedViewController;
}) {
  return (
    <div style={savedViewSelectorFrameStyle}>
      <SavedViewBrowser
        presets={presets}
        controller={controller}
        schema={activeViewSchemaId}
        projection={projection}
        showIcon={!condensedControls}
        triggerRef={selectorRef}
        triggerStyle={savedViewSelectStyle}
        navigation={navigation}
      />
    </div>
  );
}

function SavedViewModifiedBadge({
  activeViewSchemaId,
  condensed,
  isModified,
  selectedSavedView,
}: {
  readonly activeViewSchemaId: string;
  readonly condensed: boolean;
  readonly isModified: boolean;
  readonly selectedSavedView: SavedViewResource | null;
}) {
  if (selectedSavedView === null || !isModified) return null;
  return (
    <span
      data-testid={savedViewModifiedTestId(activeViewSchemaId)}
      style={{
        ...modifiedBadgeStyle,
        ...(condensed ? visuallyHiddenStyle : null),
      }}
      title="Saved view modified"
    >
      Modified
    </span>
  );
}

function SavedViewStatus({
  activeViewSchemaId,
  compact,
  control,
  resourceMessage,
}: {
  readonly activeViewSchemaId: string;
  readonly compact: boolean;
  readonly control: SavedViewSurfaceControlState;
  readonly resourceMessage: string | null;
}) {
  const status = control.feedback?.message ?? resourceMessage ?? "";
  return (
    <span
      aria-live={control.feedback?.kind === "error" ? "assertive" : "polite"}
      data-feedback-kind={control.feedback?.kind}
      data-testid={savedViewStatusTestId(activeViewSchemaId)}
      style={{
        ...savedViewStatusStyle,
        ...(compact || status === "" ? visuallyHiddenStyle : null),
      }}
      title={status || undefined}
    >
      {status}
    </span>
  );
}

// The group is one row of tracks, and the tracks say what gives way when the
// View bar is short of room. The selector's track is the only flexible one:
// it takes what the other parts leave, so the view's name is cut first, down
// to the room the selector keeps for it, and then the selector's scope
// label. The Modified mark and a status message take their own width while
// the group has it and are cut after that. The actions control is never
// cut. The group's least size is therefore the selector's own least size
// and the actions control, whatever the view is named and whatever state it
// is in, and the bar lets the group give way down to it and no further.
const savedViewControlGroupStyle = {
  display: "grid",
  gridAutoFlow: "column",
  gridTemplateColumns: "minmax(min-content, 1fr)",
  gridAutoColumns: "auto",
  alignItems: "center",
  gap: "0.4rem",
  flex: "1 1 auto",
  inlineSize: "100%",
  overflow: "visible",
};

const condensedSavedViewControlGroupStyle = {
  flex: "1 1 auto",
  inlineSize: "100%",
  maxInlineSize: "100%",
};

// The selector fills the group's flexible track.
const savedViewSelectorFrameStyle = {
  display: "flex",
  alignItems: "center",
};

const compactSavedViewControlGroupStyle = { gap: "0.15rem" };

// Layout only: the selected view's name is set as the surface title.
const savedViewSelectStyle = {
  ...workbookTypography("surface-title"),
  inlineSize: "100%",
  minInlineSize: 0,
};
// Subordinate metadata (Design §7.1): whole while the group has room for it,
// cut once the name is at its floor. Its tooltip keeps the full statement.
const modifiedBadgeStyle = {
  ...workbookTypography("metadata"),
  color: "var(--ct-colors-ink-subtle)",
  minInlineSize: 0,
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};

// A message shares the group's allocation with the selector. With nothing to
// say the live region leaves the layout, so it takes no gap and the actions
// control stays at the group's end.
const savedViewStatusStyle = {
  color: "var(--ct-colors-ink-muted)",
  fontSize: "0.78rem",
  minInlineSize: 0,
  maxWidth: "12rem",
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};
