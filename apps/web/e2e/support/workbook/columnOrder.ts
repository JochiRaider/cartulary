import { expect, type Locator } from "@playwright/test";

/**
 * Moves one column to the first or last place in an open Columns menu. The
 * menu lists every column in layout order, and a column's move button is
 * disabled only at that edge, so the settled order gives the exact number of
 * moves.
 */
export async function moveColumnToEdge(
  menu: Locator,
  label: string,
  direction: "earlier" | "later",
) {
  const move = menu.getByRole("button", {
    name: `Move ${label} ${direction}`,
    exact: true,
  });
  await expect(move).toBeVisible();
  const order = await menu
    .getByRole("button", { name: /^Move .+ earlier$/u })
    .evaluateAll((buttons) =>
      buttons.map((button) => button.getAttribute("aria-label")),
    );
  const position = order.indexOf(`Move ${label} earlier`);
  expect(position).toBeGreaterThanOrEqual(0);
  const moves =
    direction === "earlier" ? position : order.length - 1 - position;
  for (let step = 0; step < moves; step += 1) await move.click();
  await expect(move).toBeDisabled();
}
