import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import {
  deckPages,
  readDeckDocument,
  slideStepCount,
} from "@cartulary/slide-kit";
import { afterAll, beforeAll, expect, it } from "vitest";
import { releaseTree } from "../../../../../tools/harness/fixtures/fixture-artifacts.mjs";
import { admitBuilderCorpus } from "../../../../../tools/harness/fixtures/report-builder.mjs";
import {
  type BuilderCorpus,
  csvRows,
  type Dataset,
  dataset,
  readDeckFile,
  records,
} from "./corpus";
import { type Assigned, bindDeck, digest, template } from "./deckBinding";
import { expectations } from "./expectations";

let root: string;
let corpus: BuilderCorpus;
beforeAll(() => {
  root = mkdtempSync(path.join(tmpdir(), "report-builder-tests-"));
  corpus = admitBuilderCorpus(path.join(root, "inputs"));
});
afterAll(() => releaseTree(root));

function assigned(id: Dataset, name: string) {
  const data = dataset(corpus, id);
  const { doc, bindings } = template(corpus, id, name);
  const incidentId = "incident";
  const live: Assigned = { incidentId, events: new Map(), images: new Map() };
  for (const [key, event] of data.events)
    live.events.set(key, {
      id: "event-" + key,
      incidentId,
      synopsis: event.synopsis,
    });
  for (const { file, events } of Object.values(bindings.images)) {
    for (const key of events) assert(data.events.has(key));
    live.images.set(file, {
      id: "file-" + file,
      incidentId,
      sha256: digest(corpus.read(id + "/images/" + file)),
    });
  }
  return { doc, bindings, live };
}

it("rejects malformed CSV, incomplete bindings, foreign records and mismatched file or field digests", () => {
  expect(csvRows('a,b\n"x,y","a""b"\n', ["a", "b"])).toEqual([
    { a: "x,y", b: 'a"b' },
  ]);
  for (const bad of ["b,a\nx,y\n", "a,b\nx\n", "a,b\nx,y,z\n", 'a,b\n"x,y\n'])
    expect(() => csvRows(bad, ["a", "b"])).toThrow();
  const { doc, bindings, live } = assigned("story", "key-step");
  const before = structuredClone(doc);
  expect(bindDeck(doc, bindings, live)).not.toEqual(doc);
  expect(doc).toEqual(before);
  expect(() => bindDeck(doc, { ...bindings, images: {} }, live)).toThrow(
    "image binding",
  );
  expect(() =>
    bindDeck(
      doc,
      { ...bindings, sources: { ...bindings.sources, extra: [] } },
      live,
    ),
  ).toThrow("Unused");
  for (const invalidate of [
    (a: Assigned) => a.events.clear(),
    (a: Assigned) => a.images.clear(),
    (a: Assigned) => {
      a.incidentId = "foreign";
    },
    (a: Assigned) => {
      for (const img of a.images.values()) img.sha256 = "mismatch";
    },
    (a: Assigned) => {
      for (const event of a.events.values()) event.synopsis = "stale";
    },
  ]) {
    const changed = structuredClone(live);
    invalidate(changed);
    expect(() => bindDeck(doc, bindings, changed)).toThrow();
  }
  expect(expectations(corpus).story.selected_box).toBeTruthy();
});

it("reconciles the walkthrough, story and fault decks with their sources and page expectations", () => {
  const { walkthrough, story, cases } = expectations(corpus);
  const check = (id: Dataset, name: string, steps: number[]) => {
    const { doc, bindings, live } = assigned(id, name);
    const bound = bindDeck(doc, bindings, live);
    const read = readDeckDocument(JSON.stringify(bound));
    assert(read.ok);
    expect(read.deck.slides.map(slideStepCount)).toEqual(steps);
    return {
      slides: deckPages(read.deck, "slides").length,
      steps: deckPages(read.deck, "steps").length,
    };
  };
  expect(check("identity", "walkthrough", walkthrough.step_counts)).toEqual(
    walkthrough.pages,
  );
  let slides = 0,
    steps = 0;
  for (const [name, counts] of Object.entries(story.decks)) {
    const result = check("story", name, counts);
    slides += result.slides;
    steps += result.steps;
  }
  expect([slides, steps]).toEqual([story.slides, story.steps]);
  const broken = readDeckFile(corpus, "cases/broken-slide-7.v3.json");
  expect(broken.slides.at(-1)?.slide_id).toBe(cases.broken.slide_id);
  expect(broken.slides.length).toBe(cases.broken.slide_number);
  const hostile = readDeckFile(corpus, "cases/hostile-text.v3.json");
  // Each hostile line is one line of plain characters of the first block.
  const first = hostile.slides[0]?.rows[0].columns[0].blocks[0]?.text;
  const lines = (first?.content ?? []).flatMap((node) =>
    node.kind === "paragraph" ? node.lines : [],
  );
  for (const line of cases.hostile)
    expect(lines).toContainEqual([{ kind: "plain", text: line }]);
  expect(
    digest(corpus.read("identity/images/" + walkthrough.replacement.file)),
  ).toBe(walkthrough.replacement.sha256);
});

it("reconstructs event order, first appearances, numbered lines, circles and spokes from incident relationships", () => {
  const { map } = expectations(corpus);
  const { events } = dataset(corpus, "identity");
  const boxes = new Set<string>();
  const order = [...events.entries()]
    .sort(
      ([, a], [, b]) =>
        Date.parse(a.utc || "9999-01-01") - Date.parse(b.utc || "9999-01-01"),
    )
    .map(([event, e], index) => {
      const ends = [...e.hosts, ...e.accounts];
      for (const key of ends) boxes.add(key);
      return {
        event,
        number: index + 1,
        ends,
        shape: ends.length === 2 ? "undirected line" : "circle",
      };
    });
  expect(order).toEqual(map.order);
  expect([...boxes]).toEqual(map.boxes_in_first_appearance_order);
  expect([...map.selection].sort()).toEqual([...events.keys()].sort());
  const circles = order.filter((line) => line.shape === "circle");
  expect({
    key_rows: order.length,
    direct_lines: order.length - circles.length,
    circles: circles.length,
    spokes: circles.reduce((n, line) => n + line.ends.length, 0),
  }).toEqual(map.counts);
});

it("matches the identity projection to both immutable sign-in samples", () => {
  type Source = {
    id: string;
    createdDateTime: string;
    userPrincipalName: string;
    ipAddress: string;
    deviceDetail: { displayName: string; isManaged: boolean };
    appDisplayName: string;
    status: { errorCode: number };
    conditionalAccessStatus: string;
  };
  const originals = ["azure_brute_force", "azure_normal_corporate"].flatMap(
    (name) =>
      (corpus.json("identity/source/" + name + ".json") as { value: Source[] })
        .value,
  );
  const projection = records(corpus, "identity/records/sign-ins.csv");
  const events = records(corpus, "identity/records/events.csv");
  expect(projection).toHaveLength(originals.length);
  for (const [index, s] of originals.entries()) {
    const event = events.find((e) => e.origin_id === s.id);
    assert(event);
    expect(projection[index]).toEqual({
      event_key: event.key,
      id: s.id,
      utc: s.createdDateTime,
      account: s.userPrincipalName,
      source_ip: s.ipAddress,
      device: s.deviceDetail.displayName,
      managed: String(s.deviceDetail.isManaged),
      application: s.appDisplayName,
      result_code: String(s.status.errorCode),
      policy_status: s.conditionalAccessStatus,
    });
    expect(event.utc).toBe(s.createdDateTime);
  }
});
