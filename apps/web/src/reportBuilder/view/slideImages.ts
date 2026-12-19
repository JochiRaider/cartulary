// Image blocks in the builder (Report Composition REQ-RC-120 to REQ-RC-122 and
// REQ-RC-126; Core 04 REQ-04-046f and REQ-04-046g). An image is read only
// through Evidence's preview of its record and only from the deck's own
// incident, decoded in its stored pixel grid, and cropped and covered on a
// canvas as the export does it (internal/modules/reportcomposition/deckimage).
// The slide receives only the PNG of the result, never the original. A block
// is drawn only over the file its crop, covers and marks were set on, which
// its `file_sha256` names (REQ-RC-120).

import type { Area, ImageBody } from "@cartulary/slide-kit";

import type {
  EvidencePreviewClient,
  EvidencePreviewHandle,
  EvidencePreviewRefusal,
} from "../../services/evidencePreviewClient";
import { sha256Hex } from "../model/sha256";
import { decode } from "./decodeImage";
import { readStoredImage, type StoredImage } from "./storedImage";

export interface SelectedImage {
  readonly kind: "selected";
  readonly image: Pick<StoredImage, "width" | "height">;
  readonly bitmap: Promise<ImageBitmap>;
}

/** The paint path depends only on the verified bytes and selected bitmap. */
interface ImageSources {
  beginApproval(record: string): (digest: string) => boolean;
  read(
    handle: EvidencePreviewHandle & { sha256: string },
    signal: AbortSignal,
  ): Promise<EvidenceImage | SelectedImage>;
}

export type WithheldImageReason =
  // Evidence's refusal; a record of another incident is one that is not found.
  | EvidencePreviewRefusal
  // The export's image reasons (REQ-RC-123).
  | "unsupported_type"
  | "too_large"
  | "crop_outside_image"
  // The record's file is not the one the block's crop, covers and marks were
  // set on: it was replaced since (REQ-RC-120).
  | "file_changed"
  // Evidence names no SHA-256 for the file, so nothing tells whether it is
  // the block's file.
  | "file_unverified"
  // Evidence or the network did not answer; the image is asked for again.
  | "temporary"
  | "unavailable";

export type SlideImage =
  | { readonly kind: "shown"; readonly png: Uint8Array }
  | {
      readonly kind: "withheld";
      readonly reason: Exclude<WithheldImageReason, "file_changed">;
    }
  // The current file's SHA-256, which `Use the new file` gives the block.
  | {
      readonly kind: "withheld";
      readonly reason: "file_changed";
      readonly fileSha256: string;
    };

// Table 13-A: a source image declares at most 40 million pixels, or 20
// million with 16-bit samples, so its decoded pixels stay within 160 MB; a
// progressive JPEG declares at most 30 million samples.
const maxImagePixels = { 8: 40_000_000, 16: 20_000_000 } as const;
const maxProgressiveSamples = 30_000_000;

const withheld = (reason: Exclude<WithheldImageReason, "file_changed">) =>
  ({ kind: "withheld", reason }) as const;

// An area cut to a rectangle; null when nothing is left. Areas with no width
// or height keep nothing, as in the export.
function clip(area: Area, within: Area): Area | null {
  const left = Math.max(area.x, within.x);
  const top = Math.max(area.y, within.y);
  const right = Math.min(area.x + area.w, within.x + within.w);
  const bottom = Math.min(area.y + area.h, within.y + within.h);
  return area.w < 1 || area.h < 1 || left >= right || top >= bottom
    ? null
    : { x: left, y: top, w: right - left, h: bottom - top };
}

async function paint(
  source: SelectedImage | Extract<EvidenceImage, { kind: "stored" }>,
  kept: Area,
  covers: readonly Area[],
): Promise<Uint8Array | null> {
  let bitmap: ImageBitmap;
  try {
    bitmap = await (source.kind === "selected"
      ? source.bitmap
      : decode(source.image));
  } catch {
    return null;
  }
  try {
    // A decoder that turned the picture would change its grid.
    if (
      bitmap.width !== source.image.width ||
      bitmap.height !== source.image.height
    )
      return null;
    const canvas = new OffscreenCanvas(kept.w, kept.h);
    const context = canvas.getContext("2d");
    if (!context) return null;
    context.drawImage(bitmap, -kept.x, -kept.y);
    context.fillStyle = "#000000";
    for (const cover of covers) {
      const area = clip(cover, kept);
      if (area)
        context.fillRect(area.x - kept.x, area.y - kept.y, area.w, area.h);
    }
    const png = await canvas.convertToBlob({ type: "image/png" });
    return new Uint8Array(await png.arrayBuffer());
  } finally {
    if (source.kind === "stored") bitmap.close();
  }
}

/** A record's file read as every builder image is, before crop and covers. */
export type EvidenceImage =
  | {
      readonly kind: "stored";
      readonly image: StoredImage;
      // The SHA-256 Evidence names for the file, which its bytes have.
      readonly sha256: string;
    }
  | {
      readonly kind: "withheld";
      readonly reason: Exclude<WithheldImageReason, "file_changed">;
    };

/** Validate the Evidence decision before any consumer observes the digest. */
export async function approveImage(
  previews: EvidencePreviewClient,
  incidentId: string,
  recordId: string,
  signal: AbortSignal,
) {
  const issued = await previews.issue(recordId, signal);
  if (issued.kind === "temporary") return withheld("temporary");
  if (issued.kind === "failed") return withheld("unavailable");
  if (issued.kind === "refused") return withheld(issued.reason);
  // A preview handle is not scoped to an incident (REQ-RC-121).
  if (
    issued.handle.incidentId !== incidentId ||
    issued.handle.recordId !== recordId
  )
    return withheld("not_found");
  if (issued.handle.previewKind !== "image_inline")
    return withheld("unsupported_preview");
  const sha256 = issued.handle.sha256;
  if (sha256 === null) return withheld("file_unverified");
  return { kind: "approved", handle: { ...issued.handle, sha256 } } as const;
}

export async function redeem(
  previews: EvidencePreviewClient,
  handle: EvidencePreviewHandle & { sha256: string },
  signal: AbortSignal,
): Promise<EvidenceImage> {
  const { sha256 } = handle;
  const read = await previews.read(handle, signal);
  if (read.kind === "temporary") return withheld("temporary");
  if (read.kind === "failed") return withheld("unavailable");
  if (read.kind === "refused") return withheld(read.reason);
  // Bytes that are not the file the handle names are not shown.
  if ((await sha256Hex(read.bytes)) !== sha256)
    return withheld("evidence_inconsistent");
  const stored = readStoredImage(read.bytes);
  if (!stored) return withheld("unsupported_type");
  if (
    stored.width * stored.height > maxImagePixels[stored.sampleBits] ||
    (stored.progressiveSamples ?? 0) > maxProgressiveSamples
  )
    return withheld("too_large");
  return { kind: "stored", image: stored, sha256 };
}

export async function readBlockSource(
  previews: EvidencePreviewClient,
  incidentId: string,
  recordId: string,
  digest: string,
  signal: AbortSignal,
  sources?: ImageSources,
): Promise<
  EvidenceImage | SelectedImage | Extract<SlideImage, { kind: "withheld" }>
> {
  const current = sources?.beginApproval(recordId);
  const decision = await approveImage(previews, incidentId, recordId, signal);
  if (decision.kind === "withheld") return decision;
  if (signal.aborted) return withheld("unavailable");
  const { handle } = decision;
  if (current && !current(handle.sha256)) return withheld("unavailable");
  if (handle.sha256 !== digest)
    return {
      kind: "withheld",
      reason: "file_changed",
      fileSha256: handle.sha256,
    };
  return sources
    ? await sources.read(handle, signal)
    : await redeem(previews, handle, signal);
}

export async function loadSlideImage(
  previews: EvidencePreviewClient,
  incidentId: string,
  image: ImageBody,
  signal: AbortSignal,
  sources?: ImageSources,
): Promise<SlideImage> {
  const read = await readBlockSource(
    previews,
    incidentId,
    image.evidence_record_id,
    image.file_sha256,
    signal,
    sources,
  );
  if (read.kind === "withheld") return read;
  const stored = read.image;
  const whole = { x: 0, y: 0, w: stored.width, h: stored.height };
  const kept = image.crop ? clip(image.crop, whole) : whole;
  if (!kept) return withheld("crop_outside_image");
  const png = await paint(read, kept, image.covers);
  return png ? { kind: "shown", png } : withheld("unsupported_type");
}
