import assert from "node:assert/strict";
import { evidenceViewSchemaId } from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { csrfHeaders } from "../auth/browserSession";
import { createUploadedEvidenceFixture } from "../evidence/fixtures";
import { apiBase } from "../runtime/configuration";
import { publicHttpOperation } from "../transport/publicHttpOperationClient";
import { atJsonOrigin } from "../transport/publicJsonClient";
import { queryViewRows } from "../workbook/query";
import { confidentialImage } from "./confidentialImages";
import { digest } from "./deckBinding";
import { imageBlock } from "./decks";

export async function confidentialEvidence(
  page: Page,
  incident: string,
  format: "png" | "jpeg",
) {
  const fixture = await confidentialImage(format);
  const { source, crop, cover } = fixture;
  const title = "Private " + format;
  const contentType = "image/" + format;
  const row = await createUploadedEvidenceFixture(page, incident, {
    title,
    body: source,
    contentType,
    filename: "private." + format,
    txnPrefix: "secret-" + format,
    collectorPartyText: "Report builder analyst",
  });
  const block = imageBlock(format, row.record_id, source, title);
  assert(block.image);
  block.image.crop = crop;
  block.image.covers = [cover];

  // Re-issue a single-use preview each time. Checking the actual response
  // catches byte changes even if the stored digest and row are untouched.
  async function readOriginal() {
    const headers = await csrfHeaders(page);
    const issued = await publicHttpOperation({
      operationID: "issueEvidencePreviewHandle",
      body: {},
      headers,
      pathParameters: { record_id: row.record_id },
      request: atJsonOrigin(page.request, apiBase),
    });
    assert(issued.ok, "Evidence preview refused");
    const handle = issued.payload.data;
    const url = new URL(handle.href, apiBase);
    assert(
      url.origin === new URL(apiBase).origin &&
        url.pathname.startsWith("/api/v1/evidence-handles/"),
      "Unexpected evidence handle",
    );
    assert.equal(handle.incident_id, incident);
    assert.equal(handle.record_id, row.record_id);
    assert.equal(handle.content_type, contentType);
    assert.equal(handle.size_bytes, source.length);
    assert.equal(handle.sha256, digest(source));
    const response = await page.request
      .get(url.href, { headers, maxRedirects: 0 })
      .catch(() => {
        throw new Error("Evidence preview transport failed");
      });
    try {
      assert.equal(response.status(), 200);
      assert((await response.body()).equals(source), "Evidence source changed");
    } finally {
      await response.dispose();
    }
    return handle.object_blob_id;
  }
  const blob = await readOriginal();
  async function checkOriginal() {
    assert.equal(await readOriginal(), blob);
    const rows = await queryViewRows(page, incident, evidenceViewSchemaId);
    assert.deepEqual(
      rows.find((r) => r.record_id === row.record_id),
      row,
      "Evidence row or version changed",
    );
  }
  return { block, fixture, checkOriginal };
}
