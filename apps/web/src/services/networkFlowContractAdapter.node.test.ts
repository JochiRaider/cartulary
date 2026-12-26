import { describe, expect, it } from "vitest";
import {
  decodeNetworkFlowSavedGraphList,
  networkFlowRouteError,
} from "./networkFlowContractAdapter";

describe("networkFlowContractAdapter", () => {
  it("names a route error only by its registered code and status", () => {
    expect(
      networkFlowRouteError("network_flow_source_changed", 409),
    ).toBeUndefined();
    expect(
      networkFlowRouteError("network_flow_resource_limit_exceeded", 413),
    ).toBeDefined();
    expect(
      networkFlowRouteError("network_flow_resource_limit_exceeded", 400),
    ).toBeUndefined();
  });

  it("decodes saved graphs only through the generated major-11 contract", () => {
    expect(
      decodeNetworkFlowSavedGraphList({
        schema_id: "cartulary.network_flow.graph_view_list.v6",
        graph_views: [],
      }).graph_views,
    ).toEqual([]);
    expect(() =>
      decodeNetworkFlowSavedGraphList({
        schema_id: "cartulary.network_flow.graph_view_list.v6",
        graph_views: [],
        legacy_graph_projection: true,
      }),
    ).toThrow(/validation/u);
  });
});
