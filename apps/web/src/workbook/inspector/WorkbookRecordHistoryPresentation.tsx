import {
  rowHistoryActionTestId,
  rowHistoryDeleteButtonTestId,
  rowHistoryDestructiveCancelButtonTestId,
  rowHistoryDestructiveConfirmButtonTestId,
  rowHistoryDestructiveConfirmPanelTestId,
  rowHistoryItemTestId,
  rowHistoryRestoreButtonTestId,
  rowHistoryRollbackCancelButtonTestId,
  rowHistoryRollbackConfirmButtonTestId,
  rowHistoryRollbackPreviewTestId,
} from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  memo,
  type ReactNode,
  useMemo,
  useRef,
} from "react";
import type {
  RecordHistoryData,
  RecordHistoryItem,
} from "../adapters/workbookHistoryResponse";
import { workbookTypography } from "../components/workbookFormStyles";
import { useHistoryActionPermission } from "../history/WorkbookHistoryContext";
import type {
  RecordHistoryRollbackAction,
  WorkbookRecordHistoryPendingAction,
} from "../history/workbookHistoryItem";
import { historyOperationLabel } from "../history/workbookHistoryOperation";

import type { WorkbookRecordSubject } from "../ports/WorkbookRecordSubject";
import type { InspectorRecordHistoryAction } from "./inspectorCapabilityResolver";
import {
  WorkbookHistoryEvent,
  WorkbookHistoryList,
} from "./presentation/WorkbookHistoryPresentation";
import { WorkbookInspectorActionButton } from "./presentation/WorkbookInspectorActions";
import { WorkbookInspectorConfirmation } from "./presentation/WorkbookInspectorFeedback";
import {
  historyActionIdentity,
  historyRollbackActionIdentity,
} from "./useWorkbookRecordHistoryFocus";
import {
  workbookHistoryEventPresentation,
  workbookHistoryPendingTechnicalFields,
  workbookHistoryRollbackLabel,
} from "./workbookHistoryPresentationModel";

type HistoryFocusBindings = {
  readonly cancelEventReview: (historyItemRef: string) => void;
  readonly capture: (
    identity: string,
    kind: "delete" | "restore" | "rollback",
    element: HTMLButtonElement,
    historyItemRef?: string,
  ) => void;
  readonly register: (
    identity: string,
    element: HTMLButtonElement | null,
  ) => void;
};

export function WorkbookRecordHistoryLoadedPresentation({
  actions,
  busy,
  canMutate,
  data,
  destructiveSubject,
  focus,
  pendingAction,
  subject,
  onCancelPendingAction,
  requestedChangeSetId,
  onConfirmPendingAction,
  onPreviewDeleteRestore,
  onPreviewRollback,
}: {
  readonly actions: ReadonlySet<InspectorRecordHistoryAction>;
  readonly busy: boolean;
  readonly canMutate: boolean;
  readonly data: RecordHistoryData;
  readonly destructiveSubject: string;
  readonly focus: HistoryFocusBindings;
  readonly pendingAction: WorkbookRecordHistoryPendingAction | null;
  readonly subject: WorkbookRecordSubject;
  readonly requestedChangeSetId?: string | undefined;
  readonly onCancelPendingAction: () => void;
  readonly onConfirmPendingAction: () => void;
  readonly onPreviewDeleteRestore: (operation: "delete" | "restore") => void;
  readonly onPreviewRollback: (
    item: RecordHistoryItem,
    action: RecordHistoryRollbackAction,
  ) => void;
}) {
  return (
    <>
      <WorkbookRecordHistoryEvents
        requestedChangeSetId={requestedChangeSetId}
        actions={actions}
        busy={busy}
        canMutate={canMutate}
        data={data}
        focus={focus}
        subject={subject}
        onPreviewRollback={onPreviewRollback}
        pendingAction={pendingAction}
        destructiveSubject={destructiveSubject}
        onCancelPendingAction={onCancelPendingAction}
        onConfirmPendingAction={onConfirmPendingAction}
      />
      <WorkbookRecordHistoryDestructiveActions
        actions={actions}
        busy={busy}
        canMutate={canMutate}
        data={data}
        focus={focus}
        subject={subject}
        onPreviewDeleteRestore={onPreviewDeleteRestore}
      >
        <WorkbookRecordHistoryConfirmation
          destructiveSubject={destructiveSubject}
          pendingAction={
            pendingAction?.kind === "destructive" ? pendingAction : null
          }
          onCancel={onCancelPendingAction}
          onConfirm={onConfirmPendingAction}
        />
      </WorkbookRecordHistoryDestructiveActions>
    </>
  );
}

function WorkbookRecordHistoryDestructiveActions({
  children,
  actions,
  busy,
  canMutate,
  data,
  focus,
  subject,
  onPreviewDeleteRestore,
}: {
  readonly children: ReactNode;
  readonly actions: ReadonlySet<InspectorRecordHistoryAction>;
  readonly busy: boolean;
  readonly canMutate: boolean;
  readonly data: RecordHistoryData;
  readonly focus: HistoryFocusBindings;
  readonly subject: WorkbookRecordSubject;
  readonly onPreviewDeleteRestore: (operation: "delete" | "restore") => void;
}) {
  const mayDelete = useHistoryActionPermission("delete");
  const mayRestore = useHistoryActionPermission("restore");
  const operation = availableDestructiveOperation(actions, subject, data);
  if (operation === null) return null;
  const identity = historyActionIdentity(subject, operation);
  return (
    <section aria-label="Record actions" style={recordActionsStyle}>
      <h3 style={recordActionsTitleStyle}>Record actions</h3>
      <div style={actionsStyle}>
        <WorkbookInspectorActionButton
          data-testid={
            operation === "delete"
              ? rowHistoryDeleteButtonTestId()
              : rowHistoryRestoreButtonTestId()
          }
          disabled={
            !canMutate ||
            busy ||
            !(operation === "delete" ? mayDelete : mayRestore)
          }
          ref={(element) => focus.register(identity, element)}
          tone={operation === "delete" ? "destructive" : "ordinary"}
          onClick={(event) => {
            focus.capture(identity, operation, event.currentTarget);
            onPreviewDeleteRestore(operation);
          }}
        >
          {operation === "delete" ? "Soft-delete row" : "Restore deleted row"}
        </WorkbookInspectorActionButton>
      </div>
      {children}
    </section>
  );
}

function WorkbookRecordHistoryConfirmation({
  destructiveSubject,
  pendingAction,
  onCancel,
  onConfirm,
}: {
  readonly destructiveSubject: string;
  readonly pendingAction: WorkbookRecordHistoryPendingAction | null;
  readonly onCancel: () => void;
  readonly onConfirm: () => void;
}) {
  if (pendingAction === null) return null;
  if (pendingAction.kind === "destructive") {
    const operationLabel =
      pendingAction.operation === "delete" ? "Soft-delete" : "Restore";
    return (
      <WorkbookInspectorConfirmation
        cancelTestId={rowHistoryDestructiveCancelButtonTestId({
          operation: pendingAction.operation,
        })}
        confirmLabel={`Confirm ${operationLabel.toLowerCase()}`}
        confirmTestId={rowHistoryDestructiveConfirmButtonTestId({
          operation: pendingAction.operation,
        })}
        destructive={pendingAction.operation === "delete"}
        operation={operationLabel}
        subject={destructiveSubject}
        technicalFields={workbookHistoryPendingTechnicalFields(pendingAction)}
        testId={rowHistoryDestructiveConfirmPanelTestId({
          operation: pendingAction.operation,
        })}
        onCancel={onCancel}
        onConfirm={onConfirm}
      />
    );
  }
  return (
    <WorkbookInspectorConfirmation
      cancelTestId={rowHistoryRollbackCancelButtonTestId({
        action: pendingAction.action,
        historyItemRef: pendingAction.historyItemRef,
      })}
      confirmLabel="Confirm rollback"
      confirmTestId={rowHistoryRollbackConfirmButtonTestId({
        action: pendingAction.action,
        historyItemRef: pendingAction.historyItemRef,
      })}
      operation={historyOperationLabel({ pending: pendingAction })}
      subject={
        pendingAction.target.kind === "row_restore"
          ? "for this row; independent relationships and evidence remain unchanged"
          : pendingAction.target.kind === "change_set"
            ? "for all reversible changes in this change set, including affected records beyond the displayed row or returned record list"
            : "for this history entry"
      }
      technicalFields={[
        ...workbookHistoryPendingTechnicalFields(pendingAction),
        { label: "History item", value: pendingAction.historyItemRef },
        { label: "Target kind", value: pendingAction.target.kind },
      ]}
      testId={rowHistoryRollbackPreviewTestId({
        action: pendingAction.action,
        historyItemRef: pendingAction.historyItemRef,
      })}
      onCancel={onCancel}
      onConfirm={onConfirm}
    />
  );
}

function WorkbookRecordHistoryEvents({
  pendingAction,
  destructiveSubject,
  onCancelPendingAction,
  onConfirmPendingAction,
  requestedChangeSetId,
  actions,
  busy,
  canMutate,
  data,
  focus,
  subject,
  onPreviewRollback,
}: {
  readonly pendingAction: WorkbookRecordHistoryPendingAction | null;
  readonly destructiveSubject: string;
  readonly onCancelPendingAction: () => void;
  readonly onConfirmPendingAction: () => void;
  readonly requestedChangeSetId?: string | undefined;
  readonly actions: ReadonlySet<InspectorRecordHistoryAction>;
  readonly busy: boolean;
  readonly canMutate: boolean;
  readonly data: RecordHistoryData;
  readonly focus: HistoryFocusBindings;
  readonly subject: WorkbookRecordSubject;
  readonly onPreviewRollback: (
    item: RecordHistoryItem,
    action: RecordHistoryRollbackAction,
  ) => void;
}) {
  const handlers = useHistoryItemHandlers({
    focus,
    onCancelPendingAction,
    onConfirmPendingAction,
    onPreviewRollback,
  });
  const rollback = actions.has("rollback");
  return (
    <WorkbookHistoryList>
      {data.items.map((item) => (
        <WorkbookRecordHistoryItem
          key={item.history_item_ref}
          busy={busy}
          canMutate={canMutate}
          destructiveSubject={destructiveSubject}
          handlers={handlers}
          highlighted={item.change_set_id === requestedChangeSetId}
          item={item}
          pending={
            pendingAction?.kind === "rollback" &&
            pendingAction.historyItemRef === item.history_item_ref
              ? pendingAction
              : null
          }
          rollback={rollback}
          subject={subject}
        />
      ))}
    </WorkbookHistoryList>
  );
}

type HistoryItemHandlers = HistoryFocusBindings & {
  readonly cancelPendingAction: () => void;
  readonly confirmPendingAction: () => void;
  readonly previewRollback: (
    item: RecordHistoryItem,
    action: RecordHistoryRollbackAction,
  ) => void;
};

// A History item re-renders only when its own item, its pending action or the
// list's mutation state changes, not on every render of the inspector around
// it, so the handlers it receives keep one identity and call the latest
// callbacks their owners passed.
function useHistoryItemHandlers(latest: {
  readonly focus: HistoryFocusBindings;
  readonly onCancelPendingAction: () => void;
  readonly onConfirmPendingAction: () => void;
  readonly onPreviewRollback: (
    item: RecordHistoryItem,
    action: RecordHistoryRollbackAction,
  ) => void;
}): HistoryItemHandlers {
  const current = useRef(latest);
  current.current = latest;
  return useMemo(
    () => ({
      cancelEventReview: (historyItemRef) =>
        current.current.focus.cancelEventReview(historyItemRef),
      capture: (identity, kind, element, historyItemRef) =>
        current.current.focus.capture(identity, kind, element, historyItemRef),
      register: (identity, element) =>
        current.current.focus.register(identity, element),
      cancelPendingAction: () => current.current.onCancelPendingAction(),
      confirmPendingAction: () => current.current.onConfirmPendingAction(),
      previewRollback: (item, action) =>
        current.current.onPreviewRollback(item, action),
    }),
    [],
  );
}

const WorkbookRecordHistoryItem = memo(function WorkbookRecordHistoryItem({
  busy,
  canMutate,
  destructiveSubject,
  handlers,
  highlighted,
  item,
  pending,
  rollback,
  subject,
}: {
  readonly busy: boolean;
  readonly canMutate: boolean;
  readonly destructiveSubject: string;
  readonly handlers: HistoryItemHandlers;
  readonly highlighted: boolean;
  readonly item: RecordHistoryItem;
  readonly pending: WorkbookRecordHistoryPendingAction | null;
  readonly rollback: boolean;
  readonly subject: WorkbookRecordSubject;
}) {
  const event = useMemo(() => workbookHistoryEventPresentation(item), [item]);
  return (
    <WorkbookHistoryEvent
      highlighted={highlighted}
      onClose={() => {
        handlers.cancelEventReview(item.history_item_ref);
      }}
      actions={
        rollback ? (
          <>
            <WorkbookRecordHistoryRollbackActions
              busy={busy}
              canMutate={canMutate}
              focus={handlers}
              item={item}
              subject={subject}
              onPreviewRollback={handlers.previewRollback}
            />
            <WorkbookRecordHistoryConfirmation
              destructiveSubject={destructiveSubject}
              pendingAction={pending}
              onCancel={handlers.cancelPendingAction}
              onConfirm={handlers.confirmPendingAction}
            />
          </>
        ) : null
      }
      event={event}
      testId={rowHistoryItemTestId({
        historyItemRef: item.history_item_ref,
      })}
    />
  );
});

function WorkbookRecordHistoryRollbackActions({
  busy,
  canMutate,
  focus,
  item,
  subject,
  onPreviewRollback,
}: {
  readonly busy: boolean;
  readonly canMutate: boolean;
  readonly focus: HistoryFocusBindings;
  readonly item: RecordHistoryItem;
  readonly subject: WorkbookRecordSubject;
  readonly onPreviewRollback: (
    item: RecordHistoryItem,
    action: RecordHistoryRollbackAction,
  ) => void;
}) {
  const permitted = useHistoryActionPermission("rollback");
  if (item.available_rollback_actions.length === 0) {
    return (
      <p style={emptyStateStyle}>No reversal is available for this event.</p>
    );
  }
  return (
    <div style={rollbackActionsStyle}>
      {item.available_rollback_actions.map((action) => {
        const identity = historyRollbackActionIdentity(
          subject,
          item.history_item_ref,
          action,
        );
        return (
          <div key={action} style={rollbackChoiceStyle}>
            <WorkbookInspectorActionButton
              data-testid={rowHistoryActionTestId({
                action,
                historyItemRef: item.history_item_ref,
              })}
              disabled={!canMutate || busy || !permitted}
              ref={(element) => focus.register(identity, element)}
              tone={action === "row_restore" ? "ordinary" : "secondary"}
              onClick={(event) => {
                focus.capture(
                  identity,
                  "rollback",
                  event.currentTarget,
                  item.history_item_ref,
                );
                onPreviewRollback(item, action);
              }}
            >
              {workbookHistoryRollbackLabel(action)}
            </WorkbookInspectorActionButton>
            <p style={scopeStyle}>{rollbackScope[action]}</p>
          </div>
        );
      })}
    </div>
  );
}

function availableDestructiveOperation(
  actions: ReadonlySet<InspectorRecordHistoryAction>,
  subject: WorkbookRecordSubject,
  data: RecordHistoryData,
): "delete" | "restore" | null {
  if (actions.has("delete") && subject.kind === "live" && !data.deleted) {
    return "delete";
  }
  if (actions.has("restore") && subject.kind === "deleted" && data.deleted) {
    return "restore";
  }
  return null;
}

const actionsStyle = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
} satisfies CSSProperties;

const emptyStateStyle = {
  color: "var(--ct-colors-ink-tertiary)",
  margin: 0,
} satisfies CSSProperties;

const recordActionsStyle = {
  display: "grid",
  gap: "var(--ct-spacing-sm)",
  borderBlockStart: "var(--ct-border-hairline)",
  paddingBlockStart: "var(--ct-spacing-sm)",
} satisfies CSSProperties;
const recordActionsTitleStyle = {
  ...workbookTypography("section-heading"),
  margin: 0,
} satisfies CSSProperties;

const rollbackScope = {
  history_entry: "Reverses only this entry's supported change.",
  change_set:
    "Reverses all supported changes in this change set. Other records may be affected.",
  row_restore:
    "Restores this record's saved fields; independent relationships and Evidence remain unchanged.",
} satisfies Record<RecordHistoryRollbackAction, string>;
const rollbackActionsStyle = {
  display: "grid",
  gap: "var(--ct-spacing-sm)",
} satisfies CSSProperties;
const rollbackChoiceStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  justifyItems: "start",
} satisfies CSSProperties;
const scopeStyle = {
  ...workbookTypography("compact-metadata"),
  color: "var(--ct-colors-ink-muted)",
  margin: 0,
} satisfies CSSProperties;
