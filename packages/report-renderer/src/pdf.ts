import {
  PDFArray,
  PDFDict,
  PDFDocument,
  PDFHexString,
  PDFName,
  type PDFObject,
  PDFStream,
} from "pdf-lib";

import { RenderFailure } from "./failure.ts";

export interface PDFBinding {
  admittedAt: string;
  identitySHA256: string;
  expectedPages: number;
}

// Chromium emits wall-clock metadata. Bind that metadata to immutable admission,
// then compare complete independently rendered PDFs at the Reporting boundary.
// Normalizing metadata is not by itself a determinism test.
export async function normalizeRenderedPDF(
  bytes: Uint8Array,
  binding: PDFBinding,
): Promise<Uint8Array> {
  const date = new Date(binding.admittedAt);
  if (
    !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,6})?Z$/.test(
      binding.admittedAt,
    ) ||
    !Number.isFinite(date.valueOf()) ||
    date.toISOString().slice(0, 19) !== binding.admittedAt.slice(0, 19) ||
    !/^[a-f0-9]{64}$/.test(binding.identitySHA256) ||
    !Number.isSafeInteger(binding.expectedPages) ||
    binding.expectedPages < 1
  ) {
    throw new RenderFailure("slidev_export_failed", "invalid_pdf_binding");
  }
  try {
    const document = await PDFDocument.load(bytes, {
      updateMetadata: false,
      throwOnInvalidObject: true,
    });
    if (document.isEncrypted) {
      throw new RenderFailure("slidev_export_failed", "invalid_rendered_pdf");
    }
    if (document.getPageCount() !== binding.expectedPages) {
      throw new RenderFailure(
        "slidev_export_failed",
        "click_export_page_count_mismatch",
        {
          expected: binding.expectedPages,
          observed: document.getPageCount(),
          source: "pdf",
        },
      );
    }
    for (const page of document.getPages()) {
      const { width, height } = page.getSize();
      if (
        !Number.isFinite(width) ||
        !Number.isFinite(height) ||
        width <= 0 ||
        height <= 0
      ) {
        throw new RenderFailure("slidev_export_failed", "invalid_rendered_pdf");
      }
    }
    document.setCreationDate(date);
    document.setModificationDate(date);
    document.context.trailerInfo.ID = document.context.obj([
      PDFHexString.of(binding.identitySHA256),
      PDFHexString.of(binding.identitySHA256),
    ]);
    return await document.save({
      useObjectStreams: false,
      addDefaultPage: false,
    });
  } catch (error) {
    if (error instanceof RenderFailure) throw error;
    throw new RenderFailure("slidev_export_failed", "invalid_rendered_pdf");
  }
}

// PDF names that run code, embed files, open an address or hide objects from
// a reader (Report Composition REQ-RC-133). The export Job refuses a PDF that
// holds any of them outside stream data and strings; the renderer refuses
// first, because the kit draws no link and no script.
export const forbiddenPDFNames: ReadonlySet<string> = new Set([
  "URI",
  "Launch",
  "JavaScript",
  "JS",
  "OpenAction",
  "AA",
  "EmbeddedFile",
  "EmbeddedFiles",
  "Filespec",
  "GoToR",
  "GoToE",
  "SubmitForm",
  "ImportData",
  "RichMedia",
  "Movie",
  "Sound",
  "XFA",
  "AcroForm",
  "ObjStm",
  "Encrypt",
]);

function forbiddenName(value: PDFObject | undefined): boolean {
  if (value instanceof PDFName)
    return forbiddenPDFNames.has(value.decodeText());
  if (value instanceof PDFArray)
    return value.asArray().some((item) => forbiddenName(item));
  if (value instanceof PDFDict)
    return value
      .entries()
      .some(([key, item]) => forbiddenName(key) || forbiddenName(item));
  // A stream's dictionary is outside its data.
  if (value instanceof PDFStream) return forbiddenName(value.dict);
  return false;
}

export function pdfHoldsForbiddenName(document: PDFDocument): boolean {
  const trailer = document.context.trailerInfo;
  return (
    trailer.Encrypt !== undefined ||
    document.context
      .enumerateIndirectObjects()
      .some(([, object]) => forbiddenName(object))
  );
}

// A deck PDF carries no time: its creation and change dates are removed and
// its file identifier is the frozen document's digest, so two exports of one
// document differ only where Chromium's drawing does.
export async function normalizeDeckPDF(
  bytes: Uint8Array,
  binding: { expectedPages: number; documentSHA256: string },
): Promise<Uint8Array> {
  if (
    !/^[a-f0-9]{64}$/.test(binding.documentSHA256) ||
    !Number.isSafeInteger(binding.expectedPages) ||
    binding.expectedPages < 1
  )
    throw new RenderFailure("deck_export_failed", "invalid_pdf_binding");
  let output: Uint8Array;
  try {
    const document = await PDFDocument.load(bytes, {
      updateMetadata: false,
      throwOnInvalidObject: true,
    });
    if (document.isEncrypted)
      throw new RenderFailure("deck_export_failed", "invalid_rendered_pdf");
    if (document.getPageCount() !== binding.expectedPages)
      throw new RenderFailure(
        "deck_export_failed",
        "deck_page_count_mismatch",
        {
          expected: binding.expectedPages,
          observed: document.getPageCount(),
          source: "pdf",
        },
      );
    const info = document.context.lookup(
      document.context.trailerInfo.Info,
      PDFDict,
    );
    info.delete(PDFName.of("CreationDate"));
    info.delete(PDFName.of("ModDate"));
    document.context.trailerInfo.ID = document.context.obj([
      PDFHexString.of(binding.documentSHA256),
      PDFHexString.of(binding.documentSHA256),
    ]);
    output = await document.save({
      useObjectStreams: false,
      addDefaultPage: false,
    });
  } catch (error) {
    if (error instanceof RenderFailure) throw error;
    throw new RenderFailure("deck_export_failed", "invalid_rendered_pdf");
  }
  // Check the bytes that leave, as the Job reads them.
  let saved: PDFDocument;
  try {
    saved = await PDFDocument.load(output, {
      updateMetadata: false,
      throwOnInvalidObject: true,
    });
  } catch {
    throw new RenderFailure("deck_export_failed", "invalid_rendered_pdf");
  }
  if (saved.getPageCount() !== binding.expectedPages)
    throw new RenderFailure("deck_export_failed", "deck_page_count_mismatch", {
      expected: binding.expectedPages,
      observed: saved.getPageCount(),
      source: "pdf",
    });
  if (pdfHoldsForbiddenName(saved))
    throw new RenderFailure("deck_export_failed", "deck_pdf_unsafe");
  return output;
}
