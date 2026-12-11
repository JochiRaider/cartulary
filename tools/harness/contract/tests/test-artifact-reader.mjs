import assert from "node:assert/strict";
import fs from "node:fs";
import { syncBuiltinESMExports } from "node:module";
import { linkSync, mkdirSync, mkdtempSync, renameSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import { assertRetainedArtifactFile, readRetainedArtifactBytes, readRetainedTextBytes } from "../artifact-reader.mjs";
import test from "node:test";
function artifactFiles(t) {
    const artifactReaderRoot = mkdtempSync(path.join(os.tmpdir(), "cartulary-evidence-reader-"));
    t.after(() => rmSync(artifactReaderRoot, { recursive: true, force: true }));
    const admitted = path.join(artifactReaderRoot, "admitted");
    const displaced = path.join(artifactReaderRoot, "displaced");
    const outside = path.join(artifactReaderRoot, "outside");
    mkdirSync(admitted);
    mkdirSync(outside);
    writeFileSync(path.join(admitted, "evidence.json"), "original");
    writeFileSync(path.join(outside, "evidence.json"), "redirected");
    const read = () => readRetainedArtifactBytes(artifactReaderRoot, "admitted/evidence.json", 8).toString();
    return { artifactReaderRoot, admitted, displaced, outside, read };
}
test("retained artifacts reject unsafe paths and aliases", (t) => {
    const { artifactReaderRoot, admitted, read } = artifactFiles(t);
    assert.equal(read(), "original");
    // Only the path below the run root is classified (TH-HARNESS-REQ-607): a
    // run root under directories named like documentation reads normally, and
    // so does a directory below it named like a restricted root.
    // These are hostile path tokens, not references to repository documents.
    const restrictedName = "docs";
    for (const ancestor of [restrictedName, "README", "notes.md"]) {
        const runRoot = path.join(artifactReaderRoot, ancestor, "run");
        const nested = path.join(restrictedName, "evidence.json");
        mkdirSync(path.join(runRoot, restrictedName), { recursive: true });
        writeFileSync(path.join(runRoot, nested), "nested");
        assert.equal(readRetainedArtifactBytes(runRoot, nested, 8).toString(), "nested");
        assertRetainedArtifactFile(runRoot, nested);
    }
    assertRetainedArtifactFile(artifactReaderRoot, "admitted/evidence.json");
    assert.throws(() => readRetainedArtifactBytes(artifactReaderRoot, "admitted/evidence.json", 7), /bounded/u);
    assert.throws(() => readRetainedArtifactBytes(artifactReaderRoot, "admitted", 8), /regular file/u);
    assert.throws(() => assertRetainedArtifactFile(artifactReaderRoot, "admitted"), /regular file/u);
    for (const relative of ["../outside", "admitted/../outside", "/absolute", "admitted//evidence.json", "admitted\\evidence.json"]) {
        assert.throws(() => readRetainedArtifactBytes(artifactReaderRoot, relative, 8), /normalized and relative/u);
    }
    symlinkSync(admitted, path.join(artifactReaderRoot, "alias"));
    symlinkSync(path.join(admitted, "evidence.json"), path.join(admitted, "alias.json"));
    for (const relative of ["alias/evidence.json", "admitted/alias.json"]) {
        assert.throws(() => readRetainedArtifactBytes(artifactReaderRoot, relative, 8), /ELOOP|ENOTDIR/u);
        assert.throws(() => assertRetainedArtifactFile(artifactReaderRoot, relative), /ELOOP|ENOTDIR/u);
    }
    assert.throws(() => readRetainedArtifactBytes(path.join(artifactReaderRoot, "alias"), "evidence.json", 8), /ELOOP|ENOTDIR/u);
    linkSync(path.join(admitted, "evidence.json"), path.join(admitted, "hardlink.json"));
    assert.throws(read, /unaliased/u);
    assert.throws(() => assertRetainedArtifactFile(artifactReaderRoot, "admitted/hardlink.json"), /unaliased/u);
    rmSync(path.join(admitted, "hardlink.json"));
});
test("descriptor-relative reads reject concurrent mutation and close descriptors after failure", (t) => {
    const { artifactReaderRoot, admitted, displaced, outside, read } = artifactFiles(t);
    const originalOpen = fs.openSync;
    const originalRead = fs.readSync;
    const originalClose = fs.closeSync;
    const opened = new Set();
    try {
        // No forbidden documentation component may even reach the filesystem.
        fs.openSync = () => { throw new Error("unexpected filesystem traversal"); };
        syncBuiltinESMExports();
        // These are hostile path tokens, not references to repository documents.
        for (const relative of ["evidence.md", "nested/README", "nested/readme.txt", "nested/guide.mkd"]) {
            assert.throws(() => readRetainedArtifactBytes(artifactReaderRoot, relative, 8), /documentation/u);
            assert.throws(() => assertRetainedArtifactFile(artifactReaderRoot, relative), /documentation/u);
        }
        fs.openSync = (file, flags) => {
            if (file.endsWith("/evidence.json")) {
                renameSync(admitted, displaced);
                symlinkSync(outside, admitted);
            }
            const descriptor = originalOpen(file, flags);
            opened.add(descriptor);
            return descriptor;
        };
        fs.closeSync = (descriptor) => { opened.delete(descriptor); return originalClose(descriptor); };
        syncBuiltinESMExports();
        assert.equal(read(), "original", "renaming an ancestor cannot redirect a descriptor-relative read");
        assert.equal(opened.size, 0);
        rmSync(admitted);
        renameSync(displaced, admitted);
        fs.openSync = (file, flags) => {
            const descriptor = originalOpen(file, flags);
            opened.add(descriptor);
            return descriptor;
        };
        let mutated = false;
        fs.readSync = (...args) => {
            if (!mutated) {
                mutated = true;
                writeFileSync(path.join(admitted, "evidence.json"), "changed");
            }
            return originalRead(...args);
        };
        syncBuiltinESMExports();
        assert.throws(read, /changed during read/u);
        assert.equal(opened.size, 0, "failed reads close every descriptor");
    }
    finally {
        fs.openSync = originalOpen;
        fs.readSync = originalRead;
        fs.closeSync = originalClose;
        syncBuiltinESMExports();
    }
});
test("retained text classifies binary content before applying its bound", (t) => {
    const textRoot = mkdtempSync(path.join(os.tmpdir(), "cartulary-text-reader-"));
    t.after(() => rmSync(textRoot, { recursive: true, force: true }));
    writeFileSync(path.join(textRoot, "source.txt"), "plain text");
    writeFileSync(path.join(textRoot, "container.pack"), Buffer.concat([Buffer.from("bundle.json"), Buffer.alloc(256 * 1024)]));
    writeFileSync(path.join(textRoot, "late.bin"), Buffer.concat([Buffer.alloc(96 * 1024, 0x61), Buffer.from([0])]));
    assert.equal(readRetainedTextBytes(textRoot, "source.txt", 16).toString(), "plain text");
    assert.equal(readRetainedTextBytes(textRoot, "container.pack", 16), null, "binary content is classified before the text bound");
    assert.equal(readRetainedTextBytes(textRoot, "late.bin", 128 * 1024), null, "a NUL after the first chunk still marks binary content");
    assert.throws(() => readRetainedTextBytes(textRoot, "source.txt", 4), /bounded/u);
    assert.throws(() => readRetainedTextBytes(textRoot, "source.txt", 0), /bound is invalid/u);
});
