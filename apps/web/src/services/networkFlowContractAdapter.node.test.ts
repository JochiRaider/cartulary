import { describe, expect, it } from "vitest";
import {
  decodeNetworkFlowSavedGraphList,
  isNetworkFlowClaimed,
  isSupportedNetworkFlowContract,
  networkFlowContractDescriptor,
  networkFlowRouteError,
} from "./networkFlowContractAdapter";

describe("networkFlowContractAdapter", () => {
  it("requires a claimed profile and a supported compiled contract major", () => {
    expect(
      isNetworkFlowClaimed([
        {
          profile_id: networkFlowContractDescriptor.profile_id,
          claimed: true,
        },
      ]),
    ).toBe(true);
    expect(
      isNetworkFlowClaimed([
        {
          profile_id: networkFlowContractDescriptor.profile_id,
          claimed: false,
        },
      ]),
    ).toBe(false);
    expect(
      networkFlowRouteError("network_flow_source_changed", 409),
    ).toBeUndefined();
    expect(
      networkFlowRouteError("network_flow_resource_limit_exceeded", 413),
    ).toBeDefined();
    expect(
      networkFlowRouteError("network_flow_resource_limit_exceeded", 400),
    ).toBeUndefined();
    expect(isSupportedNetworkFlowContract({ contract_major: 11 })).toBe(true);
    expect(isSupportedNetworkFlowContract({ contract_major: 10 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 8 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 6 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 7 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 5 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 4 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 3 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 2 })).toBe(false);
    expect(isSupportedNetworkFlowContract({ contract_major: 1 })).toBe(false);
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
