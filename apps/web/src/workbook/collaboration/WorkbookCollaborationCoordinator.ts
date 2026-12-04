import type {
  IncidentCollaborationEvent,
  IncidentCollaborationStatus,
} from "../../collaboration/IncidentCollaborationSession";
import type {
  AuthorizationRecoveryPort,
  AuthorizationRecoveryResult,
} from "../../shared/authorizationRecovery";
import type { SheetRef } from "../../shared/sheetRef";
import { sheetRefKey } from "../../shared/sheetRef";
import type {
  WorkbookDependentPresentationInvalidationReason,
  WorkbookInvalidationReason,
  WorkbookQueryInvalidationReason,
} from "../lifecycle/workbookInvalidation";
import type { WorkbookMutationRuntime } from "../runtime/WorkbookMutationRuntime";
import {
  authorizationRecoveryDelayMs,
  beginWorkbookAuthorizationRecovery,
  completeWorkbookAuthorizationRecovery,
  initialWorkbookAuthorizationRecoveryMachine,
  planWorkbookAuthorizationRecoveryResult,
  scheduleWorkbookAuthorizationRecovery,
  terminateWorkbookAuthorizationRecovery,
  type WorkbookAuthorizationRecoveryAdmission,
  type WorkbookAuthorizationRecoveryResultPlan,
} from "./workbookAuthorizationRecoveryMachine";
import {
  planWorkbookCollaborationEvent,
  type WorkbookCollaborationEventPlan,
} from "./workbookCollaborationEventPlan";
import {
  planWorkbookCollaborationInvalidation,
  type WorkbookCollaborationInvalidationEffect,
} from "./workbookCollaborationInvalidationPlan";
import {
  buildWorkbookPresenceInput,
  type RecordChangedPayload,
  type WorkbookPresenceDraft,
} from "./workbookCollaborationMessages";
import {
  beginWorkbookCollaborationReset,
  cancelWorkbookCollaborationReset,
  initialWorkbookCollaborationResetMachine,
  type WorkbookCollaborationResetAdmission,
  workbookCollaborationResetIsCurrent,
} from "./workbookCollaborationResetMachine";
import type {
  WorkbookCollaborationClock,
  WorkbookCollaborationScheduledTask,
  WorkbookCollaborationScheduler,
} from "./workbookCollaborationTiming";
import {
  emptyWorkbookPresence,
  type PresenceScope,
  presenceForCell,
  presenceForRow,
  projectWorkbookPresence,
  samePresencePresentation,
  type WorkbookPresencePresentation,
} from "./workbookPresencePresentation";
import {
  applyWorkbookPresenceDelta,
  clearWorkbookPresenceProjection,
  initialWorkbookPresenceProjection,
  replaceWorkbookPresenceSnapshot,
} from "./workbookPresenceProjection";
import {
  cancelWorkbookPresencePublication,
  initialWorkbookPresencePublicationMachine,
  scheduleWorkbookPresencePublication,
  settleWorkbookPresencePublication,
} from "./workbookPresencePublicationMachine";
import type { WorkbookActiveSurfacePort } from "./workbookSurfacePort";
import { WorkbookSurfaceRefreshError } from "./workbookSurfacePort";

type CollaborationProjectionListener = () => void;
type AuthorizedRecoveryPlan = Extract<
  WorkbookAuthorizationRecoveryResultPlan,
  { readonly kind: "authorized" }
>;
type LifecycleEventPlan = Extract<
  WorkbookCollaborationEventPlan,
  {
    readonly kind:
      | "established"
      | "reset"
      | "recover_authorization"
      | "session_lost"
      | "incident_access_lost"
      | "incident_closed";
  }
>;
type PresenceEventPlan = Extract<
  WorkbookCollaborationEventPlan,
  { readonly kind: "presence_snapshot" | "presence_delta" }
>;

type WorkbookCollaborationSessionPort = {
  readonly completeReset: (generation: number) => boolean;
  readonly connectionId: string | null;
  readonly publishPresence: (
    presence: ReturnType<typeof buildWorkbookPresenceInput>,
  ) => void;
  readonly reconnect: () => void;
  readonly status: IncidentCollaborationStatus;
  readonly subscribe: (
    listener: (event: IncidentCollaborationEvent) => void,
  ) => () => void;
};

export type WorkbookCollaborationSnapshot = {
  readonly presence: WorkbookPresencePresentation;
  readonly connectionId: string | null;
  readonly status: IncidentCollaborationStatus;
};

type WorkbookCollaborationCoordinatorOptions = {
  readonly authorizationRecovery: AuthorizationRecoveryPort;
  readonly clock: WorkbookCollaborationClock;
  readonly continuityInvalidation: (
    reason: WorkbookDependentPresentationInvalidationReason,
  ) => void;
  readonly evidenceInvalidation: (
    reason: WorkbookDependentPresentationInvalidationReason,
  ) => void;
  readonly extensionInvalidation: (
    reason:
      | Extract<
          WorkbookInvalidationReason,
          { readonly kind: "session_unavailable" }
        >
      | Extract<
          WorkbookInvalidationReason,
          { readonly kind: "incident_access_lost" }
        >,
  ) => void;
  readonly incidentId: string;
  readonly initialSheetRef: SheetRef;
  readonly inspectorInvalidation: (
    reason: WorkbookDependentPresentationInvalidationReason,
  ) => void;
  readonly mutationRuntime: WorkbookMutationRuntime;
  readonly onAuthorizationRecovered: (
    result: Extract<
      AuthorizationRecoveryResult,
      { readonly kind: "authorized" }
    >,
  ) => void;
  readonly onIncidentAccessLost: (() => void) | undefined;
  readonly onSessionLost?: (() => void) | undefined;
  readonly queryInvalidation: (reason: WorkbookQueryInvalidationReason) => void;
  readonly scheduler: WorkbookCollaborationScheduler;
};

/**
 * Shell-lifetime effect authority for collaboration interpretation.
 * The incident session remains the sole transport and replay-sequence owner.
 */
class WorkbookCollaborationCoordinatorRuntime {
  private activePort: WorkbookActiveSurfacePort | null = null;
  private activeSheetRef: SheetRef;
  private authorizationRecoveryController: AbortController | null = null;
  private authorizationRecoveryMachine =
    initialWorkbookAuthorizationRecoveryMachine();
  private authorizationRecoveryTask: WorkbookCollaborationScheduledTask | null =
    null;
  private disposed = false;
  private readonly dirtySurfaceKeys = new Set<string>();
  private readonly listeners = new Set<CollaborationProjectionListener>();
  private readonly clientTxnResolvers = new Set<
    (clientTxnId: string | null | undefined) => boolean
  >();
  private presenceProjection = initialWorkbookPresenceProjection();
  private presenceExpiryTask: WorkbookCollaborationScheduledTask | null = null;
  private presenceExpiryGeneration = 0;
  private editorPresenceGeneration = 0;
  private presenceDraft: WorkbookPresenceDraft = {
    fieldKey: null,
    mode: "viewing",
    recordId: null,
  };
  private presencePublicationMachine =
    initialWorkbookPresencePublicationMachine();
  private presenceTask: WorkbookCollaborationScheduledTask | null = null;
  private resetMachine = initialWorkbookCollaborationResetMachine();
  private resetRetryTask: WorkbookCollaborationScheduledTask | null = null;
  private resetRefreshAttempt = 0;
  private retainCount = 0;
  private retainGeneration = 0;
  private session: WorkbookCollaborationSessionPort | null = null;
  private sessionGeneration = 0;
  private establishedConnectionId: string | null = null;
  private sessionOwnerSubscribe:
    | WorkbookCollaborationSessionPort["subscribe"]
    | null = null;
  private sessionUnsubscribe: (() => void) | null = null;
  private snapshot: WorkbookCollaborationSnapshot;
  private readAuthorized = true;
  private publishedReadAuthorization = true;
  private pendingAuthorizationRefresh: AuthorizedRecoveryPlan | null = null;
  private authorizationRefreshAttempt = 0;

  constructor(
    private readonly options: WorkbookCollaborationCoordinatorOptions,
  ) {
    this.activeSheetRef = { ...options.initialSheetRef };
    if (options.mutationRuntime.getSnapshot().authPaused) {
      this.readAuthorized = false;
      this.publishedReadAuthorization = false;
      this.authorizationRecoveryMachine = {
        ...this.authorizationRecoveryMachine,
        authorizationConfirmed: false,
        canResumeMutations: false,
      };
    }
    this.snapshot = {
      presence: emptyWorkbookPresence,
      connectionId: null,
      status: "disconnected",
    };
  }

  getSnapshot = (): WorkbookCollaborationSnapshot => this.snapshot;

  /** Read authority is independent of whether retained mutations may replay. */
  getReadAuthorization = (): boolean => this.readAuthorized && !this.disposed;

  subscribe = (listener: CollaborationProjectionListener): (() => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  retain(): () => void {
    if (this.disposed) return () => undefined;
    this.retainCount += 1;
    this.retainGeneration += 1;
    let released = false;
    return () => {
      if (released) return;
      released = true;
      this.retainCount = Math.max(0, this.retainCount - 1);
      const releaseGeneration = ++this.retainGeneration;
      queueMicrotask(() => {
        if (
          this.retainCount === 0 &&
          this.retainGeneration === releaseGeneration
        ) {
          this.dispose();
        }
      });
    };
  }

  attachSession(session: WorkbookCollaborationSessionPort): () => void {
    if (this.disposed) return () => undefined;
    if (this.sessionOwnerSubscribe !== session.subscribe) {
      this.establishedConnectionId = null;
      this.sessionGeneration += 1;
      this.sessionOwnerSubscribe = session.subscribe;
      this.cancelReset();
      this.presenceProjection = clearWorkbookPresenceProjection(
        this.presenceProjection,
      );
      this.cancelPresenceExpiry();
    }
    this.sessionUnsubscribe?.();
    this.session = session;
    this.sessionUnsubscribe = session.subscribe((event) => {
      if (
        this.session !== session ||
        this.disposed ||
        this.authorizationRecoveryMachine.phase === "terminal" ||
        (event.kind === "authorization_revoked" &&
          event.incidentId !== this.options.incidentId)
      )
        return;
      if (
        event.kind === "established" &&
        typeof event.payload.connection_id === "string"
      ) {
        this.establishedConnectionId = event.payload.connection_id;
        this.presenceProjection = clearWorkbookPresenceProjection(
          this.presenceProjection,
        );
      }
      if (
        event.kind === "message" &&
        event.message.type === "record_changed" &&
        this.authorizationRecoveryMachine.authorizationConfirmed
      ) {
        this.options.mutationRuntime.noteCreate.observeSocket(event.message);
        this.options.mutationRuntime.noteAssociations.observe(
          event.message.payload.record_id,
          event.message.payload.row_version,
        );
        this.options.mutationRuntime.coordinationCreate.observeSocket(
          event.message,
        );
        this.options.mutationRuntime.contextualCreate.observeSocket(
          event.message,
        );
        this.options.mutationRuntime.timelineRelatedEvidence.observeSocket(
          event.message,
        );
      }
      this.handleEventPlan(planWorkbookCollaborationEvent(event));
    });
    this.emit();
    this.publishPresenceNow();
    if (
      !this.authorizationRecoveryMachine.authorizationConfirmed &&
      this.authorizationRecoveryMachine.phase === "idle"
    )
      this.requestAuthorizationRecovery();
    return () => {
      if (this.session !== session) return;
      this.sessionUnsubscribe?.();
      this.sessionUnsubscribe = null;
      this.session = null;
      this.cancelPresenceExpiry();
    };
  }

  setActiveSheet(sheetRef: SheetRef): void {
    if (sheetRefKey(this.activeSheetRef) === sheetRefKey(sheetRef)) return;
    this.activeSheetRef = { ...sheetRef };
    this.editorPresenceGeneration += 1;
    this.presenceDraft = {
      fieldKey: null,
      mode: "viewing",
      recordId: null,
    };
    this.cancelPresenceTask();
    const reset = this.resetMachine.active;
    if (reset !== null) {
      this.beginReset(reset.eventGeneration, reset.reason);
    }
    if (this.authorizationRecoveryMachine.authorizationConfirmed)
      this.markPresenceAcceptance();
    this.publishPresenceNow();
    this.emit();
  }

  registerActiveSurface(port: WorkbookActiveSurfacePort): () => void {
    this.activePort = port;
    if (this.pendingAuthorizationRefresh !== null)
      void this.settleAuthorizedRecovery(this.pendingAuthorizationRefresh);
    if (this.resetMachine.active !== null)
      void this.runResetRefresh(this.resetMachine.active);
    const key = sheetRefKey(port.identity.sheetRef);
    if (
      this.pendingAuthorizationRefresh === null &&
      this.resetMachine.active === null &&
      this.dirtySurfaceKeys.delete(key)
    ) {
      void port
        .refresh({ reason: "inactive_surface_reconciliation" })
        .catch(() => {
          this.dirtySurfaceKeys.add(key);
        });
    }
    return () => {
      if (this.activePort === port) {
        this.activePort = null;
        this.cancelResetRefresh();
      }
    };
  }

  registerClientTxnResolver(
    resolver: (clientTxnId: string | null | undefined) => boolean,
  ): () => void {
    this.clientTxnResolvers.add(resolver);
    return () => {
      this.clientTxnResolvers.delete(resolver);
    };
  }

  requestAuthorizationRecovery(): void {
    if (this.disposed || this.authorizationRecoveryMachine.phase !== "idle") {
      return;
    }
    this.cancelReset();
    this.cancelAuthorizationWork();
    this.applyInvalidationPlan({ kind: "session_unavailable" });
    this.authorizationRecoveryMachine = scheduleWorkbookAuthorizationRecovery(
      this.authorizationRecoveryMachine,
      this.options.clock.nowMs(),
    );
    this.scheduleCurrentAuthorizationRecovery();
  }

  publishPresence(presence: WorkbookPresenceDraft): void {
    if (this.disposed) return;
    const changed =
      this.presenceDraft.mode !== presence.mode ||
      this.presenceDraft.recordId !== presence.recordId ||
      this.presenceDraft.fieldKey !== presence.fieldKey;
    this.editorPresenceGeneration += 1;
    this.presenceDraft = { ...presence };
    if (!this.authorizationRecoveryMachine.authorizationConfirmed) return;
    if (changed) this.markPresenceAcceptance();
    const scheduled = scheduleWorkbookPresencePublication(
      this.presencePublicationMachine,
      this.options.clock.nowMs(),
    );
    this.presencePublicationMachine = scheduled.machine;
    this.presenceTask?.cancel();
    this.presenceTask = this.options.scheduler.schedule(
      scheduled.dueAtMs - this.options.clock.nowMs(),
      () => {
        this.presenceTask = null;
        const settled = settleWorkbookPresencePublication(
          this.presencePublicationMachine,
          scheduled.generation,
        );
        if (settled.kind === "stale" || this.disposed) return;
        this.presencePublicationMachine = settled.machine;
        this.publishPresenceNow();
      },
    );
  }

  private markPresenceAcceptance(): void {
    performance.mark("cartulary.workbook.presence_change_accepted", {
      detail: {
        sheetRef: { ...this.activeSheetRef },
        recordId: this.presenceDraft.recordId,
        fieldKey: this.presenceDraft.fieldKey,
        mode: this.presenceDraft.mode,
      },
    });
  }

  publishFocusedCell(recordId: string | null, fieldKey: string | null): void {
    if (
      this.presenceDraft.mode === "editing" &&
      this.presenceDraft.recordId === recordId &&
      this.presenceDraft.fieldKey === fieldKey
    )
      return;
    this.publishPresence({
      recordId,
      fieldKey: null,
      mode: recordId === null ? "idle" : "viewing",
    });
  }

  beginEditingPresence(recordId: string, fieldKey: string): () => void {
    this.publishPresence({ recordId, fieldKey, mode: "editing" });
    const generation = this.editorPresenceGeneration;
    const sheet = sheetRefKey(this.activeSheetRef);
    return () => {
      if (
        this.disposed ||
        !this.authorizationRecoveryMachine.authorizationConfirmed ||
        generation !== this.editorPresenceGeneration ||
        sheet !== sheetRefKey(this.activeSheetRef)
      )
        return;
      this.publishPresence({ recordId, fieldKey: null, mode: "viewing" });
    };
  }

  editingPresenceForCell(
    recordId: string | null,
    fieldKey: string,
  ): PresenceScope {
    return presenceForCell(this.snapshot.presence, recordId, fieldKey);
  }

  presenceForRow(recordId: string | null): PresenceScope {
    return presenceForRow(this.snapshot.presence, recordId);
  }

  refreshPresenceTime(): void {
    if (!this.disposed) this.emit();
  }

  dispose(): void {
    if (this.disposed) return;
    this.disposed = true;
    this.sessionUnsubscribe?.();
    this.sessionUnsubscribe = null;
    this.session = null;
    this.sessionOwnerSubscribe = null;
    this.cancelPresenceTask();
    this.cancelPresenceExpiry();
    this.cancelReset();
    this.cancelAuthorizationWork();
    this.authorizationRecoveryMachine = terminateWorkbookAuthorizationRecovery(
      this.authorizationRecoveryMachine,
    );
    this.presenceProjection = clearWorkbookPresenceProjection(
      this.presenceProjection,
    );
    this.applyInvalidationPlan({ kind: "runtime_disposed" });
    this.listeners.clear();
    this.clientTxnResolvers.clear();
  }

  private emit(): void {
    const connectionId =
      this.session === null
        ? null
        : (this.establishedConnectionId ?? this.session.connectionId);
    const projected = projectWorkbookPresence({
      activeSheetRef: this.activeSheetRef,
      connectionId,
      records: this.presenceProjection.values(),
      nowMs: this.options.clock.nowMs(),
    });
    this.cancelPresenceExpiry();
    if (
      !this.disposed &&
      this.session !== null &&
      projected.nextExpiryAtMs !== null
    ) {
      const generation = this.presenceExpiryGeneration;
      this.presenceExpiryTask = this.options.scheduler.schedule(
        projected.nextExpiryAtMs - this.options.clock.nowMs(),
        () => {
          if (this.disposed || generation !== this.presenceExpiryGeneration)
            return;
          this.presenceExpiryTask = null;
          this.emit();
        },
      );
    }
    const status = this.session?.status ?? "disconnected";
    const samePresence = samePresencePresentation(
      this.snapshot.presence,
      projected.presentation,
    );
    if (
      samePresence &&
      this.snapshot.connectionId === connectionId &&
      this.snapshot.status === status &&
      this.publishedReadAuthorization === this.getReadAuthorization()
    )
      return;
    this.publishedReadAuthorization = this.getReadAuthorization();
    this.snapshot = {
      presence: samePresence ? this.snapshot.presence : projected.presentation,
      connectionId,
      status,
    };
    for (const listener of this.listeners) listener();
  }

  private cancelPresenceExpiry(): void {
    this.presenceExpiryGeneration += 1;
    this.presenceExpiryTask?.cancel();
    this.presenceExpiryTask = null;
  }

  private publishPresenceNow(): void {
    if (
      this.disposed ||
      !this.authorizationRecoveryMachine.authorizationConfirmed
    )
      return;
    this.session?.publishPresence(
      buildWorkbookPresenceInput(this.presenceDraft, this.activeSheetRef),
    );
  }

  private cancelPresenceTask(): void {
    this.presenceTask?.cancel();
    this.presenceTask = null;
    this.presencePublicationMachine = cancelWorkbookPresencePublication(
      this.presencePublicationMachine,
    );
  }

  private refreshActiveSurface(
    reason: string,
    recordId?: string,
  ): Promise<void> {
    const port = this.activePort;
    if (
      port === null ||
      sheetRefKey(port.identity.sheetRef) !== sheetRefKey(this.activeSheetRef)
    ) {
      this.dirtySurfaceKeys.add(sheetRefKey(this.activeSheetRef));
      return Promise.resolve();
    }
    return port.refresh({ reason, ...(recordId ? { recordId } : {}) });
  }

  private queueActiveSurfaceRefresh(reason: string, recordId?: string): void {
    const key = sheetRefKey(this.activeSheetRef);
    void this.refreshActiveSurface(reason, recordId).catch(() => {
      this.dirtySurfaceKeys.add(key);
    });
  }

  private applyInvalidationPlan(reason: WorkbookInvalidationReason): void {
    if (
      reason.kind === "session_unavailable" ||
      reason.kind === "incident_access_lost" ||
      reason.kind === "runtime_disposed"
    ) {
      this.readAuthorized = false;
      this.emit();
    }
    for (const effect of planWorkbookCollaborationInvalidation(reason)) {
      this.applyInvalidationEffect(effect);
    }
  }

  private applyInvalidationEffect(
    effect: WorkbookCollaborationInvalidationEffect,
  ): void {
    switch (effect.kind) {
      case "mutation":
        this.options.mutationRuntime.invalidate(effect.reason);
        return;
      case "query":
        this.options.queryInvalidation(effect.reason);
        return;
      case "active_surface":
        this.activePort?.invalidate(effect.reason);
        return;
      case "extension":
        this.options.extensionInvalidation(effect.reason);
        return;
      case "presence":
        this.editorPresenceGeneration += 1;
        this.cancelPresenceTask();
        this.presenceProjection = clearWorkbookPresenceProjection(
          this.presenceProjection,
        );
        this.emit();
        return;
      case "inspector":
        this.options.inspectorInvalidation(effect.reason);
        return;
      case "continuity":
        this.options.continuityInvalidation(effect.reason);
        return;
      case "evidence":
        this.options.evidenceInvalidation(effect.reason);
        return;
    }
  }

  private cancelAuthorizationWork(): void {
    this.pendingAuthorizationRefresh = null;
    ++this.authorizationRefreshAttempt;
    this.authorizationRecoveryTask?.cancel();
    this.authorizationRecoveryTask = null;
    this.authorizationRecoveryController?.abort();
    this.authorizationRecoveryController = null;
  }

  private scheduleCurrentAuthorizationRecovery(): void {
    const machine = this.authorizationRecoveryMachine;
    if (machine.phase !== "scheduled" || machine.scheduledForMs === null)
      return;
    const generation = machine.generation;
    this.authorizationRecoveryTask = this.options.scheduler.schedule(
      machine.scheduledForMs - this.options.clock.nowMs(),
      () => {
        this.authorizationRecoveryTask = null;
        const begun = beginWorkbookAuthorizationRecovery(
          this.authorizationRecoveryMachine,
          generation,
        );
        this.authorizationRecoveryMachine = begun.machine;
        if (begun.kind === "recover") {
          void this.runAuthorizationRecovery(begun.admission);
        }
      },
    );
  }

  private async runAuthorizationRecovery(
    admission: WorkbookAuthorizationRecoveryAdmission,
  ): Promise<void> {
    const result = await this.loadAuthorizationRecovery();
    if (result === null) return;
    this.handleAuthorizationRecoveryResult(admission, result);
  }

  private async loadAuthorizationRecovery(): Promise<AuthorizationRecoveryResult | null> {
    const controller = new AbortController();
    this.authorizationRecoveryController = controller;
    let result: AuthorizationRecoveryResult = {
      kind: "unavailable",
      failure: "transient",
    };
    try {
      result = await this.options.authorizationRecovery.recover({
        incidentId: this.options.incidentId,
        signal: controller.signal,
      });
    } catch {
      if (controller.signal.aborted) return null;
    }
    if (this.authorizationRecoveryController === controller) {
      this.authorizationRecoveryController = null;
    }
    return this.disposed || controller.signal.aborted ? null : result;
  }

  private handleAuthorizationRecoveryResult(
    admission: WorkbookAuthorizationRecoveryAdmission,
    result: AuthorizationRecoveryResult,
  ): void {
    const plan = planWorkbookAuthorizationRecoveryResult(
      this.authorizationRecoveryMachine,
      admission,
      result,
      this.options.clock.nowMs(),
    );
    this.authorizationRecoveryMachine = plan.machine;
    if (plan.kind === "stale" || plan.kind === "paused") return;
    if (plan.kind === "session_lost") {
      this.cancelReset();
      this.applyInvalidationPlan({ kind: "session_unavailable" });
      this.options.onSessionLost?.();
      return;
    }
    if (plan.kind === "retry") {
      this.scheduleCurrentAuthorizationRecovery();
      return;
    }
    if (plan.kind === "access_lost") {
      this.cancelReset();
      this.applyInvalidationPlan({ kind: "incident_access_lost" });
      this.options.onIncidentAccessLost?.();
      return;
    }
    if (plan.kind !== "authorized") return;
    if (!plan.canResumeMutations) {
      this.applyInvalidationPlan({
        kind: "incident_role_changed",
        role: plan.result.role,
      });
    }
    // Retire old write admission before publishing the newly confirmed read role.
    this.options.onAuthorizationRecovered(plan.result);
    this.pendingAuthorizationRefresh = plan;
    void this.settleAuthorizedRecovery(plan);
  }

  private async settleAuthorizedRecovery(
    plan: AuthorizedRecoveryPlan,
  ): Promise<void> {
    const port = this.activePort;
    if (
      port === null ||
      sheetRefKey(port.identity.sheetRef) !== sheetRefKey(this.activeSheetRef)
    )
      return;
    this.authorizationRecoveryTask?.cancel();
    this.authorizationRecoveryTask = null;
    const attempt = ++this.authorizationRefreshAttempt;
    const current = () =>
      !this.disposed &&
      attempt === this.authorizationRefreshAttempt &&
      this.activePort === port &&
      this.pendingAuthorizationRefresh === plan;
    try {
      await port.refresh({ reason: "authorization_recovered" });
    } catch (error) {
      if (!current()) return;
      if (
        error instanceof WorkbookSurfaceRefreshError &&
        error.recovery.kind === "cancelled"
      ) {
        // Authority may be confirmed before its source owners reattach. Keep
        // that confirmation pending: repeating role invalidation would suspend
        // the freshly attached read owner on every retry. A new active port
        // retries immediately; an unchanged port still owes an accepted read.
        this.authorizationRecoveryTask = this.options.scheduler.schedule(
          authorizationRecoveryDelayMs,
          () => {
            this.authorizationRecoveryTask = null;
            if (this.pendingAuthorizationRefresh === plan)
              void this.settleAuthorizedRecovery(plan);
          },
        );
        return;
      }
      this.pendingAuthorizationRefresh = null;
      this.authorizationRecoveryMachine = {
        ...this.authorizationRecoveryMachine,
        phase: "recovering",
      };
      this.handleAuthorizationRecoveryResult(
        plan.admission,
        error instanceof WorkbookSurfaceRefreshError
          ? error.recovery
          : { kind: "unavailable", failure: "transient" },
      );
      return;
    }
    if (!current()) return;
    this.pendingAuthorizationRefresh = null;
    const completed = completeWorkbookAuthorizationRecovery(
      this.authorizationRecoveryMachine,
      plan.admission,
    );
    this.authorizationRecoveryMachine = completed.machine;
    if (completed.kind === "stale" || this.disposed) return;
    this.readAuthorized = true;
    this.emit();
    if (completed.canResumeMutations) {
      this.options.mutationRuntime.applyAuthorizationRecoveryState("resumed");
    }
    this.session?.reconnect();
  }

  private cancelResetRefresh(): void {
    this.resetRefreshAttempt += 1;
    this.resetRetryTask?.cancel();
    this.resetRetryTask = null;
  }

  private cancelReset(): void {
    this.cancelResetRefresh();
    this.resetMachine = cancelWorkbookCollaborationReset(this.resetMachine);
  }

  private beginReset(
    eventGeneration: number,
    reason: "resume_reset" | "sequence_gap",
  ): void {
    if (
      this.disposed ||
      !this.authorizationRecoveryMachine.authorizationConfirmed
    ) {
      return;
    }
    this.cancelReset();
    this.applyInvalidationPlan({ kind: "collaboration_reset_required" });
    const started = beginWorkbookCollaborationReset(this.resetMachine, {
      eventGeneration,
      reason,
      sessionGeneration: this.sessionGeneration,
      sheetKey: sheetRefKey(this.activeSheetRef),
    });
    this.resetMachine = started.machine;
    this.dirtySurfaceKeys.add(started.admission.sheetKey);
    void this.runResetRefresh(started.admission);
  }

  private resetIsCurrent(admission: WorkbookCollaborationResetAdmission) {
    return (
      !this.disposed &&
      workbookCollaborationResetIsCurrent(this.resetMachine, admission, {
        sessionGeneration: this.sessionGeneration,
        sheetKey: sheetRefKey(this.activeSheetRef),
      })
    );
  }

  private async runResetRefresh(
    admission: WorkbookCollaborationResetAdmission,
  ): Promise<void> {
    if (!this.resetIsCurrent(admission)) return;
    this.cancelResetRefresh();
    const port = this.activePort;
    if (
      port === null ||
      sheetRefKey(port.identity.sheetRef) !== admission.sheetKey
    )
      return;
    const attempt = this.resetRefreshAttempt;
    const current = () =>
      this.resetIsCurrent(admission) &&
      this.activePort === port &&
      this.resetRefreshAttempt === attempt;
    try {
      await port.refresh({ reason: admission.reason });
    } catch {
      if (!current()) return;
      this.dirtySurfaceKeys.add(admission.sheetKey);
      this.resetRetryTask = this.options.scheduler.schedule(1_000, () => {
        if (current()) {
          this.resetRetryTask = null;
          void this.runResetRefresh(admission);
        }
      });
      return;
    }
    if (!current()) return;
    this.dirtySurfaceKeys.delete(admission.sheetKey);
    const completed = this.session?.completeReset(admission.eventGeneration);
    this.cancelReset();
    if (completed !== true) return;
    if (this.authorizationRecoveryMachine.canResumeMutations) {
      this.options.mutationRuntime.applyAuthorizationRecoveryState("resumed");
    }
    this.publishPresenceNow();
  }

  private handleRecordChanged(payload: RecordChangedPayload): void {
    this.options.mutationRuntime.recordReferences.mark(payload.record_id);
    this.options.mutationRuntime.explicitPatches.observeRecordChanged(payload);
    this.options.mutationRuntime.timelineRelatedEvidence.observe(
      payload.record_id,
      payload.row_version,
    );
    this.options.mutationRuntime.contextualCreate.observe(
      payload.record_id,
      payload.row_version,
    );
    const assessment = payload.affected_views.find(
      (view) => view.view_schema_id === "cartulary.view.assessments.v1",
    );
    if (assessment) {
      this.options.mutationRuntime.assessmentAuthoring.acceptVersion(
        payload.record_id,
        payload.row_version,
        assessment.change_kind === "remove",
      );
      this.options.mutationRuntime.history.acceptVersion(
        payload.record_id,
        payload.row_version,
      );
    }
    if (
      payload.affected_views.some((view) =>
        [
          "cartulary.view.timeline.v2",
          "cartulary.view.hosts.v1",
          "cartulary.view.identities.v1",
        ].includes(view.view_schema_id),
      )
    )
      this.options.mutationRuntime.assessmentAuthoring.observeCandidates(
        payload.record_id,
      );
    if (
      payload.affected_views.some(
        (view) => view.view_schema_id === "cartulary.view.parties.v1",
      )
    )
      this.options.mutationRuntime.partyLinks.observePartyVersion(
        payload.record_id,
        payload.row_version,
      );
    if (
      payload.affected_views.some((view) =>
        [
          "cartulary.view.evidence.v1",
          "cartulary.view.task_requests.v1",
        ].includes(view.view_schema_id),
      )
    ) {
      this.options.mutationRuntime.explicitPatches.acceptVersion(
        payload.record_id,
        payload.row_version,
      );
      this.options.mutationRuntime.history.acceptVersion(
        payload.record_id,
        payload.row_version,
      );
    }
    this.options.mutationRuntime.indicatorObservations.acceptVersion(
      payload.record_id,
      payload.row_version,
    );
    if (
      payload.affected_views.some(
        (view) => view.view_schema_id === "cartulary.view.indicators.v1",
      )
    ) {
      this.options.mutationRuntime.indicatorLifecycle.acceptVersion(
        payload.record_id,
        payload.row_version,
      );
      this.options.mutationRuntime.history.acceptVersion(
        payload.record_id,
        payload.row_version,
      );
    }
    if (
      payload.affected_views.some(
        (view) => view.view_schema_id === "cartulary.view.timeline.v2",
      )
    )
      this.options.mutationRuntime.observeTimelineVersion(
        payload.record_id,
        payload.row_version,
      );
    if (
      payload.affected_views.some(
        (view) => view.view_schema_id === "cartulary.view.decisions.v1",
      )
    )
      this.options.mutationRuntime.decisionSupersession.acceptVersion(
        payload.record_id,
        payload.row_version,
      );
    if (
      this.options.mutationRuntime.resolveSocketClientTxn(
        payload.client_txn_id,
      ) ||
      Array.from(this.clientTxnResolvers).some((resolver) =>
        resolver(payload.client_txn_id),
      )
    ) {
      return;
    }
    const activeKey = sheetRefKey(this.activeSheetRef);
    const port = this.activePort;
    if (port === null || sheetRefKey(port.identity.sheetRef) !== activeKey) {
      this.dirtySurfaceKeys.add(activeKey);
      return;
    }
    const result = port.applyRecordChanged(payload);
    if (result.kind === "refresh_required") {
      this.queueActiveSurfaceRefresh("record_changed", payload.record_id);
    }
  }

  private handleEventPlan(plan: WorkbookCollaborationEventPlan): void {
    if (this.disposed) return;
    if (plan.kind === "record_changed") {
      if (this.authorizationRecoveryMachine.authorizationConfirmed) {
        this.handleRecordChanged(plan.payload);
      }
      return;
    }
    if (plan.kind === "presence_snapshot" || plan.kind === "presence_delta") {
      if (this.authorizationRecoveryMachine.authorizationConfirmed) {
        this.handlePresenceEventPlan(plan);
      }
      return;
    }
    if (plan.kind === "ignore") return;
    this.handleLifecycleEventPlan(plan);
  }

  private handlePresenceEventPlan(plan: PresenceEventPlan): void {
    const next =
      plan.kind === "presence_snapshot"
        ? replaceWorkbookPresenceSnapshot(this.presenceProjection, plan.payload)
        : applyWorkbookPresenceDelta(this.presenceProjection, plan.payload);
    if (next === this.presenceProjection) return;
    this.presenceProjection = next;
    this.emit();
  }

  private handleLifecycleEventPlan(plan: LifecycleEventPlan): void {
    switch (plan.kind) {
      case "established":
        this.emit();
        if (
          plan.mayResume &&
          this.authorizationRecoveryMachine.authorizationConfirmed
        ) {
          if (this.authorizationRecoveryMachine.canResumeMutations) {
            this.options.mutationRuntime.applyAuthorizationRecoveryState(
              "resumed",
            );
          }
          this.publishPresenceNow();
        }
        return;
      case "reset":
        this.beginReset(plan.eventGeneration, plan.reason);
        return;
      case "incident_access_lost":
      case "session_lost":
        this.cancelReset();
        this.cancelAuthorizationWork();
        this.applyInvalidationPlan({
          kind:
            plan.kind === "incident_access_lost"
              ? "incident_access_lost"
              : "session_unavailable",
        });
        this.authorizationRecoveryMachine =
          terminateWorkbookAuthorizationRecovery(
            this.authorizationRecoveryMachine,
          );
        if (plan.kind === "incident_access_lost")
          this.options.onIncidentAccessLost?.();
        else this.options.onSessionLost?.();
        return;
      case "recover_authorization":
        this.requestAuthorizationRecovery();
        return;
      case "incident_closed":
        this.cancelReset();
        this.cancelAuthorizationWork();
        this.authorizationRecoveryMachine =
          terminateWorkbookAuthorizationRecovery(
            this.authorizationRecoveryMachine,
          );
        this.applyInvalidationPlan({ kind: "incident_closed" });
        return;
    }
  }
}

export function createWorkbookCollaborationCoordinator(
  options: WorkbookCollaborationCoordinatorOptions,
) {
  const runtime = new WorkbookCollaborationCoordinatorRuntime(options);
  return {
    attachSession: (session: WorkbookCollaborationSessionPort) =>
      runtime.attachSession(session),
    dispose: () => runtime.dispose(),
    editingPresenceForCell: (recordId: string | null, fieldKey: string) =>
      runtime.editingPresenceForCell(recordId, fieldKey),
    presenceForRow: (recordId: string | null) =>
      runtime.presenceForRow(recordId),
    refreshPresenceTime: () => runtime.refreshPresenceTime(),
    getSnapshot: runtime.getSnapshot,
    getReadAuthorization: runtime.getReadAuthorization,
    publishPresence: (presence: WorkbookPresenceDraft) =>
      runtime.publishPresence(presence),
    publishFocusedCell: (recordId: string | null, fieldKey: string | null) =>
      runtime.publishFocusedCell(recordId, fieldKey),
    beginEditingPresence: (recordId: string, fieldKey: string) =>
      runtime.beginEditingPresence(recordId, fieldKey),
    registerActiveSurface: (port: WorkbookActiveSurfacePort) =>
      runtime.registerActiveSurface(port),
    registerClientTxnResolver: (
      resolver: (clientTxnId: string | null | undefined) => boolean,
    ) => runtime.registerClientTxnResolver(resolver),
    requestAuthorizationRecovery: () => runtime.requestAuthorizationRecovery(),
    retain: () => runtime.retain(),
    setActiveSheet: (sheetRef: SheetRef) => runtime.setActiveSheet(sheetRef),
    subscribe: runtime.subscribe,
  };
}

export type WorkbookCollaborationCoordinator = ReturnType<
  typeof createWorkbookCollaborationCoordinator
>;
