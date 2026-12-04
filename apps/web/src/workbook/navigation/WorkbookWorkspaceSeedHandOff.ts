import { type SheetRef, sheetRefKey } from "../../shared/sheetRef";

type ExtensionSheet = Extract<SheetRef, { kind: "extension_workspace" }>;

/**
 * The field-value seed a record-context entry hands an extension workspace:
 * exactly its entry target and value (Core 01 REQ-01-711). The workspace
 * receives no record identifier, entry key, source surface, field key or
 * label.
 */
export type WorkbookWorkspaceSeed = {
  readonly entry_target: string;
  readonly value: string;
};

/** The workspace's side of the hand-off, bound to one incident and workspace. */
export type WorkbookWorkspaceSeedPort = {
  /**
   * The pending seed without consuming it, as a snapshot whose identity
   * changes only when the offer does.
   */
  readonly pending: () => WorkbookWorkspaceSeed | null;
  /** Returns the pending seed once, then null. */
  readonly take: () => WorkbookWorkspaceSeed | null;
  /** Reports that the pending seed changed: offered, taken or discarded. */
  readonly subscribe: (listener: () => void) => () => void;
};

type Offer = {
  readonly token: number;
  readonly incidentId: string;
  readonly workspace: string;
  readonly seed: WorkbookWorkspaceSeed;
};

/**
 * One in-memory slot that carries a field-value seed from the record-context
 * entry that captured it to the extension workspace that entry opens (Core 03
 * REQ-03-321). It is not navigation intent, so no URL, history, storage,
 * preference or Return-origin writer can serialize it. An offer is bound to
 * its incident and workspace, is replaced by a later offer, and is consumed
 * once; the workbench discards it when the navigation that carries it fails
 * or other navigation starts.
 */
export class WorkbookWorkspaceSeedHandOff {
  private offer: Offer | null = null;
  private nextToken = 0;
  private listeners = new Set<() => void>();
  private ports = new Map<string, WorkbookWorkspaceSeedPort>();

  /** Holds a seed for one workspace of one incident; returns its token. */
  offerSeed(
    incidentId: string,
    sheetRef: ExtensionSheet,
    seed: WorkbookWorkspaceSeed,
  ): number {
    this.nextToken += 1;
    this.offer = {
      token: this.nextToken,
      incidentId,
      workspace: sheetRefKey(sheetRef),
      seed: { entry_target: seed.entry_target, value: seed.value },
    };
    this.notify();
    return this.nextToken;
  }

  /** Drops the pending seed, or only the offer with the given token. */
  discard(token?: number) {
    if (this.offer === null) return;
    if (token !== undefined && this.offer.token !== token) return;
    this.offer = null;
    this.notify();
  }

  private notify() {
    for (const listener of [...this.listeners]) listener();
  }

  /**
   * Binds the slot to one incident and workspace for that workspace's
   * owner. The same binding returns the same port.
   */
  port(
    incidentId: string,
    sheetRef: ExtensionSheet,
  ): WorkbookWorkspaceSeedPort {
    const workspace = sheetRefKey(sheetRef);
    const key = JSON.stringify([incidentId, workspace]);
    const existing = this.ports.get(key);
    if (existing) return existing;
    const bound = () => {
      const offer = this.offer;
      return offer &&
        offer.incidentId === incidentId &&
        offer.workspace === workspace
        ? offer
        : null;
    };
    const port: WorkbookWorkspaceSeedPort = {
      pending: () => bound()?.seed ?? null,
      take: () => {
        const offer = bound();
        if (offer === null) return null;
        this.offer = null;
        this.notify();
        return offer.seed;
      },
      subscribe: (listener) => {
        this.listeners.add(listener);
        return () => this.listeners.delete(listener);
      },
    };
    this.ports.set(key, port);
    return port;
  }
}
