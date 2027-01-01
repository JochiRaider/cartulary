import { inflateSync } from "node:zlib";
import {
  type CartularyControlFamily,
  type CartularyDesignTokenVarName,
  cartularyControlAttributes,
  cartularyControlTones,
  cartularyDesignTokenVars,
  cartularyFileChooserAttribute,
  cartularyPicturePartAttributes,
  cartularyPicturePartKinds,
  deploymentAdminTestId,
  workbookColumnsMenuTriggerTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { DeploymentAdministration } from "./pages/deploymentAdministration";
import { createIncident } from "./support/incidents/fixtures";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { tokenColour } from "./support/workbook/presentationGeometry";

type Paint = { readonly background: string; readonly color: string };

/** The computed colour of a token, or of no paint at all. */
const colour = (name: CartularyDesignTokenVarName | "transparent") =>
  name === "transparent" ? "rgba(0, 0, 0, 0)" : tokenColour(name);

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
    conflict: chip("--ct-colors-surface-2", "--ct-colors-semantic-conflict"),
  },
};

// A picture part is a native button off the families. Its kind's cue says
// what the pointer changes: a fill, under the pointer and under a press, or
// an outline under the pointer, which stays while a press begins a drag.
type PicturePartKind = keyof typeof cartularyPicturePartKinds;
const pictureParts: {
  readonly [Kind in PicturePartKind]: (typeof cartularyPicturePartKinds)[Kind]["cue"] extends "fill"
    ? { readonly rest: Paint; readonly hover: string; readonly pressed: string }
    : { readonly rest: Paint; readonly outline: string };
} = {
  thumbnail: {
    rest: { background: colour("transparent"), color: "inherit" },
    hover: colour("--ct-component-menu-item-hoverBackgroundColor"),
    pressed: colour("--ct-component-menu-item-pressedBackgroundColor"),
  },
  marker: {
    rest: paint("--ct-colors-surface-1", "--ct-colors-semantic-caution"),
    hover: colour("--ct-component-button-secondary-hoverBackgroundColor"),
    pressed: colour("--ct-component-button-secondary-pressedBackgroundColor"),
  },
  region: {
    rest: { background: colour("transparent"), color: "inherit" },
    outline: `1px dashed ${colour("--ct-colors-canvas")}`,
  },
  image_part: {
    rest: { background: colour("transparent"), color: "inherit" },
    outline: `1px dashed ${colour("--ct-colors-accent")}`,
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
      family,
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
  // A command that waits for its own request exposes both (Design §12.3).
  ["waiting", 'aria-busy="true" aria-disabled="true"'],
] as const;
// Only these two families have a `loading` row in Design §12.2.
const loadingRows: {
  readonly [Family in CartularyControlFamily]?: Paint;
} = {
  button: paint("--ct-colors-surface-2", "--ct-colors-ink-muted"),
  icon_button: paint("transparent", "--ct-colors-ink-muted"),
};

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
    fixture.innerHTML = `${markup}<div style="display:flex;gap:8px"><button type="button" data-state="icon_button.selected" data-ct-control="icon_button" data-ct-tone="default" aria-pressed="true">s</button>${["primary", "secondary", "quiet", "ghost", "danger"].map((tone) => `<button type="button" data-state="button.selected.${tone}" data-ct-control="button" data-ct-tone="${tone}" aria-pressed="true">selected</button><button type="button" data-state="button.selected.${tone}.disabled" data-ct-control="button" data-ct-tone="${tone}" aria-pressed="true" disabled>blocked</button>`).join("")}<button type="button" data-state="tab.selected" data-ct-control="tab" data-ct-tone="default" role="tab" aria-selected="true">selected</button>${["aria-selected", "aria-checked", "aria-pressed", "aria-current"].map((chosen) => `<button type="button" data-state="tab.disabled.${chosen}" data-ct-control="tab" data-ct-tone="default" ${chosen}="true" disabled>blocked</button>`).join("")}</div>`;
    document.body.append(fixture);
  }, html);
  await page.evaluate((attribute) => {
    const row = document.createElement("div");
    row.style.cssText = "display:flex;gap:8px;align-items:center";
    for (const state of ["file_chooser", "file_chooser.disabled"]) {
      const chooser = document.createElement("input");
      chooser.type = "file";
      chooser.dataset.state = state;
      chooser.setAttribute(attribute, "");
      chooser.setAttribute("aria-label", state);
      chooser.disabled = state.endsWith(".disabled");
      row.append(chooser);
    }
    document.querySelector("[data-control-state-fixture]")?.append(row);
  }, cartularyFileChooserAttribute);
  await page.evaluate(
    (parts) => {
      const row = document.createElement("div");
      row.style.cssText = "display:flex;gap:12px;align-items:center";
      for (const [kind, attributes, blocked] of parts) {
        const part = document.createElement("button");
        part.type = "button";
        part.dataset.state = `picture.${kind}${blocked ? ".disabled" : ""}`;
        for (const [name, value] of Object.entries(attributes))
          part.setAttribute(name, value);
        if (blocked) part.setAttribute("aria-disabled", "true");
        part.textContent = kind;
        // A part's surface gives it its box.
        part.style.cssText = "inline-size:96px;block-size:28px";
        row.append(part);
      }
      document.querySelector("[data-control-state-fixture]")?.append(row);
    },
    (Object.keys(pictureParts) as PicturePartKind[]).flatMap((kind) =>
      [false, true].map(
        (blocked) =>
          [kind, cartularyPicturePartAttributes(kind), blocked] as const,
      ),
    ),
  );
}

/**
 * The colour of one screen pixel. A file chooser's button is drawn by the
 * browser inside the native input, so no script can read its computed style.
 */
async function pixel(page: Page, x: number, y: number) {
  const png = await page.screenshot({ clip: { x, y, width: 1, height: 1 } });
  const chunks: Buffer[] = [];
  for (let offset = 8; offset < png.length; ) {
    const length = png.readUInt32BE(offset);
    if (png.toString("latin1", offset + 4, offset + 8) === "IDAT")
      chunks.push(png.subarray(offset + 8, offset + 8 + length));
    offset += 12 + length;
  }
  // The first row's first pixel has no neighbour to be filtered against.
  const row = inflateSync(Buffer.concat(chunks));
  return `rgb(${row[1]}, ${row[2]}, ${row[3]})`;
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
  await viewportSettlesAt(page, { width: 1280, height: 900 });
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

  for (const { id, family, expected } of controls) {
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

    // Waiting wins over unavailable where the family can wait, and its marker
    // is drawn. Another family has no such row and stays unavailable.
    const waits = loadingRows[family];
    const state = (name: string) =>
      control(page, `${id}.${name}`).evaluate((element) => {
        const style = getComputedStyle(element);
        return {
          background: style.backgroundColor,
          color: style.color,
          cursor: style.cursor,
          marker: getComputedStyle(element, "::before").content !== "none",
        };
      });
    const unavailable = await state("aria-disabled");
    expect(unavailable, `${id} unavailable`).toMatchObject({
      color: colour("--ct-colors-ink-subtle"),
      cursor: "not-allowed",
      marker: false,
    });
    expect(await state("waiting"), `${id} waiting`).toEqual(
      waits === undefined
        ? unavailable
        : { ...waits, cursor: "progress", marker: true },
    );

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
  // A toggle button that is on is `button.selected`, whatever its tone: the
  // same fill with a hairline, and the disabled paint when it is blocked.
  const border = (id: string) =>
    control(page, id).evaluate((element) => {
      const style = getComputedStyle(element);
      return `${style.borderTopWidth} ${style.borderTopStyle} ${style.borderTopColor}`;
    });
  for (const tone of cartularyControlTones.button) {
    const selected = `button.selected.${tone}`;
    await expect
      .poll(() => shown(page, selected), selected)
      .toEqual(selectedRest);
    expect(await border(selected), `${selected} border`).toBe(
      `1px solid ${colour("--ct-colors-hairline")}`,
    );
    await point(page, selected, (state) =>
      expect
        .poll(() => shown(page, selected), `${selected} ${state}`)
        .toEqual(selectedPointer),
    );
    expect(
      await shown(page, `${selected}.disabled`),
      `${selected}.disabled`,
    ).toEqual(await shown(page, `button.${tone}.disabled`));
  }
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

  // Every kind of picture part shows its cue under the pointer, a blocked
  // one shows none, and the fixture's ink is the part's own.
  const fixtureInk = await page
    .locator("[data-control-state-fixture]")
    .evaluate((element) => getComputedStyle(element).color);
  const outline = (id: string) =>
    control(page, id).evaluate((element) => {
      const style = getComputedStyle(element);
      return style.outlineStyle === "none"
        ? "none"
        : `${style.outlineWidth} ${style.outlineStyle} ${style.outlineColor}`;
    });
  expect(Object.keys(pictureParts).sort()).toEqual(
    Object.keys(cartularyPicturePartKinds).sort(),
  );
  for (const kind of Object.keys(pictureParts) as PicturePartKind[]) {
    const id = `picture.${kind}`;
    const expected = pictureParts[kind];
    const rest = {
      background: expected.rest.background,
      color:
        expected.rest.color === "inherit" ? fixtureInk : expected.rest.color,
    };
    await expect.poll(() => shown(page, id), id).toEqual(rest);
    expect(await outline(id), `${id} rest`).toBe("none");
    expect(cartularyPicturePartKinds[kind].cue, id).toBe(
      "outline" in expected ? "outline" : "fill",
    );
    await point(page, id, async (state) => {
      if ("outline" in expected) {
        await expect
          .poll(() => outline(id), `${id} ${state}`)
          .toBe(expected.outline);
        expect(await shown(page, id), `${id} ${state}`).toEqual(rest);
      } else {
        expect(expected.hover, `${id} hover`).not.toBe(rest.background);
        expect(expected.pressed, `${id} pressed`).not.toBe(expected.hover);
        await expect
          .poll(() => shown(page, id), `${id} ${state}`)
          .toEqual({
            background: state === "hover" ? expected.hover : expected.pressed,
            color: rest.color,
          });
      }
    });
    await expect.poll(() => shown(page, id), id).toEqual(rest);
    expect(await outline(id), `${id} rest again`).toBe("none");
    const twin = `${id}.disabled`;
    await point(page, twin, async (state) => {
      await page.waitForTimeout(200);
      expect(await shown(page, twin), `${twin} ${state}`).toEqual(rest);
      expect(await outline(twin), `${twin} ${state}`).toBe("none");
    });
  }

  // A blocked control takes the disabled paint even when it is the chosen
  // one, and keeps its indicator. A tab is chosen by aria-selected or
  // aria-current. One that says it is checked or pressed is a toggle in the
  // wrong family, and the layer draws no indicator for it.
  for (const [chosen, indicator] of [
    ["aria-selected", accent],
    ["aria-checked", "2px solid rgba(0, 0, 0, 0)"],
    ["aria-pressed", "2px solid rgba(0, 0, 0, 0)"],
    ["aria-current", accent],
  ] as const) {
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
      `disabled tab that says ${chosen}: indicator`,
    ).toBe(indicator);
  }

  // A file chooser's button is the secondary button, in every pointer
  // state. The pointer leaves the button before the press ends, so no
  // system dialog opens.
  for (const id of ["file_chooser", "file_chooser.disabled"]) {
    const box = await control(page, id).boundingBox();
    if (!box) throw new Error(`${id} is not rendered`);
    const at = {
      x: Math.round(box.x) + 4,
      y: Math.round(box.y + box.height / 2),
    };
    const face = () => pixel(page, at.x, at.y);
    const rest = id.endsWith(".disabled")
      ? colour("--ct-colors-surface-2")
      : contract.button.secondary.rest.background;
    await expect.poll(face, `${id} rest`).toBe(rest);
    await page.mouse.move(at.x, at.y);
    await expect
      .poll(face, `${id} hover`)
      .toBe(
        id.endsWith(".disabled")
          ? rest
          : contract.button.secondary.hover.background,
      );
    await page.mouse.down();
    await expect
      .poll(face, `${id} pressed`)
      .toBe(
        id.endsWith(".disabled")
          ? rest
          : contract.button.secondary.pressed.background,
      );
    await page.mouse.move(4, 4);
    await page.mouse.up();
    await expect.poll(face, `${id} rest again`).toBe(rest);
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

test("A control shows its focus ring after a key and none after a pointer press, in the workbook and in deployment administration", async ({
  page,
}) => {
  const ring = `2px solid ${colour("--ct-colors-hairline-focus")}`;
  const outline = (target: Locator) =>
    target.evaluate((element) => {
      const style = getComputedStyle(element);
      return style.outlineStyle === "none"
        ? "none"
        : `${style.outlineWidth} ${style.outlineStyle} ${style.outlineColor}`;
    });
  // A press that leaves before its release gives focus and runs no command.
  const pressOnly = async (target: Locator) => {
    await target.scrollIntoViewIfNeeded();
    const box = await target.boundingBox();
    if (!box) throw new Error("the control is not rendered");
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await page.mouse.down();
    await page.mouse.move(1, 1);
    await page.mouse.up();
    await expect(target).toBeFocused();
  };
  const byKey = async (target: Locator) => {
    await page.keyboard.press("Shift+Tab");
    await expect(target).not.toBeFocused();
    await page.keyboard.press("Tab");
    await expect(target).toBeFocused();
  };
  const expectRingByKeyOnly = async (name: string, target: Locator) => {
    await pressOnly(target);
    expect(await outline(target), `${name} after a press`).toBe("none");
    await byKey(target);
    expect(await outline(target), `${name} after a key`).toBe(ring);
  };

  await viewportSettlesAt(page, { width: 1280, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("FOCUS-RING"),
    "Focus ring by key and by pointer",
  );
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${timelineViewSchemaId}`,
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expectRingByKeyOnly(
    "a workbook command",
    page.getByTestId(workbookColumnsMenuTriggerTestId(timelineViewSchemaId)),
  );

  // A focused place that is no control of the layer takes the same ring from
  // the one rule beside the layer's.
  await page.evaluate(() => {
    const places = document.createElement("section");
    places.setAttribute("aria-label", "Places outside the layer");
    places.style.cssText =
      "position:fixed;inset-block-start:0;inset-inline-start:0;z-index:2147483000;display:grid;gap:12px;padding:16px;background:var(--ct-colors-surface-1)";
    places.innerHTML =
      '<button type="button">before</button><a href="#place">link</a><details><summary>summary</summary></details><div role="region" aria-label="scrollport" tabindex="0">region</div>';
    document.querySelector("main.cartulary-shell")?.append(places);
  });
  const places = page.getByRole("region", { name: "Places outside the layer" });
  await expectRingByKeyOnly("a link", places.getByRole("link"));
  await expectRingByKeyOnly("a summary", places.locator("summary"));
  await expectRingByKeyOnly(
    "a region",
    places.getByRole("region", { name: "scrollport" }),
  );

  const administration = new DeploymentAdministration(page);
  await page.goto("/deployment-administration");
  await administration.selectPanel("deployment-users");
  await expectRingByKeyOnly(
    "an administration command",
    page.getByTestId(deploymentAdminTestId("create-user")),
  );
});
