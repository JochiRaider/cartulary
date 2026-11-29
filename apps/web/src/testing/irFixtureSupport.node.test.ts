import {
  chmodSync,
  cpSync,
  existsSync,
  mkdtempSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { expect, it } from "vitest";
import { admitIRCorpus } from "../../../../tools/harness/fixtures/ir-incident.mjs";

function writable(directory: string): void {
  chmodSync(directory, 0o700);
  for (const entry of readdirSync(directory, { withFileTypes: true }))
    if (entry.isDirectory()) writable(path.join(directory, entry.name));
}

// Copies the admitted corpus versions, the row's declared fixture roots, and
// nothing beside them.
function copyCorpus(root: string, destination: string) {
  for (const version of ["ir-incident/v1", "network-flow-orientation/v1"])
    cpSync(path.join(root, version), path.join(destination, version), {
      recursive: true,
    });
}

it("IR fixture admission verifies the shared originals and dependencies before browser setup", async () => {
  const root = fileURLToPath(new URL("../../../../fixtures/", import.meta.url));
  const workspace = mkdtempSync(path.join(tmpdir(), "cartulary-ir-admission-"));
  try {
    const corpus = await admitIRCorpus(path.join(workspace, "valid"), root);
    expect(
      corpus.manifest.source_files.map((source) => source.records),
    ).toEqual([222, 30, 20, 1500, 1500]);
    const expected = JSON.parse(
      corpus.read("ir-incident/v1/expected.json").toString(),
    );
    expect(expected.flow_observations).toBe(4500);
    expect(
      expected.timeline_cases.find(
        (entry: { source_record: number }) => entry.source_record === 183,
      ).cells[7],
    ).toContain("\r\n");
    expect(() => corpus.read("../../unlisted")).toThrow("Unadmitted");
    for (const member of [
      "ir-incident/v1/timeline.csv",
      "ir-incident/v1/expected.json",
      "network-flow-orientation/v1/manifest.json",
      "network-flow-orientation/v1/day2.csv",
    ]) {
      const fixtures = path.join(workspace, "changed");
      copyCorpus(root, fixtures);
      writeFileSync(path.join(fixtures, member), "tampered");
      const destination = path.join(workspace, "rejected");
      await expect(admitIRCorpus(destination, fixtures)).rejects.toThrow();
      expect(existsSync(destination)).toBe(false);
      rmSync(fixtures, { recursive: true });
    }
    // Each tampered copy above is rejected for its change only if an
    // unchanged copy is a complete corpus.
    const unchanged = path.join(workspace, "unchanged");
    copyCorpus(root, unchanged);
    await admitIRCorpus(path.join(workspace, "copied"), unchanged);
  } finally {
    writable(workspace);
    rmSync(workspace, { recursive: true });
  }
});
