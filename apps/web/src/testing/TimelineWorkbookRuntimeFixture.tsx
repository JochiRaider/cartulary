import type { GridDensity, GridInteractionMode } from "@cartulary/grid-adapter";
import { requireViewContract } from "@cartulary/view-contracts";
import {
  type SetStateAction,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { type SheetRef, sheetRefKey } from "../shared/sheetRef";
import { WorkbookRecoveryNavigation } from "../shared/workbookRecoveryNavigation";
import type { AuthorizationRecoveryPort } from "../shared/workbookShellContracts";
import { createWorkbookBatchTransport } from "../workbook/adapters/createWorkbookBatchTransport";
import { createWorkbookClipboardPasteAdapter } from "../workbook/adapters/createWorkbookClipboardPasteAdapter";
import { createWorkbookEvidenceMetadataAdapter } from "../workbook/adapters/createWorkbookEvidenceMetadataAdapter";
import { createWorkbookIncidentAdapter } from "../workbook/adapters/createWorkbookIncidentAdapter";
import { createWorkbookPendingMutationAdapter } from "../workbook/adapters/createWorkbookPendingMutationAdapter";
import { createWorkbookRecordHistoryAdapter } from "../workbook/adapters/createWorkbookRecordHistoryAdapter";
import { createWorkbookViewQueryAdapter } from "../workbook/adapters/createWorkbookViewQueryAdapter";
import { createWorkbookCollaborationCoordinator } from "../workbook/collaboration/WorkbookCollaborationCoordinator";
import {
  systemWorkbookCollaborationClock,
  systemWorkbookCollaborationScheduler,
} from "../workbook/collaboration/workbookCollaborationTiming";
import { WorkbookActiveSurfaceFrame } from "../workbook/components/WorkbookActiveSurfaceFrame";
import { WorkbookBatchRecovery } from "../workbook/components/WorkbookBatchRecovery";
import { workbookQueryViewBarBinding } from "../workbook/components/WorkbookShellViewBarControls";
import { WorkbookHistoryContext } from "../workbook/history/WorkbookHistoryContext";
import { useWorkbookQueryController } from "../workbook/hooks/useWorkbookQueryController";
import { useWorkbookRecoveryFocus } from "../workbook/hooks/useWorkbookRecoveryFocus";
import { useWorkbookColumnLayoutController } from "../workbook/layout/useWorkbookColumnLayoutController";
import type { WorkbookResolvedLayoutState } from "../workbook/layout/workbookColumnLayout";
import type { WorkbookChromeMode } from "../workbook/layout/workbookResponsiveLayout";
import type { WorkbookQueryState } from "../workbook/models/workbookQuery";

import { timelineViewSchemaId } from "../workbook/models/workbookSurfaceRegistry";
import { createWorkbookMutationCommandPorts } from "../workbook/mutations/createWorkbookMutationCommandPorts";
import { createBrowserSecureTransactionIdPort } from "../workbook/mutations/secureTransactionId";
import { WorkbookQueryBrowsingProvider } from "../workbook/query/WorkbookQueryBrowsingContext";
import type { WorkbookReadScope } from "../workbook/query/WorkbookQueryRow";
import { createWorkbookMutationRuntime } from "../workbook/runtime/createWorkbookMutationRuntime";
import type { WorkbookIncidentObservation } from "../workbook/runtime/WorkbookIncidentAuthority";
import { browserWorkbookRuntimeDependencies } from "../workbook/runtime/workbookRuntimePorts";
import { reconcileTimelineCaptureReceipt } from "../workbook/timeline/actions/reconcileTimelineCaptureReceipt";
import { reconcileTimelineMentionReceipt } from "../workbook/timeline/actions/reconcileTimelineMentionReceipt";
import { TimelineCaptureRecovery } from "../workbook/timeline/actions/TimelineCaptureRecovery";
import { TimelineMentionRecovery } from "../workbook/timeline/actions/TimelineMentionRecovery";
import { timelineCaptureOwnerFor } from "../workbook/timeline/actions/timelineCaptureOwnerFor";
import { timelineMentionOwnerFor } from "../workbook/timeline/actions/timelineMentionOwnerFor";
import { createTimelineCandidateReader } from "../workbook/timeline/adapters/createTimelineCandidateReader";
import { createTimelineMentionEntityCreationAdapter } from "../workbook/timeline/adapters/createTimelineMentionEntityCreationAdapter";
import { createTimelineMentionResolutionAdapter } from "../workbook/timeline/adapters/createTimelineMentionResolutionAdapter";
import { createTimelineMentionSourceReader } from "../workbook/timeline/adapters/createTimelineMentionSourceReader";
import { createTimelineRecordActionAdapter } from "../workbook/timeline/adapters/createTimelineRecordActionAdapter";
import { TimelineWorkbook } from "../workbook/timeline/components/TimelineWorkbook";
import type {
  TimelineWorkbookEntityRow,
  TimelineWorkbookIncidentRole,
} from "../workbook/timeline/models/timelineWorkbookSurfaceRuntime";
import { WorkbookRecoveryProvidersFixture } from "./WorkbookRecoveryFixture";
import { workbookAuthorizationRecovery } from "./workbookAuthorizationTestSupport";

const timelineContract = requireViewContract(timelineViewSchemaId);
const idleGridEntryFocus = {
  acknowledge: () => undefined,
  cancel: () => undefined,
  request: { kind: "idle" as const },
};

export type TimelineWorkbookRuntimeFixtureProps = {
  readonly incidentId?: string | undefined;
  readonly apiBase?: string | undefined;
  readonly currentUserId?: string | null | undefined;
  readonly sheetRef?: SheetRef | undefined;
  readonly inspectorResetKey?: string | undefined;
  readonly reloadToken?: number | undefined;
  readonly chromeMode?: WorkbookChromeMode | undefined;
  readonly incidentClosed?: boolean | undefined;
  readonly showStatusPresence?: boolean | undefined;
  readonly hostEntities?: readonly TimelineWorkbookEntityRow[] | undefined;
  readonly identityEntities?: readonly TimelineWorkbookEntityRow[] | undefined;
  readonly entityIndex?: Record<string, TimelineWorkbookEntityRow> | undefined;
  readonly currentIncidentRole?:
    | TimelineWorkbookIncidentRole
    | null
    | undefined;
  readonly density?: GridDensity | undefined;
  readonly layoutState?: WorkbookResolvedLayoutState | undefined;
  readonly onColumnHiddenChange?:
    | ((fieldKey: string, hidden: boolean) => void)
    | undefined;
  readonly onColumnMove?:
    | ((fieldKey: string, direction: "earlier" | "later") => void)
    | undefined;
  readonly onColumnReorder?:
    | ((sourceFieldKey: string, targetFieldKey: string) => void)
    | undefined;
  readonly onResetColumns?: (() => void) | undefined;
  readonly onRefreshEntities?: (() => Promise<void> | void) | undefined;
  readonly interactionMode?: GridInteractionMode | undefined;
  readonly onIncidentAccessLost?: (() => void) | undefined;
};

export function TimelineWorkbookRuntimeFixture(
  props: TimelineWorkbookRuntimeFixtureProps,
) {
  return (
    <WorkbookQueryBrowsingProvider>
      <TimelineWorkbookRuntimeFixtureContent {...props} />
    </WorkbookQueryBrowsingProvider>
  );
}

function TimelineWorkbookRuntimeFixtureContent({
  incidentId = "10000000-0000-4000-8000-000000000001",
  apiBase,
  currentUserId = "fixture-actor",
  sheetRef = {
    kind: "view_schema",
    id: timelineViewSchemaId,
  },
  inspectorResetKey = timelineViewSchemaId,
  reloadToken = 0,
  chromeMode = "base",
  incidentClosed = false,
  showStatusPresence = true,
  hostEntities = [],
  identityEntities = [],
  entityIndex = {},
  currentIncidentRole = "editor",
  density = "compact",
  layoutState: providedLayoutState,
  onColumnHiddenChange,
  onColumnMove,
  onColumnReorder,
  onResetColumns,
  onRefreshEntities,
  interactionMode = { kind: "editable" },
  onIncidentAccessLost,
}: TimelineWorkbookRuntimeFixtureProps) {
  const queryController = useWorkbookQueryController({
    surface: timelineViewSchemaId,
  });
  const setQueryStateForSurface =
    queryController.commands.setQueryStateForSurface;
  const setTimelineQueryState = useCallback(
    (action: SetStateAction<WorkbookQueryState>) =>
      setQueryStateForSurface(timelineViewSchemaId, action),
    [setQueryStateForSurface],
  );
  const layoutOwner = useWorkbookColumnLayoutController({
    activeContract: timelineContract,
    contextKey: incidentId,
  });
  const columnControls = layoutOwner.snapshot.activeLayoutControls;
  const layoutState = columnControls.layoutState;
  useLayoutEffect(() => {
    if (providedLayoutState)
      layoutOwner.commands.applyLayoutStateForSurface(
        timelineContract.viewSchemaId,
        providedLayoutState,
      );
  }, [providedLayoutState, layoutOwner.commands.applyLayoutStateForSurface]);
  // The fixture's authority props stand in for the startup session read: the
  // next authoritative read answers them, and later reads use the session.
  const seededAuthority = useRef<WorkbookIncidentObservation | null>(null);
  const seededKey = useRef("");
  const [runtimeAssembly] = useState(() => {
    // Seeded before construction, so the first read answers it whichever
    // owner starts it; child layout effects run before the fixture's own.
    seededAuthority.current = {
      userId: currentUserId ?? "fixture-actor",
      role: currentIncidentRole ?? "",
    };
    seededKey.current = observationKey(seededAuthority.current);
    const sessionRecovery = workbookAuthorizationRecovery();
    const authorization: AuthorizationRecoveryPort = {
      recover: async (input) => {
        const seeded = seededAuthority.current;
        seededAuthority.current = null;
        return seeded
          ? { kind: "authorized", userId: seeded.userId, role: seeded.role }
          : sessionRecovery.recover(input);
      },
    };
    const transactionIds = createBrowserSecureTransactionIdPort();
    const pendingMutationPort = createWorkbookPendingMutationAdapter({
      apiBase,
      incidentId,
      readScope: (): WorkbookReadScope | null =>
        mutationRuntime.recordReadScope,
    });
    const mutationRuntime = createWorkbookMutationRuntime(
      { clientInstanceId: "timeline-runtime-fixture", incidentId },
      transactionIds,
      pendingMutationPort,
      {
        ...browserWorkbookRuntimeDependencies,
        authorization,
      },
    );
    mutationRuntime.batches.configure(
      createWorkbookBatchTransport({
        apiBase,
        incidentId,
        readScope: () => mutationRuntime.recordReadScope,
      }),
    );
    return {
      clipboardPaste: createWorkbookClipboardPasteAdapter(
        mutationRuntime.batches,
      ),
      mutationRuntime,
      mutationCommands: createWorkbookMutationCommandPorts({
        readScope: () => mutationRuntime.recordReadScope,
        apiBase,
        incidentId,
        transactionIds,
        batches: mutationRuntime.batches,
      }),
    };
  });
  const { clipboardPaste, mutationCommands, mutationRuntime } = runtimeAssembly;
  // As in the shell, the runtime composes accepted authority from the session
  // identity, closure and its incident observation.
  useLayoutEffect(() => {
    mutationRuntime.setSessionIdentity("fixture-session");
    mutationRuntime.setIncidentClosed(incidentClosed);
  }, [mutationRuntime, incidentClosed]);
  useLayoutEffect(() => {
    const observation = {
      userId: currentUserId ?? "fixture-actor",
      role: currentIncidentRole ?? "",
    };
    if (observationKey(observation) !== seededKey.current) {
      seededKey.current = observationKey(observation);
      seededAuthority.current = observation;
    }
    const seed = seededAuthority.current;
    const authority = mutationRuntime.incidentAuthority;
    // A read already in flight may predate the seed; the next read answers it.
    void authority.refresh().then(() => {
      if (seed !== null && seededAuthority.current === seed)
        void authority.refresh();
    });
  }, [mutationRuntime, currentUserId, currentIncidentRole]);
  // As the shell's startup admission does, the surface mounts once the first
  // observation settles, so its first read carries the accepted authority.
  const [admitted, setAdmitted] = useState(false);
  useLayoutEffect(() => {
    if (admitted) return;
    const admit = () => {
      if (
        mutationRuntime.incidentAuthority.getSnapshot().phase !== "unobserved"
      )
        setAdmitted(true);
    };
    admit();
    return mutationRuntime.subscribe(admit);
  }, [mutationRuntime, admitted]);
  useLayoutEffect(
    () =>
      mutationRuntime.incidentAuthority.subscribeLoss((loss) => {
        if (loss === "incident_access") onIncidentAccessLost?.();
      }),
    [mutationRuntime, onIncidentAccessLost],
  );
  const timelineMentions = useMemo(
    () => timelineMentionOwnerFor(mutationRuntime),
    [mutationRuntime],
  );
  useLayoutEffect(() => {
    timelineMentions.configure(
      createTimelineMentionResolutionAdapter({ apiBase }),
    );
    timelineMentions.configureCreation(
      createTimelineMentionEntityCreationAdapter({ apiBase }),
    );
    return timelineMentions.registerReconciliation(async (receipt, scope) => {
      await reconcileTimelineMentionReceipt(
        timelineMentions,
        createTimelineMentionSourceReader({
          apiBase,
          incidentId,
          readScope: () => mutationRuntime.recordReadScope,
        }),
        receipt,
        scope,
      );
    });
  }, [timelineMentions, mutationRuntime, apiBase, incidentId]);
  useLayoutEffect(() => {
    if (!onRefreshEntities) return;
    return timelineMentions.registerCreationReconciliation(async (scope) => {
      if (!scope.isCurrent()) throw new Error("Entity refresh detached");
      await onRefreshEntities();
    });
  }, [timelineMentions, onRefreshEntities]);
  const timelineCapture = useMemo(
    () => timelineCaptureOwnerFor(mutationRuntime),
    [mutationRuntime],
  );
  useLayoutEffect(() => {
    timelineCapture.configure(
      createTimelineRecordActionAdapter({
        apiBase,
        readScope: () => mutationRuntime.recordReadScope,
      }),
      createTimelineCandidateReader({ apiBase, incidentId }),
    );
    return timelineCapture.registerReconciliation(async (receipt, scope) => {
      await reconcileTimelineCaptureReceipt(
        timelineCapture,
        mutationRuntime.history,
        receipt,
        scope,
        mutationRuntime.ownerAuthority,
      );
      if (!scope.isCurrent()) throw new Error("Timeline fixture detached");
      await mutationRuntime.history.refreshSurface(timelineViewSchemaId);
    });
  }, [timelineCapture, apiBase, incidentId, mutationRuntime]);
  useLayoutEffect(() => {
    mutationRuntime.history.configure(
      createWorkbookRecordHistoryAdapter({ apiBase, incidentId }),
    );
  }, [mutationRuntime, apiBase, incidentId]);
  useLayoutEffect(
    () => () => mutationRuntime.invalidate({ kind: "runtime_disposed" }),
    [mutationRuntime],
  );
  const activeSurfaceRef = useRef<HTMLElement | null>(null);
  const navigation = useMemo(
    () =>
      new WorkbookRecoveryNavigation({
        suspended: () => mutationRuntime.isAuthoritySuspended(),
      }),
    [mutationRuntime],
  );
  const invokerRef = useRef<HTMLElement | null>(null);
  // The fixture renders no incident access notice.
  const incidentAccessNoticeRef = useRef<HTMLElement | null>(null);
  useLayoutEffect(() => () => navigation.dispose(), [navigation]);
  const recoveryFocus = useWorkbookRecoveryFocus({
    activeSurfaceRef,
    runtime: mutationRuntime,
    onSessionRecovery: async () => undefined,
    navigation,
    invokerRef,
    incidentAccessNoticeRef,
  });
  const viewQuery = useMemo(
    () =>
      createWorkbookViewQueryAdapter({
        apiBase,
        incidentId,
        readScope: () => mutationRuntime.recordReadScope,
      }),
    [apiBase, incidentId, mutationRuntime],
  );
  const incidentPort = useMemo(
    () => createWorkbookIncidentAdapter({ apiBase, incidentId }),
    [apiBase, incidentId],
  );
  const evidenceMetadata = useMemo(
    () =>
      createWorkbookEvidenceMetadataAdapter({
        apiBase,
        incidentId,
        readScope: () => mutationRuntime.recordReadScope,
      }),
    [apiBase, incidentId, mutationRuntime],
  );
  const [collaborationProjection] = useState(() =>
    createWorkbookCollaborationCoordinator({
      clock: systemWorkbookCollaborationClock,
      continuityInvalidation: () => undefined,
      evidenceInvalidation: () => undefined,
      extensionInvalidation: () => undefined,
      incidentId,
      initialSheetRef: sheetRef,
      inspectorInvalidation: () => undefined,
      mutationRuntime,
      queryInvalidation: () => undefined,
      scheduler: systemWorkbookCollaborationScheduler,
    }),
  );

  return (
    <WorkbookRecoveryProvidersFixture
      navigation={navigation}
      invokerRef={invokerRef}
      fallbackRef={activeSurfaceRef}
    >
      <WorkbookHistoryContext.Provider value={mutationRuntime}>
        <WorkbookBatchRecovery
          runtime={mutationRuntime}
          activateConflict={recoveryFocus.activate}
        />
        <TimelineCaptureRecovery owner={timelineCapture} />
        <TimelineMentionRecovery owner={timelineMentions} />
        <WorkbookActiveSurfaceFrame
          activeSurfaceRef={activeSurfaceRef}
          apiBase={apiBase}
          focus={recoveryFocus}
          mutationRuntime={mutationRuntime}
          sheetRef={sheetRef}
          onActivateOrigin={() => undefined}
          activeContent={
            admitted && (
              <TimelineWorkbook
                runtime={{
                  attachCollaborationSession: true,
                  clipboardPaste,
                  collaborationProjection,
                  mutationRuntime,
                  mutationCommands: mutationCommands.timeline,
                  evidenceAccess: mutationCommands.evidence,
                  evidenceMetadata,
                  gridEntryFocus: idleGridEntryFocus,
                  incident: {
                    id: incidentId,
                    apiBase,
                    continuityResetKey: inspectorResetKey,
                    currentUserId,
                    currentRole: currentIncidentRole,
                    incidentPort,
                    sheetRef,
                    inspectorResetKey,
                    reloadToken,
                  },
                  query: {
                    viewQuery,
                    state:
                      queryController.snapshot.queryStateForSurface(
                        timelineViewSchemaId,
                      ),
                    setState: setTimelineQueryState,
                    viewBarWorkingSet: {
                      savedView: null,
                      query:
                        chromeMode === "below_supported_minimum"
                          ? null
                          : workbookQueryViewBarBinding({
                              queryControls:
                                queryController.snapshot.activeQueryControls,
                              layoutState: providedLayoutState ?? layoutState,
                              layoutControls: {
                                sizing: columnControls.sizing,
                                freezing: columnControls.freezing,
                                onColumnHiddenChange:
                                  onColumnHiddenChange ??
                                  columnControls.onColumnHiddenChange,
                                onColumnMove:
                                  onColumnMove ?? columnControls.onColumnMove,
                                onResetColumns:
                                  onResetColumns ??
                                  columnControls.onResetColumns,
                              },
                              subjectKey: `${incidentId}:${timelineViewSchemaId}:${sheetRefKey(sheetRef)}:0`,
                            }),
                    },
                  },
                  entities: {
                    hosts: hostEntities,
                    identities: identityEntities,
                    index: entityIndex,
                    refresh: onRefreshEntities,
                  },
                  layout: {
                    commands: {
                      onColumnHiddenChange:
                        onColumnHiddenChange ??
                        columnControls.onColumnHiddenChange,
                      onColumnMove: onColumnMove ?? columnControls.onColumnMove,
                      onColumnReorder:
                        onColumnReorder ?? columnControls.onColumnReorder,
                      onColumnSizingIntent: columnControls.onColumnSizingIntent,
                      bindColumnSizing: columnControls.bindColumnSizing,
                      sizing: columnControls.sizing,
                      freezing: columnControls.freezing,
                      onResetColumns:
                        onResetColumns ?? columnControls.onResetColumns,
                    },
                    snapshot: {
                      chromeMode,
                      density,
                      incidentClosed,
                      interactionMode,
                      showStatusPresence,
                      state: providedLayoutState ?? layoutState,
                    },
                  },
                  onActivateConflict: recoveryFocus.activate,
                  // As in the shell, denials reach the runtime's observation;
                  // `onIncidentAccessLost` follows a read that finds loss.
                  authority: mutationRuntime.ownerAuthority,
                }}
              />
            )
          }
        />
      </WorkbookHistoryContext.Provider>
    </WorkbookRecoveryProvidersFixture>
  );
}

function observationKey(observation: WorkbookIncidentObservation): string {
  return `${observation.userId}\u0000${observation.role}`;
}
