import type {
  APIResponse,
  BrowserContext,
  Page,
  Route,
} from "@playwright/test";
import { expect } from "@playwright/test";
import type { OwnedBrowserScope } from "../runtime/cleanup";
import type { StallSubject } from "../runtime/stallDiagnostics";
import { publicHttpOperation } from "../transport/publicHttpOperationClient";
import { atJsonOrigin } from "../transport/publicJsonClient";

// These feature admissions return the public Job envelope. Presentation fixtures
// intercept above this context route, so synthetic Jobs never enter this owner.
const jobAdmissionPath =
  /^\/api\/v1\/(?:object-blobs\/[^/]+\/verify|incident-bundles\/(?:import|export)|reference-packs\/(?:import|refresh|[^/]+\/[^/]+\/(?:activate|disable|reverify))|import-sessions(?:\/[^/]+\/apply)?|incidents\/[^/]+\/report-compositions\/[^/]+\/exports|snapshots|releases)$/u;
const owners = new WeakMap<BrowserContext, OwnedJobs>();

/** An admitted Job, observed where it was admitted and with the authority that admitted it. */
export type OwnedJobIdentity = {
  readonly jobId: string;
  readonly headers: Record<string, string>;
  /** The deployment that admitted the Job; a test may drive more than one. */
  readonly origin: string;
};

/** Own admission before dispatch, including replies lost before browser delivery. */
export class OwnedJobs {
  readonly #pending = new Set<Promise<void>>();
  readonly #jobs = new Map<string, Promise<void>>();
  #stopping = false;
  #failed = false;
  #completion: Promise<void> | undefined;

  constructor(
    private readonly observeTerminal: (job: OwnedJobIdentity) => Promise<void>,
  ) {}

  admit<T>(
    dispatch: () => Promise<T>,
    identify: (response: T) => Promise<OwnedJobIdentity | null>,
  ): Promise<T> {
    if (this.#stopping) throw new Error("Feature job admission has stopped");
    const response = Promise.resolve()
      .then(dispatch)
      .then(async (result) => {
        const job = await identify(result);
        if (job !== null && !this.#jobs.has(job.jobId)) {
          const terminal = Promise.resolve()
            .then(() => this.observeTerminal(job))
            .catch(() => {
              this.#failed = true;
            });
          this.#jobs.set(job.jobId, terminal);
        }
        return result;
      });
    const settled = response.then(
      () => {},
      () => {
        this.#failed = true;
      },
    );
    this.#pending.add(settled);
    void settled.then(() => this.#pending.delete(settled));
    return response;
  }

  settle(): Promise<void> {
    if (this.#completion !== undefined) return this.#completion;
    this.#stopping = true;
    this.#completion = (async () => {
      await Promise.all(this.#pending);
      await Promise.all(this.#jobs.values());
      this.#jobs.clear();
      if (this.#failed) throw new Error("Feature job settlement failed");
    })();
    return this.#completion;
  }

  fetch(route: Route): Promise<APIResponse> {
    return this.admit(
      async () => {
        const headers = await route.request().allHeaders();
        const response = await route.fetch();
        return { response, headers: { cookie: headers.cookie ?? "" } };
      },
      async ({ response, headers }) => {
        if (response.status() !== 202) return null;
        const envelope: unknown = await response.json();
        if (!envelope || typeof envelope !== "object" || !("data" in envelope))
          throw new Error("Invalid feature job admission envelope");
        const job = envelope.data;
        if (
          !job ||
          typeof job !== "object" ||
          !("job_id" in job) ||
          typeof job.job_id !== "string" ||
          !job.job_id
        )
          throw new Error("Invalid feature job admission identity");
        // Use the authority and deployment that actually dispatched the
        // request, independent of later account replacement or cookie changes
        // in the owning context.
        return {
          jobId: job.job_id,
          headers,
          origin: new URL(route.request().url()).origin,
        };
      },
    ).then(({ response }) => response);
  }
}

export async function installOwnedJobs(
  context: BrowserContext,
  scope: OwnedBrowserScope,
  timeoutMs: number,
  onStall: (subject: StallSubject) => Promise<void>,
) {
  const jobs = new OwnedJobs(async ({ jobId, headers, origin }) => {
    let lastStatus: string | null = null;
    try {
      await expect
        .poll(
          async () => {
            const result = await publicHttpOperation({
              operationID: "getJob",
              pathParameters: { job_id: jobId },
              headers,
              request: atJsonOrigin(context.request, origin),
            });
            if (!result.ok)
              throw new Error("Owned feature job observation failed");
            lastStatus = result.payload.data.status;
            return lastStatus;
          },
          { timeout: timeoutMs },
        )
        .toMatch(/^(succeeded|failed|canceled)$/u);
    } catch (error) {
      // Record while the job is still unsettled, then keep the failure.
      await onStall({ kind: "job", job_id: jobId, last_status: lastStatus });
      throw error;
    }
  });
  owners.set(context, jobs);
  scope.settleBeforeClosing(() => jobs.settle(), context);
  await scope.acquireRoute(() =>
    context.route(
      (url) => jobAdmissionPath.test(url.pathname),
      async (route) => {
        if (route.request().method() !== "POST") {
          await route.fallback();
          return;
        }
        try {
          await route.fulfill({ response: await jobs.fetch(route) });
        } catch {
          scope.recordRouteFailure();
          throw new Error("Owned feature job route failed");
        }
      },
    ),
  );
}

/** A scenario which fetches upstream itself must register that real admission. */
export function fetchOwnedJobResponse(
  page: Page,
  route: Route,
): Promise<APIResponse> {
  if (
    route.request().method() !== "POST" ||
    !jobAdmissionPath.test(new URL(route.request().url()).pathname)
  )
    return route.fetch();
  return ownedJobsFor(page).fetch(route);
}

export function ownedJobsFor(page: Page): OwnedJobs {
  const jobs = owners.get(page.context());
  if (!jobs) throw new Error("Feature jobs have no resource owner");
  return jobs;
}
