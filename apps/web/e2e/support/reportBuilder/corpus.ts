import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync } from "node:fs";
import path from "node:path";
import { readDeckDocument } from "@cartulary/slide-kit";
import type { Fixtures } from "@playwright/test";
import { releaseTree } from "../../../../../tools/harness/fixtures/fixture-artifacts.mjs";
import {
  admitBuilderCorpus,
  type BuilderCorpus,
} from "../../../../../tools/harness/fixtures/report-builder.mjs";
import type { DeckDocument } from "./decks";

export type { BuilderCorpus };
export type Dataset = "identity" | "story";
export type CorpusWorker = { corpus: BuilderCorpus };

// No actor, browser or page dependency. Only the corpus specs extend their
// test with this worker fixture. Listing tests must never touch the corpus.
export const corpusFixture: Fixtures<Record<never, never>, CorpusWorker> = {
  corpus: [
    // biome-ignore lint/correctness/noEmptyPattern: Playwright requires explicit fixture dependencies.
    async ({}, use, worker) => {
      mkdirSync(worker.project.outputDir, { recursive: true });
      const dir = mkdtempSync(
        path.join(worker.project.outputDir, "builder-fixture-"),
      );
      try {
        await use(admitBuilderCorpus(path.join(dir, "inputs")));
      } finally {
        releaseTree(dir);
      }
    },
    { scope: "worker", auto: true },
  ],
};

export function readDeckFile(
  corpus: BuilderCorpus,
  name: string,
): DeckDocument {
  const doc = JSON.stringify(corpus.json(name));
  const check = readDeckDocument(doc);
  if (!check.ok)
    throw new Error(
      name + " " + check.details.code + " " + check.details.field,
    );
  return JSON.parse(doc) as DeckDocument;
}

// This corpus uses single-line records, no BOM and LF or CRLF. Reject
// malformed quoting and ragged rows instead of dropping fields silently.
export function csvRows(text: string, header: string[]) {
  assert(text.endsWith("\n"), "Incomplete CSV");
  const lines = text.slice(0, -1).replace(/\r$/, "").split(/\r?\n/);
  assert.equal(lines.shift(), header.join(","));
  return lines.map((line) => {
    const row: Record<string, string> = {};
    const cell = /(?:"((?:[^"\r\n]|"")*)"|([^,"\r\n]*))(,|$)/y;
    let at = 0;
    for (const [index, key] of header.entries()) {
      cell.lastIndex = at;
      const match = cell.exec(line);
      assert(
        match && match[3] === (index === header.length - 1 ? "" : ","),
        "Invalid fixture CSV",
      );
      row[key] = match[1]?.replaceAll('""', '"') ?? match[2] ?? "";
      at = cell.lastIndex;
    }
    assert.equal(at, line.length);
    return row;
  });
}

export function records(corpus: BuilderCorpus, name: string) {
  const columns = corpus.files.find((f) => f.logical_path === name)?.columns;
  assert(columns, "Missing CSV mapping: " + name);
  const names = columns.map((c) => c.name);
  assert.equal(new Set(names).size, names.length);
  return csvRows(
    new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(
      corpus.read(name),
    ),
    names,
  );
}
export function dataset(corpus: BuilderCorpus, id: Dataset) {
  const entities = new Map<
    string,
    { display: string; kind: "host" | "account" }
  >();
  const events = new Map<
    string,
    { utc: string; synopsis: string; hosts: string[]; accounts: string[] }
  >();
  for (const { key, kind, display } of records(
    corpus,
    id + "/records/entities.csv",
  )) {
    assert(
      key &&
        display &&
        (kind === "host" || kind === "account") &&
        !entities.has(key),
      "Invalid entity",
    );
    entities.set(key, { display, kind });
  }
  function ends(field: string | undefined, kind: "host" | "account") {
    assert(field !== undefined);
    const keys = field ? field.split("|") : [];
    assert.equal(new Set(keys).size, keys.length);
    for (const k of keys)
      assert.equal(
        entities.get(k)?.kind,
        kind,
        "Invalid " + kind + " reference " + k,
      );
    return keys;
  }
  for (const { key, utc, synopsis, host_keys, account_keys } of records(
    corpus,
    id + "/records/events.csv",
  )) {
    assert(
      key &&
        synopsis &&
        utc !== undefined &&
        (!utc || Number.isFinite(Date.parse(utc))) &&
        !events.has(key) &&
        !entities.has(key),
      "Invalid event",
    );
    events.set(key, {
      utc,
      synopsis,
      hosts: ends(host_keys, "host"),
      accounts: ends(account_keys, "account"),
    });
  }
  return { entities, events };
}
