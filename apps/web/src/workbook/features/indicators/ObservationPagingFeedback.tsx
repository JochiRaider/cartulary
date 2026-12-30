import { Button } from "../../../shared/controls/controls";
import { ListAppend } from "../../../shared/ListAppend";
import { WorkbookInspectorPublicError } from "../../inspector/presentation/WorkbookInspectorFeedback";
import { workbookInspectorErrorPresentation } from "../../inspector/workbookInspectorErrorModel";
import type { ObservationCollection } from "./ObservationCollection";

export function ObservationPagingFeedback<T>({
  pages,
  state,
  label,
  controlsOnly = false,
}: {
  pages: ObservationCollection<T>;
  state: ReturnType<ObservationCollection<T>["getSnapshot"]>;
  label: string;
  controlsOnly?: boolean;
}) {
  return (
    <>
      {!controlsOnly &&
      ["initial_loading", "loading_more", "refreshing"].includes(
        state.phase,
      ) ? (
        <p role="status">
          {state.phase === "loading_more"
            ? "Loading more"
            : state.phase === "refreshing"
              ? "Refreshing"
              : "Loading"}{" "}
          {label}…
        </p>
      ) : null}
      {state.failure ? (
        <div>
          {controlsOnly ? null : (
            <div role="status">
              <WorkbookInspectorPublicError
                announce={false}
                error={workbookInspectorErrorPresentation(state.failure)}
              />
            </div>
          )}
          {!controlsOnly && state.items.length ? (
            <p>
              The results loaded before are still shown. They may be incomplete
              or out of date.
            </p>
          ) : null}
          <Button tone="secondary" onClick={() => void pages.retry()}>
            {state.restartRequired ? "Restart" : "Retry"} {label}
          </Button>
        </div>
      ) : null}
      <ListAppend
        label={<>Load more {label}</>}
        more={
          state.hasMore &&
          (state.phase === "ready" || state.phase === "loading_more")
        }
        pending={state.phase === "loading_more"}
        onAppend={() => void pages.more()}
      />
    </>
  );
}
