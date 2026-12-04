import {
  listRecordContextEntries,
  type RecordContextEntry,
} from "@cartulary/view-contracts";
import { createContext, useContext } from "react";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import type { WorkbookWorkspaceSeed } from "../navigation/WorkbookWorkspaceSeedHandOff";

type ControlDestination = Extract<
  RecordContextEntry["destination"],
  { readonly kind: "incident_control" }
>;
type ControlKey = ControlDestination["controlKey"];

/** The selected saved record, read only from its current view row. */
export type WorkbookRecordContextRow = {
  readonly recordId: string;
  readonly label: string;
  /** The committed value of one field of the row; undefined when absent. */
  readonly value: (fieldKey: string) => unknown;
};

type Selected = { readonly recordId: string; readonly label: string };

/** An incident control's side of a hand-off; it owns every later request. */
export type WorkbookRecordContextControlDestination = {
  /** Names the destination in the outcome description and announcement. */
  readonly label: string;
  /**
   * Hands exactly `{ record_id }` to the control's owner and records one
   * Return origin when the control opened.
   */
  readonly open: (
    seed: { readonly record_id: string },
    selected: Selected,
    trigger: HTMLElement | null,
  ) => void;
};

/** An extension workspace's side of a hand-off; it owns every later request. */
export type WorkbookRecordContextWorkspaceDestination = {
  readonly profileId: string;
  readonly workspaceKey: string;
  /** Names the destination in the announcement. */
  readonly label: string;
  /**
   * The entry targets this client implements for the workspace, each with
   * the outcome description its row shows. Any other target is omitted.
   */
  readonly entryTargets: ReadonlyMap<string, { readonly outcome: string }>;
  /** Hands exactly `{ entry_target, value }` to the workspace's owner. */
  readonly open: (seed: WorkbookWorkspaceSeed, selected: Selected) => void;
};

/** One entry that Core 01 REQ-01-711 makes eligible for the current caller. */
export type WorkbookRecordContextEntry = {
  readonly entry: RecordContextEntry;
  readonly destinationLabel: string;
  /** The row's outcome description, naming its destination. */
  readonly outcome: string;
  /** Whether the entry is eligible for the row. Reads only the row. */
  readonly eligibleFor: (row: WorkbookRecordContextRow) => boolean;
  /**
   * Captures the seed once, re-evaluates eligibility, then hands the seed to
   * the destination owner (Core 03 REQ-03-321 steps 1 to 4).
   */
  readonly activate: (
    row: WorkbookRecordContextRow,
    trigger: HTMLElement | null,
  ) => void;
};

const roleRank = { viewer: 0, editor: 1, reviewer: 2, admin: 3 } as const;
const maximumSeedBytes = 256;
const controlCharacter = /\p{Cc}/u;
const encoder = new TextEncoder();

/**
 * The field-value rule of Core 01 REQ-01-711: a value that is absent, null,
 * not a string, longer than 256 UTF-8 bytes, or contains a control character
 * makes the entry ineligible. The value is never trimmed or normalized.
 */
export function admittedRecordContextFieldValue(value: unknown): string | null {
  if (typeof value !== "string") return null;
  if (controlCharacter.test(value)) return null;
  return encoder.encode(value).length <= maximumSeedBytes ? value : null;
}

/** The eligibility predicate, evaluated on the row's current values. */
function predicateHolds(
  entry: RecordContextEntry,
  row: WorkbookRecordContextRow,
): boolean {
  const { eligibility } = entry;
  switch (eligibility.kind) {
    case "always":
      return true;
    case "field_in": {
      const value = row.value(eligibility.fieldKey);
      return typeof value === "string" && eligibility.values.includes(value);
    }
    default:
      return false;
  }
}

/** The value a field-value seed hands off, or null when the row has none. */
function fieldValueSeed(
  entry: RecordContextEntry,
  row: WorkbookRecordContextRow,
): string | null {
  return entry.seed.kind === "selected_field_value"
    ? admittedRecordContextFieldValue(row.value(entry.seed.fieldKey))
    : null;
}

/**
 * Eligibility reads only local discovery state and the selected row: it
 * issues no profile request and reserves no availability generation. An
 * entry whose kind, control key or entry target this client does not
 * implement is absent, and so is an ineligible one.
 */
export function eligibleRecordContextEntries(input: {
  readonly entries?: readonly RecordContextEntry[] | undefined;
  readonly isRouteAvailable: (
    profileId: string,
    routeFamily: string,
  ) => boolean;
  readonly isWorkspaceRenderable: (
    profileId: string,
    workspaceKey: string,
  ) => boolean;
  readonly currentIncidentRole: () => WorkbookIncidentRole | null;
  readonly incidentClosed: () => boolean;
  readonly destinations: {
    readonly controls: Readonly<
      Partial<
        Record<ControlKey, WorkbookRecordContextControlDestination | null>
      >
    >;
    readonly workspaces: readonly WorkbookRecordContextWorkspaceDestination[];
  };
}): readonly WorkbookRecordContextEntry[] {
  const available = (entry: RecordContextEntry) => {
    const role = input.currentIncidentRole();
    return (
      !!role &&
      roleRank[role] >= roleRank[entry.minimumIncidentRole] &&
      (entry.closedIncident === "available" || !input.incidentClosed()) &&
      input.isRouteAvailable(entry.profileId, entry.routeFamily) &&
      (entry.destination.kind !== "extension_workspace" ||
        input.isWorkspaceRenderable(
          entry.profileId,
          entry.destination.workspaceKey,
        ))
    );
  };
  return (input.entries ?? listRecordContextEntries()).flatMap(
    (entry): WorkbookRecordContextEntry[] => {
      const { destination, seed } = entry;
      if (
        destination.kind === "incident_control" &&
        seed.kind === "selected_record_id"
      ) {
        const control = input.destinations.controls[destination.controlKey];
        if (!control || !available(entry)) return [];
        const eligibleFor = (row: WorkbookRecordContextRow) =>
          predicateHolds(entry, row);
        return [
          {
            entry,
            destinationLabel: control.label,
            outcome: `Opens ${control.label} for this record.`,
            eligibleFor,
            activate: (row, trigger) => {
              const recordId = row.recordId;
              if (!available(entry) || !eligibleFor(row)) return;
              control.open(
                { record_id: recordId },
                { recordId, label: row.label },
                trigger,
              );
            },
          },
        ];
      }
      if (
        destination.kind === "extension_workspace" &&
        seed.kind === "selected_field_value"
      ) {
        const workspace = input.destinations.workspaces.find(
          (candidate) =>
            candidate.profileId === entry.profileId &&
            candidate.workspaceKey === destination.workspaceKey,
        );
        const target = workspace?.entryTargets.get(destination.entryTarget);
        if (!workspace || !target || !available(entry)) return [];
        const eligibleFor = (row: WorkbookRecordContextRow) =>
          predicateHolds(entry, row) && fieldValueSeed(entry, row) !== null;
        return [
          {
            entry,
            destinationLabel: workspace.label,
            outcome: target.outcome,
            eligibleFor,
            activate: (row) => {
              // The value is read once and handed off as captured.
              const value = fieldValueSeed(entry, row);
              if (
                value === null ||
                !available(entry) ||
                !predicateHolds(entry, row)
              )
                return;
              workspace.open(
                { entry_target: destination.entryTarget, value },
                { recordId: row.recordId, label: row.label },
              );
            },
          },
        ];
      }
      return [];
    },
  );
}

/** Stable identity of one entry; a label never identifies it. */
export function recordContextEntryIdentity(entry: RecordContextEntry): string {
  return `${entry.profileId}.${entry.entryKey}`;
}

const none: readonly WorkbookRecordContextEntry[] = [];
export const WorkbookRecordContextEntriesContext =
  createContext<readonly WorkbookRecordContextEntry[]>(none);

/**
 * The eligible entries whose source surfaces include the given surface, for
 * its selected saved row. Without a row none is eligible.
 */
export function useWorkbookRecordContextEntries(
  viewSchemaId: string,
  row: WorkbookRecordContextRow | null,
): readonly WorkbookRecordContextEntry[] {
  return useContext(WorkbookRecordContextEntriesContext).filter(
    (entry) =>
      row !== null &&
      entry.entry.sourceViewSchemaIds.includes(viewSchemaId) &&
      entry.eligibleFor(row),
  );
}
