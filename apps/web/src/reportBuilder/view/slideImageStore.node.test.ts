import type { Area, ImageBody } from "@cartulary/slide-kit";
import { beforeEach, describe, expect, it, vi } from "vitest";

import {
  createSlideImageStore,
  slideImageKey,
  slideImageStoreByteLimit,
} from "./slideImageStore";
import type { SlideImage, WithheldImageReason } from "./slideImages";

const images = vi.hoisted(() => ({
  load: vi.fn<(...args: unknown[]) => Promise<SlideImage>>(),
}));
vi.mock("./slideImages", () => ({ loadSlideImage: images.load }));

const incidentId = "10000000-0000-4000-8000-000000000001";
const record = "20000000-0000-4000-8000-000000000002";
const otherRecord = "20000000-0000-4000-8000-000000000003";

const body = (
  recordID = record,
  crop: Area | null = null,
  covers: readonly Area[] = [],
): ImageBody => ({
  evidence_record_id: recordID,
  file_sha256: "a".repeat(64),
  crop,
  covers,
  badge: null,
  alt: "Login screen",
  caption: "",
  marks: [],
});
const shown = (...bytes: number[]): SlideImage => ({
  kind: "shown",
  png: Uint8Array.from(bytes),
});
const withheld = (
  reason: Exclude<WithheldImageReason, "file_changed">,
): SlideImage => ({ kind: "withheld", reason });

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}

const flush = async () => {
  for (let index = 0; index < 5; index += 1) await Promise.resolve();
};
const signalOf = (call: number) =>
  images.load.mock.calls[call]?.[3] as AbortSignal;

function open(byteLimit = slideImageStoreByteLimit) {
  const previews = { issue: vi.fn(), read: vi.fn() };
  const store = createSlideImageStore({ previews, incidentId, byteLimit });
  const changes: [string, SlideImage | null][] = [];
  const records: string[] = [];
  store.subscribe((key, image, recordId) => {
    changes.push([key, image]);
    records.push(recordId);
  });
  return { store, previews, changes, records };
}

beforeEach(() => {
  images.load.mockReset();
});

describe("slide image store", () => {
  it("shares concurrent requests and asks Evidence on every later paint", async () => {
    const { store, previews } = open();
    const pending = deferred<SlideImage>();
    images.load.mockReturnValueOnce(pending.promise);
    const image = body();
    const first = store.load(image);
    const fresh = store.load(image);
    expect(images.load).toHaveBeenCalledTimes(1);
    // Only Evidence's preview of the deck's incident is read.
    expect(images.load.mock.calls[0]?.slice(0, 3)).toEqual([
      previews,
      incidentId,
      image,
    ]);
    pending.resolve(shown(1, 2, 3));
    const result = await first;
    expect(await fresh).toBe(result);
    images.load.mockResolvedValueOnce(shown(1, 2, 3));
    // A block with other words over the same picture is the same image.
    expect(await store.load({ ...image, alt: "Other", caption: "x" })).toBe(
      result,
    );
    expect(images.load).toHaveBeenCalledTimes(2);
    // Another crop or covers are another image.
    images.load.mockResolvedValue(shown(4));
    await store.load(body(record, { x: 0, y: 0, w: 1, h: 1 }));
    await store.load(body(record, null, [{ x: 0, y: 0, w: 1, h: 1 }]));
    expect(images.load).toHaveBeenCalledTimes(4);
  });

  it("reads again for a fresh caller and for a kept unavailable result, and answers an equal result with the object it kept", async () => {
    const { store } = open();
    const image = body();
    images.load.mockResolvedValueOnce(shown(1, 2, 3));
    const first = await store.load(image);
    images.load.mockResolvedValueOnce(shown(1, 2, 3));
    expect(await store.load(image)).toBe(first);
    expect(images.load).toHaveBeenCalledTimes(2);
    images.load.mockResolvedValue(withheld("unavailable"));
    expect(await store.load(image)).toEqual(withheld("unavailable"));
    await store.load(image);
    expect(images.load).toHaveBeenCalledTimes(4);
  });

  it("tells subscribers when a kept result changes and not when a read returns the same result", async () => {
    const { store, changes } = open();
    const image = body();
    const key = slideImageKey(image);
    images.load.mockResolvedValueOnce(shown(1, 2, 3));
    const first = await store.load(image);
    expect(changes).toEqual([[key, first]]);
    images.load.mockResolvedValueOnce(shown(1, 2, 3));
    await store.load(image);
    expect(changes).toHaveLength(1);
    images.load.mockResolvedValueOnce(shown(1, 2, 4));
    const changed = await store.load(image);
    expect(changed).not.toBe(first);
    expect(changes).toEqual([
      [key, first],
      [key, changed],
    ]);
  });

  it("drops other shown images on withholding or replacement except for an invalid crop or unavailable read", async () => {
    const { store, changes } = open();
    const cropped = body(record, { x: 0, y: 0, w: 2, h: 2 });
    const whole = body();
    const other = body(otherRecord);
    images.load.mockResolvedValue(shown(1));
    for (const image of [cropped, whole, other]) await store.load(image);
    expect(images.load).toHaveBeenCalledTimes(3);

    images.load.mockResolvedValueOnce(withheld("crop_outside_image"));
    await store.load(cropped);
    images.load.mockResolvedValueOnce(withheld("unavailable"));
    await store.load(cropped);
    images.load.mockResolvedValueOnce({
      kind: "withheld",
      reason: "file_changed",
      fileSha256: "b".repeat(64),
    });
    await store.load(cropped);
    expect(changes.at(-1)).toEqual([slideImageKey(whole), null]);
    await store.load(whole);
    expect(images.load).toHaveBeenCalledTimes(7);

    changes.length = 0;
    images.load.mockResolvedValueOnce(withheld("evidence_quarantined"));
    await store.load(cropped);
    expect(changes).toEqual([
      [slideImageKey(cropped), withheld("evidence_quarantined")],
      [slideImageKey(whole), null],
    ]);
    // The other record's image is kept; the dropped one is read again.
    await store.load(other);
    expect(images.load).toHaveBeenCalledTimes(9);
    images.load.mockResolvedValueOnce(withheld("evidence_quarantined"));
    expect(await store.load(whole)).toEqual(withheld("evidence_quarantined"));
    expect(images.load).toHaveBeenCalledTimes(10);
  });

  it("stops a read once every caller waiting with a signal has aborted and not while another caller still waits", async () => {
    const { store, changes } = open();
    const image = body();
    const pending = deferred<SlideImage>();
    images.load.mockReturnValueOnce(pending.promise);
    const first = new AbortController();
    const second = new AbortController();
    void store.load(image, { signal: first.signal });
    void store.load(image, { signal: second.signal });
    first.abort();
    expect(signalOf(0).aborted).toBe(false);
    second.abort();
    expect(signalOf(0).aborted).toBe(true);
    // A read stopped keeps nothing, so the image is read again.
    pending.resolve(shown(1));
    await flush();
    expect(changes).toEqual([]);
    images.load.mockReturnValueOnce(new Promise(() => {}));
    const third = new AbortController();
    void store.load(image, { signal: third.signal });
    void store.load(image);
    third.abort();
    expect(images.load).toHaveBeenCalledTimes(2);
    expect(signalOf(1).aborted).toBe(false);
  });

  it("keeps the result it had while a fresh read it stops was in flight", async () => {
    const { store } = open();
    const image = body();
    images.load.mockResolvedValueOnce(shown(1));
    const kept = await store.load(image);
    images.load.mockReturnValueOnce(new Promise(() => {}));
    const canvas = new AbortController();
    void store.load(image, { signal: canvas.signal });
    canvas.abort();
    expect(signalOf(1).aborted).toBe(true);
    images.load.mockResolvedValueOnce(shown(1));
    expect(await store.load(image)).toBe(kept);
    expect(images.load).toHaveBeenCalledTimes(3);
  });

  it("stops every read, keeps nothing and reads nothing once closed", async () => {
    const { store, changes } = open();
    const pending = deferred<SlideImage>();
    images.load.mockReturnValueOnce(pending.promise);
    const reading = store.load(body());
    store.close();
    expect(signalOf(0).aborted).toBe(true);
    pending.resolve(shown(1));
    expect(await reading).toEqual(withheld("unavailable"));
    expect(changes).toEqual([]);
    expect(await store.load(body())).toEqual(withheld("unavailable"));
    expect(images.load).toHaveBeenCalledTimes(1);
  });

  it("drops a changed record's kept results and reads its reads in flight again, and drops every record's for every", async () => {
    const { store, changes, records } = open();
    const kept = body(record, null, [{ x: 1, y: 1, w: 1, h: 1 }]);
    const reading = body();
    const other = body(otherRecord);
    images.load.mockResolvedValueOnce(shown(1)).mockResolvedValueOnce(shown(2));
    await store.load(kept);
    await store.load(other);
    const before = deferred<SlideImage>();
    images.load.mockReturnValueOnce(before.promise);
    const answer = store.load(reading);
    changes.length = 0;
    records.length = 0;

    // The record changed: its kept result is dropped and the views are told;
    // the other record's stays.
    store.forget(new Set([record]));
    expect(changes).toEqual([[slideImageKey(kept), null]]);
    expect(records).toEqual([record]);
    // Evidence answered the read in flight before the change: it reads
    // again, and the caller is given only the answer after the change.
    images.load.mockResolvedValueOnce(withheld("evidence_quarantined"));
    before.resolve(shown(3));
    expect(await answer).toEqual(withheld("evidence_quarantined"));
    expect(images.load).toHaveBeenCalledTimes(4);
    // The changed record is read again; the other is kept.
    images.load.mockResolvedValueOnce(withheld("evidence_quarantined"));
    expect(await store.load(kept)).toEqual(withheld("evidence_quarantined"));
    images.load.mockResolvedValueOnce(shown(2));
    expect(await store.load(other)).toEqual(shown(2));
    expect(images.load).toHaveBeenCalledTimes(6);

    // Missed changes forget every record.
    changes.length = 0;
    store.forget("every");
    expect(changes).toEqual([
      [slideImageKey(reading), null],
      [slideImageKey(kept), null],
      [slideImageKey(other), null],
    ]);
    images.load.mockResolvedValueOnce(shown(2));
    await store.load(other);
    expect(images.load).toHaveBeenCalledTimes(7);
  });

  it("drops the least recently used images once the PNG bytes it keeps pass its limit", async () => {
    const { store } = open(10);
    const [first, second, third] = [
      { x: 0, y: 0, w: 1, h: 1 },
      { x: 0, y: 0, w: 2, h: 2 },
      { x: 0, y: 0, w: 3, h: 3 },
    ].map((crop) => body(record, crop)) as [ImageBody, ImageBody, ImageBody];
    images.load.mockImplementation(async () => shown(1, 2, 3, 4));
    const a = await store.load(first);
    const b = await store.load(second);
    expect(await store.load(first)).toBe(a);
    const c = await store.load(third);
    expect(await store.load(first)).toBe(a);
    expect(await store.load(third)).toBe(c);
    expect(await store.load(second)).not.toBe(b);
  });
});
