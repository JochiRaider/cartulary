import {
  listReferenceFieldContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  type WorkbookWorkbench,
  WorkbookWorkbenchContext,
} from "../navigation/WorkbookWorkbenchContext";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import {
  inspectorRelatedRecords,
  WorkbookInspectorRelatedRecordOpen,
} from "./WorkbookInspectorRelatedRecordOpen";
import { WorkbookInspectorSavedDetails } from "./WorkbookInspectorSavedDetails";

afterEach(cleanup);

const first = "00000000-0000-4000-8000-0000000000a1";
const second = "00000000-0000-4000-8000-0000000000a2";

function workbench(open: WorkbookWorkbench["open"]): WorkbookWorkbench {
  return { open, inspectValue: null } as unknown as WorkbookWorkbench;
}

describe("related-record opening", () => {
  it("takes each related record's surface from its own reference and never from a label or a guess", () => {
    for (const reference of listReferenceFieldContracts()) {
      const admitted = reference.targetViewSchemaIds[0];
      if (reference.identityKind === "incident_member") {
        // A member is not a record: there is nothing to open.
        expect(inspectorRelatedRecords(reference, first)).toEqual([]);
        continue;
      }
      if (!admitted) throw new Error(`no target for ${reference.fieldKey}`);
      if (reference.kind === "direct") {
        expect(inspectorRelatedRecords(reference, first)).toEqual([
          {
            recordId: first,
            label: "linked record",
            viewSchemaId:
              reference.targetViewSchemaIds.length === 1 ? admitted : null,
          },
        ]);
        expect(inspectorRelatedRecords(reference, "A display label")).toEqual(
          [],
        );
        expect(inspectorRelatedRecords(reference, null)).toEqual([]);
        continue;
      }
      const member =
        reference.identityKind === "party" ? "party_id" : "linked_record_id";
      expect(
        inspectorRelatedRecords(reference, {
          items: [
            { [member]: first, display_text: "A", view_schema_id: admitted },
            {
              [member]: first,
              display_text: "Repeat",
              view_schema_id: admitted,
            },
            { [member]: second, display_text: "B" },
            { [member]: "not-an-id", display_text: "C" },
          ],
        }),
        `${reference.viewSchemaId}/${reference.fieldKey}`,
      ).toEqual([
        { recordId: first, label: "A", viewSchemaId: admitted },
        { recordId: second, label: "B", viewSchemaId: null },
      ]);
      // A surface the field does not admit is never trusted.
      expect(
        inspectorRelatedRecords(reference, {
          items: [
            {
              [member]: first,
              display_text: "A",
              view_schema_id: "cartulary.view.unknown.v1",
            },
          ],
        }),
      ).toEqual([{ recordId: first, label: "A", viewSchemaId: null }]);
    }
  });

  it("opens a related record on its own surface, with and without the Record destination, and reads nothing first", () => {
    const config = requireViewContract(
      "cartulary.view.hosts.v1",
    ).inspectorConfig;
    const parties = requireViewContract("cartulary.view.parties.v1");
    const open = vi.fn<WorkbookWorkbench["open"]>();
    const target = {
      recordId: first,
      label: "Party A",
      viewSchemaId: parties.viewSchemaId,
    };
    const view = render(
      <WorkbookWorkbenchContext.Provider value={workbench(open)}>
        <WorkbookInspectorRelatedRecordOpen config={config} target={target} />
      </WorkbookWorkbenchContext.Provider>,
    );
    expect(open).not.toHaveBeenCalled();
    fireEvent.click(
      screen.getByRole("button", {
        name: `Open Party A in ${parties.title}`,
      }),
    );
    expect(open).toHaveBeenLastCalledWith(
      {
        sheetRef: { kind: "view_schema", id: parties.viewSchemaId },
        recordId: first,
      },
      false,
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: `Open and inspect Party A in ${parties.title}`,
      }),
    );
    expect(open).toHaveBeenLastCalledWith(
      {
        sheetRef: { kind: "view_schema", id: parties.viewSchemaId },
        recordId: first,
      },
      true,
    );
    expect(open).toHaveBeenCalledTimes(2);
    view.unmount();

    // No surface: no control, and the text says so.
    const unavailable = render(
      <WorkbookWorkbenchContext.Provider value={workbench(open)}>
        <WorkbookInspectorRelatedRecordOpen
          config={config}
          target={{ ...target, viewSchemaId: null }}
        />
      </WorkbookWorkbenchContext.Provider>,
    );
    expect(screen.getByText("Party A: unavailable")).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
    unavailable.unmount();

    // Without the declared binding, or without a workbench, nothing renders.
    const undeclared = render(
      <WorkbookWorkbenchContext.Provider value={workbench(open)}>
        <WorkbookInspectorRelatedRecordOpen
          config={{
            ...config,
            featureGroups: config.featureGroups.filter(
              (group) => group.featureGroupKey !== "relationships.open_record",
            ),
          }}
          target={target}
        />
      </WorkbookWorkbenchContext.Provider>,
    );
    expect(undeclared.container.textContent).toBe("");
    undeclared.unmount();
    const detached = render(
      <WorkbookInspectorRelatedRecordOpen config={config} target={target} />,
    );
    expect(detached.container.textContent).toBe("");
  });

  it("offers the command beside every reference field that Details presents", () => {
    const open = vi.fn<WorkbookWorkbench["open"]>();
    let offered = 0;
    for (const reference of listReferenceFieldContracts()) {
      const admitted = reference.targetViewSchemaIds[0];
      const contract = requireViewContract(reference.viewSchemaId);
      const field = contract.fieldMap[reference.fieldKey];
      if (!field || !contract.fields.includes(field)) continue;
      const member =
        reference.identityKind === "party" ? "party_id" : "linked_record_id";
      const value =
        reference.kind === "direct"
          ? first
          : {
              items: [
                {
                  item_ref: "item-1",
                  [member]: first,
                  display_text: "Related A",
                  view_schema_id: admitted,
                },
              ],
            };
      const row: WorkbookQueryRow = {
        record_id: "selected-record",
        row_version: 1,
        cells: { [reference.fieldKey]: { value } },
      };
      const view = render(
        <WorkbookWorkbenchContext.Provider value={workbench(open)}>
          <WorkbookInspectorSavedDetails contract={contract} row={row} />
        </WorkbookWorkbenchContext.Provider>,
      );
      const related = view.container.querySelector(
        `[data-inspector-saved-field="${reference.fieldKey}"] [data-inspector-field-related]`,
      );
      const expected =
        reference.identityKind === "incident_member"
          ? 0
          : reference.kind === "collection" ||
              reference.targetViewSchemaIds.length === 1
            ? 2
            : 0;
      expect(
        related?.querySelectorAll("button").length ?? 0,
        `${reference.viewSchemaId}/${reference.fieldKey}`,
      ).toBe(expected);
      if (expected > 0) offered += 1;
      // A direct reference to several surfaces names none: it says so.
      if (
        reference.identityKind !== "incident_member" &&
        reference.kind === "direct" &&
        reference.targetViewSchemaIds.length !== 1
      )
        expect(
          related?.querySelector(
            '[data-inspector-related-record="unavailable"]',
          ),
        ).not.toBeNull();
      view.unmount();
    }
    expect(offered).toBeGreaterThan(0);
    expect(open).not.toHaveBeenCalled();
  });
});
