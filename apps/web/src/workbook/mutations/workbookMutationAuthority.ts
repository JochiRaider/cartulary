import type {
  AuthorizationDenialReport,
  WorkbookIncidentRole,
} from "../../shared/workbookShellContracts";

export type WorkbookMutationAuthority = Readonly<{
  actorId: string;
  sessionIdentity: string;
  incidentId: string;
  role: WorkbookIncidentRole;
  closed: boolean;
}>;

const writableRoles: ReadonlySet<WorkbookIncidentRole> = new Set([
  "editor",
  "reviewer",
  "admin",
]);

/** Whether an incident role may write, apart from closure. */
export function rolePermitsWrites(role: WorkbookIncidentRole): boolean {
  return writableRoles.has(role);
}

/** Whether accepted authority admits incident writes: a write role on an open incident. */
export function authorityPermitsWrites(
  authority: WorkbookMutationAuthority | null,
): boolean {
  return (
    authority !== null && !authority.closed && rolePermitsWrites(authority.role)
  );
}

/**
 * The incident's authorization observation as a feature owner uses it (Core 03
 * REQ-03-100). Owners neither read nor write authority themselves: they check
 * freshness through the single observation and report denials to it, and
 * accepted authority reaches them through the runtime's fan-out.
 */
export type WorkbookOwnerAuthorityPort = Readonly<{
  /**
   * Joins or starts the incident's authoritative read before admission, replay
   * or refresh. Resolves with the accepted authority after every owner received
   * it, or null when the read failed, found loss, or the signal stopped the wait.
   */
  observeCurrent(
    signal: AbortSignal,
  ): Promise<WorkbookMutationAuthority | null>;
  /** The observation revision that work dispatched now begins under. */
  revision(): number;
  /**
   * A denial of work dispatched under `origin` makes incident authorization
   * uncertain; a report from an older revision is obsolete.
   */
  reportUncertain(origin: number): void;
}>;

/**
 * The part of the observation that work reporting denials uses: owners,
 * readers, drivers and presentation reads that never check freshness.
 */
export type WorkbookAuthorityReporter = Pick<
  WorkbookOwnerAuthorityPort,
  "revision" | "reportUncertain"
>;

/**
 * Binds a denial report to the revision work dispatched now begins under
 * (REQ-03-100). Call it at dispatch, never when the denial arrives: a denial of
 * work that began before a newer observation settled is obsolete.
 */
export function authorityDenialReport(
  reporter: WorkbookAuthorityReporter,
): () => void {
  const origin = reporter.revision();
  return () => reporter.reportUncertain(origin);
}

/** A workspace also needs to know whether to present a denial. */
export function workspaceDenialReport(
  reporter: WorkbookAuthorityReporter,
): AuthorizationDenialReport {
  const origin = reporter.revision();
  return () => {
    if (reporter.revision() !== origin) return "obsolete";
    reporter.reportUncertain(origin);
    return "reported";
  };
}
