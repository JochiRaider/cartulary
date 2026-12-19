// The export panel (Design §13.2 Export PDF): a compact nonmodal panel in the
// drawer. Editors choose one page per slide or per step, start the export of
// the saved deck and follow it in slides drawn with Cancel; it ends with Open
// and Download, or names the failing slide and the owner's reason. Everyone
// with the deck sees its past exports, newest first, to open or download.

import {
  reportBuilderExportTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useLayoutEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import { createClientTransactionId } from "../../services/clientTransactionId";
import { authorityDenied } from "../../services/protectedRequest";
import type {
  DeckExport,
  DeckExportPages,
} from "../../services/reportCompositionClient";
import { TabFileURLs } from "../../services/storedFileContent";
import {
  isTemporaryUnavailability,
  isUnappliedRefusal,
  notAppliedText,
  stillUnconfirmedText,
  temporaryUnavailabilityText,
} from "../../shared/publicError";
import { useBuilder } from "../builderContext";
import { ExportRecoveryContext } from "../exportRecovery";
import type { DeckView } from "../model/DeckController";
import type { SaveState } from "../model/savePolicy";
import { DrawerStyles } from "./drawerStyles";
import { type ExportRun, ExportRuns } from "./exportRuns";

export interface ExportPanelProps {
  readonly deck: DeckView;
  readonly saveState: SaveState;
  /** Grows when the deck's exports change; the past exports read again. */
  readonly exportsRevision: number;
  /** Whether this draft can start a new export. */
  readonly writable: boolean;
}

const ExportRunsContext = createContext<ExportRuns | null>(null);

/**
 * Keeps the workspace's export runs, so an export goes on and announces its
 * end while the drawer shows something else. Renders inside the builder.
 */
export function ExportRunsProvider({
  children,
}: {
  readonly children: ReactNode;
}) {
  const recovery = useContext(ExportRecoveryContext);
  const { client, incidentId, accountId, announce, accessSuspended, writable } =
    useBuilder();
  const [runs, setRuns] = useState<ExportRuns | null>(null);
  useLayoutEffect(() => {
    const created = new ExportRuns({
      client,
      accountId,
      admissions: recovery?.requests(accountId, incidentId) ?? new Map(),
      incidentId,
      announce,
    });
    setRuns(created);
    return () => created.dispose();
  }, [announce, client, incidentId, accountId, recovery]);
  useLayoutEffect(() => {
    runs?.setAccess(accessSuspended, writable);
  }, [runs, accessSuspended, writable]);
  return (
    <ExportRunsContext.Provider value={runs}>
      {children}
    </ExportRunsContext.Provider>
  );
}

const pageLabels: Readonly<Record<DeckExportPages, string>> = {
  slides: "One page per slide",
  steps: "One page per step",
};

const noRuns = () => () => {};

function exportTime(value: string) {
  const time = new Date(value);
  return Number.isNaN(time.getTime())
    ? value
    : time.toLocaleString(undefined, {
        dateStyle: "medium",
        timeStyle: "short",
      });
}

function denied(answer: {
  status: number;
  payload: { error: { code: string } };
}) {
  return authorityDenied(answer.status, answer.payload.error?.code);
}

type History =
  | { readonly kind: "loading" }
  | { readonly kind: "failed" }
  | { readonly kind: "temporary" }
  | { readonly kind: "refused" }
  | {
      readonly kind: "listed";
      readonly items: readonly DeckExport[];
      readonly nextCursor: string | null;
      readonly more: "idle" | "loading" | "failed" | "temporary";
    };

export function ExportPanel({
  deck,
  saveState,
  exportsRevision,
  writable,
}: ExportPanelProps) {
  const {
    client,
    incidentId,
    accessSuspended,
    writable: incidentWritable,
  } = useBuilder();
  // Retirement locks the draft. Managing retained exports is a separate
  // incident permission that must follow live role and access changes.
  const canDelete = incidentWritable && !accessSuspended;
  const runs = useContext(ExportRunsContext);
  const compositionId = deck.compositionId;
  const run = useSyncExternalStore(
    runs?.subscribe ?? noRuns,
    () => runs?.get(compositionId) ?? null,
  );
  const [pages, setPages] = useState<DeckExportPages>("slides");
  const [history, setHistory] = useState<History>({ kind: "loading" });
  const moreRead = useRef<AbortController | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [openProblem, setOpenProblem] = useState<string | null>(null);
  const [confirming, setConfirming] = useState<string | null>(null);
  useLayoutEffect(() => {
    if (!canDelete) setConfirming(null);
  }, [canDelete]);
  const tabFiles = useRef<TabFileURLs | null>(null);
  const openReads = useRef(new Map<AbortController, string>());
  const listRead = useRef<AbortController | null>(null);
  const retired = useRef(new Set<string>());
  const deletion = useRef<AbortController | null>(null);
  const lostDeletes = useRef(new Map<string, string>());
  const [deleting, setDeleting] = useState<string | null>(null);
  const [verified, setVerified] = useState<string | null>(null);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const readyExport =
    run?.phase === "ready" || run?.phase === "unavailable"
      ? run.exportId
      : null;

  const retire = useCallback(
    (id: string) => {
      retired.current.add(id);
      lostDeletes.current.delete(id);
      for (const [read, owner] of openReads.current)
        if (owner === id) read.abort();
      tabFiles.current?.retire(id);
      runs?.unavailable(compositionId, id);
      setConfirming((current) => (current === id ? null : current));
    },
    [compositionId, runs],
  );

  // Only a complete list or a specific export-not-found establishes absence.
  // The request belongs to this view, revision and result. An older list
  // must never restore a link after a confirmed deletion.
  // biome-ignore lint/correctness/useExhaustiveDependencies: revisions and Retry request fresh history.
  useLayoutEffect(() => {
    if (!runs || accessSuspended || deleting) return;
    const controller = new AbortController();
    listRead.current = controller;
    const { signal } = controller;
    setVerified(null);
    async function reconcile() {
      const answer = await client.listExports(
        incidentId,
        compositionId,
        null,
        signal,
      );
      if (signal.aborted) return;
      if (!answer.ok) {
        setHistory({
          kind: denied(answer)
            ? "refused"
            : isUnappliedRefusal(answer.status, answer.payload.error)
              ? "temporary"
              : "failed",
        });
        return;
      }
      const { items, nextCursor } = answer.payload;
      if (items.some((item) => item.composition_id !== compositionId))
        throw new Error("Unexpected export history");
      const available = new Set(items.map((item) => item.export_id));
      if (nextCursor === null) {
        const tracked = new Set([
          ...openReads.current.values(),
          ...lostDeletes.current.keys(),
        ]);
        if (readyExport) tracked.add(readyExport);
        for (const id of tracked) if (!available.has(id)) retire(id);
      }
      if (readyExport && !retired.current.has(readyExport)) {
        if (!available.has(readyExport)) {
          const result = await client.readExport(
            incidentId,
            compositionId,
            readyExport,
            signal,
          );
          if (signal.aborted) return;
          if (!result.ok) {
            if (
              result.status === 404 &&
              result.payload.error.code === "not_found" &&
              result.payload.error.details?.code ===
                "composition_export_not_found"
            )
              retire(readyExport);
            else {
              setHistory({
                kind: denied(result)
                  ? "refused"
                  : isUnappliedRefusal(result.status, result.payload.error)
                    ? "temporary"
                    : "failed",
              });
              return;
            }
          } else if (
            result.payload.composition_id !== compositionId ||
            result.payload.export_id !== readyExport
          )
            throw new Error("Unexpected export identity");
        }
        if (!retired.current.has(readyExport)) setVerified(readyExport);
      }
      setHistory({
        kind: "listed",
        items: items.filter((item) => !retired.current.has(item.export_id)),
        nextCursor,
        more: "idle",
      });
    }
    void reconcile().catch(() => {
      if (!signal.aborted) setHistory({ kind: "failed" });
    });
    return () => {
      controller.abort();
      moreRead.current?.abort();
    };
  }, [
    client,
    incidentId,
    compositionId,
    exportsRevision,
    readyExport,
    attempt,
    accessSuspended,
    retire,
    deleting,
    runs,
  ]);

  // A file shown in a tab is revoked once the tab has had time to load it;
  // Closing or suspending the panel stops every read and revokes what is left.
  useLayoutEffect(() => {
    if (accessSuspended) return;
    setDeleting(null);
    const files = new TabFileURLs();
    const reads = openReads.current;
    tabFiles.current = files;
    return () => {
      deletion.current?.abort();
      deletion.current = null;
      for (const read of reads.keys()) read.abort();
      reads.clear();
      files.close();
      tabFiles.current = null;
    };
  }, [accessSuspended]);

  const showMore = () => {
    if (
      accessSuspended ||
      history.kind !== "listed" ||
      history.nextCursor === null
    )
      return;
    moreRead.current?.abort();
    const controller = new AbortController();
    moreRead.current = controller;
    setHistory({ ...history, more: "loading" });
    void client
      .listExports(
        incidentId,
        compositionId,
        history.nextCursor,
        controller.signal,
      )
      .then(
        (answer) =>
          setHistory((current) =>
            controller.signal.aborted || current.kind !== "listed"
              ? current
              : answer.ok
                ? {
                    kind: "listed",
                    items: [
                      ...current.items,
                      ...answer.payload.items.filter(
                        (item) =>
                          item.composition_id === compositionId &&
                          !retired.current.has(item.export_id),
                      ),
                    ],
                    nextCursor: answer.payload.nextCursor,
                    more: "idle",
                  }
                : denied(answer)
                  ? { kind: "refused" }
                  : {
                      ...current,
                      more: isTemporaryUnavailability(answer.payload.error)
                        ? "temporary"
                        : "failed",
                    },
          ),
        () =>
          setHistory((current) =>
            !controller.signal.aborted && current.kind === "listed"
              ? { ...current, more: "failed" }
              : current,
          ),
      );
  };

  // Opens the PDF from browser memory in a new tab, opened at once so the
  // browser keeps the click's permission while the file loads.
  const openExport = (exportId: string) => {
    if (accessSuspended) return;
    setOpenProblem(null);
    const tab = window.open("", "_blank");
    if (!tab) {
      setOpenProblem("The browser blocked the new tab. Use Download instead.");
      return;
    }
    tab.opener = null;
    const read = new AbortController();
    openReads.current.set(read, exportId);
    void client
      .exportContent(incidentId, compositionId, exportId, read.signal)
      .catch(() => ({ kind: "failed", temporary: false }) as const)
      .then((answer) => {
        openReads.current.delete(read);
        // A closed panel has stopped the read; its tab closes too.
        const files = tabFiles.current;
        if (read.signal.aborted || files === null) {
          tab.close();
          return;
        }
        if (answer.kind !== "file") {
          tab.close();
          setOpenProblem(
            answer.temporary
              ? "The PDF is temporarily unavailable. Choose Open to retry."
              : "The PDF could not be opened.",
          );
          return;
        }
        tab.location.replace(files.create(answer.file, exportId));
      });
  };

  const deleteExport = async (exportId: string) => {
    if (!canDelete || deletion.current || retired.current.has(exportId)) return;
    const previous = lostDeletes.current.get(exportId);
    let id: string;
    try {
      id = previous ?? createClientTransactionId("report-export-delete");
    } catch {
      setOpenProblem("Secure request identity is unavailable.");
      return;
    }
    lostDeletes.current.set(exportId, id);
    listRead.current?.abort();
    moreRead.current?.abort();
    const controller = new AbortController();
    deletion.current = controller;
    setOpenProblem(null);
    setConfirming(null);
    setDeleting(exportId);
    for (const [read, owner] of openReads.current)
      if (owner === exportId) read.abort();
    const answer = await client
      .deleteExport(
        incidentId,
        compositionId,
        exportId,
        { client_txn_id: id },
        controller.signal,
      )
      .catch(() => null);
    if (controller.signal.aborted) return;
    deletion.current = null;
    if (
      answer?.ok &&
      answer.payload.export_id === exportId &&
      answer.payload.composition_id === compositionId
    ) {
      retire(exportId);
    } else if (
      answer &&
      !answer.ok &&
      isUnappliedRefusal(answer.status, answer.payload.error)
    ) {
      if (!previous) lostDeletes.current.delete(exportId);
      setOpenProblem(
        previous ? stillUnconfirmedText() : notAppliedText("Delete"),
      );
    } else if (
      answer &&
      !answer.ok &&
      answer.status < 500 &&
      answer.status !== 408 &&
      !denied(answer)
    ) {
      lostDeletes.current.delete(exportId);
      setOpenProblem(
        "The export could not be deleted. Check the refreshed list.",
      );
    }
    setHistory({ kind: "loading" });
    setVerified(null);
    setDeleting(null);
    setAttempt((value) => value + 1);
    headingRef.current?.focus();
  };

  const fileActions = (exportId: string, label: string) => (
    <span className="rb-toolbar">
      <button
        type="button"
        className="rb-button"
        aria-label={`Open ${label}`}
        onClick={() => openExport(exportId)}
        data-testid={reportBuilderExportTestId(exportId, "open")}
      >
        Open
      </button>
      <a
        className="rb-button"
        href={client.exportContentHref(incidentId, compositionId, exportId)}
        download=""
        aria-label={`Download ${label}`}
        data-testid={reportBuilderExportTestId(exportId, "download")}
      >
        Download
      </a>
    </span>
  );

  return (
    <div
      className="rb-export"
      data-testid={reportBuilderTestId("export-panel")}
    >
      <DrawerStyles />
      {writable && !deck.retired ? (
        <ExportControls
          run={
            run?.phase === "ready" &&
            (verified !== run.exportId || deleting === run.exportId)
              ? null
              : run
          }
          pages={pages}
          onPages={setPages}
          saved={saveState.label === "Saved"}
          onStart={() =>
            runs?.start(compositionId, {
              baseDraftVersion: deck.draftVersion,
              pages,
              slides: deck.document.slides.map((slide) => ({
                slideId: slide.slide_id,
                title: slide.title,
              })),
            })
          }
          onRecover={() => runs?.recover(compositionId)}
          onCancel={() => runs?.cancel(compositionId)}
          fileActions={fileActions}
        />
      ) : null}
      {openProblem ? <p className="rb-error">{openProblem}</p> : null}
      <h3 ref={headingRef} tabIndex={-1}>
        Past exports
      </h3>
      {history.kind === "loading" ? (
        <p className="rb-muted" role="status">
          Loading exports
        </p>
      ) : history.kind === "refused" ? (
        <p className="rb-muted">You no longer have access to these exports.</p>
      ) : history.kind === "failed" || history.kind === "temporary" ? (
        <div className="rb-toolbar">
          <p className="rb-error">
            {history.kind === "temporary"
              ? temporaryUnavailabilityText("Retry")
              : "Exports could not be loaded."}
          </p>
          <button
            type="button"
            className="rb-button"
            onClick={() => setAttempt((value) => value + 1)}
          >
            Retry
          </button>
        </div>
      ) : history.items.length === 0 ? (
        <p className="rb-muted" role="status">
          No exports yet.
        </p>
      ) : (
        <ul
          className="rb-list"
          data-testid={reportBuilderTestId("export-history")}
        >
          {history.items.map((item) => {
            const time = exportTime(item.created_at);
            const label = `export of ${time}`;
            return (
              <li
                key={item.export_id}
                className="rb-export-item"
                data-testid={reportBuilderExportTestId(item.export_id)}
              >
                <span className="rb-export-item-text">
                  <time
                    data-generated-metadata="report-builder-export-time"
                    dateTime={item.created_at}
                  >
                    {time}
                  </time>
                  <span className="rb-muted">
                    {" "}
                    · {pageLabels[item.pages]} · {item.page_count}{" "}
                    {item.page_count === 1 ? "page" : "pages"}
                  </span>
                </span>
                {deleting === item.export_id ? (
                  <span role="status">Deleting…</span>
                ) : canDelete && confirming === item.export_id ? (
                  <span className="rb-toolbar">
                    <span>Delete this export?</span>
                    <button
                      type="button"
                      className="rb-button"
                      // biome-ignore lint/a11y/noAutofocus: the safe choice takes focus first (§12.8).
                      autoFocus
                      onClick={() => setConfirming(null)}
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      className="rb-button rb-button--danger"
                      onClick={() => deleteExport(item.export_id)}
                    >
                      Delete
                    </button>
                  </span>
                ) : (
                  <>
                    {fileActions(item.export_id, label)}
                    {canDelete ? (
                      <button
                        type="button"
                        className="rb-button rb-button--quiet"
                        disabled={!!deleting}
                        aria-label={`Delete ${label}`}
                        onClick={() => setConfirming(item.export_id)}
                        data-testid={reportBuilderExportTestId(
                          item.export_id,
                          "delete",
                        )}
                      >
                        Delete
                      </button>
                    ) : null}
                  </>
                )}
              </li>
            );
          })}
        </ul>
      )}
      {history.kind === "listed" && history.more === "temporary" ? (
        <p className="rb-error">{temporaryUnavailabilityText("Show more")}</p>
      ) : null}
      {history.kind === "listed" && history.more === "failed" ? (
        <p className="rb-error">More exports could not be loaded.</p>
      ) : null}
      {history.kind === "listed" && history.nextCursor !== null ? (
        <div className="rb-toolbar">
          <button
            type="button"
            className="rb-button"
            disabled={history.more === "loading"}
            onClick={showMore}
            data-testid={reportBuilderTestId("export-history-more")}
          >
            {history.more === "loading" ? "Loading…" : "Show more"}
          </button>
        </div>
      ) : null}
    </div>
  );
}

function ExportControls({
  run,
  pages,
  onPages,
  saved,
  onStart,
  onCancel,
  onRecover,
  fileActions,
}: {
  readonly run: ExportRun | null;
  readonly pages: DeckExportPages;
  readonly onPages: (pages: DeckExportPages) => void;
  readonly saved: boolean;
  readonly onStart: () => void;
  readonly onCancel: () => void;
  readonly onRecover: () => void;
  readonly fileActions: (exportId: string, label: string) => ReactNode;
}) {
  if (run?.phase === "uncertain")
    return (
      <div role="status">
        <p>
          {run.message} {pageLabels[run.pages]}.
        </p>
        <button type="button" className="rb-button" onClick={onRecover}>
          Recover export
        </button>
      </div>
    );
  const busy = run?.phase === "starting" || run?.phase === "running";
  return (
    <>
      <fieldset className="rb-export-choice" disabled={busy}>
        <legend>Pages</legend>
        {(["slides", "steps"] as const).map((choice) => (
          <label key={choice}>
            <input
              type="radio"
              name="report-builder-export-pages"
              checked={pages === choice}
              onChange={() => onPages(choice)}
              data-testid={reportBuilderTestId(
                choice === "slides"
                  ? "export-pages-slides"
                  : "export-pages-steps",
              )}
            />
            {pageLabels[choice]}
          </label>
        ))}
      </fieldset>
      {busy ? null : (
        <div className="rb-toolbar">
          <button
            type="button"
            className="rb-button rb-button--primary"
            disabled={!saved}
            onClick={onStart}
            data-testid={reportBuilderTestId("export-start")}
          >
            Export PDF
          </button>
          {saved ? null : (
            <span className="rb-muted">Waiting for the deck to save</span>
          )}
        </div>
      )}
      {(run?.phase === "starting" || run?.phase === "running") &&
      run.temporary ? (
        <p role="status">
          The export service is temporarily unavailable. Retrying automatically.
        </p>
      ) : null}
      {run?.phase === "running" && run.cancelProblem ? (
        <p role="status">{run.cancelProblem}</p>
      ) : null}
      {run?.phase === "starting" ? (
        <p className="rb-muted" role="status">
          Starting the export
        </p>
      ) : null}
      {run?.phase === "running" ? (
        <div
          className="rb-toolbar"
          data-testid={reportBuilderTestId("export-progress")}
        >
          <progress
            aria-label="Slides drawn"
            max={run.total ?? undefined}
            value={run.total === null ? undefined : run.completed}
          />
          <span>
            {run.total === null
              ? "Waiting to start"
              : `${run.completed} of ${run.total} slides drawn`}
          </span>
          <button
            type="button"
            className="rb-button"
            disabled={run.canceling || !run.cancelable}
            onClick={onCancel}
            data-testid={reportBuilderTestId("export-cancel")}
          >
            {run.canceling ? "Canceling…" : "Cancel"}
          </button>
        </div>
      ) : null}
      {run?.phase === "unavailable" ? (
        <p role="status">The exported PDF is no longer available.</p>
      ) : null}
      {run?.phase === "ready" ? (
        <div
          className="rb-toolbar"
          data-testid={reportBuilderTestId("export-result")}
        >
          <span>Export ready</span>
          {fileActions(run.exportId, "the new export")}
        </div>
      ) : null}
      {run?.phase === "failed" ? (
        <p
          className="rb-error"
          data-testid={reportBuilderTestId("export-failure")}
        >
          {run.message}
        </p>
      ) : null}
      {run?.phase === "canceled" ? (
        <p className="rb-muted">Export canceled</p>
      ) : null}
    </>
  );
}
