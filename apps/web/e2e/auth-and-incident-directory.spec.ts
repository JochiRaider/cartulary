import {
  accountTestId,
  authTestId,
  currentIncidentRoleTestId,
  deploymentAdminTestId,
  incidentAdministrationTestId,
  incidentLandingTestId,
  incidentMembershipDeleteButtonTestId,
  incidentMembershipPatchButtonTestId,
  incidentMembershipRoleDisplayTestId,
  incidentMembershipRoleInputTestId,
  incidentMembershipRowTestId,
  landingAdminMenuItemTestId,
  landingIncidentCardTestId,
  landingIncidentOpenButtonTestId,
  publicErrorCodeTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import { type APIRequestContext, type Page, request } from "@playwright/test";
import { expect, restoreTrackedStorageState, test } from "./fixtures";
import { AccountSettings } from "./pages/accountSettings";
import { AuthGateway } from "./pages/authGateway";
import {
  DeploymentAdministration,
  openIncidentControls,
} from "./pages/deploymentAdministration";
import { IncidentDirectory } from "./pages/incidentDirectory";
import { csrfHeaders } from "./support/auth/browserSession";
import { createDeploymentUser } from "./support/auth/deploymentUsers";
import {
  loadUser,
  patchUser,
  readCurrentSession,
  resetUserTotp,
  revokeAllSessions,
} from "./support/auth/sessions";
import {
  authHeadersForStorageState,
  sessionCookieName,
} from "./support/auth/storageState";
import {
  enrollTotpViaBootstrap,
  generateTotpCode,
} from "./support/auth/suiteAdmin";
import { browserScopeFor, responseBarrier } from "./support/runtime/cleanup";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { publicHttpOperation } from "./support/transport/publicHttpOperationClient";
import { atJsonOrigin } from "./support/transport/publicJsonClient";
import {
  awaitResponseBarrier,
  fulfillOperationError,
  installOwnedRoute,
  installPublicErrorResponse,
  removeOwnedRoute,
} from "./support/transport/requestInterception";

async function expectCurrentIncidentRole(page: Page, roleText: string) {
  const accountMenuTrigger = page.getByRole("button", {
    name: "Account and application navigation",
  });
  await accountMenuTrigger.click();
  await expect(page.getByTestId(currentIncidentRoleTestId())).toHaveText(
    roleText,
  );
  await accountMenuTrigger.click();
}

async function expectLandingAccountSession(page: Page) {
  await new AccountSettings(page).openSecurity();
  await expect(page.getByTestId(accountTestId("refresh-state"))).toBeVisible();
  await expect(page.getByTestId(accountTestId("logout"))).toBeVisible();
  await expect(
    page.getByTestId(accountTestId("password-current")),
  ).toBeVisible();
}

test("signs in as a local user and inspects the ordinary session surface", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const email = uniqueEmail("authentication-e101");
  const password = "AuthenticationE101Pass!";
  const user = await createDeploymentUser(testActorRequest, {
    email,
    display_name: "Authentication E101",
    initial_password: password,
    mfa_required: false,
    is_deployment_admin: false,
  });

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await expect(page.getByTestId(authTestId("login-username"))).toBeVisible();
  const loginResponse = waitForPublicAPIResponse(page, {
    method: "POST",
    path: "/api/v1/auth/login",
    status: 200,
  });
  const credentialStateResponse = waitForPublicAPIResponse(page, {
    method: "GET",
    path: "/api/v1/auth/credential-state",
    status: 200,
  });
  const incidentListResponse = waitForPublicAPIResponse(page, {
    method: "GET",
    path: "/api/v1/incidents",
    status: 200,
  });
  const releaseLogin = responseBarrier(page);
  let loginWrites = 0;
  await installOwnedRoute(page, "**/api/v1/auth/login", async (route) => {
    ++loginWrites;
    if (!(await awaitResponseBarrier(route, releaseLogin.promise))) return;
    await route.continue();
  });
  await new AuthGateway(page).login(email, password);
  await page.getByTestId(authTestId("login-username")).evaluate((input) => {
    const form = input.closest("form");
    form?.requestSubmit();
    form?.requestSubmit();
  });
  await expect.poll(() => loginWrites).toBe(1);
  releaseLogin.release();
  await Promise.all([loginResponse, incidentListResponse]);
  expect((await (await loginResponse).json()).data.user_id).toBe(user.user_id);
  await expectLandingAccountSession(page);
  await credentialStateResponse;
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email,
    purpose: "authentication e101 successful ordinary login",
    userId: user.user_id,
  });
  await page.getByTestId(accountTestId("logout")).click();
  await expect(page.getByTestId(authTestId("login-username"))).toBeVisible();
  await removeOwnedRoute(page, "**/api/v1/auth/login");
  await installOwnedRoute(page, "**/api/v1/auth/login", async (route) => {
    ++loginWrites;
    const committed = await route.fetch();
    expect(committed.status()).toBe(200);
    // Preserve the real cookie-changing response headers but lose its receipt body.
    await route.fulfill({ response: committed, body: "{}" });
  });
  let inspections = 0;
  await installOwnedRoute(page, "**/api/v1/auth/session", async (route) => {
    ++inspections;
    if (inspections === 1)
      await fulfillOperationError(
        route,
        "getCurrentSession",
        503,
        "service_unavailable",
        {
          retryable: true,
          details: { reason_code: "extension_publication_pending" },
        },
      );
    else await route.continue();
  });
  await new AuthGateway(page).login(email, password);
  const inspect = page.getByRole("button", { name: "Retry session check" });
  await expect.poll(() => inspections).toBe(1);
  await expect(inspect).toBeEnabled();
  await inspect.click();
  await expectLandingAccountSession(page);
  expect(loginWrites).toBe(2);
  expect(inspections).toBe(2);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication read recovery",
    email,
    purpose: "manual observation after an unavailable initial read",
    userId: user.user_id,
  });

  // An account with no authenticator is asked for no proof of one (Core 01
  // REQ-01-524 and REQ-01-525): it sets one up from the Security tab with no
  // password, and the tab then asks for that factor's proofs.
  const security = page.getByRole("dialog", { name: "Account settings" });
  const setup = security.getByRole("region", { name: "TOTP setup" });
  await expect(setup).toBeVisible();
  await expect(security.locator("input")).toHaveCount(2);
  const begin = page.getByTestId(accountTestId("totp-begin"));
  await begin.focus();
  await page.keyboard.press("Enter");
  const setupKey = await page
    .getByTestId(accountTestId("totp-setup-key"))
    .innerText();
  // The command is not drawn above the key it produced; the section's title
  // takes the focus that command held.
  await expect(begin).toHaveCount(0);
  await expect(setup.getByText("TOTP setup", { exact: true })).toBeFocused();

  // A page that began nothing holds no key for this setup: it says that a
  // setup is pending and until when, and offers no begin.
  const otherPage = await page.context().newPage();
  await otherPage.goto("/");
  await new AccountSettings(otherPage).openSecurity();
  await expect(
    otherPage
      .getByRole("region", { name: "TOTP setup" })
      .getByText(
        /^An authenticator setup was started and is not finished\. Finish it where it was started, or begin a new one after \d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} UTC\.$/u,
      ),
  ).toBeVisible();
  await expect(otherPage.getByTestId(accountTestId("totp-begin"))).toHaveCount(
    0,
  );
  await otherPage.close();

  // Closing the dialog before the code is entered loses nothing: this page
  // kept its request's key, so the same command reopens the same setup (Core
  // 01 REQ-01-525).
  await page
    .getByRole("button", { name: "Close account settings", exact: true })
    .click();
  await expect(security).toHaveCount(0);
  await new AccountSettings(page).openSecurity();
  await expect(
    setup.getByText(/^An authenticator setup was started/u),
  ).toHaveCount(0);
  await begin.click();
  await expect(page.getByTestId(accountTestId("totp-setup-key"))).toHaveText(
    setupKey,
  );
  await setup
    .getByLabel("TOTP code", { exact: true })
    .fill(generateTotpCode(setupKey));
  await page.getByTestId(accountTestId("totp-complete")).click();
  const replacement = security.getByRole("region", {
    name: "TOTP replacement",
  });
  await expect(replacement).toBeVisible();
  await expect(
    replacement.getByText("TOTP replacement", { exact: true }),
  ).toBeFocused();
  await expect(page.getByTestId(accountTestId("totp-setup-key"))).toHaveCount(
    0,
  );
  await expect(security.locator("input")).toHaveCount(5);
  await expect(
    page.getByTestId(accountTestId("password-factor-code")),
  ).toBeVisible();
  await expect(
    page.getByTestId(accountTestId("totp-current-factor")),
  ).toBeVisible();
});

test("requires MFA on the ordinary login surface, rejects wrong codes, and accepts a valid TOTP code", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const email = uniqueEmail("authentication-e102");
  const password = "AuthenticationE102Pass!";
  const user = await createDeploymentUser(testActorRequest, {
    email,
    display_name: "Authentication E102",
    initial_password: password,
    mfa_required: true,
    is_deployment_admin: false,
  });
  const secretBase32 = await enrollTotpViaBootstrap(page, email, password);

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  const missingTotpResponse = waitForPublicAPIResponse(page, {
    method: "POST",
    path: "/api/v1/auth/login",
    status: 401,
  });

  await new AuthGateway(page).login(email, password);
  await missingTotpResponse;
  await expect(page.getByTestId(authTestId("shell"))).toHaveAttribute(
    "data-bootstrap-state",
    "mfa_required",
  );
  await expect(page.getByTestId(authTestId("login-totp-code"))).toBeVisible();
  await expect(page.getByTestId(authTestId("feedback"))).toHaveText(
    "Authenticator code required.",
  );
  expect(await hasSessionCookie(page)).toBeFalsy();

  const wrongTotpResponse = waitForPublicAPIResponse(page, {
    method: "POST",
    path: "/api/v1/auth/login",
    status: 401,
  });
  // Exclude the entire submission window plus both accepted adjacent steps.
  // This uses the ordinary shared clock; it never changes the runtime profile.
  const wrongCodeStart = Date.now();
  const wrongCodeEnd = wrongCodeStart + 60_000;
  const acceptedCodes = new Set<string>();
  for (
    let step = Math.floor(wrongCodeStart / 30_000) - 1;
    step <= Math.floor(wrongCodeEnd / 30_000) + 1;
    step += 1
  ) {
    acceptedCodes.add(generateTotpCode(secretBase32, step * 30_000));
  }
  let wrongCode = 0;
  while (acceptedCodes.has(String(wrongCode).padStart(6, "0"))) wrongCode += 1;
  await new AuthGateway(page).login(
    email,
    password,
    String(wrongCode).padStart(6, "0"),
  );
  await wrongTotpResponse;
  expect(Date.now()).toBeGreaterThanOrEqual(wrongCodeStart);
  expect(Date.now()).toBeLessThanOrEqual(wrongCodeEnd);
  await expect(page.getByTestId(authTestId("login-totp-code"))).toHaveValue("");
  await expect(page.getByTestId(authTestId("login-password"))).toHaveValue(
    password,
  );
  await expect(page.getByTestId(authTestId("feedback"))).toHaveText(
    "The verification code is incorrect or expired.",
  );
  expect(await hasSessionCookie(page)).toBeFalsy();

  const validTotpResponse = waitForPublicAPIResponse(page, {
    method: "POST",
    path: "/api/v1/auth/login",
    status: 200,
  });
  await new AuthGateway(page).login(
    email,
    password,
    generateTotpCode(secretBase32),
  );
  await validTotpResponse;
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email,
    purpose: "authentication e102 successful ordinary login",
    userId: user.user_id,
  });
});

test("rejects invalid credentials without issuing a session cookie", async ({
  page,
  testActorRequest,
}) => {
  const email = uniqueEmail("authentication-e103");
  await createDeploymentUser(testActorRequest, {
    email,
    display_name: "Authentication E103",
    initial_password: "AuthenticationE103Pass!",
    mfa_required: false,
    is_deployment_admin: false,
  });

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  const invalidLoginResponse = waitForPublicAPIResponse(page, {
    method: "POST",
    path: "/api/v1/auth/login",
    status: 401,
  });
  await new AuthGateway(page).login(email, "WrongPassword1!");
  await invalidLoginResponse;
  await expect(page.getByTestId(authTestId("feedback"))).toHaveText(
    "Email or password is incorrect.",
  );
  expect(await hasSessionCookie(page)).toBeFalsy();
});

test("lets deployment admins create and patch users, rejects stale versions, and shows the last-admin guard on the ordinary shell", async ({
  page,
  testActorRequest,
}) => {
  await new AuthGateway(page).goto();
  const createEmail = uniqueEmail("authentication-e105");

  await new DeploymentAdministration(page).createUser({
    email: createEmail,
    displayName: "Authentication E105 User",
    password: "AuthenticationE105Pass!",
    mfaRequired: false,
  });

  await expect(page.getByTestId(deploymentAdminTestId("status"))).toHaveText(
    "Created local user",
  );
  await expect(
    page.getByTestId(deploymentAdminTestId("target-user-detail")),
  ).toHaveAttribute("data-user-version", "1");
  const createdUserID = await page
    .getByTestId(deploymentAdminTestId("target-user-id"))
    .textContent();
  if (!createdUserID) {
    throw new Error("missing created user id");
  }

  await page
    .getByTestId(deploymentAdminTestId("patch-display-name"))
    .fill("Authentication E105 Patched");
  await new DeploymentAdministration(page).patchTargetUser();
  await expect(
    page.getByTestId(deploymentAdminTestId("target-user-detail")),
  ).toHaveAttribute("data-user-version", "2");

  await patchUser(testActorRequest, createdUserID, {
    base_user_version: 2,
    display_name: "Authentication E105 Concurrent",
  });
  await page
    .getByTestId(deploymentAdminTestId("patch-display-name"))
    .fill("Stale reviewed edit");
  await new DeploymentAdministration(page).patchTargetUser();
  await expect(page.getByTestId(publicErrorCodeTestId("admin"))).toHaveText(
    "user_version_conflict",
  );

  await expect(
    page.getByTestId(deploymentAdminTestId("patch-display-name")),
  ).toHaveValue("Stale reviewed edit");
  await page
    .getByRole("button", { name: "Discard user edits", exact: true })
    .click();
  await page
    .getByRole("button", { name: "Review remaining edits", exact: true })
    .click();

  // Real Back/Forward traversal retains one draft until an explicit leave decision.
  await page
    .getByTestId(deploymentAdminTestId("patch-display-name"))
    .fill("Navigation draft");
  // A full-document departure uses the browser's native unload decision.
  const unload = page.waitForEvent("dialog");
  await page.evaluate(() => {
    setTimeout(() => window.location.reload(), 0);
  });
  const departure = await unload;
  expect(departure.type()).toBe("beforeunload");
  await departure.dismiss();
  await expect(
    page.getByTestId(deploymentAdminTestId("patch-display-name")),
  ).toHaveValue("Navigation draft");
  const leave = page.getByRole("dialog", { name: "Unsaved user changes" });
  await page
    .getByTestId(landingAdminMenuItemTestId("administrative-audit"))
    .click();
  await expect(leave).toBeVisible();
  expect(await leave.evaluate((node) => node.matches(":modal"))).toBe(true);
  await leave.getByRole("button", { name: "Stay", exact: true }).click();
  await expect(
    page.getByTestId(landingAdminMenuItemTestId("deployment-users")),
  ).toHaveAttribute("aria-pressed", "true");
  await page.evaluate(() => window.history.back());
  await expect(leave).toBeVisible();
  await expect(
    leave.getByRole("button", { name: "Stay", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(leave).toHaveCount(0);
  await expect(page).toHaveURL(/deployment-administration/);
  await page.evaluate(() => window.history.back());
  await expect(leave).toBeVisible();
  await leave
    .getByRole("button", { name: "Save and leave", exact: true })
    .click();
  await expect(page).not.toHaveURL(/deployment-administration/);
  await page.evaluate(() => window.history.forward());
  await expect(page).toHaveURL(/deployment-administration/);
  await expect(
    page.getByTestId(deploymentAdminTestId("patch-display-name")),
  ).toHaveValue("Navigation draft");

  const currentAdminID = (await readCurrentSession(page)).user_id;
  if (!currentAdminID) {
    throw new Error("missing current admin user id");
  }
  const guard = await installPublicErrorResponse(page, {
    method: "PATCH",
    path: `/api/v1/users/${currentAdminID}`,
    code: "last_deployment_admin",
    status: 409,
    times: 2,
  });
  await new DeploymentAdministration(page).loadTargetUser(currentAdminID);
  await expect(
    page.getByTestId(deploymentAdminTestId("patch-is-deployment-admin")),
  ).toBeChecked();
  await expect(
    page.getByTestId(deploymentAdminTestId("patch-is-active")),
  ).toBeChecked();

  await new DeploymentAdministration(page).setCheckbox(
    deploymentAdminTestId("patch-is-deployment-admin"),
    false,
  );
  await new DeploymentAdministration(page).patchTargetUser();
  await expect(page.getByTestId(publicErrorCodeTestId("admin"))).toHaveText(
    "last_deployment_admin",
  );

  await page
    .getByRole("button", { name: "Discard user edits", exact: true })
    .click();
  await new DeploymentAdministration(page).loadTargetUser(currentAdminID);
  await expect(
    page.getByTestId(deploymentAdminTestId("patch-is-deployment-admin")),
  ).toBeChecked();
  await new DeploymentAdministration(page).setCheckbox(
    deploymentAdminTestId("patch-is-active"),
    false,
  );
  await new DeploymentAdministration(page).patchTargetUser();
  await expect(page.getByTestId(publicErrorCodeTestId("admin"))).toHaveText(
    "last_deployment_admin",
  );
  await page
    .getByRole("button", { name: "Discard user edits", exact: true })
    .click();
  expect(guard.hitCount()).toBe(2);
  await guard.dispose();
});

test("follows the bootstrap-token enrollment sequence on the ordinary login shell and proves completion alone issues no session", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const email = uniqueEmail("authentication-e106");
  const password = "AuthenticationE106Pass!";
  const user = await createDeploymentUser(testActorRequest, {
    email,
    display_name: "Authentication E106",
    initial_password: password,
    mfa_required: true,
    is_deployment_admin: false,
  });

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(email, password);
  await expect(page.getByTestId(authTestId("shell"))).toHaveAttribute(
    "data-bootstrap-state",
    "mfa_setup_required",
  );
  await expect(
    page.getByRole("form", { name: "Authenticator setup" }),
  ).toBeVisible();
  await expect(page.getByText("Enrollment id", { exact: true })).toHaveCount(0);
  expect(await hasSessionCookie(page)).toBeFalsy();

  await new AuthGateway(page).beginBootstrapEnrollment();
  const secretBase32 = await new AuthGateway(page).requireText(
    authTestId("bootstrap-setup-key"),
  );

  await new AuthGateway(page).completeBootstrapEnrollment(
    generateTotpCode(secretBase32),
  );
  await expect(
    page.getByText("Authenticator setup is complete. Sign in again.").first(),
  ).toBeVisible();
  expect(await hasSessionCookie(page)).toBeFalsy();

  await new AuthGateway(page).login(email, password);
  await expect(page.getByTestId(authTestId("shell"))).toHaveAttribute(
    "data-bootstrap-state",
    "mfa_required",
  );

  await new AuthGateway(page).login(
    email,
    password,
    generateTotpCode(secretBase32),
  );
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email,
    purpose: "authentication e106 post-bootstrap login",
    userId: user.user_id,
  });

  const loadedUser = await loadUser(testActorRequest, user.user_id);
  await resetUserTotp(
    testActorRequest,
    user.user_id,
    loadedUser.user_version,
    "authentication e106 admin totp reset",
  );

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(email, password);
  await expect(page.getByTestId(authTestId("shell"))).toHaveAttribute(
    "data-bootstrap-state",
    "mfa_setup_required",
  );
  await expect(
    page.getByRole("form", { name: "Authenticator setup" }),
  ).toBeVisible();
  await expect(page.getByText("Enrollment id", { exact: true })).toHaveCount(0);
  expect(await hasSessionCookie(page)).toBeFalsy();

  await new AuthGateway(page).beginBootstrapEnrollment();
  const replacementSecretBase32 = await new AuthGateway(page).requireText(
    authTestId("bootstrap-setup-key"),
  );

  await new AuthGateway(page).completeBootstrapEnrollment(
    generateTotpCode(replacementSecretBase32),
  );
  await expect(
    page.getByText("Authenticator setup is complete. Sign in again.").first(),
  ).toBeVisible();
  expect(await hasSessionCookie(page)).toBeFalsy();

  await new AuthGateway(page).login(email, password);
  await expect(page.getByTestId(authTestId("shell"))).toHaveAttribute(
    "data-bootstrap-state",
    "mfa_required",
  );

  await new AuthGateway(page).login(
    email,
    password,
    generateTotpCode(replacementSecretBase32),
  );
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email,
    purpose: "authentication e106 post-reset bootstrap login",
    userId: user.user_id,
  });
});

test("requires the current password and current TOTP code, revokes the session immediately, and requires re-login with the new password", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const email = uniqueEmail("authentication-e107");
  const password = "AuthenticationE107Pass!";
  const user = await createDeploymentUser(testActorRequest, {
    email,
    display_name: "Authentication E107",
    initial_password: password,
    mfa_required: true,
    is_deployment_admin: false,
  });
  const secretBase32 = await enrollTotpViaBootstrap(page, email, password);

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(
    email,
    password,
    generateTotpCode(secretBase32),
  );
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email,
    purpose: "authentication e107 initial login before password change",
    userId: user.user_id,
  });

  let passwordWrites = 0;
  page.on("request", (request) => {
    if (
      request.method() === "POST" &&
      new URL(request.url()).pathname === "/api/v1/auth/password/change"
    )
      ++passwordWrites;
  });
  await new AccountSettings(page).changePassword(
    "WrongCurrent1!",
    "AuthenticationE107Changed!",
    generateTotpCode(secretBase32),
  );
  await expect(page.getByTestId(publicErrorCodeTestId("account"))).toHaveText(
    "invalid_current_password",
  );
  await expect(page.getByTestId(accountTestId("password-current"))).toHaveValue(
    "",
  );
  await expect(page.getByTestId(accountTestId("password-next"))).toHaveValue(
    "",
  );
  await expect(
    page.getByTestId(accountTestId("password-factor-code")),
  ).toHaveValue("");

  await new AccountSettings(page).changePassword(
    password,
    "AuthenticationE107Changed!",
    "",
  );
  await expect(
    page.getByTestId(accountTestId("password-factor-code")),
  ).toHaveAttribute("aria-invalid", "true");
  await expect(
    page.getByText("Enter a six-digit authenticator code.", { exact: true }),
  ).toBeVisible();
  expect(passwordWrites).toBe(1);

  await new AccountSettings(page).changePassword(
    password,
    "AuthenticationE107Changed!",
    generateTotpCode(secretBase32),
  );
  await expect(page.getByTestId(authTestId("login-username"))).toBeVisible();

  await new AuthGateway(page).login(email, password);
  await expect(page.getByTestId(authTestId("feedback"))).toHaveText(
    "Email or password is incorrect.",
  );

  await new AuthGateway(page).login(
    email,
    "AuthenticationE107Changed!",
    generateTotpCode(secretBase32),
  );
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email,
    purpose: "authentication e107 login after password change",
    userId: user.user_id,
  });
});

test("keeps deployment-user administration on deployment-admin sessions and hides it from an incident admin on the ordinary shell", async ({
  page,
  sessionTracker,
  testActor,
  testActorRequest,
}) => {
  const targetEmail = uniqueEmail("authentication-e108-target");
  const targetPassword = "AuthenticationE108Pass!";
  const targetUser = await createDeploymentUser(testActorRequest, {
    email: targetEmail,
    display_name: "Authentication E108 Target",
    initial_password: targetPassword,
    mfa_required: true,
    is_deployment_admin: false,
  });
  await enrollTotpViaBootstrap(page, targetEmail, targetPassword);

  const incidentAdminEmail = uniqueEmail("authentication-e108-incident-admin");
  const incidentAdminPassword = "AuthenticationE108Incident!";
  const incidentAdminUser = await createDeploymentUser(testActorRequest, {
    email: incidentAdminEmail,
    display_name: "Authentication E108 Incident Admin",
    initial_password: incidentAdminPassword,
    mfa_required: false,
    is_deployment_admin: false,
  });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ACCESS-SESSION"),
    "Authentication access-control",
  );
  await createIncidentMembership(page, incidentId, incidentAdminEmail, "admin");

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(incidentAdminEmail, incidentAdminPassword);
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email: incidentAdminEmail,
    purpose: "authentication e108 incident-admin login",
    userId: incidentAdminUser.user_id,
  });
  await expect(
    page.getByTestId(landingAdminMenuItemTestId("deployment-users")),
  ).toHaveCount(0);
  await expect(
    page.getByTestId(deploymentAdminTestId("access-note")),
  ).toHaveCount(0);
  await expect(
    page.getByTestId(deploymentAdminTestId("password-reset")),
  ).toHaveCount(0);

  const targetUserVersion = (
    await loadUser(testActorRequest, targetUser.user_id)
  ).user_version;
  const incidentAdminRequests = await browserScopeFor(page).ownRequestContext(
    async () =>
      request.newContext({
        baseURL: apiBase,
        extraHTTPHeaders: authHeadersForStorageState(
          await page.context().storageState(),
        ),
      }),
  );
  await expectUnauthorizedCredentialAction(
    incidentAdminRequests,
    `/api/v1/users/${targetUser.user_id}/password/reset`,
    {
      base_user_version: targetUserVersion,
      client_txn_id: uniqueTxn("authentication-e108-incident-password-reset"),
      new_password: "AuthenticationE108Changed!",
      reason: "incident admin denial probe",
    },
  );
  await expectUnauthorizedCredentialAction(
    incidentAdminRequests,
    `/api/v1/users/${targetUser.user_id}/mfa/totp/reset`,
    {
      base_user_version: targetUserVersion,
      client_txn_id: uniqueTxn("authentication-e108-incident-totp-reset"),
      reason: "incident admin denial probe",
    },
  );
  await expectUnauthorizedCredentialAction(
    incidentAdminRequests,
    `/api/v1/users/${targetUser.user_id}/sessions/revoke-all`,
    {
      client_txn_id: uniqueTxn("authentication-e108-incident-revoke-all"),
      reason: "incident admin denial probe",
    },
  );

  await restoreTrackedStorageState(page, testActor.storageState);
  await new AuthGateway(page).goto();
  await new DeploymentAdministration(page).loadTargetUser(targetUser.user_id);
  await expect(
    page.getByTestId(deploymentAdminTestId("target-user-detail")),
  ).toHaveAttribute("data-user-version", String(targetUserVersion));
  await page.getByTestId(deploymentAdminTestId("password-reset")).click();
  await page
    .getByTestId(deploymentAdminTestId("new-password"))
    .fill("AuthenticationE108Changed!");
  await page
    .getByTestId(deploymentAdminTestId("reason"))
    .fill("deployment admin action");

  await page.getByTestId(deploymentAdminTestId("password-reset")).click();
  await expect(page.getByTestId(deploymentAdminTestId("status"))).toHaveText(
    "Reset user password",
  );
  await expect(
    page.getByTestId(deploymentAdminTestId("target-user-detail")),
  ).toHaveAttribute("data-user-version", String(targetUserVersion + 1));

  await page.getByTestId(deploymentAdminTestId("totp-reset")).click();
  await page
    .getByTestId(deploymentAdminTestId("reason"))
    .fill("deployment admin action");
  await page.getByTestId(deploymentAdminTestId("totp-reset")).click();
  await expect(page.getByTestId(deploymentAdminTestId("status"))).toHaveText(
    "Reset user TOTP",
  );
  await expect(
    page.getByTestId(deploymentAdminTestId("target-user-detail")),
  ).toHaveAttribute("data-user-version", String(targetUserVersion + 2));

  await page.getByTestId(deploymentAdminTestId("revoke-all")).click();
  await page
    .getByTestId(deploymentAdminTestId("reason"))
    .fill("deployment admin action");
  await page.getByTestId(deploymentAdminTestId("revoke-all")).click();
  await expect(page.getByTestId(deploymentAdminTestId("status"))).toHaveText(
    "Revoked every user session",
  );
  await expect(
    page.getByTestId(deploymentAdminTestId("target-user-detail")),
  ).toHaveAttribute("data-user-version", String(targetUserVersion + 2));

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(incidentAdminEmail, incidentAdminPassword);
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email: incidentAdminEmail,
    purpose: "authentication e108 incident-admin login after admin actions",
    userId: incidentAdminUser.user_id,
  });
});

test("creates an incident from the landing screen, lists it, and opens the workbook as incident admin", async ({
  page,
}) => {
  const incidentKey = uniqueIncidentKey("INCIDENT-DIRECTORY");
  const incidentTitle = "Authentication incident-directory";
  const secondIncidentKey = uniqueIncidentKey("INCIDENT-DIRECTORY-COMPANION");
  const secondIncidentTitle = "Authentication incident-directory companion";

  await new IncidentDirectory(page).goto();
  await expect(page.getByTestId(incidentLandingTestId("shell"))).toBeVisible();

  const createResponsePromise = waitForPublicAPIResponse(page, {
    method: "POST",
    path: "/api/v1/incidents",
    status: [200, 201],
  });
  await new IncidentDirectory(page).createAndOpenIncident(
    incidentKey,
    incidentTitle,
  );
  const createResponse = await createResponsePromise;
  const createBody = (await createResponse.json()) as {
    data: { incident_id: string };
  };
  const incidentId = createBody.data.incident_id;

  await expect(page).toHaveURL(new RegExp(`incident_id=${incidentId}`));
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: admin");
  await openIncidentControls(page);
  await expect(
    page.getByTestId(incidentAdministrationTestId("summary-key")),
  ).toHaveText(incidentKey);

  const secondIncidentId = await createIncident(
    page,
    secondIncidentKey,
    secondIncidentTitle,
  );
  await new IncidentDirectory(page).open();
  await expect(
    page.getByTestId(landingIncidentCardTestId(incidentId)),
  ).toContainText(incidentTitle);
  await expect(
    page.getByTestId(landingIncidentCardTestId(incidentId)),
  ).toContainText(incidentKey);
  await expect(
    page.getByTestId(landingIncidentCardTestId(secondIncidentId)),
  ).toContainText(secondIncidentTitle);

  await new IncidentDirectory(page).openIncident(incidentId);
  await expect(page).toHaveURL(new RegExp(`incident_id=${incidentId}`));
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();

  // The list states the update time to the second and keeps the complete
  // value as its tooltip (Design §12.8).
  await new IncidentDirectory(page).open();
  const secondCard = page.getByTestId(
    landingIncidentCardTestId(secondIncidentId),
  );
  const updated = secondCard.locator(
    '[data-generated-metadata="directory-updated-at"]',
  );
  await expect(updated).toHaveText(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} UTC$/);
  await expect(updated).toHaveAttribute(
    "title",
    /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$/,
  );
  // Open and the title are both at least the minimum target (Design §8.3A),
  // and the title opens its incident from the keyboard and the pointer.
  const secondTitle = secondCard.getByRole("button", {
    name: secondIncidentTitle,
    exact: true,
  });
  for (const target of [
    page.getByTestId(landingIncidentOpenButtonTestId(secondIncidentId)),
    secondTitle,
  ]) {
    const box = await target.boundingBox();
    expect(box?.width ?? 0).toBeGreaterThanOrEqual(24);
    expect(box?.height ?? 0).toBeGreaterThanOrEqual(24);
  }
  await secondTitle.focus();
  await secondTitle.press("Enter");
  await expect(page).toHaveURL(new RegExp(`incident_id=${secondIncidentId}`));
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await new IncidentDirectory(page).open();
  await page
    .getByTestId(landingIncidentCardTestId(incidentId))
    .getByRole("button", { name: incidentTitle, exact: true })
    .click();
  await expect(page).toHaveURL(new RegExp(`incident_id=${incidentId}`));
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
});

test("creates an incident with native keyboard submission and associated field errors", async ({
  page,
}) => {
  const bodies: Record<string, unknown>[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "POST" &&
      new URL(request.url()).pathname === "/api/v1/incidents"
    )
      bodies.push(request.postDataJSON());
  });
  await new IncidentDirectory(page).goto();
  const trigger = page.getByTestId(incidentLandingTestId("create-open-button"));
  await trigger.focus();
  await page.keyboard.press("Enter");
  const form = page.getByRole("form", { name: "New incident" });
  const key = form.getByLabel("Incident key", { exact: true });
  const title = form.getByLabel("Title", { exact: true });
  await expect(key).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(key).toHaveAttribute("aria-invalid", "true");
  await expect(key).toHaveAccessibleDescription("Incident key is required.");
  await expect(title).toHaveAccessibleDescription("Title is required.");
  expect(bodies).toHaveLength(0);
  const incidentKey = uniqueIncidentKey("KEYBOARD-CREATE");
  await page.keyboard.type(`  ${incidentKey}  `);
  await page.keyboard.press("Tab");
  await page.keyboard.type("Keyboard incident creation");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Tab");
  const description = form.getByLabel("Description", { exact: true });
  await expect(description).toBeFocused();
  await page.keyboard.type("First line");
  await page.keyboard.press("Enter");
  await page.keyboard.type("Second line");
  await expect(description).toHaveValue("First line\nSecond line");
  expect(bodies).toHaveLength(0);
  await page.keyboard.press("Tab");
  await page.keyboard.type("s".repeat(129));
  const invalid = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      new URL(response.url()).pathname === "/api/v1/incidents" &&
      response.status() === 400,
  );
  await page.keyboard.press("Enter");
  await invalid;
  const severity = form.getByLabel("Severity", { exact: true });
  await expect(severity).toHaveAttribute("aria-invalid", "true");
  await expect(severity).toHaveAccessibleDescription(/shorter|Shorten/);
  await expect(severity).toBeFocused();
  await page.keyboard.press("ControlOrMeta+A");
  await page.keyboard.type("high");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Home");
  await page.keyboard.press("ArrowDown");
  await expect(form.getByLabel("TLP", { exact: true })).toHaveValue(
    "TLP:CLEAR",
  );
  await page.keyboard.press("Tab");
  await page.keyboard.type("triage");
  await page.keyboard.press("Tab");
  await page.keyboard.type("CASE-CREATE");
  const accepted = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      new URL(response.url()).pathname === "/api/v1/incidents" &&
      response.status() === 201,
  );
  await page.keyboard.press("Enter");
  const response = await accepted;
  const resource = (await response.json()).data;
  await expect(page).toHaveURL(
    new RegExp(`incident_id=${resource.incident_id}`),
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: admin");
  expect(bodies[1]).toEqual({
    client_txn_id: expect.any(String),
    incident_key: `  ${incidentKey}  `,
    title: "Keyboard incident creation",
    description: "First line\nSecond line",
    severity: "high",
    tlp: "TLP:CLEAR",
    current_phase: "triage",
    primary_external_case_ref: "CASE-CREATE",
  });
  expect(resource).toMatchObject({
    incident_key: incidentKey,
    status: "active",
    incident_version: 1,
    closed_at: null,
  });
  expect(new URL(page.url()).searchParams.has("sheet_ref")).toBe(false);
  await new IncidentDirectory(page).openCreation();
  await key.fill(incidentKey);
  await title.fill("Duplicate key");
  await title.press("Enter");
  await expect(key).toHaveAccessibleDescription(
    "This incident key is already in use. Choose another key.",
  );
  await expect(key).toHaveAttribute("aria-invalid", "true");
  await expect(title).toHaveValue("Duplicate key");
});

test("replays a committed incident after transport loss without duplicate dispatch or recreation", async ({
  page,
}) => {
  const releaseResponse = responseBarrier(page);
  const committed = responseBarrier(page);
  const bodies: Record<string, unknown>[] = [];
  let originalId = "";
  await installOwnedRoute(page, "**/api/v1/incidents", async (route) => {
    if (route.request().method() !== "POST") return route.continue();
    bodies.push(route.request().postDataJSON());
    const response = await route.fetch();
    if (bodies.length === 1) {
      expect(response.status()).toBe(201);
      originalId = (await response.json()).data.incident_id;
      committed.release();
      if (!(await awaitResponseBarrier(route, releaseResponse.promise))) return;
      await route.abort("failed");
    } else {
      expect(response.status()).toBe(200);
      expect((await response.json()).data.incident_id).toBe(originalId);
      await route.fulfill({ response });
    }
  });
  await new IncidentDirectory(page).goto();
  const form = await new IncidentDirectory(page).openCreation();
  await form
    .getByLabel("Incident key", { exact: true })
    .fill(uniqueIncidentKey("REPLAY-CREATE"));
  await form.getByLabel("Title", { exact: true }).fill("Recovered incident");
  await form
    .getByRole("button", { name: "Create and open", exact: true })
    .evaluate((button) => {
      (button as HTMLButtonElement).click();
      (button as HTMLButtonElement).click();
    });
  await committed.promise;
  await form.getByLabel("Title", { exact: true }).focus();
  await page.keyboard.down("Enter");
  await page.keyboard.down("Enter");
  await page.keyboard.up("Enter");
  expect(bodies).toHaveLength(1);
  await expect(form).toHaveAttribute("aria-busy", "true");
  releaseResponse.release();
  await expect(
    form.getByRole("button", { name: "Retry creation" }),
  ).toBeVisible();
  const title = form.getByLabel("Title", { exact: true });
  await expect(title).toHaveAttribute("readonly", "");
  await title.focus();
  await page.keyboard.press("ControlOrMeta+A");
  await page.keyboard.type("Edited request");
  await expect(title).toHaveValue("Recovered incident");
  await page.keyboard.press("Escape");
  await expect(form).toBeHidden();
  const trigger = page.getByTestId(incidentLandingTestId("create-open-button"));
  await expect(trigger).toBeFocused();
  await expect(
    page.getByTestId(incidentLandingTestId("create-status")),
  ).toContainText("The outcome of creating the incident is unknown");
  await page.keyboard.press("Enter");
  await expect(
    form.getByRole("button", { name: "Retry creation" }),
  ).toBeFocused();
  let failMembershipRefresh = true;
  await installOwnedRoute(page, "**/api/v1/auth/session", async (route) => {
    if (!failMembershipRefresh) return route.continue();
    failMembershipRefresh = false;
    // A declared 503 fails the membership refresh once.
    await fulfillOperationError(
      route,
      "getCurrentSession",
      503,
      "service_unavailable",
      { retryable: true, details: { reason_code: "admission_paused" } },
    );
  });
  await page.keyboard.press("Enter");
  await expect(
    page.getByTestId(incidentLandingTestId("create-status")),
  ).toContainText("Incident created, but the workbook could not be opened");
  expect(bodies).toHaveLength(2);
  expect(bodies[1]).toEqual(bodies[0]);
  await form.getByRole("button", { name: "Open created incident" }).click();
  await expect(page).toHaveURL(new RegExp(`incident_id=${originalId}`));
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  expect(bodies).toHaveLength(2);
});

test("retains a confirmed creation when account navigation precedes its delayed response", async ({
  page,
}) => {
  const releaseResponse = responseBarrier(page);
  const committed = responseBarrier(page);
  await installOwnedRoute(page, "**/api/v1/incidents", async (route) => {
    if (route.request().method() !== "POST") return route.continue();
    const response = await route.fetch();
    expect(response.status()).toBe(201);
    committed.release();
    if (!(await awaitResponseBarrier(route, releaseResponse.promise))) return;
    await route.fulfill({ response });
  });
  await new IncidentDirectory(page).goto();
  const form = await new IncidentDirectory(page).openCreation();
  await form
    .getByLabel("Incident key", { exact: true })
    .fill(uniqueIncidentKey("DELAYED-CREATE"));
  await form.getByLabel("Title", { exact: true }).fill("Delayed creation");
  await form.getByLabel("Title", { exact: true }).press("Enter");
  await committed.promise;
  await page
    .getByRole("button", { name: "Account and application navigation" })
    .click();
  await page
    .getByRole("menuitem", { name: "Account settings", exact: true })
    .click();
  const dialog = page.getByRole("dialog", { name: "Account settings" });
  await expect(dialog).toBeVisible();
  releaseResponse.release();
  await expect(
    page.getByTestId(incidentLandingTestId("create-status")),
  ).toHaveText("Incident created.");
  expect(new URL(page.url()).searchParams.has("incident_id")).toBe(false);
  await expect(dialog).toBeVisible();
});

test("clears a stale selected incident after membership removal while preserving the account session", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const selectedIncidentId = await createIncident(
    page,
    uniqueIncidentKey("INCIDENT-SELECTION"),
    "Authentication incident-directory selected",
  );
  const alternateIncidentId = await createIncident(
    page,
    uniqueIncidentKey("INCIDENT-ALTERNATE"),
    "Authentication incident-directory alternate",
  );
  const targetEmail = uniqueEmail("authentication-e110-target");
  const targetPassword = "AuthenticationE110Pass!";
  const targetUser = await createDeploymentUser(testActorRequest, {
    email: targetEmail,
    display_name: "Authentication E110 Target",
    initial_password: targetPassword,
    mfa_required: false,
    is_deployment_admin: false,
  });
  await createIncidentMembership(
    page,
    selectedIncidentId,
    targetEmail,
    "admin",
  );
  await createIncidentMembership(
    page,
    alternateIncidentId,
    targetEmail,
    "viewer",
  );

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(targetEmail, targetPassword);
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email: targetEmail,
    purpose: "authentication e110 stale incident selection target",
    userId: targetUser.user_id,
  });

  await new IncidentDirectory(page).openIncident(selectedIncidentId);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: admin");
  await openIncidentControls(page, "memberships");
  await expect(
    page.getByTestId(incidentMembershipRowTestId(targetUser.user_id)),
  ).toBeVisible();
  await expect(
    page.getByTestId(incidentMembershipRoleDisplayTestId(targetUser.user_id)),
  ).toHaveText("admin");
  // The member's card offers both commands; the role form then takes their
  // place in the card.
  await expect(
    page.getByTestId(incidentMembershipDeleteButtonTestId(targetUser.user_id)),
  ).toBeVisible();
  await page
    .getByRole("button", {
      name: /^Change role for Authentication E110 Target/u,
    })
    .click();
  await expect(
    page.getByTestId(incidentMembershipRoleInputTestId(targetUser.user_id)),
  ).toHaveValue("admin");
  await expect(
    page.getByTestId(incidentMembershipPatchButtonTestId(targetUser.user_id)),
  ).toBeVisible();
  await expect(
    page.getByTestId(incidentMembershipDeleteButtonTestId(targetUser.user_id)),
  ).toHaveCount(0);

  const selectedMembership = await loadIncidentMembership(
    testActorRequest,
    selectedIncidentId,
    targetUser.user_id,
  );
  await deleteIncidentMembership(
    testActorRequest,
    selectedIncidentId,
    targetUser.user_id,
    selectedMembership.membership_version,
  );

  await page.reload();
  await expect(page).not.toHaveURL(
    new RegExp(`incident_id=${selectedIncidentId}`),
  );
  await expect(page).not.toHaveURL(/incident_id=/);
  await expect(page.getByTestId(incidentLandingTestId("shell"))).toBeVisible();
  await expectLandingAccountSession(page);

  await new IncidentDirectory(page).openIncident(alternateIncidentId);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: viewer");
});

test("observes current-role authorization on a stale reviewer edit through the public incident error envelope", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ACCESS-BOOTSTRAP"),
    "Authentication access-control",
  );
  const targetEmail = uniqueEmail("authentication-e111-reviewer");
  const targetPassword = "AuthenticationE111Pass!";
  const targetUser = await createDeploymentUser(testActorRequest, {
    email: targetEmail,
    display_name: "Authentication E111 Reviewer",
    initial_password: targetPassword,
    mfa_required: false,
    is_deployment_admin: false,
  });
  await createIncidentMembership(page, incidentId, targetEmail, "reviewer");

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(targetEmail, targetPassword);
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email: targetEmail,
    purpose: "authentication e111 reviewer stale edit",
    userId: targetUser.user_id,
  });

  await new IncidentDirectory(page).openIncident(incidentId);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: reviewer");
  await openIncidentControls(page, "memberships");
  await expect(
    page.getByTestId(incidentMembershipRoleDisplayTestId(targetUser.user_id)),
  ).toHaveText("reviewer");
  await openIncidentControls(page, "incident-fields");
  await expect(
    page.getByTestId(incidentAdministrationTestId("patch-button")),
  ).toBeVisible();

  const reviewerMembership = await loadIncidentMembership(
    testActorRequest,
    incidentId,
    targetUser.user_id,
  );
  await patchIncidentMembership(testActorRequest, incidentId, {
    baseMembershipVersion: reviewerMembership.membership_version,
    role: "editor",
    userId: targetUser.user_id,
  });

  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      request.url().endsWith(`/incidents/${incidentId}`)
    )
      writes.push(request.url());
  });
  await new IncidentDirectory(page).patchIncidentFields({
    currentPhase: "containment",
    externalCase: "CASE-E111",
    tlp: "TLP:AMBER",
  });
  await expect(
    page.getByTestId(incidentAdministrationTestId("patch-readonly-note")),
  ).toBeVisible();
  expect(writes).toHaveLength(0);
  await expect(page.getByText(/Your unsaved changes are kept/u)).toBeVisible();
  const denied = await publicHttpOperation({
    request: atJsonOrigin(page.request, apiBase),
    headers: authHeadersForStorageState(await page.context().storageState()),
    operationID: "patchIncident",
    pathParameters: { incident_id: incidentId },
    body: { base_incident_version: 1, current_phase: "containment" },
  });
  expect(denied).toMatchObject({
    ok: false,
    status: 403,
    payload: { error: { code: "authorization_denied" } },
  });
  await expect(page.locator("body")).not.toContainText("request_id");
  await expect(page.locator("body")).not.toContainText("traceback");
  await page
    .getByRole("button", { name: "Discard changes", exact: true })
    .click();

  await page.reload();
  await expectCurrentIncidentRole(page, "Current incident role: editor");
  await openIncidentControls(page, "incident-fields");
  await expect(
    page.getByTestId(incidentAdministrationTestId("patch-readonly-note")),
  ).toBeVisible();
});

test("returns a revoked target browser to login and allows re-authentication with unchanged incident membership", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ACCESS-SESSION-RECOVERY"),
    "Authentication access-control",
  );
  const alternateIncidentId = await createIncident(
    page,
    uniqueIncidentKey("ACCESS-SESSION-ALTERNATE"),
    "Authentication access-control alternate",
  );
  const targetEmail = uniqueEmail("authentication-e112-target");
  const targetPassword = "AuthenticationE112Pass!";
  const targetUser = await createDeploymentUser(testActorRequest, {
    email: targetEmail,
    display_name: "Authentication E112 Target",
    initial_password: targetPassword,
    mfa_required: false,
    is_deployment_admin: false,
  });
  await createIncidentMembership(page, incidentId, targetEmail, "viewer");
  await createIncidentMembership(
    page,
    alternateIncidentId,
    targetEmail,
    "viewer",
  );

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await new AuthGateway(page).login(targetEmail, targetPassword);
  await expectLandingAccountSession(page);
  await expect(
    page.getByTestId(landingIncidentCardTestId(incidentId)),
  ).toBeVisible();
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email: targetEmail,
    purpose: "authentication e112 target before revoke-all",
    userId: targetUser.user_id,
  });

  await revokeAllSessions(
    testActorRequest,
    targetUser.user_id,
    "authentication e112 explicit revoke-all",
  );

  const revokedSessionResponse = waitForPublicAPIResponse(page, {
    method: "GET",
    path: "/api/v1/incidents",
    status: 401,
  });
  await new IncidentDirectory(page).refresh();
  const sessionResponse = await revokedSessionResponse;
  await expect(sessionResponse.json()).resolves.toMatchObject({
    error: {
      code: "session_required",
    },
  });
  await expect(page.getByTestId(authTestId("login-username"))).toBeVisible();
  await expect(page.getByTestId(authTestId("shell-message"))).toContainText(
    "Sign in again",
  );

  await new AuthGateway(page).login(targetEmail, targetPassword);
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email: targetEmail,
    purpose: "authentication e112 target after revoke-all re-auth",
    userId: targetUser.user_id,
  });
  await expect(
    page.getByTestId(landingIncidentCardTestId(incidentId)),
  ).toBeVisible();

  await new IncidentDirectory(page).openIncident(incidentId);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: viewer");
});

test("Verify ordinary login, incident entry, and current-role refresh stay on public browser routes.", async ({
  page,
  sessionTracker,
  testActorRequest,
}) => {
  const email = uniqueEmail("authentication-auth-session");
  const password = "AuthenticationAUTHSESSIONPass!";
  const user = await createDeploymentUser(testActorRequest, {
    email,
    display_name: "Authentication end-to-end.incident-selection.row-01",
    initial_password: password,
    mfa_required: false,
    is_deployment_admin: false,
  });
  const incidentKey = uniqueIncidentKey("AUTHSESSION");
  const incidentTitle = "end-to-end.incident-selection.row-01 incident entry";
  const incidentId = await createIncident(page, incidentKey, incidentTitle);
  await createIncidentMembership(page, incidentId, email, "admin");

  await clearBrowserSession(page);
  await new AuthGateway(page).goto();
  await expect(page.getByTestId(authTestId("login-username"))).toBeVisible();
  const loginResponse = waitForPublicAPIResponse(page, {
    method: "POST",
    path: "/api/v1/auth/login",
    status: 200,
  });
  await new AuthGateway(page).login(email, password);
  await loginResponse;
  await expectLandingAccountSession(page);
  await sessionTracker.captureCurrentSession(page, {
    createdBy: "authentication ordinary shell",
    email,
    purpose: "end-to-end.incident-selection.row-01 ordinary login",
    userId: user.user_id,
  });

  await new IncidentDirectory(page).goto();
  await expect(page.getByTestId(incidentLandingTestId("shell"))).toBeVisible();
  await expect(
    page.getByTestId(landingIncidentCardTestId(incidentId)),
  ).toContainText(incidentTitle);
  await new IncidentDirectory(page).openIncident(incidentId);
  await expect(page).toHaveURL(new RegExp(`incident_id=${incidentId}`));
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: admin");
  await openIncidentControls(page);
  await expect(
    page.getByTestId(incidentAdministrationTestId("summary-key")),
  ).toHaveText(incidentKey);

  const membership = await loadIncidentMembership(
    testActorRequest,
    incidentId,
    user.user_id,
  );
  await patchIncidentMembership(testActorRequest, incidentId, {
    baseMembershipVersion: membership.membership_version,
    role: "viewer",
    userId: user.user_id,
  });
  await page.reload();
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectCurrentIncidentRole(page, "Current incident role: viewer");
  await expectLandingAccountSession(page);
});

async function createIncident(page: Page, incidentKey: string, title: string) {
  const response = await page.request.post(`${apiBase}/api/v1/incidents`, {
    headers: await csrfHeaders(page),
    data: {
      client_txn_id: uniqueTxn("authentication-incident"),
      incident_key: incidentKey,
      title,
    },
  });
  expect(response.ok()).toBeTruthy();
  const body = (await response.json()) as { data: { incident_id: string } };
  return body.data.incident_id;
}

async function createIncidentMembership(
  page: Page,
  incidentId: string,
  email: string,
  role: string,
) {
  const response = await page.request.post(
    `${apiBase}/api/v1/incidents/${incidentId}/memberships`,
    {
      headers: await csrfHeaders(page),
      data: {
        client_txn_id: uniqueTxn("authentication-membership"),
        email,
        role,
      },
    },
  );
  expect(response.ok()).toBeTruthy();
}

type IncidentMembershipRecord = {
  membership_version: number;
  role: string;
  user_id: string;
};

async function loadIncidentMembership(
  authRequests: APIRequestContext,
  incidentId: string,
  userId: string,
) {
  const response = await authRequests.get(
    `/api/v1/incidents/${incidentId}/memberships`,
  );
  expect(response.ok()).toBeTruthy();
  const body = (await response.json()) as {
    data: { memberships: IncidentMembershipRecord[] };
  };
  const membership =
    body.data.memberships.find((candidate) => candidate.user_id === userId) ??
    null;
  if (membership === null) {
    throw new Error(`missing incident membership for ${userId}`);
  }
  return membership;
}

async function patchIncidentMembership(
  authRequests: APIRequestContext,
  incidentId: string,
  options: {
    baseMembershipVersion: number;
    role: string;
    userId: string;
  },
) {
  const response = await authRequests.patch(
    `/api/v1/incidents/${incidentId}/memberships/${options.userId}`,
    {
      data: {
        base_membership_version: options.baseMembershipVersion,
        role: options.role,
      },
    },
  );
  expect(response.ok()).toBeTruthy();
  return ((await response.json()) as { data: IncidentMembershipRecord }).data;
}

async function deleteIncidentMembership(
  authRequests: APIRequestContext,
  incidentId: string,
  userId: string,
  baseMembershipVersion: number,
) {
  const response = await authRequests.delete(
    `/api/v1/incidents/${incidentId}/memberships/${userId}`,
    {
      data: {
        base_membership_version: baseMembershipVersion,
      },
    },
  );
  expect(response.status()).toBe(204);
}

function waitForPublicAPIResponse(
  page: Page,
  options: {
    method: string;
    path: string;
    status?: number | number[];
  },
) {
  const expectedMethod = options.method.toUpperCase();
  const expectedStatuses =
    options.status === undefined
      ? null
      : new Set(
          Array.isArray(options.status) ? options.status : [options.status],
        );
  return page.waitForResponse((candidate) => {
    const request = candidate.request();
    if (request.method().toUpperCase() !== expectedMethod) {
      return false;
    }
    if (new URL(candidate.url()).pathname !== options.path) {
      return false;
    }
    return (
      expectedStatuses === null || expectedStatuses.has(candidate.status())
    );
  });
}

async function expectUnauthorizedCredentialAction(
  authRequests: APIRequestContext,
  path: string,
  data: Record<string, unknown>,
) {
  const response = await authRequests.post(path, { data });
  expect(response.status()).toBe(403);
  await expect(response.json()).resolves.toMatchObject({
    error: {
      code: "authorization_denied",
      details: {
        required_capability: "deployment_admin",
      },
    },
  });
}

async function clearBrowserSession(page: Page) {
  await page.context().clearCookies();
}

async function hasSessionCookie(page: Page) {
  const cookies = await page.context().cookies(apiBase);
  return cookies.some((cookie) => cookie.name === sessionCookieName);
}
