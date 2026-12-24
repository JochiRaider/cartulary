import { createContext, useContext } from "react";
import { Button } from "../shared/controls/controls";

/** Immutable source identity only; this port owns no import workflow state. */
export const CommittedSourceContext = createContext<{
  readonly open: (sourceId: string, trigger: HTMLElement) => void;
} | null>(null);

export function CommittedSourceButton({
  sourceId,
}: {
  readonly sourceId: string;
}) {
  const inspection = useContext(CommittedSourceContext);
  return inspection ? (
    <Button
      tone="secondary"
      onClick={(event) => inspection.open(sourceId, event.currentTarget)}
    >
      Inspect original source
    </Button>
  ) : null;
}
