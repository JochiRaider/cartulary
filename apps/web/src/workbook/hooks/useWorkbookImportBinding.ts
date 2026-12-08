import { useLayoutEffect, useMemo, useRef, useSyncExternalStore } from "react";
import type { ExtensionAvailabilityController } from "../../extensions/extensionAvailability";
import {
  importProfileId,
  importRouteFamily,
} from "../../extensions/extensionWorkspaceIdentities";
import type { WorkbookImportController } from "../../imports/WorkbookImportController";
import type { WorkbookImportSurfaceBinding } from "../../imports/workbookImportBinding";
import { ImportClient } from "../../services/importClient";
import { useWorkflowAttachment } from "../../shared/useWorkflowAttachment";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import type { AttachWorkflow } from "../../shared/workflowAttachment";
import {
  authorityDenialReport,
  type WorkbookAuthorityReporter,
} from "../mutations/workbookMutationAuthority";

export function useWorkbookImportBinding(options: {
  readonly controller: WorkbookImportController;
  readonly attach: AttachWorkflow<WorkbookImportSurfaceBinding>;
  readonly incidentId: string;
  readonly apiBase: string | undefined;
  readonly availability: ExtensionAvailabilityController;
  readonly role: WorkbookIncidentRole | null;
  readonly closed: boolean;
  /**
   * The incident's authorization is uncertain (Core 03 REQ-03-100): the
   * workflow pauses dispatch and observation and conceals its presentation, as
   * for unresolved readiness, and returning authority restores review only
   * (REQ-03-309).
   */
  readonly suspended: boolean;
  /** Receives denials of the workflow's work (REQ-03-100). */
  readonly authority: WorkbookAuthorityReporter;
}) {
  const readiness = useSyncExternalStore(
    (listener) => options.availability.subscribeAuthority(listener),
    () =>
      options.availability.routeReadiness(importProfileId, importRouteFamily),
  );
  // The workflow's dispatch is not visible here, so its denials report under
  // the revision of the authority attached with its role in this render.
  const reportDenial = authorityDenialReport(options.authority);
  const callbacks = useRef({ ...options, reportDenial });
  useLayoutEffect(() => {
    callbacks.current = { ...options, reportDenial };
  });
  const client = useMemo(
    () =>
      new ImportClient({
        availability: options.availability,
        apiBase: options.apiBase,
        incidentId: options.incidentId,
      }),
    [options.availability, options.apiBase, options.incidentId],
  );
  const { incidentId, role, closed } = options;
  useWorkflowAttachment(options.attach, {
    incidentId,
    readiness: options.suspended ? "pending" : readiness,
    role,
    closed,
    client,
    accessFailure: () => {
      callbacks.current.reportDenial();
    },
  });
}
