import { workbookInspectorFeatureActionTestId } from "@cartulary/ui-contracts";
import type {
  InspectorConfig,
  InspectorDisabledCondition,
  InspectorFeatureGroup,
  InspectorPanelId,
} from "@cartulary/view-contracts";
import type { WorkbookIncidentRole } from "../../../shared/workbookShellContracts";
import type { RecordHistoryItem } from "../../adapters/workbookHistoryResponse";
import type { InspectorContextualCapability } from "../inspectorCapabilityResolver";

export const workbookInspectorNoRowMessage =
  "Select a saved row to inspect its details.";

export type WorkbookInspectorTechnicalField = {
  readonly generatedMetadata?:
    | "history-unit-reference"
    | "history-record-references";
  readonly label: string;
  readonly value: string;
};

/** An owner-projected obligation; presentation never reconstructs its state. */
export type WorkbookInspectorAttention = {
  readonly workId: string;
  readonly viewSchemaId: string;
  readonly recordId: string;
  readonly panel?: InspectorPanelId;
  readonly category:
    | "draft"
    | "review"
    | "failure"
    | "in_progress"
    | "uncertain"
    | "refresh"
    | "unavailable";
  readonly label: string;
  readonly order: number;
  readonly outcomeIdentity?: string;
  readonly isCurrent: () => boolean;
  readonly destination: (section: HTMLElement) => HTMLElement | null;
  readonly actions?: readonly {
    readonly label: string;
    readonly invoke: () => void;
  }[];
};

export type WorkbookInspectorActionBinding = {
  readonly outcome: "open_authoring" | "review" | "navigate";
  readonly capability: InspectorContextualCapability;
  readonly featureGroup: InspectorFeatureGroup;
  readonly semanticKey: string;
  readonly testId: string;
};

export type WorkbookHistoryValue =
  RecordHistoryItem["diff_summary"]["units"][number]["changes"][number]["before"];

export type WorkbookHistoryEventPresentation = {
  readonly binding: {
    readonly actorId: string;
    readonly changeSetId: string;
    readonly operation: string;
    readonly revision: number | null;
  };
  readonly actorLabel: string;
  readonly committedAt: string;
  readonly key: string;
  readonly linkLabel: string | undefined;
  readonly operationContext: string | null;
  readonly summary: string;
  readonly summaryUnitKey: string | null;
  readonly units: readonly {
    readonly key: string;
    readonly title: string;
    readonly recordIds: readonly string[];
    readonly changes: readonly {
      readonly fieldKey: string;
      readonly identifier: boolean;
      readonly label: string;
      readonly layout: "scalar" | "stacked";
      readonly before: WorkbookHistoryValue;
      readonly after: WorkbookHistoryValue;
    }[];
  }[];
  readonly technicalFields: readonly WorkbookInspectorTechnicalField[];
};

export function bindWorkbookInspectorAction(
  config: InspectorConfig,
  capability: InspectorContextualCapability,
): WorkbookInspectorActionBinding {
  return {
    outcome:
      capability.kind === "surface_pivot"
        ? "navigate"
        : capability.kind === "create_related" ||
            capability.kind === "note_create" ||
            (capability.kind === "indicator" && capability.featureGroup.mutates)
          ? "open_authoring"
          : "review",
    capability,
    featureGroup: capability.featureGroup,
    semanticKey: capability.semanticKey,
    testId: workbookInspectorFeatureActionTestId(
      config.viewSchemaId,
      capability.featureGroup.featureGroupKey,
    ),
  };
}

/**
 * The Commands family of one admitted feature group. It follows from the
 * binding and its panel, never from a label (Core 03 REQ-03-319).
 */
export function workbookInspectorCommandFamily(
  featureGroup: InspectorFeatureGroup,
): "Inspect" | "Relate" | "Follow up" | "Review" {
  if (featureGroup.panelId === "history") return "Review";
  const kind = featureGroup.routeBinding.kind;
  if (
    kind === "panel_read" ||
    kind === "record_references" ||
    kind === "evidence_access" ||
    featureGroup.featureGroupKey === "details.update"
  )
    return "Inspect";
  if (
    kind === "view_row_create" ||
    kind === "surface_pivot" ||
    kind === "record_location" ||
    featureGroup.panelId === "workflow"
  )
    return "Follow up";
  return "Relate";
}

const createCommandPrefix = "New ";

/**
 * The commit text of the form a create command opens. The command names the
 * opening (`New X`) and the form's primary action names the commit
 * (`Create X`), so the two never share a name. Both come from the one
 * authored label; the contract generator guarantees the prefix for every
 * `create_related.*` key.
 */
export function workbookInspectorCreateCommitLabel(
  commandLabel: string,
): string {
  if (!commandLabel.startsWith(createCommandPrefix))
    throw new Error(`Not a create command label: ${commandLabel}`);
  return `Create ${commandLabel.slice(createCommandPrefix.length)}`;
}

/** The four Workflow groups of Core 03 REQ-03-319, in presentation order. */
export const workbookInspectorWorkflowGroups = [
  { key: "change_state", label: "Change state" },
  { key: "create_related", label: "Create related" },
  { key: "show_related", label: "Show related" },
  { key: "open_in", label: "Open in" },
] as const;
export type WorkbookInspectorWorkflowGroupKey =
  (typeof workbookInspectorWorkflowGroups)[number]["key"];

/** A Workflow command row belongs to the group its binding kind names. */
export function workbookInspectorWorkflowGroup(
  capability: InspectorContextualCapability,
): WorkbookInspectorWorkflowGroupKey {
  switch (capability.kind) {
    case "create_related":
    case "note_create":
      return "create_related";
    case "surface_pivot":
      return "show_related";
    default:
      return "change_state";
  }
}

/**
 * The create related group puts its coordination rows in one named sub-group
 * once it holds more than this many rows (Design §12.7A).
 */
const workbookInspectorCoordinationSubGroupThreshold = 6;
export const workbookInspectorCoordinationSubGroupLabel = "Coordination";

/** Create related rows split around their one contiguous coordination run. */
export type WorkbookInspectorCoordinationRuns<Row> = {
  readonly before: readonly Row[];
  readonly coordination: readonly Row[];
  readonly after: readonly Row[];
};

/**
 * The create related rows in declared order, split around the coordination
 * run, or `null` when no sub-group renders: the group holds six rows or
 * fewer, no coordination row, or coordination rows that are not contiguous.
 * No row moves.
 */
export function workbookInspectorCoordinationRuns<Row>(
  rows: readonly Row[],
  isCoordination: (row: Row) => boolean,
): WorkbookInspectorCoordinationRuns<Row> | null {
  if (rows.length <= workbookInspectorCoordinationSubGroupThreshold)
    return null;
  const start = rows.findIndex(isCoordination);
  if (start < 0) return null;
  let end = start;
  while (end < rows.length && isCoordination(rows[end] as Row)) end++;
  if (rows.slice(end).some(isCoordination)) return null;
  return {
    before: rows.slice(0, start),
    coordination: rows.slice(start, end),
    after: rows.slice(end),
  };
}

export type WorkbookInspectorDisabledReason =
  | {
      readonly kind: "condition";
      readonly condition: InspectorDisabledCondition;
    }
  | {
      readonly kind: "minimum_role";
      readonly role: Exclude<WorkbookIncidentRole, "">;
    }
  | {
      readonly kind: "owner";
      readonly owner: string;
      readonly code: string;
      readonly parameters: Readonly<Record<string, string | number | boolean>>;
      readonly message: string;
    };

// Each source owns its closed cause vocabulary. Shared presentation groups only
// identity and parameters, never message text or feature implementation details.
export function ownerInspectorDisabledReason<Code extends string>(
  owner: string,
  code: Code,
  message: string,
  parameters: Readonly<Record<string, string | number | boolean>> = {},
): WorkbookInspectorDisabledReason {
  return { kind: "owner", owner, code, parameters, message };
}
export function workbookInspectorDisabledReasonKey(
  reason: WorkbookInspectorDisabledReason,
): string {
  switch (reason.kind) {
    case "condition":
      return JSON.stringify([reason.kind, reason.condition]);
    case "minimum_role":
      return JSON.stringify([reason.kind, reason.role]);
    case "owner":
      return JSON.stringify([
        reason.kind,
        reason.owner,
        reason.code,
        Object.entries(reason.parameters).sort(([a], [b]) =>
          a.localeCompare(b),
        ),
      ]);
  }
}
export function workbookInspectorDisabledReasonText(
  reason: WorkbookInspectorDisabledReason,
): string {
  switch (reason.kind) {
    case "condition":
      return disabledReasonByToken[reason.condition];
    case "minimum_role":
      return `Requires the ${reason.role} incident role.`;
    case "owner":
      return reason.message;
  }
}

export function workbookInspectorDisabledReason({
  currentIncidentRole,
  featureGroup,
  stateTokens,
}: {
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly featureGroup: InspectorFeatureGroup;
  readonly stateTokens: ReadonlySet<InspectorDisabledCondition>;
}): WorkbookInspectorDisabledReason | null {
  const activeTokens = new Set(stateTokens);
  const minimumRole = featureGroup.minimumIncidentRole;
  const currentRole = currentIncidentRole || null;
  if (
    minimumRole !== null &&
    (currentRole === null || roleRank[currentRole] < roleRank[minimumRole])
  ) {
    activeTokens.add("authorization_lost");
  }
  const token = featureGroup.disabledWhen.find((candidate) =>
    activeTokens.has(candidate),
  );
  if (token === undefined) return null;
  if (
    token === "authorization_lost" &&
    featureGroup.minimumIncidentRole !== null &&
    currentIncidentRole !== null
  ) {
    return { kind: "minimum_role", role: featureGroup.minimumIncidentRole };
  }
  return { kind: "condition", condition: token };
}

const roleRank: Readonly<Record<Exclude<WorkbookIncidentRole, "">, number>> = {
  viewer: 0,
  editor: 1,
  reviewer: 2,
  admin: 3,
};

const disabledReasonByToken = {
  no_row_selected: "Select a saved row to use this action.",
  incident_closed: "This incident is closed and read-only.",
  authorization_lost: "You no longer have access to this action.",
  row_version_changed: "This row changed; refresh it before retrying.",
  record_deleted: "This action is unavailable for a deleted record.",
  record_merged: "This record was merged and can no longer be changed.",
  evidence_preview_unavailable: "Preview is unavailable for this evidence.",
  merge_target_unavailable: "Select a valid merge target.",
  record_not_deleted: "This action is available only for deleted records.",
  rollback_target_unavailable:
    "Select an available history change to roll back.",
  pivot_target_unavailable: "No matching destination is available.",
} as const satisfies Record<InspectorDisabledCondition, string>;
