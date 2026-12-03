import {
  getReferenceFieldContract,
  requireViewContract,
  type ViewContract,
} from "@cartulary/view-contracts";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  type WorkbookWorkbench,
  WorkbookWorkbenchContext,
} from "../../navigation/WorkbookWorkbenchContext";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import { GenericInspectorReferenceSummary } from "./GenericInspectorReferenceSummary";

afterEach(cleanup);

function row(cells: WorkbookQueryRow["cells"]): WorkbookQueryRow {
  return { record_id: "saved-reference-subject", row_version: 1, cells };
}

function referenceLabels(contract: ViewContract, evidenceOnly = false) {
  return contract.fields.flatMap((field) => {
    const reference = getReferenceFieldContract(
      contract.viewSchemaId,
      field.fieldKey,
    );
    return reference &&
      (!evidenceOnly || reference.targetRecordTypes.includes("evidence"))
      ? [field.label]
      : [];
  });
}

describe("Generic inspector reference summary", () => {
  it("reads accepted direct Party values and opens only the selected ordinary field", () => {
    const contract = requireViewContract("cartulary.view.evidence.v1");
    const onEdit = vi.fn();
    render(
      <GenericInspectorReferenceSummary
        contract={contract}
        row={row({
          "evidence.collector_party_id": {
            value: "00000000-0000-4000-8000-0000000000c7",
            display_text: "Accepted collector",
            view_schema_id: "cartulary.view.parties.v1",
          },
          "evidence.source_party_id": { value: null },
          "evidence.owner_user_id": { value: null },
        })}
        canEdit
        onEdit={onEdit}
      />,
    );

    expect(screen.getAllByRole("term").map((term) => term.textContent)).toEqual(
      referenceLabels(contract),
    );
    expect(
      screen
        .getAllByRole("definition")
        .map((definition) => definition.textContent),
    ).toEqual([
      "Accepted collector",
      // The Open control's cell, empty here: no workbench is attached.
      "",
      "Edit Collector Party",
      "None",
      "Edit Source Party",
      "None",
      "Edit Owner",
    ]);
    const collector = screen.getByRole("button", {
      name: "Edit Collector Party",
    });
    expect(collector.getAttribute("data-inspector-action-tone")).toBe("quiet");
    fireEvent.click(collector);
    expect(onEdit).toHaveBeenCalledExactlyOnceWith(
      "evidence.collector_party_id",
      collector,
    );
  });

  it("keeps declared order, collection values, and unavailable projections distinct in normal and Evidence summaries", () => {
    const contract = requireViewContract("cartulary.view.lesson.v1");
    const onEdit = vi.fn();
    const accepted = "A long <script>literal</script> evidence title ".repeat(
      4,
    );
    const saved = row({
      "lesson.follow_up_task_ids": { value: { items: [] } },
      "lesson.evidence_refs": {
        value: { items: [{ display_text: accepted }] },
      },
    });
    const { rerender, container } = render(
      <GenericInspectorReferenceSummary
        contract={contract}
        row={saved}
        canEdit
        onEdit={onEdit}
      />,
    );

    expect(screen.getAllByRole("term").map((term) => term.textContent)).toEqual(
      referenceLabels(contract),
    );
    expect(
      screen
        .getAllByRole("definition")
        .some((definition) => definition.textContent === accepted),
    ).toBe(true);
    expect(container.querySelector("script")).toBeNull();
    expect(screen.getByText("None")).toBeTruthy();
    expect(screen.getByText("Not available in this row.")).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Manage Evidence" }),
    ).not.toHaveProperty("disabled", true);
    expect(
      screen.getByRole("button", { name: "Manage Follow-up Tasks" }),
    ).not.toHaveProperty("disabled", true);
    expect(screen.getByRole("button", { name: "Edit Owner" })).toHaveProperty(
      "disabled",
      true,
    );

    rerender(
      <GenericInspectorReferenceSummary
        contract={contract}
        row={saved}
        evidenceOnly
        canEdit
        onEdit={onEdit}
      />,
    );
    expect(screen.getAllByRole("term").map((term) => term.textContent)).toEqual(
      referenceLabels(contract, true),
    );
    fireEvent.click(screen.getByRole("button", { name: "Manage Evidence" }));
    expect(onEdit).toHaveBeenCalledExactlyOnceWith(
      "lesson.evidence_refs",
      screen.getByRole("button", { name: "Manage Evidence" }),
    );
  });

  it("keeps truthful no-field messages and non-authoring viewer actions", () => {
    const onEdit = vi.fn();
    const evidence = requireViewContract("cartulary.view.evidence.v1");
    const { rerender } = render(
      <GenericInspectorReferenceSummary
        contract={evidence}
        row={row({ "evidence.collector_party_id": { value: "Collector" } })}
        canEdit={false}
        onEdit={onEdit}
      />,
    );
    expect(
      screen.getByRole("button", { name: "Edit Collector Party" }),
    ).toHaveProperty("disabled", true);
    fireEvent.click(
      screen.getByRole("button", { name: "Edit Collector Party" }),
    );
    expect(onEdit).not.toHaveBeenCalled();

    rerender(
      <GenericInspectorReferenceSummary
        contract={evidence}
        row={row({})}
        evidenceOnly
        canEdit={false}
        onEdit={onEdit}
      />,
    );
    expect(
      screen.getByText(/This record has no evidence reference field/u),
    ).toBeTruthy();

    rerender(
      <GenericInspectorReferenceSummary
        contract={requireViewContract("cartulary.view.parties.v1")}
        row={row({})}
        canEdit={false}
        onEdit={onEdit}
      />,
    );
    expect(
      screen.getByText(/This record has no reference fields/u),
    ).toBeTruthy();
  });

  it("opens each related record on the surface its own reference supplies, with no chooser", () => {
    const contract = requireViewContract("cartulary.view.lesson.v1");
    const task = "0f8fad5b-d9cb-469f-a165-70867728950e";
    const gone = "7c9e6679-7425-40de-944b-e07fc1f90ae7";
    const foreign = "3f2504e0-4f89-41d3-9a0c-0305e82c3301";
    const open = vi.fn<WorkbookWorkbench["open"]>();
    const { container } = render(
      <WorkbookWorkbenchContext.Provider
        value={{ open } as unknown as WorkbookWorkbench}
      >
        <GenericInspectorReferenceSummary
          contract={contract}
          row={row({
            "lesson.follow_up_task_ids": {
              value: {
                items: [
                  {
                    display_text: "Task A",
                    linked_record_id: task,
                    view_schema_id: "cartulary.view.task_requests.v1",
                  },
                  // No surface: the record is unavailable to open.
                  { display_text: "Gone task", linked_record_id: gone },
                  // A surface this client holds no contract for is never trusted.
                  {
                    display_text: "Wrong surface",
                    linked_record_id: foreign,
                    view_schema_id: "cartulary.view.unknown.v1",
                  },
                ],
              },
            },
            "lesson.evidence_refs": { value: { items: [] } },
          })}
          canEdit
          onEdit={vi.fn()}
        />
      </WorkbookWorkbenchContext.Provider>,
    );

    expect(container.querySelector("select")).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: "Open Task A in Task Requests" }),
    );
    expect(open).toHaveBeenLastCalledWith(
      {
        sheetRef: {
          kind: "view_schema",
          id: "cartulary.view.task_requests.v1",
        },
        recordId: task,
      },
      false,
      undefined,
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: "Open and inspect Task A in Task Requests",
      }),
    );
    expect(open).toHaveBeenLastCalledWith(
      {
        sheetRef: {
          kind: "view_schema",
          id: "cartulary.view.task_requests.v1",
        },
        recordId: task,
      },
      true,
      undefined,
    );
    expect(open).toHaveBeenCalledTimes(2);
    expect(screen.getByText("Gone task: unavailable")).toBeTruthy();
    expect(screen.getByText("Wrong surface: unavailable")).toBeTruthy();
    expect(
      container.querySelectorAll(
        '[data-inspector-related-record="unavailable"]',
      ),
    ).toHaveLength(2);
    expect(
      screen.queryByRole("button", { name: /Gone task|Wrong surface/u }),
    ).toBeNull();
  });
});
