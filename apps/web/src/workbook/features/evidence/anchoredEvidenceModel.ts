import {
  getReferencePickerTarget,
  getViewContract,
  type InspectorFeatureGroup,
  type ViewContract,
} from "@cartulary/view-contracts";
import type { SheetRef } from "../../../shared/sheetRef";
import type { WorkbookProtocolCreateViewRowRequest } from "../../adapters/workbookProtocolTypes";
import {
  evidenceAnchorInputKey,
  isAnchoredEvidenceCreateFeature,
} from "../../inspector/inspectorCapabilityResolver";
import type {
  WorkbookInspectorLiveRowBinding,
  WorkbookInspectorLiveSubject,
} from "../../inspector/workbookInspectorSubject";
import { workbookCreationAvailable } from "../../models/genericWorkbookModel";
import { decodeCreateViewRowRequest } from "../../models/workbookRequestDecoders";
import type { WorkbookMutationAuthority } from "../../mutations/workbookMutationAuthority";
import { freezeWorkbookValue } from "../../utils/freezeWorkbookValue";

export const evidenceAnchorInput = evidenceAnchorInputKey;
export const metadataEvidenceStates = [
  "requested",
  "pending_receipt",
  "received",
  "quarantined",
] as const;

/** The record the created Evidence attaches to, shown by label and surface. */
export type AnchoredEvidenceAnchor = Readonly<{
  recordId: string;
  viewSchemaId: string;
  rowVersion: number;
  label: string;
  surfaceLabel: string;
}>;
export type AnchoredEvidenceDraft = Readonly<{
  id: number;
  revision: number;
  actorId: string;
  incidentId: string;
  target: ViewContract;
  values: Readonly<Record<string, string>>;
  labels: Readonly<Record<string, string>>;
  /** Null once the analyst cleared it; a cleared anchor is never restored. */
  anchor: AnchoredEvidenceAnchor | null;
  origin: Readonly<{
    sheetRef: SheetRef;
    subject: WorkbookInspectorLiveSubject;
    feature: InspectorFeatureGroup;
  }>;
}>;

/** The Evidence target an anchored command creates, or null for another command. */
export function anchoredEvidenceTarget(
  feature: InspectorFeatureGroup,
): ViewContract | null {
  return isAnchoredEvidenceCreateFeature(feature)
    ? (getViewContract(feature.routeBinding.targetViewSchemaId ?? "") ?? null)
    : null;
}

/** The anchored Evidence command a surface declares, if any. */
export function anchoredEvidenceFeature(
  viewSchemaId: string,
): InspectorFeatureGroup | null {
  return (
    getViewContract(viewSchemaId)?.inspectorConfig.featureGroups.find(
      (feature) => isAnchoredEvidenceCreateFeature(feature),
    ) ?? null
  );
}

export function buildAnchoredEvidenceDraft(
  id: number,
  authority: WorkbookMutationAuthority,
  subject: WorkbookInspectorLiveRowBinding,
  feature: InspectorFeatureGroup,
  sheetRef: SheetRef,
): AnchoredEvidenceDraft | null {
  const declared = anchoredEvidenceFeature(subject.subject.viewSchemaId);
  const target = declared ? anchoredEvidenceTarget(declared) : null;
  if (
    !declared ||
    !target ||
    JSON.stringify(feature) !== JSON.stringify(declared) ||
    !workbookCreationAvailable(target) ||
    subject.subject.rowVersion < 1
  )
    return null;
  return freezeWorkbookValue({
    id,
    revision: 0,
    actorId: authority.actorId,
    incidentId: authority.incidentId,
    target,
    values: {},
    labels: {},
    anchor: {
      recordId: subject.subject.recordId,
      viewSchemaId: subject.subject.viewSchemaId,
      rowVersion: subject.subject.rowVersion,
      label: subject.subject.label,
      surfaceLabel: subject.subject.surfaceLabel,
    },
    origin: {
      sheetRef: structuredClone(sheetRef),
      subject: structuredClone(subject.subject),
      feature: declared,
    },
  });
}

const stableId =
  /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/u;
const reservedObject =
  /^object:\/\/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/u;

/** Validate calendar components before Date.parse can normalize impossible dates. */
function timestamp(raw: string): string | null {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(\.\d+)?(Z|[+-]\d{2}:\d{2})$/u.exec(
      raw,
    );
  if (!match) return null;
  const year = Number(match[1]),
    month = Number(match[2]),
    day = Number(match[3]);
  const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
  const days = [31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  if (
    month < 1 ||
    month > 12 ||
    day < 1 ||
    day > (days[month - 1] ?? 0) ||
    Number(match[4]) > 23 ||
    Number(match[5]) > 59 ||
    Number(match[6]) > 59
  )
    return null;
  const zone = match[8] ?? "";
  if (
    zone !== "Z" &&
    (Number(zone.slice(1, 3)) > 23 || Number(zone.slice(4)) > 59)
  )
    return null;
  const instant = Date.parse(raw);
  if (!Number.isFinite(instant)) return null;
  // Preserve supplied fractional precision while converting the whole second to UTC.
  return new Date(instant)
    .toISOString()
    .replace(/\.\d{3}Z$/u, `${match[7] ?? ""}Z`);
}

export function prepareAnchoredEvidence(draft: AnchoredEvidenceDraft) {
  const errors: Record<string, string> = {},
    values: Record<string, unknown> = {};
  let signal = false;
  for (const field of draft.target.fields.filter(
    (item) => item.createWritable,
  )) {
    const raw = draft.values[field.fieldKey] ?? "";
    if (raw === "") continue;
    const target = getReferencePickerTarget(
      draft.target.viewSchemaId,
      field.fieldKey,
    );
    if (target) {
      if (!stableId.test(raw))
        errors[field.fieldKey] =
          target.identityKind === "incident_member"
            ? "Choose an available incident member."
            : target.identityKind === "party"
              ? "Choose an available Party reference."
              : "Choose an available record.";
      else values[field.fieldKey] = raw;
      continue;
    }
    const normalized = raw
      .normalize("NFC")
      .replace(/^\p{White_Space}+|\p{White_Space}+$/gu, "");
    if (!normalized) continue;
    if (field.fieldKey === "evidence.lifecycle_state") {
      if (!metadataEvidenceStates.some((state) => state === normalized))
        errors[field.fieldKey] =
          "Choose Requested, Pending receipt, Received, or Quarantined for metadata creation.";
      else values[field.fieldKey] = normalized;
    } else if (field.directScalarContractId === "timestamp_instant_v1") {
      const value = timestamp(normalized);
      if (value === null)
        errors[field.fieldKey] =
          "Enter a valid timestamp with a timezone, for example 2026-09-12T14:30:00Z.";
      else values[field.fieldKey] = value;
    } else if (
      field.fieldKey === "evidence.storage_ref" &&
      reservedObject.test(normalized)
    ) {
      errors[field.fieldKey] =
        "Use an external storage reference. Object references are assigned by the server.";
    } else {
      const limit =
        field.stringContractId === "single_line_title_v1"
          ? 512
          : field.stringContractId === "party_text_v1"
            ? 256
            : field.stringContractId === "locator_text_v1"
              ? 1024
              : 0;
      if (
        !limit ||
        [...normalized].length > limit ||
        /[\p{Cc}\p{Cs}]/u.test(normalized)
      )
        errors[field.fieldKey] =
          `Use at most ${limit} characters without control characters for ${field.label.toLowerCase()}.`;
      else values[field.fieldKey] = normalized;
    }
    if (values[field.fieldKey] !== undefined) signal = true;
  }
  if (!signal)
    errors.payload =
      "Enter Evidence metadata or explicitly choose a lifecycle. Party references and the anchor alone do not create Evidence.";
  return { errors, values };
}

/**
 * The one create request. A cleared anchor is sent as an explicit null, so
 * the server records that no relationship was requested (Core 01
 * REQ-01-713).
 */
export function anchoredEvidenceRequest(
  draft: AnchoredEvidenceDraft,
  clientTxnId: string,
): WorkbookProtocolCreateViewRowRequest | null {
  const prepared = prepareAnchoredEvidence(draft);
  if (Object.keys(prepared.errors).length) return null;
  return decodeCreateViewRowRequest(draft.target, {
    ...prepared.values,
    [evidenceAnchorInput]: draft.anchor?.recordId ?? null,
    client_txn_id: clientTxnId,
  });
}

/**
 * Whether a receipt carries exactly the anchor members the request asked
 * for: none without an anchor; with one, the anchor itself, the
 * `attached_evidence` link and either no field or a field of the anchor's
 * own surface.
 */
export function anchoredEvidenceReceiptMatches(
  anchor: AnchoredEvidenceAnchor | null,
  data: object,
): boolean {
  if (!anchor)
    return (
      !("anchor_record_id" in data) &&
      !("link_type" in data) &&
      !("field_key" in data)
    );
  if (
    !("anchor_record_id" in data) ||
    data.anchor_record_id !== anchor.recordId ||
    !("link_type" in data) ||
    data.link_type !== "attached_evidence" ||
    !("field_key" in data)
  )
    return false;
  const field = data.field_key;
  return (
    field === null ||
    (typeof field === "string" &&
      getViewContract(anchor.viewSchemaId)?.fieldMap[field] !== undefined)
  );
}

/** The field label a receipt's anchor field carries on the anchor's surface. */
export function anchoredEvidenceFieldLabel(
  anchor: AnchoredEvidenceAnchor,
  data: object,
): string | null {
  const field = "field_key" in data ? data.field_key : null;
  return typeof field === "string"
    ? (getViewContract(anchor.viewSchemaId)?.fieldMap[field]?.label ?? null)
    : null;
}
