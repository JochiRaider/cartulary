// biome-ignore lint/correctness/noUndeclaredDependencies: the workspace root pins the browser accessibility engine used by the Make-owned harness.
import AxeBuilder from "@axe-core/playwright";
import { expect, type Locator, type Page } from "@playwright/test";

export async function expectNamedControl(
  locator: Locator,
  name: string | RegExp,
) {
  await expect(locator).toHaveCount(1);
  await expect(locator).toBeVisible();
  await expect(locator).toHaveAccessibleName(name);
}

/**
 * A panel that closes has the shell's one header: a second-level title that
 * starts on the edge of the content under it, and one icon button named for
 * the panel it closes.
 */
export async function expectPanelHeader(
  panel: Locator,
  body: Locator,
  closeName: string,
) {
  const title = panel.locator("header").first().getByRole("heading", {
    level: 2,
  });
  await expect(title).toBeVisible();
  const close = panel.locator("header").first().getByRole("button");
  await expect(close).toHaveCount(1);
  await expect(close).toHaveAccessibleName(closeName);
  await expect(close).toHaveText("");
  await expect(close.locator("svg")).toHaveCount(1);
  const titleEdge = await title.evaluate(
    (node) => node.getBoundingClientRect().left,
  );
  const bodyEdge = await body.evaluate((node) => {
    const style = getComputedStyle(node);
    return (
      node.getBoundingClientRect().left +
      Number.parseFloat(style.borderLeftWidth) +
      Number.parseFloat(style.paddingLeft)
    );
  });
  expect(
    Math.abs(titleEdge - bodyEdge),
    `the title of "${closeName}" starts on its content's edge`,
  ).toBeLessThan(0.5);
}

export async function expectAllInteractiveControlsNamed(page: Page) {
  // Disabled controls still communicate a product action and require names.
  const controls = page.locator(
    'button:visible, a[href]:visible, input:not([type="hidden"]):visible, select:visible, textarea:visible, [role="button"]:visible',
  );
  await expect(controls.first()).toBeVisible();
  for (const control of await controls.all()) {
    // Pointer-only affordances (for example column resize grips) may be
    // explicitly absent from the accessibility tree, but must not receive
    // keyboard focus. Required named targets use expectNamedControl directly.
    if (
      await control.evaluate(
        (element) => element.closest('[aria-hidden="true"]') !== null,
      )
    ) {
      await expect(control).toHaveJSProperty("tabIndex", -1);
      await expect(control).not.toBeFocused();
    } else {
      await expect(control).toHaveAccessibleName(/\S/);
    }
  }
  const audit = await new AxeBuilder({ page })
    .withRules([
      "aria-hidden-focus",
      "button-name",
      "input-button-name",
      "label",
      "link-name",
      "select-name",
    ])
    .analyze();
  expect(audit.violations).toEqual([]);
  await expectFieldNamesOnControlLayer(page);
}

/**
 * The label of a text field or a select, and the legend of a group, take
 * their type from the control layer (Design §12.5): compact metadata in the
 * muted ink, or the commands' type for a label in a row of commands. A
 * `label` that also holds its field carries the layer's attribute on the part
 * that holds its text. Checkboxes, radios and file choosers are not text
 * fields, and the headings of a menu's groups are not legends of fields.
 */
export async function expectFieldNamesOnControlLayer(page: Page) {
  const findings = await page.evaluate(() => {
    const shown = (element: Element) => {
      const box = element.getBoundingClientRect();
      const style = getComputedStyle(element);
      return (
        box.width > 1 &&
        box.height > 1 &&
        style.visibility !== "hidden" &&
        style.display !== "none"
      );
    };
    const properties = [
      "fontFamily",
      "fontSize",
      "fontWeight",
      "lineHeight",
      "letterSpacing",
    ] as const;
    // What an element that states the role's type draws beside the part. A
    // reader's text spacing, which a test applies to the page or to one
    // region of it, reaches both alike.
    const roles = {
      field: { name: "compact-metadata", ink: "--ct-colors-ink-muted" },
      command: { name: "button", ink: null },
    } as const;
    const expectedBeside = (element: Element, row: keyof typeof roles) => {
      const { name, ink } = roles[row];
      const probe = document.createElement("span");
      for (const property of properties)
        probe.style.setProperty(
          property.replace(/[A-Z]/gu, (letter) => `-${letter.toLowerCase()}`),
          `var(--ct-typography-${name}-${property})`,
        );
      if (ink !== null) probe.style.color = `var(${ink})`;
      element.after(probe);
      const style = getComputedStyle(probe);
      const expected = {
        ...Object.fromEntries(
          properties.map((property) => [property, style[property]]),
        ),
        ...(ink === null ? {} : { color: style.color }),
      } as Record<string, string>;
      probe.remove();
      return expected;
    };
    const found: string[] = [];
    // A label whose words are all hidden from sight has no type to take.
    const namesInSight = (label: Element, field: Element) => {
      const texts = document.createTreeWalker(label, NodeFilter.SHOW_TEXT);
      for (let node = texts.nextNode(); node; node = texts.nextNode()) {
        const holder = node.parentElement;
        if (
          node.textContent?.trim() &&
          holder !== null &&
          !field.contains(node) &&
          shown(holder)
        )
          return true;
      }
      return false;
    };
    const compare = (element: Element, row: keyof typeof roles) => {
      const expected = expectedBeside(element, row);
      const style = getComputedStyle(element) as unknown as Record<
        string,
        string
      >;
      for (const [property, value] of Object.entries(expected))
        if (style[property] !== value)
          found.push(
            `"${element.textContent?.trim().slice(0, 40)}" ${property}: ${style[property]}, not ${value}`,
          );
    };
    const fields = document.querySelectorAll<
      HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
    >(
      'input:not([type="checkbox"], [type="radio"], [type="file"], [type="hidden"], [type="button"], [type="submit"], [type="range"], [type="color"]), select, textarea',
    );
    const seen = new Set<Element>();
    for (const field of fields)
      for (const label of field.labels ?? []) {
        if (seen.has(label)) continue;
        seen.add(label);
        const part = label.matches("[data-ct-field-label]")
          ? label
          : label.querySelector("[data-ct-field-label]");
        if (part === null) {
          if (namesInSight(label, field))
            found.push(
              `"${label.textContent?.trim().slice(0, 40)}" is a label outside the control layer`,
            );
          continue;
        }
        if (!shown(part)) continue;
        compare(
          part,
          part.getAttribute("data-ct-field-label") === "command"
            ? "command"
            : "field",
        );
      }
    for (const legend of document.querySelectorAll("fieldset > legend")) {
      if (!shown(legend) || legend.closest('[role="menu"]') !== null) continue;
      if (legend.parentElement?.hasAttribute("data-ct-field-group") !== true)
        found.push(
          `"${legend.textContent?.trim().slice(0, 40)}" is the legend of a group outside the control layer`,
        );
      else compare(legend, "field");
    }
    return found;
  });
  expect(findings, "field labels and legends on the control layer").toEqual([]);
}

export async function expectFocusContrast(locator: Locator) {
  await expect(locator).toHaveCount(1);
  await withContrastTarget(locator, async (selector) => {
    const checks = await collectContrastChecks(locator.page(), [
      { id: "focused-control", selector, kind: "focus" },
    ]);
    expect(checks.filter((check) => check.result !== "pass")).toEqual([]);
  });
}

import { collectContrastChecks, withContrastTarget } from "./contrast";
