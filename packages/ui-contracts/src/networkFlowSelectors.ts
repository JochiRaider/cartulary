import type { StableTestId } from "./selectorCore";
import {
  encodedTestId,
  encodeSelectorSegment,
  stableTestId,
  testIdFamilyPattern,
  testIdFamilySelector,
} from "./selectorCore";

export type NetworkAnalysisSelector =
  | "accepted-grid"
  | "accepted-query-apply"
  | "accepted-query-clear"
  | "column-menu"
  | "contributor-close"
  | "contributor-grid"
  | "contributor-drawer"
  | "diagnostics-summary"
  | "entry-seed-notice"
  | "delete-cancel"
  | "delete-confirm"
  | "delete-confirmation"
  | "delete-dialog"
  | "delete-trigger"
  | "filters"
  | "advanced-filters"
  | "applied-filters"
  | "applied-diagnostic-filters"
  | "graph-panel"
  | "graph-live-region"
  | "graph-presentation-drawing"
  | "graph-presentation-lists"
  | "graph-scope"
  | "graph-surface-explore"
  | "graph-surface-saved"
  | "import-input"
  | "import-progress"
  | "import-replay"
  | "import-resume"
  | "import-source-reload"
  | "import-handoff"
  | "import-cancel"
  | "import-trigger"
  | "inspector"
  | "inspector-close"
  | "indicator-link-cancel"
  | "indicator-link-confirmation"
  | "indicator-link-dialog"
  | "indicator-link-existing-id"
  | "indicator-link-submit"
  | "layout-reset"
  | "load-fixture"
  | "mapping-apply"
  | "mapping-dialog"
  | "mapping-display-name"
  | "mapping-preview"
  | "mapping-preview-summary"
  | "mapping-profile"
  | "mapping-timestamp-mode"
  | "mapping-timezone"
  | "mapping-unknown-policy"
  | "mode-graph"
  | "mode-rejected"
  | "mode-rows"
  | "page-status"
  | "refresh"
  | "rename-cancel"
  | "rename-dialog"
  | "rename-input"
  | "rename-submit"
  | "rename-trigger"
  | "rejected-grid"
  | "rejected-query-clear"
  | "saved-graph-contributors"
  | "saved-graph-create"
  | "saved-graph-dialog"
  | "saved-graph-heading"
  | "saved-graph-name"
  | "saved-graph-result"
  | "saved-graphs"
  | "seeded-further-scopes"
  | "seeded-results"
  | "seeded-scope"
  | "status"
  | "tab"
  | "workspace"
  | "workspace-header";

export function networkAnalysisTestId(
  selector: NetworkAnalysisSelector,
): StableTestId {
  return stableTestId(`network-flow-analysis-${selector}`);
}

export function networkAnalysisTableTabTestId(
  networkFlowTableId: string,
): StableTestId {
  return stableTestId(
    encodedTestId("network-flow-table-tab", networkFlowTableId, "table_id"),
  );
}

export function networkAnalysisEdgeFamilySelector(): string {
  return testIdFamilySelector(networkAnalysisEdgeTestId);
}

/** Matches the entry of every edge in the exploration graph. */
export function networkAnalysisEdgeTestIdPattern(): RegExp {
  return testIdFamilyPattern(networkAnalysisEdgeTestId);
}

export function networkAnalysisVertexFamilySelector(): string {
  return testIdFamilySelector(networkAnalysisVertexTestId);
}

/** Matches the entry of every vertex in the exploration graph. */
export function networkAnalysisVertexTestIdPattern(): RegExp {
  return testIdFamilyPattern(networkAnalysisVertexTestId);
}

export function networkAnalysisEdgeTestId(edgeId: string): StableTestId {
  return stableTestId(encodedTestId("network-flow-edge", edgeId, "edge_id"));
}

export function networkAnalysisVertexTestId(vertexId: string): StableTestId {
  return stableTestId(
    encodedTestId("network-flow-vertex", vertexId, "vertex_id"),
  );
}

export function networkAnalysisSavedGraphEdgeTestId(
  edgeId: string,
): StableTestId {
  return stableTestId(
    encodedTestId("network-flow-saved-graph-edge", edgeId, "edge_id"),
  );
}

/** Matches the entry of every edge in the saved graph's result list. */
export function networkAnalysisSavedGraphEdgeTestIdPattern(): RegExp {
  return testIdFamilyPattern(networkAnalysisSavedGraphEdgeTestId);
}

export function networkAnalysisSavedGraphVertexTestId(
  vertexId: string,
): StableTestId {
  return stableTestId(
    encodedTestId("network-flow-saved-graph-vertex", vertexId, "vertex_id"),
  );
}

/** Matches the entry of every vertex in the saved graph's result list. */
export function networkAnalysisSavedGraphVertexTestIdPattern(): RegExp {
  return testIdFamilyPattern(networkAnalysisSavedGraphVertexTestId);
}

export function networkAnalysisSavedGraphTestId(
  graphViewId: string,
): StableTestId {
  return stableTestId(
    encodedTestId("network-flow-saved-graph", graphViewId, "graph_view_id"),
  );
}

export function networkAnalysisRowCellTestId(
  rowId: string,
  fieldKey: string,
): StableTestId {
  return stableTestId(
    `${encodedTestId("network-flow-row-cell", rowId, "row_id")}-${encodeSelectorSegment(fieldKey, "field_key")}`,
  );
}

export function networkAnalysisDiagnosticCellTestId(
  diagnosticId: string,
  fieldKey: string,
): StableTestId {
  return stableTestId(
    `${encodedTestId("network-flow-diagnostic-cell", diagnosticId, "diagnostic_id")}-${encodeSelectorSegment(fieldKey, "field_key")}`,
  );
}

export function networkAnalysisColumnActionTestId(
  fieldKey: string,
  action: "move-earlier" | "move-later" | "toggle",
): StableTestId {
  return stableTestId(
    `network-flow-column-${encodeSelectorSegment(fieldKey, "field_key")}-${action}`,
  );
}
