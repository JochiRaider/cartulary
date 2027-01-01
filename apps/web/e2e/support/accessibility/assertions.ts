// biome-ignore lint/correctness/noUndeclaredDependencies: the workspace root pins the browser accessibility engine used by the Make-owned harness.
import AxeBuilder from "@axe-core/playwright";
import { authTestId } from "@cartulary/ui-contracts";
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
  await expectFieldsOnControlLayer(page);
  await expectCommandPaintFromControlLayer(page);
  await expectDefaultControlBlockSize(page);
}

/**
 * The control layer paints every command: no stylesheet of a surface states
 * a colour, a border or an opacity for the buttons under it. Each shown
 * command is compared with a twin of the same family, tone and state that
 * stands outside every surface's scope. `boxAndFace` compares the corners
 * and the typeface too, for a surface whose commands are all ordinary ones:
 * elsewhere a command can be its surface's title, a record's name or the
 * inset mark of a field.
 */
export async function expectCommandPaintFromControlLayer(
  page: Page,
  { boxAndFace = false }: { readonly boxAndFace?: boolean } = {},
) {
  await expect
    .poll(
      () =>
        page.evaluate((withBoxAndFace) => {
          const sides = ["Top", "Right", "Bottom", "Left"] as const;
          const properties = [
            "backgroundColor",
            "color",
            "cursor",
            "opacity",
            ...(withBoxAndFace
              ? (["fontFamily", "fontWeight", "borderTopLeftRadius"] as const)
              : []),
            ...sides.flatMap((side) =>
              (["Color", "Style", "Width"] as const).map(
                (part) => `border${side}${part}` as const,
              ),
            ),
          ] as const;
          const found: string[] = [];
          for (const element of document.querySelectorAll<HTMLElement>(
            '[data-ct-control="button"], [data-ct-control="icon_button"]',
          )) {
            const box = element.getBoundingClientRect();
            const style = getComputedStyle(element);
            // A pointer or a focus changes the paint of one of the two only.
            if (
              box.width <= 1 ||
              box.height <= 1 ||
              style.visibility === "hidden" ||
              element.matches(":hover, :active, :focus")
            )
              continue;
            const twin = document.createElement(element.tagName);
            for (const { name, value } of element.attributes)
              if (
                name.startsWith("data-ct-") ||
                name.startsWith("aria-") ||
                name === "disabled"
              )
                twin.setAttribute(name, value);
            document.body.append(twin);
            const expected = getComputedStyle(twin);
            for (const property of properties)
              if (style[property] !== expected[property])
                found.push(
                  `"${(element.getAttribute("aria-label") ?? element.textContent ?? "").trim().slice(0, 40)}" ${property}: ${style[property]}, not ${expected[property]}`,
                );
            twin.remove();
          }
          return found;
        }, boxAndFace),
      { message: "commands painted by the control layer alone" },
    )
    .toEqual([]);
}

/**
 * The heights Design states for controls (`D-AC-116`). A button that keeps
 * a padded component's padding is at least 32 CSS px high (§12.4). A field
 * of one line is 32 CSS px high, and a select that lists its options shows
 * the rows its size names (§12.5). On the Authentication pages a field of
 * one line and a primary or secondary button are 44 CSS px high (§4.5).
 */
export async function expectDefaultControlBlockSize(page: Page) {
  const findings = await page.evaluate((authenticationShell) => {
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
    const named = (element: Element) =>
      `${element.tagName.toLowerCase()} "${(
        element.getAttribute("aria-label") ??
        (element instanceof HTMLInputElement ||
        element instanceof HTMLSelectElement
          ? element.labels?.[0]?.textContent
          : element.textContent) ??
        element.id
      )
        .trim()
        .slice(0, 40)}"`;
    const onAuthenticationPage = (element: Element) =>
      element.closest(`[data-testid="${authenticationShell}"]`) !== null;
    const found: string[] = [];
    for (const element of document.querySelectorAll(
      'input[data-ct-field="field"], select[data-ct-field="field"]',
    )) {
      if (!shown(element)) continue;
      // A select lists its options when it has `multiple` or a `size`
      // above one, and a browser shows four rows of one without a size.
      if (
        element instanceof HTMLSelectElement &&
        (element.multiple || element.size > 1)
      ) {
        const rows = element.size > 0 ? element.size : 4;
        const row = element.options[0]?.getBoundingClientRect().height ?? 0;
        if (row > 0 && element.clientHeight + 1 < rows * row)
          found.push(`${named(element)} lists ${rows} rows and shows fewer`);
        continue;
      }
      const expected = onAuthenticationPage(element) ? "44px" : "32px";
      const { blockSize } = getComputedStyle(element);
      if (blockSize !== expected)
        found.push(`${named(element)} is ${blockSize} high, not ${expected}`);
    }
    // The block padding the layer gives a button of this tone. A command
    // with a box of its own, as one inside a grid cell has, states another.
    const paddedBeside = (element: Element) => {
      const tone = element.getAttribute("data-ct-tone");
      const probe = document.createElement("span");
      probe.style.padding = `var(--ct-component-button-${tone === "ghost" ? "secondary" : tone}-padding)`;
      element.after(probe);
      const { paddingBlockStart, paddingBlockEnd } = getComputedStyle(probe);
      probe.remove();
      return [paddingBlockStart, paddingBlockEnd].join(" ");
    };
    for (const element of document.querySelectorAll(
      '[data-ct-control="button"]:is([data-ct-tone="primary"], [data-ct-tone="secondary"], [data-ct-tone="ghost"], [data-ct-tone="danger"])',
    )) {
      if (!shown(element)) continue;
      const { blockSize, paddingBlockStart, paddingBlockEnd } =
        getComputedStyle(element);
      const tone = element.getAttribute("data-ct-tone");
      if (
        onAuthenticationPage(element) &&
        (tone === "primary" || tone === "secondary")
      ) {
        if (blockSize !== "44px")
          found.push(`${named(element)} is ${blockSize} high, not 44px`);
        continue;
      }
      if (
        element.getAttribute("data-ct-size") !== "compact" &&
        [paddingBlockStart, paddingBlockEnd].join(" ") ===
          paddedBeside(element) &&
        !(Number.parseFloat(blockSize) >= 32)
      )
        found.push(`${named(element)} is ${blockSize} high, under 32px`);
    }
    return found;
  }, authTestId("shell"));
  expect(findings, "controls at the heights Design states").toEqual([]);
}

/**
 * A text field, a multiline field and a select are parts of the control
 * layer (Design §12.1), and so are a checkbox, a radio button and a file
 * chooser. A field of the layer that is in none of its other states paints
 * the `text_input` default row of Design §12.2 in the default interface
 * type: no stylesheet of a surface repaints it. An editor that takes its box
 * from a grid cell or the slide canvas is named by the layer and not
 * compared.
 */
export async function expectFieldsOnControlLayer(page: Page) {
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
    const sides = ["Top", "Right", "Bottom", "Left"] as const;
    const properties = [
      "backgroundColor",
      "color",
      "fontFamily",
      "fontSize",
      ...sides.flatMap((side) =>
        (["Color", "Style", "Width"] as const).map(
          (part) => `border${side}${part}` as const,
        ),
      ),
    ] as const;
    // What an element that states the default row draws beside the field.
    const expectedBeside = (element: Element) => {
      const probe = document.createElement("span");
      probe.style.backgroundColor =
        "var(--ct-component-text-input-backgroundColor)";
      probe.style.color = "var(--ct-component-text-input-textColor)";
      probe.style.border = "var(--ct-component-text-input-border)";
      probe.style.fontFamily = "var(--ct-typography-ui-fontFamily)";
      probe.style.fontSize = "var(--ct-typography-ui-fontSize)";
      element.after(probe);
      const style = getComputedStyle(probe);
      const expected = Object.fromEntries(
        properties.map((property) => [property, style[property]]),
      );
      probe.remove();
      return expected;
    };
    const named = (
      element: HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement,
    ) =>
      `${element.tagName.toLowerCase()} "${(
        element.getAttribute("aria-label") ??
        element.labels?.[0]?.textContent ??
        element.id
      )
        .trim()
        .slice(0, 40)}"`;
    const found: string[] = [];
    for (const element of document.querySelectorAll<
      HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
    >("input, select, textarea")) {
      const type = element instanceof HTMLInputElement ? element.type : "";
      if (type === "hidden" || !shown(element)) continue;
      const attribute =
        type === "checkbox" || type === "radio"
          ? "data-ct-choice"
          : type === "file"
            ? "data-ct-file-chooser"
            : "data-ct-field";
      if (!element.hasAttribute(attribute)) {
        found.push(`${named(element)} is outside the control layer`);
        continue;
      }
      if (
        element.getAttribute("data-ct-field") !== "field" ||
        element.matches(
          ':focus, :disabled, [aria-disabled="true"], [aria-invalid="true"], [readonly], [aria-readonly="true"], [data-ct-dirty]',
        )
      )
        continue;
      const style = getComputedStyle(element);
      for (const [property, value] of Object.entries(expectedBeside(element)))
        if (style[property as (typeof properties)[number]] !== value)
          found.push(
            `${named(element)} ${property}: ${style[property as (typeof properties)[number]]}, not ${value}`,
          );
    }
    return found;
  });
  expect(findings, "fields and choices on the control layer").toEqual([]);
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
