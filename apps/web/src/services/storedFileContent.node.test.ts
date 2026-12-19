import { afterEach, describe, expect, it, vi } from "vitest";

import type { ObservationClock } from "./asyncObservation";
import {
  readStoredFile,
  storedFileWaitMs,
  TabFileURLs,
  tabLoadMs,
} from "./storedFileContent";

// A clock whose time moves only when a test moves it.
function manualClock() {
  let now = 0;
  const timers = new Set<{ at: number; run: () => void }>();
  const clock: ObservationClock = {
    now: () => now,
    schedule: (run, milliseconds) => {
      const timer = { at: now + milliseconds, run };
      timers.add(timer);
      return () => timers.delete(timer);
    },
  };
  const advance = (milliseconds: number) => {
    now += milliseconds;
    for (const timer of [...timers])
      if (timer.at <= now && timers.delete(timer)) timer.run();
  };
  return { clock, advance, pending: () => timers.size };
}

// A response body the test feeds piece by piece.
function fedBody() {
  let feed!: ReadableStreamDefaultController<Uint8Array>;
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      feed = controller;
    },
  });
  return {
    body,
    send: (text: string) => feed.enqueue(new TextEncoder().encode(text)),
    end: () => feed.close(),
  };
}

// Lets the read take what has been fed.
const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

const respond = (body: BodyInit | null, type = "application/pdf") =>
  new Response(body, { status: 200, headers: { "Content-Type": type } });

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("stored file reads", () => {
  it("reads a file typed as its record says, without the response's parameters", async () => {
    const fetchMock = vi.fn(async () =>
      respond("%PDF-1.7", "application/pdf; charset=binary"),
    );
    vi.stubGlobal("fetch", fetchMock);
    const result = await readStoredFile(
      "getReportCompositionExportContent",
      "/file",
      "application/pdf",
      new AbortController().signal,
    );
    expect(result.kind === "file" && result.file.type).toBe("application/pdf");
    expect(result.kind === "file" && (await result.file.text())).toBe(
      "%PDF-1.7",
    );
    expect(fetchMock).toHaveBeenCalledWith("/file", {
      signal: expect.any(AbortSignal),
      cache: "no-store",
      credentials: "same-origin",
    });
  });

  it("refuses another type, another status and a failed request", async () => {
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValueOnce(respond("<html>", "text/html"))
        .mockResolvedValueOnce(new Response("{}", { status: 403 }))
        .mockRejectedValueOnce(new TypeError("network")),
    );
    const read = () =>
      readStoredFile(
        "getReportCompositionExportContent",
        "/file",
        "application/pdf",
        new AbortController().signal,
      );
    expect(await read()).toEqual({ kind: "failed", status: 200 });
    expect(await read()).toEqual({
      kind: "failed",
      status: 403,
      invalid: true,
    });
    expect(await read()).toEqual({ kind: "failed", status: null });
  });

  it("bounds each wait and not the whole read, so a slow file arrives and a stalled one fails", async () => {
    const { clock, advance, pending } = manualClock();
    const slow = fedBody();
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => respond(slow.body)),
    );
    const reading = readStoredFile(
      "getReportCompositionExportContent",
      "/file",
      "application/pdf",
      new AbortController().signal,
      clock,
    );
    await settle();
    // Ten pieces, each just inside the wait: five times the wait in all.
    for (let piece = 0; piece < 10; piece++) {
      advance(storedFileWaitMs / 2 - 1);
      slow.send(String(piece));
      await settle();
    }
    slow.end();
    const result = await reading;
    expect(result.kind === "file" && (await result.file.text())).toBe(
      "0123456789",
    );
    expect(pending()).toBe(0);

    const stalled = fedBody();
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => respond(stalled.body)),
    );
    const stalling = readStoredFile(
      "getReportCompositionExportContent",
      "/file",
      "application/pdf",
      new AbortController().signal,
      clock,
    );
    await settle();
    stalled.send("first piece");
    await settle();
    advance(storedFileWaitMs);
    expect(await stalling).toEqual({ kind: "failed", status: null });
  });

  it("fails when the server does not answer in time, and stops when its signal aborts", async () => {
    const { clock, advance } = manualClock();
    const hanging = (_url: string, init: RequestInit) =>
      new Promise<Response>((_resolve, reject) =>
        init.signal?.addEventListener("abort", () =>
          reject(new DOMException("aborted", "AbortError")),
        ),
      );
    vi.stubGlobal("fetch", vi.fn(hanging));
    const unanswered = readStoredFile(
      "getReportCompositionExportContent",
      "/file",
      "application/pdf",
      new AbortController().signal,
      clock,
    );
    advance(storedFileWaitMs - 1);
    await settle();
    advance(1);
    expect(await unanswered).toEqual({ kind: "failed", status: null });

    const stop = new AbortController();
    const stopped = readStoredFile(
      "getReportCompositionExportContent",
      "/file",
      "application/pdf",
      stop.signal,
      clock,
    );
    stop.abort();
    expect(await stopped).toEqual({ kind: "failed", status: null });
  });
});

describe("files shown in tabs", () => {
  it("revokes each URL once its tab has had time to load it, and the rest when closed", () => {
    const revoked: string[] = [];
    let created = 0;
    vi.spyOn(URL, "createObjectURL").mockImplementation(
      () => `blob:file-${created++}`,
    );
    vi.spyOn(URL, "revokeObjectURL").mockImplementation((url) => {
      revoked.push(url);
    });
    try {
      const { clock, advance } = manualClock();
      const files = new TabFileURLs(clock);
      expect(files.create(new Blob(["one"]))).toBe("blob:file-0");
      advance(tabLoadMs - 1);
      expect(files.create(new Blob(["two"]))).toBe("blob:file-1");
      expect(revoked).toEqual([]);
      advance(1);
      expect(revoked).toEqual(["blob:file-0"]);
      files.close();
      expect(revoked).toEqual(["blob:file-0", "blob:file-1"]);
      // A URL is revoked once.
      advance(tabLoadMs);
      files.close();
      expect(revoked).toEqual(["blob:file-0", "blob:file-1"]);
    } finally {
      vi.restoreAllMocks();
    }
  });
});
