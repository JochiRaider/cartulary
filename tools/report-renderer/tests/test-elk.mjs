#!/usr/bin/env node

// The renderer installation holds no ELK: Mermaid's copies of it are removed
// by name, a name that is no longer there stops the build, and a copy that
// comes from anywhere else is found by what it holds.
import assert from "node:assert/strict";
import { existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { filesWithElk, mermaidFilesWithElk, removeElk } from "../elk.mjs";

function modules(t) {
  const root = mkdtempSync(path.join(os.tmpdir(), "renderer-elk-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const write = (name, text) => {
    mkdirSync(path.dirname(path.join(root, name)), { recursive: true });
    writeFileSync(path.join(root, name), text);
  };
  for (const name of mermaidFilesWithElk) {
    // A name without an extension is a directory of chunks.
    write(`mermaid/dist/${name}${path.extname(name) === ".min" ? "/elk.mjs" : ""}`, "const id = 'org.eclipse.elk.layered';");
  }
  write("mermaid/dist/mermaid.esm.mjs", "import './chunks/mermaid.esm/dagre.mjs';");
  write("mermaid/dist/chunks/mermaid.esm/dagre.mjs", "const layouts = ['elk.layered'];");
  return { root, write };
}

test("Mermaid's copies of ELK are removed and the rest of it stays", (t) => {
  const { root } = modules(t);
  assert.equal(filesWithElk(root).length, mermaidFilesWithElk.length);
  removeElk(root);
  assert.deepEqual(filesWithElk(root), []);
  for (const name of ["mermaid.esm.mjs", "chunks/mermaid.esm/dagre.mjs"]) assert.ok(existsSync(path.join(root, "mermaid/dist", name)), name);
});

test("a copy that Mermaid renamed stops the build, and one from elsewhere is found", (t) => {
  for (const name of mermaidFilesWithElk) {
    const { root } = modules(t);
    rmSync(path.join(root, "mermaid/dist", name), { recursive: true });
    assert.throws(() => removeElk(root), { code: "ENOENT" }, name);
  }
  const { root, write } = modules(t);
  removeElk(root);
  write("elkjs/lib/elk-worker.js", "$intern_1 = 'org.eclipse.elk.core';");
  write("mermaid/dist/chunks/mermaid.esm/elk-RENAMED.mjs", "'org.eclipse.elk.layered'");
  assert.deepEqual(filesWithElk(root), ["elkjs/lib/elk-worker.js", "mermaid/dist/chunks/mermaid.esm/elk-RENAMED.mjs"]);
});
