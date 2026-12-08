import { useCallback, useEffect, useMemo, useSyncExternalStore } from "react";
import type { WorkbookIncidentAuthority } from "../runtime/WorkbookIncidentAuthority";

type WorkbookAuthorizationStateOptions = {
  readonly accountUserId: string | undefined;
  readonly authority: WorkbookIncidentAuthority;
  readonly onIncidentAccessLost: (() => void) | undefined;
  readonly onSessionLost?: (() => void) | undefined;
};

/**
 * Presents the retained runtime's incident authorization. The runtime owns the
 * observation and its read; the application owns session acceptance.
 */
export function useWorkbookAuthorizationState({
  accountUserId,
  authority,
  onIncidentAccessLost,
  onSessionLost,
}: WorkbookAuthorizationStateOptions) {
  const snapshot = useSyncExternalStore(
    authority.subscribe,
    authority.getSnapshot,
    authority.getSnapshot,
  );
  useEffect(
    () =>
      authority.subscribeLoss((loss) => {
        if (loss === "incident_access") onIncidentAccessLost?.();
        else onSessionLost?.();
      }),
    [authority, onIncidentAccessLost, onSessionLost],
  );
  const accessLost = snapshot.loss === "incident_access";
  const currentUserId = accessLost
    ? null
    : snapshot.observation
      ? snapshot.observation.userId || null
      : (accountUserId ?? null);
  const currentIncidentRole = accessLost
    ? ""
    : (snapshot.observation?.role ?? null);
  // A startup or session-recovery read; it suspends nothing. A denial is
  // reported to the runtime's observation instead.
  const refreshAuthorization = useCallback(
    () => authority.refresh(),
    [authority],
  );
  const acceptedAuthority = useMemo(
    () => ({
      userId: currentUserId,
      role: currentIncidentRole,
      revision: snapshot.revision,
    }),
    [currentUserId, currentIncidentRole, snapshot.revision],
  );
  return {
    acceptedAuthority,
    authorizationGeneration: `${currentUserId ?? "anonymous"}:${currentIncidentRole ?? "none"}:${snapshot.revision}`,
    currentIncidentRole,
    currentUserId,
    refreshAuthorization,
  };
}
