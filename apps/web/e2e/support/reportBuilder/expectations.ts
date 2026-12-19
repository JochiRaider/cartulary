import assert from "node:assert/strict";
import type { BuilderCorpus } from "./corpus";

export type Size = [number, number];
export type RGB = [number, number, number];
export type Rect = { x: number; y: number; w: number; h: number };
type Walkthrough = {
  slides: number;
  pages: { slides: number; steps: number };
  step_counts: number[];
  excluded_speaker_note: string;
  covered_table: {
    expected_no_metadata: true;
    embedded_size: Size;
    opaque_black_rect_in_cropped_image: Rect;
    probe_original_xy: Size;
    probe_original_rgb: RGB;
    probe_cropped_xy: Size;
    expected_cropped_rgb: RGB;
  };
  replacement: {
    file: string;
    sha256: string;
    expected_export_reason: string;
    image_reason: string;
    reapply_cover_after_review: Rect;
  };
  gif: {
    size: Size;
    first_frame_probe_xy: Size;
    second_frame_rgb: RGB;
    first_frame_rgb: RGB;
  };
};
export type ExpectedMap = {
  selection: string[];
  second_selection: string[];
  boxes_in_first_appearance_order: string[];
  counts: {
    key_rows: number;
    direct_lines: number;
    circles: number;
    spokes: number;
  };
  order: {
    number: number;
    event: string;
    shape: "undirected line" | "circle";
    ends: string[];
  }[];
};
type Failure = { file: string; reason: string; message: string };
type ImageCases = {
  webp: Failure;
  foreign: Failure;
  quarantine: Failure;
  transparent: { file: string; size: Size };
};
type Story = {
  decks: Record<string, number[]>;
  slides: number;
  steps: number;
  endpoint: { size: Size; covers: Rect[] };
  selected_box: string;
};
type Cases = {
  broken: {
    slide_number: number;
    slide_id: string;
    block_id: string;
    reason_code: string;
  };
  hostile: string[];
  probe: string;
};

function positive(n: number) {
  assert(Number.isSafeInteger(n) && n > 0, "Expected a positive count");
}
function values(tuple: number[], count: number) {
  assert(
    Array.isArray(tuple) &&
      tuple.length === count &&
      tuple.every((n) => Number.isSafeInteger(n) && n >= 0),
    "Invalid fixture coordinates",
  );
}
function rect(area: Rect) {
  values([area.x, area.y], 2);
  positive(area.w);
  positive(area.h);
}
export function expectations(corpus: BuilderCorpus) {
  const walkthrough = corpus.json(
    "identity/expected/export.json",
  ) as Walkthrough;
  const map = corpus.json("identity/expected/map.json") as ExpectedMap;
  const images = corpus.json("identity/expected/images.json") as ImageCases;
  const story = corpus.json("story/expected/export.json") as Story;
  const cases = corpus.json("cases/expected/cases.json") as Cases;
  const table = walkthrough.covered_table;
  assert.equal(
    table.expected_no_metadata,
    true,
    "Covered images must remove source metadata",
  );
  values(table.embedded_size, 2);
  values(table.probe_original_xy, 2);
  values(table.probe_cropped_xy, 2);
  values(table.probe_original_rgb, 3);
  values(table.expected_cropped_rgb, 3);
  rect(table.opaque_black_rect_in_cropped_image);
  rect(walkthrough.replacement.reapply_cover_after_review);
  values(walkthrough.gif.size, 2);
  values(walkthrough.gif.first_frame_rgb, 3);
  values(walkthrough.gif.second_frame_rgb, 3);
  assert(
    walkthrough.excluded_speaker_note &&
      walkthrough.step_counts.length === walkthrough.slides,
  );
  for (const count of [
    walkthrough.pages.slides,
    walkthrough.pages.steps,
    ...walkthrough.step_counts,
  ])
    positive(count);
  assert.equal(new Set(map.selection).size, map.counts.key_rows);
  assert.deepEqual([...map.selection].sort(), [...map.second_selection].sort());
  assert.notDeepEqual(map.selection, map.second_selection);
  assert.equal(map.order.length, map.selection.length);
  values(images.transparent.size, 2);
  for (const f of [images.webp, images.foreign, images.quarantine]) {
    assert(f.file && f.reason && f.message);
    corpus.read("identity/images/" + f.file);
  }
  assert(story.selected_box && story.endpoint.covers.length);
  story.endpoint.covers.forEach(rect);
  values(story.endpoint.size, 2);
  positive(story.steps);
  positive(story.slides);
  assert(cases.hostile.length && cases.hostile.includes(cases.probe));
  positive(cases.broken.slide_number);
  return { walkthrough, map, images, story, cases };
}
