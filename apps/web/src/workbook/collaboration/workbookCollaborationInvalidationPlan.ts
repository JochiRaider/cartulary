import type {
  WorkbookDependentPresentationInvalidationReason,
  WorkbookInvalidationReason,
  WorkbookMutationInvalidationReason,
  WorkbookQueryInvalidationReason,
} from "../lifecycle/workbookInvalidation";

export type WorkbookCollaborationInvalidationEffect =
  | {
      readonly kind: "mutation";
      readonly reason: WorkbookMutationInvalidationReason;
    }
  | {
      readonly kind: "query" | "active_surface";
      readonly reason: WorkbookQueryInvalidationReason;
    }
  | {
      readonly kind: "inspector" | "continuity" | "evidence";
      readonly reason: WorkbookDependentPresentationInvalidationReason;
    }
  | {
      readonly kind: "extension";
      readonly reason: Extract<
        WorkbookInvalidationReason,
        | { readonly kind: "session_unavailable" }
        | { readonly kind: "incident_access_lost" }
      >;
    }
  | { readonly kind: "presence" };

/**
 * An uncertainty episode suspends authority (REQ-03-100): it withdraws
 * collaboration state, rows and query results, but resets no presentation that
 * holds attachment, so an authorized observation restores it in place (D-2).
 * Inspector, continuity and Evidence presentation conceal through the
 * runtime's suspension instead, and so do extension workspaces and their
 * owners: extension availability is the deployment's, not the observation's,
 * so a check leaves it in place (D-12).
 */
export function planWorkbookAuthoritySuspension(): readonly WorkbookCollaborationInvalidationEffect[] {
  const reason = { kind: "session_unavailable" } as const;
  return [
    { kind: "mutation", reason },
    { kind: "query", reason },
    { kind: "active_surface", reason },
    { kind: "presence" },
  ];
}

export function planWorkbookCollaborationInvalidation(
  reason: WorkbookInvalidationReason,
): readonly WorkbookCollaborationInvalidationEffect[] {
  switch (reason.kind) {
    case "session_unavailable":
    case "incident_access_lost":
      return [
        { kind: "mutation", reason },
        { kind: "query", reason },
        { kind: "active_surface", reason },
        { kind: "extension", reason },
        { kind: "presence" },
        { kind: "inspector", reason },
        { kind: "continuity", reason },
        { kind: "evidence", reason },
      ];
    // Closure, like write-role loss, withdraws write admission only: readable
    // authoring stays in place with its commands unavailable (REQ-03-100), and
    // every read stays authorized (Core 03 REQ-03-287). The stream has ended, so
    // presence clears.
    case "incident_closed":
      return [{ kind: "mutation", reason }, { kind: "presence" }];
    case "collaboration_reset_required":
      return [
        { kind: "presence" },
        { kind: "query", reason },
        { kind: "active_surface", reason },
      ];
    // Write-role loss withdraws write admission only. Readable authoring stays
    // in place with its commands unavailable (REQ-03-100), so no presentation
    // that holds attachment resets.
    case "incident_role_changed":
      return [{ kind: "mutation", reason }];
    case "runtime_disposed":
      return [
        { kind: "query", reason },
        { kind: "active_surface", reason },
        { kind: "inspector", reason },
        { kind: "continuity", reason },
        { kind: "evidence", reason },
      ];
    default:
      return [];
  }
}
