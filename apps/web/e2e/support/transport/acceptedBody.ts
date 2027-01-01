import type { Page, Response } from "@playwright/test";

/**
 * Resolves with the JSON body of the first response that `matches` by its
 * address and status and whose body `accepts` takes. Register it before the
 * action that causes the response.
 *
 * A page drops the answer to a read that a newer one replaces, and the body of
 * such an answer can no longer be read. It is passed over. A body that arrived
 * and is no JSON, or that `accepts` throws on, still fails the wait. Read the
 * answer from the result: the response's own body can be gone by then.
 */
export async function acceptedBody<Body>(
  page: Page,
  matches: (url: URL, response: Response) => boolean,
  accepts: (body: Body) => boolean,
  options?: { readonly timeout?: number },
): Promise<Body> {
  let accepted: { readonly body: Body } | undefined;
  await page.waitForResponse(async (response) => {
    if (!matches(new URL(response.url()), response)) return false;
    const text = await response.text().catch(() => null);
    if (text === null) return false;
    const body = JSON.parse(text) as Body;
    if (!accepts(body)) return false;
    accepted ??= { body };
    return true;
  }, options);
  if (accepted === undefined) throw new Error("No response was accepted");
  return accepted.body;
}
