import { useCallback, useEffect, useRef, useState } from "react";
import { boundedRead } from "../../../services/asyncObservation";
import { workbookFailureLifecycle } from "../../ports/WorkbookPortResult";
import type { TimelineCandidatePort } from "./TimelineCandidatePort";
import type { TimelineCaptureSubject } from "./timelineCaptureActionModel";

/**
 * A page read: its cursor, and the cursors of the pages before it, first page
 * first. The earlier cursors travel with the read, so the list changes only
 * when the page is accepted.
 */
type Read = Readonly<{
  cursor: string | null;
  earlier: readonly (string | null)[];
}>;
type Page = Readonly<{
  rows: readonly TimelineCaptureSubject[];
  state: "loading" | "ready" | "failed";
  /** Where the rows shown were read from. */
  shown: Read;
  /** The read last asked for: `shown` once it is accepted. Retry repeats it. */
  asked: Read;
  nextCursor: string | null;
  error: string | null;
}>;
const first: Read = { cursor: null, earlier: [] };
const empty: Page = {
  rows: [],
  state: "loading",
  shown: first,
  asked: first,
  nextCursor: null,
  error: null,
};

/** The port reports a denial of its read as authorization uncertainty. */
export function useTimelineCandidates(
  port: TimelineCandidatePort,
  scopeKey: string,
) {
  const [page, setPage] = useState<Page>(empty);
  const request = useRef<AbortController | null>(null);
  const latestScope = useRef(scopeKey);
  latestScope.current = scopeKey;
  const load = useCallback(
    async (read: Read) => {
      request.current?.abort();
      const controller = new AbortController();
      request.current = controller;
      const current = () =>
        !controller.signal.aborted &&
        request.current === controller &&
        latestScope.current === scopeKey;
      setPage((value) => ({
        ...value,
        state: "loading",
        asked: read,
        error: null,
      }));
      try {
        const result = await boundedRead(
          (signal) => port.page(read.cursor, signal),
          controller.signal,
        );
        if (!current() || result.kind === "aborted") return;
        if (result.kind === "rejected") {
          if (
            workbookFailureLifecycle(result.failure).kind ===
            "authority_unavailable"
          ) {
            setPage({ ...empty, state: "failed" });
            return;
          }
          throw new Error("Candidate read failed");
        }
        if (
          result.value.nextCursor !== null &&
          read.earlier.includes(result.value.nextCursor)
        )
          throw new Error("Repeated candidate cursor");
        setPage({
          rows: result.value.rows,
          state: "ready",
          shown: read,
          asked: read,
          nextCursor: result.value.nextCursor,
          error: null,
        });
      } catch {
        // A failed read leaves the shown page and its earlier pages as they are.
        if (current())
          setPage((value) => ({
            ...value,
            state: "failed",
            error:
              "Replacements could not be loaded. Retry the read or choose no replacement.",
          }));
      } finally {
        if (request.current === controller) request.current = null;
      }
    },
    [port, scopeKey],
  );
  useEffect(() => {
    setPage(empty);
    void load(first);
    return () => request.current?.abort();
  }, [load]);
  const { earlier } = page.shown;
  return {
    rows: page.rows,
    state: page.state,
    nextCursor: page.nextCursor,
    error: page.error,
    canPrevious: earlier.length > 0,
    /** The shown page, counted from 1. */
    pageNumber: earlier.length + 1,
    /**
     * Whether the result is known to have more than one page. It is a fact
     * about the shown page, so it holds while another page is read.
     */
    paged: earlier.length > 0 || page.nextCursor !== null,
    retry: () => void load(page.asked),
    next: () => {
      if (page.state === "ready" && page.nextCursor)
        void load({
          cursor: page.nextCursor,
          earlier: [...earlier, page.shown.cursor],
        });
    },
    previous: () => {
      if (page.state !== "loading" && earlier.length)
        void load({
          cursor: earlier.at(-1) ?? null,
          earlier: earlier.slice(0, -1),
        });
    },
  };
}
