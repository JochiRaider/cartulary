// The server's side of one deck for the deck model's tests.

import type { DeckDocument } from "@cartulary/slide-kit";
import { vi } from "vitest";
import type {
  DeckReadResult,
  DeckResource,
  DeckSaveRequest,
  DeckSaveResult,
} from "../../services/reportCompositionClient";
import { operationRejection } from "../../testing/fetchMockTestSupport";
import { expectServerAccepts, resource } from "./deckModelTestSupport";

type Fault =
  | "lose_after_commit"
  | "lose_before_commit"
  | "error_500"
  | "deny"
  | "hang";

/** The deck routes with Table 6-A2 save semantics and injectable faults. */
export class FakeDeckServer {
  version = 1;
  title = "Deck";
  document: DeckDocument;
  retiredAt: string | null = null;
  readonly faults: Fault[] = [];
  readonly saves: DeckSaveRequest[] = [];
  private readonly committed = new Map<string, DeckResource>();
  private held: Promise<void> | null = null;
  constructor(document: DeckDocument) {
    this.document = document;
  }
  resource(): DeckResource {
    return resource(this.document, this.version, {
      title: this.title,
      retired_at: this.retiredAt,
    });
  }
  /** Another analyst's save. */
  saveElsewhere(change: (document: DeckDocument) => DeckDocument) {
    this.document = change(this.document);
    this.version += 1;
  }
  /** Holds the next save on its way until the returned function is called. */
  holdNextSave() {
    let release = () => {};
    this.held = new Promise((resolve) => {
      release = resolve;
    });
    return release;
  }
  read = vi.fn(
    async (): Promise<DeckReadResult> => ({
      ok: true,
      status: 200,
      payload: this.resource(),
    }),
  );
  save = vi.fn(
    async (
      _incident: string,
      _composition: string,
      request: DeckSaveRequest,
      _signal: AbortSignal,
    ): Promise<DeckSaveResult> => {
      this.saves.push(structuredClone(request));
      const held = this.held;
      this.held = null;
      if (held !== null) await held;
      const fault = this.faults.shift();
      if (fault === "hang") return new Promise<DeckSaveResult>(() => {});
      if (fault === "lose_before_commit") throw new TypeError("network");
      if (fault === "error_500")
        return operationRejection({ code: "internal_error", status: 500 });
      if (fault === "deny")
        return operationRejection({
          code: "authorization_denied",
          status: 403,
        });
      const result = this.commit(request);
      if (fault === "lose_after_commit") throw new TypeError("network");
      return result;
    },
  );
  private commit(request: DeckSaveRequest): DeckSaveResult {
    const replay = this.committed.get(request.client_txn_id);
    if (replay) return { ok: true, status: 200, payload: replay };
    if (this.retiredAt !== null)
      return operationRejection(
        { code: "conflict", status: 409 },
        { code: "composition_resource_retired" },
      );
    if (request.base_draft_version !== this.version)
      return operationRejection(
        { code: "conflict", status: 409 },
        {
          code: "composition_draft_version_conflict",
          current_draft_version: this.version,
        },
      );
    if (request.title !== undefined) this.title = request.title;
    if (request.document !== undefined) {
      expectServerAccepts(request.document);
      this.document = request.document;
    }
    this.version += 1;
    const stored = this.resource();
    this.committed.set(request.client_txn_id, stored);
    return { ok: true, status: 200, payload: stored };
  }
}
