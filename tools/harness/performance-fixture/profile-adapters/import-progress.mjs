import { fixtureDigest, readPerformanceContract, validateLargeGridTraffic } from "./large-grid.mjs";
import validatePerformanceImportApplyContract from "../../contract/generated/schema-validators/validateCartularyPerformanceImportApplyContract.cjs";
import validatePerformanceImportDiscoveryContract from "../../contract/generated/schema-validators/validateCartularyPerformanceImportDiscoveryContract.cjs";
import validatePerformanceLargeGridContract from "../../contract/generated/schema-validators/validateCartularyPerformanceLargeGridContract.cjs";

export function validateImportProgressObservation(root, profile, observation) {
  const contracts = [
    ["discovery", readPerformanceContract(root, "contracts/performance/import-discovery.v2.json", validatePerformanceImportDiscoveryContract.schemaID)],
    ["apply", readPerformanceContract(root, "contracts/performance/import-apply.v2.json", validatePerformanceImportApplyContract.schemaID)],
  ];
  const admitted = contracts.find(([, value]) => value.predicates.some(predicate => predicate.predicate_id === observation.predicate_id));
  if (!admitted) throw new Error("Import predicate is not admitted");
  const [purpose, contract] = admitted;
  const shared = readPerformanceContract(root, "contracts/performance/large-grid.v1.json", validatePerformanceLargeGridContract.schemaID);
  const predicate = contract.predicates.find(value => value.predicate_id === observation.predicate_id);
  if (!predicate || profile.fixture_profile_id !== contract.fixture_profile_id || observation.fixture_profile_id !== profile.fixture_profile_id ||
      contract.fixture_contract_id !== shared.contract_id || observation.criterion_id !== contract.criterion_id ||
      observation.fixture_id !== shared.fixture.fixture_id || observation.fixture_digest !== fixtureDigest(shared.fixture) ||
      observation.measurement_policy_id !== contract.measurement_policy_id || observation.threshold_ms !== contract.threshold_ms ||
      observation.statistics.kind !== "single" || observation.warmup_samples !== 0) {
    throw new Error("Import progress identity, fixture, policy or statistics diverge from the predicate contract");
  }
  validateLargeGridTraffic(observation, shared.fixture);
  if (["passed", "threshold_failed"].includes(observation.outcome)) {
    const elapsed = observation.samples[0]?.total_ms;
    if (observation.samples.length !== 1 || observation.measured_samples !== 1 ||
        observation.samples[0].warmup || observation.samples[0].sample_index !== 0 ||
        observation.statistics.elapsed_ms !== elapsed ||
        observation.outcome !== (elapsed <= contract.threshold_ms ? "passed" : "threshold_failed")) {
      throw new Error("Import progress single observation, threshold or outcome is inconsistent");
    }
    const proof = observation.predicate_evidence;
    if (proof?.kind !== `import_${purpose}` || proof.source_format !== predicate.kind) {
      throw new Error("Import progress format or job proof is inconsistent");
    }
  }
}
