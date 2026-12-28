import { afterEach, describe, expect, it, vi } from "vitest";

import { createDeckFontFileReader } from "./deckFontFiles";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("deck font file reads", () => {
  it("requests each file once under the fonts directory, answers every read of it with the same bytes, and keeps a failure as the file's answer", async () => {
    const bodies = new Map([
      ["/assets/fonts/liberation/LiberationSans-Regular.ttf", [1, 2, 3]],
      ["/assets/fonts/noto-emoji/NotoEmoji-wght.ttf", [4, 5]],
    ]);
    const fetched = vi.fn(async (url: string, _init?: RequestInit) => {
      const body = bodies.get(url);
      if (url.endsWith("/unreachable.ttf")) throw new TypeError("no network");
      return body
        ? new Response(new Uint8Array(body), { status: 200 })
        : new Response("not here", { status: 404 });
    });
    vi.stubGlobal("fetch", fetched);
    const read = createDeckFontFileReader("/assets/fonts");

    const [first, again, other] = await Promise.all([
      read("liberation/LiberationSans-Regular.ttf"),
      read("liberation/LiberationSans-Regular.ttf"),
      read("noto-emoji/NotoEmoji-wght.ttf"),
    ]);
    expect([...new Uint8Array(first)]).toEqual([1, 2, 3]);
    // The same bytes, not a second copy of them.
    expect(again).toBe(first);
    expect([...new Uint8Array(other)]).toEqual([4, 5]);
    expect(await read("noto-emoji/NotoEmoji-wght.ttf")).toBe(other);
    expect(fetched.mock.calls).toEqual([
      [
        "/assets/fonts/liberation/LiberationSans-Regular.ttf",
        { credentials: "same-origin" },
      ],
      [
        "/assets/fonts/noto-emoji/NotoEmoji-wght.ttf",
        { credentials: "same-origin" },
      ],
    ]);

    // A file the server does not have, and one it cannot be asked for.
    await expect(read("liberation/Missing.ttf")).rejects.toThrow(
      "Deck font file liberation/Missing.ttf: 404",
    );
    await expect(read("liberation/unreachable.ttf")).rejects.toThrow(
      "no network",
    );
    await expect(read("liberation/Missing.ttf")).rejects.toThrow("404");
    await expect(read("liberation/unreachable.ttf")).rejects.toThrow(
      "no network",
    );
    expect(fetched).toHaveBeenCalledTimes(4);

    // Another reader reads for itself.
    const second = createDeckFontFileReader("/assets/fonts");
    expect(await second("liberation/LiberationSans-Regular.ttf")).not.toBe(
      first,
    );
    expect(fetched).toHaveBeenCalledTimes(5);
  });
});
