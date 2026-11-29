import { randomBytes } from "node:crypto";
import { chmodSync, closeSync, constants, fstatSync, fsyncSync, linkSync, lstatSync, openSync, readSync, renameSync, readdirSync, rmSync, unlinkSync, writeFileSync } from "node:fs";
import path from "node:path";

import { assertMachineEvidencePath } from "../contract/artifact-reader.mjs";
import { openDirectory } from "../contract/secure-directory.mjs";
export { openDirectory };

// Enumerate an exact retained directory through an anchored, no-link descriptor.
export function listLocalDirectory(directory, { optional = false } = {}) {
  assertMachineEvidencePath(directory);
  let descriptor;
  try {
    descriptor = openDirectory(directory);
    const entries = readdirSync(`/proc/self/fd/${descriptor}`, { withFileTypes: true });
    if (entries.some((entry) => entry.isSymbolicLink())) throw new Error("unsafe retained directory entry");
    return entries;
  } catch (error) {
    if (optional && error.code === "ENOENT") return [];
    throw error;
  } finally { if (descriptor !== undefined) closeSync(descriptor); }
}

export function privateDirectory(directory) {
  const descriptor = openDirectory(directory, { create: true, privateLeaf: true }); closeSync(descriptor);
  return directory;
}
export function removePrivateFile(file) {
  let parent, descriptor;
  try {
    parent = openDirectory(path.dirname(file), { privateLeaf: true });
    const anchored = `/proc/self/fd/${parent}/${path.basename(file)}`;
    descriptor = openSync(anchored, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK);
    const stat = fstatSync(descriptor);
    if (!stat.isFile() || stat.uid !== process.getuid() || (stat.mode & 0o777) !== 0o600) throw new Error("unsafe cleanup file");
    unlinkSync(anchored); fsyncSync(parent);
  } catch (error) { if (error.code !== "ENOENT") throw error; }
  finally { if (descriptor !== undefined) closeSync(descriptor); if (parent !== undefined) closeSync(parent); }
}
// Fixture materializations seal their copies (directories 0500, files 0400).
// Removal reopens each owned sealed directory, never following a link, so the
// quarantined tree can be deleted.
function unsealOwnedTree(directory) {
  const pending = [directory];
  while (pending.length > 0) {
    const current = pending.pop();
    const stat = lstatSync(current);
    if (!stat.isDirectory()) continue;
    if (stat.uid !== process.getuid()) throw new Error("unsafe cleanup directory");
    if ((stat.mode & 0o700) !== 0o700) chmodSync(current, 0o700);
    for (const entry of readdirSync(current, { withFileTypes: true })) {
      if (entry.isDirectory()) pending.push(path.join(current, entry.name));
    }
  }
}
export function removePrivateTree(directory) {
  let parent, leaf, renamed = false, cleanupPath;
  try {
    parent = openDirectory(path.dirname(directory), { privateLeaf: true });
    const source = `/proc/self/fd/${parent}/${path.basename(directory)}`;
    leaf = openSync(source, constants.O_RDONLY | constants.O_DIRECTORY | constants.O_NOFOLLOW);
    const original = fstatSync(leaf);
    if (original.uid !== process.getuid() || (original.mode & 0o777) !== 0o700) throw new Error("unsafe cleanup directory");
    const name = `.deleting-${randomBytes(16).toString("hex")}`;
    const quarantine = `/proc/self/fd/${parent}/${name}`;
    cleanupPath = path.join(path.dirname(directory), name);
    renameSync(source, quarantine);
    renamed = true;
    const moved = openSync(quarantine, constants.O_RDONLY | constants.O_DIRECTORY | constants.O_NOFOLLOW);
    try {
      const current = fstatSync(moved);
      if (current.ino !== original.ino || current.dev !== original.dev) throw new Error("cleanup directory changed; ownership proof retained");
      unsealOwnedTree(quarantine);
      rmSync(quarantine, { recursive: true, force: false });
      fsyncSync(parent);
    } finally { closeSync(moved); }
  } catch (error) { if (renamed) error.cleanupPath = cleanupPath; if (renamed || error.code !== "ENOENT") throw error; }
  finally { if (leaf !== undefined) closeSync(leaf); if (parent !== undefined) closeSync(parent); }
}
// Read discipline follows the artifact's write discipline (TH-HARNESS-REQ-289).
// A reader names the one its artifact declares; there is no default.
//   immutable: written once. Any change during the read fails.
//   replaced:  its writer replaces it by rename. A read sees the complete old
//              or the complete new document, and a replacement during the
//              read leaves the opened one intact.
//   appended:  append-only. A read covers the bytes present when it opened.
function readWholeLocalFile(file, { maximum = 65536, privateFile = true } = {}, allowReplacement) {
  assertMachineEvidencePath(file);
  const parent = openDirectory(path.dirname(file));
  let descriptor;
  try {
    descriptor = openSync(`/proc/self/fd/${parent}/${path.basename(file)}`, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK);
    const before = fstatSync(descriptor);
    if (!before.isFile() || (before.nlink !== 1 && !(allowReplacement && before.nlink === 0)) || before.uid !== process.getuid() || (before.mode & 0o022) !== 0 || (privateFile && (before.mode & 0o777) !== 0o600) || before.size > maximum) throw new Error("unsafe local file");
    const bytes = Buffer.alloc(before.size + 1);
    let offset = 0;
    while (offset < bytes.length) {
      const count = readSync(descriptor, bytes, offset, bytes.length - offset, offset);
      if (!count) break;
      offset += count;
    }
    const after = fstatSync(descriptor);
    // Atomic replacement unlinks the old inode, but an already-open descriptor
    // still identifies complete bytes. A replaced artifact admits the link
    // transitions 1 to 1, 1 to 0 and 0 to 0, and its change time may move
    // while it still has one link: a rename updates the change time before it
    // drops the link (TH-HARNESS-REQ-289). An immutable artifact keeps its
    // change time and its single link.
    const links = allowReplacement ? after.nlink <= before.nlink : after.nlink === 1;
    if (offset !== before.size || before.size !== after.size || before.mtimeMs !== after.mtimeMs || (!allowReplacement && before.ctimeMs !== after.ctimeMs) || before.ino !== after.ino || before.dev !== after.dev || before.mode !== after.mode || before.uid !== after.uid || !links) throw new Error("changed local file");
    return bytes.subarray(0, offset);
  } finally { if (descriptor !== undefined) closeSync(descriptor); closeSync(parent); }
}
/** Read an artifact that is written once; any change during the read fails. */
export function readImmutableLocalFile(file, options) { return readWholeLocalFile(file, options, false); }
/** Read an artifact its writer replaces by rename: the complete old or the complete new document. */
export function readReplacedLocalFile(file, options) { return readWholeLocalFile(file, options, true); }
// readAppendedLocalFile reads an append-only artifact as it stood when opened:
// the bytes present then, which another process's later appends do not
// change. Truncation, replacement and identity or permission changes fail.
export function readAppendedLocalFile(file, { maximum, privateFile = true }) {
  assertMachineEvidencePath(file);
  const parent = openDirectory(path.dirname(file));
  let descriptor;
  try {
    descriptor = openSync(`/proc/self/fd/${parent}/${path.basename(file)}`, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK);
    const before = fstatSync(descriptor);
    if (!before.isFile() || before.nlink !== 1 || before.uid !== process.getuid() || (before.mode & 0o022) !== 0 || (privateFile && (before.mode & 0o777) !== 0o600) || before.size > maximum) throw new Error("unsafe local file");
    const bytes = Buffer.alloc(before.size);
    let offset = 0;
    while (offset < bytes.length) {
      const count = readSync(descriptor, bytes, offset, bytes.length - offset, offset);
      if (!count) break;
      offset += count;
    }
    const after = fstatSync(descriptor);
    if (offset !== before.size || after.size < before.size || before.ino !== after.ino || before.dev !== after.dev || before.mode !== after.mode || before.uid !== after.uid || after.nlink !== 1) throw new Error("changed local file");
    return bytes;
  } finally { if (descriptor !== undefined) closeSync(descriptor); closeSync(parent); }
}
/** Stream an immutable artifact; any change during the read fails. */
export function* readImmutableLocalChunks(file, { maximum, privateFile = true, chunkBytes = 65536 }) {
  assertMachineEvidencePath(file);
  const parent = openDirectory(path.dirname(file)); let descriptor;
  try {
    descriptor = openSync(`/proc/self/fd/${parent}/${path.basename(file)}`, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK);
    const before = fstatSync(descriptor);
    if (!before.isFile() || before.nlink !== 1 || before.uid !== process.getuid() || (before.mode & 0o022) !== 0 || (privateFile && (before.mode & 0o777) !== 0o600) || before.size > maximum) throw new Error("unsafe local file");
    let offset = 0;
    const chunk = Buffer.alloc(Math.min(chunkBytes, before.size + 1));
    while (true) {
      const count = readSync(descriptor, chunk, 0, chunk.length, offset);
      if (!count) break;
      offset += count;
      if (offset > before.size) throw new Error("changed local file");
      yield chunk.subarray(0, count);
    }
    const after = fstatSync(descriptor);
    if (offset !== before.size || before.size !== after.size || before.mtimeMs !== after.mtimeMs || before.ctimeMs !== after.ctimeMs || before.ino !== after.ino || after.nlink !== 1) throw new Error("changed local file");
  } finally { if (descriptor !== undefined) closeSync(descriptor); closeSync(parent); }
}
export function atomicLocalFile(file, bytes, { replace = false, maximumReplacementBytes = 1048576 } = {}) {
  const parent = openDirectory(path.dirname(file), { create: true, privateLeaf: true });
  const prefix = `/proc/self/fd/${parent}/`;
  const temporary = `${prefix}.publishing-${randomBytes(16).toString("hex")}`;
  const destination = `${prefix}${path.basename(file)}`;
  let descriptor;
  let exists = false;
  let primary;
  try {
    descriptor = openSync(temporary, constants.O_CREAT | constants.O_EXCL | constants.O_WRONLY | constants.O_NOFOLLOW, 0o600); exists = true;
    if (typeof bytes === "string" || ArrayBuffer.isView(bytes)) writeFileSync(descriptor, bytes);
    else for (const chunk of bytes) writeFileSync(descriptor, chunk);
    fsyncSync(descriptor); closeSync(descriptor); descriptor = undefined;
    if (replace) {
      // Only this private directory's owner may replace a previously published
      // locator. Validate the old inode before replacement; never follow it.
      try { readReplacedLocalFile(file, { maximum: maximumReplacementBytes }); } catch (error) { if (error.code !== "ENOENT") throw error; }
      renameSync(temporary, destination); exists = false;
    } else {
      linkSync(temporary, destination); unlinkSync(temporary); exists = false;
    }
    fsyncSync(parent);
    const currentParent = openDirectory(path.dirname(file), { privateLeaf: true });
    try {
      const original = fstatSync(parent), current = fstatSync(currentParent);
      if (original.dev !== current.dev || original.ino !== current.ino) throw new Error("publication directory changed");
    } finally { closeSync(currentParent); }
  } catch (error) { primary = error; throw error; }
  finally {
    const failures = [];
    for (const cleanup of [() => { if (descriptor !== undefined) closeSync(descriptor); }, () => { if (exists) unlinkSync(temporary); }, () => closeSync(parent)]) {
      try { cleanup(); } catch (error) { failures.push(error); }
    }
    if (failures.length) {
      if (primary) (primary.cleanupFailures ??= []).push(...failures);
      else throw new AggregateError(failures, "atomic publication cleanup failed");
    }
  }
}
