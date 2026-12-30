import { workbookShellReadyTestId } from "@cartulary/ui-contracts";
import {
  type ReactNode,
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import {
  IncidentCollaborationSession,
  useIncidentCollaborationSession,
} from "../collaboration/IncidentCollaborationSession";
import type { ExtensionDiscoveryProfile } from "../extensions/extensionAvailability";
import {
  extensionWorkspaceEntries,
  extensionWorkspaceEntry,
  importProfileId,
  importRouteFamily,
  networkAnalysisSheetRef,
  reportingIncidentReleasesRoute,
  reportingProfileId,
  reportingReleasesRoute,
  reportingSnapshotsRoute,
} from "../extensions/extensionWorkspaceIdentities";
import { CommittedSourceContext } from "../imports/CommittedSourceContext";
import type { WorkbookImportController } from "../imports/WorkbookImportController";
import type { WorkbookImportSurfaceBinding } from "../imports/workbookImportBinding";
import { ImportClient } from "../services/importClient";
import type { IncidentResource } from "../shared/incidentResource";
import { useWorkflowAttachment } from "../shared/useWorkflowAttachment";
import { WorkbookRecoveryBoundary } from "../shared/WorkbookRecoveryBoundary";
import { WorkbookRecoveryNavigation } from "../shared/workbookRecoveryNavigation";
import type {
  AuthorizationRecoveryPort,
  WorkbookAccountApplicationMenuProps,
  WorkbookAccountModel,
  WorkbookIncidentControlsRendererProps,
} from "../shared/workbookShellContracts";
import type { AttachWorkflow } from "../shared/workflowAttachment";
import { createWorkbookRecordReferenceReader } from "./adapters/createWorkbookRecordReferenceReader";
import {
  WorkbookCommandsControl,
  WorkbookCommandsProvider,
} from "./commands/WorkbookCommands";
import { WorkbookActiveSurfaceFrame } from "./components/WorkbookActiveSurfaceFrame";
import { WorkbookActiveSurfacePresentation } from "./components/WorkbookActiveSurfacePresentation";
import { WorkbookBatchRecovery } from "./components/WorkbookBatchRecovery";
import { WorkbookIncidentAccessNotice } from "./components/WorkbookIncidentAccessNotice";
import { WorkbookIncidentControlsPresentation } from "./components/WorkbookIncidentControlsPresentation";
import {
  WorkbookRecoveryEntry,
  WorkbookRecoveryPanel,
} from "./components/WorkbookRecoveryPanel";
import { WorkbookReferenceContext } from "./components/WorkbookReferenceControl";
import { WorkbookSaveAnnouncements } from "./components/WorkbookSaveAnnouncements";
import { workbookShellId } from "./components/WorkbookShellSlots";
import { WorkbookShellTopBar } from "./components/WorkbookShellTopBar";
import { workbookShellViewBarWorkingSet } from "./components/WorkbookShellViewBarControls";
import { WorkbookExtensionStatusStrip } from "./components/WorkbookStatusStrip";
import { WorkbookSurfaceRefreshNotice } from "./components/WorkbookSurfaceRefreshNotice";
import { attachWorkbookMutationPresentation } from "./composition/attachWorkbookMutationPresentation";
import { createWorkbookMutationInfrastructure } from "./composition/createWorkbookMutationInfrastructure";
import { WorkbookMutationRuntimeBoundary } from "./composition/WorkbookMutationRuntimeBoundary";
import { AssessmentAppendRecovery } from "./features/assessments/AssessmentAppendRecovery";
import { ContextualCreateContext } from "./features/coordination/ContextualCreateContext";
import { ContextualCreateRecovery } from "./features/coordination/ContextualCreateRecovery";
import { CoordinationCreateContext } from "./features/coordination/CoordinationCreateContext";
import { CoordinationCreateRecovery } from "./features/coordination/CoordinationCreateRecovery";
import { DecisionSupersessionContext } from "./features/coordination/DecisionSupersessionContext";
import { WorkbookDecisionSupersessionRecovery } from "./features/coordination/WorkbookDecisionSupersessionRecovery";
import { WorkbookEntityMergeRecovery } from "./features/entities/WorkbookEntityMergeRecovery";
import { AnchoredEvidenceContext } from "./features/evidence/AnchoredEvidenceContext";
import { AnchoredEvidenceRecovery } from "./features/evidence/AnchoredEvidenceRecovery";
import {
  EvidenceAttachmentContext,
  TimelineFileContext,
} from "./features/evidence/EvidenceAttachmentContext";
import { IndicatorCreateContext } from "./features/indicators/IndicatorCreateContext";
import { IndicatorLifecycleContext } from "./features/indicators/IndicatorLifecycleContext";
import { ObservationContext } from "./features/indicators/ObservationContext";
import { WorkbookIndicatorCreateRecovery } from "./features/indicators/WorkbookIndicatorCreateRecovery";
import { WorkbookIndicatorLifecycleRecovery } from "./features/indicators/WorkbookIndicatorLifecycleRecovery";
import { WorkbookObservationRecovery } from "./features/indicators/WorkbookObservationRecovery";
import type { NetworkFlowImportSurfaceBinding } from "./features/NetworkFlowOperations";
import {
  type NetworkFlowImportController,
  NetworkFlowImportSurface,
  NetworkFlowIndicatorLinkSurface,
  NetworkFlowTableSurface,
  networkAnalysisSeedTargets,
  useNetworkFlowIndicatorLinkOwner,
  useNetworkFlowSavedGraphOwner,
  useNetworkFlowTableOwner,
} from "./features/NetworkFlowOperations";
import { NoteAssociationRecovery } from "./features/notes/NoteAssociationRecovery";
import { NoteCreateContext } from "./features/notes/NoteCreateContext";
import { NoteCreateRecovery } from "./features/notes/NoteCreateRecovery";
import { PartyLinkRecovery } from "./features/parties/PartyLinkRecovery";
import { WorkbookHistoryContext } from "./history/WorkbookHistoryContext";
import { WorkbookHistoryRecovery } from "./history/WorkbookHistoryRecovery";
import { useIncidentControlsDrawer } from "./hooks/useIncidentControlsDrawer";
import { useNetworkFlowImportBinding } from "./hooks/useNetworkFlowImportBinding";
import { useWorkbookAuthorizationState } from "./hooks/useWorkbookAuthorizationState";
import { WorkbookCandidateAuthorityContext } from "./hooks/useWorkbookCandidateDiscovery";
import { useWorkbookCollaborationLifecycle } from "./hooks/useWorkbookCollaborationLifecycle";
import {
  useWorkbookExtensionAvailability,
  useWorkbookExtensionFallback,
} from "./hooks/useWorkbookExtensionAvailability";
import { useWorkbookImportBinding } from "./hooks/useWorkbookImportBinding";
import { useWorkbookIncidentIdentity } from "./hooks/useWorkbookIncidentIdentity";
import { useWorkbookProjectionRefreshController } from "./hooks/useWorkbookProjectionRefreshController";
import { useWorkbookRecoveryFocus } from "./hooks/useWorkbookRecoveryFocus";
import {
  useWorkbookReferenceReader,
  useWorkbookShellInfrastructure,
} from "./hooks/useWorkbookShellInfrastructure";
import { useWorkbookSurfaceQueries } from "./hooks/useWorkbookSurfaceQueries";
import {
  eligibleRecordContextEntries,
  WorkbookRecordContextEntriesContext,
} from "./inspector/WorkbookRecordContextEntries";
import {
  WorkbookRecordReferenceContext,
  WorkbookRecordReferenceExpansion,
} from "./inspector/WorkbookRecordReferenceContext";
import { useWorkbookLayoutFacade } from "./layout/useWorkbookLayoutFacade";
import { WorkbookAuxiliaryDockProvider } from "./layout/WorkbookAuxiliaryDock";
import { WorkbookExtensionWorkArea } from "./layout/WorkbookSurfaceLayout";
import type { AccountDensityMode } from "./layout/workbookDensity";
import {
  panelStyle,
  shellContentRegionStyle,
} from "./layout/workbookShellStyles";
import { workbookGridInteractionMode } from "./models/workbookGridState";
import type { WorkbookIncidentIdentity } from "./models/workbookIncidentIdentity";
import {
  extensionWorkspaceTabTestId,
  workbookAccountPresentation,
  workbookActiveSystemSurfaceTitle,
} from "./models/workbookShellPresentation";
import { timelineViewSchemaId } from "./models/workbookSurfaceRegistry";
import { workspaceDenialReport } from "./mutations/workbookMutationAuthority";
import { useWorkbookWorkbench } from "./navigation/useWorkbookWorkbench";
import { WorkbookWorkbenchContext } from "./navigation/WorkbookWorkbenchContext";
import {
  WorkbookReturnControl,
  WorkbookWorkControls,
} from "./navigation/WorkbookWorkPanel";
import type { WorkbookPreferenceController } from "./preferences/WorkbookPreferenceController";
import {
  useWorkbookPreferencesSnapshot,
  WorkbookPreferenceAnnouncements,
} from "./preferences/WorkbookPreferencesPanel";
import type { PreferenceWorkbookBinding } from "./preferences/workbookPreferenceModel";
import {
  useWorkbookBrowsingRegistry,
  WorkbookQueryBrowsingProvider,
} from "./query/WorkbookQueryBrowsingContext";
import type { WorkbookMutationRuntime } from "./runtime/WorkbookMutationRuntime";
import type { WorkbookMutationRuntimeRegistry } from "./runtime/WorkbookMutationRuntimeRegistry";
import type { SavedViewBinding } from "./savedviews/savedViewOperationModel";
import type { WorkbookSavedViewController } from "./savedviews/WorkbookSavedViewController";
import type { WorkbookSurfacesFacadeProps } from "./surfaces/WorkbookSurfacesFacade";
import { TimelineCaptureRecovery } from "./timeline/actions/TimelineCaptureRecovery";
import { TimelineMentionRecovery } from "./timeline/actions/TimelineMentionRecovery";

type WorkbookShellProps = {
  sessionIdentity: string | null;
  networkFlowImportController: NetworkFlowImportController;
  attachNetworkFlowImport: AttachWorkflow<NetworkFlowImportSurfaceBinding>;
  importController: WorkbookImportController;
  attachWorkbookImport: AttachWorkflow<WorkbookImportSurfaceBinding>;
  savedViewController: WorkbookSavedViewController;
  attachWorkbookSavedViews: AttachWorkflow<SavedViewBinding>;
  preferenceController?: WorkbookPreferenceController | undefined;
  attachWorkbookPreferences?:
    | AttachWorkflow<PreferenceWorkbookBinding>
    | undefined;
  onIncidentControlsSectionChange?:
    | ((
        section: WorkbookIncidentControlsRendererProps["activeSection"] | null,
      ) => void)
    | undefined;
  authorizationRecovery: AuthorizationRecoveryPort;
  incidentId: string;
  apiBase?: string | undefined;
  account?: WorkbookAccountModel | undefined;
  accountDensityMode?: AccountDensityMode | undefined;
  accountApplicationMenu?:
    | ((props: WorkbookAccountApplicationMenuProps) => ReactNode)
    | undefined;
  currentUserLabel?: string | undefined;
  initialIncidentIdentity?: WorkbookIncidentIdentity | undefined;
  acceptedIncidentResource?: IncidentResource | null | undefined;
  onIncidentResourceObserved?:
    | ((resource: IncidentResource) => void)
    | undefined;
  extensionProfiles?: readonly ExtensionDiscoveryProfile[] | null | undefined;
  onSessionLost?: (() => void) | undefined;
  onIncidentAccessLost?: (() => void) | undefined;
  renderIncidentControls?:
    | ((props: WorkbookIncidentControlsRendererProps) => ReactNode)
    | undefined;
  mutationRuntimeRegistry: WorkbookMutationRuntimeRegistry;
};

type WorkbookShellContentProps = WorkbookShellProps & {
  mutationRuntime: WorkbookMutationRuntime;
};

const noExtensionProfiles: readonly ExtensionDiscoveryProfile[] = [];

function WorkbookShellContent({
  sessionIdentity,
  networkFlowImportController,
  attachNetworkFlowImport,
  importController,
  attachWorkbookImport,
  savedViewController,
  attachWorkbookSavedViews,
  preferenceController,
  attachWorkbookPreferences,
  onIncidentControlsSectionChange,
  incidentId,
  apiBase,
  account,
  accountDensityMode,
  accountApplicationMenu,
  currentUserLabel,
  initialIncidentIdentity,
  acceptedIncidentResource,
  onIncidentResourceObserved,
  extensionProfiles = noExtensionProfiles,
  onIncidentAccessLost,
  onSessionLost,
  renderIncidentControls,
  mutationRuntime,
}: WorkbookShellContentProps) {
  const collaborationSession = useIncidentCollaborationSession();
  const extensionLifecycle = useWorkbookExtensionAvailability({
    clientInstanceId: collaborationSession.clientInstanceId,
    incidentId,
    profiles: extensionProfiles,
  });
  const authorization = useWorkbookAuthorizationState({
    onSessionLost,
    accountUserId: account?.user_id,
    authority: mutationRuntime.incidentAuthority,
    onIncidentAccessLost,
  });
  const infrastructure = useWorkbookShellInfrastructure({
    acceptedAuthority: authorization.acceptedAuthority,
    sessionIdentity,
    savedViewOwner: savedViewController,
    attachWorkbookSavedViews,
    authorizationRecovery: mutationRuntime.authorizationRecovery,
    apiBase,
    extensionAvailability: extensionLifecycle.controller,
    incidentId,
    mutationRuntime,
    onExtensionAvailabilityChange: extensionLifecycle.publishChange,
    authority: mutationRuntime.ownerAuthority,
  });
  const { commands, snapshot } = infrastructure.workbookRuntime;
  const [recordReferenceExpansion] = useState(
    () => new WorkbookRecordReferenceExpansion(),
  );
  const recordReferences = useMemo(
    () => ({
      reader: createWorkbookRecordReferenceReader({ apiBase }),
      changes: infrastructure.mutationRuntime.recordReferences,
      expansion: recordReferenceExpansion,
    }),
    [apiBase, infrastructure.mutationRuntime, recordReferenceExpansion],
  );
  const referenceReader = useWorkbookReferenceReader(
    authorization.authorizationGeneration,
    infrastructure.viewQuery,
    apiBase,
    incidentId,
  );
  const { incidentIdentity, incidentIdentityError, acceptIncidentResource } =
    useWorkbookIncidentIdentity({
      collaborationSession,
      incidentPort: infrastructure.incidentPort,
      incidentId,
      initialIncidentIdentity,
      acceptedIncidentResource,
      onIncidentResourceObserved,
      authority: mutationRuntime.ownerAuthority,
    });
  // The runtime composes accepted authority from its incident observation and
  // these application facts.
  useLayoutEffect(() => {
    infrastructure.mutationRuntime.setSessionIdentity(sessionIdentity);
  }, [infrastructure.mutationRuntime, sessionIdentity]);
  useLayoutEffect(() => {
    infrastructure.mutationRuntime.setIncidentClosed(
      incidentIdentity?.status !== "active",
    );
  }, [infrastructure.mutationRuntime, incidentIdentity?.status]);
  // Workflows handed this render's role dispatch where the shell cannot see,
  // so their denials report under the revision that role was attached in
  // (REQ-03-100).
  const reportAttachedDenial = workspaceDenialReport(
    mutationRuntime.ownerAuthority,
  );
  // Extension workspaces and workflows conceal through the incident's
  // suspension; their availability is the deployment's and stays (D-12).
  const authoritySuspended = useSyncExternalStore(
    mutationRuntime.subscribe,
    () => mutationRuntime.isAuthoritySuspended(),
  );
  const networkFlowSavedGraphController = useNetworkFlowSavedGraphOwner({
    availability: extensionLifecycle.controller,
    apiBase,
    incidentId,
    actorId: authorization.currentUserId,
    sessionIdentity,
    role: authorization.currentIncidentRole,
    open: incidentIdentity?.status === "active",
    suspended: authoritySuspended,
  });
  const networkFlowIndicatorLinkController = useNetworkFlowIndicatorLinkOwner({
    availability: extensionLifecycle.controller,
    apiBase,
    incidentId,
    actorId: authorization.currentUserId,
    sessionIdentity,
    role: authorization.currentIncidentRole,
    open: incidentIdentity?.status === "active",
    suspended: authoritySuspended,
  });
  const networkFlowTableController = useNetworkFlowTableOwner({
    availability: extensionLifecycle.controller,
    apiBase,
    incidentId,
    actorId: authorization.currentUserId,
    sessionIdentity,
    role: authorization.currentIncidentRole,
    open: incidentIdentity?.status === "active",
    suspended: authoritySuspended,
    onMutationAdmitted: networkFlowIndicatorLinkController.onMutationAdmitted,
    onLocalChange: (change) => {
      if (
        change.resourceKind === "*" &&
        change.reasonCode === "authorization_lost"
      )
        reportAttachedDenial();
      void networkFlowSavedGraphController.onResourceChange(change);
      networkFlowIndicatorLinkController.onResourceChange(change);
    },
  });
  const incidentRead = useRef<AbortController | null>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: An incident replacement must abort the previous incident's resource read.
  useLayoutEffect(() => () => incidentRead.current?.abort(), [incidentId]);
  const recoverImportIncident = useCallback(async () => {
    incidentRead.current?.abort();
    const stop = new AbortController();
    incidentRead.current = stop;
    const result = await infrastructure.incidentPort.getIdentity({
      signal: stop.signal,
    });
    if (!stop.signal.aborted && result.kind === "accepted") {
      acceptIncidentResource(result.value);
      if (result.value.resource)
        onIncidentResourceObserved?.(result.value.resource);
    }
  }, [
    infrastructure.incidentPort,
    acceptIncidentResource,
    onIncidentResourceObserved,
  ]);
  const queries = useWorkbookSurfaceQueries({
    ordinaryCreateOwner: infrastructure.mutationRuntime.ordinaryCreate,
    explicitPatchOwner: infrastructure.mutationRuntime.explicitPatches,
    decisionOwner: infrastructure.mutationRuntime.decisionSupersession,
    indicatorOwner: infrastructure.mutationRuntime.indicatorRecords,
    assessmentOwner: infrastructure.mutationRuntime.assessmentAuthoring,
    activeContract: snapshot.activeContract,
    queryStateForSurface: snapshot.queryStateForSurface,
    setQueryStateForSurface: commands.setQueryStateForSurface,
    authority: mutationRuntime.ownerAuthority,
    sheetRef: snapshot.startupSheetRef,
    surface: snapshot.surface,
    viewQuery: infrastructure.viewQuery,
  });
  useLayoutEffect(() => {
    const history = infrastructure.mutationRuntime.history;
    const surfaces = queries.facadeQueries;
    for (const row of [...surfaces.generic.rows, ...surfaces.assessment.rows])
      if (history.latestVersion(row.record_id) !== null)
        history.acceptVersion(row.record_id, row.row_version);
    for (const row of [
      ...surfaces.entities.hosts.rows,
      ...surfaces.entities.identities.rows,
    ]) {
      if (history.latestVersion(row.recordId) !== null)
        history.acceptVersion(row.recordId, row.rowVersion);
      const merge = infrastructure.mutationRuntime.entityMerge;
      if (merge.latestVersion(row.recordId) !== null)
        merge.acceptVersion(row.recordId, row.rowVersion);
    }
  }, [infrastructure.mutationRuntime, queries.facadeQueries]);
  useLayoutEffect(
    () =>
      attachWorkbookMutationPresentation({
        runtime: infrastructure.mutationRuntime,
        apiBase,
        actorId: authorization.currentUserId,
        sessionIdentity,
        surface: snapshot.surface,
        extensionWorkspace:
          snapshot.startupSheetRef.kind === "extension_workspace",
        refresh: {
          entities: queries.refreshProjection.entities,
          assessment: queries.refreshProjection.assessment,
          generic: queries.refreshProjection.generic,
        },
      }),
    [
      infrastructure.mutationRuntime,
      apiBase,
      authorization.currentUserId,
      sessionIdentity,
      snapshot.surface,
      snapshot.startupSheetRef.kind,
      queries.refreshProjection.entities,
      queries.refreshProjection.assessment,
      queries.refreshProjection.generic,
    ],
  );
  const collaboration = useWorkbookCollaborationLifecycle({
    activeSurfacePort: queries.activeSurfacePort,
    cancelGridEntryFocus: commands.cancelGridEntryFocus,
    collaborationSession,
    extensionInvalidation: extensionLifecycle.invalidate,
    incidentId,
    mutationRuntime: infrastructure.mutationRuntime,
    queryInvalidation: queries.invalidateAll,
    sheetRef: snapshot.startupSheetRef,
    sheetReloadToken: snapshot.sheetReloadToken,
    surface: snapshot.surface,
  });
  useEffect(() => {
    if (!incidentIdentity) return;
    if (incidentIdentity?.status === "closed")
      infrastructure.mutationRuntime.invalidate({ kind: "incident_closed" });
    else if (incidentIdentity?.status === "active")
      infrastructure.mutationRuntime.observeIncidentReopened();
  }, [incidentIdentity, infrastructure.mutationRuntime]);
  const interactionMode = workbookGridInteractionMode(
    incidentIdentity?.status,
    authorization.currentIncidentRole,
  );
  const workbookLayout = useWorkbookLayoutFacade({
    accountDensityMode,
    columnCommands: {
      onColumnHiddenChange: snapshot.activeLayoutControls.onColumnHiddenChange,
      onColumnMove: snapshot.activeLayoutControls.onColumnMove,
      onColumnReorder: snapshot.activeLayoutControls.onColumnReorder,
      onColumnSizingIntent: snapshot.activeLayoutControls.onColumnSizingIntent,
      bindColumnSizing: snapshot.activeLayoutControls.bindColumnSizing,
      sizing: snapshot.activeLayoutControls.sizing,
      freezing: snapshot.activeLayoutControls.freezing,
      onResetColumns: snapshot.activeLayoutControls.onResetColumns,
    },
    columnState: snapshot.activeLayoutState,
    incidentClosed: incidentIdentity?.status === "closed",
    interactionMode,
    viewSchemaId: snapshot.surface,
  });
  useWorkbookProjectionRefreshController({
    loadAssessmentSurface: queries.refreshProjection.assessment,
    loadEntities: queries.refreshProjection.entities,
    loadGenericSurface: queries.refreshProjection.generic,
    refreshAuthorization: authorization.refreshAuthorization,
    sheetReloadToken: snapshot.sheetReloadToken,
  });

  const networkAnalysisRef = useMemo(networkAnalysisSheetRef, []);
  const extensionWorkspaceActive =
    snapshot.startupSheetRef.kind === "extension_workspace";
  const activeExtensionWorkspace = extensionWorkspaceEntry(
    snapshot.startupSheetRef,
  );
  const availableExtensionWorkspaces = extensionWorkspaceEntries.filter(
    (entry) =>
      (incidentIdentity?.status !== "closed" || entry.openOnClosedIncident) &&
      extensionLifecycle.controller.isRenderable({
        extensionProfileId: entry.sheetRef.extension_profile_id,
        workspaceKey: entry.sheetRef.workspace_key,
      }),
  );
  const activeExtensionWorkspaceAvailable =
    activeExtensionWorkspace !== null &&
    availableExtensionWorkspaces.includes(activeExtensionWorkspace);
  const preferenceState = useWorkbookPreferencesSnapshot(preferenceController);
  const inspectedHome = preferenceState?.inspectionActive
    ? preferenceState.home.resource?.home_sheet_ref
    : null;
  const inspectedDefault = preferenceState?.inspectionActive
    ? preferenceState.default.resource?.default_sheet_ref
    : null;
  const homeId = inspectedHome?.kind === "saved_view" ? inspectedHome.id : null;
  const defaultId =
    inspectedDefault?.kind === "saved_view" ? inspectedDefault.id : null;
  useLayoutEffect(() => {
    savedViewController.observePreference("home", homeId);
    savedViewController.observePreference("default", defaultId);
    return () => {
      savedViewController.observePreference("home", null);
      savedViewController.observePreference("default", null);
    };
  }, [savedViewController, homeId, defaultId]);
  const selected = snapshot.startupSheetRef;
  const saved = snapshot.savedViewsResource.selectedSavedView;
  useWorkflowAttachment(attachWorkbookPreferences, {
    incidentId,
    actorId: authorization.currentUserId,
    apiBase,
    authorizationRecovery: mutationRuntime.authorizationRecovery,
    surface: {
      savedViewLabels: [
        ...savedViewController.getSnapshot().observations.values(),
      ].flatMap((observation) =>
        observation.resource
          ? [
              {
                id: observation.resource.saved_view_id,
                label: observation.resource.display_name,
              },
            ]
          : [],
      ),
      sheetRef: selected,
      label: activeExtensionWorkspace?.label ?? saved?.display_name ?? null,
      available:
        !snapshot.startupPending &&
        authorization.currentUserId !== null &&
        authorization.currentIncidentRole !== null &&
        authorization.currentIncidentRole !== "" &&
        (selected.kind === "extension_workspace"
          ? activeExtensionWorkspaceAvailable
          : selected.kind !== "saved_view" ||
            (saved !== null && saved !== undefined)),
    },
  });
  const selectTimelineFallback = useCallback(() => {
    commands.selectWorkbookSurface(timelineViewSchemaId);
  }, [commands.selectWorkbookSurface]);
  useWorkbookExtensionFallback({
    active: extensionWorkspaceActive && !snapshot.startupPending,
    available: activeExtensionWorkspaceAvailable,
    onFallback: selectTimelineFallback,
  });

  const browsingRegistry = useWorkbookBrowsingRegistry();
  const navigationReadable =
    useSyncExternalStore(
      mutationRuntime.subscribe,
      () => mutationRuntime.recordReadScope !== null,
    ) &&
    !!authorization.currentIncidentRole &&
    sessionIdentity !== null;
  const workbench = useWorkbookWorkbench({
    session: mutationRuntime.sessionNavigation,
    admitsPage: (page) =>
      page.rows.every(
        (row) =>
          row.row_version >=
          Math.max(
            mutationRuntime.history.latestVersion(row.record_id) ?? 0,
            mutationRuntime.ordinaryCreate.latestVersion(row.record_id) ?? 0,
            mutationRuntime.entityMerge.latestVersion(row.record_id) ?? 0,
            mutationRuntime.explicitPatches.latestVersion(row.record_id) ?? 0,
            mutationRuntime.assessmentAuthoring.latestVersion(row.record_id) ??
              0,
            mutationRuntime.decisionSupersession.latestVersion(row.record_id) ??
              0,
            mutationRuntime.indicatorRecords.latestVersion(row.record_id) ?? 0,
          ),
      ),
    incidentId,
    actorId: authorization.currentUserId,
    readable: navigationReadable,
    host: {
      snapshot: {
        surface: snapshot.surface,
        startupSheetRef: snapshot.startupSheetRef,
        activeContract: snapshot.activeContract,
        selectedSavedView: snapshot.savedViewsResource.selectedSavedView,
        gridEntryFocusRequest: snapshot.gridEntryFocusRequest,
      },
      commands: {
        currentQueryStateForSurface: commands.currentQueryStateForSurface,
        currentLayoutStateForSurface: commands.currentLayoutStateForSurface,
        applyQueryStateForSurface: commands.applyQueryStateForSurface,
        applyLayoutStateForSurface: commands.applyLayoutStateForSurface,
        applyWorkbookIdentity: commands.applyWorkbookIdentity,
        selectWorkbookSurface: commands.selectWorkbookSurface,
        selectExtensionWorkspace: commands.selectExtensionWorkspace,
        cancelGridEntryFocus: commands.cancelGridEntryFocus,
      },
      savedViews: {
        observe:
          infrastructure.workbookRuntime.savedViewOwner.resources.observe,
        acceptResource:
          infrastructure.workbookRuntime.savedViewOwner.acceptResource,
      },
    },
    query: infrastructure.viewQuery,
    locator: infrastructure.recordLocator,
    extensionAvailable: (ref) =>
      extensionLifecycle.controller.isRenderable({
        extensionProfileId: ref.extension_profile_id,
        workspaceKey: ref.workspace_key,
      }),
    authorityFailure: reportAttachedDenial,
  });
  const selectBaseWorkbookSurface = (viewSchemaId: string) =>
    workbench.open({ sheetRef: { kind: "view_schema", id: viewSchemaId } });
  const activeSurfaceFocusRef = useRef<HTMLElement | null>(null);
  const recoveryNavigation = useMemo(() => {
    const runtime = infrastructure.mutationRuntime;
    return new WorkbookRecoveryNavigation({
      suspended: () => runtime.isAuthoritySuspended(),
    });
  }, [infrastructure.mutationRuntime]);
  const recoveryInvokerRef = useRef<HTMLElement | null>(null);
  const incidentAccessNoticeRef = useRef<HTMLElement | null>(null);
  const [recoveryDetailHost, setRecoveryDetailHost] =
    useState<HTMLDivElement | null>(null);
  useEffect(() => () => recoveryNavigation.dispose(), [recoveryNavigation]);
  const recoverySheetKey = JSON.stringify(snapshot.startupSheetRef);
  useLayoutEffect(() => {
    void recoverySheetKey;
    recoveryNavigation.close();
  }, [recoveryNavigation, recoverySheetKey]);
  const recoveryFocus = useWorkbookRecoveryFocus({
    activeSurfaceRef: activeSurfaceFocusRef,
    runtime: infrastructure.mutationRuntime,
    onSessionRecovery: authorization.refreshAuthorization,
    navigation: recoveryNavigation,
    invokerRef: recoveryInvokerRef,
    incidentAccessNoticeRef,
  });
  const importAssistantAvailable =
    extensionLifecycle.controller.isRouteAvailable(
      importProfileId,
      importRouteFamily,
    );
  useWorkbookImportBinding({
    controller: importController,
    attach: attachWorkbookImport,
    incidentId,
    apiBase,
    availability: extensionLifecycle.controller,
    role: authorization.currentIncidentRole,
    closed: incidentIdentity?.status !== "active",
    suspended: authoritySuspended,
    authority: mutationRuntime.ownerAuthority,
  });
  const sourcesAvailable =
    importAssistantAvailable &&
    sessionIdentity !== null &&
    ["editor", "reviewer", "admin"].includes(
      authorization.currentIncidentRole ?? "",
    );
  const [inspectedSourceId, setInspectedSourceId] = useState<string | null>(
    null,
  );
  const [inspectedSourceRecordId, setInspectedSourceRecordId] = useState<
    string | null
  >(null);
  const sourceClient = useMemo(
    () =>
      sourcesAvailable
        ? new ImportClient({
            incidentId,
            apiBase,
            availability: extensionLifecycle.controller,
          })
        : null,
    [sourcesAvailable, incidentId, apiBase, extensionLifecycle.controller],
  );
  const incidentControls = useIncidentControlsDrawer(
    importAssistantAvailable,
    (section) => {
      if (section !== "committed-sources") {
        setInspectedSourceId(null);
        setInspectedSourceRecordId(null);
      }
      onIncidentControlsSectionChange?.(section);
    },
    [
      reportingSnapshotsRoute,
      reportingReleasesRoute,
      reportingIncidentReleasesRoute,
    ].every((route) =>
      extensionLifecycle.controller.isRouteAvailable(reportingProfileId, route),
    ),
    sourcesAvailable,
    activeSurfaceFocusRef,
  );
  useNetworkFlowImportBinding({
    controller: networkFlowImportController,
    attach: attachNetworkFlowImport,
    incidentId,
    apiBase,
    availability: extensionLifecycle.controller,
    role: authorization.currentIncidentRole,
    closed: incidentIdentity?.status !== "active",
    suspended: authoritySuspended,
    lifecycleVersion: incidentIdentity?.incident_version,
    recoverIncident: recoverImportIncident,
    authority: mutationRuntime.ownerAuthority,
  });
  const accountApplication = accountApplicationMenu?.({
    currentIncidentRole: authorization.currentIncidentRole,
    incidentControls: incidentControls.accountIncidentControls,
  });
  const accountPresentation = workbookAccountPresentation(
    account,
    currentUserLabel,
  );
  const activeSystemSurfaceTitle = workbookActiveSystemSurfaceTitle(
    snapshot.surface,
    snapshot.activeContract.title,
    extensionWorkspaceActive,
  );
  const viewBarWorkingSet = workbookShellViewBarWorkingSet({
    navigation: workbench,
    chromeMode: workbookLayout.shell.chromeMode,
    currentIncidentRole: authorization.currentIncidentRole,
    currentUserId: authorization.currentUserId,
    incidentId,
    extensionWorkspaceActive,
    runtime: infrastructure.workbookRuntime,
    preferenceController,
    onInspectPreferences: (target) =>
      incidentControls.accountIncidentControls.onSelectSection(
        "summary",
        target,
      ),
  });
  const facadeProps: WorkbookSurfacesFacadeProps = {
    evidenceMetadata: infrastructure.evidenceMetadata,
    navigation: workbench,
    collaboration: { projection: collaboration.projection },
    continuity: { resetKey: collaboration.continuityResetKey },
    gridEntryFocus: {
      acknowledge: commands.acknowledgeGridEntryFocus,
      cancel: commands.cancelGridEntryFocus,
      request: snapshot.gridEntryFocusRequest,
    },
    incident: {
      apiBase,
      currentIncidentRole: authorization.currentIncidentRole,
      currentUserId: authorization.currentUserId,
      incidentPort: infrastructure.incidentPort,
      incidentId,
      authority: mutationRuntime.ownerAuthority,
    },
    inspector: { resetKey: collaboration.inspectorResetKey },
    layout: workbookLayout.surface,
    mutations: {
      clipboardPaste: infrastructure.clipboardPastePort,
      commands: infrastructure.mutationCommands,
      onActivateConflict: recoveryFocus.activate,
      runtime: infrastructure.mutationRuntime,
    },
    queries: queries.facadeQueries,
    viewState: {
      activeContract: snapshot.activeContract,
      viewBarWorkingSet,
      sheetRef: snapshot.startupSheetRef,
      sheetReloadToken: snapshot.sheetReloadToken,
      surface: snapshot.surface,
    },
  };
  const activeContent = (
    <WorkbookActiveSurfacePresentation
      extension={{
        availability: extensionLifecycle.controller,
        revision: extensionLifecycle.revision,
        suspended: authoritySuspended,
      }}
      extensionRenderer={{
        shared: {
          workAreaFrame: WorkbookExtensionWorkArea,
          workbookNavigation: <WorkbookReturnControl />,
          currentUserId: authorization.currentUserId,
          statusStrip: (workspaceStatus) => (
            <WorkbookExtensionStatusStrip
              source={infrastructure.mutationRuntime.statusSource}
              sheetRef={snapshot.startupSheetRef}
              chromeMode={workbookLayout.shell.chromeMode}
              onActivateConflict={recoveryFocus.activate}
              workspaceStatus={workspaceStatus}
            />
          ),
          apiBase,
          currentIncidentRole: authorization.currentIncidentRole,
          incidentId,
          onAuthorizationDenied: reportAttachedDenial,
          authoritySuspended,
        },
        networkFlow: {
          tableController: networkFlowTableController,
          savedGraphController: networkFlowSavedGraphController,
          indicatorLinkController: networkFlowIndicatorLinkController,
          importController: networkFlowImportController,
          entrySeed: workbench.workspaceSeeds(networkAnalysisRef),
        },
        reportBuilder: {
          retainedAuthority: mutationRuntime.retainedAuthority,
        },
      }}
      sheetRef={snapshot.startupSheetRef}
      surface={facadeProps}
    />
  );

  // Core 01 REQ-01-711: eligibility reads local discovery state only, and
  // the destination owner issues every request after activation.
  const recordContextEntries = eligibleRecordContextEntries({
    isRouteAvailable: (profileId, routeFamily) =>
      extensionLifecycle.controller.isRouteAvailable(profileId, routeFamily),
    isWorkspaceRenderable: (extensionProfileId, workspaceKey) =>
      extensionLifecycle.controller.isRenderable({
        extensionProfileId,
        workspaceKey,
      }),
    currentIncidentRole: () => authorization.currentIncidentRole,
    incidentClosed: () => incidentIdentity?.status !== "active",
    destinations: {
      controls: {
        committed_sources: sourcesAvailable
          ? {
              label: "Original import sources",
              // The control opens beside the surface, so the hand-off records
              // the Return origin itself.
              open: ({ record_id }, selected, trigger) =>
                workbench.handOff(
                  () => {
                    setInspectedSourceId(null);
                    setInspectedSourceRecordId(record_id);
                    incidentControls.accountIncidentControls.onSelectSection(
                      "committed-sources",
                      trigger,
                    );
                    return true;
                  },
                  selected,
                  "Original import sources",
                ),
            }
          : null,
      },
      workspaces:
        networkAnalysisRef.kind === "extension_workspace"
          ? [
              {
                profileId: networkAnalysisRef.extension_profile_id,
                workspaceKey: networkAnalysisRef.workspace_key,
                label: "Network Analysis",
                entryTargets: networkAnalysisSeedTargets,
                open: (seed, selected) =>
                  workbench.handOffToWorkspace(
                    networkAnalysisRef,
                    seed,
                    selected,
                    "Network Analysis",
                  ),
              },
            ]
          : [],
    },
  });

  return (
    <CommittedSourceContext
      value={
        sourcesAvailable
          ? {
              open: (sourceId, trigger) => {
                setInspectedSourceId(sourceId);
                setInspectedSourceRecordId(null);
                incidentControls.accountIncidentControls.onSelectSection(
                  "committed-sources",
                  trigger,
                );
              },
            }
          : null
      }
    >
      <WorkbookRecordContextEntriesContext value={recordContextEntries}>
        <WorkbookRecordReferenceContext value={recordReferences}>
          <WorkbookCandidateAuthorityContext.Provider
            value={{
              identity: JSON.stringify([
                account?.user_id,
                sessionIdentity,
                incidentId,
                authorization.authorizationGeneration,
              ]),
              canRead:
                !!authorization.currentUserId &&
                !!authorization.currentIncidentRole &&
                sessionIdentity !== null,
              onAuthorityFailure: reportAttachedDenial,
            }}
          >
            <TimelineFileContext.Provider
              value={infrastructure.mutationRuntime.timelineFiles}
            >
              <EvidenceAttachmentContext.Provider
                value={infrastructure.mutationRuntime.evidenceAttachments}
              >
                <WorkbookWorkbenchContext value={workbench}>
                  <WorkbookCommandsProvider
                    surface={snapshot.surface}
                    grid={() => browsingRegistry.grid(snapshot.surface)}
                    readable={navigationReadable}
                  >
                    <WorkbookAuxiliaryDockProvider>
                      <WorkbookRecoveryBoundary
                        navigation={recoveryNavigation}
                        detailHost={recoveryDetailHost}
                        invokerRef={recoveryInvokerRef}
                      >
                        <IndicatorCreateContext.Provider
                          value={infrastructure.mutationRuntime.indicatorCreate}
                        >
                          <ObservationContext.Provider
                            value={
                              infrastructure.mutationRuntime
                                .indicatorObservations
                            }
                          >
                            <WorkbookHistoryContext.Provider
                              value={infrastructure.mutationRuntime}
                            >
                              <IndicatorLifecycleContext.Provider
                                value={
                                  infrastructure.mutationRuntime
                                    .indicatorLifecycle
                                }
                              >
                                <DecisionSupersessionContext.Provider
                                  value={
                                    infrastructure.mutationRuntime
                                      .decisionSupersession
                                  }
                                >
                                  <AnchoredEvidenceContext.Provider
                                    value={{
                                      owner:
                                        infrastructure.mutationRuntime
                                          .anchoredEvidence,
                                      sheetRef: snapshot.startupSheetRef,
                                    }}
                                  >
                                    <CoordinationCreateContext.Provider
                                      value={{
                                        owner:
                                          infrastructure.mutationRuntime
                                            .coordinationCreate,
                                        sheetRef: snapshot.startupSheetRef,
                                      }}
                                    >
                                      <NoteCreateContext.Provider
                                        value={{
                                          owner:
                                            infrastructure.mutationRuntime
                                              .noteCreate,
                                          sheetRef: snapshot.startupSheetRef,
                                        }}
                                      >
                                        <ContextualCreateContext.Provider
                                          value={{
                                            owner:
                                              infrastructure.mutationRuntime
                                                .contextualCreate,
                                            sheetRef: snapshot.startupSheetRef,
                                          }}
                                        >
                                          <section
                                            aria-label="Workbook shell"
                                            data-active-view-schema-id={
                                              snapshot.surface
                                            }
                                            data-testid={workbookShellReadyTestId()}
                                            data-workbook-shell-id={
                                              workbookShellId
                                            }
                                            data-cartulary-density={
                                              workbookLayout.shell.density
                                            }
                                            onPointerDownCapture={(event) => {
                                              if (
                                                event.target instanceof
                                                  Element &&
                                                !event.target.closest(
                                                  "[data-workbook-navigation]",
                                                )
                                              ) {
                                                workbench.cancelNavigation();
                                              }
                                            }}
                                            onKeyDownCapture={(event) => {
                                              if (
                                                !event.ctrlKey &&
                                                !event.metaKey &&
                                                !event.altKey &&
                                                [
                                                  "Tab",
                                                  "Escape",
                                                  "Enter",
                                                  " ",
                                                  "ArrowUp",
                                                  "ArrowDown",
                                                  "ArrowLeft",
                                                  "ArrowRight",
                                                  "Home",
                                                  "End",
                                                  "PageUp",
                                                  "PageDown",
                                                ].includes(event.key) &&
                                                event.target instanceof
                                                  Element &&
                                                event.target.closest(
                                                  "[data-workbook-navigation-feedback]",
                                                )
                                              )
                                                return;
                                              const activation =
                                                ["Enter", " "].includes(
                                                  event.key,
                                                ) &&
                                                event.target instanceof
                                                  Element &&
                                                event.target.closest(
                                                  "[data-workbook-navigation]",
                                                );
                                              if (
                                                !activation &&
                                                ![
                                                  "Shift",
                                                  "Control",
                                                  "Alt",
                                                  "Meta",
                                                ].includes(event.key)
                                              ) {
                                                workbench.cancelNavigation();
                                              }
                                            }}
                                            style={panelStyle}
                                          >
                                            <WorkbookSaveAnnouncements
                                              runtime={
                                                infrastructure.mutationRuntime
                                              }
                                            />
                                            <WorkbookIncidentAccessNotice
                                              authority={
                                                infrastructure.mutationRuntime
                                                  .incidentAuthority
                                              }
                                              noticeRef={
                                                incidentAccessNoticeRef
                                              }
                                            />
                                            <NetworkFlowImportSurface
                                              controller={
                                                networkFlowImportController
                                              }
                                            />
                                            <NetworkFlowTableSurface
                                              controller={
                                                networkFlowTableController
                                              }
                                            />
                                            <NetworkFlowIndicatorLinkSurface
                                              controller={
                                                networkFlowIndicatorLinkController
                                              }
                                            />

                                            <WorkbookSurfaceRefreshNotice
                                              runtime={
                                                infrastructure.mutationRuntime
                                              }
                                            />

                                            <WorkbookBatchRecovery
                                              runtime={
                                                infrastructure.mutationRuntime
                                              }
                                              activateConflict={
                                                recoveryFocus.activate
                                              }
                                            />
                                            <WorkbookHistoryRecovery />
                                            <AnchoredEvidenceRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .anchoredEvidence
                                              }
                                            />
                                            <NoteAssociationRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .noteAssociations
                                              }
                                            />
                                            <NoteCreateRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .noteCreate
                                              }
                                            />
                                            <CoordinationCreateRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .coordinationCreate
                                              }
                                            />
                                            <ContextualCreateRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .contextualCreate
                                              }
                                            />
                                            <AssessmentAppendRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .assessmentAuthoring
                                              }
                                            />
                                            <PartyLinkRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .partyLinks
                                              }
                                            />
                                            <WorkbookIndicatorCreateRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .indicatorCreate
                                              }
                                            />
                                            <WorkbookObservationRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .indicatorObservations
                                              }
                                            />
                                            <WorkbookIndicatorLifecycleRecovery
                                              owner={
                                                infrastructure.mutationRuntime
                                                  .indicatorLifecycle
                                              }
                                            />
                                            <TimelineMentionRecovery
                                              owner={
                                                infrastructure.timelineMentions
                                              }
                                            />
                                            <TimelineCaptureRecovery
                                              owner={
                                                infrastructure.timelineCapture
                                              }
                                            />
                                            <WorkbookDecisionSupersessionRecovery
                                              runtime={
                                                infrastructure.mutationRuntime
                                              }
                                            />
                                            <WorkbookEntityMergeRecovery
                                              runtime={
                                                infrastructure.mutationRuntime
                                              }
                                            />

                                            <WorkbookRecoveryPanel
                                              navigation={recoveryNavigation}
                                              registerDetailHost={
                                                setRecoveryDetailHost
                                              }
                                              invokerRef={recoveryInvokerRef}
                                              fallbackRef={
                                                activeSurfaceFocusRef
                                              }
                                            />
                                            <WorkbookShellTopBar
                                              navigationReadable={
                                                navigationReadable
                                              }
                                              work={<WorkbookWorkControls />}
                                              commandSearch={
                                                <WorkbookCommandsControl />
                                              }
                                              recovery={
                                                <WorkbookRecoveryEntry
                                                  navigation={
                                                    recoveryNavigation
                                                  }
                                                  invokerRef={
                                                    recoveryInvokerRef
                                                  }
                                                />
                                              }
                                              account={{
                                                applicationMenu:
                                                  accountApplication,
                                                displayName:
                                                  accountPresentation.displayName,
                                                title:
                                                  accountPresentation.title,
                                              }}
                                              activeSurfaceFocusRef={
                                                activeSurfaceFocusRef
                                              }
                                              activeSystemSurfaceTitle={
                                                activeSystemSurfaceTitle
                                              }
                                              collaboration={
                                                collaboration.snapshot
                                              }
                                              incidentIdentity={
                                                incidentIdentity
                                              }
                                              incidentIdentityError={
                                                incidentIdentityError
                                              }
                                              layout={workbookLayout.shell}
                                              extensionWorkspaceActive={
                                                extensionWorkspaceActive
                                              }
                                              extensionWorkspaces={availableExtensionWorkspaces.map(
                                                (entry) => ({
                                                  id: `${entry.sheetRef.extension_profile_id}:${entry.sheetRef.workspace_key}`,
                                                  label: entry.label,
                                                  testId:
                                                    extensionWorkspaceTabTestId(
                                                      entry,
                                                    ),
                                                  selected:
                                                    entry ===
                                                    activeExtensionWorkspace,
                                                  open: () =>
                                                    workbench.open({
                                                      sheetRef: entry.sheetRef,
                                                    }),
                                                }),
                                              )}
                                              onSelectSurface={
                                                selectBaseWorkbookSurface
                                              }
                                              surface={snapshot.surface}
                                            />
                                            <div
                                              style={shellContentRegionStyle}
                                            >
                                              <WorkbookActiveSurfaceFrame
                                                builtInTablistVisible={
                                                  workbookLayout.shell
                                                    .chromeMode === "base"
                                                }
                                                builtInTablistSurfaceId={
                                                  extensionWorkspaceActive
                                                    ? null
                                                    : snapshot.surface
                                                }
                                                activeContent={
                                                  <WorkbookReferenceContext.Provider
                                                    value={{
                                                      reader: referenceReader,
                                                      actorPresentation:
                                                        authorization.currentUserId &&
                                                        currentUserLabel
                                                          ? {
                                                              userId:
                                                                authorization.currentUserId,
                                                              displayName:
                                                                currentUserLabel,
                                                            }
                                                          : undefined,
                                                      evidence:
                                                        infrastructure
                                                          .mutationRuntime
                                                          .explicitPatches,
                                                      chosenUserNames:
                                                        infrastructure
                                                          .mutationRuntime
                                                          .chosenUserNames,
                                                      onAuthorityFailure:
                                                        reportAttachedDenial,
                                                    }}
                                                  >
                                                    {activeContent}
                                                  </WorkbookReferenceContext.Provider>
                                                }
                                                activeSurfaceRef={
                                                  activeSurfaceFocusRef
                                                }
                                                apiBase={apiBase}
                                                focus={recoveryFocus}
                                                mutationRuntime={
                                                  infrastructure.mutationRuntime
                                                }
                                                sheetRef={
                                                  snapshot.startupSheetRef
                                                }
                                                onActivateOrigin={
                                                  commands.selectWorkbookSurface
                                                }
                                              />
                                              {preferenceController ? (
                                                <WorkbookPreferenceAnnouncements
                                                  controller={
                                                    preferenceController
                                                  }
                                                />
                                              ) : null}
                                              <WorkbookIncidentControlsPresentation
                                                isSuspended={() =>
                                                  mutationRuntime.isAuthoritySuspended()
                                                }
                                                onIncidentResourceAccepted={
                                                  acceptIncidentResource
                                                }
                                                density={
                                                  workbookLayout.shell.density
                                                }
                                                authorizationRecovery={
                                                  mutationRuntime.authorizationRecovery
                                                }
                                                activeMenuItem={
                                                  incidentControls.activeMenuItem
                                                }
                                                apiBase={apiBase}
                                                importController={
                                                  importController
                                                }
                                                sourceClient={sourceClient}
                                                sourceId={inspectedSourceId}
                                                sourceRecordId={
                                                  inspectedSourceRecordId
                                                }
                                                closeButtonRef={
                                                  incidentControls.closeButtonRef
                                                }
                                                currentIncidentRole={
                                                  authorization.currentIncidentRole
                                                }
                                                importAssistantAvailable={
                                                  importAssistantAvailable
                                                }
                                                incidentId={incidentId}
                                                onClose={
                                                  incidentControls.closeDrawer
                                                }
                                                authority={
                                                  mutationRuntime.ownerAuthority
                                                }
                                                onNavigateToView={(
                                                  viewSchemaId,
                                                ) => {
                                                  commands.selectWorkbookSurface(
                                                    viewSchemaId,
                                                    {
                                                      focusFirstGridTarget: true,
                                                    },
                                                  );
                                                  incidentControls.closeDrawer({
                                                    restoreTriggerFocus: false,
                                                  });
                                                }}
                                                renderIncidentControls={
                                                  renderIncidentControls
                                                }
                                                section={
                                                  incidentControls.drawerSection
                                                }
                                              />
                                            </div>
                                          </section>
                                        </ContextualCreateContext.Provider>
                                      </NoteCreateContext.Provider>
                                    </CoordinationCreateContext.Provider>
                                  </AnchoredEvidenceContext.Provider>
                                </DecisionSupersessionContext.Provider>
                              </IndicatorLifecycleContext.Provider>
                            </WorkbookHistoryContext.Provider>
                          </ObservationContext.Provider>
                        </IndicatorCreateContext.Provider>
                      </WorkbookRecoveryBoundary>
                    </WorkbookAuxiliaryDockProvider>
                  </WorkbookCommandsProvider>
                </WorkbookWorkbenchContext>
              </EvidenceAttachmentContext.Provider>
            </TimelineFileContext.Provider>
          </WorkbookCandidateAuthorityContext.Provider>
        </WorkbookRecordReferenceContext>
      </WorkbookRecordContextEntriesContext>
    </CommittedSourceContext>
  );
}

export function WorkbookShell(props: WorkbookShellProps) {
  return (
    <IncidentCollaborationSession
      apiBase={props.apiBase}
      incidentId={props.incidentId}
      initialPresence={{
        sheet_ref: { kind: "view_schema", id: timelineViewSchemaId },
        mode: "viewing",
      }}
    >
      <WorkbookQueryBrowsingProvider
        key={`${props.incidentId}:${props.sessionIdentity ?? "suspended"}`}
      >
        <CommittedWorkbookShell {...props} />
      </WorkbookQueryBrowsingProvider>
    </IncidentCollaborationSession>
  );
}

function CommittedWorkbookShell(props: WorkbookShellProps) {
  const { clientInstanceId } = useIncidentCollaborationSession();
  const create = useCallback(
    () =>
      createWorkbookMutationInfrastructure({
        apiBase: props.apiBase,
        incidentId: props.incidentId,
        clientInstanceId,
        partyAuthorization: props.authorizationRecovery,
      }),
    [
      props.apiBase,
      props.incidentId,
      props.authorizationRecovery,
      clientInstanceId,
    ],
  );
  return (
    <WorkbookMutationRuntimeBoundary
      registry={props.mutationRuntimeRegistry}
      incidentId={props.incidentId}
      clientInstanceId={clientInstanceId}
      create={create}
    >
      {(mutationRuntime) => (
        <WorkbookShellContent
          key={props.incidentId}
          {...props}
          mutationRuntime={mutationRuntime}
        />
      )}
    </WorkbookMutationRuntimeBoundary>
  );
}
