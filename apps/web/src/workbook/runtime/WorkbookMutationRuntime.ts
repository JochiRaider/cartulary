import { getViewContract } from "@cartulary/view-contracts";
import { type SheetRef, sheetRefKey } from "../../shared/sheetRef";
import type {
  AuthorizationRecoveryPort,
  RetainedIncidentAuthority,
} from "../../shared/workbookShellContracts";
import { normalizeRecordMutationRow } from "../adapters/workbookRecordPatchTransport";
import type { WorkbookAssessmentAuthoringOwner } from "../features/assessments/WorkbookAssessmentAuthoringOwner";
import {
  type DecisionSupersessionReview,
  decisionViewId,
} from "../features/coordination/decisionSupersessionModel";
import {
  TaskLifecycleDraftStore,
  taskViewId,
} from "../features/coordination/taskLifecycleModel";
import type { WorkbookContextualTaskDecisionCreateOwner } from "../features/coordination/WorkbookContextualTaskDecisionCreateOwner";
import type { WorkbookCoordinationCreateOwner } from "../features/coordination/WorkbookCoordinationCreateOwner";
import type { WorkbookDecisionSupersessionOwner } from "../features/coordination/WorkbookDecisionSupersessionOwner";
import type { EntityMergeReview } from "../features/entities/entityMergeReview";
import type { WorkbookEntityMergeOwner } from "../features/entities/WorkbookEntityMergeOwner";
import type { WorkbookAnchoredEvidenceOwner } from "../features/evidence/WorkbookAnchoredEvidenceOwner";
import type { WorkbookEvidenceAttachmentOwner } from "../features/evidence/WorkbookEvidenceAttachmentOwner";
import type { WorkbookTimelineFileOwner } from "../features/evidence/WorkbookTimelineFileOwner";
import { createIndicatorCommittedRecords } from "../features/indicators/createIndicatorCommittedRecords";
import type { LifecycleDraft } from "../features/indicators/indicatorLifecycleModel";
import type { WorkbookIndicatorCreateOwner } from "../features/indicators/WorkbookIndicatorCreateOwner";
import type { WorkbookIndicatorLifecycleOwner } from "../features/indicators/WorkbookIndicatorLifecycleOwner";
import type { WorkbookObservationOwner } from "../features/indicators/WorkbookObservationOwner";
import type { WorkbookNoteAssociationOwner } from "../features/notes/WorkbookNoteAssociationOwner";
import type { WorkbookNoteCreateOwner } from "../features/notes/WorkbookNoteCreateOwner";
import type { WorkbookOrdinaryCreateOwner } from "../features/ordinary/WorkbookOrdinaryCreateOwner";
import type { WorkbookPartyLinkOperationOwner } from "../features/parties/WorkbookPartyLinkOperationOwner";
import type { WorkbookRecordHistoryOwner } from "../history/WorkbookRecordHistoryOwner";
import { WorkbookInspectorDraftStore } from "../inspector/WorkbookInspectorDraftStore";
import type { WorkbookMutationInvalidationReason } from "../lifecycle/workbookInvalidation";
import { workbookRowName } from "../models/genericWorkbookModel";
import { WorkbookChosenUserNames } from "../models/WorkbookChosenUserNames";
import {
  type WorkbookGridDraftIdentity,
  WorkbookGridDraftStore,
} from "../models/WorkbookGridDraftStore";
import { WorkbookLocalDraftStore } from "../models/WorkbookLocalDraftStore";
import {
  hostsViewSchemaId,
  identitiesViewSchemaId,
} from "../models/workbookSurfaceRegistry";
import type { EntityRecordWriteTarget } from "../mutations/entityRecordWriteBoundary";
import type { SecureTransactionIdPort } from "../mutations/secureTransactionId";
import { executeWorkbookConflictResolution } from "../mutations/workbookConflictResolutionAdapter";
import {
  authorityPermitsWrites,
  type WorkbookMutationAuthority,
  type WorkbookOwnerAuthorityPort,
  workspaceDenialReport,
} from "../mutations/workbookMutationAuthority";
import type { WorkbookOperationOutcome } from "../mutations/workbookOperationOutcome";
import { WorkbookSessionNavigation } from "../navigation/WorkbookSessionNavigation";
import type { WorkbookPendingMutationPort } from "../ports/WorkbookPendingMutationPort";
import type {
  WorkbookSourceWriteReservation,
  WorkbookSourceWriteSettlement,
} from "../ports/WorkbookSourceWriteCoordination";
import type { WorkbookTimelineActionRuntimePort } from "../ports/WorkbookTimelineActionRuntimePort";
import type { WorkbookCommittedRecordPort } from "../query/WorkbookCommittedRecordPort";
import type { WorkbookReadScope } from "../query/WorkbookQueryRow";
import type {
  PendingReplayRecoveryRefusal,
  PendingReplayScope,
} from "./pending/workbookPendingQueue";
import type { WorkbookBatchOperationOwner } from "./WorkbookBatchOperationOwner";
import { WorkbookClientTransactionLedger } from "./WorkbookClientTransactionLedger";
import {
  createWorkbookConflictStore,
  type WorkbookConflictRegistration,
  type WorkbookConflictStore,
} from "./WorkbookConflictStore";
import type { WorkbookExplicitPatchOwner } from "./WorkbookExplicitPatchOwner";
import {
  WorkbookFeatureLifecycle,
  type WorkbookLifecycleContribution,
} from "./WorkbookFeatureLifecycle";
import { WorkbookIncidentAuthority } from "./WorkbookIncidentAuthority";
import {
  createWorkbookManagedPatchDriver,
  type WorkbookManagedPatchDriver,
  type WorkbookPatchAdmission,
  type WorkbookQueuedPatchRequest,
} from "./WorkbookManagedPatchDriver";
import {
  createWorkbookMutationDriverRegistry,
  type WorkbookMutationDriver,
  type WorkbookMutationDriverRegistration,
  type WorkbookMutationDriverRegistry,
  type WorkbookMutationOwnerEnvelope,
} from "./WorkbookMutationDriverRegistry";
import type {
  WorkbookMutationFeatureHost,
  WorkbookMutationFeatures,
} from "./WorkbookMutationFeatureAssembly";
import {
  createWorkbookMutationVersionComposition,
  entityViewSchemas,
  type WorkbookMutationVersionComposition,
} from "./WorkbookMutationVersionComposition";
import { WorkbookRecordReferenceChangeSignal } from "./WorkbookRecordReferenceChangeSignal";
import { WorkbookRetryScheduler } from "./WorkbookRetryScheduler";
import { WorkbookRuntimeLifecycle } from "./WorkbookRuntimeLifecycle";
import {
  type WorkbookSurfaceBatchApply,
  type WorkbookSurfaceBlockedEditDiscard,
  type WorkbookSurfaceRefresh,
  WorkbookSurfaceRegistry,
  type WorkbookSurfaceResolvedMutationApply,
} from "./WorkbookSurfaceRegistry";
import { WorkbookWriteCoordinator } from "./WorkbookWriteCoordinator";
import {
  createWorkbookCellWriteProjection,
  type WorkbookCellWriteSource,
  type WorkbookOperationCellWrites,
} from "./workbookCellWriteProjection";
import {
  buildWorkbookConflictResolutionPayload,
  type WorkbookConflictEntry,
  type WorkbookConflictResolutionKind,
  workbookConflictEntry,
} from "./workbookConflictModel";
import {
  createWorkbookMutationStatusObservation,
  type WorkbookMutationSnapshot,
  type WorkbookRefreshStatusFact,
  workbookIncidentAccessStatus,
} from "./workbookMutationStatusProjector";
import {
  createWorkbookPendingQueueRuntime,
  refreshBlocksWorkbookPendingRecord,
  type WorkbookPendingQueueRuntime,
} from "./workbookPendingReplayRuntime";
import {
  browserWorkbookRuntimeDependencies,
  type WorkbookRuntimeDependencies,
} from "./workbookRuntimePorts";

export type { WorkbookQueuedPatchRequest } from "./WorkbookManagedPatchDriver";
export type { WorkbookMutationSnapshot } from "./workbookMutationStatusProjector";

export type WorkbookSaveAnnouncement = {
  readonly sequence: number;
  readonly priority: "polite" | "assertive";
  readonly message: string;
};

export type WorkbookEditRecoveryActionResult =
  | { readonly ok: true }
  | {
      readonly ok: false;
      readonly reason:
        | PendingReplayRecoveryRefusal
        | "origin_refused"
        | "secure_id_unavailable";
    };

export type WorkbookConflictResolutionSettlement =
  | { readonly kind: "resolved" }
  | {
      readonly kind: "refreshed";
      readonly conflictToken: string;
      readonly message: string;
    }
  | {
      readonly kind: "failed";
      readonly conflictToken: string;
      readonly message: string;
    }
  | { readonly kind: "superseded" };

export type WorkbookConflictResolutionStart =
  | { readonly kind: "rejected"; readonly message: string }
  | {
      readonly kind: "admitted";
      readonly conflictToken: string;
      readonly completion: Promise<WorkbookConflictResolutionSettlement>;
    };

const emptyRefreshDebts: readonly string[] = Object.freeze([]);

/**
 * Shell-lifetime authority for Workbook mutation recovery and save state.
 *
 * The queue is scoped by incident and browser-tab client instance. Timeline
 * claims its exact queue envelopes through the registered Timeline driver,
 * while the managed-patch driver owns renderer-neutral Base-surface patches.
 * Both paths share the same FIFO, conflict gate, capacity, transport, retry
 * scheduling, transaction ledger, and save-state projection.
 */
export class WorkbookMutationRuntime {
  private timelineMutationOwner: Pick<
    WorkbookLifecycleContribution,
    "setAuthority" | "suspend" | "closeIncident" | "retire"
  > | null = null;
  private currentAuthorizationEpoch = 0;
  // The accepted authority under which the current epoch began. Re-establishing
  // the stream without a change of authority or an open replay hold keeps the
  // same authority lifetime.
  private epochAuthorityKey = "null";
  // Why queued replay is held (REQ-03-100). A session hold covers session or
  // incident access loss; only the collaboration owner's resume ends it, after
  // the stream and authority are re-established. An authority hold covers
  // uncertain incident authorization; accepting authority that admits writes
  // ends it.
  private readonly replayHolds = new Set<"session" | "authority">();
  /** The incident's authorization observation and its single authoritative read. */
  readonly incidentAuthority: WorkbookIncidentAuthority;
  private sessionIdentity: string | null = null;
  private incidentClosed = true;
  private acceptedAuthority: WorkbookMutationAuthority | null = null;
  private accountActor: string | null = null;
  private transitioningAuthority = false;
  private authoritySuspended = false;
  private readonly featureLifecycle: WorkbookFeatureLifecycle;
  private readonly versionPropagation: WorkbookMutationVersionComposition;
  private timelineActionAuthority:
    | ((authority: WorkbookMutationAuthority | null) => void)
    | null = null;
  private timelineMentionAuthority:
    | ((authority: WorkbookMutationAuthority | null) => void)
    | null = null;
  // Resuming mutation coordination does not revoke already accepted reads.
  private readAuthorityEpoch = 0;
  get recordReadScope(): WorkbookReadScope | null {
    const authority = this.acceptedAuthority;
    return authority?.role
      ? {
          actorId: authority.actorId,
          sessionIdentity: authority.sessionIdentity,
          incidentId: authority.incidentId,
          epoch: this.readAuthorityEpoch,
        }
      : null;
  }

  get authorizationEpoch(): number {
    return this.currentAuthorizationEpoch;
  }

  retainTimelineMutationOwner<
    T extends Pick<
      WorkbookLifecycleContribution,
      "setAuthority" | "suspend" | "closeIncident" | "retire"
    >,
  >(create: (ids: SecureTransactionIdPort) => T): T {
    if (!this.timelineMutationOwner) {
      if (this.retired) throw new Error("Workbook runtime is retired");
      this.timelineMutationOwner = create(this.transactionIds);
      this.timelineMutationOwner.setAuthority(this.acceptedAuthority);
      if (this.authoritySuspended) this.timelineMutationOwner.suspend();
    }
    return this.timelineMutationOwner as T;
  }

  private presentation: object | null = null;

  /** One committed presentation lease; it supplies effects, not authority. */
  attachPresentation(): {
    readonly release: () => void;
    readonly isCurrent: () => boolean;
  } {
    if (this.retired) return { release: () => {}, isCurrent: () => false };
    const lease = {};
    this.presentation = lease;
    return {
      isCurrent: () => !this.retired && this.presentation === lease,
      release: () => {
        if (this.presentation === lease) this.presentation = null;
      },
    };
  }

  /**
   * The incident observation as feature owners use it: freshness checks join
   * the single authoritative read, and denials report uncertainty under the
   * revision their work was dispatched in.
   */
  readonly ownerAuthority: WorkbookOwnerAuthorityPort = {
    observeCurrent: async (signal) => {
      if (this.retired) return null;
      const observed = await this.incidentAuthority.observeCurrent(signal);
      return observed && !this.retired ? this.acceptedAuthority : null;
    },
    revision: () => this.incidentAuthority.getSnapshot().revision,
    reportUncertain: (origin) => {
      if (!this.retired) void this.incidentAuthority.reportUncertain(origin);
    },
  };

  /**
   * Answers authorization recovery for the workbook's feature controllers from
   * the incident observation, so none of them writes authority back (D-6).
   */
  readonly authorizationRecovery: AuthorizationRecoveryPort = {
    recover: async (input) =>
      this.retired
        ? { kind: "cancelled" }
        : this.incidentAuthority.recover(input),
  };

  /** The authority under which an extension's work outlives its workspace. */
  readonly retainedAuthority: RetainedIncidentAuthority = {
    getSnapshot: () => ({
      phase: this.retired
        ? "retired"
        : this.authoritySuspended
          ? "suspended"
          : "current",
      role: this.acceptedAuthority?.role ?? null,
    }),
    begin: () =>
      this.retired || this.authoritySuspended
        ? null
        : workspaceDenialReport(this.ownerAuthority),
    subscribe: (listener) => this.subscribe(listener),
  };

  /** The application session's identity, one of the facts accepted authority composes. */
  setSessionIdentity(sessionIdentity: string | null): void {
    if (this.retired || this.sessionIdentity === sessionIdentity) return;
    const replaced = this.sessionIdentity !== null;
    this.sessionIdentity = sessionIdentity;
    // The observation belonged to the previous session.
    if (replaced) this.incidentAuthority.forget();
    this.composeAuthority();
  }

  /** Whether the incident is closed, from its version-fenced identity. */
  setIncidentClosed(closed: boolean): void {
    if (this.retired || this.incidentClosed === closed) return;
    this.incidentClosed = closed;
    this.composeAuthority();
  }

  // Uncertain authorization stays suspended until an observation settles it,
  // whatever other fact changes meanwhile (REQ-03-100).
  private composeAuthority(): void {
    const { phase, observation } = this.incidentAuthority.getSnapshot();
    if (phase === "checking" || phase === "retrying") return;
    this.setAuthority(
      observation?.userId && this.sessionIdentity !== null
        ? {
            actorId: observation.userId,
            sessionIdentity: this.sessionIdentity,
            incidentId: this.scope.incidentId,
            role: observation.role,
            closed: this.incidentClosed,
          }
        : null,
    );
  }

  retainSurfaceRefreshDebt(viewSchemaId: string): void {
    this.surfaces.invalidate(viewSchemaId);
  }

  /** The owners whose admitted work writes cells outside the queue. */
  private cellWriteOperations(): readonly WorkbookOperationCellWrites[] {
    return [this.batches, this.explicitPatches];
  }

  hasPendingGridWrite(recordId: string): boolean {
    return (
      !this.retired &&
      this.pendingRuntime.model
        .snapshot()
        .units.some(
          (unit) =>
            unit.source === "autosave" &&
            unit.kind === "patch" &&
            unit.recordId === recordId,
        )
    );
  }

  surfaceRefreshDebts(): readonly string[] {
    return this.recordReadScope !== null
      ? this.surfaces.refreshDebts()
      : emptyRefreshDebts;
  }

  async refreshSurface(viewSchemaId: string): Promise<void> {
    if (this.recordReadScope !== null)
      await this.surfaces.refresh(viewSchemaId);
  }

  get retired(): boolean {
    return this.lifecycle.disposed || this.entityLifetimeRetired;
  }

  /**
   * Whether an authority suspension conceals the incident's owners until an
   * accepted observation restores them. Presentation that would treat a
   * concealed item as removed reads this instead (REQ-03-100).
   */
  isAuthoritySuspended(): boolean {
    return this.authoritySuspended && !this.retired;
  }

  private timelineActions: WorkbookTimelineActionRuntimePort | null = null;
  private timelineMentionOperations: WorkbookTimelineActionRuntimePort | null =
    null;
  readonly ordinaryCreate: WorkbookOrdinaryCreateOwner;
  readonly batches: WorkbookBatchOperationOwner;
  readonly noteCreate: WorkbookNoteCreateOwner;
  readonly noteAssociations: WorkbookNoteAssociationOwner;
  readonly coordinationCreate: WorkbookCoordinationCreateOwner;
  readonly contextualCreate: WorkbookContextualTaskDecisionCreateOwner;
  readonly evidenceAttachments: WorkbookEvidenceAttachmentOwner;
  readonly timelineFiles: WorkbookTimelineFileOwner;
  readonly anchoredEvidence: WorkbookAnchoredEvidenceOwner;
  readonly assessmentAuthoring: WorkbookAssessmentAuthoringOwner;
  readonly partyLinks: WorkbookPartyLinkOperationOwner;
  readonly explicitPatches: WorkbookExplicitPatchOwner;
  readonly inspectorDrafts = new WorkbookInspectorDraftStore();
  private readonly localEditorDrafts = new Map<
    string,
    WorkbookLocalDraftStore
  >();

  localDraftsForSurface(viewSchemaId: string): WorkbookLocalDraftStore {
    let drafts = this.localEditorDrafts.get(viewSchemaId);
    if (drafts === undefined) {
      drafts = new WorkbookLocalDraftStore();
      this.localEditorDrafts.set(viewSchemaId, drafts);
    }
    return drafts;
  }
  readonly taskDrafts = new TaskLifecycleDraftStore();
  /** Stale marks for the Referenced by region; never a mutation owner. */
  readonly recordReferences = new WorkbookRecordReferenceChangeSignal();
  readonly sessionNavigation: WorkbookSessionNavigation;
  readonly scope: PendingReplayScope;
  readonly history: WorkbookRecordHistoryOwner;
  readonly entityMerge: WorkbookEntityMergeOwner;
  readonly decisionSupersession: WorkbookDecisionSupersessionOwner;
  readonly indicatorLifecycle: WorkbookIndicatorLifecycleOwner;
  readonly indicatorObservations: WorkbookObservationOwner;
  readonly indicatorCreate: WorkbookIndicatorCreateOwner;
  readonly indicatorRecords: WorkbookCommittedRecordPort;
  private readonly writeCoordinator: WorkbookWriteCoordinator;
  private readonly transactionIds: SecureTransactionIdPort;
  private readonly pendingRuntime: WorkbookPendingQueueRuntime;
  private readonly pendingMutationPort: WorkbookPendingMutationPort;
  private readonly conflicts: WorkbookConflictStore;
  private readonly drivers: WorkbookMutationDriverRegistry;
  private readonly ledger: WorkbookClientTransactionLedger;
  private readonly lifecycle: WorkbookRuntimeLifecycle;
  readonly gridDrafts = new WorkbookGridDraftStore();
  readonly chosenUserNames = new WorkbookChosenUserNames();
  /** Unsaved work per committed cell, for every surface's cell-state port. */
  readonly cellWrites: WorkbookCellWriteSource;
  private readonly managedPatches: WorkbookManagedPatchDriver;
  private readonly retryScheduler: WorkbookRetryScheduler;
  private readonly surfaces: WorkbookSurfaceRegistry;
  private readonly refreshStatusBySheet = new Map<
    string,
    WorkbookRefreshStatusFact
  >();
  private explicitInFlightCount = 0;
  private readonly observeStatus = createWorkbookMutationStatusObservation();
  private refreshStatusFacts: readonly WorkbookRefreshStatusFact[] = [];
  private entityLifetimeRetired = false;
  private snapshot: WorkbookMutationSnapshot;
  private saveAnnouncement: WorkbookSaveAnnouncement | null = null;
  private announcementSequence = 0;
  private announcedSequence = 0;
  private announcedRejections: ReadonlySet<string> = new Set();

  constructor(
    scope: PendingReplayScope,
    transactionIds: SecureTransactionIdPort,
    pendingMutationPort: WorkbookPendingMutationPort,
    assemble: (host: WorkbookMutationFeatureHost) => WorkbookMutationFeatures,
    dependencies: WorkbookRuntimeDependencies = browserWorkbookRuntimeDependencies,
  ) {
    this.sessionNavigation = new WorkbookSessionNavigation(scope.incidentId);
    this.scope = { ...scope };
    this.transactionIds = transactionIds;
    this.pendingMutationPort = pendingMutationPort;
    this.pendingRuntime = createWorkbookPendingQueueRuntime(this.scope);
    this.conflicts = createWorkbookConflictStore();
    this.cellWrites = createWorkbookCellWriteProjection({
      facts: () => this.pendingRuntime.model.cellWriteFacts(),
      conflicts: () => this.conflicts.entries(),
      operations: () => this.cellWriteOperations(),
      subscribe: (listener) => {
        const queue = this.pendingRuntime.model.subscribe(listener);
        const conflicts = this.conflicts.subscribe(listener);
        return () => {
          queue();
          conflicts();
        };
      },
    });
    this.drivers = createWorkbookMutationDriverRegistry();
    this.ledger = new WorkbookClientTransactionLedger();
    this.lifecycle = new WorkbookRuntimeLifecycle(dependencies.scheduler);
    this.writeCoordinator = new WorkbookWriteCoordinator(
      dependencies.scheduler,
    );
    this.retryScheduler = new WorkbookRetryScheduler(dependencies.scheduler);
    this.incidentAuthority = new WorkbookIncidentAuthority(
      scope.incidentId,
      dependencies.authorization ?? null,
      dependencies,
      {
        uncertain: () => this.holdReplay(["authority"], true),
        observed: () => this.composeAuthority(),
      },
    );
    // The footer status follows the observation's phase (Design §10.1).
    this.lifecycle.retainCleanup(
      this.incidentAuthority.subscribe(() => this.emit()),
    );
    this.lifecycle.retainCleanup(
      this.pendingRuntime.model.subscribe(() =>
        this.writeCoordinator.notifyChanged(),
      ),
    );
    this.lifecycle.retainCleanup(
      this.conflicts.subscribe(() => this.writeCoordinator.notifyChanged()),
    );
    this.surfaces = new WorkbookSurfaceRegistry((viewSchemaId) => {
      if (!this.surfaces.requiresRefresh(viewSchemaId))
        this.batches.surfaceRefreshed(viewSchemaId);
      this.emit();
    });
    const runtime = this;
    const features = assemble({
      scope: this.scope,
      transactionIds,
      authority: this.ownerAuthority,
      get retired() {
        return runtime.retired;
      },
      get recordReadScope() {
        return runtime.recordReadScope;
      },
      pending: this.pendingRuntime,
      conflicts: this.conflicts,
      drivers: this.drivers,
      surfaces: this.surfaces,
      recordReferences: this.recordReferences,
      taskDrafts: this.taskDrafts,
      entityWrites: this.writeCoordinator.entityWrites,
      get timelineActions() {
        return runtime.timelineActions;
      },
      get timelineMentionOperations() {
        return runtime.timelineMentionOperations;
      },
      coordinateSourceWrites: (...args) => this.coordinateSourceWrites(...args),
      beginEntityWrite: (target) => this.beginEntityWrite(target),
      reserveEntityWrite: (target) => this.reserveEntityWrite(target),
      acceptEntityVersion: (id, version) =>
        this.acceptEntityVersion(id, version),
      coordinateEntityMerge: (review, signal) =>
        this.coordinateEntityMerge(review, signal),
      coordinateDecisionSupersession: (review, signal) =>
        this.coordinateDecisionSupersession(review, signal),
      coordinateIndicatorLifecycle: (draft, signal) =>
        this.coordinateIndicatorLifecycle(draft, signal),
      timelineActionBlocksRecord: (id) => this.timelineActionBlocksRecord(id),
      rememberClientTransaction: (id) => this.rememberClientTransaction(id),
      resolveSocketClientTxn: (id) => this.resolveSocketClientTxn(id),
      registerConflict: (input) => this.registerConflict(input),
      requestDrain: () => this.requestDrain(),
    });
    this.evidenceAttachments = features.evidenceAttachments;
    this.timelineFiles = features.timelineFiles;
    this.anchoredEvidence = features.anchoredEvidence;
    this.ordinaryCreate = features.ordinaryCreate;
    this.noteAssociations = features.noteAssociations;
    this.noteCreate = features.noteCreate;
    this.coordinationCreate = features.coordinationCreate;
    this.contextualCreate = features.contextualCreate;
    this.assessmentAuthoring = features.assessmentAuthoring;
    this.explicitPatches = features.explicitPatches;
    this.partyLinks = features.partyLinks;
    this.entityMerge = features.entityMerge;
    this.decisionSupersession = features.decisionSupersession;
    this.indicatorCreate = features.indicatorCreate;
    this.indicatorObservations = features.indicatorObservations;
    this.indicatorLifecycle = features.indicatorLifecycle;
    this.history = features.history;
    this.batches = features.batches;
    this.indicatorRecords = createIndicatorCommittedRecords({
      lifecycle: features.indicatorLifecycle,
      observations: features.indicatorObservations,
      create: features.indicatorCreate,
      history: features.history,
    });
    this.versionPropagation = createWorkbookMutationVersionComposition(
      features,
      {
        actions: () => this.timelineActions,
        mentions: () => this.timelineMentionOperations,
      },
    );
    this.featureLifecycle = new WorkbookFeatureLifecycle(features, {
      actions: {
        get unsettledMutationCount() {
          return runtime.timelineActions?.unsettledMutationCount ?? 0;
        },
        setAuthority: (authority) => this.timelineActionAuthority?.(authority),
        suspend: () => this.timelineActions?.suspend(),
        closeIncident: () => this.timelineActions?.closeIncident(),
        retire: () => this.timelineActions?.retire(),
      },
      mentions: {
        get unsettledMutationCount() {
          return runtime.timelineMentionOperations?.unsettledMutationCount ?? 0;
        },
        setAuthority: (authority) => this.timelineMentionAuthority?.(authority),
        suspend: () => this.timelineMentionOperations?.suspend(),
        closeIncident: () => this.timelineMentionOperations?.closeIncident(),
        retire: () => this.timelineMentionOperations?.retire(),
      },
      mutations: {
        // The shared queue already accounts for Timeline row mutations.
        unsettledMutationCount: 0,
        // Pending dispatch stays with the queue; source authoring has its own view.
        setAuthority: (authority) =>
          this.timelineMutationOwner?.setAuthority(authority),
        suspend: () => this.timelineMutationOwner?.suspend(),
        closeIncident: () => this.timelineMutationOwner?.closeIncident(),
        retire: () => this.timelineMutationOwner?.retire(),
      },
    });
    this.pendingRuntime.model.setDispatchGuard(
      (unit) =>
        this.batches.allowsPending(unit) &&
        (unit.recordId === null ||
          !this.explicitPatches.holdsQueuedWrites(unit.recordId)),
    );
    this.managedPatches = createWorkbookManagedPatchDriver({
      clock: dependencies.clock,
      conflicts: this.conflicts,
      drivers: this.drivers,
      drafts: this.gridDrafts,
      records: this.explicitPatches,
      authority: this.ownerAuthority,
      emit: () => this.emit(),
      executeMutation: (input) => this.dispatchPendingMutation(input),
      ledger: this.ledger,
      operations: () => this.cellWriteOperations(),
      pendingRuntime: this.pendingRuntime,
      requestDrain: () => this.requestDrain(),
      retryScheduler: this.retryScheduler,
      scope: this.scope,
      surfaces: this.surfaces,
      transactionIds,
    });
    const managedDriverRegistration = this.drivers.register(
      this.managedPatches,
    );
    if (!managedDriverRegistration.accepted) {
      throw new Error("managed-patch mutation driver registration failed");
    }
    this.snapshot = this.calculateSnapshot();
    this.lifecycle.retainCleanup(managedDriverRegistration.unregister);
    this.lifecycle.retainCleanup(
      this.featureLifecycle.subscribe(() => this.emit(), {
        batches: () => this.requestDrain(),
        explicitPatches: () => {
          this.gridDrafts.setAuthority(
            this.explicitPatches.getSnapshot().authority,
          );
          this.inspectorDrafts.setAuthority(
            this.explicitPatches.getSnapshot().authority,
          );
        },
        history: () => this.versionPropagation.historyChanged(),
        decisionSupersession: () => this.versionPropagation.decisionChanged(),
      }),
    );
  }

  retainTimelineActions<T extends WorkbookTimelineActionRuntimePort>(
    create: (
      ids: SecureTransactionIdPort,
      authority: WorkbookOwnerAuthorityPort,
    ) => T,
    applyAuthority: (
      owner: T,
      authority: WorkbookMutationAuthority | null,
    ) => void,
  ): T {
    if (!this.timelineActions) {
      if (this.retired) throw new Error("Workbook runtime is retired");
      const owner = create(this.transactionIds, this.ownerAuthority);
      this.timelineActions = owner;
      this.timelineActionAuthority = (authority) =>
        applyAuthority(owner, authority);
      this.lifecycle.retainCleanup(owner.subscribe(() => this.emit()));
      this.timelineActionAuthority(this.acceptedAuthority);
      this.writeCoordinator.notifyChanged();
    }
    return this.timelineActions as T;
  }

  retainTimelineMentionOperations<T extends WorkbookTimelineActionRuntimePort>(
    create: (
      ids: SecureTransactionIdPort,
      authority: WorkbookOwnerAuthorityPort,
    ) => T,
    applyAuthority: (
      owner: T,
      authority: WorkbookMutationAuthority | null,
    ) => void,
  ): T {
    if (!this.timelineMentionOperations) {
      if (this.retired) throw new Error("Workbook runtime is retired");
      const owner = create(this.transactionIds, this.ownerAuthority);
      this.timelineMentionOperations = owner;
      this.timelineMentionAuthority = (authority) =>
        applyAuthority(owner, authority);
      this.lifecycle.retainCleanup(owner.subscribe(() => this.emit()));
      this.timelineMentionAuthority(this.acceptedAuthority);
      this.writeCoordinator.notifyChanged();
    }
    return this.timelineMentionOperations as T;
  }

  observeTimelineVersion(recordId: string, rowVersion: number): void {
    this.versionPropagation.observeTimelineVersion(recordId, rowVersion);
  }

  timelineActionBlocksRecord(recordId: string, excludeFile = false): boolean {
    return (
      (!excludeFile && this.timelineFiles.blocksRecord(recordId)) ||
      (this.timelineActions?.blocksRecord(recordId) ?? false) ||
      (this.timelineMentionOperations?.blocksRecord(recordId) ?? false)
    );
  }

  private async coordinateIndicatorLifecycle(
    draft: LifecycleDraft,
    signal: AbortSignal,
  ): Promise<boolean> {
    return this.writeCoordinator.wait<boolean>(signal, false, () => {
      const pending = this.pendingRuntime.model.snapshot();
      if (pending.authPaused || pending.halted || pending.overflow)
        return { kind: "completed", value: false };
      const related = this.history
        .getSnapshot()
        .filter((entry) => entry.attempt.subject.recordId === draft.recordId);
      if (related.some((entry) => entry.phase === "uncertain"))
        return { kind: "completed", value: false };
      if (
        !pending.units.some((unit) => unit.recordId === draft.recordId) &&
        !related.some(
          (entry) =>
            entry.transportPending ||
            entry.phase === "preparing" ||
            entry.phase === "submitting" ||
            (entry.receipt && entry.reconciliation !== "complete"),
        )
      ) {
        const version =
          this.history.latestVersion(draft.recordId) ?? draft.baseRowVersion;
        return {
          kind: "completed",
          value: true,
          accept: () =>
            this.indicatorLifecycle.acceptVersion(draft.recordId, version),
        };
      }
      return { kind: "waiting" };
    });
  }

  beginDecisionWrite(recordIds: readonly string[]): (() => void) | null {
    if (
      this.entityLifetimeRetired ||
      this.lifecycle.disposed ||
      recordIds.some((id) => this.decisionSupersession.blocksRecord(id))
    )
      return null;
    return this.writeCoordinator.reserveDecision(recordIds);
  }

  private async coordinateDecisionSupersession(
    review: DecisionSupersessionReview,
    signal: AbortSignal,
  ): Promise<boolean> {
    const ids = [review.target.recordId, review.replacement.recordId];
    return this.writeCoordinator.wait<boolean>(signal, false, () => {
      const queue = this.pendingRuntime.model.snapshot();
      const queued = queue.units.some((unit) =>
        ids.includes(unit.recordId ?? ""),
      );
      if (
        queued &&
        (queue.authPaused ||
          queue.halted ||
          queue.overflow ||
          queue.sameFieldConflicts.length ||
          this.conflicts.entries().length)
      )
        return { kind: "completed", value: false };
      const history = this.history
        .getSnapshot()
        .filter((entry) => ids.includes(entry.attempt.subject.recordId));
      if (history.some((entry) => entry.phase === "uncertain"))
        return { kind: "completed", value: false };
      const earlier = history.some(
        (entry) =>
          entry.transportPending ||
          entry.phase === "preparing" ||
          entry.phase === "submitting",
      );
      const direct = [...this.writeCoordinator.decisionWrites.values()].some(
        (records) => records.some((id) => ids.includes(id)),
      );
      if (!queued && !earlier && !direct) {
        const versions = ids.map((id) => this.history.latestVersion(id) ?? 0);
        return {
          kind: "completed",
          value: true,
          accept: () => {
            for (const [index, id] of ids.entries())
              this.decisionSupersession.acceptVersion(id, versions[index] ?? 0);
          },
        };
      }
      return { kind: "waiting" };
    });
  }

  async coordinateSourceWrites(
    recordId: string,
    signal: AbortSignal,
    viewSchemaId: string,
    reservation?: WorkbookSourceWriteReservation,
  ): Promise<WorkbookSourceWriteSettlement> {
    return this.writeCoordinator.wait<WorkbookSourceWriteSettlement>(
      signal,
      { kind: "cancelled" },
      () => {
        const explicitState = this.explicitPatches.sourceWriteState(
          recordId,
          reservation?.explicitPatchId,
        );
        if (explicitState === "uncertain")
          return {
            kind: "completed",
            value: { kind: "blocked", reason: "uncertain_source" },
          };
        const queue = this.pendingRuntime.model.snapshot();
        if (
          this.timelineActionBlocksRecord(
            recordId,
            reservation?.fileOwner === "timeline",
          ) ||
          (reservation?.fileOwner !== "evidence" &&
            this.evidenceAttachments.blocksRecord(recordId)) ||
          (!reservation?.noteAssociation &&
            this.noteAssociations.blocksRecord(recordId)) ||
          this.batches.blocksRecord(recordId) ||
          this.entityMerge.blocksRecord(recordId) ||
          this.decisionSupersession.blocksRecord(recordId) ||
          this.partyLinks.blocksRecord(
            recordId,
            reservation?.partyReservationId,
          ) ||
          (viewSchemaId === hostsViewSchemaId &&
            this.batches.blocksEntityType("host")) ||
          (viewSchemaId === identitiesViewSchemaId &&
            this.batches.blocksEntityType("identity")) ||
          queue.authPaused ||
          queue.halted ||
          queue.overflow ||
          queue.sameFieldConflicts.length ||
          this.conflicts
            .entries()
            .some((entry) => entry.conflict.record_id === recordId)
        )
          return {
            kind: "completed",
            value: { kind: "blocked", reason: "pending_recovery" },
          };
        const history = this.history
          .getSnapshot()
          .filter((entry) => entry.attempt.subject.recordId === recordId);
        if (history.some((entry) => entry.phase === "uncertain"))
          return {
            kind: "completed",
            value: { kind: "blocked", reason: "uncertain_source" },
          };
        const direct =
          [...this.writeCoordinator.entityWrites.values()].some(
            (target) =>
              target.recordIds.includes(recordId) ||
              (viewSchemaId === hostsViewSchemaId &&
                target.unknownEntityType === "host") ||
              (viewSchemaId === identitiesViewSchemaId &&
                target.unknownEntityType === "identity"),
          ) ||
          [...this.writeCoordinator.decisionWrites.values()].some((ids) =>
            ids.includes(recordId),
          );
        const pending =
          explicitState === "pending" ||
          queue.units.some((unit) => unit.recordId === recordId) ||
          direct ||
          history.some(
            (entry) =>
              entry.transportPending ||
              entry.phase === "preparing" ||
              entry.phase === "submitting",
          );
        if (!pending) {
          return {
            kind: "completed",
            value: {
              kind: "settled" as const,
              minimumRowVersion: Math.max(
                this.history.latestVersion(recordId) ?? 0,
                this.explicitPatches.latestVersion(recordId) ?? 0,
                this.assessmentAuthoring.latestVersion(recordId) ?? 0,
                this.decisionSupersession.latestVersion(recordId) ?? 0,
                this.indicatorRecords.latestVersion(recordId) ?? 0,
              ),
            },
            accept: () => {
              if (reservation?.explicitPatchId)
                this.explicitPatches.markCoordinated(
                  reservation.explicitPatchId,
                );
            },
          };
        }
        return { kind: "waiting" };
      },
    );
  }

  /** Pending autosave readiness, independent of save labels and React projections. */
  waitForPendingRecordIdle({
    recordId,
    viewSchemaId,
    signal,
  }: {
    readonly recordId: string;
    readonly viewSchemaId: string;
    readonly signal: AbortSignal;
  }): Promise<"idle" | "blocked" | "cancelled"> {
    const authorityEpoch = this.authorizationEpoch;
    return this.writeCoordinator.wait<"idle" | "blocked" | "cancelled">(
      signal,
      "cancelled",
      () => {
        if (this.retired || this.authorizationEpoch !== authorityEpoch)
          return { kind: "completed", value: "cancelled" };
        const queue = this.pendingRuntime.model.snapshot();
        if (
          queue.authPaused ||
          queue.halted ||
          queue.overflow ||
          queue.sameFieldConflicts.length ||
          this.conflicts
            .entries()
            .some((entry) => entry.origin.viewSchemaId === viewSchemaId)
        )
          return { kind: "completed", value: "blocked" };
        if (
          queue.units.some((unit) => unit.recordId === recordId) ||
          refreshBlocksWorkbookPendingRecord(this.pendingRuntime, recordId)
        )
          return { kind: "waiting" };
        return { kind: "completed", value: "idle" };
      },
    );
  }

  async coordinateHistory(
    recordId: string,
    signal: AbortSignal,
  ): Promise<number | null> {
    return this.writeCoordinator.wait<number | null>(signal, null, () => {
      const queue = this.pendingRuntime.model.snapshot();
      if (
        queue.authPaused ||
        queue.halted ||
        queue.overflow ||
        queue.sameFieldConflicts.length ||
        this.conflicts.entries().length
      )
        return { kind: "completed", value: null };
      if (!queue.units.some((unit) => unit.recordId === recordId))
        return {
          kind: "completed",
          value: this.history.latestVersion(recordId),
        };
      return { kind: "waiting" };
    });
  }

  beginEntityWrite(
    target: EntityRecordWriteTarget,
    recoveryBatchId?: string,
  ): (() => void) | null {
    const entityType = target.entityType ?? target.unknownEntityType;
    if (
      target.recordIds.some((id) =>
        this.batches.blocksRecord(id, recoveryBatchId),
      ) ||
      (entityType && this.batches.blocksEntityType(entityType))
    )
      return null;
    return this.reserveEntityWrite(target);
  }
  private reserveEntityWrite(
    target: EntityRecordWriteTarget,
  ): (() => void) | null {
    if (
      this.entityLifetimeRetired ||
      this.lifecycle.disposed ||
      target.recordIds.some((id) => this.entityMerge.blocksRecord(id)) ||
      (target.unknownEntityType &&
        this.entityMerge.blocksEntityType(target.unknownEntityType))
    )
      return null;
    return this.writeCoordinator.reserveEntity(target, () =>
      this.batches.wake(),
    );
  }

  acceptEntityVersion(recordId: string, version: number): void {
    if (this.entityLifetimeRetired) return;
    this.versionPropagation.acceptEntityVersion(recordId, version);
  }

  private async coordinateEntityMerge(
    review: EntityMergeReview,
    signal: AbortSignal,
  ): Promise<boolean> {
    const ids = [review.survivor.recordId, review.loser.recordId];
    return this.writeCoordinator.wait<boolean>(signal, false, () => {
      const queue = this.pendingRuntime.model.snapshot();
      const queued = queue.units.some((unit) =>
        ids.includes(unit.recordId ?? ""),
      );
      if (
        queued &&
        (queue.authPaused ||
          queue.halted ||
          queue.overflow ||
          queue.sameFieldConflicts.length ||
          this.conflicts.entries().length)
      )
        return { kind: "completed", value: false };
      const history = this.history
        .getSnapshot()
        .filter((entry) => ids.includes(entry.attempt.subject.recordId));
      if (history.some((entry) => entry.phase === "uncertain"))
        return { kind: "completed", value: false };
      const earlierHistory = history.some(
        (entry) =>
          entry.transportPending ||
          entry.phase === "preparing" ||
          entry.phase === "submitting",
      );
      const direct = [...this.writeCoordinator.entityWrites.values()].some(
        (target) =>
          target.recordIds.some((id) => ids.includes(id)) ||
          target.unknownEntityType === review.entityType,
      );
      if (!queued && !earlierHistory && !direct)
        return { kind: "completed", value: true };
      return { kind: "waiting" };
    });
  }

  pendingQueue(): WorkbookPendingQueueRuntime {
    return this.pendingRuntime;
  }

  getSnapshot = (): WorkbookMutationSnapshot => this.snapshot;
  getPendingRecoverySnapshot = () =>
    this.pendingRuntime.model.pendingUnitFacts();

  private calculateSnapshot(): WorkbookMutationSnapshot {
    return this.observeStatus({
      conflicts: this.conflicts.entries(),
      explicitInFlightCount:
        this.explicitInFlightCount +
        this.featureLifecycle.unsettledMutationCount,
      queue: this.pendingRuntime.model.statusFacts(),
      refreshes: this.refreshStatusFacts,
      refreshDebts: this.surfaceRefreshDebts(),
      authorityEpoch: this.authorizationEpoch,
      incidentAccess: workbookIncidentAccessStatus(
        this.incidentAuthority.getSnapshot().phase,
      ),
      authorityHeldOnly:
        this.replayHolds.has("authority") && !this.replayHolds.has("session"),
    });
  }

  subscribe = (listener: () => void): (() => void) =>
    this.lifecycle.subscribe(listener);

  getRefreshRecoverySnapshot = (): readonly string[] =>
    this.surfaceRefreshDebts();

  /** Read-only capability passed into presentation, without mutation commands. */
  readonly statusSource = {
    subscribe: this.subscribe,
    getSnapshot: this.getSnapshot,
  };

  registerDriver(
    driver: WorkbookMutationDriver,
  ): WorkbookMutationDriverRegistration {
    return this.drivers.register(driver);
  }

  claimMutationUnit(
    unitId: string,
    envelope: WorkbookMutationOwnerEnvelope,
  ): void {
    this.drivers.claim(unitId, envelope);
  }

  releaseMutationUnit(unitId: string): void {
    this.drivers.release(unitId);
  }

  rememberClientTransaction(clientTxnId: string): void {
    this.ledger.remember(clientTxnId);
  }

  dispatchPendingMutation(
    input: Parameters<WorkbookPendingMutationPort["execute"]>[0],
  ): ReturnType<WorkbookPendingMutationPort["execute"]> {
    if (this.retired)
      return Promise.resolve({
        kind: "rejected",
        failure: {
          kind: "authorization_lost",
          message: "This workbook session has ended.",
        },
      });
    this.ledger.remember(input.unit.clientTxnId);
    return this.pendingMutationPort.execute(input).then((outcome) => {
      if (this.retired) return outcome;
      if (outcome.kind === "accepted")
        this.versionPropagation.acceptedPendingMutation(
          input.unit.id,
          outcome.value,
        );
      return outcome;
    });
  }

  scheduleRetry(delayMilliseconds: number): boolean {
    return this.retryScheduler.schedule(delayMilliseconds, () =>
      this.requestDrain(),
    );
  }

  registerSurface(
    viewSchemaId: string,
    refresh: WorkbookSurfaceRefresh,
    applyResolvedMutation?: WorkbookSurfaceResolvedMutationApply,
    discardBlockedEdit?: WorkbookSurfaceBlockedEditDiscard,
    applyBatch?: WorkbookSurfaceBatchApply,
  ): () => void {
    return this.surfaces.register(
      viewSchemaId,
      refresh,
      applyResolvedMutation,
      discardBlockedEdit,
      applyBatch,
    );
  }

  private beginConflictSubmission(): () => void {
    this.explicitInFlightCount += 1;
    this.emit();
    let finished = false;
    return () => {
      if (finished) return;
      finished = true;
      this.explicitInFlightCount = Math.max(0, this.explicitInFlightCount - 1);
      this.emit();
    };
  }

  notifyPendingChanged(): void {
    this.emit();
  }

  beginRefreshStatus(sheetRef: SheetRef): () => void {
    const key = sheetRefKey(sheetRef);
    const previous = this.refreshStatusBySheet.get(key);
    this.refreshStatusBySheet.set(key, {
      sheetRef,
      count: (previous?.count ?? 0) + 1,
    });
    this.refreshStatusFacts = Object.freeze(
      Array.from(this.refreshStatusBySheet.values()),
    );
    this.emit();
    let finished = false;
    return () => {
      if (finished) return;
      finished = true;
      const count = (this.refreshStatusBySheet.get(key)?.count ?? 1) - 1;
      if (count === 0) this.refreshStatusBySheet.delete(key);
      else this.refreshStatusBySheet.set(key, { sheetRef, count });
      this.refreshStatusFacts = Object.freeze(
        Array.from(this.refreshStatusBySheet.values()),
      );
      this.emit();
    };
  }

  enqueuePatch(request: WorkbookQueuedPatchRequest): WorkbookPatchAdmission {
    if (this.indicatorLifecycle.blocksRecord(request.recordId))
      return {
        kind: "rejected_mutation",
        message:
          "This Indicator has a pending interval. Recover it in Indicator intervals before editing.",
      };
    if (
      this.explicitPatches.blocksRecord(request.recordId) ||
      this.partyLinks.blocksRecord(request.recordId) ||
      this.timelineFiles.blocksRecord(request.recordId) ||
      this.evidenceAttachments.blocksRecord(request.recordId)
    )
      return {
        kind: "rejected_mutation",
        message:
          "This record has a pending operation. Recover the original change before editing.",
      };
    if (this.entityMerge.blocksRecord(request.recordId))
      return {
        kind: "rejected_mutation",
        message:
          "This record has a pending merge. Open Recovery to recover it before editing.",
      };
    if (
      request.viewSchemaId === decisionViewId &&
      this.decisionSupersession.blocksRecord(request.recordId)
    )
      return {
        kind: "rejected_mutation",
        message:
          "This Decision has a pending supersession. Open Recovery to recover it before editing.",
      };
    return this.managedPatches.enqueue(request);
  }

  /**
   * The analyst discarded a cell's edit: its draft goes, and with it a value
   * the full queue refused or the server rejected. A rejected value leaves the
   * halted write, and replay resumes once that write holds no other.
   */
  discardGridEdit(cell: WorkbookGridDraftIdentity): void {
    this.gridDrafts.discard(cell);
    this.managedPatches.discardUnsaved(cell);
  }

  updateConflictDraft(key: string, mergedDraft: string): void {
    if (this.conflicts.updateDraft(key, mergedDraft)) this.emit();
  }

  registerConflict({
    draftRevisions,
    sheetRef,
    conflict,
    compoundOperationId,
    batchOperationId,
    focusOrigin,
    focusKey = null,
    refresh,
    rowLabel,
    surfaceLabel,
    viewSchemaId,
  }: WorkbookConflictRegistration): WorkbookConflictEntry {
    const entry = this.conflicts.register({
      draftRevisions,
      sheetRef,
      conflict,
      compoundOperationId,
      batchOperationId,
      focusOrigin,
      focusKey,
      refresh,
      rowLabel,
      surfaceLabel,
      viewSchemaId,
    });
    this.emit();
    return entry;
  }

  clearConflict(key: string): void {
    const conflict = this.conflicts.clear(key);
    if (conflict !== undefined) {
      this.managedPatches.acknowledgeConflict(conflict);
      const drafts = this.localEditorDrafts.get(conflict.origin.viewSchemaId);
      if (drafts)
        for (const [key, revision] of conflict.draftRevisions ?? []) {
          if (drafts.revision(key) === revision) drafts.remove(key);
        }
    }
    this.pendingRuntime.model.clearSameFieldConflict(key);
    this.emit();
    this.requestDrain();
  }

  async retryBlockedEdit(): Promise<WorkbookEditRecoveryActionResult> {
    const halted = this.pendingRuntime.model.snapshot().halted;
    if (halted === null) return { ok: false, reason: "not_halted" };
    let transactionId: string;
    try {
      transactionId = this.transactionIds.create("workbook-recovery");
    } catch {
      return { ok: false, reason: "secure_id_unavailable" };
    }
    const result = this.pendingRuntime.model.retryHaltedWithNewClientTxnId(
      halted.unit_id,
      transactionId,
    );
    if (!result.recovered) {
      return { ok: false, reason: result.reason };
    }
    this.emit();
    this.requestDrain();
    return { ok: true };
  }

  async discardBlockedEdit(): Promise<WorkbookEditRecoveryActionResult> {
    const queue = this.pendingRuntime.model.snapshot();
    const halted = queue.halted;
    if (halted === null) return { ok: false, reason: "not_halted" };
    const haltedUnit = queue.units.find((unit) => unit.id === halted.unit_id);
    const surfaceDiscard =
      haltedUnit === undefined
        ? null
        : this.surfaces.discardBlockedEdit(haltedUnit.viewSchemaId);
    if (surfaceDiscard !== null) {
      if (!(await surfaceDiscard(halted.unit_id))) {
        return { ok: false, reason: "origin_refused" };
      }
      this.emit();
      this.requestDrain();
      return { ok: true };
    }
    const result = this.pendingRuntime.model.discardHaltedUnit(halted.unit_id);
    if (!result.recovered) {
      return { ok: false, reason: result.reason };
    }
    const meta = this.managedPatches.discard(result.unit);
    this.emit();
    if (meta !== undefined) await this.surfaces.refresh(meta.viewSchemaId);
    this.requestDrain();
    return { ok: true };
  }

  beginConflictResolution({
    apiBase,
    key,
    resolutionKind,
  }: {
    readonly apiBase?: string | undefined;
    readonly key: string;
    readonly resolutionKind: WorkbookConflictResolutionKind;
  }): WorkbookConflictResolutionStart {
    const entry = this.conflicts.get(key);
    if (entry === undefined)
      return {
        kind: "rejected",
        message: "The conflict is no longer available.",
      };
    if (entry.compoundOperationId && resolutionKind !== "keep_saved")
      return {
        kind: "rejected",
        message:
          "Choose Keep saved, then review and save the whole change. It cannot be applied in part.",
      };
    const releaseRecord =
      entry.origin.viewSchemaId === decisionViewId
        ? this.beginDecisionWrite([entry.conflict.record_id])
        : this.beginEntityWrite(
            { recordIds: [entry.conflict.record_id] },
            entry.batchOperationId,
          );
    if (releaseRecord === null)
      return {
        kind: "rejected",
        message:
          "Finish the earlier batch or merge before resolving this edit.",
      };
    let transactionId: string;
    try {
      transactionId = this.transactionIds.create(
        "workbook-conflict-resolution",
      );
    } catch {
      releaseRecord();
      return {
        kind: "rejected",
        message: "A secure request could not be created. Nothing was sent.",
      };
    }
    const body = buildWorkbookConflictResolutionPayload({
      clientTxnId: transactionId,
      entry,
      resolutionKind,
    });
    if (body === null) {
      releaseRecord();
      return {
        kind: "rejected",
        message:
          "The reviewed collection contains a change that cannot be represented safely.",
      };
    }
    const finishMutation = this.beginConflictSubmission();
    return {
      kind: "admitted",
      conflictToken: entry.conflict.conflict_token,
      completion: this.settleConflictResolution({
        apiBase,
        body,
        entry,
        finishMutation,
        key,
        releaseRecord,
        resolutionKind,
      }),
    };
  }

  private async settleConflictResolution({
    apiBase,
    body,
    entry,
    finishMutation,
    key,
    releaseRecord,
    resolutionKind,
  }: {
    readonly apiBase: string | undefined;
    readonly body: NonNullable<
      ReturnType<typeof buildWorkbookConflictResolutionPayload>
    >;
    readonly entry: WorkbookConflictEntry;
    readonly finishMutation: () => void;
    readonly key: string;
    readonly releaseRecord: () => void;
    readonly resolutionKind: WorkbookConflictResolutionKind;
  }): Promise<WorkbookConflictResolutionSettlement> {
    try {
      const outcome = await executeWorkbookConflictResolution({
        apiBase,
        conflictToken: entry.conflict.conflict_token,
        recordId: entry.conflict.record_id,
        request: body,
      });
      // The transport outcome settles submission; subsequent observation is read work.
      finishMutation();
      if (
        this.conflicts.get(key)?.conflict.conflict_token !==
          entry.conflict.conflict_token ||
        this.entityLifetimeRetired ||
        this.lifecycle.disposed
      )
        return { kind: "superseded" };
      if (outcome.kind === "rejected") {
        if (outcome.failure.kind === "same_field_conflict") {
          const refreshedEntry = workbookConflictEntry({
            conflict: outcome.failure.conflict,
            focusKey: entry.focusKey,
            rowLabel: entry.origin.rowLabel,
            surfaceLabel: entry.origin.surfaceLabel,
            viewSchemaId: entry.origin.viewSchemaId,
            sheetRef: entry.origin.sheetRef,
          });
          this.conflicts.replace({
            ...refreshedEntry,
            draftRevisions: entry.draftRevisions,
            compoundOperationId: entry.compoundOperationId,
            batchOperationId: entry.batchOperationId,
            focusOrigin: entry.focusOrigin,
            mergedDraft: entry.mergedDraft,
          });
          this.emit();
          return {
            kind: "refreshed",
            conflictToken: refreshedEntry.conflict.conflict_token,
            message:
              "The saved value changed again. Review the refreshed conflict.",
          };
        }
        if (
          outcome.failure.kind === "validation" &&
          outcome.failure.message === "invalid_mutation_payload"
        ) {
          return await this.refreshInvalidConflictToken(key, entry);
        }
        return {
          kind: "failed",
          conflictToken: entry.conflict.conflict_token,
          message: outcome.failure.message,
        };
      }
      const resolvedRow = outcome.value.row;
      const committed = normalizeRecordMutationRow(
        resolvedRow,
        entry.origin.viewSchemaId,
        entry.conflict.record_id,
      );
      if (committed) this.explicitPatches.acceptRow(committed);
      if (entry.batchOperationId) {
        const accepted = normalizeRecordMutationRow(
          resolvedRow,
          entry.origin.viewSchemaId,
          entry.conflict.record_id,
        );
        if (accepted)
          this.batches.acceptBatchRow(
            entry.batchOperationId,
            accepted.record_id,
            accepted.row_version,
          );
      }
      if (
        entityViewSchemas.has(outcome.value.viewSchemaId) &&
        resolvedRow !== null &&
        typeof resolvedRow === "object" &&
        "record_id" in resolvedRow &&
        resolvedRow.record_id === entry.conflict.record_id &&
        "row_version" in resolvedRow &&
        typeof resolvedRow.row_version === "number"
      )
        this.acceptEntityVersion(
          entry.conflict.record_id,
          resolvedRow.row_version,
        );
      if (
        entry.origin.viewSchemaId === decisionViewId &&
        resolvedRow &&
        typeof resolvedRow === "object" &&
        "row_version" in resolvedRow &&
        typeof resolvedRow.row_version === "number"
      )
        this.decisionSupersession.acceptVersion(
          entry.conflict.record_id,
          resolvedRow.row_version,
        );
      if (
        entry.origin.viewSchemaId === taskViewId ||
        entry.origin.viewSchemaId === "cartulary.view.evidence.v1"
      ) {
        const accepted = normalizeRecordMutationRow(
          resolvedRow,
          entry.origin.viewSchemaId,
          entry.conflict.record_id,
        );
        if (accepted) this.explicitPatches.acceptRow(accepted);
        this.explicitPatches.conflictResolved(
          entry.conflict.record_id,
          resolutionKind,
          accepted ?? undefined,
        );
      }
      finishMutation();
      const applyResolvedMutation = this.surfaces.applyResolvedMutation(
        entry.origin.viewSchemaId,
      );
      let stillCurrent = false;
      try {
        if (applyResolvedMutation === null) {
          await this.surfaces.refresh(entry.origin.viewSchemaId);
        } else {
          await applyResolvedMutation(outcome.value, entry);
        }
      } catch {
        // The write is acknowledged. A failed projection read is read debt,
        // never a reason to resend the resolution.
        this.surfaces.invalidate(entry.origin.viewSchemaId);
        this.emit();
      } finally {
        // Mounted source presentation first observes which captured revisions
        // it owns. Retirement then clears any detached remainder exactly once.
        stillCurrent =
          this.conflicts.get(key)?.conflict.conflict_token ===
          entry.conflict.conflict_token;
        if (stillCurrent) this.clearConflict(key);
      }
      return stillCurrent ? { kind: "resolved" } : { kind: "superseded" };
    } finally {
      releaseRecord();
      finishMutation();
    }
  }

  requestDrain(): void {
    if (this.entityLifetimeRetired) return;
    this.lifecycle.requestDrain(async () => {
      const candidate = this.pendingRuntime.model.peekNextQueued();
      if (candidate === null) return;
      await this.drivers.drain(candidate.unit);
    });
  }

  /** Accepted browser authority is independent of source-feature initialization. */
  setAuthority(authority: WorkbookMutationAuthority | null): void {
    if (this.retired) return;
    if (
      authority &&
      (authority.incidentId !== this.scope.incidentId ||
        (this.accountActor !== null && authority.actorId !== this.accountActor))
    ) {
      this.invalidate({ kind: "runtime_disposed" });
      return;
    }
    const previous = this.acceptedAuthority;
    if (
      !this.authoritySuspended &&
      JSON.stringify(previous) === JSON.stringify(authority)
    )
      return;
    this.authoritySuspended = false;
    this.currentAuthorizationEpoch++;
    if (
      previous?.actorId !== authority?.actorId ||
      previous?.sessionIdentity !== authority?.sessionIdentity ||
      Boolean(previous?.role) !== Boolean(authority?.role)
    ) {
      this.readAuthorityEpoch++;
      this.surfaces.invalidateAuthority();
    }
    this.acceptedAuthority = authority ? Object.freeze({ ...authority }) : null;
    this.epochAuthorityKey = JSON.stringify(this.acceptedAuthority);
    if (authority) this.accountActor = authority.actorId;
    this.transitioningAuthority = true;
    try {
      this.featureLifecycle.setAuthority(this.acceptedAuthority);
    } finally {
      this.transitioningAuthority = false;
    }
    const resumeReplay =
      authorityPermitsWrites(this.acceptedAuthority) &&
      this.replayHolds.delete("authority") &&
      this.replayHolds.size === 0;
    if (resumeReplay) this.pendingRuntime.model.resumeAfterAuthRecovery();
    this.emit();
    if (resumeReplay) this.requestDrain();
  }

  applyAuthorizationRecoveryState(
    state: "paused" | "resumed",
    readAuthorityRevoked = true,
  ): void {
    if (this.retired) return;
    if (state === "paused") {
      this.holdReplay(["session", "authority"], readAuthorityRevoked);
      return;
    }
    // REQ-03-299a: a transient reconnect keeps the incident's presentation, so
    // re-establishing the stream is not a new authority lifetime. hello_ack and
    // resume_ack carry no authority; a changed role arrives through an
    // authoritative read (REQ-03-100), which calls setAuthority. A resume
    // advances the epoch only when it ends a recovery pause or finds accepted
    // authority different from the authority the current epoch began under.
    // While incident authorization is uncertain, a resume ends only the session
    // hold: the stream does not vouch for authority, and the settled
    // observation releases the authority hold through setAuthority.
    const paused = this.replayHolds.size > 0;
    const { phase } = this.incidentAuthority.getSnapshot();
    this.replayHolds.delete("session");
    if (phase !== "checking" && phase !== "retrying")
      this.replayHolds.delete("authority");
    if (this.replayHolds.size > 0) {
      this.emit();
      return;
    }
    const authorityKey = JSON.stringify(this.acceptedAuthority);
    if (paused || authorityKey !== this.epochAuthorityKey) {
      this.currentAuthorizationEpoch++;
      this.epochAuthorityKey = authorityKey;
    }
    this.pendingRuntime.model.resumeAfterAuthRecovery();
    this.emit();
    this.requestDrain();
  }

  private holdReplay(
    holds: readonly ("session" | "authority")[],
    readAuthorityRevoked: boolean,
  ): void {
    if (this.retired) return;
    this.currentAuthorizationEpoch++;
    for (const hold of holds) this.replayHolds.add(hold);
    this.authoritySuspended = true;
    if (readAuthorityRevoked) {
      this.readAuthorityEpoch++;
      this.surfaces.invalidateAuthority();
      this.acceptedAuthority = null;
    }
    this.epochAuthorityKey = JSON.stringify(this.acceptedAuthority);
    this.transitioningAuthority = true;
    try {
      this.featureLifecycle.suspend();
      this.pendingRuntime.model.pauseForAuthRecovery();
    } finally {
      this.transitioningAuthority = false;
    }
    this.emit();
  }

  /** Called only after version-fenced current incident observation. No automatic replay. */
  observeIncidentReopened(): void {
    if (this.retired) return;
    this.pendingRuntime.model.resumeAfterIncidentReopen();
    this.emit();
  }

  invalidate(reason: WorkbookMutationInvalidationReason): void {
    if (this.retired) return;
    if (
      ["runtime_disposed", "incident_changed", "incident_access_lost"].includes(
        reason.kind,
      )
    )
      this.sessionNavigation.clear();
    if (reason.kind !== "incident_closed")
      this.sessionNavigation.setReadable(false);
    if (
      reason.kind === "runtime_disposed" ||
      reason.kind === "incident_changed"
    ) {
      this.currentAuthorizationEpoch++;
      this.readAuthorityEpoch++;
      this.entityLifetimeRetired = true;
      this.acceptedAuthority = null;
      this.presentation = null;
      this.incidentAuthority.dispose();
      this.pendingMutationPort.retire?.();
      this.retryScheduler.cancel();
      this.featureLifecycle.retire();
      this.timelineActionAuthority = null;
      this.timelineMentionAuthority = null;
      this.writeCoordinator.dispose();
      this.inspectorDrafts.retire();
      this.gridDrafts.retire();
      this.chosenUserNames.clear();
      for (const drafts of this.localEditorDrafts.values()) drafts.clear();
      this.localEditorDrafts.clear();
      this.taskDrafts.clear();
      this.managedPatches.dispose();
      for (const unit of this.pendingRuntime.model.snapshot().units)
        this.drivers.release(unit.id);
      this.pendingRuntime.model.retire();
      for (const conflict of this.conflicts.entries())
        this.conflicts.clear(conflict.key);
      this.surfaces.dispose();
      this.refreshStatusBySheet.clear();
      this.refreshStatusFacts = [];
      this.explicitInFlightCount = 0;
      this.snapshot = this.calculateSnapshot();
      this.lifecycle.emit();
      this.lifecycle.dispose();
      return;
    }
    if (reason.kind === "incident_closed") {
      if (this.acceptedAuthority)
        this.acceptedAuthority = { ...this.acceptedAuthority, closed: true };
      this.transitioningAuthority = true;
      try {
        this.featureLifecycle.closeIncident();
        this.pendingRuntime.model.pauseForIncidentClosure();
      } finally {
        this.transitioningAuthority = false;
      }
      this.emit();
      return;
    }
    if (reason.kind === "incident_role_changed") {
      this.holdReplay(["authority"], !reason.role);
      return;
    }
    this.applyAuthorizationRecoveryState("paused");
  }

  resolveSocketClientTxn(clientTxnId: string | null | undefined): boolean {
    return this.ledger.settle(clientTxnId, this.pendingRuntime);
  }

  /** Acknowledgement lives with the runtime so shell remounts cannot replay an event. */
  takeSaveAnnouncement(): WorkbookSaveAnnouncement | null {
    if (
      this.saveAnnouncement === null ||
      this.announcedSequence === this.saveAnnouncement.sequence
    )
      return null;
    this.announcedSequence = this.saveAnnouncement.sequence;
    return this.saveAnnouncement;
  }

  private emit(): void {
    if (this.retired || this.transitioningAuthority) return;
    this.batches.wake();
    const previousLabel = this.snapshot.primaryLabel;
    this.snapshot = this.calculateSnapshot();
    const rejection = this.takeRejectionAnnouncement();
    // A rejection names its cell, and replaces the save-state announcement
    // the same rejection would cause.
    if (rejection !== null) {
      this.saveAnnouncement = {
        sequence: ++this.announcementSequence,
        priority: "assertive",
        message: rejection,
      };
    } else if (this.snapshot.primaryLabel !== previousLabel) {
      const label = this.snapshot.primaryLabel;
      this.saveAnnouncement = {
        sequence: ++this.announcementSequence,
        priority: label === "Conflict" ? "assertive" : "polite",
        message:
          label === "Syncing"
            ? "Syncing changes"
            : label === "Conflict" && this.snapshot.unresolvedConflictCount > 0
              ? `Conflict. ${this.snapshot.unresolvedConflictCount} unresolved`
              : label,
      };
    }
    this.lifecycle.emit();
    this.writeCoordinator.notifyChanged();
  }

  /**
   * One sentence for the cells whose write was rejected or conflicted since
   * the last emit: field label, row name, and that the edit was not saved.
   * It holds no identifier and no server text.
   */
  private takeRejectionAnnouncement(): string | null {
    const current = new Map<string, WorkbookGridDraftIdentity>();
    for (const fact of this.pendingRuntime.model.cellWriteFacts().values())
      if (fact.state === "rejected")
        current.set(`halt:${fact.unitId}:${fact.fieldKey}`, fact);
    for (const entry of this.conflicts.entries())
      current.set(`conflict:${entry.key}`, {
        viewSchemaId: entry.origin.viewSchemaId,
        recordId: entry.conflict.record_id,
        fieldKey: entry.conflict.field_key,
      });
    const fresh = [...current].filter(
      ([key]) => !this.announcedRejections.has(key),
    );
    this.announcedRejections = new Set(current.keys());
    const first = fresh[0]?.[1];
    if (first === undefined) return null;
    const contract = getViewContract(first.viewSchemaId);
    const rowName =
      contract === undefined
        ? "Row"
        : workbookRowName(
            contract,
            this.explicitPatches.latestRow(first.recordId),
          );
    const sameRow = fresh
      .map(([, cell]) => cell)
      .filter(
        (cell) =>
          cell.viewSchemaId === first.viewSchemaId &&
          cell.recordId === first.recordId,
      );
    const fields = sameRow.map(
      (cell) => contract?.fieldMap[cell.fieldKey]?.label ?? "Field",
    );
    const others = fresh.length - sameRow.length;
    return `${fields.join(", ")}, ${rowName}: ${
      fields.length === 1 ? "edit" : "edits"
    } not saved.${others > 0 ? ` ${others} more not saved.` : ""}`;
  }

  private async refreshInvalidConflictToken(
    key: string,
    entry: WorkbookConflictEntry,
  ): Promise<WorkbookConflictResolutionSettlement> {
    if (entry.compoundOperationId) {
      try {
        await this.surfaces.refreshRequired(entry.origin.viewSchemaId);
      } catch {
        return {
          kind: "failed",
          conflictToken: entry.conflict.conflict_token,
          message:
            "This conflict has to be read again. Your whole Task draft is kept.",
        };
      }
      if (
        this.conflicts.get(key)?.conflict.conflict_token !==
        entry.conflict.conflict_token
      )
        return { kind: "superseded" };
      this.clearConflict(key);
      this.explicitPatches.conflictResolved(entry.conflict.record_id);
      return { kind: "resolved" };
    }
    const refresh = this.conflicts.refresh(key);
    if (refresh === undefined)
      return {
        kind: "failed",
        conflictToken: entry.conflict.conflict_token,
        message: "invalid_mutation_payload",
      };
    let outcome: WorkbookOperationOutcome<unknown>;
    try {
      outcome = await refresh();
    } catch {
      return {
        kind: "failed",
        conflictToken: entry.conflict.conflict_token,
        message:
          "The conflict could not be refreshed. Your draft is still available.",
      };
    }
    if (
      this.conflicts.get(key)?.conflict.conflict_token !==
      entry.conflict.conflict_token
    )
      return { kind: "superseded" };
    if (outcome.kind === "accepted") {
      this.clearConflict(key);
      await this.surfaces.refresh(entry.origin.viewSchemaId);
      return { kind: "resolved" };
    }
    if (outcome.failure.kind !== "same_field_conflict") {
      return {
        kind: "failed",
        conflictToken: entry.conflict.conflict_token,
        message: `${outcome.failure.message} Your draft is still available.`,
      };
    }
    const refreshedEntry = workbookConflictEntry({
      conflict: outcome.failure.conflict,
      focusKey: entry.focusKey,
      rowLabel: entry.origin.rowLabel,
      surfaceLabel: entry.origin.surfaceLabel,
      viewSchemaId: entry.origin.viewSchemaId,
      sheetRef: entry.origin.sheetRef,
    });
    this.conflicts.replace({
      ...refreshedEntry,
      draftRevisions: entry.draftRevisions,
      compoundOperationId: entry.compoundOperationId,
      batchOperationId: entry.batchOperationId,
      focusOrigin: entry.focusOrigin,
      mergedDraft: entry.mergedDraft,
    });
    this.emit();
    return {
      kind: "refreshed",
      conflictToken: refreshedEntry.conflict.conflict_token,
      message: "The conflict was read again. Review it; your draft is kept.",
    };
  }
}
