import type { HistoryOperation } from "./workbookHistoryOperation";

export function historyOperationStatus(entry: HistoryOperation): string {
  switch (entry.phase) {
    case "preparing":
      return "Checking the action…";
    case "submitting":
      return "Waiting for the action result.";
    case "uncertain":
      return "The outcome is unknown; the action may have completed. Choose Send again to check it.";
    case "rejected":
      return entry.failure?.kind === "client_txn_conflict"
        ? "This request conflicts with an earlier one. Review current history before confirming a new one."
        : "Action not completed. Review current history before trying again.";
    case "acknowledged":
      return entry.reconciliation === "required"
        ? "Action completed. The view still needs a refresh."
        : entry.reconciliation === "complete"
          ? "Action completed."
          : "Action completed; refreshing the workbook.";
  }
}
