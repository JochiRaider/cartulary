import { loadSession } from "../app/api/authAccountClient";
import type { AuthorizationRecoveryPort } from "../shared/workbookShellContracts";
import type {
  WorkbookMutationAuthority,
  WorkbookOwnerAuthorityPort,
} from "../workbook/mutations/workbookMutationAuthority";

export type OwnerAuthorityPortFake = WorkbookOwnerAuthorityPort & {
  /** Origin revisions of reported denials, in order. */
  readonly reports: number[];
  /** Advances the revision, as a settled observation does. */
  advance(): void;
  /**
   * Hands an observed authority to the owners under test, as the runtime's
   * fan-out does. A no-op models an obsolete observation, which the
   * coordinator drops.
   */
  apply: (authority: WorkbookMutationAuthority) => void;
};

/**
 * Stands in for the runtime's incident observation in owner tests. A freshness
 * check calls `read`; a rejection is a failed read and resolves null, as the
 * coordinator never assumes authorization.
 */
export function ownerAuthorityPortFake({
  read,
  apply = () => {},
}: {
  readonly read: (
    signal: AbortSignal,
  ) => Promise<WorkbookMutationAuthority | null>;
  readonly apply?: (authority: WorkbookMutationAuthority) => void;
}): OwnerAuthorityPortFake {
  let revision = 0;
  const reports: number[] = [];
  const fake: OwnerAuthorityPortFake = {
    reports,
    apply,
    observeCurrent: async (signal) => {
      let observed: WorkbookMutationAuthority | null;
      try {
        observed = await read(signal);
      } catch {
        return null;
      }
      if (observed) fake.apply(observed);
      return observed;
    },
    revision: () => revision,
    reportUncertain: (origin) => {
      reports.push(origin);
    },
    advance: () => {
      revision++;
    },
  };
  return fake;
}

export function workbookAuthorizationRecovery(): AuthorizationRecoveryPort {
  return {
    recover: async ({ incidentId, signal }) => {
      const result = await loadSession({ signal });
      if (signal.aborted) return { kind: "cancelled" };
      if (!result.ok)
        return result.status === 401
          ? { kind: "session_lost" }
          : { kind: "unavailable", failure: "transient" };
      const membership = result.payload.data.memberships.find(
        (entry) => entry.incident_id === incidentId,
      );
      return membership === undefined
        ? { kind: "access_lost" }
        : {
            kind: "authorized",
            role: membership.role,
            userId: result.payload.data.user_id,
          };
    },
  };
}
