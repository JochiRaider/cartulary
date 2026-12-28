import {
  referencePackAdminPanelTestId,
  referencePackCancelButtonTestId,
  referencePackErrorTestId,
  referencePackFileInputTestId,
  referencePackImportButtonTestId,
  referencePackJobStatusTestId,
  referencePackListStatusTestId,
  referencePackRefreshAllButtonTestId,
  referencePackReloadButtonTestId,
  referencePackRowTestId,
} from "@cartulary/ui-contracts";
import { type CSSProperties, useState } from "react";
import {
  type JobResultSummaryCode,
  jobResultSummaryCode,
  terminalCommonJob,
} from "../services/commonJobContract";
import {
  type ReferencePackCommand,
  type ReferencePackValidationSummary,
  type ReferencePackVersion,
  referencePackJobProblem,
  referencePackResultTarget,
  referencePackValidationRef,
  referencePackVersionRoute,
} from "../services/referencePacks";
import {
  Button,
  DisclosureSummary,
  FieldLabelText,
} from "../shared/controls/controls";
import { countNoun } from "../shared/countNoun";
import { dataTableClassName } from "../shared/dataTable";
import { FileChooser, useFileSubmission } from "../shared/FileSubmission";
import { ListAppend } from "../shared/ListAppend";
import { ListTimestamp } from "../shared/listTimestamp";
import type { ReferencePackAdminController } from "./referencePackAdminController";
import {
  emptyReferencePackQuery,
  type ReferencePackDiagnostics,
  type ReferencePackKnownJob,
  referencePackBusy,
  referencePackCancellationShown,
  referencePackCatalogState,
  referencePackCommandLabel,
  referencePackEligible,
  referencePackIdentity,
  referencePackJobPurpose,
  referencePackListStatus,
  referencePackProblemText,
} from "./referencePackAdminModel";
import { useReferencePackAdminPresentation } from "./useReferencePackAdmin";

const referencePackStyles = `
[data-reference-pack-admin] :is(button,input,select,summary):focus-visible { outline: var(--ct-border-focus); outline-offset: var(--ct-component-focus-ring-offset); }
[data-reference-pack-admin] progress { appearance: none; box-sizing: border-box; height: var(--ct-spacing-sm); border: var(--ct-border-hairline); border-radius: var(--ct-rounded-pill); background: var(--ct-colors-surface-3); }
[data-reference-pack-admin] progress:indeterminate { background: repeating-linear-gradient(135deg, var(--ct-colors-accent) 0, var(--ct-colors-accent) var(--ct-spacing-xs), var(--ct-colors-surface-3) var(--ct-spacing-xs), var(--ct-colors-surface-3) var(--ct-spacing-sm)); }
[data-reference-pack-admin] progress::-webkit-progress-bar { background: inherit; border-radius: inherit; }
[data-reference-pack-admin] progress::-webkit-progress-value { background: var(--ct-colors-accent); border-radius: inherit; }
[data-reference-pack-admin] progress::-moz-progress-bar { background: var(--ct-colors-accent); border-radius: inherit; }
[data-reference-pack-admin] .rp-cell-label { display: none; }
@container (max-width: 42rem) {
  [data-reference-pack-admin] table, [data-reference-pack-admin] tbody, [data-reference-pack-admin] caption { display: block; }
  [data-reference-pack-admin] colgroup { display: none; }
  [data-reference-pack-admin] thead { position: absolute; inline-size: 1px; block-size: 1px; overflow: hidden; clip-path: inset(50%); }
  [data-reference-pack-admin] tbody tr { display: flex; flex-wrap: wrap; padding-block: var(--ct-spacing-sm); }
  [data-reference-pack-admin] td { display: block; box-sizing: border-box; min-inline-size: 0; flex: 1 1 12em; }
  [data-reference-pack-admin] td:first-child, [data-reference-pack-admin] td:last-child { flex-basis: 100%; }
  [data-reference-pack-admin] .rp-cell-label { display: block; font-weight: bold; margin-block-end: var(--ct-spacing-xs); }
}
`;

/** The issues of one failed validation, in verification order. */
function ValidationIssues({
  summary,
}: {
  readonly summary: ReferencePackValidationSummary;
}) {
  return (
    <>
      <p>
        {summary.issues_truncated
          ? `Showing the first ${summary.retained_issue_count} of ${summary.total_issue_count} issues.`
          : `${countNoun(summary.total_issue_count, "validation issue", "validation issues")}.`}
      </p>
      <p>
        Check: <code>{summary.issues[0]?.check_id}</code>. Issues are shown in
        verification order.
      </p>
      <ol style={listStyle}>
        {summary.issues.map((issue) => (
          <li key={issue.issue_id} style={{ overflowWrap: "anywhere" }}>
            <code>{issue.path}</code>
            {issue.entry_id === null ? null : (
              <span>
                {" "}
                · Entry <code>{issue.entry_id}</code>
              </span>
            )}
            {issue.safe_details.expected_token === null ? null : (
              <span> · Expected {issue.safe_details.expected_token}</span>
            )}
            {issue.safe_details.actual_token === null ? null : (
              <span> · Found {issue.safe_details.actual_token}</span>
            )}
            {issue.safe_details.limit_id === null ? null : (
              <span> · Limit {issue.safe_details.limit_id}</span>
            )}
            {issue.safe_details.related_pack_key === null ? null : (
              <span>
                {" "}
                · Related pack {issue.safe_details.related_pack_key}
                {issue.safe_details.related_pack_version === null
                  ? ""
                  : `@${issue.safe_details.related_pack_version}`}
              </span>
            )}
          </li>
        ))}
      </ol>
    </>
  );
}

function ValidationDetails({
  diagnostic,
  available,
  inspect,
}: {
  readonly diagnostic: ReferencePackDiagnostics | undefined;
  readonly available: boolean;
  readonly inspect: (element: HTMLElement) => void;
}) {
  const reading = diagnostic?.phase === "loading";
  const ready = diagnostic?.phase === "ready";
  return (
    <section aria-label="Validation details">
      <Button
        tone="secondary"
        data-rp-recovery
        disabled={!available || reading || ready}
        onClick={(event) => {
          inspect(event.currentTarget);
        }}
      >
        {diagnostic?.phase === "failed" || diagnostic?.phase === "paused"
          ? "Retry validation details"
          : "View validation details"}
      </Button>
      {reading ? <p>Loading validation details.</p> : null}
      {diagnostic?.phase === "paused" ? (
        <p>Validation detail loading paused. Retry to inspect this outcome.</p>
      ) : null}
      {diagnostic?.phase === "failed" ? (
        <p style={errorStyle}>
          {referencePackProblemText(diagnostic.problem)} Retrying these details
          does not submit another pack operation.
        </p>
      ) : null}
      {diagnostic?.phase === "ready" ? (
        <ValidationIssues summary={diagnostic.summary} />
      ) : null}
    </section>
  );
}

export function ReferencePackAdminPanel({
  controller,
  active,
}: {
  readonly controller: ReferencePackAdminController;
  readonly active: boolean;
}) {
  const binding = useReferencePackAdminPresentation(controller, active);
  const { state } = binding;
  const busy = referencePackBusy(state);
  const available =
    state.authority !== null &&
    state.access === "ready" &&
    !state.reconciling &&
    active;
  const canStart = available && !busy;
  const submission = useFileSubmission(state.file, binding.fileInputRef);
  const loadedKeys = new Set(state.catalog.rows.map((pack) => pack.pack_key));
  const hiddenKeys = state.selectedKeys.filter((key) => !loadedKeys.has(key));
  const operation = state.operation;
  const run = (element: HTMLElement, command: ReferencePackCommand) =>
    binding.run(element, () => controller.run(command));
  return (
    <section
      ref={binding.rootRef}
      data-reference-pack-admin=""
      data-testid={referencePackAdminPanelTestId()}
      style={panelStyle}
    >
      <style>{referencePackStyles}</style>
      <header style={rowStyle}>
        <h2 style={titleStyle}>Reference packs</h2>
        <Button
          tone="secondary"
          data-testid={referencePackReloadButtonTestId()}
          disabled={state.access !== "ready"}
          onClick={() => void controller.reload()}
        >
          Reload catalog
        </Button>
      </header>
      {state.authority === null ? (
        <p>
          Deployment admin access is required for reference-pack import,
          refresh, activation, and verification actions.
        </p>
      ) : (
        <>
          {state.access !== "ready" || state.reconciling ? (
            <p>
              {state.access === "unavailable"
                ? "Access could not be checked. What is shown may be out of date."
                : "Checking current access and reconciling reference packs."}
            </p>
          ) : null}
          {state.access === "unavailable" ? (
            <Button
              tone="secondary"
              data-rp-recovery
              onClick={(event) =>
                binding.run(event.currentTarget, controller.retryAccess)
              }
            >
              Retry access
            </Button>
          ) : null}
          <form
            aria-label="Reference pack catalog query"
            style={rowStyle}
            onSubmit={(event) => {
              event.preventDefault();
              void controller.reload();
            }}
          >
            <label style={searchFieldStyle}>
              <FieldLabelText>Search reference packs</FieldLabelText>
              <input
                style={inputStyle}
                value={state.input.search}
                onChange={(event) =>
                  controller.setQuery({
                    ...state.input,
                    search: event.currentTarget.value,
                  })
                }
              />
            </label>
            <label style={fieldStyle}>
              <FieldLabelText>State</FieldLabelText>
              <select
                aria-label="Reference pack state"
                style={inputStyle}
                value={state.input.packVersionState}
                onChange={(event) =>
                  controller.setQuery({
                    ...state.input,
                    packVersionState: event.currentTarget.value,
                  })
                }
              >
                <option value="">Any state</option>
                {Object.entries(stateLabels).map(([value, label]) => (
                  <option key={value} value={value}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
            <label style={fieldStyle}>
              <FieldLabelText>Active</FieldLabelText>
              <select
                aria-label="Reference pack active state"
                style={inputStyle}
                value={state.input.active}
                onChange={(event) =>
                  controller.setQuery({
                    ...state.input,
                    active: event.currentTarget.value,
                  })
                }
              >
                <option value="">Any active state</option>
                <option value="true">Active</option>
                <option value="false">Inactive</option>
              </select>
            </label>
            <Button tone="secondary" type="submit">
              Search
            </Button>
            <Button
              tone="secondary"
              onClick={() =>
                controller.setQuery({ ...emptyReferencePackQuery })
              }
            >
              Clear filters
            </Button>
          </form>
          <p
            role="status"
            data-catalog-state={referencePackCatalogState(state)}
            data-testid={referencePackListStatusTestId()}
          >
            {referencePackListStatus(state)}
          </p>
          <div data-testid={referencePackErrorTestId()}>
            {state.catalog.problem ? (
              <p style={errorStyle}>
                {referencePackProblemText(state.catalog.problem)}{" "}
                <Button
                  tone="secondary"
                  onClick={() => void controller.reload()}
                >
                  Retry catalog
                </Button>
              </p>
            ) : null}
          </div>
          <form
            aria-label="Import reference pack"
            style={sectionStyle}
            onSubmit={(event) => {
              event.preventDefault();
              if (!canStart) return;
              const file = submission.take();
              if (file !== null)
                run(
                  event.nativeEvent instanceof SubmitEvent &&
                    event.nativeEvent.submitter instanceof HTMLElement
                    ? event.nativeEvent.submitter
                    : event.currentTarget,
                  { kind: "import", filename: file.name },
                );
            }}
          >
            <h3 style={subtitleStyle}>Import a bundle</h3>
            <p style={mutedStyle}>
              Import verifies a candidate version. Activation requires a
              separate action.
            </p>
            <div style={rowStyle}>
              <FileChooser
                submission={submission}
                file={state.file}
                label="Reference pack bundle"
                missingMessage="Select a reference pack bundle."
                disabled={busy || !available}
                testId={referencePackFileInputTestId()}
                style={fileFieldStyle}
                onChoose={(file) => controller.setFile(file)}
              />
              <Button
                tone="primary"
                type="submit"
                data-testid={referencePackImportButtonTestId()}
                disabled={!canStart}
              >
                Import
              </Button>
              {state.file ? (
                <Button
                  tone="secondary"
                  disabled={busy}
                  onClick={() => controller.setFile(null)}
                >
                  Clear file
                </Button>
              ) : null}
            </div>
          </form>
          <section aria-label="Refresh scope" style={sectionStyle}>
            <div style={rowStyle}>
              <Button
                tone="secondary"
                data-testid={referencePackRefreshAllButtonTestId()}
                disabled={!canStart}
                onClick={(event) => {
                  run(event.currentTarget, { kind: "refresh_all" });
                }}
              >
                Refresh all
              </Button>
              <Button
                tone="secondary"
                disabled={!canStart || !state.selectedKeys.length}
                onClick={(event) => {
                  run(event.currentTarget, {
                    kind: "refresh_selected",
                    packKeys: state.selectedKeys,
                  });
                }}
              >
                Refresh selected
              </Button>
              <span>
                {countNoun(
                  state.selectedKeys.length,
                  "pack key selected",
                  "pack keys selected",
                )}{" "}
                ·{" "}
                {countNoun(
                  loadedKeys.size,
                  "pack key shown",
                  "pack keys shown",
                )}
              </span>
              <Button
                tone="secondary"
                disabled={!state.selectedKeys.length}
                onClick={() => controller.clearSelection()}
              >
                Clear selection
              </Button>
            </div>
            <p style={mutedStyle}>
              Refresh verifies imported packs. Refresh all covers every pack
              imported when it starts. Your selection is kept across filters and
              pages.
            </p>
            {hiddenKeys.length ? (
              <div>
                <p>
                  {countNoun(
                    hiddenKeys.length,
                    "selected key is",
                    "selected keys are",
                  )}{" "}
                  not in the rows shown:
                </p>
                <ul style={listStyle}>
                  {hiddenKeys.map((key) => (
                    <li key={key} style={rowStyle}>
                      <span style={identityStyle}>{key}</span>
                      <Button
                        tone="secondary"
                        aria-label={`Deselect ${key}`}
                        onClick={() => controller.setSelected(key, false)}
                      >
                        Deselect
                      </Button>
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
          </section>
          <section
            ref={binding.feedbackRef}
            tabIndex={-1}
            aria-label="Current pack action"
            style={
              operation ? sectionStyle : { ...sectionStyle, display: "none" }
            }
          >
            {operation ? (
              <>
                <h3 style={subtitleStyle}>
                  {referencePackCommandLabel(operation.command)}
                </h3>
                <p>{phaseLabels[operation.phase]}</p>
                {operation.problem ? (
                  <p style={errorStyle}>
                    {referencePackProblemText(operation.problem)}
                  </p>
                ) : null}
                {operation.problem?.validation ? (
                  <section aria-label="Validation details">
                    <ValidationIssues summary={operation.problem.validation} />
                  </section>
                ) : null}
                {operation.phase === "uncertain" ||
                operation.phase === "replaying" ? (
                  <Button
                    tone="secondary"
                    data-rp-recovery
                    onClick={(event) =>
                      binding.run(event.currentTarget, controller.retryAttempt)
                    }
                    disabled={!available || operation.phase === "replaying"}
                  >
                    Send again
                  </Button>
                ) : null}
                {operation.phase === "rejected" ? (
                  <Button
                    tone="secondary"
                    data-rp-recovery
                    onClick={(event) =>
                      binding.run(event.currentTarget, controller.reload)
                    }
                  >
                    Review current catalog
                  </Button>
                ) : null}
                {busy ? (
                  <p style={mutedStyle}>
                    Resolve this operation before starting another pack
                    operation. Catalog search and selection remain available.
                  </p>
                ) : null}
              </>
            ) : (
              <p style={mutedStyle}>No operation submitted in this session.</p>
            )}
          </section>
          {Object.keys(state.jobs).length ? (
            <section
              aria-label="Operations in this session"
              data-testid={referencePackJobStatusTestId()}
              style={sectionStyle}
            >
              <h3 style={subtitleStyle}>Operations in this session</h3>
              <p style={mutedStyle}>
                Only operations started or seen since you opened Cartulary are
                listed. Leaving this panel stops progress updates; the
                operations keep running.
              </p>
              <ol style={listStyle}>
                {Object.entries(state.jobs).map(([id, job]) => {
                  const cancellation = referencePackCancellationShown(job);
                  return (
                    <li key={id} style={sectionStyle}>
                      <section
                        aria-label={referencePackCommandLabel(job.command)}
                        data-job-id={id}
                        data-job-purpose={referencePackJobPurpose(job.command)}
                        data-job-status={job.snapshot.status}
                        data-job-cancelable={job.snapshot.cancelable}
                      >
                        <h4 style={subtitleStyle}>
                          {referencePackCommandLabel(job.command)}
                        </h4>
                        <p>
                          {jobStatusLabels[job.snapshot.status]}
                          {job.observation === "reading"
                            ? " · Checking status"
                            : job.observation === "paused"
                              ? " · Updates paused"
                              : ""}
                        </p>
                        <progress
                          aria-label={`${referencePackCommandLabel(job.command)} progress`}
                          {...(job.snapshot.progress.total === null
                            ? {}
                            : {
                                value: job.snapshot.progress.completed,
                                max: job.snapshot.progress.total,
                              })}
                        />
                        <span data-job-progress="true">
                          {" "}
                          {job.snapshot.progress.completed}
                          {job.snapshot.progress.total === null
                            ? " processed; total unknown"
                            : ` of ${job.snapshot.progress.total}`}
                        </span>
                        {terminalCommonJob(job.snapshot) ? (
                          <p>{jobResultText(job)}</p>
                        ) : null}
                        {referencePackValidationRef(job.snapshot) ? (
                          <ValidationDetails
                            diagnostic={state.diagnostics[id]}
                            available={available}
                            inspect={(element) =>
                              binding.run(element, () =>
                                controller.inspectValidation(id),
                              )
                            }
                          />
                        ) : null}
                        {job.problem ? (
                          <p style={errorStyle}>
                            {referencePackProblemText(job.problem)} The last
                            known state is shown.
                          </p>
                        ) : null}
                        {job.problem !== null ||
                        job.observation === "failed" ||
                        job.observation === "unavailable" ||
                        job.observation === "paused" ? (
                          <Button
                            tone="secondary"
                            data-rp-recovery
                            disabled={
                              !available || job.observation === "reading"
                            }
                            onClick={(event) =>
                              binding.run(event.currentTarget, () =>
                                controller.retryObservation(id),
                              )
                            }
                          >
                            Check status
                          </Button>
                        ) : null}
                        {job.snapshot.cancelable &&
                        !terminalCommonJob(job.snapshot) ? (
                          <Button
                            tone="secondary"
                            data-testid={referencePackCancelButtonTestId()}
                            data-job-cancel="true"
                            disabled={
                              !available ||
                              ["checking", "submitting", "uncertain"].includes(
                                job.cancellation?.phase ?? "",
                              )
                            }
                            onClick={(event) => {
                              binding.run(event.currentTarget, () =>
                                controller.cancelJob(id),
                              );
                            }}
                          >
                            Cancel operation
                          </Button>
                        ) : null}
                        {cancellation ? (
                          <p>
                            {cancelLabels[cancellation.phase]}{" "}
                            {cancellation.problem
                              ? referencePackProblemText(cancellation.problem)
                              : ""}
                          </p>
                        ) : null}
                        {job.cancellation?.phase === "uncertain" ? (
                          <Button
                            tone="secondary"
                            data-rp-recovery
                            disabled={!available}
                            onClick={(event) =>
                              binding.run(event.currentTarget, () =>
                                controller.cancelJob(id, true),
                              )
                            }
                          >
                            Retry cancellation
                          </Button>
                        ) : null}
                        {terminalCommonJob(job.snapshot) ? (
                          <Button
                            tone="secondary"
                            onClick={(event) =>
                              binding.run(event.currentTarget, () =>
                                controller.dismissJob(id),
                              )
                            }
                          >
                            Dismiss operation
                          </Button>
                        ) : null}
                      </section>
                    </li>
                  );
                })}
              </ol>
            </section>
          ) : null}
          <div style={catalogStyle}>
            <table className={dataTableClassName} style={tableStyle}>
              <caption>Reference pack versions</caption>
              <colgroup>
                {["40%", "15%", "20%", "7%", "18%"].map((width) => (
                  <col key={width} style={{ width }} />
                ))}
              </colgroup>
              <thead>
                <tr>
                  {[
                    "Pack selection",
                    "Version state",
                    "Verification",
                    "Active",
                    "Version actions",
                  ].map((label) => (
                    <th key={label} scope="col">
                      {label}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {state.catalog.rows.map((pack) => (
                  <tr
                    key={referencePackIdentity(pack)}
                    data-testid={referencePackRowTestId(
                      pack.pack_key,
                      pack.pack_version,
                    )}
                  >
                    <td>
                      <label style={rowStyle}>
                        <input
                          type="checkbox"
                          aria-label={`Select pack key ${pack.pack_key}, version ${pack.pack_version}`}
                          checked={state.selectedKeys.includes(pack.pack_key)}
                          onChange={(event) =>
                            controller.setSelected(
                              pack.pack_key,
                              event.currentTarget.checked,
                            )
                          }
                        />
                        <span style={identityStyle}>
                          <strong>{pack.pack_key}</strong>
                          <span>@{pack.pack_version}</span>
                          <small style={mutedStyle}> · {pack.pack_kind}</small>
                        </span>
                      </label>
                      <VersionDetails pack={pack} />
                    </td>
                    <td>
                      <span className="rp-cell-label" aria-hidden="true">
                        Version state
                      </span>
                      {stateLabels[pack.pack_version_state]}
                      <small style={{ ...mutedStyle, display: "block" }}>
                        Health: {stateLabels[pack.health]}
                      </small>
                      {pack.pending_work ? (
                        <small style={{ ...mutedStyle, display: "block" }}>
                          Work pending for this pack key.
                        </small>
                      ) : null}
                      {pack.fallback_from_version !== null ? (
                        <small style={{ ...mutedStyle, display: "block" }}>
                          Base safety fallback is active. It replaced version{" "}
                          {pack.fallback_from_version}.
                        </small>
                      ) : null}
                      {pack.administratively_disabled &&
                      pack.pack_version_state !== "disabled"
                        ? " · Administratively disabled"
                        : null}
                    </td>
                    <td>
                      <span className="rp-cell-label" aria-hidden="true">
                        Verification
                      </span>
                      {pack.last_verified_at ? (
                        <>
                          Current verification:{" "}
                          <ListTimestamp value={pack.last_verified_at} />
                        </>
                      ) : (
                        "Never successfully verified"
                      )}
                      <small style={mutedStyle}>
                        {" "}
                        ·{" "}
                        {pack.verification_method ??
                          "No successful verification"}
                      </small>
                    </td>
                    <td>
                      <span className="rp-cell-label" aria-hidden="true">
                        Active
                      </span>
                      {pack.active ? "Yes" : "No"}
                    </td>
                    <td>
                      <span className="rp-cell-label" aria-hidden="true">
                        Version actions
                      </span>
                      <span style={rowStyle}>
                        {(["activate", "disable", "reverify"] as const).map(
                          (action) => (
                            <Button
                              tone="secondary"
                              key={action}
                              disabled={
                                !referencePackEligible(pack, action) ||
                                !canStart
                              }
                              onClick={(event) => {
                                run(event.currentTarget, {
                                  kind: action,
                                  target: {
                                    pack_key: pack.pack_key,
                                    pack_version: pack.pack_version,
                                  },
                                });
                              }}
                            >
                              {actionLabels[action]}
                            </Button>
                          ),
                        )}
                      </span>
                      {pack.reproducibility_pinned ? (
                        <p style={mutedStyle}>
                          In use by a snapshot, report or imported incident.
                          Removal is unavailable.
                        </p>
                      ) : null}
                      {referencePackEligible(pack, "remove") ? (
                        <RemovalForm
                          key={referencePackIdentity(pack)}
                          pack={pack}
                          enabled={canStart}
                          run={run}
                        />
                      ) : null}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p style={mutedStyle}>
            These verification details describe the catalog as it is now. A
            snapshot or report keeps the details of the pack set it was made
            with.
          </p>
          <ListAppend
            label="Load more"
            more={state.catalog.paging.has_more}
            pending={state.catalog.pending?.append === true}
            disabled={state.catalog.pending !== null || state.catalog.dirty}
            onAppend={() => void controller.loadMore()}
          />
        </>
      )}
      <span
        role="status"
        aria-live="polite"
        aria-atomic="true"
        style={visuallyHiddenStyle}
      >
        {active ? state.announcement.text : ""}
      </span>
    </section>
  );
}

function VersionDetails({ pack }: { readonly pack: ReferencePackVersion }) {
  const values = [
    ["Content profile", pack.content_profile_id],
    ["Source version", pack.source_version],
    ["Source as of", pack.source_as_of],
    ["Manifest SHA-256", pack.manifest_sha256],
    ["Payload SHA-256", pack.payload_sha256],
    ["Source profile", pack.source_profile_id],
    ["Source profile SHA-256", pack.source_profile_sha256],
    ["Trust valid until", pack.trust_valid_until],
    ["Previous active version", pack.previous_active_version],
    ["Missing reason", pack.missing_reason],
    ["Last verification failure", pack.last_failure_code],
  ];
  return (
    <details style={{ marginBlockStart: "var(--ct-spacing-sm)" }}>
      <DisclosureSummary>Version details</DisclosureSummary>
      <dl style={{ overflowWrap: "anywhere" }}>
        {values.map(([label, value]) => (
          <div key={label} style={{ marginBlockEnd: "var(--ct-spacing-xs)" }}>
            <dt>{label}</dt>
            <dd style={{ marginInlineStart: "var(--ct-spacing-sm)" }}>
              {value ?? "Not recorded"}
            </dd>
          </div>
        ))}
        <dt>Dependencies</dt>
        <dd style={{ marginInlineStart: "var(--ct-spacing-sm)" }}>
          {pack.dependencies === null ? (
            "No successful verification"
          ) : pack.dependencies.length === 0 ? (
            "None"
          ) : (
            <ul>
              {pack.dependencies.map((dependency) => (
                <li key={dependency.pack_key}>
                  {dependency.pack_key}@{dependency.pack_version}
                  <small style={{ display: "block" }}>
                    Payload SHA-256: {dependency.payload_sha256}
                  </small>
                </li>
              ))}
            </ul>
          )}
        </dd>
      </dl>
    </details>
  );
}
const actionLabels = {
  activate: "Activate",
  disable: "Disable",
  reverify: "Reverify",
};
function RemovalForm({
  pack,
  enabled,
  run,
}: {
  readonly pack: ReferencePackVersion;
  readonly enabled: boolean;
  readonly run: (
    element: HTMLElement,
    command: ReferencePackCommand,
  ) => unknown;
}) {
  const [reason, setReason] = useState("");
  return (
    <details>
      <DisclosureSummary>Remove version</DisclosureSummary>
      <p>
        Removal makes this version unavailable. Historical pins and pending
        operations can prevent removal.
      </p>
      <label>
        <FieldLabelText>
          Removal reason for {pack.pack_key}@{pack.pack_version}
        </FieldLabelText>
        <input
          value={reason}
          onChange={(event) => setReason(event.target.value)}
          disabled={!enabled}
        />
      </label>
      <Button
        tone="secondary"
        disabled={!enabled || !reason.trim()}
        onClick={(event) => {
          if (enabled && reason.trim())
            run(event.currentTarget, {
              kind: "remove",
              target: {
                pack_key: pack.pack_key,
                pack_version: pack.pack_version,
              },
              reason,
            });
        }}
      >
        Remove this version
      </Button>
    </details>
  );
}
const stateLabels = {
  staged: "Staged",
  verified_available: "Verified, available",
  disabled: "Disabled",
  failed: "Failed",
  missing: "Missing",
};
const phaseLabels = {
  checking: "Checking current state before submission.",
  submitting: "Sent. Waiting for the server…",
  replaying: "Sent again. Waiting for the server…",
  accepted: "Started. Not finished yet.",
  committed: "Done. Reload the catalog to see the result.",
  rejected: "Request rejected.",
  uncertain: "Outcome unknown. Recovery sends the same request again.",
  failed: "Operation failed.",
  canceled: "Operation canceled.",
};
const cancelLabels = {
  checking: "Checking whether cancellation is currently allowed.",
  submitting: "Cancellation sent. Waiting for the server…",
  uncertain: "Cancellation outcome unknown.",
  rejected: "Cancellation was refused.",
  acknowledged:
    "Cancellation requested. The operation may still finish, and nothing is undone yet.",
};
const jobStatusLabels = {
  queued: "Queued",
  running: "Running",
  cancel_requested: "Cancellation requested",
  succeeded: "Succeeded",
  failed: "Failed",
  canceled: "Canceled",
};
// Only commands with a declared Job kind complete through a job; the others
// settle inline (Core 01 §3.3.9.1).
const referencePackJobSuccessCodes: Partial<
  Record<ReferencePackCommand["kind"], JobResultSummaryCode>
> = {
  import: "reference_pack_imported",
  reverify: "reference_pack_reverified",
  refresh_all: "reference_packs_refreshed",
  refresh_selected: "reference_packs_refreshed",
};
function jobResultText(job: ReferencePackKnownJob) {
  if (job.snapshot.status === "failed") {
    const problem = referencePackJobProblem(job.snapshot);
    return problem.kind === "rejected"
      ? "The operation failed. Review current catalog state before starting another operation."
      : referencePackProblemText(problem);
  }
  if (job.snapshot.status === "canceled")
    return "Cancelled. Changes already made are not undone.";
  const expected = referencePackJobSuccessCodes[job.command.kind];
  if (expected === undefined || jobResultSummaryCode(job.snapshot) !== expected)
    return "The operation succeeded with a result this client cannot interpret. Reload the catalog to review current state.";
  const refs = (job.snapshot.result_summary?.resource_refs ?? []).filter(
    (ref) => ref.kind === "reference_pack_version",
  );
  if (
    job.command.kind === "refresh_all" ||
    job.command.kind === "refresh_selected"
  )
    return "Refresh finished. Reload the catalog to see every changed version.";
  if (
    refs.length !== 1 ||
    ("target" in job.command &&
      refs[0]?.id !== referencePackVersionRoute(job.command.target))
  )
    return "The operation finished, but the version it produced could not be identified. Reload the catalog to see the current state.";
  const target = refs[0] ? referencePackResultTarget(refs[0]) : null;
  return `${job.command.kind === "import" ? "Import verified a candidate; activate it separately." : "The operation succeeded for the exact version."} Version: ${target?.pack_key}@${target?.pack_version}`;
}
const panelStyle: CSSProperties = {
  containerType: "inline-size",
  boxSizing: "border-box",
  minInlineSize: 0,
  maxInlineSize: "100%",
  padding: "var(--ct-spacing-lg)",
  color: "var(--ct-colors-ink)",
  background: "var(--ct-colors-surface-1)",
  overflow: "auto",
  overflowWrap: "anywhere",
};
const rowStyle: CSSProperties = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
  minInlineSize: 0,
};
const titleStyle: CSSProperties = {
  fontSize: "var(--ct-typography-surface-title-fontSize)",
  margin: 0,
  marginInlineEnd: "auto",
};
const subtitleStyle: CSSProperties = { fontSize: "inherit", margin: 0 };
const fieldStyle: CSSProperties = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
  flex: "1 1 12em",
};
const searchFieldStyle: CSSProperties = { ...fieldStyle, flex: "2 1 16em" };
const inputStyle: CSSProperties = {
  boxSizing: "border-box",
  minInlineSize: 0,
  inlineSize: "100%",
  borderRadius: "var(--ct-component-text-input-rounded)",
  border: "var(--ct-component-text-input-border)",
  background: "var(--ct-component-text-input-backgroundColor)",
  color: "var(--ct-component-text-input-textColor)",
  padding: "var(--ct-component-text-input-padding)",
};
const sectionStyle: CSSProperties = {
  borderBlockStart: "var(--ct-border-hairline)",
  paddingBlock: "var(--ct-spacing-md)",
  marginBlockStart: "var(--ct-spacing-sm)",
  minInlineSize: 0,
};
const mutedStyle: CSSProperties = {
  color: "var(--ct-colors-ink-muted)",
  overflowWrap: "anywhere",
};
const identityStyle: CSSProperties = {
  minInlineSize: 0,
  overflowWrap: "anywhere",
  flex: "1 1 0",
};
const fileFieldStyle: CSSProperties = { flex: "2 1 16em" };
const errorStyle: CSSProperties = {
  color: "var(--ct-colors-semantic-conflict)",
  overflowWrap: "anywhere",
};
const catalogStyle: CSSProperties = {
  maxInlineSize: "100%",
  overflowX: "auto",
};
/** The versions table shares its width among its declared columns. */
const tableStyle: CSSProperties = { tableLayout: "fixed" };
const listStyle: CSSProperties = { listStyle: "none", padding: 0, margin: 0 };
const visuallyHiddenStyle: CSSProperties = {
  position: "absolute",
  inlineSize: 1,
  blockSize: 1,
  overflow: "hidden",
  clipPath: "inset(50%)",
  whiteSpace: "nowrap",
};
