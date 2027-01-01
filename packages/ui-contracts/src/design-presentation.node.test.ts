import { describe, expect, it } from "vitest";
import {
  cartularyDesignPresentation,
  cartularyErrorPresentation,
  cartularyGridDataStatePresentation,
  cartularyGridInteractionModePresentation,
} from "./designPresentation";

describe("design presentation projection", () => {
  it("exports the adopted loading and transient timing rules", () => {
    expect(cartularyDesignPresentation.inspector).toMatchObject({
      headerTitleLines: 2,
      narrativePreviewLines: 6,
      persistentRegionMaxHeightPx: 128,
      fieldActionMinSizePx: 28,
      propertyStackBelowPx: 320,
      overlayMinViewportWidthPx: 320,
    });
    const overrides =
      cartularyDesignPresentation.inspector.fieldLayoutOverrides;
    expect(overrides).toHaveLength(10);
    expect(
      overrides.filter((entry) => entry.layout === "property"),
    ).toHaveLength(8);
    expect(
      overrides
        .filter((entry) => entry.layout === "narrative")
        .map((entry) => entry.fieldKey),
    ).toEqual([
      "timeline.raw_activity_text",
      "timeline.activity_synopsis_text",
    ]);
    expect(cartularyDesignPresentation.gridCellRangeSelection).toEqual({
      stationaryTolerancePx: 4,
      edgeBandPx: 32,
      maximumScrollPxPerSecond: 720,
      maximumFrameMs: 32,
    });
    expect(cartularyDesignPresentation.initialLoading).toMatchObject({
      announceOncePerGeneration: true,
      delayMs: 2000,
      message: "Still loading this surface",
      retryOnDelay: false,
    });
    expect(cartularyDesignPresentation.transientConfirmation).toMatchObject({
      resumeResetsElapsed: false,
      stillValidActionPreventsDismissal: true,
      visibleUnpausedMs: 5000,
    });
  });

  it("contains every closed error family exactly once", () => {
    const families = cartularyDesignPresentation.errorPresentations.map(
      (presentation) => presentation.family,
    );
    expect(families).toEqual([
      "local_validation",
      "same_field_conflict",
      "client_txn_conflict",
      "terminal_replay_failure",
      "queue_overflow",
      "stale_refresh",
      "initial_load_failure",
      "scope_limit_refusal",
      "authentication_required",
      "permission_or_incident_access_loss",
      "incident_authorization_uncertain",
      "extension_unavailable",
      "evidence_preview_blocked",
      "unknown_future_error",
    ]);
    expect(new Set(families).size).toBe(14);
    expect(cartularyErrorPresentation("unknown_future_error")).toMatchObject({
      actions: [],
      live: "assertive",
    });
    // A request refused at a limit is never offered again as it is.
    expect(cartularyErrorPresentation("scope_limit_refusal")).toMatchObject({
      actions: ["open_narrowing_controls_where_available"],
      focusEffect: "no_automatic_move",
      live: "assertive",
    });
    expect(cartularyErrorPresentation("client_txn_conflict")).toMatchObject({
      actions: ["retry_with_new_request_id", "discard_blocked_edit"],
      live: "polite",
    });
  });

  it("contains every closed grid data state exactly once", () => {
    const states = cartularyDesignPresentation.gridDataStatePresentations.map(
      (presentation) => presentation.state,
    );

    expect(states).toEqual([
      "ready",
      "initial_loading",
      "refreshing",
      "empty",
      "filtered_empty",
      "stale_error",
      "unavailable",
      "permission_denied",
    ]);
    expect(new Set(states).size).toBe(8);
    expect(cartularyGridDataStatePresentation("stale_error")).toMatchObject({
      blocking: false,
      live: "assertive",
      rowRetention: "retain_previously_authorized",
    });
    expect(
      cartularyGridDataStatePresentation("permission_denied"),
    ).toMatchObject({
      actionRule: "none",
      draftRetention: "clear_protected_draft",
      rowRetention: "show_none",
    });
  });

  it("projects interaction state independently with one composition rule", () => {
    expect(cartularyDesignPresentation.workbookFind).toMatchObject({
      scopeLabel: "Find in loaded rows",
      zeroMatchesMessage: "No matches in loaded rows.",
      live: "polite",
      successfulNavigation: "collapse",
    });
    expect(
      cartularyDesignPresentation.gridInteractionModePresentations.map(
        (presentation) => presentation.mode,
      ),
    ).toEqual(["editable", "read_only"]);
    expect(cartularyGridInteractionModePresentation("read_only")).toMatchObject(
      {
        messageStrategy: "owner_label",
        visible: true,
      },
    );
    expect(cartularyDesignPresentation.gridStateComposition).toEqual({
      coDisplayInteractionMode: "read_only",
      liveRegionRule: "single_highest_priority_atomic_message",
      primary: "data_state",
      suppressInteractionForDataStates: ["permission_denied"],
    });
  });
});
