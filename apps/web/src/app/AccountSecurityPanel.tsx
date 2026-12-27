import {
  accountTestId,
  publicErrorCodeTestId,
  publicErrorSummaryTestIds,
} from "@cartulary/ui-contracts";
import { publicErrorView } from "../services/browserApi";
import { Button } from "../shared/controls/controls";
import { listTimestamp } from "../shared/listTimestamp";
import {
  type AccountSecurityController,
  credentialFormsFor,
} from "./accountSecurityModel";
import { PublicErrorSummary } from "./LandingAdminDisplay";
import { useAccountSecurity } from "./useAccountSecurity";

type AccountSecurityPanelProps = { controller: AccountSecurityController };

import {
  type CSSProperties,
  type ReactNode,
  type RefObject,
  useLayoutEffect,
  useRef,
} from "react";
import {
  buttonRowStyle,
  cardHeaderStyle,
  cardStyle,
  detailGridStyle,
  errorStyle,
  formGridStyle,
  inputStyle,
  labelBlockStyle,
  labelStyle,
  monoTextStyle,
  sectionTitleStyle,
  statusTextStyle,
  subsectionTitleStyle,
} from "./accountPanelStyles";
import { sectionEyebrowStyle } from "./landingAdminStyles";
export function AccountSecurityPanel(props: AccountSecurityPanelProps) {
  const { snapshot, commands } = useAccountSecurity(props.controller);
  const {
    credentialStateError,
    credentialState,
    credentialRead,
    fieldErrors,
    operation,
    transportPending,
    statusText,
    error,
    passwordCurrent,
    passwordNext,
    passwordFactorCode,
    totpCurrentPassword,
    totpCurrentFactorCode,
    enrollment,
    setup,
    totpCompleteCode,
  } = snapshot;
  const forms = credentialFormsFor(credentialState);
  const authenticatorTitle = useRef<HTMLParagraphElement>(null);
  return (
    <section style={cardStyle}>
      <div style={cardHeaderStyle}>
        <div>
          <p style={sectionEyebrowStyle}>Account</p>
          <h2 style={sectionTitleStyle}>Session and credential security</h2>
        </div>
        <div style={buttonRowStyle}>
          <Button
            tone="secondary"
            data-testid={accountTestId("refresh-state")}
            onClick={() => {
              void commands.refresh();
            }}
          >
            Refresh
          </Button>
          <Button
            tone="secondary"
            data-testid={accountTestId("logout")}
            onClick={() => {
              void commands.logout();
            }}
          >
            Sign out
          </Button>
        </div>
      </div>

      <p>
        {credentialRead === "loading"
          ? "Loading credential state…"
          : credentialRead === "failed"
            ? "Credential state unavailable; refresh to check it."
            : `Authenticator: ${credentialState ? authenticatorStateText[credentialState.totp.state] : "unavailable"}.`}
      </p>
      {forms === null ? null : (
        <>
          <form
            aria-labelledby="account-password-title"
            noValidate
            onSubmit={(event) => {
              event.preventDefault();
              commands.password();
            }}
            style={subsectionStyle}
          >
            <p id="account-password-title" style={subsectionTitleStyle}>
              Password change
            </p>
            <div style={formGridStyle}>
              <label htmlFor="account-password-current" style={labelBlockStyle}>
                Current password
              </label>
              <input
                data-testid={accountTestId("password-current")}
                id="account-password-current"
                autoComplete="current-password"
                aria-invalid={fieldErrors.passwordCurrent ? true : undefined}
                aria-describedby={
                  fieldErrors.passwordCurrent
                    ? "account-password-current-error"
                    : undefined
                }
                style={inputStyle}
                type="password"
                value={passwordCurrent}
                onChange={(event) => {
                  commands.change("passwordCurrent", event.target.value);
                }}
              />
              {fieldErrors.passwordCurrent ? (
                <p id="account-password-current-error" style={errorStyle}>
                  {fieldErrors.passwordCurrent}
                </p>
              ) : null}
              <label htmlFor="account-password-next" style={labelBlockStyle}>
                New password
              </label>
              <input
                data-testid={accountTestId("password-next")}
                id="account-password-next"
                autoComplete="new-password"
                aria-invalid={fieldErrors.passwordNext ? true : undefined}
                aria-describedby={
                  fieldErrors.passwordNext
                    ? "account-password-next-error"
                    : undefined
                }
                style={inputStyle}
                type="password"
                value={passwordNext}
                onChange={(event) => {
                  commands.change("passwordNext", event.target.value);
                }}
              />
              {fieldErrors.passwordNext ? (
                <p id="account-password-next-error" style={errorStyle}>
                  {fieldErrors.passwordNext}
                </p>
              ) : null}
              {forms.provesActiveFactor ? (
                <>
                  <label
                    htmlFor="account-password-factor"
                    style={labelBlockStyle}
                  >
                    Current TOTP code
                  </label>
                  <input
                    data-testid={accountTestId("password-factor-code")}
                    id="account-password-factor"
                    autoComplete="one-time-code"
                    aria-invalid={
                      fieldErrors.passwordFactorCode ? true : undefined
                    }
                    aria-describedby={
                      fieldErrors.passwordFactorCode
                        ? "account-password-factor-error"
                        : undefined
                    }
                    style={inputStyle}
                    value={passwordFactorCode}
                    onChange={(event) => {
                      commands.change("passwordFactorCode", event.target.value);
                    }}
                  />
                  {fieldErrors.passwordFactorCode ? (
                    <p id="account-password-factor-error" style={errorStyle}>
                      {fieldErrors.passwordFactorCode}
                    </p>
                  ) : null}
                </>
              ) : null}
            </div>
            <div style={buttonRowStyle}>
              <Button
                tone="primary"
                data-testid={accountTestId("password-change")}
                type="submit"
                disabled={
                  transportPending ||
                  operation.kind === "pending" ||
                  operation.kind === "uncertain"
                }
              >
                Change password
              </Button>
            </div>
          </form>

          <section aria-labelledby="account-totp-title" style={subsectionStyle}>
            <p
              ref={authenticatorTitle}
              id="account-totp-title"
              tabIndex={-1}
              style={subsectionTitleStyle}
            >
              {forms.authenticatorTitle}
            </p>
            {setup.kind === "elsewhere" ? (
              <p>
                An authenticator setup was started and is not finished. Finish
                it where it was started, or begin a new one after{" "}
                {listTimestamp(setup.until)}.
              </p>
            ) : enrollment ? null : (
              <form
                aria-label="Begin TOTP enrollment"
                noValidate
                onSubmit={(event) => {
                  event.preventDefault();
                  commands.begin();
                }}
              >
                {/* A setup this page began is reopened without proofs: the
                  server reads none for it (Core 01 REQ-01-525). */}
                {forms.provesActiveFactor && setup.kind !== "held" ? (
                  <div style={formGridStyle}>
                    <label
                      htmlFor="account-totp-current-password"
                      style={labelBlockStyle}
                    >
                      Current password
                    </label>
                    <input
                      data-testid={accountTestId("totp-current-password")}
                      id="account-totp-current-password"
                      autoComplete="current-password"
                      aria-invalid={
                        fieldErrors.totpCurrentPassword ? true : undefined
                      }
                      aria-describedby={
                        fieldErrors.totpCurrentPassword
                          ? "account-totp-current-password-error"
                          : undefined
                      }
                      style={inputStyle}
                      type="password"
                      value={totpCurrentPassword}
                      onChange={(event) => {
                        commands.change(
                          "totpCurrentPassword",
                          event.target.value,
                        );
                      }}
                    />
                    {fieldErrors.totpCurrentPassword ? (
                      <p
                        id="account-totp-current-password-error"
                        style={errorStyle}
                      >
                        {fieldErrors.totpCurrentPassword}
                      </p>
                    ) : null}
                    <label
                      htmlFor="account-totp-current-factor"
                      style={labelBlockStyle}
                    >
                      Current TOTP code
                    </label>
                    <input
                      data-testid={accountTestId("totp-current-factor")}
                      id="account-totp-current-factor"
                      autoComplete="one-time-code"
                      aria-invalid={
                        fieldErrors.totpCurrentFactorCode ? true : undefined
                      }
                      aria-describedby={
                        fieldErrors.totpCurrentFactorCode
                          ? "account-totp-current-factor-error"
                          : undefined
                      }
                      style={inputStyle}
                      value={totpCurrentFactorCode}
                      onChange={(event) => {
                        commands.change(
                          "totpCurrentFactorCode",
                          event.target.value,
                        );
                      }}
                    />
                    {fieldErrors.totpCurrentFactorCode ? (
                      <p
                        id="account-totp-current-factor-error"
                        style={errorStyle}
                      >
                        {fieldErrors.totpCurrentFactorCode}
                      </p>
                    ) : null}
                  </div>
                ) : null}
                <div style={buttonRowStyle}>
                  <Button
                    tone="primary"
                    data-testid={accountTestId("totp-begin")}
                    type="submit"
                    disabled={
                      transportPending ||
                      operation.kind === "pending" ||
                      operation.kind === "uncertain"
                    }
                  >
                    Begin TOTP enrollment
                  </Button>
                </div>
              </form>
            )}
            {enrollment ? (
              <EnrollmentSetup focusOnEnd={authenticatorTitle}>
                <div style={detailGridStyle}>
                  <div style={wideCellStyle}>
                    <p>
                      In your authenticator app, add an account using a setup
                      key. Enter this key manually, then enter the six-digit
                      code below.
                    </p>
                    <span style={labelStyle}>Setup key</span>
                    <div
                      data-testid={accountTestId("totp-setup-key")}
                      style={monoTextStyle}
                    >
                      {enrollment.key}
                    </div>
                  </div>
                </div>
                <form
                  aria-label="Complete TOTP enrollment"
                  noValidate
                  onSubmit={(event) => {
                    event.preventDefault();
                    commands.complete();
                  }}
                >
                  <div style={formGridStyle}>
                    <label
                      htmlFor="account-totp-complete-code"
                      style={labelBlockStyle}
                    >
                      {forms.completeCodeLabel}
                    </label>
                    <input
                      data-testid={accountTestId("totp-complete-code")}
                      id="account-totp-complete-code"
                      autoComplete="one-time-code"
                      aria-invalid={
                        fieldErrors.totpCompleteCode ? true : undefined
                      }
                      aria-describedby={
                        fieldErrors.totpCompleteCode
                          ? "account-totp-complete-code-error"
                          : undefined
                      }
                      style={inputStyle}
                      value={totpCompleteCode}
                      onChange={(event) => {
                        commands.change("totpCompleteCode", event.target.value);
                      }}
                    />
                    {fieldErrors.totpCompleteCode ? (
                      <p
                        id="account-totp-complete-code-error"
                        style={errorStyle}
                      >
                        {fieldErrors.totpCompleteCode}
                      </p>
                    ) : null}
                  </div>
                  <div style={buttonRowStyle}>
                    <Button
                      tone="primary"
                      data-testid={accountTestId("totp-complete")}
                      type="submit"
                      disabled={
                        transportPending ||
                        operation.kind === "pending" ||
                        operation.kind === "uncertain"
                      }
                    >
                      Complete TOTP enrollment
                    </Button>
                  </div>
                </form>
              </EnrollmentSetup>
            ) : null}
          </section>
        </>
      )}

      <p
        data-testid={accountTestId("status")}
        role={
          error === null && credentialStateError === null ? "status" : undefined
        }
        style={statusTextStyle}
      >
        {Object.values(fieldErrors).some(Boolean)
          ? "Review the highlighted fields."
          : statusText}
      </p>
      <p data-testid={publicErrorCodeTestId("account")} style={errorStyle}>
        {publicErrorView(error ?? credentialStateError)?.code ?? ""}
      </p>
      {operation.kind === "uncertain" ? (
        <Button
          tone="secondary"
          disabled={transportPending || credentialRead !== "ready"}
          onClick={commands.review}
        >
          Review a new credential action
        </Button>
      ) : null}
      {operation.kind === "confirmed" && operation.propagation === "failed" ? (
        <Button
          tone="secondary"
          onClick={() => {
            void commands.refresh();
          }}
        >
          Retry refresh
        </Button>
      ) : null}
      <PublicErrorSummary
        error={error ?? credentialStateError}
        testIds={publicErrorSummaryTestIds("account")}
      />
    </section>
  );
}

/**
 * The setup key and code entry of one enrollment. The block arrives in place
 * of the command that began it and leaves when its enrollment completes or
 * expires; focus that either held then moves to the section's title, which
 * names what the section now does.
 */
function EnrollmentSetup({
  focusOnEnd,
  children,
}: {
  focusOnEnd: RefObject<HTMLElement | null>;
  children: ReactNode;
}) {
  const block = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const element = block.current;
    if (!element) return;
    // The block takes the place of the command that began it, so focus that
    // command held has nowhere to be: the section's title takes it, and the
    // key and the code entry follow it in reading order.
    if (document.activeElement === document.body) focusOnEnd.current?.focus();
    // Whether the block holds focus. Its command keeps focus while its
    // request is pending, so a blur is the analyst leaving the block unless
    // it names a destination inside it.
    let heldFocus = false;
    const entered = () => {
      heldFocus = true;
    };
    const left = (event: FocusEvent) => {
      if (
        !(
          event.relatedTarget instanceof Node &&
          element.contains(event.relatedTarget)
        )
      )
        heldFocus = false;
    };
    element.addEventListener("focusin", entered);
    element.addEventListener("focusout", left);
    return () => {
      element.removeEventListener("focusin", entered);
      element.removeEventListener("focusout", left);
      const active = document.activeElement;
      if (
        heldFocus &&
        (active === null ||
          active === document.body ||
          element.contains(active))
      )
        focusOnEnd.current?.focus();
    };
  }, [focusOnEnd]);
  return <div ref={block}>{children}</div>;
}

const authenticatorStateText = {
  not_enrolled: "not set up",
  pending: "setup started, not finished",
  active: "on",
} as const;

const subsectionStyle: CSSProperties = {
  marginTop: "1.5rem",
  paddingTop: "1.25rem",
  borderTop: "var(--ct-border-hairline)",
  minWidth: 0,
};

const wideCellStyle: CSSProperties = {
  gridColumn: "1 / -1",
};
