#!/usr/bin/env node

import { createHash } from "node:crypto";
import { existsSync } from "node:fs";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import { readRetainedArtifactBytes } from "../contract/artifact-reader.mjs";
import { secureMkdir, secureWriteFile } from "../contract/artifact-writer.mjs";
import { primaryPublicFailure, publicExitCodeForFailure } from "../contract/failure-taxonomy.mjs";
import { validateSchemaSync } from "../contract/schema-registry.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import {
  groupRowsByPerformanceFixture,
  validateProfileMeasurementObservation,
} from "../performance-fixture/index.mjs";
import { buildFrontendVisualReconciliation } from "./frontend-visual-reconciliation.mjs";
import {
  buildFrontendVisualGoldenManifest,
  goldenManifestPath,
  visualSnapshotRoot,
} from "./frontend-visual-golden-manifest.mjs";
import {
  collectFinalizedMeasurementSummaries,
  currentUnitEventSource,
  readMeasurementSchedulerEvidenceForGroups,
} from "./frontend-measurement-evidence.mjs";
import { promoteVisualSnapshotCandidate, writeVisualManifestCandidate } from "./visual-snapshot-promotion.mjs";
import { loadTestCatalog } from "../test-catalog/index.mjs";
import { readBrowserUnitResult, readReplayedBrowserUnits, readUnlaunchedBrowserFailures } from "./browser-target-outcomes.mjs";
import { CommandFailure, reportCommandFailure } from "../runtime/command-failure.mjs";
import { readRendererEvidence } from "./renderer-attachment.mjs";
import validateBrowserGroupResult from "../contract/generated/schema-validators/validateCartularyBrowserGroupResult.cjs";
import validateBrowserTargetResult from "../contract/generated/schema-validators/validateCartularyBrowserTargetResult.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(scriptDir, "../../..");

function parse(argv) {
  const options = {
    target: "",
    groups: [],
    groupTargets: new Map(),
    children: [],
    groupUnits: new Map(),
  };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--target") options.target = argv[++index] ?? "";
    else if (arg === "--groups") options.groups.push(...(argv[++index] ?? "").split(",").filter(Boolean));
    else if (arg === "--group-targets" || arg === "--group-units") {
      for (const entry of (argv[++index] ?? "").split(",").filter(Boolean)) {
        const separator = entry.lastIndexOf("=");
        if (separator < 1) throw new Error("invalid browser group target mapping");
        const mapping = arg === "--group-targets" ? options.groupTargets : options.groupUnits;
        if (mapping.has(entry.slice(0, separator))) throw new Error("duplicate browser group mapping");
        mapping.set(entry.slice(0, separator), entry.slice(separator + 1));
      }
    }
    else if (arg === "--children") options.children = (argv[++index] ?? "").split(",").filter(Boolean);
    else throw new Error("invalid browser target finalizer arguments");
  }
  if (
    !options.target ||
    options.groups.length === 0 ||
    options.groupTargets.size !== options.groups.length ||
    options.groupUnits.size !== options.groups.length ||
    new Set(options.groups).size !== options.groups.length ||
    options.groups.some((group) => !options.groupTargets.has(group) || !options.groupUnits.get(group)?.startsWith("browser_group:"))
  ) {
    throw new Error("browser target finalizer requires target and exact group targets");
  }
  return options;
}

function safeID(value) {
  return value.replaceAll(/[^A-Za-z0-9_.+-]+/gu, "-");
}

function runRoot() {
  const results = process.env.CARTULARY_TEST_RESULTS_DIR;
  const runID = process.env.CARTULARY_TEST_RUN_ID;
  if (!results || !runID) throw new Error("browser target finalizer requires result-root identity");
  return path.resolve(root, results, runID);
}

function groupResult(base, groupID, target) {
  const relative = `${target}/browser-groups/${groupID}/browser-group-result.json`;
  let bytes;
  try {
    bytes = readRetainedArtifactBytes(base, relative, 16 * 1024 * 1024);
  } catch (error) {
    if (error.code === "ENOENT") return null;
    throw error;
  }
  const file = path.join(base, relative);
  const result = parseStrictJSON(bytes.toString("utf8"));
  assertSchema(validateBrowserGroupResult, result);
  if (result.group_id !== groupID || result.target_id !== target) throw new Error("browser group result identity mismatch");
  const renderer = readRendererEvidence(base, result, process.env.CARTULARY_TEST_RUN_ID);
  return {
    renderer,
    file,
    bytes,
    result,
  };
}


function sha256(bytes) {
  return `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
}

function relativeToRun(base, file) {
  const relative = path.relative(base, file).replaceAll("\\", "/");
  if (!relative || relative.startsWith("../") || path.isAbsolute(relative)) {
    throw new Error(`browser target artifact escapes run root: ${file}`);
  }
  return relative;
}

function rendererAttestationPaths(groups) {
  return [...new Set(groups.map(group => group.renderer.attestationPath))];
}

async function measurementSchedulerOverlapCount(base, groups) {
  const states = await readMeasurementSchedulerEvidenceForGroups(
    currentUnitEventSource(base),
    groups.map((group) => group.result),
  );
  return [...states.values()].reduce((total, state) => total + state.overlap_count, 0);
}

async function writeTargetResult(base, options, groups, outcomes, replayed) {
  if (new Set(groups.map(group => group.result.renderer_borrow.borrow_id)).size !== groups.length) throw new Error("renderer borrow claimed by multiple groups");
  const targetDirectory = path.join(base, options.target);
  const output = path.join(targetDirectory, "browser-target-result.json");
  if (existsSync(output)) {
    throw new Error(`browser target result is immutable: ${output}`);
  }
  secureMkdir(targetDirectory);
  const artifacts = [];
  let visualReconciliation = null;
  let visualPromotion = null;
  let measurementAggregate = null;
  if (options.target === "browser-e2e-measurement") {
    const catalog = loadTestCatalog(root);
    const selectedRows = groups.flatMap((group) =>
      group.result.selected_rows.map((rowID) => {
        const row = catalog.rowByID.get(rowID);
        if (!row) throw new Error(`measurement target references unknown row ${rowID}`);
        return row;
      }),
    );
    const fixtureGroups = groupRowsByPerformanceFixture(root, selectedRows);
    if (fixtureGroups.length > 0) {
      const aggregateSchemaIDs = new Set(
        fixtureGroups.map(
          (fixtureGroup) => fixtureGroup.profile.artifact_policy.aggregate_schema_id,
        ),
      );
      if (aggregateSchemaIDs.size !== 1) {
        throw new Error("measurement profile groups select mixed aggregate generations");
      }
      const profileGroups = [];
      for (const fixtureGroup of fixtureGroups) {
        const profiledGroups = groups.filter((group) =>
          group.result.selected_rows.some((rowID) =>
            fixtureGroup.row_ids.includes(rowID),
          ),
        );
        const schedulerOverlapCount = await measurementSchedulerOverlapCount(
          base,
          profiledGroups,
        );
        if (schedulerOverlapCount !== 0) {
          throw new Error(
            `measurement quiet interval overlapped ${schedulerOverlapCount} ordinary units`,
          );
        }
        const summaryPaths = profiledGroups.map((group) =>
          path.join(
            path.dirname(group.file),
            `frontend-measurement-summary.${fixtureGroup.profile.artifact_policy.summary_schema_id.split(".").at(-1)}.json`,
          ),
        );
        const summaries = collectFinalizedMeasurementSummaries({
          buildSchemaID: fixtureGroup.profile.artifact_policy.build_schema_id,
          objectPopulation: fixtureGroup.profile.object_population,
          expectedPredicateIDs: fixtureGroup.predicate_ids,
          leaseSchemaID: fixtureGroup.profile.artifact_policy.lease_schema_id,
          observationSchemaID:
            fixtureGroup.profile.artifact_policy.observation_schema_id,
          runRoot: base,
          summarySchemaID: fixtureGroup.profile.artifact_policy.summary_schema_id,
          summaryPaths,
          validateObservation(observation) {
            validateProfileMeasurementObservation(
              root,
              fixtureGroup.profile,
              observation,
            );
          },
        });
        const actualRowIDs = summaries
          .map((entry) => entry.summary.row_id)
          .sort();
        if (JSON.stringify(actualRowIDs) !== JSON.stringify(fixtureGroup.row_ids)) {
          throw new Error("measurement summaries have inconsistent row provenance");
        }
        const fixtureProfileIDs = new Set(
          summaries.map((entry) => entry.summary.fixture_profile_id),
        );
        const snapshotKeys = new Set(
          summaries.map((entry) => entry.summary.snapshot_key),
        );
        const buildArtifacts = new Map(
          summaries.map((entry) => [
            JSON.stringify(entry.summary.build_artifact),
            entry.summary.build_artifact,
          ]),
        );
        const leaseArtifactPaths = new Set(
          summaries.map((entry) => entry.summary.lease_artifact.path),
        );
        const cloneOrdinals = new Set(
          summaries.map((entry) => entry.summary.clone_ordinal),
        );
        if (
          fixtureProfileIDs.size !== 1 ||
          snapshotKeys.size !== 1 ||
          buildArtifacts.size !== 1 ||
          leaseArtifactPaths.size !== summaries.length ||
          cloneOrdinals.size !== summaries.length ||
          summaries.length !== fixtureGroup.row_ids.length
        ) {
          throw new Error("measurement summaries have inconsistent snapshot provenance");
        }
        profileGroups.push({
          fixture_profile_id: [...fixtureProfileIDs][0],
          snapshot_key: [...snapshotKeys][0],
          builder_count: 1,
          clone_count: summaries.length,
          scheduler_overlap_count: schedulerOverlapCount,
          build_artifact: [...buildArtifacts.values()][0],
          summary_artifacts: summaries
            .map((entry) => ({
              role: "frontend_measurement_summary",
              path_kind: "file",
              format: "json",
              path: relativeToRun(base, entry.file),
              sha256: sha256(entry.bytes),
            }))
            .sort((left, right) => left.path.localeCompare(right.path)),
          rollups: summaries
            .map((entry) => ({
              predicate_id: entry.summary.rollup.predicate_id,
              sample_count: entry.summary.rollup.sample_count,
              statistics: entry.summary.rollup.statistics,
              threshold_ms: entry.summary.rollup.threshold_ms,
              outcome: entry.summary.rollup.outcome,
            }))
            .sort((left, right) =>
              left.predicate_id.localeCompare(right.predicate_id),
            ),
        });
      }
      measurementAggregate = {
        schema_id: [...aggregateSchemaIDs][0],
        target_id: options.target,
        status: profileGroups.some(group => group.rollups.some(rollup => rollup.outcome === "predicate_failed"))
          ? "predicate_failed"
          : profileGroups.some((group) =>
          group.rollups.some((rollup) => rollup.outcome === "threshold_failed"),
        )
          ? "threshold_failed"
          : "qualified",
        profile_groups: profileGroups.sort((left, right) =>
          left.fixture_profile_id.localeCompare(right.fixture_profile_id) ||
          left.snapshot_key.localeCompare(right.snapshot_key),
        ),
      };
      validateSchemaSync(measurementAggregate.schema_id, measurementAggregate);
      const aggregateOutput = path.join(
        targetDirectory,
        "frontend-measurement-aggregate.json",
      );
      const aggregateBytes = Buffer.from(
        `${JSON.stringify(measurementAggregate, null, 2)}\n`,
        "utf8",
      );
      secureWriteFile(aggregateOutput, aggregateBytes);
      artifacts.push({
        kind: `frontend_measurement_aggregate_${measurementAggregate.schema_id.split(".").at(-1)}`,
        ref: relativeToRun(base, aggregateOutput),
        sha256: sha256(aggregateBytes),
      });
    }
  }
  if (
    options.target === "browser-e2e-visual" ||
    options.target === "browser-e2e-visual-update"
  ) {
    const reconciliationOutput = path.join(
      targetDirectory,
      "frontend-visual-reconciliation.json",
    );
    if (existsSync(reconciliationOutput)) {
      throw new Error(
        `frontend visual reconciliation is immutable: ${reconciliationOutput}`,
      );
    }
    const snapshotDirectory =
      options.target === "browser-e2e-visual-update"
        ? path.join(targetDirectory, "snapshot-scratch")
        : path.join(root, visualSnapshotRoot);
    const candidateGoldenManifest =
      options.target === "browser-e2e-visual-update"
        ? buildFrontendVisualGoldenManifest({
            root,
            snapshotRoot: snapshotDirectory,
          })
        : null;
    if (candidateGoldenManifest !== null) {
      const candidateManifest = path.join(
        targetDirectory,
        "frontend-visual-golden-manifest.candidate.json",
      );
      writeVisualManifestCandidate(candidateManifest, candidateGoldenManifest);
      visualPromotion = {
        sourceSnapshots: path.join(root, visualSnapshotRoot),
        candidateSnapshots: snapshotDirectory,
        sourceManifest: path.join(root, goldenManifestPath),
        candidateManifest,
        snapshotBackup: path.join(targetDirectory, "snapshot-backup"),
        manifestBackup: path.join(
          targetDirectory,
          "golden-manifest-backup.json",
        ),
      };
    }
    visualReconciliation = buildFrontendVisualReconciliation({
      root,
      reportPaths: groups.map((group) =>
        path.join(path.dirname(group.file), "playwright-report.json"),
      ),
      selectedRowsByReport: new Map(groups.map((group) => [path.join(path.dirname(group.file), "playwright-report.json"), group.result.selected_rows])),
      attemptPassed: groups.every((group) => group.result.status === "pass"),
      snapshotDirectory,
      rendererAttestationPaths: rendererAttestationPaths(groups),
      candidateGoldenManifest,
    });
    validateSchemaSync(visualReconciliation.schema_id, visualReconciliation);
    const reconciliationBytes = Buffer.from(
      `${JSON.stringify(visualReconciliation, null, 2)}\n`,
      "utf8",
    );
    secureWriteFile(reconciliationOutput, reconciliationBytes);
    artifacts.push({
      kind: "frontend_visual_reconciliation",
      ref: relativeToRun(base, reconciliationOutput),
      sha256: sha256(reconciliationBytes),
    });
  }
  const sessionsByID = new Map();
  for (const group of groups) {
    const existing = sessionsByID.get(group.result.browser_session_id);
    const session = {
      browser_session_id: group.result.browser_session_id,
      runtime_profile_id: group.result.runtime_profile_id,
      service_requirement: group.result.service_requirement,
      artifacts: group.result.session_artifacts,
    };
    if (existing && JSON.stringify(existing) !== JSON.stringify(session)) {
      throw new Error(
        `browser session ${group.result.browser_session_id} has conflicting target evidence`,
      );
    }
    sessionsByID.set(group.result.browser_session_id, session);
  }
  const payload = {
    schema_id: validateBrowserTargetResult.schemaID,
    target_id: options.target,
    status:
      groups.every((group) => group.result.status === "pass") &&
      outcomes.every((outcome) => outcome.status === "passed") &&
      (visualReconciliation === null || visualReconciliation.status === "pass") &&
      (measurementAggregate === null || measurementAggregate.status === "qualified")
        ? "pass"
        : "fail",
    replayed_groups: replayed,
    group_results: groups
      .map((group) => ({
        group_id: group.result.group_id,
        browser_session_id: group.result.browser_session_id,
        ref: relativeToRun(base, group.file),
        sha256: sha256(group.bytes),
      }))
      .sort((left, right) => left.group_id.localeCompare(right.group_id)),
    sessions: [...sessionsByID.values()].sort((left, right) =>
      left.browser_session_id.localeCompare(right.browser_session_id),
    ),
    ...(artifacts.length > 0 ? { artifacts } : {}),
    generated_at: new Date().toISOString(),
  };
  const registry = visualReconciliation === null ? null : {
    base,
    sha256: visualReconciliation.source_refs.find(ref => ref.kind === "fixture_registry")?.sha256,
  };
  publishBrowserTargetResult(output, payload, visualPromotion, { registry });
  return payload;
}

// The scheduler gates every snapshot group on this operation. Check the
// current run's receipt at publication too: reconciliation must have used
// the same registry the operation approved before the groups started.
function requireValidatedRegistry(registry) {
  if (!registry || !/^[0-9a-f]{64}$/u.test(registry.sha256)) {
    throw new Error("missing visual registry evidence for reconciliation");
  }
  const result = readBrowserUnitResult(registry.base, "operation:harness.visual_registry_check");
  if (result.status !== "passed" || result.exit_code !== 0 || result.signal !== null ||
      result.failure_class !== null || result.failure_reason !== null || result.missing_outputs.length) {
    throw new Error("visual registry check did not pass");
  }
  for (const file of ["visual-registry/visual-registry-metadata.json", "visual-registry/visual-fixture-matrix.json"]) {
    if (!result.evidence_outputs.includes(file)) throw new Error(`missing visual registry evidence: ${file}`);
    const metadata = parseStrictJSON(readRetainedArtifactBytes(registry.base, file, 1024 * 1024).toString("utf8"));
    if (metadata.evidence_kind !== "static_metadata" || metadata.registry_sha256 !== registry.sha256) {
      throw new Error(`visual registry evidence does not match reconciliation: ${file}`);
    }
  }
}

// The target receipt is the last fallible publication before the transactional
// golden swap. Keep this boundary explicit so a failed receipt cannot promote.
export function publishBrowserTargetResult(output, payload, visualPromotion, {
  registry = null,
  validate = validateSchemaSync,
  write = secureWriteFile,
  promote = promoteVisualSnapshotCandidate,
} = {}) {
  validate(payload.schema_id, payload);
  if (payload.status === "pass" && (visualPromotion !== null || registry !== null)) {
    requireValidatedRegistry(registry);
  }
  write(output, `${JSON.stringify(payload, null, 2)}\n`);
  if (visualPromotion !== null && payload.status === "pass") promote(visualPromotion);
}

export async function finalizeBrowserTarget(options, base, eventSource) {
  const groups = options.groups
    .map((group) =>
      groupResult(base, group, options.groupTargets.get(group)),
    )
    .filter((group) => group !== null);
  const outcomes = options.groups.map((group) => readBrowserUnitResult(base, options.groupUnits.get(group)));
  // A group without a result is replayed when its lifecycle says so: its
  // entry is its unit result, with no renderer or session evidence. Visual
  // and measurement groups are never reused (TH-HARNESS-REQ-807).
  const launched = new Set(groups.map((group) => group.result.group_id));
  const missing = options.groups.filter((group) => !launched.has(group));
  const replayedUnits = missing.length ? await readReplayedBrowserUnits(eventSource ?? currentUnitEventSource(base), missing.map((group) => options.groupUnits.get(group))) : new Set();
  const replayed = missing.filter((group) => replayedUnits.has(options.groupUnits.get(group))).map((group) => {
    const unitID = options.groupUnits.get(group);
    if (["browser-e2e-visual", "browser-e2e-visual-update", "browser-e2e-measurement"].includes(options.target)) {
      throw new Error(`browser target ${options.target} cannot take a replayed group: ${group}`);
    }
    const outcome = outcomes.find((entry) => entry.unit_id === unitID);
    const relative = `unit-results/${safeID(unitID)}.json`;
    if (outcome?.status !== "passed" || outcome.items_run.length !== 0) throw new Error(`replayed browser group ${group} has no passed replay result`);
    return { group_id: group, unit_id: unitID, unit_result_ref: relative, unit_result_sha256: sha256(readRetainedArtifactBytes(base, relative, 1024 * 1024)) };
  }).sort((left, right) => left.group_id.localeCompare(right.group_id));
  for (const group of groups) {
    const id = options.groupUnits.get(group.result.group_id);
    const outcome = outcomes.find((entry) => entry.unit_id === id);
    if (group.result.renderer_borrow.unit_id !== id || !outcome?.evidence_outputs.includes(relativeToRun(base, group.file))) {
      throw new Error("browser result does not belong to its canonical consuming unit");
    }
  }
  const complete = groups.length + replayed.length === options.groups.length;
  const failures = groups.flatMap(({ result }) => {
    const rows = result.row_results.filter(row => row.failure_reason !== null);
    if (rows.length || result.status === "pass") return rows;
    // A group can fail during physical release after every row passed.
    return [{ failure_class: result.exit_code === 12 ? "harness" : "unknown",
      failure_reason: result.exit_code === 12 ? "cleanup_error" : "unknown_failure" }];
  });
  failures.push(...outcomes.filter(outcome => outcome.failure_reason !== null));
  if (!complete) {
    const replayedIDs = new Set(replayed.map((entry) => entry.group_id));
    failures.push(...await readUnlaunchedBrowserFailures(base, { ...options, groups: options.groups.filter((group) => !replayedIDs.has(group)) }, groups, eventSource ?? currentUnitEventSource(base)));
    const failure = primaryPublicFailure(failures);
    process.stderr.write(`browser target ${options.target} has unlaunched groups; complete target evidence unavailable\n`);
    throw new CommandFailure("browser target dependencies did not launch", failure);
  }
  const targetResult = await writeTargetResult(base, options, groups, outcomes, replayed);
  if (targetResult.status !== "pass") {
    const failure = primaryPublicFailure(failures, { failure_class: "product", failure_reason: "test_assertion_failure" });
    process.stderr.write(`browser target ${options.target} contains failed groups or target artifacts\nfailure_class=${failure.failure_class} failure_reason=${failure.failure_reason}\n`);
    throw new CommandFailure("browser target failed", failure);
  }

}

async function main() { return finalizeBrowserTarget(parse(process.argv.slice(2)), runRoot()); }

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) main().catch((error) => {
  process.stderr.write("browser target evidence finalization failed\n");
  process.exitCode = publicExitCodeForFailure(reportCommandFailure(root, error, { failure_class: "artifact", failure_reason: "artifact_error" }));
});
