import { describe, expect, it } from "vitest";
import { mapTimelineWorkAreaInspectorIntent } from "./timelineKeyboardIntentModel";

describe("Timeline keyboard intent mapping", () => {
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
