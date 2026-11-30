import validateHarnessCapabilitySnapshot from "../contract/generated/schema-validators/validateCartularyHarnessCapabilitySnapshot.cjs";
import validateHarnessRunManifest from "../contract/generated/schema-validators/validateCartularyHarnessRunManifest.cjs";

// Builders for the run documents tests write by hand (G118). Each returns a
// valid document of the family's current schema, with the caller's fields
// laid over it, so a schema change edits the builder and not every test
// that needs a run root. A test that needs an invalid document builds a
// valid one and changes it.

const digest = `sha256:${"a".repeat(64)}`;

/** A host capability snapshot: one of everything, and a fixed digest. */
export function capabilitySnapshot(fields = {}) {
  return {
    schema_id: validateHarnessCapabilitySnapshot.schemaID, cpu_tokens: 2, memory_bytes: 1024, process_slots: 2, io_tokens: 1,
    postgres_lanes: 1, postgres_generations: 1, object_store_lanes: 1, writable_volume: true, port_lanes: 1,
    services: {}, sources: {}, snapshot_digest: digest, ...fields,
  };
}

/** A run manifest for runID, a dirty checkout and fixed digests. */
export function runManifest(fields = {}) {
  return {
    schema_id: validateHarnessRunManifest.schemaID, run_id: "synthetic", target: "test-slice",
    command_id: "cartulary.harness.command.test_slice.v5", declared_inputs: {},
    source_commit: "a".repeat(40), source_state: "dirty", source_digest: digest,
    toolchain_digest: digest, system_digest: digest, graph_digest: digest,
    capability_snapshot: capabilitySnapshot(), go_worker_budget: 2,
    cache_mode: "off", read_boundary: "enforced", instrumentation: { mode: "off", policy_digest: digest },
    started_at: "2026-10-09T00:00:00.000Z", ...fields,
  };
}
