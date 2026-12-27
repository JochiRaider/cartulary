import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import {
  incidentControlsMenuItemTestId,
  incidentControlsTriggerTestId,
} from "@cartulary/ui-contracts";
import type { Download, TestInfo } from "@playwright/test";
import { expect, test } from "./fixtures";
import { openIncidentFromLanding } from "./pages/incidentDirectory";
import { createIncident } from "./support/incidents/fixtures";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";
import {
  holdBrowserRequest,
  installOwnedRoute,
} from "./support/transport/requestInterception";

// Rendering a report runs the installed renderer; its Job outlives the
// default settlement window.
test.use({ jobSettlementTimeout: 180_000 });

const sha256 = (bytes: Uint8Array) =>
  createHash("sha256").update(bytes).digest("hex");

// The browser runs remotely, so each download is saved into the test's output.
async function downloadedBytes(download: Download, testInfo: TestInfo) {
  expect(await download.failure()).toBeNull();
  const path = testInfo.outputPath(
    `${testInfo.retry}-${download.suggestedFilename()}`,
  );
  await download.saveAs(path);
  return readFile(path);
}

// Core 03 REQ-03-287b and Core 01 REQ-01-478b, verified by AC-678 and AC-679:
// the drawer lists the incident's reports, labels an internal draft as one,
// and opens and downloads the same rendered PDF.
test("an analyst renders an internal draft, then opens and downloads the same PDF from the report list", async ({
  testActorPage: page,
}, testInfo) => {
  test.setTimeout(300_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RPT-OPEN"),
    "Open generated reports",
  );
  await openIncidentFromLanding(page, incidentId);
  await page.getByLabel("Account and application navigation").click();
  await page.getByTestId(incidentControlsTriggerTestId()).click();
  await page
    .getByTestId(incidentControlsMenuItemTestId("snapshot-reports"))
    .click();
  const panel = page.getByRole("region", {
    name: "Snapshots and reports",
    exact: true,
  });
  const reports = panel.getByRole("region", { name: "Reports", exact: true });
  await expect(
    reports.getByText("No reports have been rendered for this incident."),
  ).toBeVisible();

  await panel
    .getByRole("button", { name: "Create snapshot", exact: true })
    .click();
  const snapshotJob = panel.locator('[data-job-purpose="snapshot"]');
  await expect(snapshotJob).toHaveAttribute(
    "data-job-status",
    /^(succeeded|failed|canceled)$/,
    { timeout: 120_000 },
  );
  await expect(snapshotJob).toHaveAttribute("data-job-status", "succeeded");
  await panel
    .getByRole("button", { name: "Render internal report", exact: true })
    .click();
  const reportJob = panel.locator('[data-job-purpose="report"]');
  await expect(reportJob).toHaveAttribute(
    "data-job-status",
    /^(succeeded|failed|canceled)$/,
    { timeout: 240_000 },
  );
  await expect(reportJob).toHaveAttribute("data-job-status", "succeeded");

  // A finished render refreshes the list; the draft is never shown as approved.
  const item = reports.locator("li[data-release-id]");
  await expect(item).toHaveCount(1);
  await expect(item).toContainText("Internal draft");
  await expect(item).not.toContainText(/approved|published/i);
  const releaseId = await item.getAttribute("data-release-id");
  expect(releaseId).toMatch(/^[0-9a-f-]{36}$/);

  const downloadEvent = page.waitForEvent("download");
  await item.getByRole("link", { name: /^Download Internal draft/ }).click();
  const download = await downloadEvent;
  expect(download.suggestedFilename()).toBe(`release-${releaseId}.pdf`);
  const saved = await downloadedBytes(download, testInfo);
  expect(saved.subarray(0, 5).toString("latin1")).toBe("%PDF-");

  // Open reads the file into browser memory and gives the browser a blob URL
  // for its PDF viewer. A browser without one, such as headless Chromium,
  // aborts that navigation and saves the blob instead.
  const pending = await holdBrowserRequest(page, {
    method: "GET",
    path: "/api/v1/releases/" + releaseId + "/content",
    once: true,
  });
  const popupEvent = page.waitForEvent("popup");
  await item.getByRole("button", { name: /^Open Internal draft/ }).click();
  const popup = await popupEvent;
  expect(await pending.waitForHit).toBe("released");
  const refresh = reports.getByRole("button", { name: "Refresh reports" });
  await refresh.click();
  await expect(refresh).toBeEnabled();
  await expect(
    item.getByRole("button", { name: /^Open Internal draft/ }),
  ).toBeDisabled();
  const opened = Promise.any([
    popup.waitForEvent("download").then(async (viewed) => {
      expect(viewed.url()).toMatch(/^blob:/);
      return downloadedBytes(viewed, testInfo);
    }),
    popup.waitForURL(/^blob:/).then(async () => {
      const bytes = await page.evaluate(async (url) => {
        const response = await fetch(url);
        return Array.from(new Uint8Array(await response.arrayBuffer()));
      }, popup.url());
      return Uint8Array.from(bytes);
    }),
  ]);
  pending.release();
  expect(sha256(await opened)).toBe(sha256(saved));
  await expect(panel.getByRole("alert")).toHaveCount(0);
  await pending.dispose();
  await expect(
    item.getByRole("button", { name: /^Open Internal draft/ }),
  ).toBeEnabled();
  await popup.close();

  // A failed job says why, in the words its summary carries, and whether
  // sending the request again can help. The server's snapshot succeeds; the
  // route reports it failed, as a job that timed out would be.
  const failedJobs = await installOwnedRoute(
    page,
    "**/api/v1/jobs/*",
    async (route) => {
      const response = await route.fetch();
      const body = (await response.json()) as {
        data: Record<string, string | null>;
      };
      const job = body.data;
      const finished = job.updated_at ?? "";
      await route.fulfill({
        response,
        json: {
          ...body,
          data: {
            ...job,
            status: "failed",
            cancelable: false,
            finished_at: finished,
            retained_until: new Date(
              Date.parse(finished) + 30 * 86_400_000,
            ).toISOString(),
            result_summary: null,
            error_summary: {
              code: "reporting_job_timeout",
              message: "Reporting job timed out.",
              retryable: true,
            },
          },
        },
      });
    },
  );
  await panel
    .getByRole("button", { name: "Create snapshot", exact: true })
    .click();
  await expect(snapshotJob).toHaveAttribute("data-job-status", "failed", {
    timeout: 120_000,
  });
  await expect(snapshotJob.getByRole("status")).toHaveText(
    /^Snapshot: failed\. \d+ (of \d+ )?steps completed\. Reporting job timed out\. Sending the request again may work\.$/u,
  );
  await failedJobs.dispose();
});
