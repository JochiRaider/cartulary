import {
  isUnappliedRefusal,
  notAppliedText,
  stillUnconfirmedText,
  temporaryUnavailabilityText,
} from "../../shared/publicError";
// The deck list's requests (Report Composition §6) and the text it shows for
// a deck. Every request runs under the transport's 30 s deadline. An answer
// that never came, or a server failure, leaves the outcome unknown; a retry of
// the same intent sends the same request with the same `client_txn_id`
// (Core 01 idempotency), so trying again cannot make a second deck.

import { compositionValidationCode } from "@cartulary/slide-kit";
import { boundedRead } from "../../services/asyncObservation";
import { createClientTransactionId } from "../../services/clientTransactionId";
import type {
  DeckListItem,
  DeckPage,
  DeckResource,
} from "../../services/reportCompositionClient";
import { emptyDeck, type IdSource } from "../model/deckEdits";
import { type StarterName, starterDeck, starterSlide } from "../model/starters";

/** What a deck request came to, as the list acts on it. */
export type Answer<T> =
  | { readonly kind: "ok"; readonly value: T }
  /** 401, 403 or a lost incident: the shell confirms access. */
  | { readonly kind: "denied" }
  /** `composition_draft_version_conflict`. */
  | { readonly kind: "version_conflict" }
  /** The deck is not found (REQ-RC-033), or retired (`composition_resource_retired`). */
  | { readonly kind: "gone" }
  /** Any other refusal: nothing changed. */
  | { readonly kind: "refused" }
  /** No answer, or a server failure: the change may have been made. */
  | { readonly kind: "unknown" }
  | { readonly kind: "temporary"; readonly write?: "first" | "recovery" }
  /** The list stopped the request itself. */
  | { readonly kind: "stopped" };

type Failure = {
  readonly code: string;
  readonly details?: Readonly<Record<string, unknown>>;
};
type Result<T> =
  | { readonly ok: true; readonly payload: T }
  | {
      readonly ok: false;
      readonly status: number;
      readonly payload: { readonly error: Failure };
    };

export async function ask<T>(
  run: (signal: AbortSignal) => Promise<Result<T>>,
  signal: AbortSignal,
): Promise<Answer<T>> {
  let result: Result<T>;
  try {
    result = await boundedRead(run, signal);
  } catch {
    return signal.aborted ? { kind: "stopped" } : { kind: "unknown" };
  }
  if (result.ok) return { kind: "ok", value: result.payload };
  const error = result.payload.error;
  // Reads declare no 403: lost incident access is 404 `incident_not_found`.
  if (
    result.status === 401 ||
    result.status === 403 ||
    error.code === "credential_bootstrap_rejected" ||
    error.code === "incident_not_found"
  )
    return { kind: "denied" };
  if (isUnappliedRefusal(result.status, error)) return { kind: "temporary" };
  if (result.status >= 500) return { kind: "unknown" };
  if (error.code === "not_found") return { kind: "gone" };
  const validation = compositionValidationCode(error.details);
  if (validation === "composition_draft_version_conflict")
    return { kind: "version_conflict" };
  if (validation === "composition_resource_retired") return { kind: "gone" };
  return { kind: "refused" };
}

/** Requests whose answer was lost, by slot, with the intent they carried. */
export type LostRequests = Map<
  string,
  { readonly intent: string; readonly request: unknown }
>;

/**
 * Sends `make()`'s request, or the kept request of the same slot and intent
 * whose answer was lost, and keeps it again while the outcome stays unknown.
 */
export async function sendOnce<R, T>(
  lost: LostRequests,
  slot: string,
  intent: string,
  make: () => R,
  send: (request: R) => Promise<Answer<T>>,
): Promise<Answer<T>> {
  const kept = lost.get(slot);
  const request =
    kept !== undefined && kept.intent === intent ? (kept.request as R) : make();
  const answer = await send(request);
  const replay = kept?.intent === intent;
  if (answer.kind === "temporary") {
    return { kind: "temporary", write: replay ? "recovery" : "first" };
  }
  if (answer.kind === "denied" && replay) return answer;
  if (answer.kind === "unknown") lost.set(slot, { intent, request });
  else if (answer.kind !== "stopped") lost.delete(slot);
  return answer;
}

export const transactionId = (action: "create" | "rename" | "retire") =>
  createClientTransactionId(`report-builder-${action}`);

/** The three starting points of Create (Design §13.2), in their order. */
export const startingPoints = [
  "empty",
  "starter_deck",
  "starter_slide",
] as const;
export type StartingPoint = (typeof startingPoints)[number];

/** The first document of a new deck; a starter is ordinary content. */
export function startingDocument(
  start: StartingPoint,
  starter: StarterName,
  ids: IdSource,
) {
  if (start === "starter_deck") return starterDeck(starter, ids);
  if (start === "starter_slide")
    return { ...emptyDeck(), slides: [starterSlide(starter, ids)] };
  return emptyDeck();
}

/** A deck title holds 0 to 200 scalar values (REQ-RC-022a). */
const titleLimit = 200;

const untitled = "Untitled deck";

/** The title as the list shows it; an empty title shows as untitled. */
export const shownTitle = (title: string) =>
  title.trim() === "" ? untitled : title;

export const copyTitle = (title: string) =>
  [...`Copy of ${shownTitle(title)}`].slice(0, titleLimit).join("");

export function lastChange(updatedAt: string): string {
  const time = new Date(updatedAt);
  return Number.isNaN(time.getTime())
    ? updatedAt
    : time.toLocaleString(undefined, {
        dateStyle: "medium",
        timeStyle: "short",
      });
}

/** A deck resource as a list item: the same members without the document. */
export function listItem(deck: DeckResource): DeckListItem {
  return {
    composition_id: deck.composition_id,
    incident_id: deck.incident_id,
    title: deck.title,
    draft_version: deck.draft_version,
    document_sha256: deck.document_sha256,
    created_at: deck.created_at,
    updated_at: deck.updated_at,
    updated_by_user_id: deck.updated_by_user_id,
    retired_at: deck.retired_at,
  };
}

/**
 * Adds a page's active decks to those shown, once each. The list holds
 * active decks before retired ones (REQ-RC-031a), so after a retired deck no
 * later page holds an active one and there is nothing more to show.
 */
export function withPage(
  shown: readonly DeckListItem[],
  page: DeckPage<DeckListItem>,
): { readonly decks: readonly DeckListItem[]; readonly next: string | null } {
  const ids = new Set(shown.map((deck) => deck.composition_id));
  const added = page.items.filter(
    (deck) => deck.retired_at === null && !ids.has(deck.composition_id),
  );
  const ended = page.items.some((deck) => deck.retired_at !== null);
  return { decks: [...shown, ...added], next: ended ? null : page.nextCursor };
}

export function deckOutage(
  answer: Extract<Answer<unknown>, { kind: "temporary" }>,
) {
  return answer.write === "first"
    ? notAppliedText()
    : answer.write === "recovery"
      ? stillUnconfirmedText()
      : temporaryUnavailabilityText();
}
