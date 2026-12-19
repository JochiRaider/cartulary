// The images of one open builder (Report Composition REQ-RC-120 to
// REQ-RC-122; Core 04 REQ-04-046f and REQ-04-046g). Every slide view of the
// builder, the canvas and the slide rail's thumbnails alike, reads its images
// here, sharing concurrent paints and verified bytes across views. Paints
// and grid cache misses go through Evidence's preview in the deck's incident.
// Closing the builder stops every read and drops every in-memory image.
//
// Reads belong to the store. Callers asking for the same image while it is
// read share the read; a read stops only once every caller waiting for it has
// let it go. A record or file withheld for one block is withheld for all, so
// a refusal about the record or file, unlike a temporary service failure
// or a crop outside the image, drops the record's other shown images and tells the
// views, which take them off their slides and read them again.
//
// A change to a record, which the incident's collaboration stream announces,
// may withhold its file: Evidence quarantines it, or it leaves the incident.
// `forget` drops every result kept for the record and tells the views, which
// read it again; a read in flight is read again before it answers, so no
// caller is given what Evidence answered before the change (REQ-RC-121).

import type { ImageBody } from "@cartulary/slide-kit";
import type {
  EvidencePreviewClient,
  EvidencePreviewHandle,
} from "../../services/evidencePreviewClient";
import {
  approveImage,
  type EvidenceImage,
  loadSlideImage,
  redeem,
  type SlideImage,
  type WithheldImageReason,
} from "./slideImages";
import { VerifiedSources } from "./verifiedSources";

/** The PNG bytes an open builder keeps; least recently used images go first. */
export const slideImageStoreByteLimit = 96 * 1024 * 1024;

export interface SlideImageLoadOptions {
  /**
   * The caller's interest. Once every caller waiting for a read has aborted,
   * the read stops; a caller without a signal waits for it to finish.
   */
  readonly signal?: AbortSignal;
}

/**
 * Called with an image's key and its new result, or null once it is dropped,
 * and the record it is read from.
 */
export type SlideImageListener = (
  key: string,
  image: SlideImage | null,
  recordId: string,
) => void;

type Invalidation = (
  affected: (record: string, digest: string, pending?: AbortSignal) => boolean,
  reason: "close" | "forget" | "withheld",
  refusal?: WithheldImageReason,
  replacement?: string,
) => void;

export interface SlideImageStore {
  preview(
    record: string,
    signal: AbortSignal,
    onDigest?: (digest: string) => void,
  ): Promise<EvidenceImage>;
  currentFile(
    record: string,
    signal?: AbortSignal,
  ): Promise<
    | { kind: "file"; sha256: string }
    | Extract<EvidenceImage, { kind: "withheld" }>
  >;
  withhold(
    record: string,
    reason: Exclude<WithheldImageReason, "file_changed">,
  ): void;
  // Includes visible pictures whose PNG has already left the LRU.
  onInvalidate(listener: Invalidation): () => void;
  /**
   * Every new paint asks Evidence. Equal results are the same
   * object, so callers may compare them by identity.
   */
  load(image: ImageBody, options?: SlideImageLoadOptions): Promise<SlideImage>;
  size(image: ImageBody): { width: number; height: number } | null;
  grid(
    record: string,
    digest: string,
    signal: AbortSignal,
  ): Promise<
    | { kind: "grid"; width: number; height: number }
    | Extract<SlideImage, { kind: "withheld" }>
  >;
  /** Tells the listener when a kept result changes or is dropped. */
  subscribe(listener: SlideImageListener): () => void;
  /**
   * The records changed, or every record when the incident's changes were
   * missed: their kept results are dropped and their reads in flight read
   * again.
   */
  forget(records: ReadonlySet<string> | "every"): void;
  /** Stops every read and drops every image. */
  close(): void;
}

/** What an image is read from: its record and file, crop and covers. */
export const slideImageKey = (image: ImageBody) =>
  JSON.stringify([
    image.evidence_record_id,
    image.file_sha256,
    image.crop,
    image.covers,
  ]);

const unavailable = { kind: "withheld", reason: "unavailable" } as const;

// Every reason but these is about the record or its file, so another block
// of the record would be withheld too. A crop and the file a block was set
// on are the block's own.
const withholdsRecord = (reason: WithheldImageReason) =>
  reason !== "temporary" &&
  reason !== "unavailable" &&
  reason !== "crop_outside_image" &&
  reason !== "file_changed";

const sizeOf = (image: SlideImage | null) =>
  image?.kind === "shown" ? image.png.byteLength : 0;

function sameImage(left: SlideImage, right: SlideImage) {
  if (left.kind === "withheld" || right.kind === "withheld")
    return (
      left.kind === "withheld" &&
      right.kind === "withheld" &&
      left.reason === right.reason &&
      (left.reason !== "file_changed" ||
        (right.reason === "file_changed" &&
          left.fileSha256 === right.fileSha256))
    );
  if (left.png.byteLength !== right.png.byteLength) return false;
  for (let index = 0; index < left.png.length; index += 1)
    if (left.png[index] !== right.png[index]) return false;
  return true;
}

interface Read {
  readonly controller: AbortController;
  attempt: AbortController;
  readonly started: number;
  readonly promise: Promise<SlideImage>;
  // Callers waiting with a signal that has not aborted.
  waiting: number;
  // A caller without a signal waits for it.
  held: boolean;
}

interface Entry {
  readonly key: string;
  readonly recordId: string;
  readonly digest: string;
  kept: SlideImage | null;
  read: Read | null;
  // Counts the record's changes; a read that saw another count reads again.
  changes: number;
}

export function createSlideImageStore(input: {
  readonly previews: EvidencePreviewClient;
  readonly incidentId: string;
  readonly byteLimit?: number;
  readonly sourceByteLimit?: number;
}): SlideImageStore {
  const invalidations = new Set<Invalidation>();
  // Retain the identity even after byte eviction: a slide or picker can
  // still display a file the store no longer holds.
  const approvals = new Map<string, { order: number; digest: string }>();
  // Absent means cold. Null means the record was withdrawn and every
  // mounted consumer needs a fresh decision when it becomes usable again.
  const digests = new Map<string, string | null>();
  // A mounted consumer can identify its own outstanding selection while
  // its handle has no digest. Once issued, only the digest matters.
  const issuing = new WeakMap<AbortSignal, number>();
  const sources = new VerifiedSources(
    input.previews,
    beginApproval,
    observeDigest,
    isCurrent,
    input.sourceByteLimit,
  );
  const byteLimit = input.byteLimit ?? slideImageStoreByteLimit;
  // In order of use, least recent first.
  const entries = new Map<string, Entry>();
  const listeners = new Set<SlideImageListener>();
  let bytes = 0;
  let closed = false;

  const touch = (entry: Entry) => {
    if (entries.get(entry.key) !== entry) return;
    entries.delete(entry.key);
    entries.set(entry.key, entry);
  };
  const keep = (entry: Entry, image: SlideImage | null) => {
    bytes += sizeOf(image) - sizeOf(entry.kept);
    entry.kept = image;
  };
  const drop = (entry: Entry) => {
    keep(entry, null);
    if (entry.read === null) entries.delete(entry.key);
  };

  // A crop-grid request after source eviction can be the first reader
  // to discover that Evidence withdrew a picture still visible on a slide.
  const withdraw = (
    recordId: string,
    kept: SlideImage,
    changes: [Entry, SlideImage | null][],
  ) => {
    if (
      kept.kind === "withheld" &&
      (withholdsRecord(kept.reason) || kept.reason === "file_changed")
    ) {
      if (kept.reason === "file_changed") {
        // A second stale block confirming the same revision must not
        // cancel a fresh selection or restart every other stale block.
        if (digests.get(recordId) === kept.fileSha256) return;
        digests.set(recordId, kept.fileSha256);
      } else {
        digests.set(recordId, null);
        approvals.delete(recordId);
      }
      const order = approvals.get(recordId)?.order ?? 0;
      const affected = (
        record: string,
        digest: string,
        pending?: AbortSignal,
      ) =>
        record === recordId &&
        (kept.reason !== "file_changed" ||
          (digest !== kept.fileSha256 &&
            (!pending || (issuing.get(pending) ?? 0) <= order)));
      sources.forget(affected);
      for (const other of entries.values()) {
        if (!affected(other.recordId, other.digest)) continue;
        if (
          other.read &&
          (kept.reason !== "file_changed" || other.read.started <= order)
        )
          other.read.attempt.abort();
        if (other.kept?.kind === "shown") {
          drop(other);
          changes.push([other, null]);
        }
      }
      return {
        affected,
        reason: kept.reason,
        replacement:
          kept.reason === "file_changed" ? kept.fileSha256 : undefined,
      };
    }
    return undefined;
  };

  const publish = (
    changes: [Entry, SlideImage | null][],
    withdrawn: ReturnType<typeof withdraw>,
  ) => {
    for (const [changedEntry, changed] of changes)
      for (const listener of [...listeners])
        listener(changedEntry.key, changed, changedEntry.recordId);
    if (withdrawn)
      for (const listener of [...invalidations])
        listener(
          withdrawn.affected,
          "withheld",
          withdrawn.reason,
          withdrawn.replacement,
        );
  };

  const settle = (entry: Entry, read: Read, image: SlideImage) => {
    // A read let go or closed keeps nothing.
    if (closed || entry.read !== read) return unavailable;
    entry.read = null;
    const changes: [Entry, SlideImage | null][] = [];
    const kept =
      entry.kept !== null && sameImage(entry.kept, image) ? entry.kept : image;
    if (kept !== entry.kept) {
      keep(entry, kept);
      changes.push([entry, kept]);
    }
    touch(entry);
    const withdrawn = withdraw(
      entry.recordId,
      kept.kind === "shown" && digests.get(entry.recordId) === null
        ? { kind: "withheld", reason: "file_changed", fileSha256: entry.digest }
        : kept,
      changes,
    );
    for (const oldest of entries.values()) {
      if (bytes <= byteLimit) break;
      if (oldest.kept?.kind === "shown") drop(oldest);
    }
    publish(changes, withdrawn);
    return kept;
  };

  const start = (entry: Entry, image: ImageBody): Read => {
    const controller = new AbortController();
    const attempt = new AbortController();
    const reading = async (): Promise<SlideImage> => {
      let active = attempt;
      for (;;) {
        const changes = entry.changes;
        let result: SlideImage;
        try {
          result = await loadSlideImage(
            input.previews,
            input.incidentId,
            image,
            AbortSignal.any([controller.signal, active.signal]),
            sources,
          );
        } catch {
          result = unavailable;
        }
        // The record changed while it was read: Evidence's answer may be out
        // of date.
        if (controller.signal.aborted) return unavailable;
        const candidate =
          result.kind === "shown"
            ? entry.digest
            : result.reason === "file_changed"
              ? result.fileSha256
              : null;
        if (candidate !== null && superseded(entry.recordId, candidate))
          result = unavailable;
        if (
          entry.changes === changes &&
          (!active.signal.aborted ||
            (result.kind === "withheld" && withholdsRecord(result.reason)))
        )
          // Publish in the same turn as the last validity check. A later
          // continuation could run after the attempt has been withdrawn.
          return settle(entry, read, result);
        active = new AbortController();
        read.attempt = active;
      }
    };
    const read: Read = {
      started: ++sequence,
      controller,
      attempt,
      promise: reading(),
      waiting: 0,
      held: false,
    };
    return read;
  };

  const letGo = (entry: Entry, read: Read) => {
    if (entry.read !== read) return;
    entry.read = null;
    read.controller.abort();
    if (entry.kept === null && entries.get(entry.key) === entry)
      entries.delete(entry.key);
  };

  const wait = (entry: Entry, read: Read, signal: AbortSignal | undefined) => {
    if (!signal) {
      read.held = true;
      return;
    }
    read.waiting += 1;
    const release = () => {
      read.waiting -= 1;
      if (read.waiting === 0 && !read.held) letGo(entry, read);
    };
    signal.addEventListener("abort", release, { once: true });
    void read.promise.then(() => signal.removeEventListener("abort", release));
  };

  const report = (record: string, result: SlideImage) => {
    if (closed) return;
    const changes: [Entry, SlideImage | null][] = [];
    publish(changes, withdraw(record, result, changes));
  };

  // A decision may be overtaken between checking a handle and delivering
  // its result. Never publish the old offer over the accepted digest.
  function isCurrent(record: string, digest: string) {
    return approvals.get(record)?.digest === digest;
  }
  function superseded(record: string, digest: string) {
    const latest = approvals.get(record);
    return latest !== undefined && latest.digest !== digest;
  }

  // Order successful decisions by dispatch, independently of completion.
  // A cold read may establish A before the later request sees B. Only a
  // decision that predates an accepted one must agree with its digest.
  let sequence = 0;
  function beginApproval(record: string, order = ++sequence) {
    return (digest: string) => {
      const latest = approvals.get(record);
      if (latest && latest.order > order) return latest.digest === digest;
      approvals.set(record, { order, digest });
      // Publication can wait for successful redemption after withdrawal.
      // The source cache and pending redemptions must retire immediately.
      if (latest && latest.digest !== digest)
        sources.forget((id, sha) => id === record && sha !== digest);
      return true;
    };
  }

  function observeDigest(record: string, digest: string, confirmed = false) {
    if (!isCurrent(record, digest)) return;
    const previous = digests.get(record);
    // A newly issued handle may still fail redemption. A failed preview
    // must not keep waking another refused preview.
    if (previous === null && !confirmed) return;
    // A first observation may supersede a pending paint of a third
    // digest. It must not retire a paint dispatched after this decision.
    const order = approvals.get(record)?.order ?? 0;
    if (
      previous === undefined &&
      ![...entries.values()].some(
        (entry) =>
          entry.recordId === record &&
          entry.digest !== digest &&
          entry.read &&
          entry.read.started < order,
      )
    )
      digests.set(record, digest);
    else if (previous !== digest)
      report(record, {
        kind: "withheld",
        reason: "file_changed",
        fileSha256: digest,
      });
  }

  // Bind the selection to its record until issuance, then to the verified
  // digest. A concurrent withdrawal cancels both issuance and redemption.
  async function inspect<
    T extends EvidenceImage | { kind: "file"; sha256: string },
  >(
    record: string,
    read: (
      handle: EvidencePreviewHandle & { sha256: string },
      signal: AbortSignal,
    ) => Promise<T>,
    signal?: AbortSignal,
    onDigest?: (digest: string) => void,
  ): Promise<T | Extract<EvidenceImage, { kind: "withheld" }>> {
    let digest = "";
    const order = ++sequence;
    const current = beginApproval(record, order);
    const controller = new AbortController();
    issuing.set(controller.signal, order);
    if (signal) issuing.set(signal, order);
    const issued = () => {
      issuing.delete(controller.signal);
      if (signal && issuing.get(signal) === order) issuing.delete(signal);
    };
    const cancel: Invalidation = (affected) => {
      if (affected(record, digest, controller.signal)) controller.abort();
    };
    const active = signal
      ? AbortSignal.any([signal, controller.signal])
      : controller.signal;
    invalidations.add(cancel);
    try {
      if (!closed && !active.aborted) {
        const decision = await approveImage(
          input.previews,
          input.incidentId,
          record,
          active,
        );
        if (active.aborted) return unavailable;
        if (decision.kind === "withheld") {
          if ((approvals.get(record)?.order ?? 0) > order) return unavailable;
          report(record, decision);
          return decision;
        }
        issued();
        digest = decision.handle.sha256;
        if (!current(digest)) return unavailable;
        onDigest?.(digest);
        observeDigest(record, digest);
        if (active.aborted) return unavailable;
        const result = await read(decision.handle, active);
        if (!active.aborted && isCurrent(record, digest)) {
          if (result.kind === "withheld") report(record, result);
          else if (digests.get(record) === null)
            observeDigest(record, digest, true);
          return result;
        }
      }
      return { kind: "withheld", reason: "unavailable" };
    } finally {
      issued();
      invalidations.delete(cancel);
    }
  }

  return {
    preview(record, signal, onDigest) {
      return inspect(
        record,
        (handle, active) => redeem(input.previews, handle, active),
        signal,
        onDigest,
      );
    },
    currentFile(record, signal) {
      return inspect(
        record,
        async ({ sha256 }) => ({
          kind: "file" as const,
          sha256,
        }),
        signal,
      );
    },
    withhold(record, reason) {
      report(record, { kind: "withheld", reason });
    },
    onInvalidate(listener) {
      invalidations.add(listener);
      return () => invalidations.delete(listener);
    },
    size: (image) => sources.size(image.evidence_record_id, image.file_sha256),
    async grid(record, digest, signal) {
      if (closed || signal.aborted) return unavailable;
      const controller = new AbortController();
      const cancel: Invalidation = (affected) => {
        if (affected(record, digest)) controller.abort();
      };
      invalidations.add(cancel);
      try {
        const active = AbortSignal.any([signal, controller.signal]);
        const grid = await sources.grid(
          input.incidentId,
          record,
          digest,
          active,
        );
        if (active.aborted) return unavailable;
        if (grid.kind === "withheld") {
          if (
            grid.reason === "file_changed" &&
            superseded(record, grid.fileSha256)
          )
            return unavailable;
          report(record, grid);
          return grid;
        }
        if (!isCurrent(record, digest)) return unavailable;
        if (digests.get(record) === null) observeDigest(record, digest, true);
        return grid;
      } finally {
        invalidations.delete(cancel);
      }
    },
    load(image, options = {}) {
      if (closed || options.signal?.aborted)
        return Promise.resolve(unavailable);
      const key = slideImageKey(image);
      let entry = entries.get(key);
      if (entry) touch(entry);
      if (!entry) {
        entry = {
          key,
          recordId: image.evidence_record_id,
          digest: image.file_sha256,
          kept: null,
          read: null,
          changes: 0,
        };
        entries.set(key, entry);
      }
      entry.read ??= start(entry, image);
      wait(entry, entry.read, options.signal);
      return entry.read.promise;
    },
    subscribe(listener) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    forget(records) {
      if (closed) return;
      const affected = (record: string) =>
        records === "every" || records.has(record);
      if (records === "every") {
        digests.clear();
        approvals.clear();
      } else
        for (const record of records) {
          digests.delete(record);
          approvals.delete(record);
        }
      sources.forget(affected);
      const dropped: Entry[] = [];
      for (const entry of [...entries.values()]) {
        if (!affected(entry.recordId)) continue;
        entry.changes += 1;
        entry.read?.attempt.abort();
        if (entry.kept === null) continue;
        drop(entry);
        dropped.push(entry);
      }
      for (const listener of [...invalidations]) listener(affected, "forget");
      for (const entry of dropped)
        for (const listener of [...listeners])
          listener(entry.key, null, entry.recordId);
    },
    close() {
      closed = true;
      approvals.clear();
      digests.clear();
      sources.forget(() => true);
      for (const entry of entries.values()) entry.read?.controller.abort();
      for (const listener of [...invalidations]) listener(() => true, "close");
      invalidations.clear();
      entries.clear();
      listeners.clear();
      bytes = 0;
    },
  };
}
