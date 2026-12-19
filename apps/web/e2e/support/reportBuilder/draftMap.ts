import {
  reportBuilderRecordTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { expect, type Page } from "@playwright/test";
import { expectSaveState, slideOnCanvas } from "./builder";
import type { BuilderCorpus } from "./corpus";
import { deckSchemaId, oneRowSlide, seedDeck } from "./decks";
import { expectations } from "./expectations";
import { seedIncident } from "./incidentSeed";

export async function seedMap(page: Page, corpus: BuilderCorpus) {
  const seed = await seedIncident(page, corpus, "identity", {
    events: expectations(corpus).map.selection,
  });
  const id = await seedDeck(page, seed.incidentId, {
    title: "Map briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [oneRowSlide("intro", "Intro", [{ width: 12, blocks: [] }])],
    },
  });
  return { ...seed, id };
}
export async function draftMap(
  page: Page,
  seed: Awaited<ReturnType<typeof seedMap>>,
  order: string[],
) {
  const control = (id: Parameters<typeof reportBuilderTestId>[0]) =>
    page.getByTestId(reportBuilderTestId(id));
  await control("incident-open").click();
  await expect(control("incident-results").getByRole("listitem")).toHaveCount(
    order.length,
  );
  for (const key of order)
    await page
      .getByTestId(reportBuilderRecordTestId(seed.record(key), "select"))
      .check();
  const draft = control("incident-draft-map");
  await expect(draft).toHaveText("Draft map (" + order.length + ")");
  await draft.click();
  await expect(draft).toHaveText("Draft map");
  await control("drawer-close").click();
  const canvas = slideOnCanvas(page);
  await expect(canvas.locator(".title")).toHaveText("Event map");
  await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
  const entries = canvas.locator(".text .list .item");
  await expect(entries).toHaveCount(order.length);
  const clipped = await entries.evaluateAll((nodes) =>
    nodes.flatMap((node) => {
      const body = node.closest(".body");
      if (!body) throw new Error("No slide body");
      const area = body.getBoundingClientRect();
      const bounds = node.getBoundingClientRect();
      return bounds.top < area.top ||
        bounds.bottom > area.bottom ||
        bounds.left < area.left ||
        bounds.right > area.right
        ? [node.textContent]
        : [];
    }),
  );
  expect(clipped, "Every numbered entry must fit inside the slide").toEqual([]);
  await expectSaveState(page, "saved", 30_000);
}
