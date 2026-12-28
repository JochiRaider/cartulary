#!/usr/bin/env node

// The license texts of a renderer installation: a license published as
// Markdown keeps a name admission accepts, a package without a license file
// is found wherever it is installed, and the notice names exactly what it is
// given.
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { installedEntries, installedLicenseName, noticeText, packagesWithoutLicense } from "../notices.mjs";

test("a Markdown license is installed under its plain name, and no other Markdown file is", () => {
  for (const [name, installed] of [
    ["LICENSE.md", "LICENSE"], ["license.markdown", "license"], ["LICENCE.MD", "LICENCE"], ["LICENSE-MIT.md", "LICENSE-MIT"],
    ["NOTICE.md", "NOTICE"], ["COPYING.md", "COPYING"], ["license.txt.md", "license.txt"],
    // Not a license, or not Markdown: the build's own rule decides.
    ["README.md", null], ["licenses.md", null], ["CHANGELOG.md", null], ["LICENSE", null], ["LICENSE.txt", null], ["docs.md", null],
    // A name that is still Markdown without its extension stays refused.
    ["LICENSE.md.md", null], ["LICENSE.markdown.md", null],
  ]) assert.equal(installedLicenseName(name), installed, name);
});

test("a directory installs its Markdown license once, under a name it does not hold", () => {
  const file = (name) => ({ name, isFile: () => true, isDirectory: () => false });
  const directory = (name) => ({ name, isFile: () => false, isDirectory: () => true });
  const link = (name) => ({ name, isFile: () => false, isDirectory: () => false });
  // The build's rule, as it stands for a Markdown or readme name.
  const omitted = (name) => /(?:\.md|\.markdown)$/iu.test(name) || /^readme(?:\.|$)/iu.test(name) || name === ".git";
  const installed = (entries) => installedEntries(entries, omitted).map(({ entry, name }) => [entry.name, name]);
  assert.deepEqual(installed([file("index.js"), file("README.md"), file("LICENSE.md"), file("CHANGELOG.md"), directory("lib"), directory(".git")]),
    [["LICENSE.md", "LICENSE"], ["index.js", "index.js"], ["lib", "lib"]]);
  // The plain name is already there, as a file or as a directory: the Markdown one is left out.
  assert.deepEqual(installed([file("LICENSE.md"), file("LICENSE")]), [["LICENSE", "LICENSE"]]);
  assert.deepEqual(installed([file("license.md"), directory("license")]), [["license", "license"]]);
  // Two Markdown files with one plain name: the first by name is installed, whatever order they are listed in.
  assert.deepEqual(installed([file("LICENSE.md"), file("LICENSE.markdown")]), [["LICENSE.markdown", "LICENSE"]]);
  assert.deepEqual(installed([file("LICENSE.markdown"), file("LICENSE.md")]), [["LICENSE.markdown", "LICENSE"]]);
  // Names differing in case are different files.
  assert.deepEqual(installed([file("license.md"), file("LICENSE")]), [["LICENSE", "LICENSE"], ["license.md", "license"]]);
  // Only a file is a license: a directory or a link of that name follows the build's rule.
  assert.deepEqual(installed([directory("LICENSE.md"), link("NOTICE.md")]), []);
  assert.deepEqual(installed([link("LICENSE")]).length, 1, "a link reaches the build, which refuses it");
});

function tree(t, files) {
  const root = mkdtempSync(path.join(os.tmpdir(), "renderer-notices-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  for (const [relative, content] of Object.entries(files)) {
    mkdirSync(path.dirname(path.join(root, relative)), { recursive: true });
    writeFileSync(path.join(root, relative), typeof content === "string" ? content : JSON.stringify(content));
  }
  return root;
}

test("a package without a license file is found wherever it is installed", (t) => {
  const root = tree(t, {
    "licensed/package.json": { name: "licensed", version: "1.0.0", license: "MIT" },
    "licensed/LICENSE": "text",
    "lower/package.json": { name: "lower", version: "1.0.0", license: "ISC" },
    "lower/license.txt": "text",
    "noticed/package.json": { name: "noticed", version: "1.0.0", license: "Apache-2.0" },
    "noticed/NOTICE": "text",
    // A license in a subdirectory, or a directory named like one, is not the package's file.
    "inner/package.json": { name: "inner", version: "2.0.0", license: "MIT" },
    "inner/dist/LICENSE": "text",
    "inner/license/index.js": "",
    "@scope/bare/package.json": { name: "@scope/bare", version: "1.2.3", license: "MIT" },
    "@scope/licensed/package.json": { name: "@scope/licensed", version: "1.2.3", license: "MIT" },
    "@scope/licensed/COPYING": "text",
    // The same name at two versions: one hoisted with its file, one nested without.
    "host/package.json": { name: "host", version: "1.0.0", license: "MIT" },
    "host/LICENSE": "text",
    "host/node_modules/licensed/package.json": { name: "licensed", version: "0.9.0", license: { type: "BSD-3-Clause" } },
    "host/node_modules/@scope/deep/package.json": { name: "@scope/deep", version: "3.0.0", licenses: [{ type: "MIT" }, { type: "Apache-2.0" }] },
    "undeclared/package.json": { name: "undeclared", version: "1.0.0" },
    // One name without a file at two versions, the later one met first.
    "early/package.json": { name: "early", version: "1.0.0", license: "MIT" },
    "early/LICENSE": "text",
    "early/node_modules/twice/package.json": { name: "twice", version: "2.0.0", license: "MIT" },
    "twice/package.json": { name: "twice", version: "1.0.0", license: "MIT" },
    // Not packages: a directory with no manifest, one with no version, one that does not parse.
    "plain/index.js": "",
    "partial/package.json": { type: "module" },
    "broken/package.json": "{",
    ".bin/tool": "",
  });
  assert.deepEqual(packagesWithoutLicense(root), [
    { name: "@scope/bare", version: "1.2.3", license: "MIT" },
    { name: "@scope/deep", version: "3.0.0", license: "MIT OR Apache-2.0" },
    { name: "inner", version: "2.0.0", license: "MIT" },
    { name: "licensed", version: "0.9.0", license: "BSD-3-Clause" },
    { name: "twice", version: "1.0.0", license: "MIT" },
    { name: "twice", version: "2.0.0", license: "MIT" },
    { name: "undeclared", version: "1.0.0", license: null },
  ]);
});

test("the notice names where each text is and what has none", () => {
  const complete = noticeText({ nodeVersion: "24.15.0", packages: [], systemPackages: [] });
  assert.equal(complete, [
    "Third-party components of the Cartulary reporting runtime",
    "",
    "Each component's license text is installed with it:",
    "",
    "  Node.js 24.15.0: runtime/node/LICENSE",
    "  Chromium headless shell: runtime/browser/LICENSE.headless_shell",
    "  npm packages: runtime/renderer/node_modules/<package>/",
    "  system packages: usr/share/doc/<package>/copyright",
    "  deck icon glyphs, from the Lucide icon family: runtime/slide-kit/src/deck-icon-glyphs.ts",
    "  vendored deck fonts: runtime/font-licenses/<family>/",
    "",
  ].join("\n"));
  const text = noticeText({
    nodeVersion: "24.15.0",
    packages: [{ name: "@scope/bare", version: "1.2.3", license: "MIT" }, { name: "undeclared", version: "1.0.0", license: null }],
    systemPackages: [{ name: "libgcc-s1", version: "16-1", heldBy: "gcc-16-base" }, { name: "bare", version: "1:2.0", heldBy: null }],
  });
  assert.equal(text, `${complete}${[
    "",
    "These components are published without a license text. Each is named with",
    "what its own metadata says:",
    "",
    "  npm @scope/bare 1.2.3: declares MIT",
    "  npm undeclared 1.0.0: declares no license",
    "  system libgcc-s1 16-1: its copyright file is in gcc-16-base, which is not installed",
    "  system bare 1:2.0: holds no copyright file",
    "",
  ].join("\n")}`);
  // A manifest's words reach the notice only as one printable line.
  for (const entry of [
    { name: "evil\n  npm injected 1.0.0: declares MIT", version: "1.0.0", license: "MIT" },
    { name: "long", version: "1".repeat(201), license: "MIT" },
    { name: "odd", version: "1.0.0", license: "MIT\u0007" },
    { name: " leading", version: "1.0.0", license: "MIT" },
    { name: "", version: "1.0.0", license: "MIT" },
  ]) assert.throws(() => noticeText({ nodeVersion: "24.15.0", packages: [entry], systemPackages: [] }), /the installation notice cannot name/u, JSON.stringify(entry));
  assert.throws(() => noticeText({ nodeVersion: "24\n", packages: [], systemPackages: [] }), /cannot name the Node version/u);
  assert.throws(() => noticeText({ nodeVersion: "24.15.0", packages: [], systemPackages: [{ name: "lib", version: "1", heldBy: "a\nb" }] }), /cannot name the package that holds the copyright of lib/u);
});
