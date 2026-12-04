import { describe, expect, it } from "vitest";
import {
  type NetworkFlowTable,
  networkFlowWorkspaceEntryTargets,
} from "../services/networkFlowContractAdapter";
import {
  type NetworkAnalysisEntrySeed,
  networkAnalysisEntryTargets,
} from "./networkAnalysisEntrySeed";
import {
  admitNetworkAnalysisEntrySeed,
  seededRowsContinuationRequest,
  seededRowsInitialRequest,
  seededScopeLabel,
  seededTableScopes,
} from "./networkAnalysisSeededQuery";
import { networkAnalysisWorkspaceKey } from "./networkFlowClient";

const tables = (...ids: string[]) =>
  ids.map((id) => ({ network_flow_table_id: id }) as NetworkFlowTable);

describe("Network Analysis entry seed", () => {
  it("implements each declared entry target of the workspace with its declared filter", () => {
    const declared = networkFlowWorkspaceEntryTargets.filter(
      (target) => target.workspaceKey === networkAnalysisWorkspaceKey,
    );
    expect(declared.length).toBeGreaterThan(0);
    expect([...networkAnalysisEntryTargets.keys()]).toEqual(
      declared.map((target) => target.entryTarget),
    );
    for (const target of declared)
      expect(networkAnalysisEntryTargets.get(target.entryTarget)).toMatchObject(
        { fieldKey: target.fieldKey, op: target.op },
      );
  });

  it("admits a valid IPv4 or IPv6 value unchanged as exactly one filter", () => {
    for (const [entryTarget, target] of networkAnalysisEntryTargets)
      for (const value of ["192.0.2.1", "2001:db8::1"]) {
        const filter = { field_key: target.fieldKey, op: target.op, value };
        expect(
          admitNetworkAnalysisEntrySeed({ entry_target: entryTarget, value }),
        ).toEqual({
          filter,
          query: { filters: [filter], sort: [], timeWindow: null },
        });
      }
  });

  it("discards an unknown target or a value outside the filter contract", () => {
    const [entryTarget] = [...networkAnalysisEntryTargets.keys()];
    if (entryTarget === undefined) throw new Error("no entry target");
    const seeds: NetworkAnalysisEntrySeed[] = [
      { entry_target: "network_flow.endpoint_a_ip", value: "192.0.2.1" },
      { entry_target: "", value: "192.0.2.1" },
      ...[
        "",
        " 192.0.2.1",
        "192.0.2.1 ",
        "192.0.2.0/24",
        "192.0.2.01",
        "999.0.0.1",
        "fe80::1%eth0",
        "example.test",
        "192.0.2.1,192.0.2.2",
      ].map((value) => ({ entry_target: entryTarget, value })),
      {
        entry_target: entryTarget,
        value: 4,
      } as unknown as NetworkAnalysisEntrySeed,
      {
        entry_target: null,
        value: "192.0.2.1",
      } as unknown as NetworkAnalysisEntrySeed,
    ];
    for (const seed of seeds)
      expect(
        admitNetworkAnalysisEntrySeed(seed),
        JSON.stringify(seed),
      ).toBeNull();
  });

  it("covers every active table with one scope within the limit and consecutive selected scopes above it", () => {
    expect(seededTableScopes([], 16)).toEqual([]);
    expect(seededTableScopes(tables("a"), 0)).toEqual([]);
    const five = tables("a", "b", "c", "d", "e");
    const [all] = seededTableScopes(five, 5);
    expect(seededTableScopes(five, 5)).toEqual([
      {
        first: 1,
        last: 5,
        tableIds: ["a", "b", "c", "d", "e"],
        tableScope: { mode: "all_active_tables" },
      },
    ]);
    const chunks = seededTableScopes(five, 2);
    expect(chunks.map((scope) => scope.tableScope)).toEqual([
      { mode: "selected_tables", selected_table_ids: ["a", "b"] },
      { mode: "selected_tables", selected_table_ids: ["c", "d"] },
      { mode: "selected_tables", selected_table_ids: ["e"] },
    ]);
    expect(chunks.map((scope) => seededScopeLabel(scope, 5))).toEqual([
      "tables 1–2 of 5",
      "tables 3–4 of 5",
      "table 5 of 5",
    ]);
    if (!all) throw new Error("no scope");
    expect(seededScopeLabel(all, 5)).toBe("all 5 active tables");
    const [single] = seededTableScopes(tables("a"), 1);
    if (!single) throw new Error("no scope");
    expect(seededScopeLabel(single, 1)).toBe("the 1 active table");
  });

  it("issues the seeded rows query with the one filter and the table order sort", () => {
    const [entryTarget] = [...networkAnalysisEntryTargets.keys()];
    const seed = admitNetworkAnalysisEntrySeed({
      entry_target: entryTarget ?? "",
      value: "192.0.2.1",
    });
    const [scope] = seededTableScopes(tables("a", "b", "c"), 2);
    if (seed === null || scope === undefined) throw new Error("no seed");
    expect(seededRowsInitialRequest(seed, scope)).toEqual({
      schema_id: "cartulary.network_flow.rows_query_request.v2",
      table_scope: { mode: "selected_tables", selected_table_ids: ["a", "b"] },
      filters: [seed.filter],
      sort: [{ field_key: "network_flow_table_id", direction: "asc" }],
    });
    expect(seededRowsContinuationRequest("cursor-1")).toEqual({
      schema_id: "cartulary.network_flow.rows_query_continuation.v2",
      cursor_token: "cursor-1",
    });
  });
});
