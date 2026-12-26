import { expect, type Locator } from "@playwright/test";
import { bandOfViewportSettles } from "./viewportBand";

/**
 * Why a step may meet either of two presentations. Each reason names a rule
 * under which both outcomes are correct. A step that can know its outcome
 * waits for that outcome instead of choosing.
 */
export type SettledAlternativeReason =
  /**
   * The shell's responsive band, or the measured width of the inspector,
   * presents the same control in one of two exclusive ways: surface tabs or
   * the surfaces menu, an inline view-bar group or its disclosure, a section
   * list or the Sections chooser. The answer is for the viewport the test
   * set: the step first waits until the shell states that width's band. What
   * the inspector then measures can follow a frame later, so a step that
   * knows the presentation of its size by Design waits for it instead.
   */
  | "responsive_presentation"
  /**
   * A shared support step serves callers that reach it with an optional
   * panel, popover or editor open or closed. The step settles which and
   * continues from one known state.
   */
  | "shared_step_entry"
  /**
   * Work the test does not control may settle before the step acts, such as
   * a measured job that finishes before cleanup cancels it.
   */
  | "independent_settlement";

/**
 * Waits until exactly one of two exclusive presentations is visible and says
 * which. This is the one e2e module that may branch on presence (G-6): every
 * other step waits for the state it expects. Both presentations visible at
 * once fails, because the reason claims they exclude each other.
 */
export async function settledAlternative(
  primary: Locator,
  alternative: Locator,
  reason: SettledAlternativeReason,
  options: { readonly timeout?: number } = {},
): Promise<"primary" | "alternative"> {
  if (reason === "responsive_presentation")
    await bandOfViewportSettles(primary.page());
  const shownPrimary = primary.filter({ visible: true });
  await expect(
    shownPrimary.or(alternative.filter({ visible: true })),
    `one presentation settles (${reason})`,
  ).toBeVisible(options);
  return (await shownPrimary.count()) > 0 ? "primary" : "alternative";
}

/**
 * Waits until a disclosure settles expanded or collapsed and says which. A
 * trigger states it with aria-expanded, a details element with its open
 * attribute. Like settledAlternative, it serves a step that may meet either
 * state for the reason given.
 */
export async function settledExpansion(
  disclosure: Locator,
  reason: SettledAlternativeReason,
): Promise<"expanded" | "collapsed"> {
  const page = disclosure.page();
  return (await settledAlternative(
    disclosure.and(page.locator('[aria-expanded="true"], details[open]')),
    disclosure.and(
      page.locator('[aria-expanded="false"], details:not([open])'),
    ),
    reason,
  )) === "primary"
    ? "expanded"
    : "collapsed";
}
