import {
  coordinationWorkflowTestId,
  workbookInspectorFeatureActionTestId,
} from "@cartulary/ui-contracts";
import type {
  InspectorDisabledCondition,
  ViewContract,
} from "@cartulary/view-contracts";
import { getReferenceFieldContract } from "@cartulary/view-contracts";
import {
  Button,
  FieldGroup,
  FieldLabelText,
  fieldFillStyle,
  Select,
  TextField,
} from "../../../shared/controls/controls";
import type { WorkbookIncidentRole } from "../../../shared/workbookShellContracts";
import { WorkbookReferenceControl } from "../../components/WorkbookReferenceControl";
import {
  workbookFormFieldsStyle as groupStyle,
  workbookFormFieldStackStyle as labelStyle,
  workbookFormMessageStyle as textStyle,
  workbookFormHeadingStyle,
} from "../../components/workbookFormStyles";
import { admitCanonicalInspectorFeature } from "../../inspector/canonicalInspectorAdmission";
import {
  workbookInspectorDisabledReason,
  workbookInspectorDisabledReasonText,
} from "../../inspector/presentation/workbookInspectorPresentationModel";
import { savedCellReference } from "../../models/genericWorkbookModel";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import {
  type TaskLifecycleDraftStore,
  taskStatuses,
  taskTransitionAllowed,
  taskValue,
} from "./taskLifecycleModel";
import {
  type CoordinationWorkflowMutationPorts,
  useCoordinationWorkflowController,
} from "./useCoordinationWorkflowController";

export function CoordinationWorkflowBindings(props: {
  readonly contract: ViewContract;
  readonly disabled: boolean;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
  readonly mutation: CoordinationWorkflowMutationPorts;
  readonly drafts: TaskLifecycleDraftStore;
  readonly row: WorkbookQueryRow;
}) {
  const feature = admitCanonicalInspectorFeature(
    props.contract.inspectorConfig,
    "task.status.transition",
  );
  if (
    feature?.panelId !== "workflow" ||
    feature.routeBinding.kind !== "record_patch" ||
    feature.routeBinding.owner !== "record_patch_route" ||
    feature.requiresConfirmation
  )
    return null;
  const reason = workbookInspectorDisabledReason({
    currentIncidentRole: props.currentIncidentRole,
    featureGroup: feature,
    stateTokens: props.disabledTokens,
  });
  const disabledReason = reason
    ? workbookInspectorDisabledReasonText(reason)
    : props.disabled
      ? "Wait for the current workbook operation to finish."
      : null;
  return (
    <TaskLifecycleEditor
      {...props}
      disabled={disabledReason !== null}
      disabledReason={disabledReason}
    />
  );
}

function TaskLifecycleEditor(
  props: Parameters<typeof CoordinationWorkflowBindings>[0] & {
    readonly disabledReason: string | null;
  },
) {
  const editor = useCoordinationWorkflowController(props);
  const status = editor.value("task.status");
  const from = taskValue(props.row, "task.status");
  const errors = editor.errors;
  const nothingToApply =
    editor.unchanged &&
    !props.disabled &&
    errors.length === 0 &&
    editor.staleFields.length === 0;
  const ownerReference = getReferenceFieldContract(
    props.contract.viewSchemaId,
    "task.owner_user_id",
  );
  if (!ownerReference) return null;
  const fieldError = (field: string) => (
    <span
      id={`task-error-${field}`}
      role={errors.some((error) => error.field === field) ? "alert" : undefined}
    >
      {errors
        .filter((error) => error.field === field)
        .map((error) => error.message)
        .join(" ")}
    </span>
  );
  return (
    <FieldGroup
      disabled={props.disabled}
      style={groupStyle}
      aria-label="Task status transition"
    >
      <h4 style={workbookFormHeadingStyle}>Task status</h4>
      <p style={textStyle}>Saved status: {from}</p>
      {props.disabledReason ? (
        <p style={textStyle}>{props.disabledReason}</p>
      ) : null}
      <label style={labelStyle}>
        <FieldLabelText>Status</FieldLabelText>
        <Select
          id={`task-lifecycle-${props.row.record_id}-task.status`}
          aria-invalid={
            errors.some((error) => error.field === "task.status") || undefined
          }
          aria-label="Task lifecycle status"
          aria-describedby="task-transition-guidance task-error-task.status"
          data-testid={coordinationWorkflowTestId("task-status")}
          style={fieldFillStyle}
          value={status}
          onChange={(event) => editor.update("task.status", event.target.value)}
        >
          {taskStatuses.map((next) => (
            <option
              key={next}
              value={next}
              disabled={!taskTransitionAllowed(from, next)}
            >
              {next}
            </option>
          ))}
        </Select>
        {fieldError("task.status")}
      </label>
      <p id="task-transition-guidance" style={textStyle}>
        {from === "done" || from === "canceled"
          ? `Reopen to open, in_progress, or blocked. ${from === "done" ? "Canceled" : "Done"} is unavailable until reopened.`
          : "Active Tasks can move between open, in_progress, and blocked, or finish as done or canceled."}
      </p>
      <div style={labelStyle}>
        <span>Owner</span>
        <WorkbookReferenceControl
          field={ownerReference}
          label="Task lifecycle owner"
          value={editor.value("task.owner_user_id")}
          sourceRecordId={props.row.record_id}
          retained={savedCellReference(props.row.cells["task.owner_user_id"])}
          disabled={props.disabled}
          id={`task-lifecycle-${props.row.record_id}-task.owner_user_id`}
          testId="task-lifecycle-owner"
          invalid={errors.some((error) => error.field === "task.owner_user_id")}
          describedBy="task-error-task.owner_user_id"
          onChange={(value) => editor.update("task.owner_user_id", value)}
          onAccept={(items) => {
            const id = items[0]?.identity.id;
            if (id) editor.update("task.owner_user_id", id);
          }}
        />
        {fieldError("task.owner_user_id")}
      </div>
      {status === "blocked" ? (
        <label style={labelStyle}>
          <FieldLabelText>Blocked reason</FieldLabelText>
          <TextField
            id={`task-lifecycle-${props.row.record_id}-task.blocked_reason`}
            aria-invalid={
              errors.some((error) => error.field === "task.blocked_reason") ||
              undefined
            }
            aria-label="Blocked reason"
            aria-describedby="task-error-task.blocked_reason"
            data-testid={coordinationWorkflowTestId("task-blocked-reason")}
            style={fieldFillStyle}
            value={editor.value("task.blocked_reason")}
            onChange={(event) =>
              editor.update("task.blocked_reason", event.target.value)
            }
          />
          {fieldError("task.blocked_reason")}
        </label>
      ) : null}
      {status === "done" ? (
        <label style={labelStyle}>
          <FieldLabelText>
            Completion time (optional when entering done)
          </FieldLabelText>
          <TextField
            id={`task-lifecycle-${props.row.record_id}-task.completed_at`}
            aria-invalid={
              errors.some((error) => error.field === "task.completed_at") ||
              undefined
            }
            aria-label="Task completion time"
            aria-describedby="task-completion-guidance task-error-task.completed_at"
            style={fieldFillStyle}
            value={editor.value("task.completed_at")}
            placeholder="2026-09-11T12:00:00Z"
            onChange={(event) =>
              editor.update("task.completed_at", event.target.value)
            }
          />
          <span id="task-completion-guidance">
            Leave empty when entering done to use the time of saving. A time you
            enter must include a time zone and cannot be earlier than the
            creation.
          </span>
          {fieldError("task.completed_at")}
        </label>
      ) : null}
      {from === "blocked" && status !== "blocked" ? (
        <p style={textStyle}>The saved blocked reason will be cleared.</p>
      ) : null}
      {from === "done" && status !== "done" ? (
        <p style={textStyle}>The saved completion time will be cleared.</p>
      ) : null}
      {editor.staleFields.map((field) => (
        <div key={field} role="status">
          Saved {props.contract.fieldMap[field]?.label ?? field} changed to{" "}
          {taskValue(props.row, field) || "empty"}. Your draft is kept.
          <Button
            tone="secondary"
            type="button"
            onClick={() => editor.review(field, false)}
          >
            Use saved {props.contract.fieldMap[field]?.label}
          </Button>
          <Button
            tone="secondary"
            type="button"
            onClick={() => editor.review(field, true)}
          >
            Keep draft {props.contract.fieldMap[field]?.label}
          </Button>
        </div>
      ))}
      {nothingToApply ? (
        <p id="task-lifecycle-unchanged" style={textStyle}>
          Nothing to apply: the draft matches the saved Task.
        </p>
      ) : null}
      <Button
        aria-describedby={
          nothingToApply ? "task-lifecycle-unchanged" : undefined
        }
        data-testid={workbookInspectorFeatureActionTestId(
          props.contract.viewSchemaId,
          "task.status.transition",
        )}
        disabled={
          props.disabled ||
          editor.unchanged ||
          editor.errors.length > 0 ||
          editor.staleFields.length > 0
        }
        tone="primary"
        type="button"
        onClick={() => void editor.submit()}
      >
        Apply task status
      </Button>
      {editor.actionFailure ? (
        <p role="alert">{editor.actionFailure.message}</p>
      ) : null}
    </FieldGroup>
  );
}
