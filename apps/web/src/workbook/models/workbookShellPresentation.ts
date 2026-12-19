import {
  networkAnalysisTestId,
  reportBuilderTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";
import {
  type ExtensionWorkspaceEntry,
  networkAnalysisWorkspaceKey,
  reportBuilderWorkspaceKey,
} from "../../extensions/extensionWorkspaceIdentities";
import type { WorkbookAccountModel } from "../../shared/workbookShellContracts";
import { requiredBuiltInWorkbookSurfaceIds } from "./workbookSurfaceRegistry";

const extensionWorkspaceTabTestIds: Readonly<Record<string, StableTestId>> = {
  [networkAnalysisWorkspaceKey]: networkAnalysisTestId("tab"),
  [reportBuilderWorkspaceKey]: reportBuilderTestId("tab"),
};

/** The More views entry's selector for one extension workspace. */
export function extensionWorkspaceTabTestId(
  entry: ExtensionWorkspaceEntry,
): StableTestId {
  const testId = extensionWorkspaceTabTestIds[entry.sheetRef.workspace_key];
  if (testId === undefined)
    throw new Error(
      `no tab selector for workspace ${entry.sheetRef.workspace_key}`,
    );
  return testId;
}

export function workbookAccountPresentation(
  account: WorkbookAccountModel | undefined,
  currentUserLabel: string | undefined,
): { readonly displayName: string; readonly title: string } {
  const displayName =
    account?.display_name ?? currentUserLabel ?? "Unknown user";
  return {
    displayName,
    title: account
      ? `${account.display_name}${account.is_deployment_admin ? " (deployment administrator)" : ""}`
      : displayName,
  };
}

export function workbookActiveSystemSurfaceTitle(
  surface: string,
  activeContractTitle: string,
  extensionWorkspaceActive: boolean,
): string | null {
  return requiredBuiltInWorkbookSurfaceIds.includes(surface) ||
    extensionWorkspaceActive
    ? null
    : activeContractTitle;
}
