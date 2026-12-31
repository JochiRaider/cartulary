// `Changed in the incident` (Design §13.2): the menu that names each record
// a block copied from whose text changed, with its text now, and offers
// `Update` where the text has a place in the block and `Keep mine`. Where a
// record offers `Update`, the menu first offers `Compare`, which opens the
// block's controls on what `Update` would change. The ribbon shows the menu
// for the selected block, and each changed block's corner marker opens it.

import {
  reportBuilderRecordTestId,
  reportBuilderTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";
import { PicturePart } from "../../shared/controls/controls";
import { MenuButton, type MenuEntry } from "../../shared/controls/MenuButton";
import type { RecordChange } from "../deck/recordChecks";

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

/** A changed record's kind and text now, as a heading: `Host “WS-215”`. */
export function recordHeading(change: RecordChange): string {
  const noun = kindNouns[change.kind];
  const kind = `${noun.charAt(0).toUpperCase()}${noun.slice(1)}`;
  return change.name === null ? kind : `${kind} ${quoted(change.name)}`;
}

/** The changed records that offer `Update`. */
export function updatable(
  changes: readonly RecordChange[],
): readonly RecordChange[] {
  return changes.filter(
    (change) => change.updates.length > 0 && change.name !== null,
  );
}

function changeItems(
  changes: readonly RecordChange[],
  onChoose: (recordId: string, choice: RecordChoice) => void,
  onCompare: () => void,
): MenuEntry[] {
  // Compare is first: the menu opens on its first item, and looking changes
  // nothing.
  const compare: MenuEntry[] =
    updatable(changes).length === 0
      ? []
      : [
          {
            key: "compare",
            label: "Compare",
            description: "Opens this block's controls in the drawer",
            testId: reportBuilderTestId("changed-compare"),
            onSelect: onCompare,
          },
        ];
  const records = changes.flatMap((change): MenuEntry[] => {
    const keep: MenuEntry = {
      key: `${change.recordId}:keep`,
      label:
        change.name === null
          ? `Keep mine; the ${kindNouns[change.kind]} is no longer in the incident`
          : `Keep mine, not ${quoted(change.name)}`,
      testId: reportBuilderRecordTestId(change.recordId, "keep"),
      onSelect: () => onChoose(change.recordId, "keep"),
    };
    if (change.updates.length === 0 || change.name === null) return [keep];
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
  return [...compare, ...records];
}

type ChangedMenuProps = {
  readonly changes: readonly RecordChange[];
  readonly onChoose: (recordId: string, choice: RecordChoice) => void;
  /** Opens the block's controls in the drawer, on what `Update` changes. */
  readonly onCompare: () => void;
  readonly testId: StableTestId;
};

/** The menu for the selected block, in the ribbon under its name. */
export function ChangedMenu({
  changes,
  onChoose,
  onCompare,
  testId,
}: ChangedMenuProps) {
  return (
    <MenuButton
      className="rb-changed-button"
      icon="changed_source"
      items={changeItems(changes, onChoose, onCompare)}
      label={changedName}
      testId={testId}
    />
  );
}

/**
 * The same menu on a block's corner marker. The marker is a part of the
 * slide's picture, and its mark is its cue beside its color.
 */
export function ChangedMarker({
  changes,
  onChoose,
  onCompare,
  testId,
}: ChangedMenuProps) {
  return (
    <MenuButton
      ariaLabel={changedName}
      items={changeItems(changes, onChoose, onCompare)}
      label={changedName}
      renderTrigger={(trigger) => (
        <PicturePart className="rb-changed-marker" kind="marker" {...trigger}>
          !
        </PicturePart>
      )}
      testId={testId}
    />
  );
}
