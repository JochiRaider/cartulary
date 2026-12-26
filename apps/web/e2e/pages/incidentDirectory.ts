import {
  appRouteTestId,
  incidentAdministrationTestId,
  incidentLandingTestId,
  landingIncidentOpenButtonTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import type { Page } from "@playwright/test";
import { expect } from "@playwright/test";
import type { OwnedBrowserScope } from "../support/runtime/cleanup";
import { settledAlternative } from "../support/runtime/settledAlternative";

/** The promoted-field form of Incident controls. Its fields are found by their labels. */
export function promotedIncidentFields(page: Page) {
  return page.getByRole("region", {
    name: "Promoted incident fields",
    exact: true,
  });
}

export async function openIncidentFromLanding(page: Page, incidentId: string) {
  await new IncidentDirectory(page).goto();
  await page.getByTestId(landingIncidentOpenButtonTestId(incidentId)).click();
  await expect(page).toHaveURL(new RegExp(`incident_id=${incidentId}`));
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
}

export async function openIncidentAsTrackedUser(
  browserScope: OwnedBrowserScope,
  sessionTracker: {
    loginTrackedUser: (
      page: Page,
      details: {
        createdBy: string;
        email: string;
        password: string;
        purpose: string;
        userId: string;
      },
    ) => Promise<void>;
  },
  options: {
    createdBy: string;
    email: string;
    incidentId: string;
    password: string;
    purpose: string;
    userId: string;
  },
) {
  const context = await browserScope.newContext();
  const page = await context.newPage();
  await sessionTracker.loginTrackedUser(page, {
    createdBy: options.createdBy,
    email: options.email,
    password: options.password,
    purpose: options.purpose,
    userId: options.userId,
  });
  await openIncidentFromLanding(page, options.incidentId);
  return page;
}

export class IncidentDirectory {
  constructor(private readonly page: Page) {}

  async goto() {
    await this.page.goto("/");
    await this.open();
  }

  async open() {
    await this.closeAccountSettingsIfOpen();
    const landingShell = this.page.getByTestId(incidentLandingTestId("shell"));
    // The authenticated shell has settled, so its route decides the surface:
    // the directory is the root route without a selected incident.
    if (!isIncidentDirectoryRoute(this.page.url())) {
      const trigger = this.page.getByLabel(
        "Account and application navigation",
      );
      await expect(trigger).toBeVisible();
      await trigger.click();
      await this.page
        .getByRole("menuitem", { exact: true, name: "Incidents" })
        .click();
    }
    await expect(landingShell).toBeVisible();
  }

  async refresh() {
    await this.closeAccountSettingsIfOpen();
    await this.page.getByTestId(incidentLandingTestId("refresh")).click();
  }

  async openCreation() {
    await this.open();
    const form = this.page.getByRole("form", { name: "New incident" });
    // Creation state outlives the directory: a caller returning from an
    // incident it created finds the form still open on that result, while a
    // fresh directory offers the opener in place of the form.
    const opener = this.page.getByTestId(
      incidentLandingTestId("create-open-button"),
    );
    if (
      (await settledAlternative(form, opener, "shared_step_entry")) ===
      "alternative"
    )
      await opener.click();
    await expect(form).toBeVisible();
    const newIncident = form.getByRole("button", {
      name: "New incident",
      exact: true,
    });
    const submit = form.getByTestId(
      incidentLandingTestId("create-submit-button"),
    );
    if (
      (await settledAlternative(newIncident, submit, "shared_step_entry")) ===
      "primary"
    )
      await newIncident.click();
    await expect(submit).toBeVisible();
    return form;
  }

  async createAndOpenIncident(incidentKey: string, title: string) {
    await this.openCreation();
    const incidentKeyInput = this.page.getByTestId(
      incidentLandingTestId("incident-key"),
    );
    await incidentKeyInput.fill(incidentKey);
    await this.page
      .getByTestId(incidentLandingTestId("incident-title"))
      .fill(title);
    await this.page
      .getByTestId(incidentLandingTestId("create-submit-button"))
      .click();
    await expect(this.page).toHaveURL(/incident_id=/);
    const openedIncidentId = new URL(this.page.url()).searchParams.get(
      "incident_id",
    );
    expect(openedIncidentId).not.toBeNull();
    await expect(
      this.page.getByTestId(workbookShellReadyTestId()),
    ).toBeVisible();
    return openedIncidentId ?? "";
  }

  async openIncident(incidentId: string) {
    await this.closeAccountSettingsIfOpen();
    if (
      new URL(this.page.url()).searchParams.get("incident_id") === incidentId
    ) {
      await expect(
        this.page.getByTestId(workbookShellReadyTestId()),
      ).toBeVisible();
      return;
    }
    await this.page
      .getByTestId(landingIncidentOpenButtonTestId(incidentId))
      .click();
    await expect(this.page).toHaveURL(new RegExp(`incident_id=${incidentId}`));
    await expect(
      this.page.getByTestId(workbookShellReadyTestId()),
    ).toBeVisible();
  }

  async patchIncidentFields(options: {
    currentPhase?: string;
    externalCase?: string;
    tlp?: string;
  }) {
    if (options.tlp !== undefined) {
      await promotedIncidentFields(this.page)
        .getByLabel("TLP", { exact: true })
        .selectOption(options.tlp);
    }
    if (options.currentPhase !== undefined) {
      await promotedIncidentFields(this.page)
        .getByLabel("Current phase", { exact: true })
        .fill(options.currentPhase);
    }
    if (options.externalCase !== undefined) {
      await promotedIncidentFields(this.page)
        .getByLabel("Primary external case", { exact: true })
        .fill(options.externalCase);
    }
    await this.page
      .getByTestId(incidentAdministrationTestId("patch-button"))
      .click();
  }

  /**
   * Callers reach the directory with the Account settings dialog open or
   * closed; the application shell settles on exactly one of the two.
   */
  private async closeAccountSettingsIfOpen() {
    const settings = this.page.getByRole("dialog", {
      exact: true,
      name: "Account settings",
    });
    const closeButton = settings.getByRole("button", {
      exact: true,
      name: "Close account settings",
    });
    const shellWithoutSettings = this.page
      .getByTestId(appRouteTestId("app-shell"))
      .filter({ hasNot: settings });
    if (
      (await settledAlternative(
        closeButton,
        shellWithoutSettings,
        "shared_step_entry",
      )) === "primary"
    ) {
      await closeButton.click();
      await expect(settings).toHaveCount(0);
    }
  }
}

function isIncidentDirectoryRoute(url: string) {
  const route = new URL(url);
  return route.pathname === "/" && !route.searchParams.has("incident_id");
}
