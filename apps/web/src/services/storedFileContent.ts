import {
  browserObservationClock,
  type ObservationClock,
} from "./asyncObservation";
import { decodeHTTPOperationError } from "./browserApi";
import type { DenialObserver } from "./protectedRequest";

/** The answer to a read of one stored file. */
export type StoredFileResult =
  | { readonly kind: "file"; readonly file: Blob }
  | {
      readonly kind: "failed";
      readonly status: number | null;
      readonly temporary?: boolean;
      readonly invalid?: boolean;
    };

/** How long the server may take to answer, and then to send each piece. */
export const storedFileWaitMs = 30_000;

/**
 * Reads one stored file, a release's or a deck export's, into browser memory,
 * typed as the record says and never as the response chose. Its waits are
 * bounded, not its length: the server must answer within storedFileWaitMs,
 * and then each piece of the body must follow the last within that time. So a
 * large file on a slow link still arrives, while one that stops arriving
 * fails. Aborting signal stops the read.
 */
export async function readStoredFile(
  operation: "getReleaseContent" | "getReportCompositionExportContent",
  url: string,
  type: string,
  signal: AbortSignal,
  clock: ObservationClock = browserObservationClock,
  observer?: DenialObserver,
): Promise<StoredFileResult> {
  const read = new AbortController();
  let failBody = (_reason: unknown) => {};
  // Stopping ends the request and the body read, whatever the transport
  // does with an aborted request's body.
  const stop = () => {
    read.abort();
    failBody(new DOMException("The read stopped.", "AbortError"));
  };
  if (signal.aborted) return { kind: "failed", status: null };
  signal.addEventListener("abort", stop, { once: true });
  let cancelWait = clock.schedule(stop, storedFileWaitMs);
  const waitAgain = () => {
    cancelWait();
    cancelWait = clock.schedule(stop, storedFileWaitMs);
  };
  try {
    let response: Response;
    try {
      response = await fetch(url, {
        signal: read.signal,
        cache: "no-store",
        credentials: "same-origin",
      });
    } catch {
      return { kind: "failed", status: null };
    }
    if (response.status >= 400) {
      if (!read.signal.aborted) observer?.onResponse(response);
      const decoded = decodeHTTPOperationError(
        operation,
        response.status,
        await response.json().catch(() => null),
      );
      if (!decoded.ok)
        return { kind: "failed", status: response.status, invalid: true };
      const { code } = decoded.error;
      if (!read.signal.aborted) observer?.onError(code);
      if (code === "service_unavailable")
        return { kind: "failed", status: response.status, temporary: true };
      return { kind: "failed", status: response.status };
    }
    const declared = response.headers.get("Content-Type")?.split(";")[0];
    if (response.status !== 200 || declared?.trim() !== type) {
      await response.body?.cancel().catch(() => {});
      return { kind: "failed", status: response.status };
    }
    waitAgain();
    const pieces = response.body?.pipeThrough(
      new TransformStream<Uint8Array, Uint8Array>({
        start(output) {
          failBody = (reason) => output.error(reason);
        },
        transform(piece, output) {
          waitAgain();
          output.enqueue(piece);
        },
      }),
    );
    try {
      // The browser gathers the pieces into a Blob, so the file is held once.
      const body = await new Response(pieces ?? null).blob();
      return { kind: "file", file: new Blob([body], { type }) };
    } catch {
      return { kind: "failed", status: null };
    }
  } finally {
    cancelWait();
    signal.removeEventListener("abort", stop);
  }
}

/** How long a tab has to load a file shown from memory. */
export const tabLoadMs = 60_000;

/**
 * The object URLs of files shown in tabs that a click opened. Each URL is
 * revoked once its tab has had tabLoadMs to load it, or when its owner
 * closes, so a file's bytes stay in this page's memory only while a tab may
 * still be loading them. Reloading such a tab later fails; opening the file
 * again reads it again.
 */
export class TabFileURLs {
  private readonly live = new Map<
    string,
    { cancel: () => void; owner: string | undefined }
  >();

  constructor(
    private readonly clock: ObservationClock = browserObservationClock,
  ) {}

  /** A URL for file, to give to the tab at once. */
  create(file: Blob, owner?: string): string {
    const url = URL.createObjectURL(file);
    this.live.set(url, {
      cancel: this.clock.schedule(() => this.revoke(url), tabLoadMs),
      owner,
    });
    return url;
  }

  retire(owner: string) {
    for (const [url, entry] of this.live)
      if (entry.owner === owner) this.revoke(url);
  }

  /** Revokes every URL still live. */
  close() {
    for (const url of [...this.live.keys()]) this.revoke(url);
  }

  private revoke(url: string) {
    this.live.get(url)?.cancel();
    this.live.delete(url);
    URL.revokeObjectURL(url);
  }
}
