import { useLayoutEffect, useRef } from "react";
import { Button, DisclosureSummary } from "../../../shared/controls/controls";
import {
  workbookFormFieldsStyle as observationStack,
  workbookFormPreservedTextStyle as observationText,
} from "../../components/workbookFormStyles";
import type {
  IndicatorCreateOperation,
  IndicatorCreateOwnerPort,
} from "./indicatorCreateOperation";

export function IndicatorCreateOperationStatus({
  owner,
  entry,
}: {
  owner: IndicatorCreateOwnerPort;
  entry: IndicatorCreateOperation;
}) {
  const container = useRef<HTMLDivElement>(null),
    status = useRef<HTMLParagraphElement>(null);
  const retainFocus = container.current?.contains(document.activeElement);
  useLayoutEffect(() => {
    if (retainFocus && document.activeElement === document.body)
      status.current?.focus();
  });
  const pending =
    entry.transportPending ||
    entry.phase === "preparing" ||
    entry.phase === "submitting";
  return (
    <div ref={container} style={observationStack}>
      <p ref={status} role="status" tabIndex={-1} style={observationText}>
        {entry.receipt
          ? `Indicator available: ${String(entry.receipt.row.cells["indicator.display_value"]?.value ?? "")}`
          : entry.phase === "uncertain"
            ? "The outcome of creating the Indicator is unknown; it may have been saved. Choose Send again to check it."
            : entry.phase === "rejected"
              ? "The Indicator was not created. Your draft is kept."
              : entry.phase === "preparing"
                ? "Checking the saved observation and your access…"
                : "Creating Indicator…"}
      </p>
      {entry.failure ? (
        <p style={observationText}>{entry.failure.message}</p>
      ) : null}
      {entry.receipt ? (
        <>
          <p style={observationText}>
            {entry.refresh === "complete"
              ? "Indicator and history refreshed."
              : entry.refresh === "refreshing"
                ? "Refreshing Indicator and history…"
                : "Indicator created. The views still need a refresh."}
          </p>
          <details>
            <DisclosureSummary>Creation result</DisclosureSummary>
            <dl>
              <dt>Indicator record</dt>
              <dd>{entry.receipt.row.record_id}</dd>
              <dt>Returned version</dt>
              <dd>{entry.receipt.row.row_version}</dd>
              <dt>Change set</dt>
              <dd>{entry.receipt.response.data.change_set_id}</dd>
            </dl>
          </details>
        </>
      ) : null}
      {entry.phase === "uncertain" ? (
        <Button
          tone="secondary"
          disabled={pending || !owner.canReplay()}
          onClick={() => void owner.replay(entry.attempt.id)}
        >
          Send again
        </Button>
      ) : null}
      {entry.receipt && entry.refresh !== "complete" ? (
        <Button
          tone="secondary"
          disabled={pending || entry.refresh === "refreshing"}
          onClick={() => void owner.refresh(entry.attempt.id)}
        >
          Retry Indicator refresh
        </Button>
      ) : null}
    </div>
  );
}
