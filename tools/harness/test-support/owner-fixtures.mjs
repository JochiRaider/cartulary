// Private owner observations required by the harness contract fixtures.
export { browserAcquisitionLaunchArguments, createAcquisitionLaunch, recordAcquisitionProcess, readBrowserAcquisition, settleBrowserAcquisition } from "../browser/browser-acquisition.mjs";
export { validateFrontendAttachment } from "../browser/browser-session-evidence.mjs";
export { createRowSelectorResolver, playwrightSelection, resolveRowSelector } from "../test-catalog/selector-resolution.mjs";
export { discoverRunnerSources, sourceExclusionPolicy } from "../test-catalog/source-discovery.mjs";
export { loadCatalogMetadata, loadSelectedTestRows } from "../test-catalog/test-catalog.mjs";
export { validatePostgresFixturePolicy } from "../test-catalog/postgres-fixture-policy.mjs";
