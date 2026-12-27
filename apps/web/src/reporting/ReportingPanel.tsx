import { type CSSProperties, useSyncExternalStore } from "react";
import {
  commonJobFailureText,
  terminalCommonJob,
} from "../services/commonJobContract";
import { Button, type ControlLayoutStyle } from "../shared/controls/controls";
import { ListAppend } from "../shared/ListAppend";
import { ListTimestamp, listTimestamp } from "../shared/listTimestamp";
import { useWorkflowAttachment } from "../shared/useWorkflowAttachment";
import type { WorkbookIncidentControlsRendererProps } from "../shared/workbookShellContracts";
import type { AttachWorkflow } from "../shared/workflowAttachment";
import type {
  ReportingController,
  ReportingReleaseItem,
} from "./ReportingController";

const stack: CSSProperties = {
  display: "grid",
  gap: "var(--ct-spacing-md)",
  minWidth: 0,
};
// Layout only: a command keeps its own width in the panel's grid.
const actionLayoutStyle: ControlLayoutStyle = { justifySelf: "start" };
const actions: CSSProperties = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
};
const fileLink: CSSProperties = {
  color: "var(--ct-colors-ink)",
  overflowWrap: "anywhere",
  textUnderlineOffset: "0.2em",
};
const releaseRow: CSSProperties = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minWidth: 0,
};
const releaseImage: CSSProperties = {
  maxWidth: "100%",
  height: "auto",
  background: "var(--ct-colors-surface-1)",
};
const scopeLabels: Record<ReportingReleaseItem["release_scope"], string> = {
  internal_draft: "Internal draft",
  internal_review: "Internal review",
  external_release: "External release",
};
const outputLabels: Record<ReportingReleaseItem["output_kind"], string> = {
  slidev: "Slides (PDF)",
  mermaid: "Diagram (SVG)",
};
/** An internal draft is never presented as approved or published (Core 03 REQ-03-287b). */
function releaseLabel(release: ReportingReleaseItem) {
  const scope = scopeLabels[release.release_scope];
  if (release.release_state === "render_failed")
    return `${scope}, render failed`;
  if (release.release_state === "invalidated") return `${scope}, invalidated`;
  if (release.release_scope === "internal_draft") return scope;
  return `${scope}, ${release.release_state.replaceAll("_", " ")}`;
}
/**
 * Opens a release from browser memory. A PDF goes to the browser's PDF viewer
 * in a new tab, which is opened at once so the browser keeps the click's
 * permission while the file loads; an SVG is shown as an image in the drawer.
 */
function openRelease(
  controller: ReportingController,
  release: ReportingReleaseItem,
) {
  if (release.file?.type !== "application/pdf") {
    void controller.openRelease(release.release_id);
    return;
  }
  const tab = window.open("", "_blank");
  if (!tab) {
    controller.openBlocked();
    return;
  }
  tab.opener = null;
  void controller.openRelease(release.release_id).then((url) => {
    if (url) tab.location.replace(url);
    else tab.close();
  });
}
export function ReportingFeature({
  controller,
  attachSurface,
  ...surface
}: WorkbookIncidentControlsRendererProps & {
  controller: ReportingController;
  attachSurface: AttachWorkflow<WorkbookIncidentControlsRendererProps>;
}) {
  useWorkflowAttachment(attachSurface, surface, true);
  return <ReportingPanel controller={controller} />;
}
function ReportingPanel({ controller }: { controller: ReportingController }) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const job = state.job;
  const failure = job ? commonJobFailureText(job) : null;
  const admitted = state.available && state.presented;
  const canStart =
    admitted &&
    state.writable &&
    !state.busy &&
    !state.attempt &&
    !state.cancellation &&
    (!job || terminalCommonJob(job));
  return (
    <section
      aria-label="Snapshots and reports"
      style={stack}
      data-reporting-workflow="true"
    >
      <p>
        Create an immutable incident snapshot, then render an internal draft
        report from that snapshot.
      </p>
      <p>
        Internal drafts may contain sensitive incident data. Creating a draft
        does not approve or publish it.
      </p>
      <div style={actions}>
        <Button
          tone="secondary"
          style={actionLayoutStyle}
          disabled={!canStart}
          onClick={() => void controller.createSnapshot()}
        >
          Create snapshot
        </Button>
        <Button
          tone="secondary"
          style={actionLayoutStyle}
          disabled={!canStart || !state.snapshotId}
          onClick={() => void controller.createReport()}
        >
          Render internal report
        </Button>
      </div>
      {!state.available && (
        <p role="status">
          Reporting is paused while current access is established.
        </p>
      )}
      {state.available && !state.writable && (
        <p>
          Creating snapshots and reports requires an editor, reviewer, or admin
          role.
        </p>
      )}
      {state.busy && !job && <p role="status">Submitting request…</p>}
      {state.problem && <p role="alert">{state.problem}</p>}
      {state.attempt && !state.busy && (
        <Button
          tone="secondary"
          style={actionLayoutStyle}
          disabled={!admitted || !state.writable}
          onClick={() => void controller.replay()}
        >
          Recover request
        </Button>
      )}
      {job && (
        <div
          style={stack}
          data-job-id={job.job_id}
          data-job-purpose={state.kind}
          data-job-cancelable={String(job.cancelable)}
          data-job-status={job.status}
        >
          <p role="status" aria-live="polite" data-job-progress="true">
            {state.kind === "snapshot" ? "Snapshot" : "Report"}:{" "}
            {job.status.replaceAll("_", " ")}. {job.progress.completed}
            {job.progress.total === null
              ? " steps completed"
              : ` of ${job.progress.total} steps completed`}
            .{failure ? ` ${failure}` : ""}
          </p>
          <div style={actions}>
            <Button
              tone="secondary"
              style={actionLayoutStyle}
              disabled={!admitted || state.busy || !!state.attempt}
              onClick={() => void controller.refresh()}
            >
              Refresh job status
            </Button>
            <Button
              tone="secondary"
              style={actionLayoutStyle}
              disabled={
                !admitted ||
                !state.writable ||
                state.busy ||
                (!job.cancelable && !state.cancellation)
              }
              data-job-cancel="true"
              onClick={() => void controller.cancel()}
            >
              {state.cancellation ? "Recover cancellation" : "Cancel job"}
            </Button>
          </div>
          {state.paused && (
            <p>
              Updates are paused. Refresh to check the job; it may still be
              running.
            </p>
          )}
        </div>
      )}
      {state.snapshotId && (
        <p>
          Snapshot ready: <code>{state.snapshotId}</code>
        </p>
      )}
      {state.releaseId && (
        <p>
          Internal draft ready: <code>{state.releaseId}</code>
        </p>
      )}
      {admitted && (
        <section aria-label="Reports" style={stack}>
          <h3>Reports</h3>
          <Button
            tone="secondary"
            style={actionLayoutStyle}
            disabled={state.releasesRead !== null}
            onClick={() => void controller.loadReleases()}
          >
            Refresh reports
          </Button>
          {state.releasesRead !== null && <p role="status">Loading reports…</p>}
          {state.releasesProblem && <p role="alert">{state.releasesProblem}</p>}
          {state.openProblem && <p role="alert">{state.openProblem}</p>}
          {state.releases?.length === 0 && (
            <p role="status">
              No reports have been rendered for this incident.
            </p>
          )}
          {state.releases && state.releases.length > 0 && (
            <ul style={stack}>
              {state.releases.map((release) => {
                const label = `${releaseLabel(release)}, ${listTimestamp(release.created_at)}`;
                return (
                  <li
                    key={release.release_id}
                    style={releaseRow}
                    data-release-id={release.release_id}
                    data-release-state={release.release_state}
                  >
                    <span>
                      {releaseLabel(release)} ·{" "}
                      {outputLabels[release.output_kind]} ·{" "}
                      <ListTimestamp value={release.created_at} />
                    </span>
                    {release.file ? (
                      <span style={actions}>
                        <Button
                          tone="secondary"
                          style={actionLayoutStyle}
                          aria-label={`Open ${label}`}
                          disabled={state.opening !== null}
                          onClick={() => openRelease(controller, release)}
                        >
                          {state.opening === release.release_id
                            ? "Opening…"
                            : "Open"}
                        </Button>
                        <a
                          href={release.file.downloadHref}
                          download={release.file.filename}
                          aria-label={`Download ${label}`}
                          style={fileLink}
                        >
                          Download
                        </a>
                      </span>
                    ) : (
                      <span>No file to open.</span>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
          <ListAppend
            label="Load more reports"
            style={actionLayoutStyle}
            more={state.releasesNext !== null}
            pending={state.releasesRead === "more"}
            disabled={state.releasesRead !== null}
            onAppend={() => void controller.loadReleases(true)}
          />
          {state.imageView && (
            <figure
              style={stack}
              data-release-image={state.imageView.releaseId}
            >
              <img
                src={state.imageView.url}
                alt="Report diagram"
                style={releaseImage}
              />
              <Button
                tone="secondary"
                style={actionLayoutStyle}
                onClick={controller.closeImage}
              >
                Close diagram
              </Button>
            </figure>
          )}
        </section>
      )}
      {admitted && state.writable && (
        <section aria-label="Transferred report files" style={stack}>
          <h3>Transferred report files</h3>
          <p>
            These files preserve report inputs and outputs from the source
            incident. Their approval status is historical.
          </p>
          <Button
            tone="secondary"
            style={actionLayoutStyle}
            disabled={state.retainedBusy}
            onClick={() => void controller.loadRetainedArtifacts()}
          >
            {state.retainedArtifacts === null
              ? "Load transferred report files"
              : "Refresh transferred report files"}
          </Button>
          {state.retainedBusy && <p role="status">Loading report files…</p>}
          {state.retainedProblem && <p role="alert">{state.retainedProblem}</p>}
          {state.retainedArtifacts?.length === 0 && (
            <p role="status">This incident has no transferred report files.</p>
          )}
          {state.retainedArtifacts && state.retainedArtifacts.length > 0 && (
            <ul>
              {state.retainedArtifacts.map((file) => (
                <li key={file.artifact_id}>
                  <a
                    href={file.downloadHref}
                    download={file.filename}
                    style={fileLink}
                  >
                    {file.filename}
                  </a>
                  {" — "}
                  {file.byte_size.toLocaleString()} bytes
                  {file.release_id
                    ? ` · Release ${file.release_id}`
                    : file.snapshot_id
                      ? ` · Snapshot ${file.snapshot_id}`
                      : " · Report catalog"}
                </li>
              ))}
            </ul>
          )}
        </section>
      )}
    </section>
  );
}
