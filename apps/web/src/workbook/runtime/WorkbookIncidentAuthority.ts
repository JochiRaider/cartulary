import type {
  AuthorizationRecoveryPort,
  AuthorizationRecoveryResult,
  WorkbookIncidentRole,
} from "../../shared/workbookShellContracts";
import type {
  WorkbookClockPort,
  WorkbookScheduledCancellation,
  WorkbookSchedulerPort,
} from "./workbookRuntimePorts";

/** The bounded schedule: a failed read retries after it, and reads for an
 * uncertain incident start at least this far apart. */
const retryDelayMs = 1_000;
/** The longest spacing for checks that work keeps reporting after each one
 * confirmed unchanged access. */
const repeatedCheckLimitMs = 30_000;

export type WorkbookIncidentObservation = Readonly<{
  userId: string;
  role: WorkbookIncidentRole;
}>;

export type WorkbookIncidentAuthorityLoss = "incident_access" | "session";

export type WorkbookIncidentAuthorityPhase =
  WorkbookIncidentAuthoritySnapshot["phase"];

type WorkbookIncidentAuthoritySnapshot = Readonly<{
  /**
   * `unobserved`: no observation has settled. `accepted`: an observation
   * governs. `checking`: authorization is uncertain and a read is pending.
   * `retrying`: authorization is uncertain and the last read failed.
   * `lost`: the last observation found incident access or session loss.
   */
  phase: "unobserved" | "accepted" | "checking" | "retrying" | "lost";
  observation: WorkbookIncidentObservation | null;
  loss: WorkbookIncidentAuthorityLoss | null;
  /** Advances with every settled observation; a read begun earlier is obsolete. */
  revision: number;
}>;

type WorkbookIncidentAuthorityTiming = {
  readonly clock: WorkbookClockPort;
  readonly scheduler: Pick<WorkbookSchedulerPort, "scheduleDelay">;
};

type WorkbookIncidentAuthorityEffects = {
  /** Suspends the incident's protected work and holds its replay. */
  readonly uncertain: () => void;
  /** Applies a settled observation to the runtime's accepted authority. */
  readonly observed: () => void;
};

/**
 * The incident's authorization observation (Core 03 REQ-03-100). It keeps at
 * most one authoritative read in flight and applies its outcome to the whole
 * incident. It belongs to the retained runtime, so recovery does not depend on
 * a mounted presentation.
 */
export class WorkbookIncidentAuthority {
  private snapshot: WorkbookIncidentAuthoritySnapshot = {
    phase: "unobserved",
    observation: null,
    loss: null,
    revision: 0,
  };
  private read: {
    readonly controller: AbortController;
    readonly done: Promise<void>;
  } | null = null;
  /** A read deferred by the bounded schedule; at most one is pending. */
  private scheduled: {
    readonly cancel: WorkbookScheduledCancellation;
    readonly release: () => void;
    readonly done: Promise<void>;
  } | null = null;
  /** When the last read for an uncertain incident started. */
  private uncertainReadAt: number | null = null;
  /**
   * Checks begun by work started after a check confirmed unchanged access, or
   * null once a check changed access or the analyst moved to another view.
   * Every Base and Network Flow read admits any incident member, so a view
   * denied after each confirmation means the server disagrees with itself;
   * each repeated check waits twice as long as the last, up to a limit.
   */
  private repeatedChecks: number | null = null;
  private readonly listeners = new Set<() => void>();
  private readonly lossListeners = new Set<
    (loss: WorkbookIncidentAuthorityLoss) => void
  >();
  private disposed = false;

  constructor(
    private readonly incidentId: string,
    private readonly port: AuthorizationRecoveryPort | null,
    private readonly timing: WorkbookIncidentAuthorityTiming,
    private readonly effects: WorkbookIncidentAuthorityEffects,
  ) {}

  getSnapshot = (): WorkbookIncidentAuthoritySnapshot => this.snapshot;

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  subscribeLoss(
    listener: (loss: WorkbookIncidentAuthorityLoss) => void,
  ): () => void {
    this.lossListeners.add(listener);
    return () => {
      this.lossListeners.delete(listener);
    };
  }

  /** Reads current authorization without suspending work: startup and refreshes. */
  refresh(): Promise<void> {
    return this.observe(0);
  }

  /**
   * An authorization denial or failed observation makes incident authorization
   * uncertain. A report that began under an older revision is obsolete.
   */
  reportUncertain(originRevision: number): Promise<void> {
    if (this.disposed || originRevision < this.snapshot.revision)
      return Promise.resolve();
    // A report during a check joins it; a check after a confirmation of
    // unchanged access repeats it.
    const { phase } = this.snapshot;
    if (
      phase !== "checking" &&
      phase !== "retrying" &&
      this.repeatedChecks !== null
    )
      this.repeatedChecks += 1;
    this.effects.uncertain();
    this.publish({ ...this.snapshot, phase: "checking" });
    return this.observe(this.uncertainSpacing());
  }

  /**
   * The analyst moved to another view, so the checks repeated for the last
   * one no longer apply: the spacing returns to the bounded schedule, and a
   * check deferred longer than that starts on it instead.
   */
  activeViewChanged(): void {
    if (this.disposed || this.repeatedChecks === null) return;
    this.repeatedChecks = null;
    const deferred = this.scheduled;
    if (deferred === null || this.snapshot.phase !== "checking") return;
    this.scheduled = null;
    deferred.cancel();
    void this.observe(this.uncertainSpacing()).then(deferred.release);
  }

  /**
   * A freshness check before admission, replay or refresh (REQ-03-100). It
   * joins the read in flight or starts one, and resolves true when an
   * authorized observation settled after the check began. It suspends nothing:
   * a failed read leaves the observation as it was. While authorization is
   * uncertain it waits for the bounded schedule's read instead of starting
   * another. The signal stops only this wait; the shared read continues.
   */
  async observeCurrent(signal: AbortSignal): Promise<boolean> {
    if (this.disposed || signal.aborted) return false;
    const origin = this.snapshot.revision;
    const { phase } = this.snapshot;
    const pending = this.observe(
      phase === "checking" || phase === "retrying" ? retryDelayMs : 0,
    );
    await new Promise<void>((resolve) => {
      const stop = () => resolve();
      signal.addEventListener("abort", stop, { once: true });
      void pending.then(() => {
        signal.removeEventListener("abort", stop);
        resolve();
      });
    });
    return (
      !this.disposed &&
      !signal.aborted &&
      this.snapshot.phase === "accepted" &&
      this.snapshot.revision > origin
    );
  }

  /**
   * The explicit `Retry` after a failed check (Design §10.8): checks again now
   * instead of waiting for the bounded schedule. Only a failed check offers it.
   */
  retry(): Promise<void> {
    if (this.disposed || this.snapshot.phase !== "retrying")
      return Promise.resolve();
    this.publish({ ...this.snapshot, phase: "checking" });
    return this.observe(0);
  }

  /**
   * Answers an authorization recovery request for this incident from the
   * shared observation (Core 03 REQ-03-100): a freshness check whose outcome
   * the observation itself settled, so the caller never writes authority back.
   * A failed read is unavailable; a stopped wait is cancelled.
   */
  async recover({
    incidentId,
    signal,
  }: {
    readonly incidentId: string;
    readonly signal: AbortSignal;
  }): Promise<AuthorizationRecoveryResult> {
    if (incidentId !== this.incidentId) return { kind: "cancelled" };
    const observed = await this.observeCurrent(signal);
    if (this.disposed || signal.aborted) return { kind: "cancelled" };
    const { phase, observation, loss } = this.snapshot;
    if (observed && observation)
      return {
        kind: "authorized",
        userId: observation.userId,
        role: observation.role,
      };
    if (phase === "lost")
      return {
        kind: loss === "incident_access" ? "access_lost" : "session_lost",
      };
    return { kind: "unavailable", failure: "transient" };
  }

  /**
   * Accepts a loss that another authoritative source observed, such as a
   * terminal collaboration envelope. A read still in flight is obsolete.
   */
  observeLoss(loss: WorkbookIncidentAuthorityLoss): void {
    if (this.disposed) return;
    this.read?.controller.abort();
    this.read = null;
    this.cancelScheduled();
    this.settle({
      kind: loss === "incident_access" ? "access_lost" : "session_lost",
    });
  }

  /**
   * A replaced application session invalidates the observation: it was made
   * for the previous session, and a read begun under it is obsolete.
   */
  forget(): void {
    if (this.disposed) return;
    this.read?.controller.abort();
    this.read = null;
    this.cancelScheduled();
    this.repeatedChecks = null;
    this.publish({
      phase: "unobserved",
      observation: null,
      loss: null,
      revision: this.snapshot.revision + 1,
    });
  }

  dispose(): void {
    this.disposed = true;
    this.read?.controller.abort();
    this.read = null;
    this.cancelScheduled();
    this.listeners.clear();
    this.lossListeners.clear();
  }

  /**
   * Joins the read in flight, or starts one after `delayMs`. A deferred read
   * absorbs later deferred requests; an immediate request replaces it.
   */
  private observe(delayMs: number): Promise<void> {
    if (this.disposed || this.port === null) return Promise.resolve();
    if (this.read) return this.read.done;
    if (this.scheduled && delayMs > 0) return this.scheduled.done;
    if (delayMs > 0) return this.schedule(delayMs);
    // An immediate read replaces a deferred one; its waiters wait for this read.
    const deferred = this.scheduled;
    this.scheduled = null;
    deferred?.cancel();
    const port = this.port;
    const controller = new AbortController();
    if (
      this.snapshot.phase === "checking" ||
      this.snapshot.phase === "retrying"
    )
      this.uncertainReadAt = this.timing.clock.now();
    const revision = this.snapshot.revision;
    const done = (async () => {
      let result: AuthorizationRecoveryResult;
      try {
        result = await port.recover({
          incidentId: this.incidentId,
          signal: controller.signal,
        });
      } catch {
        result = { kind: "unavailable", failure: "transient" };
      }
      if (this.read?.controller === controller) this.read = null;
      if (
        this.disposed ||
        controller.signal.aborted ||
        revision !== this.snapshot.revision
      )
        return;
      this.settle(result);
    })();
    this.read = { controller, done };
    if (deferred) void done.then(deferred.release);
    return done;
  }

  private settle(result: AuthorizationRecoveryResult): void {
    const revision = this.snapshot.revision + 1;
    if (result.kind === "authorized") {
      const { observation, phase } = this.snapshot;
      if (
        observation?.userId !== result.userId ||
        observation.role !== result.role
      )
        this.repeatedChecks = null;
      else if (phase === "checking" || phase === "retrying")
        this.repeatedChecks ??= 0;
    } else if (result.kind === "access_lost" || result.kind === "session_lost")
      this.repeatedChecks = null;
    switch (result.kind) {
      case "authorized":
        this.publish({
          phase: "accepted",
          observation: { userId: result.userId, role: result.role },
          loss: null,
          revision,
        });
        this.effects.observed();
        return;
      case "access_lost":
        this.publish({
          phase: "lost",
          observation: null,
          loss: "incident_access",
          revision,
        });
        this.effects.observed();
        this.notifyLoss("incident_access");
        return;
      case "session_lost":
        this.publish({
          ...this.snapshot,
          phase: "lost",
          loss: "session",
          revision,
        });
        this.notifyLoss("session");
        return;
      case "cancelled":
      case "unavailable":
        // A failed read never establishes authorization or loss. Only an
        // uncertain incident retries; a failed refresh leaves the observation.
        // A read this owner aborted never settles, so a cancelled result here
        // is a failed read.
        if (
          this.snapshot.phase !== "checking" &&
          this.snapshot.phase !== "retrying"
        )
          return;
        this.publish({ ...this.snapshot, phase: "retrying" });
        void this.schedule(retryDelayMs);
        return;
    }
  }

  /** How long until the next read for an uncertain incident may start. */
  private uncertainSpacing(): number {
    if (this.uncertainReadAt === null) return 0;
    const interval =
      this.repeatedChecks === null
        ? retryDelayMs
        : Math.min(
            retryDelayMs * 2 ** this.repeatedChecks,
            repeatedCheckLimitMs,
          );
    return this.uncertainReadAt + interval - this.timing.clock.now();
  }

  private schedule(delayMs: number): Promise<void> {
    let release!: () => void;
    const done = new Promise<void>((resolve) => {
      release = resolve;
    });
    const cancel = this.timing.scheduler.scheduleDelay(delayMs, () => {
      if (this.scheduled?.done !== done) return;
      this.scheduled = null;
      void this.observe(0).then(release);
    });
    this.scheduled = { cancel, release, done };
    return done;
  }

  /** Drops a deferred read that no longer has anything to observe. */
  private cancelScheduled(): void {
    this.scheduled?.cancel();
    this.scheduled?.release();
    this.scheduled = null;
  }

  private publish(snapshot: WorkbookIncidentAuthoritySnapshot): void {
    this.snapshot = snapshot;
    for (const listener of [...this.listeners]) listener();
  }

  private notifyLoss(loss: WorkbookIncidentAuthorityLoss): void {
    for (const listener of [...this.lossListeners]) listener(loss);
  }
}
