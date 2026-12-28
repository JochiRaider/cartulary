import type { GridCellAnchor, GridCellRange } from "@cartulary/grid-adapter";
import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  useCallback,
  useLayoutEffect,
  useMemo,
  useState,
} from "react";
import { useGraphDrawingSession } from "../networkFlow/graphDrawing/graphDrawingSession";
import {
  NetworkFlowChromeStyles,
  networkFlowChromeRootClassName,
} from "../networkFlow/NetworkFlowControls";
import { NetworkFlowSavedGraphPanel } from "../networkFlow/NetworkFlowSavedGraphPanel";
import {
  NetworkFlowAcceptedGrid,
  NetworkFlowContributorGrid,
  NetworkFlowRejectedGrid,
} from "../networkFlow/NetworkFlowSemanticGrid";
import type {
  NetworkFlowGraphResult,
  NetworkFlowSavedGraph,
  NetworkFlowSavedGraphResult,
} from "../networkFlow/networkFlowClient";
import {
  reconcileNetworkFlowContributors,
  reconcileNetworkFlowDiagnostics,
  reconcileNetworkFlowRows,
} from "../networkFlow/networkFlowQueryModel";
import { SavedGraphController } from "../networkFlow/SavedGraphController";
import { useNetworkFlowSavedGraphController } from "../networkFlow/useNetworkFlowSavedGraphController";
import type {
  NetworkFlowContributor,
  NetworkFlowDiagnostic,
  NetworkFlowRow,
  NetworkFlowTable,
} from "../services/networkFlowContractAdapter";
import { Button, Tab } from "../shared/controls/controls";

type FixtureSurface = "accepted" | "contributors" | "rejected" | "saved";

export function NetworkFlowGridLoadFixture() {
  const logicalRowCount = fixtureRowCount();
  const [surface, setSurface] = useState<FixtureSurface>("accepted");
  const [rows, setRows] = useState<readonly NetworkFlowRow[]>(() =>
    fixtureRows(logicalRowCount),
  );
  const [diagnostics, setDiagnostics] = useState<
    readonly NetworkFlowDiagnostic[]
  >(() => fixtureDiagnostics(logicalRowCount));
  const [contributors, setContributors] = useState<
    readonly NetworkFlowContributor[]
  >(() => fixtureContributors(logicalRowCount));
  const tables = useMemo(() => fixtureTables(), []);
  const savedGraphController = useFixtureSavedGraphController(
    surface === "saved",
  );
  const savedGraphDrawing = useGraphDrawingSession(
    savedGraphController.identity,
  );
  const [refreshCount, setRefreshCount] = useState(0);
  const [selectionSummary, setSelectionSummary] = useState("No selection");
  const handleSelectionChange = useCallback(
    (active: GridCellAnchor | null, range: GridCellRange | null) => {
      setSelectionSummary(
        active === null
          ? "No selection"
          : `${anchorSummary(active)}; range ${range === null ? "none" : `${anchorSummary(range.start)} to ${anchorSummary(range.end)}`}`,
      );
    },
    [],
  );

  const refreshEquivalentResources = () => {
    setRows((current) =>
      reconcileNetworkFlowRows(current, fixtureRows(logicalRowCount)),
    );
    setDiagnostics((current) =>
      reconcileNetworkFlowDiagnostics(
        current,
        fixtureDiagnostics(logicalRowCount),
      ),
    );
    setContributors((current) =>
      reconcileNetworkFlowContributors(
        current,
        fixtureContributors(logicalRowCount),
      ),
    );
    setRefreshCount((current) => current + 1);
  };

  return (
    <section
      aria-label="Network Flow supported-load fixture"
      className={networkFlowChromeRootClassName}
      data-logical-row-count={logicalRowCount}
      data-testid={networkAnalysisTestId("load-fixture")}
      style={fixtureStyle}
    >
      <NetworkFlowChromeStyles />
      <header style={headerStyle}>
        <div>
          <strong>Network Flow supported-load fixture</strong>
          <div>
            {logicalRowCount.toLocaleString("en-US")} deterministic resources;
            refresh generation {refreshCount}
          </div>
        </div>
        <Button tone="secondary" onClick={refreshEquivalentResources}>
          Refresh equivalent resources
        </Button>
        <output aria-label="Fixture semantic selection">
          {selectionSummary}
        </output>
      </header>
      <nav aria-label="Fixture grid surface" style={surfaceControlsStyle}>
        {(["accepted", "rejected", "contributors", "saved"] as const).map(
          (candidate) => (
            <Tab
              aria-current={surface === candidate ? "true" : undefined}
              key={candidate}
              onClick={() => setSurface(candidate)}
            >
              {fixtureSurfaceLabel(candidate)}
            </Tab>
          ),
        )}
      </nav>
      <div style={gridHostStyle}>
        {surface === "accepted" ? (
          <NetworkFlowAcceptedGrid
            error={null}
            filtered={false}
            loadState="ready"
            resetKey="supported-load-fixture"
            rows={rows}
            sort={[]}
            onResetQuery={() => undefined}
            onRetry={() => undefined}
            onSelectionChange={handleSelectionChange}
            onSortChange={() => undefined}
          />
        ) : null}
        {surface === "rejected" ? (
          <NetworkFlowRejectedGrid
            diagnostics={diagnostics}
            error={null}
            filtered={false}
            loadState="ready"
            resetKey="supported-load-fixture"
            onResetQuery={() => undefined}
            onRetry={() => undefined}
          />
        ) : null}
        {surface === "contributors" ? (
          <NetworkFlowContributorGrid
            contributors={contributors}
            error={null}
            loadState="ready"
            tables={tables}
            onRetry={() => undefined}
          />
        ) : null}
        {surface === "saved" ? (
          <NetworkFlowSavedGraphPanel
            canCreate={false}
            canRetire={false}
            controller={savedGraphController}
            drawing={savedGraphDrawing}
            tables={tables}
            currentGraph={null}
          />
        ) : null}
      </div>
    </section>
  );
}

function anchorSummary(anchor: GridCellAnchor): string {
  const resourceID =
    anchor.rowIdentity.kind === "extension_resource"
      ? anchor.rowIdentity.resourceId
      : anchor.rowIdentity.recordId;
  return `${resourceID}:${anchor.fieldKey}`;
}

function fixtureRowCount(): number {
  const value = new URLSearchParams(window.location.search).get("fixture_rows");
  return value === "100" ? 100 : 1_000;
}

function fixtureRows(count: number): NetworkFlowRow[] {
  return Array.from({ length: count }, (_, index) => {
    const ordinal = index + 1;
    const suffix = String(ordinal).padStart(4, "0");
    return {
      incident_id: "00000000-0000-4000-8000-000000000001",
      source_row_digest_sha256: "b".repeat(64),
      normalized_row_digest_sha256: "c".repeat(64),
      created_at: "2026-07-16T00:00:00Z",
      created_by_user_id: "00000000-0000-4000-8000-000000000002",
      mapping_fingerprint: "a".repeat(64),
      network_flow_row_id: `nfr_load_${suffix}`,
      network_flow_table_id: `nft_load_${(index % 4) + 1}`,
      source_row_number: ordinal,
      unmapped_raw: {},
      "network_flow.application_label": `application-${ordinal % 17}`,
      "network_flow.bytes_count": String(ordinal * 1_024),

      "network_flow.direction": {
        kind: "source_to_destination",
        from_endpoint: "a",
      },
      "network_flow.direction_evidence": {
        derivation_id: "declared_source_destination_v1",
        first_endpoint: "a",
        first_role: "",
        second_role: "",
        inputs: [
          {
            input_key: "network_flow.input_first_ip",
            source_column_ordinal: 1,
            raw_header_sha256: "a".repeat(64),
            raw_value_sha256: "b".repeat(64),
          },
          {
            input_key: "network_flow.input_second_ip",
            source_column_ordinal: 2,
            raw_header_sha256: "c".repeat(64),
            raw_value_sha256: "d".repeat(64),
          },
        ],
      },
      "network_flow.endpoint_b": {
        ip: `203.0.113.${(index % 250) + 1}`,
        port: 8_000 + (index % 100),
      },

      "network_flow.exporter_id": `exporter-${index % 8}`,
      "network_flow.flow_end_utc": "2026-07-16T00:01:00Z",
      "network_flow.flow_start_utc": "2026-07-16T00:00:00Z",
      "network_flow.input_interface": `ingress-${index % 4}`,
      "network_flow.ip_protocol": 6,
      "network_flow.observation_source_ref": {
        committed_source_id: "00000000-0000-4000-8000-000000000003",
        source_content_sha256: "d".repeat(64),
        source_profile_id: "cisco_sna_netflow_csv_v2",
        parser_profile_id: "rfc4180_headered_csv_v1",
        mapping_fingerprint: "a".repeat(64),
        source_row_number: ordinal,
        source_row_digest_sha256: "b".repeat(64),
      },
      "network_flow.output_interface": `egress-${index % 4}`,
      "network_flow.packets_count": String(ordinal * 4),
      "network_flow.endpoint_a": {
        ip: `192.0.2.${(index % 250) + 1}`,
        port: 1_000 + (index % 1_000),
      },

      "network_flow.tcp_flags": index % 256,
    } satisfies NetworkFlowRow;
  });
}

function fixtureDiagnostics(count: number): NetworkFlowDiagnostic[] {
  return Array.from({ length: count }, (_, index) => {
    const ordinal = index + 1;
    const suffix = String(ordinal).padStart(4, "0");
    return {
      actual_value: null,
      diagnostic_id: `nfd_load_${suffix}`,
      error_code: "network_flow_invalid_ip",
      field_key: "network_flow.endpoint_a_ip",
      limit_name: null,
      limit_value: null,
      message: "The value is not a valid IP address.",
      message_args: {},
      message_key:
        "network_flow.diagnostic.network_flow_invalid_ip.invalid_ipv4",
      raw_header_sha256: null,
      raw_value_sha256: null,
      reason_code: "invalid_ipv4",
      safe_sample: `invalid-ip-${ordinal}`,
      source_column_ordinal: 3,
      source_row_number: ordinal,
    } as NetworkFlowDiagnostic;
  });
}

function fixtureContributors(count: number): NetworkFlowContributor[] {
  return fixtureRows(count).map((row) => ({
    row,
    row_ref: {
      mapping_fingerprint: row.mapping_fingerprint,
      network_flow_row_id: row.network_flow_row_id,
      network_flow_table_id: row.network_flow_table_id,
      source_row_number: row.source_row_number,
    },
  }));
}

function fixtureTables(): NetworkFlowTable[] {
  return Array.from({ length: 4 }, (_, index) => ({
    display_name: `Load fixture table ${index + 1}`,
    network_flow_table_id: `nft_load_${index + 1}`,
  })) as NetworkFlowTable[];
}

function fixtureSurfaceLabel(surface: FixtureSurface): string {
  switch (surface) {
    case "accepted":
      return "Accepted rows";
    case "rejected":
      return "Rejected diagnostics";
    case "contributors":
      return "Graph contributors";
    case "saved":
      return "Saved graph result";
  }
}

function useFixtureSavedGraphController(enabled: boolean) {
  const [controller] = useState(() => new SavedGraphController());
  const result = useMemo(() => fixtureSavedGraphResult(), []);
  useLayoutEffect(() => {
    controller.bind(
      {
        list: async () => [result.graph_view],
        get: async () => result.graph_view,
        observationLimit: async () => 4,
        submit: async () => {
          throw new Error("This rendering fixture is read-only.");
        },
        readJob: async () => {
          throw new Error("This fixture has no current execution.");
        },
        navigation: {
          result: async () => result,
          contributors: async (graph, selector) => ({
            schema_id:
              "cartulary.network_flow.graph_view_contributor_query_result.v3",
            graph_view_id: graph.graph_view_id,
            projection_result_id:
              result.result.graph_projection_result.projection_result_id,
            selector,
            contributors: [],
            meta: {
              paging: {
                limit: 100,
                returned_count: 0,
                next_cursor_token: null,
              },
            },
          }),
        },
      },
      () => ({
        incidentId: result.graph_view.incident_id,
        actorId: result.graph_view.created_by,
        session: "measurement-fixture",
        role: "viewer",
        open: true,
        available: true,
        availabilityTag: { epochId: "measurement-fixture", generation: 1n },
      }),
    );
    return () => controller.dispose();
  }, [controller, result]);
  return useNetworkFlowSavedGraphController({ controller, enabled });
}

function fixtureSavedGraphResult(): NetworkFlowSavedGraphResult {
  const vertices = Array.from({ length: 501 }, (_, index) => {
    const identity = index.toString(16).padStart(64, "0");
    return {
      vertex_id: `vx_${identity}`,
      vertex_kind: "network_flow.ip_endpoint.v1",
      vertex_family: "network_flow.ip_endpoint.v1",
      labels: [],
      properties: {
        endpoint_kind: "ip",
        endpoint_value: `fixture-endpoint-${String(index + 1).padStart(4, "0")}`,
        contributing_table_ids: ["nft_load_1"],
        flow_row_count: 1,
        indicator_candidate_value: `fixture-endpoint-${String(index + 1).padStart(4, "0")}`,
      },
      metadata: {
        mapping_rule_id: "nf.map.ip_endpoint.v1",
        aggregation_rule_id: null,
        aggregation_source_refs: [],
        mapped_metadata: {},
      },
      source_entity_ref: {
        source_entity_id: `nfe_${identity}`,
        source_entity_kind: "network_flow.ip_endpoint.v1",
        mapping_rule_id: "nf.map.ip_endpoint.v1",
      },
      sort_key: `nfe_${identity}`,
    };
  });
  const edges = Array.from({ length: 1_001 }, (_, index) => {
    const identity = index.toString(16).padStart(64, "0");
    const sourceIndex = index % vertices.length;
    const destinationIndex = (index + 1) % vertices.length;
    const sourceIdentity = sourceIndex.toString(16).padStart(64, "0");
    const destinationIdentity = destinationIndex.toString(16).padStart(64, "0");
    return {
      edge_id: `ed_${identity}`,
      edge_kind: "network_flow.flow_edge.v2",
      edge_family: "direct",
      src_vertex_id: `vx_${sourceIdentity}`,
      dst_vertex_id: `vx_${destinationIdentity}`,
      direction: "directed",
      labels: [],
      properties: {
        edge_id: `nff_${identity}`,
        src_endpoint_id: `nfe_${sourceIdentity}`,
        dst_endpoint_id: `nfe_${destinationIdentity}`,
        ip_protocol: 6,
        flow_row_count: 1,
      },
      metadata: {
        mapping_rule_id: "nf.map.flow_edge.v1",
        aggregation_rule_id: null,
        is_reverse_edge: false,
        reverse_of_edge_id: null,
        aggregation_source_refs: [],
        mapped_metadata: {},
      },
      source_relationship_ref: {
        source_relationship_id: `nff_${identity}`,
        source_relationship_kind: "network_flow.flow_edge.v2",
        mapping_rule_id: "nf.map.flow_edge.v1",
      },
      sort_key: `nff_${identity}`,
    };
  });
  const semanticQuery = {
    schema_id: "cartulary.network_flow.graph_semantic_query.v3" as const,
    selected_table_ids: ["nft_load_1"] as [string],
    filters: [] as [],
    time_range: { start_utc: null, end_utc: null },
    aggregation: {
      mode: "default_flow_edge_v1" as const,
      include_example_row_refs: false,
    },
  };
  const graph: NetworkFlowSavedGraph = {
    schema_id: "cartulary.network_flow.graph_view.v6",
    graph_view_id: "nfgv_11111111111111111111111111111111",
    incident_id: "00000000-0000-0000-0000-000000000000",
    display_name: "Supported-load saved graph",
    graph_view_version: 1,
    materialization_generation: 1,
    state: "active",
    semantic_query: semanticQuery,
    refresh_intent: {
      schema_id: "cartulary.network_flow.refresh_intent.v1",
      scope: "selected_tables",
      semantic_query: semanticQuery,
    },
    selected_source_binding: null,
    selected_result_binding: {
      projection_result_id: `gpres_${"1".repeat(64)}`,
      source_snapshot_id: "supported-load-snapshot",
      projection_schema_id: "graph_projection.v2",
      projection_version: "network_flow_activity.v2",
      normalized_configuration_sha256: "2".repeat(64),
      normalized_source_sha256: "3".repeat(64),
      canonical_output_sha256: "4".repeat(64),
    },
    latest_job_id: null,
    semantic_query_sha256: "6".repeat(64),
    desired_source_snapshot_id: "supported-load-snapshot",
    created_by: "00000000-0000-4000-8000-000000000001",
    last_failed_at: null,
    last_failure_code: null,
    created_at: "2026-07-16T00:00:00Z",
    updated_at: "2026-07-16T00:00:00Z",
  };
  if (graph.selected_result_binding) {
    graph.selected_source_binding = {
      schema_id: "cartulary.network_flow.selected_source_binding.v1",
      algorithm_id: "network_flow_activity.selected_source.v1",
      semantic_query: semanticQuery,
      expected_result_binding: graph.selected_result_binding,
      computation_limits: {
        max_vertices: 5000,
        max_edges: 10000,
        max_example_row_refs_per_edge: 10,
        max_aggregate_counter_digits: 39,
        max_contributing_rows: 250000,
        max_time_buckets: 256,
      },
      tables: [
        {
          network_flow_table_id: "nft_load_1",
          table_version: 1,
          committed_source_id: "11111111-1111-4111-8111-111111111111",
          source_content_sha256: "a".repeat(64),
          source_interpretation_sha256: "b".repeat(64),
          mapping_fingerprint: "c".repeat(64),
          source_profile_id: "cisco_sna_netflow_csv_v2",
          parser_profile_id: "rfc4180_headered_csv_v1",
          row_count_accepted: 1,
          row_count_rejected: 0,
          content_fingerprint:
            "d8481d0e966816edf6a0416a45eb95325333b2a63c15b5f1018dac9a21307518",
        },
      ],
    };
  }
  const projectionResult: NetworkFlowGraphResult["graph_projection_result"] = {
    projection_schema_id: "graph_projection.v2" as const,
    projection_result_id:
      graph.selected_result_binding?.projection_result_id ?? "",
    graph_view_id: graph.graph_view_id,
    source_owner_id: "network_flow_activity" as const,
    source_snapshot_id: "supported-load-snapshot",
    projection_version: "network_flow_activity.v2",
    normalized_configuration_sha256: "2".repeat(64),
    normalized_source_sha256: "3".repeat(64),
    canonical_output_sha256: "4".repeat(64),
    mapped_metadata: {},
    schema_registry: {
      vertex_kinds: [],
      edge_kinds: [],
      property_keys: [],
      metadata_keys: [],
    },
    vertices,
    edges,
    validation_summary: {
      status: "passed",
      fatal_count: 0,
      error_count: 0,
      warning_count: 0,
      info_count: 0,
      issues: [],
    },
    consumer_capabilities: {
      query_shapes: [],
      supports_direct_vertex_lookup: false,
      supports_direct_edge_lookup: false,
      supports_breadth_first_traversal: false,
      supports_alternate_traversal_order: [],
      max_traversal_depth: 0,
      max_traversal_seed_vertices: 0,
      max_kind_filters: 0,
    },
  };
  return {
    schema_id: "cartulary.network_flow.graph_view_result.v6",
    graph_view: graph,
    result: {
      schema_id: "cartulary.network_flow.graph_query_result.v3",
      graph_query_digest: "6".repeat(64),
      semantic_query: semanticQuery,
      graph_projection_result: projectionResult,
      vertex_selectors: vertices.map((vertex) => ({
        projected_vertex_id: vertex.vertex_id,
        selector: {
          kind: "vertex" as const,
          source_vertex_id: vertex.source_entity_ref.source_entity_id,
          endpoint_value: String(vertex.properties.endpoint_value),
        },
      })),
      edge_annotations: edges.map((edge) => ({
        projected_edge_id: edge.edge_id,
        selector: {
          kind: "default_edge" as const,
          direction_kind: "source_to_destination" as const,
          counter_semantics: "source_reported_flow_total" as const,
          source_edge_id: edge.source_relationship_ref.source_relationship_id,
          source_endpoint_value: String(
            vertices.find((vertex) => vertex.vertex_id === edge.src_vertex_id)
              ?.properties.endpoint_value,
          ),
          destination_endpoint_value: String(
            vertices.find((vertex) => vertex.vertex_id === edge.dst_vertex_id)
              ?.properties.endpoint_value,
          ),
          protocol: 6,
          destination_port_present: false as const,
        },
        example_row_refs: [],
        example_refs_truncated: false,
        example_refs_total_count: 1,
      })),
      source_table_refs: [
        {
          network_flow_table_id: "nft_load_1",
          table_version: 1,
          mapping_fingerprint: "5".repeat(64),
          row_count_accepted: 1_001,
          row_count_rejected: 0,
        },
      ],
      result_limits: {
        max_vertices: 5_000,
        max_edges: 10_000,
        max_example_row_refs_per_edge: 10,
        max_aggregate_counter_digits: 39,
        max_contributing_rows_per_graph: 250_000,
        max_time_buckets_per_graph: 256,
      },
      result_variant: { kind: "default_flow_edge_v1" },
    },
  } as NetworkFlowSavedGraphResult;
}

const fixtureStyle = {
  blockSize: "min(48rem, calc(100vh - 2rem))",
  display: "grid",
  gap: "var(--ct-spacing-sm)",
  gridTemplateRows: "auto auto minmax(0, 1fr)",
  inlineSize: "min(100%, calc(100vw - 4rem))",
  maxInlineSize: "96rem",
  minBlockSize: "36rem",
  minWidth: 0,
  overflow: "hidden",
} satisfies CSSProperties;

const headerStyle = {
  alignItems: "center",
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-md)",
  justifyContent: "space-between",
} satisfies CSSProperties;

const surfaceControlsStyle = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
} satisfies CSSProperties;

const gridHostStyle = {
  display: "grid",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;
