import {
  evidenceViewSchemaId,
  getViewContract,
  indicatorsViewSchemaId,
  isRecordReferenceField,
  requireViewContract,
  type ViewContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import type {
  WorkbookProtocolCollectionActions,
  WorkbookProtocolPatchRecordRequest,
} from "../adapters/workbookProtocolTypes";
import { supportedPartyPairs } from "../features/parties/partyLinkModel";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import { stringifyGridValue } from "../utils/workbookValueFormat";
import { normalizeTagLabel } from "./workbookAuthoringValues";
import {
  listWorkbookSurfaceRegistrations,
  requireWorkbookSurfaceRegistration,
} from "./workbookSurfaceRegistration";

export type GenericCollectionMode = "add" | "remove";
type RecordPatchChange = WorkbookProtocolPatchRecordRequest["changes"][number];
const invalidGenericPayloadValue = Symbol("invalid generic payload value");

function isRecord(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

export function normalizeGenericTextValue(value: string): string {
  return value.trim();
}

function normalizeValue(value: string): string {
  return normalizeGenericTextValue(value);
}

export function buildGenericPatchChange(
  field: ViewFieldContract,
  rawValue: string,
  collectionMode: GenericCollectionMode = "add",
  viewSchemaId?: string,
): RecordPatchChange | null {
  if (field.writeKind === "action_payload") {
    const actionPayload = buildGenericCollectionActions(
      viewSchemaId ?? viewSchemaIdForField(field.fieldKey),
      field,
      rawValue,
      collectionMode,
    );
    return actionPayload === null
      ? null
      : { field_key: field.fieldKey, action_payload: actionPayload };
  }
  const value = normalizeValue(rawValue);
  if (value === "" && !field.clearable) {
    return null;
  }
  const payloadValue =
    value === "" && field.clearable
      ? null
      : genericDirectPayloadValue(field, value);
  if (payloadValue === invalidGenericPayloadValue) {
    return null;
  }
  return {
    field_key: field.fieldKey,
    value: payloadValue,
  };
}

function genericDirectPayloadValue(
  field: ViewFieldContract,
  value: string,
): string | number | boolean | typeof invalidGenericPayloadValue {
  if (field.readKind === "number") {
    if (!/^-?\d+$/u.test(value)) {
      return invalidGenericPayloadValue;
    }
    const parsed = Number.parseInt(value, 10);
    return Number.isSafeInteger(parsed) ? parsed : invalidGenericPayloadValue;
  }
  if (field.readKind === "boolean") {
    if (value === "true") {
      return true;
    }
    if (value === "false") {
      return false;
    }
    return invalidGenericPayloadValue;
  }
  if (
    field.directScalarContractId === "timestamp_instant_v1" &&
    !isRFC3339Timestamp(value)
  ) {
    return invalidGenericPayloadValue;
  }
  return value;
}

function isRFC3339Timestamp(value: string): boolean {
  if (
    !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$/u.test(
      value,
    )
  ) {
    return false;
  }
  return !Number.isNaN(Date.parse(value));
}

function buildGenericCollectionActions(
  viewSchemaId: string,
  field: ViewFieldContract,
  rawValue: string,
  mode: GenericCollectionMode,
): WorkbookProtocolCollectionActions | null {
  const actionKind =
    requireWorkbookSurfaceRegistration(viewSchemaId).policy.collectionActions[
      field.fieldKey
    ] ?? "record";
  const tags =
    actionKind === "tag" && mode === "add"
      ? rawValue.split(/\r?\n/u).map(normalizeTagLabel)
      : null;
  if (tags?.some((tag) => tag.error)) return null;
  const tokens = tags
    ? tags.map((tag) => tag.value).filter(Boolean)
    : splitDraftValues(rawValue);
  const actions: Array<WorkbookProtocolCollectionActions["actions"][number]> =
    tokens.map((value) => {
      if (actionKind === "tag") {
        return mode === "remove"
          ? { op: "remove_tag", item_ref: value }
          : { op: "add_tag", tag_name: value };
      }
      if (actionKind === "alias") {
        return mode === "remove"
          ? { op: "remove_alias", item_ref: value }
          : { op: "add_alias", alias_text: value };
      }
      if (actionKind === "party") {
        return mode === "remove"
          ? { op: "remove_party_ref", item_ref: value }
          : { op: "add_party_ref", party_id: value };
      }
      if (actionKind === "risk") {
        return mode === "remove"
          ? { op: "remove_risk_ref", item_ref: value }
          : { op: "add_risk_ref", risk_ref_text: value };
      }
      return mode === "remove"
        ? { op: "remove_record_ref", item_ref: value }
        : { op: "add_record_ref", linked_record_id: value };
    });
  const [firstAction, ...remainingActions] = actions;
  return firstAction === undefined
    ? null
    : {
        actions: [firstAction, ...remainingActions],
        kind: "collection_actions_v1",
      };
}

function viewSchemaIdForField(fieldKey: string): string {
  const registrations = listWorkbookSurfaceRegistrations().filter(
    (entry) => entry.contract.fieldMap[fieldKey] !== undefined,
  );
  if (registrations.length !== 1) {
    throw new Error(
      `Cannot determine workbook policy for field ${fieldKey}; pass view_schema_id explicitly`,
    );
  }
  return registrations[0]?.viewSchemaId ?? "";
}

function splitDraftValues(rawValue: string): string[] {
  return rawValue
    .split(/\r?\n/u)
    .map((value) => normalizeValue(value))
    .filter((value) => value !== "");
}

export function workbookCreateMinimumSatisfied(
  contract: ViewContract,
  draft: Record<string, string>,
): boolean {
  const has = (fieldKey: string) =>
    normalizeValue(draft[fieldKey] ?? "") !== "";
  if (!workbookCreationAvailable(contract)) {
    return false;
  }
  if (
    contract.createInputs.some(
      (input) => input.required && !has(input.inputKey),
    )
  ) {
    return false;
  }
  if (contract.minimumCreateFieldSets.length > 0) {
    return contract.minimumCreateFieldSets.some((fieldSet) =>
      fieldSet.every((fieldKey) => has(fieldKey)),
    );
  }
  if (contract.permitsZeroFieldCreate) {
    return true;
  }
  if (contract.viewSchemaId === evidenceViewSchemaId) {
    return contract.fields.some(
      (field) =>
        field.createWritable &&
        field.fieldKey !== "evidence.collector_party_id" &&
        field.fieldKey !== "evidence.source_party_id" &&
        has(field.fieldKey),
    );
  }
  if (contract.viewSchemaId === indicatorsViewSchemaId) {
    const hasHashAlgorithm = has("indicator.hash_algorithm");
    const hasHashValue = has("indicator.hash_value");
    return (
      has("indicator.indicator_type") &&
      has("indicator.value_kind") &&
      has("indicator.display_value") &&
      hasHashAlgorithm === hasHashValue
    );
  }
  return contract.createInputs.some((input) => has(input.inputKey));
}

export function workbookCreationAvailable(contract: ViewContract): boolean {
  return (
    contract.createCapable &&
    (contract.fields.some((field) => field.createWritable) ||
      contract.createInputs.length > 0)
  );
}

export function initialGenericCreateDraft(
  contract: ViewContract,
  currentUserId: string | null,
): Record<string, string> {
  const draft: Record<string, string> = {};
  const policy = requireWorkbookSurfaceRegistration(
    contract.viewSchemaId,
  ).policy;
  Object.assign(draft, policy.createDefaults);
  for (const input of contract.createInputs) {
    draft[input.inputKey] ??= "";
  }
  for (const field of contract.fields) {
    if (!field.createWritable) {
      continue;
    }
    if (
      currentUserId &&
      policy.currentUserDefaultFields.includes(field.fieldKey)
    ) {
      draft[field.fieldKey] = currentUserId;
    }
  }
  return draft;
}

export function genericContractColumnWidth(field: ViewFieldContract): number {
  if (field.fieldKey.endsWith(".body") || field.fieldKey.endsWith(".summary")) {
    return 320;
  }
  if (
    field.fieldKey.endsWith(".edited_at") ||
    field.fieldKey.endsWith(".updated_at") ||
    field.fieldKey.endsWith(".timestamp_utc")
  ) {
    return 180;
  }
  if (field.readKind === "collection") {
    return 260;
  }
  return field.defaultHidden ? 160 : 220;
}

/** Renderer text and independently readable fragments share fallback precedence. */
export function genericCellPresentation(value: unknown): {
  readonly text: string;
  readonly fragments: readonly string[];
} {
  if (value === null || value === undefined || value === "")
    return { text: "None", fragments: [] };
  if (
    typeof value === "string" ||
    typeof value === "number" ||
    typeof value === "boolean"
  ) {
    const text =
      typeof value === "boolean" ? (value ? "Yes" : "No") : String(value);
    return { text, fragments: [text] };
  }
  if (isRecord(value) && Array.isArray(value.items)) {
    const items = value.items.flatMap((item) => {
      const presentation = collectionItemPresentation(item);
      return presentation ? [presentation] : [];
    });
    return {
      text: items.length ? items.map((item) => item.text).join(", ") : "None",
      fragments: items.filter((item) => item.readable).map((item) => item.text),
    };
  }
  return { text: JSON.stringify(value), fragments: [] };
}
export function genericCellLabel(value: unknown): string {
  return genericCellPresentation(value).text;
}

/**
 * The label of one cell. A single record reference reads as the label of the
 * record it names and never as an identifier; when that record is not
 * available the cell says so.
 */
export function genericCellLabelForCell(
  surface: string,
  fieldKey: string,
  cell: { readonly value: unknown; readonly display_text?: string } | undefined,
): string {
  const field = getViewContract(surface)?.fieldMap[fieldKey];
  const value = cell?.value;
  if (
    field &&
    isRecordReferenceField(field) &&
    typeof value === "string" &&
    value !== ""
  )
    return cell?.display_text ?? "Unavailable record";
  return genericCellLabelForField(surface, fieldKey, value);
}

export function genericCellLabelForField(
  surface: string,
  fieldKey: string,
  value: unknown,
): string {
  if (
    requireWorkbookSurfaceRegistration(surface).policy.ownerBindings.includes(
      "evidence_lifecycle",
    ) &&
    fieldKey === "evidence.storage_ref" &&
    typeof value === "string" &&
    /^object:\/\/[0-9a-f-]+$/iu.test(value.trim())
  ) {
    return "Managed object";
  }
  return genericCellLabel(value);
}

function collectionItemPresentation(
  item: unknown,
): { text: string; readable: boolean } | null {
  if (!isRecord(item)) return null;
  const keys = [
    "display_text",
    "alias_text",
    "tag_name",
    "raw_text",
    "linked_record_id",
    "record_id",
    "item_ref",
  ];
  const key = keys.find(
    (key) => typeof item[key] === "string" && item[key].trim() !== "",
  );
  return key
    ? { text: String(item[key]), readable: keys.indexOf(key) < 4 }
    : null;
}
export function genericCreateMinimumMessage(contract: ViewContract): string {
  if (contract.viewSchemaId === evidenceViewSchemaId) {
    return "Evidence needs at least one user-entered evidence value or a finalized attachment.";
  }
  if (contract.viewSchemaId === indicatorsViewSchemaId) {
    return "Indicator Type, Value Kind, and Display Value are required; Hash Algorithm and Hash Value must be supplied together.";
  }
  const alternatives = contract.minimumCreateFieldSets.map((fieldSet) =>
    fieldSet
      .map((fieldKey) => contract.fieldMap[fieldKey]?.label ?? fieldKey)
      .join(" and "),
  );
  if (alternatives.length === 0) {
    const requiredInputs = contract.createInputs
      .filter((input) => input.required)
      .map((input) => humanizeCreateInputKey(input.inputKey));
    if (requiredInputs.length > 0) {
      return `${requiredInputs.join(" and ")} is required.`;
    }
    return "Creation is not available for this view.";
  }
  return alternatives.length === 1
    ? `${alternatives[0]} is required.`
    : `One of ${alternatives.join(" or ")} is required.`;
}

function humanizeCreateInputKey(inputKey: string): string {
  const localName = inputKey.split(".").at(-1) ?? inputKey;
  return localName
    .split("_")
    .filter((part) => part !== "")
    .map((part) => `${part[0]?.toUpperCase() ?? ""}${part.slice(1)}`)
    .join(" ");
}

export function genericReferenceOptionsFromRows(
  viewSchemaId: string,
  rows: WorkbookQueryRow[],
) {
  return rows.map((row) => ({
    recordId: row.record_id,
    label: genericRowLabel(requireViewContract(viewSchemaId), row),
    viewSchemaId,
  }));
}

export const partyLinkPairsForContract = supportedPartyPairs;

export function extractEmailFromPartyText(value: string): string | null {
  const match = value.match(/[^\s<>@]+@[^\s<>@]+/u);
  return match?.[0] ?? null;
}

export function genericRowLabel(
  contract: ViewContract,
  row: WorkbookQueryRow,
): string {
  const humanLabel = genericPreferredRowLabel(contract, row);
  return humanLabel === null
    ? row.record_id
    : `${humanLabel} (${row.record_id})`;
}

export function genericInspectorRowLabel(
  contract: ViewContract,
  row: WorkbookQueryRow,
): string {
  return (
    genericPreferredRowLabel(contract, row) ?? `Selected ${contract.title} row`
  );
}

/**
 * A row's name inside a sentence about it: its own text, shortened, or its
 * sheet when the row is unknown or blank. Never an identifier.
 */
export function workbookRowName(
  contract: ViewContract,
  row: WorkbookQueryRow | null,
): string {
  const label = row === null ? null : genericPreferredRowLabel(contract, row);
  if (label === null) return `${contract.title} row`;
  const characters = Array.from(label);
  return characters.length <= 80
    ? label
    : `${characters.slice(0, 79).join("")}…`;
}

function genericPreferredRowLabel(
  contract: ViewContract,
  row: WorkbookQueryRow,
): string | null {
  const preferredFieldKeys = [
    "timeline.activity_synopsis_text",
    "host.display_name",
    "host.hostname",
    "identity.display_name",
    "identity.upn",
    "indicator.display_value",
    "party.display_name",
    "task.title",
    "decision.summary",
    "evidence.title",
    "evidence.storage_ref",
    "assessment.rationale",
    "note.title",
    "note.body",
    "comm_log.summary",
    "handoff.current_state_summary",
    "status_review.current_state_summary",
    "lesson.summary",
    "finding.statement",
    "investigative_query.purpose",
    "investigative_query.query_text",
    "forensic_keyword.pattern",
  ];
  for (const fieldKey of preferredFieldKeys) {
    if (!contract.fieldMap[fieldKey]) {
      continue;
    }
    const label = stringifyGridValue(row.cells[fieldKey]?.value).trim();
    if (label !== "") {
      return label;
    }
  }
  return null;
}

export function genericCollectionSupportsRemove(_fieldKey: string): boolean {
  return true;
}

export function genericCollectionItems(
  row: WorkbookQueryRow,
  fieldKey: string,
): Array<{ itemRef: string; displayText: string }> {
  const value = row.cells[fieldKey]?.value;
  if (!isRecord(value)) {
    return [];
  }
  const rawItems = value.items;
  if (!Array.isArray(rawItems)) {
    return [];
  }
  return rawItems.flatMap((item) => {
    if (!isRecord(item)) {
      return [];
    }
    const raw = item;
    const itemRef = typeof raw.item_ref === "string" ? raw.item_ref : "";
    if (itemRef === "") {
      return [];
    }
    const displayText =
      typeof raw.display_text === "string" && raw.display_text.trim() !== ""
        ? raw.display_text
        : itemRef;
    return [{ itemRef, displayText }];
  });
}

export function isMultilineGenericField(field: ViewFieldContract): boolean {
  return (
    field.stringContractId === "multiline_body_v1" ||
    field.fieldKey.endsWith(".body") ||
    field.fieldKey.endsWith(".notes") ||
    field.fieldKey.endsWith(".rationale") ||
    field.fieldKey.endsWith("_summary") ||
    field.fieldKey.endsWith(".details")
  );
}

function genericErrorReason(
  error: Readonly<Record<string, unknown>>,
): string | null {
  const details = error.details;
  if (!isRecord(details)) return null;
  const reason = details.reason_code;
  return typeof reason === "string" ? reason : null;
}

function genericErrorRecord(payload: unknown): Record<string, unknown> | null {
  if (!isRecord(payload)) return null;
  return isRecord(payload.error) ? payload.error : null;
}

function parseGenericErrorBase(payload: unknown): string {
  const error = genericErrorRecord(payload);
  if (error === null) return "Request failed.";
  const code = error.code;
  if (typeof code === "string") {
    const reason = genericErrorReason(error);
    return reason === null ? code : `${code}: ${reason}`;
  }
  return typeof error.message === "string" ? error.message : "Request failed.";
}

export function parseMutationError(payload: unknown): string {
  const base = parseGenericErrorBase(payload);
  if (!payload || typeof payload !== "object" || !("error" in payload)) {
    return base;
  }
  const error = payload.error;
  if (!error || typeof error !== "object" || !("conflict" in error)) {
    return base;
  }
  const conflict = error.conflict;
  if (!conflict || typeof conflict !== "object") {
    return base;
  }
  const fieldKey =
    "field_key" in conflict && typeof conflict.field_key === "string"
      ? conflict.field_key
      : null;
  return fieldKey ? `${base}: ${fieldKey}` : base;
}

export function enumValuesFor(
  contract: ViewContract,
  fieldKey: string,
  fallback: readonly string[],
): readonly string[] {
  return contract.fieldMap[fieldKey]?.enumValues ?? fallback;
}
