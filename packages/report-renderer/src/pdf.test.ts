import { PDFDocument, PDFName, PDFString } from "pdf-lib";
import { describe, expect, it } from "vitest";

import { normalizeDeckPDF, normalizeRenderedPDF } from "./pdf.ts";

const binding = {
  admittedAt: "2026-10-14T01:02:03.123456Z",
  identitySHA256: "a".repeat(64),
  expectedPages: 2,
};

async function examplePDF(date: string) {
  const document = await PDFDocument.create();
  document.addPage([1920, 1080]).drawText("Cartulary rendered page one");
  document.addPage([1920, 1080]).drawText("Cartulary rendered page two");
  document.setCreationDate(new Date(date));
  document.setModificationDate(new Date(date));
  return document.save();
}

describe("rendered PDF admission", () => {
  it("normalizes wall-clock metadata while retaining real pages and content", async () => {
    const first = await normalizeRenderedPDF(
      await examplePDF("2026-10-14T10:00:00Z"),
      binding,
    );
    const second = await normalizeRenderedPDF(
      await examplePDF("2026-10-15T10:00:00Z"),
      binding,
    );
    expect(first).toEqual(second);
    const document = await PDFDocument.load(first, { updateMetadata: false });
    expect(document.getPageCount()).toBe(2);
    expect(document.getCreationDate()?.toISOString()).toBe(
      "2026-10-14T01:02:03.000Z",
    );
    expect(document.getModificationDate()?.toISOString()).toBe(
      "2026-10-14T01:02:03.000Z",
    );
    expect(document.context.trailerInfo.ID?.toString()).toContain(
      binding.identitySHA256,
    );
    expect(document.getPage(0).node.Contents()).toBeDefined();
  });

  it("rejects placeholder PDF bytes and incorrect click page counts", async () => {
    await expect(
      normalizeRenderedPDF(
        new TextEncoder().encode("%PDF-1.4\nplaceholder\n%%EOF\n"),
        binding,
      ),
    ).rejects.toMatchObject({ reasonCode: "invalid_rendered_pdf" });
    await expect(
      normalizeRenderedPDF(await examplePDF(binding.admittedAt), {
        ...binding,
        expectedPages: 3,
      }),
    ).rejects.toMatchObject({ reasonCode: "click_export_page_count_mismatch" });
  });

  it("rejects invalid admission bindings before interpreting output", async () => {
    const bytes = await examplePDF(binding.admittedAt);
    for (const changed of [
      { admittedAt: "now" },
      { admittedAt: "2026-02-30T01:02:03Z" },
      { admittedAt: "2026-10-14T01:02:03+01:00" },
      { identitySHA256: "missing" },
      { expectedPages: 0 },
      { expectedPages: 1.5 },
    ]) {
      await expect(
        normalizeRenderedPDF(bytes, { ...binding, ...changed }),
      ).rejects.toMatchObject({
        reasonCode: "invalid_pdf_binding",
      });
    }
  });
});

const deckBinding = { expectedPages: 2, documentSHA256: "b".repeat(64) };

describe("deck PDF admission", () => {
  it("removes the dates, names the document digest as the file identifier and refuses a wrong page count", async () => {
    const first = await normalizeDeckPDF(
      await examplePDF("2026-10-14T10:00:00Z"),
      deckBinding,
    );
    const second = await normalizeDeckPDF(
      await examplePDF("2026-10-15T10:00:00Z"),
      deckBinding,
    );
    expect(first).toEqual(second);
    const document = await PDFDocument.load(first, { updateMetadata: false });
    expect(document.getPageCount()).toBe(2);
    expect(document.getCreationDate()).toBeUndefined();
    expect(document.getModificationDate()).toBeUndefined();
    expect(document.context.trailerInfo.ID?.toString()).toBe(
      `[ <${deckBinding.documentSHA256}> <${deckBinding.documentSHA256}> ]`,
    );
    await expect(
      normalizeDeckPDF(await examplePDF("2026-10-14T10:00:00Z"), {
        ...deckBinding,
        expectedPages: 3,
      }),
    ).rejects.toMatchObject({ reasonCode: "deck_page_count_mismatch" });
    await expect(
      normalizeDeckPDF(
        new TextEncoder().encode("%PDF-1.4\nplaceholder\n%%EOF\n"),
        deckBinding,
      ),
    ).rejects.toMatchObject({ reasonCode: "invalid_rendered_pdf" });
    for (const changed of [
      { documentSHA256: "B".repeat(64) },
      { documentSHA256: "missing" },
      { expectedPages: 0 },
      { expectedPages: 1.5 },
    ])
      await expect(
        normalizeDeckPDF(first, { ...deckBinding, ...changed }),
      ).rejects.toMatchObject({ reasonCode: "invalid_pdf_binding" });
  });

  it("refuses scripts, embedded files and actions that open an address but not those words in page text", async () => {
    const hostile = async (
      change: (document: PDFDocument) => void,
    ): Promise<Uint8Array> => {
      const document = await PDFDocument.create();
      document
        .addPage([960, 540])
        .drawText("URI JavaScript /JS /Launch OpenAction");
      document.addPage([960, 540]).drawText("Second page");
      change(document);
      return document.save({ useObjectStreams: false });
    };
    // The words in page text are stream data, not names.
    await expect(
      normalizeDeckPDF(await hostile(() => {}), deckBinding),
    ).resolves.toBeInstanceOf(Uint8Array);
    const action = (document: PDFDocument, value: Record<string, unknown>) =>
      document.context.obj(value as never);
    const cases: ((document: PDFDocument) => void)[] = [
      (document) =>
        document.catalog.set(
          PDFName.of("OpenAction"),
          action(document, {
            S: "JavaScript",
            JS: PDFString.of("app.alert(1)"),
          }),
        ),
      (document) =>
        document.getPage(0).node.set(
          PDFName.of("Annots"),
          document.context.obj([
            action(document, {
              Type: "Annot",
              Subtype: "Link",
              Rect: [0, 0, 100, 100],
              A: action(document, {
                S: "URI",
                URI: PDFString.of("https://example.invalid/"),
              }),
            }),
          ]),
        ),
      (document) =>
        document.getPage(1).node.set(
          PDFName.of("AA"),
          action(document, {
            O: action(document, { S: "Launch", F: PDFString.of("calc") }),
          }),
        ),
      (document) =>
        document.catalog.set(
          PDFName.of("Names"),
          action(document, { EmbeddedFiles: action(document, { Names: [] }) }),
        ),
      (document) =>
        document.catalog.set(
          PDFName.of("AcroForm"),
          action(document, { Fields: [] }),
        ),
      (document) =>
        document.catalog.set(
          PDFName.of("Outlines"),
          action(document, {
            A: action(document, { S: "GoToR", F: PDFString.of("other.pdf") }),
          }),
        ),
    ];
    for (const change of cases)
      await expect(
        normalizeDeckPDF(await hostile(change), deckBinding),
      ).rejects.toMatchObject({ reasonCode: "deck_pdf_unsafe" });
  });
});
