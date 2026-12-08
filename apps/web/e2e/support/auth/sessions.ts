import type {
  PatchDeploymentUserRequest,
  ResetDeploymentUserPasswordRequest,
  ResetDeploymentUserTOTPRequest,
  RevokeAllDeploymentUserSessionsRequest,
  SafeUserResource,
  SessionResource,
} from "@cartulary/protocol-ts/http";
import { appRouteTestId, authTestId } from "@cartulary/ui-contracts";
import {
  type APIRequestContext,
  expect,
  type Page,
  request,
} from "@playwright/test";
import type { OwnedBrowserScope } from "../runtime/cleanup";
import { apiBase } from "../runtime/configuration";
import { uniqueTxn } from "../runtime/fixtureIdentity";
import { waitForAPIReady } from "../runtime/readiness";
import { settledAlternative } from "../runtime/settledAlternative";
import { publicHttpOperation } from "../transport/publicHttpOperationClient";
import {
  atJsonOrigin,
  type JsonRequestContextLike,
} from "../transport/publicJsonClient";
import {
  applyCookies,
  loginLocalAPIContext,
  requireCookie,
} from "./browserSession";
import { createDeploymentUser } from "./deploymentUsers";
import { withOwnedRequestContext } from "./requestLifetime";
import type { StorageState } from "./storageState";
import {
  authHeadersForStorageState,
  csrfCookieName,
  sessionCookieName,
  storageStateFromCookieValues,
} from "./storageState";
import {
  bootstrapEmail,
  bootstrapPassword,
  generateTotpCode,
  loadSuiteAdminTotpSecret,
} from "./suiteAdmin";
import {
  buildWorkerAdminBlueprints,
  loadWorkerAdminManifestIfPresent,
  type WorkerAdminBlueprint,
  type WorkerAdminEntry,
  type WorkerAdminManifest,
  workerAdminManifestSchemaID,
  writeWorkerAdminManifest,
} from "./workerAdmin";

export type FixtureActorCredentials = Pick<
  WorkerAdminEntry,
  "user_id" | "email" | "password"
>;

export type WorkerAdmin = WorkerAdminEntry & {
  storageState: StorageState;
};

type AuthenticatedRequestContext = {
  request: APIRequestContext;
  storageState: StorageState;
};

export async function readCurrentSession(page: Page): Promise<SessionResource> {
  const storageState = await page.context().storageState();
  const response = await publicHttpOperation({
    headers: authHeadersForStorageState(storageState),
    operationID: "getCurrentSession",
    request: atJsonOrigin(page.request, apiBase),
  });
  if (!response.ok) {
    throw new Error(`current session request failed with ${response.status}`);
  }
  return response.payload.data;
}

type ReconcileWorkerAdminManifestOptions = {
  trustExistingManifestPasswords?: boolean;
};

type WorkerAdminControlPlane = {
  canLogin: (email: string, password: string) => Promise<boolean>;
  createUser: (blueprint: WorkerAdminBlueprint) => Promise<SafeUserResource>;
  listUsers: () => Promise<SafeUserResource[]>;
  patchUser: (
    userId: string,
    body: PatchDeploymentUserRequest,
  ) => Promise<SafeUserResource>;
  resetUserPassword: (
    userId: string,
    baseUserVersion: number,
    nextPassword: string,
    reason: string,
  ) => Promise<SafeUserResource>;
  revokeAllSessions: (userId: string, reason: string) => Promise<void>;
};

export async function prepareWorkerAdminSuite(workerCount: number) {
  const controlPlane = await loginBootstrapControlPlaneContext();
  await withOwnedRequestContext(
    controlPlane.request,
    async () => {
      const existingManifest = loadWorkerAdminManifestIfPresent();
      const manifestWorkerCount =
        existingManifest !== null
          ? Math.max(
              workerCount,
              ...existingManifest.worker_admins.map(
                (entry) => entry.parallel_index + 1,
              ),
            )
          : workerCount;
      writeWorkerAdminManifest(
        await reconcileWorkerAdminManifest(
          controlPlaneClient(controlPlane.request),
          buildWorkerAdminBlueprints(manifestWorkerCount),
          existingManifest,
          {
            trustExistingManifestPasswords: existingManifest !== null,
          },
        ),
      );
    },
    async (context) => {
      await logoutAndVerify(
        context,
        controlPlane.storageState,
        "bootstrap control-plane provisioning",
      );
    },
  );
}

export async function loginBootstrapControlPlaneContext() {
  const secretBase32 = loadSuiteAdminTotpSecret();
  if (!secretBase32) {
    throw new Error("missing suite admin TOTP state; global setup did not run");
  }

  const storageState = await withOwnedRequestContext(
    await request.newContext({ baseURL: apiBase }),
    async (anonymousRequests) => {
      await waitForAPIReady(anonymousRequests);
      const loginResponse = await loginLocalAPIContext(anonymousRequests, {
        email: bootstrapEmail,
        password: bootstrapPassword,
        secondFactorCode: generateTotpCode(secretBase32),
      });
      if (!loginResponse.ok) {
        throw new Error(
          `bootstrap control-plane login failed with HTTP ${loginResponse.status}`,
        );
      }
      return storageStateFromCookieValues(
        requireCookie(loginResponse.response, sessionCookieName),
        requireCookie(loginResponse.response, csrfCookieName),
      );
    },
  );
  // The predecessor must settle before a new owned context can transfer.
  return {
    request: await request.newContext({
      baseURL: apiBase,
      extraHTTPHeaders: authHeadersForStorageState(storageState),
    }),
    storageState,
  } satisfies AuthenticatedRequestContext;
}

export async function loginFixtureActorContext<
  T extends FixtureActorCredentials,
>(entry: T, scope?: OwnedBrowserScope) {
  const login = async () => {
    const anonymousRequests = scope
      ? await scope.ownRequestContext(() =>
          request.newContext({ baseURL: apiBase }),
        )
      : await request.newContext({ baseURL: apiBase });
    const authenticate = async (anonymousRequests: APIRequestContext) => {
      await waitForAPIReady(anonymousRequests);
      const loginResponse = await loginLocalAPIContext(anonymousRequests, {
        email: entry.email,
        password: entry.password,
      });
      if (!loginResponse.ok) {
        throw new Error(
          `fixture actor login failed with HTTP ${loginResponse.status}`,
        );
      }
      const storageState = storageStateFromCookieValues(
        requireCookie(loginResponse.response, sessionCookieName),
        requireCookie(loginResponse.response, csrfCookieName),
      );
      return {
        ...entry,
        storageState,
      } satisfies T & { storageState: StorageState };
    };
    return scope
      ? authenticate(anonymousRequests)
      : withOwnedRequestContext(anonymousRequests, authenticate);
  };
  return scope
    ? scope.acquireSession(
        {
          userId: entry.user_id,
          email: entry.email,
          createdBy: "fixture actor login",
          purpose: "actor authentication",
        },
        login,
      )
    : login();
}

export async function loginTrackedUserViaPage(
  page: Page,
  options: {
    email: string;
    password: string;
    secondFactorCode?: string | null;
    recovery?: boolean;
  },
) {
  const authShell = page.getByTestId(authTestId("shell"));
  if (options.recovery) await expect(authShell).toBeVisible();
  if (options.recovery || (await presentsSignIn(page))) {
    const previousSessionCookie = (await page.context().cookies()).find(
      (cookie) => cookie.name === sessionCookieName,
    )?.value;
    const username = page.getByTestId(authTestId("login-username"));
    const password = page.getByTestId(authTestId("login-password"));
    const submit = page.getByTestId(authTestId("login-submit"));
    await username.fill(options.email);
    await password.fill(options.password);
    const secondFactorCode = options.secondFactorCode?.trim() ?? "";
    if (secondFactorCode !== "") {
      // In-page sign-in starts at the credentials step; the sign-in surface
      // asks for the authenticator code once it accepts them.
      const totpCode = page.getByTestId(authTestId("login-totp-code"));
      await submit.click();
      await expect(totpCode).toBeVisible();
      await totpCode.fill(secondFactorCode);
    }
    const successfulLoginResponse = page.waitForResponse((response) => {
      if (response.request().method() !== "POST" || !response.ok()) {
        return false;
      }
      return new URL(response.url()).pathname === "/api/v1/auth/login";
    });
    await submit.click();
    await successfulLoginResponse;
    await expect
      .poll(async () => {
        const cookies = await page.context().cookies();
        const sessionCookie = cookies.find(
          (cookie) => cookie.name === sessionCookieName,
        );
        const csrfCookie = cookies.find(
          (cookie) => cookie.name === csrfCookieName,
        );
        return (
          sessionCookie !== undefined &&
          sessionCookie.value !== previousSessionCookie &&
          csrfCookie !== undefined
        );
      })
      .toBe(true);
    const authenticatedCookies = await page.context().cookies();
    const sessionCookie = authenticatedCookies.find(
      (cookie) => cookie.name === sessionCookieName,
    );
    const csrfCookie = authenticatedCookies.find(
      (cookie) => cookie.name === csrfCookieName,
    );
    if (sessionCookie === undefined || csrfCookie === undefined) {
      throw new Error("in-page login did not commit authenticated cookies");
    }
    // The in-page authentication transport owns cookie publication.
    // Rewriting cookies here could hide an incomplete application recovery.
    await authShell.waitFor({ state: "hidden" });
    return;
  }

  await page.context().clearCookies();
  const loginResponse = await loginLocalAPIContext(
    atJsonOrigin(page.request, apiBase),
    options,
  );
  if (!loginResponse.ok) {
    throw new Error(
      `tracked user login failed with HTTP ${loginResponse.status}`,
    );
  }
  await applyCookies(
    page,
    requireCookie(loginResponse.response, sessionCookieName),
    requireCookie(loginResponse.response, csrfCookieName),
  );
}

/**
 * Whether a tracked login continues through the page's own sign-in surface.
 * A page that has not loaded the application has none, so the session is
 * applied as cookies. A loaded application finishes its session check and
 * settles on the sign-in surface or on the authenticated shell: callers reach
 * this step from both.
 */
async function presentsSignIn(page: Page) {
  if (page.url() === "about:blank") return false;
  const signIn = page
    .getByTestId(authTestId("shell"))
    .and(page.locator(':not([data-bootstrap-state="loading"])'));
  const authenticated = page.getByTestId(appRouteTestId("app-shell"));
  return (
    (await settledAlternative(signIn, authenticated, "shared_step_entry")) ===
    "primary"
  );
}

export async function revokeAllSessions(
  controlPlane: JsonRequestContextLike,
  userId: string,
  reason: string,
) {
  const body: RevokeAllDeploymentUserSessionsRequest = {
    client_txn_id: uniqueTxn("playwright-revoke-all"),
    reason,
  };
  const response = await publicHttpOperation({
    body,
    operationID: "revokeAllDeploymentUserSessions",
    pathParameters: { user_id: userId },
    request: controlPlane,
  });
  if (!response.ok) {
    throw new Error(`revoke-all failed with HTTP ${response.status}`);
  }
}

async function resetUserPassword(
  authRequests: JsonRequestContextLike,
  userId: string,
  baseUserVersion: number,
  newPassword: string,
  reason: string,
) {
  const body: ResetDeploymentUserPasswordRequest = {
    base_user_version: baseUserVersion,
    client_txn_id: uniqueTxn("playwright-admin-password-reset"),
    new_password: newPassword,
    reason,
  };
  const response = await publicHttpOperation({
    body,
    operationID: "resetDeploymentUserPassword",
    pathParameters: { user_id: userId },
    request: authRequests,
  });
  if (!response.ok) {
    throw new Error(`reset user password failed with HTTP ${response.status}`);
  }
  return response.payload.data;
}

export async function listUsers(
  authRequests: JsonRequestContextLike,
  search?: string,
) {
  const users: SafeUserResource[] = [];
  const seenCursors = new Set<string>();
  let query: { limit?: number; search?: string; cursor_token?: string } = {
    limit: 100,
    ...(search === undefined ? {} : { search }),
  };
  for (;;) {
    const response = await publicHttpOperation({
      operationID: "listDeploymentUsers",
      request: authRequests,
      query,
    });
    if (!response.ok) {
      throw new Error(`list users failed with HTTP ${response.status}`);
    }
    const paging = response.payload.meta.paging;
    if (!paging) throw new Error("list users response is missing paging");
    users.push(...response.payload.data.users);
    if (!paging.has_more) {
      if (paging.next_cursor !== null)
        throw new Error("list users terminal page has a cursor");
      return users;
    }
    const cursor = paging.next_cursor;
    if (!cursor || seenCursors.has(cursor))
      throw new Error("list users continuation did not advance");
    seenCursors.add(cursor);
    query = { cursor_token: cursor };
  }
}

export async function findProvisionedUser(
  request: JsonRequestContextLike,
  email: string,
): Promise<string> {
  const matches = (await listUsers(request, email)).filter(
    (user) => user.email === email,
  );
  if (matches.length !== 1 || !matches[0])
    throw new Error("Provisioned actor identity is ambiguous");
  return matches[0].user_id;
}

export async function loadUser(
  authRequests: JsonRequestContextLike,
  userId: string,
) {
  const response = await publicHttpOperation({
    operationID: "getDeploymentUser",
    pathParameters: { user_id: userId },
    request: authRequests,
  });
  if (!response.ok) {
    throw new Error(`load user failed with HTTP ${response.status}`);
  }
  return response.payload.data;
}

export async function patchUser(
  authRequests: JsonRequestContextLike,
  userId: string,
  body: PatchDeploymentUserRequest,
) {
  const response = await publicHttpOperation({
    body,
    operationID: "patchDeploymentUser",
    pathParameters: { user_id: userId },
    request: authRequests,
  });
  if (!response.ok) {
    throw new Error(`patch user failed with HTTP ${response.status}`);
  }
  return response.payload.data;
}

export async function resetUserTotp(
  authRequests: JsonRequestContextLike,
  userId: string,
  baseUserVersion: number,
  reason: string,
) {
  const body: ResetDeploymentUserTOTPRequest = {
    base_user_version: baseUserVersion,
    client_txn_id: uniqueTxn("playwright-admin-totp-reset"),
    reason,
  };
  const response = await publicHttpOperation({
    body,
    operationID: "resetDeploymentUserTOTP",
    pathParameters: { user_id: userId },
    request: authRequests,
  });
  if (!response.ok) {
    throw new Error(`reset user TOTP failed with HTTP ${response.status}`);
  }
  return response.payload.data;
}

export async function verifySessionUnauthorized(
  storageState: StorageState,
  label: string,
  transport?: APIRequestContext,
) {
  const verify = async (authRequests: APIRequestContext) => {
    const sessionResponse = await authRequests.get(
      `${apiBase}/api/v1/auth/session`,
      {
        headers: authHeadersForStorageState(storageState),
      },
    );
    if (sessionResponse.status() !== 401) {
      throw new Error(
        `expected 401 after revocation for ${label}, got ${sessionResponse.status()}`,
      );
    }
    const body = (await sessionResponse.json()) as {
      error?: { code?: string };
    };
    if (body.error?.code !== "session_required") {
      throw new Error(
        `expected session_required after revocation for ${label}, got a different error code`,
      );
    }
  };
  return transport
    ? verify(transport)
    : withOwnedRequestContext(
        await request.newContext({ baseURL: apiBase }),
        verify,
      );
}

export async function logoutAndVerify(
  authRequests: APIRequestContext,
  storageState: StorageState,
  label: string,
) {
  const response = await publicHttpOperation({
    operationID: "logoutCurrentSession",
    request: authRequests,
  });
  if (!response.ok) {
    throw new Error(`logout failed for ${label} with HTTP ${response.status}`);
  }
  await verifySessionUnauthorized(storageState, label);
}

export async function reconcileWorkerAdminManifest(
  controlPlane: WorkerAdminControlPlane,
  blueprints: WorkerAdminBlueprint[],
  existingManifest: WorkerAdminManifest | null,
  options: ReconcileWorkerAdminManifestOptions = {},
) {
  const existingByIndex = new Map(
    (existingManifest?.worker_admins ?? []).map((entry) => [
      entry.parallel_index,
      entry,
    ]),
  );
  const usersByEmail = new Map(
    (await controlPlane.listUsers()).map((user) => [user.email, user]),
  );
  const usersByID = new Map(
    [...usersByEmail.values()].map((user) => [user.user_id, user]),
  );
  const nextEntries: WorkerAdminEntry[] = [];

  for (const blueprint of blueprints) {
    const manifestEntry = existingByIndex.get(blueprint.parallelIndex) ?? null;
    const manifestUser =
      manifestEntry !== null
        ? (usersByID.get(manifestEntry.user_id) ?? null)
        : null;
    let user =
      usersByEmail.get(blueprint.email) ??
      (manifestUser?.email === blueprint.email ? manifestUser : null) ??
      null;
    let patched = false;

    if (user === null) {
      user = await controlPlane.createUser(blueprint);
    } else {
      const patchBody = patchBodyForWorkerAdmin(blueprint, user);
      if (patchBody !== null) {
        user = await controlPlane.patchUser(user.user_id, patchBody);
        patched = true;
      }
    }

    const canTrustExistingPassword =
      options.trustExistingManifestPasswords === true &&
      !patched &&
      manifestEntry !== null &&
      manifestEntry.user_id === user.user_id &&
      manifestEntry.email === blueprint.email &&
      manifestEntry.password === blueprint.password;

    if (
      !canTrustExistingPassword &&
      !(await controlPlane.canLogin(blueprint.email, blueprint.password))
    ) {
      user = await controlPlane.resetUserPassword(
        user.user_id,
        user.user_version,
        blueprint.password,
        `playwright worker admin password reconcile worker=${blueprint.parallelIndex}`,
      );
      if (!(await controlPlane.canLogin(blueprint.email, blueprint.password))) {
        throw new Error(
          `worker admin ${blueprint.parallelIndex} could not authenticate after password reconciliation`,
        );
      }
    }

    usersByEmail.set(user.email, user);
    usersByID.set(user.user_id, user);
    nextEntries.push({
      parallel_index: blueprint.parallelIndex,
      user_id: user.user_id,
      email: blueprint.email,
      password: blueprint.password,
    });
  }

  return {
    schema_id: workerAdminManifestSchemaID,
    worker_admins: nextEntries,
  } satisfies WorkerAdminManifest;
}

function patchBodyForWorkerAdmin(
  blueprint: WorkerAdminBlueprint,
  user: SafeUserResource,
): PatchDeploymentUserRequest | null {
  const patchBody: PatchDeploymentUserRequest = {
    base_user_version: user.user_version,
  };
  if (user.display_name !== blueprint.displayName) {
    patchBody.display_name = blueprint.displayName;
  }
  if (!user.is_active) {
    patchBody.is_active = true;
  }
  if (user.mfa_required) {
    patchBody.mfa_required = false;
  }
  if (!user.is_deployment_admin) {
    patchBody.is_deployment_admin = true;
  }
  return Object.keys(patchBody).length === 1 ? null : patchBody;
}

function controlPlaneClient(
  authRequests: APIRequestContext,
): WorkerAdminControlPlane {
  return {
    canLogin: async (email, password) =>
      withOwnedRequestContext(
        await request.newContext({ baseURL: apiBase }),
        async (anonymousRequests) => {
          await waitForAPIReady(anonymousRequests);
          const response = await loginLocalAPIContext(anonymousRequests, {
            email,
            password,
          });
          return response.ok;
        },
      ),
    createUser: async (blueprint) =>
      createDeploymentUser(authRequests, {
        email: blueprint.email,
        display_name: blueprint.displayName,
        initial_password: blueprint.password,
        is_deployment_admin: true,
        mfa_required: false,
      }),
    listUsers: async () => listUsers(authRequests),
    patchUser: async (userId, body) => patchUser(authRequests, userId, body),
    resetUserPassword: async (userId, baseUserVersion, nextPassword, reason) =>
      resetUserPassword(
        authRequests,
        userId,
        baseUserVersion,
        nextPassword,
        reason,
      ),
    revokeAllSessions: async (userId, reason) =>
      revokeAllSessions(authRequests, userId, reason),
  };
}
