import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { closeSync, fchmodSync, fstatSync, lstatSync, mkdtempSync, readFileSync, readdirSync, rmSync } from "node:fs";
import path from "node:path";
import { CommandFailure } from "../harness/runtime/command-failure.mjs";
import { atomicLocalFile, openDirectory, removePrivateTree, privateDirectory, readImmutableLocalChunks } from "../harness/runtime/secure-local-files.mjs";
import { validatePackageReceipt } from "./package-identity.mjs";

export const packageFileLimit = 64 * 1024 * 1024 * 1024;

export function hashPackageFile(file) {
  const hash = createHash("sha256");
  for (const chunk of readImmutableLocalChunks(file, { maximum: packageFileLimit, privateFile: false })) hash.update(chunk);
  return hash.digest("hex");
}

export function preparePackageArchiveDirectory(directory) {
  const descriptor = openDirectory(directory, { create: true });
  try {
    const before = fstatSync(descriptor), mode = before.mode & 0o7777;
    if (before.uid !== process.getuid() || ![0o700, 0o755].includes(mode)) throw new Error("unsafe package archive directory");
    if (mode === 0o755) fchmodSync(descriptor, 0o700);
    const current = openDirectory(directory, { privateLeaf: true });
    try {
      const after = fstatSync(current);
      if (before.ino !== after.ino || before.dev !== after.dev) throw new Error("package archive directory changed");
    } finally { closeSync(current); }
  } finally { closeSync(descriptor); }
}

export function publishPackageArchive(directory, manifestDigest, source) {
  assert.match(manifestDigest, /^[a-f0-9]{64}$/u);
  preparePackageArchiveDirectory(directory);
  const destination = path.join(directory, `${manifestDigest}.tar`);
  let digest;
  function* bytes() {
    const hash = createHash("sha256");
    for (const chunk of readImmutableLocalChunks(source, { maximum: packageFileLimit, privateFile: false })) {
      hash.update(chunk); yield chunk;
    }
    digest = hash.digest("hex");
  }
  try { atomicLocalFile(destination, bytes()); }
  catch (error) {
    // Only a fully read input and clean publication collision can reuse a winner.
    if (error.code !== "EEXIST" || !digest || error.cleanupFailures?.length) throw error;
    assert.equal(hashPackageFile(destination), digest, "same manifest cannot publish different archive bytes");
  }
  return { archive: path.basename(destination), archive_sha256: digest };
}

// collectPackageArchives bounds the archive store (TH-HARNESS-REQ-885). An
// archive is about 700 MB and every changed input publishes one. The store
// keeps the archive just published, the newest three, and every archive that
// the package receipt of a retained run names, since a later qualification
// can ask for that run's package; it removes the rest. Only the store's own
// names (<manifest digest>.tar) are considered, and a receipt that cannot be
// read keeps nothing and removes nothing by itself.
const archiveName = /^[a-f0-9]{64}\.tar$/u;
export function collectPackageArchives(directory, { keep, resultsRoot, bound = 3 }) {
  const archives = readdirSync(directory).filter((name) => archiveName.test(name)).flatMap((name) => {
    const info = lstatSync(path.join(directory, name));
    return info.isFile() ? [{ name, modified: info.mtimeMs }] : [];
  }).sort((left, right) => right.modified - left.modified || (left.name < right.name ? -1 : 1));
  const kept = new Set([keep, ...archives.slice(0, bound).map((archive) => archive.name)]);
  let runs = [];
  try { runs = readdirSync(resultsRoot); } catch { /* no retained runs name an archive */ }
  for (const run of runs) {
    try {
      const receipt = path.join(resultsRoot, run, "package-release/artifacts/package.json"), info = lstatSync(receipt);
      if (!info.isFile() || info.size > 1024 * 1024) continue;
      const named = JSON.parse(readFileSync(receipt, "utf8")).archive;
      if (typeof named === "string" && archiveName.test(named)) kept.add(named);
    } catch { /* a run without a package receipt names none */ }
  }
  const removed = archives.filter((archive) => !kept.has(archive.name)).map((archive) => archive.name);
  for (const name of removed) rmSync(path.join(directory, name), { force: true });
  return removed;
}

export function withVerifiedPackageArchive(directory, receipt, workspaceRoot, consume) {
  validatePackageReceipt(receipt);
  assert.ok(typeof workspaceRoot === "string" && path.isAbsolute(workspaceRoot) &&
    path.normalize(workspaceRoot) === workspaceRoot && workspaceRoot !== path.parse(workspaceRoot).root,
    "package snapshot requires an explicit canonical workspace");
  privateDirectory(workspaceRoot);
  preparePackageArchiveDirectory(directory);
  let stage, primary;
  try {
    stage = mkdtempSync(path.join(workspaceRoot, "snapshot-"));
    const snapshot = path.join(stage, "package.tar");
    function* bytes() {
      const hash = createHash("sha256");
      for (const chunk of readImmutableLocalChunks(path.join(directory, receipt.archive), { maximum: packageFileLimit, privateFile: false })) {
        hash.update(chunk); yield chunk;
      }
      assert.equal(hash.digest("hex"), receipt.archive_sha256, "package archive digest mismatch");
    }
    atomicLocalFile(snapshot, bytes());
    return consume(snapshot);
  } catch (error) { primary = error; throw error; }
  finally {
    if (stage) {
      try { removePrivateTree(stage); }
      catch (cause) {
        const failure = new CommandFailure("package archive cleanup failed", { failure_class: "harness", failure_reason: "cleanup_error" }, { cause });
        if (primary) (primary.cleanupFailures ??= []).push(failure);
        else throw failure;
      }
    }
  }
}
