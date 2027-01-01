import { workbookInspectorPanelTestId } from "@cartulary/ui-contracts";
import {
  type InspectorDisabledCondition,
  type InspectorFeatureGroup,
  isRecordReferenceField,
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ComponentProps, useContext } from "react";
import { afterEach, describe, expect, expectTypeOf, it, vi } from "vitest";
import type { RecordHistoryItem } from "../../adapters/workbookHistoryResponse";

import {
  type WorkbookInspectorExplicitNavigation,
  WorkbookInspectorNavigationContext,
  type WorkbookInspectorNavigationSelection,
  workbookInspectorSectionFocusDestination,
} from "../../layout/workbookInspectorNavigation";
import { inspectorContextualCapabilities } from "../inspectorCapabilityResolver";
import type { WorkbookInspectorEditDraft } from "../useWorkbookInspectorEditDraft";
import { WorkbookInspectorContextualActions } from "../WorkbookInspectorContextualActions";
import { WorkbookInspectorDeclaredPanelList } from "../WorkbookInspectorDeclaredPanelList";
import {
  WorkbookInspectorDetails,
  type WorkbookInspectorFieldFocusRequest,
} from "../WorkbookInspectorDetails";
import { WorkbookInspectorDraftFeedback } from "../WorkbookInspectorDraftFeedback";
import { WorkbookInspectorSavedDetails } from "../WorkbookInspectorSavedDetails";
import { workbookHistoryEventPresentation } from "../workbookHistoryPresentationModel";
import {
  workbookInspectorErrorPresentation,
  workbookInspectorMessageFeedback,
  workbookInspectorOperationFailureFeedback,
} from "../workbookInspectorErrorModel";
import {
  buildWorkbookInspectorSubject,
  updateWorkbookInspectorSubject,
  workbookInspectorSubjectsEqual,
} from "../workbookInspectorSubject";
import {
  WorkbookHistoryEvent,
  WorkbookHistoryList,
} from "./WorkbookHistoryPresentation";
import { WorkbookInspectorContextualAction } from "./WorkbookInspectorActions";
import {
  WorkbookInspectorFeatureCommandFocus,
  WorkbookInspectorSectionReveal,
} from "./WorkbookInspectorCommandSubject";
import {
  WorkbookInspectorConfirmation,
  WorkbookInspectorFeedbackView,
  WorkbookInspectorPublicError,
} from "./WorkbookInspectorFeedback";
import {
  inspectorPanel,
  savedInspectorRegion,
} from "./WorkbookInspectorPanelContent";
import { WorkbookInspectorShell } from "./WorkbookInspectorShell";
import {
  bindWorkbookInspectorAction,
  ownerInspectorDisabledReason,
  workbookInspectorDisabledReason,
  workbookInspectorDisabledReasonText,
} from "./workbookInspectorPresentationModel";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const hosts = requireViewContract("cartulary.view.hosts.v1");
const relationshipsPanel = hosts.inspectorConfig.panels.find(
  (panel) => panel.panelId === "relationships",
);
if (relationshipsPanel === undefined) {
  throw new Error("Missing Hosts relationships panel");
}

const noReference = { directReferenceContractId: null };

/** Stubs ResizeObserver; resize(target) notifies each observer of target. */
function stubResizeObservers() {
  type Observation = {
    readonly targets: Set<Element>;
    readonly notify: (entries: { target: Element }[]) => void;
  };
  const observations = new Set<Observation>();
  vi.stubGlobal(
    "ResizeObserver",
    class {
      readonly observation: Observation;
      constructor(notify: Observation["notify"]) {
        this.observation = { targets: new Set(), notify };
        observations.add(this.observation);
      }
      observe(target: Element) {
        this.observation.targets.add(target);
      }
      unobserve(target: Element) {
        this.observation.targets.delete(target);
      }
      disconnect() {
        observations.delete(this.observation);
      }
    },
  );
  return (target: Element) => {
    for (const { targets, notify } of [...observations])
      if (targets.has(target)) notify([{ target }]);
  };
}

describe("Workbook Inspector presentation", () => {
  it("guards requested edit focus against newer navigation, subject replacement and authority loss", () => {
    const field = hosts.fieldMap["host.location"];
    if (!field) throw new Error("Missing Location field");
    const trigger = document.createElement("button");
    const destination = document.createElement("button");
    document.body.append(trigger, destination);
    const controlRef = { current: null as HTMLElement | null };
    const row = {
      record_id: "first",
      row_version: 1,
      cells: { "host.location": { value: "Accepted location" } },
    };
    const present = (
      subject = row,
      focusRequest: WorkbookInspectorFieldFocusRequest | null = null,
      disabledReason = false,
    ) => (
      <div data-inspector-scroll-body>
        <WorkbookInspectorDetails
          contract={hosts}
          row={subject}
          editableFields={[field]}
          activeField="host.location"
          activeAction="value"
          attachmentId={JSON.stringify([subject.record_id, "host.location"])}
          unsaved={false}
          controlRef={controlRef}
          focusRequest={focusRequest}
          onEdit={vi.fn()}
          onDetach={vi.fn()}
          onSubmit={vi.fn()}
          canSubmit={!disabledReason}
          disabledReason={
            disabledReason
              ? ownerInspectorDisabledReason(
                  "host",
                  "authoring_unavailable",
                  "Current access permits reading only.",
                )
              : null
          }
          retainedWork={[]}
          editor={{
            content: (
              <input
                aria-label="Location"
                ref={(element) => {
                  controlRef.current = element;
                }}
              />
            ),
            feedback: null,
            retainedDraft: null,
          }}
        />
      </div>
    );
    const view = render(present());
    const input = screen.getByRole("textbox", { name: "Location" });
    expect(document.activeElement).toBe(input);
    trigger.focus();
    view.rerender(
      present(row, {
        revision: 1,
        viewSchemaId: hosts.viewSchemaId,
        recordId: row.record_id,
        fieldKey: field.fieldKey,
        trigger,
      }),
    );
    expect(document.activeElement).toBe(input);
    trigger.focus();
    destination.focus();
    view.rerender(
      present(row, {
        revision: 2,
        viewSchemaId: hosts.viewSchemaId,
        recordId: row.record_id,
        fieldKey: field.fieldKey,
        trigger,
      }),
    );
    expect(document.activeElement).toBe(destination);
    trigger.focus();
    view.rerender(
      present(
        { ...row, record_id: "replacement" },
        {
          revision: 3,
          viewSchemaId: hosts.viewSchemaId,
          recordId: row.record_id,
          fieldKey: field.fieldKey,
          trigger,
        },
      ),
    );
    expect(document.activeElement).toBe(trigger);
    view.rerender(
      present(
        row,
        {
          revision: 4,
          viewSchemaId: hosts.viewSchemaId,
          recordId: row.record_id,
          fieldKey: field.fieldKey,
          trigger,
        },
        true,
      ),
    );
    expect(document.activeElement).toBe(trigger);
    view.unmount();
    trigger.remove();
    destination.remove();
  });
  it("attaches a field editor in its value's place and submits a compact row on Enter", () => {
    const timeline = requireViewContract("cartulary.view.timeline.v2");
    const analyst = "timeline.analyst_text";
    const synopsis = "timeline.activity_synopsis_text";
    const row = {
      record_id: "first",
      row_version: 1,
      cells: {
        [analyst]: { value: "Accepted analyst" },
        [synopsis]: { value: "Accepted synopsis" },
      },
    };
    const controlRef = { current: null as HTMLElement | null };
    const onSubmit = vi.fn();
    const onDetach = vi.fn();
    const present = (
      fieldKey: string,
      unsaved: boolean,
      canSubmit = true,
      readOnly = false,
    ) => (
      <WorkbookInspectorDetails
        contract={timeline}
        row={row}
        editableFields={timeline.fields}
        activeField={fieldKey}
        activeAction="value"
        attachmentId={fieldKey}
        unsaved={unsaved}
        controlRef={controlRef}
        onEdit={vi.fn()}
        onDetach={onDetach}
        onSubmit={onSubmit}
        canSubmit={canSubmit}
        disabledReason={
          readOnly
            ? ownerInspectorDisabledReason(
                "timeline",
                "authoring_unavailable",
                "Current access permits reading only.",
              )
            : null
        }
        retainedWork={[]}
        editor={{
          content: (
            <textarea
              aria-label="Field control"
              ref={(element) => {
                controlRef.current = element;
              }}
            />
          ),
          feedback: null,
          retainedDraft: null,
        }}
      />
    );
    const view = render(present(analyst, false));
    const fieldRow = (fieldKey: string) => {
      const element = view.container.querySelector<HTMLElement>(
        `[data-inspector-saved-field="${fieldKey}"]`,
      );
      if (!element) throw new Error(`Missing field ${fieldKey}`);
      return element;
    };
    // The control stands where the value was; the label and the other rows
    // keep their saved presentation, and no title claims an unsaved change.
    const value = fieldRow(analyst).querySelector(
      "[data-inspector-field-value]",
    );
    const group = screen.getByRole("group", { name: "Analyst editor" });
    const control = screen.getByRole("textbox", { name: "Field control" });
    expect(value?.contains(group)).toBe(true);
    expect(group.contains(control)).toBe(true);
    expect(fieldRow(analyst).dataset.inspectorFieldEditing).toBe("true");
    expect(fieldRow(analyst).dataset.inspectorFieldLayout).toBe("property");
    expect(fieldRow(analyst).querySelector("dt")?.textContent).toBe("Analyst");
    expect(
      fieldRow(analyst).querySelector("[data-inspector-field-actions]"),
    ).toBeNull();
    expect(screen.queryByText("Accepted analyst")).toBeNull();
    expect(screen.queryByText(/Unsaved change/)).toBeNull();
    expect(screen.getByText("Accepted synopsis")).toBeTruthy();
    // With no draft there is nothing to save: no Update is drawn, the keys
    // send nothing, and Close editor has the control's line to itself.
    expect(within(group).queryByRole("button", { name: "Update" })).toBeNull();
    const close = within(group).getByRole("button", {
      name: "Close editor for Analyst",
    });
    expect(close.parentElement?.querySelectorAll("button")).toHaveLength(1);
    // A compact row has no room for the command's label; a narrative row
    // shows it. Both carry the same accessible name.
    expect(close.textContent).toBe("");
    expect(fireEvent.keyDown(control, { key: "Enter" })).toBe(false);
    fireEvent.keyDown(control, { key: "Enter", ctrlKey: true });
    expect(onSubmit).not.toHaveBeenCalled();
    // Once the draft differs, the title, the accepted value and Update
    // appear together, under the control.
    view.rerender(present(analyst, true));
    const unsaved = screen.getByRole("group", {
      name: "Unsaved change: Analyst",
    });
    expect(unsaved).toBe(group);
    expect(within(unsaved).getByText("Unsaved change: Analyst")).toBeTruthy();
    expect(
      unsaved
        .querySelector("[data-inspector-accepted-value]")
        ?.textContent?.includes("Accepted analyst"),
    ).toBe(true);
    expect(screen.getByRole("textbox", { name: "Field control" })).toBe(
      control,
    );
    const update = within(unsaved).getByRole("button", { name: "Update" });
    expect(
      unsaved
        .querySelector("[data-inspector-unsaved-change]")
        ?.contains(update),
    ).toBe(true);
    expect(close.parentElement?.querySelectorAll("button")).toHaveLength(1);
    // A compact row takes the grid editor's keys: Enter submits once and
    // Alt+Enter adds a line. Shift+Enter has no row above to go to, so it
    // does nothing. Composition and Enter on a command stay with the browser.
    expect(fireEvent.keyDown(control, { key: "Enter", shiftKey: true })).toBe(
      false,
    );
    const insertText = vi.spyOn(document, "execCommand");
    expect(fireEvent.keyDown(control, { key: "Enter", altKey: true })).toBe(
      false,
    );
    expect(insertText).toHaveBeenCalledExactlyOnceWith(
      "insertText",
      false,
      "\n",
    );
    expect(fireEvent.keyDown(update, { key: "Enter", altKey: true })).toBe(
      true,
    );
    expect(insertText).toHaveBeenCalledOnce();
    insertText.mockRestore();
    fireEvent.keyDown(control, { key: "Enter", isComposing: true });
    fireEvent.keyDown(update, { key: "Enter" });
    fireEvent.keyDown(control, { key: "Tab" });
    fireEvent.blur(control);
    expect(onSubmit).not.toHaveBeenCalled();
    expect(fireEvent.keyDown(control, { key: "Enter" })).toBe(false);
    fireEvent.keyDown(control, { key: "Enter", repeat: true });
    expect(onSubmit).toHaveBeenCalledOnce();
    fireEvent.keyDown(control, { key: "Enter", ctrlKey: true });
    expect(onSubmit).toHaveBeenCalledTimes(2);
    fireEvent.click(update);
    expect(onSubmit).toHaveBeenCalledTimes(3);
    view.rerender(present(analyst, true, false));
    expect(fireEvent.keyDown(control, { key: "Enter" })).toBe(false);
    expect(onSubmit).toHaveBeenCalledTimes(3);
    view.rerender(present(analyst, true));
    fireEvent.keyDown(control, { key: "Escape" });
    expect(onDetach).toHaveBeenCalledOnce();
    expect(onSubmit).toHaveBeenCalledTimes(3);
    // An editor that cannot edit and holds no draft gives its row back to
    // the saved value; one that holds a draft keeps the draft in view.
    view.rerender(present(analyst, false, false, true));
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.getByText("Accepted analyst")).toBeTruthy();
    expect(
      screen.getByRole<HTMLButtonElement>("button", { name: "Edit Analyst" })
        .disabled,
    ).toBe(true);
    view.rerender(present(analyst, true, false, true));
    expect(
      screen.getByRole("group", { name: "Unsaved change: Analyst" }),
    ).toBeTruthy();
    // A narrative row keeps Enter for its text and submits on Ctrl/Cmd+Enter.
    view.rerender(present(synopsis, false));
    const narrative = screen.getByRole("textbox", { name: "Field control" });
    expect(fieldRow(synopsis).dataset.inspectorFieldLayout).toBe("narrative");
    expect(
      fieldRow(synopsis)
        .querySelector("[data-inspector-field-value]")
        ?.contains(narrative),
    ).toBe(true);
    expect(screen.getByText("Accepted analyst")).toBeTruthy();
    expect(
      screen.getByRole("button", {
        name: "Close editor for Activity Synopsis",
      }).textContent,
    ).toBe("Close editor");
    expect(fireEvent.keyDown(narrative, { key: "Enter" })).toBe(true);
    fireEvent.keyDown(narrative, { key: "Enter", metaKey: true });
    expect(onSubmit).toHaveBeenCalledTimes(3);
    view.rerender(present(synopsis, true));
    expect(fireEvent.keyDown(narrative, { key: "Enter" })).toBe(true);
    expect(onSubmit).toHaveBeenCalledTimes(3);
    fireEvent.keyDown(narrative, { key: "Enter", metaKey: true });
    expect(onSubmit).toHaveBeenCalledTimes(4);
  });
  it("orders admitted action rows once with explicit outcomes across all configurations", () => {
    let admitted = 0;
    for (const contract of listViewContracts()) {
      for (const panel of contract.inspectorConfig.panels) {
        const capabilities = inspectorContextualCapabilities({
          config: contract.inspectorConfig,
          panelId: panel.panelId,
        });
        if (!capabilities.length) continue;
        const action = vi.fn();
        const { container, unmount } = render(
          <WorkbookInspectorContextualActions
            config={contract.inspectorConfig}
            capabilities={[...capabilities].reverse().concat(capabilities)}
            featureContent={Object.fromEntries(
              capabilities.map((capability) => [
                capability.featureGroup.featureGroupKey,
                <span key={capability.semanticKey}>
                  Owner content: {capability.featureGroup.label}
                </span>,
              ]),
            )}
            currentIncidentRole="admin"
            disabledTokens={new Set()}
            onAction={action}
          />,
        );
        const buttons = [...container.querySelectorAll("button")];
        expect(buttons.map((button) => button.textContent)).toEqual(
          capabilities.map((capability) => capability.featureGroup.label),
        );
        expect(container.querySelectorAll("li")).toHaveLength(
          capabilities.length,
        );
        const outcomeCount = new Set(
          capabilities.map(
            (capability) =>
              bindWorkbookInspectorAction(contract.inspectorConfig, capability)
                .outcome,
          ),
        ).size;
        expect(container.querySelectorAll("fieldset > p")).toHaveLength(
          outcomeCount === 1 ? 1 : 0,
        );
        for (const [index, button] of buttons.entries()) {
          const contribution = button.parentElement?.nextElementSibling;
          expect(
            contribution?.getAttribute("data-inspector-feature-content"),
          ).toBe(capabilities[index]?.featureGroup.featureGroupKey);
          expect(contribution?.textContent).toBe(
            `Owner content: ${button.textContent}`,
          );
          const description = button.getAttribute("aria-describedby");
          expect(description).not.toBeNull();
          expect(
            document.getElementById(description ?? "")?.textContent,
          ).toMatch(/^Opens (authoring|review|the related workbook view)/);
          fireEvent.click(button);
          expect(action).toHaveBeenNthCalledWith(
            index + 1,
            capabilities[index],
          );
        }
        expect(action).toHaveBeenCalledTimes(capabilities.length);
        admitted += capabilities.length;
        unmount();
      }
    }
    // Every surface was visited and at least one admitted a command; the
    // per-panel assertions above carry the meaning, not a total.
    expect(admitted).toBeGreaterThan(0);
  });
  it("suppresses only the semantic summary unit heading and stacks unknown historical values", () => {
    const item: RecordHistoryItem = {
      actor_user_id: "actor",
      committed_at: "2026-09-26T14:00:00.123456789+02:00",
      history_item_ref: "event",
      operation: "patch",
      change_set_id: "change",
      reversible: false,
      available_rollback_actions: [],
      diff_summary: {
        schema_id: "cartulary.history_diff.v1",
        summary: "Untrusted",
        units: [
          {
            unit_ref: "unit-a",
            kind: "field",
            operation: "update",
            record_ids: ["record"],
            changes: [
              {
                field_key: "host.display_name",
                before: { state: "present", value: "Old" },
                after: { state: "present", value: "New" },
              },
            ],
          },
        ],
      },
    };
    const event = workbookHistoryEventPresentation(item);
    expect(event.summaryUnitKey).toBe("unit-a");
    expect(event.units[0]?.changes[0]?.layout).toBe("scalar");
    const view = render(
      <WorkbookHistoryList>
        <WorkbookHistoryEvent event={event} />
      </WorkbookHistoryList>,
    );
    expect(view.container.querySelectorAll("h4")).toHaveLength(0);
    expect(view.container.querySelector("li > strong")?.textContent).toBe(
      "Display name updated",
    );
    expect(view.container.querySelector("li > p")?.textContent).toBe(
      "Changed by Identifier actor",
    );
    const time = view.container.querySelector("time");
    // The list shows seconds; the element keeps the complete value.
    expect(time?.textContent).toBe("2026-09-26 12:00:00 UTC +00:00");
    expect(time?.dateTime).toBe(item.committed_at);
    expect(time?.title).toBe(item.committed_at);
    expect(view.container.textContent).not.toContain("Untrusted");
    expect(view.container.textContent).toContain("Before: Old");
    expect(view.container.textContent).toContain("After: New");
    const unit = event.units[0];
    if (!unit) throw new Error("Missing fixture unit");
    view.rerender(
      <WorkbookHistoryList>
        <WorkbookHistoryEvent
          event={{
            ...event,
            summaryUnitKey: null,
            units: [unit, { ...unit, key: "unit-b" }],
          }}
        />
      </WorkbookHistoryList>,
    );
    expect(view.container.querySelectorAll("h4")).toHaveLength(2);
    expect(
      view.container.querySelector('[data-history-comparison="stacked"]'),
    ).not.toBeNull();
    const source = item.diff_summary.units[0];
    const link = {
      ...source,
      kind: "link" as const,
      operation: "add" as const,
      changes: [
        {
          field_key: "link.dst_record_id",
          before: { state: "absent" as const },
          after: { state: "present" as const, value: "historical-target" },
        },
        {
          field_key: "link.owner_user_id",
          before: { state: "null" as const },
          after: { state: "present" as const, value: "historical-owner" },
        },
      ],
    };
    const mixed = workbookHistoryEventPresentation({
      ...item,
      diff_summary: {
        ...item.diff_summary,
        units: [
          { ...source, kind: "record", unit_ref: "empty", changes: [] },
          link,
          {
            ...link,
            unit_ref: "mixed",
            changes: [
              ...link.changes,
              {
                field_key: "link.provenance",
                before: { state: "absent" },
                after: { state: "present", value: "manual" },
              },
            ],
          },
        ],
      },
    });
    view.rerender(<WorkbookHistoryEvent event={mixed} />);
    const sections = view.container.querySelectorAll("section");
    expect(sections[0]?.textContent).toContain(
      "No field comparison was supplied for this change.",
    );
    expect(sections[1]?.textContent).toContain(
      "Identifier changes are in Event metadata.",
    );
    expect(sections[2]?.textContent).toContain("After: manual");
    for (const section of sections)
      expect(section.textContent).not.toContain("historical-");
    const metadata = view.container.querySelector("details details");
    expect(
      metadata?.querySelectorAll("[data-history-comparison]"),
    ).toHaveLength(4);
    for (const value of [
      "link.dst_record_id",
      "Before: Not present",
      "After: historical-target",
      "link.owner_user_id",
      "Before: No value (null)",
      "After: historical-owner",
    ])
      expect(metadata?.textContent).toContain(value);
  });
  it("renders every semantic History family with complete values and nested disclosure focus", () => {
    const kinds: RecordHistoryItem["diff_summary"]["units"][number]["kind"][] =
      [
        "field",
        "link",
        "mention",
        "tag",
        "evidence_association",
        "capture_state",
        "record",
        "entity_identifier",
        "indicator_observation",
        "indicator_interval",
      ];
    const values = [
      false,
      0,
      "",
      "Long narrative\nwith a second line",
      ["record-a", "record-b"],
      [],
      " \t\r\n ",
      ["", " ", "line one\nline two"],
    ] as const;
    const [firstUnit, ...otherUnits] = kinds.map(
      (kind, index): RecordHistoryItem["diff_summary"]["units"][number] => ({
        unit_ref: `unit-${kind}`,
        kind,
        operation: "update",
        record_ids: ["source-record"],
        changes: [
          {
            field_key: `${kind}.detail`,
            before: { state: index % 2 ? "null" : "absent" },
            after: {
              state: "present",
              value: values[index % values.length] ?? false,
            },
          },
        ],
      }),
    );
    if (!firstUnit) throw new Error("Missing semantic fixture");
    const event = workbookHistoryEventPresentation({
      actor_user_id: "local-actor",
      source_actor_id: "imported-actor",
      committed_at: "2026-09-21T00:12:34.123456Z",
      history_item_ref: "item",
      operation: "patch",
      change_set_id: "change",
      reversible: false,
      available_rollback_actions: [],
      diff_summary: {
        schema_id: "cartulary.history_diff.v1",
        summary: "Untrusted display summary",
        units: [firstUnit, ...otherUnits],
      },
    });
    for (const [index, unit] of event.units.entries()) {
      expect(unit.changes[0]?.before).toEqual({
        state: index % 2 ? "null" : "absent",
      });
      expect(unit.changes[0]?.after).toEqual({
        state: "present",
        value: values[index % values.length],
      });
    }
    const closed = vi.fn();
    const { container } = render(
      <WorkbookHistoryList>
        <WorkbookHistoryEvent
          event={event}
          onClose={closed}
          actions={<button type="button">Review reversal</button>}
        />
      </WorkbookHistoryList>,
    );
    expect(container.textContent).toContain(
      "Changed by Identifier imported-actor",
    );
    expect(container.textContent).toContain("2026-09-21 00:12:34 UTC +00:00");
    expect(container.textContent).toContain("Updated · Changed by");
    const disclosure = container.querySelector("li > details");
    if (!(disclosure instanceof HTMLDetailsElement))
      throw new Error("Missing event disclosure");
    expect(disclosure.open).toBe(false);
    disclosure.open = true;
    for (const kind of kinds)
      expect(container.textContent).toContain(`${kind}.detail`);
    for (const value of [
      "Not present",
      "No value (null)",
      "False",
      "0",
      "Empty text",
      "No items",
      "Whitespace only",
      "Long narrative",
      "record-a",
      "record-b",
      "2026-09-21T00:12:34.123456Z",
    ])
      expect(container.textContent).toContain(value);
    expect(container.querySelectorAll("section")).toHaveLength(kinds.length);
    const technical = disclosure.querySelector("details");
    expect(technical?.open).toBe(false);
    expect(technical?.querySelector("summary")?.textContent).toBe(
      "Event metadata",
    );
    expect(technical?.textContent).toContain("record references");
    expect(technical?.querySelector("dt")?.textContent).toBe("Actor ID");
    for (const kind of kinds)
      expect(technical?.textContent).toContain(`${kind}.detail`);
    expect(
      container.querySelectorAll('[data-history-value="collection"]'),
    ).toHaveLength(3);
    const eventSummary = disclosure.querySelector(":scope > summary");
    const metadataSummary = technical?.querySelector(":scope > summary");
    if (
      !(technical instanceof HTMLDetailsElement) ||
      !(eventSummary instanceof HTMLElement) ||
      !(metadataSummary instanceof HTMLElement)
    )
      throw new Error("Missing nested History disclosures");
    technical.open = true;
    metadataSummary.focus();
    // Each Escape goes to whatever the previous one left focused.
    const pressEscape = () =>
      fireEvent.keyDown(document.activeElement ?? document.body, {
        key: "Escape",
      });
    expect(
      fireEvent.keyDown(metadataSummary, { key: "Escape", isComposing: true }),
    ).toBe(true);
    expect(technical.open).toBe(true);
    expect(pressEscape()).toBe(false);
    expect(technical.open).toBe(false);
    expect(disclosure.open).toBe(true);
    expect(document.activeElement).toBe(metadataSummary);
    expect(pressEscape()).toBe(false);
    expect(disclosure.open).toBe(false);
    expect(document.activeElement).toBe(eventSummary);
    // A collapsed event is no longer a layer; its host receives this Escape.
    expect(pressEscape()).toBe(true);
    expect(document.activeElement).toBe(eventSummary);
    disclosure.open = true;
    const review = screen.getByRole("button", { name: "Review reversal" });
    review.focus();
    fireEvent.keyDown(review, { key: "Escape" });
    expect(disclosure.open).toBe(false);
    expect(document.activeElement).toBe(
      disclosure.querySelector(":scope > summary"),
    );
  });
  it("preserves declared saved field order and value distinctions across all configurations", async () => {
    const contracts = listViewContracts();
    expect(contracts).toHaveLength(17);
    for (const contract of contracts) {
      const cells = Object.fromEntries(
        contract.fields.map((field, index) => [
          field.fieldKey,
          { value: [null, false, 0, "", "Readable value"][index % 5] },
        ]),
      );
      const last = contract.fields.at(-1);
      if (last) delete cells[last.fieldKey];
      const view = render(
        <WorkbookInspectorSavedDetails
          contract={contract}
          row={{ record_id: "saved", row_version: 1, cells }}
        />,
      );
      const rows = [
        ...view.container.querySelectorAll("[data-inspector-saved-field]"),
      ];
      expect(
        rows.map((row) => row.getAttribute("data-inspector-saved-field")),
      ).toEqual(contract.fields.map((field) => field.fieldKey));
      rows.forEach((row, index) => {
        expect(
          row.querySelector("[data-inspector-saved-text]")?.textContent,
        ).toBe(
          index === rows.length - 1
            ? "Not loaded"
            : index % 5 === 4 &&
                isRecordReferenceField(contract.fields[index] ?? noReference)
              ? // A record reference never shows its stored text: without a
                // label from the server its record is unavailable.
                "Unavailable record"
              : ["Not set", "False", "0", "Empty text", "Readable value"][
                  index % 5
                ],
        );
      });
      view.unmount();
    }
    // A user reads as their name, on a line of its own as any short value.
    const decisions = requireViewContract("cartulary.view.decisions.v1");
    const named = render(
      <WorkbookInspectorSavedDetails
        contract={decisions}
        row={{
          record_id: "decision-a",
          row_version: 1,
          cells: {
            "decision.owner_user_id": {
              value: "0190a000-0000-7000-8000-000000000001",
              display_text: "Ada Example",
            },
          },
        }}
      />,
    );
    const owner = named.container.querySelector(
      '[data-inspector-saved-field="decision.owner_user_id"]',
    );
    expect(
      owner?.querySelector("[data-inspector-saved-text]")?.textContent,
    ).toBe("Ada Example");
    expect(owner?.getAttribute("data-inspector-field-layout")).toBe("property");
    named.unmount();
    // So does the saved value a retained draft is compared with.
    const changed = render(
      <WorkbookInspectorDraftFeedback
        contract={decisions}
        edit={
          {
            draft: null,
            needsResume: false,
            review: vi.fn(),
            staleFields: ["decision.owner_user_id", "decision.superseded"],
          } as unknown as WorkbookInspectorEditDraft
        }
        row={{
          record_id: "decision-a",
          row_version: 2,
          cells: {
            "decision.owner_user_id": {
              value: "0190a000-0000-7000-8000-000000000001",
              display_text: "Ada Example",
            },
          },
        }}
      />,
    );
    expect(
      screen.getAllByRole("status").map((status) => status.textContent),
    ).toEqual([
      expect.stringContaining("Saved Owner changed to Ada Example. Your draft"),
      expect.stringContaining("changed to Not loaded. Your draft"),
    ]);
    changed.unmount();
    const user = userEvent.setup();
    const write = vi.spyOn(navigator.clipboard, "writeText");
    const source = "  saved\ttext\r\nnext\n\r\n";
    const reading = (recordId: string) => (
      <WorkbookInspectorSavedDetails
        contract={hosts}
        row={{
          record_id: recordId,
          row_version: 1,
          cells: { "host.location": { value: source } },
        }}
      />
    );
    const { rerender } = render(reading("host-a"));
    const copy = screen.getByRole("button", { name: "Copy Location" });
    expect(copy.textContent).toBe("");
    expect(copy.getAttribute("title")).toBe("Copy Location");
    expect(copy.querySelector('[data-icon="copy_value"]')).not.toBeNull();
    await user.tab();
    expect(document.activeElement).toBe(copy);
    await user.keyboard("{Enter}");
    expect(write).toHaveBeenCalledWith(source);
    expect((await screen.findByRole("status")).textContent).toBe(
      "Copied saved value",
    );
    write.mockRejectedValueOnce(new Error("Clipboard unavailable"));
    await user.keyboard(" ");
    await waitFor(() =>
      expect(screen.getByRole("status").textContent).toContain("Copy failed"),
    );
    expect(document.activeElement).toBe(copy);
    rerender(reading("host-b"));
    expect(screen.queryByRole("status")).toBeNull();
  });
  it("shares one permission explanation across affected actions", () => {
    const capabilities = inspectorContextualCapabilities({
      config: hosts.inspectorConfig,
      panelId: "workflow",
    });
    render(
      <WorkbookInspectorContextualActions
        capabilities={capabilities}
        config={hosts.inspectorConfig}
        currentIncidentRole="viewer"
        disabledTokens={new Set()}
        onAction={vi.fn()}
      />,
    );
    const actions = screen.getAllByRole("button") as HTMLButtonElement[];
    // A viewer keeps the commands that need no role, such as pivots; every
    // command that needs the editor role is disabled for one shared reason.
    const restricted = capabilities.filter(
      (capability) => capability.featureGroup.minimumIncidentRole === "editor",
    );
    expect(restricted.length).toBeGreaterThan(1);
    expect(actions).toHaveLength(capabilities.length);
    const disabled = actions.filter((action) => action.disabled);
    expect(disabled.map((action) => action.textContent)).toEqual(
      restricted.map((capability) => capability.featureGroup.label),
    );
    const descriptions = new Set(
      disabled.map((action) =>
        action.getAttribute("aria-describedby")?.split(" ").at(-1),
      ),
    );
    expect(descriptions.size).toBe(1);
    expect(descriptions.has(undefined)).toBe(false);
    const sharedReason = screen.getByText("Requires the editor incident role.");
    expect(descriptions.has(sharedReason.id)).toBe(true);
    expect(
      sharedReason.compareDocumentPosition(disabled[0] as HTMLButtonElement) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });
  it("keeps different causes distinct without changing action order or enabled actions", () => {
    const capabilities = inspectorContextualCapabilities({
      config: hosts.inspectorConfig,
      panelId: "workflow",
    });
    const [first, second] = capabilities;
    if (!first || !second) throw new Error("Missing workflow actions");
    const reasons = new Map([
      [
        first.featureGroup.featureGroupKey,
        ownerInspectorDisabledReason(
          "test",
          "first_cause",
          "Wait for recovery.",
        ),
      ],
      [
        second.featureGroup.featureGroupKey,
        ownerInspectorDisabledReason(
          "test",
          "second_cause",
          "Wait for recovery.",
        ),
      ],
    ]);
    const { rerender } = render(
      <WorkbookInspectorContextualActions
        config={hosts.inspectorConfig}
        capabilities={capabilities}
        currentIncidentRole="editor"
        disabledTokens={new Set()}
        additionalDisabledReasons={reasons}
        onAction={vi.fn()}
      />,
    );
    const actions = screen.getAllByRole("button") as HTMLButtonElement[];
    expect(actions.map((action) => action.textContent)).toEqual(
      capabilities.map((capability) => capability.featureGroup.label),
    );
    expect(actions[0]?.getAttribute("aria-describedby")).not.toBe(
      actions[1]?.getAttribute("aria-describedby"),
    );
    expect(screen.getAllByText("Wait for recovery.")).toHaveLength(2);
    for (const action of actions.slice(0, 2))
      expect(action.closest("li")?.textContent).toContain("Wait for recovery.");
    reasons.delete(second.featureGroup.featureGroupKey);
    rerender(
      <WorkbookInspectorContextualActions
        config={hosts.inspectorConfig}
        capabilities={capabilities}
        currentIncidentRole="editor"
        disabledTokens={new Set()}
        additionalDisabledReasons={reasons}
        onAction={vi.fn()}
      />,
    );
    expect(actions[0]?.disabled).toBe(true);
    expect(actions[1]?.disabled).toBe(false);
    expect(
      actions[1]?.getAttribute("aria-describedby")?.split(" "),
    ).toHaveLength(1);
  });
  it("keeps record context and Close outside the scrolling section body", async () => {
    // Unmeasured section navigation uses the Sections chooser.
    const rect = HTMLElement.prototype.getBoundingClientRect;
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(
      function (this: HTMLElement) {
        return this.matches("fieldset[aria-label='Section navigation']")
          ? ({ ...rect.call(this).toJSON(), width: 0 } as DOMRect)
          : rect.call(this);
      },
    );
    const user = userEvent.setup();
    const label = "A long record label that remains available in full";
    const close = vi.fn();
    const openHistory = vi.fn();
    const retention = {
      current: null as WorkbookInspectorNavigationSelection | null,
    };
    const details = hosts.inspectorConfig.panels.find(
      (panel) => panel.panelId === "details",
    );
    const history = hosts.inspectorConfig.panels.find(
      (panel) => panel.panelId === "history",
    );
    if (!details || !history) throw new Error("Missing declared sections");
    const view = (recordId = "host-a", concealHistory = false, show = true) => (
      <WorkbookInspectorNavigationContext value={retention}>
        {show ? (
          <WorkbookInspectorShell
            accessibleLabel="Hosts inspector"
            config={hosts.inspectorConfig}
            mode="saved"
            subject={required(
              buildWorkbookInspectorSubject({
                config: hosts.inspectorConfig,
                kind: "live",
                label: recordId === "host-a" ? label : "Second host",
                recordId,
                rowVersion: 3,
                surfaceLabel: "Hosts",
              }),
            )}
            onClose={close}
            sections={[
              {
                panel: details,
                focusDestination: workbookInspectorSectionFocusDestination,
                content: (
                  <input
                    aria-label="Unfinished field"
                    defaultValue="Retained value"
                  />
                ),
              },
              ...(concealHistory
                ? []
                : [
                    {
                      panel: history,
                      focusDestination:
                        workbookInspectorSectionFocusDestination,
                      content: (
                        <button
                          data-inspector-section-entry
                          type="button"
                          onClick={openHistory}
                        >
                          Open history
                        </button>
                      ),
                    },
                  ]),
            ]}
            feedback={<button type="button">Last section action</button>}
          />
        ) : null}
      </WorkbookInspectorNavigationContext>
    );
    const { rerender } = render(view());
    const shell = screen.getByRole("complementary");
    const body = shell.querySelector("[data-inspector-scroll-body]");
    expect(body).not.toBeNull();
    expect(
      body?.contains(screen.getByRole("button", { name: "Close inspector" })),
    ).toBe(false);
    expect(
      body?.contains(screen.getByRole("button", { name: /^Sections:/ })),
    ).toBe(false);
    expect(body?.contains(shell.querySelector("header h2"))).toBe(false);
    expect(
      body?.contains(
        screen.getByRole("button", { name: "Last section action" }),
      ),
    ).toBe(true);
    expect(body?.querySelector("details")?.textContent).toContain(label);
    const field = screen.getByRole("textbox", { name: "Unfinished field" });
    await user.type(field, " plus draft");
    if (!(body instanceof HTMLElement)) throw new Error("Missing scroll body");
    let scrollHeight = 500;
    Object.defineProperty(body, "clientHeight", {
      configurable: true,
      get: () => 100,
    });
    Object.defineProperty(body, "scrollHeight", {
      configurable: true,
      get: () => scrollHeight,
    });
    body.scrollTop = 400;
    fireEvent.scroll(body);
    expect(screen.getByText("Sections: History")).not.toBeNull();
    expect(document.activeElement).toBe(field);
    scrollHeight = 99;
    body.scrollTop = 0;
    fireEvent.scroll(body);
    expect(screen.getByText("Sections: Details")).not.toBeNull();
    expect(document.activeElement).toBe(field);
    expect(openHistory).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: /^Sections:/ }));
    await user.click(screen.getByRole("button", { name: "Details" }));
    expect(document.activeElement).toBe(
      screen.getByRole("heading", { name: "Details" }),
    );
    await user.tab();
    expect(document.activeElement).toBe(field);
    await user.click(screen.getByRole("button", { name: /^Sections:/ }));
    await user.click(screen.getByRole("button", { name: "History" }));
    expect(screen.getByRole("button", { name: "Open history" })).toBe(
      document.activeElement,
    );
    expect(openHistory).not.toHaveBeenCalled();
    expect(field).toBe(
      screen.getByRole("textbox", { name: "Unfinished field" }),
    );
    expect((field as HTMLInputElement).value).toBe("Retained value plus draft");
    // This body cannot scroll, so placing History dispatches no scroll event:
    // a scroll here would be the reader's and would resume passive selection.
    expect(screen.getByText("Sections: History")).not.toBeNull();
    expect(openHistory).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Open history" })).toBe(
      document.activeElement,
    );
    await user.click(screen.getByRole("button", { name: /^Sections:/ }));
    await user.tab();
    await user.keyboard("{Escape}");
    expect(
      screen.queryByRole("navigation", { name: "Inspector sections" }),
    ).toBeNull();
    expect(screen.getByRole("button", { name: /^Sections:/ })).toBe(
      document.activeElement,
    );
    expect(close).not.toHaveBeenCalled();
    rerender(view("host-a", false, false));
    rerender(view());
    expect(screen.getByText("Sections: History")).not.toBeNull();
    const reopenedField = screen.getByRole("textbox", {
      name: "Unfinished field",
    });
    const context = () => screen.getByText("Record context").closest("details");
    const metadata = () =>
      screen.getByText("Technical details").closest("details");
    await user.click(screen.getByText("Record context"));
    await user.click(screen.getByText("Technical details"));
    expect(context()?.open).toBe(true);
    expect(metadata()?.open).toBe(true);
    rerender(view());
    expect(context()?.open).toBe(true);
    expect(metadata()?.open).toBe(true);
    rerender(view("host-b"));
    expect(context()?.open).toBe(false);
    expect(metadata()?.open).toBe(false);
    expect(context()?.textContent).toContain("Second host");
    expect(screen.queryAllByText(label)).toHaveLength(0);
    expect(screen.queryByText("host-a")).toBeNull();
    expect(screen.getByRole("textbox", { name: "Unfinished field" })).toBe(
      reopenedField,
    );
    expect(screen.getByText("Sections: Details")).not.toBeNull();
    // An expanded disclosure holding focus is one Escape layer below Close.
    const fieldValue = (reopenedField as HTMLInputElement).value;
    for (const [summary, disclosure] of [
      [screen.getByText("Record context"), context],
      [screen.getByText("Technical details"), metadata],
    ] as const) {
      const closed = close.mock.calls.length;
      await user.click(summary);
      expect(disclosure()?.open).toBe(true);
      summary.focus();
      await user.keyboard("{Escape}");
      expect(disclosure()?.open).toBe(false);
      expect(document.activeElement).toBe(summary);
      expect(close).toHaveBeenCalledTimes(closed);
      await user.keyboard("{Escape}");
      expect(close).toHaveBeenCalledTimes(closed + 1);
    }
    expect((reopenedField as HTMLInputElement).value).toBe(fieldValue);
    // An explicit destination wins without going through the navigation control.
    fireEvent.focus(screen.getByRole("button", { name: "Open history" }));
    expect(screen.getByText("Sections: History")).not.toBeNull();
    screen.getByRole("button", { name: "Open history" }).focus();
    rerender(view("host-b", true));
    expect(screen.queryByRole("button", { name: "Open history" })).toBeNull();
    expect(screen.getByRole("button", { name: /^Sections:/ })).toBe(
      document.activeElement,
    );
    await user.click(screen.getByRole("button", { name: /^Sections:/ }));
    expect(screen.queryByRole("button", { name: "History" })).toBeNull();
    expect(screen.getByText("Sections: Details")).not.toBeNull();
  });
  it("conceals a held subject and restores it in place without moving focus", () => {
    const close = vi.fn();
    const details = hosts.inspectorConfig.panels.find(
      (panel) => panel.panelId === "details",
    );
    if (!details) throw new Error("Missing declared sections");
    const subject = required(
      buildWorkbookInspectorSubject({
        config: hosts.inspectorConfig,
        kind: "live",
        label: "Protected host label",
        recordId: "host-a",
        rowVersion: 3,
        surfaceLabel: "Hosts",
      }),
    );
    const view = (concealed: boolean) => (
      <>
        <button type="button">Outside</button>
        <WorkbookInspectorShell
          accessibleLabel="Hosts inspector"
          config={hosts.inspectorConfig}
          mode="saved"
          subject={subject}
          concealed={concealed}
          onClose={close}
          sections={[
            {
              panel: details,
              focusDestination: workbookInspectorSectionFocusDestination,
              content: (
                <input
                  aria-label="Unfinished field"
                  defaultValue="Retained value"
                />
              ),
            },
          ]}
          feedback={<p>Protected feedback</p>}
        />
      </>
    );
    const { rerender } = render(view(false));
    const shell = screen.getByRole("complementary");
    screen.getByRole("textbox", { name: "Unfinished field" }).focus();
    // Concealment removes contents, labels, feedback and focus destinations
    // together; focus removed with them goes to Close (Design §12.7).
    rerender(view(true));
    expect(shell.getAttribute("data-inspector-state")).toBe("concealed");
    expect(shell.querySelector("header h2")?.textContent).toBe(
      "Hosts inspector",
    );
    expect(shell.textContent).not.toContain("Protected host label");
    expect(shell.textContent).not.toContain("Protected feedback");
    expect(shell.textContent).not.toContain("host-a");
    expect(
      screen.queryByRole("textbox", { name: "Unfinished field" }),
    ).toBeNull();
    expect(screen.queryByRole("button", { name: /^Sections:/ })).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Close inspector" }),
    );
    // Restoration exposes the same subject in place and moves no focus.
    const outside = screen.getByRole("button", { name: "Outside" });
    outside.focus();
    rerender(view(false));
    expect(screen.getByRole("complementary")).toBe(shell);
    expect(shell.getAttribute("data-inspector-state")).toBe("ready");
    expect(shell.querySelector("header h2")?.textContent).toBe(
      "Protected host label",
    );
    expect(
      (
        screen.getByRole("textbox", {
          name: "Unfinished field",
        }) as HTMLInputElement
      ).value,
    ).toBe("Retained value");
    expect(document.activeElement).toBe(outside);
    expect(close).not.toHaveBeenCalled();
  });

  it("admits nearest focus only for available current section targets without opening disclosures", () => {
    const navigation = {
      current: null as WorkbookInspectorExplicitNavigation | null,
    };
    const view = (recordId = "host-a", admitted = true) => (
      <WorkbookInspectorShell
        accessibleLabel="Hosts inspector"
        config={hosts.inspectorConfig}
        mode="saved"
        subject={required(
          buildWorkbookInspectorSubject({
            config: hosts.inspectorConfig,
            kind: "live",
            label: "Host",
            recordId,
            rowVersion: 3,
            surfaceLabel: "Hosts",
          }),
        )}
        onClose={vi.fn()}
        explicitNavigationRef={(current) => {
          navigation.current = current;
        }}
        sections={
          admitted
            ? [
                {
                  panel: required(relationshipsPanel),
                  focusDestination: workbookInspectorSectionFocusDestination,
                  content: (
                    <>
                      <button type="button">Available mention</button>
                      <details>
                        <summary>Disclosure</summary>
                        <button type="button">Concealed mention</button>
                      </details>
                    </>
                  ),
                },
              ]
            : []
        }
      />
    );
    const rendered = render(view());
    const available = screen.getByRole("button", { name: "Available mention" });
    const concealed = screen.getByText("Concealed mention");
    const disclosure = concealed.closest("details");
    const focus = (target: HTMLElement) => {
      let result: ReturnType<WorkbookInspectorExplicitNavigation> | undefined;
      act(() => {
        result = navigation.current?.("relationships", target, "nearest");
      });
      return result;
    };
    available.focus();
    expect(focus(concealed)).toBe("pending");
    expect(disclosure?.open).toBe(false);
    expect(document.activeElement).toBe(available);
    for (const [attribute, value] of [
      ["hidden", ""],
      ["aria-hidden", "true"],
      ["inert", ""],
      ["disabled", ""],
    ]) {
      available.setAttribute(attribute ?? "", value ?? "");
      available.blur();
      expect(focus(available)).toBe("pending");
      expect(document.activeElement).not.toBe(available);
      available.removeAttribute(attribute ?? "");
    }
    for (const style of [
      "display:none",
      "visibility:hidden",
      "visibility:collapse",
    ]) {
      available.setAttribute("style", style);
      expect(focus(available)).toBe("pending");
      available.removeAttribute("style");
    }
    const foreign = document.createElement("button");
    document.body.append(foreign);
    expect(focus(foreign)).toBe("pending");
    expect(focus(available)).toBe("applied");
    act(() => {
      expect(navigation.current?.("relationships", concealed)).toBe("applied");
    });
    expect(disclosure?.open).toBe(true);
    expect(document.activeElement).toBe(concealed);
    const captured = navigation.current;
    rendered.rerender(view("host-b"));
    act(() => {
      expect(captured?.("relationships", available, "nearest")).toBe(
        "unavailable",
      );
    });
    rendered.rerender(view("host-b", false));
    expect(focus(available)).toBe("unavailable");
    expect(available.isConnected).toBe(false);
    foreign.focus();
    rendered.unmount();
    expect(navigation.current).toBeNull();
    act(() => {
      captured?.("relationships", available, "nearest");
    });
    expect(document.activeElement).toBe(foreign);
    foreign.remove();
  });

  it("keeps an explicit destination current through its body scroll, then resumes passive selection", () => {
    const resize = stubResizeObservers();
    const details = hosts.inspectorConfig.panels.find(
      (panel) => panel.panelId === "details",
    );
    const history = hosts.inspectorConfig.panels.find(
      (panel) => panel.panelId === "history",
    );
    if (!details || !history) throw new Error("Missing declared sections");
    const navigation = {
      current: null as WorkbookInspectorExplicitNavigation | null,
    };
    const cancelPending = vi.fn();
    const view = (showHistory: boolean) => (
      <WorkbookInspectorShell
        accessibleLabel="Hosts inspector"
        config={hosts.inspectorConfig}
        mode="saved"
        subject={required(
          buildWorkbookInspectorSubject({
            config: hosts.inspectorConfig,
            kind: "live",
            label: "Host",
            recordId: "host-a",
            rowVersion: 3,
            surfaceLabel: "Hosts",
          }),
        )}
        onClose={vi.fn()}
        onDeliberateNavigation={cancelPending}
        explicitNavigationRef={(current) => {
          navigation.current = current;
        }}
        sections={[
          {
            panel: details,
            content: (
              <input aria-label="Retained Details draft" defaultValue="raw" />
            ),
            focusDestination: workbookInspectorSectionFocusDestination,
          },
          ...(showHistory
            ? [
                {
                  panel: history,
                  content: (
                    <button data-inspector-section-entry type="button">
                      Open history
                    </button>
                  ),
                  focusDestination: workbookInspectorSectionFocusDestination,
                },
              ]
            : []),
        ]}
      />
    );
    const { rerender } = render(view(true));
    const body = document.querySelector<HTMLElement>(
      "[data-inspector-scroll-body]",
    );
    const detailsSection = screen.getByTestId(
      workbookInspectorPanelTestId(hosts.viewSchemaId, "details"),
    );
    const historySection = screen.getByTestId(
      workbookInspectorPanelTestId(hosts.viewSchemaId, "history"),
    );
    const openHistory = screen.getByRole("button", { name: "Open history" });
    if (!body) throw new Error("Missing inspector body");
    Object.defineProperties(body, {
      clientHeight: { configurable: true, value: 100 },
      offsetHeight: { configurable: true, value: 20 },
      scrollHeight: { configurable: true, value: 500 },
    });
    const rect = (top: number) =>
      ({
        top,
        bottom: top + 20,
        left: 0,
        right: 100,
        x: 0,
        y: top,
        width: 100,
        height: 20,
        toJSON: () => ({}),
      }) as DOMRect;
    const bounds = vi.spyOn(body, "getBoundingClientRect");
    bounds.mockReturnValue(rect(0));
    act(() => resize(body));
    vi.spyOn(detailsSection, "getBoundingClientRect").mockImplementation(() =>
      rect(-body.scrollTop),
    );
    const historyTop = 220;
    vi.spyOn(historySection, "getBoundingClientRect").mockImplementation(() =>
      rect(historyTop - body.scrollTop),
    );
    vi.spyOn(openHistory, "getBoundingClientRect").mockImplementation(() =>
      rect(historyTop - body.scrollTop),
    );
    const documentTop = window.scrollY;
    act(() => {
      expect(navigation.current?.("history", openHistory)).toBe("applied");
    });
    expect(body.scrollTop).toBe(220);
    expect(window.scrollY).toBe(documentTop);
    expect(openHistory).toBe(document.activeElement);
    expect(
      screen
        .getByRole("button", { name: "History" })
        .getAttribute("aria-current"),
    ).toBe("location");
    fireEvent.scroll(body);
    expect(cancelPending).not.toHaveBeenCalled();
    expect(
      screen
        .getByRole("button", { name: "History" })
        .getAttribute("aria-current"),
    ).toBe("location");
    // A clamp can dispatch scroll before or after the body resize observer.
    // Neither ordering represents a deliberate cancellation of owner work.
    bounds.mockReturnValue({ ...rect(0), width: 120 });
    body.scrollTop = 210;
    fireEvent.scroll(body);
    act(() => resize(body));
    bounds.mockReturnValue({ ...rect(0), width: 130 });
    body.scrollTop = 200;
    act(() => resize(body));
    fireEvent.scroll(body);
    expect(cancelPending).not.toHaveBeenCalled();
    expect(
      screen
        .getByRole("button", { name: "History" })
        .getAttribute("aria-current"),
    ).toBe("location");
    body.scrollTop = 0;
    fireEvent.scroll(body);
    bounds.mockReturnValue(rect(0));
    act(() => resize(body));
    expect(cancelPending).toHaveBeenCalledTimes(1);
    expect(
      screen
        .getByRole("button", { name: "Details" })
        .getAttribute("aria-current"),
    ).toBe("location");
    expect(openHistory).toBe(document.activeElement);
    rerender(view(false));
    expect(navigation.current?.("history", null)).toBe("unavailable");
    expect(
      (
        screen.getByRole("textbox", {
          name: "Retained Details draft",
        }) as HTMLInputElement
      ).value,
    ).toBe("raw");
  });
  /** Hosts Details and History in a 100px body with stubbed geometry. */
  function mountReadingPosition({ attention = false } = {}) {
    const resize = stubResizeObservers();
    const details = hosts.inspectorConfig.panels.find(
      (panel) => panel.panelId === "details",
    );
    const history = hosts.inspectorConfig.panels.find(
      (panel) => panel.panelId === "history",
    );
    if (!details || !history) throw new Error("Missing declared sections");
    const navigation = {
      current: null as WorkbookInspectorExplicitNavigation | null,
    };
    const cancelPending = vi.fn();
    const work = (workId: string) => ({
      workId,
      viewSchemaId: hosts.viewSchemaId,
      recordId: "host-a",
      category: "draft" as const,
      label: `Unsaved ${workId}`,
      order: 0,
      isCurrent: () => true,
      destination: (element: HTMLElement) =>
        element.querySelector<HTMLElement>("input"),
      actions: [],
    });
    const view = ({ recordId = "host-a", showHistory = true } = {}) => (
      <WorkbookInspectorShell
        accessibleLabel="Hosts inspector"
        config={hosts.inspectorConfig}
        mode="saved"
        subject={required(
          buildWorkbookInspectorSubject({
            config: hosts.inspectorConfig,
            kind: "live",
            label: "Host",
            recordId,
            rowVersion: 3,
            surfaceLabel: "Hosts",
          }),
        )}
        onClose={vi.fn()}
        onDeliberateNavigation={cancelPending}
        explicitNavigationRef={(current) => {
          navigation.current = current;
        }}
        sections={[
          {
            panel: details,
            content: (
              <>
                <input aria-label="Retained Details draft" defaultValue="raw" />
                <details>
                  <summary>Owner disclosure</summary>
                  <button type="button">Disclosed control</button>
                </details>
              </>
            ),
            focusDestination: workbookInspectorSectionFocusDestination,
            ...(attention
              ? { attention: [work("first"), work("second")] }
              : {}),
          },
          ...(showHistory
            ? [
                {
                  panel: history,
                  content: (
                    <>
                      <button data-inspector-section-entry type="button">
                        Open history
                      </button>
                      <button type="button">Show older history</button>
                      <fieldset data-inspector-editor-field="history.note">
                        <legend>History note</legend>
                        <textarea aria-label="History note" />
                      </fieldset>
                    </>
                  ),
                  focusDestination: workbookInspectorSectionFocusDestination,
                },
              ]
            : []),
        ]}
      />
    );
    const { rerender } = render(view());
    const body = document.querySelector<HTMLElement>(
      "[data-inspector-scroll-body]",
    );
    if (!body) throw new Error("Missing inspector body");
    const detailsSection = screen.getByTestId(
      workbookInspectorPanelTestId(hosts.viewSchemaId, "details"),
    );
    const historySection = screen.getByTestId(
      workbookInspectorPanelTestId(hosts.viewSchemaId, "history"),
    );
    const openHistory = screen.getByRole("button", { name: "Open history" });
    Object.defineProperties(body, {
      clientHeight: { configurable: true, value: 100 },
      offsetHeight: { configurable: true, value: 20 },
      scrollHeight: { configurable: true, value: 500 },
    });
    const rect = (top: number) =>
      ({
        top,
        bottom: top + 20,
        left: 0,
        right: 100,
        x: 0,
        y: top,
        width: 100,
        height: 20,
        toJSON: () => ({}),
      }) as DOMRect;
    vi.spyOn(body, "getBoundingClientRect").mockReturnValue(rect(0));
    act(() => resize(body));
    // Positions within the body's content, before scrolling.
    const content = { details: 0, history: 220 };
    vi.spyOn(detailsSection, "getBoundingClientRect").mockImplementation(() =>
      rect(content.details - body.scrollTop),
    );
    vi.spyOn(historySection, "getBoundingClientRect").mockImplementation(() =>
      rect(content.history - body.scrollTop),
    );
    // The History section may scroll its own content, which moves what it
    // holds and leaves the section's box where it is.
    vi.spyOn(openHistory, "getBoundingClientRect").mockImplementation(() =>
      rect(content.history - historySection.scrollTop - body.scrollTop),
    );
    const olderHistory = screen.getByRole("button", {
      name: "Show older history",
    });
    vi.spyOn(olderHistory, "getBoundingClientRect").mockImplementation(() =>
      rect(content.history + 40 - historySection.scrollTop - body.scrollTop),
    );
    const editor = screen.getByRole("textbox", { name: "History note" });
    vi.spyOn(editor, "getBoundingClientRect").mockImplementation(() =>
      rect(content.history + 80 - body.scrollTop),
    );
    const draft = screen.getByRole("textbox", {
      name: "Retained Details draft",
    });
    vi.spyOn(draft, "getBoundingClientRect").mockImplementation(() =>
      rect(content.details + 30 - body.scrollTop),
    );
    // Only the elements positioned here have boxes in the body; the test
    // setup's fixed fallback box would otherwise stay put under scrolling.
    const fallback = HTMLElement.prototype.getBoundingClientRect;
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(
      function (this: HTMLElement) {
        return body.contains(this) && this !== body
          ? ({
              ...rect(0),
              bottom: 0,
              height: 0,
              right: 0,
              width: 0,
            } as DOMRect)
          : fallback.call(this);
      },
    );
    const current = () =>
      screen
        .getAllByRole("button", { name: /^(Details|History)$/ })
        .find((button) => button.getAttribute("aria-current") === "location")
        ?.textContent;
    return {
      body,
      cancelPending,
      content,
      current,
      detailsSection,
      draft,
      editor,
      historySection,
      olderHistory,
      openHistory,
      rerender: (next: Parameters<typeof view>[0]) => rerender(view(next)),
      // Content above History loads, expands or collapses.
      settleAbove: (history: number) => {
        content.history = history;
        act(() => resize(detailsSection));
      },
      placeHistory: () => {
        act(() => {
          expect(navigation.current?.("history", openHistory)).toBe("applied");
        });
        expect(body.scrollTop).toBe(content.history);
      },
      navigation,
    };
  }
  it("holds the reading position while content above settles", async () => {
    const reading = mountReadingPosition();
    const { body, openHistory } = reading;
    const disclosure = screen
      .getByText("Owner disclosure")
      .closest("details") as HTMLDetailsElement;
    // A first open shows Details from the top of the body, so unfinished work
    // arriving above it stays in view.
    expect(body.scrollTop).toBe(0);
    reading.content.details = 60;
    reading.settleAbove(280);
    expect(body.scrollTop).toBe(0);
    reading.content.details = 0;
    reading.settleAbove(220);
    reading.placeHistory();
    expect(reading.current()).toBe("History");
    // Growth above the destination, then a shrink, keep it in place without
    // moving focus, cancelling owner work or opening a disclosure.
    reading.settleAbove(320);
    expect(body.scrollTop).toBe(320);
    reading.settleAbove(180);
    expect(body.scrollTop).toBe(180);
    expect(openHistory).toBe(document.activeElement);
    expect(reading.current()).toBe("History");
    expect(reading.cancelPending).not.toHaveBeenCalled();
    expect(disclosure.open).toBe(false);
    // Focus moving on within the body makes that control the reading position.
    act(() => reading.olderHistory.focus());
    reading.settleAbove(260);
    expect(body.scrollTop).toBe(260);
    expect(reading.olderHistory).toBe(document.activeElement);
    // A reader scroll makes the element then at the usable top the reading
    // position: here Open history, which then keeps its place.
    body.scrollTop = 270;
    fireEvent.scroll(body);
    expect(reading.cancelPending).toHaveBeenCalledTimes(1);
    reading.settleAbove(300);
    expect(body.scrollTop).toBe(310);
    reading.settleAbove(240);
    expect(body.scrollTop).toBe(250);
    expect(reading.current()).toBe("History");
    expect(disclosure.open).toBe(false);
    // Content committed above the position is met in the same turn, before
    // its resize notification: a pointer released before the next frame
    // still finds the control where it was pressed.
    const commitAbove = async (history: number) => {
      reading.content.history = history;
      reading.detailsSection.append(document.createElement("p"));
      await Promise.resolve();
    };
    await commitAbove(300);
    expect(body.scrollTop).toBe(310);
    // Focus is more recent than a body movement whose scroll event is still
    // to come, so the focused control is held and that event changes nothing.
    body.scrollTop = 290;
    act(() => openHistory.focus());
    await commitAbove(340);
    expect(body.scrollTop).toBe(330);
    fireEvent.scroll(body);
    expect(reading.cancelPending).toHaveBeenCalledTimes(1);
    reading.settleAbove(380);
    expect(body.scrollTop).toBe(370);
    // A movement not yet reported and not followed by focus may be the
    // reader's: the change waits for its scroll event to decide.
    body.scrollTop = 350;
    await commitAbove(420);
    expect(body.scrollTop).toBe(350);
    // A scrollport inside the body scrolls its own content. That moves the
    // focused control and changes no content, so the body stays where it is;
    // content committed above still moves the body by its own height.
    fireEvent.scroll(body);
    act(() => reading.olderHistory.focus());
    expect(reading.historySection.contains(reading.olderHistory)).toBe(true);
    reading.historySection.scrollTop = 30;
    await commitAbove(420);
    expect(body.scrollTop).toBe(350);
    await commitAbove(450);
    expect(body.scrollTop).toBe(380);
    // A press is heard before the focus it causes. With the reading position
    // above it, content that commits inside the press, before focus reaches
    // the pressed control, leaves that control where it was pressed.
    body.scrollTop = 10;
    fireEvent.scroll(body);
    await commitAbove(470);
    expect(body.scrollTop).toBe(10);
    fireEvent.pointerDown(openHistory);
    await commitAbove(500);
    expect(body.scrollTop).toBe(40);
    // The focus the press causes takes over from the same place.
    act(() => openHistory.focus());
    fireEvent.pointerUp(openHistory);
    await commitAbove(520);
    expect(body.scrollTop).toBe(60);
    // A press is also more recent than a body movement whose scroll event is
    // still to come. A press that moves no focus ends at its release, and the
    // body stays where the press left it.
    body.scrollTop = 10;
    fireEvent.scroll(body);
    const readerScrolls = reading.cancelPending.mock.calls.length;
    body.scrollTop = 30;
    fireEvent.pointerDown(reading.olderHistory);
    await commitAbove(560);
    expect(body.scrollTop).toBe(70);
    fireEvent.scroll(body);
    expect(reading.cancelPending).toHaveBeenCalledTimes(readerScrolls);
    fireEvent.pointerUp(reading.olderHistory);
    reading.settleAbove(560);
    expect(body.scrollTop).toBe(70);
  });
  it("ends a reading-position placement when the reader, focus, a reveal, navigation, retargeting or concealment takes over", async () => {
    const user = userEvent.setup();
    const endings: [
      string,
      (
        reading: ReturnType<typeof mountReadingPosition>,
      ) => void | Promise<void>,
      { attention?: boolean }?,
    ][] = [
      [
        "reader scroll",
        ({ body }) => {
          body.scrollTop = 10;
          fireEvent.scroll(body);
        },
      ],
      [
        "focus within the body",
        ({ draft }) => {
          act(() => draft.focus());
        },
      ],
      // A field editor keeps its own control in view, so focus in one, and a
      // scroll while it has focus, leave the body to the editor.
      [
        "field editor focus",
        ({ editor }) => {
          act(() => editor.focus());
        },
      ],
      [
        "reader scroll while a field editor has focus",
        ({ body, editor }) => {
          act(() => editor.focus());
          body.scrollTop = 230;
          fireEvent.scroll(body);
        },
      ],
      [
        "owner reveal",
        async () => {
          await user.click(
            screen.getByRole("button", { name: "Unfinished work (2)" }),
          );
        },
        { attention: true },
      ],
      [
        "newer deliberate navigation",
        ({ navigation }) => {
          act(() => {
            expect(
              navigation.current?.(
                "details",
                screen.getByRole("textbox", { name: "Retained Details draft" }),
              ),
            ).toBe("applied");
          });
        },
      ],
      [
        "retargeting",
        ({ rerender }) => {
          rerender({ recordId: "host-b" });
        },
      ],
      [
        "concealment",
        ({ rerender, current }) => {
          rerender({ showHistory: false });
          expect(current()).toBe("Details");
        },
      ],
    ];
    for (const [ending, end, options] of endings) {
      const reading = mountReadingPosition(options);
      reading.placeHistory();
      await end(reading);
      const position = reading.body.scrollTop;
      reading.settleAbove(reading.content.history + 100);
      expect(reading.body.scrollTop, ending).toBe(position);
      cleanup();
      vi.restoreAllMocks();
    }
    // A placement that could not move the body leaves nothing to mistake a
    // later scroll for: a reader scroll to the same position is the reader's.
    const reading = mountReadingPosition();
    reading.placeHistory();
    fireEvent.scroll(reading.body);
    expect(reading.cancelPending).not.toHaveBeenCalled();
    reading.placeHistory();
    fireEvent.scroll(reading.body);
    expect(reading.cancelPending).toHaveBeenCalledTimes(1);
  });
  it("measures navigation and fences owner attention without invoking commands", async () => {
    const user = userEvent.setup();
    let width = 300;
    // CSS zoom scales rendered boxes but leaves clientWidth in layout pixels.
    let zoom = 1;
    const size = vi
      .spyOn(HTMLElement.prototype, "clientWidth", "get")
      .mockImplementation(() => width);
    const original = HTMLElement.prototype.getBoundingClientRect;
    const box = (inline: number) => ({
      width: inline * zoom,
      height: 28 * zoom,
      x: 0,
      y: 0,
      top: 0,
      left: 0,
      right: inline * zoom,
      bottom: 28 * zoom,
      toJSON: () => ({}),
    });
    const rect = vi
      .spyOn(HTMLElement.prototype, "getBoundingClientRect")
      .mockImplementation(function (this: Element) {
        if (this.hasAttribute("data-inspector-navigation-measure"))
          return box(300);
        return this.matches("fieldset[aria-label='Section navigation']")
          ? box(width)
          : original.call(this);
      });
    let authorized = true;
    const command = vi.fn();
    const details = hosts.inspectorConfig.panels[0];
    if (!details) throw new Error("Missing details");
    const subject = required(
      buildWorkbookInspectorSubject({
        config: hosts.inspectorConfig,
        kind: "live",
        label: "Host",
        recordId: "host-a",
        rowVersion: 1,
        surfaceLabel: "Hosts",
      }),
    );
    const attention = {
      workId: "draft-a",
      viewSchemaId: subject.viewSchemaId,
      recordId: subject.recordId,
      category: "draft" as const,
      label: "Unsaved location",
      order: 0,
      isCurrent: () => authorized,
      destination: (element: HTMLElement) =>
        element.querySelector<HTMLElement>("input"),
      actions: [{ label: "Resume original", invoke: command }],
    };
    const view = () => (
      <WorkbookInspectorShell
        accessibleLabel="Host inspector"
        config={hosts.inspectorConfig}
        mode="saved"
        subject={subject}
        onClose={vi.fn()}
        sections={[
          {
            panel: details,
            content: <input aria-label="Original field" />,
            focusDestination: workbookInspectorSectionFocusDestination,
            attention: [
              attention,
              attention,
              { ...attention, workId: "other-record", recordId: "host-b" },
            ],
          },
        ]}
      />
    );
    // Web fonts finish loading after the first measurement.
    const fonts = Object.assign(new EventTarget(), { status: "loaded" });
    Object.defineProperty(document, "fonts", {
      configurable: true,
      value: fonts,
    });
    try {
      const { rerender } = render(view());
      expect(screen.queryByRole("button", { name: /^Sections:/ })).toBeNull();
      // Zoom scales the labels and their container alike; equality still fits.
      zoom = 1.25;
      fireEvent(window, new Event("resize"));
      expect(screen.queryByRole("button", { name: /^Sections:/ })).toBeNull();
      expect(
        screen.getByRole("button", { name: "View: Unsaved location" }),
      ).not.toBeNull();
      await user.click(
        screen.getByRole("button", { name: "View: Unsaved location" }),
      );
      expect(screen.getByRole("textbox", { name: "Original field" })).toBe(
        document.activeElement,
      );
      expect(command).not.toHaveBeenCalled();
      screen.getByRole("button", { name: details.label }).focus();
      width = 299;
      fireEvent(window, new Event("resize"));
      expect(screen.getByRole("button", { name: /^Sections:/ })).toBe(
        document.activeElement,
      );
      await user.click(screen.getByRole("button", { name: /^Sections:/ }));
      width = 400;
      fireEvent(window, new Event("resize"));
      expect(
        screen
          .getByRole("button", { name: /^Sections:/ })
          .getAttribute("aria-expanded"),
      ).toBe("true");
      await user.keyboard("{Escape}");
      expect(screen.queryByRole("button", { name: /^Sections:/ })).toBeNull();
      expect(screen.getByRole("button", { name: details.label })).toBe(
        document.activeElement,
      );
      // A loading web font leaves the labels unmeasured, so Sections stands
      // in until the font's loadingdone measures them again.
      fonts.status = "loading";
      fireEvent(window, new Event("resize"));
      expect(screen.getByRole("button", { name: /^Sections:/ })).toBe(
        document.activeElement,
      );
      fonts.status = "loaded";
      act(() => {
        fonts.dispatchEvent(new Event("loadingdone"));
      });
      expect(screen.queryByRole("button", { name: /^Sections:/ })).toBeNull();
      expect(screen.getByRole("button", { name: details.label })).toBe(
        document.activeElement,
      );
      await user.click(
        screen.getByRole("button", { name: "Unsaved location" }),
      );
      expect(screen.getByRole("textbox", { name: "Original field" })).toBe(
        document.activeElement,
      );
      expect(command).not.toHaveBeenCalled();
      authorized = false;
      rerender(view());
      expect(screen.queryByText("Unsaved location")).toBeNull();
      expect(
        screen.queryByRole("button", { name: /Unfinished work/ }),
      ).toBeNull();
      rerender(
        <WorkbookInspectorShell
          accessibleLabel="Host inspector"
          config={hosts.inspectorConfig}
          mode="saved"
          subject={subject}
          onClose={vi.fn()}
          sections={[]}
        />,
      );
      expect(screen.queryByRole("navigation")).toBeNull();
      expect(document.activeElement).toBe(
        screen.getByRole("button", { name: "Close inspector" }),
      );
    } finally {
      size.mockRestore();
      rect.mockRestore();
      Reflect.deleteProperty(document, "fonts");
    }
  });
  it("validates one live or deleted subject boundary and rejects invalid identity", () => {
    const live = buildWorkbookInspectorSubject({
      config: hosts.inspectorConfig,
      kind: "live",
      label: "Host alpha",
      recordId: "  host-a  ",
      rowVersion: 3,
      surfaceLabel: "Hosts",
    });
    expect(live).toEqual({
      kind: "live",
      label: "Host alpha",
      recordId: "host-a",
      rowVersion: 3,
      surfaceLabel: "Hosts",
      viewSchemaId: hosts.viewSchemaId,
    });
    expect(
      buildWorkbookInspectorSubject({
        config: hosts.inspectorConfig,
        kind: "deleted",
        label: "Deleted host",
        recordId: "host-a",
        rowVersion: 4,
        surfaceLabel: "Hosts",
      }),
    ).toMatchObject({ kind: "deleted", stateLabel: "Deleted" });
    for (const identity of [
      { recordId: "", rowVersion: 1 },
      { recordId: "   ", rowVersion: 1 },
      { recordId: "host-a", rowVersion: 0 },
      { recordId: "host-a", rowVersion: -1 },
      { recordId: "host-a", rowVersion: 1.5 },
    ]) {
      expect(
        buildWorkbookInspectorSubject({
          config: hosts.inspectorConfig,
          kind: "live",
          label: "Host alpha",
          surfaceLabel: "Hosts",
          ...identity,
        }),
      ).toBeNull();
    }
    expect(live).not.toBeNull();
    if (live === null) return;
    expect(
      workbookInspectorSubjectsEqual(live, {
        ...live,
        label: "Renamed host",
        surfaceLabel: "Host records",
      }),
    ).toBe(true);
    expect(
      updateWorkbookInspectorSubject(live, {
        kind: "live",
        recordId: " host-a ",
        rowVersion: 3,
      }),
    ).toBe(live);
    expect(
      workbookInspectorSubjectsEqual(live, {
        ...live,
        kind: "deleted",
        stateLabel: "Deleted",
      }),
    ).toBe(false);
  });

  it("renders declared panels once in order for live, only History for deleted, and only explicit creation content for null", () => {
    const live = buildWorkbookInspectorSubject({
      config: hosts.inspectorConfig,
      kind: "live",
      label: "Host alpha",
      recordId: "host-a",
      rowVersion: 3,
      surfaceLabel: "Hosts",
    });
    const deleted = buildWorkbookInspectorSubject({
      config: hosts.inspectorConfig,
      kind: "deleted",
      label: "Deleted host",
      recordId: "host-a",
      rowVersion: 4,
      surfaceLabel: "Hosts",
    });
    if (!live || !deleted) throw new Error("Missing subject fixture");
    const props = {
      config: hosts.inspectorConfig,
      currentIncidentRole: "admin" as const,
      disabledTokens: new Set<InspectorDisabledCondition>(),
      onContextualAction: vi.fn(),
    };
    const { rerender } = render(
      <WorkbookInspectorDeclaredPanelList
        {...props}
        modelsByPanel={{
          details: inspectorPanel(
            savedInspectorRegion("saved", {
              kind: "populated",
              content: <p>Details content</p>,
            }),
          ),
          evidence: inspectorPanel(
            savedInspectorRegion("saved", {
              kind: "populated",
              content: <p>Evidence content</p>,
            }),
          ),
          history: inspectorPanel(
            savedInspectorRegion("saved", {
              kind: "populated",
              content: <p>History content</p>,
            }),
          ),
          relationships: inspectorPanel(
            savedInspectorRegion("saved", {
              kind: "populated",
              content: <p>Relationships content</p>,
            }),
          ),
          workflow: inspectorPanel(
            savedInspectorRegion("saved", {
              kind: "populated",
              content: <p>Workflow content</p>,
            }),
          ),
        }}
        subject={live}
      >
        {(sections) => (
          <WorkbookInspectorShell
            config={props.config}
            accessibleLabel="Inspector"
            mode="saved"
            subject={live}
            onClose={vi.fn()}
            sections={sections}
          />
        )}
      </WorkbookInspectorDeclaredPanelList>,
    );
    expect(screen.getByRole("heading", { level: 2 }).textContent).toBe(
      "Host alpha",
    );
    expect(
      screen
        .getAllByRole("heading", { level: 3 })
        .map((node) => node.textContent),
    ).toEqual(hosts.inspectorConfig.panels.map((panel) => panel.label));

    rerender(
      <WorkbookInspectorDeclaredPanelList
        {...props}
        modelsByPanel={{
          history: inspectorPanel(
            savedInspectorRegion("saved", {
              kind: "populated",
              content: <p>History content</p>,
            }),
          ),
        }}
        subject={deleted}
      >
        {(sections) => (
          <WorkbookInspectorShell
            config={props.config}
            accessibleLabel="Inspector"
            mode="saved"
            subject={deleted}
            onClose={vi.fn()}
            sections={sections}
          />
        )}
      </WorkbookInspectorDeclaredPanelList>,
    );
    expect(
      screen
        .getAllByRole("heading", { level: 3 })
        .map((node) => node.textContent),
    ).toEqual(["History"]);

    rerender(
      <WorkbookInspectorDeclaredPanelList
        {...props}
        creationAttachment={{
          id: "assessment-create",
          viewSchemaId: props.config.viewSchemaId,
        }}
        modelsByPanel={{
          workflow: inspectorPanel(
            savedInspectorRegion("saved", {
              kind: "populated",
              content: <p>Standalone creation</p>,
            }),
          ),
        }}
        subject={null}
      >
        {(sections) => (
          <WorkbookInspectorShell
            config={props.config}
            accessibleLabel="Inspector"
            mode="creation"
            context={{
              id: "assessment-create",
              viewSchemaId: props.config.viewSchemaId,
              heading: "Append assessment",
            }}
            onClose={vi.fn()}
            sections={sections}
          />
        )}
      </WorkbookInspectorDeclaredPanelList>,
    );
    expect(screen.getAllByRole("heading", { level: 3 })).toHaveLength(1);
    expect(screen.getByText("Standalone creation")).not.toBeNull();
    expect(screen.queryByText("History content")).toBeNull();
    expect(screen.getByRole("heading", { level: 2 }).textContent).toBe(
      "Append assessment",
    );
    expect(
      screen.getByRole("complementary").getAttribute("data-inspector-state"),
    ).toBe("creation");
    expect(
      screen.queryByText("Select a saved row to inspect its details."),
    ).toBeNull();
    expectTypeOf<
      Extract<
        ComponentProps<typeof WorkbookInspectorShell>,
        { mode: "creation" }
      >["subject"]
    >().toEqualTypeOf<undefined>();
    expectTypeOf<
      Extract<
        ComponentProps<typeof WorkbookInspectorShell>,
        { mode: "empty" }
      >["sections"]
    >().toEqualTypeOf<undefined>();
    type Saved = Extract<
      ComponentProps<typeof WorkbookInspectorShell>,
      { mode: "saved" }
    >;
    expectTypeOf<
      Partial<Pick<Saved, "sections">> extends Pick<Saved, "sections">
        ? true
        : false
    >().toEqualTypeOf<false>();
  });

  it("keeps the machine no-row state while presenting ordinary-user copy", () => {
    render(
      <WorkbookInspectorShell
        accessibleLabel="Hosts inspector"
        config={hosts.inspectorConfig}
        mode="empty"
        heading="Hosts inspector"
        onClose={vi.fn()}
      />,
    );
    expect(
      screen.getByRole("complementary").getAttribute("data-inspector-state"),
    ).toBe("no_row_selected");
    expect(
      screen.getByText("Select a saved row to inspect its details."),
    ).not.toBeNull();
    expect(screen.queryByText("no_row_selected")).toBeNull();
    expect(screen.queryByRole("button", { name: /^Sections:/ })).toBeNull();
  });

  it("consumes panel-read groups without rendering their labels", () => {
    render(
      <WorkbookInspectorShell
        accessibleLabel="Hosts inspector"
        config={hosts.inspectorConfig}
        mode="creation"
        context={{
          id: "test",
          viewSchemaId: hosts.viewSchemaId,
          heading: "Host",
        }}
        onClose={vi.fn()}
        sections={[
          {
            panel: relationshipsPanel,
            content: <p>Relationship content</p>,
            focusDestination: (section) => section,
          },
        ]}
      />,
    );
    const relationships = screen.getByTestId(
      workbookInspectorPanelTestId(hosts.viewSchemaId, "relationships"),
    );
    expect(within(relationships).getByRole("heading").textContent).toBe(
      "Relationships",
    );
    expect(screen.getByText("Relationship content")).not.toBeNull();
    expect(screen.queryByText("Show relationships")).toBeNull();
  });

  it("keeps Timeline review discoverable without permitting unauthorized pointer or keyboard activation", async () => {
    const user = userEvent.setup();
    const timeline = requireViewContract("cartulary.view.timeline.v2");
    const capability = inspectorContextualCapabilities({
      config: timeline.inspectorConfig,
      panelId: "history",
    }).find(
      (entry) =>
        entry.featureGroup.featureGroupKey === "timeline.mark_reviewed",
    );
    if (!capability) throw new Error("Missing declared Timeline review action");
    const binding = bindWorkbookInspectorAction(
      timeline.inspectorConfig,
      capability,
    );
    const onInvoke = vi.fn();
    const action = (role: "editor" | "reviewer" | "admin") => (
      <>
        <button type="button">Before review</button>
        <WorkbookInspectorContextualAction
          binding={binding}
          currentIncidentRole={role}
          disabledTokens={new Set()}
          onInvoke={onInvoke}
        />
        <button type="button">After review</button>
      </>
    );
    const { rerender } = render(action("editor"));
    const review = screen.getByRole("button", {
      name: binding.featureGroup.label,
    }) as HTMLButtonElement;
    expect(review.disabled).toBe(true);
    expect(
      document.getElementById(
        review.getAttribute("aria-describedby")?.split(" ").at(-1) ?? "",
      )?.textContent,
    ).toBe("Requires the reviewer incident role.");
    await user.click(review);
    screen.getByRole("button", { name: "Before review" }).focus();
    await user.tab();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "After review" }),
    );
    await user.keyboard("{Enter} ");
    expect(onInvoke).not.toHaveBeenCalled();
    for (const role of ["reviewer", "admin"] as const) {
      rerender(action(role));
      expect(review.disabled).toBe(false);
      expect(review.getAttribute("aria-describedby")?.split(" ")).toHaveLength(
        1,
      );
      await user.click(review);
    }
    expect(onInvoke).toHaveBeenCalledTimes(2);
  });

  it("derives closed owner-backed disabled reasons in contract order", () => {
    const merge = hosts.inspectorConfig.featureGroups.find(
      (feature) => feature.featureGroupKey === "entity.merge",
    );
    expect(merge).toBeDefined();
    if (!merge) return;
    expect(
      workbookInspectorDisabledReason({
        currentIncidentRole: "editor",
        featureGroup: merge,
        stateTokens: new Set(["row_version_changed"]),
      }),
    ).toEqual({ kind: "minimum_role", role: "reviewer" });
    expect(
      workbookInspectorDisabledReason({
        currentIncidentRole: "reviewer",
        featureGroup: merge,
        stateTokens: new Set(["row_version_changed"]),
      }),
    ).toEqual({ kind: "condition", condition: "row_version_changed" });
  });

  it.each([
    ["no_row_selected", "Select a saved row to use this action."],
    ["incident_closed", "This incident is closed and read-only."],
    ["authorization_lost", "You no longer have access to this action."],
    ["row_version_changed", "This row changed; refresh it before retrying."],
    ["record_deleted", "This action is unavailable for a deleted record."],
    ["record_merged", "This record was merged and can no longer be changed."],
    [
      "evidence_preview_unavailable",
      "Preview is unavailable for this evidence.",
    ],
    ["merge_target_unavailable", "Select a valid merge target."],
    [
      "record_not_deleted",
      "This action is available only for deleted records.",
    ],
    [
      "rollback_target_unavailable",
      "Select an available history change to roll back.",
    ],
    ["pivot_target_unavailable", "No matching destination is available."],
  ] satisfies readonly (readonly [InspectorDisabledCondition, string])[])(
    "presents deterministic copy for %s",
    (token, expected) => {
      const template = hosts.inspectorConfig.featureGroups.find(
        (feature) => feature.featureGroupKey === "entity.merge",
      );
      expect(template).toBeDefined();
      if (!template) return;
      const featureGroup = {
        ...template,
        disabledWhen: [token],
        minimumIncidentRole: null,
      } satisfies InspectorFeatureGroup;
      const reason = workbookInspectorDisabledReason({
        currentIncidentRole: "admin",
        featureGroup,
        stateTokens: new Set([token]),
      });
      expect(reason).not.toBeNull();
      if (reason)
        expect(workbookInspectorDisabledReasonText(reason)).toBe(expected);
    },
  );

  it("keeps a safe public code available in technical details", () => {
    render(
      <WorkbookInspectorPublicError
        error={workbookInspectorErrorPresentation({
          kind: "stale_target",
          message: "The record is stale.",
          publicCode: "row_version_conflict",
        })}
      />,
    );
    expect(screen.getByRole("alert").textContent).toContain(
      "This row changed; refresh it before retrying.",
    );
    expect(screen.getByText("Public error code")).not.toBeNull();
    expect(screen.getByText("row_version_conflict")).not.toBeNull();
    expect(screen.getByText("The record is stale.")).not.toBeNull();
  });

  it("renders declared neutral announcements and assertive typed failures", () => {
    const { rerender } = render(
      <WorkbookInspectorFeedbackView
        feedback={workbookInspectorMessageFeedback("Timeline ready.", "none")}
      />,
    );
    expect(screen.getByText("Timeline ready.").getAttribute("role")).toBeNull();
    expect(
      screen.getByText("Timeline ready.").getAttribute("aria-live"),
    ).toBeNull();

    rerender(
      <WorkbookInspectorFeedbackView
        feedback={workbookInspectorMessageFeedback(
          "Indicator ready.",
          "polite",
        )}
      />,
    );
    expect(screen.getByRole("status").getAttribute("aria-live")).toBe("polite");

    rerender(
      <WorkbookInspectorFeedbackView
        feedback={workbookInspectorOperationFailureFeedback({
          kind: "retryable",
          message: "Try again.",
        })}
      />,
    );
    expect(screen.getByRole("alert").getAttribute("aria-live")).toBe(
      "assertive",
    );
    expect(screen.getByText("Try again.")).not.toBeNull();
  });

  it("binds semantic identity to an owner control and describes it", () => {
    const createCapability = inspectorContextualCapabilities({
      config: hosts.inspectorConfig,
      panelId: "workflow",
    }).find(
      (capability) =>
        capability.featureGroup.featureGroupKey === "create_related.note",
    );
    expect(createCapability).toBeDefined();
    if (createCapability === undefined) return;
    const binding = bindWorkbookInspectorAction(
      hosts.inspectorConfig,
      createCapability,
    );
    const view = render(
      <WorkbookInspectorContextualAction
        binding={binding}
        currentIncidentRole="viewer"
        disabledTokens={new Set()}
        onInvoke={vi.fn()}
      />,
    );
    expect(
      screen.getByRole("button").getAttribute("aria-describedby"),
    ).not.toBeNull();
    expect(
      screen.getByText("Requires the editor incident role."),
    ).not.toBeNull();

    // Content bound to the command returns focus to it. A command that cannot
    // take focus gives way to its home section (Design §8.4).
    const reveal = vi.fn(() => true);
    function Leave() {
      const returnFocus = useContext(WorkbookInspectorFeatureCommandFocus);
      return (
        <button type="button" onClick={() => returnFocus?.()}>
          Leave authoring
        </button>
      );
    }
    const withContent = (role: "viewer" | "editor") => (
      <WorkbookInspectorSectionReveal value={reveal}>
        <WorkbookInspectorContextualAction
          binding={binding}
          currentIncidentRole={role}
          disabledTokens={new Set()}
          onInvoke={vi.fn()}
          content={<Leave />}
        />
      </WorkbookInspectorSectionReveal>
    );
    const leave = () => {
      const control = screen.getByRole("button", { name: "Leave authoring" });
      // Focus departs from the command before the press, as it does in a
      // browser: a command that held focus is no tab stop from then.
      act(() => control.focus());
      fireEvent.click(control);
    };
    view.rerender(withContent("editor"));
    leave();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: binding.featureGroup.label }),
    );
    expect(reveal).not.toHaveBeenCalled();
    view.rerender(withContent("viewer"));
    leave();
    expect(reveal).toHaveBeenCalledExactlyOnceWith(
      binding.featureGroup.panelId,
    );
  });

  it("focuses the safe confirmation action and consumes Escape locally", () => {
    const onCancel = vi.fn();
    render(
      <WorkbookInspectorConfirmation
        confirmLabel="Delete record"
        destructive
        operation="Delete"
        subject="Host alpha"
        onCancel={onCancel}
        onConfirm={vi.fn()}
      />,
    );
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Cancel" }),
    );
    fireEvent.keyDown(screen.getByRole("alertdialog"), { key: "Escape" });
    expect(onCancel).toHaveBeenCalledTimes(1);
  });
});

function required<T>(value: T | null): T {
  if (value === null) throw new Error("Missing fixture value");
  return value;
}
