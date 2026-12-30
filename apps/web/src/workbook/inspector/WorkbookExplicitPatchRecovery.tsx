import { requireViewContract } from "@cartulary/view-contracts";
import { useId, useLayoutEffect, useMemo, useSyncExternalStore } from "react";
import { Button, IconButton } from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { genericInspectorRowLabel } from "../models/genericWorkbookModel";
import type { WorkbookExplicitPatchOwner } from "../runtime/WorkbookExplicitPatchOwner";
import { WorkbookInspectorNoticeView } from "./presentation/WorkbookInspectorFeedback";
import { workbookInspectorErrorPresentation } from "./workbookInspectorErrorModel";

/** Surface-local recovery remains reachable after the originating inspector closes. */
export function WorkbookExplicitPatchRecovery({
  owner,
  viewSchemaId,
  recordId,
  fieldKey,
  includeInitialFailures = false,
}: {
  owner: WorkbookExplicitPatchOwner;
  viewSchemaId: string;
  recordId?: string;
  fieldKey?: string;
  includeInitialFailures?: boolean;
}) {
  const read = useMemo(() => {
    let previous:
      | {
          authority: ReturnType<typeof owner.getSnapshot>["authority"];
          entries: ReturnType<typeof owner.getSnapshot>["entries"];
        }
      | undefined;
    return () => {
      const snapshot = owner.getSnapshot();
      const entries = snapshot.entries.filter(
        (entry) =>
          entry.intent.viewSchemaId === viewSchemaId &&
          (recordId !== undefined || !owner.resultIsAttached(entry)) &&
          (recordId === undefined ||
            includeInitialFailures ||
            owner.hasRecoveryAttempt(entry.id) ||
            (entry.phase !== "rejected" &&
              entry.phase !== "preparation_failed")) &&
          (recordId === undefined ||
            entry.intent.baseline.record_id === recordId) &&
          (fieldKey === undefined ||
            entry.intent.changes.some(
              (change) => change.field_key === fieldKey,
            )) &&
          entry.intent.owner !== "party_link" &&
          entry.intent.purpose !== "task-lifecycle",
      );
      if (
        previous?.authority === snapshot.authority &&
        previous.entries.length === entries.length &&
        entries.every((entry, index) => entry === previous?.entries[index])
      )
        return previous;
      previous = { authority: snapshot.authority, entries };
      return previous;
    };
  }, [owner, viewSchemaId, recordId, fieldKey, includeInitialFailures]);
  const snapshot = useSyncExternalStore(owner.subscribe, read);
  const attachment = useId();
  useLayoutEffect(
    () =>
      recordId && fieldKey
        ? owner.attachInspectorResult(
            attachment,
            viewSchemaId,
            recordId,
            fieldKey,
          )
        : undefined,
    [owner, attachment, viewSchemaId, recordId, fieldKey],
  );
  const entries = snapshot.entries;
  if (!snapshot.authority || !entries.length) return null;
  const contract = requireViewContract(viewSchemaId);
  // At its field a notice states the outcome and offers its commands. The
  // row names the record and the field, so the notice repeats neither, and
  // its commands keep the field in their accessible names (Design §12.7).
  const atField = recordId !== undefined && !!fieldKey;
  const fieldLabel = fieldKey
    ? (contract.fieldMap[fieldKey]?.label ?? "Field")
    : "Field";
  const commandName = (command: string) =>
    atField ? `${command}: ${fieldLabel}` : undefined;
  return (
    <section
      aria-label="Inspector changes"
      style={{
        display: "grid",
        gap: "var(--ct-spacing-xs)",
        maxBlockSize: "calc(var(--ct-layout-statusStripHeight) * 5)",
        overflowY: "auto",
        padding: "var(--ct-spacing-xs)",
      }}
    >
      {entries.map((entry) => {
        const state = entry.receipt
          ? entry.reconciliation === "complete"
            ? "Change saved."
            : "The change was saved. The view still needs a refresh."
          : entry.phase === "uncertain"
            ? "The outcome is unknown. Choose Send again to check it."
            : entry.phase === "coordinating"
              ? "Waiting for earlier changes to finish…"
              : entry.phase === "submitting"
                ? "Saving changes…"
                : entry.phase === "conflict"
                  ? "Review the conflict on the saved field. Your draft is kept."
                  : "The change was not accepted. Your draft is kept.";
        const subject = atField
          ? (entry.intent.operationLabel ?? null)
          : `${genericInspectorRowLabel(contract, entry.intent.baseline)} — ${
              entry.intent.operationLabel ??
              entry.intent.changes
                .map(
                  (change) =>
                    contract.fieldMap[change.field_key]?.label ?? "Field",
                )
                .join(", ")
            }`;
        // The state is said once. The notice's message says it, unless a
        // failure takes the message to give its reason.
        const line = entry.failure
          ? [subject, state].filter((part) => part !== null)
          : subject === null
            ? []
            : [subject];
        return (
          <div
            key={entry.id}
            data-row-version={entry.receipt?.row.row_version}
            // At its field the outcome and its commands share a line, and
            // wrap where one line does not hold them.
            style={
              atField
                ? {
                    display: "flex",
                    flexWrap: "wrap",
                    alignItems: "center",
                    gap: "var(--ct-spacing-xs)",
                  }
                : undefined
            }
          >
            {line.length ? (
              <p style={{ margin: 0 }}>{line.join(": ")}</p>
            ) : null}
            <WorkbookInspectorNoticeView
              consume={owner.inspectorNotices.consume}
              messageStyle={atField ? { margin: 0 } : undefined}
              notice={owner.inspectorNotice(
                entry,
                entry.failure
                  ? {
                      kind: "error",
                      error: workbookInspectorErrorPresentation(entry.failure),
                    }
                  : {
                      kind: "message",
                      announcement: "none",
                      message: state,
                    },
              )}
            />
            {entry.phase === "uncertain" ? (
              <Button
                tone="secondary"
                type="button"
                aria-label={commandName("Send again")}
                disabled={!owner.canSubmit()}
                onClick={() => void owner.replay(entry.id)}
              >
                Send again
              </Button>
            ) : null}
            {entry.receipt && entry.reconciliation === "required" ? (
              <Button
                tone="secondary"
                type="button"
                aria-label={commandName("Refresh saved change")}
                onClick={() => void owner.refresh(entry.id)}
              >
                Refresh saved change
              </Button>
            ) : null}
            {entry.phase === "preparation_failed" ||
            entry.phase === "rejected" ||
            (entry.receipt && entry.reconciliation === "complete") ? (
              atField ? (
                // An icon target, as the row's own Copy and Edit are, so the
                // outcome and its dismiss command share the value's line.
                <IconButton
                  type="button"
                  label={`Dismiss change notice: ${fieldLabel}`}
                  onClick={() => owner.dismiss(entry.id)}
                >
                  <Icon id="close" />
                </IconButton>
              ) : (
                <Button
                  tone="secondary"
                  type="button"
                  onClick={() => owner.dismiss(entry.id)}
                >
                  Dismiss change notice
                </Button>
              )
            ) : null}
          </div>
        );
      })}
    </section>
  );
}
