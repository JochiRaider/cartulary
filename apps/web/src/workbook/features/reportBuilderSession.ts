import {
  browserSessionStorage,
  clearBuilderRecovery,
} from "../../reportBuilder/recoveryStorage";

// The app's sign-out and account-change hook for the Report builder. It names
// only the builder's session-storage records, so calling it loads nothing of
// the builder itself.
export function clearReportBuilderRecovery() {
  clearBuilderRecovery(browserSessionStorage());
}

export {
  ExportRecovery,
  ExportRecoveryContext,
} from "../../reportBuilder/exportRecovery";
