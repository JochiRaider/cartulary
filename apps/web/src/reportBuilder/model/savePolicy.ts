import { isUnappliedRefusal } from "../../shared/publicError";
// How the builder reads the answers to its saves and reads (Report
// Composition §§6, 12 and 15), when it tries again, and the save state the
// header shows (Design §13.2 and the §14.2 save-state rows).

import { compositionValidationCode } from "@cartulary/slide-kit";
import type {
  DeckFailure,
  DeckReadResult,
  DeckResource,
  DeckSaveResult,
} from "../../services/reportCompositionClient";

export const saveDelay = 2_000;
const longestRetryDelay = 30_000;

/** Waits 1, 2, 4, 8 and 16 seconds, then 30 seconds between attempts. */
export const retryDelay = (attempt: number) =>
  Math.min(longestRetryDelay, 1_000 * 2 ** Math.max(0, attempt - 1));

/** Why saving stopped until the analyst acts. */
export type SaveProblem = {
  readonly kind:
    | "retired"
    | "missing"
    | "read_only"
    | "limit"
    | "invalid"
    | "refused";
  readonly message: string;
};

/** An observed request, as `observeAsyncOperation` settles it. */
export type Observed<T> =
  | { readonly kind: "completed"; readonly value: T }
  | { readonly kind: "timeout" | "transport" | "cancelled" };

export type DeckAnswer =
  | { readonly kind: "resource"; readonly resource: DeckResource }
  /** `composition_draft_version_conflict`: read the deck and merge. */
  | { readonly kind: "version_conflict" }
  /** The answer was lost, or says nothing was stored: send the same request again. */
  | { readonly kind: "lost" }
  | { readonly kind: "temporary" }
  /** `composition_resource_retired`. */
  | { readonly kind: "retired" }
  /** Authentication or authorization refused it: access must be confirmed first. */
  | { readonly kind: "access" }
  | { readonly kind: "refused"; readonly problem: SaveProblem }
  | { readonly kind: "cancelled" };

type DeckError = DeckFailure<
  "updateReportCompositionDraft" | "getReportComposition"
>;

const missing: SaveProblem = {
  kind: "missing",
  message: "This deck is no longer available.",
};

function refusal(error: DeckError): SaveProblem {
  if (compositionValidationCode(error.details) === "composition_limit_exceeded")
    return {
      kind: "limit",
      message: "The deck exceeds a limit and cannot be saved.",
    };
  if (error.status === 413)
    return { kind: "limit", message: "The deck is too large to save." };
  if (error.status === 400)
    return { kind: "invalid", message: "The server refused this deck." };
  return {
    kind: "refused",
    message: "The server refused this save. Your changes are kept in this tab.",
  };
}

/** Classifies the answer to a save (PATCH) or a read (GET) of the deck. */
export function deckAnswer(
  observed: Observed<DeckSaveResult | DeckReadResult>,
): DeckAnswer {
  if (observed.kind === "cancelled") return { kind: "cancelled" };
  if (observed.kind !== "completed") return { kind: "lost" };
  const answer = observed.value;
  if (answer.ok) return { kind: "resource", resource: answer.payload };
  const error: DeckError = answer.payload.error;
  if (isUnappliedRefusal(answer.status, error)) return { kind: "temporary" };
  if (error.status >= 500) return { kind: "lost" };
  if (error.status === 401 || error.status === 403) return { kind: "access" };
  if (error.code === "incident_not_found") return { kind: "access" };
  if (error.status === 404) return { kind: "refused", problem: missing };
  if (error.code === "credential_bootstrap_rejected") return { kind: "access" };
  if (error.code === "conflict")
    switch (compositionValidationCode(error.details)) {
      case "composition_draft_version_conflict":
        return { kind: "version_conflict" };
      case "composition_resource_retired":
        return { kind: "retired" };
      // Nothing persisted (REQ-RC-042); the same request may go again.
      case "composition_digest_mismatch":
        return { kind: "lost" };
    }
  return { kind: "refused", problem: refusal(error) };
}

export type SaveState =
  | { readonly label: "Saved" }
  | { readonly label: "Syncing" }
  | { readonly label: "Conflict"; readonly unresolved: number };

/**
 * `Conflict` while slides or the title await the analyst's pick, or while saving stopped
 * with work unsaved; `Syncing` while work waits, is in flight or is paused
 * (Core 03 REQ-03-301); `Saved` otherwise.
 */
export function saveState(input: {
  readonly unresolved: number;
  readonly unsaved: boolean;
  readonly stopped: boolean;
}): SaveState {
  if (input.unresolved > 0)
    return { label: "Conflict", unresolved: input.unresolved };
  if (input.unsaved && input.stopped)
    return { label: "Conflict", unresolved: 0 };
  if (input.unsaved) return { label: "Syncing" };
  return { label: "Saved" };
}
