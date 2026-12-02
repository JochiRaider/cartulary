import { registerBoundariesTests as registerProjectionSQLTests } from "../static-analysis/tests/test-projection-sql.mjs";
import { registerBoundariesTests as registerGoImportInspectionTests } from "../static-analysis/tests/test-go-import-inspection.mjs";
import { registerBoundariesTests as registerSQLRelationsTests } from "../static-analysis/tests/test-sql-relations.mjs";
import { registerBoundariesTests as registerBackendMechanicsTests } from "../static-analysis/tests/test-backend-boundary-mechanics.mjs";
import { registerBoundariesTests as registerBackendPolicyTests } from "../static-analysis/tests/test-backend-boundary-policy.mjs";
import { registerBoundariesTests as registerInitializationBoundaryTests } from "./initialization-tests.mjs";
import { registerBoundariesTests as registerGeneratedArtifactsBoundaryTests } from "../generated-artifacts/tests/test-boundary-projections.mjs";
import { registerBoundariesTests as registerPerformanceFixtureBoundaryTests } from "../performance-fixture/tests/test-evidence-generation.mjs";
import { registerBoundariesTests as registerRuntimeBoundaryTests } from "../runtime/tests/test-producer-umask.mjs";
import { registerBoundariesTests as registerCommandSurfaceBoundaryTests } from "../command-surface/tests/test-contracts.mjs";
import { registerBoundariesTests as registerStaticAnalysisBoundaryTests } from "../static-analysis/tests/test-exact-file-sets.mjs";
import { registerBoundariesTests as registerTestCatalogBoundaryTests } from "../test-catalog/tests/test-contracts.mjs";
import "../generated-artifacts/tests/test-inspector-layout.mjs";
import "../static-analysis/tests/test-harness-imports.mjs";
import "../readiness/tests/test-acquisition-command.mjs";
import "../contract/tests/test-bootstrap-validator.mjs";
import "../runtime/tests/test-process-cleanup.mjs";
import "../runtime/tests/test-unit-execution-record.mjs";
import { registerBoundariesTests as registerBackendCLITests } from "../static-analysis/tests/test-backend-boundary-cli.mjs";
import { registerBoundariesTests as registerBackendAdmissionTests } from "../static-analysis/tests/test-backend-boundary-admission.mjs";

registerInitializationBoundaryTests();
registerGeneratedArtifactsBoundaryTests();
registerPerformanceFixtureBoundaryTests();
registerRuntimeBoundaryTests();
registerCommandSurfaceBoundaryTests();
registerStaticAnalysisBoundaryTests();
registerTestCatalogBoundaryTests();
registerBackendPolicyTests();
registerBackendMechanicsTests();
registerSQLRelationsTests();
registerBackendCLITests();
registerBackendAdmissionTests();

registerGoImportInspectionTests();

registerProjectionSQLTests();
