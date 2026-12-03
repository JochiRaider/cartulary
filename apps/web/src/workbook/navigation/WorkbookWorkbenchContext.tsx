import { createContext, useContext } from "react";
import type { WorkbookQueryState } from "../models/workbookQuery";
import type { WorkbookNavigationTarget } from "./WorkbookNavigationIntent";

export type { WorkbookNavigationTarget } from "./WorkbookNavigationIntent";

import type {
  WorkbookSessionNavigation,
  WorkbookSessionPin,
} from "./WorkbookSessionNavigation";

export type WorkbookInspectValue = {
  readonly revision: number;
  readonly viewSchemaId: string;
  readonly recordId: string;
  readonly fieldKey: string;
};
export type WorkbookNavigationActions = {
  readonly open: (target: WorkbookNavigationTarget, inspect?: boolean) => void;
  /**
   * Open a base surface under one seeded working query (Core 03 REQ-03-319).
   * The selected record it starts from anchors the Return origin, and names
   * the related-record filter when the query seeds that record.
   */
  readonly pivot: (
    viewSchemaId: string,
    query: WorkbookQueryState,
    selected?: { readonly recordId: string; readonly label: string },
  ) => void;
  /**
   * Run a hand-off whose destination leaves the surface in place, and push
   * one Return origin when it opened (Core 03 REQ-03-321). The selected
   * record it starts from anchors that origin.
   */
  readonly handOff: (open: () => boolean, selectedRecordId?: string) => void;
};
export type WorkbookWorkbench = WorkbookNavigationActions & {
  readonly navigationReady: boolean;
  readonly inspectValue: WorkbookInspectValue | null;
  readonly requestInspectValue: () => boolean;
  readonly acknowledgeInspectValue: (revision: number) => void;
  readonly session: WorkbookSessionNavigation;
  readonly openPin: (pin: WorkbookSessionPin) => void;
  readonly pinCurrentView: () => void;
  readonly pinRecord: (
    viewSchemaId: string,
    recordId: string,
    label: string,
    fieldKey?: string,
  ) => void;
  readonly returnToOrigin: (inspect?: boolean) => void;
  readonly registerInspector: (view: string, handler: () => void) => () => void;
  readonly registerInspectorFocus: (
    view: string,
    recordId: string,
    focus: () => boolean,
  ) => () => void;
  readonly pinViewLabel: "Pin view" | "Pin base surface";
  readonly cancelNavigation: () => void;
  readonly message: string | null;
  readonly retry: (() => void) | null;
  readonly openBase: (() => void) | null;
};
export const WorkbookWorkbenchContext = createContext<WorkbookWorkbench | null>(
  null,
);
export const useWorkbookWorkbench = () => useContext(WorkbookWorkbenchContext);
