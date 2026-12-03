import type { InspectorPanelId } from "@cartulary/view-contracts";
import { createContext } from "react";
import type { WorkbookRecordSubject } from "../../ports/WorkbookRecordSubject";
export const WorkbookInspectorCommandSubject =
  createContext<WorkbookRecordSubject | null>(null);
/**
 * Moves to one rendered section of the attached inspector, as its section
 * navigation does. False when that section is not rendered.
 */
export const WorkbookInspectorSectionReveal = createContext<
  ((panelId: InspectorPanelId) => boolean) | null
>(null);
