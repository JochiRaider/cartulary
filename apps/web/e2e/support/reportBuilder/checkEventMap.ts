import assert from "node:assert/strict";
import { readFlowchart } from "@cartulary/slide-kit";
import { type BuilderCorpus, dataset } from "./corpus";
import { digest } from "./deckBinding";
import { type DeckDocument, slideBlocks } from "./decks";
import { expectations } from "./expectations";

type Slide = DeckDocument["slides"][number];
export function checkEventMap(
  corpus: BuilderCorpus,
  slide: Slide,
  record: (key: string) => string,
) {
  const data = dataset(corpus, "identity");
  const { map } = expectations(corpus);
  const [diagram, ...keys] = slideBlocks(slide);
  assert(diagram?.diagram);
  const reading = readFlowchart(diagram.diagram.mermaid);
  assert(reading.ok);
  const { arrows, boxes } = reading.chart;
  const entities = boxes.filter((b) => b.shape === "round");
  const circles = boxes.filter((b) => b.shape === "circle");
  const spokes = arrows.filter((a) => !a.label);
  const direct = arrows.filter((a) => a.label);
  assert.equal(boxes.length, circles.length + entities.length);
  assert.equal(entities.length, map.boxes_in_first_appearance_order.length);
  assert(
    arrows.every((a) => a.line === "solid" && a.head === "none" && !a.bothEnds),
  );
  const boxIds = new Map<string, string>();
  const source = (
    key: string,
    field: string,
    text: string,
    target: string | null,
  ) => ({ record_id: record(key), field, text_sha256: digest(text), target });
  const sources = map.boxes_in_first_appearance_order.map((key, i) => {
    const entity = data.entities.get(key),
      box = entities[i];
    assert(entity && box);
    assert.equal(box.label, entity.display);
    boxIds.set(key, box.id);
    return source(
      key,
      entity.kind === "host" ? "host.display_name" : "identity.display_name",
      entity.display,
      box.id,
    );
  });
  // The key is numbered lists and nothing else: one item for each event.
  const nodes = keys.flatMap((k) => k.text?.content ?? []);
  const lines = nodes.flatMap((node) =>
    node.kind === "list" && node.ordered ? node.items : [],
  );
  assert(nodes.every((node) => node.kind === "list" && node.ordered));
  assert.deepEqual(
    {
      key_rows: lines.length,
      circles: circles.length,
      spokes: spokes.length,
      direct_lines: direct.length,
    },
    map.counts,
  );
  const keySources: ReturnType<typeof source>[] = [];
  let spokeCount = 0;
  for (const { number, event, ends, shape } of map.order) {
    const label = String(number);
    const e = data.events.get(event);
    assert(e);
    const ids = ends.map((k) => boxIds.get(k));
    let target: string;
    if (shape === "circle") {
      const circle = circles.find((b) => b.label === label);
      assert(circle, "Missing event circle " + label);
      const links = spokes.filter((a) => a.from === circle.id);
      assert.deepEqual(
        links.map((l) => l.to),
        ids,
        "Spokes for " + label,
      );
      spokeCount += links.length;
      target = circle.id;
    } else {
      const line = direct.find((a) => a.label === label);
      assert(line?.id, "Missing event line " + label);
      assert.deepEqual([line.from, line.to], ids, "Ends for " + label);
      target = line.id;
    }
    const field = "timeline.activity_synopsis_text";
    sources.push(source(event, field, e.synopsis, target));
    keySources.push(source(event, field, e.synopsis, null));
    if (e.utc)
      keySources.push(source(event, "timeline.activity_utc_text", e.utc, null));
    assert.deepEqual(lines[number - 1], {
      marker: label + ".",
      content: e.utc
        ? [
            { kind: "bold", text: e.utc },
            { kind: "plain", text: " " + e.synopsis },
          ]
        : [{ kind: "plain", text: e.synopsis }],
    });
  }
  assert.equal(spokeCount, spokes.length);
  assert.deepEqual(diagram.sources, sources);
  assert.deepEqual(
    keys.flatMap((k) => k.sources),
    keySources,
  );
}
export function withoutAllocatedIds(slide: Slide) {
  const copy = structuredClone(slide);
  copy.slide_id = "s1";
  for (const [index, block] of slideBlocks(copy).entries())
    block.block_id = "b" + (index + 1);
  return copy;
}
