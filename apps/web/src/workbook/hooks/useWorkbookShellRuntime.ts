import { useMemo } from "react";
import type {
  ExtensionAvailabilityController,
  ExtensionAvailabilityTag,
  ExtensionWorkspaceIdentity,
} from "../../extensions/extensionAvailability";
import { sheetRefKey } from "../../shared/sheetRef";
import type { AttachWorkflow } from "../../shared/workflowAttachment";
import { useWorkbookColumnLayoutController } from "../layout/useWorkbookColumnLayoutController";
import { timelineViewSchemaId } from "../models/workbookSurfaceRegistry";
import type { WorkbookAuthorityReporter } from "../mutations/workbookMutationAuthority";
import type { SavedViewBinding } from "../savedviews/savedViewOperationModel";
import type { WorkbookSavedViewController } from "../savedviews/WorkbookSavedViewController";
import { useWorkbookStartupAdmission } from "../startup/useWorkbookStartupAdmission";
import type {
  WorkbookStartupAvailability,
  WorkbookStartupPort,
} from "../startup/WorkbookStartupPort";
import { useWorkbookQueryController } from "./useWorkbookQueryController";
import { useWorkbookSavedViewController } from "./useWorkbookSavedViewController";
import { useWorkbookStartupController } from "./useWorkbookStartupController";

type WorkbookShellMutableRef<T> = {
  current: T;
};

export function useWorkbookShellRuntime({
  incidentId,
  authority,
  surfaceSelectionVersionRef,
  extensionAvailability,
  onExtensionAvailabilityChange,
  savedViewOwner,
  attachWorkbookSavedViews,
  authorizationRecovery,
  apiBase,
  startupPort,
}: {
  readonly incidentId: string;
  /** Reports a denied startup read under the revision the read began in. */
  readonly authority?: WorkbookAuthorityReporter | undefined;
  readonly surfaceSelectionVersionRef: WorkbookShellMutableRef<number>;
  readonly extensionAvailability: ExtensionAvailabilityController;
  readonly onExtensionAvailabilityChange: () => void;
  readonly savedViewOwner: WorkbookSavedViewController;
  readonly attachWorkbookSavedViews: AttachWorkflow<SavedViewBinding>;
  readonly authorizationRecovery: SavedViewBinding["authorizationRecovery"];
  readonly apiBase?: string | undefined;
  readonly startupPort: WorkbookStartupPort;
}) {
  const startupController = useWorkbookStartupController({
    incidentId,
    surfaceSelectionVersionRef,
  });
  const { gridEntryFocusRequest, sheetReloadToken, startupSheetRef, surface } =
    startupController.snapshot;
  const { params } = startupController.refs;
  const {
    acknowledgeGridEntryFocus,
    applyStartupIdentity,
    applyWorkbookIdentity,
    cancelGridEntryFocus,
    selectExtensionWorkspace,
    selectWorkbookSurface,
  } = startupController.commands;
  const workbookQueries = useWorkbookQueryController({
    surface,
  });
  const { activeContract, activeQueryControls, queryStateForSurface } =
    workbookQueries.snapshot;
  const {
    applyQueryStateForSurface,
    currentQueryStateForSurface,
    setQueryStateForSurface,
  } = workbookQueries.commands;
  const workbookLayouts = useWorkbookColumnLayoutController({
    activeContract,
    contextKey: `${incidentId}:${surface}:${surfaceSelectionVersionRef.current}:${sheetRefKey(startupSheetRef)}`,
  });
  const { activeLayoutControls, activeLayoutState } = workbookLayouts.snapshot;
  const { applyLayoutStateForSurface, currentLayoutStateForSurface } =
    workbookLayouts.commands;

  const savedViewController = useWorkbookSavedViewController({
    activeContract,
    applyLayoutStateForSurface,
    applyQueryStateForSurface,
    applyWorkbookIdentity,
    currentLayoutStateForSurface,
    currentQueryStateForSurface,
    controller: savedViewOwner,
    attachWorkbook: attachWorkbookSavedViews,
    incidentId,
    selectionGeneration: surfaceSelectionVersionRef.current,
    authorizationRecovery,
    apiBase,
    startupSheetRef,
  });
  const { activeSavedViewModified, savedViewsResource } =
    savedViewController.snapshot;
  const { upsertSavedView } = savedViewController.commands;

  const startupSelectionPort = useMemo(
    () => ({
      applyStartupIdentity,
      readSelectionVersion: () => surfaceSelectionVersionRef.current,
      selectTimeline: () => selectWorkbookSurface(timelineViewSchemaId),
    }),
    [applyStartupIdentity, selectWorkbookSurface, surfaceSelectionVersionRef],
  );
  const startupSavedViewStatePort = useMemo(
    () => ({
      applyLayoutStateForSurface,
      applyQueryStateForSurface,
      upsertSavedView,
    }),
    [applyLayoutStateForSurface, applyQueryStateForSurface, upsertSavedView],
  );
  const startupAvailabilityPort = useMemo(
    () => ({
      acceptWorkbookStartup: (
        tag: ExtensionAvailabilityTag,
        availability: WorkbookStartupAvailability,
      ) =>
        extensionAvailability.acceptWorkbookStartupWorkspaces(
          tag,
          availability.workspaces,
        ),
      isRenderable: (identity: ExtensionWorkspaceIdentity) =>
        extensionAvailability.isRenderable(identity),
      reserve: () => extensionAvailability.reserve(),
      waitForDiscovery: (signal: AbortSignal) =>
        extensionAvailability.waitForDiscovery(signal),
    }),
    [extensionAvailability],
  );
  const startupAdmission = useWorkbookStartupAdmission({
    incidentId,
    urlParams: params,
    availabilityPort: startupAvailabilityPort,
    selectionPort: startupSelectionPort,
    savedViewStatePort: startupSavedViewStatePort,
    startupPort,
    authority,
    onAvailabilityChange: onExtensionAvailabilityChange,
  });

  return {
    savedViewOwner,
    commands: {
      applyQueryStateForSurface,
      currentQueryStateForSurface,
      applyLayoutStateForSurface,
      currentLayoutStateForSurface,
      applyWorkbookIdentity,
      acknowledgeGridEntryFocus,
      cancelGridEntryFocus,
      selectWorkbookSurface,
      selectExtensionWorkspace,
      setQueryStateForSurface,
    },
    snapshot: {
      activeContract,
      activeLayoutControls,
      activeLayoutState,
      activeQueryControls,
      queryStateForSurface,
      activeSavedViewModified,
      gridEntryFocusRequest,
      savedViewsResource,
      sheetReloadToken,
      startupSheetRef,
      startupPending: startupAdmission.pending,
      surface,
    },
  };
}
