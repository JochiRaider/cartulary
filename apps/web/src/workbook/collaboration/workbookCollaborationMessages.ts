import type { IncidentCollaborationMessage } from "../../collaboration/IncidentCollaborationSession";
import type { SheetRef } from "../../shared/sheetRef";
import type {
  WorkbookPresenceInput,
  WorkbookPresenceMode,
} from "../utils/workbookPresence";

export type RecordChangedMessage = Extract<
  IncidentCollaborationMessage,
  { type: "record_changed" }
>;

export type RecordChangedPayload = RecordChangedMessage["payload"];

export type WorkbookPresenceDraft = {
  readonly fieldKey: string | null;
  readonly mode: WorkbookPresenceMode;
  readonly recordId: string | null;
};

export function buildWorkbookPresenceInput(
  presence: WorkbookPresenceDraft,
  sheetRef: SheetRef,
): WorkbookPresenceInput {
  const input: WorkbookPresenceInput = {
    sheet_ref: { ...sheetRef },
    mode: presence.mode,
  };
  if (
    sheetRef.kind !== "extension_workspace" &&
    presence.recordId !== null &&
    presence.recordId !== ""
  ) {
    input.record_id = presence.recordId;
  }
  if (
    sheetRef.kind !== "extension_workspace" &&
    presence.mode === "editing" &&
    input.record_id !== undefined &&
    presence.fieldKey !== null &&
    presence.fieldKey !== ""
  ) {
    input.field_key = presence.fieldKey;
  }
  return input;
}
