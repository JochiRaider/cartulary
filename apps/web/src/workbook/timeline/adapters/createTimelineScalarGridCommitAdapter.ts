import type { GridEditCommitResult } from "@cartulary/grid-adapter";
import type { TimelineQueueScalarSave } from "../models/timelineControllerPorts";
import type {
  RowValues,
  TimelineScalarEditorSurface,
} from "../models/timelineFieldRegistry";

export function createTimelineScalarGridCommitAdapter(
  queueScalarSave: TimelineQueueScalarSave,
) {
  return (
    rowKey: string,
    focusField: keyof RowValues,
    currentValue: string,
    untouched = false,
  ): GridEditCommitResult => {
    const surface: TimelineScalarEditorSurface = "grid";
    return queueScalarSave(
      rowKey,
      focusField,
      { continueOnFreshDraft: false, surface, untouched },
      currentValue,
    );
  };
}
