import {
  type CartularyControlFamily,
  type CartularyDesignTokenVarName,
  cartularyControlAttributes,
  cartularyControlTones,
  cartularyDesignTokenVars,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";

type Paint = { readonly background: string; readonly color: string };

/** A token's value as a browser reports a computed colour. */
function colour(name: CartularyDesignTokenVarName | "transparent") {
  if (name === "transparent") return "rgba(0, 0, 0, 0)";
  const value: string = cartularyDesignTokenVars[name];
  if (value === "transparent") return "rgba(0, 0, 0, 0)";
  const hex = /^#([0-9A-F]{2})([0-9A-F]{2})([0-9A-F]{2})$/iu.exec(value);
  if (!hex) throw new Error(`${name} is not a colour: ${value}`);
  return `rgb(${hex
    .slice(1)
    .map((part) => Number.parseInt(part, 16))
    .join(", ")})`;
}

const paint = (
  background: CartularyDesignTokenVarName | "transparent",
  foreground: CartularyDesignTokenVarName,
): Paint => ({ background: colour(background), color: colour(foreground) });

// Design §12.2, written out here so the stylesheet is checked against the
// contract and not against itself. "Inherited" foregrounds repeat the rest.
const quiet = {
  rest: paint(
    "--ct-component-button-quiet-backgroundColor",
    "--ct-component-button-quiet-textColor",
  ),
  hover: paint(
    "--ct-component-button-quiet-hoverBackgroundColor",
    "--ct-component-button-quiet-hoverTextColor",
  ),
  pressed: paint(
    "--ct-component-button-quiet-pressedBackgroundColor",
    "--ct-component-button-quiet-hoverTextColor",
  ),
};
// An action-bearing chip of any tone takes the secondary button's pointer
// states; its tone is its rest paint.
const chip = (
  background: CartularyDesignTokenVarName | "transparent",
  foreground: CartularyDesignTokenVarName,
) => ({
  rest: paint(background, foreground),
  hover: paint(
    "--ct-component-button-secondary-hoverBackgroundColor",
    "--ct-colors-ink",
  ),
  pressed: paint(
    "--ct-component-button-secondary-pressedBackgroundColor",
    "--ct-colors-ink",
  ),
});
const destructive = (rest: Paint) => ({
  rest,
  hover: {
    background: colour("--ct-component-button-danger-hoverBackgroundColor"),
    color: rest.color,
  },
  pressed: paint(
    "--ct-component-button-danger-pressedBackgroundColor",
    "--ct-component-button-danger-pressedTextColor",
  ),
});
const contract: {
  readonly [Family in CartularyControlFamily]: Record<
    (typeof cartularyControlTones)[Family][number],
    { readonly rest: Paint; readonly hover: Paint; readonly pressed: Paint }
  >;
} = {
  button: {
    primary: {
      rest: paint(
        "--ct-component-button-primary-backgroundColor",
        "--ct-component-button-primary-textColor",
      ),
      hover: paint(
        "--ct-component-button-primary-hoverBackgroundColor",
        "--ct-component-button-primary-textColor",
      ),
      pressed: paint(
        "--ct-component-button-primary-pressedBackgroundColor",
        "--ct-component-button-primary-textColor",
      ),
    },
    secondary: {
      rest: paint(
        "--ct-component-button-secondary-backgroundColor",
        "--ct-component-button-secondary-textColor",
      ),
      hover: paint(
        "--ct-component-button-secondary-hoverBackgroundColor",
        "--ct-colors-ink",
      ),
      pressed: paint(
        "--ct-component-button-secondary-pressedBackgroundColor",
        "--ct-colors-ink",
      ),
    },
    quiet,
    ghost: { ...quiet, rest: paint("transparent", "--ct-colors-ink-muted") },
    danger: destructive(
      paint(
        "--ct-component-button-danger-backgroundColor",
        "--ct-component-button-danger-textColor",
      ),
    ),
  },
  icon_button: {
    default: { ...quiet, rest: paint("transparent", "--ct-colors-ink-muted") },
    danger: destructive(
      paint("transparent", "--ct-colors-semantic-destructive"),
    ),
  },
  tab: {
    default: {
      rest: paint("transparent", "--ct-component-tab-textColor"),
      hover: paint(
        "--ct-component-tab-hoverBackgroundColor",
        "--ct-component-tab-selectedTextColor",
      ),
      pressed: paint(
        "--ct-component-tab-pressedBackgroundColor",
        "--ct-component-tab-selectedTextColor",
      ),
    },
  },
  menu_item: {
    default: {
      rest: paint("transparent", "--ct-colors-ink"),
      hover: paint(
        "--ct-component-menu-item-hoverBackgroundColor",
        "--ct-colors-ink",
      ),
      pressed: paint(
        "--ct-component-menu-item-pressedBackgroundColor",
        "--ct-colors-ink",
      ),
    },
    destructive: destructive(
      paint("transparent", "--ct-colors-semantic-destructive"),
    ),
  },
  chip: {
    neutral: chip(
      "--ct-component-chip-backgroundColor",
      "--ct-component-chip-textColor",
    ),
    unresolved: chip(
      "--ct-component-chip-backgroundColor",
      "--ct-component-chip-textColor",
    ),
    resolved: chip("--ct-component-chip-backgroundColor", "--ct-colors-ink"),
    auto_resolved: chip(
      "--ct-component-chip-backgroundColor",
      "--ct-colors-ink",
    ),
    dismissed: chip("transparent", "--ct-colors-ink-muted"),
  },
};

const families = Object.keys(cartularyControlTones) as CartularyControlFamily[];
type ControlContract = (typeof contract.tab)["default"];
const controls = families.flatMap((family) =>
  cartularyControlTones[family].map((tone) => {
    const expected = (
      contract[family] as Record<string, ControlContract | undefined>
    )[tone];
    if (!expected) throw new Error(`No contract for ${family}.${tone}`);
    return {
      id: `${family}.${tone}`,
      attributes: Object.entries(cartularyControlAttributes(family, tone))
        .map(([name, value]) => `${name}="${value}"`)
        .join(" "),
      expected,
    };
  }),
);
const blocked = [
  ["disabled", "disabled"],
  ["aria-disabled", 'aria-disabled="true"'],
  ["loading", 'aria-busy="true"'],
] as const;

async function mountControls(page: Page) {
  const html = controls
    .map(
      ({ id, attributes }) =>
        `<div style="display:flex;gap:8px;align-items:center">${[
          `<button type="button" data-state="${id}" ${attributes}>${id}</button>`,
          ...blocked.map(
            ([name, state]) =>
              `<button type="button" data-state="${id}.${name}" ${attributes} ${state}>${name}</button>`,
          ),
        ].join("")}</div>`,
    )
    .join("");
  await page.evaluate((markup) => {
    const fixture = document.createElement("section");
    fixture.setAttribute("aria-label", "Control state fixture");
    fixture.dataset.controlStateFixture = "true";
    fixture.style.cssText =
      "position:fixed;inset:0;z-index:2147483000;display:grid;gap:6px;align-content:start;justify-items:start;padding:16px;background:var(--ct-colors-surface-1)";
    fixture.innerHTML = `${markup}<div style="display:flex;gap:8px"><button type="button" data-state="icon_button.selected" data-ct-control="icon_button" data-ct-tone="default" aria-pressed="true">s</button><button type="button" data-state="tab.selected" data-ct-control="tab" data-ct-tone="default" role="tab" aria-selected="true">selected</button>${["aria-selected", "aria-checked", "aria-pressed", "aria-current"].map((chosen) => `<button type="button" data-state="tab.disabled.${chosen}" data-ct-control="tab" data-ct-tone="default" ${chosen}="true" disabled>blocked</button>`).join("")}</div>`;
    document.body.append(fixture);
  }, html);
}

const control = (page: Page, id: string) =>
  page.locator(`[data-control-state-fixture] [data-state="${id}"]`);

async function shown(page: Page, id: string): Promise<Paint> {
  return control(page, id).evaluate((element) => {
    const style = getComputedStyle(element);
    return { background: style.backgroundColor, color: style.color };
  });
}

/** Hovers and then presses a control, calling back in each state. */
async function point(
  page: Page,
  id: string,
  check: (state: "hover" | "pressed") => Promise<void>,
) {
  const box = await control(page, id).boundingBox();
  if (!box) throw new Error(`${id} is not rendered`);
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await check("hover");
  await page.mouse.down();
  await check("pressed");
  await page.mouse.up();
  // Park the pointer on the fixture's padding, clear of every control.
  await page.mouse.move(4, 4);
}

test("Every control family and tone takes its hover and pressed paint from the tokens under real pointer input, and blocked controls take neither", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("CONTROL-STATES"),
    "Control layer pointer states",
  );
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${timelineViewSchemaId}`,
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  expect(
    await page.evaluate(() => matchMedia("(hover: hover)").matches),
    "the browser reports an input that can hover",
  ).toBe(true);
  await mountControls(page);
  await page.mouse.move(4, 4);

  for (const { id, expected } of controls) {
    await expect.poll(() => shown(page, id), id).toEqual(expected.rest);
    // Each pointer state differs from rest, in background or in foreground.
    expect(expected.hover, `${id} hover`).not.toEqual(expected.rest);
    expect(expected.pressed, `${id} pressed`).not.toEqual(expected.hover);
    await point(page, id, (state) =>
      expect
        .poll(() => shown(page, id), `${id} ${state}`)
        .toEqual(expected[state]),
    );
    await expect.poll(() => shown(page, id), id).toEqual(expected.rest);

    for (const [name] of blocked) {
      const twin = `${id}.${name}`;
      const rest = await shown(page, twin);
      await point(page, twin, async (state) => {
        // A full transition could have run by now, had one started.
        await page.waitForTimeout(200);
        expect(await shown(page, twin), `${twin} ${state}`).toEqual(rest);
      });
    }
  }

  // A selected control rests on the hover fill and takes the next one.
  const selectedRest = paint("--ct-colors-surface-3", "--ct-colors-ink");
  const selectedPointer = paint("--ct-colors-surface-4", "--ct-colors-ink");
  await expect
    .poll(() => shown(page, "icon_button.selected"))
    .toEqual(selectedRest);
  await point(page, "icon_button.selected", (state) =>
    expect
      .poll(() => shown(page, "icon_button.selected"), state)
      .toEqual(selectedPointer),
  );
  // A selected tab keeps its indicator under the pointer.
  const indicator = () =>
    control(page, "tab.selected").evaluate((element) => {
      const style = getComputedStyle(element);
      return `${style.borderBlockEndWidth} ${style.borderBlockEndStyle} ${style.borderBlockEndColor}`;
    });
  const accent = `2px solid ${colour("--ct-colors-accent")}`;
  expect(cartularyDesignTokenVars["--ct-component-tab-selectedIndicator"]).toBe(
    `2px solid ${cartularyDesignTokenVars["--ct-colors-accent"]}`,
  );
  await expect.poll(indicator).toBe(accent);
  await expect
    .poll(() => shown(page, "tab.selected"))
    .toEqual(paint("transparent", "--ct-component-tab-selectedTextColor"));
  await point(page, "tab.selected", async (state) => {
    await expect
      .poll(() => shown(page, "tab.selected"), state)
      .toEqual(contract.tab.default[state]);
    expect(await indicator()).toBe(accent);
  });

  // A blocked control takes the disabled paint even when it is the chosen
  // one, by whichever attribute it is chosen, and keeps its indicator.
  for (const chosen of [
    "aria-selected",
    "aria-checked",
    "aria-pressed",
    "aria-current",
  ]) {
    const blockedTab = `tab.disabled.${chosen}`;
    expect(
      await shown(page, blockedTab),
      `disabled tab chosen by ${chosen}`,
    ).toEqual(paint("transparent", "--ct-colors-ink-subtle"));
    expect(
      await control(page, blockedTab).evaluate((element) => {
        const style = getComputedStyle(element);
        return `${style.borderBlockEndWidth} ${style.borderBlockEndStyle} ${style.borderBlockEndColor}`;
      }),
      `disabled tab chosen by ${chosen}: indicator`,
    ).toBe(accent);
  }

  // Paint moves over the fast duration, and under reduced motion over no
  // more than the reduced maximum.
  const motion = () =>
    control(page, "button.primary").evaluate((element) => {
      const style = getComputedStyle(element);
      return {
        property: style.transitionProperty,
        milliseconds: Number.parseFloat(style.transitionDuration) * 1000,
        easing: style.transitionTimingFunction,
      };
    });
  const milliseconds = (name: CartularyDesignTokenVarName) =>
    Number.parseFloat(cartularyDesignTokenVars[name]);
  expect(await motion()).toEqual({
    property: "background-color, border-color, color",
    milliseconds: milliseconds("--ct-motion-duration-fast"),
    easing: cartularyDesignTokenVars["--ct-motion-easing-standard"],
  });
  await page.emulateMedia({ reducedMotion: "reduce" });
  const reduced = (await motion()).milliseconds;
  expect(reduced).toBeGreaterThan(0);
  expect(reduced).toBeLessThanOrEqual(
    milliseconds("--ct-motion-duration-reduced-max"),
  );
});
