import type { IncidentControlsSection } from "../app/landingAdminTypes";
import type { IncidentResource } from "./incidentResource";

/** A denied read may belong to an authority revision already replaced. */
export type AuthorizationDenialReport = () => "reported" | "obsolete";

export type WorkbookIncidentRole =
  | "viewer"
  | "editor"
  | "reviewer"
  | "admin"
  | "";

/**
 * An incident's authority for work that outlives the surface that began it
 * (Core 03 REQ-03-100). The incident's retained runtime supplies one for its
 * lifetime, so such work is sent under it whichever surface is mounted.
 */
export type RetainedIncidentAuthority = {
  readonly getSnapshot: () => {
    /**
     * `suspended`: authorization is uncertain, so nothing is sent until an
     * observation settles. `retired`: this authority never returns.
     */
    readonly phase: "current" | "suspended" | "retired";
    /** The accepted role, or null before an observation or without access. */
    readonly role: WorkbookIncidentRole | null;
  };
  /** Begins a request under the current authority; null refuses it. */
  readonly begin: () => AuthorizationDenialReport | null;
  readonly subscribe: (listener: () => void) => () => void;
};

/** Semantic authorization-recovery capability and outcomes shared by app and workbook owners. */
export type AuthorizationRecoveryResult =
  | {
      readonly kind: "authorized";
      readonly role: WorkbookIncidentRole;
      readonly userId: string;
    }
  | { readonly kind: "access_lost" }
  | { readonly kind: "cancelled" }
  | { readonly kind: "session_lost" }
  | {
      readonly kind: "unavailable";
      readonly failure: "transient" | "contract";
    };

export interface AuthorizationRecoveryPort {
  recover(input: {
    readonly incidentId: string;
    readonly signal: AbortSignal;
  }): Promise<AuthorizationRecoveryResult>;
}

export type WorkbookDensityMode = "compact" | "default" | "comfortable";

export type WorkbookIncidentControlsMenuItem = {
  readonly description: string;
  readonly label: string;
  readonly section: IncidentControlsSection;
};

export type WorkbookAccountApplicationMenuProps = {
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly incidentControls: {
    readonly activeSection: IncidentControlsSection;
    readonly items: readonly WorkbookIncidentControlsMenuItem[];
    readonly onSelectSection: (
      section: IncidentControlsSection,
      returnFocusTarget?: HTMLElement | null,
    ) => void;
  };
};

export type WorkbookAccountModel = {
  readonly display_name: string;
  readonly is_deployment_admin: boolean;
  readonly user_id: string;
};

export type WorkbookIncidentControlsRendererProps = {
  readonly beginProtectedRequest?: () => AuthorizationDenialReport | null;
  readonly authoritySuspended?: boolean;
  readonly onIncidentResourceAccepted?:
    | ((resource: IncidentResource) => void)
    | undefined;
  readonly density?: WorkbookDensityMode | undefined;
  /**
   * The workbook's incident authorization recovery (D-6): controls recover
   * through the workbook's observation and never write authority back.
   */
  readonly authorizationRecovery?: AuthorizationRecoveryPort | undefined;
  readonly activeSection: IncidentControlsSection;
  readonly apiBase?: string | undefined;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly incidentId: string;
  readonly onIncidentAccessLost?: (() => void) | undefined;
  readonly onSessionRoleChange?: (() => Promise<void> | void) | undefined;
};
