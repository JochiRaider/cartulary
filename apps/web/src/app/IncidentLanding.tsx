import {
  incidentLandingTestId,
  landingIncidentCardTestId,
  landingIncidentOpenButtonTestId,
  publicErrorCodeTestId,
  publicErrorSummaryTestIds,
} from "@cartulary/ui-contracts";
import { useRef } from "react";
import { publicErrorView } from "../services/browserApi";
import {
  Button,
  FieldLabelText,
  fieldFillStyle,
  Select,
  TextField,
} from "../shared/controls/controls";
import { Icon } from "../shared/controls/icons";
import { dataTableClassName } from "../shared/dataTable";
import { ListAppend } from "../shared/ListAppend";
import { ListTimestamp } from "../shared/listTimestamp";
import { IncidentCreationForm } from "./IncidentCreationForm";
import {
  directoryCanLoadMore,
  directoryIsLoading,
  incidentDirectoryStatusText,
} from "./incidentDirectoryModel";
import {
  MutedUnset,
  PublicErrorSummary,
  StatusBadge,
} from "./LandingAdminDisplay";
import {
  directoryPrimaryCellLayoutStyle,
  directoryTableLayoutStyle,
  emptyStateStyle,
  errorTextStyle,
  fieldStackStyle,
  headerActionRowStyle,
  incidentDirectoryStyle,
  incidentWorkspaceStyle,
  inlineStatusStyle,
  monoMutedStyle,
  searchInputIconStyle,
  searchInputShellStyle,
  searchInputStyle,
  sectionEyebrowStyle,
  sectionTitleStyle,
  statusTextStyle,
  strongTextStyle,
  surfaceHeaderStyle,
  surfacePanelStyle,
  tableEndCellLayoutStyle,
  tableShellStyle,
  titleOpenLayoutStyle,
  toolbarGridStyle,
  visuallyHiddenStyle,
} from "./landingAdminStyles";
import type {
  IncidentLandingProps,
  IncidentStatusFilter,
} from "./landingAdminTypes";

export function IncidentLanding({
  creation,
  directory: { controller, state },
  onOpenIncident,
  notice,
}: IncidentLandingProps) {
  const createTriggerRef = useRef<HTMLButtonElement>(null);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const incidents = state.incidents;
  const incidentSearch = state.query.search;
  const incidentStatusFilter = state.query.statusFilter;
  const isRefreshing =
    directoryIsLoading(state) || state.phase === "debouncing";
  const hasMoreIncidents = state.paging?.has_more ?? false;
  const error = state.failure?.error ?? null;
  const statusText = notice ?? incidentDirectoryStatusText(state);
  const previousResults =
    incidents.length > 0 &&
    (state.phase === "refreshing" ||
      state.phase === "debouncing" ||
      (state.phase === "failed" && state.failure?.scope === "replace"));
  const hasIncidents = incidents.length > 0;
  const emptyResult = state.phase === "ready" && !hasIncidents;
  const emptyResultShown = emptyResult && notice == null;

  return (
    <section
      data-bootstrap-state="authenticated"
      data-directory-state={state.phase}
      data-testid={incidentLandingTestId("shell")}
      style={surfacePanelStyle}
    >
      <header style={surfaceHeaderStyle}>
        <div>
          <p style={sectionEyebrowStyle}>Incidents</p>
          <h2 ref={headingRef} tabIndex={-1} style={sectionTitleStyle}>
            Visible incidents
          </h2>
        </div>
        <div style={headerActionRowStyle}>
          <Button
            tone="secondary"
            data-testid={incidentLandingTestId("refresh")}
            onClick={() => {
              controller.refresh();
            }}
          >
            <Icon id="refresh" size={15} />
            Refresh
          </Button>
          {!creation.state.open ? (
            <Button
              tone="primary"
              ref={createTriggerRef}
              data-testid={incidentLandingTestId("create-open-button")}
              onClick={() => {
                creation.controller.open();
              }}
            >
              {creation.state.operation.kind === "editing"
                ? "New incident"
                : "Resume incident creation"}
            </Button>
          ) : null}
        </div>
      </header>

      <IncidentCreationForm
        creation={creation}
        triggerRef={createTriggerRef}
        headingRef={headingRef}
      />

      <div style={incidentWorkspaceStyle}>
        <section aria-busy={isRefreshing} style={incidentDirectoryStyle}>
          <div style={toolbarGridStyle}>
            <label htmlFor="incident-filter" style={fieldStackStyle}>
              <FieldLabelText>Search visible incidents</FieldLabelText>
              <span style={searchInputShellStyle}>
                <span aria-hidden="true" style={searchInputIconStyle}>
                  <Icon id="search" />
                </span>
                <TextField
                  id="incident-filter"
                  data-testid={incidentLandingTestId("search")}
                  style={searchInputStyle}
                  value={incidentSearch}
                  onChange={(event) => {
                    controller.changeSearch(event.target.value);
                  }}
                  onKeyDown={(event) => {
                    if (event.key === "Enter") {
                      event.preventDefault();
                      controller.submit();
                    }
                  }}
                  placeholder="Key, title, severity, TLP, phase, external case"
                />
              </span>
            </label>
            <label htmlFor="incident-status-filter" style={fieldStackStyle}>
              <FieldLabelText>Status</FieldLabelText>
              <Select
                id="incident-status-filter"
                data-testid={incidentLandingTestId("status-filter")}
                style={fieldFillStyle}
                value={incidentStatusFilter}
                onChange={(event) => {
                  controller.changeStatus(
                    event.target.value as IncidentStatusFilter,
                  );
                }}
              >
                <option value="all">All</option>
                <option value="active">Active</option>
                <option value="closed">Closed</option>
              </Select>
            </label>
          </div>

          {isRefreshing ? (
            <p
              aria-live="polite"
              data-testid={incidentLandingTestId("loading")}
              role="status"
              style={inlineStatusStyle}
            >
              Searching visible incidents…
            </p>
          ) : null}

          {previousResults ? (
            <p role="status" style={inlineStatusStyle}>
              Showing previous results while the current query is unresolved.
            </p>
          ) : null}
          {state.failure !== null ? (
            <Button tone="secondary" onClick={() => controller.retry()}>
              {state.failure.restart
                ? "Refresh first page"
                : "Retry loading incidents"}
            </Button>
          ) : null}

          {emptyResult ? (
            <p
              data-testid={incidentLandingTestId("empty-state")}
              style={emptyStateStyle}
            >
              {incidentDirectoryStatusText(state)}
            </p>
          ) : null}

          {hasIncidents ? (
            <div
              data-testid={incidentLandingTestId("incident-list")}
              style={tableShellStyle}
            >
              <table
                className={dataTableClassName}
                style={directoryTableLayoutStyle}
              >
                <thead>
                  <tr>
                    <th>Incident</th>
                    <th>Status</th>
                    <th>Phase</th>
                    <th>Severity</th>
                    <th>TLP</th>
                    <th>External case</th>
                    <th>Updated</th>
                    <th style={tableEndCellLayoutStyle}>Action</th>
                  </tr>
                </thead>
                <tbody>
                  {incidents.map((incident) => (
                    <tr
                      key={incident.incident_id}
                      data-testid={landingIncidentCardTestId(
                        incident.incident_id,
                      )}
                      data-incident-version={incident.incident_version}
                    >
                      <td style={directoryPrimaryCellLayoutStyle}>
                        <p
                          data-generated-metadata="directory-incident-key"
                          style={monoMutedStyle}
                        >
                          {incident.incident_key}
                        </p>
                        <Button
                          tone="ghost"
                          style={titleOpenLayoutStyle}
                          onClick={() => {
                            onOpenIncident(incident.incident_id);
                          }}
                        >
                          <span style={strongTextStyle}>{incident.title}</span>
                        </Button>
                      </td>
                      <td>
                        <StatusBadge value={incident.status} />
                      </td>
                      <td>
                        <MutedUnset value={incident.current_phase} />
                      </td>
                      <td>
                        <MutedUnset value={incident.severity} />
                      </td>
                      <td>
                        <MutedUnset value={incident.tlp} />
                      </td>
                      <td>
                        <MutedUnset
                          value={incident.primary_external_case_ref}
                        />
                      </td>
                      <td>
                        <ListTimestamp
                          data-generated-metadata="directory-updated-at"
                          value={incident.updated_at}
                        />
                      </td>
                      <td style={tableEndCellLayoutStyle}>
                        <Button
                          tone="quiet"
                          data-testid={landingIncidentOpenButtonTestId(
                            incident.incident_id,
                          )}
                          onClick={() => {
                            onOpenIncident(incident.incident_id);
                          }}
                        >
                          Open
                          <Icon id="go" size={15} />
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : null}

          <ListAppend
            label="Load more incidents"
            more={hasMoreIncidents}
            pending={state.phase === "paging"}
            disabled={!directoryCanLoadMore(state)}
            onAppend={() => {
              controller.loadMore();
            }}
          />
        </section>
      </div>

      <p
        aria-live="polite"
        data-testid={incidentLandingTestId("status")}
        role="status"
        // An empty result is drawn in the list's place. The region still
        // holds it, so it is announced, and is not drawn a second time.
        style={emptyResultShown ? visuallyHiddenStyle : statusTextStyle}
      >
        {statusText}
      </p>
      <p
        aria-live="assertive"
        data-testid={publicErrorCodeTestId("landing")}
        role={error === null ? undefined : "alert"}
        style={errorTextStyle}
      >
        {publicErrorView(error)?.code ?? ""}
      </p>
      <PublicErrorSummary
        error={error}
        testIds={publicErrorSummaryTestIds("landing")}
      />
    </section>
  );
}
