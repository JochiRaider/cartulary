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
  resolveCommandInputs,
  resolveDeclaredTargetInputs,
  resolveMachineStatePaths,
} from "./harness-contract.mjs";
export { reloadSchemaValidators, validateSchema, validateSchemaSync } from "./schema-registry.mjs";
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

// This facade re-exports the validator registry by schema ID, which names
// every generated validator. The row runners and the modules a frontend
// workspace reaches therefore do not import it: everything a facade
// re-exports joins the cache key of whatever imports it (G100, G111). They
// import the modules they use, and validate with ./schema-validation.mjs.
//
// The runtime-binary registry is not re-exported here: it reads the execution
// topology. Its two users import ./runtime-binary-registry.mjs themselves.
