import { incidentLandingTestId } from "@cartulary/ui-contracts";
import { expect, type Locator, type Page } from "@playwright/test";
import { IncidentDirectory } from "../../pages/incidentDirectory";
import { responseBarrier } from "../runtime/cleanup";
import { settledFocus } from "../runtime/settledRead";
import {
  awaitResponseBarrier,
  installOwnedRoute,
} from "../transport/requestInterception";

export async function openCreationPresentation(page: Page) {
  await new IncidentDirectory(page).goto();
  // Keep authorized background fixtures deterministic without replacing the query.
  const queried = page.waitForResponse(
    (response) =>
      response.request().method() === "GET" &&
      new URL(response.url()).searchParams.get("search") ===
        "creation-presentation-no-existing-results",
  );
  await page
    .getByTestId(incidentLandingTestId("search"))
    .fill("creation-presentation-no-existing-results");
  await page.getByTestId(incidentLandingTestId("search")).press("Enter");
  await queried;
  await expect(
    page.getByTestId(incidentLandingTestId("empty-state")),
  ).toBeVisible();
  await expect(page.getByTestId(incidentLandingTestId("loading"))).toBeHidden();
  await new IncidentDirectory(page).openCreation();
  return page.getByRole("form", { name: "New incident" });
}

export async function expectCreationControlReachable(
  page: Page,
  control: Locator,
) {
  if (await settledFocus(control, "on")) {
    // Re-enter using native keyboard navigation after viewport/zoom changes.
    // Calling focus() on an already-focused element does not scroll it again.
    await page.keyboard.press("Shift+Tab");
    await page.keyboard.press("Tab");
  } else {
    await control.focus();
  }
  await expect(control).toBeFocused();
  await expect
    .poll(() =>
      control.evaluate((element) => {
        const box = element.getBoundingClientRect();
        return (
          box.left >= 0 &&
          box.right <= window.innerWidth + 1 &&
          box.top >= 0 &&
          box.bottom <= window.innerHeight + 1
        );
      }),
    )
    .toBe(true);
  expect(
    await page.evaluate(
      () =>
        document.documentElement.scrollWidth <=
        document.documentElement.clientWidth + 1,
    ),
  ).toBe(true);
}

// Present one unresolved creation write, then a transport failure on release.
// Teardown cancels the barrier and aborts; it must never release a delayed POST.
export async function holdCreationFailure(page: Page) {
  const release = responseBarrier(page);
  const requested = responseBarrier(page);
  const route = await installOwnedRoute(
    page,
    "**/api/v1/incidents",
    async (route) => {
      if (route.request().method() !== "POST") return route.continue();
      requested.release();
      if (!(await awaitResponseBarrier(route, release.promise))) return;
      await route.abort("failed");
    },
    () => {
      release.cancel();
      requested.cancel();
    },
  );
  return { release, requested, dispose: route.dispose };
}
