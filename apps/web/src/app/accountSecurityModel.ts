import {
  type APIError,
  clientTxnID,
  type HTTPOperationID,
  type HTTPOperationResult,
} from "../services/browserApi";
import { isUnappliedRefusal, notAppliedText } from "../shared/publicError";
import { validateProvisioningPassword } from "./accountInputValidation";
import {
  accountOperationError,
  observeAccountOperation,
} from "./accountOperation";
import {
  beginTotpEnrollment,
  changePassword,
  completeTotpEnrollment,
  loadCredentialState,
  logoutCurrentSession,
} from "./api/authAccountClient";
import type { CredentialState } from "./api/publicHttpTypes";

type AccountSessionEvent =
  | { readonly kind: "resource_refresh" }
  | {
      readonly kind:
        | "logout_confirmed"
        | "credentials_revoked"
        | "session_lost";
      readonly message: string;
    };
type SecurityEffects = {
  admitLogout: () => (() => void) | null;
  actor: string;
  current: () => boolean;
  event: (
    event: AccountSessionEvent,
    signal: AbortSignal,
    current: () => boolean,
  ) => Promise<void> | void;
};

/**
 * What the credential forms ask for in one authenticator state. The auth owner
 * reads proofs of the active factor only when one exists (Core 01 REQ-01-524
 * and REQ-01-525), so no form asks for a proof the server would not read.
 */
type CredentialForms = {
  /** Password change and enrollment begin carry the active factor's proofs. */
  readonly provesActiveFactor: boolean;
  readonly authenticatorTitle: string;
  readonly completeCodeLabel: string;
};
const setupForms: CredentialForms = {
  provesActiveFactor: false,
  authenticatorTitle: "TOTP setup",
  completeCodeLabel: "TOTP code",
};
const credentialFormsByState: Record<
  CredentialState["totp"]["state"],
  CredentialForms
> = {
  not_enrolled: setupForms,
  pending: setupForms,
  active: {
    provesActiveFactor: true,
    authenticatorTitle: "TOTP replacement",
    completeCodeLabel: "Replacement TOTP code",
  },
};
/** The forms follow the state, so there is none until it has been read. */
export const credentialFormsFor = (state: CredentialState | null) =>
  state === null ? null : credentialFormsByState[state.totp.state];

/**
 * What the tab can do about an authenticator setup that is not finished. A
 * setup this page began can be reopened: the page holds the key of its begin
 * request, and a repeat of that request returns the same setup (Core 01
 * REQ-01-525). A setup begun elsewhere can only be finished there, or begun
 * anew once it has expired.
 */
export type AuthenticatorSetup =
  | { readonly kind: "none" | "held" }
  | { readonly kind: "elsewhere"; readonly until: string };
/**
 * The key of this page's begin request. `expiresAt` is the end of the setup
 * the server confirmed for it, and null while that answer is unknown;
 * `confirmedRead` numbers the last credential read begun before the
 * confirmation, so only a later read can say the setup is over.
 */
type BeginKey = {
  readonly id: string;
  readonly expiresAt: number | null;
  readonly confirmedRead: number | null;
};
const pendingUntil = (state: CredentialState | null, now: number) => {
  const until = state?.totp.pending_expires_at ?? null;
  return until !== null && Date.parse(until) > now ? until : null;
};
export function authenticatorSetupFor(
  key: { readonly expiresAt: number | null } | null,
  state: CredentialState | null,
  now: number,
): AuthenticatorSetup {
  const until = pendingUntil(state, now);
  if (
    key !== null &&
    (until !== null || (key.expiresAt !== null && key.expiresAt > now))
  )
    return { kind: "held" };
  return until === null ? { kind: "none" } : { kind: "elsewhere", until };
}

type Action = "password" | "begin" | "complete" | "logout";
type Operation =
  | { kind: "idle" }
  | { kind: "pending" | "uncertain" | "rejected"; action: Action }
  | {
      kind: "confirmed";
      action: Action;
      propagation: "ready" | "pending" | "failed";
    };
const emptySecrets = {
  passwordCurrent: "",
  passwordNext: "",
  passwordFactorCode: "",
  totpCurrentPassword: "",
  totpCurrentFactorCode: "",
  totpCompleteCode: "",
};
type SecretField = keyof typeof emptySecrets;
type SecurityState = typeof emptySecrets & {
  enrollment: Readonly<{ key: string; expiresAt: number }> | null;
  setup: AuthenticatorSetup;
  credentialState: CredentialState | null;
  credentialRead: "loading" | "ready" | "failed";
  credentialStateError: APIError | null;
  error: APIError | null;
  statusText: string;
  fieldErrors: Partial<Record<SecretField, string>>;
  operation: Operation;
  transportPending: boolean;
};
const initial = (): SecurityState => ({
  ...emptySecrets,
  enrollment: null,
  setup: { kind: "none" },
  credentialState: null,
  credentialRead: "loading",
  credentialStateError: null,
  error: null,
  statusText: "Loading account security.",
  fieldErrors: {},
  operation: { kind: "idle" },
  transportPending: false,
});
export class AccountSecurityController {
  private state = initial();
  private readonly listeners = new Set<() => void>();
  private epoch = 0;
  private form = 0;
  private active = false;
  private read = 0;
  private operation: object | null = null;
  private transport: object | null = null;
  private logoutTransport: object | null = null;
  private readonly transports = new Set<object>();
  private disposed = false;
  private enrollmentId = "";
  private beginKey: BeginKey | null = null;
  private setupClock: ReturnType<typeof setTimeout> | undefined;
  private cancelRead: (() => void) | null = null;
  private readonly observations = new Set<() => void>();
  private expiry: ReturnType<typeof setTimeout> | undefined;
  constructor(
    private readonly capture: () => SecurityEffects,
    private readonly api = {
      beginTotpEnrollment,
      changePassword,
      completeTotpEnrollment,
      loadCredentialState,
      logoutCurrentSession,
    },
  ) {}
  getSnapshot = (): Readonly<SecurityState> => this.state;
  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };
  private publish(patch: Partial<SecurityState>) {
    if (patch.enrollment === null) this.enrollmentId = "";
    if (this.disposed) return;
    const next = { ...this.state, ...patch };
    this.state = { ...next, setup: this.setup(next.credentialState) };
    for (const listener of this.listeners) listener();
  }
  /**
   * The setup state follows the key, the credential state and the time, so
   * it is derived wherever state is published and again when the nearest of
   * their ends passes.
   */
  private setup(state: CredentialState | null): AuthenticatorSetup {
    const now = Date.now();
    if (this.beginKey?.expiresAt != null && this.beginKey.expiresAt <= now)
      this.beginKey = null;
    const setup = authenticatorSetupFor(this.beginKey, state, now);
    const previous = this.state.setup;
    const ends = [
      this.beginKey?.expiresAt ?? Number.NaN,
      Date.parse(pendingUntil(state, now) ?? ""),
    ].filter((end) => Number.isFinite(end));
    clearTimeout(this.setupClock);
    if (ends.length > 0)
      this.setupClock = setTimeout(
        () => this.publish({}),
        Math.min(Math.min(...ends) - now, 2_147_483_647),
      );
    return setup.kind === previous.kind &&
      (setup.kind !== "elsewhere" ||
        (previous.kind === "elsewhere" && setup.until === previous.until))
      ? previous
      : setup;
  }
  open = () => {
    if (this.disposed) return;
    this.active = true;
    const form = ++this.form;
    queueMicrotask(() => {
      if (this.active && this.form === form) void this.refreshCredentialState();
    });
  };
  close = () => {
    this.active = false;
    ++this.form;
    ++this.read;
    this.cancelRead?.();
    clearTimeout(this.expiry);
    this.publish({
      ...emptySecrets,
      enrollment: null,
      fieldErrors: {},
      error: null,
    });
  };
  retire = () => {
    this.close();
    ++this.epoch;
    this.beginKey = null;
    for (const cancel of this.observations) cancel();
    this.observations.clear();
    this.operation = null;
    this.publish({
      ...initial(),
      transportPending: this.transports.size !== 0,
    });
  };
  dispose = () => {
    if (this.disposed) return;
    this.retire();
    this.disposed = true;
    this.listeners.clear();
  };
  change = (field: SecretField, value: string) => {
    if (this.active)
      this.publish({
        [field]: value,
        fieldErrors: { ...this.state.fieldErrors, [field]: undefined },
      });
  };
  private validFields(errors: Partial<Record<SecretField, string>>) {
    this.publish({ fieldErrors: errors, error: null });
    return Object.keys(errors).length === 0;
  }
  refreshCredentialState = async () => {
    if (!this.active) return false;
    this.cancelRead?.();
    const read = ++this.read;
    const form = this.form;
    const epoch = this.epoch;
    const effects = this.capture();
    const current = () =>
      this.active &&
      read === this.read &&
      form === this.form &&
      epoch === this.epoch &&
      effects.current();
    this.publish({ credentialRead: "loading", credentialStateError: null });
    const observation = observeAccountOperation((signal) =>
      this.api.loadCredentialState({ signal }),
    );
    this.cancelRead = observation.cancel;
    const outcome = await observation.result;
    if (!current()) return false;
    if (
      outcome.kind === "completed" &&
      outcome.value.ok &&
      outcome.value.payload.data.user_id === effects.actor
    ) {
      // A read begun after the setup was confirmed that reports none pending
      // says it is over: finished or replaced elsewhere.
      if (
        this.beginKey?.confirmedRead != null &&
        read > this.beginKey.confirmedRead &&
        pendingUntil(outcome.value.payload.data, Date.now()) === null
      )
        this.beginKey = null;
      this.publish({
        credentialState: outcome.value.payload.data,
        credentialRead: "ready",
        credentialStateError: null,
        ...(this.state.operation.kind === "idle"
          ? { statusText: "Account security is current." }
          : {}),
      });
      return true;
    }
    const error =
      outcome.kind === "completed" && !outcome.value.ok
        ? outcome.value.payload.error
        : null;
    this.publish({
      credentialRead: "failed",
      credentialStateError: accountOperationError(error) ?? {
        code: "credential_state_unavailable",
        status: 503,
      },
      ...(this.state.operation.kind === "idle"
        ? {
            statusText:
              "Account security could not be loaded. Refresh to check current state.",
          }
        : {}),
    });
    if (error?.code === "session_required" && current())
      await this.propagate(
        effects,
        {
          kind: "session_lost",
          message: "Your session is no longer available. Sign in again.",
        },
        current,
      );
    return false;
  };
  private async propagate(
    effects: SecurityEffects,
    event: AccountSessionEvent,
    current: () => boolean,
  ) {
    if (!current()) return false;
    const observation = observeAccountOperation((signal) =>
      Promise.resolve(effects.event(event, signal, current)),
    );
    this.observations.add(observation.cancel);
    const outcome = await observation.result;
    this.observations.delete(observation.cancel);
    return current() && outcome.kind === "completed";
  }
  refresh = async () => {
    if (!this.active) return;
    const form = this.form;
    const epoch = this.epoch;
    const effects = this.capture();
    const current = () =>
      this.active &&
      this.form === form &&
      this.epoch === epoch &&
      effects.current();
    const operation = this.state.operation;
    const loaded = await this.refreshCredentialState();
    if (!current()) return;
    const propagated =
      loaded &&
      (await this.propagate(effects, { kind: "resource_refresh" }, current));
    if (!current()) return;
    if (operation.kind === "confirmed" && this.state.operation === operation)
      this.publish({
        operation: {
          ...operation,
          propagation: propagated ? "ready" : "failed",
        },
        statusText: propagated
          ? "Done. Account security is up to date."
          : "Done, but account security could not be refreshed. Choose Retry refresh.",
      });
    else if (operation.kind === "uncertain")
      this.publish({
        statusText:
          "The outcome of the credential change is still unknown. The state shown does not tell whether it went through. Start a new change or sign in again.",
      });
    else
      this.publish({
        statusText: propagated
          ? "Refreshed account security."
          : "Account security refresh failed. Retry refresh.",
      });
  };
  review = () => {
    if (
      this.active &&
      !this.transport &&
      !this.operation &&
      this.state.credentialRead === "ready"
    )
      this.publish({
        operation: { kind: "idle" },
        error: null,
        statusText:
          "Current security state reviewed. Enter fresh credentials for a new action.",
      });
  };
  private async execute<T, OperationID extends HTTPOperationID>(
    action: Action,
    request: (
      signal: AbortSignal,
    ) => Promise<HTTPOperationResult<T, OperationID>>,
    confirmed: (
      data: T,
      formCurrent: () => boolean,
    ) => AccountSessionEvent | null,
    matchesActor: (data: T, actor: string) => boolean = () => true,
  ) {
    if (
      !this.active ||
      this.logoutTransport !== null ||
      (action !== "logout" &&
        (this.operation ||
          this.transport ||
          this.state.operation.kind === "uncertain"))
    )
      return;
    const effects = this.capture();
    if (!effects.current()) return;
    const releaseTransport =
      action === "logout" ? effects.admitLogout() : undefined;
    if (action === "logout" && !releaseTransport) {
      this.publish({
        ...emptySecrets,
        statusText:
          "An earlier authentication request has not finished. Reload if it does not.",
      });
      return;
    }
    const identity = {};
    this.transports.add(identity);
    if (action === "logout") {
      ++this.form;
      this.logoutTransport = identity;
      this.publish({ ...emptySecrets, enrollment: null });
      clearTimeout(this.expiry);
    }
    const form = this.form;
    const epoch = this.epoch;
    this.operation = identity;
    if (action !== "logout") this.transport = identity;
    const current = () =>
      epoch === this.epoch && this.operation === identity && effects.current();
    const formCurrent = () => current() && this.active && form === this.form;
    this.publish({
      operation: { kind: "pending", action },
      error: null,
      transportPending: true,
      statusText:
        action === "password"
          ? "Changing password"
          : action === "begin"
            ? "Beginning TOTP enrollment"
            : action === "complete"
              ? "Completing TOTP enrollment"
              : "Signing out",
    });
    const observation = observeAccountOperation(request);
    this.observations.add(observation.cancel);
    // Submitted credentials are now owned only by the transport, never a replay record.
    this.publish({
      passwordCurrent: "",
      passwordNext: "",
      passwordFactorCode: "",
      totpCurrentPassword: "",
      totpCurrentFactorCode: "",
      totpCompleteCode: "",
    });
    void observation.settled.then(() => {
      releaseTransport?.();
      if (this.transport === identity) this.transport = null;
      if (this.logoutTransport === identity) this.logoutTransport = null;
      this.transports.delete(identity);
      this.publish({ transportPending: this.transports.size !== 0 });
    });
    try {
      const outcome = await observation.result;
      if (!current()) return;
      // A decoded 503 was refused before it was applied, so it settles as an
      // ordinary rejection; credential actions are never replayed (Core 03
      // REQ-03-086a).
      const refused =
        outcome.kind === "completed" &&
        !outcome.value.ok &&
        isUnappliedRefusal(outcome.value.status, outcome.value.payload.error);
      if (
        outcome.kind !== "completed" ||
        (!outcome.value.ok &&
          ((outcome.value.status >= 500 && !refused) ||
            outcome.value.payload.error.code ===
              "invalid_public_contract_response"))
      ) {
        this.publish({
          ...emptySecrets,
          enrollment: null,
          operation: { kind: "uncertain", action },
          statusText:
            "The outcome of the credential change is unknown. Refresh account security, then start a new change or sign in again. Nothing is sent again automatically.",
        });
        if (formCurrent()) void this.refreshCredentialState();
        return;
      }
      const result = outcome.value;
      if (!result.ok) {
        // A refused begin started no setup, so its key reopens none.
        if (action === "begin") this.beginKey = null;
        this.publish({
          operation: { kind: "rejected", action },
          error: accountOperationError(result.payload.error),
          statusText: refused
            ? notAppliedText()
            : action === "password"
              ? "Password change failed"
              : action === "begin"
                ? "TOTP begin failed"
                : action === "complete"
                  ? "TOTP complete failed"
                  : "Sign out failed",
        });
        if (result.payload.error.code === "session_required" && formCurrent())
          await this.propagate(
            effects,
            {
              kind: "session_lost",
              message: "Your session is no longer available. Sign in again.",
            },
            formCurrent,
          );
        return;
      }
      if (!matchesActor(result.payload, effects.actor)) {
        this.publish({
          ...emptySecrets,
          enrollment: null,
          operation: { kind: "uncertain", action },
          statusText:
            "Credential response did not match this account. Refresh current state before a new action.",
        });
        return;
      }
      const event = confirmed(result.payload, formCurrent);
      this.publish({
        operation: {
          kind: "confirmed",
          action,
          propagation:
            event === null ? "ready" : formCurrent() ? "pending" : "failed",
        },
        statusText:
          action === "begin"
            ? this.enrollmentId
              ? "Began TOTP enrollment"
              : "Setup was started, but its code is unavailable or has expired. Begin setup again."
            : action === "complete"
              ? "TOTP enrollment completed."
              : action === "password"
                ? "Password changed."
                : "Signed out.",
      });
      if (event !== null && formCurrent()) {
        const propagated = await this.propagate(effects, event, formCurrent);
        if (!current()) return;
        this.publish({
          operation: {
            kind: "confirmed",
            action,
            propagation: propagated ? "ready" : "failed",
          },
          ...(propagated
            ? {}
            : {
                statusText:
                  "Done, but account security could not be refreshed. Choose Retry refresh.",
              }),
        });
      }
      // An enrollment that leaves the session open has changed the
      // authenticator state the forms follow, so that state is read again.
      if (
        (event === null || event.kind === "resource_refresh") &&
        formCurrent()
      )
        void this.refreshCredentialState();
    } finally {
      this.observations.delete(observation.cancel);
      if (this.operation === identity) this.operation = null;
    }
  }
  logout = () => {
    void this.execute(
      "logout",
      (signal) => this.api.logoutCurrentSession({ signal }),
      () => ({
        kind: "logout_confirmed",
        message: this.transport
          ? "Signed out. An earlier credential request may still finish."
          : "Signed out.",
      }),
      (payload, actor) => payload.data.user_id === actor,
    );
  };
  password = () => {
    const s = this.state;
    const forms = credentialFormsFor(s.credentialState);
    if (forms === null) return;
    const errors: Partial<Record<SecretField, string>> = {};
    if (!s.passwordCurrent)
      errors.passwordCurrent = "Enter your current password.";
    const nextError = validateProvisioningPassword(s.passwordNext);
    if (nextError) errors.passwordNext = nextError;
    if (forms.provesActiveFactor && !/^\d{6}$/.test(s.passwordFactorCode))
      errors.passwordFactorCode = "Enter a six-digit authenticator code.";
    if (!this.validFields(errors)) return;
    const input = {
      currentPassword: s.passwordCurrent,
      newPassword: s.passwordNext,
      secondFactorCode: forms.provesActiveFactor ? s.passwordFactorCode : "",
      clientTxnId: clientTxnID("security-password"),
    };
    void this.execute(
      "password",
      (signal) => this.api.changePassword({ ...input, signal }),
      () => ({
        kind: "credentials_revoked",
        message: "Password changed. Sign in again.",
      }),
      (payload, actor) => payload.data.user_id === actor,
    );
  };
  begin = () => {
    const s = this.state;
    const forms = credentialFormsFor(s.credentialState);
    if (forms === null || s.setup.kind === "elsewhere") return;
    // A setup this page began is reopened by repeating its request, which
    // the server answers from the setup itself and without reading proofs
    // (Core 01 REQ-01-525). Any other begin is a new request with a new key.
    const held = s.setup.kind === "held" ? this.beginKey : null;
    const proves = forms.provesActiveFactor && held === null;
    const errors: Partial<Record<SecretField, string>> = {};
    if (proves) {
      if (!s.totpCurrentPassword)
        errors.totpCurrentPassword = "Enter your current password.";
      if (!/^\d{6}$/.test(s.totpCurrentFactorCode))
        errors.totpCurrentFactorCode = "Enter a six-digit authenticator code.";
    }
    if (!this.validFields(errors)) return;
    const key: BeginKey = held ?? {
      id: clientTxnID("security-totp-begin"),
      expiresAt: null,
      confirmedRead: null,
    };
    const input = {
      authMode: "session" as const,
      ...(proves
        ? {
            activeFactorProof: {
              currentPassword: s.totpCurrentPassword,
              factorCode: s.totpCurrentFactorCode,
            },
          }
        : {}),
      clientTxnId: key.id,
    };
    void this.execute(
      "begin",
      (signal) => {
        // Held from the moment it is sent: an answer that never arrives
        // leaves a setup that only this key can reopen.
        this.beginKey = key;
        return this.api.beginTotpEnrollment({ ...input, signal });
      },
      (payload, current) => {
        const data = payload.data;
        const expires = Date.parse(data.expires_at);
        const live = Number.isFinite(expires) && expires > Date.now();
        this.beginKey = live
          ? { id: key.id, expiresAt: expires, confirmedRead: this.read }
          : null;
        if (current() && live) {
          this.enrollmentId = data.enrollment_id;
          this.publish({
            enrollment: {
              key: data.totp_setup.secret_base32,
              expiresAt: expires,
            },
          });
          clearTimeout(this.expiry);
          this.expiry = setTimeout(
            () =>
              this.publish({
                enrollment: null,
                totpCompleteCode: "",
                statusText: "TOTP enrollment expired. Review a new enrollment.",
              }),
            Math.min(expires - Date.now(), 2_147_483_647),
          );
        }
        return null;
      },
    );
  };
  complete = () => {
    if (!this.enrollmentId) return;
    if (
      !this.validFields(
        /^\d{6}$/.test(this.state.totpCompleteCode)
          ? {}
          : { totpCompleteCode: "Enter a six-digit authenticator code." },
      )
    )
      return;
    const input = {
      authMode: "session" as const,
      code: this.state.totpCompleteCode,
      enrollmentId: this.enrollmentId,
      clientTxnId: clientTxnID("security-totp-complete"),
    };
    void this.execute(
      "complete",
      (signal) => this.api.completeTotpEnrollment({ ...input, signal }),
      (payload) => {
        clearTimeout(this.expiry);
        this.beginKey = null;
        this.publish({
          enrollment: null,
          totpCompleteCode: "",
        });
        return payload.data.sessions_revoked
          ? {
              kind: "credentials_revoked",
              message: "TOTP enrollment completed. Sign in again.",
            }
          : { kind: "resource_refresh" };
      },
      (payload, actor) => payload.data.user_id === actor,
    );
  };
}
