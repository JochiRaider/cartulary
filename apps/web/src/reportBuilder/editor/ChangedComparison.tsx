// What `Update` would change (Design §13.2): for each changed record of the
// block that offers `Update`, the whole text now in the block or label and
// the whole text `Update` would put there, each removed word struck through
// and each added word underlined, with `Update` and `Keep mine`. `Compare`
// in the changed-record menu opens the block's controls on it. Nothing on
// the slide changes until the analyst chooses.

import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { useId, useMemo } from "react";

import { Button } from "../../shared/controls/controls";
import { MarkedText } from "../compare/MarkedText";
import { textDifference } from "../compare/textDifference";
import type { RecordChange, UpdateText } from "../deck/recordChecks";
import {
  changedName,
  type RecordChoice,
  recordHeading,
  updatable,
} from "./ChangedMenu";

function UpdateComparison({ text }: { readonly text: UpdateText }) {
  const difference = useMemo(
    () => textDifference(text.now, text.next, "words"),
    [text.now, text.next],
  );
  return (
    <>
      <div className="rb-comparison-text">
        <p className="rb-muted">
          {text.place === "text" ? "On the slide now" : "Label now"}
        </p>
        <MarkedText
          empty="No text"
          mark="struck"
          markName="Removed"
          runs={difference.before}
        />
      </div>
      <div className="rb-comparison-text">
        <p className="rb-muted">After Update</p>
        <MarkedText
          empty="No text"
          mark="underlined"
          markName="Added"
          runs={difference.after}
        />
      </div>
    </>
  );
}

function RecordComparison({
  change,
  onChoose,
}: {
  readonly change: RecordChange;
  readonly onChoose: (recordId: string, choice: RecordChoice) => void;
}) {
  const headingId = useId();
  return (
    <section aria-labelledby={headingId} className="rb-comparison-record">
      <h4 id={headingId}>{recordHeading(change)}</h4>
      {change.updates.map((text, index) => (
        // The texts of one record keep their order while it is offered.
        // biome-ignore lint/suspicious/noArrayIndexKey: two labels may hold the same text
        <UpdateComparison key={index} text={text} />
      ))}
      <div className="rb-toolbar">
        <Button
          aria-describedby={headingId}
          tone="secondary"
          onClick={() => onChoose(change.recordId, "update")}
        >
          Update
        </Button>
        <Button
          aria-describedby={headingId}
          tone="secondary"
          onClick={() => onChoose(change.recordId, "keep")}
        >
          Keep mine
        </Button>
      </div>
    </section>
  );
}

/** The comparison for one block; nothing when no record offers `Update`. */
export function ChangedComparison({
  changes,
  onChoose,
}: {
  readonly changes: readonly RecordChange[];
  readonly onChoose: (recordId: string, choice: RecordChoice) => void;
}) {
  const headingId = useId();
  const records = updatable(changes);
  if (records.length === 0) return null;
  return (
    <section
      aria-labelledby={headingId}
      className="rb-comparison"
      data-testid={reportBuilderTestId("changed-comparison")}
    >
      <h3 id={headingId}>{changedName}</h3>
      {records.map((change) => (
        <RecordComparison
          change={change}
          key={change.recordId}
          onChoose={onChoose}
        />
      ))}
    </section>
  );
}
