#!/usr/bin/env node

// TH-HARNESS-AC-228: the reporting runtime's system files come from pinned
// packages. The pin is validated; each archive is verified before anything
// is extracted; a file is resolved inside its package's tree and never on
// the host; and what the pin does not provide, or provides for nothing, is
// reported by name.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { chmodSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { prepareSystemRoot, systemPackages } from "../system-packages.mjs";

const snapshot = "20261202T000000Z";

// buildPackage writes files and links into a package tree and builds its
// archive with the distribution's own tool.
function buildPackage(scratch, name, version, entries) {
  const tree = path.join(scratch, `${name}-tree`);
  mkdirSync(path.join(tree, "DEBIAN"), { recursive: true });
  writeFileSync(path.join(tree, "DEBIAN/control"), `Package: ${name}\nVersion: ${version}\nArchitecture: amd64\nMaintainer: fixture <fixture@example.invalid>\nDescription: fixture\n`);
  for (const [relative, value] of Object.entries(entries)) {
    const target = path.join(tree, relative);
    mkdirSync(path.dirname(target), { recursive: true });
    if (value.link) symlinkSync(value.link, target);
    else writeFileSync(target, value.content, { mode: value.mode ?? 0o644 });
  }
  const file = `${name}_${version.replace(/^[0-9]+:/u, "")}_amd64.deb`;
  const archive = path.join(scratch, "archives", file);
  mkdirSync(path.dirname(archive), { recursive: true });
  execFileSync("dpkg-deb", ["--root-owner-group", "--build", tree, archive], { stdio: ["ignore", "ignore", "pipe"] });
  const bytes = readFileSync(archive);
  return { package: name, version, path: `pool/main/${name[0]}/${name}/${file}`, bytes: bytes.length, sha256: createHash("sha256").update(bytes).digest("hex") };
}

function fixture(t) {
  const scratch = mkdtempSync(path.join(os.tmpdir(), "renderer-system-"));
  t.after(() => rmSync(scratch, { recursive: true, force: true }));
  const library = buildPackage(scratch, "libfixture1", "1:2.0-1", {
    "usr/lib/x86_64-linux-gnu/libfixture.so.1.2": { content: "fixture library" },
    "usr/lib/x86_64-linux-gnu/libfixture.so.1": { link: "libfixture.so.1.2" },
    "usr/lib64/ld-fixture.so.2": { link: "../lib/x86_64-linux-gnu/libfixture.so.1.2" },
    "usr/lib/x86_64-linux-gnu/libleaving.so.1": { link: "../../../../libfixture.so.1.2" },
    "usr/lib/x86_64-linux-gnu/libabsolute.so.1": { link: "/usr/lib/x86_64-linux-gnu/libfixture.so.1.2" },
    "usr/lib/x86_64-linux-gnu/libdirectory.so.1": { link: "." },
    "usr/share/doc/libfixture1/copyright": { content: "fixture copyright" },
  });
  // Its documentation directory is a link to another package's, as the
  // distribution builds a package that shares a source with one.
  const tool = buildPackage(scratch, "tool-fixture", "0.11.1-1ubuntu0.3", {
    "usr/bin/tool": { content: "#!/bin/sh\n", mode: 0o755 },
    "usr/share/doc/tool-fixture": { link: "./libfixture1" },
  });
  const pins = { reporting_runtime_system: { distribution: "ubuntu", release: "resolute", platform: "linux/amd64", archive: "https://snapshot.ubuntu.com/ubuntu", snapshot, packages: [library, tool] } };
  return { scratch, pins, archives: path.join(scratch, "archives") };
}

test("the pin names each archive by its snapshot date, path, size and digest", (t) => {
  const { pins } = fixture(t);
  const packages = systemPackages(pins);
  assert.deepEqual(packages.map((entry) => [entry.package, entry.file, entry.url]), [
    ["libfixture1", "libfixture1_2.0-1_amd64.deb", `https://snapshot.ubuntu.com/ubuntu/${snapshot}/pool/main/l/libfixture1/libfixture1_2.0-1_amd64.deb`],
    ["tool-fixture", "tool-fixture_0.11.1-1ubuntu0.3_amd64.deb", `https://snapshot.ubuntu.com/ubuntu/${snapshot}/pool/main/t/tool-fixture/tool-fixture_0.11.1-1ubuntu0.3_amd64.deb`],
  ]);
  const altered = (change) => {
    const copy = structuredClone(pins);
    change(copy.reporting_runtime_system);
    return () => systemPackages(copy);
  };
  assert.throws(() => systemPackages({}), /is missing/u);
  assert.throws(altered((pin) => { pin.archive = "https://archive.ubuntu.com/ubuntu"; }), /archive must be/u, "the live archive drops a superseded build");
  assert.throws(altered((pin) => { pin.snapshot = "latest"; }), /snapshot must be a UTC date/u);
  assert.throws(altered((pin) => { pin.platform = "linux/arm64"; }), /unsupported/u);
  assert.throws(altered((pin) => { pin.packages.reverse(); }), /unique and sorted/u);
  assert.throws(altered((pin) => { pin.packages.push(pin.packages[1]); }), /unique and sorted/u);
  assert.throws(altered((pin) => { pin.packages[0].path = "pool/main/l/libfixture1/../../escape_2.0-1_amd64.deb"; }), /invalid path/u);
  assert.throws(altered((pin) => { pin.packages[0].path = "pool/main/l/libfixture1/other_2.0-1_amd64.deb"; }), /invalid path/u);
  assert.throws(altered((pin) => { pin.packages[0].version = "1:2.0-2"; }), /version its path does not carry/u);
  assert.throws(altered((pin) => { pin.packages[0].sha256 = "0".repeat(63); }), /invalid size or digest/u);
  assert.throws(altered((pin) => { pin.packages[0].bytes = 0; }), /invalid size or digest/u);
  assert.throws(altered((pin) => { pin.packages = []; }), /list of 1 to 256/u);
});

test("files are taken from the packages' own trees", (t) => {
  const { scratch, pins, archives } = fixture(t);
  const system = prepareSystemRoot(systemPackages(pins), archives, path.join(scratch, "system"));
  assert.deepEqual(system.unused(), ["libfixture1", "tool-fixture"]);
  // A library is found by name behind its link, and under the system's
  // /lib64 name although the package holds it under /usr.
  const library = system.library("libfixture.so.1");
  assert.equal(readFileSync(library, "utf8"), "fixture library");
  assert.ok(library.startsWith(path.join(scratch, "system", "libfixture1") + path.sep));
  assert.equal(system.file("/lib64/ld-fixture.so.2"), library);
  // An absolute link is the system's path: it resolves inside the tree.
  assert.equal(system.library("libabsolute.so.1"), library);
  assert.deepEqual(system.unused(), ["tool-fixture"]);
  const tool = system.file("/usr/bin/tool");
  assert.equal(statSync(tool).mode & 0o111, 0o111);
  assert.deepEqual(system.unused(), []);
  // What no package holds is null, for the build to name.
  assert.equal(system.library("libabsent.so.9"), null);
  assert.equal(system.file("/usr/share/fonts/absent.ttf"), null);
  // A link that leaves its package's tree is never followed onto the host.
  assert.throws(() => system.library("libleaving.so.1"), /leaves its package/u);
  assert.throws(() => system.library("libdirectory.so.1"), /not a regular file/u);
  assert.throws(() => system.library("../libfixture.so.1"), /invalid library name/u);
  assert.throws(() => system.file("usr/bin/tool"), /invalid system path/u);
  assert.throws(() => system.file("/usr/bin/../bin/tool"), /invalid system path/u);
});

test("a copyright file is its package's own, or that of the pinned package its documentation links to", (t) => {
  const { scratch, pins, archives } = fixture(t);
  pins.reporting_runtime_system.packages.push(
    buildPackage(scratch, "zz-bare", "1.0-1", { "usr/bin/bare": { content: "#!/bin/sh\n", mode: 0o755 } }),
    // Its documentation links to a pinned package that holds no copyright file.
    buildPackage(scratch, "zz-held", "1.0-1", { "usr/share/doc/zz-held": { link: "zz-bare" } }),
    buildPackage(scratch, "zz-leaving", "1.0-1", { "usr/share/doc/zz-leaving/copyright": { link: "../../../../../etc/hostname" } }),
    // Its documentation links to a package the pin does not hold.
    buildPackage(scratch, "zz-orphan", "1.0-1", { "usr/share/doc/zz-orphan": { link: "unpinned-base" } }),
  );
  const system = prepareSystemRoot(systemPackages(pins), archives, path.join(scratch, "system"));
  const own = system.copyright("libfixture1");
  assert.equal(readFileSync(own.file, "utf8"), "fixture copyright");
  assert.ok(own.file.startsWith(path.join(scratch, "system", "libfixture1") + path.sep));
  assert.equal(own.heldBy, null);
  // A package is pinned for what the installation runs: its own copyright file is none of that.
  assert.deepEqual(system.unused(), ["libfixture1", "tool-fixture", "zz-bare", "zz-held", "zz-leaving", "zz-orphan"]);
  // A documentation link names the package that holds the file. The file is
  // taken from that package's own tree, and taking it uses the holder.
  assert.deepEqual(system.copyright("tool-fixture"), { file: own.file, heldBy: "libfixture1" });
  assert.deepEqual(system.unused(), ["tool-fixture", "zz-bare", "zz-held", "zz-leaving", "zz-orphan"]);
  // A holder with no file, or one the pin does not have, gives none and is
  // named. Nothing was taken from it.
  assert.deepEqual(system.copyright("zz-held"), { file: null, heldBy: "zz-bare" });
  assert.deepEqual(system.copyright("zz-orphan"), { file: null, heldBy: "unpinned-base" });
  assert.deepEqual(system.copyright("zz-bare"), { file: null, heldBy: null });
  assert.throws(() => system.copyright("zz-leaving"), /leaves its package/u);
  assert.throws(() => system.copyright("absent"), /no pinned system package is named absent/u);
  assert.deepEqual(system.unused(), ["tool-fixture", "zz-bare", "zz-held", "zz-leaving", "zz-orphan"]);
});

test("an archive is verified before anything is extracted", (t) => {
  const { scratch, pins, archives } = fixture(t);
  const packages = systemPackages(pins);
  const tool = path.join(archives, packages[1].file);
  const bytes = readFileSync(tool);
  // Same size, other bytes: the digest decides.
  const altered = Buffer.from(bytes);
  altered[altered.length - 1] ^= 0xff;
  chmodSync(tool, 0o644);
  writeFileSync(tool, altered);
  assert.throws(() => prepareSystemRoot(packages, archives, path.join(scratch, "altered")), /tool-fixture does not have its pinned digest/u);
  assert.throws(() => statSync(path.join(scratch, "altered")), /ENOENT/u, "the first package was extracted before the second was verified");
  rmSync(tool);
  assert.throws(() => prepareSystemRoot(packages, archives, path.join(scratch, "missing")), /tool-fixture has not been acquired/u);
  assert.throws(() => statSync(path.join(scratch, "missing")), /ENOENT/u);
});

test("two packages that hold one path are refused", (t) => {
  const { scratch, pins, archives } = fixture(t);
  const duplicate = buildPackage(scratch, "libfixture2", "2.0-1", { "usr/lib/x86_64-linux-gnu/libfixture.so.1": { content: "another library" } });
  pins.reporting_runtime_system.packages.splice(1, 0, duplicate);
  const system = prepareSystemRoot(systemPackages(pins), archives, path.join(scratch, "system"));
  assert.throws(() => system.library("libfixture.so.1"), /held by more than one pinned package: libfixture1, libfixture2/u);
});
