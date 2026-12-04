import {
  listRecordContextEntries,
  type RecordContextEntry,
} from "@cartulary/view-contracts";
import { describe, expect, it, vi } from "vitest";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import {
  eligibleRecordContextEntries,
  recordContextEntryIdentity,
} from "./WorkbookRecordContextEntries";

const registered = listRecordContextEntries();

function fixture(overrides: {
  readonly available?: boolean;
  readonly role?: WorkbookIncidentRole | null;
  readonly closed?: boolean;
  readonly entries?: readonly RecordContextEntry[];
  readonly withoutDestination?: boolean;
}) {
  const state = {
    available: overrides.available ?? true,
    role: overrides.role === undefined ? "editor" : overrides.role,
    closed: overrides.closed ?? false,
  };
  const isRouteAvailable = vi.fn(() => state.available);
  const open = vi.fn(() => true);
  const entries = eligibleRecordContextEntries({
    entries: overrides.entries,
    isRouteAvailable,
    currentIncidentRole: () => state.role,
    incidentClosed: () => state.closed,
    destinations: overrides.withoutDestination
      ? {}
      : Object.fromEntries(
          (overrides.entries ?? registered).flatMap((entry) =>
            entry.destination.kind === "incident_control"
              ? [[entry.destination.controlKey, { label: "Destination", open }]]
              : [],
          ),
        ),
  });
  return { entries, isRouteAvailable, open, state };
}

describe("record-context entry eligibility", () => {
  it("admits every registered entry for a claimed, supported profile and asks only local availability", () => {
    expect(registered.length).toBeGreaterThan(0);
    const { entries, isRouteAvailable, open } = fixture({});
    expect(
      entries.map(({ entry }) => recordContextEntryIdentity(entry)),
    ).toEqual(registered.map(recordContextEntryIdentity));
    // Eligibility asks for the entry's own profile and route family, and
    // rendering opens nothing.
    expect(isRouteAvailable.mock.calls).toEqual(
      registered.map((entry) => [entry.profileId, entry.routeFamily]),
    );
    expect(open).not.toHaveBeenCalled();
    for (const entry of entries)
      expect(entry.destinationLabel).toBe("Destination");
  });

  it("omits an entry whose profile route, caller role, or destination is unavailable", () => {
    expect(fixture({ available: false }).entries).toEqual([]);
    expect(fixture({ role: null }).entries).toEqual([]);
    expect(fixture({ withoutDestination: true }).entries).toEqual([]);
    for (const entry of registered) {
      const roles = ["viewer", "editor", "reviewer", "admin"] as const;
      const minimum = roles.indexOf(entry.minimumIncidentRole);
      for (const [rank, role] of roles.entries())
        expect(fixture({ role, entries: [entry] }).entries).toHaveLength(
          rank >= minimum ? 1 : 0,
        );
    }
  });

  it("applies each entry's closed-incident rule", () => {
    for (const entry of registered) {
      expect(fixture({ closed: true, entries: [entry] }).entries).toHaveLength(
        entry.closedIncident === "available" ? 1 : 0,
      );
      const unavailable = { ...entry, closedIncident: "unavailable" as const };
      expect(fixture({ closed: true, entries: [unavailable] }).entries).toEqual(
        [],
      );
      expect(
        fixture({ closed: false, entries: [unavailable] }).entries,
      ).toHaveLength(1);
    }
  });

  it("re-evaluates eligibility at activation and hands the selected record to the destination", () => {
    const { entries, open, state } = fixture({});
    const entry = entries[0];
    if (!entry) throw new Error("no registered entry");
    const trigger = {} as HTMLElement;
    expect(entry.open("record-A", trigger)).toBe(true);
    expect(open).toHaveBeenLastCalledWith("record-A", trigger);
    state.available = false;
    expect(entry.open("record-A", trigger)).toBe(false);
    state.available = true;
    state.role = "viewer";
    expect(entry.open("record-A", trigger)).toBe(
      entry.entry.minimumIncidentRole === "viewer",
    );
    expect(open).toHaveBeenCalledTimes(
      entry.entry.minimumIncidentRole === "viewer" ? 2 : 1,
    );
  });
});
