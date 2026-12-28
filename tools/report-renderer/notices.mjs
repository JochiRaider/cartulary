import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";

// The license texts an installation carries with what it is made from. Each
// stays beside its component: a package's in the package's directory, the
// Node release's beside its executable, a system package's where the
// distribution keeps it. What is published with no text is named in the
// installation's notice with the license its own metadata declares; no text
// is written for it here.

// The names a published license file goes by, as the release inventory reads
// them (tools/release-evidence/license-inputs.mjs).
const licenseName = /^(?:license|licence|copying|notice)(?:[._-].*)?$/iu;
const markdown = /\.(?:md|markdown)$/iu;
const byName = (a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0);

export const noticePath = "NOTICE";
export const nodeLicensePath = "runtime/node/LICENSE";
export const browserLicensePath = "runtime/browser/LICENSE.headless_shell";
export const systemCopyrightPath = (name) => `usr/share/doc/${name}/copyright`;
// The slide kit's deck icon glyphs are copied from the Lucide icon family;
// the file that holds them holds the family's license text.
const deckIconGlyphsPath = "runtime/slide-kit/src/deck-icon-glyphs.ts";
// A vendored deck font family's license text is installed under its
// directory's name (deck-faces.mjs).
export const deckFontLicenseRoot = "runtime/font-licenses";

/**
 * The name a license published as Markdown is installed under: its own name
 * without the extension. Installation admission refuses a Markdown name
 * (Core 04 REQ-04-046c), and the build leaves every other Markdown file out.
 * Any other name gives null.
 */
export function installedLicenseName(name) {
  if (!markdown.test(name)) return null;
  const plain = name.replace(markdown, "");
  return licenseName.test(plain) && !markdown.test(plain) ? plain : null;
}

/**
 * What a directory installs: each entry the build keeps, in name order, with
 * the name it is installed under. `omitted` is the build's own rule for a
 * name. A license published as Markdown is the one Markdown file kept: it
 * takes its plain name unless the directory already holds that name, and is
 * then left out like any other Markdown file.
 */
export function installedEntries(entries, omitted) {
  const sorted = [...entries].sort(byName);
  const names = new Set(sorted.map((entry) => entry.name));
  const kept = [];
  for (const entry of sorted) {
    const license = entry.isFile() ? installedLicenseName(entry.name) : null;
    const name = license !== null && !names.has(license) ? license : entry.name;
    names.add(name);
    // Exclude before stat, traversal or content access, including dangling links.
    if (omitted(name)) continue;
    kept.push({ entry, name });
  }
  return kept;
}

function declaredLicense(manifest) {
  if (typeof manifest.license === "string") return manifest.license;
  if (typeof manifest.license?.type === "string") return manifest.license.type;
  if (Array.isArray(manifest.licenses)) {
    const types = manifest.licenses.map((entry) => entry?.type).filter((type) => typeof type === "string");
    if (types.length > 0) return types.join(" OR ");
  }
  return null;
}

/**
 * The packages installed under a node_modules directory, nested ones
 * included, that hold no license file: each with its name, version and the
 * license its manifest declares, sorted by name and version.
 */
export function packagesWithoutLicense(modules) {
  const found = [];
  const visit = (directory) => {
    const entries = readdirSync(directory, { withFileTypes: true });
    let manifest = null;
    try { manifest = JSON.parse(readFileSync(path.join(directory, "package.json"), "utf8")); }
    catch (error) { if (error.code !== "ENOENT" && !(error instanceof SyntaxError)) throw error; }
    if (typeof manifest?.name === "string" && typeof manifest.version === "string"
      && !entries.some((entry) => entry.isFile() && licenseName.test(entry.name))) {
      found.push({ name: manifest.name, version: manifest.version, license: declaredLicense(manifest) });
    }
    if (entries.some((entry) => entry.isDirectory() && entry.name === "node_modules")) walk(path.join(directory, "node_modules"));
  };
  const walk = (directory) => {
    for (const entry of readdirSync(directory, { withFileTypes: true }).sort(byName)) {
      if (!entry.isDirectory()) continue;
      if (!entry.name.startsWith("@")) { visit(path.join(directory, entry.name)); continue; }
      for (const scoped of readdirSync(path.join(directory, entry.name), { withFileTypes: true }).sort(byName)) {
        if (scoped.isDirectory()) visit(path.join(directory, entry.name, scoped.name));
      }
    }
  };
  walk(modules);
  return found.sort((a, b) => byName(a, b) || (a.version < b.version ? -1 : a.version > b.version ? 1 : 0));
}

// A notice line holds only what a reader can check by eye.
function plain(value, label) {
  if (typeof value !== "string" || !/^[\x21-\x7e][\x20-\x7e]{0,199}$/u.test(value)) throw new Error(`the installation notice cannot name ${label}`);
  return value;
}

/**
 * The installation's notice: where each component's license text is, and the
 * components published without one. Its bytes follow from its arguments.
 */
export function noticeText({ nodeVersion, packages, systemPackages }) {
  const lines = [
    "Third-party components of the Cartulary reporting runtime",
    "",
    "Each component's license text is installed with it:",
    "",
    `  Node.js ${plain(nodeVersion, "the Node version")}: ${nodeLicensePath}`,
    `  Chromium headless shell: ${browserLicensePath}`,
    "  npm packages: runtime/renderer/node_modules/<package>/",
    `  system packages: ${systemCopyrightPath("<package>")}`,
    `  deck icon glyphs, from the Lucide icon family: ${deckIconGlyphsPath}`,
    `  vendored deck fonts: ${deckFontLicenseRoot}/<family>/`,
  ];
  const withoutText = [
    ...packages.map((entry) => `  npm ${plain(entry.name, "a package")} ${plain(entry.version, `the version of ${entry.name}`)}: ${entry.license === null ? "declares no license" : `declares ${plain(entry.license, `the license of ${entry.name}`)}`}`),
    ...systemPackages.map((entry) => `  system ${plain(entry.name, "a system package")} ${plain(entry.version, `the version of ${entry.name}`)}: ${entry.heldBy === null ? "holds no copyright file" : `its copyright file is in ${plain(entry.heldBy, `the package that holds the copyright of ${entry.name}`)}, which is not installed`}`),
  ];
  if (withoutText.length > 0) {
    lines.push("", "These components are published without a license text. Each is named with", "what its own metadata says:", "", ...withoutText);
  }
  return `${lines.join("\n")}\n`;
}
