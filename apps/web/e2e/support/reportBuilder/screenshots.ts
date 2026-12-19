// A screenshot an analyst would put on a slide: a real PNG file, uploaded as
// Evidence the way the product stores one, so Evidence previews it inline and
// the builder's picker offers it.

import { crc32, deflateSync } from "node:zlib";
import { evidenceViewSchemaId } from "@cartulary/view-contracts";
import { expect, type Page } from "@playwright/test";

import { csrfHeaders } from "../auth/browserSession";
import { createUploadedEvidenceFixture } from "../evidence/fixtures";
import {
  createAndUploadObjectBlob,
  verifyUploadedObjectBlob,
} from "../evidence/uploads";
import { apiBase } from "../runtime/configuration";
import { uniqueTxn } from "../runtime/fixtureIdentity";
import {
  publicHttpOperation,
  publicHttpOperationFailure,
} from "../transport/publicHttpOperationClient";
import { atJsonOrigin } from "../transport/publicJsonClient";
import { queryViewRows } from "../workbook/query";

const signature = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);

// Four bands of colour, so a crop visibly keeps part of the picture.
const bands: readonly (readonly [number, number, number])[] = [
  [0x1f, 0x4e, 0x79],
  [0xe8, 0xf1, 0xf8],
  [0xc0, 0x39, 0x2b],
  [0xf4, 0xd0, 0x3f],
];

function pngChunk(type: string, data: Buffer) {
  const length = Buffer.alloc(4);
  length.writeUInt32BE(data.length);
  const body = Buffer.concat([Buffer.from(type, "latin1"), data]);
  const checksum = Buffer.alloc(4);
  checksum.writeUInt32BE(crc32(body));
  return Buffer.concat([length, body, checksum]);
}

/** The colour of a screenshot's secret area, used nowhere else. */
export const secretColour: readonly [number, number, number] = [13, 37, 201];

/** The first band's colour, which every screenshot shows at its left. */
export const firstBandColour = bands[0] as readonly [number, number, number];

/**
 * A truecolour PNG of `width` by `height` pixels in vertical bands, with
 * `secret`, if given, painted in the secret colour.
 */
export function screenshotPNG(
  width: number,
  height: number,
  secret?: {
    readonly x: number;
    readonly y: number;
    readonly w: number;
    readonly h: number;
  },
): Buffer {
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width, 0);
  header.writeUInt32BE(height, 4);
  header.writeUInt8(8, 8); // bits per sample
  header.writeUInt8(2, 9); // truecolour; compression, filter and interlace 0
  const row = Buffer.alloc(1 + width * 3); // filter type 0, then RGB
  for (let x = 0; x < width; x += 1) {
    const band = bands[Math.floor((x * bands.length) / width)] ?? [0, 0, 0];
    row.set(band, 1 + x * 3);
  }
  const pixels = Buffer.concat(
    Array.from({ length: height }, (_, y) => {
      if (secret === undefined || y < secret.y || y >= secret.y + secret.h)
        return row;
      const painted = Buffer.from(row);
      for (let x = secret.x; x < secret.x + secret.w; x += 1)
        painted.set(secretColour, 1 + x * 3);
      return painted;
    }),
  );
  return Buffer.concat([
    signature,
    pngChunk("IHDR", header),
    pngChunk("IDAT", deflateSync(pixels)),
    pngChunk("IEND", Buffer.alloc(0)),
  ]);
}

/**
 * Uploads `png` as an available Evidence record of the incident and returns
 * its record ID.
 */
export async function uploadScreenshot(
  page: Page,
  incidentId: string,
  options: {
    readonly title: string;
    readonly filename: string;
    readonly png: Buffer;
  },
): Promise<string> {
  const row = await createUploadedEvidenceFixture(page, incidentId, {
    txnPrefix: "report-builder-screenshot",
    collectorPartyText: "Report builder analyst",
    title: options.title,
    filename: options.filename,
    contentType: "image/png",
    body: options.png,
  });
  return row.record_id;
}

const evidenceRow = async (
  page: Page,
  incidentId: string,
  recordId: string,
) => {
  const row = (
    await queryViewRows(page, incidentId, evidenceViewSchemaId)
  ).find((candidate) => candidate.record_id === recordId);
  if (row === undefined) throw new Error(`missing evidence row ${recordId}`);
  return row;
};

const cellText = (
  row: { readonly cells: Record<string, unknown> },
  field: string,
) => {
  const cell = row.cells[field];
  return cell !== null && typeof cell === "object" && "value" in cell
    ? (cell as { value: unknown }).value
    : undefined;
};

/**
 * Attaches `png` to a screenshot's evidence record in place of its file, as
 * Evidence lets an editor replace a file, and waits until Evidence offers
 * the record's file again.
 */
export async function replaceScreenshotFile(
  page: Page,
  incidentId: string,
  recordId: string,
  options: { readonly filename: string; readonly png: Buffer },
) {
  const row = await evidenceRow(page, incidentId, recordId);
  const blob = await createAndUploadObjectBlob(page, {
    body: options.png,
    clientTxnId: uniqueTxn("report-builder-replace-blob"),
    contentType: "image/png",
    filename: options.filename,
    incidentId,
  });
  await verifyUploadedObjectBlob(
    page,
    blob.object_blob_id,
    uniqueTxn("report-builder-replace-verify"),
  );
  const attach = await publicHttpOperation({
    body: {
      base_row_version: row.row_version,
      client_txn_id: uniqueTxn("report-builder-replace-attach"),
      object_blob_id: blob.object_blob_id,
    },
    headers: await csrfHeaders(page),
    operationID: "attachBlobToEvidenceRecord",
    pathParameters: { record_id: recordId },
    request: atJsonOrigin(page.request, apiBase),
  });
  if (!attach.ok)
    throw new Error(
      publicHttpOperationFailure(
        "attachBlobToEvidenceRecord",
        attach.status,
        attach.payload,
      ),
    );
  await expect
    .poll(
      async () => {
        const now = await evidenceRow(page, incidentId, recordId);
        return [
          cellText(now, "evidence.lifecycle_state"),
          cellText(now, "evidence.upload_state"),
        ];
      },
      { timeout: 30_000 },
    )
    .toEqual(["available", "available"]);
}
