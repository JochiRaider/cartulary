import { temporaryUnavailabilityText } from "../../shared/publicError";
// The deck list (Design §13.2, tracker BW-6.4): one dense row per
// deck, in the server's order, with Create, Rename, Copy and Retire for
// editors and Open for everyone. Loading, unavailable, no-permission and
// empty states follow §12.8. The list is read again once announced deck
// changes (REQ-RC-140) pause, keeping what is shown until the new page arrives.

import {
  reportBuilderDeckTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import type {
  DeckCreateRequest,
  DeckListItem,
  DeckResource,
  ReportCompositionClient,
} from "../../services/reportCompositionClient";
import { useBuilder } from "../builderContext";
import { checkDeckTitle } from "../model/deckEdits";
import { CreateDeckDialog, RetireDeckDialog } from "./DeckDialogs";
import { DeckRow, type RenameDraft } from "./DeckRow";
import {
  type Answer,
  ask,
  copyTitle,
  deckOutage,
  type LostRequests,
  listItem,
  sendOnce,
  shownTitle,
  transactionId,
  withPage,
} from "./deckListRequests";
import { deckListCssText } from "./deckListStyles";

export interface DeckListProps {
  /** Opens a deck in the builder. */
  readonly onOpen: (compositionId: string) => void;
}

type Listing =
  | { readonly kind: "loading" }
  | { readonly kind: "unavailable" }
  | { readonly kind: "temporary" }
  | { readonly kind: "denied" }
  | {
      readonly kind: "ready";
      readonly decks: readonly DeckListItem[];
      readonly next: string | null;
      /** Pages read, so a refresh reads as many again. */
      readonly pages: number;
    };

/** A line about the last action; refused access is announced assertively (§12.8). */
type Notice = { readonly text: string; readonly urgent: boolean };

type Retiring = {
  readonly id: string;
  readonly title: string;
  /** The `draft_version` a confirmation retires. */
  readonly version: number;
  readonly busy: boolean;
  readonly changed: boolean;
  readonly problem: string | null;
};

type Shown = {
  readonly decks: readonly DeckListItem[];
  readonly next: string | null;
  readonly pages: number;
};

/** Reads the list from its start, `pages` pages at most. */
async function readDecks(
  client: ReportCompositionClient,
  incidentId: string,
  pages: number,
  signal: AbortSignal,
): Promise<Answer<Shown>> {
  let shown: Omit<Shown, "pages"> = { decks: [], next: null };
  for (let read = 1; ; read += 1) {
    const cursor = shown.next;
    const answer = await ask(
      (requestSignal) => client.list(incidentId, cursor, requestSignal),
      signal,
    );
    if (answer.kind !== "ok") return answer;
    shown = withPage(shown.decks, answer.value);
    if (shown.next === null || read >= pages)
      return { kind: "ok", value: { ...shown, pages: read } };
  }
}

/**
 * Announced changes arrive with every autosave of any open deck; the list
 * reads once after they pause, and says it is refreshing only when a read
 * takes longer than a moment (Design §12.8 `refreshing`).
 */
export const deckChangePause = 1_000;
export const refreshStatusDelay = 1_000;

const createTestId: string = reportBuilderTestId("deck-create");
const listTestId: string = reportBuilderTestId("deck-list");
const openTestId = (deck: DeckListItem | undefined): string | null =>
  deck === undefined
    ? null
    : reportBuilderDeckTestId(deck.composition_id, "open");

export function DeckList({ onOpen }: DeckListProps) {
  const { accessSuspended, client, incidentId, onDeckChange, writable } =
    useBuilder();
  const headingId = useId();
  const [listing, setListing] = useState<Listing>({ kind: "loading" });
  const [refresh, setRefresh] = useState<
    "idle" | "refreshing" | "stale" | "temporary"
  >("idle");
  const [more, setMore] = useState<"idle" | "loading">("idle");
  const [creating, setCreating] = useState(false);
  const [renaming, setRenaming] = useState<RenameDraft | null>(null);
  const [retiring, setRetiring] = useState<Retiring | null>(null);
  const [copying, setCopying] = useState<ReadonlySet<string>>(() => new Set());
  const [notice, setNotice] = useState<Notice | null>(null);

  const root = useRef<HTMLElement>(null);
  const shown = useRef(listing);
  useLayoutEffect(() => {
    shown.current = listing;
  });

  // Focus moves after the render that shows its target: the first of the
  // wanted controls that exists takes it.
  const focusWanted = useRef<readonly string[] | null>(null);
  const [, setFocusTurn] = useState(0);
  const focusLater = useCallback((...testIds: (string | null)[]) => {
    focusWanted.current = testIds.filter((testId) => testId !== null);
    setFocusTurn((turn) => turn + 1);
  }, []);
  useLayoutEffect(() => {
    const wanted = focusWanted.current;
    if (wanted === null || root.current === null) return;
    focusWanted.current = null;
    const controls = [
      root.current,
      ...root.current.querySelectorAll<HTMLElement>("[data-testid]"),
    ];
    for (const testId of wanted) {
      const target = controls.find(
        (control) => control.dataset.testid === testId,
      );
      if (target !== undefined) {
        target.focus();
        return;
      }
    }
  });

  // Requests stop when the list unmounts; a list read also stops when a
  // newer one starts.
  const lifetime = useRef<AbortController | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    lifetime.current = controller;
    return () => controller.abort();
  }, []);
  const lifetimeSignal = () => lifetime.current?.signal ?? AbortSignal.abort();
  const listRun = useRef<AbortController | null>(null);
  const moreRun = useRef<AbortController | null>(null);
  const refreshStatus = useRef<ReturnType<typeof setTimeout> | null>(null);
  const changePause = useRef<ReturnType<typeof setTimeout> | null>(null);
  const lost = useRef<LostRequests>(new Map());

  // Access (Core 03 REQ-03-100): a read refused for access is reported to the
  // shell, and the list reads again once the shell confirms access, or at once
  // when the shell drops the report as obsolete and so never suspends.
  const readAfterAccess = useRef<"initial" | "refresh" | null>(null);
  const [accessReports, setAccessReports] = useState(0);
  const reportDenied = useCallback((mode: "initial" | "refresh") => {
    readAfterAccess.current =
      readAfterAccess.current === "initial" ? "initial" : mode;
    setAccessReports((count) => count + 1);
  }, []);

  /** No permission (§12.8): protected rows are cleared, with no action. */
  const denied = useCallback(() => {
    listRun.current?.abort();
    moreRun.current?.abort();
    setListing({ kind: "denied" });
    setRefresh("idle");
    setMore("idle");
    setCreating(false);
    setRenaming(null);
    setRetiring(null);
    setNotice(null);
    reportDenied("initial");
  }, [reportDenied]);

  const load = useCallback(
    async (mode: "initial" | "refresh") => {
      listRun.current?.abort();
      moreRun.current?.abort();
      const run = new AbortController();
      listRun.current = run;
      const before = shown.current;
      const keep = mode === "refresh" && before.kind === "ready";
      setMore("idle");
      if (refreshStatus.current !== null) clearTimeout(refreshStatus.current);
      refreshStatus.current = null;
      if (keep)
        refreshStatus.current = setTimeout(() => {
          refreshStatus.current = null;
          if (!run.signal.aborted) setRefresh("refreshing");
        }, refreshStatusDelay);
      else {
        setListing({ kind: "loading" });
        setRefresh("idle");
        setCreating(false);
        setRenaming(null);
        setRetiring(null);
        setNotice(null);
      }
      const answer = await readDecks(
        client,
        incidentId,
        keep ? before.pages : 1,
        run.signal,
      );
      if (answer.kind === "stopped") return;
      if (refreshStatus.current !== null) clearTimeout(refreshStatus.current);
      refreshStatus.current = null;
      if (answer.kind === "ok") {
        setListing({ kind: "ready", ...answer.value });
        setRefresh("idle");
      } else if (answer.kind === "denied") denied();
      else if (keep)
        setRefresh(answer.kind === "temporary" ? "temporary" : "stale");
      else
        setListing({
          kind: answer.kind === "temporary" ? "temporary" : "unavailable",
        });
    },
    [client, denied, incidentId],
  );

  useEffect(() => {
    void load("initial");
    return () => {
      listRun.current?.abort();
      moreRun.current?.abort();
      for (const timer of [refreshStatus.current, changePause.current])
        if (timer !== null) clearTimeout(timer);
    };
  }, [load]);
  useEffect(
    () =>
      onDeckChange((change) => {
        if (changePause.current !== null) clearTimeout(changePause.current);
        changePause.current = null;
        // Lost access clears the rows at once rather than showing them as
        // stale; other changes are read once they pause.
        if (change.reasonCode === "authorization_lost") {
          void load("initial");
          return;
        }
        changePause.current = setTimeout(() => {
          changePause.current = null;
          void load("refresh");
        }, deckChangePause);
      }),
    [load, onDeckChange],
  );
  // biome-ignore lint/correctness/useExhaustiveDependencies: each report asks for another pass.
  useEffect(() => {
    const mode = readAfterAccess.current;
    if (accessSuspended || mode === null) return;
    readAfterAccess.current = null;
    void load(mode);
  }, [accessSuspended, accessReports, load]);
  useEffect(() => {
    if (writable) return;
    setCreating(false);
    setRenaming(null);
    setRetiring(null);
  }, [writable]);

  const decks = listing.kind === "ready" ? listing.decks : [];
  // A row being renamed, or a deck awaiting confirmation, that another
  // analyst retired remains readable, with its editor or dialog closed.
  useEffect(() => {
    if (listing.kind !== "ready") return;
    const listed = new Set(
      listing.decks
        .filter((d) => d.retired_at === null)
        .map((deck) => deck.composition_id),
    );
    let vanished = false;
    if (renaming !== null && !renaming.busy && !listed.has(renaming.id)) {
      setRenaming(null);
      vanished = true;
    }
    if (retiring !== null && !retiring.busy && !listed.has(retiring.id)) {
      setRetiring(null);
      vanished = true;
    }
    if (vanished) focusLater(createTestId, listTestId);
  }, [focusLater, listing, renaming, retiring]);

  const changeDecks = (
    change: (decks: readonly DeckListItem[]) => readonly DeckListItem[],
  ) =>
    setListing((current) =>
      current.kind === "ready"
        ? { ...current, decks: change(current.decks) }
        : current,
    );
  const replaceDeck = (deck: DeckListItem) =>
    changeDecks((current) =>
      current.map((each) =>
        each.composition_id === deck.composition_id ? deck : each,
      ),
    );
  const removeDeck = (id: string) =>
    changeDecks((current) =>
      current.filter((each) => each.composition_id !== id),
    );
  /** The Open of the next row, then of the previous one. */
  const neighbours = (id: string) => {
    const index = decks.findIndex((deck) => deck.composition_id === id);
    return [openTestId(decks[index + 1]), openTestId(decks[index - 1])];
  };

  /** A change was refused for access: the shell confirms it, the list reads again. */
  const changeDenied = (opener: string) => {
    reportDenied("refresh");
    setCreating(false);
    setRenaming(null);
    setRetiring(null);
    setNotice({
      text: "You do not have access to change these decks.",
      urgent: true,
    });
    focusLater(opener, listTestId);
  };
  const deckGone = (id: string, focus: readonly (string | null)[]) => {
    removeDeck(id);
    setRenaming((current) => (current?.id === id ? null : current));
    setRetiring((current) => (current?.id === id ? null : current));
    setNotice({ text: "This deck is no longer available.", urgent: false });
    focusLater(...focus, createTestId, listTestId);
  };

  // A retired deck remains readable. A mutation refusal carries no
  // current resource, so recover its title and position from the server.
  const showRetired = (id: string, resource?: DeckResource) => {
    setRenaming((current) => (current?.id === id ? null : current));
    setRetiring((current) => (current?.id === id ? null : current));
    if (resource) {
      const deck = listItem(resource);
      changeDecks((current) => {
        const remaining = current.filter((item) => item.composition_id !== id);
        const at = remaining.findIndex(
          (item) =>
            item.retired_at !== null &&
            (item.updated_at < deck.updated_at ||
              (item.updated_at === deck.updated_at &&
                item.composition_id > id)),
        );
        remaining.splice(at < 0 ? remaining.length : at, 0, deck);
        return remaining;
      });
    }
    if (!resource || (listing.kind === "ready" && listing.next !== null))
      void load("refresh");
    focusLater(reportBuilderDeckTestId(id, "open"), listTestId);
  };

  // Create

  const openCreate = () => {
    setNotice(null);
    setCreating(true);
  };
  const created = (deck: DeckResource) => {
    setCreating(false);
    onOpen(deck.composition_id);
  };

  // Rename

  const startRename = (deck: DeckListItem) => {
    if (renaming?.busy) return;
    setNotice(null);
    setRenaming({
      id: deck.composition_id,
      draft: deck.title,
      busy: false,
      problem: null,
    });
  };
  const cancelRename = () => {
    if (renaming === null) return;
    setRenaming(null);
    focusLater(reportBuilderDeckTestId(renaming.id, "rename"));
  };
  const commitRename = async () => {
    if (renaming === null || renaming.busy) return;
    const deck = decks.find((each) => each.composition_id === renaming.id);
    if (deck === undefined) return;
    const id = deck.composition_id;
    const title = renaming.draft;
    const opener = reportBuilderDeckTestId(id, "rename");
    if (title === deck.title) {
      setRenaming(null);
      focusLater(opener);
      return;
    }
    const refusal = checkDeckTitle(title);
    if (refusal !== null) {
      setRenaming({ ...renaming, problem: refusal.message });
      return;
    }
    const focusIfGone = neighbours(id);
    setRenaming({ ...renaming, busy: true, problem: null });
    const signal = lifetimeSignal();
    // A save that names only the title renames the deck (Table 6-C).
    const save = (base: number) =>
      sendOnce(
        lost.current,
        `rename:${id}`,
        title,
        () => ({
          client_txn_id: transactionId("rename"),
          base_draft_version: base,
          title,
        }),
        (request) =>
          ask(
            (requestSignal) =>
              client.save(incidentId, id, request, requestSignal),
            signal,
          ),
      );
    let answer = await save(deck.draft_version);
    if (answer.kind === "version_conflict") {
      // Someone else saved the deck: rename its current version, once.
      const read = await ask(
        (requestSignal) => client.read(incidentId, id, requestSignal),
        signal,
      );
      if (read.kind === "ok" && read.value.retired_at === null) {
        replaceDeck(listItem(read.value));
        answer = await save(read.value.draft_version);
      } else if (read.kind === "ok") return showRetired(id, read.value);
      else answer = read;
    }
    switch (answer.kind) {
      case "stopped":
        return;
      case "ok":
        replaceDeck(listItem(answer.value));
        setRenaming(null);
        focusLater(opener);
        return;
      case "denied":
        changeDenied(opener);
        return;
      case "retired":
        return showRetired(id);
      case "gone":
        deckGone(id, focusIfGone);
        return;
    }
    const problem =
      answer.kind === "version_conflict"
        ? "This deck is changing. Try again."
        : answer.kind === "temporary"
          ? deckOutage(answer)
          : answer.kind === "unknown"
            ? "The server did not answer. Try again."
            : "The title could not be saved.";
    setRenaming((current) =>
      current?.id === id ? { ...current, busy: false, problem } : current,
    );
  };

  // Copy

  const copyDeck = async (deck: DeckListItem) => {
    const id = deck.composition_id;
    if (copying.has(id)) return;
    const opener = reportBuilderDeckTestId(id, "copy");
    const focusIfGone = neighbours(id);
    setNotice(null);
    setCopying((current) => new Set(current).add(id));
    const signal = lifetimeSignal();
    const slot = `copy:${id}`;
    const settle = () =>
      setCopying((current) => {
        const next = new Set(current);
        next.delete(id);
        return next;
      });
    let request = lost.current.get(slot)?.request as
      | DeckCreateRequest
      | undefined;
    if (request === undefined) {
      const read = await ask(
        (requestSignal) => client.read(incidentId, id, requestSignal),
        signal,
      );
      if (read.kind === "stopped") return;
      if (read.kind === "ok" && read.value.retired_at === null)
        request = {
          client_txn_id: transactionId("create"),
          title: copyTitle(read.value.title),
          document: read.value.document,
        };
      else {
        settle();
        if (read.kind === "denied") changeDenied(opener);
        else if (read.kind === "ok") showRetired(id, read.value);
        else if (read.kind === "gone") deckGone(id, focusIfGone);
        else
          setNotice({
            text:
              read.kind === "temporary"
                ? temporaryUnavailabilityText()
                : "The deck could not be copied.",
            urgent: false,
          });
        return;
      }
    }
    const copy = request;
    const answer = await sendOnce(
      lost.current,
      slot,
      "",
      () => copy,
      () =>
        ask(
          (requestSignal) => client.create(incidentId, copy, requestSignal),
          signal,
        ),
    );
    if (answer.kind === "stopped") return;
    settle();
    if (answer.kind === "ok") {
      const item = listItem(answer.value);
      // The newest change sorts first (REQ-RC-031a).
      changeDecks((current) => [
        item,
        ...current.filter(
          (each) => each.composition_id !== item.composition_id,
        ),
      ]);
      // Focus on the copy says the copy is made (Design §14.2 has no row).
      focusLater(reportBuilderDeckTestId(item.composition_id, "open"));
    } else if (answer.kind === "denied") changeDenied(opener);
    else
      setNotice({
        text:
          answer.kind === "temporary"
            ? deckOutage(answer)
            : answer.kind === "unknown"
              ? "The server did not answer. Copy again to finish the copy."
              : "The deck could not be copied.",
        urgent: false,
      });
  };

  // Retire

  const openRetire = (deck: DeckListItem) => {
    setNotice(null);
    setRetiring({
      id: deck.composition_id,
      title: shownTitle(deck.title),
      version: deck.draft_version,
      busy: false,
      changed: false,
      problem: null,
    });
  };
  const cancelRetire = () => {
    if (retiring === null) return;
    setRetiring(null);
    focusLater(reportBuilderDeckTestId(retiring.id, "retire"));
  };
  const confirmRetire = async () => {
    if (retiring === null || retiring.busy) return;
    const { id, version } = retiring;
    const opener = reportBuilderDeckTestId(id, "retire");
    const after = neighbours(id);
    setRetiring({ ...retiring, busy: true, problem: null });
    const signal = lifetimeSignal();
    const answer = await sendOnce(
      lost.current,
      `retire:${id}`,
      String(version),
      () => ({
        client_txn_id: transactionId("retire"),
        base_draft_version: version,
      }),
      (request) =>
        ask(
          (requestSignal) =>
            client.retire(incidentId, id, request, requestSignal),
          signal,
        ),
    );
    switch (answer.kind) {
      case "stopped":
        return;
      case "ok":
        showRetired(id, answer.value);
        return;
      case "denied":
        changeDenied(opener);
        return;
      case "retired":
        return showRetired(id);
      case "gone":
        deckGone(id, after);
        return;
      case "version_conflict": {
        const read = await ask(
          (requestSignal) => client.read(incidentId, id, requestSignal),
          signal,
        );
        if (read.kind === "stopped") return;
        if (read.kind === "ok" && read.value.retired_at !== null) {
          showRetired(id, read.value);
        } else if (read.kind === "ok") {
          // Show that the deck changed; the analyst confirms again.
          replaceDeck(listItem(read.value));
          setRetiring({
            id,
            title: shownTitle(read.value.title),
            version: read.value.draft_version,
            busy: false,
            changed: true,
            problem: null,
          });
        } else if (read.kind === "denied") changeDenied(opener);
        else if (read.kind === "gone") deckGone(id, after);
        else
          setRetiring((current) =>
            current?.id === id
              ? {
                  ...current,
                  busy: false,
                  problem:
                    read.kind === "temporary"
                      ? temporaryUnavailabilityText()
                      : "The deck could not be read. Try again.",
                }
              : current,
          );
        return;
      }
    }
    const problem =
      answer.kind === "temporary"
        ? deckOutage(answer)
        : answer.kind === "unknown"
          ? "The server did not answer. Try again."
          : "The deck could not be retired.";
    setRetiring((current) =>
      current?.id === id ? { ...current, busy: false, problem } : current,
    );
  };

  // Paging

  const showMore = async () => {
    if (listing.kind !== "ready" || listing.next === null) return;
    if (more === "loading") return;
    const cursor = listing.next;
    const run = new AbortController();
    moreRun.current = run;
    setMore("loading");
    setNotice(null);
    const answer = await ask(
      (requestSignal) => client.list(incidentId, cursor, requestSignal),
      run.signal,
    );
    if (answer.kind === "stopped") return;
    if (answer.kind === "denied") {
      denied();
      return;
    }
    if (answer.kind !== "ok") {
      setMore("idle");
      setNotice({
        text:
          answer.kind === "temporary"
            ? temporaryUnavailabilityText()
            : "More decks could not be loaded.",
        urgent: false,
      });
      return;
    }
    const page = withPage(listing.decks, answer.value);
    setListing((current) =>
      current.kind === "ready"
        ? {
            kind: "ready",
            ...withPage(current.decks, answer.value),
            pages: current.pages + 1,
          }
        : current,
    );
    setMore("idle");
    focusLater(
      openTestId(page.decks[listing.decks.length]),
      openTestId(page.decks.at(-1)),
      listTestId,
    );
  };

  const retry = (mode: "initial" | "refresh") => {
    focusLater(listTestId);
    void load(mode);
  };

  const createButton = (
    <button
      className="rb-button rb-button--primary"
      data-testid={createTestId}
      onClick={openCreate}
      type="button"
    >
      Create deck
    </button>
  );
  const dialogOpen = writable && (creating || retiring !== null);

  return (
    <section
      aria-labelledby={headingId}
      className="rb-deck-list"
      data-testid={listTestId}
      ref={root}
      tabIndex={-1}
    >
      <style>{deckListCssText}</style>
      <div className="rb-deck-list__content" inert={dialogOpen}>
        <div className="rb-deck-list__bar">
          <h2 className="rb-deck-list__heading" id={headingId}>
            Decks
          </h2>
          <p className="rb-deck-list__status rb-muted" role="status">
            {notice !== null && !notice.urgent
              ? notice.text
              : listing.kind === "ready" && refresh === "refreshing"
                ? "Refreshing decks…"
                : ""}
          </p>
          {writable && listing.kind === "ready" && decks.length > 0
            ? createButton
            : null}
        </div>
        {listing.kind === "ready" &&
        (refresh === "stale" || refresh === "temporary") ? (
          <div className="rb-caution rb-deck-list__notice" role="alert">
            <p>
              {refresh === "temporary"
                ? temporaryUnavailabilityText()
                : "Decks could not be refreshed."}{" "}
              The list may be out of date.
            </p>
            <button
              className="rb-button"
              onClick={() => retry("refresh")}
              type="button"
            >
              Retry
            </button>
          </div>
        ) : null}
        {notice?.urgent ? (
          <p className="rb-deck-list__notice rb-muted" role="alert">
            {notice.text}
          </p>
        ) : null}
        {listing.kind === "loading" ? (
          <p className="rb-deck-list__state rb-muted" role="status">
            Loading decks…
          </p>
        ) : listing.kind === "unavailable" || listing.kind === "temporary" ? (
          <div className="rb-error rb-deck-list__state" role="alert">
            <p>
              {listing.kind === "temporary"
                ? temporaryUnavailabilityText()
                : "Decks could not be loaded."}
            </p>
            <button
              className="rb-button"
              onClick={() => retry("initial")}
              type="button"
            >
              Retry
            </button>
          </div>
        ) : listing.kind === "denied" ? (
          <p className="rb-deck-list__state rb-muted" role="alert">
            You do not have access to these decks.
          </p>
        ) : decks.length === 0 && listing.next === null ? (
          writable ? (
            <div
              className="rb-deck-list__empty"
              data-testid={reportBuilderTestId("deck-list-empty")}
            >
              <p role="status">No decks.</p>
              {createButton}
            </div>
          ) : (
            <p
              className="rb-deck-list__empty rb-muted"
              data-testid={reportBuilderTestId("deck-list-empty")}
              role="status"
            >
              No decks.
            </p>
          )
        ) : (
          <>
            <ul aria-label="Decks" className="rb-list">
              {decks.map((deck) => (
                <DeckRow
                  copying={copying.has(deck.composition_id)}
                  deck={deck}
                  key={deck.composition_id}
                  onCopy={() => void copyDeck(deck)}
                  onOpen={() => onOpen(deck.composition_id)}
                  onRename={() => startRename(deck)}
                  onRenameCancel={cancelRename}
                  onRenameCommit={() => void commitRename()}
                  onRenameDraft={(draft) =>
                    setRenaming((current) =>
                      current === null ? current : { ...current, draft },
                    )
                  }
                  onRetire={() => openRetire(deck)}
                  rename={
                    writable && renaming?.id === deck.composition_id
                      ? renaming
                      : null
                  }
                  writable={writable}
                />
              ))}
            </ul>
            {listing.next === null ? null : (
              <div className="rb-deck-list__more">
                <button
                  aria-busy={more === "loading" || undefined}
                  aria-disabled={more === "loading" || undefined}
                  className="rb-button"
                  data-testid={reportBuilderTestId("deck-list-more")}
                  onClick={() => void showMore()}
                  type="button"
                >
                  Show more
                </button>
              </div>
            )}
          </>
        )}
      </div>
      {writable && creating ? (
        <CreateDeckDialog
          onCancel={() => {
            setCreating(false);
            focusLater(createTestId);
          }}
          onCreated={created}
          onDenied={() => changeDenied(createTestId)}
        />
      ) : null}
      {writable && retiring !== null ? (
        <RetireDeckDialog
          busy={retiring.busy}
          changed={retiring.changed}
          onCancel={cancelRetire}
          onConfirm={() => void confirmRetire()}
          problem={retiring.problem}
          title={retiring.title}
        />
      ) : null}
    </section>
  );
}
