import {
  listRecordContextEntries,
  type RecordContextEntry,
} from "@cartulary/view-contracts";
import { describe, expect, it, vi } from "vitest";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import {
  admittedRecordContextFieldValue,
  eligibleRecordContextEntries,
  recordContextEntryIdentity,
  type WorkbookRecordContextRow,
} from "./WorkbookRecordContextEntries";

const registered = listRecordContextEntries();
const fieldValueSeed = "192.0.2.1";

/** A row that satisfies the entry's predicate and carries its seed. */
function eligibleRow(
  entry: RecordContextEntry,
  values: Readonly<Record<string, unknown>> = {},
): WorkbookRecordContextRow {
  const cells: Record<string, unknown> = {};
  if (entry.eligibility.kind === "field_in")
    cells[entry.eligibility.fieldKey] = entry.eligibility.values[0];
  if (entry.seed.kind === "selected_field_value")
    cells[entry.seed.fieldKey] = fieldValueSeed;
  Object.assign(cells, values);
  return {
    recordId: "record-A",
    label: "Record A",
    value: (fieldKey) => cells[fieldKey],
  };
}

function fixture(overrides: {
  readonly available?: boolean;
  readonly renderable?: boolean;
  readonly role?: WorkbookIncidentRole | null;
  readonly closed?: boolean;
  readonly entries?: readonly RecordContextEntry[];
  readonly withoutDestination?: boolean;
  readonly withoutEntryTargets?: boolean;
}) {
  const state = {
    available: overrides.available ?? true,
    renderable: overrides.renderable ?? true,
    role: overrides.role === undefined ? "editor" : overrides.role,
    closed: overrides.closed ?? false,
  };
  const isRouteAvailable = vi.fn(() => state.available);
  const isWorkspaceRenderable = vi.fn(() => state.renderable);
  const openControl = vi.fn();
  const openWorkspace = vi.fn();
  const listed = overrides.entries ?? registered;
  const entries = eligibleRecordContextEntries({
    entries: overrides.entries,
    isRouteAvailable,
    isWorkspaceRenderable,
    currentIncidentRole: () => state.role,
    incidentClosed: () => state.closed,
    destinations: overrides.withoutDestination
      ? { controls: {}, workspaces: [] }
      : {
          controls: Object.fromEntries(
            listed.flatMap((entry) =>
              entry.destination.kind === "incident_control"
                ? [
                    [
                      entry.destination.controlKey,
                      { label: "Destination", open: openControl },
                    ],
                  ]
                : [],
            ),
          ),
          workspaces: listed.flatMap((entry) => {
            const { destination } = entry;
            return destination.kind === "extension_workspace"
              ? [
                  {
                    profileId: entry.profileId,
                    workspaceKey: destination.workspaceKey,
                    label: "Workspace",
                    entryTargets: new Map(
                      overrides.withoutEntryTargets
                        ? []
                        : [[destination.entryTarget, { outcome: "Outcome" }]],
                    ),
                    open: openWorkspace,
                  },
                ]
              : [];
          }),
        },
  });
  return {
    entries,
    isRouteAvailable,
    isWorkspaceRenderable,
    openControl,
    openWorkspace,
    state,
  };
}

const workspaceEntries = registered.filter(
  (entry) => entry.destination.kind === "extension_workspace",
);
const controlEntries = registered.filter(
  (entry) => entry.destination.kind === "incident_control",
);

describe("record-context entry eligibility", () => {
  it("admits every registered entry for a claimed, supported profile and asks only local state", () => {
    expect(controlEntries.length).toBeGreaterThan(0);
    expect(workspaceEntries.length).toBeGreaterThan(0);
    const {
      entries,
      isRouteAvailable,
      isWorkspaceRenderable,
      openControl,
      openWorkspace,
    } = fixture({});
    expect(
      entries.map(({ entry }) => recordContextEntryIdentity(entry)),
    ).toEqual(registered.map(recordContextEntryIdentity));
    for (const entry of entries)
      expect(entry.eligibleFor(eligibleRow(entry.entry))).toBe(true);
    // Eligibility asks for the entry's own profile, route family and
    // workspace, and rendering opens nothing.
    expect(isRouteAvailable.mock.calls).toEqual(
      registered.map((entry) => [entry.profileId, entry.routeFamily]),
    );
    expect(isWorkspaceRenderable.mock.calls).toEqual(
      workspaceEntries.map((entry) => [
        entry.profileId,
        entry.destination.kind === "extension_workspace"
          ? entry.destination.workspaceKey
          : "",
      ]),
    );
    expect(openControl).not.toHaveBeenCalled();
    expect(openWorkspace).not.toHaveBeenCalled();
    for (const entry of entries)
      expect(entry.outcome).toBe(
        entry.entry.destination.kind === "incident_control"
          ? "Opens Destination for this record."
          : "Outcome",
      );
  });

  it("omits an entry whose route, role, destination, workspace or entry target is unavailable", () => {
    expect(fixture({ available: false }).entries).toEqual([]);
    expect(fixture({ role: null }).entries).toEqual([]);
    expect(fixture({ withoutDestination: true }).entries).toEqual([]);
    expect(
      fixture({ renderable: false }).entries.map(({ entry }) => entry),
    ).toEqual(controlEntries);
    expect(
      fixture({ withoutEntryTargets: true }).entries.map(({ entry }) => entry),
    ).toEqual(controlEntries);
    for (const entry of registered) {
      const roles = ["viewer", "editor", "reviewer", "admin"] as const;
      const minimum = roles.indexOf(entry.minimumIncidentRole);
      for (const [rank, role] of roles.entries())
        expect(fixture({ role, entries: [entry] }).entries).toHaveLength(
          rank >= minimum ? 1 : 0,
        );
    }
  });

  it("omits an entry whose destination or seed kind this client does not implement", () => {
    for (const entry of registered) {
      const unknownDestination = {
        ...entry,
        destination: { kind: "unknown_destination" },
      } as unknown as RecordContextEntry;
      const unknownSeed = {
        ...entry,
        seed: { kind: "unknown_seed" },
      } as unknown as RecordContextEntry;
      expect(fixture({ entries: [unknownDestination] }).entries).toEqual([]);
      expect(fixture({ entries: [unknownSeed] }).entries).toEqual([]);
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

  it("holds a field_in entry only for the listed values of its field", () => {
    for (const registeredEntry of registered) {
      const { eligibility } = registeredEntry;
      if (eligibility.kind !== "field_in") continue;
      const [entry] = fixture({ entries: [registeredEntry] }).entries;
      if (!entry) throw new Error("entry omitted");
      for (const value of eligibility.values)
        expect(
          entry.eligibleFor(
            eligibleRow(registeredEntry, { [eligibility.fieldKey]: value }),
          ),
        ).toBe(true);
      for (const value of ["unlisted_value", null, undefined, 4])
        expect(
          entry.eligibleFor(
            eligibleRow(registeredEntry, { [eligibility.fieldKey]: value }),
          ),
        ).toBe(false);
    }
  });

  it("applies the field-value rule without trimming or normalizing", () => {
    const at256 = "a".repeat(254) + "é";
    expect(new TextEncoder().encode(at256)).toHaveLength(256);
    expect(admittedRecordContextFieldValue(at256)).toBe(at256);
    expect(admittedRecordContextFieldValue(`${at256}a`)).toBeNull();
    expect(admittedRecordContextFieldValue(" 192.0.2.1 ")).toBe(" 192.0.2.1 ");
    for (const value of [undefined, null, 4, {}, "192.0.2.1\n", "a\u0000b"])
      expect(admittedRecordContextFieldValue(value)).toBeNull();
    for (const registeredEntry of workspaceEntries) {
      const { seed } = registeredEntry;
      if (seed.kind !== "selected_field_value") continue;
      const [entry] = fixture({ entries: [registeredEntry] }).entries;
      if (!entry) throw new Error("entry omitted");
      for (const value of [undefined, null, "x".repeat(257), "a\tb"])
        expect(
          entry.eligibleFor(
            eligibleRow(registeredEntry, { [seed.fieldKey]: value }),
          ),
        ).toBe(false);
    }
  });

  it("re-evaluates eligibility at activation and hands a control exactly the record identifier", () => {
    for (const registeredEntry of controlEntries) {
      const { entries, openControl, state } = fixture({
        entries: [registeredEntry],
      });
      const [entry] = entries;
      if (!entry) throw new Error("entry omitted");
      const trigger = {} as HTMLElement;
      const row = eligibleRow(registeredEntry);
      entry.activate(row, trigger);
      expect(openControl).toHaveBeenLastCalledWith(
        { record_id: "record-A" },
        { recordId: "record-A", label: "Record A" },
        trigger,
      );
      state.available = false;
      entry.activate(row, trigger);
      expect(openControl).toHaveBeenCalledTimes(1);
    }
  });

  it("reads the field value once at activation and hands a workspace exactly its entry target and value", () => {
    for (const registeredEntry of workspaceEntries) {
      const { destination, seed } = registeredEntry;
      if (
        destination.kind !== "extension_workspace" ||
        seed.kind !== "selected_field_value"
      )
        continue;
      const { entries, openWorkspace, state } = fixture({
        entries: [registeredEntry],
      });
      const [entry] = entries;
      if (!entry) throw new Error("entry omitted");
      const value = " 2001:db8::1";
      const row = eligibleRow(registeredEntry, { [seed.fieldKey]: value });
      const read = vi.spyOn(row, "value");
      entry.activate(row, null);
      expect(openWorkspace).toHaveBeenCalledTimes(1);
      expect(openWorkspace).toHaveBeenLastCalledWith(
        { entry_target: destination.entryTarget, value },
        { recordId: "record-A", label: "Record A" },
      );
      expect(
        read.mock.calls.filter(([fieldKey]) => fieldKey === seed.fieldKey),
      ).toHaveLength(1);
      // A row that no longer satisfies the predicate, or a workspace that
      // stopped rendering, hands nothing off.
      if (registeredEntry.eligibility.kind === "field_in")
        entry.activate(
          eligibleRow(registeredEntry, {
            [registeredEntry.eligibility.fieldKey]: "unlisted_value",
          }),
          null,
        );
      state.renderable = false;
      entry.activate(row, null);
      expect(openWorkspace).toHaveBeenCalledTimes(1);
    }
  });
});
