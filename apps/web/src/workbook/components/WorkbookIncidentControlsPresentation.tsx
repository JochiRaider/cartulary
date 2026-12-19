import { lazy, type ReactNode, type RefObject, Suspense } from "react";
import type { IncidentControlsSection } from "../../app/landingAdminTypes";
import { CommittedSourcesPanel } from "../../imports/CommittedSourcesPanel";
import type { WorkbookImportController } from "../../imports/WorkbookImportController";
import type { ImportClient } from "../../services/importClient";
import { useWorkbookSecondaryPanel } from "../../shared/WorkbookRecoveryBoundary";
import type {
  WorkbookIncidentControlsMenuItem,
  WorkbookIncidentControlsRendererProps,
  WorkbookIncidentRole,
} from "../../shared/workbookShellContracts";
import {
  authorityDenialReport,
  type WorkbookAuthorityReporter,
  workspaceDenialReport,
} from "../mutations/workbookMutationAuthority";
import { IncidentControlsDrawer } from "./IncidentControlsDrawer";

const LazyImportAssistantFeature = lazy(async () => {
  const feature = await import("../features/ImportAssistantFeature");
  return { default: feature.ImportAssistantFeature };
});

type WorkbookIncidentControlsPresentationProps = {
  readonly onIncidentResourceAccepted?: WorkbookIncidentControlsRendererProps["onIncidentResourceAccepted"];
  readonly density?: WorkbookIncidentControlsRendererProps["density"];
  readonly authorizationRecovery?: WorkbookIncidentControlsRendererProps["authorizationRecovery"];
  readonly activeMenuItem: WorkbookIncidentControlsMenuItem;
  readonly apiBase: string | undefined;
  readonly sourceClient: ImportClient | null;
  readonly sourceId: string | null;
  readonly sourceRecordId: string | null;
  readonly importController: WorkbookImportController;
  readonly closeButtonRef: RefObject<HTMLButtonElement | null>;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly importAssistantAvailable: boolean;
  readonly incidentId: string;
  readonly onClose: (options: {
    readonly restoreTriggerFocus: boolean;
  }) => void;
  /** Receives the controls' denials and lost access as uncertain authorization. */
  readonly isSuspended: () => boolean;
  readonly authority: WorkbookAuthorityReporter;
  readonly onNavigateToView: (viewSchemaId: string) => void;
  readonly renderIncidentControls:
    | ((props: WorkbookIncidentControlsRendererProps) => ReactNode)
    | undefined;
  readonly section: IncidentControlsSection | null;
};

/** Owns lazy support-surface selection inside the incident controls drawer. */
export function WorkbookIncidentControlsPresentation({
  density,
  onIncidentResourceAccepted,
  authorizationRecovery,
  activeMenuItem,
  apiBase,
  importController,
  sourceClient,
  sourceId,
  sourceRecordId,
  closeButtonRef,
  currentIncidentRole,
  importAssistantAvailable,
  incidentId,
  onClose,
  authority,
  isSuspended,
  onNavigateToView,
  renderIncidentControls,
  section,
}: WorkbookIncidentControlsPresentationProps) {
  useWorkbookSecondaryPanel(section !== null, () =>
    onClose({ restoreTriggerFocus: false }),
  );
  if (section === null) return null;
  // The controls' requests are not visible here, so their denials and lost
  // access report under the revision of the role handed to them now.
  const reportDenial = authorityDenialReport(authority);
  const content =
    section === "committed-sources" ? (
      sourceClient ? (
        <CommittedSourcesPanel
          key={`${incidentId}:${sourceId ?? "list"}:${sourceRecordId ?? "all"}`}
          client={sourceClient}
          initialSourceId={sourceId}
          recordId={sourceRecordId}
        />
      ) : (
        <p role="status">
          Source inspection is unavailable for your current access.
        </p>
      )
    ) : section === "import-assistant" && importAssistantAvailable ? (
      <Suspense fallback={<p role="status">Loading import assistant…</p>}>
        <LazyImportAssistantFeature
          density={density}
          controller={importController}
          onNavigateToView={onNavigateToView}
        />
      </Suspense>
    ) : (
      (renderIncidentControls?.({
        density,
        onIncidentResourceAccepted,
        authorizationRecovery,
        activeSection: section,
        apiBase,
        currentIncidentRole,
        incidentId,
        authoritySuspended: isSuspended(),
        beginProtectedRequest: () =>
          isSuspended() ? null : workspaceDenialReport(authority),
        onIncidentAccessLost: reportDenial,
        onSessionRoleChange: reportDenial,
      }) ?? null)
    );
  return (
    <IncidentControlsDrawer
      activeMenuItem={activeMenuItem}
      closeButtonRef={closeButtonRef}
      onClose={onClose}
    >
      {content}
    </IncidentControlsDrawer>
  );
}
