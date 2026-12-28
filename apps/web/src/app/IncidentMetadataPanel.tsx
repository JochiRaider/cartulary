import {
  incidentAdministrationTestId,
  incidentControlsActionMessageTestId,
  incidentControlsSurfaceTestId,
} from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type RefObject,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import { flushSync } from "react-dom";
import {
  Button,
  DisclosureSummary,
  FieldLabel,
} from "../shared/controls/controls";
import { notAppliedText } from "../shared/publicError";
import { useWorkflowAttachment } from "../shared/useWorkflowAttachment";
import type {
  WorkbookDensityMode,
  WorkbookIncidentControlsRendererProps,
} from "../shared/workbookShellContracts";
import type { AttachWorkflow } from "../shared/workflowAttachment";
import { AccountDialog } from "./AccountDialog";
import type { IncidentMetadataController } from "./incidentMetadataController";
import {
  changedMetadataFields,
  metadataDirty,
  metadataEditRole,
  metadataFields,
  metadataLabels,
  metadataTLPs,
} from "./incidentMetadataModel";

export function IncidentMetadataFeature({
  controller,
  attachSurface,
  ...surface
}: WorkbookIncidentControlsRendererProps & {
  controller: IncidentMetadataController;
  attachSurface: AttachWorkflow<WorkbookIncidentControlsRendererProps>;
}) {
  useWorkflowAttachment(attachSurface, surface, true);
  return (
    <IncidentMetadataPanel controller={controller} density={surface.density} />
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
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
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
  background: "var(--ct-colors-surface-2)",
};
const input: CSSProperties = {
  padding: "var(--ct-component-text-input-padding)",
  border: "var(--ct-component-text-input-border)",
  borderRadius: "var(--ct-component-text-input-rounded)",
  background: "var(--ct-component-text-input-backgroundColor)",
  color: "var(--ct-component-text-input-textColor)",
};
const css = `
[data-incident-metadata] :is(input,select,textarea,button):focus-visible { outline: var(--ct-border-focus); outline-offset: var(--ct-spacing-xs); }
[data-incident-metadata] :is(input,select,textarea) { font: inherit; max-inline-size: 100%; }
[data-incident-metadata] :is(input,select,textarea) { box-sizing: border-box; min-inline-size: 0; inline-size: 100%; }
[data-incident-metadata] [data-metadata-field] { padding: var(--metadata-cell-padding); }
`;
export function IncidentMetadataPanel({
  controller,
  density = "default",
}: {
  controller: IncidentMetadataController;
  density?: WorkbookDensityMode | undefined;
}) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const saveFocus = useRef<HTMLButtonElement>(null);
  const refreshFocus = useRef<HTMLButtonElement>(null);
  const lastFocusedControl = useRef<HTMLElement | null>(null);
  useLayoutEffect(() => {
    if (
      document.activeElement === document.body &&
      lastFocusedControl.current &&
      !lastFocusedControl.current.isConnected
    )
      refreshFocus.current?.focus();
  });
  const { draft, resource, operation } = state;
  const busy = state.read === "loading" || state.read === "refreshing";
  const [delayed, setDelayed] = useState(false);
  useEffect(() => {
    setDelayed(false);
    if (state.read !== "loading") return;
    const generation = state.readGeneration;
    const timer = setTimeout(() => {
      if (controller.getSnapshot().readGeneration === generation)
        setDelayed(true);
    }, 2_000);
    return () => clearTimeout(timer);
  }, [controller, state.read, state.readGeneration]);
  const visible = state.authority !== null && state.access === "ready";
  const editable =
    visible &&
    metadataEditRole(state.authority?.role) &&
    resource?.status === "active";
  const needsReview =
    draft?.reviewRequired ||
    operation.kind === "conflicted" ||
    operation.kind === "uncertain";
  const status =
    state.access === "unavailable"
      ? "Current incident access could not be checked. Your unsaved work is kept."
      : state.read === "failed"
        ? resource && visible
          ? "Metadata refresh failed. What is shown may be out of date."
          : "Incident metadata unavailable."
        : state.read === "loading"
          ? delayed
            ? "Still loading this surface"
            : "Loading promoted fields…"
          : state.read === "refreshing"
            ? "Refreshing promoted fields…"
            : !visible
              ? "Checking current incident access…"
              : "";
  const operationText =
    operation.kind === "pending"
      ? operation.stage === "authorization"
        ? "Checking access before saving…"
        : "Saving promoted incident fields…"
      : operation.kind === "confirmed"
        ? "Saved promoted incident fields."
        : operation.kind === "conflicted"
          ? "The incident changed. Your draft is kept as you left it; review the current values before saving again."
          : operation.kind === "uncertain"
            ? "The outcome of the save is unknown. The incident's current values do not show whether it went through."
            : operation.kind === "rejected"
              ? operation.problem.code === "incident_closed"
                ? "The save was rejected because the incident is closed."
                : operation.problem.code === "authorization_denied" ||
                    operation.problem.code === "csrf_verification_failed"
                  ? "The save was rejected. Current incident access must be checked."
                  : operation.problem.code === "service_unavailable"
                    ? notAppliedText()
                    : "The submitted changes were rejected. Review the affected input before saving again."
              : state.reviewNotice ||
                (metadataDirty(draft) ? "Unsaved changes." : "");
  const assertion =
    operation.kind === "conflicted" ||
    operation.kind === "rejected" ||
    state.read === "failed";
  const readOnlyReason =
    resource?.status === "closed"
      ? "This incident is closed. Promoted fields are read-only; current members can still read them."
      : "Promoted fields are read-only. A current reviewer or admin role is required to edit this incident.";
  return (
    <section
      aria-label="Promoted incident fields"
      onFocusCapture={(event) => {
        if (event.target instanceof HTMLElement)
          lastFocusedControl.current = event.target;
      }}
      data-incident-metadata=""
      data-metadata-operation={operation.kind}
      data-testid={incidentControlsSurfaceTestId()}
      data-incident-controls-section="incident-fields"
      data-incident-controls-load-state={
        state.read === "failed" ? "unavailable" : busy ? "loading" : "synced"
      }
      style={{
        ...stack,
        fontSize: `var(--ct-density-${density}-fontSize)`,
        lineHeight: `var(--ct-density-${density}-lineHeight)`,
        ...{
          "--metadata-cell-padding": `var(--ct-density-${density}-cellPadding)`,
        },
      }}
    >
      <style>{css}</style>
      <header style={actions}>
        <h3 style={text}>Promoted fields</h3>
        <Button
          tone="secondary"
          ref={refreshFocus}
          disabled={operation.kind === "pending" || !state.authority}
          pending={busy}
          onClick={() => {
            controller.refresh();
          }}
        >
          Refresh
        </Button>
      </header>
      <div
        role={assertion ? "alert" : "status"}
        aria-live={assertion ? "assertive" : "polite"}
        aria-atomic="true"
      >
        {status ? <p style={muted}>{status}</p> : null}
        <p data-testid={incidentControlsActionMessageTestId()} style={text}>
          {operationText}
        </p>
        {operation.kind !== "idle" && metadataDirty(draft) ? (
          <p style={muted}>Unsaved local changes remain.</p>
        ) : null}
      </div>
      {state.read === "failed" ? (
        <Button tone="secondary" onClick={controller.refresh}>
          Check access and refresh
        </Button>
      ) : null}
      {state.transportPending &&
      operation.kind !== "pending" &&
      operation.kind !== "uncertain" ? (
        <p style={muted}>
          An earlier request has not finished. Saving becomes available when it
          does.
        </p>
      ) : null}
      {visible && resource && draft ? (
        <>
          <p data-incident-version={resource.incident_version} style={muted}>
            Only the fields you change are saved.
          </p>
          {!editable ? (
            <p
              data-testid={incidentAdministrationTestId("patch-readonly-note")}
              style={muted}
            >
              {readOnlyReason}
            </p>
          ) : null}
          {editable ? (
            <form
              style={stack}
              onSubmit={(event) => {
                event.preventDefault();
                controller.save();
              }}
            >
              {metadataFields.map((field) => {
                const error = state.fieldErrors[field];
                const errorId = `metadata-${field}-error`;
                const hintId = `metadata-${field}-hint`;
                const attributes = {
                  id: `metadata-${field}`,
                  "aria-invalid": error ? true : undefined,
                  "aria-describedby": `${hintId}${error ? ` ${errorId}` : ""}`,
                  style: input,
                  value: draft.values[field],
                };
                return (
                  <div
                    key={field}
                    data-metadata-field=""
                    style={{ ...stack, gap: "var(--ct-spacing-xs)" }}
                  >
                    <FieldLabel htmlFor={attributes.id}>
                      {metadataLabels[field]}
                    </FieldLabel>
                    {field === "description" ? (
                      <textarea
                        {...attributes}
                        rows={4}
                        onChange={(event) =>
                          controller.change(field, event.target.value)
                        }
                      />
                    ) : field === "tlp" ? (
                      <select
                        {...attributes}
                        onChange={(event) =>
                          controller.change(field, event.target.value)
                        }
                      >
                        <option value="">Unset</option>
                        {metadataTLPs.map((token) => (
                          <option key={token} value={token}>
                            {token}
                          </option>
                        ))}
                      </select>
                    ) : (
                      <input
                        {...attributes}
                        onChange={(event) =>
                          controller.change(field, event.target.value)
                        }
                      />
                    )}
                    <p id={hintId} style={muted}>
                      {field === "description"
                        ? "Multiline text, up to 16,384 characters after normalization. Empty clears the description."
                        : field === "tlp"
                          ? "Select a canonical TLP value. Unset clears TLP."
                          : "Text, up to 128 characters after normalization. Empty clears this field."}
                    </p>
                    {error ? (
                      <p
                        id={errorId}
                        style={{
                          ...text,
                          color: "var(--ct-colors-semantic-conflict)",
                        }}
                      >
                        {error.message}
                      </p>
                    ) : null}
                  </div>
                );
              })}
              <div style={actions}>
                <Button
                  tone="primary"
                  type="submit"
                  ref={saveFocus}
                  data-testid={incidentAdministrationTestId("patch-button")}
                  disabled={!controller.canSave()}
                >
                  Save promoted fields
                </Button>
                <Button
                  tone="secondary"
                  disabled={!metadataDirty(draft)}
                  onClick={() => {
                    controller.discard();
                  }}
                >
                  Discard changes
                </Button>
              </div>
            </form>
          ) : (
            <dl style={stack}>
              {metadataFields.map((field) => (
                <div key={field} data-metadata-field="">
                  <dt>{metadataLabels[field]}</dt>
                  <dd style={text}>{resource[field] ?? "Unset"}</dd>
                </div>
              ))}
            </dl>
          )}
          {!editable && metadataDirty(draft) ? (
            <div style={stack}>
              <p style={muted}>
                Your unsaved changes are kept. Check that you can still edit,
                and review the current values, before saving.
              </p>
              <Button tone="secondary" onClick={controller.discard}>
                Discard changes
              </Button>
            </div>
          ) : null}
          {needsReview ? (
            <section aria-label="Review promoted field changes" style={card}>
              <h4 style={text}>Review current values and intended changes</h4>
              <p style={muted}>
                {operation.kind === "uncertain"
                  ? "This compares your changes with the incident's current values. It does not show whether the earlier save went through. To save again, review the values and choose Save."
                  : "Use this version only after reviewing the current incident and your intended changes."}
              </p>
              {operation.kind === "uncertain" ? (
                <details>
                  <DisclosureSummary>
                    Save with unknown outcome
                  </DisclosureSummary>
                  <dl style={stack}>
                    {operation.attempt.fields.map((field) => (
                      <div key={field}>
                        <dt>{metadataLabels[field]}</dt>
                        <dd style={text}>
                          {operation.attempt.values[field] ||
                            "Clear this field"}
                        </dd>
                      </div>
                    ))}
                  </dl>
                </details>
              ) : null}
              {changedMetadataFields(draft).map((field) => (
                <div key={field} style={stack}>
                  <strong>{metadataLabels[field]}</strong>
                  <div style={stack}>
                    <div>
                      <span>Current value</span>
                      <p style={text}>{resource[field] ?? "Unset"}</p>
                    </div>
                    <div>
                      <span>Intended change</span>
                      <p style={text}>
                        {draft.values[field] === ""
                          ? "Clear this field"
                          : draft.values[field]}
                      </p>
                    </div>
                  </div>
                </div>
              ))}
              {operation.kind === "uncertain" && !metadataDirty(draft) ? (
                <p style={muted}>
                  No unsaved changes remain. The outcome of the earlier save is
                  still unknown.
                </p>
              ) : null}
              <div style={actions}>
                <Button
                  tone="secondary"
                  onClick={controller.refresh}
                  disabled={busy || operation.kind === "pending"}
                >
                  Check current values
                </Button>
                <Button
                  tone="secondary"
                  onClick={() => {
                    // Save becomes available with the reviewed draft, and
                    // only an available command takes focus: commit first.
                    flushSync(() => controller.review());
                    saveFocus.current?.focus();
                  }}
                  disabled={!controller.canReview()}
                >
                  Use this version
                </Button>
              </div>
            </section>
          ) : null}
          {operation.kind === "confirmed" && state.read === "failed" ? (
            <p style={muted}>
              Saved. Only the refresh failed; retrying it does not save again.
            </p>
          ) : null}
        </>
      ) : null}
    </section>
  );
}
export function IncidentMetadataDepartureDialog({
  controller,
  fallbackFocusRef,
}: {
  controller: IncidentMetadataController;
  fallbackFocusRef?: RefObject<HTMLElement | null> | undefined;
}) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  if (!state.departure) return null;
  return (
    <AccountDialog
      labelledBy="metadata-departure-title"
      describedBy="metadata-departure-description"
      fallbackFocusRef={fallbackFocusRef}
      onClose={() => controller.resolveDeparture("stay")}
      style={card}
    >
      {(dismiss) => (
        <>
          <h2 id="metadata-departure-title" style={text}>
            Leave metadata work?
          </h2>
          <p id="metadata-departure-description" style={text}>
            Leaving discards your changes and this incident's recovery record.
            It does not cancel a save that is still running, and it does not
            show whether a save with an unknown outcome went through.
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
