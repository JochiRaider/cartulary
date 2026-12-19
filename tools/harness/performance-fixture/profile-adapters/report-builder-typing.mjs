import { createHash } from "node:crypto";
import validatePerformanceReportBuilderTypingContract from "../../contract/generated/schema-validators/validateCartularyPerformanceReportBuilderTypingContract.cjs";
import { canonicalJSONString } from "../../contract/semantic-json.mjs";
import { readPerformanceContract } from "./large-grid.mjs";

const profileID = "report_deck_60_snapshot_v1";

// AC-693: typing in slide 30 of the fixture's 60-slide deck, one analyst and
// no other session, sampled as the interactive p95 policy samples.
export function validateReportBuilderTypingObservation(
  root,
  profile,
  observation,
) {
  //cartulary:reads contracts/performance/ac693.v1.json
  const contract = readPerformanceContract(
    root,
    "contracts/performance/ac693.v1.json",
    validatePerformanceReportBuilderTypingContract,
  );
  const digest = `sha256:${createHash("sha256").update(canonicalJSONString(contract.fixture)).digest("hex")}`;
  const traffic = {
    counts: [
      { fact_id: "analyst_sessions", value: contract.fixture.analyst_sessions },
      {
        fact_id: "background_sessions",
        value: contract.fixture.background_sessions,
      },
    ],
    rates: [],
    conditions: [],
  };
  if (
    profile.fixture_profile_id !== profileID ||
    observation.fixture_profile_id !== profileID ||
    observation.criterion_id !== contract.criterion_id ||
    observation.predicate_id !== contract.predicate_id ||
    observation.fixture_id !== contract.fixture.fixture_id ||
    observation.fixture_digest !== digest ||
    observation.measurement_policy_id !== contract.measurement_policy_id ||
    observation.threshold_ms !== contract.threshold_ms ||
    observation.statistics.kind !== "percentile" ||
    observation.statistics.percentile !== contract.percentile ||
    JSON.stringify(observation.traffic) !== JSON.stringify(traffic) ||
    observation.predicate_evidence !== null
  ) {
    throw new Error(
      "Report builder typing observation differs from its exact workload",
    );
  }
  const warmups = observation.samples.filter((sample) => sample.warmup).length;
  const values = observation.samples
    .filter((sample) => !sample.warmup)
    .map((sample) => sample.total_ms)
    .sort((a, b) => a - b);
  const p50 = values.length ? values[Math.ceil(values.length * 0.5) - 1] : null;
  const p95 = values.length
    ? values[Math.ceil((values.length * contract.percentile) / 100) - 1]
    : null;
  if (
    warmups !== observation.warmup_samples ||
    values.length !== observation.measured_samples ||
    observation.statistics.p50_ms !== p50 ||
    observation.statistics.p95_ms !== p95
  ) {
    throw new Error(
      "Report builder typing statistics differ from retained samples",
    );
  }
  observation.samples.forEach((sample, index) => {
    if (
      sample.sample_index !== index ||
      sample.warmup !== index < contract.warmup_passes ||
      JSON.stringify(sample.stages_ms) !==
        JSON.stringify([
          { fact_id: "accepted_to_visible_paint", value: sample.total_ms },
        ])
    ) {
      throw new Error(
        "Report builder typing samples are out of order or carry other stages",
      );
    }
  });
  if (
    ["passed", "threshold_failed"].includes(observation.outcome) &&
    (warmups !== contract.warmup_passes ||
      values.length !== contract.measured_samples ||
      observation.outcome !==
        (p95 <= contract.threshold_ms ? "passed" : "threshold_failed"))
  ) {
    throw new Error(
      "Report builder typing qualifying observation has incomplete sampling or the wrong outcome",
    );
  }
}
