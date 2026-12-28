import {
  browserSessionStorage,
  clearBuilderRecovery,
  holdsUnsavedDecks,
} from "../../reportBuilder/recoveryStorage";

// The app's hooks for the Report builder's unsaved work: its removal on
// sign-out or a change of account, and whether closing the tab would lose it.
// They name only the builder's session-storage records, so calling them loads
// nothing of the builder itself.
export function clearReportBuilderRecovery() {
  clearBuilderRecovery(browserSessionStorage());
}

export function hasUnsavedReportBuilderDecks() {
  return holdsUnsavedDecks(browserSessionStorage());
}

export {
  ExportRecovery,
  ExportRecoveryContext,
} from "../../reportBuilder/exportRecovery";
