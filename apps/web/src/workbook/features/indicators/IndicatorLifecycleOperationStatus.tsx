import { Button } from "../../../shared/controls/controls";
import { workbookFormFieldsStyle as lifecycleStack } from "../../components/workbookFormStyles";
import type {
  IndicatorLifecycleOwnerPort,
  LifecycleOperation,
} from "./indicatorLifecycleOperation";
export function IndicatorLifecycleOperationStatus({
  owner,
  entry,
}: {
  owner: IndicatorLifecycleOwnerPort;
  entry: LifecycleOperation;
}) {
  const pending =
    entry.transportPending ||
    entry.phase === "preparing" ||
    entry.phase === "submitting";
  return (
    <div style={lifecycleStack}>
      <p role="status">
        {entry.receipt
          ? entry.reconciliation === "complete"
            ? "Interval saved. Indicator and history refreshed."
            : entry.reconciliation === "refreshing"
              ? "Interval saved. Refreshing Indicator and history…"
              : "Interval saved. The views still need a refresh."
          : entry.phase === "uncertain"
            ? "The outcome of the interval is unknown; it may have been saved. Choose Send again to check it."
            : entry.phase === "rejected"
              ? "The interval was not accepted. Your draft is kept."
              : entry.phase === "preparing"
                ? "Checking the Indicator before appending…"
                : "Appending interval…"}
      </p>
      {entry.failure ? <p>{entry.failure.message}</p> : null}
      {entry.phase === "uncertain" ? (
        <Button
          tone="secondary"
          disabled={pending || !owner.canReplay()}
          onClick={() => void owner.replay(entry.attempt.id)}
        >
          Send again
        </Button>
      ) : null}
      {entry.receipt && entry.reconciliation !== "complete" ? (
        <Button
          tone="secondary"
          disabled={pending || entry.reconciliation === "refreshing"}
          onClick={() => void owner.refresh(entry.attempt.id)}
        >
          Retry interval refresh
        </Button>
      ) : null}
      {!pending &&
      (entry.phase === "rejected" || entry.reconciliation === "complete") ? (
        <Button
          tone="secondary"
          onClick={() => owner.dismiss(entry.attempt.id)}
        >
          Dismiss interval result
        </Button>
      ) : null}
    </div>
  );
}
