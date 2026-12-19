import type { SheetRef } from "../shared/sheetRef";

export const networkFlowActivityProfileId = "network_flow_activity";
export const networkFlowRouteFamily =
  "/api/v1/incidents/{incident_id}/network-flow";
export const networkAnalysisWorkspaceKey = "network_analysis";
export const reportingProfileId = "snapshot_reporting";
export const reportBuilderWorkspaceKey = "report_builder";
export const reportingSnapshotsRoute = "/api/v1/snapshots";
export const reportingReleasesRoute = "/api/v1/releases";
export const reportingIncidentReleasesRoute =
  "/api/v1/incidents/{incident_id}/releases";
export const reportingRetainedArtifactsRoute =
  "/api/v1/incidents/{incident_id}/retained-report-artifacts";
export const importProfileId = "import";
export const importRouteFamily = "/api/v1/import-sessions";

export function networkAnalysisSheetRef(): Extract<
  SheetRef,
  { kind: "extension_workspace" }
> {
  return {
    kind: "extension_workspace",
    extension_profile_id: networkFlowActivityProfileId,
    workspace_key: networkAnalysisWorkspaceKey,
  };
}

export function reportBuilderSheetRef(): Extract<
  SheetRef,
  { kind: "extension_workspace" }
> {
  return {
    kind: "extension_workspace",
    extension_profile_id: reportingProfileId,
    workspace_key: reportBuilderWorkspaceKey,
  };
}

/** One extension workspace this client can show in the workbook. */
export interface ExtensionWorkspaceEntry {
  readonly sheetRef: Extract<SheetRef, { kind: "extension_workspace" }>;
  readonly label: string;
  /**
   * Whether the workspace stays open on a closed incident. Network Analysis
   * closes with the incident; deck work does not end when an incident closes
   * (Report Composition REQ-RC-020a).
   */
  readonly openOnClosedIncident: boolean;
}

/** The workspaces in the order they appear under Extensions in More views. */
export const extensionWorkspaceEntries: readonly ExtensionWorkspaceEntry[] = [
  {
    sheetRef: networkAnalysisSheetRef(),
    label: "Network Analysis",
    openOnClosedIncident: false,
  },
  {
    sheetRef: reportBuilderSheetRef(),
    label: "Report builder",
    openOnClosedIncident: true,
  },
];

/** The entry a sheet reference names, or null for any other sheet. */
export function extensionWorkspaceEntry(
  sheetRef: SheetRef,
): ExtensionWorkspaceEntry | null {
  if (sheetRef.kind !== "extension_workspace") return null;
  return (
    extensionWorkspaceEntries.find(
      (entry) =>
        entry.sheetRef.extension_profile_id === sheetRef.extension_profile_id &&
        entry.sheetRef.workspace_key === sheetRef.workspace_key,
    ) ?? null
  );
}
