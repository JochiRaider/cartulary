import { useCallback, useEffect, useRef, useState } from "react";
import type { useIncidentCollaborationSession } from "../../collaboration/IncidentCollaborationSession";
import {
  type IncidentResource,
  validIncidentResource,
} from "../../shared/incidentResource";
import type { WorkbookIncidentIdentity } from "../models/workbookIncidentIdentity";
import {
  authorityDenialReport,
  type WorkbookAuthorityReporter,
} from "../mutations/workbookMutationAuthority";
import type { WorkbookIncidentPort } from "../ports/WorkbookIncidentPort";
import { workbookFailureLifecycle } from "../ports/WorkbookPortResult";

export function useWorkbookIncidentIdentity({
  incidentPort,
  incidentId,
  collaborationSession,
  initialIncidentIdentity,
  acceptedIncidentResource,
  onIncidentResourceObserved,
  authority,
}: {
  readonly incidentPort: WorkbookIncidentPort;
  readonly collaborationSession?: Pick<
    ReturnType<typeof useIncidentCollaborationSession>,
    "subscribe"
  >;
  readonly acceptedIncidentResource?: IncidentResource | null | undefined;
  readonly onIncidentResourceObserved?:
    | ((resource: IncidentResource) => void)
    | undefined;
  readonly incidentId: string;
  readonly initialIncidentIdentity?: WorkbookIncidentIdentity | undefined;
  /** Reports a denied identity read under the revision the read began in. */
  readonly authority?: WorkbookAuthorityReporter | undefined;
}) {
  const [incidentIdentity, setIncidentIdentity] =
    useState<WorkbookIncidentIdentity | null>(
      () => initialIncidentIdentity ?? null,
    );
  const [incidentIdentityError, setIncidentIdentityError] = useState<
    string | null
  >(null);

  const [lifecycleGeneration, setLifecycleGeneration] = useState(0);
  useEffect(
    () =>
      collaborationSession?.subscribe((event) => {
        if (event.kind === "incident_closed")
          setLifecycleGeneration((generation) => generation + 1);
      }),
    [collaborationSession],
  );
  const observed = useRef(onIncidentResourceObserved);
  observed.current = onIncidentResourceObserved;
  const currentIncident = useRef(incidentId);
  currentIncident.current = incidentId;
  const acceptIncidentResource = useCallback(
    (next: WorkbookIncidentIdentity) => {
      if (next.incident_id !== currentIncident.current) return;
      setIncidentIdentity((previous) =>
        previous?.incident_id === next.incident_id &&
        previous.incident_version >= next.incident_version
          ? previous
          : next,
      );
    },
    [],
  );

  useEffect(() => {
    if (
      acceptedIncidentResource &&
      validIncidentResource(acceptedIncidentResource, incidentId)
    )
      acceptIncidentResource(acceptedIncidentResource);
  }, [acceptedIncidentResource, incidentId, acceptIncidentResource]);

  useEffect(() => {
    if (
      initialIncidentIdentity?.incident_id === incidentId &&
      lifecycleGeneration === 0
    ) {
      acceptIncidentResource(initialIncidentIdentity);
      setIncidentIdentityError(null);
      return;
    }
    const controller = new AbortController();
    const loadIncidentIdentity = async () => {
      setIncidentIdentityError(null);
      const denied = authority ? authorityDenialReport(authority) : undefined;
      const result = await incidentPort.getIdentity({
        signal: controller.signal,
      });
      if (
        controller.signal.aborted ||
        currentIncident.current !== incidentId ||
        result.kind === "aborted"
      ) {
        return;
      }
      if (result.kind === "rejected") {
        if (
          workbookFailureLifecycle(result.failure).kind ===
          "authority_unavailable"
        ) {
          denied?.();
        }
        setIncidentIdentityError(result.failure.message);
        return;
      }
      acceptIncidentResource(result.value);
      if (result.value.resource) observed.current?.(result.value.resource);
    };
    void loadIncidentIdentity();
    return () => {
      controller.abort();
    };
  }, [
    incidentPort,
    incidentId,
    lifecycleGeneration,
    initialIncidentIdentity,
    authority,
    acceptIncidentResource,
  ]);

  return {
    incidentIdentity,
    acceptIncidentResource,
    incidentIdentityError,
  };
}
