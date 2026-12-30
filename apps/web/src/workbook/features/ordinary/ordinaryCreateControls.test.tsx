import { genericCreateFieldTestId } from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  getReferenceFieldContract,
  handoffViewSchemaId,
  listWorkbookSurfaceContracts,
  optionalStandardizedWorkbookSurfaceIds,
  requireViewContract,
  type ViewContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import { WorkbookReferenceContext } from "../../components/WorkbookReferenceControl";
import { WorkbookChosenUserNames } from "../../models/WorkbookChosenUserNames";
import type { WorkbookAuthoringReadPort } from "../../ports/WorkbookAuthoringReadPort";
import { OrdinaryCreateControl } from "./OrdinaryCreateControl";
import { OrdinaryCreateNotice } from "./OrdinaryCreateNotice";
import { ordinaryCreateContributions } from "./ordinaryCreateContributions";
import { WorkbookOrdinaryCreateOwner } from "./WorkbookOrdinaryCreateOwner";

const id = "10000000-0000-4000-8000-000000000001";
const second = "10000000-0000-4000-8000-000000000002";
const contract = requireViewContract(handoffViewSchemaId);
const field = contract.fieldMap["handoff.incoming_owner_user_id"];
function setup() {
  if (!field) throw new Error("Missing incoming member contract.");
  const owner = new WorkbookOrdinaryCreateOwner(
    id,
    ordinaryCreateContributions,
    { authority: ownerAuthorityPortFake({ read: async () => null }) },
  );
  owner.setAuthority({
    actorId: id,
    incidentId: id,
    sessionIdentity: "account",
    role: "editor",
    closed: false,
  });
  const reader: WorkbookAuthoringReadPort = {
    availableViews: vi.fn(async () => ({
      kind: "accepted" as const,
      value: [],
    })),
    verify: vi.fn(async () => {}),
    page: vi.fn(async (input) => ({
      kind: "accepted" as const,
      value: {
        candidates: [
          {
            recordId: input.cursor ? second : id,
            displayText: input.cursor ? "Second member" : "First member",
            viewSchemaId: null,
          },
        ],
        hasMore: !input.cursor,
        nextCursor: input.cursor ? null : "page2",
      },
    })),
  };
  owner.configureReader(reader);
  const renderControl = (actorPresentation?: {
    userId: string;
    displayName: string;
  }) => renderFieldControl(owner, contract, field, actorPresentation);
  return { owner, reader, renderControl };
}
function renderFieldControl(
  owner: WorkbookOrdinaryCreateOwner,
  contract: ViewContract,
  field: ViewFieldContract,
  actorPresentation?: { userId: string; displayName: string },
) {
  return render(
    <WorkbookReferenceContext.Provider
      value={{
        actorPresentation,
        reader: { page: vi.fn() },
        chosenUserNames: new WorkbookChosenUserNames(),
        evidence: {
          subscribe: () => () => {},
          getSnapshot: () => ({ authority: null }),
          latestRow: () => null,
          latestVersion: () => null,
          acceptRow: () => null,
        },
        onAuthorityFailure: vi.fn(),
      }}
    >
      <OrdinaryCreateControl
        owner={owner}
        contract={contract}
        field={field}
        surface="grid"
        collectionMode="add"
        testId={genericCreateFieldTestId(field.fieldKey)}
        value={
          owner.getSnapshot().schemas[contract.viewSchemaId]?.values[
            field.fieldKey
          ] ?? ""
        }
        onChange={(value) =>
          owner.update(contract.viewSchemaId, field.fieldKey, value)
        }
      />
    </WorkbookReferenceContext.Provider>,
  );
}
afterEach(cleanup);
describe("ordinary workbook reference controls", () => {
  it("uses known actor presentation without member inventory reads or changing selected authoring", () => {
    const { owner, reader, renderControl } = setup();
    owner.update(contract.viewSchemaId, "handoff.incoming_owner_user_id", id);
    const first = renderControl({
      userId: id,
      displayName: "Known current actor",
    });
    expect(screen.getByText(`Known current actor (${id})`)).toBeTruthy();
    expect(reader.page).not.toHaveBeenCalled();
    expect(
      owner.getSnapshot().schemas[contract.viewSchemaId]?.draft.references[
        "handoff.incoming_owner_user_id"
      ],
    ).toBeUndefined();
    first.unmount();
    renderControl({ userId: second, displayName: "Another actor" });
    expect(screen.queryByText("Another actor")).toBeNull();
    expect(screen.getByText(id)).toBeTruthy();
    expect(reader.page).not.toHaveBeenCalled();
  });

  it("keeps raw authoring copyable outside the read-only grid and conceals it with authority", () => {
    const { owner } = setup();
    owner.update(
      contract.viewSchemaId,
      "handoff.current_state_summary",
      "  exact\nretained text  ",
    );
    render(<OrdinaryCreateNotice owner={owner} view={contract.viewSchemaId} />);
    expect(screen.queryByRole("textbox")).toBeNull();
    act(() =>
      owner.setAuthority({
        actorId: id,
        incidentId: id,
        sessionIdentity: "account",
        role: "viewer",
        closed: false,
      }),
    );
    const input = screen.getByRole("textbox", {
      name: "Current State retained authoring",
    }) as HTMLTextAreaElement;
    expect(input.readOnly).toBe(true);
    expect(input.value).toBe("  exact\nretained text  ");
    act(() => owner.suspend());
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.queryByText("Unfinished row (read only)")).toBeNull();
  });
  it("stages paged selection, retains off-page identity and returns focus on Escape", async () => {
    const { owner, reader, renderControl } = setup();
    const control = renderControl();
    fireEvent.click(
      screen.getByRole("button", { name: "Choose incoming owner" }),
    );
    const firstMember = await screen.findByRole("radio", {
      name: `First member (${id})`,
    });
    fireEvent.click(firstMember);
    expect(firstMember).toHaveProperty("checked", true);
    expect(
      owner.getSnapshot().schemas[contract.viewSchemaId]?.draft.values,
    ).toEqual({});
    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    expect(
      await screen.findByRole("radio", {
        name: `Second member (${second})`,
      }),
    ).toHaveProperty("checked", false);
    expect(
      screen.getByRole("button", {
        name: "Remove selected Incoming Owner First member",
      }),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apply references" }));
    expect(
      owner.getSnapshot().schemas[contract.viewSchemaId]?.draft.values[
        field?.fieldKey ?? ""
      ],
    ).toBe(id);
    control.unmount();
    vi.mocked(reader.page).mockResolvedValue({
      kind: "accepted",
      value: { candidates: [], hasMore: false, nextCursor: null },
    });
    renderControl();
    const trigger = screen.getByRole("button", {
      name: "Choose incoming owner",
    });
    fireEvent.click(trigger);
    await screen.findByText("No candidates match this query.");
    expect(
      screen.getByRole("button", {
        name: "Remove selected Incoming Owner First member",
      }),
    ).toBeTruthy();
    fireEvent.keyDown(
      screen.getByRole("region", { name: "Choose incoming owner" }),
      { key: "Escape" },
    );
    expect(document.activeElement).toBe(trigger);
    expect(
      owner.getSnapshot().schemas[contract.viewSchemaId]?.draft.references[
        field?.fieldKey ?? ""
      ]?.[0]?.recordId,
    ).toBe(id);
  });
  it("exposes failed reference recovery and conceals retained labels when authorization suspends", async () => {
    const { owner, reader, renderControl } = setup();
    vi.mocked(reader.page).mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "retryable", message: "Read unavailable" },
    });
    renderControl();
    fireEvent.click(
      screen.getByRole("button", { name: "Choose incoming owner" }),
    );
    await screen.findByRole("button", { name: "Retry candidates" });
    fireEvent.click(screen.getByRole("button", { name: "Retry candidates" }));
    await screen.findByRole("radio", {
      name: `First member (${id})`,
    });
    act(() => owner.suspend());
    expect(
      screen.queryByRole("button", { name: "Choose incoming owner" }),
    ).toBeNull();
    expect(screen.queryByText("First member")).toBeNull();
  });
  it("accepts exact raw reference input without discovery and prunes only changed-field presentation", () => {
    const { owner, reader, renderControl } = setup();
    owner.update(
      contract.viewSchemaId,
      "handoff.current_state_summary",
      "Retained work",
    );
    owner.selectReferences(
      contract.viewSchemaId,
      "handoff.outgoing_owner_user_id",
      [
        {
          recordId: id,
          displayText: "Outgoing member",
          viewSchemaId: null,
        },
      ],
    );
    const fullCandidate = {
      recordId: second,
      displayText: "Incoming member",
      viewSchemaId: null,
      row: { record_id: second, row_version: 2, cells: {} },
    };
    owner.selectReferences(
      contract.viewSchemaId,
      "handoff.incoming_owner_user_id",
      [fullCandidate],
    );
    expect(
      owner.getSnapshot().schemas[contract.viewSchemaId]?.draft.references[
        "handoff.incoming_owner_user_id"
      ]?.[0],
    ).not.toHaveProperty("row");
    renderControl();
    fireEvent.change(
      screen.getByRole("textbox", { name: "Incoming Owner value" }),
      { target: { value: id } },
    );
    const draft = owner.getSnapshot().schemas[contract.viewSchemaId]?.draft;
    expect(draft?.values["handoff.incoming_owner_user_id"]).toBe(id);
    expect(draft?.values["handoff.current_state_summary"]).toBe(
      "Retained work",
    );
    expect(draft?.references["handoff.incoming_owner_user_id"]).toBeUndefined();
    expect(
      draft?.references["handoff.outgoing_owner_user_id"]?.[0]?.displayText,
    ).toBe("Outgoing member");
    expect(reader.page).not.toHaveBeenCalled();
    expect(reader.availableViews).not.toHaveBeenCalled();
  });
  it("offers each create-writable reference field the registry's target limited to discovered surfaces", async () => {
    const workbookOrder = listWorkbookSurfaceContracts().map(
      (surface) => surface.viewSchemaId,
    );
    // Discovery reports the required surfaces only, in reverse order.
    const discovered = workbookOrder
      .filter((view) => !optionalStandardizedWorkbookSurfaceIds.includes(view))
      .reverse();
    const owner = new WorkbookOrdinaryCreateOwner(
      id,
      ordinaryCreateContributions,
      { authority: ownerAuthorityPortFake({ read: async () => null }) },
    );
    owner.setAuthority({
      actorId: id,
      incidentId: id,
      sessionIdentity: "account",
      role: "editor",
      closed: false,
    });
    const reader: WorkbookAuthoringReadPort = {
      availableViews: vi.fn(async () => ({
        kind: "accepted" as const,
        value: discovered,
      })),
      verify: vi.fn(async () => {}),
      page: vi.fn(async () => ({
        kind: "accepted" as const,
        value: { candidates: [], hasMore: false, nextCursor: null },
      })),
    };
    owner.configureReader(reader);
    const covered: string[] = [];
    for (const view of ordinaryCreateContributions.flatMap(
      (contribution) => contribution.views,
    )) {
      const surface = requireViewContract(view);
      for (const field of surface.fields.filter(
        (item) => item.createWritable,
      )) {
        const registered = getReferenceFieldContract(view, field.fieldKey);
        if (!registered) {
          // Every reference field an ordinary surface creates is registered.
          expect(field.directReferenceContractId).toBeNull();
          continue;
        }
        covered.push(`${view} ${field.fieldKey}`);
        vi.mocked(reader.page).mockClear();
        const control = renderFieldControl(owner, surface, field);
        fireEvent.click(
          screen.getByRole("button", {
            name: `Choose ${field.label.toLowerCase()}`,
          }),
        );
        if (registered.identityKind === "incident_member") {
          await waitFor(() => expect(reader.page).toHaveBeenCalled());
          expect(vi.mocked(reader.page).mock.calls[0]?.[0].source).toEqual({
            identityKind: "incident_member",
          });
          expect(
            screen.queryByRole("combobox", { name: "Reference surface" }),
          ).toBeNull();
        } else {
          const offered = workbookOrder.filter(
            (target) =>
              registered.targetViewSchemaIds.includes(target) &&
              discovered.includes(target),
          );
          await waitFor(() => expect(reader.page).toHaveBeenCalled());
          expect(vi.mocked(reader.page).mock.calls[0]?.[0].source).toEqual({
            identityKind: registered.identityKind,
            viewSchemaId: offered[0],
          });
          if (registered.targetViewSchemaIds.length > 1) {
            const select = screen.getByRole("combobox", {
              name: "Reference surface",
            }) as HTMLSelectElement;
            await waitFor(() =>
              expect([...select.options].map((option) => option.value)).toEqual(
                offered,
              ),
            );
          } else {
            expect(
              screen.queryByRole("combobox", { name: "Reference surface" }),
            ).toBeNull();
          }
        }
        control.unmount();
      }
    }
    // The Evidence owner lacked a picker before the targets came from the registry.
    expect(covered).toContain(`${evidenceViewSchemaId} evidence.owner_user_id`);
    expect(covered.length).toBeGreaterThan(0);
  });
});
