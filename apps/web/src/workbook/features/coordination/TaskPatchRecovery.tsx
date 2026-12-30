import { useSyncExternalStore } from "react";
import { Button } from "../../../shared/controls/controls";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import type { WorkbookExplicitPatchOwner } from "../../runtime/WorkbookExplicitPatchOwner";
import { taskValue } from "./taskLifecycleModel";

export function TaskPatchRecovery({
  owner,
  rows,
}: {
  readonly owner: WorkbookExplicitPatchOwner;
  readonly rows: readonly WorkbookQueryRow[];
}) {
  const snapshot = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  if (!snapshot.authority || !snapshot.entries.length) return null;
  return (
    <section aria-label="Task changes" style={sectionStyle}>
      {snapshot.entries
        .filter(
          (entry) =>
            entry.intent.viewSchemaId === "cartulary.view.task_requests.v1" &&
            entry.intent.owner !== "party_link" &&
            entry.intent.purpose === "task-lifecycle",
        )
        .filter(
          (entry, index, entries) =>
            entry.phase !== "acknowledged" ||
            entry.reconciliation !== "complete" ||
            !entries
              .slice(index + 1)
              .some(
                (later) =>
                  later.intent.baseline.record_id ===
                  entry.intent.baseline.record_id,
              ),
        )
        .map((entry) => {
          const row = entry.receipt?.row;
          const outside =
            row &&
            entry.reconciliation === "complete" &&
            !rows.some((visible) => visible.record_id === row.record_id);
          return (
            <div key={entry.id} style={entryStyle}>
              <p
                role={entry.failure ? undefined : "status"}
                style={{ margin: 0 }}
              >
                {row
                  ? `Saved ${taskValue(row, "task.title") || "Task"}: ${taskValue(row, "task.status")}.`
                  : entry.phase === "coordinating"
                    ? "Waiting for earlier Task writes and current saved values."
                    : entry.phase === "submitting"
                      ? "Saving Task changes."
                      : entry.phase === "uncertain"
                        ? "The Task change could not be confirmed. The original request is retained; closing this panel does not undo it."
                        : entry.phase === "conflict"
                          ? "Resolve the saved-field conflict. Your complete Task draft is retained."
                          : "The Task change was rejected. Your unsaved draft is retained."}
              </p>
              {row ? (
                <p style={{ margin: 0 }}>
                  Owner:{" "}
                  {row.cells["task.owner_user_id"]?.display_text ?? "none"}.{" "}
                  {taskValue(row, "task.blocked_reason")
                    ? `Blocked reason: ${taskValue(row, "task.blocked_reason")}. `
                    : ""}
                  {taskValue(row, "task.completed_at")
                    ? `Completed: ${taskValue(row, "task.completed_at")}. `
                    : ""}
                  Version {row.row_version}.
                </p>
              ) : null}
              {entry.failure?.kind === "validation"
                ? entry.failure.fields?.map((field) => (
                    <p key={field.field} style={{ margin: 0 }}>
                      {field.message}
                    </p>
                  ))
                : null}
              {row && entry.reconciliation !== "complete" ? (
                <p style={{ margin: 0 }}>
                  {entry.reconciliation === "refreshing"
                    ? "Refreshing the current view."
                    : "The change was saved, but the current view still needs a refresh."}
                </p>
              ) : null}
              {outside ? (
                <p style={{ margin: 0 }}>
                  This Task is no longer in the current view. Your filters are
                  unchanged.
                </p>
              ) : null}
              {entry.phase === "uncertain" ? (
                <Button
                  tone="secondary"
                  size="compact"
                  style={{ justifySelf: "start" }}
                  disabled={!owner.canSubmit()}
                  onClick={() => void owner.replay(entry.id)}
                >
                  Retry original Task change
                </Button>
              ) : null}
              {row && entry.reconciliation === "required" ? (
                <Button
                  tone="secondary"
                  size="compact"
                  style={{ justifySelf: "start" }}
                  onClick={() => void owner.refresh(entry.id)}
                >
                  Refresh Task view
                </Button>
              ) : null}
              {entry.phase === "preparation_failed" ||
              entry.phase === "rejected" ||
              (row && entry.reconciliation === "complete") ? (
                <Button
                  tone="secondary"
                  size="compact"
                  style={{ justifySelf: "start" }}
                  onClick={() => owner.dismiss(entry.id)}
                >
                  Dismiss Task notice
                </Button>
              ) : null}
            </div>
          );
        })}
    </section>
  );
}
const sectionStyle = {
  maxBlockSize: "calc(var(--ct-layout-statusStripHeight) * 5)",
  overflowY: "auto" as const,
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  padding: "var(--ct-spacing-xs)",
  color: "var(--ct-colors-ink)",
  background: "var(--ct-colors-surface-2)",
};
const entryStyle = { display: "grid", gap: "var(--ct-spacing-xs)" };
