import { WorkbookObservedStatusStrip } from "../../components/WorkbookStatusStrip";
import { workbookSurfaceFeedbackStyle } from "../../layout/WorkbookSurfaceLayout";
import { WorkbookQuerySurfaceLayout } from "../../query/WorkbookQuerySurfaceLayout";
import { TimelineBulkTagControl } from "../components/TimelineBulkTagControl";
import { TimelineWorkbookGrid } from "../components/TimelineWorkbookGrid";
import { TimelineWorkbookNotices } from "../components/TimelineWorkbookNotices";
import { TimelineWorkbookInspectorRegion } from "./TimelineWorkbookInspectorRegion";
import { TimelineWorkbookOverlayRegion } from "./TimelineWorkbookOverlayRegion";
import { TimelineWorkbookViewBarRegion } from "./TimelineWorkbookViewBarRegion";
import type { TimelineWorkbookPresentationModel } from "./useTimelineWorkbookPresentation";

export function TimelineWorkbookView({
  model,
}: {
  readonly model: TimelineWorkbookPresentationModel;
}) {
  return (
    <WorkbookQuerySurfaceLayout
      {...model.layout}
      inspector={
        model.inspector === null ? undefined : (
          <TimelineWorkbookInspectorRegion model={model.inspector} />
        )
      }
      primaryGrid={<TimelineWorkbookGrid {...model.grid} />}
      statusStrip={<WorkbookObservedStatusStrip {...model.status} />}
      viewBar={<TimelineWorkbookViewBarRegion model={model.viewBar} />}
      workAreaFeedback={
        <div style={workbookSurfaceFeedbackStyle}>
          <TimelineBulkTagControl binding={model.bulkTag} />
        </div>
      }
      workAreaNotices={<TimelineWorkbookNotices {...model.notices} />}
      workAreaOverlays={
        <TimelineWorkbookOverlayRegion model={model.overlays} />
      }
    />
  );
}
