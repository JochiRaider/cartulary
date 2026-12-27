import type { Locator, Page } from "@playwright/test";
import { expect } from "@playwright/test";
import { settledAlternative } from "../runtime/settledAlternative";
import { installOwnedRoute } from "../transport/requestInterception";

/** Distance from the inspector body's top edge to the target's top edge. */
export function bodyOffset(target: Locator) {
  return target.evaluate((element) => {
    const body = element.closest("[data-inspector-scroll-body]");
    if (!body) throw new Error("The target is outside the inspector body");
    return (
      element.getBoundingClientRect().top - body.getBoundingClientRect().top
    );
  });
}

/** The target stays within one CSS pixel of the offset it had. */
export async function expectBodyOffsetKept(target: Locator, offset: number) {
  await expect
    .poll(async () => Math.abs((await bodyOffset(target)) - offset))
    .toBeLessThanOrEqual(1);
}

/**
 * The element a reader sees at the usable body top, and its distance from
 * that top. Checks that late content keeps a reader's place compare the
 * distance before and after; the body's scroll offset may change.
 */
export async function readingPlace(body: Locator) {
  const anchor = await body.evaluateHandle((element) => {
    const box = element.getBoundingClientRect();
    const padding =
      Number.parseFloat(getComputedStyle(element).scrollPaddingBlockStart) || 0;
    const hit = element.ownerDocument.elementFromPoint(
      box.left + box.width / 2,
      box.top + padding + 2,
    );
    if (!(hit instanceof HTMLElement) || !element.contains(hit))
      throw new Error("No element at the usable inspector body top");
    return hit;
  });
  const measure = () =>
    anchor.evaluate((element) => {
      const body = element.closest<HTMLElement>("[data-inspector-scroll-body]");
      if (!body) throw new Error("The reading place left the inspector body");
      const padding =
        Number.parseFloat(getComputedStyle(body).scrollPaddingBlockStart) || 0;
      return (
        element.getBoundingClientRect().top -
        (body.getBoundingClientRect().top + padding)
      );
    });
  return { measure, offset: await measure() };
}

/** The focused element, wherever it is, keeps its offset and stays visible. */
export async function expectFocusedPlaceKept(page: Page, offset: number) {
  const focused = page.locator(":focus");
  await expectBodyOffsetKept(focused, offset);
  await expect
    .poll(() =>
      focused.evaluate((element) => {
        const body = element.closest("[data-inspector-scroll-body]");
        if (!body) return false;
        const box = body.getBoundingClientRect();
        const target = element.getBoundingClientRect();
        return target.top >= box.top - 1 && target.bottom <= box.bottom + 1;
      }),
    )
    .toBe(true);
}

/**
 * Requests matched by `matches` wait until `release` is called after each
 * `hold`. Each `hold` gates only the requests that start after it.
 */
export async function installHeldRequests(
  page: Page,
  matches: (url: URL) => boolean,
) {
  let release = () => {};
  let gate = Promise.resolve();
  await installOwnedRoute(page, matches, async (route) => {
    await gate;
    await route.continue().catch(() => undefined);
  });
  return {
    hold: () => {
      gate = new Promise<void>((resolve) => {
        release = resolve;
      });
    },
    release: () => release(),
  };
}

const pressTurnPath = "/__e2e/inspector-press-turn";

/**
 * A pointer resting on `control`, pressed and released through the protocol:
 * Playwright's mouse actions first evaluate in the page, which would wait for
 * a held turn to end.
 */
async function pointerOn(page: Page, control: Locator) {
  await control.hover();
  const box = await control.boundingBox();
  if (!box) throw new Error("The pressed control has no box");
  const point = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  const protocol = await page.context().newCDPSession(page);
  return {
    detach: () => protocol.detach(),
    mouse: (type: "mousePressed" | "mouseReleased") =>
      protocol.send("Input.dispatchMouseEvent", {
        type,
        ...point,
        button: "left",
        buttons: type === "mousePressed" ? 1 : 0,
        clickCount: 1,
      }),
  };
}

/**
 * Presses `control` and releases it in the turn in which the inspector body
 * first holds `settledText`, before a frame can pass. `settle` starts that
 * change once the press is down. Returns whether the release was queued
 * behind that turn; a caller expects true before judging the click.
 *
 * The turn stays open on synchronous requests until the release is queued,
 * because a held turn reports itself only through the network.
 */
export async function releasePressAsBodySettles(
  page: Page,
  control: Locator,
  settledText: string,
  settle: () => void,
) {
  const { detach, mouse } = await pointerOn(page, control);
  let released = false;
  const route = await installOwnedRoute(
    page,
    (url) => url.pathname === pressTurnPath,
    async (held) => {
      if (!released) {
        released = true;
        // The page acknowledges the release only after its turn ends.
        void mouse("mouseReleased").catch(() => undefined);
      }
      await held.fulfill({ status: 204 });
    },
  );
  const turn = await control.evaluateHandle(
    (element, { path, text }) => {
      const body = element.closest("[data-inspector-scroll-body]");
      if (!body) throw new Error("The control is outside the inspector body");
      const state = { ended: false, queued: false };
      const scheduling = (
        navigator as Navigator & {
          scheduling?: { isInputPending(): boolean };
        }
      ).scheduling;
      const observer = new MutationObserver(() => {
        if (!body.textContent?.includes(text)) return;
        observer.disconnect();
        for (let attempt = 0; attempt < 50 && !state.queued; attempt += 1) {
          const request = new XMLHttpRequest();
          request.open("GET", path, false);
          request.send();
          state.queued = scheduling?.isInputPending() === true;
        }
        state.ended = true;
      });
      observer.observe(body, {
        characterData: true,
        childList: true,
        subtree: true,
      });
      return state;
    },
    { path: pressTurnPath, text: settledText },
  );
  await mouse("mousePressed");
  settle();
  await expect.poll(() => turn.evaluate((state) => state.ended)).toBe(true);
  const queued = await turn.evaluate((state) => state.queued);
  await route.dispose();
  await detach();
  return queued;
}

/**
 * Counts the writes the page makes to its document while it dispatches the
 * next `type` event that `act` causes: attributes set, text changed and nodes
 * added or removed, a write of the value already held included. Work the
 * event's listeners start renders inside the dispatch, so zero means the
 * event rendered nothing.
 */
export async function documentWritesInside(
  page: Page,
  type: "keydown" | "pointerdown",
  act: () => Promise<void>,
) {
  const heard = await page.evaluateHandle((eventType) => {
    const state = { inside: false, writes: null as number | null };
    let count = 0;
    // Records arrive at each microtask checkpoint, between listeners.
    const observer = new MutationObserver((records) => {
      if (state.inside) count += records.length;
    });
    observer.observe(document.body, {
      attributes: true,
      characterData: true,
      childList: true,
      subtree: true,
    });
    window.addEventListener(
      eventType,
      () => {
        observer.takeRecords();
        count = 0;
        state.inside = true;
      },
      { capture: true, once: true },
    );
    window.addEventListener(
      eventType,
      () => {
        state.writes = count + observer.takeRecords().length;
        state.inside = false;
        observer.disconnect();
      },
      { once: true },
    );
    return state;
  }, type);
  await act();
  await expect
    .poll(() => heard.evaluate((state) => state.writes))
    .not.toBeNull();
  return heard.evaluate((state) => state.writes);
}

/**
 * Presses `control` so that the page commits `settledText` to the inspector
 * body inside the press, after its pointer-down is heard and before focus
 * moves, then releases once the body holds that text. `respond` lets through
 * the response, to a path ending in `responsePath`, that the page answers
 * with that text. Returns whether the text arrived inside the press; a caller
 * expects true before judging the click.
 *
 * The press is queued in the turn that reads the response, which stays open
 * on synchronous requests until then. The page acts on the response in that
 * turn, and the browser handles queued input before the work the page
 * scheduled. The press must start a render of its own, as when it closes an
 * open menu: that render commits the waiting work with it. A press that
 * starts none leaves the work to the scheduler, and this returns false.
 */
export async function releasePressCommittingResponse(
  page: Page,
  control: Locator,
  settledText: string,
  responsePath: string,
  respond: () => void,
) {
  const { detach, mouse } = await pointerOn(page, control);
  let pressed = false;
  const route = await installOwnedRoute(
    page,
    (url) => url.pathname === pressTurnPath,
    async (held) => {
      if (!pressed) {
        pressed = true;
        // The page acknowledges the press only after its turn ends.
        void mouse("mousePressed").catch(() => undefined);
      }
      await held.fulfill({ status: 204 });
    },
  );
  const press = await control.evaluateHandle(
    (element, { path, response, text }) => {
      const body = element.closest("[data-inspector-scroll-body]");
      if (!body) throw new Error("The control is outside the inspector body");
      const state = {
        queued: false,
        settledAtPress: null as boolean | null,
        settledAtFocus: null as boolean | null,
      };
      const settled = () => body.textContent?.includes(text) === true;
      window.addEventListener(
        "pointerdown",
        () => {
          state.settledAtPress = settled();
        },
        { capture: true, once: true },
      );
      window.addEventListener(
        "mousedown",
        () => {
          state.settledAtFocus = settled();
        },
        { capture: true, once: true },
      );
      const scheduling = (
        navigator as Navigator & {
          scheduling?: { isInputPending(): boolean };
        }
      ).scheduling;
      const { json, text: readText } = Response.prototype;
      const holdTurn = () => {
        Response.prototype.json = json;
        Response.prototype.text = readText;
        for (let attempt = 0; attempt < 50 && !state.queued; attempt += 1) {
          const request = new XMLHttpRequest();
          request.open("GET", path, false);
          request.send();
          state.queued = scheduling?.isInputPending() === true;
        }
      };
      const held = <T>(read: (this: Response) => Promise<T>) =>
        async function (this: Response) {
          const value = await read.call(this);
          if (new URL(this.url).pathname.endsWith(response)) holdTurn();
          return value;
        };
      Response.prototype.json = held(json);
      Response.prototype.text = held(readText);
      return state;
    },
    { path: pressTurnPath, response: responsePath, text: settledText },
  );
  respond();
  await expect
    .poll(() => press.evaluate((state) => state.settledAtFocus))
    .not.toBeNull();
  await expect(
    control.locator("xpath=ancestor::*[@data-inspector-scroll-body]"),
  ).toContainText(settledText);
  await mouse("mouseReleased");
  const inside = await press.evaluate(
    (state) =>
      state.queued &&
      state.settledAtPress === false &&
      state.settledAtFocus === true,
  );
  await route.dispose();
  await detach();
  return inside;
}

/** The section the chooser label or the current section button names. */
async function indicatedSection(inspector: Locator) {
  const chooser = inspector.getByRole("button", { name: /^Sections: /u });
  const current = inspector
    .getByRole("navigation", { name: "Inspector sections", exact: true })
    .locator('[aria-current="location"]');
  const shown = await settledAlternative(
    chooser,
    current,
    "responsive_presentation",
  );
  const label = await (shown === "primary" ? chooser : current).innerText();
  return label.trim().replace(/^Sections: /u, "");
}

/**
 * The section indicator agrees with what the body shows (Design §12.7): the
 * current section spans the usable body top, or the body is at its end with
 * the current heading in view. A body without overflow is not judged, since
 * explicit activation there keeps its destination while passive selection
 * would choose the first section. Returns a reason when they disagree.
 */
async function indicatorMismatch(inspector: Locator) {
  const name = await indicatedSection(inspector);
  return inspector
    .locator("[data-inspector-scroll-body]")
    .evaluate((body, current) => {
      if (body.scrollHeight <= body.clientHeight + 1) return null;
      const heading = [
        ...body.querySelectorAll<HTMLElement>(
          "[data-inspector-section-heading]",
        ),
      ].find((candidate) => candidate.textContent?.trim() === current);
      if (!heading) return `${current} is current but has no heading`;
      const section = heading.closest("section") ?? heading;
      const box = body.getBoundingClientRect();
      const padding =
        Number.parseFloat(getComputedStyle(body).scrollPaddingBlockStart) || 0;
      const top = box.top + padding;
      const span = section.getBoundingClientRect();
      if (span.top <= top + 1 && span.bottom > top + 1) return null;
      const end = body.scrollTop + body.clientHeight >= body.scrollHeight - 1;
      const title = heading.getBoundingClientRect();
      if (end && title.top >= box.top - 1 && title.bottom <= box.bottom + 1)
        return null;
      return `${current} is current but spans ${Math.round(
        span.top - top,
      )} to ${Math.round(span.bottom - top)} px from the usable body top`;
    }, name);
}

export async function expectSectionIndicatorMatchesBody(inspector: Locator) {
  await expect.poll(() => indicatorMismatch(inspector)).toBeNull();
}

/**
 * Presses a command inside a scrollport nested in the inspector body, adds
 * content above the command inside that scrollport while the press lasts,
 * and releases. Reports what the release met and what scrolled.
 *
 * `beside` is an element in the inspector body. No inspector region has a
 * command below arriving content in a nested scrollport today, so the check
 * adds the scrollport before `beside` and removes it again. The owner of the
 * reading position reads only the document, so it treats it as its own.
 */
export async function pressAsNestedContentArrives(page: Page, beside: Locator) {
  const arriving = 96;
  const probe = await beside.evaluateHandle((element) => {
    const body = element.closest<HTMLElement>("[data-inspector-scroll-body]");
    if (!body) throw new Error("The element is outside the inspector body");
    const port = document.createElement("div");
    port.style.cssText =
      "max-block-size: 120px; overflow: auto; overscroll-behavior: contain;";
    const lead = document.createElement("div");
    lead.style.blockSize = "40px";
    const command = document.createElement("button");
    command.type = "button";
    command.textContent = "Nested command";
    const tail = document.createElement("div");
    tail.style.blockSize = "240px";
    port.append(lead, command, tail);
    element.before(port);
    const state = { body, clicks: 0, command, port };
    command.addEventListener("click", () => {
      state.clicks += 1;
    });
    return state;
  });
  try {
    // The body hears of this scroll in a later frame. A press that began
    // before then would end at that scroll event, as it does at a reader's.
    await probe.evaluate(
      ({ port }) =>
        new Promise<void>((settled) => {
          port.scrollIntoView({ block: "center" });
          requestAnimationFrame(() => requestAnimationFrame(() => settled()));
        }),
    );
    const point = await probe.evaluate(({ command }) => {
      const box = command.getBoundingClientRect();
      const at = { x: box.left + box.width / 2, y: box.top + box.height / 2 };
      if (document.elementFromPoint(at.x, at.y) !== command)
        throw new Error("The nested command is not where a press can reach it");
      return at;
    });
    await page.mouse.move(point.x, point.y);
    await page.mouse.down();
    const pressed = await probe.evaluate(({ body, port }) => ({
      body: body.scrollTop,
      port: port.scrollTop,
    }));
    await probe.evaluate(({ port }, blockSize) => {
      const arrived = document.createElement("div");
      arrived.style.blockSize = `${blockSize}px`;
      port.prepend(arrived);
    }, arriving);
    const met = await probe.evaluate(
      ({ body, command, port }, { x, y }) => ({
        body: body.scrollTop,
        port: port.scrollTop,
        underPointer: document.elementFromPoint(x, y) === command,
      }),
      point,
    );
    await page.mouse.up();
    return {
      arriving,
      bodyMoved: met.body - pressed.body,
      clicks: await probe.evaluate((state) => state.clicks),
      portMoved: met.port - pressed.port,
      underPointer: met.underPointer,
    };
  } finally {
    await probe.evaluate(({ port }) => port.remove());
    await probe.dispose();
  }
}
