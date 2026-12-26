import type {
  BrowserContext,
  ConsoleMessage,
  Page,
  WebError,
} from "@playwright/test";
import type { OwnedBrowserScope } from "./cleanup";
import {
  type DeclaredConsoleError,
  expectedConsoleErrors,
} from "./expectedConsoleErrors";

const gates = new WeakMap<BrowserContext, RuntimeErrorGate>();
const shownEntries = 8;
const shownLength = 300;

/**
 * One row's record of what its pages threw and what they logged as an error.
 *
 * It listens on every context of the row from the context's creation until
 * the browser scope settles it, so closing a page adds nothing. A listener only
 * records: the row's fixture reads `findings` after disposal and fails the row
 * there, which keeps the text of an error in the row's own report and out of
 * the scope's bounded cleanup categories.
 */
export class RuntimeErrorGate {
  readonly #unexpected: string[] = [];
  readonly #declared = new Map<DeclaredConsoleError, number>();

  observe(context: BrowserContext, scope: OwnedBrowserScope) {
    const onConsole = (message: ConsoleMessage) => {
      if (message.type() === "error") this.#consoleError(message.text());
    };
    const onPageError = (thrown: WebError) => {
      this.#unexpected.push(`page error: ${thrown.error().message}`);
    };
    context.on("console", onConsole);
    context.on("weberror", onPageError);
    gates.set(context, this);
    scope.settleBeforeClosing(async () => {
      context.off("console", onConsole);
      context.off("weberror", onPageError);
    }, context);
  }

  /** Expect a declared entry of the list from now on; it must then appear. */
  expect(entry: DeclaredConsoleError) {
    if (!this.#declared.has(entry)) this.#declared.set(entry, 0);
  }

  /** What fails the row, bounded for its report; empty for a clean row. */
  findings(): string[] {
    const found = [
      ...this.#unexpected,
      ...[...this.#declared]
        .filter(([, seen]) => seen === 0)
        .map(([entry]) => `declared console error never appeared: ${entry}`),
    ];
    const shown = found
      .slice(0, shownEntries)
      .map((finding) => finding.slice(0, shownLength));
    return found.length > shownEntries
      ? [...shown, `and ${found.length - shownEntries} more`]
      : shown;
  }

  #consoleError(text: string) {
    if (expectedConsoleErrors.everyRow.some((pattern) => pattern.test(text)))
      return;
    for (const [entry, seen] of this.#declared) {
      const patterns = expectedConsoleErrors.declared[entry];
      if (patterns.some((pattern) => pattern.test(text))) {
        this.#declared.set(entry, seen + 1);
        return;
      }
    }
    this.#unexpected.push(`console error: ${text}`);
  }
}

/** Declare, for the rest of the row, an entry of the expected list. */
export function expectConsoleErrors(page: Page, entry: DeclaredConsoleError) {
  const gate = gates.get(page.context());
  if (!gate)
    throw new Error("Only a row that rejects runtime errors declares one");
  gate.expect(entry);
}
