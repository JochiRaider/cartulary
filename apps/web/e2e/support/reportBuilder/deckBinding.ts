import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { type BuilderCorpus, type Dataset, readDeckFile } from "./corpus";
import type { DeckDocument } from "./decks";

export type Bindings = {
  images: Record<string, { file: string; events: string[] }>;
  sources: Record<string, string[]>;
};
export type Assigned = {
  incidentId: string;
  events: Map<string, { id: string; incidentId: string; synopsis: string }>;
  images: Map<string, { id: string; incidentId: string; sha256: string }>;
};
export const digest = (data: Buffer | string) =>
  createHash("sha256").update(data).digest("hex");
export function template(corpus: BuilderCorpus, id: Dataset, name: string) {
  const bindings = (
    corpus.json(id + "/bindings.json") as Record<string, Bindings>
  )[name];
  assert(bindings?.images && bindings.sources, "Missing bindings for " + name);
  const doc = readDeckFile(
    corpus,
    (id === "identity" ? "identity/decks/" : "shared/") + name + ".v2.json",
  );
  for (const { file, events } of Object.values(bindings.images)) {
    assert(
      Array.isArray(events) &&
        events.length &&
        new Set(events).size === events.length,
    );
    corpus.read(id + "/images/" + file);
  }
  return { doc, bindings };
}

// Bind identities only. File and text digests stay exactly as authored.
export function bindDeck(
  doc: DeckDocument,
  bindings: Bindings,
  assigned: Assigned,
) {
  const result = structuredClone(doc);
  const images = new Map(Object.entries(bindings.images));
  const sources = new Map(Object.entries(bindings.sources));
  for (const slide of result.slides)
    for (const row of slide.rows)
      for (const column of row.columns)
        for (const block of column.blocks) {
          const key = block.block_id;
          if (block.image) {
            const binding = images.get(key);
            assert(
              binding && images.delete(key),
              "Missing image binding " + key,
            );
            const file = assigned.images.get(binding.file);
            assert(
              file?.id &&
                assigned.incidentId &&
                file.incidentId === assigned.incidentId,
              "Missing or foreign evidence " + key,
            );
            assert.equal(
              file.sha256,
              block.image.file_sha256,
              "File digest " + key,
            );
            block.image.evidence_record_id = file.id;
          }
          if (block.sources.length) {
            const keys = sources.get(key);
            assert(
              Array.isArray(keys) &&
                keys.length === block.sources.length &&
                sources.delete(key),
              "Source binding " + key,
            );
            for (const [index, source] of block.sources.entries()) {
              const event = assigned.events.get(keys[index] ?? "");
              assert(
                event?.id &&
                  assigned.incidentId &&
                  event.incidentId === assigned.incidentId,
                "Missing or foreign event " + key,
              );
              assert.equal(source.field, "timeline.activity_synopsis_text");
              assert.equal(
                source.text_sha256,
                digest(event.synopsis),
                "Source digest " + key,
              );
              source.record_id = event.id;
            }
          }
        }
  assert(!images.size && !sources.size, "Unused deck bindings");
  return result;
}
