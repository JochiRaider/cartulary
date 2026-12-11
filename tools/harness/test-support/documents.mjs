import validateBrowserGroupResult from "../contract/generated/schema-validators/validateCartularyBrowserGroupResult.cjs";
import validateBrowserTargetResult from "../contract/generated/schema-validators/validateCartularyBrowserTargetResult.cjs";
import validateBrowserTlsTrust from "../contract/generated/schema-validators/validateCartularyBrowserTlsTrust.cjs";
import validateCryptographicBuildReceipt from "../contract/generated/schema-validators/validateCartularyCryptographicBuildReceipt.cjs";
import validateFrontendMeasurementAggregate from "../contract/generated/schema-validators/validateCartularyFrontendMeasurementAggregate.cjs";
import validateFrontendMeasurementObservation from "../contract/generated/schema-validators/validateCartularyFrontendMeasurementObservation.cjs";
import validateFrontendMeasurementSummary from "../contract/generated/schema-validators/validateCartularyFrontendMeasurementSummary.cjs";
import validateFrontendVisualCaptureIntent from "../contract/generated/schema-validators/validateCartularyFrontendVisualCaptureIntent.cjs";
import validateHarnessCleanupDiagnostic from "../contract/generated/schema-validators/validateCartularyHarnessCleanupDiagnostic.cjs";
import validateHarnessCleanupResults from "../contract/generated/schema-validators/validateCartularyHarnessCleanupResults.cjs";
import validateHarnessContractEvidence from "../contract/generated/schema-validators/validateCartularyHarnessContractEvidence.cjs";
import validateHarnessExecutionIndex from "../contract/generated/schema-validators/validateCartularyHarnessExecutionIndex.cjs";
import validateHarnessInvocationEnvelope from "../contract/generated/schema-validators/validateCartularyHarnessInvocationEnvelope.cjs";
import validateHarnessResourceSample from "../contract/generated/schema-validators/validateCartularyHarnessResourceSample.cjs";
import validateHarnessRetainedSecretScan from "../contract/generated/schema-validators/validateCartularyHarnessRetainedSecretScan.cjs";
import validateHarnessRowResult from "../contract/generated/schema-validators/validateCartularyHarnessRowResult.cjs";
import validateHarnessRunSummary from "../contract/generated/schema-validators/validateCartularyHarnessRunSummary.cjs";
import validateHarnessRuntimePlan from "../contract/generated/schema-validators/validateCartularyHarnessRuntimePlan.cjs";
import validateHarnessTargetSummary from "../contract/generated/schema-validators/validateCartularyHarnessTargetSummary.cjs";
import validateHarnessUnitEvent from "../contract/generated/schema-validators/validateCartularyHarnessUnitEvent.cjs";
import validateHarnessUnitEventPrefix from "../contract/generated/schema-validators/validateCartularyHarnessUnitEventPrefix.cjs";
import validateHarnessUnitResult from "../contract/generated/schema-validators/validateCartularyHarnessUnitResult.cjs";
import validateHarnessWorkGraph from "../contract/generated/schema-validators/validateCartularyHarnessWorkGraph.cjs";
import validateLocalReleaseInspection from "../contract/generated/schema-validators/validateCartularyLocalReleaseInspection.cjs";
import validateLocalReleaseReceipt from "../contract/generated/schema-validators/validateCartularyLocalReleaseReceipt.cjs";
import validatePackageOperationResult from "../contract/generated/schema-validators/validateCartularyPackageOperationResult.cjs";
import validatePerformanceFixtureSnapshot from "../contract/generated/schema-validators/validateCartularyPerformanceFixtureSnapshot.cjs";
import validatePerformanceFixtureSnapshotLease from "../contract/generated/schema-validators/validateCartularyPerformanceFixtureSnapshotLease.cjs";
import validatePresenceMeasurementProof from "../contract/generated/schema-validators/validateCartularyPresenceMeasurementProof.cjs";
import validateTestServicesLease from "../contract/generated/schema-validators/validateCartularyTestServicesLease.cjs";
import validateTestSupportInventory from "../contract/generated/schema-validators/validateCartularyTestSupportInventory.cjs";
import validateTestTargetSummary from "../contract/generated/schema-validators/validateCartularyTestTargetSummary.cjs";
import validateToolRunSummary from "../contract/generated/schema-validators/validateCartularyToolRunSummary.cjs";

// Builders for the harness documents more than one test builds (G131).
// Each family is built by hand in this module only: a test calls the
// builder with the fields its case is about, so a field the schema adds
// is given here once, as a default, and not in every test. A builder lays
// the caller's fields over the family's schema ID, as an object literal
// that names the ID first does, and adds nothing else until a schema
// change needs a default. A test that needs an invalid document builds one
// and then breaks it; one that spreads another family's document into this
// one passes `schema_id: <builder>.schemaID` after the spread.

/** The builder of one family: its schema ID, then the caller's fields; it carries the ID as schemaID. */
const document = (validator) => Object.assign((fields = {}) => ({ schema_id: validator.schemaID, ...fields }), { schemaID: validator.schemaID });

/** A BrowserGroupResult document. */
export const browserGroupResult = document(validateBrowserGroupResult);
/** A BrowserTargetResult document. */
// A target result names the groups it replayed, none unless a test says so.
export const browserTargetResult = Object.assign((fields = {}) => document(validateBrowserTargetResult)({ replayed_groups: [], ...fields }), { schemaID: validateBrowserTargetResult.schemaID });
/** A BrowserTlsTrust document. */
export const browserTlsTrust = document(validateBrowserTlsTrust);
/** A CryptographicBuildReceipt document. */
export const cryptographicBuildReceipt = document(validateCryptographicBuildReceipt);
/** A FrontendMeasurementAggregate document. */
export const frontendMeasurementAggregate = document(validateFrontendMeasurementAggregate);
/** A FrontendMeasurementObservation document. */
export const frontendMeasurementObservation = document(validateFrontendMeasurementObservation);
/** A FrontendMeasurementSummary document. */
export const frontendMeasurementSummary = document(validateFrontendMeasurementSummary);
/** A FrontendVisualCaptureIntent document. */
export const frontendVisualCaptureIntent = document(validateFrontendVisualCaptureIntent);
/** A HarnessCleanupDiagnostic document. */
export const harnessCleanupDiagnostic = document(validateHarnessCleanupDiagnostic);
/** A HarnessCleanupResults document. */
export const harnessCleanupResults = document(validateHarnessCleanupResults);
/** A HarnessContractEvidence document. */
export const harnessContractEvidence = document(validateHarnessContractEvidence);
/** A HarnessExecutionIndex document. */
export const harnessExecutionIndex = document(validateHarnessExecutionIndex);
/** A HarnessInvocationEnvelope document. */
export const harnessInvocationEnvelope = document(validateHarnessInvocationEnvelope);
/** A HarnessResourceSample document. */
export const harnessResourceSample = document(validateHarnessResourceSample);
/** A HarnessRetainedSecretScan document. */
export const harnessRetainedSecretScan = document(validateHarnessRetainedSecretScan);
/** A HarnessRowResult document. */
export const harnessRowResult = document(validateHarnessRowResult);
/** A HarnessRunSummary document. */
export const harnessRunSummary = document(validateHarnessRunSummary);
/** A HarnessRuntimePlan document. */
export const harnessRuntimePlan = document(validateHarnessRuntimePlan);

// A runtime plan's cache fact has no schema ID of its own, so the rule that
// keeps each family in one module cannot see it. Tests that build a plan
// take the fact from here, and a field the plan's schema adds to it is given
// once. A fact says a unit is not reused, with the reason, or is keyed, with
// the caller's key and items.
export const ineligibleCacheFact = (unitID, reason = "mode_off") => ({
  unit_id: unitID, eligible: false, reason, profile_id: null, policy: null,
  input_digest: null, dependency_strategy: null, dependency_digest: null, items: [],
});
export const eligibleCacheFact = (fields) => ({ eligible: true, reason: null, policy: "content_addressed", ...fields });
/** A HarnessTargetSummary document. */
export const harnessTargetSummary = document(validateHarnessTargetSummary);
/** A HarnessUnitEvent document. */
export const harnessUnitEvent = document(validateHarnessUnitEvent);
/** A HarnessUnitEventPrefix document. */
export const harnessUnitEventPrefix = document(validateHarnessUnitEventPrefix);
/** A HarnessUnitResult document. */
export const harnessUnitResult = document(validateHarnessUnitResult);
/** A HarnessWorkGraph document. */
export const harnessWorkGraph = document(validateHarnessWorkGraph);
/** A LocalReleaseInspection document. */
export const localReleaseInspection = document(validateLocalReleaseInspection);
/** A LocalReleaseReceipt document. */
export const localReleaseReceipt = document(validateLocalReleaseReceipt);
/** A PackageOperationResult document. */
export const packageOperationResult = document(validatePackageOperationResult);
/** A PerformanceFixtureSnapshot document. */
export const performanceFixtureSnapshot = document(validatePerformanceFixtureSnapshot);
/** A PerformanceFixtureSnapshotLease document. */
export const performanceFixtureSnapshotLease = document(validatePerformanceFixtureSnapshotLease);
/** A PresenceMeasurementProof document. */
export const presenceMeasurementProof = document(validatePresenceMeasurementProof);
/** A TestServicesLease document. */
export const testServicesLease = document(validateTestServicesLease);
/** A TestSupportInventory document. */
export const testSupportInventory = document(validateTestSupportInventory);
/** A TestTargetSummary document. */
export const testTargetSummary = document(validateTestTargetSummary);
/** A ToolRunSummary document. */
export const toolRunSummary = document(validateToolRunSummary);
