import { authTestId, type StableTestId } from "@cartulary/ui-contracts";
import type { Locator, Page } from "@playwright/test";

import { expect } from "@playwright/test";
import { settledAlternative } from "../support/runtime/settledAlternative";
import { elementText } from "../support/runtime/settledRead";

export class AuthGateway {
  constructor(private readonly page: Page) {}

  get loginUsername(): Locator {
    return this.page.getByTestId(authTestId("login-username"));
  }

  get loginPassword(): Locator {
    return this.page.getByTestId(authTestId("login-password"));
  }

  get loginTotpCode(): Locator {
    return this.page.getByTestId(authTestId("login-totp-code"));
  }

  async goto() {
    await this.page.goto("/");
  }

  async login(email: string, password: string, totpCode = "") {
    await this.loginUsername.fill(email);
    await this.loginPassword.fill(password);
    const submit = this.page.getByTestId(authTestId("login-submit"));
    if (totpCode !== "") {
      // Callers arrive at the credentials step or at the authenticator-code
      // step a previous submission opened. The credentials step labels its
      // submit "Sign in"; the code step shows the code field instead.
      const credentialsSubmit = submit.filter({ hasText: /^Sign in$/u });
      if (
        (await settledAlternative(
          this.loginTotpCode,
          credentialsSubmit,
          "shared_step_entry",
        )) === "alternative"
      ) {
        await credentialsSubmit.click();
        await expect(this.loginTotpCode).toBeVisible();
      }
      await this.loginTotpCode.fill(totpCode);
    }
    await submit.click();
  }

  async requireText(testId: StableTestId) {
    const locator = this.page.getByTestId(testId);
    await expect
      .poll(async () => (await locator.textContent())?.trim() ?? "")
      .not.toBe("");
    const value = (await elementText(locator)).trim();
    if (value === "") {
      throw new Error(`missing text for ${testId}`);
    }
    return value;
  }

  async beginBootstrapEnrollment() {
    await this.page.getByTestId(authTestId("bootstrap-begin")).click();
  }

  async completeBootstrapEnrollment(code: string) {
    await this.page
      .getByTestId(authTestId("bootstrap-complete-code"))
      .fill(code);
    await this.page.getByTestId(authTestId("bootstrap-complete")).click();
  }
}
