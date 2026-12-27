import { cartularyReportingProgressContract as timing } from "@cartulary/ui-contracts";
import {
  browserObservationClock,
  type ObservationClock,
  observeAsyncOperation,
} from "../services/asyncObservation";
import { createClientTransactionId } from "../services/clientTransactionId";
import {
  commonJobDoesNotRegress,
  type JobResultSummaryCode,
  jobResultSummaryCode,
  terminalCommonJob,
  validCommonJob,
} from "../services/commonJobContract";
import { authorityDenied } from "../services/protectedRequest";
import {
  defaultReportTemplate,
  type ReleaseFileType,
  type ReportingAttempt,
  type ReportingCancellation,
  type ReportingClient,
  type ReportingJob,
  type ReportingReceipt,
  type ReportingRelease,
  type RetainedReportArtifact,
  releaseFileTypes,
} from "../services/reportingClient";
import { TabFileURLs } from "../services/storedFileContent";
import {
  isUnappliedRefusal,
  notAppliedText,
  stillUnknownText,
  temporaryUnavailabilityText,
} from "../shared/publicError";

// A refusal before the idempotency lookup resolves only this dispatch.
// A failed replay leaves the earlier command available for recovery.
function commandFailure(receipt: ReportingReceipt | null, replay: boolean) {
  if (!receipt || receipt.ok) return { rejected: false, temporary: false };
  const {
    status,
    payload: { error },
  } = receipt;
  const temporary = isUnappliedRefusal(status, error);
  const rejected = temporary
    ? !replay
    : status >= 400 &&
      status < 500 &&
      status !== 408 &&
      !(replay && (authorityDenied(status, error.code) || status === 404));
  return { rejected, temporary };
}

export type ReportingBinding = {
  readonly incidentId: string;
  readonly actorId: string;
  readonly lifetime: string;
  readonly role: string | null;
  readonly client: ReportingClient;
  readonly current: () => boolean;
};
/** A listed release with the file actions Core 01 REQ-01-478b serves, if any. */
export type ReportingReleaseItem = ReportingRelease & {
  readonly file: {
    readonly type: ReleaseFileType;
    readonly filename: string;
    readonly downloadHref: string;
  } | null;
};
type ReportingState = {
  readonly releases: readonly ReportingReleaseItem[] | null;
  readonly releasesNext: string | null;
  /** The read of the list that is running: its first page, or the next. */
  readonly releasesRead: "first" | "more" | null;
  readonly releasesProblem: string | null;
  readonly opening: string | null;
  readonly openProblem: string | null;
  /** An SVG release shown as an image from browser memory. */
  readonly imageView: {
    readonly releaseId: string;
    readonly url: string;
  } | null;
  readonly retainedArtifacts:
    | readonly (RetainedReportArtifact & { readonly downloadHref: string })[]
    | null;
  readonly retainedBusy: boolean;
  readonly retainedProblem: string | null;
  readonly available: boolean;
  readonly writable: boolean;
  readonly presented: boolean;
  readonly busy: boolean;
  readonly paused: boolean;
  readonly attempt: ReportingAttempt | null;
  readonly cancellation: ReportingCancellation | null;
  readonly kind: "snapshot" | "report" | null;
  readonly job: ReportingJob | null;
  readonly snapshotId: string | null;
  readonly releaseId: string | null;
  readonly problem: string | null;
};
const initial = (): ReportingState => ({
  releases: null,
  releasesNext: null,
  releasesRead: null,
  releasesProblem: null,
  opening: null,
  openProblem: null,
  imageView: null,
  retainedArtifacts: null,
  retainedBusy: false,
  retainedProblem: null,
  available: false,
  writable: false,
  presented: false,
  busy: false,
  paused: false,
  attempt: null,
  cancellation: null,
  kind: null,
  job: null,
  snapshotId: null,
  releaseId: null,
  problem: null,
});
const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const reportingSuccessCodes = {
  snapshot: "snapshot_created",
  release: "release_created",
} as const satisfies Record<"snapshot" | "release", JobResultSummaryCode>;
const canWrite = (role: string | null) =>
  ["editor", "reviewer", "admin"].includes(role ?? "");
const servedStates = new Set(["pending_approval", "approved", "published"]);
/**
 * The rendered file a release serves: the PDF of a Slidev release or the SVG
 * of a Mermaid one, unless its output options left that output out (Core 01
 * REQ-01-478b). The resource's `output_media_type` names the source file.
 */
function renderedFileType(release: ReportingRelease): ReleaseFileType | null {
  const options = release.output_options;
  if (options.source_only === true) return null;
  if (release.output_kind === "slidev" && options.pdf === true)
    return "application/pdf";
  if (release.output_kind === "mermaid" && options.svg === true)
    return "image/svg+xml";
  return null;
}

/**
 * A release SVG as a data: URL, never a blob: URL. A blob: URL belongs to this
 * application's origin, so the picture opened in its own tab would load as a
 * document of this origin; a document from a data: URL has an opaque origin.
 */
async function svgDataURL(file: Blob): Promise<string> {
  const bytes = new Uint8Array(await file.arrayBuffer());
  let binary = "";
  for (let offset = 0; offset < bytes.length; offset += 0x8000)
    binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
  return `data:image/svg+xml;base64,${btoa(binary)}`;
}

/** Reporting owns captured commands and job observation, independently of the drawer. */
export class ReportingController {
  private state = initial();
  private binding: ReportingBinding | null = null;
  private listeners = new Set<() => void>();
  private epoch = 0;
  private cancelObservation = () => {};
  private cancelPoll = () => {};
  private observingUntil = 0;
  private reading = false;
  private disposed = false;
  private retainedEpoch = 0;
  private cancelRetainedRead = () => {};
  private releasesEpoch = 0;
  private cancelReleasesRead = () => {};
  private cancelOpen = () => {};
  private readonly tabFiles: TabFileURLs;
  constructor(
    private readonly clock: ObservationClock = browserObservationClock,
    private readonly transactionId: () => string = () =>
      createClientTransactionId("reporting"),
  ) {
    this.tabFiles = new TabFileURLs(clock);
  }
  getSnapshot = () => this.state;
  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };
  private update(next: Partial<ReportingState>) {
    this.state = { ...this.state, ...next };
    for (const listener of this.listeners) listener();
  }
  bind(binding: ReportingBinding) {
    if (this.disposed) return;
    const previous = this.binding;
    if (
      previous &&
      (previous.incidentId !== binding.incidentId ||
        previous.actorId !== binding.actorId ||
        previous.lifetime !== binding.lifetime)
    )
      this.retire();
    if (previous && previous.role !== binding.role) this.pause();
    this.binding = binding;
    const writable = canWrite(binding.role);
    if (!this.state.available || this.state.writable !== writable)
      this.update({ available: true, writable });
    this.showReleases();
  }
  setPresented(presented: boolean) {
    if (this.disposed || presented === this.state.presented) return;
    if (!presented) this.pause();
    this.update({ presented });
    this.showReleases();
  }
  pause() {
    ++this.retainedEpoch;
    this.cancelRetainedRead();
    this.update({
      retainedArtifacts: null,
      retainedBusy: false,
      retainedProblem: null,
    });
    ++this.releasesEpoch;
    this.cancelReleasesRead();
    this.cancelOpen();
    this.tabFiles.close();
    this.closeImage();
    this.update({
      releases: null,
      releasesNext: null,
      releasesRead: null,
      releasesProblem: null,
      opening: null,
      openProblem: null,
      imageView: null,
    });
    ++this.epoch;
    this.cancelPoll();
    this.cancelObservation();
    this.observingUntil = 0;
    this.reading = false;
    if (this.state.available || this.state.busy)
      this.update({
        available: false,
        busy: false,
        paused: !!(
          this.state.job ||
          this.state.attempt ||
          this.state.cancellation
        ),
      });
  }
  retire() {
    this.pause();
    // Opened files are protected incident data: none outlives the authority that read it.
    this.tabFiles.close();
    this.binding = null;
    this.state = initial();
    for (const listener of this.listeners) listener();
  }
  dispose() {
    this.retire();
    this.disposed = true;
    this.listeners.clear();
  }
  private authority(write: boolean) {
    const b = this.binding;
    return !this.disposed &&
      this.state.available &&
      this.state.presented &&
      b?.current() &&
      (!write || canWrite(b.role))
      ? b
      : null;
  }
  private newCommandAllowed() {
    return (
      !this.state.busy &&
      !this.state.attempt &&
      !this.state.cancellation &&
      (!this.state.job || terminalCommonJob(this.state.job))
    );
  }
  loadRetainedArtifacts = async () => {
    const b = this.authority(true);
    if (!b || this.state.retainedBusy) return;
    const epoch = ++this.retainedEpoch;
    this.update({ retainedBusy: true, retainedProblem: null });
    const observation = observeAsyncOperation(
      (signal) => b.client.retainedArtifacts(b.incidentId, signal),
      this.clock,
    );
    this.cancelRetainedRead = observation.cancel;
    const result = await observation.result;
    if (epoch !== this.retainedEpoch || this.disposed) return;
    if (!b.current()) {
      this.pause();
      return;
    }
    if (
      result.kind === "completed" &&
      result.value.ok &&
      result.value.status === 200 &&
      result.value.payload.data.incident_id === b.incidentId
    ) {
      const artifacts = result.value.payload.data.artifacts;
      // Construct local download routes from admitted identities, never follow a returned URL.
      if (
        artifacts.every((item) => /^[0-9a-f]{64}$/.test(item.artifact_id)) &&
        new Set(artifacts.map((item) => item.artifact_id)).size ===
          artifacts.length
      ) {
        this.update({
          retainedBusy: false,
          retainedArtifacts: artifacts.map((item) => ({
            ...item,
            downloadHref: b.client.retainedArtifactHref(
              b.incidentId,
              item.artifact_id,
            ),
          })),
        });
        return;
      }
    }
    this.update({
      retainedBusy: false,
      retainedArtifacts: null,
      retainedProblem:
        result.kind === "completed" &&
        !result.value.ok &&
        isUnappliedRefusal(result.value.status, result.value.payload.error)
          ? temporaryUnavailabilityText()
          : "Transferred report files could not be loaded. Try again after checking access.",
    });
  };
  /** Lists the incident's releases once the drawer can show them. */
  private showReleases() {
    if (
      this.state.presented &&
      this.state.available &&
      this.state.releases === null &&
      this.state.releasesRead === null &&
      !this.state.releasesProblem
    )
      void this.loadReleases();
  }
  /** Reads the first page of releases again, or the next page with `more`. */
  loadReleases = async (more = false) => {
    const b = this.authority(false);
    const cursor = more ? this.state.releasesNext : null;
    if (!b || this.state.releasesRead !== null || (more && cursor === null))
      return;
    const epoch = ++this.releasesEpoch;
    this.update({
      releasesRead: more ? "more" : "first",
      releasesProblem: null,
    });
    const observation = observeAsyncOperation(
      (signal) => b.client.releases(b.incidentId, cursor, signal),
      this.clock,
    );
    this.cancelReleasesRead = observation.cancel;
    const result = await observation.result;
    if (epoch !== this.releasesEpoch || this.disposed) return;
    if (!b.current()) {
      this.pause();
      return;
    }
    if (
      result.kind === "completed" &&
      result.value.ok &&
      result.value.status === 200
    ) {
      const page = result.value.payload;
      const paging = page.meta.paging;
      const earlier = more ? (this.state.releases ?? []) : [];
      const ids = [...earlier, ...page.data.releases].map(
        (release) => release.release_id,
      );
      if (
        paging &&
        page.data.releases.every(
          (release) =>
            release.incident_id === b.incidentId &&
            uuid.test(release.release_id),
        ) &&
        new Set(ids).size === ids.length &&
        (paging.has_more
          ? !!paging.next_cursor &&
            paging.next_cursor !== cursor &&
            page.data.releases.length > 0
          : paging.next_cursor === null)
      ) {
        this.update({
          releasesRead: null,
          releases: [
            ...earlier,
            ...page.data.releases.map((release) =>
              this.releaseItem(release, b),
            ),
          ],
          releasesNext: paging.has_more ? paging.next_cursor : null,
        });
        return;
      }
    }
    this.update({
      releasesRead: null,
      releasesProblem:
        result.kind === "completed" &&
        !result.value.ok &&
        isUnappliedRefusal(result.value.status, result.value.payload.error)
          ? temporaryUnavailabilityText()
          : "Reports could not be loaded. Try again after checking access.",
    });
  };
  private releaseItem(
    release: ReportingRelease,
    b: ReportingBinding,
  ): ReportingReleaseItem {
    const type = renderedFileType(release);
    // Construct the file route from the admitted identity, never from a returned URL.
    return {
      ...release,
      file:
        servedStates.has(release.release_state) && type !== null
          ? {
              type,
              filename: `release-${release.release_id}${releaseFileTypes[type]}`,
              downloadHref: b.client.releaseContentHref(release.release_id),
            }
          : null,
    };
  }
  /**
   * Reads a release's file into browser memory. An SVG is shown as an image
   * in the drawer; for a PDF the object URL is returned for the browser's PDF
   * viewer, and revoked once the tab has had time to load it. Either way the
   * bytes never load as a document of this origin. The read has no deadline
   * of its own, since a release may be large: the client bounds each wait
   * for the server instead.
   */
  openRelease = async (releaseId: string): Promise<string | null> => {
    const b = this.authority(false);
    const item = this.state.releases?.find(
      (release) => release.release_id === releaseId,
    );
    if (!b || !item?.file || this.state.opening) return null;
    const type = item.file.type;
    const read = new AbortController();
    this.cancelOpen = () => read.abort();
    this.update({ opening: releaseId, openProblem: null });
    const live = () => {
      if (read.signal.aborted || this.disposed) return false;
      if (b.current()) return true;
      this.pause();
      return false;
    };
    let problem =
      "The report could not be opened. Refresh the list, or use Download.";
    try {
      const result = await b.client.releaseContent(
        releaseId,
        type,
        read.signal,
      );
      if (!live()) return null;
      if (result.kind === "file") {
        if (type === "application/pdf")
          return this.tabFiles.create(result.file);
        const url = await svgDataURL(result.file);
        if (!live()) return null;
        if (url !== null) {
          this.update({ imageView: { releaseId, url } });
          return null;
        }
      } else if (result.kind === "failed" && result.temporary)
        problem = temporaryUnavailabilityText("Open");
    } catch {
      // A transport failure or unreadable image leaves Open retryable.
    } finally {
      if (live()) {
        this.cancelOpen = () => {};
        this.update({ opening: null });
      }
    }
    if (live()) this.update({ openProblem: problem });
    return null;
  };
  /** Records that the browser refused the tab a PDF opens in. */
  openBlocked = () => {
    this.update({
      openProblem:
        "The browser blocked the new tab. Allow pop-ups for this site, or use Download.",
    });
  };
  closeImage = () => {
    if (this.state.imageView) this.update({ imageView: null });
  };
  private newIdentity() {
    try {
      return this.transactionId();
    } catch {
      return null;
    }
  }
  createSnapshot = async () => {
    const b = this.authority(true);
    if (!b || !this.newCommandAllowed()) return;
    const id = this.newIdentity();
    if (!id) {
      this.update({ problem: "Secure request identity is unavailable." });
      return;
    }
    performance.mark?.(timing.start_mark, { detail: { transactionId: id } });
    const attempt: ReportingAttempt = Object.freeze({
      kind: "snapshot",
      request: Object.freeze({ incident_id: b.incidentId, client_txn_id: id }),
    });
    this.update({ attempt, kind: "snapshot", job: null, problem: null });
    await this.submit(attempt, b);
  };
  createReport = async () => {
    const b = this.authority(true),
      snapshotId = this.state.snapshotId;
    if (!b || !snapshotId || !this.newCommandAllowed()) return;
    const id = this.newIdentity();
    if (!id) {
      this.update({ problem: "Secure request identity is unavailable." });
      return;
    }
    performance.mark?.(timing.start_mark, { detail: { transactionId: id } });
    const attempt: ReportingAttempt = Object.freeze({
      kind: "report",
      request: Object.freeze({
        snapshot_id: snapshotId,
        client_txn_id: id,
        template_id: defaultReportTemplate.id,
        template_version: defaultReportTemplate.version,
        output_kind: "slidev",
        release_scope: "internal_draft",
      }),
    });
    // Capture before the supporting read. A failed read does not dispatch the command.
    const outcome = await this.observe(b, (signal) =>
      b.client.snapshot(snapshotId, signal),
    );
    if (!outcome) return;
    if (
      outcome.kind !== "completed" ||
      !outcome.value.ok ||
      outcome.value.payload.data.snapshot_id !== snapshotId ||
      outcome.value.payload.data.incident_id !== b.incidentId
    ) {
      this.update({
        problem:
          outcome.kind === "completed" &&
          !outcome.value.ok &&
          isUnappliedRefusal(outcome.value.status, outcome.value.payload.error)
            ? temporaryUnavailabilityText()
            : "The snapshot could not be verified. Refresh authority and try again.",
      });
      return;
    }
    if (!this.authority(true)) return;
    this.update({ attempt, kind: "report", job: null, problem: null });
    await this.submit(attempt, b);
  };
  replay = async () => {
    const b = this.authority(true),
      attempt = this.state.attempt;
    if (!b || !attempt || this.state.busy) return;
    await this.submit(attempt, b, true);
  };
  private async submit(
    attempt: ReportingAttempt,
    b: ReportingBinding,
    replay = false,
  ) {
    performance.mark?.(timing.dispatch_mark, {
      detail: { transactionId: attempt.request.client_txn_id, replay },
    });
    const result = await this.observe(b, (signal) =>
      b.client.submit(attempt, signal),
    );
    if (!result) return;
    if (
      result.kind === "completed" &&
      result.value.ok &&
      result.value.status === 202 &&
      this.accept(result.value.payload.data, b, true)
    ) {
      performance.mark?.(timing.admission_mark, {
        detail: {
          transactionId: attempt.request.client_txn_id,
          jobId: result.value.payload.data.job_id,
        },
      });
      this.update({ attempt: null, paused: false, problem: null });
      this.beginPolling();
      return;
    }
    const receipt = result.kind === "completed" ? result.value : null;
    const { rejected, temporary } = commandFailure(receipt, replay);
    this.update({
      attempt: rejected ? null : attempt,
      paused: true,
      problem: temporary
        ? replay
          ? stillUnknownText()
          : notAppliedText()
        : rejected
          ? "The request was rejected. Review your access and request before trying again."
          : "The outcome of the request is unknown. Recover it before starting another.",
    });
  }
  refresh = async () => {
    const b = this.authority(false),
      job = this.state.job;
    if (!b || !job || this.state.busy || this.reading || this.state.attempt)
      return;
    const result = await this.observe(
      b,
      (signal) => b.client.read(job.job_id, signal),
      true,
    );
    if (!result) return;
    if (
      result.kind === "completed" &&
      result.value.ok &&
      result.value.status === 200 &&
      this.accept(result.value.payload.data, b, false)
    ) {
      this.update({ paused: false, problem: null });
      if (!this.observingUntil)
        this.observingUntil = this.clock.now() + 120_000;
      this.schedulePoll();
      return;
    }
    this.update({
      paused: true,
      problem:
        result.kind === "completed" &&
        !result.value.ok &&
        isUnappliedRefusal(result.value.status, result.value.payload.error)
          ? temporaryUnavailabilityText()
          : "The job's status is unavailable. Refresh to resume updates.",
    });
  };
  cancel = async () => {
    const b = this.authority(true),
      job = this.state.job;
    if (
      !b ||
      !job ||
      this.state.busy ||
      (!this.state.cancellation && !job.cancelable)
    )
      return;
    const replay = !!this.state.cancellation;
    const id = this.state.cancellation?.client_txn_id ?? this.newIdentity();
    if (!id) {
      this.update({ problem: "Secure request identity is unavailable." });
      return;
    }
    const request =
      this.state.cancellation ?? Object.freeze({ client_txn_id: id });
    this.cancelPoll();
    this.cancelObservation();
    this.update({ cancellation: request });
    const result = await this.observe(b, (signal) =>
      b.client.cancel(job.job_id, request, signal),
    );
    if (!result) return;
    if (
      result.kind === "completed" &&
      result.value.ok &&
      result.value.status === 200 &&
      (terminalCommonJob(result.value.payload.data) ||
        result.value.payload.data.status === "cancel_requested") &&
      this.accept(result.value.payload.data, b, false)
    ) {
      this.update({ cancellation: null, problem: null, paused: false });
      this.beginPolling();
      return;
    }
    const receipt: ReportingReceipt | null =
      result.kind === "completed" ? result.value : null;
    const { rejected, temporary } = commandFailure(receipt, replay);
    this.update({
      cancellation: rejected ? null : request,
      paused: true,
      problem: temporary
        ? replay
          ? stillUnknownText()
          : notAppliedText()
        : rejected
          ? "Cancellation was rejected. Refresh the current job status."
          : "The outcome of the cancellation is unknown. Recover it to check.",
    });
  };
  private async observe<T>(
    b: ReportingBinding,
    request: (signal: AbortSignal) => Promise<T>,
    reading = false,
  ) {
    this.cancelPoll();
    const epoch = ++this.epoch;
    this.reading = reading;
    if (!reading) this.update({ busy: true });
    const observation = observeAsyncOperation(request, this.clock);
    this.cancelObservation = observation.cancel;
    const result = await observation.result;
    if (this.disposed || epoch !== this.epoch) return null;
    this.reading = false;
    if (!b.current()) {
      this.pause();
      return null;
    }
    this.update({ busy: false });
    return result;
  }
  private accept(job: ReportingJob, b: ReportingBinding, admission: boolean) {
    const previous = admission ? null : this.state.job;
    if (
      !validCommonJob(job, b.incidentId, previous?.job_id) ||
      job.submitted_by_user_id !== b.actorId ||
      (previous && !commonJobDoesNotRegress(previous, job))
    )
      return false;
    let snapshotId = this.state.snapshotId,
      releaseId = this.state.releaseId;
    if (job.status === "succeeded") {
      const kind = this.state.kind === "snapshot" ? "snapshot" : "release";
      const refs = job.result_summary?.resource_refs ?? [];
      if (
        jobResultSummaryCode(job) !== reportingSuccessCodes[kind] ||
        refs.length !== 1 ||
        refs[0]?.kind !== kind ||
        !uuid.test(refs[0].id) ||
        refs[0].route !== `/api/v1/${kind}s/${refs[0].id}`
      )
        return false;
      if (kind === "snapshot") {
        snapshotId = refs[0].id;
        releaseId = null;
      } else releaseId = refs[0].id;
    }
    const rendered = releaseId !== null && releaseId !== this.state.releaseId;
    this.update({
      job,
      snapshotId,
      releaseId,
      ...(terminalCommonJob(job) || job.status === "cancel_requested"
        ? { cancellation: null }
        : {}),
    });
    if (rendered) void this.loadReleases();
    return true;
  }
  private beginPolling() {
    this.observingUntil = this.clock.now() + 120_000;
    this.schedulePoll();
  }
  private schedulePoll() {
    this.cancelPoll();
    if (
      !this.state.job ||
      terminalCommonJob(this.state.job) ||
      !this.authority(false)
    )
      return;
    if (this.clock.now() >= this.observingUntil) {
      this.update({ paused: true });
      return;
    }
    this.cancelPoll = this.clock.schedule(() => {
      void this.refresh();
    }, 500);
  }
}
