import {
  type GridCellTarget,
  type GridEditCommitResult,
  type GridEditorAdapter,
  gridEditorDepartureChord,
} from "@cartulary/grid-adapter";
import { workbookGridEditorTestId } from "@cartulary/ui-contracts";
import {
  getReferenceFieldContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import {
  type KeyboardEvent,
  type ReactNode,
  useEffect,
  useSyncExternalStore,
} from "react";
import { Button, FieldGroup } from "../../shared/controls/controls";
import type { WorkbookCollaborationCoordinator } from "../collaboration/WorkbookCollaborationCoordinator";
import {
  taskGuardFields,
  taskViewId,
} from "../features/coordination/taskLifecycleModel";
import { savedCellReference } from "../models/genericWorkbookModel";
import type {
  WorkbookGridDraftIdentity,
  WorkbookGridDraftStore,
} from "../models/WorkbookGridDraftStore";
import { workbookCellEditorName } from "../models/workbookGridState";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import { GenericMutationControl } from "./GenericMutationControl";
import {
  WorkbookCellPresenceMarker,
  WorkbookPresenceCellLayout,
} from "./WorkbookPresenceMarkers";
import { WorkbookReferenceControl } from "./WorkbookReferenceControl";

export function workbookGridEditorAdapter<Row>({
  commit,
  field,
  readValue,
  collaboration,
  discardRejectedWrite,
  drafts,
  readRow,
  readCurrentRow,
  rowName,
  viewSchemaId,
}: {
  readonly commit: (
    draftValue: string | null,
    target: GridCellTarget,
    row: Row,
  ) => GridEditCommitResult;
  readonly field: ViewFieldContract;
  readonly readValue: (row: Row) => unknown;
  readonly collaboration?: WorkbookCollaborationCoordinator | undefined;
  /** Cancelling the editor of a rejected cell discards its rejected value. */
  readonly discardRejectedWrite: (cell: WorkbookGridDraftIdentity) => void;
  readonly drafts: WorkbookGridDraftStore;
  readonly readRow: (row: Row) => WorkbookQueryRow;
  readonly readCurrentRow?: (row: Row) => WorkbookQueryRow;
  /** The saved row's own text, which names its editors with their fields. */
  readonly rowName: (row: WorkbookQueryRow) => string;
  readonly viewSchemaId: string;
}): GridEditorAdapter<Row> {
  const identity = (row: Row) => ({
    viewSchemaId,
    recordId: readRow(row).record_id,
    fieldKey: field.fieldKey,
  });
  return {
    ...(field.clearable ? { clearDraftValue: null } : {}),
    retainDraft: (row, value) =>
      drafts.update(
        identity(row),
        readRow(row),
        value === null ? null : String(value ?? ""),
      ),
    discardDraft: (row) => {
      drafts.discard(identity(row));
      discardRejectedWrite(identity(row));
    },
    commit: (intent) => {
      drafts.update(
        identity(intent.row),
        readRow(intent.row),
        intent.draftValue === null ? null : String(intent.draftValue ?? ""),
      );
      const captured = drafts.capture(identity(intent.row));
      const result = commit(
        intent.draftValue === null ? null : String(intent.draftValue ?? ""),
        intent.target,
        intent.row,
      );
      // A refusal is this draft's message; an admitted write's later
      // rejection is set on the draft by the runtime that settles it.
      if (result.kind !== "admitted")
        drafts.setValidation(captured, result.message);
      return result;
    },
    initialDraftValue: (row) => {
      const retained = drafts.read(identity(row));
      if (retained) return retained.value;
      const value = readValue(row);
      return value === null || value === undefined ? "" : String(value);
    },
    renderEditor: (context) => {
      const reference = getReferenceFieldContract(viewSchemaId, field.fieldKey);
      const draftValue = String(context.draftValue ?? "");
      const editorName = workbookCellEditorName(
        field.label,
        rowName(readRow(context.row)),
      );
      const commitOnEnter = (event: KeyboardEvent<HTMLFieldSetElement>) => {
        if (event.defaultPrevented || event.nativeEvent.isComposing) return;
        if (event.target instanceof HTMLSelectElement && event.key === "Enter")
          return;
        if (
          event.target instanceof Element &&
          event.target.closest(
            "[data-grid-editor-toolbar], [data-grid-editor-interaction]",
          )
        )
          return;
        if (event.key === "Escape") {
          event.preventDefault();
          context.cancel();
          return;
        }
        if (gridEditorDepartureChord(event) === "Enter") {
          event.preventDefault();
          context.commit();
        }
      };
      const content = (
        <>
          {reference ? (
            <WorkbookReferenceControl
              field={reference}
              label={field.label}
              inputLabel={editorName}
              value={draftValue}
              sourceRecordId={readRow(context.row).record_id}
              retained={savedCellReference(
                readRow(context.row).cells[field.fieldKey],
              )}
              compact
              invalid={context.outcome?.kind === "validation_error"}
              focusTargetRef={context.focusTargetRef}
              testId={workbookGridEditorTestId(
                readRow(context.row).record_id,
                field.fieldKey,
              )}
              onChange={(value) => context.setDraftValue(value)}
              onAccept={(items) => {
                const value = items[0]?.identity.id;
                if (value) {
                  context.setDraftValue(value);
                  context.commit(value);
                }
              }}
            />
          ) : (
            <GenericMutationControl
              ariaLabel={editorName}
              invalid={context.outcome?.kind === "validation_error"}
              collectionMode="add"
              field={field}
              focusTargetRef={context.focusTargetRef}
              surface="grid"
              testId={workbookGridEditorTestId(
                context.target.rowIdentity.kind === "core_record"
                  ? context.target.rowIdentity.recordId
                  : "unsupported",
                field.fieldKey,
              )}
              value={draftValue}
              onChange={(value) => context.setDraftValue(value)}
            />
          )}
          <FieldGroup data-grid-editor-toolbar="true" aria-label="Cell actions">
            {field.readKind === "boolean" &&
            draftValue !== "true" &&
            draftValue !== "false" ? (
              <span style={{ whiteSpace: "pre-wrap" }}>
                Unfinished value: {JSON.stringify(draftValue)}
              </span>
            ) : null}
            <WorkbookGridDraftFeedback
              drafts={drafts}
              field={field}
              row={(readCurrentRow ?? readRow)(context.row)}
              viewSchemaId={viewSchemaId}
            />
            {field.clearable ? (
              <Button
                tone="secondary"
                onClick={() => context.setDraftValue(null)}
              >
                Clear {field.label}
              </Button>
            ) : null}
            {context.draftValue === null ? <span>Clear when saved</span> : null}
            <Button tone="secondary" onClick={() => context.commit()}>
              Commit
            </Button>
            <Button tone="secondary" onClick={context.cancel}>
              Cancel
            </Button>
          </FieldGroup>
        </>
      );
      return (
        <FieldGroup
          aria-label={`Edit ${field.label}`}
          aria-keyshortcuts="Alt+ArrowDown"
          data-grid-editor-kind={workbookGridEditorKind(field)}
          onKeyDown={commitOnEnter}
        >
          {collaboration === undefined ||
          context.target.rowIdentity.kind !== "core_record" ? (
            content
          ) : (
            <WorkbookEditorPresence
              collaboration={collaboration}
              field={field}
              recordId={context.target.rowIdentity.recordId}
            >
              {content}
            </WorkbookEditorPresence>
          )}
        </FieldGroup>
      );
    },
  };
}

function WorkbookGridDraftFeedback({
  drafts,
  field,
  row,
  viewSchemaId,
}: {
  drafts: WorkbookGridDraftStore;
  field: ViewFieldContract;
  row: WorkbookQueryRow;
  viewSchemaId: string;
}) {
  useSyncExternalStore(drafts.subscribe, drafts.getSnapshot);
  const identity = {
    viewSchemaId,
    recordId: row.record_id,
    fieldKey: field.fieldKey,
  };
  const dependencies =
    viewSchemaId === taskViewId &&
    taskGuardFields.some((key) => key === field.fieldKey)
      ? taskGuardFields
      : [];
  const stale = drafts.staleFields(identity, row, dependencies);
  const draft = drafts.read(identity);
  if (!draft) return null;
  return (
    <span role="status">
      {stale.length
        ? "Saved values changed. Review them before saving this draft. "
        : (draft.validation ?? "Unsaved ")}
      {stale.length ? (
        <Button tone="secondary" onClick={() => drafts.review(identity, row)}>
          Keep draft {field.label}
        </Button>
      ) : null}
    </span>
  );
}

function WorkbookEditorPresence({
  children,
  collaboration,
  field,
  recordId,
}: {
  readonly children: ReactNode;
  readonly collaboration: WorkbookCollaborationCoordinator;
  readonly field: ViewFieldContract;
  readonly recordId: string;
}) {
  useEffect(
    () => collaboration.beginEditingPresence(recordId, field.fieldKey),
    [collaboration, field.fieldKey, recordId],
  );
  useSyncExternalStore(
    collaboration.subscribe,
    collaboration.getSnapshot,
    collaboration.getSnapshot,
  );
  return (
    <WorkbookPresenceCellLayout
      editing
      marker={
        <WorkbookCellPresenceMarker
          fieldKey={field.fieldKey}
          fieldLabel={field.label}
          recordId={recordId}
          presences={collaboration.editingPresenceForCell(
            recordId,
            field.fieldKey,
          )}
        />
      }
    >
      {children}
    </WorkbookPresenceCellLayout>
  );
}

export type WorkbookGridEditorKind =
  | "boolean"
  | "enum"
  | "multiline"
  | "number"
  | "single-line"
  | "stable-reference"
  | "timestamp";

export function workbookGridEditorKind(
  field: ViewFieldContract,
): WorkbookGridEditorKind | null {
  if (!field.gridEditable || field.writeKind !== "direct_value") return null;
  if (field.enumValues && field.enumValues.length > 0) return "enum";
  if (field.readKind === "boolean") return "boolean";
  if (field.readKind === "number") return "number";
  if (field.directReferenceContractId) return "stable-reference";
  if (field.directScalarContractId === "timestamp_instant_v1") {
    return "timestamp";
  }
  if (field.stringContractId === "multiline_body_v1") return "multiline";
  return "single-line";
}
