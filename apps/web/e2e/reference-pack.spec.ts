import { Buffer } from "node:buffer";
import {
  incidentLandingTestId,
  landingAdminShellTestId,
  referencePackAdminPanelTestId,
  referencePackCancelButtonTestId,
  referencePackErrorTestId,
  referencePackJobStatusTestId,
  referencePackListStatusTestId,
  referencePackRefreshAllButtonTestId,
  referencePackRowTestId,
} from "@cartulary/ui-contracts";
import type { Route } from "@playwright/test";
import { expect, test } from "./fixtures";
import { DeploymentAdministration } from "./pages/deploymentAdministration";
import { IncidentDirectory } from "./pages/incidentDirectory";
import { rewriteSessionPresentation } from "./support/auth/sessionPresentation";
import { fetchOwnedJobResponse } from "./support/jobs/ownership";
import {
  installReferencePackPresentation,
  openReferencePacks,
  referencePackBrowserPack,
  referencePackBundle,
} from "./support/referencePacks";
import { responseBarrier } from "./support/runtime/cleanup";
import {
  awaitResponseBarrier,
  fulfillOperationError,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import { settledRequestMatching } from "./support/transport/settledRequest";

test("imports and replays real pack bytes then activates disables reverifies and refreshes exact scope by keyboard", async ({
  testActorPage: page,
}, testInfo) => {
  const bundle = referencePackBundle();
  const admissions: { id: string; metadata: string; bytes: Buffer }[] = [];
  const admitted = responseBarrier(page);
  const release = responseBarrier(page);
  await installOwnedRoute(
    page,
    "**/api/v1/reference-packs/import",
    async (route) => {
      const response = await fetchOwnedJobResponse(page, route);
      expect(response.status()).toBe(202);
      const envelope = await response.json();
      const request = route.request();
      const form = await new Response(
        new Uint8Array(request.postDataBuffer() ?? []),
        {
          headers: { "content-type": request.headers()["content-type"] ?? "" },
        },
      ).formData();
      const file = form.get("file");
      const metadata = form.get("metadata");
      if (!(file instanceof Blob) || !(metadata instanceof Blob))
        throw new Error("Expected complete multipart capture");
      admissions.push({
        id: envelope.data.job_id,
        bytes: Buffer.from(await file.arrayBuffer()),
        metadata: await metadata.text(),
      });
      expect(JSON.parse(await metadata.text()).activation_policy).toBe(
        "staged_only",
      );
      if (admissions.length === 1) {
        admitted.release();
        if (!(await awaitResponseBarrier(route, release.promise))) return;
        await route.abort("failed");
      } else await route.fulfill({ response });
    },
  );
  const panel = await openReferencePacks(page);
  const file = panel.getByLabel("Reference pack bundle");
  await file.setInputFiles(bundle.upload);
  const start = panel.getByRole("button", { name: "Import", exact: true });
  await start.focus();
  await page.keyboard.press("Enter");
  await admitted.promise;
  await page.keyboard.press("Enter");
  expect(admissions).toHaveLength(1);
  await expect(file).toBeDisabled();
  release.release();
  const replay = panel.getByRole("button", { name: "Send again" });
  await expect(replay).toBeVisible();
  await replay.focus();
  await page.keyboard.press("Enter");
  await expect(
    panel.getByText("Done. Reload the catalog to see the result.", {
      exact: true,
    }),
  ).toBeVisible({ timeout: 30_000 });
  expect(admissions).toHaveLength(2);
  expect(admissions[1]).toEqual(admissions[0]);
  expect(admissions[0]?.bytes).toEqual(bundle.upload.buffer);
  const row = panel.getByTestId(
    referencePackRowTestId(bundle.key, bundle.version),
  );
  await expect(row).toContainText("Verified, available");
  // A list shows a timestamp to the second (Design §12.8).
  await expect(row).toContainText(
    /Current verification: \d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} UTC/u,
  );
  await expect(row.getByRole("cell").nth(3)).toHaveText("No", {
    useInnerText: true,
  });
  const actions: { path: string; status: number }[] = [];
  await installOwnedRoute(
    page,
    `**/api/v1/reference-packs/${bundle.key}/${bundle.version}/*`,
    async (route) => {
      const response = await fetchOwnedJobResponse(page, route);
      actions.push({
        path: new URL(route.request().url()).pathname,
        status: response.status(),
      });
      await route.fulfill({ response });
    },
  );
  const invoke = async (label: string, text: string, column = 1) => {
    await row.getByRole("button", { name: label, exact: true }).focus();
    await page.keyboard.press("Enter");
    await expect(row.getByRole("cell").nth(column)).toContainText(text, {
      timeout: 30_000,
    });
    await expect(
      panel.getByText("Done. Reload the catalog to see the result.", {
        exact: true,
      }),
    ).toBeVisible({ timeout: 30_000 });
  };
  await invoke("Activate", "Yes", 3);
  await expect(
    row.getByRole("button", { name: "Activate", exact: true }),
  ).toBeDisabled();
  await invoke("Disable", "Disabled");
  await invoke("Reverify", "Disabled");
  const refreshes: Record<string, unknown>[] = [];
  await installOwnedRoute(
    page,
    "**/api/v1/reference-packs/refresh",
    async (route) => {
      refreshes.push(route.request().postDataJSON());
      await route.fulfill({
        response: await fetchOwnedJobResponse(page, route),
      });
    },
  );
  await row.getByRole("checkbox").focus();
  await page.keyboard.press("Space");
  await panel
    .getByRole("button", { name: "Refresh selected", exact: true })
    .focus();
  await page.keyboard.press("Enter");
  await expect.poll(() => refreshes.length).toBe(1);
  await expect(
    panel.getByText("Done. Reload the catalog to see the result.", {
      exact: true,
    }),
  ).toBeVisible({ timeout: 30_000 });
  expect(refreshes[0]?.pack_keys).toEqual([bundle.key]);
  await panel.getByRole("button", { name: "Refresh all", exact: true }).focus();
  await page.keyboard.press("Enter");
  await expect.poll(() => refreshes.length).toBe(2);
  await expect(
    panel.getByText("Done. Reload the catalog to see the result.", {
      exact: true,
    }),
  ).toBeVisible({ timeout: 30_000 });
  expect(refreshes[1]).not.toHaveProperty("pack_keys");
  expect(actions.map(({ status }) => status)).toEqual([200, 200, 202]);
  // A real signed container with a closed-schema failure exposes only the
  // retained safe summary. Retrying its read must not replay the import.
  let diagnosticReads = 0;
  await installOwnedRoute(
    page,
    "**/api/v1/reference-packs/validation-summaries/*",
    async (route) => {
      diagnosticReads++;
      if (diagnosticReads === 1) await route.abort("failed");
      else await route.continue();
    },
  );
  await file.setInputFiles(
    referencePackBundle({ invalidManifest: true }).upload,
  );
  await start.click();
  const details = panel.getByRole("region", { name: "Validation details" });
  const inspect = details.getByRole("button", {
    name: "View validation details",
  });
  await expect(inspect).toBeVisible({ timeout: 30_000 });
  const admittedCount = admissions.length;
  await inspect.focus();
  await page.keyboard.press("Enter");
  const retryDetails = details.getByRole("button", {
    name: "Retry validation details",
  });
  await expect(retryDetails).toBeVisible();
  await retryDetails.focus();
  await page.keyboard.press("Enter");
  await expect(details.getByText("1 validation issue.")).toBeVisible();
  await expect(
    details.getByText("manifest_schema", { exact: true }),
  ).toBeVisible();
  await expect(
    details.getByRole("button", { name: "View validation details" }),
  ).toBeFocused();
  await expect(details).not.toContainText("private_hostile_member");
  await expect(details).not.toContainText("private diagnostic sentinel");
  expect(diagnosticReads).toBe(2);
  expect(admissions).toHaveLength(admittedCount);
  await testInfo.attach("reference-pack-real-lifecycle", {
    body: JSON.stringify({
      key: bundle.key,
      version: bundle.version,
      admissionJob: admissions[0]?.id,
      actions,
      refreshes,
    }),
    contentType: "application/json",
  });
});

test("supports synchronous exact actions with idempotent replay and retained selection with independent observation recovery", async ({
  testActorPage: page,
  testActor,
}) => {
  const fixture = await installReferencePackPresentation(
    page,
    testActor.user_id,
  );
  const panel = await openReferencePacks(page);
  // Retained file selection, keyboard replay and observation recovery need no
  // shared catalog mutation. The dedicated workflow proves real signed bytes.
  const bundle = referencePackBundle();
  const file = panel.getByLabel("Reference pack bundle");
  await file.focus();
  const chooser = page.waitForEvent("filechooser");
  await page.keyboard.press("Space");
  await (await chooser).setFiles(bundle.upload);
  await new IncidentDirectory(page).open();
  await expect(file).toHaveCount(0);
  await new DeploymentAdministration(page).selectPanel("reference-packs");
  await expect(
    panel.getByText(bundle.upload.name, { exact: true }),
  ).toBeVisible();
  await expect(file).toHaveValue("");
  await expect(file).toBeEnabled();
  fixture.failAdmission(true);
  const start = panel.getByRole("button", { name: "Import", exact: true });
  await start.focus();
  await page.keyboard.press("Enter");
  const replay = panel.getByRole("button", { name: "Send again" });
  await expect(replay).toBeVisible();
  await new DeploymentAdministration(page).selectPanel("deployment-users");
  await new DeploymentAdministration(page).selectPanel("reference-packs");
  await expect(
    panel.getByText("Checking current access and reconciling reference packs."),
  ).toHaveCount(0);
  fixture.failAdmission(false);
  fixture.failReads(true);
  await replay.focus();
  await page.keyboard.press("Enter");
  const retryRead = panel.getByRole("button", { name: "Check status" });
  await expect(retryRead).toBeVisible();
  expect(fixture.admissions).toHaveLength(2);
  fixture.setStatus("succeeded");
  fixture.failReads(false);
  await retryRead.focus();
  await page.keyboard.press("Enter");
  await expect(
    panel.getByText("Done. Reload the catalog to see the result.", {
      exact: true,
    }),
  ).toBeVisible();
  await panel
    .getByRole("button", { name: "Dismiss operation", exact: true })
    .click();
  const pack = fixture.packs[0];
  if (!pack) throw new Error("Missing presentation pack");
  const row = panel.getByTestId(
    referencePackRowTestId(pack.pack_key, pack.pack_version),
  );
  const versionDetails = row.getByText("Version details", { exact: true });
  await versionDetails.focus();
  await page.keyboard.press("Enter");
  await expect(
    row.getByText("Manifest SHA-256", { exact: true }),
  ).toBeVisible();
  await expect(row.getByText("Payload SHA-256", { exact: true })).toBeVisible();
  await expect(row.getByText("Dependencies", { exact: true })).toBeVisible();
  await expect(row.getByText("None", { exact: true })).toBeVisible();
  await page.keyboard.press("Enter");
  await expect(row.getByText("Manifest SHA-256", { exact: true })).toBeHidden();
  const rows = panel.getByRole("row");
  await rows.nth(1).getByRole("checkbox").check();
  await expect(rows.nth(2).getByRole("checkbox")).toBeChecked();
  await panel.getByLabel("Search reference packs").fill("process");
  await panel.getByLabel("Search reference packs").press("Enter");
  // Both checked rows are versions of one pack, so one key is selected.
  await expect(
    panel.getByText("1 pack key selected", { exact: false }),
  ).toBeVisible();
  await expect(
    panel.getByText("1 selected key is not in the rows shown:", {
      exact: true,
    }),
  ).toBeVisible();
  await panel.getByRole("button", { name: "Clear filters" }).click();
  await expect(rows.nth(2).getByRole("checkbox")).toBeChecked();
  // Activate and disable settle inline on the exact version, never as a Job. A
  // lost acknowledgement after commit replays the identical captured request,
  // which returns the original committed version.
  const versionRoute = `/api/v1/reference-packs/${encodeURIComponent(pack.pack_key)}/${encodeURIComponent(pack.pack_version)}`;
  const currentAction = panel.getByRole("region", {
    name: "Current pack action",
  });
  const jobReads = fixture.reads();
  for (const [label, action] of [
    ["Activate", "activate"],
    ["Disable", "disable"],
  ] as const) {
    const sent = fixture.lifecycleRequests.length;
    const commits = fixture.lifecycleCommits();
    fixture.loseLifecycleResponses(true);
    await rows.nth(1).getByRole("button", { name: label, exact: true }).click();
    const replay = panel.getByRole("button", { name: "Send again" });
    await expect(replay).toBeVisible();
    await expect(
      currentAction.getByRole("heading", {
        name: `${label} ${pack.pack_key}@${pack.pack_version}`,
        exact: true,
      }),
    ).toBeVisible();
    fixture.loseLifecycleResponses(false);
    await replay.focus();
    await page.keyboard.press("Enter");
    await expect(
      currentAction.getByText("Done. Reload the catalog to see the result.", {
        exact: true,
      }),
    ).toBeVisible();
    const requests = fixture.lifecycleRequests.slice(sent);
    expect(requests.map(({ path }) => path)).toEqual([
      `${versionRoute}/${action}`,
      `${versionRoute}/${action}`,
    ]);
    expect(requests[1]?.body).toBe(requests[0]?.body);
    expect(fixture.lifecycleCommits()).toBe(commits + 1);
  }
  expect(fixture.reads()).toBe(jobReads);
  await expect(
    panel.getByRole("region", { name: "Operations in this session" }),
  ).toHaveCount(0);
  await panel
    .getByRole("button", { name: "Refresh selected", exact: true })
    .click();
  await expect(
    panel.getByText("Queued", { exact: false }).last(),
  ).toBeVisible();
  expect(JSON.parse(fixture.admissions.at(-1) ?? "{}").pack_keys).toEqual([
    fixture.packs[0]?.pack_key,
  ]);
});

const jobID = "11111111-1111-4111-8111-111111111111";

test("shows Reference Pack progress and cancel controls without blocking landing interaction", async ({
  testActorPage: page,
  testActor,
}) => {
  let jobReads = 0;
  let cancelRequests = 0;
  let demoted = false;
  let enteredSearchURL = "";
  const appendGate = responseBarrier(page);
  const identityGate = responseBarrier(page);
  const newestGate = responseBarrier(page);
  const staleErrorGate = responseBarrier(page);
  const latestErrorGate = responseBarrier(page);
  const identityRequested = responseBarrier(page);
  const newestRequested = responseBarrier(page);
  const staleErrorRequested = responseBarrier(page);
  const latestErrorRequested = responseBarrier(page);

  await installOwnedRoute(page, "**/api/v1/auth/session", async (route) => {
    if (!demoted) {
      await route.continue();
      return;
    }
    await rewriteSessionPresentation(route, (session) => ({
      ...session,
      is_deployment_admin: false,
    }));
  });

  await installOwnedRoute(
    page,
    "**/api/v1/reference-packs?*",
    async (route) => {
      const requestURL = new URL(route.request().url());
      const search = requestURL.searchParams.get("search");
      const cursor = requestURL.searchParams.get("cursor_token");
      if (cursor === "cursor-first") {
        await fulfillPackList(route, [packResource("type_registry.second")], {
          limit: 100,
          has_more: true,
          next_cursor: "cursor-a",
        });
        return;
      }
      if (cursor === "cursor-a") {
        if (!(await awaitResponseBarrier(route, appendGate.promise))) return;
        await fulfillPackList(route, [packResource("type_registry.appended")]);
        return;
      }
      if (search === "identity") {
        enteredSearchURL = `${requestURL.pathname}${requestURL.search}`;
        identityRequested.release();
        if (!(await awaitResponseBarrier(route, identityGate.promise))) return;
        await fulfillPackList(route, [packResource("type_registry.identity")]);
        return;
      }
      if (search === "newest") {
        newestRequested.release();
        if (!(await awaitResponseBarrier(route, newestGate.promise))) return;
        await fulfillPackList(route, [packResource("type_registry.newest")]);
        return;
      }
      if (search === "stale-error") {
        staleErrorRequested.release();
        if (!(await awaitResponseBarrier(route, staleErrorGate.promise)))
          return;
        await fulfillOperationError(
          route,
          "listReferencePacks",
          500,
          "internal_error",
        );
        return;
      }
      if (search === "latest-error") {
        latestErrorRequested.release();
        if (!(await awaitResponseBarrier(route, latestErrorGate.promise)))
          return;
        await fulfillOperationError(
          route,
          "listReferencePacks",
          500,
          "internal_error",
        );
        return;
      }
      await fulfillPackList(route, [packResource("type_registry.host")], {
        limit: 100,
        has_more: true,
        next_cursor: "cursor-first",
      });
    },
  );

  await installOwnedRoute(
    page,
    "**/api/v1/reference-packs/refresh",
    async (route) => {
      expect(route.request().method()).toBe("POST");
      await route.fulfill({
        status: 202,
        contentType: "application/json",
        body: JSON.stringify({
          data: jobResource(jobID, "queued", true, 0, 3, testActor.user_id),
          meta: { request_id: "request-refresh" },
        }),
      });
    },
  );

  await installOwnedRoute(
    page,
    new RegExp(`/api/v1/jobs/${jobID}$`),
    async (route) => {
      jobReads += 1;
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          data: jobResource(
            jobID,
            cancelRequests ? "cancel_requested" : "running",
            !cancelRequests,
            1,
            3,
            testActor.user_id,
          ),
          meta: { request_id: "request-job" },
        }),
      });
    },
  );

  await installOwnedRoute(
    page,
    new RegExp(`/api/v1/jobs/${jobID}/cancel$`),
    async (route) => {
      cancelRequests += 1;
      expect(route.request().method()).toBe("POST");
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          data: jobResource(
            jobID,
            "cancel_requested",
            false,
            1,
            3,
            testActor.user_id,
          ),
          meta: { request_id: "request-cancel" },
        }),
      });
    },
  );

  await page.goto("/");
  await new DeploymentAdministration(page).selectPanel("reference-packs");
  await expect(page.getByTestId(referencePackAdminPanelTestId())).toBeVisible();

  await expect(
    page.getByTestId(referencePackRowTestId("type_registry.host", "1")),
  ).toBeVisible();
  // The list appends: Load more keeps keyboard focus when its page arrives,
  // from the keyboard, and through a held read, by pointer (Design §12.8).
  const loadMore = page.getByRole("button", { name: "Load more" });
  await loadMore.focus();
  await page.keyboard.press("Enter");
  await expect(
    page.getByTestId(referencePackRowTestId("type_registry.second", "1")),
  ).toBeVisible();
  await expect(loadMore).toBeFocused();
  await expect(loadMore).toBeEnabled();
  await loadMore.click();
  await expect(loadMore).toHaveAttribute("aria-busy", "true");
  await expect(loadMore).toBeFocused();
  const appendDelivered = settledRequestMatching(
    page,
    (url) => url.searchParams.get("cursor_token") === "cursor-a",
  );
  await page.getByLabel("Search reference packs").fill("identity");
  await page.getByLabel("Search reference packs").press("Enter");
  await identityRequested.promise;
  const identityDelivered = settledRequestMatching(
    page,
    (url) => url.searchParams.get("search") === "identity",
  );
  await expect(page.getByTestId(referencePackListStatusTestId())).toHaveText(
    "Searching reference packs",
  );
  await expect(
    page.getByTestId(referencePackRowTestId("type_registry.host", "1")),
  ).toBeVisible();
  expect(enteredSearchURL).toBe(
    "/api/v1/reference-packs?limit=100&search=identity",
  );

  await page.getByLabel("Search reference packs").fill("newest");
  await page.getByLabel("Search reference packs").press("Enter");
  await newestRequested.promise;
  identityGate.release();
  await identityDelivered;
  await expect(
    page.getByTestId(referencePackRowTestId("type_registry.identity", "1")),
  ).not.toBeVisible();
  newestGate.release();
  await expect(
    page.getByTestId(referencePackRowTestId("type_registry.newest", "1")),
  ).toBeVisible();
  await expect(
    page.getByTestId(referencePackRowTestId("type_registry.identity", "1")),
  ).toHaveCount(0);

  await page.getByLabel("Search reference packs").fill("stale-error");
  await page.getByLabel("Search reference packs").press("Enter");
  await staleErrorRequested.promise;
  const staleErrorDelivered = settledRequestMatching(
    page,
    (url) => url.searchParams.get("search") === "stale-error",
  );
  await page.getByLabel("Search reference packs").fill("latest-error");
  await page.getByLabel("Search reference packs").press("Enter");
  await latestErrorRequested.promise;
  latestErrorGate.release();
  await expect(page.getByTestId(referencePackErrorTestId())).toHaveText(
    /request was rejected/,
  );
  staleErrorGate.release();
  appendGate.release();
  await Promise.all([staleErrorDelivered, appendDelivered]);
  await expect(page.getByTestId(referencePackErrorTestId())).toHaveText(
    /request was rejected/,
  );
  await expect(
    page.getByTestId(referencePackRowTestId("type_registry.appended", "1")),
  ).toHaveCount(0);

  await page.getByTestId(referencePackRefreshAllButtonTestId()).click();
  await expect(page.getByTestId(referencePackJobStatusTestId())).toContainText(
    "Running",
    { timeout: 5000 },
  );
  await expect(page.getByTestId(referencePackCancelButtonTestId())).toBeVisible(
    {
      timeout: 1000,
    },
  );

  await new IncidentDirectory(page).open();
  await page.getByTestId(incidentLandingTestId("create-open-button")).click();
  await expect(
    page.getByTestId(incidentLandingTestId("incident-key")),
  ).toBeVisible();
  await page
    .getByTestId(incidentLandingTestId("incident-key"))
    .fill("IR-REFERENCE-PACK");
  await expect(
    page.getByTestId(incidentLandingTestId("incident-key")),
  ).toHaveValue("IR-REFERENCE-PACK");
  await page.getByRole("button", { name: "Close new incident" }).click();

  await new DeploymentAdministration(page).selectPanel("reference-packs");
  await page.getByTestId(referencePackCancelButtonTestId()).click();
  await expect(page.getByTestId(referencePackJobStatusTestId())).toContainText(
    "Cancellation requested",
  );
  expect(jobReads).toBeGreaterThanOrEqual(1);
  expect(cancelRequests).toBe(1);

  demoted = true;
  await page.reload();
  await expect(page.getByTestId(landingAdminShellTestId("heading"))).toHaveText(
    "Incidents",
  );
  await expect(page.getByTestId(referencePackAdminPanelTestId())).toHaveCount(
    0,
  );
});

function jobResource(
  id: string,
  status: string,
  cancelable: boolean,
  completed: number,
  total: number,
  actorId: string,
) {
  return {
    job_id: id,
    status,
    cancelable,
    progress: {
      completed,
      total,
    },
    scope: { kind: "deployment" },
    submitted_by_user_id: actorId,
    submitted_at: "2026-08-04T20:00:00Z",
    updated_at: "2026-08-04T20:00:01Z",
    started_at: status === "queued" ? null : "2026-08-04T20:00:01Z",
    finished_at: null,
    retained_until: null,
    result_summary: null,
    error_summary: null,
    status_route: `/api/v1/jobs/${id}`,
  };
}

function packResource(packKey: string) {
  return referencePackBrowserPack(packKey, "1");
}

async function fulfillPackList(
  route: Route,
  packVersions: ReturnType<typeof packResource>[],
  paging = { limit: 100, has_more: false, next_cursor: null as string | null },
) {
  await route.fulfill({
    status: 200,
    contentType: "application/json",
    body: JSON.stringify({
      data: { pack_versions: packVersions },
      meta: { request_id: "request-list", paging },
    }),
  });
}
