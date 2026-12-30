import {
  assessmentsViewSchemaId,
  requireViewContract,
} from "@cartulary/view-contracts";
import {
  boundedRead,
  observeAsyncOperation,
} from "../../../services/asyncObservation";
import {
  type WorkbookInspectorFeedback,
  workbookInspectorLocalErrorFeedback,
  workbookInspectorMessageFeedback,
  workbookInspectorOperationFailureFeedback,
} from "../../inspector/workbookInspectorErrorModel";
import {
  type AssessmentCreateDraft,
  type AssessmentSubjectType,
  assessmentCreateErrors,
  followOnAssessmentDraft,
  initialAssessmentDraft,
} from "../../models/assessmentWorkbookModel";
import type { SecureTransactionIdPort } from "../../mutations/secureTransactionId";
import type {
  WorkbookMutationAuthority,
  WorkbookOwnerAuthorityPort,
} from "../../mutations/workbookMutationAuthority";
import { workbookFailureLifecycle } from "../../ports/WorkbookPortResult";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import {
  type AssessmentAppendEntry,
  type AssessmentAppendOutcome,
  type AssessmentAppendReceipt,
  type AssessmentAppendTransport,
  type AssessmentDraft,
  type AssessmentPresentationBinding,
  freezeAssessment,
} from "./assessmentOperation";

const contract = requireViewContract(assessmentsViewSchemaId);
type Snapshot = Readonly<{
  authority: WorkbookMutationAuthority | null;
  draft: AssessmentDraft | null;
  entries: readonly AssessmentAppendEntry[];
  preparing: boolean;
  errors: Readonly<Record<string, string>>;
  feedback: WorkbookInspectorFeedback | null;
  candidateRevision: number;
  reviewRevision: number;
}>;

/** Assessment intent and results outlive every inspector and sheet attachment. */
export class WorkbookAssessmentAuthoringOwner {
  private authority: WorkbookMutationAuthority | null = null;
  private actorId: string | null = null;
  private lifetime = 0;
  private generation = 0;
  private draft: AssessmentDraft | null = null;
  private preparing = false;
  private feedback: WorkbookInspectorFeedback | null = null;
  private errors: Readonly<Record<string, string>> = {};
  private candidateRevision = 0;
  private reviewRevision = 0;
  /** The accepted authority the current review was made under. */
  private reviewedAuthority: string | null = null;
  private entries = new Map<string, AssessmentAppendEntry>();
  private readonly versions = new Map<string, number>();
  private readonly rows = new Map<string, WorkbookQueryRow>();
  private readonly removals = new Map<string, number>();
  private readonly listeners = new Set<() => void>();
  private readonly refreshes = new Set<string>();
  private transport: AssessmentAppendTransport | null = null;
  private snapshot: Snapshot = {
    authority: null,
    draft: null,
    entries: [],
    preparing: false,
    errors: {},
    feedback: null,
    candidateRevision: 0,
    reviewRevision: 0,
  };
  constructor(
    readonly incidentId: string,
    private readonly ids: SecureTransactionIdPort,
    private readonly authorityPort: WorkbookOwnerAuthorityPort,
    private readonly effects: {
      readonly accepted: (
        receipt: AssessmentAppendReceipt,
        clientTxnId: string,
      ) => void;
      readonly refresh: () => Promise<void>;
    },
    private readonly observe = observeAsyncOperation,
  ) {}
  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };
  getSnapshot = () => this.snapshot;
  configure(transport: AssessmentAppendTransport) {
    this.transport = transport;
  }
  private publish() {
    this.snapshot = {
      authority: this.authority,
      draft: this.authority ? this.draft : null,
      entries: this.authority ? [...this.entries.values()] : [],
      preparing: !!this.authority && this.preparing,
      errors: this.authority ? this.errors : {},
      feedback: this.authority ? this.feedback : null,
      candidateRevision: this.candidateRevision,
      reviewRevision: this.reviewRevision,
    };
    for (const listener of this.listeners) listener();
  }
  setAuthority(authority: WorkbookMutationAuthority | null) {
    if (
      authority &&
      (authority.incidentId !== this.incidentId ||
        (this.actorId !== null && this.actorId !== authority.actorId))
    )
      this.retire();
    if (JSON.stringify(authority) === JSON.stringify(this.authority)) return;
    this.authority =
      authority?.incidentId === this.incidentId
        ? freezeAssessment({ ...authority })
        : null;
    if (this.authority) this.actorId = this.authority.actorId;
    this.generation++;
    // Suspension conceals without revising the review: only accepted
    // authority other than the one the review was made under revises it, so a
    // restored form stays attached in place (REQ-03-100).
    const accepted = this.authority ? JSON.stringify(this.authority) : null;
    if (accepted !== null && accepted !== this.reviewedAuthority) {
      this.reviewedAuthority = accepted;
      this.reviewRevision++;
    }
    this.candidateRevision++;
    this.publish();
  }
  suspend() {
    this.setAuthority(null);
  }
  closeIncident() {
    if (this.authority) this.setAuthority({ ...this.authority, closed: true });
  }
  retire() {
    this.lifetime++;
    this.generation++;
    this.reviewRevision++;
    this.reviewedAuthority = null;
    this.candidateRevision++;
    this.authority = null;
    this.actorId = null;
    this.draft = null;
    this.preparing = false;
    this.feedback = null;
    this.errors = {};
    this.entries.clear();
    this.refreshes.clear();
    this.versions.clear();
    this.rows.clear();
    this.removals.clear();
    this.publish();
  }
  canReplay() {
    return (
      !!this.authority?.sessionIdentity &&
      ["editor", "reviewer", "admin"].includes(this.authority.role)
    );
  }
  canSubmit() {
    return this.canReplay() && this.authority?.closed === false;
  }
  get busy() {
    return (
      this.preparing ||
      [...this.entries.values()].some(
        (entry) =>
          entry.transportPending ||
          entry.phase === "uncertain" ||
          entry.phase === "submitting",
      )
    );
  }
  /** Admitted writes awaiting settlement; excludes acknowledged refresh reads. */
  get unsettledMutationCount() {
    return (
      Number(this.preparing) +
      [...this.entries.values()].filter(
        (entry) =>
          !entry.receipt &&
          (entry.phase === "submitting" || entry.phase === "uncertain"),
      ).length
    );
  }
  openStandalone() {
    return this.open(null);
  }
  openFollowOn(row: WorkbookQueryRow | null) {
    if (
      !row ||
      row.row_version < (this.latestVersion(row.record_id) ?? 0) ||
      this.wasRemoved(row.record_id, row.row_version)
    ) {
      this.reject("Select a current assessment before creating a follow-on.");
      return false;
    }
    return this.open(row);
  }
  /**
   * A fresh draft for one selected host or identity (Core 03 REQ-03-320). It
   * seeds only the subject reference and type and names no origin record, so
   * nothing about the subject's own row is copied or succeeded.
   */
  openForSubject(subject: {
    readonly recordId: string;
    readonly subjectType: AssessmentSubjectType;
    readonly displayText: string;
  }) {
    if (!this.admitNewDraft()) return false;
    this.begin(
      {
        ...initialAssessmentDraft(contract, {
          subjectRecordId: subject.recordId,
          subjectType: subject.subjectType,
        }),
        subjectDisplayText: subject.displayText,
      },
      "standalone",
      null,
    );
    return true;
  }
  private admitNewDraft() {
    if (!this.canSubmit()) {
      this.reject("Assessment creation requires an active editor role.");
      return false;
    }
    if (this.draft || this.busy) {
      this.feedback = workbookInspectorMessageFeedback(
        "Your unfinished assessment is kept. Resume it, or discard it before starting another.",
        "polite",
      );
      this.publish();
      return false;
    }
    return true;
  }
  private begin(
    values: AssessmentCreateDraft,
    mode: AssessmentDraft["mode"],
    origin: AssessmentDraft["origin"],
  ) {
    this.draft = freezeAssessment({ values, mode, origin, revision: 0 });
    this.errors = {};
    this.feedback = null;
    this.publish();
  }
  private open(row: WorkbookQueryRow | null) {
    if (!this.admitNewDraft()) return false;
    const values = row
      ? followOnAssessmentDraft(contract, row)
      : initialAssessmentDraft(contract);
    if (!values) {
      this.reject("The selected assessment has no valid subject.");
      return false;
    }
    this.begin(
      values,
      row ? "follow_on" : "standalone",
      row ? { recordId: row.record_id, rowVersion: row.row_version } : null,
    );
    return true;
  }
  updateDraft(update: (draft: AssessmentCreateDraft) => AssessmentCreateDraft) {
    if (!this.draft || this.busy || !this.canSubmit()) return;
    this.draft = freezeAssessment({
      ...this.draft,
      revision: this.draft.revision + 1,
      values: structuredClone(update(structuredClone(this.draft.values))),
    });
    this.errors = {};
    this.feedback = null;
    this.publish();
  }
  discardDraft() {
    if (this.busy) return false;
    this.draft = null;
    this.errors = {};
    this.feedback = null;
    this.reviewRevision++;
    this.publish();
    return true;
  }
  reject(message: string) {
    this.feedback = workbookInspectorLocalErrorFeedback(message);
    this.publish();
  }
  observeCandidates(recordId?: string) {
    this.candidateRevision++;
    if (
      !recordId ||
      this.draft?.values.subjectRecordId === recordId ||
      this.draft?.values.supportRecordIds.includes(recordId)
    )
      this.reviewRevision++;
    this.publish();
  }
  surfaceAttached() {
    for (const entry of this.entries.values())
      if (entry.receipt && entry.refresh === "required")
        void this.retryRefresh(entry.attempt.clientTxnId);
  }
  latestVersion(id: string) {
    return this.authority ? (this.versions.get(id) ?? null) : null;
  }
  latestRow(id: string) {
    const row = this.rows.get(id);
    return this.authority &&
      row &&
      row.row_version >= (this.versions.get(id) ?? 0)
      ? row
      : null;
  }
  wasRemoved(id: string, version: number) {
    return !!this.authority && (this.removals.get(id) ?? 0) >= version;
  }
  acceptVersion(id: string, version: number, removed = false) {
    if (!this.authority || version <= (this.versions.get(id) ?? 0)) return;
    this.versions.set(id, version);
    if (removed) {
      this.removals.set(id, version);
      this.rows.delete(id);
    }
    if (this.draft?.origin?.recordId === id) this.reviewRevision++;
    this.publish();
  }
  acceptRow(row: WorkbookQueryRow) {
    if (
      !this.authority ||
      row.row_version < (this.versions.get(row.record_id) ?? 0) ||
      this.wasRemoved(row.record_id, row.row_version)
    )
      return this.latestRow(row.record_id);
    const previous = this.rows.get(row.record_id);
    if (previous && previous.row_version >= row.row_version) return previous;
    if (
      this.draft?.origin?.recordId === row.record_id &&
      row.row_version >
        (this.versions.get(row.record_id) ?? this.draft.origin.rowVersion)
    )
      this.reviewRevision++;
    this.versions.set(row.record_id, row.row_version);
    this.removals.delete(row.record_id);
    const accepted = freezeAssessment(structuredClone(row));
    this.rows.set(row.record_id, accepted);
    this.publish();
    return accepted;
  }
  /** Freshness before admission, replay and refresh is the incident's single observation. */
  private async recheck(
    signal: AbortSignal,
    mode: "create" | "replay" | "read" = "create",
  ) {
    if (!this.authority)
      throw new Error(
        "Your access could not be checked. Try again when it is restored.",
      );
    const before = this.authority;
    const lifetime = this.lifetime;
    const current = await boundedRead(
      (observed) => this.authorityPort.observeCurrent(observed),
      signal,
    );
    if (lifetime !== this.lifetime || signal.aborted)
      throw new Error("Your access changed. Review your assessment.");
    const authority = this.authority;
    if (
      !current ||
      !authority ||
      authority.actorId !== before.actorId ||
      (mode === "replay" && !this.canReplay()) ||
      (mode === "create" && !this.canSubmit())
    )
      throw new Error("Creating an assessment needs editor access.");
  }
  async submit(binding: AssessmentPresentationBinding) {
    if (this.busy || !this.draft || !binding.isCurrent()) return;
    if (!this.canSubmit() || !this.transport) {
      this.reject("Assessment creation requires an active editor role.");
      return;
    }
    this.errors = assessmentCreateErrors(this.draft.values);
    if (Object.keys(this.errors).length) {
      this.reject(
        Object.values(this.errors)[0] ??
          "Complete the required assessment fields.",
      );
      return;
    }
    const draft = this.draft;
    const lifetime = this.lifetime;
    const reviewRevision = this.reviewRevision;
    this.preparing = true;
    this.feedback = null;
    this.publish();
    try {
      await this.recheck(new AbortController().signal);
      if (
        lifetime !== this.lifetime ||
        !binding.isCurrent() ||
        this.draft !== draft ||
        this.reviewRevision !== reviewRevision ||
        !this.authority
      )
        return;
      const attempt = this.transport.capture(
        { authority: this.authority, draft, sheetRef: binding.sheetRef },
        this.ids.create("assessment"),
      );
      this.entries.set(
        attempt.clientTxnId,
        freezeAssessment({
          attempt,
          phase: "submitting",
          transportPending: true,
          receipt: null,
          refresh: "none",
          message: null,
        }),
      );
      this.preparing = false;
      this.publish();
      await this.dispatch(attempt.clientTxnId, false);
    } catch (error) {
      if (lifetime === this.lifetime)
        this.reject(
          error instanceof Error
            ? error.message
            : "The assessment could not be prepared.",
        );
    } finally {
      if (lifetime === this.lifetime) {
        this.preparing = false;
        this.publish();
      }
    }
  }
  private replace(id: string, patch: Partial<AssessmentAppendEntry>) {
    const entry = this.entries.get(id);
    if (!entry) return;
    this.entries.set(id, freezeAssessment({ ...entry, ...patch }));
    this.publish();
  }
  private receive(
    id: string,
    outcome: AssessmentAppendOutcome,
    replay: boolean,
    origin: number,
  ) {
    const entry = this.entries.get(id);
    if (!entry || entry.receipt) return;
    if (outcome.kind === "accepted") {
      const receipt = freezeAssessment(structuredClone(outcome.receipt));
      this.replace(id, {
        phase: "accepted",
        receipt,
        refresh: "required",
        message: null,
      });
      if (
        this.draft === entry.attempt.review.draft ||
        this.draft?.revision === entry.attempt.review.draft.revision
      )
        this.draft = null;
      this.feedback = workbookInspectorMessageFeedback(
        "Assessment created.",
        "polite",
      );
      this.acceptRow(receipt.data.row);
      this.effects.accepted(receipt, id);
      this.publish();
      if (this.authority) void this.retryRefresh(id);
    } else if (
      outcome.kind === "rejected" &&
      !replay &&
      entry.phase !== "uncertain"
    ) {
      this.replace(id, { phase: "rejected", message: outcome.failure.message });
      this.feedback = workbookInspectorOperationFailureFeedback(
        outcome.failure,
      );
      this.publish();
    } else {
      this.replace(id, {
        phase: "uncertain",
        message:
          outcome.kind === "rejected"
            ? outcome.failure.message
            : "The outcome of the assessment is unknown. Choose Send again before starting another.",
      });
    }
    if (
      outcome.kind === "rejected" &&
      workbookFailureLifecycle(outcome.failure).kind === "authority_unavailable"
    )
      this.authorityPort.reportUncertain(origin);
  }
  private async dispatch(id: string, replay: boolean) {
    const entry = this.entries.get(id);
    const transport = this.transport;
    if (!entry || !transport) return;
    const lifetime = this.lifetime;
    const origin = this.authorityPort.revision();
    const observation = this.observe(async (signal) => {
      const outcome = await transport.send(entry.attempt, signal);
      if (lifetime === this.lifetime) this.receive(id, outcome, replay, origin);
      return outcome;
    });
    void observation.settled.then(() => {
      if (lifetime === this.lifetime)
        this.replace(id, { transportPending: false });
    });
    const result = await observation.result;
    if (
      lifetime === this.lifetime &&
      result.kind !== "completed" &&
      !this.entries.get(id)?.receipt
    )
      this.replace(id, {
        phase: "uncertain",
        message:
          "The outcome of the assessment is unknown. Choose Send again before starting another.",
      });
  }
  async replay(id: string) {
    const entry = this.entries.get(id);
    if (
      entry?.phase !== "uncertain" ||
      entry.transportPending ||
      this.preparing ||
      !this.canReplay()
    )
      return;
    const lifetime = this.lifetime;
    this.preparing = true;
    this.publish();
    try {
      await this.recheck(new AbortController().signal, "replay");
      if (
        lifetime !== this.lifetime ||
        this.entries.get(id)?.receipt ||
        this.authority?.actorId !== entry.attempt.review.authority.actorId
      )
        return;
      this.replace(id, {
        phase: "submitting",
        transportPending: true,
        message: null,
      });
      this.preparing = false;
      this.publish();
      await this.dispatch(id, true);
    } catch (error) {
      if (lifetime === this.lifetime)
        this.replace(id, {
          message:
            error instanceof Error
              ? error.message
              : "Your access could not be checked.",
        });
    } finally {
      if (lifetime === this.lifetime) {
        this.preparing = false;
        this.publish();
      }
    }
  }
  async retryRefresh(id: string) {
    const entry = this.entries.get(id);
    if (
      !this.authority ||
      !entry?.receipt ||
      entry.refresh === "complete" ||
      this.refreshes.has(id)
    )
      return;
    const lifetime = this.lifetime;
    let generation = this.generation;
    this.refreshes.add(id);
    this.replace(id, { refresh: "refreshing" });
    try {
      await this.recheck(new AbortController().signal, "read");
      if (lifetime !== this.lifetime || !this.authority) return;
      generation = this.generation;
      await boundedRead(
        () => this.effects.refresh(),
        new AbortController().signal,
      );
      if (lifetime === this.lifetime && generation === this.generation)
        this.replace(id, { refresh: "complete", message: null });
      else if (lifetime === this.lifetime)
        this.replace(id, { refresh: "required" });
    } catch {
      if (lifetime === this.lifetime)
        this.replace(id, {
          refresh: "required",
          message:
            "The view could not be refreshed. Retry refresh; this sends no new assessment.",
        });
    } finally {
      if (lifetime === this.lifetime) this.refreshes.delete(id);
    }
  }
}
