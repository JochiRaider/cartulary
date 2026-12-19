import {
  buildHTTPOperationPath,
  type CancelJobRequest,
  type CreateReleaseRequest,
  type CreateSnapshotRequest,
  type GetJobResponse,
  type GetRetainedReportArtifactsResponse,
  type GetSnapshotResponse,
  type ListIncidentReleasesResponse,
} from "@cartulary/protocol-ts/http";
import { apiPath, type HTTPOperationResult } from "./browserApi";
import {
  type BeginProtectedRequest,
  protectedJSON,
  protectedRequest,
} from "./protectedRequest";
import { readStoredFile, type StoredFileResult } from "./storedFileContent";

/** Exact built-in template projection; internal redaction is resolved by admission. */
export const defaultReportTemplate = {
  id: "cartulary.report.default",
  version: "4",
} as const;
export type ReportingJob = GetJobResponse["data"];
export type ReportingCancellation = Readonly<CancelJobRequest>;
export type ReportingReceipt = HTTPOperationResult<GetJobResponse>;
export type RetainedReportArtifact =
  GetRetainedReportArtifactsResponse["data"]["artifacts"][number];
export type ReportingRelease =
  ListIncidentReleasesResponse["data"]["releases"][number];
/** The two primary file types a release can have (Core 01 REQ-01-478b). */
export const releaseFileTypes = {
  "application/pdf": ".pdf",
  "image/svg+xml": ".svg",
} as const;
export type ReleaseFileType = keyof typeof releaseFileTypes;
export type ReleaseContentResult = StoredFileResult;
export type ReportingAttempt =
  | {
      readonly kind: "snapshot";
      readonly request: Readonly<CreateSnapshotRequest>;
    }
  | {
      readonly kind: "report";
      readonly request: Readonly<CreateReleaseRequest>;
    };
export interface ReportingClient {
  retainedArtifacts(
    incidentId: string,
    signal: AbortSignal,
  ): Promise<HTTPOperationResult<GetRetainedReportArtifactsResponse>>;
  retainedArtifactHref(incidentId: string, artifactId: string): string;
  releases(
    incidentId: string,
    cursor: string | null,
    signal: AbortSignal,
  ): Promise<HTTPOperationResult<ListIncidentReleasesResponse>>;
  releaseContentHref(releaseId: string): string;
  /** Reads a release's primary file into browser memory, typed as expected. */
  releaseContent(
    releaseId: string,
    expected: ReleaseFileType,
    signal: AbortSignal,
  ): Promise<ReleaseContentResult>;
  submit(
    attempt: ReportingAttempt,
    signal: AbortSignal,
  ): Promise<ReportingReceipt>;
  read(jobId: string, signal: AbortSignal): Promise<ReportingReceipt>;
  cancel(
    jobId: string,
    request: Readonly<CancelJobRequest>,
    signal: AbortSignal,
  ): Promise<ReportingReceipt>;
  snapshot(
    snapshotId: string,
    signal: AbortSignal,
  ): Promise<HTTPOperationResult<GetSnapshotResponse>>;
}
export function createReportingClient(
  apiBase: string | undefined,
  begin: BeginProtectedRequest,
): ReportingClient {
  const dispatch = protectedJSON(begin);
  return {
    retainedArtifacts: (incidentId, signal) =>
      dispatch({
        apiBase,
        operationID: "getRetainedReportArtifacts",
        pathParameters: { incident_id: incidentId },
        init: { signal, cache: "no-store" },
      }),
    retainedArtifactHref: (incidentId, artifactId) =>
      apiPath(
        apiBase,
        `/api/v1/incidents/${encodeURIComponent(incidentId)}/retained-report-artifacts/${encodeURIComponent(artifactId)}/content`,
      ),
    releases: (incidentId, cursor, signal) =>
      dispatch({
        apiBase,
        operationID: "listIncidentReleases",
        pathParameters: { incident_id: incidentId },
        query: {
          limit: 50,
          ...(cursor === null ? {} : { cursor_token: cursor }),
        },
        init: { signal, cache: "no-store" },
      }),
    releaseContentHref: (releaseId) =>
      apiPath(
        apiBase,
        buildHTTPOperationPath("getReleaseContent", { release_id: releaseId }),
      ),
    releaseContent: (releaseId, expected, signal) =>
      protectedRequest(signal, begin, "read", (observer) =>
        readStoredFile(
          "getReleaseContent",
          apiPath(
            apiBase,
            buildHTTPOperationPath("getReleaseContent", {
              release_id: releaseId,
            }),
          ),
          expected,
          signal,
          undefined,
          observer,
        ),
      ),
    submit: (attempt, signal) =>
      dispatch({
        apiBase,
        operationID:
          attempt.kind === "snapshot" ? "createSnapshot" : "createRelease",
        init: { method: "POST", body: JSON.stringify(attempt.request), signal },
      }),
    read: (jobId, signal) =>
      dispatch({
        apiBase,
        operationID: "getJob",
        pathParameters: { job_id: jobId },
        init: { signal, cache: "no-store" },
      }),
    cancel: (jobId, request, signal) =>
      dispatch({
        apiBase,
        operationID: "cancelJob",
        pathParameters: { job_id: jobId },
        init: { method: "POST", body: JSON.stringify(request), signal },
      }),
    snapshot: (snapshotId, signal) =>
      dispatch({
        apiBase,
        operationID: "getSnapshot",
        pathParameters: { snapshot_id: snapshotId },
        init: { signal, cache: "no-store" },
      }),
  };
}
