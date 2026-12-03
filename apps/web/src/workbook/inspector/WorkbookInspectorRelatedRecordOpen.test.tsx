import {
  isRecordReferenceField,
  listReferenceFieldContracts,
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  type WorkbookWorkbench,
  WorkbookWorkbenchContext,
} from "../navigation/WorkbookWorkbenchContext";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import { WorkbookInspectorCommandSubject } from "./presentation/WorkbookInspectorCommandSubject";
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
    const hosts = "cartulary.view.hosts.v1";
    const collection = { directReferenceContractId: null };
    for (const contract of listViewContracts())
      for (const field of contract.fields) {
        const name = `${contract.viewSchemaId}/${field.fieldKey}`;
        if (!isRecordReferenceField(field)) {
          // A plain field and a member reference name no record, whatever
          // the cell carries.
          if (
            field.directReferenceContractId !== null ||
            field.readKind === "text"
          )
            expect(
              inspectorRelatedRecords(field, {
                value: first,
                display_text: "A",
                view_schema_id: hosts,
              }),
              name,
            ).toEqual([]);
          continue;
        }
        // A single record reference: the cell supplies label and surface.
        expect(
          inspectorRelatedRecords(field, {
            value: first,
            display_text: "WS-01",
            view_schema_id: hosts,
          }),
          name,
        ).toEqual([{ recordId: first, label: "WS-01", viewSchemaId: hosts }]);
        // Without a surface the record is named and cannot be opened.
        expect(inspectorRelatedRecords(field, { value: first }), name).toEqual([
          { recordId: first, label: "linked record", viewSchemaId: null },
        ]);
        // A surface this client holds no contract for is never trusted.
        expect(
          inspectorRelatedRecords(field, {
            value: first,
            display_text: "WS-01",
            view_schema_id: "cartulary.view.unknown.v1",
          }),
          name,
        ).toEqual([{ recordId: first, label: "WS-01", viewSchemaId: null }]);
        for (const value of ["A display label", null, undefined])
          expect(inspectorRelatedRecords(field, { value }), name).toEqual([]);
        expect(inspectorRelatedRecords(field, undefined), name).toEqual([]);
      }
    // The record-reference fields are exactly the five Core 01 names.
    expect(
      listViewContracts()
        .flatMap((contract) =>
          contract.fields
            .filter(isRecordReferenceField)
            .map((field) => field.fieldKey),
        )
        .sort(),
    ).toEqual([
      "assessment.subject_ref",
      "evidence.collector_party_id",
      "evidence.source_party_id",
      "task.decision_record_id",
      "task.requester_party_id",
    ]);
    // A collection: each item supplies its own identifier and surface.
    for (const member of ["linked_record_id", "party_id"]) {
      expect(
        inspectorRelatedRecords(collection, {
          value: {
            items: [
              { [member]: first, display_text: "A", view_schema_id: hosts },
              {
                [member]: first,
                display_text: "Repeat",
                view_schema_id: hosts,
              },
              { [member]: second, display_text: "B" },
              { [member]: "not-an-id", display_text: "C" },
              {
                [member]: "00000000-0000-4000-8000-0000000000a3",
                display_text: "D",
                view_schema_id: "cartulary.view.unknown.v1",
              },
            ],
          },
        }),
        member,
      ).toEqual([
        { recordId: first, label: "A", viewSchemaId: hosts },
        { recordId: second, label: "B", viewSchemaId: null },
        {
          recordId: "00000000-0000-4000-8000-0000000000a3",
          label: "D",
          viewSchemaId: null,
        },
      ]);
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
    // The inspected record anchors the Return origin of the navigation.
    const inspected = {
      kind: "live" as const,
      recordId: second,
      rowVersion: 1,
      viewSchemaId: config.viewSchemaId,
      label: "Host B",
      surfaceLabel: "Hosts",
    };
    const view = render(
      <WorkbookWorkbenchContext.Provider value={workbench(open)}>
        <WorkbookInspectorCommandSubject value={inspected}>
          <WorkbookInspectorRelatedRecordOpen config={config} target={target} />
        </WorkbookInspectorCommandSubject>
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
      second,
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
      second,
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
      // A single reference carries its record's label and surface in the
      // cell, as the server sends them.
      const row: WorkbookQueryRow = {
        record_id: "selected-record",
        row_version: 1,
        cells: {
          [reference.fieldKey]:
            reference.kind === "direct" && admitted
              ? { value, display_text: "Related A", view_schema_id: admitted }
              : { value },
        },
      };
      const view = render(
        <WorkbookWorkbenchContext.Provider value={workbench(open)}>
          <WorkbookInspectorSavedDetails contract={contract} row={row} />
        </WorkbookWorkbenchContext.Provider>,
      );
      const saved = view.container.querySelector(
        `[data-inspector-saved-field="${reference.fieldKey}"]`,
      );
      const related = saved?.querySelector("[data-inspector-field-related]");
      const expected = reference.identityKind === "incident_member" ? 0 : 2;
      expect(
        related?.querySelectorAll("button").length ?? 0,
        `${reference.viewSchemaId}/${reference.fieldKey}`,
      ).toBe(expected);
      if (expected > 0) offered += 1;
      // A record reference reads as its record's label, never its identifier.
      if (reference.kind === "direct" && expected > 0) {
        const shown = saved?.querySelector("[data-inspector-field-value]");
        expect(shown?.textContent).toContain("Related A");
        expect(shown?.textContent).not.toContain(first);
      }
      view.unmount();
    }
    // The assessment subject is a record reference with no registry entry: its
    // own cell still supplies the surface, and without one it is unavailable.
    const assessments = requireViewContract("cartulary.view.assessments.v1");
    for (const [cell, buttons, unavailable] of [
      [
        {
          value: first,
          display_text: "WS-01",
          view_schema_id: "cartulary.view.hosts.v1",
        },
        2,
        false,
      ],
      [{ value: first }, 0, true],
    ] as const) {
      const view = render(
        <WorkbookWorkbenchContext.Provider value={workbench(open)}>
          <WorkbookInspectorSavedDetails
            contract={assessments}
            row={{
              record_id: "selected-record",
              row_version: 1,
              cells: { "assessment.subject_ref": cell },
            }}
          />
        </WorkbookWorkbenchContext.Provider>,
      );
      const saved = view.container.querySelector(
        '[data-inspector-saved-field="assessment.subject_ref"]',
      );
      expect(saved?.querySelectorAll("button[aria-label^='Open']").length).toBe(
        buttons,
      );
      expect(
        saved?.querySelector(
          '[data-inspector-related-record="unavailable"]',
        ) !== null,
      ).toBe(unavailable);
      expect(
        saved?.querySelector("[data-inspector-field-value]")?.textContent,
      ).toContain(unavailable ? "Unavailable record" : "WS-01");
      view.unmount();
    }
    // A collection with no registry entry opens each item by the surface the
    // item carries: the evidence attached to a Timeline row.
    const attached = render(
      <WorkbookWorkbenchContext.Provider value={workbench(open)}>
        <WorkbookInspectorSavedDetails
          contract={requireViewContract("cartulary.view.timeline.v2")}
          row={{
            record_id: "selected-record",
            row_version: 1,
            cells: {
              "timeline.attached_evidence_ids": {
                value: {
                  items: [
                    {
                      item_ref: "item-1",
                      linked_record_id: first,
                      display_text: "Attached A",
                      view_schema_id: "cartulary.view.evidence.v1",
                    },
                  ],
                },
              },
            },
          }}
        />
      </WorkbookWorkbenchContext.Provider>,
    );
    expect(
      attached.container.querySelectorAll(
        '[data-inspector-saved-field="timeline.attached_evidence_ids"] [data-inspector-field-related] button[aria-label^="Open"]',
      ).length,
    ).toBe(2);
    attached.unmount();
    expect(offered).toBeGreaterThan(0);
    expect(open).not.toHaveBeenCalled();
  });
});
