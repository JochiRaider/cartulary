/**
 * The console errors a browser row may show without failing. This is the only
 * list the runtime-error gate reads; a page error is never expected.
 *
 * Product source writes nothing to the console, so every entry here is
 * something the browser writes by itself.
 */
export const expectedConsoleErrors = {
  /**
   * Expected in every row. Chromium records each request that failed, or that
   * was answered with an error status, as a console error of its own. A row
   * answers for its requests through its own assertions; the gate is about what
   * scripts throw and log.
   */
  everyRow: [
    /^Failed to load resource: /,
    /^WebSocket connection to '[^']*' failed: /,
  ],
  /**
   * Expected only in a row that declares the entry, and then it must appear:
   * a declaration nothing matched fails the row like an unexpected error.
   */
  declared: {
    /**
     * Chromium's record that a document's content policy refused a request.
     * Declared by a row that asks a document for what its policy forbids.
     */
    content_policy_refusal: [
      /violates the following Content Security Policy directive/,
      /Refused to connect because it violates the document's Content Security Policy/,
    ],
  },
} as const;

export type DeclaredConsoleError = keyof typeof expectedConsoleErrors.declared;
