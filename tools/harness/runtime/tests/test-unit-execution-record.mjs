import assert from "node:assert/strict";
import { existsSync, mkdtempSync, readFileSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import test from "node:test";

import { beginStage, recordStage, recordWork, stageAsync } from "../unit-execution-record.mjs";

test("a unit's processes append what they did to its execution record", async (t) => {
  const directory = mkdtempSync(path.join(tmpdir(), "cartulary-unit-execution."));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const file = path.join(directory, "unit.ndjson");
  const name = "CARTULARY_UNIT_EXECUTION_RECORD", value = file;
  const prior = process.env[name];
  t.after(() => {
    if (prior === undefined) delete process.env[name];
    else process.env[name] = prior;
  });

  delete process.env[name];
  recordWork("migrate", "reused", "record_valid");
  assert.equal(existsSync(file), false, "a process outside a unit records nothing");

  process.env[name] = value;
  recordWork("migrate", "reused", "record_valid");
  beginStage("build image")();
  assert.equal(await stageAsync("scenario", async () => 7), 7);
  await assert.rejects(stageAsync("failing", async () => { throw new Error("stage failed"); }), /stage failed/u);
  const began = Date.now() - 250;
  recordStage("named when done", began);
  const facts = readFileSync(file, "utf8").trimEnd().split("\n").map((line) => JSON.parse(line));
  assert.deepEqual(facts[0], { work: { producer: "migrate", mode: "reused", reason: "record_valid" } });
  assert.deepEqual(facts.slice(1).map((fact) => fact.stage.name), ["build image", "scenario", "failing", "named when done"]);
  assert.equal(facts.at(-1).stage.start_unix_ms, began);
  assert.ok(facts.at(-1).stage.duration_ms >= 250);
  for (const { stage } of facts.slice(1)) {
    assert.deepEqual(Object.keys(stage), ["name", "start_unix_ms", "duration_ms"]);
    assert.ok(Number.isInteger(stage.start_unix_ms) && Number.isInteger(stage.duration_ms) && stage.duration_ms >= 0);
  }
  assert.equal(statSync(file).mode & 0o777, 0o600);

  // An appender never fails its caller.
  process.env[name] = path.join(directory, "missing", "unit.ndjson");
  recordWork("migrate", "built", "record_absent");
});
