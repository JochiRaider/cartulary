import { requireViewContract } from "@cartulary/view-contracts";
import { type RefCallback, useState } from "react";
import {
  Button,
  Checkbox,
  DisclosureSummary,
  FieldLabelText,
  fieldFillStyle,
  TextField,
} from "../../shared/controls/controls";
import { workbookQueryStateFromSavedViewQueryJson } from "../models/workbookQuery";
import { canMutateSavedView } from "../models/workbookSavedViews";
import { projectWorkbookQueryEntries } from "../models/workbookViewBarWorkingSet";
import {
  type SavedViewSnapshot,
  savedViewOutcome,
} from "../savedviews/savedViewOperationModel";
import type { WorkbookSavedViewController } from "../savedviews/WorkbookSavedViewController";

export const savedViewRecoveryKeys = [
  "observe",
  "open",
  "submitted_summary",
  "observed_summary",
  "recovery_name",
  "confirm_create",
  "apply_review",
  "create_review",
  "keep_review",
  "dismiss",
] as const;
export type SavedViewRecoveryKey = (typeof savedViewRecoveryKeys)[number];

export function SavedViewRecovery({
  controller,
  snapshot,
  registerItem,
}: {
  readonly controller: WorkbookSavedViewController;
  readonly snapshot: SavedViewSnapshot;
  readonly registerItem: (
    key: SavedViewRecoveryKey,
  ) => RefCallback<HTMLElement>;
}) {
  const operation = snapshot.operation;
  const attempt = operation.kind === "idle" ? null : operation.attempt;
  const [confirmedAttempt, setConfirmedAttempt] = useState<number | null>(null);
  const recovery =
    operation.kind === "conflict" ||
    operation.kind === "uncertain" ||
    operation.kind === "rejected";
  const observation = snapshot.observation;
  const canReview =
    attempt !== null && controller.canReview(attempt.id, observation);
  const observed =
    attempt?.base && (attempt.kind === "update" || attempt.kind === "delete")
      ? snapshot.observations.get(attempt.base.saved_view_id)?.resource
      : null;
  const canApply =
    observed &&
    canMutateSavedView(
      observed,
      snapshot.authority?.actorId ?? null,
      snapshot.authority?.role ?? null,
    );
  const uncertainCreate =
    operation.kind === "uncertain" &&
    (attempt?.kind === "create" || attempt?.kind === "duplicate");
  const name = attempt
    ? (snapshot.reviewName ?? attempt.definition.displayName)
    : "";
  const nameError =
    recovery &&
    operation.problem.field === "display_name" &&
    name === attempt?.definition.displayName
      ? operation.problem.message
      : null;
  const conflict = recovery ? operation.problem.conflict : null;
  const nameErrorId = `saved-view-review-name-${attempt?.id ?? "none"}`;
  const showObservation = recovery || snapshot.resourceProblem !== null;
  if (operation.kind === "idle" && !showObservation) return null;
  return (
    <section
      aria-label="Saved-view operation"
      data-problem-kind={recovery ? operation.problem.kind : undefined}
      data-public-error-code={
        recovery ? operation.problem.publicCode : undefined
      }
      data-validation-field={recovery ? operation.problem.field : undefined}
      data-validation-reason={recovery ? operation.problem.reason : undefined}
      data-conflict-base-version={conflict?.baseVersion}
      data-conflict-current-version={conflict?.currentVersion}
      style={sectionStyle}
    >
      <p role={recovery ? "alert" : "status"} style={textStyle}>
        {savedViewOutcome(operation)}
      </p>
      {attempt && operation.kind === "pending" ? (
        <p style={textStyle}>
          Sent: {attempt.definition.displayName} ({attempt.definition.scope}).
          You can keep editing while this request finishes.
        </p>
      ) : null}
      {recovery ? (
        <p style={textStyle}>
          {problemLabel(operation.problem.kind)}: {operation.problem.message}
        </p>
      ) : null}
      {snapshot.resourceProblem ? (
        <p role="status" style={textStyle}>
          {operation.kind === "confirmed" ? "Your change is saved. " : ""}The
          saved view could not be refreshed: {snapshot.resourceProblem.message}
        </p>
      ) : null}
      {showObservation ? (
        <Button
          tone="secondary"
          style={recoveryActionLayoutStyle}
          ref={registerItem("observe")}
          disabled={snapshot.refreshing || snapshot.access === "checking"}
          onClick={() => {
            if (snapshot.access !== "ready") void controller.recheckAccess();
            else void controller.refresh();
          }}
        >
          {snapshot.access !== "ready"
            ? "Check access and refresh saved view"
            : snapshot.refreshing
              ? "Refreshing saved view…"
              : "Refresh saved view for review"}
        </Button>
      ) : null}
      {operation.kind === "confirmed" && operation.resource ? (
        <Button
          tone="secondary"
          style={recoveryActionLayoutStyle}
          ref={registerItem("open")}
          onClick={controller.openConfirmed}
        >
          Open saved view
        </Button>
      ) : null}
      {recovery && attempt ? (
        <>
          <ConfigurationSummary
            summaryRef={registerItem("submitted_summary")}
            label="Configuration you sent"
            name={attempt.definition.displayName}
            scope={attempt.definition.scope}
            schema={attempt.definition.viewSchemaId}
            query={attempt.definition.queryJson}
            layout={attempt.definition.layoutJson}
          />
          {observation === null ? (
            <p style={textStyle}>
              Once the request finishes, refresh to review the current saved
              configuration.
            </p>
          ) : observed ? (
            <ConfigurationSummary
              summaryRef={registerItem("observed_summary")}
              label="Current saved configuration"
              version={observed.saved_view_version}
              name={observed.display_name}
              scope={observed.scope}
              schema={observed.view_schema_id}
              query={observed.query_json}
              layout={observed.layout_json}
            />
          ) : (
            <p style={textStyle}>
              {attempt.kind === "update" || attempt.kind === "delete"
                ? "The saved view is unavailable. This does not show whether the earlier change went through."
                : "A view with the same name or configuration does not show that this creation went through."}
            </p>
          )}
          {operation.kind === "uncertain" ? (
            <p style={textStyle}>
              The current saved view does not show whether the earlier change
              went through, even if its name or configuration matches.
            </p>
          ) : null}
          {snapshot.transportPending ? (
            <p role="status" style={textStyle}>
              The original request has not finished. No other change can be sent
              until it does.
            </p>
          ) : null}
          {attempt.kind !== "delete" ? (
            <label>
              <FieldLabelText>Name to save</FieldLabelText>
              <TextField
                ref={registerItem("recovery_name")}
                aria-label="Name to save for this saved view"
                aria-invalid={nameError ? true : undefined}
                aria-describedby={nameError ? nameErrorId : undefined}
                value={name}
                onChange={(event) =>
                  controller.setReviewName(
                    attempt.id,
                    event.currentTarget.value,
                  )
                }
                style={fieldFillStyle}
              />
            </label>
          ) : null}
          {nameError ? (
            <p id={nameErrorId} style={textStyle}>
              {nameError}
            </p>
          ) : null}
          {canApply ? (
            <Button
              tone="secondary"
              style={recoveryActionLayoutStyle}
              ref={registerItem("apply_review")}
              disabled={!controller.canApplyReview(attempt.id, observation)}
              onClick={() =>
                controller.review(
                  attempt.id,
                  observation,
                  "apply",
                  attempt.kind === "delete" || snapshot.reviewName === null
                    ? undefined
                    : (snapshot.reviewName ?? undefined),
                )
              }
            >
              {attempt.kind === "delete"
                ? "Delete the current saved view"
                : "Apply your changes to the current saved view"}
            </Button>
          ) : null}
          {attempt.kind !== "delete" ? (
            <>
              {uncertainCreate ? (
                <label style={textStyle}>
                  <Checkbox
                    ref={registerItem("confirm_create")}
                    checked={confirmedAttempt === attempt.id}
                    onChange={(event) =>
                      setConfirmedAttempt(
                        event.currentTarget.checked ? attempt.id : null,
                      )
                    }
                  />
                  I understand that creating it again may make a duplicate.
                </label>
              ) : null}
              <Button
                tone="secondary"
                style={recoveryActionLayoutStyle}
                ref={registerItem("create_review")}
                disabled={
                  !canReview ||
                  (uncertainCreate && confirmedAttempt !== attempt.id)
                }
                onClick={() =>
                  controller.review(attempt.id, observation, "create", name)
                }
              >
                {uncertainCreate
                  ? "Create it again"
                  : "Save the configuration you sent as a new view"}
              </Button>
            </>
          ) : null}
          <Button
            tone="secondary"
            style={recoveryActionLayoutStyle}
            ref={registerItem("keep_review")}
            disabled={!canReview}
            onClick={() => controller.review(attempt.id, observation, "keep")}
          >
            End recovery without another change
          </Button>
        </>
      ) : null}
      {operation.kind === "confirmed" || operation.kind === "reviewed" ? (
        <Button
          tone="secondary"
          style={recoveryActionLayoutStyle}
          ref={registerItem("dismiss")}
          disabled={snapshot.transportPending}
          onClick={controller.dismiss}
        >
          Dismiss confirmation
        </Button>
      ) : null}
    </section>
  );
}

function ConfigurationSummary({
  summaryRef,
  label,
  version,
  name,
  scope,
  schema,
  query,
  layout,
}: {
  summaryRef: RefCallback<HTMLElement>;
  label: string;
  version?: number;
  name: string;
  scope: string;
  schema: string;
  query: unknown;
  layout: unknown;
}) {
  const contract = requireViewContract(schema);
  const entries = projectWorkbookQueryEntries(
    contract,
    workbookQueryStateFromSavedViewQueryJson(contract, query),
  );
  const columns = layout as {
    column_order: string[];
    hidden_field_keys: string[];
    column_widths: { field_key: string; width_px: number }[];
  };
  return (
    <details data-saved-view-version={version}>
      <DisclosureSummary ref={summaryRef}>{label}</DisclosureSummary>
      <dl style={textStyle}>
        <dt>Name</dt>
        <dd>{name}</dd>
        <dt>Scope</dt>
        <dd>{scope}</dd>
        <dt>Query</dt>
        <dd>
          {entries.length
            ? entries.map((entry) => entry.accessibleName).join("; ")
            : "Default sort; no filters or grouping"}
        </dd>
        <dt>Columns in order</dt>
        <dd>
          {columns.column_order
            .map(
              (key) =>
                `${contract.fieldMap[key]?.label ?? key}${columns.hidden_field_keys.includes(key) ? " (hidden)" : ""}${columns.column_widths.find((w) => w.field_key === key) === undefined ? "" : ` (${columns.column_widths.find((w) => w.field_key === key)?.width_px} px)`}`,
            )
            .join(", ")}
        </dd>
      </dl>
    </details>
  );
}
const textStyle = {
  color: "var(--ct-colors-ink-muted)",
  fontSize: "0.82rem",
  margin: 0,
  overflowWrap: "anywhere" as const,
};
const sectionStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  borderBlockStart: "var(--ct-border-hairline)",
  paddingBlockStart: "var(--ct-spacing-sm)",
};
// The panel stacks its commands at full width; their labels start together.
const recoveryActionLayoutStyle = {
  justifyContent: "flex-start",
  textAlign: "start" as const,
};

function problemLabel(
  kind: import("../ports/WorkbookSavedViewPort").SavedViewProblem["kind"],
) {
  return {
    validation: "Validation",
    conflict: "Version conflict",
    authentication_required: "Sign-in required",
    authorization_denied: "Permission denied",
    unavailable_target: "Saved view unavailable",
    transport: "Connection interrupted",
    invalid_contract: "Invalid server response",
    terminal: "Outcome unknown",
  }[kind];
}
