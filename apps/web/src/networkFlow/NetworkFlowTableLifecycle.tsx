import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import { useEffect, useRef, useSyncExternalStore } from "react";
import { CommittedSourceButton } from "../imports/CommittedSourceContext";
import { Button } from "../shared/controls/controls";
import { Icon } from "../shared/controls/icons";
import {
  useWorkbookRecoveryPresentation,
  useWorkbookRecoverySource,
  WorkbookRecoveryDetail,
} from "../shared/WorkbookRecoveryBoundary";
import {
  NetworkFlowActionGroup,
  NetworkFlowChromeStyles,
  NetworkFlowField,
  NetworkFlowTextInput,
  networkFlowChromeRootClassName,
} from "./NetworkFlowControls";
import type {
  NetworkFlowTableController,
  TableSnapshot,
} from "./NetworkFlowTableController";
import { normalizeTableDisplayName } from "./networkFlowTableOperation";
import { networkFlowTableRecoveryItems } from "./networkFlowTableRecoveryItems";

type Props = { readonly controller: NetworkFlowTableController };
export function TableLifecycleControls({ controller }: Props) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  if (state.activeTableId === null || state.hidden) return null;
  const id = state.activeTableId;
  const source = state.tables.find(
    (table) => table.network_flow_table_id === id,
  )?.committed_source_id;
  return (
    <>
      {source ? <CommittedSourceButton sourceId={source} /> : null}
      {state.canRename ? (
        <Button
          tone="secondary"
          data-testid={networkAnalysisTestId("rename-trigger")}
          title="Rename active table"
          onClick={() => controller.openAction("rename", id)}
        >
          <Icon id="rename" />
          Rename
        </Button>
      ) : null}
      {state.canDelete ? (
        <Button
          tone="danger"
          data-testid={networkAnalysisTestId("delete-trigger")}
          onClick={() => controller.openAction("delete", id)}
        >
          <Icon id="delete" />
          Delete
        </Button>
      ) : null}
    </>
  );
}
export function NetworkFlowTableSurface({ controller }: Props) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const selected = useWorkbookRecoverySource(
    "network-table",
    networkFlowTableRecoveryItems(state),
    {
      activate: (id) => {
        if (String(state.operation?.dialogId) === id)
          controller.reopenOperation();
        else if (String(state.draft?.id) === id) controller.reopenDraft();
        else return false;
        return true;
      },
      detach: controller.closeDialog,
    },
  );
  const presented =
    state.hidden || state.presentation === null
      ? null
      : state.presentation === "draft"
        ? state.draft?.id
        : state.operation?.dialogId;
  useWorkbookRecoveryPresentation(
    "network-table",
    presented == null ? null : String(presented),
    selected,
  );
  return (
    <WorkbookRecoveryDetail source="network-table" item={selected}>
      <div className={networkFlowChromeRootClassName}>
        <NetworkFlowChromeStyles />
        {!state.hidden && state.presentation !== null ? (
          <TableDialog key={selected} controller={controller} state={state} />
        ) : null}
      </div>
    </WorkbookRecoveryDetail>
  );
}
function TableDialog({
  controller,
  state,
}: Props & { readonly state: TableSnapshot }) {
  const draft = state.presentation === "draft" ? state.draft : null;
  const operation = state.operation;
  const target = draft?.target ?? operation?.attempt.target;
  const action = draft?.action ?? operation?.attempt.action ?? "rename";
  const rename = action === "rename";
  const name = draft?.name ?? operation?.attempt.normalizedName ?? "";
  const normalized = normalizeTableDisplayName(name);
  const current = state.tables.find(
    (table) => table.network_flow_table_id === target?.network_flow_table_id,
  );
  const pending = operation?.status === "pending";
  const uncertain = operation?.status === "uncertain";
  const unresolved = pending || uncertain;
  const sameAttempt = draft === null || operation?.dialogId === draft.id;
  const permitted = rename ? state.canRename : state.canDelete;
  const feedback =
    (sameAttempt && unresolved ? operation?.failure?.message : null) ??
    draft?.error ??
    (sameAttempt ? operation?.failure?.message : null);
  const inputId = rename ? "rename-input" : "delete-confirmation";
  const reviewRef = useRef<HTMLDivElement | null>(null);
  useEffect(() => {
    if (draft?.reviewRequired || feedback) reviewRef.current?.focus();
  }, [draft?.reviewRequired, feedback]);
  return (
    <div>
      <form
        className="network-flow-recovery-detail"
        aria-labelledby="network-flow-table-title"
        aria-describedby="network-flow-table-description"
        data-testid={networkAnalysisTestId(
          rename ? "rename-dialog" : "delete-dialog",
        )}
        onSubmit={(event) => {
          event.preventDefault();
          if (draft) void controller.submit();
        }}
      >
        <h3 id="network-flow-table-title">
          {rename ? "Rename" : "Delete"} Network Flow table
        </h3>
        <p id="network-flow-table-description">
          {rename ? (
            <>
              Table: <strong>{target?.display_name}</strong>, version{" "}
              {target?.table_version}.
            </>
          ) : (
            <>
              This soft-deletes <strong>{target?.display_name}</strong> and
              makes its rows, diagnostics, affected graph results, and cursors
              unavailable. Type the exact table name to confirm.
            </>
          )}
        </p>
        {draft ? (
          <NetworkFlowField
            htmlFor={`network-flow-${inputId}`}
            label={rename ? "Display name" : "Confirm table name"}
            help={
              rename
                ? normalized.ok
                  ? `${normalized.scalarCount} / 64 Unicode characters after normalization.`
                  : "Use 1–64 Unicode characters after normalization, without control characters."
                : `Type ${target?.display_name} exactly.`
            }
            helpId="network-flow-table-field-help"
          >
            <NetworkFlowTextInput
              id={`network-flow-${inputId}`}
              data-testid={networkAnalysisTestId(inputId)}
              value={rename ? name : draft.confirmation}
              readOnly={!permitted || unresolved}
              // A notice to review the current table says nothing about the
              // typed value, so it does not mark the field.
              aria-invalid={
                (feedback !== null && !draft.reviewRequired) || undefined
              }
              aria-describedby="network-flow-table-field-help network-flow-table-feedback"
              onChange={(event) =>
                rename
                  ? controller.setName(event.currentTarget.value)
                  : controller.setConfirmation(event.currentTarget.value)
              }
            />
          </NetworkFlowField>
        ) : null}
        <div
          ref={reviewRef}
          tabIndex={-1}
          id="network-flow-table-feedback"
          role={feedback ? "alert" : "status"}
        >
          {feedback ? <p>{feedback}</p> : null}
          {draft?.reviewRequired ? (
            <p>
              Current table:{" "}
              {current
                ? `${current.display_name}, version ${current.table_version}.`
                : "Metadata is unavailable."}{" "}
              Review this information before submitting.
            </p>
          ) : null}
          {!permitted && draft ? (
            <p>
              Your current access does not permit this action. The draft remains
              available to copy.
            </p>
          ) : null}
          {unresolved ? (
            <p>
              {pending
                ? "Waiting for the server. Closing stops the wait; the request may still finish."
                : "The outcome is unknown. Send again repeats the same request; it does not make a second change."}
            </p>
          ) : null}
          {!sameAttempt && unresolved ? (
            <p>
              Resolve the earlier table change before submitting this draft.
            </p>
          ) : null}
          {draft === null && operation?.status === "acknowledged" ? (
            <p data-table-version={operation.receipt?.table_version}>
              The{" "}
              {operation.attempt.action === "delete" ? "deletion" : "rename"} is
              done. The table's current details are read separately.
              {state.loadState === "error"
                ? " Completed; refresh unavailable."
                : ""}
            </p>
          ) : null}
        </div>
        <NetworkFlowActionGroup>
          <Button
            tone="secondary"
            data-testid={networkAnalysisTestId(
              rename ? "rename-cancel" : "delete-cancel",
            )}
            onClick={controller.closeDialog}
          >
            {unresolved || draft === null ? "Close" : "Cancel"}
          </Button>
          {draft?.reviewRequired ? (
            <>
              <Button
                tone="secondary"
                disabled={
                  state.loadState === "loading" ||
                  state.loadState === "refreshing"
                }
                onClick={() => void controller.loadTables()}
              >
                Refresh table metadata
              </Button>
              <Button
                tone="secondary"
                disabled={
                  !permitted ||
                  unresolved ||
                  state.loadState !== "ready" ||
                  !current
                }
                onClick={controller.reviewCurrent}
              >
                Review current table
              </Button>
            </>
          ) : null}
          {uncertain ? (
            <Button
              tone="secondary"
              disabled={
                operation?.attempt.action === "rename"
                  ? !state.canRename
                  : !state.canDelete
              }
              onClick={() => void controller.replay()}
            >
              Send again
            </Button>
          ) : null}
          {draft ? (
            <Button
              tone={rename ? "secondary" : "danger"}
              type="submit"
              data-testid={networkAnalysisTestId(
                rename ? "rename-submit" : "delete-confirm",
              )}
              aria-busy={(pending && sameAttempt) || undefined}
              disabled={
                !permitted ||
                unresolved ||
                draft.reviewRequired ||
                (!rename && draft.confirmation !== draft.target.display_name) ||
                (pending && sameAttempt)
              }
            >
              {pending && sameAttempt
                ? rename
                  ? "Renaming…"
                  : "Deleting…"
                : rename
                  ? "Rename"
                  : "Delete table"}
            </Button>
          ) : (
            <Button
              tone="secondary"
              onClick={() => void controller.loadTables()}
            >
              Refresh table metadata
            </Button>
          )}
        </NetworkFlowActionGroup>
      </form>
    </div>
  );
}
