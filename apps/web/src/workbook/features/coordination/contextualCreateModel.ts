import {
  decisionsViewSchemaId,
  getReferenceFieldContract,
  getViewContract,
  type InspectorFeatureGroup,
  taskRequestsViewSchemaId,
  type ViewContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import type { SheetRef } from "../../../shared/sheetRef";
import type { WorkbookProtocolCreateViewRowRequest } from "../../adapters/workbookProtocolTypes";
import { relatedCreationFlow } from "../../inspector/inspectorCapabilityResolver";
import { buildInspectorRelatedRecordDraft } from "../../inspector/inspectorRelatedRecordModel";
import type { WorkbookInspectorLiveRowBinding } from "../../inspector/workbookInspectorSubject";
import {
  buildGenericPatchChange,
  workbookCreateMinimumSatisfied,
  workbookCreationAvailable,
} from "../../models/genericWorkbookModel";
import { decodeCreateViewRowRequest } from "../../models/workbookRequestDecoders";
import type { WorkbookMutationAuthority } from "../../mutations/workbookMutationAuthority";
import { freezeWorkbookValue as freezeContextualCreate } from "../../utils/freezeWorkbookValue";
import { initialCoordinationCreateErrors } from "./initialCoordinationCreateRules";

export { freezeWorkbookValue as freezeContextualCreate } from "../../utils/freezeWorkbookValue";

/** A creation command the contextual form owns (see `relatedCreationFlow`). */
export function isContextualCreateFeature(
  feature: InspectorFeatureGroup,
): boolean {
  return relatedCreationFlow(feature) === "contextual";
}
/** Protected source text must come from the owner's current observation. */
export function contextualCreateSourceLabel(label: string | null): string {
  return label ?? "Original source needs review";
}
/** Values a fresh draft starts with, by target surface. */
const initialContextualValues: Readonly<
  Record<string, Readonly<Record<string, string>>>
> = {
  [taskRequestsViewSchemaId]: {
    "task.status": "open",
    "task.priority": "normal",
  },
  [decisionsViewSchemaId]: { "decision.status": "proposed" },
};
export type ContextualCreateDraft = Readonly<{
  id: number;
  revision: number;
  actorId: string;
  incidentId: string;
  source: {
    readonly recordId: string;
    readonly viewSchemaId: string;
    readonly rowVersion: number;
  };
  presentation: {
    readonly sheetRef: SheetRef;
    readonly label: string;
    readonly surfaceLabel: string;
  };
  feature: InspectorFeatureGroup;
  target: ViewContract;
  seeds: Readonly<Record<string, string>>;
  values: Readonly<Record<string, string>>;
  labels: Readonly<Record<string, string>>;
}>;

export function contextualCreateDraft(
  id: number,
  authority: WorkbookMutationAuthority,
  subject: WorkbookInspectorLiveRowBinding,
  feature: InspectorFeatureGroup,
  sheetRef: SheetRef,
): ContextualCreateDraft | null {
  if (!isContextualCreateFeature(feature)) return null;
  const source = getViewContract(subject.subject.viewSchemaId);
  const declared = source?.inspectorConfig.featureGroups.find(
    (group) => group.featureGroupKey === feature.featureGroupKey,
  );
  const target = getViewContract(feature.routeBinding.targetViewSchemaId ?? "");
  if (
    !declared ||
    !target ||
    JSON.stringify(declared) !== JSON.stringify(feature) ||
    !workbookCreationAvailable(target) ||
    feature.seedBindings.some(
      (binding) =>
        !binding.targetFieldKey ||
        !target.fieldMap[binding.targetFieldKey]?.createWritable,
    )
  )
    return null;
  const result = buildInspectorRelatedRecordDraft({
    currentUserId: authority.actorId,
    featureGroup: declared,
    subject,
    targetContract: target,
  });
  if (result.kind !== "ready") return null;
  const values = { ...result.draft };
  for (const [key, value] of Object.entries(
    initialContextualValues[target.viewSchemaId] ?? {},
  ))
    values[key] ||= value;
  return freezeContextualCreate({
    id,
    revision: 0,
    actorId: authority.actorId,
    incidentId: authority.incidentId,
    source: {
      recordId: subject.subject.recordId,
      viewSchemaId: subject.subject.viewSchemaId,
      rowVersion: subject.subject.rowVersion,
    },
    presentation: {
      sheetRef: structuredClone(sheetRef),
      label: subject.subject.label,
      surfaceLabel: subject.subject.surfaceLabel,
    },
    feature: declared,
    target,
    seeds: Object.fromEntries(
      declared.seedBindings.flatMap((binding) =>
        binding.targetFieldKey
          ? [
              [
                binding.targetFieldKey,
                result.draft[binding.targetFieldKey] ?? "",
              ],
            ]
          : [],
      ),
    ),
    values,
    labels: { [subject.subject.recordId]: subject.subject.label },
  });
}

/**
 * The picker a reference field uses, from the field's reference contract:
 * members, parties, Decisions alone, or any record.
 */
export function contextualReferenceKind(
  target: ViewContract,
  field: ViewFieldContract,
): "members" | "parties" | "decisions" | "records" | null {
  const contract = getReferenceFieldContract(
    target.viewSchemaId,
    field.fieldKey,
  );
  if (!contract) return null;
  if (contract.identityKind === "incident_member") return "members";
  if (contract.identityKind === "party") return "parties";
  return contract.targetViewSchemaIds.length === 1 &&
    contract.targetViewSchemaIds[0] === decisionsViewSchemaId
    ? "decisions"
    : "records";
}
export function contextualReferenceIds(value: string): string[] {
  return value === "" ? [] : value.split("\n");
}
export function contextualSelectedIds(
  draft: ContextualCreateDraft,
): readonly string[] {
  return draft.target.fields.flatMap((field) =>
    contextualReferenceKind(draft.target, field) &&
    contextualReferenceKind(draft.target, field) !== "members"
      ? contextualReferenceIds(draft.values[field.fieldKey] ?? "")
      : [],
  );
}
const stableId =
  /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/u;
export function contextualCreateErrors(
  draft: ContextualCreateDraft,
): Record<string, string> {
  const errors: Record<string, string> = {};
  const { values, target } = draft;
  if (!workbookCreateMinimumSatisfied(target, { ...values })) {
    for (const key of target.minimumCreateFieldSets[0] ?? [])
      if (!values[key]?.trim())
        errors[key] = `${target.fieldMap[key]?.label ?? key} is required.`;
  }
  for (const field of target.fields.filter((field) => field.createWritable)) {
    const raw = values[field.fieldKey] ?? "";
    if (!raw) continue;
    const kind = contextualReferenceKind(target, field);
    if (kind) {
      const ids = contextualReferenceIds(raw);
      if (
        ids.some((id) => !stableId.test(id)) ||
        new Set(ids).size !== ids.length ||
        (field.readKind === "collection" ? ids.length > 64 : ids.length !== 1)
      )
        errors[field.fieldKey] =
          "Choose valid references (at most 64 per collection).";
    } else if (
      (field.enumValues && !field.enumValues.includes(raw)) ||
      buildGenericPatchChange(field, raw, "add", target.viewSchemaId) === null
    ) {
      errors[field.fieldKey] = `Enter a valid ${field.label.toLowerCase()}.`;
    }
  }
  for (const input of target.createInputs)
    if (input.required && !values[input.inputKey]?.trim())
      errors[input.inputKey] = `${input.inputKey} is required.`;
  Object.assign(
    errors,
    initialCoordinationCreateErrors(target.viewSchemaId, values),
  );
  return errors;
}
export function contextualCreateRequest(
  draft: ContextualCreateDraft,
  clientTxnId: string,
): WorkbookProtocolCreateViewRowRequest | null {
  if (Object.keys(contextualCreateErrors(draft)).length) return null;
  const request: Record<string, unknown> = { client_txn_id: clientTxnId };
  for (const field of draft.target.fields.filter(
    (field) => field.createWritable,
  )) {
    const raw = draft.values[field.fieldKey] ?? "";
    if (!raw.trim()) continue;
    const change = buildGenericPatchChange(
      field,
      raw,
      "add",
      draft.target.viewSchemaId,
    );
    if (!change) return null;
    request[field.fieldKey] =
      "value" in change ? change.value : change.action_payload;
  }
  for (const input of draft.target.createInputs) {
    const raw = draft.values[input.inputKey];
    if (raw?.trim()) request[input.inputKey] = raw.trim();
  }
  return decodeCreateViewRowRequest(draft.target, request);
}
