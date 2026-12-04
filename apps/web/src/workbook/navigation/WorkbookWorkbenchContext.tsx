import { createContext, useContext } from "react";
import type { WorkbookQueryState } from "../models/workbookQuery";
import type { WorkbookNavigationTarget } from "./WorkbookNavigationIntent";

export type { WorkbookNavigationTarget } from "./WorkbookNavigationIntent";

import type {
  WorkbookSessionNavigation,
  WorkbookSessionPin,
} from "./WorkbookSessionNavigation";
import type {
  WorkbookWorkspaceSeed,
  WorkbookWorkspaceSeedPort,
} from "./WorkbookWorkspaceSeedHandOff";

type ExtensionWorkspaceSheet = Extract<
  WorkbookNavigationTarget["sheetRef"],
  { kind: "extension_workspace" }
>;

export type WorkbookInspectValue = {
  readonly revision: number;
  readonly viewSchemaId: string;
  readonly recordId: string;
  readonly fieldKey: string;
};
export type WorkbookNavigationActions = {
  /**
   * Open one destination. Navigation that starts in the Record destination
   * names its selected record, which anchors the Return origin when the grid
   * holds no active cell.
   */
  readonly open: (
    target: WorkbookNavigationTarget,
    inspect?: boolean,
    selectedRecordId?: string,
  ) => void;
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
   * record it starts from anchors that origin, and with the destination's
   * name it words the one announcement of the hand-off.
   */
  readonly handOff: (
    open: () => boolean,
    selected?: { readonly recordId: string; readonly label: string },
    destinationLabel?: string,
  ) => void;
};
export type WorkbookWorkbench = WorkbookNavigationActions & {
  readonly navigationReady: boolean;
  /**
   * Open an extension workspace with a field-value seed held in memory for
   * that workspace (Core 03 REQ-03-321). Sheet selection records the Return
   * origin, anchored on the selected record, only when it is admitted; a
   * failed or superseded navigation drops the seed.
   */
  readonly handOffToWorkspace: (
    sheetRef: ExtensionWorkspaceSheet,
    seed: WorkbookWorkspaceSeed,
    selected: { readonly recordId: string; readonly label: string },
    destinationLabel: string,
  ) => void;
  /** The seed hand-off as the given workspace's owner reads it. */
  readonly workspaceSeeds: (
    sheetRef: ExtensionWorkspaceSheet,
  ) => WorkbookWorkspaceSeedPort;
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
  /**
   * Names the destination and applied filter of the last successful pivot or
   * hand-off, for one polite announcement. Null once other navigation starts.
   */
  readonly arrival: string | null;
  readonly message: string | null;
  readonly retry: (() => void) | null;
  readonly openBase: (() => void) | null;
};
export const WorkbookWorkbenchContext = createContext<WorkbookWorkbench | null>(
  null,
);
export const useWorkbookWorkbench = () => useContext(WorkbookWorkbenchContext);
