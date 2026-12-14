import { fixtureDigest, readPerformanceContract, validateLargeGridTraffic } from "./large-grid.mjs";
import validatePerformanceHistoryContract from "../../contract/generated/schema-validators/validateCartularyPerformanceHistoryContract.cjs";
import validatePerformanceLargeGridContract from "../../contract/generated/schema-validators/validateCartularyPerformanceLargeGridContract.cjs";

// changedRecords is the number of records whose rows an envelope workload's
// change set changes, and restoredLinks the links its rollback points back.
function envelopeShape(contract, workload) {
  const { timeline_paste: timeline, host_paste: host, entity_merge: merge } = contract.envelope;
  switch (workload) {
    case "timeline_paste_envelope": return { changedRecords: timeline.rows, restoredLinks: 0 };
    case "host_paste_envelope": return { changedRecords: host.rows, restoredLinks: 0 };
    case "entity_merge_envelope": return { changedRecords: merge.changed_rows, restoredLinks: merge.links };
    default: throw new Error(`History workload ${workload} has no envelope shape`);
  }
}

// Core 04 AC-011 history workloads and AC-668 envelope rollback workloads
// share one predicate contract, single-observation policy and stop mark.
export function validateHistoryObservation(root, profile, observation) {
  const contract = readPerformanceContract(root, "contracts/performance/history.v3.json", validatePerformanceHistoryContract);
  const shared = readPerformanceContract(root, "contracts/performance/large-grid.v1.json", validatePerformanceLargeGridContract);
  const predicate = contract.predicates.find(value => value.predicate_id === observation.predicate_id);
  if (!predicate || observation.fixture_profile_id !== profile.fixture_profile_id ||
      contract.fixture_contract_id !== shared.contract_id || observation.criterion_id !== predicate.criterion_id ||
      observation.fixture_id !== shared.fixture.fixture_id || observation.fixture_digest !== fixtureDigest(shared.fixture) ||
      observation.measurement_policy_id !== contract.measurement_policy_id || observation.threshold_ms !== contract.threshold_ms ||
      observation.statistics.kind !== "single" || observation.warmup_samples !== 0) {
    throw new Error("History identity, fixture, policy or statistics diverge from the predicate contract");
  }
  validateLargeGridTraffic(observation, shared.fixture);
  if (["passed", "threshold_failed"].includes(observation.outcome)) {
    const elapsed = observation.samples[0]?.total_ms;
    if (observation.samples.length !== 1 || observation.measured_samples !== 1 ||
        observation.samples[0].warmup || observation.samples[0].sample_index !== 0 ||
        observation.statistics.elapsed_ms !== elapsed ||
        observation.outcome !== (elapsed < contract.threshold_ms ? "passed" : "threshold_failed")) {
      throw new Error("History single observation, threshold or outcome is inconsistent");
    }
    const proof = observation.predicate_evidence;
    if (proof?.action_kind !== predicate.action || proof.view_schema_id !== predicate.view_schema_id ||
        proof.action_driver !== contract.action_driver || proof.inspector_scroll_policy !== contract.inspector_scroll_policy ||
        proof.row_version !== proof.prior_row_version + 1) {
      throw new Error("History action or revision proof is inconsistent");
    }
    if (predicate.workload === "timeline_history") {
      if (proof.kind !== "timeline_history") throw new Error("History proof kind does not match its workload");
    } else {
      const shape = envelopeShape(contract, predicate.workload);
      if (proof.kind !== "envelope_rollback" || proof.workload !== predicate.workload ||
          proof.changed_records !== shape.changedRecords || proof.restored_links !== shape.restoredLinks ||
          proof.visible_changed_rows > proof.changed_records) {
        throw new Error("Envelope rollback proof does not match its workload");
      }
    }
  }
}
