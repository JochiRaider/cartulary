import {
  accountTestId,
  authTestId,
  deploymentAdminTestId,
  deploymentUserRowTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { StrictMode, useRef, useState } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { listTimestamp } from "../shared/listTimestamp";
import {
  credentialStateResource,
  sessionResource,
} from "../testing/appShellTestSupport";
import { deferred, jsonResponse } from "../testing/fetchMockTestSupport";
import { AccountSecurityPanel } from "./AccountSecurityPanel";
import { AuthGateway } from "./AuthGateway";
import {
  AccountSecurityController,
  authenticatorSetupFor,
} from "./accountSecurityModel";
import type { UserResource } from "./api/publicHttpTypes";
import { AuthenticationController } from "./authenticationModel";
import { DeploymentUserActionDialog } from "./DeploymentUserActionDialog";
import { DeploymentUsersPanel } from "./DeploymentUsersPanel";
import { DeploymentUsersController } from "./deploymentUsersModel";

const user = (name = "Alpha", version = 1): UserResource => ({
  user_id: "00000000-0000-4000-8000-000000000100",
  email: "alpha@example.test",
  display_name: name,
  user_version: version,
  is_active: true,
  is_deployment_admin: false,
  mfa_required: true,
  created_at: "2026-09-06T12:00:00Z",
  updated_at: "2026-09-06T12:00:00Z",
  updated_by_user_id: null,
  last_login_at: null,
  auth_bindings: [],
});
const response = (data: unknown) =>
  jsonResponse({ data, meta: { request_id: "account-boundary" } });
const page = (users: UserResource[], next: string | null = null) =>
  jsonResponse({
    data: { users },
    meta: {
      request_id: "account-boundary",
      paging: { limit: 100, next_cursor: next, has_more: next !== null },
    },
  });
let fetchMock: ReturnType<typeof vi.fn>;
beforeEach(() => {
  fetchMock = vi.fn();
  vi.stubGlobal("fetch", fetchMock);
  window.history.replaceState({}, "", "/");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});
const input = (id: string, value: string) =>
  fireEvent.change(screen.getByTestId(id), { target: { value } });
const writes = (path: string) =>
  fetchMock.mock.calls.filter(
    ([url, init]) => String(url) === path && init?.method === "POST",
  );

describe("account frontend boundaries", () => {
  it("announces an authentication error through one live source", async () => {
    fetchMock.mockResolvedValue(response({ providers: [] }));
    const controller = new AuthenticationController(
      () => ({
        admitTransport: () => () => {},
        canAuthenticate: () => true,
        current: () => true,
        authenticated: () => {},
        inspectSession: async () => ({ kind: "session_lost" }),
      }),
      { assign: () => {}, returnTo: () => "/" },
    );
    render(
      <AuthGateway
        controller={controller}
        bootstrapState="anonymous"
        message="Sign in"
        publicError={{ code: "invalid_credentials", status: 401 }}
      />,
    );
    await waitFor(() =>
      expect(controller.getSnapshot().providersStatus).toBe("ready"),
    );
    expect(
      screen
        .getAllByRole("alert")
        .filter(
          (node) => node.textContent === "Email or password is incorrect.",
        ),
    ).toHaveLength(1);
  });
  it("dismisses an account action dialog exactly once for explicit Close", () => {
    const close = vi.fn();
    render(
      <DeploymentUserActionDialog
        label="Test action"
        context="Tests"
        title="Act on the test"
        closeLabel="Close test action"
        onClose={close}
        onSubmit={() => {}}
      >
        {(dismiss) => (
          <button type="button" onClick={dismiss}>
            Cancel
          </button>
        )}
      </DeploymentUserActionDialog>,
    );
    // The dialog draws the shell's one panel header: its context line, its
    // title and one icon button named for what it closes.
    const dialog = screen.getByRole("dialog", { name: "Test action" });
    const header = dialog.querySelector("header");
    expect(header?.querySelector("h2")?.textContent).toBe("Act on the test");
    expect(header?.textContent).toContain("Tests");
    const headerClose = screen.getByRole("button", {
      name: "Close test action",
    });
    expect(header?.contains(headerClose)).toBe(true);
    expect(headerClose.textContent).toBe("");
    fireEvent.click(headerClose);
    expect(close).toHaveBeenCalledOnce();
  });
  it("restores dialog focus to the connected fallback when its trigger is removed", () => {
    function Harness() {
      const [open, setOpen] = useState(false);
      const [trigger, setTrigger] = useState(true);
      const fallback = useRef<HTMLButtonElement>(null);
      return (
        <>
          <button ref={fallback} type="button">
            Account navigation
          </button>
          {trigger ? (
            <button type="button" onClick={() => setOpen(true)}>
              Open action
            </button>
          ) : null}
          {open ? (
            <DeploymentUserActionDialog
              label="Test action"
              context="Tests"
              title="Act on the test"
              closeLabel="Close test action"
              fallbackFocusRef={fallback}
              onSubmit={() => {}}
              onClose={() => setOpen(false)}
            >
              {(dismiss) => (
                <>
                  <button type="button" onClick={dismiss}>
                    Close
                  </button>
                  <button type="button" onClick={() => setTrigger(false)}>
                    Remove trigger
                  </button>
                </>
              )}
            </DeploymentUserActionDialog>
          ) : null}
        </>
      );
    }
    render(<Harness />);
    const trigger = screen.getByRole("button", { name: "Open action" });
    trigger.focus();
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Remove trigger" }));
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Account navigation" }),
    );
  });
  it("keeps dialog dismissal and focus stable through lifecycle replay and changing controls", () => {
    const close = vi.fn();
    function Harness() {
      const [open, setOpen] = useState(false);
      const [extra, setExtra] = useState(false);
      return (
        <>
          <button type="button" onClick={() => setOpen(true)}>
            Open action
          </button>
          {open ? (
            <DeploymentUserActionDialog
              label="Test action"
              context="Tests"
              title="Act on the test"
              closeLabel="Close test action"
              onSubmit={() => {}}
              onClose={() => {
                close();
                setOpen(false);
              }}
            >
              {(dismiss) => (
                <>
                  <button type="button" onClick={dismiss}>
                    Close
                  </button>
                  <button type="button" onClick={() => setExtra(true)}>
                    Add control
                  </button>
                  {extra ? <input aria-label="New control" /> : null}
                </>
              )}
            </DeploymentUserActionDialog>
          ) : null}
        </>
      );
    }
    render(
      <StrictMode>
        <Harness />
      </StrictMode>,
    );
    const trigger = screen.getByRole("button", { name: "Open action" });
    trigger.focus();
    fireEvent.click(trigger);
    expect((screen.getByRole("dialog") as HTMLDialogElement).open).toBe(true);
    expect(close).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Add control" }));
    const input = screen.getByRole("textbox", { name: "New control" });
    input.focus();
    fireEvent.keyDown(input, { key: "Tab" });
    // Tab from the last control wraps to the first: the header's close.
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Close test action" }),
    );
    fireEvent.keyDown(document.activeElement as HTMLElement, { key: "Escape" });
    expect(close).toHaveBeenCalledOnce();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(trigger);
  });

  it("admits one same-turn login and accepts owner-valid deployment email", async () => {
    const pending = deferred<Response>();
    fetchMock.mockImplementation((url) =>
      String(url).endsWith("/providers")
        ? Promise.resolve(response({ providers: [] }))
        : pending.promise,
    );
    render(
      <AuthGateway
        bootstrapState="anonymous"
        message="Sign in"
        controller={
          new AuthenticationController(
            () => ({
              admitTransport: () => () => {},
              canAuthenticate: () => true,
              actor: sessionResource().user_id,
              current: () => true,
              authenticated: () => {},
              inspectSession: async () => ({ kind: "session_lost" }),
            }),
            { assign: () => {}, returnTo: () => "/" },
          )
        }
      />,
    );
    input(authTestId("login-username"), "operator@deployment");
    input(authTestId("login-password"), "Exact Password!");
    const form = screen
      .getByTestId(authTestId("login-username"))
      .closest("form");
    expect(form).not.toBeNull();
    act(() => {
      if (form) {
        fireEvent.submit(form);
        fireEvent.submit(form);
      }
    });
    await waitFor(() => expect(writes("/api/v1/auth/login")).toHaveLength(1));
  });

  it("suppresses duplicate login with ordinary email", async () => {
    const pending = deferred<Response>();
    fetchMock.mockImplementation((url) =>
      String(url).endsWith("/providers")
        ? Promise.resolve(response({ providers: [] }))
        : pending.promise,
    );
    render(
      <AuthGateway
        bootstrapState="anonymous"
        message="Sign in"
        controller={
          new AuthenticationController(
            () => ({
              admitTransport: () => () => {},
              canAuthenticate: () => true,
              actor: sessionResource().user_id,
              current: () => true,
              authenticated: () => {},
              inspectSession: async () => ({ kind: "session_lost" }),
            }),
            { assign: () => {}, returnTo: () => "/" },
          )
        }
      />,
    );
    input(authTestId("login-username"), "operator@example.test");
    input(authTestId("login-password"), "Exact Password!");
    const form = screen
      .getByTestId(authTestId("login-username"))
      .closest("form");
    expect(form).not.toBeNull();
    act(() => {
      if (form) {
        fireEvent.submit(form);
        fireEvent.submit(form);
      }
    });
    await waitFor(() => expect(writes("/api/v1/auth/login")).toHaveLength(1));
  });

  it("clears dispatched password inputs and excludes retired Security completion", async () => {
    const pending = deferred<Response>();
    const sessionEvent = vi.fn();
    fetchMock.mockImplementation((url) =>
      String(url).endsWith("/credential-state")
        ? Promise.resolve(response(credentialStateResource()))
        : pending.promise,
    );
    const view = render(
      <AccountSecurityPanel
        controller={
          new AccountSecurityController(() => ({
            admitLogout: () => () => {},
            actor: sessionResource().user_id,
            current: () => true,
            event: sessionEvent,
          }))
        }
      />,
    );
    await screen.findByTestId(accountTestId("password-change"));
    input(accountTestId("password-current"), "Current Password!");
    input(accountTestId("password-next"), "Replacement Password!");
    act(() => {
      fireEvent.click(screen.getByTestId(accountTestId("password-change")));
      fireEvent.click(screen.getByTestId(accountTestId("password-change")));
    });
    expect(writes("/api/v1/auth/password/change")).toHaveLength(1);
    expect(
      (screen.getByTestId(accountTestId("password-next")) as HTMLInputElement)
        .value,
    ).toBe("");
    view.unmount();
    await act(async () =>
      pending.resolve(
        response({
          user_id: sessionResource().user_id,
          password: { changed_at: "2026-09-06T12:00:00Z" },
          sessions_revoked: true,
        }),
      ),
    );
    expect(sessionEvent).not.toHaveBeenCalled();
  });

  it("excludes Security completion after its form retires", async () => {
    const pending = deferred<Response>();
    const sessionEvent = vi.fn();
    fetchMock.mockImplementation((url) =>
      String(url).endsWith("/credential-state")
        ? Promise.resolve(response(credentialStateResource()))
        : pending.promise,
    );
    const view = render(
      <AccountSecurityPanel
        controller={
          new AccountSecurityController(() => ({
            admitLogout: () => () => {},
            actor: sessionResource().user_id,
            current: () => true,
            event: sessionEvent,
          }))
        }
      />,
    );
    await screen.findByTestId(accountTestId("password-change"));
    input(accountTestId("password-current"), "Current Password!");
    input(accountTestId("password-next"), "Replacement Password!");
    act(() => {
      fireEvent.click(screen.getByTestId(accountTestId("password-change")));
    });
    expect(writes("/api/v1/auth/password/change")).toHaveLength(1);
    view.unmount();
    await act(async () =>
      pending.resolve(
        response({
          user_id: sessionResource().user_id,
          password: { changed_at: "2026-09-06T12:00:00Z" },
          sessions_revoked: true,
        }),
      ),
    );
    expect(sessionEvent).not.toHaveBeenCalled();
  });

  it("shows only the credential fields each authenticator state uses", async () => {
    const securityFields = () =>
      [...document.querySelectorAll("input")].map((element) =>
        element.getAttribute("data-testid"),
      );
    const bodyKeys = (path: string) =>
      writes(path).map(([, init]) =>
        Object.keys(JSON.parse(String(init?.body))).sort(),
      );
    const open = (totp: ReturnType<typeof credentialStateResource>["totp"]) => {
      fetchMock.mockReset();
      fetchMock.mockImplementation((url) =>
        String(url).endsWith("/credential-state")
          ? Promise.resolve(response(credentialStateResource({ totp })))
          : String(url).endsWith("/mfa/totp/begin")
            ? Promise.resolve(
                response({
                  enrollment_id: "00000000-0000-4000-8000-000000000001",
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
                }),
              )
            : new Promise<Response>(() => {}),
      );
      return render(
        <AccountSecurityPanel
          controller={
            new AccountSecurityController(() => ({
              admitLogout: () => () => {},
              actor: sessionResource().user_id,
              current: () => true,
              event: vi.fn(),
            }))
          }
        />,
      );
    };

    // Unread: the forms follow the state, so there is none to show yet.
    fetchMock.mockImplementation(() => new Promise<Response>(() => {}));
    const unread = render(
      <AccountSecurityPanel
        controller={
          new AccountSecurityController(() => ({
            admitLogout: () => () => {},
            actor: sessionResource().user_id,
            current: () => true,
            event: vi.fn(),
          }))
        }
      />,
    );
    await act(async () => {});
    expect(securityFields()).toEqual([]);
    expect(screen.queryByTestId(accountTestId("password-change"))).toBeNull();
    expect(screen.queryByTestId(accountTestId("totp-begin"))).toBeNull();
    unread.unmount();

    // No active factor: the server reads neither proof (Core 01 REQ-01-524,
    // REQ-01-525), so the tab asks for none.
    for (const totp of [
      {
        state: "not_enrolled" as const,
        enrolled_at: null,
        pending_expires_at: null,
      },
      {
        state: "pending" as const,
        enrolled_at: null,
        pending_expires_at: "2026-09-06T12:10:00Z",
      },
    ]) {
      const view = open(totp);
      await screen.findByTestId(accountTestId("password-change"));
      expect(securityFields()).toEqual([
        accountTestId("password-current"),
        accountTestId("password-next"),
      ]);
      expect(screen.getByRole("region", { name: "TOTP setup" })).toBeDefined();
      fireEvent.click(screen.getByTestId(accountTestId("totp-begin")));
      const code = await screen.findByLabelText("TOTP code");
      expect(code.getAttribute("data-testid")).toBe(
        accountTestId("totp-complete-code"),
      );
      expect(bodyKeys("/api/v1/auth/mfa/totp/begin")).toEqual([
        ["client_txn_id"],
      ]);
      input(accountTestId("password-current"), "Current Password!");
      input(accountTestId("password-next"), "Replacement Password!");
      fireEvent.click(screen.getByTestId(accountTestId("password-change")));
      expect(bodyKeys("/api/v1/auth/password/change")).toEqual([
        ["client_txn_id", "current_password", "new_password"],
      ]);
      view.unmount();
    }

    // An active factor: both forms carry its proofs.
    open({
      state: "active",
      enrolled_at: "2026-09-06T11:00:00Z",
      pending_expires_at: null,
    });
    await screen.findByTestId(accountTestId("password-change"));
    expect(securityFields()).toEqual([
      accountTestId("password-current"),
      accountTestId("password-next"),
      accountTestId("password-factor-code"),
      accountTestId("totp-current-password"),
      accountTestId("totp-current-factor"),
    ]);
    expect(
      screen.getByRole("region", { name: "TOTP replacement" }),
    ).toBeDefined();
    fireEvent.click(screen.getByTestId(accountTestId("totp-begin")));
    expect(writes("/api/v1/auth/mfa/totp/begin")).toHaveLength(0);
    input(accountTestId("totp-current-password"), "Current Password!");
    input(accountTestId("totp-current-factor"), "123456");
    fireEvent.click(screen.getByTestId(accountTestId("totp-begin")));
    await screen.findByLabelText("Replacement TOTP code");
    expect(bodyKeys("/api/v1/auth/mfa/totp/begin")).toEqual([
      ["client_txn_id", "current_password", "second_factor"],
    ]);
    input(accountTestId("password-current"), "Current Password!");
    input(accountTestId("password-next"), "Replacement Password!");
    fireEvent.click(screen.getByTestId(accountTestId("password-change")));
    expect(writes("/api/v1/auth/password/change")).toHaveLength(0);
    input(accountTestId("password-factor-code"), "654321");
    fireEvent.click(screen.getByTestId(accountTestId("password-change")));
    expect(bodyKeys("/api/v1/auth/password/change")).toEqual([
      ["client_txn_id", "current_password", "new_password", "second_factor"],
    ]);
  });

  it("rereads the authenticator state after its own enrollment and keeps focus in its section", async () => {
    const states = [
      { state: "not_enrolled", enrolled_at: null, pending_expires_at: null },
      {
        state: "pending",
        enrolled_at: null,
        pending_expires_at: "2026-09-06T12:10:00Z",
      },
      {
        state: "active",
        enrolled_at: "2026-09-06T12:00:00Z",
        pending_expires_at: null,
      },
    ] as const;
    let reads = 0;
    fetchMock.mockImplementation((url) =>
      Promise.resolve(
        response(
          String(url).endsWith("/credential-state")
            ? credentialStateResource({
                totp: states[Math.min(reads++, states.length - 1)] ?? states[2],
              })
            : String(url).endsWith("/mfa/totp/begin")
              ? {
                  enrollment_id: "00000000-0000-4000-8000-000000000001",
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
                  totp: { enrolled_at: "2026-09-06T12:00:00Z" },
                  sessions_revoked: false,
                },
        ),
      ),
    );
    render(
      <AccountSecurityPanel
        controller={
          new AccountSecurityController(() => ({
            admitLogout: () => () => {},
            actor: sessionResource().user_id,
            current: () => true,
            event: vi.fn(),
          }))
        }
      />,
    );
    fireEvent.click(await screen.findByTestId(accountTestId("totp-begin")));
    const code = await screen.findByTestId(accountTestId("totp-complete-code"));
    // Beginning made the account's state pending; the tab reads it again.
    await waitFor(() => expect(reads).toBe(2));
    expect(screen.getByRole("region", { name: "TOTP setup" })).toBeDefined();
    fireEvent.change(code, { target: { value: "123456" } });
    const complete = screen.getByTestId(accountTestId("totp-complete"));
    complete.focus();
    fireEvent.click(complete);
    // Completion made the factor active, so both forms now ask for its proofs.
    await screen.findByRole("region", { name: "TOTP replacement" });
    expect(reads).toBe(3);
    expect(
      screen.queryByTestId(accountTestId("totp-complete-code")),
    ).toBeNull();
    expect(
      screen.getByTestId(accountTestId("password-factor-code")),
    ).toBeDefined();
    expect(
      screen.getByTestId(accountTestId("totp-current-password")),
    ).toBeDefined();
    // The setup block left with focus on its command; the section's title takes it.
    expect(document.activeElement?.textContent).toBe("TOTP replacement");
  });

  it("reopens a setup this page began and says when a setup begun elsewhere ends", async () => {
    const until = new Date(Date.now() + 300_000).toISOString();
    // What the account's state resource reports; a begin makes it pending.
    let pendingUntil: string | null = null;
    const setupKey = "RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA";
    fetchMock.mockImplementation((url) => {
      if (String(url).endsWith("/credential-state"))
        return Promise.resolve(
          response(
            credentialStateResource({
              totp: {
                state: "active",
                enrolled_at: "2026-09-06T12:00:00Z",
                pending_expires_at: pendingUntil,
              },
            }),
          ),
        );
      if (!String(url).endsWith("/mfa/totp/begin"))
        return new Promise<Response>(() => {});
      pendingUntil = until;
      return Promise.resolve(
        response({
          enrollment_id: "00000000-0000-4000-8000-000000000001",
          expires_at: until,
          totp_setup: {
            secret_base32: setupKey,
            otpauth_uri: `otpauth://totp/Cartulary?secret=${setupKey}`,
            algorithm: "SHA256",
            digits: 6,
            period_seconds: 30,
          },
        }),
      );
    });
    const controllerFor = () =>
      new AccountSecurityController(() => ({
        admitLogout: () => () => {},
        actor: sessionResource().user_id,
        current: () => true,
        event: vi.fn(),
      }));
    const begun = () =>
      writes("/api/v1/auth/mfa/totp/begin").map(
        ([, init]) => JSON.parse(String(init?.body)) as Record<string, unknown>,
      );
    const elsewhere = `An authenticator setup was started and is not finished. Finish it where it was started, or begin a new one after ${listTimestamp(until)}.`;

    // This page begins a replacement, proving the active factor.
    const controller = controllerFor();
    const first = render(<AccountSecurityPanel controller={controller} />);
    await screen.findByTestId(accountTestId("totp-begin"));
    input(accountTestId("totp-current-password"), "Current Password!");
    input(accountTestId("totp-current-factor"), "123456");
    const begin = screen.getByTestId(accountTestId("totp-begin"));
    begin.focus();
    fireEvent.click(begin);
    const shown = await screen.findByTestId(accountTestId("totp-setup-key"));
    expect(shown.textContent).toBe(setupKey);
    // The command is not drawn above the key it produced, and the section's
    // title takes the focus that command held.
    expect(screen.queryByTestId(accountTestId("totp-begin"))).toBeNull();
    expect(document.activeElement?.textContent).toBe("TOTP replacement");
    // The dialog is closed before the code is entered.
    first.unmount();

    // The page still holds its request's key, so the same command reopens
    // the setup: the same request again, which carries no proofs because the
    // server reads none for it (Core 01 REQ-01-525).
    const second = render(<AccountSecurityPanel controller={controller} />);
    const reopen = await screen.findByTestId(accountTestId("totp-begin"));
    await waitFor(() =>
      expect(
        screen.queryByTestId(accountTestId("totp-current-password")),
      ).toBeNull(),
    );
    expect(screen.queryByText(elsewhere)).toBeNull();
    fireEvent.click(reopen);
    expect(
      (await screen.findByTestId(accountTestId("totp-setup-key"))).textContent,
    ).toBe(setupKey);
    expect(begun()).toHaveLength(2);
    expect(Object.keys(begun()[0] ?? {}).sort()).toEqual([
      "client_txn_id",
      "current_password",
      "second_factor",
    ]);
    expect(begun()[1]).toEqual({ client_txn_id: begun()[0]?.client_txn_id });
    second.unmount();

    // A page that began nothing holds no key: it says that a setup is
    // pending and until when, and offers no begin.
    const other = controllerFor();
    const third = render(<AccountSecurityPanel controller={other} />);
    await screen.findByText(elsewhere);
    expect(screen.queryByTestId(accountTestId("totp-begin"))).toBeNull();
    expect(other.getSnapshot().setup).toEqual({ kind: "elsewhere", until });
    other.begin();
    expect(begun()).toHaveLength(2);
    third.unmount();

    // Once that time has passed the command is offered again.
    const now = Date.parse(until);
    const state = other.getSnapshot().credentialState;
    expect(authenticatorSetupFor(null, state, now - 1)).toEqual({
      kind: "elsewhere",
      until,
    });
    expect(authenticatorSetupFor(null, state, now)).toEqual({ kind: "none" });
    // A key reopens only a setup that is still pending.
    expect(authenticatorSetupFor({ expiresAt: now }, state, now - 1)).toEqual({
      kind: "held",
    });
    expect(authenticatorSetupFor({ expiresAt: now }, state, now)).toEqual({
      kind: "none",
    });
    vi.useFakeTimers();
    try {
      const late = controllerFor();
      late.open();
      await vi.advanceTimersByTimeAsync(0);
      expect(late.getSnapshot().setup.kind).toBe("elsewhere");
      await vi.advanceTimersByTimeAsync(300_001);
      expect(late.getSnapshot().setup).toEqual({ kind: "none" });
      late.dispose();
    } finally {
      vi.useRealTimers();
    }
  });

  it("does not append a page from a replaced user query", async () => {
    const pending = deferred<Response>();
    fetchMock.mockImplementation((url) =>
      String(url).includes("cursor_token")
        ? pending.promise
        : Promise.resolve(
            String(url).includes("search=")
              ? page([])
              : page([user()], "page-two"),
          ),
    );
    render(
      <DeploymentUsersPanel
        controller={deploymentController(
          sessionResource({ is_deployment_admin: true }),
        )}
      />,
    );
    await screen.findByTestId(deploymentUserRowTestId(user().user_id));
    fireEvent.click(
      screen.getByTestId(deploymentAdminTestId("load-more-users")),
    );
    input(deploymentAdminTestId("user-filter"), "missing");
    fireEvent.keyDown(
      screen.getByTestId(deploymentAdminTestId("user-filter")),
      { key: "Enter" },
    );
    await waitFor(() =>
      expect(
        screen.queryByTestId(deploymentUserRowTestId(user().user_id)),
      ).toBeNull(),
    );
    await act(async () => pending.resolve(page([user()])));
    expect(
      screen.queryByTestId(deploymentUserRowTestId(user().user_id)),
    ).toBeNull();
  });

  it("sends a sparse user patch and preserves edits made while saving", async () => {
    const pending = deferred<Response>();
    fetchMock.mockImplementation((url, init) =>
      init?.method === "PATCH"
        ? pending.promise
        : Promise.resolve(
            String(url).includes("limit=") ? page([user()]) : response(user()),
          ),
    );
    render(
      <DeploymentUsersPanel
        controller={deploymentController(
          sessionResource({ is_deployment_admin: true }),
        )}
      />,
    );
    fireEvent.click(
      await screen.findByTestId(deploymentUserRowTestId(user().user_id)),
    );
    await screen.findByTestId(deploymentAdminTestId("patch-display-name"));
    input(deploymentAdminTestId("patch-display-name"), "Saved edit");
    fireEvent.click(screen.getByTestId(deploymentAdminTestId("patch-user")));
    const request = fetchMock.mock.calls.find(
      ([, init]) => init?.method === "PATCH",
    );
    expect(JSON.parse(String(request?.[1].body))).toEqual({
      base_user_version: 1,
      display_name: "Saved edit",
    });
    input(deploymentAdminTestId("patch-display-name"), "Newer edit");
    await act(async () => pending.resolve(response(user("Saved edit", 2))));
    expect(
      (
        screen.getByTestId(
          deploymentAdminTestId("patch-display-name"),
        ) as HTMLInputElement
      ).value,
    ).toBe("Newer edit");
  });

  it("retains newer user input across save completion", async () => {
    const pending = deferred<Response>();
    fetchMock.mockImplementation((url, init) =>
      init?.method === "PATCH"
        ? pending.promise
        : Promise.resolve(
            String(url).includes("limit=") ? page([user()]) : response(user()),
          ),
    );
    render(
      <DeploymentUsersPanel
        controller={deploymentController(
          sessionResource({ is_deployment_admin: true }),
        )}
      />,
    );
    fireEvent.click(
      await screen.findByTestId(deploymentUserRowTestId(user().user_id)),
    );
    await screen.findByTestId(deploymentAdminTestId("patch-display-name"));
    input(deploymentAdminTestId("patch-display-name"), "Saved edit");
    fireEvent.click(screen.getByTestId(deploymentAdminTestId("patch-user")));
    input(deploymentAdminTestId("patch-display-name"), "Newer edit");
    await act(async () => pending.resolve(response(user("Saved edit", 2))));
    expect(
      (
        screen.getByTestId(
          deploymentAdminTestId("patch-display-name"),
        ) as HTMLInputElement
      ).value,
    ).toBe("Newer edit");
  });

  it("clears a create password when its form closes", async () => {
    render(
      <DeploymentUsersPanel
        controller={deploymentController(
          sessionResource({ is_deployment_admin: true }),
        )}
      />,
    );
    fireEvent.click(screen.getByTestId(deploymentAdminTestId("create-user")));
    input(deploymentAdminTestId("create-password"), "Private Password!");
    fireEvent.click(screen.getByRole("button", { name: "Close create user" }));
    fireEvent.click(screen.getByTestId(deploymentAdminTestId("create-user")));
    expect(
      (
        screen.getByTestId(
          deploymentAdminTestId("create-password"),
        ) as HTMLInputElement
      ).value,
    ).toBe("");
  });

  it("keeps confirmed user mutation separate from a failed session refresh", async () => {
    fetchMock.mockImplementation((url, init) =>
      Promise.resolve(
        init?.method === "PATCH"
          ? response(user("Saved edit", 2))
          : String(url).includes("limit=")
            ? page([user()])
            : response(user()),
      ),
    );
    render(
      <DeploymentUsersPanel
        controller={deploymentController(
          sessionResource({ is_deployment_admin: true }),
          async () => {
            throw new Error("read unavailable");
          },
        )}
      />,
    );
    fireEvent.click(
      await screen.findByTestId(deploymentUserRowTestId(user().user_id)),
    );
    await screen.findByTestId(deploymentAdminTestId("patch-display-name"));
    input(deploymentAdminTestId("patch-display-name"), "Saved edit");
    fireEvent.click(screen.getByTestId(deploymentAdminTestId("patch-user")));
    await screen.findByRole("button", { name: "Retry session refresh" });
    expect(
      screen.getByTestId(deploymentAdminTestId("status")).textContent,
    ).toContain("User saved");
    expect(
      fetchMock.mock.calls.filter(([, init]) => init?.method === "PATCH"),
    ).toHaveLength(1);
  });
});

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
