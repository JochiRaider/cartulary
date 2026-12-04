import {
  assessmentsViewSchemaId,
  getViewContract,
  type InspectorConfig,
  type InspectorFeatureGroup,
  type InspectorRouteBindingOwner,
} from "@cartulary/view-contracts";
import {
  admitCanonicalInspectorFeature,
  inspectorFeatureIdentity,
} from "./canonicalInspectorAdmission";

export type InspectorRecordHistoryAction = "delete" | "restore" | "rollback";

export type RelatedCreationOwner =
  | "contextual"
  | "coordination"
  | "note"
  | "anchored_evidence"
  | "assessment";

/** The create-only input that names a coordination artifact's source record. */
export const coordinationSourceInputKey = "coordination.source_record_id";

/** The create-only input that names an Evidence create's anchor record. */
export const evidenceAnchorInputKey = "evidence.anchor_record_id";

/**
 * Target surfaces whose creation has a dedicated authoring owner rather than
 * the contextual form.
 */
const authoringOwnerByTarget: Readonly<Record<string, RelatedCreationOwner>> = {
  [assessmentsViewSchemaId]: "assessment",
};

/** A record-linked Note command: the Note route owns the whole creation. */
export function isNoteCreateFeature(feature: InspectorFeatureGroup): boolean {
  const route = feature.routeBinding;
  return (
    route.kind === "record_action" &&
    route.owner === "record_linked_note_create_route" &&
    route.actionKey === feature.featureGroupKey
  );
}

/**
 * A coordination command: its target declares the source input, and the
 * binding seeds it from the selected record and nothing else.
 */
export function isCoordinationCreateFeature(
  feature: InspectorFeatureGroup,
): boolean {
  return seedsSelectedRecordInto(feature, coordinationSourceInputKey);
}

/**
 * An anchored Evidence command: its target declares the anchor input, and the
 * binding seeds it from the selected record and nothing else (Core 01
 * REQ-01-713).
 */
export function isAnchoredEvidenceCreateFeature(
  feature: InspectorFeatureGroup,
): boolean {
  return seedsSelectedRecordInto(feature, evidenceAnchorInputKey);
}

/** A row-create binding whose only seed puts the selected record in one target input. */
function seedsSelectedRecordInto(
  feature: InspectorFeatureGroup,
  inputKey: string,
): boolean {
  const route = feature.routeBinding;
  const seed = feature.seedBindings[0];
  return (
    route.kind === "view_row_create" &&
    route.owner === "view_row_create_route" &&
    (getViewContract(route.targetViewSchemaId ?? "")?.createInputs.some(
      (input) => input.inputKey === inputKey,
    ) ??
      false) &&
    feature.seedBindings.length === 1 &&
    seed?.targetInputKey === inputKey &&
    seed.source.kind === "selected_record_id"
  );
}

/**
 * The one owner of a creation command, selected from typed facts in a fixed
 * order: the Note route, a coordination target, an anchored Evidence target,
 * a target with a dedicated authoring owner, then the contextual form. Which
 * surfaces offer a command is registry membership; a feature key never
 * selects an owner.
 */
export function relatedCreationFlow(
  feature: InspectorFeatureGroup,
): RelatedCreationOwner | null {
  if (isNoteCreateFeature(feature)) return "note";
  const route = feature.routeBinding;
  if (
    route.kind !== "view_row_create" ||
    route.owner !== "view_row_create_route" ||
    route.targetViewSchemaId === undefined ||
    !getViewContract(route.targetViewSchemaId)
  )
    return null;
  if (isCoordinationCreateFeature(feature)) return "coordination";
  if (isAnchoredEvidenceCreateFeature(feature)) return "anchored_evidence";
  return authoringOwnerByTarget[route.targetViewSchemaId] ?? "contextual";
}

export type InspectorContextualCapability =
  | {
      readonly kind: "timeline_capture";
      readonly featureGroup: InspectorFeatureGroup;
      readonly semanticKey: string;
    }
  | {
      readonly kind: "decision_supersede";
      readonly featureGroup: InspectorFeatureGroup;
      readonly semanticKey: string;
    }
  | {
      readonly kind: "note_create";
      readonly featureGroup: InspectorFeatureGroup;
      readonly semanticKey: string;
    }
  | {
      readonly kind: "create_related";
      readonly featureGroup: InspectorFeatureGroup;
      readonly semanticKey: string;
    }
  | {
      readonly kind: "indicator";
      readonly featureGroup: InspectorFeatureGroup;
      readonly semanticKey: string;
    }
  | {
      /** Show the records of one target surface related to the selected record. */
      readonly kind: "surface_pivot";
      readonly featureGroup: InspectorFeatureGroup;
      readonly semanticKey: string;
      readonly targetViewSchemaId: string;
      readonly targetFieldKey: string;
      readonly source: InspectorFeatureGroup["seedBindings"][number]["source"];
    };

export function inspectorContextualCapabilities({
  config,
  panelId,
}: {
  readonly config: InspectorConfig;
  readonly panelId: InspectorFeatureGroup["panelId"];
}): readonly InspectorContextualCapability[] {
  return config.featureGroups.flatMap((candidate) => {
    if (candidate.panelId !== panelId) return [];
    const canonical = admitCanonicalInspectorFeature(
      config,
      candidate.featureGroupKey,
    );
    if (canonical === null) return [];
    const capability = commandRowCapability(config.viewSchemaId, canonical);
    return capability === null ? [] : [capability];
  });
}

/** An admitted feature group whose owner presents it inside its home panel. */
export type InspectorHomeFeature = {
  readonly featureGroup: InspectorFeatureGroup;
  readonly semanticKey: string;
};

/**
 * The admitted feature groups of one panel that have no command row. With the
 * rows of `inspectorContextualCapabilities` they are exactly the panel's
 * admitted groups, so each group contributes one Commands descriptor
 * (Core 03 REQ-03-319).
 */
export function inspectorHomeFeatures({
  config,
  panelId,
}: {
  readonly config: InspectorConfig;
  readonly panelId: InspectorFeatureGroup["panelId"];
}): readonly InspectorHomeFeature[] {
  return config.featureGroups.flatMap((candidate) => {
    if (candidate.panelId !== panelId) return [];
    const canonical = admitCanonicalInspectorFeature(
      config,
      candidate.featureGroupKey,
    );
    if (
      canonical === null ||
      commandRowCapability(config.viewSchemaId, canonical) !== null
    )
      return [];
    return [
      {
        featureGroup: canonical,
        semanticKey: inspectorFeatureIdentity(config.viewSchemaId, canonical),
      },
    ];
  });
}

/** A confirmed action takes a command row only where its owner reviews it. */
function commandRowCapability(
  viewSchemaId: string,
  canonical: InspectorFeatureGroup,
): InspectorContextualCapability | null {
  const capability = contextualCapability(viewSchemaId, canonical);
  return canonical.requiresConfirmation &&
    capability?.kind !== "decision_supersede" &&
    capability?.kind !== "timeline_capture"
    ? null
    : capability;
}

/**
 * Ordinary existing-row submission exists only through an admitted
 * `details.update` binding (Core 03 REQ-03-320). Without it Details stays
 * readable and offers no editor.
 */
export function inspectorDetailsUpdateFeature(
  config: InspectorConfig,
): InspectorFeatureGroup | null {
  const feature = admitCanonicalInspectorFeature(config, "details.update");
  return feature !== null &&
    feature.panelId === "details" &&
    feature.routeBinding.kind === "record_patch" &&
    feature.routeBinding.owner === "record_patch_route" &&
    feature.routeBinding.actionKey === "details.update" &&
    !feature.requiresConfirmation
    ? feature
    : null;
}

export function inspectorRecordHistoryActions(
  config: InspectorConfig,
): ReadonlySet<InspectorRecordHistoryAction> {
  const actions = new Set<InspectorRecordHistoryAction>();
  for (const candidate of config.featureGroups) {
    const canonical = admitCanonicalInspectorFeature(
      config,
      candidate.featureGroupKey,
    );
    if (canonical === null) continue;
    const action = recordHistoryAction(canonical);
    if (action !== null) actions.add(action);
  }
  return actions;
}

function contextualCapability(
  viewSchemaId: string,
  featureGroup: InspectorFeatureGroup,
): InspectorContextualCapability | null {
  const semanticKey = inspectorFeatureIdentity(viewSchemaId, featureGroup);
  if (
    viewSchemaId === "cartulary.view.timeline.v2" &&
    featureGroup.routeBinding.kind === "record_action" &&
    featureGroup.routeBinding.actionKey === featureGroup.featureGroupKey &&
    ((featureGroup.featureGroupKey === "timeline.mark_reviewed" &&
      featureGroup.routeBinding.owner === "record_mark_reviewed_route") ||
      (featureGroup.featureGroupKey === "timeline.supersede" &&
        featureGroup.routeBinding.owner === "record_supersede_route"))
  )
    return { kind: "timeline_capture", featureGroup, semanticKey };
  if (
    viewSchemaId === "cartulary.view.decisions.v1" &&
    featureGroup.featureGroupKey === "decision.supersede" &&
    featureGroup.routeBinding.kind === "record_action" &&
    featureGroup.routeBinding.owner === "record_supersede_route" &&
    featureGroup.routeBinding.actionKey === "decision.supersede"
  ) {
    return { kind: "decision_supersede", featureGroup, semanticKey };
  }
  if (
    featureGroup.routeBinding.kind === "indicator_observations" ||
    featureGroup.routeBinding.kind === "indicator_lifecycle"
  ) {
    return { featureGroup, kind: "indicator", semanticKey };
  }
  const seed = featureGroup.seedBindings[0];
  if (
    featureGroup.routeBinding.kind === "surface_pivot" &&
    featureGroup.routeBinding.owner === "view_query_route" &&
    featureGroup.routeBinding.actionKey === featureGroup.featureGroupKey &&
    featureGroup.routeBinding.targetViewSchemaId !== undefined &&
    featureGroup.seedBindings.length === 1 &&
    seed?.targetFieldKey !== undefined &&
    (seed.source.kind === "selected_record_id" ||
      seed.source.kind === "selected_field_value")
  )
    return {
      featureGroup,
      kind: "surface_pivot",
      semanticKey,
      targetViewSchemaId: featureGroup.routeBinding.targetViewSchemaId,
      targetFieldKey: seed.targetFieldKey,
      source: seed.source,
    };
  if (isNoteCreateFeature(featureGroup))
    return { featureGroup, kind: "note_create", semanticKey };
  if (
    featureGroup.routeBinding.kind === "view_row_create" &&
    featureGroup.routeBinding.owner === "view_row_create_route" &&
    relatedCreationFlow(featureGroup) !== null
  ) {
    return { featureGroup, kind: "create_related", semanticKey };
  }
  return null;
}

const recordHistoryActionsByOwner = {
  current_row_projection: null,
  note_associations_route: null,
  entity_mention_resolve_route: null,
  evidence_attach_blob_route: null,
  evidence_download_handle_route: null,
  evidence_metadata_route: null,
  evidence_preview_handle_route: null,
  indicator_lifecycle_route: null,
  indicator_observations_route: null,
  record_delete_route: "delete",
  record_history_route: null,
  record_linked_note_create_route: null,
  record_mark_reviewed_route: null,
  record_merge_route: null,
  record_patch_route: null,
  record_references_route: null,
  record_restore_route: "restore",
  record_rollback_route: "rollback",
  record_supersede_route: null,
  view_locate_route: null,
  view_query_route: null,
  view_row_create_route: null,
} satisfies Readonly<
  Record<InspectorRouteBindingOwner, InspectorRecordHistoryAction | null>
>;

function recordHistoryAction(
  featureGroup: InspectorFeatureGroup,
): InspectorRecordHistoryAction | null {
  if (
    featureGroup.routeBinding.kind !== "record_action" ||
    featureGroup.routeBinding.actionKey !== featureGroup.featureGroupKey
  ) {
    return null;
  }
  return recordHistoryActionsByOwner[featureGroup.routeBinding.owner];
}
