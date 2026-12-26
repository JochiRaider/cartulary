import { Button } from "../../shared/controls/controls";
import { countNoun } from "../../shared/countNoun";
import { ListPaging } from "../../shared/ListPaging";
import type { WorkbookOperationFailure } from "../mutations/workbookOperationOutcome";
import type { WorkbookCandidate } from "../ports/WorkbookCandidateReadPort";
import type {
  WorkbookCandidateDiscovery,
  WorkbookCandidateDiscoverySnapshot,
} from "../services/WorkbookCandidateDiscovery";

type ReadAction = "first" | "previous" | "next" | "refresh" | "retry";

export function workbookCandidateAuthorizationMessage(
  failure: WorkbookOperationFailure | null,
) {
  return failure?.kind === "authentication_required"
    ? "Session authorization needs recovery."
    : "Incident access needs verification.";
}

/**
 * Read-only local recovery. These actions cannot dispatch parent mutations.
 *
 * Previous and Next are the shared paging part's. First, Refresh and Retry
 * are this list's own commands beside it. First is drawn beyond the first
 * page and where a read must restart from it, so a result that fits one page
 * draws no command about pages. No command is disabled natively, so a press
 * never drops focus, and a command that is no longer drawn hands focus to the
 * candidates through `focusList`.
 */
export function WorkbookCandidateBrowsing<T extends WorkbookCandidate>({
  discovery,
  focusList,
}: {
  readonly discovery: WorkbookCandidateDiscoverySnapshot<T> & {
    readonly controller: WorkbookCandidateDiscovery<T>;
    readonly canRead: boolean;
    readonly enabled: boolean;
  };
  /** Puts focus on the candidates this list pages. */
  readonly focusList: () => void;
}) {
  const { page, pending, pendingRead, failure, controller, canRead, enabled } =
    discovery;
  const restartRequired =
    failure?.kind === "invalid_contract" ||
    failure?.publicReason?.startsWith("cursor_");
  const retryable = Boolean(
    failure && !discovery.unavailable && !restartRequired,
  );
  const hasPrevious = discovery.previousCount > 0;
  const hasNext = Boolean(page?.hasMore);
  const paged = hasPrevious || hasNext;
  // The controller admits one read at a time, so a command does nothing
  // while another read is in flight.
  const ready = enabled && !pending;
  const read = (action: ReadAction) => () => {
    if (canRead && ready) void controller[action]();
  };
  const own = (action: ReadAction, available: boolean) => ({
    "aria-busy": pendingRead === action || undefined,
    "aria-disabled": !available || !ready,
    onClick: available ? read(action) : undefined,
  });
  return (
    <div style={{ display: "grid", gap: "var(--ct-spacing-xs)", minWidth: 0 }}>
      <p role={failure ? "alert" : "status"}>
        {!canRead
          ? workbookCandidateAuthorizationMessage(failure)
          : !enabled
            ? "Candidate discovery is paused."
            : discovery.unavailable
              ? "This candidate source is unavailable. Selected identities are retained."
              : failure
                ? `${page ? "The accepted page remains available. " : ""}${failure.message}`
                : pending
                  ? page
                    ? "Loading candidates. The accepted page remains available."
                    : "Loading candidates…"
                  : page
                    ? page.candidates.length === 0
                      ? "No candidates match this query."
                      : `${countNoun(page.candidates.length, "candidate", "candidates")}${paged ? " on this page" : ""}.`
                    : "No candidate page loaded."}
      </p>
      {restartRequired ? (
        <p>Restart this query with First candidates.</p>
      ) : null}
      {canRead ? (
        <ListPaging
          focusList={focusList}
          label="Candidate pages"
          next={{
            available: ready && hasNext,
            busy: pendingRead === "next",
            go: read("next"),
          }}
          paged={paged}
          position={`Page ${discovery.pageNumber}`}
          previous={{
            available: ready && hasPrevious,
            busy: pendingRead === "previous",
            go: read("previous"),
          }}
          style={{
            display: "flex",
            flexWrap: "wrap",
            alignItems: "center",
            gap: "var(--ct-spacing-xs)",
          }}
        >
          {/* First and Retry stay drawn while their own read is in flight. */}
          {discovery.pageNumber > 1 ||
          restartRequired ||
          pendingRead === "first" ? (
            <Button type="button" tone="secondary" {...own("first", true)}>
              First candidates
            </Button>
          ) : null}
          <Button type="button" tone="secondary" {...own("refresh", true)}>
            Refresh candidates
          </Button>
          {retryable || pendingRead === "retry" ? (
            <Button type="button" tone="secondary" {...own("retry", retryable)}>
              Retry candidates
            </Button>
          ) : null}
        </ListPaging>
      ) : null}
    </div>
  );
}
