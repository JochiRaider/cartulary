import {
  accountTestId,
  appRouteTestId,
  authTestId,
  deploymentAdminTestId,
  deploymentUserRowTestId,
  incidentLandingTestId,
  publicErrorCodeTestId,
  publicErrorSummaryTestIds,
} from "@cartulary/ui-contracts";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AccountSecurityController } from "./accountSecurityModel";
import { DeploymentUsersController } from "./deploymentUsersModel";

vi.mock("../workbook/WorkbookShell", () => ({
  WorkbookShell: vi.fn(),
  buildCreatePayload: vi.fn(),
  createDraftRow: vi.fn(),
  TimelineWorkbook: vi.fn(),
}));

import {
  credentialStateResource,
  installLandingShellFetch,
  sessionResource,
} from "../testing/appShellTestSupport";
import { AccountSecurityPanel } from "./AccountSecurityPanel";
import { AppRoot } from "./AppRoot";
import type { UserResource } from "./api/publicHttpTypes";
import { DeploymentUsersPanel } from "./DeploymentUsersPanel";

describe("ordinary shell support", () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    window.history.replaceState({}, "", "/");
  });

  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("shows the anonymous login surface when the browser has no session", async () => {
    fetchMock.mockImplementation((input) => {
      if (String(input) === "/api/v1/auth/session") {
        return Promise.resolve(
          jsonResponse(
            {
              error: {
                code: "session_required",
                status: 401,
                details: {
                  reason_code: "no_session",
                },
                message: "Authentication required.",
                request_id: "request-test",
                retryable: false,
              },
            },
            401,
          ),
        );
      }
      if (String(input) === "/api/v1/auth/providers") {
        return Promise.resolve(
          jsonResponse({
            meta: { request_id: "req-auth" },
            data: { providers: [] },
          }),
        );
      }
      throw new Error(`unexpected fetch: ${String(input)}`);
    });

    render(<AppRoot />);

    expect(
      await screen.findByTestId(authTestId("login-username")),
    ).toBeTruthy();
    expect(
      screen.getByTestId(authTestId("shell-message")).textContent,
    ).toContain("Use your deployment account.");
    expect(
      screen
        .getByTestId(authTestId("shell"))
        .getAttribute("data-bootstrap-state"),
    ).toBe("anonymous");
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });
  });

  it("Verify bootstrap route selectors and error-state selectors use stable test-id builders.", async () => {
    installLandingShellFetch(fetchMock, {
      credentialState: credentialStateResource(),
      incidents: [],
      session: sessionResource({
        display_name: "Authentication Support Operator",
      }),
    });

    render(<AppRoot />);

    expect(await screen.findByTestId(appRouteTestId("app-shell"))).toBeTruthy();
    expect(screen.getByTestId(incidentLandingTestId("shell"))).toBeTruthy();
    expect(screen.getByTestId(incidentLandingTestId("status"))).toBeTruthy();
    await openAccountSecurity();
    expect(screen.getByTestId(accountTestId("logout")).textContent).not.toBe(
      "",
    );
    expect(screen.queryByText("Incident memberships")).toBe(null);
    expect(screen.queryByTestId(deploymentAdminTestId("access-note"))).toBe(
      null,
    );
    expect(screen.getByTestId(publicErrorCodeTestId("landing"))).toBeTruthy();
    expect(
      screen.getByTestId(publicErrorSummaryTestIds("landing").container),
    ).toBeTruthy();
    expect(
      screen.getByTestId(publicErrorSummaryTestIds("account").message),
    ).toBeTruthy();

    cleanup();
    fetchMock.mockReset();
    installAnonymousSessionRequiredFetch(fetchMock);
    window.history.replaceState({}, "", "/");
    render(<AppRoot />);

    expect(
      await screen.findByTestId(authTestId("login-username")),
    ).toBeTruthy();
    expect(screen.getByTestId(authTestId("shell-message"))).toBeTruthy();
    expect(screen.getByTestId(authTestId("feedback"))).toBeTruthy();
  });

  it("loads, filters, selects, and pages deployment users", async () => {
    const usersPageOne = [
      userResource({
        user_id: "00000000-0000-4000-8000-000000000101",
        email: "alpha@example.test",
        display_name: "Alpha Admin",
        is_deployment_admin: true,
      }),
      userResource({
        user_id: "00000000-0000-4000-8000-000000000102",
        email: "bravo@example.test",
        display_name: "Bravo Analyst",
      }),
    ];
    const bravoUser = usersPageOne[1] ?? userResource({});
    const usersPageTwo = [
      userResource({
        user_id: "00000000-0000-4000-8000-000000000103",
        email: "charlie@example.test",
        display_name: "Charlie Reviewer",
      }),
    ];
    const filteredUsersURL =
      "/api/v1/users?is_active=false&is_deployment_admin=true&limit=100";
    fetchMock.mockImplementation((input, init) => {
      const url = String(input);
      const method = (init?.method ?? "GET").toUpperCase();
      if (url === "/api/v1/users?limit=100" && method === "GET") {
        return Promise.resolve(
          userListResponse(usersPageOne, "cursor-2", true),
        );
      }
      if (url === "/api/v1/users?limit=100&search=bravo" && method === "GET") {
        return Promise.resolve(userListResponse([bravoUser], null, false));
      }
      if (url === filteredUsersURL && method === "GET") {
        return Promise.resolve(userListResponse(usersPageTwo, null, false));
      }
      if (
        url === "/api/v1/users/00000000-0000-4000-8000-000000000102" &&
        method === "GET"
      ) {
        return Promise.resolve(
          jsonResponse({
            data: bravoUser,
            meta: { request_id: "request-test" },
          }),
        );
      }
      if (
        url === "/api/v1/users?cursor_token=cursor-2&limit=100" &&
        method === "GET"
      ) {
        return Promise.resolve(userListResponse(usersPageTwo, null, false));
      }
      throw new Error(`unexpected fetch: ${method} ${url}`);
    });

    render(
      <DeploymentUsersPanel
        controller={deploymentController(
          sessionResource({ is_deployment_admin: true }),
        )}
      />,
    );

    // A listed user states its standing in words; its version is data.
    const listedUser = await screen.findByTestId(
      deploymentUserRowTestId("00000000-0000-4000-8000-000000000101"),
    );
    expect(listedUser.getAttribute("data-user-version")).toBe("1");
    expect(listedUser.textContent).toContain(
      "Active · Deployment administrator",
    );
    expect(
      screen.getByTestId(deploymentAdminTestId("status")).textContent?.trim(),
    ).toBe("");
    const userFilter = screen.getByTestId(deploymentAdminTestId("user-filter"));
    // The two list filters join the query, and "All" takes each out again.
    const activeFilter = screen.getByTestId(
      deploymentAdminTestId("user-is-active-filter"),
    );
    const adminFilter = screen.getByTestId(
      deploymentAdminTestId("user-is-deployment-admin-filter"),
    );
    fireEvent.change(activeFilter, { target: { value: "false" } });
    fireEvent.change(adminFilter, { target: { value: "true" } });
    fireEvent.keyDown(userFilter, { key: "Enter" });
    expect(
      await screen.findByTestId(
        deploymentUserRowTestId("00000000-0000-4000-8000-000000000103"),
      ),
    ).toBeTruthy();
    expect(
      screen.queryByTestId(
        deploymentUserRowTestId("00000000-0000-4000-8000-000000000101"),
      ),
    ).toBeNull();
    fireEvent.change(activeFilter, { target: { value: "all" } });
    fireEvent.change(adminFilter, { target: { value: "all" } });
    fireEvent.keyDown(userFilter, { key: "Enter" });
    expect(
      await screen.findByTestId(
        deploymentUserRowTestId("00000000-0000-4000-8000-000000000101"),
      ),
    ).toBeTruthy();
    fireEvent.change(userFilter, {
      target: { value: "bravo" },
    });
    fireEvent.keyDown(userFilter, { key: "Enter" });
    await waitFor(() => {
      expect(
        screen.queryByTestId(
          deploymentUserRowTestId("00000000-0000-4000-8000-000000000101"),
        ),
      ).toBeNull();
    });
    const bravoRow = await screen.findByTestId(
      deploymentUserRowTestId("00000000-0000-4000-8000-000000000102"),
    );
    expect(bravoRow.textContent).toContain("Bravo Analyst");
    fireEvent.click(bravoRow);
    await waitFor(() => {
      expect(
        screen.getByTestId(deploymentAdminTestId("target-user-id")).textContent,
      ).toBe("00000000-0000-4000-8000-000000000102");
    });

    fireEvent.change(userFilter, {
      target: { value: "" },
    });
    fireEvent.keyDown(userFilter, { key: "Enter" });
    await screen.findByTestId(
      deploymentUserRowTestId("00000000-0000-4000-8000-000000000101"),
    );
    fireEvent.click(
      screen.getByTestId(deploymentAdminTestId("load-more-users")),
    );
    expect(
      await screen.findByTestId(
        deploymentUserRowTestId("00000000-0000-4000-8000-000000000103"),
      ),
    ).toBeTruthy();
    // Five reads of the flow above, and one for each of the two filter changes.
    expect(fetchMock).toHaveBeenCalledTimes(7);
    expect(
      fetchMock.mock.calls.filter(
        ([input]) => String(input) === filteredUsersURL,
      ),
    ).toHaveLength(1);
  });

  it("keeps account and deployment-admin panels reachable through stable selectors", async () => {
    const session = sessionResource({ is_deployment_admin: true });
    fetchMock.mockImplementation((input) =>
      String(input).endsWith("/credential-state")
        ? Promise.resolve(
            jsonResponse({
              meta: { request_id: "req-selectors" },
              data: credentialStateResource(),
            }),
          )
        : new Promise<Response>(() => {}),
    );

    render(
      <>
        <AccountSecurityPanel
          controller={
            new AccountSecurityController(() => ({
              admitLogout: () => () => {},
              actor: sessionResource().user_id,
              current: () => true,
              event: () => undefined,
            }))
          }
        />
        <DeploymentUsersPanel controller={deploymentController(session)} />
      </>,
    );
    // The credential forms follow the account's state, so they wait for it.
    await screen.findByTestId(accountTestId("password-change"));

    for (const testId of [
      accountTestId("refresh-state"),
      accountTestId("logout"),
      accountTestId("password-current"),
      accountTestId("password-next"),
      accountTestId("password-change"),
      accountTestId("totp-begin"),
      accountTestId("status"),
      deploymentAdminTestId("create-user"),
      deploymentAdminTestId("user-filter"),
      deploymentAdminTestId("user-list"),
      deploymentAdminTestId("status"),
    ]) {
      expect(screen.getByTestId(testId)).toBeTruthy();
    }
    expect(screen.queryByTestId(deploymentAdminTestId("patch-email"))).toBe(
      null,
    );
    expect(screen.queryByTestId(deploymentAdminTestId("reason"))).toBe(null);

    fireEvent.click(screen.getByTestId(deploymentAdminTestId("create-user")));
    for (const testId of [
      deploymentAdminTestId("create-email"),
      deploymentAdminTestId("create-display-name"),
      deploymentAdminTestId("create-user"),
    ]) {
      expect(screen.getByTestId(testId)).toBeTruthy();
    }
  });

  it("renders claimed enterprise binding controls only inside the selected-user inspector and calls binding routes", async () => {
    const loadedUser = userResource({
      user_id: "00000000-0000-4000-8000-000000000104",
      email: "enterprise@example.test",
      display_name: "Enterprise User",
      user_version: 5,
      auth_bindings: [
        {
          provider_type: "local",
          provider_key: "local",
          username: "enterprise@example.test",
          created_at: "2026-06-18T12:00:00Z",
        },
        {
          auth_binding_id: "00000000-0000-4000-8000-000000000201",
          provider_type: "oidc",
          provider_key: "corp-oidc",
          provider_subject: "subject-1",
          created_at: "2026-06-18T13:00:00Z",
          last_auth_at: null,
        },
      ],
    });
    fetchMock.mockImplementation((input, init) => {
      const url = String(input);
      const method = (init?.method ?? "GET").toUpperCase();
      if (url === "/api/v1/users?limit=100" && method === "GET") {
        return Promise.resolve(userListResponse([loadedUser], null, false));
      }
      if (url === "/api/v1/auth/providers" && method === "GET") {
        return Promise.resolve(
          jsonResponse({
            meta: { request_id: "req-auth" },
            data: {
              providers: [
                {
                  provider_key: "corp-oidc",
                  provider_type: "oidc",
                  display_name: "Corporate OIDC",
                },
              ],
            },
          }),
        );
      }
      if (
        url === "/api/v1/users/00000000-0000-4000-8000-000000000104" &&
        method === "GET"
      ) {
        return Promise.resolve(
          jsonResponse({
            data: loadedUser,
            meta: { request_id: "request-test" },
          }),
        );
      }
      if (
        url ===
          "/api/v1/users/00000000-0000-4000-8000-000000000104/auth-bindings" &&
        method === "POST"
      ) {
        return Promise.resolve(
          jsonResponse(
            {
              meta: { request_id: "req-auth" },
              data: { ...loadedUser, user_version: 6 },
            },
            201,
          ),
        );
      }
      if (
        url ===
          "/api/v1/users/00000000-0000-4000-8000-000000000104/auth-bindings/00000000-0000-4000-8000-000000000201/rotate" &&
        method === "POST"
      ) {
        return Promise.resolve(
          jsonResponse({
            meta: { request_id: "req-auth" },
            data: { ...loadedUser, user_version: 7 },
          }),
        );
      }
      if (
        url ===
          "/api/v1/users/00000000-0000-4000-8000-000000000104/auth-bindings/00000000-0000-4000-8000-000000000201" &&
        method === "DELETE"
      ) {
        return Promise.resolve(
          jsonResponse({
            meta: { request_id: "req-auth" },
            data: {
              ...loadedUser,
              user_version: 8,
              auth_bindings: loadedUser.auth_bindings?.slice(0, 1),
            },
          }),
        );
      }
      throw new Error(`unexpected fetch: ${method} ${url}`);
    });

    render(
      <DeploymentUsersPanel
        enterpriseAuthClaimed
        controller={deploymentController(
          sessionResource({ is_deployment_admin: true }),
        )}
      />,
    );

    const row = await screen.findByTestId(
      deploymentUserRowTestId("00000000-0000-4000-8000-000000000104"),
    );
    fireEvent.click(row);
    await screen.findByText("Subject: subject-1");
    expect(screen.queryByText(/provider configuration/i)).toBeNull();
    expect(screen.queryByText(/client secret/i)).toBeNull();

    fireEvent.change(screen.getByLabelText("Provider key"), {
      target: { value: "corp-oidc" },
    });
    fireEvent.change(screen.getByLabelText("Provider subject"), {
      target: { value: "subject-2" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Create binding" }));
    await waitFor(() => {
      expect(
        screen.getByTestId(deploymentAdminTestId("status")).textContent,
      ).toBe("Created enterprise auth binding");
    });

    fireEvent.change(screen.getByLabelText("New provider subject"), {
      target: { value: "subject-rotated" },
    });
    const bindingReasonInput = screen.getAllByLabelText("Reason").at(-1);
    if (typeof bindingReasonInput === "undefined") {
      throw new Error("missing enterprise binding reason input");
    }
    fireEvent.change(bindingReasonInput, {
      target: { value: "identity correction" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Rotate subject" }));
    await waitFor(() => {
      expect(
        screen.getByTestId(deploymentAdminTestId("status")).textContent,
      ).toBe("Rotated enterprise auth binding");
    });

    fireEvent.click(screen.getByRole("button", { name: "Retire binding" }));
    await waitFor(() => {
      expect(
        screen.getByTestId(deploymentAdminTestId("status")).textContent,
      ).toBe("Retired enterprise auth binding");
    });

    expect(
      jsonRequestBody(
        fetchMock,
        "/api/v1/users/00000000-0000-4000-8000-000000000104/auth-bindings",
        "POST",
      ),
    ).toMatchObject({
      base_user_version: 5,
      provider_key: "corp-oidc",
      provider_subject: "subject-2",
      reason: "",
    });
    expect(
      jsonRequestBody(
        fetchMock,
        "/api/v1/users/00000000-0000-4000-8000-000000000104/auth-bindings/00000000-0000-4000-8000-000000000201/rotate",
        "POST",
      ),
    ).toMatchObject({
      base_user_version: 6,
      new_provider_subject: "subject-rotated",
      reason: "identity correction",
    });
    expect(
      jsonRequestBody(
        fetchMock,
        "/api/v1/users/00000000-0000-4000-8000-000000000104/auth-bindings/00000000-0000-4000-8000-000000000201",
        "DELETE",
      ),
    ).toMatchObject({
      base_user_version: 7,
      reason: "identity correction",
    });
  });
  it("honors the returned TOTP session revocation result", async () => {
    for (const sessionsRevoked of [false, true]) {
      const refresh = vi.fn();
      fetchMock.mockImplementation((input) =>
        Promise.resolve(
          jsonResponse({
            meta: { request_id: "req-totp" },
            data: String(input).endsWith("/credential-state")
              ? credentialStateResource()
              : String(input).endsWith("/begin")
                ? {
                    enrollment_id: "00000000-0000-4000-8000-000000000002",
                    expires_at: new Date(Date.now() + 300_000).toISOString(),
                    totp_setup: {
                      secret_base32:
                        "RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA",
                      otpauth_uri:
                        "otpauth://totp/Cartulary?secret=RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA",
                      algorithm: "SHA256",
                      digits: 6,
                      period_seconds: 30,
                    },
                  }
                : {
                    user_id: sessionResource().user_id,
                    totp: { enrolled_at: "2026-04-20T12:00:00Z" },
                    sessions_revoked: sessionsRevoked,
                  },
          }),
        ),
      );
      const rendered = render(
        <AccountSecurityPanel
          controller={
            new AccountSecurityController(() => ({
              admitLogout: () => () => {},
              actor: sessionResource().user_id,
              current: () => true,
              event: (event) => refresh(event),
            }))
          }
        />,
      );
      // No authenticator is enrolled, so setup asks for no proof.
      fireEvent.click(await screen.findByTestId(accountTestId("totp-begin")));
      await waitFor(() =>
        expect(
          screen.getByTestId(accountTestId("totp-setup-key")).textContent,
        ).toBe("RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA"),
      );
      fireEvent.change(
        screen.getByTestId(accountTestId("totp-complete-code")),
        { target: { value: "123456" } },
      );
      fireEvent.click(screen.getByTestId(accountTestId("totp-complete")));
      await waitFor(() =>
        expect(refresh).toHaveBeenCalledWith(
          sessionsRevoked
            ? {
                kind: "credentials_revoked",
                message: "TOTP enrollment completed. Sign in again.",
              }
            : { kind: "resource_refresh" },
        ),
      );
      expect(
        screen.queryByText(
          "RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA",
        ),
      ).toBeNull();
      rendered.unmount();
    }
  });
});

/** The credential forms follow the read state; a failed read shows none. */
async function openAccountSecurity(credentialForms = true) {
  fireEvent.click(
    await screen.findByLabelText("Account and application navigation"),
  );
  fireEvent.click(screen.getByRole("menuitem", { name: "Account settings" }));
  fireEvent.click(screen.getByRole("tab", { name: "Security" }));
  await screen.findByTestId(
    accountTestId(credentialForms ? "password-current" : "refresh-state"),
  );
}

function installAnonymousSessionRequiredFetch(
  fetchMock: ReturnType<typeof vi.fn>,
) {
  fetchMock.mockImplementation((input) => {
    if (String(input) === "/api/v1/auth/session") {
      return Promise.resolve(
        jsonResponse(
          {
            error: {
              code: "session_required",
              status: 401,
              details: {
                reason_code: "no_session",
              },
              message: "Authentication required.",
              request_id: "request-test",
              retryable: false,
            },
          },
          401,
        ),
      );
    }
    throw new Error(`unexpected fetch: ${String(input)}`);
  });
}

function jsonRequestBody(
  fetchMock: ReturnType<typeof vi.fn>,
  url: string,
  method: string,
) {
  const call = fetchMock.mock.calls.find(([input, init]) => {
    const requestMethod = (init?.method ?? "GET").toUpperCase();
    return String(input) === url && requestMethod === method;
  });
  if (typeof call === "undefined") {
    throw new Error(`missing request: ${method} ${url}`);
  }
  const body = call[1]?.body;
  if (typeof body !== "string") {
    throw new Error(`missing JSON body: ${method} ${url}`);
  }
  return JSON.parse(body) as Record<string, unknown>;
}

function userResource(overrides: Partial<UserResource>): UserResource {
  return {
    auth_bindings: [],
    created_at: "2026-07-25T12:00:00Z",
    user_id: "00000000-0000-4000-8000-000000000100",
    email: "default@example.test",
    display_name: "Default User",
    user_version: 1,
    is_active: true,
    mfa_required: true,
    is_deployment_admin: false,
    last_login_at: null,
    updated_at: "2026-07-25T12:00:00Z",
    updated_by_user_id: null,
    ...overrides,
  };
}

function userListResponse(
  users: UserResource[],
  nextCursor: string | null,
  hasMore: boolean,
) {
  return jsonResponse({
    data: {
      users,
    },
    meta: {
      paging: {
        limit: 100,
        has_more: hasMore,
        next_cursor: nextCursor,
      },
      request_id: "req-users",
    },
  });
}

function jsonResponse(payload: unknown, status = 200) {
  return new Response(JSON.stringify(payload), {
    status,
    headers: {
      "Content-Type": "application/json",
    },
  });
}

function deploymentController(
  session: ReturnType<typeof sessionResource>,
  refresh: () => Promise<void> | void = () => {},
) {
  return new DeploymentUsersController({
    identity: () => ({
      actor: session.user_id,
      lifetime: "test-lifetime",
      admin: session.is_deployment_admin,
    }),
    subscribe: () => () => {},
    refresh,
    revoked: () => {},
    lost: () => {},
  });
}
