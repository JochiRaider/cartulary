import {
  closeSync, fstatSync, lstatSync, mkdirSync, readdirSync, readFileSync, readSync,
} from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { isDocumentationFileSegment } from "../contract/documentation-paths.mjs";
import { assertSchema } from "../contract/schema-validation.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import {
  copyVerified, digest, type FileRecord, openRegular, releaseTree, safePath,
  seal, secureDirectory,
} from "./fixture-artifacts.mjs";

const require = createRequire(import.meta.url);
const validate = require("../contract/generated/schema-validators/validateCartularyReportBuilderFixtureManifest.cjs");
const checkout = fileURLToPath(new URL("../../../", import.meta.url));

type Member = FileRecord & {
  media_type: string;
  role: string;
  columns?: { name: string; field_keys: string[] }[];
};
type Manifest = { revision: number; files: Member[]; shared_decks: FileRecord[] };

function decode(bytes: Buffer, label: string) {
  const decoder = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true });
  return parseStrictJSON(decoder.decode(bytes), label);
}

// Limit the initial read before allocating. The subsequent copy verifies
// that the manifest is still the one whose entries we admitted.
function readManifest(root: string) {
  const fd = openRegular(root, "manifest.json");
  try {
    const { size, nlink } = fstatSync(fd);
    if (size > 1 << 20 || nlink !== 1) throw new Error("Unsafe builder manifest");
    const bytes = Buffer.alloc(size + 1);
    let used = 0;
    while (used < bytes.length) {
      const n = readSync(fd, bytes, used, bytes.length - used, null);
      if (!n) break;
      used += n;
    }
    if (used !== size) throw new Error("Builder manifest changed");
    const raw = bytes.subarray(0, size);
    const manifest = decode(raw, "builder manifest") as Manifest;
    assertSchema(validate, manifest);
    if (path.basename(root) !== `v${manifest.revision}`) throw new Error("Builder fixture revision mismatch");
    const file = { logical_path: "manifest.json", size_bytes: size, sha256: digest(raw) };
    return { manifest, file };
  } finally {
    closeSync(fd);
  }
}

// An unlisted entry is itself an error, even if no scenario asks for it.
// Never traverse a directory that isn't the parent of a declared file.
function inventory(root: string, files: FileRecord[]) {
  const names = new Set<string>();
  const directories = new Set<string>();
  for (const { logical_path: name } of files) {
    if (!safePath(name) || name.split("/").some(isDocumentationFileSegment) || names.has(name))
      throw new Error("Unsafe or duplicate builder fixture member");
    names.add(name);
    for (let parent = path.posix.dirname(name); parent !== "."; parent = path.posix.dirname(parent))
      directories.add(parent);
  }
  function visit(prefix: string) {
    const dir = path.join(root, prefix);
    secureDirectory(dir);
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const name = prefix + entry.name;
      if (entry.isDirectory() && directories.has(name)) visit(name + "/");
      else if (!names.delete(name) || !entry.isFile() || lstatSync(path.join(root, name)).nlink !== 1)
        throw new Error("Unexpected builder fixture entry: " + name);
    }
  }
  visit("");
  if (names.size) throw new Error("Missing builder fixture member: " + names.values().next().value);
}

//cartulary:reads fixtures/report-builder/v3 contracts/report-composition/fixtures
export function admitBuilderCorpus(destination: string, repo = checkout) {
  const root = path.join(repo, "fixtures/report-builder/v3");
  const decks = path.join(repo, "contracts/report-composition/fixtures");
  const { manifest, file } = readManifest(root);
  const files = [file, ...manifest.files];
  inventory(root, files);
  inventory(decks, manifest.shared_decks);

  secureDirectory(path.dirname(destination), true);
  mkdirSync(destination, { mode: 0o700 });
  const allowed = new Map<string, string>();
  function add(source: string, prefix: string, members: FileRecord[]) {
    for (const member of members) {
      copyVerified(source, member, path.join(destination, prefix));
      allowed.set(prefix + member.logical_path, member.sha256);
    }
  }
  try {
    add(root, "", files);
    add(decks, "shared/", manifest.shared_decks);
    seal(destination);
  } catch (error) {
    releaseTree(destination);
    throw error;
  }
  function read(name: string) {
    const expected = allowed.get(name);
    if (!expected) throw new Error("Unadmitted builder fixture: " + name);
    const bytes = readFileSync(path.join(destination, name));
    if (digest(bytes) !== expected) throw new Error("Admitted builder fixture changed: " + name);
    return bytes;
  }
  return {
    files: manifest.files,
    sha256: file.sha256,
    read,
    json: (name: string) => decode(read(name), name),
  };
}

export type BuilderCorpus = ReturnType<typeof admitBuilderCorpus>;
