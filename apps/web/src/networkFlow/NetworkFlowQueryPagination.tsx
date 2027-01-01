import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import type { CSSProperties } from "react";
import { Button } from "../shared/controls/controls";
import { ListPaging } from "../shared/ListPaging";
import type { NetworkFlowPageNavigation } from "./useNetworkFlowPagedQuery";

export type NetworkFlowPageFeedback = {
  readonly message: string;
  readonly retained: boolean;
};

export function pageFailureFeedback(
  page: NetworkFlowPageNavigation,
): NetworkFlowPageFeedback {
  const attempt = page.failed;
  const failure =
    attempt?.command === "restart"
      ? "Could not restart at page one."
      : attempt?.command === "refresh"
        ? `Could not refresh page ${attempt.destination}.`
        : attempt
          ? `Could not load page ${attempt.destination}.`
          : "Results are unavailable.";
  const retained = page.pageNumber !== null;
  return {
    retained,
    message: [
      failure,
      retained ? `Showing page ${page.pageNumber}.` : "",
      page.error?.message,
    ]
      .filter(Boolean)
      .join(" "),
  };
}

/**
 * The paging of a Network Flow result with the list's own commands. Refresh
 * and the recovery command do not depend on paging; the status names a read
 * in flight or what a restart did.
 */
export function NetworkFlowQueryPagination({
  focusList,
  page,
  onRefreshResource,
}: {
  readonly focusList: () => void;
  readonly page: NetworkFlowPageNavigation;
  readonly onRefreshResource: () => void;
}) {
  const pending = page.pending;
  const progress =
    pending?.command === "restart"
      ? (page.notice ?? "Restarting at page one.")
      : pending?.command === "refresh"
        ? `Refreshing page ${pending.destination}`
        : pending
          ? `Loading page ${pending.destination}`
          : page.error === null
            ? page.notice
            : null;
  const recovery =
    page.recovery === "retry" && page.failed
      ? {
          label:
            page.failed.command === "refresh"
              ? "Retry refresh"
              : `Retry page ${page.failed.destination}`,
          invoke: page.retry,
          enabled: true,
        }
      : page.recovery === "refresh_resource"
        ? { label: "Refresh tables", invoke: onRefreshResource, enabled: true }
        : {
            label: "Restart query",
            invoke: page.restart,
            // A read refused at a limit is refused again (Design §10.8).
            enabled:
              page.recovery !== "reduce_scope" &&
              page.canRestart &&
              (page.pageNumber !== null || page.failed !== null),
          };
  const recoveryDisabled =
    !recovery.enabled ||
    (pending !== null &&
      (recovery.invoke !== page.restart || pending.command === "restart"));
  return (
    <ListPaging
      className="network-flow-pagination"
      focusList={focusList}
      label="Network Flow result pages"
      next={{ available: page.canNext && pending === null, go: page.nextPage }}
      paged={page.paged}
      position={`Page ${page.pageNumber}`}
      previous={{
        available: page.canPrevious && pending === null,
        go: page.previousPage,
      }}
      style={paginationStyle}
    >
      <span
        aria-live="polite"
        aria-atomic="true"
        data-testid={networkAnalysisTestId("page-status")}
      >
        {progress}
      </span>
      <Button
        tone="secondary"
        disabled={!page.canRefresh || pending !== null}
        onClick={page.refresh}
      >
        Refresh page
      </Button>
      <Button
        tone="secondary"
        disabled={recoveryDisabled}
        onClick={() => {
          recovery.invoke();
        }}
      >
        {recovery.label}
      </Button>
    </ListPaging>
  );
}

const paginationStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "flex-end",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  borderBlockStart: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
  fontSize: "0.8125rem",
} satisfies CSSProperties;
