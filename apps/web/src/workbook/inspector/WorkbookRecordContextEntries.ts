import {
  listRecordContextEntries,
  type RecordContextEntry,
} from "@cartulary/view-contracts";
import { createContext, useContext } from "react";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";

type ControlDestination = Extract<
  RecordContextEntry["destination"],
  { readonly kind: "incident_control" }
>;
type ControlKey = ControlDestination["controlKey"];

/**
 * The entries this client renders: an incident-control destination seeded
 * with the record identifier and always eligible. Any other kind is omitted,
 * as REQ-01-711 requires for an entry the client cannot evaluate.
 */
function controlEntryKey(entry: RecordContextEntry): ControlKey | null {
  if (
    entry.destination.kind !== "incident_control" ||
    entry.seed.kind !== "selected_record_id" ||
    entry.eligibility.kind !== "always"
  )
    return null;
  return entry.destination.controlKey;
}

/** The destination owner's side of one hand-off; it owns every later request. */
export type WorkbookRecordContextDestination = {
  /** Names the destination in the entry's outcome description. */
  readonly label: string;
  /** Hands the selected record to the owner. False when it did not open. */
  readonly open: (recordId: string, trigger: HTMLElement | null) => boolean;
};

/** One entry that Core 01 REQ-01-711 makes eligible for the current caller. */
export type WorkbookRecordContextEntry = {
  readonly entry: RecordContextEntry;
  readonly destinationLabel: string;
  /** Re-evaluates eligibility, then opens. False when it did nothing. */
  readonly open: (recordId: string, trigger: HTMLElement | null) => boolean;
};

const roleRank = { viewer: 0, editor: 1, reviewer: 2, admin: 3 } as const;

/**
 * Eligibility reads only local discovery state: it issues no profile request
 * and reserves no availability generation. An ineligible entry is absent.
 */
export function eligibleRecordContextEntries(input: {
  readonly entries?: readonly RecordContextEntry[] | undefined;
  readonly isRouteAvailable: (
    profileId: string,
    routeFamily: string,
  ) => boolean;
  readonly currentIncidentRole: () => WorkbookIncidentRole | null;
  readonly incidentClosed: () => boolean;
  readonly destinations: Readonly<
    Partial<Record<ControlKey, WorkbookRecordContextDestination | null>>
  >;
}): readonly WorkbookRecordContextEntry[] {
  const eligible = (entry: RecordContextEntry) => {
    const role = input.currentIncidentRole();
    return (
      !!role &&
      roleRank[role] >= roleRank[entry.minimumIncidentRole] &&
      (entry.closedIncident === "available" || !input.incidentClosed()) &&
      input.isRouteAvailable(entry.profileId, entry.routeFamily)
    );
  };
  return (input.entries ?? listRecordContextEntries()).flatMap((entry) => {
    const controlKey = controlEntryKey(entry);
    const destination = controlKey ? input.destinations[controlKey] : null;
    if (!destination || !eligible(entry)) return [];
    return [
      {
        entry,
        destinationLabel: destination.label,
        open: (recordId, trigger) =>
          eligible(entry) && destination.open(recordId, trigger),
      },
    ];
  });
}

/** Stable identity of one entry; a label never identifies it. */
export function recordContextEntryIdentity(entry: RecordContextEntry): string {
  return `${entry.profileId}.${entry.entryKey}`;
}

const none: readonly WorkbookRecordContextEntry[] = [];
export const WorkbookRecordContextEntriesContext =
  createContext<readonly WorkbookRecordContextEntry[]>(none);

/** The eligible entries whose source surfaces include the given surface. */
export function useWorkbookRecordContextEntries(
  viewSchemaId: string,
): readonly WorkbookRecordContextEntry[] {
  return useContext(WorkbookRecordContextEntriesContext).filter(({ entry }) =>
    entry.sourceViewSchemaIds.includes(viewSchemaId),
  );
}
