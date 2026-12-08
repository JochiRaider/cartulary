import {
  getReferencePickerTarget,
  getViewContract,
  type InspectorFeatureGroup,
  partiesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import {
  boundedRead,
  observeAsyncOperation,
} from "../../../services/asyncObservation";
import type { SheetRef } from "../../../shared/sheetRef";
import { readWorkbookAuthoringRecord } from "../../adapters/readWorkbookAuthoringRecord";
import { acceptedRecordMutation } from "../../adapters/workbookRecordPatchTransport";
import type { RecordChangedMessage } from "../../collaboration/workbookCollaborationMessages";
import type { WorkbookInspectorLiveRowBinding } from "../../inspector/workbookInspectorSubject";
import { emptyWorkbookQueryState } from "../../models/workbookQuery";
import type { SecureTransactionIdPort } from "../../mutations/secureTransactionId";
import type {
  WorkbookMutationAuthority,
  WorkbookOwnerAuthorityPort,
} from "../../mutations/workbookMutationAuthority";
import type { WorkbookAuthoringReadPort } from "../../ports/WorkbookAuthoringReadPort";
import { workbookFailureLifecycle } from "../../ports/WorkbookPortResult";
import type { WorkbookSourceWriteSettlement } from "../../ports/WorkbookSourceWriteCoordination";
import { freezeWorkbookValue } from "../../utils/freezeWorkbookValue";
import { retainWorkbookReferenceLabels } from "../../utils/retainWorkbookReferenceLabels";
import {
  type AnchoredEvidenceAnchor,
  type AnchoredEvidenceDraft,
  anchoredEvidenceReceiptMatches,
  buildAnchoredEvidenceDraft,
  evidenceAnchorInput,
  prepareAnchoredEvidence,
} from "./anchoredEvidenceModel";
import type {
  AnchoredEvidenceEntry,
  AnchoredEvidenceOutcome,
  AnchoredEvidenceReceipt,
  AnchoredEvidenceTransport,
} from "./anchoredEvidenceOperation";
import type { EvidenceWorkAttention } from "./evidenceWorkAttention";

type Snapshot = Readonly<{
  attention: readonly { recordId: string; attention: EvidenceWorkAttention }[];
  authority: WorkbookMutationAuthority | null;
  draft: AnchoredEvidenceDraft | null;
  attachment: symbol | null;
  errors: Readonly<Record<string, string>>;
  message: string | null;
  candidateRevision: number;
  needsReview: boolean;
  preparing: boolean;
  entries: readonly AnchoredEvidenceEntry[];
}>;

/**
 * One anchored Evidence author per account/incident (Core 03 REQ-03-326).
 * The create and the anchor attachment are one write; presentation never
 * owns the draft.
 */
export class WorkbookAnchoredEvidenceOwner {
  private transport: AnchoredEvidenceTransport | null = null;
  private readonly entries = new Map<string, AnchoredEvidenceEntry>();
  private readonly dispatches = new Map<string, number>();
  private readonly refreshes = new Set<string>();
  private readonly notified = new Set<string>();
  private sourceCoordinator:
    | ((recordId: string, signal: AbortSignal) => Promise<boolean>)
    | null = null;
  private authority: WorkbookMutationAuthority | null = null;
  private actorId: string | null = null;
  private lifetime = 0;
  private generation = 0;
  private reader: WorkbookAuthoringReadPort | null = null;
  private draft: AnchoredEvidenceDraft | null = null;
  private attachment: symbol | null = null;
  private focusAttachment: symbol | null = null;
  private nextDraft = 0;
  private preparing = false;
  private candidateRevision = 0;
  private reviewRevision = 0;
  private reviewedRevision = 0;
  /** The accepted authority the current review was made under. */
  private reviewedAuthority: string | null = null;
  private errors: Readonly<Record<string, string>> = {};
  private message: string | null = null;
  private readonly versions = new Map<string, number>();
  private readonly removed = new Map<string, number>();
  private readonly listeners = new Set<() => void>();
  private snapshot: Snapshot = {
    attention: [],
    authority: null,
    draft: null,
    attachment: null,
    errors: {},
    message: null,
    candidateRevision: 0,
    needsReview: false,
    preparing: false,
    entries: [],
  };
  constructor(
    readonly incidentId: string,
    private readonly ids: SecureTransactionIdPort,
    private readonly authorityPort: WorkbookOwnerAuthorityPort,
    private readonly effects?: {
      coordinate(
        anchor: AnchoredEvidenceAnchor,
        signal: AbortSignal,
      ): Promise<WorkbookSourceWriteSettlement>;
      accepted(receipt: AnchoredEvidenceReceipt, id: string): void;
      refresh(
        views: readonly string[],
        records: readonly string[],
      ): Promise<void>;
    },
    private readonly observeTransport = observeAsyncOperation,
  ) {}
  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };
  getSnapshot = () => this.snapshot;
  getAttentionSnapshot = () => this.snapshot.attention;
  configure(
    reader: WorkbookAuthoringReadPort,
    transport?: AnchoredEvidenceTransport,
  ) {
    if (transport) this.transport = transport;
    this.reader = reader;
  }
  getReader() {
    return this.reader;
  }
  /** Retained work is attended on the record whose inspector started it. */
  private attention(): Snapshot["attention"] {
    if (!this.authority) return [];
    const entries: { recordId: string; attention: EvidenceWorkAttention }[] =
      [];
    const draft = this.draft;
    if (draft)
      entries.push({
        recordId: draft.origin.subject.recordId,
        attention: {
          workId: `anchored-evidence-draft:${this.incidentId}:${draft.id}`,
          category: this.preparing
            ? "in_progress"
            : this.reviewRevision !== this.reviewedRevision
              ? "review"
              : "draft",
          label: "Unfinished Evidence metadata",
          outcomeIdentity: `draft:${draft.id}:${draft.revision}`,
        },
      });
    for (const entry of this.entries.values()) {
      if (entry.phase === "rejected" || entry.refresh === "complete") continue;
      entries.push({
        recordId: entry.attempt.review.draft.origin.subject.recordId,
        attention: {
          workId: `anchored-evidence:${this.incidentId}:${entry.attempt.clientTxnId}`,
          category:
            entry.phase === "uncertain"
              ? "uncertain"
              : entry.receipt
                ? "refresh"
                : "in_progress",
          label: entry.receipt
            ? "Evidence created; refresh pending"
            : entry.phase === "uncertain"
              ? "Evidence creation outcome unconfirmed"
              : "Creating Evidence",
          outcomeIdentity: `${entry.attempt.clientTxnId}:${entry.phase}:${entry.refresh}`,
        },
      });
    }
    return freezeWorkbookValue(entries);
  }
  private publish() {
    this.snapshot = {
      attention: this.attention(),
      authority: this.authority,
      draft: this.authority ? this.draft : null,
      attachment: this.authority ? this.attachment : null,
      errors: this.authority ? this.errors : {},
      message: this.authority ? this.message : null,
      candidateRevision: this.candidateRevision,
      needsReview: this.reviewRevision !== this.reviewedRevision,
      preparing: !!this.authority && this.preparing,
      entries: this.authority ? [...this.entries.values()] : [],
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
        ? freezeWorkbookValue({ ...authority })
        : null;
    if (this.authority) this.actorId = this.authority.actorId;
    else this.focusAttachment = null;
    this.generation++;
    // Suspension conceals without revising the review: only accepted
    // authority other than the one the review was made under revises it, so a
    // restored form returns in place (REQ-03-100).
    const accepted = this.authority ? JSON.stringify(this.authority) : null;
    if (accepted !== null && accepted !== this.reviewedAuthority) {
      this.reviewedAuthority = accepted;
      this.reviewRevision++;
    }
    this.candidateRevision++;
    if (this.draft)
      this.draft = freezeWorkbookValue({ ...this.draft, labels: {} });
    this.publish();
  }
  suspend() {
    this.setAuthority(null);
  }
  closeIncident() {
    if (this.authority) this.setAuthority({ ...this.authority, closed: true });
  }
  retire() {
    this.focusAttachment = null;
    this.entries.clear();
    this.dispatches.clear();
    this.refreshes.clear();
    this.notified.clear();
    this.lifetime++;
    this.generation++;
    this.authority = null;
    this.actorId = null;
    this.draft = null;
    this.attachment = null;
    this.errors = {};
    this.message = null;
    this.preparing = false;
    this.versions.clear();
    this.removed.clear();
    this.reviewRevision++;
    this.reviewedAuthority = null;
    this.candidateRevision++;
    this.publish();
  }
  canSubmit() {
    return (
      !!this.authority?.sessionIdentity &&
      !this.authority.closed &&
      ["editor", "reviewer", "admin"].includes(this.authority.role)
    );
  }
  canReplay() {
    return (
      !!this.authority?.sessionIdentity &&
      ["editor", "reviewer", "admin"].includes(this.authority.role)
    );
  }
  get busy() {
    return (
      this.preparing ||
      [...this.entries.values()].some(
        (entry) => entry.phase === "submitting" || entry.phase === "uncertain",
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
  registerSourceCoordinator(
    coordinate: (recordId: string, signal: AbortSignal) => Promise<boolean>,
  ) {
    this.sourceCoordinator = coordinate;
    return () => {
      if (this.sourceCoordinator === coordinate) this.sourceCoordinator = null;
    };
  }
  begin(
    subject: WorkbookInspectorLiveRowBinding,
    feature: InspectorFeatureGroup,
    sheetRef: SheetRef,
    attachment: symbol,
  ) {
    if (!this.canSubmit() || !this.authority) return false;
    if (this.draft || this.busy) {
      this.message =
        "Your Evidence draft is retained. Resume it or explicitly discard it before starting another.";
      this.publish();
      return false;
    }
    const draft = buildAnchoredEvidenceDraft(
      ++this.nextDraft,
      this.authority,
      subject,
      feature,
      sheetRef,
    );
    if (!draft) return false;
    this.draft = draft;
    this.attachment = attachment;
    this.focusAttachment = attachment;
    this.errors = {};
    this.message = null;
    this.reviewedRevision = this.reviewRevision;
    this.versions.set(
      subject.subject.recordId,
      Math.max(
        subject.subject.rowVersion,
        this.versions.get(subject.subject.recordId) ?? 0,
      ),
    );
    this.publish();
    return true;
  }
  update(
    field: string,
    value: string,
    labels: Readonly<Record<string, string>> = {},
  ) {
    if (
      !this.draft ||
      this.busy ||
      !this.canSubmit() ||
      !this.draft.target.fieldMap[field]?.createWritable
    )
      return;
    const values = { ...this.draft.values, [field]: value };
    const contract = this.draft.target;
    this.draft = freezeWorkbookValue({
      ...this.draft,
      revision: this.draft.revision + 1,
      values,
      labels: retainWorkbookReferenceLabels(
        contract.fields
          .filter((field) =>
            getReferencePickerTarget(contract.viewSchemaId, field.fieldKey),
          )
          .map((field) => values[field.fieldKey] ?? ""),
        { ...this.draft.labels, ...labels },
      ),
    });
    this.errors = {};
    this.message = null;
    this.publish();
  }
  /** Clearing creates unanchored Evidence; it keeps every metadata value. */
  clearAnchor() {
    if (!this.draft?.anchor || this.busy || !this.canSubmit()) return;
    this.draft = freezeWorkbookValue({
      ...this.draft,
      revision: this.draft.revision + 1,
      anchor: null,
    });
    this.reviewRevision++;
    this.reviewedRevision = this.reviewRevision;
    this.errors = Object.fromEntries(
      Object.entries(this.errors).filter(
        ([key]) => key !== evidenceAnchorInput,
      ),
    );
    this.message = null;
    this.publish();
  }
  /**
   * Whether `begin` or `resume` opened this attachment since the owner was
   * last concealed. Forms move focus only then, so re-exposure after
   * suspension restores the form in place without moving focus.
   */
  opensWithFocus(attachment: symbol) {
    return (
      !!this.authority &&
      this.attachment === attachment &&
      this.focusAttachment === attachment
    );
  }
  resume(attachment: symbol) {
    if (this.draft && this.authority && this.attachment !== attachment) {
      this.attachment = attachment;
      this.focusAttachment = attachment;
      this.publish();
    }
  }
  detach(attachment: symbol) {
    if (this.attachment === attachment) {
      this.attachment = null;
      this.publish();
    }
  }
  discard() {
    if (!this.authority || this.busy) return;
    this.draft = null;
    this.attachment = null;
    this.errors = {};
    this.message = null;
    this.reviewRevision++;
    this.publish();
  }
  observe(recordId?: string, version?: number) {
    if (!this.authority) return;
    if (recordId && version !== undefined) {
      if (version <= (this.versions.get(recordId) ?? 0)) return;
      this.versions.set(recordId, version);
    }
    this.candidateRevision++;
    if (
      this.draft &&
      (!recordId ||
        recordId === this.draft.anchor?.recordId ||
        Object.values(this.draft.values).includes(recordId))
    ) {
      // A changed anchor or reference invalidates readiness, not retained work.
      this.reviewRevision++;
      this.draft = freezeWorkbookValue({ ...this.draft, labels: {} });
    }
    this.publish();
  }
  validate() {
    if (!this.draft) return false;
    const errors = prepareAnchoredEvidence(this.draft).errors;
    this.errors = errors;
    this.publish();
    return !Object.keys(errors).length;
  }
  /** Freshness before admission, replay and refresh is the incident's single observation. */
  private async currentAuthority(
    actorId: string,
    editing: boolean,
    signal: AbortSignal,
  ) {
    const lifetime = this.lifetime;
    if (!this.authority)
      throw new Error(
        "Current authority is unavailable. Retry the authorization read.",
      );
    const current = await boundedRead(
      (observed) => this.authorityPort.observeCurrent(observed),
      signal,
    );
    if (lifetime !== this.lifetime || signal.aborted)
      throw new Error("Authority changed. Review again.");
    const authority = this.authority;
    if (
      !current ||
      !authority ||
      authority.actorId !== actorId ||
      (editing && !this.canReplay())
    )
      throw new Error("Current edit access could not be verified.");
    return authority;
  }
  /**
   * Fresh authority, capability, anchor and Party references. With
   * `acceptVersion` a changed anchor version is taken as reviewed; without it
   * the change invalidates readiness (Core 03 REQ-03-258).
   */
  private async currentReview(
    draft: AnchoredEvidenceDraft,
    acceptVersion: boolean,
  ) {
    const reader = this.reader,
      lifetime = this.lifetime;
    if (!reader) throw new Error("Creation discovery is unavailable.");
    const signal = new AbortController().signal;
    const authority = await this.currentAuthority(draft.actorId, true, signal);
    if (!this.canSubmit())
      throw new Error(
        "Creation requires an active incident and current edit access.",
      );
    const generation = this.generation,
      revision = this.reviewRevision;
    await boundedRead(
      (observed) =>
        reader.verify(
          {
            source: { viewSchemaId: draft.origin.subject.viewSchemaId },
            target: draft.target,
            feature: draft.origin.feature,
          },
          observed,
        ),
      signal,
    );
    const errors = prepareAnchoredEvidence(draft).errors;
    let anchor = draft.anchor;
    if (anchor) {
      const row = await readWorkbookAuthoringRecord(
        reader,
        anchor.viewSchemaId,
        anchor.recordId,
        signal,
      );
      if (!row || row.row_version <= (this.removed.get(anchor.recordId) ?? 0))
        errors[evidenceAnchorInput] =
          "The anchor is unavailable. Clear it to create unanchored Evidence; your input is retained.";
      else if (row.row_version < (this.versions.get(anchor.recordId) ?? 0))
        throw new Error(
          "The anchor projection is behind a known change. Retry review.",
        );
      else if (!acceptVersion && row.row_version !== anchor.rowVersion) {
        this.reviewRevision++;
        throw new Error("The anchor changed. Review before creating.");
      } else anchor = { ...anchor, rowVersion: row.row_version };
    }
    // Party and record references are confirmed on their surfaces before
    // submission. A member reference is confirmed by the create route alone.
    for (const field of draft.target.fields) {
      const target = getReferencePickerTarget(
        draft.target.viewSchemaId,
        field.fieldKey,
      );
      const id = draft.values[field.fieldKey];
      if (
        !target ||
        target.identityKind === "incident_member" ||
        !id ||
        errors[field.fieldKey]
      )
        continue;
      let found = false;
      for (const viewSchemaId of target.viewSchemaIds)
        if (
          await readWorkbookAuthoringRecord(reader, viewSchemaId, id, signal)
        ) {
          found = true;
          break;
        }
      if (!found)
        errors[field.fieldKey] =
          target.identityKind === "party"
            ? "This Party is unavailable. Choose another reference or remove it."
            : "This record is unavailable. Choose another reference or remove it.";
    }
    if (
      lifetime !== this.lifetime ||
      generation !== this.generation ||
      revision !== this.reviewRevision ||
      this.draft?.id !== draft.id ||
      this.draft.revision !== draft.revision
    )
      throw new Error("Context changed. Review the retained draft.");
    if (Object.keys(errors).length) {
      this.errors = errors;
      throw new Error(
        "Correct the highlighted fields. Your input is retained.",
      );
    }
    return freezeWorkbookValue({ authority, draft: { ...draft, anchor } });
  }
  async review() {
    const draft = this.draft,
      lifetime = this.lifetime;
    if (!draft || this.busy || !this.canSubmit()) return;
    this.preparing = true;
    this.publish();
    try {
      const review = await this.currentReview(draft, true);
      if (lifetime !== this.lifetime) return;
      this.draft = freezeWorkbookValue({
        ...review.draft,
        revision: draft.revision + 1,
      });
      this.reviewedRevision = this.reviewRevision;
      this.errors = {};
      this.message = draft.anchor
        ? "Anchor, metadata and creation access reviewed."
        : "Metadata and creation access reviewed.";
    } catch (error) {
      if (lifetime === this.lifetime) {
        this.message = this.safeMessage(error);
        this.reviewRevision++;
      }
    } finally {
      if (lifetime === this.lifetime) {
        this.preparing = false;
        this.publish();
      }
    }
  }
  async submit(attachment: symbol) {
    const draft = this.draft,
      lifetime = this.lifetime,
      transport = this.transport;
    if (
      !draft ||
      this.busy ||
      !this.canSubmit() ||
      this.attachment !== attachment ||
      !transport
    )
      return;
    if (this.reviewRevision !== this.reviewedRevision) {
      this.message =
        "Review the anchor and access before creating this retained Evidence.";
      this.publish();
      return;
    }
    if (!this.validate()) return;
    // Reserve before any await: two activation handlers in one frame share one attempt.
    this.preparing = true;
    this.message = null;
    this.publish();
    try {
      const anchor = draft.anchor;
      if (anchor) {
        const coordinated = await boundedRead(async (signal) => {
          if (
            anchor.viewSchemaId === timelineViewSchemaId &&
            this.sourceCoordinator &&
            !(await this.sourceCoordinator(anchor.recordId, signal))
          )
            return false;
          if (!this.effects) return true;
          const settlement = await this.effects.coordinate(anchor, signal);
          if (settlement.kind !== "settled") return false;
          this.versions.set(
            anchor.recordId,
            Math.max(
              this.versions.get(anchor.recordId) ?? 0,
              settlement.minimumRowVersion,
            ),
          );
          return true;
        }, new AbortController().signal);
        if (!coordinated)
          throw new Error(
            "Resolve earlier saves or conflicts on the anchor before creating. Your Evidence is retained.",
          );
      }
      const review = await this.currentReview(draft, false);
      if (
        lifetime !== this.lifetime ||
        this.attachment !== attachment ||
        this.draft?.revision !== draft.revision ||
        this.reviewRevision !== this.reviewedRevision
      )
        return;
      const attempt = transport.capture(
        review,
        this.ids.create("anchored-evidence-create"),
      );
      this.entries.set(
        attempt.clientTxnId,
        freezeWorkbookValue({
          attempt,
          phase: "submitting",
          uncertain: false,
          transportPending: true,
          receipt: null,
          failure: null,
          refresh: "none",
          observations: [],
          message: null,
        }),
      );
      this.preparing = false;
      this.publish();
      await this.dispatch(attempt.clientTxnId);
    } catch (error) {
      if (lifetime === this.lifetime) this.message = this.safeMessage(error);
    } finally {
      if (lifetime === this.lifetime) {
        this.preparing = false;
        this.publish();
      }
    }
  }
  private safeMessage(error: unknown) {
    return error instanceof Error
      ? error.message
      : "The Evidence could not be prepared. Your draft is retained.";
  }
  private replace(id: string, patch: Partial<AnchoredEvidenceEntry>) {
    const entry = this.entries.get(id);
    if (!entry) return;
    this.entries.set(id, freezeWorkbookValue({ ...entry, ...patch }));
    this.publish();
  }
  private acceptEffects(id: string) {
    const entry = this.entries.get(id);
    if (!entry?.receipt || !this.authority || this.notified.has(id)) return;
    this.effects?.accepted(entry.receipt, id);
    this.notified.add(id);
  }
  private receive(
    id: string,
    outcome: AnchoredEvidenceOutcome,
    dispatch: number,
    origin: number,
  ) {
    const entry = this.entries.get(id);
    if (!entry || entry.receipt) return;
    if (outcome.kind === "accepted") {
      const receipt = outcome.receipt;
      if (
        typeof receipt.meta?.request_id !== "string" ||
        !receipt.meta.request_id.trim() ||
        !acceptedRecordMutation(
          receipt.data,
          entry.attempt.review.draft.target.viewSchemaId,
        ) ||
        !anchoredEvidenceReceiptMatches(
          entry.attempt.review.draft.anchor,
          receipt.data,
        )
      ) {
        this.receive(id, { kind: "uncertain" }, dispatch, origin);
        return;
      }
      // The complete receipt is monotonic and retained before any effects or clearing.
      this.entries.set(
        id,
        freezeWorkbookValue({
          ...entry,
          phase: "accepted",
          receipt: structuredClone(receipt),
          transportPending: false,
          failure: null,
          refresh: "required",
          message: "Evidence created. Refreshing views…",
        }),
      );
      if (
        this.draft?.id === entry.attempt.review.draft.id &&
        this.draft.revision === entry.attempt.review.draft.revision
      ) {
        this.draft = null;
        this.attachment = null;
        this.errors = {};
      }
      this.message = "Evidence created.";
      this.publish();
      try {
        this.acceptEffects(id);
      } catch {
        /* Receipt remains accepted; reconciliation retries effects. */
      }
      void this.retryRefresh(id);
      return;
    }
    if (this.dispatches.get(id) !== dispatch) return;
    if (outcome.kind === "rejected" && !entry.uncertain) {
      this.replace(id, {
        phase: "rejected",
        transportPending: false,
        failure: outcome.failure,
        message: outcome.failure.message,
      });
      this.message = outcome.failure.message;
      if (
        outcome.failure.kind === "validation" &&
        this.draft?.id === entry.attempt.review.draft.id
      ) {
        this.errors = Object.fromEntries(
          (outcome.failure.fields ?? []).flatMap(({ field }) =>
            field === evidenceAnchorInput
              ? [
                  [
                    field,
                    "The anchor is unavailable. Clear it to create unanchored Evidence; your input is retained.",
                  ],
                ]
              : this.draft?.target.fieldMap[field]?.createWritable
                ? [
                    [
                      field,
                      "This value could not be accepted. Review it and try again.",
                    ],
                  ]
                : [],
          ),
        );
      }
      if (outcome.failure.kind !== "validation") this.reviewRevision++;
    } else
      this.replace(id, {
        phase: "uncertain",
        uncertain: true,
        transportPending: false,
        message:
          "The result is unconfirmed. Recover this exact submission before editing or creating more Evidence.",
      });
    if (
      outcome.kind === "rejected" &&
      workbookFailureLifecycle(outcome.failure).kind === "authority_unavailable"
    )
      this.authorityPort.reportUncertain(origin);
    this.publish();
  }
  private async dispatch(id: string) {
    const entry = this.entries.get(id),
      transport = this.transport,
      lifetime = this.lifetime;
    if (!entry || entry.receipt || !transport) return;
    const sequence = (this.dispatches.get(id) ?? 0) + 1;
    this.dispatches.set(id, sequence);
    const origin = this.authorityPort.revision();
    const observed = this.observeTransport(async (signal) => {
      let outcome: AnchoredEvidenceOutcome;
      try {
        outcome = await transport.send(entry.attempt, signal);
      } catch {
        outcome = { kind: "uncertain" };
      }
      if (lifetime === this.lifetime)
        this.receive(id, outcome, sequence, origin);
      return outcome;
    });
    const result = await observed.result;
    if (
      lifetime !== this.lifetime ||
      this.entries.get(id)?.receipt ||
      this.dispatches.get(id) !== sequence
    )
      return;
    if (result.kind !== "completed")
      this.receive(id, { kind: "uncertain" }, sequence, origin);
  }
  async replay(id: string) {
    const entry = this.entries.get(id),
      lifetime = this.lifetime;
    if (
      entry?.phase !== "uncertain" ||
      entry.transportPending ||
      this.preparing ||
      !this.canReplay()
    )
      return;
    this.preparing = true;
    this.publish();
    try {
      await this.currentAuthority(
        entry.attempt.review.authority.actorId,
        true,
        new AbortController().signal,
      );
      // Exact replay must not fresh-read a deleted anchor or reject a closed incident.
      if (lifetime !== this.lifetime || this.entries.get(id)?.receipt) return;
      this.replace(id, {
        phase: "submitting",
        transportPending: true,
        message: null,
      });
      this.preparing = false;
      await this.dispatch(id);
    } catch {
      if (lifetime === this.lifetime)
        this.replace(id, {
          message: "Current authority could not be verified. Retry recovery.",
        });
    } finally {
      if (lifetime === this.lifetime) {
        this.preparing = false;
        this.publish();
      }
    }
  }
  async retryRefresh(id: string) {
    const entry = this.entries.get(id),
      reader = this.reader,
      lifetime = this.lifetime;
    if (
      !entry?.receipt ||
      entry.refresh === "complete" ||
      this.refreshes.has(id) ||
      !reader ||
      !this.authority
    )
      return;
    this.refreshes.add(id);
    this.replace(id, { refresh: "refreshing" });
    let followUp = false;
    try {
      await this.currentAuthority(
        entry.attempt.review.authority.actorId,
        false,
        new AbortController().signal,
      );
      const generation = this.generation;
      const anchor = entry.attempt.review.draft.anchor;
      const views = [
        ...new Set([
          entry.attempt.review.draft.target.viewSchemaId,
          ...(anchor ? [anchor.viewSchemaId] : []),
          partiesViewSchemaId,
          ...entry.observations.flatMap((event) =>
            event.payload.affected_views
              .map((view) => view.view_schema_id)
              .filter((view) => getViewContract(view)),
          ),
        ]),
      ];
      const records = [
        entry.receipt.data.row.record_id,
        ...(anchor ? [anchor.recordId] : []),
      ];
      await boundedRead(async (signal) => {
        for (const viewSchemaId of views) {
          const result = await reader.page({
            source: { identityKind: "record", viewSchemaId },
            cursor: null,
            queryState: emptyWorkbookQueryState(),
            signal,
          });
          if (result.kind !== "accepted")
            throw new Error("Projection refresh failed.");
          // Reads provide evidence only. Never insert a receipt or older query row into a live view.
        }
        if (lifetime !== this.lifetime || generation !== this.generation)
          throw new Error("Authority changed.");
        this.acceptEffects(id);
        await this.effects?.refresh(views, records);
      }, new AbortController().signal);
      if (lifetime !== this.lifetime || generation !== this.generation)
        throw new Error("Authority changed.");
      this.candidateRevision++;
      const current = this.entries.get(id);
      const complete =
        current?.observations.length === entry.observations.length;
      followUp = !complete;
      this.replace(id, {
        refresh: complete ? "complete" : "refreshing",
        message: complete
          ? "Evidence created. Views refreshed."
          : "Refreshing additional affected views…",
      });
    } catch {
      if (lifetime === this.lifetime)
        this.replace(id, {
          refresh: "required",
          message:
            "Evidence created, but views need refresh. Retry refresh sends reads only.",
        });
    } finally {
      if (lifetime === this.lifetime) {
        this.refreshes.delete(id);
        if (followUp) void this.retryRefresh(id);
      }
    }
  }
  observeSocket(message: RecordChangedMessage) {
    if (!this.authority || message.incident_id !== this.incidentId) return;
    const payload = message.payload;
    const previousRemoval = this.removed.get(payload.record_id);
    if (payload.row_version >= (this.versions.get(payload.record_id) ?? 0)) {
      if (
        payload.affected_views.some(
          (view) =>
            view.change_kind === "remove" &&
            getViewContract(view.view_schema_id) !== undefined,
        )
      )
        this.removed.set(payload.record_id, payload.row_version);
      else if (payload.row_version > (this.removed.get(payload.record_id) ?? 0))
        this.removed.delete(payload.record_id);
    }
    this.observe(payload.record_id, payload.row_version);
    if (previousRemoval !== this.removed.get(payload.record_id)) this.observe();
    const entry = this.entries.get(payload.client_txn_id);
    if (
      !entry ||
      entry.attempt.review.authority.actorId !== payload.actor_user_id ||
      entry.observations.some((event) => event.event_id === message.event_id) ||
      (entry.receipt &&
        entry.receipt.data.change_set_id !== payload.change_set_id)
    )
      return;
    this.replace(payload.client_txn_id, {
      observations: [...entry.observations, structuredClone(message)],
      ...(entry.receipt && entry.refresh === "complete"
        ? { refresh: "required" as const }
        : {}),
    });
    // A failed refresh is deliberate recovery work. Late socket evidence adds
    // debt but must not disable a recovery control the user is now operating.
    // An in-flight refresh drains new evidence before offering recovery again.
    if (entry.receipt && entry.refresh === "complete")
      void this.retryRefresh(payload.client_txn_id);
  }
}
