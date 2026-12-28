import { createHash } from "node:crypto";

import { deckFontLicenseRoot, installedLicenseName } from "./notices.mjs";

// The report deck's vendored faces (Testing Harness TH-HARNESS-REQ-886): the
// font files that the vendored font manifest lists for the report deck and
// that the pinned packages do not provide. Each comes from the repository's
// vendored file, and only with the size and SHA-256 the manifest gives for
// it. Its family's license text is installed with it.

export const fontsRoot = "apps/web/public/assets/fonts";
export const fontManifestPath = `${fontsRoot}/FONT_MANIFEST.json`;
export const deckFacePath = (name) => `runtime/fonts/${name}`;

const deckRole = "report-deck";
const directoryName = /^[a-z0-9]+(?:-[a-z0-9]+)*$/u;
const faceName = /^[A-Za-z0-9]+(?:[._-][A-Za-z0-9]+)*\.(?:ttf|otf)$/u;
const digest = /^[0-9a-f]{64}$/u;
// The names a vendored family's license file goes by, as the font bundle
// check reads them (tools/harness/static-analysis/font-bundle-check-cli.mjs).
const licenseFile = /^(?:OFL|LICENSE)(?:\.[^.]+)?$/u;
const byPath = (a, b) => (a.path < b.path ? -1 : a.path > b.path ? 1 : 0);

/**
 * The vendored faces a font manifest gives, in path order: each with its
 * family's directory, its path under the fonts directory, the name it is
 * installed under, and the size and SHA-256 the manifest gives for it.
 * `packaged` holds the names of the font files the pinned packages provide.
 */
export function deckFaces(manifest, packaged) {
  if (manifest?.schema_id !== "cartulary.font_manifest.v1" || !Array.isArray(manifest.families)) throw new Error("the vendored font manifest is not a font manifest");
  const names = new Set(packaged);
  const faces = [];
  for (const family of manifest.families) {
    if (!Array.isArray(family?.role_ids) || !family.role_ids.includes(deckRole)) continue;
    if (typeof family.directory !== "string" || !directoryName.test(family.directory) || !Array.isArray(family.files)) throw new Error("the vendored font manifest names a report deck family without a directory or files");
    for (const file of family.files) {
      const prefix = `${family.directory}/`;
      const name = typeof file?.path === "string" && file.path.startsWith(prefix) ? file.path.slice(prefix.length) : "";
      if (!faceName.test(name)) throw new Error(`the vendored font manifest lists a report deck file that is no font file of ${family.directory}`);
      if (packaged.has(name)) continue;
      if (!Number.isSafeInteger(file.bytes) || file.bytes <= 0 || typeof file.sha256 !== "string" || !digest.test(file.sha256)) throw new Error(`the vendored font manifest gives no size and SHA-256 for ${file.path}`);
      if (names.has(name)) throw new Error(`the vendored font manifest lists two report deck files named ${name}`);
      names.add(name);
      faces.push({ directory: family.directory, path: file.path, name, bytes: file.bytes, sha256: file.sha256 });
    }
  }
  return faces.sort(byPath);
}

/**
 * Refuses, by the file's name, bytes that do not have the size and SHA-256
 * the manifest gives for a face.
 */
export function assertDeckFace(face, data) {
  if (data.length !== face.bytes || createHash("sha256").update(data).digest("hex") !== face.sha256) {
    throw new Error(`the vendored deck face ${face.path} does not have the size and SHA-256 the font manifest gives for it`);
  }
}

/**
 * The license file among a family directory's entry names, with the path it
 * is installed at. A text published as Markdown takes its plain name, which
 * installation admission accepts (Core 04 REQ-04-046c). A directory with no
 * license file, or with more than one, is an error that names it.
 */
export function deckFaceLicense(directory, names) {
  const found = names.filter((name) => licenseFile.test(name));
  if (found.length !== 1) throw new Error(`the vendored font directory ${directory} holds ${found.length === 0 ? "no license file" : "more than one license file"}`);
  return { source: `${directory}/${found[0]}`, installed: `${deckFontLicenseRoot}/${directory}/${installedLicenseName(found[0]) ?? found[0]}` };
}
