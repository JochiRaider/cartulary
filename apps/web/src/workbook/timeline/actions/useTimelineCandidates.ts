import { useCallback, useEffect, useRef, useState } from "react";
import { boundedRead } from "../../../services/asyncObservation";
import { workbookFailureLifecycle } from "../../ports/WorkbookPortResult";
import type { TimelineCandidatePort } from "./TimelineCandidatePort";
import type { TimelineCaptureSubject } from "./timelineCaptureActionModel";

type Page = Readonly<{
  rows: readonly TimelineCaptureSubject[];
  state: "loading" | "ready" | "failed";
  cursor: string | null;
  nextCursor: string | null;
  error: string | null;
}>;
const empty: Page = {
  rows: [],
  state: "loading",
  cursor: null,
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
  const previous = useRef<(string | null)[]>([]);
  const paged = useRef(false);
  const latestScope = useRef(scopeKey);
  latestScope.current = scopeKey;
  const load = useCallback(
    async (cursor: string | null) => {
      request.current?.abort();
      const controller = new AbortController();
      request.current = controller;
      const current = () =>
        !controller.signal.aborted &&
        request.current === controller &&
        latestScope.current === scopeKey;
      setPage((value) => ({ ...value, state: "loading", cursor, error: null }));
      try {
        const result = await boundedRead(
          (signal) => port.page(cursor, signal),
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
          previous.current.includes(result.value.nextCursor)
        )
          throw new Error("Repeated candidate cursor");
        if (result.value.nextCursor !== null) paged.current = true;
        setPage({
          rows: result.value.rows,
          cursor,
          nextCursor: result.value.nextCursor,
          state: "ready",
          error: null,
        });
      } catch {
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
    previous.current = [];
    paged.current = false;
    setPage(empty);
    void load(null);
    return () => request.current?.abort();
  }, [load]);
  return {
    ...page,
    canPrevious: previous.current.length > 0,
    /** The shown page, counted from 1. */
    pageNumber: previous.current.length + 1,
    /**
     * Whether the result is known to have more than one page. It is a fact
     * about the result, so it holds while another page is read.
     */
    paged: paged.current,
    retry: () => void load(page.cursor),
    next: () => {
      if (page.state === "ready" && page.nextCursor) {
        previous.current.push(page.cursor);
        void load(page.nextCursor);
      }
    },
    previous: () => {
      if (page.state !== "loading" && previous.current.length)
        void load(previous.current.pop() ?? null);
    },
  };
}
