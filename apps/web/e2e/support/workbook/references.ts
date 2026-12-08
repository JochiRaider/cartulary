import { genericCreateFieldTestId } from "@cartulary/ui-contracts";
import { listViewContracts } from "@cartulary/view-contracts";
import { expect, type Locator, type Page } from "@playwright/test";
import { settledAlternative } from "../runtime/settledAlternative";

function createFieldLabel(testId: string) {
  return listViewContracts()
    .flatMap((contract) => contract.fields)
    .find((field) => genericCreateFieldTestId(field.fieldKey) === testId)
    ?.label;
}

export async function openReferenceCandidates(
  page: Page,
  testId: string,
  referenceView?: string,
) {
  const label =
    createFieldLabel(testId) ??
    (await page.getByTestId(testId).getAttribute("aria-label"))?.replace(
      / value$/u,
      "",
    );
  if (!label) throw new Error(`Missing reference label for ${testId}`);
  const name = `Choose ${label.toLowerCase()}`;
  const picker = page
    .getByRole("region", { name, exact: true })
    .or(page.getByRole("dialog", { name, exact: true }));
  // Details and create-related workflows can expose the same field label.
  // The discovery action belonging to this exact raw control is the named
  // button in its nearest ancestor that has one; it reports whether its
  // picker is open. Callers may arrive with that picker already open.
  const trigger = page
    .getByTestId(testId)
    .locator("xpath=ancestor::*")
    .filter({ has: page.getByRole("button", { name, exact: true }) })
    .last()
    .getByRole("button", { name, exact: true, expanded: false });
  if (
    (await settledAlternative(picker, trigger, "shared_step_entry")) ===
    "alternative"
  )
    await trigger.click();
  await expect(picker).toBeVisible();
  if (referenceView) {
    // A field whose references span several surfaces offers a surface
    // chooser; a single-surface picker already reads that surface.
    const chooser = page.getByRole("combobox", {
      name: "Reference surface",
      exact: true,
    });
    const surface = picker.locator(chooser);
    if (
      (await settledAlternative(
        surface,
        picker.filter({ hasNot: chooser }),
        "shared_step_entry",
      )) === "primary"
    )
      await surface.selectOption(referenceView);
  }
  const names = [label, `${label} candidates`];
  const candidates = names
    .map((name) =>
      picker
        .getByRole("combobox", { name, exact: true })
        .or(picker.getByRole("listbox", { name, exact: true }))
        .or(picker.getByRole("group", { name, exact: true })),
    )
    .reduce((left, right) => left.or(right));
  return { picker, candidates };
}

export async function selectReferenceCandidates(
  page: Page,
  testId: string,
  recordIds: string | readonly string[],
  referenceView?: string,
) {
  const { picker, candidates } = await openReferenceCandidates(
    page,
    testId,
    referenceView,
  );
  const values: string[] = [];
  for (const recordId of typeof recordIds === "string"
    ? [recordIds]
    : recordIds) {
    const option = candidates.locator(
      `option[value="${recordId}"], option[value$=":${recordId}"], input[type="checkbox"][value="${recordId}"], input[type="checkbox"][value$=":${recordId}"], input[type="radio"][value="${recordId}"]`,
    );
    await expect(option).toHaveCount(1);
    const value = await option.getAttribute("value");
    if (value === null)
      throw new Error(`Missing candidate identity for ${recordId}`);
    values.push(value);
  }
  await activateCandidateIdentities(candidates, values);
  await picker
    .getByRole("button", { name: /^(Apply references|Use selection)$/u })
    .click();
  await expect(picker).toBeHidden();
}

/** Native activation of explicit controls; selection authority remains in the product. */
export async function activateCandidateIdentities(
  candidates: Locator,
  identities: string | readonly string[],
) {
  const ids = typeof identities === "string" ? [identities] : identities;
  if (await candidates.evaluate((element) => element.tagName === "SELECT")) {
    await candidates.selectOption([...ids]);
    return;
  }
  // Candidate loading is asynchronous, and the list says so. Wait for it
  // before reading what is checked: on a list that has not loaded, an empty
  // snapshot looks like "nothing to clear".
  await expect(candidates).not.toHaveAttribute("aria-busy", "true");
  if (!ids.length) {
    await expect(
      candidates.getByRole("radio"),
      "Clear single-target candidates through the owning selected summary.",
    ).toHaveCount(0);
    const checked = await candidates
      .getByRole("checkbox", { checked: true })
      .evaluateAll((inputs) =>
        inputs.map((input) => (input as HTMLInputElement).value),
      );
    for (const id of checked)
      await candidates
        .locator(`input[type="checkbox"][value="${id}"]`)
        .uncheck();
    return;
  }
  const controls = ids.map((id) =>
    candidates.locator(
      `input:is([type="radio"], [type="checkbox"])[value="${id}"]`,
    ),
  );
  // Candidate loading is asynchronous. Resolve each requested control before
  // deciding cardinality; an empty snapshot does not imply checkbox semantics.
  const types = await Promise.all(
    controls.map((control) => control.getAttribute("type")),
  );
  if (ids.length !== 1 && types.includes("radio"))
    throw new Error("Single-target candidates require one explicit identity.");
  for (const control of controls) await control.check();
}
