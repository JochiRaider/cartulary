import { describe, expect, it } from "vitest";
import type { DeckSaveResult } from "../../services/reportCompositionClient";
import {
  operationContractFailure,
  operationRejection,
} from "../../testing/fetchMockTestSupport";
import { deck, resource } from "./deckModelTestSupport";
import { deckAnswer, retryDelay, saveState } from "./savePolicy";

const completed = (value: DeckSaveResult) =>
  deckAnswer({ kind: "completed", value });
const rejected = (
  identity: Parameters<
    typeof operationRejection<"updateReportCompositionDraft">
  >[0],
  details: Record<string, unknown> = {},
) =>
  completed(
    operationRejection<"updateReportCompositionDraft">(identity, details),
  );

describe("save answers", () => {
  it("takes a stored resource as saved", () => {
    const stored = resource(deck(), 2);
    expect(completed({ ok: true, status: 200, payload: stored })).toEqual({
      kind: "resource",
      resource: stored,
    });
  });

  it("reads composition_draft_version_conflict as a merge", () => {
    expect(
      rejected(
        { code: "conflict", status: 409 },
        {
          code: "composition_draft_version_conflict",
          current_draft_version: 5,
        },
      ),
    ).toEqual({ kind: "version_conflict" });
  });

  it("treats a lost answer as unknown and sends the same request again", () => {
    for (const kind of ["timeout", "transport"] as const)
      expect(deckAnswer({ kind })).toEqual({ kind: "lost" });
    expect(rejected({ code: "internal_error", status: 500 })).toEqual({
      kind: "lost",
    });
    expect(rejected({ code: "service_unavailable", status: 503 })).toEqual({
      kind: "temporary",
    });
    expect(
      completed(operationContractFailure("updateReportCompositionDraft")),
    ).toEqual({ kind: "lost" });
  });

  it("sends again after a digest mismatch, which stores nothing", () => {
    expect(
      rejected(
        { code: "conflict", status: 409 },
        { code: "composition_digest_mismatch" },
      ),
    ).toEqual({ kind: "lost" });
  });

  it("reads composition_resource_retired as the end of saving", () => {
    expect(
      rejected(
        { code: "conflict", status: 409 },
        { code: "composition_resource_retired" },
      ),
    ).toEqual({ kind: "retired" });
  });

  it("asks for access to be confirmed on an authentication or authorization refusal", () => {
    for (const identity of [
      { code: "session_required", status: 401 },
      { code: "incident_not_found", status: 404 },
      { code: "authorization_denied", status: 403 },
      { code: "csrf_verification_failed", status: 403 },
      { code: "credential_bootstrap_rejected", status: 409 },
    ] as const)
      expect(rejected(identity)).toEqual({ kind: "access" });
  });

  it("stops on a refusal that needs the analyst", () => {
    expect(rejected({ code: "not_found", status: 404 })).toMatchObject({
      kind: "refused",
      problem: { kind: "missing" },
    });
    expect(
      rejected(
        { code: "invalid_request", status: 400 },
        { code: "composition_limit_exceeded", field: "slides", limit: 120 },
      ),
    ).toMatchObject({ kind: "refused", problem: { kind: "limit" } });
    expect(
      rejected({ code: "request_body_too_large", status: 413 }),
    ).toMatchObject({
      kind: "refused",
      problem: { kind: "limit" },
    });
    expect(
      rejected({ code: "client_txn_conflict", status: 409 }),
    ).toMatchObject({
      kind: "refused",
      problem: { kind: "refused" },
    });
  });

  it("waits longer between attempts up to 30 seconds", () => {
    expect([1, 2, 3, 4, 5, 6, 7, 20].map(retryDelay)).toEqual([
      1_000, 2_000, 4_000, 8_000, 16_000, 30_000, 30_000, 30_000,
    ]);
  });
});

describe("save state", () => {
  it("shows Syncing while work waits, is in flight or is paused", () => {
    expect(saveState({ unresolved: 0, unsaved: true, stopped: false })).toEqual(
      { label: "Syncing" },
    );
  });

  it("shows Conflict with the number of unresolved slides", () => {
    expect(
      saveState({ unresolved: 2, unsaved: false, stopped: false }),
    ).toEqual({ label: "Conflict", unresolved: 2 });
  });

  it("shows Conflict while saving stopped with work unsaved", () => {
    expect(saveState({ unresolved: 0, unsaved: true, stopped: true })).toEqual({
      label: "Conflict",
      unresolved: 0,
    });
  });

  it("shows Saved otherwise", () => {
    expect(saveState({ unresolved: 0, unsaved: false, stopped: true })).toEqual(
      { label: "Saved" },
    );
  });
});
