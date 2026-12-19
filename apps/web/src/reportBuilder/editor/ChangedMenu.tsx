// `Changed in the incident` (Design §13.2): the menu that names each record
// a block copied from whose text changed, with its text now, and offers
// `Update` where the text has a place in the block and `Keep mine`. The
// ribbon shows it for the selected block, and each changed block's corner
// marker opens it.

import {
  reportBuilderRecordTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";
import type { RecordChange } from "../deck/recordChecks";
import { MenuButton, type MenuItem } from "../MenuButton";

export const changedName = "Changed in the incident";

export type RecordChoice = "update" | "keep";

const kindNouns: Readonly<Record<RecordChange["kind"], string>> = {
  event: "event",
  host: "host",
  account: "account",
  finding: "finding",
  note: "note",
};

// A record's text in a menu item, on one line and at most 60 characters.
function quoted(text: string): string {
  const line = text.replace(/\s+/gu, " ").trim();
  const characters = Array.from(line);
  return `“${characters.length > 60 ? `${characters.slice(0, 59).join("")}…` : line}”`;
}

function changeItems(
  changes: readonly RecordChange[],
  onChoose: (recordId: string, choice: RecordChoice) => void,
): MenuItem[] {
  return changes.flatMap((change) => {
    const keep: MenuItem = {
      key: `${change.recordId}:keep`,
      label:
        change.name === null
          ? `Keep mine; the ${kindNouns[change.kind]} is no longer in the incident`
          : `Keep mine, not ${quoted(change.name)}`,
      testId: reportBuilderRecordTestId(change.recordId, "keep"),
      onSelect: () => onChoose(change.recordId, "keep"),
    };
    if (!change.update || change.name === null) return [keep];
    return [
      {
        key: `${change.recordId}:update`,
        label: `Update to ${quoted(change.name)}`,
        testId: reportBuilderRecordTestId(change.recordId, "update"),
        onSelect: () => onChoose(change.recordId, "update"),
      },
      keep,
    ];
  });
}

/**
 * The menu for one block: in the ribbon under its name, or as the block's
 * corner marker, whose non-color cue is its mark.
 */
export function ChangedMenu({
  changes,
  onChoose,
  testId,
  marker = false,
}: {
  readonly changes: readonly RecordChange[];
  readonly onChoose: (recordId: string, choice: RecordChoice) => void;
  readonly testId: StableTestId;
  readonly marker?: boolean;
}) {
  return (
    <MenuButton
      {...(marker ? { ariaLabel: changedName } : {})}
      className={
        marker
          ? "rb-changed-marker"
          : "rb-button rb-button--quiet rb-menu-button rb-changed-button"
      }
      items={changeItems(changes, onChoose)}
      label={marker ? "!" : changedName}
      menuLabel={changedName}
      testId={testId}
    />
  );
}
