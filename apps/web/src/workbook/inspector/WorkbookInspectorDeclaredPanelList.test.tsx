import type { GridHandle } from "@cartulary/grid-adapter";
import {
  listRecordContextEntries,
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import { fireEvent, render, screen, within } from "@testing-library/react";
import type { ComponentProps } from "react";
import { describe, expect, it, vi } from "vitest";
import {
  WorkbookCommandsControl,
  WorkbookCommandsProvider,
} from "../commands/WorkbookCommands";
import {
  type WorkbookWorkbench,
  WorkbookWorkbenchContext,
} from "../navigation/WorkbookWorkbenchContext";
import { admitCanonicalInspectorFeature } from "./canonicalInspectorAdmission";
import {
  inspectorContextualCapabilities,
  inspectorHomeFeatures,
  isCoordinationCreateFeature,
} from "./inspectorCapabilityResolver";
import {
  WorkbookInspectorCommandSubject,
  WorkbookInspectorSectionReveal,
} from "./presentation/WorkbookInspectorCommandSubject";
import {
  inspectorPanel,
  savedInspectorRegion,
} from "./presentation/WorkbookInspectorPanelContent";
import type { WorkbookInspectorSection } from "./presentation/WorkbookInspectorShell";
import {
  workbookInspectorCommandFamily,
  workbookInspectorCoordinationRuns,
  workbookInspectorWorkflowGroup,
  workbookInspectorWorkflowGroups,
} from "./presentation/workbookInspectorPresentationModel";
import { WorkbookInspectorDeclaredPanelList } from "./WorkbookInspectorDeclaredPanelList";
import {
  eligibleRecordContextEntries,
  WorkbookRecordContextEntriesContext,
} from "./WorkbookRecordContextEntries";

type Props = ComponentProps<typeof WorkbookInspectorDeclaredPanelList>;
const config = requireViewContract("cartulary.view.notes.v1").inspectorConfig;
const subject: NonNullable<Props["subject"]> = {
  kind: "live",
  recordId: "note-A",
  rowVersion: 3,
  viewSchemaId: config.viewSchemaId,
  label: "Note A",
  surfaceLabel: "Notes",
};
const models: Props["modelsByPanel"] = Object.fromEntries(
  config.panels.map(({ panelId }) => [
    panelId,
    inspectorPanel(
      savedInspectorRegion(`fixture-${panelId}`, {
        kind: "populated",
        content: <p>{`Content ${panelId}`}</p>,
      }),
    ),
  ]),
);

function renderPanels(overrides: Partial<Props> = {}) {
  let sections: readonly WorkbookInspectorSection[] = [];
  const props: Props = {
    config,
    modelsByPanel: models,
    currentIncidentRole: "editor",
    disabledTokens: new Set(),
    onContextualAction: vi.fn(),
    subject,
    children: (value) => {
      sections = value;
      return value.map((section) => (
        <section key={section.panel.panelId}>{section.content}</section>
      ));
    },
    ...overrides,
  };
  const view = render(<WorkbookInspectorDeclaredPanelList {...props} />);
  return { ...view, sections, props };
}

function renderWorkflow(surface: Props["config"]) {
  return render(
    <WorkbookInspectorDeclaredPanelList
      config={surface}
      modelsByPanel={Object.fromEntries(
        surface.panels.map(({ panelId }) => [
          panelId,
          inspectorPanel(
            savedInspectorRegion(`fixture-${panelId}`, {
              kind: "populated",
              content: <p>{`Content ${panelId}`}</p>,
            }),
          ),
        ]),
      )}
      currentIncidentRole="admin"
      disabledTokens={new Set()}
      onContextualAction={vi.fn()}
      subject={{ ...subject, viewSchemaId: surface.viewSchemaId }}
    >
      {(value) =>
        value.map((section) => (
          <section key={section.panel.panelId}>{section.content}</section>
        ))
      }
    </WorkbookInspectorDeclaredPanelList>,
  );
}

describe("Declared inspector panels", () => {
  it("preserves declared order and forwards semantic focus and refs without owning data reads", () => {
    const panelRef = vi.fn();
    const { sections, unmount } = renderPanels({
      config: { ...config, panels: [...config.panels].reverse() },
      panelRef,
    });
    expect(sections.map((section) => section.panel.panelId)).toEqual(
      [...config.panels].reverse().map((panel) => panel.panelId),
    );
    expect(
      screen.getAllByText(/^Content /u).map((element) => element.textContent),
    ).toEqual(sections.map((section) => `Content ${section.panel.panelId}`));
    const element = document.createElement("section");
    const entry = document.createElement("button");
    entry.dataset.inspectorSectionEntry = "";
    for (const section of sections) {
      expect(section.focusDestination?.(element)).toBe(element);
      element.append(entry);
      expect(section.focusDestination?.(element)).toBe(entry);
      entry.remove();
      section.elementRef?.(element);
      expect(panelRef).toHaveBeenLastCalledWith(section.panel.panelId, element);
      section.elementRef?.(null);
      expect(panelRef).toHaveBeenLastCalledWith(section.panel.panelId, null);
    }
    unmount();
  });

  it("conceals inaccessible content and limits a deleted subject to history", () => {
    const concealed = config.panels.find(
      (panel) => panel.panelId !== "history",
    );
    if (concealed === undefined) {
      throw new Error("inspector fixture requires a non-history panel");
    }
    const view = renderPanels({
      modelsByPanel: {
        ...models,
        [concealed.panelId]: { access: "concealed" },
      },
    });
    expect(screen.queryByText(`Content ${concealed.panelId}`)).toBeNull();
    expect(view.sections.map((section) => section.panel.panelId)).not.toContain(
      concealed.panelId,
    );
    view.unmount();
    const noRole = renderPanels({ currentIncidentRole: null });
    expect(noRole.sections).toEqual([]);
    expect(screen.queryByText(/^Content /u)).toBeNull();
    noRole.unmount();
    const deleted = renderPanels({
      subject: { ...subject, kind: "deleted", stateLabel: "Deleted" },
    });
    expect(deleted.sections.map((section) => section.panel.panelId)).toEqual([
      "history",
    ]);
    expect(
      screen.getAllByText(/^Content /u).map((element) => element.textContent),
    ).toEqual(["Content history"]);
    expect(screen.queryByRole("button")).toBeNull();
    deleted.unmount();
  });

  it("requires explicit owner models and a matching creation attachment", () => {
    expect(() => renderPanels({ modelsByPanel: {} })).toThrow(
      /Missing inspector panel contribution/u,
    );
    expect(() => renderPanels({ subject: null })).toThrow(
      /Missing inspector creation attachment/u,
    );
    expect(() =>
      renderPanels({
        subject: null,
        creationAttachment: {
          id: "draft",
          viewSchemaId: "cartulary.view.evidence.v1",
        },
      }),
    ).toThrow(/Missing inspector creation attachment/u);
    const creation = renderPanels({
      subject: null,
      creationAttachment: { id: "draft", viewSchemaId: config.viewSchemaId },
    });
    expect(creation.sections.map((section) => section.panel.panelId)).toEqual(
      config.panels
        .filter((panel) => panel.panelId !== "history")
        .map((panel) => panel.panelId),
    );
    expect(screen.queryByText("Content history")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
    creation.unmount();
  });

  it("sends a surface pivot to the workbench with its seeded filter and disables it without a destination", () => {
    const hosts = requireViewContract(
      "cartulary.view.hosts.v1",
    ).inspectorConfig;
    const pivots = hosts.featureGroups.filter(
      (group) => group.routeBinding.kind === "surface_pivot",
    );
    expect(pivots.length).toBeGreaterThan(0);
    const hostSubject: NonNullable<Props["subject"]> = {
      ...subject,
      recordId: "00000000-0000-4000-8000-0000000000aa",
      viewSchemaId: hosts.viewSchemaId,
      label: "Host A",
      surfaceLabel: "Hosts",
    };
    const hostModels: Props["modelsByPanel"] = Object.fromEntries(
      hosts.panels.map(({ panelId }) => [
        panelId,
        inspectorPanel(
          savedInspectorRegion(`fixture-${panelId}`, {
            kind: "populated",
            content: <p>{`Content ${panelId}`}</p>,
          }),
        ),
      ]),
    );
    const pivot = vi.fn<WorkbookWorkbench["pivot"]>();
    const onContextualAction = vi.fn();
    const props: Props = {
      config: hosts,
      modelsByPanel: hostModels,
      currentIncidentRole: "viewer",
      disabledTokens: new Set(),
      onContextualAction,
      subject: hostSubject,
      children: (value) =>
        value.map((section) => (
          <section key={section.panel.panelId}>{section.content}</section>
        )),
    };
    const button = (container: HTMLElement, key: string) => {
      const found = container.querySelector<HTMLButtonElement>(
        `[data-inspector-feature="${key}"] button`,
      );
      if (!found) throw new Error(`missing command ${key}`);
      return found;
    };
    const connected = render(
      <WorkbookWorkbenchContext.Provider
        value={{ pivot } as unknown as WorkbookWorkbench}
      >
        <WorkbookInspectorDeclaredPanelList {...props} />
      </WorkbookWorkbenchContext.Provider>,
    );
    for (const group of pivots) {
      const seed = group.seedBindings[0];
      fireEvent.click(button(connected.container, group.featureGroupKey));
      expect(pivot).toHaveBeenLastCalledWith(
        group.routeBinding.targetViewSchemaId,
        {
          filters: [
            {
              fieldKey: seed?.targetFieldKey,
              op: "eq",
              arg: { value: hostSubject.recordId },
            },
          ],
          groupBy: null,
          sort: [],
        },
        // The selected record names the filter it seeds.
        { recordId: hostSubject.recordId, label: hostSubject.label },
      );
    }
    expect(pivot).toHaveBeenCalledTimes(pivots.length);
    expect(onContextualAction).not.toHaveBeenCalled();
    connected.unmount();

    // Without a workbench there is no destination: the command stays declared,
    // explains itself, and does nothing.
    pivot.mockClear();
    const detached = render(<WorkbookInspectorDeclaredPanelList {...props} />);
    const first = pivots[0];
    if (!first) throw new Error("no pivot");
    fireEvent.click(button(detached.container, first.featureGroupKey));
    expect(pivot).not.toHaveBeenCalled();
    expect(onContextualAction).not.toHaveBeenCalled();
    expect(
      screen.getAllByText("No matching destination is available.").length,
    ).toBeGreaterThan(0);
    detached.unmount();
  });

  it("presents Workflow in the declared groups, with a heading only when two groups hold a row", () => {
    for (const contract of listViewContracts()) {
      const surface = contract.inspectorConfig;
      const expected = workbookInspectorWorkflowGroups
        .map(({ key }) => key)
        .filter((key) =>
          inspectorContextualCapabilities({
            config: surface,
            panelId: "workflow",
          }).some(
            (capability) => workbookInspectorWorkflowGroup(capability) === key,
          ),
        );
      const view = renderWorkflow(surface);
      const groups = [
        ...view.container.querySelectorAll<HTMLElement>(
          "[data-inspector-workflow-group]",
        ),
      ];
      expect(
        groups.map((group) => group.dataset.inspectorWorkflowGroup),
        surface.viewSchemaId,
      ).toEqual(expected);
      for (const group of groups) {
        expect(group.querySelectorAll("button").length).toBeGreaterThan(0);
        for (const button of group.querySelectorAll("button")) {
          const outcomeId = button
            .getAttribute("aria-describedby")
            ?.split(" ")[0];
          const outcome = document.getElementById(outcomeId ?? "");
          expect(outcome?.textContent).toMatch(/^Opens /u);
          expect(group.contains(outcome)).toBe(true);
        }
        // The group's own heading; a Coordination sub-group adds its own.
        expect(
          within(group)
            .queryAllByRole("heading")
            .filter(
              (heading) =>
                !heading.closest("[data-inspector-workflow-subgroup]"),
            ),
        ).toHaveLength(expected.length > 1 ? 1 : 0);
      }
      // Without an eligible entry nothing names a profile destination.
      expect(
        view.container.querySelector("[data-record-context-entry]"),
      ).toBeNull();
      view.unmount();
    }
  });

  it("names the coordination run of a long create related group as one nested group without moving a row", () => {
    let named = 0;
    for (const contract of listViewContracts()) {
      const surface = contract.inspectorConfig;
      const create = inspectorContextualCapabilities({
        config: surface,
        panelId: "workflow",
      }).filter(
        (capability) =>
          workbookInspectorWorkflowGroup(capability) === "create_related",
      );
      const runs = workbookInspectorCoordinationRuns(create, (capability) =>
        isCoordinationCreateFeature(capability.featureGroup),
      );
      const view = renderWorkflow(surface);
      const group = view.container.querySelector<HTMLElement>(
        '[data-inspector-workflow-group="create_related"]',
      );
      if (create.length === 0) {
        expect(group, surface.viewSchemaId).toBeNull();
        view.unmount();
        continue;
      }
      if (!group) throw new Error(`${surface.viewSchemaId}: no create group`);
      const keys = (scope: HTMLElement) =>
        [
          ...scope.querySelectorAll<HTMLElement>("li[data-inspector-feature]"),
        ].map((row) => row.dataset.inspectorFeature);
      // Declared order holds across the whole group: no row moves.
      expect(keys(group), surface.viewSchemaId).toEqual(
        create.map((capability) => capability.featureGroup.featureGroupKey),
      );
      const subGroup = within(group).queryByRole("group", {
        name: "Coordination",
      });
      if (runs === null) {
        expect(subGroup, surface.viewSchemaId).toBeNull();
      } else {
        named++;
        if (!subGroup) throw new Error(`${surface.viewSchemaId}: no sub-group`);
        // The sub-group sits directly in the create related group and holds
        // exactly the coordination run; the rows around it stay outside.
        expect(subGroup.parentElement).toBe(group);
        expect(keys(subGroup)).toEqual(
          runs.coordination.map(
            (capability) => capability.featureGroup.featureGroupKey,
          ),
        );
        expect(
          group.querySelectorAll("[data-inspector-workflow-subgroup]"),
        ).toHaveLength(1);
      }
      view.unmount();
    }
    // At least one surface in the profile holds more than six create rows.
    expect(named).toBeGreaterThan(0);
  });

  it("splits create related rows around one contiguous coordination run only past six rows", () => {
    const coordination = (row: string) => row.startsWith("c");
    expect(
      workbookInspectorCoordinationRuns(
        ["a", "b", "c1", "c2", "d", "e"],
        coordination,
      ),
    ).toBeNull();
    expect(
      workbookInspectorCoordinationRuns(
        ["a", "b", "c1", "c2", "d", "e", "f"],
        coordination,
      ),
    ).toEqual({
      before: ["a", "b"],
      coordination: ["c1", "c2"],
      after: ["d", "e", "f"],
    });
    // Coordination rows that are not contiguous render no sub-group.
    expect(
      workbookInspectorCoordinationRuns(
        ["a", "c1", "b", "c2", "d", "e", "f"],
        coordination,
      ),
    ).toBeNull();
    expect(
      workbookInspectorCoordinationRuns(
        ["a", "b", "d", "e", "f", "g", "h"],
        coordination,
      ),
    ).toBeNull();
  });

  it("shows the owner's state editor first and only on a surface that declares the state patch", () => {
    const stateSurfaces = listViewContracts().filter((contract) =>
      contract.inspectorConfig.featureGroups.some(
        (group) =>
          group.panelId === "workflow" &&
          group.routeBinding.kind === "record_patch",
      ),
    );
    expect(stateSurfaces.length).toBeGreaterThan(0);
    for (const contract of listViewContracts()) {
      const surface = contract.inspectorConfig;
      const view = render(
        <WorkbookInspectorDeclaredPanelList
          config={surface}
          modelsByPanel={Object.fromEntries(
            surface.panels.map(({ panelId }) => [
              panelId,
              {
                ...inspectorPanel(
                  savedInspectorRegion(`fixture-${panelId}`, {
                    kind: "populated",
                    content: <p>{`Content ${panelId}`}</p>,
                  }),
                ),
                ...(panelId === "workflow"
                  ? { changeState: <p>State editor</p> }
                  : {}),
              },
            ]),
          )}
          currentIncidentRole="editor"
          disabledTokens={new Set()}
          onContextualAction={vi.fn()}
          subject={{ ...subject, viewSchemaId: surface.viewSchemaId }}
        >
          {(value) =>
            value.map((section) => (
              <section key={section.panel.panelId}>{section.content}</section>
            ))
          }
        </WorkbookInspectorDeclaredPanelList>,
      );
      const first = view.container.querySelector<HTMLElement>(
        "[data-inspector-workflow-group]",
      );
      if (stateSurfaces.includes(contract)) {
        expect(first?.dataset.inspectorWorkflowGroup).toBe("change_state");
        expect(
          within(first as HTMLElement).getByText("State editor"),
        ).toBeTruthy();
      } else expect(screen.queryByText("State editor")).toBeNull();
      view.unmount();
    }
  });

  it("offers eligible record-context entries last, reads nothing to render them, and hands each seed off once activated", () => {
    const registered = listRecordContextEntries();
    expect(registered.length).toBeGreaterThan(0);
    const openControl = vi.fn();
    const openWorkspace = vi.fn();
    const isRouteAvailable = vi.fn(() => true);
    const workspaceOutcome = "Fixture workspace outcome";
    const entries = eligibleRecordContextEntries({
      isRouteAvailable,
      isWorkspaceRenderable: () => true,
      currentIncidentRole: () => "editor",
      incidentClosed: () => false,
      destinations: {
        controls: {
          committed_sources: { label: "Original sources", open: openControl },
        },
        workspaces: registered.flatMap(({ destination, profileId }) =>
          destination.kind === "extension_workspace"
            ? [
                {
                  profileId,
                  workspaceKey: destination.workspaceKey,
                  label: "Workspace",
                  entryTargets: new Map([
                    [destination.entryTarget, { outcome: workspaceOutcome }],
                  ]),
                  open: openWorkspace,
                },
              ]
            : [],
        ),
      },
    });
    const seedValue = "192.0.2.1";
    const eligibleCells = (entry: (typeof registered)[number]) => {
      const cells: Record<string, unknown> = {};
      if (entry.eligibility.kind === "field_in")
        cells[entry.eligibility.fieldKey] = entry.eligibility.values[0];
      if (entry.seed.kind === "selected_field_value")
        cells[entry.seed.fieldKey] = seedValue;
      return cells;
    };
    const panels = (
      viewSchemaId: string,
      withEntries: boolean,
      cells: Readonly<Record<string, unknown>>,
    ) => {
      const surface = requireViewContract(viewSchemaId).inspectorConfig;
      return render(
        <WorkbookWorkbenchContext.Provider
          value={{ pivot: vi.fn() } as unknown as WorkbookWorkbench}
        >
          <WorkbookRecordContextEntriesContext
            value={withEntries ? entries : []}
          >
            <WorkbookInspectorDeclaredPanelList
              config={surface}
              modelsByPanel={Object.fromEntries(
                surface.panels.map(({ panelId }) => [
                  panelId,
                  inspectorPanel(
                    savedInspectorRegion(`fixture-${panelId}`, {
                      kind: "populated",
                      content: <p>{`Content ${panelId}`}</p>,
                    }),
                  ),
                ]),
              )}
              currentIncidentRole="editor"
              disabledTokens={new Set()}
              onContextualAction={vi.fn()}
              rowValue={(fieldKey) => cells[fieldKey]}
              subject={{ ...subject, viewSchemaId }}
            >
              {(value) =>
                value.map((section) => (
                  <section key={section.panel.panelId}>
                    {section.content}
                  </section>
                ))
              }
            </WorkbookInspectorDeclaredPanelList>
          </WorkbookRecordContextEntriesContext>
        </WorkbookWorkbenchContext.Provider>,
      );
    };
    const selected = { recordId: subject.recordId, label: subject.label };
    for (const entry of registered) {
      for (const viewSchemaId of entry.sourceViewSchemaIds) {
        const cells = eligibleCells(entry);
        const view = panels(viewSchemaId, true, cells);
        const groups = [
          ...view.container.querySelectorAll<HTMLElement>(
            "[data-inspector-workflow-group]",
          ),
        ];
        const last = groups.at(-1);
        expect(last?.dataset.inspectorWorkflowGroup, viewSchemaId).toBe(
          "open_in",
        );
        const button = within(last as HTMLElement).getByRole("button", {
          name: entry.label,
        });
        expect(button.getAttribute("aria-describedby")).toBeTruthy();
        expect(
          within(last as HTMLElement).getByText(
            entry.destination.kind === "incident_control"
              ? "Opens Original sources for this record."
              : workspaceOutcome,
          ),
        ).toBeTruthy();
        // Details no longer carries an entry: each renders once, in Workflow.
        const row = {
          ...selected,
          value: (fieldKey: string) => cells[fieldKey],
        };
        expect(
          view.container.querySelectorAll("[data-record-context-entry]"),
        ).toHaveLength(
          entries.filter(
            (candidate) =>
              candidate.entry.sourceViewSchemaIds.includes(viewSchemaId) &&
              candidate.eligibleFor(row),
          ).length,
        );
        expect(openControl).not.toHaveBeenCalled();
        expect(openWorkspace).not.toHaveBeenCalled();
        fireEvent.click(button);
        if (entry.destination.kind === "incident_control") {
          // The selected record anchors the origin the hand-off records.
          expect(openControl).toHaveBeenCalledTimes(1);
          expect(openControl).toHaveBeenLastCalledWith(
            { record_id: subject.recordId },
            selected,
            button,
          );
          expect(openWorkspace).not.toHaveBeenCalled();
        } else {
          // The workspace receives exactly its entry target and the value.
          expect(openWorkspace).toHaveBeenCalledTimes(1);
          expect(openWorkspace).toHaveBeenLastCalledWith(
            { entry_target: entry.destination.entryTarget, value: seedValue },
            selected,
          );
          expect(openControl).not.toHaveBeenCalled();
        }
        view.unmount();
        openControl.mockClear();
        openWorkspace.mockClear();

        // An ineligible entry is absent, not disabled: no row, label, or group.
        const absent = panels(viewSchemaId, false, cells);
        expect(
          absent.container.querySelector(
            '[data-inspector-workflow-group="open_in"]',
          ),
        ).toBeNull();
        expect(screen.queryByText(entry.label)).toBeNull();
        absent.unmount();
        if (entry.eligibility.kind === "field_in") {
          const unlisted = panels(viewSchemaId, true, {
            ...cells,
            [entry.eligibility.fieldKey]: "unlisted_value",
          });
          expect(screen.queryByText(entry.label)).toBeNull();
          unlisted.unmount();
        }
      }
    }
    // Eligibility was evaluated from local availability alone.
    expect(isRouteAvailable).toHaveBeenCalled();

    // No entry renders without a selected saved row.
    const first = registered[0];
    const source = first?.sourceViewSchemaIds[0];
    if (!source) throw new Error("no source surface");
    const surface = requireViewContract(source).inspectorConfig;
    const creation = render(
      <WorkbookRecordContextEntriesContext value={entries}>
        <WorkbookInspectorDeclaredPanelList
          config={surface}
          modelsByPanel={Object.fromEntries(
            surface.panels.map(({ panelId }) => [
              panelId,
              inspectorPanel(
                savedInspectorRegion(`fixture-${panelId}`, {
                  kind: "populated",
                  content: <p>{`Content ${panelId}`}</p>,
                }),
              ),
            ]),
          )}
          currentIncidentRole="editor"
          disabledTokens={new Set()}
          onContextualAction={vi.fn()}
          subject={null}
          creationAttachment={{ id: "draft", viewSchemaId: source }}
        >
          {(value) =>
            value.map((section) => (
              <section key={section.panel.panelId}>{section.content}</section>
            ))
          }
        </WorkbookInspectorDeclaredPanelList>
      </WorkbookRecordContextEntriesContext>,
    );
    expect(
      creation.container.querySelector("[data-record-context-entry]"),
    ).toBeNull();
    creation.unmount();
  });
  it("contributes one Commands descriptor for every admitted feature group and sends an in-panel group to its home section", () => {
    for (const contract of listViewContracts()) {
      const surface = contract.inspectorConfig;
      const record = { ...subject, viewSchemaId: surface.viewSchemaId };
      const grid = {
        getActiveCell: () => ({
          rowIdentity: { kind: "core_record", recordId: record.recordId },
          fieldKey: contract.defaultVisibleFields[0],
        }),
        getSelectedRecordIds: () => [],
      } as unknown as GridHandle;
      const reveal = vi.fn(() => true);
      const view = render(
        <WorkbookCommandsProvider
          grid={() => grid}
          readable
          surface={surface.viewSchemaId}
        >
          <WorkbookInspectorCommandSubject value={record}>
            <WorkbookInspectorSectionReveal value={reveal}>
              <WorkbookInspectorDeclaredPanelList
                config={surface}
                modelsByPanel={Object.fromEntries(
                  surface.panels.map(({ panelId }) => [
                    panelId,
                    inspectorPanel(
                      savedInspectorRegion(`fixture-${panelId}`, {
                        kind: "populated",
                        content: <p>{`Content ${panelId}`}</p>,
                      }),
                    ),
                  ]),
                )}
                currentIncidentRole="viewer"
                disabledTokens={new Set()}
                onContextualAction={vi.fn()}
                subject={record}
              >
                {(value) =>
                  value.map((section) => (
                    <section key={section.panel.panelId}>
                      {section.content}
                    </section>
                  ))
                }
              </WorkbookInspectorDeclaredPanelList>
            </WorkbookInspectorSectionReveal>
          </WorkbookInspectorCommandSubject>
          <WorkbookCommandsControl />
        </WorkbookCommandsProvider>,
      );
      fireEvent.click(screen.getByRole("button", { name: "Commands" }));
      const admitted = surface.featureGroups.flatMap((feature) => {
        const canonical = admitCanonicalInspectorFeature(
          surface,
          feature.featureGroupKey,
        );
        return canonical === null ? [] : [canonical];
      });
      expect(admitted.length, surface.viewSchemaId).toBe(
        surface.featureGroups.length,
      );
      // Rows and home commands partition the admitted groups of each panel.
      const rows = surface.panels.flatMap(({ panelId }) =>
        inspectorContextualCapabilities({ config: surface, panelId }),
      );
      const home = surface.panels.flatMap(({ panelId }) =>
        inspectorHomeFeatures({ config: surface, panelId }),
      );
      expect(
        [...rows, ...home].map((item) => item.featureGroup).sort(byKey),
        surface.viewSchemaId,
      ).toEqual([...admitted].sort(byKey));
      // The descriptor names the group by its label and derived family.
      const listed: string[] = [];
      for (;;) {
        listed.push(
          ...[
            ...within(
              screen.getByRole("region", { name: "Commands" }),
            ).getAllByRole("listitem"),
          ].map((item) => within(item).getByRole("button").textContent ?? ""),
        );
        // One page of results has no paging control (Design §8.3A).
        const next = screen.queryByRole("button", { name: "Next" });
        if (next === null || next.getAttribute("aria-disabled") === "true")
          break;
        fireEvent.click(next);
      }
      expect([...listed].sort(), surface.viewSchemaId).toEqual(
        admitted
          .map(
            (feature) =>
              `${workbookInspectorCommandFamily(feature)} \u00b7 ${feature.label}`,
          )
          .sort(),
      );
      // A viewer may read. The command goes to the group's home section and
      // runs nothing itself.
      const read = home.find(
        ({ featureGroup }) => featureGroup.routeBinding.kind === "panel_read",
      );
      if (!read) throw new Error(`No panel read: ${surface.viewSchemaId}`);
      fireEvent.change(screen.getByLabelText("Search commands"), {
        target: { value: read.featureGroup.label },
      });
      expect(reveal).not.toHaveBeenCalled();
      fireEvent.click(
        screen.getByRole("button", {
          name: `Inspect \u00b7 ${read.featureGroup.label}`,
        }),
      );
      expect(reveal).toHaveBeenCalledTimes(1);
      expect(reveal).toHaveBeenLastCalledWith(read.featureGroup.panelId);
      view.unmount();
    }
  });
});

function byKey(
  a: { readonly featureGroupKey: string },
  b: { readonly featureGroupKey: string },
) {
  return a.featureGroupKey.localeCompare(b.featureGroupKey);
}
