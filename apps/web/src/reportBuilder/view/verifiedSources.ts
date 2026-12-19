import type {
  EvidencePreviewClient,
  EvidencePreviewHandle,
} from "../../services/evidencePreviewClient";
import { decode } from "./decodeImage";
import {
  type EvidenceImage,
  readBlockSource,
  redeem,
  type SelectedImage,
} from "./slideImages";

const unavailable = { kind: "withheld", reason: "unavailable" } as const;
// A builder owns these sources. Only a freshly approved handle enters read.
// Concurrent paints can share a redemption even when their crops differ.
export class VerifiedSources {
  private readonly kept = new Map<
    string,
    Extract<EvidenceImage, { kind: "stored" }>
  >();
  private readonly pending = new Map<
    string,
    {
      controller: AbortController;
      promise: Promise<EvidenceImage>;
      users: number;
    }
  >();
  private selected:
    | (SelectedImage & {
        key: string;
        users: number;
      })
    | null = null;

  private release() {
    const selected = this.selected;
    this.selected = null;
    void selected?.bitmap.then(
      (bitmap) => bitmap.close(),
      () => undefined,
    );
  }

  private select(
    key: string,
    source: SelectedImage | Extract<EvidenceImage, { kind: "stored" }>,
    signal: AbortSignal,
  ) {
    if (signal.aborted) return false;
    if (source.kind === "selected" && source !== this.selected) return false;
    if (this.selected?.key !== key) {
      if (source.kind !== "stored") return false;
      this.release();
      const { width, height } = source.image;
      const bitmap = decode(source.image);
      this.selected = {
        kind: "selected",
        image: { width, height },
        key,
        bitmap,
        users: 0,
      };
      void bitmap.catch(() => {
        if (this.selected?.bitmap === bitmap) this.release();
      });
    }
    const selection = this.selected;
    selection.users++;
    signal.addEventListener(
      "abort",
      () => {
        if (this.selected === selection && --selection.users === 0)
          this.release();
      },
      { once: true },
    );
    return true;
  }

  private bytes = 0;
  constructor(
    private readonly previews: EvidencePreviewClient,
    readonly beginApproval: (record: string) => (digest: string) => boolean,
    private readonly observeDigest: (record: string, digest: string) => void,
    private readonly current: (record: string, digest: string) => boolean,
    private readonly limit = 32 * 1024 * 1024,
  ) {}

  private key(record: string, digest: string) {
    return record + "/" + digest;
  }

  async read(
    handle: EvidencePreviewHandle & { sha256: string },
    signal: AbortSignal,
  ): Promise<EvidenceImage | SelectedImage> {
    if (signal.aborted) return unavailable;
    this.observeDigest(handle.recordId, handle.sha256);
    if (signal.aborted) return unavailable;
    const key = this.key(handle.recordId, handle.sha256);
    // readBlockSource has just checked the incident, preview kind and
    // digest. A selected bitmap owns its grid even after byte eviction.
    if (this.selected?.key === key) return this.selected;
    const hit = this.kept.get(key);
    if (hit) {
      this.kept.delete(key);
      this.kept.set(key, hit);
      return hit;
    }
    let pending = this.pending.get(key);
    if (!pending) {
      const controller = new AbortController();
      // Register the consumer before any transport callback can cancel it.
      const promise = Promise.resolve()
        .then(() =>
          controller.signal.aborted
            ? unavailable
            : redeem(this.previews, handle, controller.signal),
        )
        .then((result) => {
          if (
            controller.signal.aborted ||
            !this.current(handle.recordId, handle.sha256)
          )
            return unavailable;
          if (
            result.kind === "stored" &&
            result.image.bytes.byteLength <= this.limit
          ) {
            this.kept.set(key, result);
            this.bytes += result.image.bytes.byteLength;
            for (const [oldest, source] of this.kept) {
              if (this.bytes <= this.limit) break;
              this.kept.delete(oldest);
              this.bytes -= source.image.bytes.byteLength;
            }
          }
          return result;
        })
        .finally(() => {
          if (this.pending.get(key)?.controller === controller)
            this.pending.delete(key);
        });
      pending = { controller, promise, users: 0 };
      this.pending.set(key, pending);
    }
    // A paint and a grid can share one redemption. Cancel only when
    // the last consumer leaves, even if the transport ignores abort.
    const request = pending;
    request.users++;
    const release = () => {
      if (--request.users === 0 && this.pending.get(key) === request) {
        this.pending.delete(key);
        request.controller.abort();
      }
    };
    signal.addEventListener("abort", release, { once: true });
    try {
      const result = await request.promise;
      return signal.aborted ||
        request.controller.signal.aborted ||
        !this.current(handle.recordId, handle.sha256)
        ? unavailable
        : result;
    } finally {
      signal.removeEventListener("abort", release);
      if (!signal.aborted) release();
    }
  }

  size(record: string, digest: string) {
    const key = this.key(record, digest);
    const stored =
      this.selected?.key === key
        ? this.selected.image
        : this.kept.get(key)?.image;
    return stored ? { width: stored.width, height: stored.height } : null;
  }

  async grid(
    incidentId: string,
    recordId: string,
    digest: string,
    signal: AbortSignal,
  ) {
    const key = this.key(recordId, digest);
    const source =
      this.kept.get(key) ??
      (await readBlockSource(
        this.previews,
        incidentId,
        recordId,
        digest,
        signal,
        this,
      ));
    if (source.kind === "withheld") return source;
    if (!this.current(recordId, digest) || !this.select(key, source, signal))
      return unavailable;
    const { width, height } = source.image;
    return { kind: "grid", width, height } as const;
  }

  forget(affected: (record: string, digest: string) => boolean) {
    const matches = (key: string) => {
      const separator = key.indexOf("/");
      return affected(key.slice(0, separator), key.slice(separator + 1));
    };
    if (this.selected && matches(this.selected.key)) this.release();
    for (const [key, source] of this.kept) {
      if (!matches(key)) continue;
      this.kept.delete(key);
      this.bytes -= source.image.bytes.byteLength;
    }
    for (const [key, read] of this.pending)
      if (matches(key)) {
        this.pending.delete(key);
        read.controller.abort();
      }
  }
}
