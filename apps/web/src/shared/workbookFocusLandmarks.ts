/**
 * The shell controls that end the focus fallback ladder: the selectors of the
 * active surface and the incident identity. A landmark takes its element id
 * from here, and focus restoration finds it by that id from any surface.
 */
const landmarkIds = {
  incidentIdentity: "workbook-focus-incident-identity",
  moreViews: "workbook-focus-more-views",
  surfacesMenu: "workbook-focus-surfaces-menu",
} as const;

export type WorkbookFocusLandmark = keyof typeof landmarkIds;

export function workbookFocusLandmarkId(
  landmark: WorkbookFocusLandmark,
): string {
  return landmarkIds[landmark];
}

/** The landmark's control: the element itself, or the first control in it. */
export function workbookFocusLandmark(
  landmark: WorkbookFocusLandmark,
): HTMLElement | null {
  const element = document.getElementById(landmarkIds[landmark]);
  if (element === null) return null;
  return element.matches("button, [tabindex]")
    ? element
    : element.querySelector<HTMLElement>("button, [tabindex]");
}
