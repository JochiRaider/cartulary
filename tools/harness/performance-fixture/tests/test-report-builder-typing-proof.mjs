import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import validatePerformanceReportBuilderTypingContract from "../../contract/generated/schema-validators/validateCartularyPerformanceReportBuilderTypingContract.cjs";
import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import { assertSchema } from "../../contract/schema-validation.mjs";
import { canonicalJSONString } from "../../contract/semantic-json.mjs";
import { validateReportBuilderTypingCapabilities } from "../../generated-artifacts/performance/report-builder-typing-contract.mjs";
import { frontendMeasurementObservation } from "../../test-support/documents.mjs";
import { validateProfileMeasurementObservation } from "../profile-adapters/index.mjs";

const root = path.resolve(import.meta.dirname, "../../../..");
//cartulary:reads contracts/performance/ac693.v1.json
const contract = JSON.parse(
  readFileSync(path.join(root, "contracts/performance/ac693.v1.json"), "utf8"),
);
//cartulary:reads tools/measurement_policy_owner.json
const policy = JSON.parse(
  readFileSync(path.join(root, "tools/measurement_policy_owner.json"), "utf8"),
);
const profile = { fixture_profile_id: "report_deck_60_snapshot_v1" };

function observation(total = (index) => 40 + (index % 7)) {
  const samples = Array.from({ length: 101 }, (_, index) => ({
    sample_index: index,
    warmup: index === 0,
    total_ms: total(index),
    stages_ms: [{ fact_id: "accepted_to_visible_paint", value: total(index) }],
  }));
  const values = samples
    .filter((sample) => !sample.warmup)
    .map((sample) => sample.total_ms)
    .sort((a, b) => a - b);
  const p95 = values[94];
  return frontendMeasurementObservation({
    fixture_profile_id: profile.fixture_profile_id,
    criterion_id: contract.criterion_id,
    predicate_id: contract.predicate_id,
    fixture_id: contract.fixture.fixture_id,
    fixture_digest: `sha256:${createHash("sha256").update(canonicalJSONString(contract.fixture)).digest("hex")}`,
    measurement_policy_id: contract.measurement_policy_id,
    threshold_ms: contract.threshold_ms,
    warmup_samples: 1,
    measured_samples: 100,
    statistics: {
      kind: "percentile",
      percentile: 95,
      p50_ms: values[49],
      p95_ms: p95,
    },
    outcome: p95 <= contract.threshold_ms ? "passed" : "threshold_failed",
    traffic: {
      counts: [
        { fact_id: "analyst_sessions", value: 1 },
        { fact_id: "background_sessions", value: 0 },
      ],
      rates: [],
      conditions: [],
    },
    samples,
    predicate_evidence: null,
  });
}

test("report builder typing contract samples as its policy does and types into a slide of its deck", () => {
  const validate = (value, against = policy) => {
    assertSchema(validatePerformanceReportBuilderTypingContract, value);
    validateReportBuilderTypingCapabilities(value, against);
  };
  validate(contract);
  for (const mutate of [
    (value) => {
      value.criterion_id = "AC-043";
    },
    (value) => {
      value.predicate_id = "perf.typing_ack.v1";
    },
    (value) => {
      value.start_mark = "cartulary.workbook.typing_ack_accepted";
    },
    (value) => {
      value.fixture.slides = 59;
    },
    (value) => {
      value.fixture.background_sessions = 1;
    },
    (value) => {
      value.workload.typed_slide = 61;
    },
    (value) => {
      value.workload.consecutive_frames = 1;
    },
    (value) => {
      value.measured_samples = 40;
    },
    (value) => {
      value.threshold_ms = 101;
    },
  ]) {
    const invalid = structuredClone(contract);
    mutate(invalid);
    assert.throws(() => validate(invalid));
  }
  assert.throws(
    () =>
      validateReportBuilderTypingCapabilities(contract, {
        ...policy,
        measured_samples: 40,
      }),
    /sampling differs/u,
  );
});

test("report builder typing observation admits exact samples and refuses other workloads or statistics", () => {
  const validate = (value) => {
    validateSchemaSync(value.schema_id, value);
    validateProfileMeasurementObservation(root, profile, value);
  };
  validate(observation());
  const failed = observation((index) => (index % 10 === 0 ? 150 : 50));
  assert.equal(failed.outcome, "threshold_failed");
  validate(failed);
  for (const mutate of [
    (value) => {
      value.criterion_id = "AC-043";
    },
    (value) => {
      value.fixture_id = "cartulary.perf.large_grid.v1";
    },
    (value) => {
      value.fixture_digest = `sha256:${"0".repeat(64)}`;
    },
    (value) => {
      value.threshold_ms = 150;
    },
    (value) => {
      value.traffic.counts[1].value = 1;
    },
    (value) => {
      value.statistics.p95_ms -= 1;
    },
    (value) => {
      value.outcome = "threshold_failed";
    },
    (value) => {
      value.samples.pop();
      value.measured_samples = 99;
      value.statistics.p95_ms = [...value.samples]
        .filter((sample) => !sample.warmup)
        .map((sample) => sample.total_ms)
        .sort((a, b) => a - b)[93];
    },
    (value) => {
      value.samples[3].warmup = true;
    },
    (value) => {
      value.samples[4].stages_ms = [];
    },
  ]) {
    const invalid = structuredClone(observation());
    mutate(invalid);
    assert.throws(() => validate(invalid));
  }
  assert.throws(() =>
    validateProfileMeasurementObservation(
      root,
      { fixture_profile_id: "evidence_heavy_snapshot_v3" },
      observation(),
    ),
  );
});
