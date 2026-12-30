import { requireViewContract } from "@cartulary/view-contracts";
import { useMemo, useSyncExternalStore } from "react";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import type { WorkbookExplicitPatchOwner } from "../runtime/WorkbookExplicitPatchOwner";
import type { WorkbookInspectorAttention } from "./presentation/workbookInspectorPresentationModel";
import {
  type InspectorEditIdentity,
  inspectorEditKey,
  type WorkbookInspectorDraftStore,
} from "./WorkbookInspectorDraftStore";

export function useWorkbookInspectorOrdinaryAttention(
  drafts: WorkbookInspectorDraftStore,
  patches: WorkbookExplicitPatchOwner,
  viewSchemaId: string,
  row: WorkbookQueryRow | null,
  reviewRequiredFor?: (identity: InspectorEditIdentity) => boolean,
): readonly WorkbookInspectorAttention[] {
  const observation = useMemo(() => {
    let previous = ordinaryAttentionScope(drafts, patches, viewSchemaId, row);
    return {
      subscribe: (listener: () => void) => {
        const unwatchDrafts = drafts.subscribe(listener);
        const unwatchPatches = patches.subscribe(listener);
        return () => {
          unwatchDrafts();
          unwatchPatches();
        };
      },
      getSnapshot: () => {
        const next = ordinaryAttentionScope(drafts, patches, viewSchemaId, row);
        if (!sameAttentionScope(previous, next)) previous = next;
        return previous;
      },
    };
  }, [drafts, patches, viewSchemaId, row]);
  useSyncExternalStore(observation.subscribe, observation.getSnapshot);
  return workbookInspectorOrdinaryAttention(
    drafts,
    patches,
    viewSchemaId,
    row,
    reviewRequiredFor,
  );
}

// Observe the selected record's immutable owner facts. An unrelated record's
// publication must neither invalidate this presentation nor stale its actions.
function ordinaryAttentionScope(
  drafts: WorkbookInspectorDraftStore,
  patches: WorkbookExplicitPatchOwner,
  viewSchemaId: string,
  row: WorkbookQueryRow | null,
) {
  const snapshot = patches.getSnapshot();
  const operations = snapshot.entries.filter(
    (entry) =>
      entry.intent.viewSchemaId === viewSchemaId &&
      entry.intent.baseline.record_id === row?.record_id,
  );
  return {
    authority: snapshot.authority,
    draftAuthority: drafts.getAuthorityGeneration(),
    drafts: row ? drafts.readRecord(viewSchemaId, row.record_id) : [],
    operations,
    // Whether an attached editor presents each operation. An editor attaches
    // and detaches without changing the operation itself.
    presented: operations.map((entry) => patches.resultIsAttached(entry)),
  };
}
function sameAttentionScope(
  left: ReturnType<typeof ordinaryAttentionScope>,
  right: ReturnType<typeof ordinaryAttentionScope>,
) {
  return (
    left.authority === right.authority &&
    left.draftAuthority === right.draftAuthority &&
    left.drafts.length === right.drafts.length &&
    left.drafts.every((draft, index) => draft === right.drafts[index]) &&
    left.operations.length === right.operations.length &&
    left.operations.every(
      (entry, index) =>
        entry === right.operations[index] &&
        left.presented[index] === right.presented[index],
    )
  );
}

/**
 * Immutable projection of existing owners; this adapter holds no work or
 * requests.
 *
 * While a field's editor is attached, that editor presents the field's draft,
 * its write in flight and the write's outcome, so none of them is listed
 * here (Design §12.7). Each is listed once its editor detaches with the work
 * unfinished.
 */
export function workbookInspectorOrdinaryAttention(
  drafts: WorkbookInspectorDraftStore,
  patches: WorkbookExplicitPatchOwner,
  viewSchemaId: string,
  row: WorkbookQueryRow | null,
  reviewRequiredFor?: (identity: InspectorEditIdentity) => boolean,
): readonly WorkbookInspectorAttention[] {
  if (!row) return [];
  const scope = ordinaryAttentionScope(drafts, patches, viewSchemaId, row);
  const patchSnapshot = patches.getSnapshot();
  const contract = requireViewContract(viewSchemaId);
  const current = () =>
    sameAttentionScope(
      scope,
      ordinaryAttentionScope(drafts, patches, viewSchemaId, row),
    );
  const destination =
    (fieldKey: string | undefined) => (section: HTMLElement) =>
      [
        ...section.querySelectorAll<HTMLElement>(
          "[data-inspector-saved-field]",
        ),
      ].find((element) => element.dataset.inspectorSavedField === fieldKey) ??
      null;
  const unfinished = patchSnapshot.entries.filter(
    (entry) =>
      entry.intent.viewSchemaId === viewSchemaId &&
      entry.intent.baseline.record_id === row.record_id &&
      !(entry.receipt && entry.reconciliation === "complete") &&
      entry.intent.owner !== "party_link" &&
      entry.intent.purpose !== "task-lifecycle",
  );
  const operations = unfinished.filter(
    (entry) => !patches.resultIsAttached(entry),
  );
  const operationEntries: WorkbookInspectorAttention[] = operations.map(
    (entry, order) => {
      const category = entry.receipt
        ? "refresh"
        : entry.phase === "uncertain"
          ? "uncertain"
          : entry.phase === "conflict"
            ? "review"
            : entry.phase === "submitting" || entry.phase === "coordinating"
              ? "in_progress"
              : "failure";
      const labels = {
        refresh: "Saved change needs refresh",
        uncertain: "Change with unknown outcome",
        review: "Change needs review",
        in_progress: "Saving change",
        failure: "Change was not accepted",
      };
      return {
        workId: `explicit-patch:${entry.id}`,
        viewSchemaId,
        recordId: row.record_id,
        panel:
          entry.intent.recoveryDestination &&
          "panel" in entry.intent.recoveryDestination
            ? entry.intent.recoveryDestination.panel
            : "details",
        category,
        label: `${labels[category]}: ${entry.intent.operationLabel ?? entry.intent.changes.map((change) => contract.fieldMap[change.field_key]?.label ?? "original field").join(", ")}`,
        order,
        outcomeIdentity: entry.id,
        isCurrent: () => current() && patchSnapshot.authority !== null,
        destination:
          entry.intent.recoveryDestination?.kind === "region" &&
          entry.intent.recoveryDestination.panel === "relationships"
            ? (section: HTMLElement) =>
                [
                  ...section.querySelectorAll<HTMLElement>(
                    "[data-inspector-collection]",
                  ),
                ].find(
                  (element) =>
                    element.dataset.inspectorCollection ===
                    entry.intent.changes[0]?.field_key,
                ) ?? null
            : destination(entry.intent.changes[0]?.field_key),
      };
    },
  );
  const draftEntries: WorkbookInspectorAttention[] = drafts
    .readRecord(viewSchemaId, row.record_id)
    // A captured authoring revision and its operation are one obligation. Newer
    // authoring has another owner-issued revision even when its text is equal.
    .filter(
      (draft) =>
        draft.attachment === null &&
        !unfinished.some(
          (operation) => operation.intent.authoringRevision === draft.revision,
        ),
    )
    .map((draft, order) => {
      const reviewRequired =
        reviewRequiredFor?.(draft.identity) ??
        drafts.staleFields(draft.identity, row, [draft.identity.fieldKey])
          .length > 0;
      return {
        workId: `ordinary-draft:${inspectorEditKey(draft.identity)}`,
        viewSchemaId,
        recordId: row.record_id,
        category: reviewRequired ? "review" : "draft",
        label: `${reviewRequired ? "Draft needs review" : "Unsaved draft"}: ${contract.fieldMap[draft.identity.fieldKey]?.label ?? "original field"}`,
        order: operations.length + order,
        isCurrent: () =>
          current() && drafts.read(draft.identity)?.revision === draft.revision,
        destination: destination(draft.identity.fieldKey),
      };
    });
  return [...operationEntries, ...draftEntries];
}
