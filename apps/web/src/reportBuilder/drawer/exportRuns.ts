// Deck exports the analyst started in this workspace (Report Composition
// §11; Design §13.2 Export PDF). One run per deck: start the export Job from
// the saved draft, follow it in slides drawn, cancel it, and keep how it ended
// until the next start. Runs live with the workspace, not the panel, so an
// export keeps going and announces its end while the drawer shows something
// else.

import {
  browserObservationClock,
  type ObservationClock,
  observeAsyncOperation,
} from "../../services/asyncObservation";
import { createClientTransactionId } from "../../services/clientTransactionId";
import {
  type CommonJobResource,
  commonJobDoesNotRegress,
  jobErrorSummaryCode,
  terminalCommonJob,
  validCommonJob,
} from "../../services/commonJobContract";
import { authorityDenied } from "../../services/protectedRequest";
import type {
  DeckExportCancelRequest,
  DeckExportPages,
  DeckExportRequest,
  ReportCompositionClient,
} from "../../services/reportCompositionClient";
import { exportResourcePath } from "../../services/reportCompositionClient";
import {
  isTemporaryUnavailability,
  isUnappliedRefusal,
  stillUnconfirmedText,
  temporaryUnavailabilityText,
} from "../../shared/publicError";
import { withheldImageMessages } from "../view/slideViewController";

export type ExportRun =
  | { readonly phase: "unavailable"; readonly exportId: string }
  | {
      readonly phase: "uncertain";
      readonly pages: DeckExportPages;
      readonly message: string;
    }
  | {
      readonly phase: "starting";
      readonly pages: DeckExportPages;
      readonly temporary?: boolean;
    }
  | {
      readonly phase: "running";
      readonly pages: DeckExportPages;
      readonly completed: number;
      readonly total: number | null;
      readonly canceling: boolean;
      readonly cancelable: boolean;
      readonly temporary?: boolean;
      readonly cancelProblem?: string;
    }
  | {
      readonly phase: "ready";
      readonly pages: DeckExportPages;
      readonly exportId: string;
    }
  | { readonly phase: "failed"; readonly message: string }
  | { readonly phase: "canceled" };

/** A slide of the document the export froze, to name a failing slide. */
export type ExportSlide = { readonly slideId: string; readonly title: string };

export interface ExportRunsOptions {
  readonly client: Pick<
    ReportCompositionClient,
    "startExport" | "readExportJob" | "cancelExportJob"
  >;
  readonly incidentId: string;
  readonly accountId: string;
  readonly admissions?: Map<string, DeckExportRequest>;
  readonly announce: (message: string) => void;
  readonly clock?: ObservationClock;
  readonly transactionId?: () => string;
}

/** How often a running export is read again. */
export const exportPollInterval = 1_000;
const startAttempts = 3;
const maxRetryDelay = 15_000;

const exportReasons: Readonly<Record<string, string>> = {
  diagram_layout_failed: "The diagram could not be laid out.",
  diagram_unparsable: "The diagram does not parse.",
  diagram_type_unsupported: "The diagram's type is not one a slide draws.",
  diagram_conversion_refused:
    "The diagram's drawing holds content a slide cannot.",
  image_too_large: "An image is larger than 10 MiB after its crop and covers.",
  export_too_large: "The PDF would be larger than an export may be.",
  access_lost: "You no longer have access to export this deck.",
  render_failed: "The PDF could not be drawn.",
};

const startRefusals: Readonly<Record<string, string>> = {
  composition_export_empty: "The deck has no slides to export.",
  composition_export_limit_exceeded:
    "Four exports are already running in this incident. Try again when one finishes.",
  composition_export_storage_exceeded:
    "This incident's exports hold 5 GiB. Delete older exports to make room.",
  composition_draft_version_conflict:
    "The deck changed before the export started. Try again once it is saved.",
  composition_resource_retired: "The deck is retired.",
  composition_not_found: "The deck is no longer in this incident.",
};

const lostAccess = "You no longer have access to export this deck.";

function detail(details: unknown, key: string): unknown {
  return details !== null && typeof details === "object"
    ? (details as Record<string, unknown>)[key]
    : undefined;
}

// Export failures use the Job's image reasons. The preview service has
// its own custody codes, even where both surfaces use the same wording.
const exportImageMessages = new Map<string, string>([
  ["not_found", withheldImageMessages.not_found],
  ["not_uploaded", "The evidence file has not been uploaded."],
  ["not_previewable", withheldImageMessages.unsupported_preview],
  ["quarantined", withheldImageMessages.evidence_quarantined],
  ["file_unavailable", withheldImageMessages.blob_missing],
  ["file_changed", withheldImageMessages.file_changed],
  ["unsupported_type", withheldImageMessages.unsupported_type],
  ["too_large", "The image is too large to export."],
  ["crop_outside_image", withheldImageMessages.crop_outside_image],
]);

/** The owner's reason for a failed export, naming its slide (REQ-RC-134). */
export function exportFailureMessage(
  summary: CommonJobResource["error_summary"],
  slides: readonly ExportSlide[],
): string {
  if (
    summary === null ||
    jobErrorSummaryCode(summary) !== "composition_export_failed"
  )
    return "The export failed.";
  const details = summary.details;
  const reasonCode = detail(details, "reason_code");
  let reason = "The export failed.";
  if (reasonCode === "image_unavailable") {
    const imageReason = detail(details, "image_reason");
    reason =
      (typeof imageReason === "string"
        ? exportImageMessages.get(imageReason)
        : undefined) ?? "An image is unavailable.";
  } else if (reasonCode === "diagram_construct_refused") {
    const construct = detail(details, "construct");
    reason =
      typeof construct === "string"
        ? `The diagram uses ${construct}, which slides do not draw.`
        : "The diagram uses something slides do not draw.";
  } else if (typeof reasonCode === "string" && reasonCode in exportReasons)
    reason = exportReasons[reasonCode] as string;
  const number = detail(details, "slide_number");
  if (typeof number !== "number" || !Number.isSafeInteger(number) || number < 1)
    return reason;
  const slideId = detail(details, "slide_id");
  const slide =
    slides.find((candidate) => candidate.slideId === slideId) ??
    slides[number - 1];
  const title = slide?.title.trim() ? `“${slide.title}”` : "Untitled slide";
  return `Slide ${number}, ${title}: ${reason}`;
}

type Entry = {
  run: ExportRun;
  readonly pages: DeckExportPages;
  readonly slides: readonly ExportSlide[];
  request: DeckExportRequest;
  uncertain: boolean;
  cancellation?: DeckExportCancelRequest;
  jobId: string | null;
  job: CommonJobResource | null;
  attempt: number;
  stop: () => void;
  resume?: () => void;
  cancelStop?: () => void;
  cancelProblem?: string;
};

export class ExportRuns {
  private readonly admissions: Map<string, DeckExportRequest>;
  private readonly entries = new Map<string, Entry>();
  private readonly listeners = new Set<() => void>();
  private readonly clock: ObservationClock;
  private readonly transactionId: () => string;
  private disposed = false;
  private suspended = false;
  private writable = true;

  // Park only the next dispatch. An accepted response still belongs to
  // its attempt and the timer backoff still runs during suspension.
  setAccess(suspended: boolean, writable: boolean) {
    this.suspended = suspended;
    this.writable = writable;
    if (suspended || this.disposed) return;
    for (const entry of this.entries.values()) {
      const resume = entry.resume;
      delete entry.resume;
      resume?.();
    }
  }

  constructor(private readonly options: ExportRunsOptions) {
    this.clock = options.clock ?? browserObservationClock;
    this.transactionId =
      options.transactionId ??
      (() => createClientTransactionId("report-export"));
    this.admissions = options.admissions ?? new Map();
    for (const [id, request] of this.admissions) {
      const entry = this.entry(request, []);
      this.entries.set(id, entry);
      this.park(entry);
    }
  }

  get(compositionId: string): ExportRun | null {
    return this.entries.get(compositionId)?.run ?? null;
  }

  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  /** Starts an export of the saved draft `baseDraftVersion`. */
  start(
    compositionId: string,
    request: {
      readonly baseDraftVersion: number;
      readonly pages: DeckExportPages;
      readonly slides: readonly ExportSlide[];
    },
  ) {
    const running = this.entries.get(compositionId)?.run.phase;
    if (
      this.suspended ||
      !this.writable ||
      this.disposed ||
      running === "starting" ||
      running === "uncertain" ||
      running === "running"
    )
      return;
    let id: string;
    try {
      id = this.transactionId();
    } catch {
      this.options.announce("Secure request identity is unavailable.");
      return;
    }
    const entry = this.entry(
      Object.freeze({
        client_txn_id: id,
        base_draft_version: request.baseDraftVersion,
        pages: request.pages,
      }),
      request.slides,
    );
    this.entries.set(compositionId, entry);
    this.admissions.set(compositionId, entry.request);
    this.emit();
    this.send(compositionId, entry);
  }

  private entry(
    request: DeckExportRequest,
    slides: readonly ExportSlide[],
  ): Entry {
    return {
      run: { phase: "starting", pages: request.pages },
      request,
      uncertain: false,
      pages: request.pages,
      slides,
      jobId: null,
      job: null,
      attempt: 0,
      stop: () => {},
    };
  }

  private park(
    entry: Entry,
    message = "Export admission is unconfirmed. Recover the original request before starting another export.",
  ) {
    entry.uncertain = true;
    entry.run = { phase: "uncertain", pages: entry.pages, message };
    this.emit();
  }

  recover(compositionId: string) {
    const entry = this.entries.get(compositionId);
    if (
      this.disposed ||
      this.suspended ||
      !this.writable ||
      entry?.run.phase !== "uncertain"
    )
      return;
    entry.run = { phase: "starting", pages: entry.pages };
    entry.attempt = startAttempts - 1;
    this.emit();
    this.send(compositionId, entry);
  }

  unavailable(compositionId: string, exportId: string) {
    const entry = this.entries.get(compositionId);
    if (entry?.run.phase !== "ready" || entry.run.exportId !== exportId) return;
    entry.run = { phase: "unavailable", exportId };
    this.emit();
  }

  /** Asks the server to cancel the deck's running export. */
  cancel(compositionId: string) {
    const entry = this.entries.get(compositionId);
    if (
      this.suspended ||
      !this.writable ||
      entry?.run.phase !== "running" ||
      !entry.run.cancelable ||
      entry.run.canceling ||
      entry.jobId === null
    )
      return;
    delete entry.cancelProblem;
    let request: DeckExportCancelRequest;
    try {
      request =
        entry.cancellation ??
        Object.freeze({ client_txn_id: this.transactionId(), reason: null });
    } catch {
      entry.run = {
        ...entry.run,
        cancelProblem: "Secure request identity is unavailable.",
      };
      this.emit();
      return;
    }
    const replay = !!entry.cancellation;
    entry.cancellation = request;
    entry.run = { ...entry.run, canceling: true, cancelProblem: "" };
    const jobId = entry.jobId;
    const observation = observeAsyncOperation(
      (signal) => this.options.client.cancelExportJob(jobId, request, signal),
      this.clock,
    );
    entry.cancelStop = observation.cancel;
    this.emit();
    // A validated cancellation supersedes every older poll, even one
    // whose promise has settled but whose continuation has not run.
    void observation.result.then((outcome) => {
      if (
        !this.current(compositionId, entry) ||
        entry.cancelStop !== observation.cancel
      )
        return;
      delete entry.cancelStop;
      if (
        entry.run.phase !== "running" ||
        entry.job?.status === "cancel_requested"
      )
        return;
      const answer = outcome.kind === "completed" ? outcome.value : null;
      if (answer?.ok) {
        entry.stop();
        delete entry.resume;
        const job = answer.payload;
        if (
          answer.status === 200 &&
          (terminalCommonJob(job) || job.status === "cancel_requested") &&
          this.valid(compositionId, entry, job)
        ) {
          entry.attempt = 0;
          this.observe(compositionId, entry, job);
          return;
        }
        entry.stop = this.clock.schedule(
          () => this.read(compositionId, entry),
          exportPollInterval,
        );
      }
      const temporary =
        answer &&
        !answer.ok &&
        isUnappliedRefusal(answer.status, answer.payload.error);
      if (
        answer &&
        !answer.ok &&
        !replay &&
        (temporary || (answer.status < 500 && answer.status !== 408))
      )
        delete entry.cancellation;
      entry.cancelProblem = temporary
        ? replay
          ? stillUnconfirmedText()
          : temporaryUnavailabilityText("Cancel")
        : "Cancellation could not be confirmed. Check progress and try again.";
      entry.run = {
        ...entry.run,
        cancelable: !answer?.ok && entry.run.cancelable,
        canceling: false,
        cancelProblem: entry.cancelProblem,
      };
      this.emit();
    });
  }

  dispose() {
    this.disposed = true;
    for (const entry of this.entries.values()) {
      entry.stop();
      entry.cancelStop?.();
    }
    this.entries.clear();
    this.listeners.clear();
  }

  private send(compositionId: string, entry: Entry) {
    const request = entry.request;
    if (!this.current(compositionId, entry)) return;
    if (this.suspended || !this.writable) {
      entry.resume = () => this.send(compositionId, entry);
      return;
    }
    const observation = observeAsyncOperation(
      (signal) =>
        this.options.client.startExport(
          this.options.incidentId,
          compositionId,
          request,
          signal,
        ),
      this.clock,
    );
    entry.stop = observation.cancel;
    void observation.result.then((outcome) => {
      if (
        !this.current(compositionId, entry) ||
        entry.stop !== observation.cancel ||
        outcome.kind === "cancelled"
      )
        return;
      const answer = outcome.kind === "completed" ? outcome.value : null;
      if (
        !answer ||
        (!answer.ok && (answer.status >= 500 || answer.status === 408))
      ) {
        const temporary =
          answer &&
          !answer.ok &&
          isUnappliedRefusal(answer.status, answer.payload.error);
        if (!temporary) entry.uncertain = true;
        if (++entry.attempt >= startAttempts) {
          if (entry.uncertain)
            return this.park(
              entry,
              temporary ? stillUnconfirmedText() : undefined,
            );
          return this.fail(
            compositionId,
            entry,
            temporaryUnavailabilityText("Export PDF"),
          );
        }
        entry.run = {
          phase: "starting",
          pages: entry.pages,
          temporary: !!temporary,
        };
        this.emit();
        return this.later(compositionId, entry, () =>
          this.send(compositionId, entry),
        );
      }
      if (!answer.ok) {
        if (authorityDenied(answer.status, answer.payload.error.code)) {
          if (entry.uncertain) return this.park(entry);
          return this.fail(compositionId, entry, lostAccess);
        }
        const code = detail(answer.payload.error.details, "code");
        return this.fail(
          compositionId,
          entry,
          (typeof code === "string" ? startRefusals[code] : undefined) ??
            "The export could not be started.",
        );
      }
      const job = answer.payload as CommonJobResource;
      if (answer.status !== 202 || !this.valid(compositionId, entry, job))
        return this.park(entry, "The export's progress could not be verified.");
      this.admissions.delete(compositionId);
      entry.attempt = 0;
      entry.jobId = job.job_id;
      this.options.announce("Export started");
      this.observe(compositionId, entry, job);
    });
  }

  private read(compositionId: string, entry: Entry) {
    if (!this.current(compositionId, entry)) return;
    if (this.suspended) {
      entry.resume = () => this.read(compositionId, entry);
      return;
    }
    const jobId = entry.jobId as string;
    const observation = observeAsyncOperation(
      (signal) => this.options.client.readExportJob(jobId, signal),
      this.clock,
    );
    entry.stop = observation.cancel;
    void observation.result.then((outcome) => {
      if (
        !this.current(compositionId, entry) ||
        entry.stop !== observation.cancel ||
        outcome.kind === "cancelled"
      )
        return;
      const answer = outcome.kind === "completed" ? outcome.value : null;
      // A denial on observation says nothing about the accepted Job.
      // The shell owns recovery. The next poll parks if still suspended.
      if (
        answer === null ||
        (!answer.ok &&
          (answer.status >= 500 ||
            authorityDenied(answer.status, answer.payload.error.code)))
      ) {
        if (
          answer &&
          !answer.ok &&
          isTemporaryUnavailability(answer.payload.error) &&
          entry.run.phase === "running"
        ) {
          entry.run = { ...entry.run, temporary: true };
          this.emit();
        }
        entry.attempt += 1;
        return this.later(compositionId, entry, () =>
          this.read(compositionId, entry),
        );
      }
      if (!answer.ok) {
        return this.fail(
          compositionId,
          entry,
          "The export's progress is no longer available.",
        );
      }
      entry.attempt = 0;
      this.observe(compositionId, entry, answer.payload);
    });
  }

  private valid(compositionId: string, entry: Entry, job: CommonJobResource) {
    if (
      !validCommonJob(job, this.options.incidentId, entry.jobId ?? undefined) ||
      job.submitted_by_user_id !== this.options.accountId ||
      (entry.job && !commonJobDoesNotRegress(entry.job, job))
    )
      return false;
    if (job.status !== "succeeded") return true;
    const refs = job.result_summary?.resource_refs;
    const ref = refs?.[0];
    return (
      job.result_summary?.code === "composition_exported" &&
      refs?.length === 1 &&
      ref?.kind === "composition_export" &&
      !!ref.id &&
      ref.route ===
        exportResourcePath(this.options.incidentId, compositionId, ref.id)
    );
  }

  private observe(compositionId: string, entry: Entry, job: CommonJobResource) {
    if (!this.valid(compositionId, entry, job))
      return this.fail(
        compositionId,
        entry,
        "The export's progress could not be verified.",
      );
    entry.job = job;
    if (!job.cancelable) {
      this.stopCancellation(entry);
      delete entry.cancellation;
      delete entry.cancelProblem;
    }
    switch (job.status) {
      case "queued":
      case "running":
      case "cancel_requested":
        entry.run = {
          phase: "running",
          pages: entry.pages,
          completed: job.progress.completed,
          total: job.progress.total,
          cancelable: job.cancelable,
          canceling: job.status === "cancel_requested" || !!entry.cancelStop,
          ...(entry.cancelProblem
            ? { cancelProblem: entry.cancelProblem }
            : {}),
        };
        this.emit();
        entry.stop = this.clock.schedule(
          () => this.read(compositionId, entry),
          exportPollInterval,
        );
        return;
      case "succeeded": {
        entry.run = {
          phase: "ready",
          pages: entry.pages,
          exportId: job.result_summary?.resource_refs?.[0]?.id as string,
        };
        this.emit();
        this.options.announce("Export ready");
        return;
      }
      case "failed": {
        const message = exportFailureMessage(job.error_summary, entry.slides);
        this.fail(compositionId, entry, message);
        return;
      }
      case "canceled":
        entry.run = { phase: "canceled" };
        this.emit();
    }
  }

  private later(compositionId: string, entry: Entry, again: () => void) {
    const delay = Math.min(
      maxRetryDelay,
      exportPollInterval * 2 ** Math.max(0, entry.attempt - 1),
    );
    entry.stop = this.clock.schedule(() => {
      if (this.current(compositionId, entry)) again();
    }, delay);
  }

  private stopCancellation(entry: Entry) {
    entry.cancelStop?.();
    delete entry.cancelStop;
  }

  private fail(compositionId: string, entry: Entry, message: string) {
    if (!this.current(compositionId, entry)) return;
    entry.stop();
    this.stopCancellation(entry);
    this.admissions.delete(compositionId);
    entry.run = { phase: "failed", message };
    this.emit();
    this.options.announce(message);
  }

  private current(compositionId: string, entry: Entry) {
    return !this.disposed && this.entries.get(compositionId) === entry;
  }

  private emit() {
    for (const listener of [...this.listeners]) listener();
  }
}
