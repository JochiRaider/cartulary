// The incident's open decks: every deck a view shows, and every deck whose
// view closed before its last edits were saved (REQ-RC-141). A view borrows a
// deck's controller; saving belongs to the incident's retained authority, so
// it goes on when the analyst returns to the deck list, opens another view or
// leaves the incident (Core 03 REQ-03-100). A deck shown again before that
// ends gets the same controller, so two never save one deck.

import type { ObservationClock } from "../../services/asyncObservation";
import { createReportCompositionClient } from "../../services/reportCompositionClient";
import type {
  RetainedIncidentAuthority,
  WorkbookIncidentRole,
} from "../../shared/workbookShellContracts";
import { browserSessionStorage, registerOpenDecks } from "../recoveryStorage";
import { DeckController, type DeckControllerOptions } from "./DeckController";

const editingRoles: ReadonlySet<WorkbookIncidentRole> = new Set([
  "editor",
  "reviewer",
  "admin",
]);

/** Whether an incident role may edit decks. */
export const roleEditsDecks = (role: WorkbookIncidentRole | null) =>
  role !== null && editingRoles.has(role);

export type OpenDecksOptions = {
  readonly authority: RetainedIncidentAuthority;
  readonly clock?: ObservationClock;
} & Pick<
  DeckControllerOptions,
  "accountId" | "client" | "incidentId" | "storage"
>;

export class OpenDecks {
  private readonly decks = new Map<string, DeckController>();
  private stopFollowing: (() => void) | null = null;

  constructor(private readonly options: OpenDecksOptions) {}

  /** Shows a deck: the controller still saving it, or a new one. */
  enter(compositionId: string): DeckController {
    const held = this.decks.get(compositionId);
    if (held !== undefined) {
      held.rejoin();
      return held;
    }
    const { authority, clock, ...deck } = this.options;
    const controller = new DeckController({
      ...deck,
      ...(clock === undefined ? {} : { clock }),
      compositionId,
      writable: roleEditsDecks(authority.getSnapshot().role),
      onAccessUncertain: () => this.followAccess(compositionId),
    });
    this.decks.set(compositionId, controller);
    this.stopFollowing ??= this.startFollowing();
    controller.open();
    // Access may already be in doubt.
    this.followAccess(compositionId);
    return controller;
  }

  /** The deck's view closed: it saves what waits, then is let go. */
  leave(compositionId: string) {
    this.decks.get(compositionId)?.leave(() => this.release(compositionId));
  }

  /**
   * Applies the incident's authority to a deck as it stands now. `resume` acts
   * only on a suspended deck and `setWritable` only on a shown one, so each
   * pass applies whichever the deck needs.
   */
  followAccess(compositionId: string) {
    const controller = this.decks.get(compositionId);
    if (controller === undefined) return;
    const { phase, role } = this.options.authority.getSnapshot();
    if (phase !== "current") {
      controller.suspend();
      return;
    }
    const writable = roleEditsDecks(role);
    controller.resume(writable);
    controller.setWritable(writable);
  }

  private startFollowing() {
    const { authority } = this.options;
    const releaseAll = () => {
      for (const compositionId of [...this.decks.keys()])
        this.release(compositionId);
    };
    const stops = [
      authority.subscribe(() => {
        if (authority.getSnapshot().phase === "retired") releaseAll();
        else
          for (const compositionId of [...this.decks.keys()])
            this.followAccess(compositionId);
      }),
      registerOpenDecks({
        drop: releaseAll,
        onlyInPage: () =>
          [...this.decks.values()].some(
            (controller) => controller.getSnapshot().keptOnlyInPage,
          ),
      }),
    ];
    return () => {
      for (const stop of stops) stop();
    };
  }

  private release(compositionId: string) {
    this.decks.get(compositionId)?.dispose();
    this.decks.delete(compositionId);
    if (this.decks.size > 0) return;
    this.stopFollowing?.();
    this.stopFollowing = null;
  }
}

const retained = new WeakMap<RetainedIncidentAuthority, OpenDecks>();

/** The one set of open decks an incident's retained authority has. */
export function openDecksOf(input: {
  readonly authority: RetainedIncidentAuthority;
  readonly apiBase: string | undefined;
  readonly accountId: string;
  readonly incidentId: string;
}): OpenDecks {
  const held = retained.get(input.authority);
  if (held !== undefined) return held;
  const { authority, apiBase, accountId, incidentId } = input;
  const created = new OpenDecks({
    authority,
    accountId,
    incidentId,
    client: createReportCompositionClient(apiBase, authority.begin),
    storage: browserSessionStorage(),
  });
  retained.set(authority, created);
  return created;
}
