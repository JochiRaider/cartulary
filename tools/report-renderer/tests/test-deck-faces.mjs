#!/usr/bin/env node

// TH-HARNESS-AC-228: the report deck's vendored faces. The build takes from
// the repository the report deck's font files that the pinned packages do
// not provide, copies one only with the size and SHA-256 the font manifest
// gives for it, and names the file it stops at.
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import test from "node:test";

import { assertDeckFace, deckFaceLicense, deckFaces } from "../deck-faces.mjs";

const sha = (data) => createHash("sha256").update(data).digest("hex");
const symbols = Buffer.from("a vendored deck face");
const boxes = Buffer.from("another vendored deck face");
const family = (directory, role, files) => ({
  directory, role_ids: [role],
  files: files.map(([name, data]) => ({ path: `${directory}/${name}`, bytes: data.length, sha256: sha(data) })),
});
const manifest = (...families) => ({ schema_id: "cartulary.font_manifest.v1", families });
const packaged = new Set(["LiberationSans-Regular.ttf"]);

test("the vendored deck faces are the report deck's files that the pinned packages do not provide", () => {
  const faces = deckFaces(manifest(
    family("liberation", "report-deck", [["LiberationSans-Regular.ttf", Buffer.from("packaged")]]),
    family("symbols", "report-deck", [["Symbols-Regular.ttf", symbols]]),
    family("boxes", "report-deck", [["Boxes-Regular.otf", boxes]]),
    family("inter", "ui", [["Inter-Regular.ttf", Buffer.from("not the deck's")]]),
  ), packaged);
  assert.deepEqual(faces, [
    { directory: "boxes", path: "boxes/Boxes-Regular.otf", name: "Boxes-Regular.otf", bytes: boxes.length, sha256: sha(boxes) },
    { directory: "symbols", path: "symbols/Symbols-Regular.ttf", name: "Symbols-Regular.ttf", bytes: symbols.length, sha256: sha(symbols) },
  ]);
  assert.deepEqual(deckFaces(manifest(family("liberation", "report-deck", [["LiberationSans-Regular.ttf", symbols]])), packaged), []);
});

test("a vendored deck face is copied only with the manifest's size and digest, and a changed one is named", () => {
  const [face] = deckFaces(manifest(family("symbols", "report-deck", [["Symbols-Regular.ttf", symbols]])), packaged);
  assert.doesNotThrow(() => assertDeckFace(face, symbols));
  const changed = Buffer.from(symbols);
  changed[0] ^= 1;
  const named = /^Error: the vendored deck face symbols\/Symbols-Regular\.ttf does not have the size and SHA-256 the font manifest gives for it$/u;
  // One changed byte keeps the size and moves the digest.
  assert.throws(() => assertDeckFace(face, changed), named);
  assert.throws(() => assertDeckFace(face, Buffer.concat([symbols, Buffer.from("x")])), named);
  assert.throws(() => assertDeckFace(face, symbols.subarray(1)), named);
  assert.throws(() => assertDeckFace(face, Buffer.alloc(0)), named);
  // The size is checked with the digest, not instead of it.
  assert.throws(() => assertDeckFace({ ...face, bytes: face.bytes + 1 }, symbols), named);
});

test("a manifest that does not place, size or digest a report deck file is refused", () => {
  const entry = (file) => manifest({ directory: "symbols", role_ids: ["report-deck"], files: [file] });
  const good = { path: "symbols/Symbols-Regular.ttf", bytes: symbols.length, sha256: sha(symbols) };
  assert.equal(deckFaces(entry(good), packaged).length, 1);
  for (const [file, message] of [
    [{ ...good, path: "other/Symbols-Regular.ttf" }, /no font file of symbols/u],
    [{ ...good, path: "symbols/../Symbols-Regular.ttf" }, /no font file of symbols/u],
    [{ ...good, path: "symbols/nested/Symbols-Regular.ttf" }, /no font file of symbols/u],
    [{ ...good, path: "symbols/Symbols-Regular.woff2" }, /no font file of symbols/u],
    [{ ...good, path: "symbols/OFL.txt" }, /no font file of symbols/u],
    [{ ...good, bytes: 0 }, /gives no size and SHA-256 for symbols\/Symbols-Regular\.ttf/u],
    [{ ...good, bytes: "20" }, /gives no size and SHA-256/u],
    [{ ...good, sha256: sha(symbols).toUpperCase() }, /gives no size and SHA-256/u],
    [{ ...good, sha256: undefined }, /gives no size and SHA-256/u],
  ]) assert.throws(() => deckFaces(entry(file), packaged), message, JSON.stringify(file));
  assert.throws(() => deckFaces(manifest(
    family("symbols", "report-deck", [["Symbols-Regular.ttf", symbols]]),
    family("boxes", "report-deck", [["Symbols-Regular.ttf", boxes]]),
  ), packaged), /two report deck files named Symbols-Regular\.ttf/u);
  assert.throws(() => deckFaces(manifest({ directory: "../symbols", role_ids: ["report-deck"], files: [] }), packaged), /without a directory or files/u);
  assert.throws(() => deckFaces(manifest({ directory: "symbols", role_ids: ["report-deck"] }), packaged), /without a directory or files/u);
  assert.throws(() => deckFaces({ schema_id: "cartulary.font_manifest.v2", families: [] }, packaged), /is not a font manifest/u);
  assert.throws(() => deckFaces(null, packaged), /is not a font manifest/u);
});

test("a family's one license file is installed under a name admission accepts", () => {
  assert.deepEqual(deckFaceLicense("symbols", ["OFL.txt", "SOURCE.json", "Symbols-Regular.ttf"]),
    { source: "symbols/OFL.txt", installed: "runtime/font-licenses/symbols/OFL.txt" });
  assert.deepEqual(deckFaceLicense("boxes", ["Boxes-Regular.otf", "LICENSE.md", "SOURCE.json"]),
    { source: "boxes/LICENSE.md", installed: "runtime/font-licenses/boxes/LICENSE" });
  assert.throws(() => deckFaceLicense("symbols", ["SOURCE.json", "Symbols-Regular.ttf"]), /symbols holds no license file/u);
  assert.throws(() => deckFaceLicense("symbols", ["LICENSE", "OFL.txt"]), /symbols holds more than one license file/u);
});
