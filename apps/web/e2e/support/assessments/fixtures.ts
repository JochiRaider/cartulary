import {
  assessmentCreateControlTestId,
  gridRowTestId,
  gridSavedRowsSelector,
  gridShellTestId,
} from "@cartulary/ui-contracts";
import { assessmentsViewSchemaId } from "@cartulary/view-contracts";
import { expect, type Page } from "@playwright/test";
import { settledAlternative } from "../runtime/settledAlternative";
import { readWorkbookMutation } from "../workbook/query";

export async function createAssessmentViaUI(
  page: Page,
  options: {
    subjectRecordId: string;
    assessedAt: string;
    confidenceBand: string;
    rationale: string;
    state: string;
    supportRecordIds: string[];
  },
) {
  // The first call arrives with the create form attached; later calls arrive
  // after an accepted append cleared the draft and offer a fresh one.
  const startAnother = page.getByRole("button", {
    name: "Start another assessment",
    exact: true,
  });
  if (
    (await settledAlternative(
      startAnother,
      page.getByTestId(assessmentCreateControlTestId("subject")),
      "shared_step_entry",
    )) === "primary"
  )
    await startAnother.click();
  await page
    .getByTestId(assessmentCreateControlTestId("subject"))
    .locator(`input[type="radio"][value="${options.subjectRecordId}"]`)
    .check();
  await page
    .getByTestId(assessmentCreateControlTestId("state"))
    .selectOption(options.state);
  await page
    .getByTestId(assessmentCreateControlTestId("confidence-band"))
    .selectOption(options.confidenceBand);
  await page
    .getByTestId(assessmentCreateControlTestId("rationale"))
    .fill(options.rationale);
  await page
    .getByTestId(assessmentCreateControlTestId("assessed-at"))
    .fill(options.assessedAt);
  if (options.supportRecordIds.length > 0) {
    await page
      .getByRole("button", { name: "Choose support", exact: true })
      .click();
    await expect(
      page
        .getByTestId(assessmentCreateControlTestId("support-refs"))
        .getByRole("checkbox"),
    ).toHaveCount(options.supportRecordIds.length);
    for (const id of options.supportRecordIds)
      await page
        .getByTestId(assessmentCreateControlTestId("support-refs"))
        .locator(`input[type="checkbox"][value="${id}"]`)
        .check();
    await page
      .getByRole("button", { name: "Apply support selection", exact: true })
      .click();
  }
  const responsePromise = waitForAssessmentCreate(page);
  await page.getByTestId(assessmentCreateControlTestId("submit")).click();
  const envelope = await readWorkbookMutation(
    await responsePromise,
    "createViewRow",
  );
  await expect(
    page.getByTestId(
      gridRowTestId(assessmentsViewSchemaId, envelope.data.row.record_id),
    ),
  ).toBeVisible();
  return envelope.data.row;
}

export function waitForAssessmentCreate(page: Page) {
  return page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/views/${assessmentsViewSchemaId}/rows`),
  );
}

export async function expectAssessmentGridOrder(
  page: Page,
  expected: string[],
) {
  const grid = page.getByTestId(gridShellTestId(assessmentsViewSchemaId));
  await expect
    .poll(async () =>
      grid
        .locator(gridSavedRowsSelector())
        .evaluateAll((rows) =>
          rows.map((row) => row.getAttribute("data-grid-record-id") ?? ""),
        ),
    )
    .toEqual(expected);
}
