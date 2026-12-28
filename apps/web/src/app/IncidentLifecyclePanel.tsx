import { incidentAdministrationTestId } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type ReactNode,
  type RefObject,
  useId,
  useLayoutEffect,
  useRef,
  useSyncExternalStore,
} from "react";
import { Button, FieldLabelText } from "../shared/controls/controls";
import type { IncidentResource } from "../shared/incidentResource";
import { stillUnknownText } from "../shared/publicError";
import { useWorkflowAttachment } from "../shared/useWorkflowAttachment";
import type {
  WorkbookDensityMode,
  WorkbookIncidentControlsRendererProps,
} from "../shared/workbookShellContracts";
import type { AttachWorkflow } from "../shared/workflowAttachment";
import { AccountDialog } from "./AccountDialog";
import { IncidentAdminPanel } from "./IncidentAdminPanel";
import type { IncidentLifecycleController } from "./incidentLifecycleController";
import { lifecycleProblemMessage } from "./incidentLifecycleModel";

export function IncidentLifecycleFeature({
  controller,
  attachSurface,
  acceptedIncident,
  onIncidentObserved,
  preferenceControls,
  ...surface
}: WorkbookIncidentControlsRendererProps & {
  controller: IncidentLifecycleController;
  preferenceControls?: ReactNode;
  attachSurface: AttachWorkflow<WorkbookIncidentControlsRendererProps>;
  acceptedIncident: IncidentResource | null;
  onIncidentObserved: (resource: IncidentResource) => void;
}) {
  useWorkflowAttachment(attachSurface, surface, true);
  return (
    <IncidentAdminPanel
      {...surface}
      acceptedIncident={acceptedIncident}
      preferenceControls={preferenceControls}
      onIncidentObserved={onIncidentObserved}
      lifecycleControls={
        <IncidentLifecyclePanel
          controller={controller}
          density={surface.density}
        />
      }
    />
  );
}
const stack: CSSProperties = {
  display: "grid",
  gap: "var(--ct-spacing-md)",
  minWidth: 0,
};
const actions: CSSProperties = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
  alignItems: "center",
  minWidth: 0,
};
const text: CSSProperties = {
  margin: 0,
  overflowWrap: "anywhere",
  whiteSpace: "pre-wrap",
};
const muted: CSSProperties = { ...text, color: "var(--ct-colors-ink-muted)" };
const card: CSSProperties = {
  ...stack,
  padding: "var(--ct-spacing-md)",
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-sm)",
  background: "var(--ct-colors-surface-1)",
};
const css = `
[data-incident-lifecycle] :is(button,textarea):focus-visible { outline: var(--ct-border-focus); outline-offset: var(--ct-spacing-xs); }
[data-incident-lifecycle] textarea { font: inherit; max-inline-size: 100%; }
`;
export function IncidentLifecyclePanel({
  controller,
  density = "default",
}: {
  controller: IncidentLifecycleController;
  density?: WorkbookDensityMode | undefined;
}) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const prefix = useId();
  const heading = useRef<HTMLHeadingElement>(null);
  const refresh = useRef<HTMLButtonElement>(null);
  const lastFocus = useRef<HTMLElement | null>(null);
  useLayoutEffect(() => {
    if (
      state.active &&
      document.visibilityState !== "hidden" &&
      document.activeElement === document.body &&
      lastFocus.current &&
      !lastFocus.current.isConnected
    )
      refresh.current?.focus();
  });
  const { draft, resource, operation, review } = state;
  const pending = operation.kind === "pending";
  const admin = state.authority?.role === "admin";
  const hasAttempt = "attempt" in operation;
  const actionLabel = hasAttempt
    ? operation.attempt.action === "close"
      ? "Close incident"
      : "Reopen incident"
    : "Action";
  const problem = "problem" in operation ? operation.problem : undefined;
  const reviewResource =
    review?.resource ?? (pending ? operation.attempt.resource : null);
  const reviewedAction =
    review?.action ?? (pending ? operation.attempt.action : null);
  const status = pending
    ? operation.stage === "authorization"
      ? "Checking current administrator access…"
      : `${actionLabel} sent. Waiting for the server…`
    : operation.kind === "confirmed"
      ? `${actionLabel}: done.`
      : operation.kind === "uncertain"
        ? `${actionLabel}: outcome unknown. The incident's current state does not show whether it went through.`
        : operation.kind === "rejected"
          ? lifecycleProblemMessage(operation.problem)
          : "";
  const blocked = !admin
    ? "Only current incident admins can close, reopen or send an action again. Other current members can still read."
    : pending
      ? "One lifecycle action is already being checked or sent."
      : state.transportPending
        ? "The original request has not finished. A timeout does not show that the server stopped it; another close or reopen stays unavailable until it finishes."
        : operation.kind === "uncertain" ||
            problem?.code === "client_txn_conflict"
          ? "Resolve or explicitly forget this recovery before reviewing a new action."
          : state.access !== "ready"
            ? "Current administrator access must be checked before acting."
            : state.read !== "ready"
              ? "Refresh current incident state before reviewing a new action."
              : draft.reason === ""
                ? "A reason is required before confirmation."
                : "";
  return (
    <section
      data-incident-lifecycle=""
      data-density={density}
      aria-labelledby={`${prefix}-heading`}
      onFocusCapture={(event) => {
        lastFocus.current = event.target as HTMLElement;
      }}
      style={{
        ...card,
        fontSize: `var(--ct-density-${density}-fontSize)`,
      }}
    >
      <style>{css}</style>
      <h3 ref={heading} id={`${prefix}-heading`} tabIndex={-1} style={text}>
        Incident lifecycle
      </h3>
      <p style={muted}>
        Close makes incident source data read-only. Current members keep
        authorized reads, membership administration, saved views and workbook
        preferences under their ordinary permissions.
      </p>
      <p style={muted}>
        Closing does not save or discard unsaved work. Reopening allows
        authorized edits again; a rejected draft that was kept is sent only when
        you act on it.
      </p>
      <p data-incident-version={resource?.incident_version} style={text}>
        {resource ? (
          <>
            <span data-generated-metadata="lifecycle-current-key">
              {resource.incident_key}
            </span>
            {` — ${resource.title}\nCurrent state: ${resource.status === "closed" ? "Closed, read-only" : "Active"}`}
          </>
        ) : (
          "Loading incident identity…"
        )}
      </p>
      <p
        role="status"
        aria-live={state.active ? "polite" : "off"}
        style={muted}
      >
        {state.access === "unavailable"
          ? "Current access could not be checked. Your unsaved work is kept."
          : state.read === "failed"
            ? "Current incident state could not be refreshed. What is shown may be out of date."
            : state.read === "loading"
              ? "Loading lifecycle controls…"
              : state.read === "refreshing"
                ? "Refreshing current incident…"
                : ""}
      </p>
      <label htmlFor={`${prefix}-reason`} style={stack}>
        <FieldLabelText>Reason</FieldLabelText>
        <textarea
          id={`${prefix}-reason`}
          data-testid={incidentAdministrationTestId("lifecycle-reason")}
          rows={4}
          value={draft.reason}
          readOnly={!admin}
          // A member who cannot act reads the field; the panel's sentence on
          // who can act describes it, as it describes the commands.
          aria-describedby={`${admin ? "" : `${prefix}-disabled `}${prefix}-reason-help${state.fieldError ? ` ${prefix}-reason-error` : ""}`}
          aria-invalid={state.fieldError !== null}
          style={{
            boxSizing: "border-box",
            width: "100%",
            minWidth: 0,
            resize: "vertical",
            padding: "var(--ct-component-text-input-padding)",
            border: "var(--ct-component-text-input-border)",
            borderRadius: "var(--ct-component-text-input-rounded)",
            background: "var(--ct-component-text-input-backgroundColor)",
            color: "var(--ct-component-text-input-textColor)",
          }}
          onChange={(event) => controller.changeReason(event.target.value)}
        />
      </label>
      <p id={`${prefix}-reason-help`} style={muted}>
        A reason is required. Up to 4096 characters after text normalization;
        Enter adds a new line.
      </p>
      {state.fieldError ? (
        <p
          id={`${prefix}-reason-error`}
          role="alert"
          aria-live={state.active ? "assertive" : "off"}
          style={text}
        >
          {state.fieldError.message}
        </p>
      ) : null}
      <div style={actions}>
        <Button
          tone="secondary"
          data-testid={incidentAdministrationTestId("close-button")}
          disabled={!controller.canPropose("close")}
          aria-describedby={`${prefix}-disabled`}
          onClick={() => controller.propose("close")}
        >
          Close incident
        </Button>
        <Button
          tone="secondary"
          data-testid={incidentAdministrationTestId("reopen-button")}
          disabled={!controller.canPropose("reopen")}
          aria-describedby={`${prefix}-disabled`}
          onClick={() => controller.propose("reopen")}
        >
          Reopen incident
        </Button>
        <Button
          tone="secondary"
          disabled={draft.reason === ""}
          onClick={() => {
            controller.discardReason();
          }}
        >
          Discard reason
        </Button>
      </div>
      <p id={`${prefix}-disabled`} style={muted}>
        {blocked ||
          (resource?.status === "active"
            ? "Close is available for this active incident; Reopen requires a closed incident."
            : "Reopen is available for this closed incident; Close requires an active incident.")}
      </p>
      {reviewResource ? (
        <section
          style={card}
          aria-label="Lifecycle action review"
          aria-busy={pending}
          data-incident-id={reviewResource.incident_id}
        >
          <h4 style={text}>
            {reviewedAction === "close"
              ? "Review Close incident"
              : "Review Reopen incident"}
          </h4>
          <p
            data-incident-version={reviewResource.incident_version}
            style={text}
          >
            <span data-generated-metadata="lifecycle-review-key">
              {reviewResource.incident_key}
            </span>{" "}
            — {reviewResource.title}
            {"\n"}Reviewed while{" "}
            {reviewResource.status === "closed"
              ? "Closed, read-only"
              : "Active"}
            .
          </p>
          <p style={muted}>
            {reviewedAction === "close"
              ? "Source-state writes will become unavailable. The incident remains visible to its current members."
              : "New authorized source-state writes will become available. Rejected drafts will not resume automatically."}
          </p>
          {pending ? (
            <p style={text}>
              Reason as sent: {operation.attempt.payload.reason}
            </p>
          ) : null}
          <div style={actions}>
            <Button
              tone="primary"
              data-testid={incidentAdministrationTestId("lifecycle-confirm")}
              disabled={!controller.canConfirm()}
              aria-describedby={`${prefix}-disabled`}
              onClick={controller.confirm}
            >
              {reviewedAction === "close"
                ? "Confirm Close incident"
                : "Confirm Reopen incident"}
            </Button>
            {!pending ? (
              <Button tone="secondary" onClick={controller.cancelReview}>
                Cancel review
              </Button>
            ) : null}
          </div>
        </section>
      ) : draft.action && !pending && operation.kind !== "uncertain" ? (
        <Button
          tone="secondary"
          disabled={!controller.canPropose(draft.action)}
          onClick={controller.review}
        >
          Review current incident
        </Button>
      ) : null}
      <p
        data-testid={incidentAdministrationTestId("lifecycle-outcome")}
        role={
          operation.kind === "rejected" && !state.fieldError
            ? "alert"
            : "status"
        }
        aria-live={
          state.active
            ? operation.kind === "rejected" && !state.fieldError
              ? "assertive"
              : "polite"
            : "off"
        }
        style={text}
      >
        {status}
      </p>
      {operation.kind === "confirmed" &&
      (state.read === "failed" || state.access === "unavailable") ? (
        <p style={text}>
          The action is done, but the incident's current state could not be
          refreshed. Choose Refresh current incident; do not repeat the action.
        </p>
      ) : null}
      {operation.kind === "uncertain" ? (
        <>
          {problem ? (
            <p style={muted}>
              {problem.code === "service_unavailable"
                ? stillUnknownText()
                : `${lifecycleProblemMessage(problem)} The outcome of the earlier action is still unknown.`}
            </p>
          ) : null}
          <p style={muted}>
            Send again sends the original action with the reason as sent, even
            if the incident has changed since. It does not send a reason you
            typed later.
          </p>
          <Button
            tone="primary"
            data-testid={incidentAdministrationTestId("lifecycle-replay")}
            disabled={!controller.canReplay()}
            aria-describedby={`${prefix}-disabled`}
            onClick={controller.replay}
          >
            Send again
          </Button>
        </>
      ) : null}
      {operation.kind === "uncertain" ||
      problem?.code === "client_txn_conflict" ? (
        <div style={stack}>
          <p style={muted}>
            Forgetting recovery removes only this local record. It cannot cancel
            or undo a server operation.
          </p>
          <Button
            tone="secondary"
            disabled={!controller.canForget()}
            onClick={controller.forgetRecovery}
          >
            Forget recovery
          </Button>
        </div>
      ) : null}
      <p style={muted}>{state.notice}</p>
      <Button
        tone="secondary"
        ref={refresh}
        disabled={pending}
        onClick={controller.refresh}
      >
        Refresh current incident
      </Button>
    </section>
  );
}

export function IncidentLifecycleDepartureDialog({
  controller,
  fallbackFocusRef,
}: {
  controller: IncidentLifecycleController;
  fallbackFocusRef?: RefObject<HTMLElement | null> | undefined;
}) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  if (!state.departure) return null;
  return (
    <AccountDialog
      labelledBy="lifecycle-departure-title"
      describedBy="lifecycle-departure-description"
      fallbackFocusRef={fallbackFocusRef}
      onClose={() => controller.resolveDeparture("stay")}
      style={card}
    >
      {(dismiss) => (
        <>
          <h2 id="lifecycle-departure-title" style={text}>
            Leave lifecycle work?
          </h2>
          <p id="lifecycle-departure-description" style={text}>
            Leaving discards your reason and this incident's recovery record. It
            does not cancel the action, and it does not show whether an action
            with an unknown outcome went through.
          </p>
          <div style={actions}>
            <Button tone="secondary" onClick={dismiss}>
              Stay
            </Button>
            <Button
              tone="secondary"
              onClick={() => controller.resolveDeparture("discard")}
            >
              Leave and forget recovery
            </Button>
          </div>
        </>
      )}
    </AccountDialog>
  );
}
