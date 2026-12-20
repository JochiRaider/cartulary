import { listViewContracts } from "@cartulary/view-contracts";
import type {
  RecordHistoryData,
  RecordHistoryItem,
} from "../adapters/workbookHistoryResponse";
import type { RecordHistoryRollbackAction } from "../history/workbookHistoryItem";

import type {
  WorkbookHistoryEventPresentation,
  WorkbookInspectorTechnicalField,
} from "./presentation/workbookInspectorPresentationModel";

export function workbookHistoryEventPresentation(
  item: RecordHistoryItem,
  actorLabel?: string,
  linkLabel?: string,
): WorkbookHistoryEventPresentation {
  const units = item.diff_summary.units.map((unit) => ({
    key: unit.unit_ref,
    title: historyUnitTitle(unit),
    recordIds: unit.record_ids,
    changes: unit.changes.map((change) => {
      const identifier =
        unit.kind === "link"
          ? linkIdentifiers.get(change.field_key)
          : undefined;
      return {
        fieldKey: change.field_key,
        label: identifier ?? historyFieldLabel(change.field_key),
        identifier: identifier !== undefined,
        layout: historyValueLayout(change.field_key),
        before: change.before,
        after: change.after,
      };
    }),
  }));
  return {
    binding: {
      actorId: item.actor_user_id,
      changeSetId: item.change_set_id,
      operation: item.operation,
      revision: item.revision_no ?? null,
    },
    actorLabel:
      actorLabel?.trim() ||
      `Identifier ${item.source_actor_id ?? item.actor_user_id}`,
    committedAt: item.committed_at,
    key: item.history_item_ref,
    linkLabel,
    operationContext: historyOperationContext(item),
    summary:
      units.length === 1
        ? (units[0]?.title ?? "Record changed") +
          (linkLabel ? ` · ${linkLabel}` : "")
        : `${units.length} changes: ${[...new Set(item.diff_summary.units.map((unit) => historyKindLabel[unit.kind]))].join(", ")}`,
    summaryUnitKey: units.length === 1 ? (units[0]?.key ?? null) : null,
    units,
    technicalFields: workbookHistoryTechnicalFields(item),
  };
}

type HistoryUnit = RecordHistoryItem["diff_summary"]["units"][number];

const linkIdentifiers = new Map([
  ["link.field_key", "Field key"],
  ["link.src_record_id", "Source record ID"],
  ["link.dst_record_id", "Destination record ID"],
  ["link.record_link_id", "Link ID"],
  ["link.owner_user_id", "Owner user ID"],
]);

// Local reading aids only. Number each distinct opposite endpoint on first
// encounter so an appended page cannot renumber the already loaded links.
export function workbookHistoryLinkLabels({
  items,
  record_id,
}: Pick<RecordHistoryData, "items" | "record_id">): ReadonlyMap<
  string,
  string
> {
  const sources = new Map<string, number>();
  const destinations = new Map<string, number>();
  const labels = new Map<string, string>();
  for (const item of items) {
    const { units } = item.diff_summary;
    const unit = units[0];
    if (units.length !== 1 || unit.kind !== "link") continue;
    const side = historySide(unit);
    const source = historyText(unit, "link.src_record_id", side);
    const destination = historyText(unit, "link.dst_record_id", side);
    if (source !== record_id && destination !== record_id) continue;
    const outgoing = source === record_id;
    const other = outgoing ? destination : source;
    if (!other?.trim() || other === record_id) continue;
    const positions = outgoing ? destinations : sources;
    const position = positions.get(other) ?? positions.size + 1;
    positions.set(other, position);
    labels.set(
      item.history_item_ref,
      `${outgoing ? "Destination" : "Source"} ${position}`,
    );
  }
  return labels;
}

// A single unit already names its operation. A corrective command describes
// why the transition occurred, independently of the transition itself.
function historyOperationContext(item: RecordHistoryItem): string | null {
  if (item.operation === "row_restore") return "Row fields restored";
  if (item.operation.startsWith("rollback")) return "Reversed";
  const { units } = item.diff_summary;
  if (units.length === 1) return null;
  return units.some((unit) => unit.operation === "merge")
    ? "Merged"
    : historyOperationText(units[0].operation);
}

const historyKindLabel = {
  field: "Field",
  link: "Link",
  mention: "Mention",
  tag: "Tag",
  evidence_association: "Evidence association",
  capture_state: "Capture state",
  record: "Record",
  entity_identifier: "Entity identifier",
  indicator_observation: "Indicator observation",
  indicator_interval: "Indicator interval",
} satisfies Record<HistoryUnit["kind"], string>;

function historyOperationText(operation: HistoryUnit["operation"]): string {
  return {
    create: "Created",
    update: "Updated",
    delete: "Deleted",
    restore: "Restored",
    add: "Added",
    remove: "Removed",
    merge: "Merged",
  }[operation];
}

const linkLabels = new Map([
  ["references_artifact", "Artifact reference"],
  ["references_record", "Record reference"],
  ["references_indicator", "Indicator reference"],
  ["observed_on_host", "Host observation"],
  ["observed_as_identity", "Identity observation"],
  ["attached_evidence", "Evidence association"],
  ["derived_from", "Derivation link"],
  ["merged_into", "Merge link"],
  ["supported_by", "Supporting link"],
  ["supersedes", "Supersession link"],
]);

function historyText(
  unit: HistoryUnit,
  key: string,
  side: "before" | "after",
): string | undefined {
  const value = unit.changes.find((change) => change.field_key === key)?.[side];
  return value?.state === "present" && typeof value.value === "string"
    ? value.value
    : undefined;
}

function historySide(unit: HistoryUnit) {
  return unit.operation === "remove" || unit.operation === "delete"
    ? "before"
    : "after";
}

function historyUnitTitle(unit: HistoryUnit): string {
  const { kind, operation } = unit;
  const side = historySide(unit);
  let label = historyKindLabel[kind];
  if (kind === "field" && unit.changes[0]) {
    label = historyFieldLabel(unit.changes[0].field_key);
  } else if (kind === "link") {
    const type = historyText(unit, "link.link_type", side);
    if (type) label = linkLabels.get(type) ?? label;
    const field = historyText(unit, "link.field_key", side);
    if (field && historyFields.has(field))
      return `${label} ${historyOperationText(operation).toLowerCase()} in ${historyFieldLabel(field)}`;
  } else if (kind === "tag") {
    const tag = historyText(unit, "tag.tag_name", side);
    if (tag?.trim()) label = `Tag “${tag}”`;
  } else if (kind === "mention") {
    const entity = historyText(unit, "mention.entity_type", side);
    if (entity === "identity") label = "Identity mention";
    if (entity === "host") label = "Host mention";
    const before = historyText(unit, "mention.resolution_status", "before");
    const after = historyText(unit, "mention.resolution_status", "after");
    if (operation === "update" && before && before !== after) {
      if (after === "resolved" || after === "dismissed")
        return `${label} ${after}`;
      if (after === "unresolved") return `${label} marked unresolved`;
    }
  } else if (kind === "capture_state" && operation === "update") {
    const state = historyText(unit, "timeline.capture_state", "after");
    if (
      state &&
      ["rough", "enriched", "reviewed", "superseded"].includes(state)
    )
      return `Capture state changed to ${state}`;
  }
  return `${label} ${historyOperationText(operation).toLowerCase()}`;
}

function historyFieldLabel(fieldKey: string): string {
  const member = fieldKey.split(".").at(-1) ?? fieldKey;
  const text = member.replaceAll("_", " ");
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export function workbookHistoryRollbackLabel(
  action: RecordHistoryRollbackAction,
): string {
  if (action === "history_entry") return "Reverse history entry";
  if (action === "change_set") return "Reverse change set";
  return "Restore row fields";
}

export function workbookHistoryPendingTechnicalFields({
  recordId,
  rowVersion,
}: {
  readonly recordId: string;
  readonly rowVersion: number | null;
}): readonly WorkbookInspectorTechnicalField[] {
  return [
    { label: "Record ID", value: recordId },
    {
      label: "Row version",
      value: rowVersion === null ? "unknown" : String(rowVersion),
    },
  ];
}

function workbookHistoryTechnicalFields(
  item: RecordHistoryItem,
): readonly WorkbookInspectorTechnicalField[] {
  return [
    { label: "Actor ID", value: item.actor_user_id },
    ...(item.source_actor_id
      ? [{ label: "Source actor ID", value: item.source_actor_id }]
      : []),
    { label: "Source operation", value: item.operation },
    { label: "History reference", value: item.history_item_ref },
    { label: "Change set ID", value: item.change_set_id },
    ...(item.history_entry_ref === undefined
      ? []
      : [{ label: "History entry", value: item.history_entry_ref }]),
    ...(item.revision_no === undefined
      ? []
      : [{ label: "Revision", value: String(item.revision_no) }]),
  ];
}

const historyFields = new Map(
  listViewContracts().flatMap((contract) =>
    contract.fields.map((field) => [field.fieldKey, field] as const),
  ),
);
function historyValueLayout(key: string): "scalar" | "stacked" {
  const field = historyFields.get(key);
  if (
    !field ||
    [
      "multiline_body_v1",
      "reason_note_v1",
      "timeline_visible_text_v1",
    ].includes(field.stringContractId ?? "")
  )
    return "stacked";
  return ["text", "timestamp", "date", "number", "boolean", "enum"].includes(
    field.readKind,
  )
    ? "scalar"
    : "stacked";
}
