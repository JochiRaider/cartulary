// The one place the builder reads the generic collaboration event (REQ-RC-140,
// Core 01 REQ-01-252A). Everything else receives a closed deck change.

import type {
  IncidentCollaborationEvent,
  IncidentCollaborationMessage,
} from "../collaboration/IncidentCollaborationSession";
import { reportingProfileId } from "../extensions/extensionWorkspaceIdentities";
import { type BuilderDeckChange, everyDeck } from "./builderContext";
import type { SlideImageStore } from "./view/slideImageStore";

const deckResourceKind = "snapshot_reporting.report_composition";

function interpretMessage(
  message: IncidentCollaborationMessage,
): BuilderDeckChange | null {
  if (message.type !== "extension_resource_changed") return null;
  const payload = message.payload;
  if (
    payload?.extension_profile_id !== reportingProfileId ||
    payload.resource_kind !== deckResourceKind ||
    typeof payload.resource_id !== "string" ||
    (payload.change_kind !== "invalidate" &&
      payload.change_kind !== "remove") ||
    typeof payload.reason_code !== "string"
  )
    return null;
  return {
    changeKind: payload.change_kind,
    reasonCode: payload.reason_code,
    resourceId: payload.resource_id,
  };
}

/**
 * The records an event says changed, `"every"` when changes were missed, or
 * `null`. A changed record's images are read again: the change may withhold
 * its file (REQ-RC-121).
 */
export function changedRecords(
  event: IncidentCollaborationEvent,
): ReadonlySet<string> | "every" | null {
  if (event.kind === "reset_required") return "every";
  if (event.kind !== "message" || event.message.type !== "record_changed")
    return null;
  const recordId = event.message.payload?.record_id;
  return typeof recordId === "string" ? new Set([recordId]) : null;
}

/**
 * A deck change for an event, or `null` for events that concern no deck. A
 * closed incident is not one: decks stay open after an incident closes
 * (REQ-RC-020a).
 */
export function interpretDeckEvent(
  event: IncidentCollaborationEvent,
): BuilderDeckChange | null {
  if (event.kind === "message") return interpretMessage(event.message);
  if (event.kind === "reset_required")
    return {
      changeKind: "invalidate",
      reasonCode: "reset_required",
      resourceId: everyDeck,
    };
  if (
    event.kind === "authorization_revoked" ||
    event.kind === "authorization_lost"
  )
    return {
      changeKind: "remove",
      reasonCode: "authorization_lost",
      resourceId: everyDeck,
    };
  return null;
}

/** Loss of incident access ends the lifetime of all verified pixels. */
export function applyImageEvent(
  event: IncidentCollaborationEvent,
  images: Pick<SlideImageStore, "forget" | "close">,
) {
  if (
    event.kind === "authorization_revoked" ||
    event.kind === "authorization_lost"
  ) {
    images.close();
    return;
  }
  const records = changedRecords(event);
  if (records !== null) images.forget(records);
}
