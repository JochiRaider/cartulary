import { relationshipChipTestId } from "@cartulary/ui-contracts";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import {
  type CollectionItem,
  timelineRelationshipChipPresentation,
} from "../timeline/models/workbookMentionChips";
import { WorkbookRelationshipChip } from "./WorkbookRelationshipChip";

it("WorkbookRelationshipChip preserves state details selectors and optional selection", () => {
  const inspect = vi.fn();
  const parentKeyDown = vi.fn();
  const item: CollectionItem = {
    entityMentionId: "source-mention",
    itemRef: "entity_mention:source-mention",
    entityType: "host",
    itemKind: "resolved_ref",
    rawText: "Raw alias Ω",
    displayText: "Canonical host",
    resolvedRecordId: "host-target",
    mentionRowVersion: 1,
    resolutionMethod: "auto_match",
    autoResolved: true,
    provenance: "auto_match",
    confidence: 100,
    matchedAliasText: "Raw alias Ω",
  };
  const automatic = timelineRelationshipChipPresentation({
    entityIndex: { "host-target": { label: "Canonical host" } },
    item,
    sourceRecordId: "source-row",
  });
  const manual = timelineRelationshipChipPresentation({
    entityIndex: {},
    item: {
      ...item,
      itemRef: "mention-manual",
      resolutionMethod: "explicit_resolve_route",
      autoResolved: false,
      provenance: "manual",
      confidence: null,
      matchedAliasText: null,
    },
    selected: true,
  });
  const unresolved = timelineRelationshipChipPresentation({
    entityIndex: {},
    item: {
      ...item,
      itemRef: "mention-unresolved",
      itemKind: "unresolved_mention",
      rawText: "  manual resolution é Ω  ",
      displayText: "unrelated display text",
      resolvedRecordId: null,
      resolutionMethod: null,
      autoResolved: false,
      provenance: null,
      confidence: null,
      matchedAliasText: null,
    },
  });
  expect(manual.state).toBe("resolved");
  expect(manual.resolution.method).toBe("manual");
  expect(automatic.source).toMatchObject({
    recordId: "source-row",
    fieldKey: "timeline.host_refs",
    kind: "entity_mention",
  });
  expect(unresolved.rawText).toBe("  manual resolution é Ω  ");
  render(
    <table>
      <tbody>
        <tr>
          <td onKeyDown={parentKeyDown}>
            <WorkbookRelationshipChip
              presentation={{ ...automatic, onSelect: inspect }}
            />
            <WorkbookRelationshipChip
              presentation={{ ...manual, onSelect: inspect }}
            />
            <WorkbookRelationshipChip presentation={unresolved} />
            <WorkbookRelationshipChip
              presentation={{
                ...unresolved,
                state: "dismissed",
                selectorIdentity: "dismissed",
              }}
            />
            <WorkbookRelationshipChip
              presentation={{
                ...manual,
                entityType: "identity",
                selectorIdentity: "identity",
              }}
            />
            {(["host", "identity"] as const).flatMap((entityType) =>
              [false, true].map((selected) => (
                <WorkbookRelationshipChip
                  key={`${entityType}:${selected}`}
                  presentation={{
                    ...unresolved,
                    entityType,
                    selected,
                    state: "dismissed",
                    selectorIdentity: `dismissed-${entityType}-${selected}`,
                    onSelect: inspect,
                  }}
                />
              )),
            )}
          </td>
        </tr>
      </tbody>
    </table>,
  );
  const autoChip = screen.getByRole("button", {
    name: "Auto-resolved host: Canonical host; matched Raw alias Ω",
  });
  expect(within(autoChip).getByText("auto").style.clipPath).toBe("");
  expect(
    screen
      .getByTestId(relationshipChipTestId("mention-unresolved"))
      .getAttribute("aria-label"),
  ).toBe("Unresolved host mention:   manual resolution é Ω  ");
  expect(
    screen
      .getByTestId(relationshipChipTestId("dismissed"))
      .getAttribute("aria-label"),
  ).toBe("Dismissed mention:   manual resolution é Ω  ");
  expect(
    screen.getByLabelText("Resolved identity: Canonical host"),
  ).toBeTruthy();
  const manualChip = screen.getByRole("button", {
    name: "Resolved host: Canonical host",
  });
  expect(manualChip.getAttribute("aria-pressed")).toBe("true");
  // The control layer paints the chip by its mention's state and marks the
  // selected one; the chip sets no paint of its own.
  expect(manualChip.getAttribute("data-ct-control")).toBe("chip");
  expect(manualChip.getAttribute("data-ct-tone")).toBe("resolved");
  expect(autoChip.getAttribute("data-ct-tone")).toBe("auto_resolved");
  expect(within(manualChip).queryByText("M")).toBeNull();
  expect(
    within(screen.getByTestId(relationshipChipTestId("dismissed"))).getByText(
      "dismissed",
    ),
  ).toBeTruthy();
  for (const entityType of ["host", "identity"] as const) {
    for (const selected of [false, true]) {
      const chip = screen.getByTestId(
        relationshipChipTestId(`dismissed-${entityType}-${selected}`),
      );
      expect(chip.getAttribute("aria-label")).toBe(
        `Dismissed mention: ${unresolved.rawText}`,
      );
      expect(chip.getAttribute("aria-pressed")).toBe(String(selected));
      expect(chip.getAttribute("data-ct-control")).toBe("chip");
      expect(chip.getAttribute("data-ct-tone")).toBe("dismissed");
      for (const paint of ["color", "background", "border", "boxShadow"])
        expect(chip.style.getPropertyValue(paint), paint).toBe("");
      const marker = within(chip).getByText("dismissed", { exact: true });
      expect(marker.getAttribute("aria-hidden")).toBe("true");
      expect(
        within(chip).getByText(unresolved.rawText.trim()).textContent,
      ).toBe(unresolved.rawText);
    }
  }
  fireEvent.click(autoChip);
  expect(inspect).toHaveBeenCalledTimes(1);
  for (const key of ["Enter", " ", "F2"]) fireEvent.keyDown(autoChip, { key });
  expect(parentKeyDown).not.toHaveBeenCalled();
  expect(inspect).toHaveBeenCalledTimes(1);
});
