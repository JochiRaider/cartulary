import {
  getViewContract,
  type InspectorConfig,
  type ReferenceFieldContract,
} from "@cartulary/view-contracts";
import type { CSSProperties } from "react";
import { useWorkbookWorkbench } from "../navigation/WorkbookWorkbenchContext";
import { admitCanonicalInspectorFeature } from "./canonicalInspectorAdmission";
import { WorkbookInspectorActionButton as Button } from "./presentation/WorkbookInspectorActions";

/** One related record and the base surface its own reference supplies. */
export type WorkbookInspectorRelatedRecord = {
  readonly recordId: string;
  readonly label: string;
  /** Null when the reference names no base surface. Never guessed. */
  readonly viewSchemaId: string | null;
};

const recordIdPattern =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/u;

/**
 * Each related record of one reference field, with the base surface its own
 * reference supplies (Core 01 REQ-01-615a): a collection item carries
 * `view_schema_id`; a single reference field has the one surface of its
 * declared target. A display label is never parsed as identity, no candidate
 * surface is scanned or guessed, and a member reference names no record.
 */
export function inspectorRelatedRecords(
  reference: ReferenceFieldContract,
  value: unknown,
): readonly WorkbookInspectorRelatedRecord[] {
  if (reference.identityKind === "incident_member") return [];
  const admitted = (viewSchemaId: unknown): string | null =>
    typeof viewSchemaId === "string" &&
    reference.targetViewSchemaIds.includes(viewSchemaId)
      ? viewSchemaId
      : null;
  const targets = new Map<string, WorkbookInspectorRelatedRecord>();
  if (reference.kind === "direct") {
    if (typeof value === "string" && recordIdPattern.test(value))
      targets.set(value, {
        recordId: value,
        label: "linked record",
        viewSchemaId:
          reference.targetViewSchemaIds.length === 1
            ? admitted(reference.targetViewSchemaIds[0])
            : null,
      });
    return [...targets.values()];
  }
  const items: unknown[] =
    value &&
    typeof value === "object" &&
    "items" in value &&
    Array.isArray(value.items)
      ? value.items
      : [];
  for (const item of items) {
    if (!item || typeof item !== "object") continue;
    const record = item as Record<string, unknown>;
    const recordId = record.linked_record_id ?? record.party_id;
    if (typeof recordId !== "string" || !recordIdPattern.test(recordId))
      continue;
    if (targets.has(recordId)) continue;
    targets.set(recordId, {
      recordId,
      label:
        typeof record.display_text === "string" && record.display_text !== ""
          ? record.display_text
          : "linked record",
      viewSchemaId: admitted(record.view_schema_id),
    });
  }
  return [...targets.values()];
}

/**
 * `relationships.open_record` beside one related-record reference (Core 03
 * REQ-03-319): a quiet Open control and an Open and inspect alternative.
 * Neither reads the target before activation. A reference without a surface
 * offers no control and says so in text.
 */
export function WorkbookInspectorRelatedRecordOpen({
  config,
  target,
  style,
}: {
  readonly config: InspectorConfig;
  readonly target: WorkbookInspectorRelatedRecord;
  readonly style?: CSSProperties | undefined;
}) {
  const workbench = useWorkbookWorkbench();
  const binding = admitCanonicalInspectorFeature(
    config,
    "relationships.open_record",
  );
  if (
    !workbench ||
    binding?.routeBinding.kind !== "record_location" ||
    binding.routeBinding.owner !== "view_locate_route"
  )
    return null;
  const surface =
    target.viewSchemaId === null
      ? undefined
      : getViewContract(target.viewSchemaId);
  if (!surface)
    return (
      <span
        style={{ overflowWrap: "anywhere", ...style }}
        data-inspector-related-record="unavailable"
      >
        {target.label}: unavailable
      </span>
    );
  const open = (inspect: boolean) =>
    workbench.open(
      {
        sheetRef: { kind: "view_schema", id: surface.viewSchemaId },
        recordId: target.recordId,
      },
      inspect,
    );
  return (
    <span
      style={{ minInlineSize: 0, ...style }}
      data-workbook-navigation="true"
      data-inspector-feature={binding.featureGroupKey}
    >
      <Button
        tone="quiet"
        aria-label={`Open ${target.label} in ${surface.title}`}
        style={{ maxInlineSize: "100%", overflowWrap: "anywhere" }}
        onClick={() => open(false)}
      >
        Open {target.label}
      </Button>
      <Button
        tone="quiet"
        aria-label={`Open and inspect ${target.label} in ${surface.title}`}
        onClick={() => open(true)}
      >
        Open and inspect
      </Button>
    </span>
  );
}
