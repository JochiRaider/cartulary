import type { ImageBody } from "@cartulary/slide-kit";
import {
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type {
  EvidencePreviewClient,
  EvidencePreviewHandle,
  EvidencePreviewIssue,
  EvidencePreviewRead,
} from "../../services/evidencePreviewClient";
import { createEvidencePreviewClient } from "../../services/evidencePreviewClient";
import {
  errorEnvelope,
  successEnvelope,
} from "../../testing/workbookFixtureData";
import { sha256Hex } from "../model/sha256";
import { createSlideImageStore } from "./slideImageStore";
import { loadSlideImage } from "./slideImages";

const incidentId = "10000000-0000-4000-8000-000000000001";
const recordId = "20000000-0000-4000-8000-000000000002";
// A handle whose `sha256` is empty names the SHA-256 of the bytes the test's
// client reads.
const handle: EvidencePreviewHandle = {
  recordId,
  incidentId,
  previewKind: "image_inline",
  sha256: "",
  href: "/api/v1/evidence-handles/preview-token",
};

// A PNG's structure with the given grid; the decoder is stubbed.
function pngFile(width: number, height: number, sampleBits = 8) {
  const chunk = (type: string, data: number[]) => [
    0,
    0,
    0,
    data.length,
    ...[...type].map((c) => c.charCodeAt(0)),
    ...data,
    0,
    0,
    0,
    0,
  ];
  const u32 = (v: number) => [
    v >>> 24,
    (v >>> 16) & 255,
    (v >>> 8) & 255,
    v & 255,
  ];
  return Uint8Array.from([
    0x89,
    0x50,
    0x4e,
    0x47,
    0x0d,
    0x0a,
    0x1a,
    0x0a,
    ...chunk("IHDR", [...u32(width), ...u32(height), sampleBits, 6, 0, 0, 0]),
    ...chunk("IEND", []),
  ]);
}

// The file every block is set on unless a test says otherwise.
const file = pngFile(100, 50);
let fileSha256 = "";
beforeAll(async () => {
  fileSha256 = await sha256Hex(file);
});

const image = (overrides: Partial<ImageBody> = {}): ImageBody => ({
  evidence_record_id: recordId,
  file_sha256: fileSha256,
  crop: null,
  covers: [],
  badge: null,
  alt: "",
  caption: "",
  marks: [],
  ...overrides,
});

function previews(
  issue: EvidencePreviewIssue,
  read: EvidencePreviewRead = { kind: "read", bytes: file },
) {
  return {
    issue: vi.fn(async () =>
      issue.kind === "issued" && issue.handle.sha256 === ""
        ? {
            ...issue,
            handle: {
              ...issue.handle,
              sha256:
                read.kind === "read" ? await sha256Hex(read.bytes) : fileSha256,
            },
          }
        : issue,
    ),
    read: vi.fn(async () => read),
  } satisfies EvidencePreviewClient;
}

const encoded = Uint8Array.from([0x89, 0x50, 0x4e, 0x47, 1, 2, 3]);
let decoded: { width: number; height: number };
let canvases: { width: number; height: number; calls: unknown[][] }[];
let decodeOptions: unknown[];

beforeEach(() => {
  decoded = { width: 100, height: 50 };
  canvases = [];
  decodeOptions = [];
  vi.stubGlobal("createImageBitmap", async (_file: Blob, options: unknown) => {
    decodeOptions.push(options);
    return { ...decoded, close: vi.fn() };
  });
  vi.stubGlobal(
    "OffscreenCanvas",
    class {
      readonly calls: unknown[][] = [];
      constructor(
        readonly width: number,
        readonly height: number,
      ) {
        canvases.push(this);
      }
      getContext() {
        const calls = this.calls;
        return {
          set fillStyle(value: string) {
            calls.push(["fillStyle", value]);
          },
          drawImage: (...args: unknown[]) =>
            calls.push(["drawImage", ...args.slice(1)]),
          fillRect: (...args: unknown[]) => calls.push(["fillRect", ...args]),
        };
      }
      async convertToBlob(options: unknown) {
        this.calls.push(["convertToBlob", options]);
        // jsdom's Blob cannot be read back.
        return { arrayBuffer: async () => encoded.slice().buffer };
      }
    },
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

const signal = new AbortController().signal;

describe("image blocks in the builder", () => {
  it("withholds an image of another incident as not found without reading its file", async () => {
    const client = previews({
      kind: "issued",
      handle: { ...handle, incidentId: "other" },
    });
    expect(await loadSlideImage(client, incidentId, image(), signal)).toEqual({
      kind: "withheld",
      reason: "not_found",
    });
    expect(client.issue).toHaveBeenCalledWith(recordId, signal);
    expect(client.read).not.toHaveBeenCalled();
  });

  it("withholds with Evidence's reason when the handle is refused, the preview is not an image or the redemption is refused", async () => {
    const cases: [EvidencePreviewClient, string][] = [
      [
        previews({ kind: "refused", reason: "evidence_quarantined" }),
        "evidence_quarantined",
      ],
      [previews({ kind: "refused", reason: "not_found" }), "not_found"],
      [
        previews({
          kind: "issued",
          handle: { ...handle, previewKind: "pdf_inline" },
        }),
        "unsupported_preview",
      ],
      [
        previews({ kind: "issued", handle: { ...handle, previewKind: null } }),
        "unsupported_preview",
      ],
      [
        previews(
          { kind: "issued", handle },
          { kind: "refused", reason: "blob_missing" },
        ),
        "blob_missing",
      ],
    ];
    for (const [client, reason] of cases)
      expect(await loadSlideImage(client, incidentId, image(), signal)).toEqual(
        { kind: "withheld", reason },
      );
    expect(canvases).toEqual([]);
  });

  it("reports a failed issue or read as unavailable", async () => {
    for (const client of [
      previews({ kind: "failed" }),
      previews({ kind: "issued", handle }, { kind: "failed" }),
    ])
      expect(await loadSlideImage(client, incidentId, image(), signal)).toEqual(
        {
          kind: "withheld",
          reason: "unavailable",
        },
      );
  });

  it("draws the crop of the stored grid and fills each cover inside it with opaque black before encoding a PNG", async () => {
    const shown = await loadSlideImage(
      previews({ kind: "issued", handle }),
      incidentId,
      image({
        // The crop runs past the right edge; only its part inside is kept.
        crop: { x: 60, y: 10, w: 80, h: 30 },
        covers: [
          { x: 50, y: 0, w: 20, h: 20 },
          { x: 0, y: 0, w: 10, h: 10 },
          { x: 70, y: 20, w: 0, h: 5 },
          { x: 90, y: 30, w: 40, h: 40 },
        ],
      }),
      signal,
    );
    expect(shown).toEqual({ kind: "shown", png: encoded });
    expect(decodeOptions).toEqual([{ colorSpaceConversion: "none" }]);
    expect(canvases).toEqual([
      {
        width: 40,
        height: 30,
        calls: [
          ["drawImage", -60, -10],
          ["fillStyle", "#000000"],
          ["fillRect", 0, 0, 10, 10],
          ["fillRect", 30, 20, 10, 10],
          ["convertToBlob", { type: "image/png" }],
        ],
      },
    ]);
  });

  it("withholds files that are not PNG, JPEG or GIF, grids over their pixel or progressive sample bound, and crops that keep no pixel", async () => {
    // A progressive JPEG cut off after its frame header, with one component
    // for each H<<4|V sampling byte.
    const progressive = (width: number, height: number, sampling: number[]) => {
      const frame = [
        ...[8, height >> 8, height & 255, width >> 8, width & 255],
        sampling.length,
        ...sampling.flatMap((value, index) => [index + 1, value, 0]),
      ];
      return Uint8Array.from([
        0xff,
        0xd8,
        0xff,
        0xc2,
        0,
        frame.length + 2,
        ...frame,
        ...[0xff, 0xda, 0, 8, 1, 1, 0, 0, 63, 0],
        ...[0x12, 0xff, 0xd9],
      ]);
    };
    const cases: [Uint8Array, Partial<ImageBody>, string][] = [
      [
        Uint8Array.from([
          0x52, 0x49, 0x46, 0x46, 0, 0, 0, 0, 0x57, 0x45, 0x42, 0x50,
        ]),
        {},
        "unsupported_type",
      ],
      [pngFile(8000, 5001), {}, "too_large"],
      [pngFile(5000, 4001, 16), {}, "too_large"],
      // 30 million samples in a progressive JPEG: one row more is refused.
      [progressive(5000, 2001, [0x11, 0x11, 0x11]), {}, "too_large"],
      [progressive(5000, 4001, [0x22, 0x11, 0x11]), {}, "too_large"],
      [
        progressive(5000, 2000, [0x11, 0x11, 0x11]),
        { crop: { x: 5000, y: 0, w: 10, h: 10 } },
        "crop_outside_image",
      ],
      // At or under its bound, an image reaches the crop check.
      [
        pngFile(5000, 4001),
        { crop: { x: 5000, y: 0, w: 10, h: 10 } },
        "crop_outside_image",
      ],
      [
        pngFile(5000, 4000, 16),
        { crop: { x: 5000, y: 0, w: 10, h: 10 } },
        "crop_outside_image",
      ],
      [
        pngFile(100, 50),
        { crop: { x: 100, y: 0, w: 10, h: 10 } },
        "crop_outside_image",
      ],
      [
        pngFile(100, 50),
        { crop: { x: 0, y: 0, w: 0, h: 10 } },
        "crop_outside_image",
      ],
    ];
    for (const [bytes, overrides, reason] of cases)
      expect(
        await loadSlideImage(
          previews({ kind: "issued", handle }, { kind: "read", bytes }),
          incidentId,
          // Each block is set on the file it reads.
          image({ file_sha256: await sha256Hex(bytes), ...overrides }),
          signal,
        ),
      ).toEqual({ kind: "withheld", reason });
    expect(canvases).toEqual([]);
  });

  it("withholds a replaced file with its new SHA-256, a file Evidence names no SHA-256 for, and bytes that are not the file the handle names", async () => {
    // The crop, covers and marks were set on another file of the record.
    const set = "f".repeat(64);
    expect(
      await loadSlideImage(
        previews({ kind: "issued", handle }),
        incidentId,
        image({ file_sha256: set }),
        signal,
      ),
    ).toEqual({
      kind: "withheld",
      reason: "file_changed",
      fileSha256,
    });
    const unnamed = previews({
      kind: "issued",
      handle: { ...handle, sha256: null },
    });
    expect(await loadSlideImage(unnamed, incidentId, image(), signal)).toEqual({
      kind: "withheld",
      reason: "file_unverified",
    });
    expect(unnamed.read).not.toHaveBeenCalled();
    expect(
      await loadSlideImage(
        previews(
          {
            kind: "issued",
            handle: { ...handle, sha256: fileSha256 },
          },
          { kind: "read", bytes: pngFile(100, 51) },
        ),
        incidentId,
        image(),
        signal,
      ),
    ).toEqual({ kind: "withheld", reason: "evidence_inconsistent" });
    expect(canvases).toEqual([]);
  });

  it("withholds a picture whose decoded size differs from its stored grid, as a turned picture would", async () => {
    decoded = { width: 50, height: 100 };
    expect(
      await loadSlideImage(
        previews({ kind: "issued", handle }),
        incidentId,
        image(),
        signal,
      ),
    ).toEqual({ kind: "withheld", reason: "unsupported_type" });
    expect(canvases).toEqual([]);
  });
});

function handleData(overrides: Record<string, unknown> = {}) {
  return {
    incident_id: incidentId,
    record_id: recordId,
    object_blob_id: "00000000-0000-4000-8000-000000003001",
    handle_kind: "preview",
    href: "/api/v1/evidence-handles/preview-token?disposition=inline",
    method: "GET",
    expires_at: "2026-12-17T12:05:00Z",
    single_use: false,
    media_class: "image",
    filename: "screen.png",
    preview_kind: "image_inline",
    disposition: "inline",
    content_type: "image/png",
    size_bytes: 3,
    sha256: null,
    evidence_lifecycle_state: "available",
    upload_state: "available",
    ...overrides,
  };
}

it("drops the shared source on revoked redemption and requires fresh bytes", async () => {
  const issue = () => successEnvelope(handleData({ sha256: fileSha256 }));
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(issue())
    .mockResolvedValueOnce(new Response(file))
    .mockResolvedValueOnce(issue())
    .mockResolvedValueOnce(errorEnvelope("handle_expired", 410))
    .mockResolvedValueOnce(issue())
    .mockResolvedValueOnce(errorEnvelope("handle_not_found_or_revoked", 404))
    .mockResolvedValueOnce(issue())
    .mockResolvedValueOnce(new Response(file));
  vi.stubGlobal("fetch", fetch);
  const report = vi.fn();
  const store = createSlideImageStore({
    previews: createEvidencePreviewClient(undefined, () => report),
    incidentId,
  });
  const changed = vi.fn();
  store.subscribe(changed);
  expect((await store.load(image())).kind).toBe("shown");
  expect(await store.preview(recordId, signal)).toMatchObject({
    reason: "unavailable",
  });
  expect(store.size(image())).toEqual(decoded);
  expect(await store.preview(recordId, signal)).toMatchObject({
    reason: "handle_not_found_or_revoked",
  });
  expect(store.size(image())).toBeNull();
  expect(changed).toHaveBeenLastCalledWith(expect.any(String), null, recordId);
  expect(report).not.toHaveBeenCalled();
  expect((await store.load(image())).kind).toBe("shown");
  expect(fetch).toHaveBeenCalledTimes(8);
  store.close();
});

it("retires a superseded digest first observed by selection, preview or paint", async () => {
  const nextFile = pngFile(80, 60);
  const next = await sha256Hex(nextFile);
  // A stale block names X, an early paint sees A and a later choice sees B.
  for (const olderFirst of [true, false])
    for (const operation of ["selection", "preview"]) {
      const approved = (sha256: string) =>
        ({ kind: "issued", handle: { ...handle, sha256 } }) as const;
      const client = previews(approved(next), {
        kind: "read",
        bytes: nextFile,
      });
      const store = createSlideImageStore({ incidentId, previews: client });
      const offers: string[] = [];
      store.onInvalidate((_, __, ___, replacement) => {
        if (replacement) offers.push(replacement);
      });
      let paint!: () => void;
      let select!: () => void;
      client.issue
        .mockImplementationOnce(
          () =>
            new Promise((resolve) => {
              paint = () => resolve(approved(fileSha256));
            }),
        )
        .mockImplementationOnce(
          () =>
            new Promise((resolve) => {
              select = () => resolve(approved(next));
            }),
        );
      const stale = image({ file_sha256: "d".repeat(64) });
      const old = store.load(stale);
      const choice =
        operation === "selection"
          ? store.currentFile(recordId)
          : store.preview(recordId, signal);
      if (olderFirst) {
        paint();
        await old;
      }
      select();
      expect(await choice).toMatchObject({
        kind: operation === "selection" ? "file" : "stored",
        sha256: next,
      });
      if (!olderFirst) {
        paint();
        await old;
      }
      expect(offers.at(-1)).toBe(next);
      expect(store.size(image())).toBeNull();
      expect(await store.load(stale)).toMatchObject({
        reason: "file_changed",
        fileSha256: next,
      });
      store.close();
    }
  for (const operation of ["selection", "preview", "paint", "grid"]) {
    decoded = { width: 100, height: 50 };
    const client = previews({
      kind: "issued",
      handle: { ...handle, sha256: fileSha256 },
    });
    const store = createSlideImageStore({ incidentId, previews: client });
    const changes = vi.fn();
    store.subscribe(changes);
    const old = store.load(image());
    let finish!: () => void;
    const current = {
      kind: "issued",
      handle: { ...handle, sha256: next },
    } as const;
    client.issue.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          finish = () => resolve(current);
        }),
    );
    const replacement = image({ file_sha256: next });
    const pending =
      operation === "selection"
        ? store.currentFile(recordId)
        : operation === "preview"
          ? store.preview(recordId, signal)
          : operation === "paint"
            ? store.load(replacement)
            : store.grid(recordId, next, signal);
    expect((await old).kind).toBe("shown");
    expect(store.size(image())).toEqual(decoded);
    decoded = { width: 80, height: 60 };
    client.issue.mockResolvedValue(current);
    client.read.mockResolvedValue({ kind: "read", bytes: nextFile });
    finish();
    expect(await pending).toMatchObject(
      operation === "selection"
        ? { kind: "file", sha256: next }
        : operation === "preview"
          ? { kind: "stored", sha256: next }
          : operation === "paint"
            ? { kind: "shown" }
            : decoded,
    );
    expect(store.size(image())).toBeNull();
    expect(changes).toHaveBeenCalledWith(expect.any(String), null, recordId);
    expect(await store.load(image())).toMatchObject({
      reason: "file_changed",
      fileSha256: next,
    });
    store.close();
  }
  for (const operation of ["grid", "paint"]) {
    const client = previews(
      { kind: "issued", handle: { ...handle, sha256: next } },
      { kind: "read", bytes: nextFile },
    );
    const store = createSlideImageStore({ incidentId, previews: client });
    let finish!: () => void;
    client.issue.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          finish = () =>
            resolve({
              kind: "issued",
              handle: { ...handle, sha256: fileSha256 },
            });
        }),
    );
    const late =
      operation === "grid"
        ? store.grid(recordId, fileSha256, signal)
        : store.load(image());
    const replacement = image({ file_sha256: next });
    decoded = { width: 80, height: 60 };
    expect((await store.load(replacement)).kind).toBe("shown");
    finish();
    await late;
    expect(store.size(replacement)).toEqual(decoded);
    expect(client.read).toHaveBeenCalledTimes(1);
    store.close();
    decoded = { width: 100, height: 50 };
  }
  for (const operation of ["selection", "preview", "paint"]) {
    const client = previews({
      kind: "issued",
      handle: { ...handle, sha256: fileSha256 },
    });
    const store = createSlideImageStore({ incidentId, previews: client });
    await store.load(image());
    await store.grid(recordId, fileSha256, signal);
    const invalidated = vi.fn();
    store.onInvalidate((affected) =>
      invalidated(affected(recordId, fileSha256), affected(recordId, next)),
    );
    const changes = vi.fn();
    store.subscribe(changes);
    let finish!: () => void;
    client.issue.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          finish = () =>
            resolve({
              kind: "issued",
              handle: { ...handle, sha256: fileSha256 },
            });
        }),
    );
    const stale = store.currentFile(recordId);
    client.issue.mockResolvedValue({
      kind: "issued",
      handle: { ...handle, sha256: next },
    });
    client.read.mockResolvedValue({ kind: "read", bytes: nextFile });
    const replacement = image({ file_sha256: next });
    decoded = { width: 80, height: 60 };
    if (operation === "selection")
      expect(await store.currentFile(recordId)).toEqual({
        kind: "file",
        sha256: next,
      });
    else if (operation === "preview")
      expect(await store.preview(recordId, signal)).toMatchObject({
        kind: "stored",
        sha256: next,
      });
    else expect((await store.load(replacement)).kind).toBe("shown");
    finish();
    expect(await stale).toMatchObject({
      kind: "withheld",
      reason: "unavailable",
    });
    expect(store.size(image())).toBeNull();
    expect(changes).toHaveBeenCalledWith(expect.any(String), null, recordId);
    expect(invalidated).toHaveBeenCalledWith(true, false);
    expect((await store.load(replacement)).kind).toBe("shown");
    expect(await store.load(image())).toMatchObject({
      reason: "file_changed",
      fileSha256: next,
    });
    expect(invalidated).toHaveBeenCalledTimes(1);
    expect(store.size(replacement)).toEqual(decoded);
    store.close();
    decoded = { width: 100, height: 50 };
  }
});

it("asks Evidence for every paint and shares only verified sources within its byte limit", async () => {
  let issues = 0;
  let redeems = 0;
  let hold: Promise<void> | undefined;
  let digest = fileSha256;
  let kind = "image_inline";
  vi.stubGlobal("fetch", async (url: string, init: RequestInit) => {
    if (init.method === "POST") {
      issues++;
      if (hold !== undefined) await hold;
      return successEnvelope(
        handleData({
          record_id: url.split("/").at(-2),
          sha256: digest,
          preview_kind: kind,
        }),
      );
    }
    redeems++;
    return new Response(file);
  });
  const store = createSlideImageStore({
    previews: createEvidencePreviewClient("/base"),
    incidentId,
    sourceByteLimit: 2 * file.byteLength,
  });
  const area = { x: 0, y: 0, w: 10, h: 10 };
  for (const body of [
    image(),
    image({ crop: area }),
    image({ covers: [area] }),
    image(),
  ]) {
    expect((await store.load(body)).kind).toBe("shown");
  }
  const selected = new AbortController();
  expect(await store.grid(recordId, fileSha256, selected.signal)).toEqual({
    kind: "grid",
    ...decoded,
  });
  expect([issues, redeems]).toEqual([4, 1]);
  const decodes = decodeOptions.length;
  await store.load(image({ crop: area }));
  await store.load(image({ covers: [area] }));
  expect(decodeOptions).toHaveLength(decodes);
  selected.abort();
  await store.load(image());
  expect(decodeOptions).toHaveLength(decodes + 1);
  expect([issues, redeems]).toEqual([7, 1]);
  issues = 0;
  store.forget(new Set([recordId]));
  await store.load(image());
  expect([issues, redeems]).toEqual([1, 2]);
  digest = "b".repeat(64);
  expect(await store.load(image())).toMatchObject({ reason: "file_changed" });
  digest = fileSha256;
  await store.load(image());
  expect([issues, redeems]).toEqual([3, 3]);
  kind = "pdf_inline";
  expect(await store.load(image())).toMatchObject({
    reason: "unsupported_preview",
  });
  kind = "image_inline";
  await store.load(image());
  expect([issues, redeems]).toEqual([5, 4]);
  const other = image({ evidence_record_id: recordId.slice(0, -1) + "3" });
  const third = image({ evidence_record_id: recordId.slice(0, -1) + "4" });
  for (const body of [other, image(), third, image(), other])
    await store.load(body);
  expect([issues, redeems]).toEqual([10, 7]);
  // Evict the source, leaving the painted picture on the slide. A new
  // grid request can now be the first reader to see a withdrawal.
  await store.load(third);
  expect(store.size(image())).toBeNull();
  const invalidated: string[] = [];
  store.onInvalidate((affected, reason) => {
    if (affected(recordId, fileSha256)) invalidated.push(reason);
    if (reason === "withheld")
      expect(affected(other.evidence_record_id, fileSha256)).toBe(false);
  });
  kind = "pdf_inline";
  expect(await store.grid(recordId, fileSha256, signal)).toMatchObject({
    kind: "withheld",
    reason: "unsupported_preview",
  });
  expect(invalidated).toEqual(["withheld"]);

  kind = "image_inline";
  const selection = new AbortController();
  await store.grid(recordId, fileSha256, selection.signal);
  await store.load(other);
  await store.load(third);
  // Another block still names a retired digest on this same record.
  // Its refusal must leave the current selected grid and bitmap intact.
  const stale = image({ file_sha256: "c".repeat(64) });
  expect(await store.load(stale)).toMatchObject({
    reason: "file_changed",
    fileSha256,
  });
  expect(store.size(image())).toEqual(decoded);
  const before = {
    redeems,
    decodes: decodeOptions.length,
    paints: canvases.length,
    issues,
  };
  let approve!: () => void;
  hold = new Promise<void>((resolve) => {
    approve = resolve;
  });
  const repaint = store.load(image({ crop: area, covers: [area] }));
  expect(store.size(image())).toEqual(decoded);
  expect(canvases).toHaveLength(before.paints);
  approve();
  expect((await repaint).kind).toBe("shown");
  expect(issues).toBe(before.issues + 1);
  expect(redeems).toBe(before.redeems);
  expect(decodeOptions).toHaveLength(before.decodes);
  expect(canvases.at(-1)?.calls).toContainEqual(["fillRect", 0, 0, 10, 10]);
  selection.abort();
  expect(store.size(image())).toBeNull();
  await store.grid(recordId, fileSha256, signal);
  kind = "pdf_inline";
  expect(await store.load(image())).toMatchObject({
    reason: "unsupported_preview",
  });
  expect(store.size(image())).toBeNull();
  store.close();

  // A picker redemption can be the first consumer to discover quarantine.
  const client = previews({ kind: "issued", handle });
  const shared = createSlideImageStore({ incidentId, previews: client });
  const changed = vi.fn();
  shared.subscribe(changed);
  expect((await shared.load(image())).kind).toBe("shown");
  client.read.mockResolvedValueOnce({
    kind: "refused",
    reason: "evidence_quarantined",
  });
  expect(await shared.preview(recordId, signal)).toMatchObject({
    reason: "evidence_quarantined",
  });
  expect(shared.size(image())).toBeNull();
  expect(changed).toHaveBeenLastCalledWith(expect.any(String), null, recordId);
  const pending = shared.currentFile(recordId);
  shared.withhold(recordId, "evidence_quarantined");
  expect(await pending).toEqual({ kind: "withheld", reason: "unavailable" });
  shared.close();
});

it("cancels the last source redemption when the paint is abandoned", async () => {
  const caller = new AbortController();
  let aborted = false;
  const store = createSlideImageStore({
    incidentId,
    previews: {
      ...previews({ kind: "issued", handle }),
      read: async (_, signal) => {
        caller.abort();
        aborted = signal.aborted;
        return { kind: "read", bytes: file };
      },
    },
  });
  await store.load(image(), { signal: caller.signal });
  expect(aborted).toBe(true);
  expect(store.size(image())).toBeNull();
  store.close();
});

it("fences both redemption orders after withdrawal across paints previews and grids", async () => {
  const other = pngFile(80, 60);
  const next = await sha256Hex(other);
  const signal = new AbortController().signal;
  for (const consumer of ["paint", "preview", "grid"])
    for (const olderFirst of [true, false]) {
      const client = previews(
        { kind: "issued", handle: { ...handle, sha256: next } },
        { kind: "read", bytes: other },
      );
      client.issue.mockResolvedValueOnce({
        kind: "issued",
        handle: { ...handle, sha256: fileSha256 },
      });
      const store = createSlideImageStore({ incidentId, previews: client });
      store.withhold(recordId, "evidence_quarantined");
      const seen: string[] = [];
      store.onInvalidate((_match, _why, _reason, replacement) => {
        if (replacement) seen.push(replacement);
      });
      const start = (bytes: Uint8Array) => {
        let finish!: () => void;
        const began = new Promise<void>((started) =>
          client.read.mockImplementationOnce(
            () =>
              new Promise((resolve) => {
                finish = () => resolve({ kind: "read", bytes });
                started();
              }),
          ),
        );
        return { began, finish: () => finish() };
      };
      const first = start(file);
      const old =
        consumer === "paint"
          ? store.load(image())
          : consumer === "grid"
            ? store.grid(recordId, fileSha256, signal)
            : store.preview(recordId, signal);
      await first.began;
      const second = start(other);
      const fresh = store.preview(recordId, signal);
      await second.began;
      if (olderFirst) {
        first.finish();
        expect((await old).kind).toBe("withheld");
        expect(store.size(image())).toBeNull();
        expect(seen).not.toContain(fileSha256);
      }
      second.finish();
      expect(await fresh).toMatchObject({ kind: "stored", sha256: next });
      first.finish();
      expect((await old).kind).toBe("withheld");
      expect(store.size(image())).toBeNull();
      expect(seen).toEqual([next]);
      store.close();
    }
});
