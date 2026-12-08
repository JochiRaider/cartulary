import type {
  IncidentCollaborationEvent,
  IncidentCollaborationStatus,
} from "../../collaboration/IncidentCollaborationSession";
import type { SheetRef } from "../../shared/sheetRef";
import { sheetRefKey } from "../../shared/sheetRef";
import type { AuthorizationRecoveryResult } from "../../shared/workbookShellContracts";
import type {
  WorkbookDependentPresentationInvalidationReason,
  WorkbookInvalidationReason,
  WorkbookQueryInvalidationReason,
} from "../lifecycle/workbookInvalidation";
import { rolePermitsWrites } from "../mutations/workbookMutationAuthority";
import type { WorkbookMutationRuntime } from "../runtime/WorkbookMutationRuntime";
import {
  planWorkbookCollaborationEvent,
  type WorkbookCollaborationEventPlan,
} from "./workbookCollaborationEventPlan";
import {
  planWorkbookAuthoritySuspension,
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

/** Retry delay for a failed or cancelled post-recovery surface refresh. */
const surfaceRefreshRetryMs = 1_000;

/**
 * Collaboration's view of incident authorization. The incident authority owns
 * the observation; this client owns what collaboration does around it.
 * `confirmed`: stream effects apply. `suspended`: concealed with no recovery
 * requested. `awaiting`: concealed until an observation newer than `revision`
 * settles. `refreshing`: observed, refreshing the active surface before stream
 * effects, replay and reconnect resume. `terminal`: the stream ended for good.
 */
type CollaborationAuthorization =
  | { readonly phase: "confirmed"; readonly writable: boolean }
  | { readonly phase: "suspended" }
  | { readonly phase: "awaiting"; readonly revision: number }
  | { readonly phase: "refreshing"; readonly writable: boolean }
  | { readonly phase: "terminal" };
type LifecycleEventPlan = Extract<
  WorkbookCollaborationEventPlan,
  {
    readonly kind:
      | "established"
      | "reset"
      | "recover_authorization"
      | "observe_authorization"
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
  private authorization: CollaborationAuthorization = {
    phase: "confirmed",
    writable: true,
  };
  private readonly authorityUnsubscribe: () => void;
  private surfaceRefreshRetryTask: WorkbookCollaborationScheduledTask | null =
    null;
  private disposed = false;
  /** Ends waits this runtime began; the incident authority's reads continue. */
  private readonly lifetime = new AbortController();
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
  private authorizationRefreshAttempt = 0;

  constructor(
    private readonly options: WorkbookCollaborationCoordinatorOptions,
  ) {
    this.activeSheetRef = { ...options.initialSheetRef };
    if (options.mutationRuntime.getSnapshot().authPaused) {
      this.readAuthorized = false;
      this.publishedReadAuthorization = false;
      this.authorization = { phase: "suspended" };
    }
    this.authorityUnsubscribe =
      options.mutationRuntime.incidentAuthority.subscribe(() =>
        this.observeIncidentAuthority(),
      );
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
        this.authorization.phase === "terminal" ||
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
        this.authorizationConfirmed()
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
        this.options.mutationRuntime.anchoredEvidence.observeSocket(
          event.message,
        );
      }
      this.handleEventPlan(planWorkbookCollaborationEvent(event));
    });
    this.emit();
    this.publishPresenceNow();
    if (this.authorization.phase === "suspended")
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
    this.options.mutationRuntime.incidentAuthority.activeViewChanged();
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
    if (this.authorizationConfirmed()) this.markPresenceAcceptance();
    this.publishPresenceNow();
    this.emit();
    // Moving to a sheet without a workbook surface settles a recovery that
    // was waiting for the previous surface's read.
    if (this.authorization.phase === "refreshing")
      void this.settleAuthorizedRecovery();
  }

  registerActiveSurface(port: WorkbookActiveSurfacePort): () => void {
    this.activePort = port;
    const refreshing = this.authorization.phase === "refreshing";
    if (refreshing) void this.settleAuthorizedRecovery();
    if (this.resetMachine.active !== null)
      void this.runResetRefresh(this.resetMachine.active);
    const key = sheetRefKey(port.identity.sheetRef);
    if (
      !refreshing &&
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

  /**
   * The stream found incident authorization uncertain. The report reaches the
   * incident authority like any owner's, and this client follows it through
   * its subscription.
   */
  private requestAuthorizationRecovery(): void {
    const phase = this.authorization.phase;
    if (this.disposed || (phase !== "confirmed" && phase !== "suspended"))
      return;
    this.reportUncertainAuthorization();
  }

  /**
   * A connection attempt closed before its socket opened, which may be an
   * upgrade refused for lost access (REQ-03-299b). While authorization is
   * accepted, a freshness check that suspends nothing observes it, joining a
   * read in progress; loss follows the observation's own path. Otherwise a
   * read is already scheduled or the session is in recovery.
   */
  private observeAfterUnopenedConnection(): void {
    if (this.authorization.phase !== "confirmed") return;
    void this.options.mutationRuntime.incidentAuthority.observeCurrent(
      this.lifetime.signal,
    );
  }

  private reportUncertainAuthorization(): void {
    const authority = this.options.mutationRuntime.ownerAuthority;
    authority.reportUncertain(authority.revision());
  }

  publishPresence(presence: WorkbookPresenceDraft): void {
    if (this.disposed) return;
    const changed =
      this.presenceDraft.mode !== presence.mode ||
      this.presenceDraft.recordId !== presence.recordId ||
      this.presenceDraft.fieldKey !== presence.fieldKey;
    this.editorPresenceGeneration += 1;
    this.presenceDraft = { ...presence };
    if (!this.authorizationConfirmed()) return;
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
        !this.authorizationConfirmed() ||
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
    this.lifetime.abort();
    this.sessionUnsubscribe?.();
    this.sessionUnsubscribe = null;
    this.session = null;
    this.sessionOwnerSubscribe = null;
    this.cancelPresenceTask();
    this.cancelPresenceExpiry();
    this.cancelReset();
    this.cancelAuthorizationWork();
    this.authorityUnsubscribe();
    this.authorization = { phase: "terminal" };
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
    if (this.disposed || !this.authorizationConfirmed()) return;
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
    )
      this.withdrawReadAuthorization();
    for (const effect of planWorkbookCollaborationInvalidation(reason)) {
      this.applyInvalidationEffect(effect);
    }
  }

  private applyAuthoritySuspension(): void {
    this.withdrawReadAuthorization();
    for (const effect of planWorkbookAuthoritySuspension()) {
      this.applyInvalidationEffect(effect);
    }
  }

  private withdrawReadAuthorization(): void {
    this.readAuthorized = false;
    this.emit();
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

  private authorizationConfirmed(): boolean {
    return this.authorization.phase === "confirmed";
  }

  private mayResumeMutations(): boolean {
    return (
      this.authorization.phase === "confirmed" && this.authorization.writable
    );
  }

  private cancelAuthorizationWork(): void {
    ++this.authorizationRefreshAttempt;
    this.surfaceRefreshRetryTask?.cancel();
    this.surfaceRefreshRetryTask = null;
  }

  private awaitObservation(): void {
    this.authorization = {
      phase: "awaiting",
      revision:
        this.options.mutationRuntime.incidentAuthority.getSnapshot().revision,
    };
  }

  /**
   * Follows the incident observation (REQ-03-100). Any owner's report makes
   * authorization uncertain: the client conceals collaboration state once per
   * episode and completes on the first authorized observation that settles
   * after it. Loss applies whoever observed it; the shell forwards loss to the
   * application.
   */
  private observeIncidentAuthority(): void {
    if (this.disposed || this.authorization.phase === "terminal") return;
    const observed =
      this.options.mutationRuntime.incidentAuthority.getSnapshot();
    if (observed.phase === "checking") {
      const { phase } = this.authorization;
      if (phase === "awaiting") return;
      this.cancelAuthorizationWork();
      if (phase !== "refreshing") {
        // A refresh already concealed this state for an earlier episode.
        this.cancelReset();
        this.applyAuthoritySuspension();
      }
      this.awaitObservation();
      return;
    }
    if (observed.phase === "lost") {
      this.cancelReset();
      this.cancelAuthorizationWork();
      if (observed.loss === "incident_access") {
        this.applyInvalidationPlan({ kind: "incident_access_lost" });
        this.authorization = { phase: "terminal" };
      } else if (this.authorization.phase !== "suspended") {
        this.applyInvalidationPlan({ kind: "session_unavailable" });
        this.authorization = { phase: "suspended" };
      }
      return;
    }
    const awaiting = this.authorization;
    if (
      awaiting.phase !== "awaiting" ||
      observed.phase !== "accepted" ||
      observed.revision <= awaiting.revision ||
      observed.observation === null
    )
      return;
    this.cancelAuthorizationWork();
    const { role } = observed.observation;
    // The runtime composes the observed role after this notification, so old
    // write admission retires before the confirmed read role is published.
    const writable = rolePermitsWrites(role);
    if (!writable)
      this.applyInvalidationPlan({ kind: "incident_role_changed", role });
    this.authorization = { phase: "refreshing", writable };
    void this.settleAuthorizedRecovery();
  }

  private async settleAuthorizedRecovery(): Promise<void> {
    const state = this.authorization;
    if (state.phase !== "refreshing") return;
    // An extension workspace mounts no workbook surface to read again; its
    // own reads follow the extension invalidation. There the authorized
    // observation is the current accepted read, so retained work does not
    // wait for a presentation the sheet never mounts (REQ-03-100).
    if (this.activeSheetRef.kind === "extension_workspace") {
      this.cancelAuthorizationWork();
      this.confirmAuthorizedRecovery(state.writable);
      return;
    }
    const port = this.activePort;
    if (
      port === null ||
      sheetRefKey(port.identity.sheetRef) !== sheetRefKey(this.activeSheetRef)
    )
      return;
    this.surfaceRefreshRetryTask?.cancel();
    this.surfaceRefreshRetryTask = null;
    const attempt = ++this.authorizationRefreshAttempt;
    const current = () =>
      !this.disposed &&
      attempt === this.authorizationRefreshAttempt &&
      this.activePort === port &&
      this.authorization === state;
    try {
      await port.refresh({ reason: "authorization_recovered" });
    } catch (error) {
      if (current())
        this.handleRefreshFailure(
          error instanceof WorkbookSurfaceRefreshError
            ? error.recovery
            : { kind: "unavailable", failure: "transient" },
        );
      return;
    }
    if (!current()) return;
    this.confirmAuthorizedRecovery(state.writable);
  }

  private confirmAuthorizedRecovery(writable: boolean): void {
    this.authorization = { phase: "confirmed", writable };
    this.readAuthorized = true;
    this.emit();
    if (writable)
      this.options.mutationRuntime.applyAuthorizationRecoveryState("resumed");
    this.session?.reconnect();
  }

  /**
   * A refresh after an authorized observation did not establish current
   * state. Cancellation keeps the observation and retries the refresh; a
   * transient failure or a refusal observes authorization again after the same
   * delay; a contract failure stays suspended until recovery is requested.
   */
  private handleRefreshFailure(
    recovery: Exclude<AuthorizationRecoveryResult, { kind: "authorized" }>,
  ): void {
    switch (recovery.kind) {
      case "cancelled":
        // Authority may be confirmed before its source owners reattach. Keep
        // that confirmation pending: repeating role invalidation would suspend
        // the freshly attached read owner on every retry. A new active port
        // retries immediately; an unchanged port still owes an accepted read.
        this.surfaceRefreshRetryTask = this.options.scheduler.schedule(
          surfaceRefreshRetryMs,
          () => {
            this.surfaceRefreshRetryTask = null;
            void this.settleAuthorizedRecovery();
          },
        );
        return;
      case "unavailable":
      case "access_lost":
        // An operation-level refusal does not establish access loss; only an
        // authoritative observation does (REQ-03-100).
        if (
          recovery.kind === "unavailable" &&
          recovery.failure === "contract"
        ) {
          this.authorization = { phase: "suspended" };
          return;
        }
        // The incident authority spaces this observation on its bounded
        // schedule.
        this.reportUncertainAuthorization();
        return;
      case "session_lost":
        // Authentication refusal ends the session; observing it conceals
        // collaboration state through observeIncidentAuthority.
        this.options.mutationRuntime.incidentAuthority.observeLoss("session");
        return;
    }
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
    if (this.disposed || !this.authorizationConfirmed()) return;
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
    if (this.mayResumeMutations())
      this.options.mutationRuntime.applyAuthorizationRecoveryState("resumed");
    this.publishPresenceNow();
  }

  private handleRecordChanged(payload: RecordChangedPayload): void {
    this.options.mutationRuntime.recordReferences.mark(payload.record_id);
    this.options.mutationRuntime.explicitPatches.observeRecordChanged(payload);
    this.options.mutationRuntime.anchoredEvidence.observe(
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
      if (this.authorizationConfirmed()) this.handleRecordChanged(plan.payload);
      return;
    }
    if (plan.kind === "presence_snapshot" || plan.kind === "presence_delta") {
      if (this.authorizationConfirmed()) this.handlePresenceEventPlan(plan);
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
        if (plan.mayResume && this.authorizationConfirmed()) {
          if (this.mayResumeMutations())
            this.options.mutationRuntime.applyAuthorizationRecoveryState(
              "resumed",
            );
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
        this.authorization = { phase: "terminal" };
        // A terminal envelope is an authoritative observation; the incident
        // authority forwards the loss to the application.
        this.options.mutationRuntime.incidentAuthority.observeLoss(
          plan.kind === "incident_access_lost" ? "incident_access" : "session",
        );
        return;
      case "recover_authorization":
        this.requestAuthorizationRecovery();
        return;
      case "observe_authorization":
        this.observeAfterUnopenedConnection();
        return;
      case "incident_closed":
        this.cancelReset();
        this.cancelAuthorizationWork();
        this.authorization = { phase: "terminal" };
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
    retain: () => runtime.retain(),
    setActiveSheet: (sheetRef: SheetRef) => runtime.setActiveSheet(sheetRef),
    subscribe: runtime.subscribe,
  };
}

export type WorkbookCollaborationCoordinator = ReturnType<
  typeof createWorkbookCollaborationCoordinator
>;
