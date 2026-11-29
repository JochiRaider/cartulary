export {
  createSecureWriteStream,
  secureMkdir,
  secureWriteFile,
} from "./artifact-writer.mjs";
export { openDirectory } from "./secure-directory.mjs";
export { assertMachineEvidencePath, assertRetainedArtifactFile, readRetainedArtifactBytes, readRetainedTextBytes } from "./artifact-reader.mjs";
export {
  newestTargetArtifact,
} from "./artifact-discovery.mjs";
export {
  classifyExecutionFailure,
  classifyExecutionFailureReason,
  createFailureClassCounts,
  createFailureReasonCounts,
  defaultReasonForFailureClass,
  failureClassOrder,
  failureFieldsForJSON,
  failureHeadlineForSummary,
  failureReasonOrder,
  normalizeFailureClass,
  normalizeFailureRecord,
  normalizeFailureReason,
  primaryPublicFailure,
  publicExitCodeForFailure,
  publicExitCodeForFailures,
  publicExitCodeForSummary,
} from "./failure-taxonomy.mjs";
export {
  HarnessConfigError,
  compactJSONString,
  generateTestRouteToken,
  prettyJSONString,
  preflightPublicTarget,
  redactionMarker,
  redactString,
  redactValue,
  repoRoot,
  resolveRetainedArtifactIdentity,
  resolveOutputMode,
  targetPolicy,
  testRouteTokenValid,
  validatePreparedArtifactIdentity,
  validateResultRoot,
  validateSchema,
  validateSchemaSync,
  reloadSchemaValidators,
  resolveCommandInputs,
  resolveDeclaredTargetInputs,
  resolveMachineStatePaths,
} from "./harness-contract.mjs";
export { findFilesNamed } from "./result-artifacts.mjs";
export { relToRepo, resolveRepoPath } from "./repo-paths.mjs";
export { createRunnerContext, runnerEnv } from "./runner-context.mjs";
export { parseStrictJSON } from "./strict-json.mjs";
export {
  canonicalJSONString,
  semanticJSONDigest,
  semanticJSONSHA256,
} from "./semantic-json.mjs";

export { browserFixtureDiagnostic } from "./browser-fixture-diagnostic.mjs";
export { maximumPhasesPerUnit, phases as instrumentationPhases, signals as instrumentationSignals } from "./generated/instrumentation-definitions.mjs";

// The runtime-binary registry is not re-exported here. It reads the
// execution topology, and this facade is imported by the row runners and by
// code the frontend workspace reaches: everything it re-exports joins their
// cache keys. Its two users import ./runtime-binary-registry.mjs themselves.
