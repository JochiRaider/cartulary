import { publishBrowserTargetResult } from "../browser-target-finalizer-cli.mjs";
import assert from "node:assert/strict";
import { chmodSync, lstatSync, existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import os from "node:os";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { crc32, deflateSync } from "node:zlib";
import { resolvePlaywrightPackages } from "../../readiness/playwright-packages.mjs";
import { promoteVisualSnapshotCandidate, stageVisualSnapshotCandidate, writeVisualManifestCandidate } from "../visual-snapshot-promotion.mjs";
import test from "node:test";
import { browserTargetResult, harnessUnitResult } from "../../test-support/documents.mjs";
test("visual snapshot promotion rolls back a failed manifest swap and preserves private candidates", async () => {
    const promotionRoot = mkdtempSync(path.join(os.tmpdir(), "cartulary-visual-promotion."));
    try {
        const sourceSnapshots = path.join(promotionRoot, "source-snapshots");
        const candidateSnapshots = path.join(promotionRoot, "candidate-snapshots");
        const sourceManifest = path.join(promotionRoot, "source-manifest.json");
        const candidateManifest = path.join(promotionRoot, "candidate-manifest.json");
        const snapshotBackup = path.join(promotionRoot, "snapshot-backup");
        const manifestBackup = path.join(promotionRoot, "manifest-backup.json");
        mkdirSync(sourceSnapshots);
        writeFileSync(path.join(sourceSnapshots, "fixture.png"), "old-golden", { mode: 0o644 });
        chmodSync(path.join(sourceSnapshots, "fixture.png"), 0o644);
        stageVisualSnapshotCandidate(sourceSnapshots, candidateSnapshots);
        assert.equal(lstatSync(path.join(candidateSnapshots, "fixture.png")).mode & 0o777, 0o600);
        assert.equal(readFileSync(path.join(candidateSnapshots, "fixture.png"), "utf8"), "old-golden");
        stageVisualSnapshotCandidate(sourceSnapshots, candidateSnapshots);
        writeFileSync(path.join(candidateSnapshots, "fixture.png"), "new-golden");
        writeFileSync(sourceManifest, "old-manifest");
        writeFileSync(candidateManifest, "new-manifest");
        let renameCount = 0;
        assert.throws(() => promoteVisualSnapshotCandidate({
            sourceSnapshots,
            candidateSnapshots,
            sourceManifest,
            candidateManifest,
            snapshotBackup,
            manifestBackup,
        }, {
            existsSync,
            renameSync(from, to) {
                renameCount += 1;
                if (renameCount === 4)
                    throw new Error("injected manifest promotion failure");
                renameSync(from, to);
            },
            rmSync,
        }), /injected manifest promotion failure/u);
        assert.equal(readFileSync(path.join(sourceSnapshots, "fixture.png"), "utf8"), "old-golden");
        assert.equal(readFileSync(sourceManifest, "utf8"), "old-manifest");
        assert.equal(readFileSync(path.join(candidateSnapshots, "fixture.png"), "utf8"), "new-golden");
        assert.equal(readFileSync(candidateManifest, "utf8"), "new-manifest");
        assert.equal(existsSync(snapshotBackup), false);
        assert.equal(existsSync(manifestBackup), false);
        promoteVisualSnapshotCandidate({
            sourceSnapshots,
            candidateSnapshots,
            sourceManifest,
            candidateManifest,
            snapshotBackup,
            manifestBackup,
        });
        assert.equal(readFileSync(path.join(sourceSnapshots, "fixture.png"), "utf8"), "new-golden");
        assert.equal(readFileSync(sourceManifest, "utf8"), "new-manifest");
        assert.equal(existsSync(snapshotBackup), false);
        assert.equal(existsSync(manifestBackup), false);
    }
    finally {
        rmSync(promotionRoot, { force: true, recursive: true });
    }
});
// One flat 8 by 8 picture.
function picture(level) {
    const chunk = (type, data) => {
        const body = Buffer.concat([Buffer.from(type, "latin1"), data]);
        const length = Buffer.alloc(4), check = Buffer.alloc(4);
        length.writeUInt32BE(data.length);
        check.writeUInt32BE(crc32(body));
        return Buffer.concat([length, body, check]);
    };
    const header = Buffer.from([0, 0, 0, 8, 0, 0, 0, 8, 8, 2, 0, 0, 0]);
    const lines = Buffer.concat(Array.from({ length: 8 }, () => Buffer.concat([Buffer.from([0]), Buffer.alloc(24, level)])));
    return Buffer.concat([Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]), chunk("IHDR", header), chunk("IDAT", deflateSync(lines)), chunk("IEND", Buffer.alloc(0))]);
}

// The pinned Playwright compares and writes here, with the module the captures
// use, so its own rule for a passing golden is part of the check.
//cartulary:reads apps/web/e2e/support/visual/replacedGoldens.ts
test("an update replaces a named golden that passes, and no other passing golden", () => {
    const repository = path.resolve(import.meta.dirname, "../../../..");
    const { playwrightPath } = resolvePlaywrightPackages(repository);
    const module = (file) => JSON.stringify(pathToFileURL(file).href);
    const golden = (name) => `apps/web/e2e/visual-goldens/${name}.png`;
    // The product draws `fresh`. A faint difference passes, a clear one fails.
    const fresh = picture(100), faint = picture(103), clear = picture(200);
    const committed = { named: faint, passing: faint, failing: clear, unselected: faint };
    const replaced = (names) => {
        const scratch = mkdtempSync(path.join(os.tmpdir(), "cartulary-visual-replace."));
        try {
            const candidates = path.join(scratch, "candidates");
            mkdirSync(candidates);
            for (const [name, bytes] of Object.entries(committed)) writeFileSync(path.join(candidates, `${name}.png`), bytes);
            writeFileSync(path.join(scratch, "replace.spec.mjs"), `
                import { expect, test } from ${module(path.join(playwrightPath, "test.mjs"))};
                import { clearReplacedGolden } from ${module(path.join(repository, "apps/web/e2e/support/visual/replacedGoldens.ts"))};
                for (const name of ["named", "passing", "failing"]) test(name, () => {
                    clearReplacedGolden("apps/web/e2e/visual-goldens/" + name + ".png");
                    expect(Buffer.from(${JSON.stringify(fresh.toString("base64"))}, "base64")).toMatchSnapshot(name + ".png");
                });
            `);
            writeFileSync(path.join(scratch, "config.mjs"), `export default ${JSON.stringify({ testDir: scratch, snapshotPathTemplate: path.join(candidates, "{arg}{ext}"), updateSnapshots: "none", retries: 0, workers: 1 })};`);
            const child = spawnSync(process.execPath, [path.join(playwrightPath, "cli.js"), "test", "--config", path.join(scratch, "config.mjs"), "--update-snapshots=changed"], {
                cwd: scratch, encoding: "utf8", timeout: 60_000,
                env: { ...process.env, CARTULARY_VISUAL_SNAPSHOT_ROOT: candidates, CARTULARY_VISUAL_REPLACED_GOLDENS: names.map(golden).join(",") },
            });
            assert.equal(child.status, 0, `${child.stdout}${child.stderr}`);
            assert.deepEqual(readdirSync(candidates).sort(), Object.keys(committed).map((name) => `${name}.png`).sort());
            return Object.keys(committed).filter((name) => {
                const bytes = readFileSync(path.join(candidates, `${name}.png`));
                assert.ok(bytes.equals(committed[name]) || bytes.equals(fresh), name);
                return bytes.equals(fresh);
            });
        }
        finally {
            rmSync(scratch, { force: true, recursive: true });
        }
    };
    assert.deepEqual(replaced([]), ["failing"]);
    assert.deepEqual(replaced(["named"]), ["named", "failing"]);
    // A named golden that no capture reaches keeps its bytes.
    assert.deepEqual(replaced(["unselected"]), ["failing"]);
});

function passingUpdate() {
    const digest = `sha256:${"a".repeat(64)}`;
    return browserTargetResult({ target_id: "browser-e2e-visual-update", status: "pass",
        generated_at: "2026-10-26T00:00:00Z", group_results: [{ group_id: "visual", browser_session_id: "visual", ref: "group.json", sha256: digest }],
        sessions: [{ browser_session_id: "visual", runtime_profile_id: "default", service_requirement: "test-services", artifacts: [
                    { kind: "stack_v7", ref: "stack.json", sha256: digest }, { kind: "startup_diagnostics_v2", ref: "startup.json", sha256: digest },
                ] }] });
}

function registryEvidence(base, changes = {}) {
    const sha256 = "b".repeat(64);
    const outputs = ["visual-registry/visual-fixture-matrix.json", "visual-registry/visual-registry-metadata.json"];
    const result = harnessUnitResult({
        unit_id: "operation:harness.visual_registry_check", semantic_digest: `sha256:${"a".repeat(64)}`,
        status: "passed", exit_code: 0, signal: null, failure_class: null, failure_reason: null,
        evidence_outputs: outputs, missing_outputs: [], items_run: [], ...changes,
    });
    mkdirSync(path.join(base, "unit-results"), { recursive: true });
    mkdirSync(path.join(base, "visual-registry"), { recursive: true });
    writeFileSync(path.join(base, "unit-results/operation-harness.visual_registry_check.json"), JSON.stringify(result));
    for (const file of outputs) {
        writeFileSync(path.join(base, file), JSON.stringify({ evidence_kind: "static_metadata", registry_sha256: sha256 }));
    }
    return { base, sha256 };
}

test("a rejected registry leaves all golden files and the inventory untouched before promotion", () => {
    const base = mkdtempSync(path.join(os.tmpdir(), "visual-registry-promotion-"));
    try {
        const sourceSnapshots = path.join(base, "goldens");
        const candidateSnapshots = path.join(base, "scratch");
        const sourceManifest = path.join(base, "inventory.json");
        const candidateManifest = path.join(base, "candidate.json");
        const candidate = { sourceSnapshots, candidateSnapshots, sourceManifest, candidateManifest,
            snapshotBackup: path.join(base, "backup"), manifestBackup: path.join(base, "backup.json") };
        mkdirSync(sourceSnapshots);
        writeFileSync(path.join(sourceSnapshots, "first.png"), "reviewed");
        writeFileSync(path.join(sourceSnapshots, "second.png"), "unchanged");
        writeFileSync(sourceManifest, "reviewed inventory");
        stageVisualSnapshotCandidate(sourceSnapshots, candidateSnapshots);
        writeFileSync(path.join(candidateSnapshots, "first.png"), "replacement");
        writeFileSync(path.join(candidateSnapshots, "third.png"), "addition");
        writeVisualManifestCandidate(candidateManifest, { entries: ["first.png", "second.png", "third.png"] });
        const inventory = (dir, manifest) => ({
            files: readdirSync(dir).sort().map(name => [name, readFileSync(path.join(dir, name))]),
            manifest: readFileSync(manifest),
        });
        const before = inventory(sourceSnapshots, sourceManifest);
        const proposed = inventory(candidateSnapshots, candidateManifest);
        const destination = path.join(base, "target.json");
        const publish = registry => publishBrowserTargetResult(destination, passingUpdate(), candidate, { registry });
        const reject = (registry, reason) => {
            assert.throws(() => publish(registry), reason);
            assert.equal(existsSync(destination), false);
            assert.deepEqual(inventory(sourceSnapshots, sourceManifest), before);
            assert.deepEqual(inventory(candidateSnapshots, candidateManifest), proposed);
            assert.equal(existsSync(candidate.snapshotBackup), false);
            assert.equal(existsSync(candidate.manifestBackup), false);
        };
        reject(undefined, /missing visual registry evidence/);
        reject({ base, sha256: "b".repeat(64) }, { code: "ENOENT" });
        reject(registryEvidence(base, { unit_id: "operation:unrelated" }), /identity mismatch/);
        reject(registryEvidence(base, { status: "failed", exit_code: 10,
            failure_class: "product", failure_reason: "test_assertion_failure" }), /registry check/);
        reject(registryEvidence(base, { status: "skipped", exit_code: null }), /registry check/);
        reject(registryEvidence(base, { missing_outputs: ["visual-registry/visual-fixture-matrix.json"] }), /registry check/);
        reject(registryEvidence(base, { evidence_outputs: [] }), /registry evidence/);
        const registry = registryEvidence(base);
        reject({ ...registry, sha256: "c".repeat(64) }, /registry evidence/);
        writeFileSync(path.join(base, "visual-registry/visual-fixture-matrix.json"),
            JSON.stringify({ evidence_kind: "static_metadata", registry_sha256: "c".repeat(64) }));
        reject(registry, /registry evidence/);
        rmSync(path.join(base, "visual-registry/visual-registry-metadata.json"));
        reject(registry, { code: "ENOENT" });
        publish(registryEvidence(base));
        assert.deepEqual(inventory(sourceSnapshots, sourceManifest), proposed);
        assert.deepEqual(JSON.parse(readFileSync(destination, "utf8")), passingUpdate());
    } finally {
        rmSync(base, { recursive: true, force: true });
    }
});

// Exercise the publication boundary itself, including a real failed file write.
// Promotion is observable; no test depends on the finalizer's source spelling.
test("target publication failure cannot promote a visual candidate", () => {
    const directory = mkdtempSync(path.join(os.tmpdir(), "visual-target-publication-"));
    try {
        const payload = passingUpdate();
        const registry = registryEvidence(directory);
        const destination = path.join(directory, "target.json");
        const candidate = { candidate: "exact candidate" };
        let promoted = 0;
        const promote = (value) => {
            assert.equal(value, candidate);
            assert.deepEqual(JSON.parse(readFileSync(destination, "utf8")), payload);
            promoted++;
        };
        assert.throws(() => publishBrowserTargetResult(destination, { ...payload, status: "invalid" }, candidate, { promote, registry }), /validation failed/);
        assert.equal(existsSync(destination), false);
        assert.equal(promoted, 0);
        mkdirSync(destination);
        assert.throws(() => publishBrowserTargetResult(destination, payload, candidate, { promote, registry }));
        assert.equal(promoted, 0);
        rmSync(destination, { recursive: true });
        publishBrowserTargetResult(destination, { ...payload, status: "fail" }, candidate, { promote, registry });
        assert.equal(promoted, 0);
        publishBrowserTargetResult(destination, payload, null, { promote, registry });
        assert.equal(promoted, 0);
        publishBrowserTargetResult(destination, payload, candidate, { promote, registry });
        assert.equal(promoted, 1);
    }
    finally {
        rmSync(directory, { recursive: true, force: true });
    }
});

test("visual manifest candidates are written and promoted at the normalized generated mode", () => {
    const promotionRoot = mkdtempSync(path.join(os.tmpdir(), "cartulary-visual-manifest-mode."));
    try {
        const sourceSnapshots = path.join(promotionRoot, "source-snapshots");
        const candidateSnapshots = path.join(promotionRoot, "candidate-snapshots");
        const sourceManifest = path.join(promotionRoot, "source-manifest.json");
        const candidateManifest = path.join(promotionRoot, "candidate", "manifest.json");
        mkdirSync(sourceSnapshots);
        writeFileSync(path.join(sourceSnapshots, "fixture.png"), "old-golden");
        stageVisualSnapshotCandidate(sourceSnapshots, candidateSnapshots);
        writeFileSync(sourceManifest, "old-manifest", { mode: 0o644 });
        writeVisualManifestCandidate(candidateManifest, { schema_id: "fixture", entries: [] });
        assert.equal(lstatSync(candidateManifest).mode & 0o777, 0o644);
        assert.equal(readFileSync(candidateManifest, "utf8"), '{\n  "schema_id": "fixture",\n  "entries": []\n}\n');
        promoteVisualSnapshotCandidate({
            sourceSnapshots,
            candidateSnapshots,
            sourceManifest,
            candidateManifest,
            snapshotBackup: path.join(promotionRoot, "snapshot-backup"),
            manifestBackup: path.join(promotionRoot, "manifest-backup.json"),
        });
        assert.equal(lstatSync(sourceManifest).mode & 0o777, 0o644);
        assert.equal(readFileSync(sourceManifest, "utf8"), '{\n  "schema_id": "fixture",\n  "entries": []\n}\n');
    }
    finally {
        rmSync(promotionRoot, { recursive: true, force: true });
    }
});
