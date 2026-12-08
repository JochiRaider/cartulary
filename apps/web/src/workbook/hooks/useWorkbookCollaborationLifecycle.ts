import { useCallback, useEffect, useMemo, useState } from "react";
import type { useIncidentCollaborationSession } from "../../collaboration/IncidentCollaborationSession";
import { type SheetRef, sheetRefKey } from "../../shared/sheetRef";
import { useWorkbookCollaborationCoordinatorSession } from "../collaboration/useWorkbookCollaborationCoordinator";
import { createWorkbookCollaborationCoordinator } from "../collaboration/WorkbookCollaborationCoordinator";
import {
  systemWorkbookCollaborationClock,
  systemWorkbookCollaborationScheduler,
} from "../collaboration/workbookCollaborationTiming";
import type { WorkbookActiveSurfacePort } from "../collaboration/workbookSurfacePort";
import type { WorkbookQueryInvalidationReason } from "../lifecycle/workbookInvalidation";
import { timelineViewSchemaId } from "../models/workbookSurfaceRegistry";
import type { WorkbookMutationRuntime } from "../runtime/WorkbookMutationRuntime";

type WorkbookCollaborationLifecycleOptions = {
  readonly activeSurfacePort: WorkbookActiveSurfacePort | null;
  readonly cancelGridEntryFocus: () => void;
  readonly collaborationSession: ReturnType<
    typeof useIncidentCollaborationSession
  >;
  readonly extensionInvalidation: () => void;
  readonly incidentId: string;
  readonly mutationRuntime: WorkbookMutationRuntime;
  readonly queryInvalidation: (reason: WorkbookQueryInvalidationReason) => void;
  readonly sheetRef: SheetRef;
  readonly sheetReloadToken: number;
  readonly surface: string;
};

/** Owns collaboration invalidation, session projection, and surface registration. */
export function useWorkbookCollaborationLifecycle({
  activeSurfacePort,
  cancelGridEntryFocus,
  collaborationSession,
  extensionInvalidation,
  incidentId,
  mutationRuntime,
  queryInvalidation,
  sheetRef,
  sheetReloadToken,
  surface,
}: WorkbookCollaborationLifecycleOptions) {
  const [evidenceGeneration, setEvidenceGeneration] = useState(0);
  const [inspectorGeneration, setInspectorGeneration] = useState(0);
  const [continuityGeneration, setContinuityGeneration] = useState(0);
  const continuityInvalidation = useCallback(() => {
    cancelGridEntryFocus();
    setContinuityGeneration((current) => current + 1);
  }, [cancelGridEntryFocus]);
  const evidenceInvalidation = useCallback(() => {
    setEvidenceGeneration((current) => current + 1);
  }, []);
  const inspectorInvalidation = useCallback(() => {
    setInspectorGeneration((current) => current + 1);
  }, []);
  const projection = useMemo(
    () =>
      createWorkbookCollaborationCoordinator({
        clock: systemWorkbookCollaborationClock,
        continuityInvalidation,
        evidenceInvalidation,
        extensionInvalidation,
        incidentId,
        initialSheetRef: {
          kind: "view_schema",
          id: timelineViewSchemaId,
        },
        inspectorInvalidation,
        mutationRuntime,
        queryInvalidation,
        scheduler: systemWorkbookCollaborationScheduler,
      }),
    [
      continuityInvalidation,
      evidenceInvalidation,
      extensionInvalidation,
      incidentId,
      inspectorInvalidation,
      mutationRuntime,
      queryInvalidation,
    ],
  );
  const snapshot = useWorkbookCollaborationCoordinatorSession({
    projection,
    session: collaborationSession,
    sheetRef,
  });

  useEffect(() => {
    if (activeSurfacePort === null) return;
    return projection.registerActiveSurface(activeSurfacePort);
  }, [activeSurfacePort, projection]);

  const subjectKey = `${surface}:${sheetRefKey(sheetRef)}:${sheetReloadToken}`;
  return {
    continuityResetKey: `${subjectKey}:${continuityGeneration}`,
    inspectorResetKey: `${subjectKey}:${inspectorGeneration}:${evidenceGeneration}`,
    projection,
    snapshot,
  };
}
