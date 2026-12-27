import { WorkbookViewBar } from "../../components/WorkbookViewBar";
import type { TimelineWorkbookPresentationModel } from "./useTimelineWorkbookPresentation";

export function TimelineWorkbookViewBarRegion({
  model,
}: {
  readonly model: TimelineWorkbookPresentationModel["viewBar"];
}) {
  return (
    <WorkbookViewBar
      addRowDisabled={model.addRowDisabled}
      chromeMode={model.chromeMode}
      iconOnlyActions={model.chromeMode === "narrow_desktop"}
      find={model.find}
      onAddRow={model.onAddRow}
      clearContents={model.clearContents}
      onInspectorOpen={model.onInspectorOpen}
      surface={model.surface}
      workingSet={model.workingSet ?? undefined}
    />
  );
}
