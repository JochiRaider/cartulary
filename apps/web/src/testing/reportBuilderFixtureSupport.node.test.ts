import {
  cpSync,
  existsSync,
  linkSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  symlinkSync,
  truncateSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { expect, it } from "vitest";
import { releaseTree } from "../../../../tools/harness/fixtures/fixture-artifacts.mjs";
import { admitBuilderCorpus } from "../../../../tools/harness/fixtures/report-builder.mjs";

it("admits only the exact report builder corpus and pinned shared decks before browser setup", () => {
  const repo = fileURLToPath(new URL("../../../../", import.meta.url));
  const workspace = mkdtempSync(path.join(tmpdir(), "builder-admission-"));
  const materialized = path.join(workspace, "inputs");
  const fixture = "fixtures/report-builder/v3";
  const shared = "contracts/report-composition/fixtures";
  const file = path.join(workspace, fixture, "identity/images/sign-ins.png");
  const manifest = path.join(workspace, fixture, "manifest.json");
  const fresh = () => {
    for (const dir of [fixture, shared]) {
      rmSync(path.join(workspace, dir), { force: true, recursive: true });
      cpSync(path.join(repo, dir), path.join(workspace, dir), {
        recursive: true,
      });
    }
  };
  const admit = () => admitBuilderCorpus(materialized, workspace);
  try {
    fresh();
    const corpus = admit();
    expect(corpus.read("identity/images/sign-ins.png")).toEqual(
      readFileSync(file),
    );
    expect(() => corpus.read("../escape")).toThrow("Unadmitted");
    expect(() => corpus.read("unknown")).toThrow("Unadmitted");
    releaseTree(materialized);
    for (const mutate of [
      () => {
        const bytes = readFileSync(file);
        bytes[4] = 0;
        writeFileSync(file, bytes);
      },
      () => rmSync(file),
      () => writeFileSync(file + ".new", "extra"),
      () => linkSync(file, file + ".hard"),
      () => {
        rmSync(file);
        symlinkSync(manifest, file);
      },
      () => writeFileSync(manifest, "{"),
      () => truncateSync(manifest, (1 << 20) + 1),
      () =>
        writeFileSync(path.join(workspace, shared, "full-map.v2.json"), "{}"),
      ...["revision", "duplicate", "traversal", "oversized"].map(
        (kind) => () => {
          const data = JSON.parse(readFileSync(manifest, "utf8"));
          if (kind === "revision") data.revision++;
          if (kind === "duplicate") data.files.push(data.files[0]);
          if (kind === "traversal")
            data.files[0].logical_path = "identity/../escape";
          if (kind === "oversized") data.files[0].size_bytes = 1 << 24;
          writeFileSync(manifest, JSON.stringify(data));
        },
      ),
    ]) {
      fresh();
      mutate();
      expect(admit).toThrow();
      expect(existsSync(materialized)).toBe(false);
    }
  } finally {
    releaseTree(workspace);
  }
});
