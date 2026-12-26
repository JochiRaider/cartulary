import { workbookFocusLandmark } from "../../shared/workbookFocusLandmarks";

/**
 * Last shell destinations in the workbook focus fallback ladder, in order:
 * the selected built-in surface, the surfaces menu, the incident identity.
 */
export function workbookShellFocusCandidates(): HTMLElement[] {
  return [
    document.querySelector<HTMLElement>(
      '[role="tablist"][aria-label="Built-in workbook surfaces"] [role="tab"][aria-selected="true"]',
    ),
    workbookFocusLandmark("surfacesMenu"),
    workbookFocusLandmark("incidentIdentity"),
  ].filter((element) => element !== null);
}

/** Focus the first shell destination that is shown and enabled. */
export function focusWorkbookShellFallback(): boolean {
  for (const target of workbookShellFocusCandidates()) {
    if (target.getClientRects().length === 0 || target.matches(":disabled"))
      continue;
    target.focus({ preventScroll: true });
    if (document.activeElement === target) return true;
  }
  return false;
}
