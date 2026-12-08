import type { WorkbookMutationRuntime } from "../workbook/runtime/WorkbookMutationRuntime";

/**
 * A request the runtime sends while a probe seeds or exposes its work. A route
 * answers it, or returns undefined to leave it to the next route.
 */
export type LifecycleConformanceRequest = {
  readonly url: string;
  readonly method: string;
  readonly body: unknown;
};

export type LifecycleConformanceRoute = (
  request: LifecycleConformanceRequest,
) => Response | undefined;

export type LifecycleConformanceContext = {
  readonly runtime: WorkbookMutationRuntime;
  readonly incidentId: string;
  /** The account the accepted authority names. */
  readonly actorId: string;
  /** Answers the member's own reads; routes registered first answer first. */
  route(handler: LifecycleConformanceRoute): void;
  /** Runs the scenario's clock until the condition holds, or fails naming `what`. */
  settle(condition: () => boolean, what: string): Promise<void>;
  /** Runs the scenario's clock until the work settles and returns its result. */
  settleWork<T>(work: Promise<T>, what: string): Promise<T>;
};

/** What a lifecycle member exposes of the work its probe seeded. */
export type LifecycleConformanceView = {
  readonly exposed: boolean;
  /** The retained work as exposed, compared across restoration. */
  readonly value: unknown;
  /** Whether the exposed work's commands are available; null when it has none. */
  readonly writable: boolean | null;
  /** The presentation attachment that holds the work, when the member has one. */
  readonly attachment?: unknown;
};

/**
 * Seeds retained work in one `WorkbookFeatureLifecycle` member and reads what
 * that member exposes of it, so one conformance test can run every member
 * through the same incident-authority lifecycle (REQ-03-100, AC-662).
 */
export type LifecycleConformanceProbe = {
  /** Seeds retained work under accepted editor authority. */
  seed(context: LifecycleConformanceContext): void | Promise<void>;
  view(context: LifecycleConformanceContext): LifecycleConformanceView;
};

/** Probes keyed by member: a feature key, or `timeline.<contribution>`. */
export type LifecycleConformanceProbes = Readonly<
  Record<string, LifecycleConformanceProbe>
>;

/** The composed members that no probe covers. */
export function uncoveredLifecycleMembers(
  members: readonly string[],
  probes: LifecycleConformanceProbes,
): string[] {
  return members.filter((member) => !Object.hasOwn(probes, member));
}
