import { type ComponentType, lazy, type ReactNode, Suspense } from "react";
import { ExtensionAvailabilityProvider } from "../../extensions/ExtensionAvailabilityContext";
import type { ExtensionAvailabilityController } from "../../extensions/extensionAvailability";
import {
  networkAnalysisWorkspaceKey,
  networkFlowActivityProfileId,
  reportBuilderWorkspaceKey,
  reportingProfileId,
} from "../../extensions/extensionWorkspaceIdentities";
import type { SheetRef } from "../../shared/sheetRef";
import type { WorkspaceStatusStrip } from "../../shared/WorkspaceStatusLine";
import type {
  AuthorizationDenialReport,
  RetainedIncidentAuthority,
  WorkbookIncidentRole,
} from "../../shared/workbookShellContracts";
import type {
  NetworkAnalysisSeedOfferPort,
  NetworkFlowImportController,
  NetworkFlowIndicatorLinkController,
  NetworkFlowTableController,
  SavedGraphController,
} from "../features/NetworkFlowOperations";
import { shellContentNoticeStyle } from "../layout/workbookShellStyles";
import {
  WorkbookSurfacesFacade,
  type WorkbookSurfacesFacadeProps,
} from "../surfaces/WorkbookSurfacesFacade";

/** What every extension workspace receives from the workbook. */
type SharedWorkspaceProps = {
  /**
   * The workspace's status strip, complete, holding the status the workspace
   * reports as typed items. The workspace places the result as its last row.
   */
  readonly statusStrip: WorkspaceStatusStrip;
  readonly workAreaFrame: ComponentType<{ readonly children: ReactNode }>;
  readonly workbookNavigation?: ReactNode;
  readonly apiBase: string | undefined;
  readonly currentUserId: string | null;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly incidentId: string;
  /** Reports a denied workspace read to the incident's authority. */
  readonly onAuthorizationDenied: AuthorizationDenialReport;
  /**
   * The incident's authorization is uncertain; the shell conceals the
   * workspace until an authorized observation confirms it (Core 03
   * REQ-03-100).
   */
  readonly authoritySuspended: boolean;
};

/** Network Analysis's operations, owned outside its presentation. */
type NetworkFlowWorkspaceProps = {
  readonly tableController: NetworkFlowTableController;
  readonly indicatorLinkController: NetworkFlowIndicatorLinkController;
  readonly savedGraphController: SavedGraphController;
  readonly importController: NetworkFlowImportController;
  readonly entrySeed: NetworkAnalysisSeedOfferPort;
};

type ReportBuilderOwnProps = {
  /** Under which decks finish saving after the workspace closes. */
  readonly retainedAuthority: RetainedIncidentAuthority;
};

type ExtensionWorkspaceRendererProps = {
  readonly shared: SharedWorkspaceProps;
  readonly networkFlow: NetworkFlowWorkspaceProps;
  readonly reportBuilder: ReportBuilderOwnProps;
};

function extensionWorkspaceRegistryKey(
  extensionProfileId: string,
  workspaceKey: string,
): string {
  return `${extensionProfileId}:${workspaceKey}`;
}

const LazyNetworkFlowFeature = lazy(async () => {
  const feature = await import("../features/NetworkFlowFeature");
  return { default: feature.NetworkFlowFeature };
});

const LazyReportBuilderFeature = lazy(async () => {
  const feature = await import("../features/ReportBuilderFeature");
  return { default: feature.ReportBuilderFeature };
});

const extensionWorkspaceRenderers: Readonly<
  Record<string, (props: ExtensionWorkspaceRendererProps) => ReactNode>
> = {
  [extensionWorkspaceRegistryKey(
    networkFlowActivityProfileId,
    networkAnalysisWorkspaceKey,
  )]: (props) => (
    <Suspense fallback={null}>
      <LazyNetworkFlowFeature {...props.shared} {...props.networkFlow} />
    </Suspense>
  ),
  [extensionWorkspaceRegistryKey(
    reportingProfileId,
    reportBuilderWorkspaceKey,
  )]: (props) => (
    <Suspense fallback={null}>
      <LazyReportBuilderFeature {...props.shared} {...props.reportBuilder} />
    </Suspense>
  ),
};

type WorkbookActiveSurfacePresentationProps = {
  readonly extension: {
    readonly availability: ExtensionAvailabilityController;
    readonly revision: number;
    /**
     * The incident's authorization is uncertain: the workspace stays mounted
     * but concealed, so an authorized observation exposes it in place (Core 03
     * REQ-03-100).
     */
    readonly suspended: boolean;
  };
  readonly extensionRenderer: ExtensionWorkspaceRendererProps;
  readonly sheetRef: SheetRef;
  readonly surface: WorkbookSurfacesFacadeProps;
};

/** Selects one active built-in or extension renderer for the current sheet. */
export function WorkbookActiveSurfacePresentation({
  extension,
  extensionRenderer,
  sheetRef,
  surface,
}: WorkbookActiveSurfacePresentationProps) {
  if (sheetRef.kind !== "extension_workspace") {
    return <WorkbookSurfacesFacade {...surface} />;
  }
  if (
    !extension.availability.isRenderable({
      extensionProfileId: sheetRef.extension_profile_id,
      workspaceKey: sheetRef.workspace_key,
    })
  ) {
    return (
      <p style={shellContentNoticeStyle}>
        This extension workspace is not currently available.
      </p>
    );
  }
  const renderer =
    extensionWorkspaceRenderers[
      extensionWorkspaceRegistryKey(
        sheetRef.extension_profile_id,
        sheetRef.workspace_key,
      )
    ];
  if (!renderer) {
    return (
      <p style={shellContentNoticeStyle}>
        This extension workspace is not available in this client.
      </p>
    );
  }
  const lifecycleKey = `${extension.availability.currentTag()?.epochId ?? "disabled"}:${extension.revision}`;
  return (
    <ExtensionAvailabilityProvider
      controller={extension.availability}
      key={lifecycleKey}
    >
      <div
        hidden={extension.suspended}
        style={extension.suspended ? undefined : { display: "contents" }}
      >
        {renderer(extensionRenderer)}
      </div>
    </ExtensionAvailabilityProvider>
  );
}
