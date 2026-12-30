import {
  getViewContract,
  type InspectorFeatureGroup,
  listWorkbookSurfaceContracts,
  notesViewSchemaId,
  requireViewContract,
} from "@cartulary/view-contracts";
import { stringContractBounds } from "@cartulary/view-contracts/string-contracts";
import type { SheetRef } from "../../../shared/sheetRef";
import type { WorkbookProtocolCreateLinkedNoteRequest } from "../../adapters/workbookProtocolTypes";
import { normalizeWorkbookContractText } from "../../adapters/workbookStringContracts";
import { isNoteCreateFeature } from "../../inspector/inspectorCapabilityResolver";
import type { WorkbookInspectorLiveRowBinding } from "../../inspector/workbookInspectorSubject";
import { normalizeWorkbookAuthoringText } from "../../models/workbookAuthoringValues";
import type { WorkbookAuthoringReadPort } from "../../ports/WorkbookAuthoringReadPort";
import { freezeWorkbookValue } from "../../utils/freezeWorkbookValue";

export const noteCreateView = notesViewSchemaId;
/**
 * The surfaces whose Inspector declares the record-linked Note command, in
 * declared workbook surface order. The first is the chooser's initial sheet.
 */
export const noteSourceViews: readonly string[] = Object.freeze(
  listWorkbookSurfaceContracts()
    .filter((surface) =>
      surface.contract.inspectorConfig.featureGroups.some(isNoteCreateFeature),
    )
    .map((surface) => surface.viewSchemaId),
);
export type NoteSource = Readonly<{
  recordId: string;
  viewSchemaId: string;
  rowVersion: number;
  label: string;
}>;
export type NoteDraft = Readonly<{
  id: number;
  revision: number;
  actorId: string;
  incidentId: string;
  values: Readonly<Record<string, string>>;
  source: NoteSource | null;
  origin: Readonly<{
    sheetRef: SheetRef;
    subject: WorkbookInspectorLiveRowBinding["subject"] | null;
    feature: InspectorFeatureGroup | null;
  }>;
}>;
export type NoteCreateReader = Pick<
  WorkbookAuthoringReadPort,
  "availableViews" | "page"
> & {
  verifyNote(draft: NoteDraft, signal: AbortSignal): Promise<void>;
};
export function noteFeature(view: string): InspectorFeatureGroup | null {
  return (
    getViewContract(view)?.inspectorConfig.featureGroups.find(
      isNoteCreateFeature,
    ) ?? null
  );
}
export function noteSourceFromSubject(
  subject: WorkbookInspectorLiveRowBinding,
): NoteSource {
  return freezeWorkbookValue({
    recordId: subject.subject.recordId,
    viewSchemaId: subject.subject.viewSchemaId,
    rowVersion: subject.subject.rowVersion,
    label: subject.subject.label,
  });
}
export function prepareNote(draft: NoteDraft, clientTxnId: string) {
  const errors: Record<string, string> = {};
  const request: WorkbookProtocolCreateLinkedNoteRequest = {
    client_txn_id: clientTxnId,
  };
  const contract = requireViewContract(noteCreateView);
  const normalized: Record<string, string> = {};
  for (const key of ["note.title", "note.body"] as const) {
    if (!Object.hasOwn(draft.values, key)) continue;
    const text = normalizeWorkbookAuthoringText(
      draft.values[key] ?? "",
      contract.fieldMap[key]?.stringContractId ?? "",
    );
    if (text.error) errors[key] = text.error;
    normalized[key] = text.value;
    request[key] = text.value;
  }
  if (!normalized["note.title"] && !normalized["note.body"])
    errors["note.title"] ??= "Enter a title or body before creating a Note.";
  const tagTexts = (draft.values["note.tags"] ?? "")
    .split(/\r\n?|\n/u)
    .map((tag) => normalizeWorkbookContractText("tag_label_v1", tag));
  const tags = tagTexts
    .filter((tag) => tag.outcome !== "empty")
    .map((tag) => tag.value);
  if (tagTexts.some((tag) => tag.outcome === "control"))
    errors["note.tags"] = "Remove unsupported control characters from tags.";
  if (tagTexts.some((tag) => tag.outcome === "length"))
    errors["note.tags"] =
      `Use at most ${stringContractBounds("tag_label_v1").maxScalars} characters per tag.`;
  if (tags.length > 64) errors["note.tags"] = "Use at most 64 tag additions.";
  if (tags.length)
    request["note.tags"] = {
      kind: "collection_actions_v1",
      actions: tags.map((tag_name) => ({
        op: "add_tag" as const,
        tag_name,
      })) as [
        { op: "add_tag"; tag_name: string },
        ...{ op: "add_tag"; tag_name: string }[],
      ],
    };
  if (
    !contract.createCapable ||
    contract.createInputs.length ||
    Object.keys(draft.values).some(
      (key) => !contract.fieldMap[key]?.createWritable,
    )
  )
    errors["note.title"] =
      "Whether you can create Notes has changed. Review the draft.";
  return {
    errors,
    request: Object.keys(errors).length ? null : freezeWorkbookValue(request),
  };
}
