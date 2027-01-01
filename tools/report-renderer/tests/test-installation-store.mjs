#!/usr/bin/env node

// TH-HARNESS-AC-174: a recorded renderer installation is reused only while
// its manifest and its root's seal are unchanged, whatever the build host
// holds; collection keeps what the receipt or a recent record names.
import assert from "node:assert/strict";
import { chmod, mkdir, mkdtemp, readFile, readdir, rename, rm, utimes, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { collect, fileDigest, inventory, publishReceipt, recordKey, reusableInstallation, seal, sha } from "../installation-store.mjs";
// The pinned system packages' and the vendored deck faces' cases
// (TH-HARNESS-AC-228) and the license texts' cases run with this file.
import "./test-deck-faces.mjs";
import "./test-elk.mjs";
import "./test-notices.mjs";
import "./test-system-packages.mjs";

const key = "a".repeat(64);

async function store(t) {
  const scratch = await mkdtemp(path.join(os.tmpdir(), "renderer-store-"));
  t.after(() => rm(scratch, { recursive: true, force: true }));
  const output = path.join(scratch, "build");
  const staged = path.join(scratch, "root");
  await mkdir(path.join(staged, "bin"), { recursive: true });
  await mkdir(path.join(staged, "lib/x86_64-linux-gnu"), { recursive: true });
  await writeFile(path.join(staged, "bin/tool"), "tool");
  await writeFile(path.join(staged, "lib/x86_64-linux-gnu/libfixture.so.1"), "pinned library");
  const files = await inventory(staged);
  const bytes = JSON.stringify({ schema_id: "cartulary.reporting_runtime_installation.v1", files });
  const identity = sha(bytes);
  await mkdir(output, { recursive: true });
  await writeFile(path.join(output, `${identity}.json`), bytes);
  await rename(staged, path.join(output, `${identity}.root`));
  const work = path.join(scratch, "work");
  await mkdir(work);
  await recordKey(output, key, identity, await seal(path.join(output, `${identity}.root`)), work);
  return { scratch, output, identity, work };
}

test("an intact recorded installation is reused and receives the receipt", async (t) => {
  const { output, identity, work } = await store(t);
  assert.deepEqual(await reusableInstallation(output, key), { identity, reason: "key_recorded" });
  await publishReceipt(output, identity, work);
  const receipt = JSON.parse(await readFile(path.join(output, "installation.json"), "utf8"));
  assert.deepEqual(receipt, { schema_id: "cartulary.reporting_runtime_receipt.v1", manifest_sha256: identity, root: `${identity}.root`, manifest: `${identity}.json` });
  assert.deepEqual(await reusableInstallation(output, "b".repeat(64)), { identity: null, reason: "key_unrecorded" }, "an unrecorded key is never reused");
});

test("a changed manifest or root is not reused", async (t) => {
  await t.test("manifest", async (t) => {
    const { output, identity } = await store(t);
    await writeFile(path.join(output, `${identity}.json`), JSON.stringify({ files: [] }));
    assert.deepEqual(await reusableInstallation(output, key), { identity: null, reason: "manifest_changed" });
  });
  await t.test("root content", async (t) => {
    const { output, identity } = await store(t);
    const file = path.join(output, `${identity}.root`, "bin/tool");
    await chmod(file, 0o644);
    await writeFile(file, "tampered");
    assert.deepEqual(await reusableInstallation(output, key), { identity: null, reason: "root_changed" });
  });
  await t.test("root membership", async (t) => {
    const { output, identity } = await store(t);
    await writeFile(path.join(output, `${identity}.root`, "bin/extra"), "extra");
    assert.deepEqual(await reusableInstallation(output, key), { identity: null, reason: "root_changed" });
  });
  await t.test("key record", async (t) => {
    const { output } = await store(t);
    await writeFile(path.join(output, "keys", `${key}.json`), JSON.stringify({ input_key: key, manifest_sha256: "../escape" }));
    assert.deepEqual(await reusableInstallation(output, key), { identity: null, reason: "record_invalid" });
  });
  await t.test("a record without a seal", async (t) => {
    const { output, identity } = await store(t);
    await writeFile(path.join(output, "keys", `${key}.json`), JSON.stringify({ input_key: key, manifest_sha256: identity }));
    assert.deepEqual(await reusableInstallation(output, key), { identity: null, reason: "record_invalid" });
  });
  await t.test("a mode change", async (t) => {
    const { output, identity } = await store(t);
    await chmod(path.join(output, `${identity}.root`, "bin/tool"), 0o600);
    assert.deepEqual(await reusableInstallation(output, key), { identity: null, reason: "root_changed" });
  });
});

test("collection keeps named and recent installations", async (t) => {
  const { output, identity, work } = await store(t);
  const old = new Date(Date.now() - 2 * 60 * 60 * 1000);
  const orphan = sha("orphan");
  await writeFile(path.join(output, `${orphan}.json`), "{}");
  await mkdir(path.join(output, `${orphan}.root`));
  await writeFile(path.join(output, `${orphan}.root`, "file"), "orphan");
  await utimes(path.join(output, `${identity}.json`), old, old);
  const fresh = sha("fresh");
  await writeFile(path.join(output, `${fresh}.json`), "{}");
  await mkdir(path.join(output, `${fresh}.root`));
  // Recent unnamed installations stay for an hour; a recorded one stays.
  assert.deepEqual(await collect(output), []);
  await utimes(path.join(output, `${orphan}.json`), old, old);
  assert.deepEqual(await collect(output), [`${orphan}.root`]);
  assert.deepEqual((await readdir(output)).filter((name) => name.startsWith(orphan)), []);
  // A record unused for 30 days goes, then its installation unless the
  // receipt names it.
  const stale = new Date(Date.now() - 31 * 24 * 60 * 60 * 1000);
  await utimes(path.join(output, "keys", `${key}.json`), stale, stale);
  await publishReceipt(output, identity, work);
  assert.deepEqual(await collect(output), [`keys/${key}.json`]);
  assert.ok((await readdir(output)).includes(`${identity}.root`), "the receipt's installation was collected");
  await rm(path.join(output, "installation.json"));
  assert.deepEqual(await collect(output), [`${identity}.root`]);
});

test("the inventory binds every file by digest in byte order", async (t) => {
  const { output, identity } = await store(t);
  const files = await inventory(path.join(output, `${identity}.root`));
  assert.deepEqual(files.map((file) => file.path), ["bin/tool", "lib/x86_64-linux-gnu/libfixture.so.1"]);
  assert.equal(files[0].sha256, await fileDigest(path.join(output, `${identity}.root`, "bin/tool")));
});
