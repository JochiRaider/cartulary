import { describe, expect, it } from "vitest";
import {
  mapTimelineScalarEditorIntent,
  mapTimelineWorkAreaInspectorIntent,
} from "./timelineKeyboardIntentModel";

describe("Timeline keyboard intent mapping", () => {
  it("maps scalar navigation without performing focus or save effects", () => {
    // Escape closes the inspector from a committed row's editor, and is left
    // to the editor when there is none to close.
    expect(
      mapTimelineScalarEditorIntent({
        event: { key: "Escape" },
        focusField: "activitySynopsisText",
        hasCommittedAnchor: true,
        inspectorCanClose: true,
      }),
    ).toEqual({
      kind: "close_inspector",
      preventDefault: true,
      stopPropagation: true,
    });
    expect(
      mapTimelineScalarEditorIntent({
        event: { key: "Escape" },
        focusField: "activitySynopsisText",
        hasCommittedAnchor: true,
        inspectorCanClose: false,
      }),
    ).toEqual({
      kind: "none",
      preventDefault: false,
      stopPropagation: false,
    });
    expect(
      mapTimelineScalarEditorIntent({
        event: { key: "ArrowRight", shiftKey: true },
        focusField: "activitySynopsisText",
        hasCommittedAnchor: true,
        inspectorCanClose: false,
      }),
    ).toEqual({
      kind: "none",
      preventDefault: true,
      stopPropagation: true,
    });
    expect(
      mapTimelineScalarEditorIntent({
        event: { key: "Tab" },
        focusField: "activitySynopsisText",
        hasCommittedAnchor: true,
        inspectorCanClose: false,
      }),
    ).toMatchObject({
      kind: "save",
      navigateAfterSave: null,
      preserveInputFocus: false,
      preventDefault: true,
      stopPropagation: true,
    });
    expect(
      mapTimelineScalarEditorIntent({
        event: { key: "Enter" },
        focusField: "activitySynopsisText",
        hasCommittedAnchor: false,
        inspectorCanClose: false,
      }),
    ).toMatchObject({
      kind: "save",
      preserveInputFocus: true,
      preventDefault: true,
      recordBlankRowTiming: true,
      stopPropagation: true,
    });
  });

  it("maps work-area shortcuts to semantic panel and mention intent", () => {
    const row = {
      collectionValues: {
        hostRefs: [
          {
            itemKind: "unresolved_mention",
            itemRef: "mention-1",
          },
        ],
        identityRefs: [],
      },
      recordId: "record-1",
      rowVersion: 3,
    };
    expect(
      mapTimelineWorkAreaInspectorIntent({
        event: { altKey: true, key: "h" },
        fieldKey: "timeline.activity_synopsis_text",
        row,
      }),
    ).toEqual({
      kind: "open_panel",
      panelId: "history",
      preventDefault: true,
      row,
      stopPropagation: true,
    });
    expect(
      mapTimelineWorkAreaInspectorIntent({
        event: { ctrlKey: true, key: "k" },
        fieldKey: "timeline.host_refs",
        row,
      }),
    ).toEqual({
      itemRef: "mention-1",
      kind: "quick_link",
      preventDefault: true,
      row,
      stopPropagation: true,
    });
    expect(
      mapTimelineWorkAreaInspectorIntent({
        event: { ctrlKey: true, key: "k" },
        fieldKey: "timeline.activity_synopsis_text",
        row,
      }),
    ).toEqual({
      kind: "none",
      preventDefault: false,
      stopPropagation: false,
    });
  });
});
