import { describe, expect, it, vi } from "vitest";

import type { IncidentCollaborationEvent } from "../collaboration/IncidentCollaborationSession";
import { applyImageEvent, changedRecords } from "./deckChanges";

const recordId = "20000000-0000-4000-8000-000000000002";

const message = (type: string, payload: object): IncidentCollaborationEvent =>
  ({
    kind: "message",
    message: { type, payload, stream_seq: 1 },
  }) as unknown as IncidentCollaborationEvent;

describe("builder collaboration events", () => {
  it("names the record a record change announces, every record after missed changes, and nothing for other events", () => {
    expect(
      changedRecords(
        message("record_changed", {
          record_id: recordId,
          row_version: 2,
          affected_views: [],
        }),
      ),
    ).toEqual(new Set([recordId]));
    expect(
      changedRecords({
        kind: "reset_required",
        generation: 1,
        reason: "sequence_gap",
      }),
    ).toBe("every");
    expect(
      changedRecords(
        message("extension_resource_changed", { resource_id: recordId }),
      ),
    ).toBeNull();
    expect(changedRecords(message("record_changed", {}))).toBeNull();
    const images = { forget: vi.fn(), close: vi.fn() };
    applyImageEvent({ kind: "authorization_lost" }, images);
    applyImageEvent(
      {
        kind: "authorization_revoked",
        scope: "incident",
        incidentId: recordId,
        reasonCode: "incident_access_revoked",
      },
      images,
    );
    expect(images.close).toHaveBeenCalledTimes(2);
    expect(images.forget).not.toHaveBeenCalled();
    applyImageEvent(message("record_changed", { record_id: recordId }), images);
    expect(images.forget).toHaveBeenCalledWith(new Set([recordId]));
  });
});
