import { readFileSync } from "node:fs";
import { cartularyReportBuilderTypingContract as contract } from "@cartulary/ui-contracts";
import type { Page } from "@playwright/test";
import { authHeadersForStorageState } from "../auth/storageState";
import { apiBase } from "../runtime/configuration";
import { publicHttpOperation } from "../transport/publicHttpOperationClient";
import { atJsonOrigin } from "../transport/publicJsonClient";
import { parseFixtureRuntimeBundle } from "./runtimeBundle";

export const reportDeckProfileId = "report_deck_60_snapshot_v1";

const padded = (number: number) => String(number).padStart(2, "0");
/** The typed slide's identities, as the fixture's deck names them. */
export const typedSlide = {
  slideId: `slide_${padded(contract.workload.typed_slide)}`,
  textBlockId: `text_${padded(contract.workload.typed_slide)}`,
};

/** The fixture's one analyst, from its private runtime bundle. */
export function reportDeckAccount() {
  const fixtureProfileId = process.env.CARTULARY_FIXTURE_PROFILE_ID;
  const snapshotKey = process.env.CARTULARY_FIXTURE_SNAPSHOT_KEY ?? "";
  const runtimePath = process.env.CARTULARY_PERFORMANCE_FIXTURE_RUNTIME_BUNDLE;
  if (fixtureProfileId !== reportDeckProfileId || !runtimePath)
    throw new Error(
      "Report builder typing requires its admitted private fixture",
    );
  const runtime = parseFixtureRuntimeBundle(readFileSync(runtimePath, "utf8"), {
    fixtureProfileId,
    snapshotKey,
    credentialSetId: "foreground_analysts",
    accountCount: contract.fixture.analyst_sessions,
  });
  const account = runtime.accounts[0];
  if (!account) throw new Error("Report builder typing analyst is missing");
  return account;
}

/** The fixture's incident and its one deck, checked against the contract. */
export async function prepareReportDeckSnapshot(page: Page) {
  const headers = authHeadersForStorageState(
    await page.context().storageState(),
  );
  const request = atJsonOrigin(page.request, apiBase);
  const key = `AC693-PERF-${contract.fixture.seed}`;
  const incidents = await publicHttpOperation({
    operationID: "listVisibleIncidents",
    request,
    headers,
    query: { limit: 100, search: key },
  });
  if (!incidents.ok)
    throw new Error("Report builder typing incident is inaccessible");
  const matches = incidents.payload.data.incidents.filter(
    (incident) => incident.incident_key === key,
  );
  const incidentId = matches[0]?.incident_id;
  if (matches.length !== 1 || !incidentId)
    throw new Error("Report builder typing incident identity is ambiguous");
  const decks = await publicHttpOperation({
    operationID: "listReportCompositions",
    request,
    headers,
    pathParameters: { incident_id: incidentId },
  });
  if (!decks.ok)
    throw new Error("Report builder typing decks are inaccessible");
  const listed = decks.payload.data.composition_resources;
  const compositionId = listed[0]?.composition_id;
  if (
    listed.length !== 1 ||
    !compositionId ||
    listed[0]?.title !== contract.fixture.deck_title ||
    listed[0]?.draft_version !== 1 ||
    listed[0]?.retired_at !== null
  )
    throw new Error("Report builder typing requires the fixture's one deck");
  const deck = await publicHttpOperation({
    operationID: "getReportComposition",
    request,
    headers,
    pathParameters: { incident_id: incidentId, composition_id: compositionId },
  });
  if (!deck.ok) throw new Error("Report builder typing deck is unreadable");
  const slides = deck.payload.data.document.slides;
  const slide = slides[contract.workload.typed_slide - 1];
  const text = slide?.rows
    .flatMap((row) => row.columns)
    .flatMap((column) => column.blocks)
    .find((block) => block.block_id === typedSlide.textBlockId);
  if (
    slides.length !== contract.fixture.slides ||
    slide?.slide_id !== typedSlide.slideId ||
    text?.kind !== "text" ||
    !text.text
  )
    throw new Error("Report builder typing deck differs from its fixture");
  // The fixture's text is one bulleted list of plain items, which the
  // builder's text box shows as one "- " line for each item.
  const [list, ...others] = text.text.content;
  if (list?.kind !== "list" || list.ordered || others.length > 0)
    throw new Error("Report builder typing deck differs from its fixture");
  const initialText = list.items
    .map((item) => "- " + item.content.map((part) => part.text).join(""))
    .join("\n");
  return { incidentId, compositionId, initialText };
}
