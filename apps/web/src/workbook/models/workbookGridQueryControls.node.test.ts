import {
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import { describe, expect, it } from "vitest";
import { defaultWorkbookLayoutState } from "../layout/workbookColumnLayout";
import {
  applyWorkbookSortCommand,
  createWorkbookGridControlsTransientState,
  parseDeclaredFieldKey,
  parseDeclaredGroupField,
  projectWorkbookGridQueryControls,
  projectWorkbookRequestedFilterChanges,
  reduceWorkbookGridControlsTransientState,
  workbookGridSurfaceTransientState,
  workbookOrderedSortLimit,
} from "./workbookGridQueryControls";
import {
  defaultFilterDraft,
  validateFilterDraft,
  type WorkbookQueryState,
  type WorkbookSortEntry,
} from "./workbookQuery";
import {
  describeWorkbookPivotArrival,
  projectWorkbookQueryEntries,
  projectWorkbookViewBarWorkingSet,
} from "./workbookViewBarWorkingSet";

const surface = "cartulary.view.timeline.v2";

describe("workbookGridQueryControls", () => {
  it("projects requested additions, edits and removals against accepted filters", () => {
    const contract = requireViewContract(surface);
    const accepted = [
      {
        fieldKey: "timeline.date_entered_sort_day",
        op: "range" as const,
        arg: { gte: "2026-04-01" },
      },
      {
        fieldKey: "timeline.has_evidence",
        op: "eq" as const,
        arg: { value: false },
      },
    ];
    const requested = [
      {
        fieldKey: "timeline.date_entered_sort_day",
        op: "range" as const,
        arg: { gte: "2026-01-01" },
      },
      {
        fieldKey: "timeline.tags",
        op: "contains_any" as const,
        arg: { values: ["alpha"] },
      },
    ];
    expect(
      projectWorkbookRequestedFilterChanges(contract, accepted, requested).map(
        ({ kind, filter }) => [kind, filter.fieldKey],
      ),
    ).toEqual([
      ["changed", "timeline.date_entered_sort_day"],
      ["added", "timeline.tags"],
      ["removed", "timeline.has_evidence"],
    ]);
    expect(
      projectWorkbookRequestedFilterChanges(contract, accepted, accepted),
    ).toEqual([]);
  });

  it("executes the complete ordered-sort lifecycle with reference-preserving no-ops", () => {
    const contract = requireViewContract(surface);
    const sortable = contract.fields
      .map((field) => field.fieldKey)
      .filter((fieldKey) => contract.sortableFieldMap[fieldKey]);
    expect(sortable.length).toBeGreaterThan(workbookOrderedSortLimit);
    const first = sortable[0];
    const second = sortable[1];
    expect(first).toBeDefined();
    expect(second).toBeDefined();
    if (first === undefined || second === undefined) return;

    const one = applyWorkbookSortCommand(contract, [], {
      kind: "sort_add",
      fieldKey: first,
    });
    expect(one).toEqual([{ direction: "asc", fieldKey: first }]);
    expect(
      applyWorkbookSortCommand(contract, one, {
        kind: "sort_add",
        fieldKey: first,
      }),
    ).toBe(one);
    expect(
      applyWorkbookSortCommand(contract, one, {
        kind: "sort_move",
        direction: "earlier",
        fieldKey: first,
      }),
    ).toBe(one);

    const two = applyWorkbookSortCommand(contract, one, {
      kind: "sort_add",
      fieldKey: second,
    });
    const descending = applyWorkbookSortCommand(contract, two, {
      kind: "sort_set_direction",
      direction: "desc",
      fieldKey: first,
    });
    expect(descending[0]).toEqual({ direction: "desc", fieldKey: first });
    const moved = applyWorkbookSortCommand(contract, descending, {
      kind: "sort_move",
      direction: "later",
      fieldKey: first,
    });
    expect(moved.map((entry) => entry.fieldKey)).toEqual([second, first]);
    expect(
      applyWorkbookSortCommand(contract, moved, {
        kind: "sort_move",
        direction: "later",
        fieldKey: first,
      }),
    ).toBe(moved);
    expect(
      applyWorkbookSortCommand(contract, moved, {
        kind: "sort_remove",
        fieldKey: first,
      }),
    ).toEqual([{ direction: "asc", fieldKey: second }]);
  });

  it("rejects a ninth or duplicate sort and recovers admission after removal", () => {
    const contract = requireViewContract(surface);
    const sortable = contract.fields
      .map((field) => field.fieldKey)
      .filter((fieldKey) => contract.sortableFieldMap[fieldKey]);
    let sort: readonly WorkbookSortEntry[] = sortable
      .slice(0, workbookOrderedSortLimit)
      .map((fieldKey) => ({ direction: "asc", fieldKey }));
    const ninth = sortable[workbookOrderedSortLimit];
    const first = sortable[0];
    expect(ninth).toBeDefined();
    expect(first).toBeDefined();
    if (ninth === undefined || first === undefined) return;
    expect(
      applyWorkbookSortCommand(contract, sort, {
        kind: "sort_add",
        fieldKey: ninth,
      }),
    ).toBe(sort);
    const shortened = applyWorkbookSortCommand(contract, sort, {
      kind: "sort_remove",
      fieldKey: first,
    });
    // A slot is free, so only the duplicate rule can refuse this add.
    const present = shortened[0]?.fieldKey;
    expect(present).toBeDefined();
    if (present === undefined) return;
    expect(
      applyWorkbookSortCommand(contract, shortened, {
        kind: "sort_add",
        fieldKey: present,
      }),
    ).toBe(shortened);
    sort = applyWorkbookSortCommand(contract, shortened, {
      kind: "sort_add",
      fieldKey: ninth,
    });
    expect(sort).toHaveLength(workbookOrderedSortLimit);
    expect(sort.at(-1)?.fieldKey).toBe(ninth);
  });

  it("projects closure-free semantic chips in canonical responsive order", () => {
    const contract = requireViewContract(surface);
    const layoutState = defaultWorkbookLayoutState(contract);
    const projection = projectWorkbookGridQueryControls({
      chromeMode: "narrow_desktop",
      contract,
      layoutState,
      queryState: {
        filters: [
          {
            arg: { values: ["alpha"] },
            fieldKey: "timeline.tags",
            op: "contains_any",
          },
        ],
        groupBy: "timeline.capture_state",
        sort: [{ direction: "desc", fieldKey: "timeline.activity_sort_ts" }],
      },
    });
    expect(projection.chips.map((chip) => chip.key)).toEqual([
      "group:timeline.capture_state",
      "sort:timeline.activity_sort_ts",
      "filter:timeline.tags",
    ]);
    expect(projection.chips.map((chip) => chip.removeCommand.kind)).toEqual([
      "group_set",
      "sort_remove",
      "filter_remove",
    ]);
    expect(JSON.stringify(projection.chips)).not.toContain("function");
    expect(projection.visibleChipCapacity).toBe(2);
    expect(projection.columns).toHaveLength(layoutState.columnOrder.length);
  });

  it("words a related-record filter as records related to its subject on every surface that declares it", () => {
    const subject = "00000000-0000-4000-8000-0000000000c1";
    const surfaces = listViewContracts().filter((contract) =>
      contract.filterFields.some((fieldKey) =>
        fieldKey.endsWith(".related_record"),
      ),
    );
    expect(surfaces.length).toBeGreaterThan(0);
    for (const contract of surfaces) {
      const fieldKey = contract.filterFields.find((key) =>
        key.endsWith(".related_record"),
      );
      if (!fieldKey) throw new Error("no related-record predicate");
      const queryState: WorkbookQueryState = {
        filters: [{ arg: { value: subject }, fieldKey, op: "eq" }],
        groupBy: null,
        sort: [],
      };
      // With the label the session remembers, the chip names the subject.
      const named = projectWorkbookQueryEntries(contract, queryState, (id) =>
        id === subject ? "WS-023" : null,
      );
      expect(named.map((entry) => entry.detail)).toEqual(["Related to WS-023"]);
      expect(named.map((entry) => entry.accessibleName)).toEqual([
        "Filter 1, Related to WS-023",
      ]);
      // The entry states its scope, and the pivot's one announcement names
      // the destination and this filter.
      expect(named.map((entry) => entry.scopeNote)).toEqual([
        "Shows related records, not a complete inventory of one relationship.",
      ]);
      expect(
        describeWorkbookPivotArrival(
          contract.title,
          queryState,
          () => "WS-023",
        ),
      ).toBe(`${contract.title} opened. Filter: Related to WS-023.`);
      expect(describeWorkbookPivotArrival(contract.title, queryState)).toBe(
        `${contract.title} opened. Filter: Related to one record.`,
      );
      // Without one it names no record: an identifier is not a label.
      for (const unnamed of [
        projectWorkbookQueryEntries(contract, queryState),
        projectWorkbookQueryEntries(contract, queryState, () => null),
      ]) {
        expect(unnamed.map((entry) => entry.detail)).toEqual([
          "Related to one record",
        ]);
        expect(JSON.stringify(unnamed)).not.toContain(subject);
      }
      const chips = projectWorkbookGridQueryControls({
        chromeMode: "narrow_desktop",
        contract,
        layoutState: defaultWorkbookLayoutState(contract),
        queryState,
        subjectLabel: () => "WS-023",
      }).chips;
      expect(chips.map((chip) => chip.label)).toEqual(["F1 Related to WS-023"]);
      expect(
        projectWorkbookRequestedFilterChanges(
          contract,
          [],
          queryState.filters,
          () => "WS-023",
        ).map((change) => change.label),
      ).toEqual(["Related to WS-023"]);
    }
    // An ordinary equality filter keeps its ordinary wording.
    const timeline = requireViewContract(surface);
    expect(
      projectWorkbookQueryEntries(
        timeline,
        {
          filters: [
            {
              arg: { value: "draft" },
              fieldKey: "timeline.capture_state",
              op: "eq",
            },
          ],
          groupBy: null,
          sort: [],
        },
        () => "WS-023",
      ).map((entry) => entry.detail),
    ).toEqual([
      `${timeline.fieldMap["timeline.capture_state"]?.label} equals draft`,
    ]);
    expect(
      projectWorkbookQueryEntries(timeline, {
        filters: [
          {
            arg: { value: "draft" },
            fieldKey: "timeline.capture_state",
            op: "eq",
          },
        ],
        groupBy: null,
        sort: [],
      })[0]?.scopeNote,
    ).toBeUndefined();
  });

  it("projects deterministic semantic slots at maximum query pressure", () => {
    const contract = requireViewContract(surface);
    const filterTemplate = contract.fieldMap[contract.filterFields[0] ?? ""];
    expect(filterTemplate).toBeDefined();
    if (filterTemplate === undefined) return;
    const filterFields = Array.from(
      { length: 16 },
      (_, index) => `fixture.filter_${index + 1}`,
    );
    const maximumContract = {
      ...contract,
      fieldMap: {
        ...contract.fieldMap,
        ...Object.fromEntries(
          filterFields.map((fieldKey, index) => [
            fieldKey,
            {
              ...filterTemplate,
              fieldKey,
              label: `Fixture field ${index + 1}`,
            },
          ]),
        ),
      },
    };
    const queryState = {
      filters: filterFields.map((fieldKey) => ({
        arg: { value: "the-same-unbroken-value" },
        fieldKey,
        op: "eq" as const,
      })),
      groupBy: contract.groupingFields[0] ?? null,
      sort: contract.sortFields.slice(0, 8).map((fieldKey) => ({
        direction: "asc" as const,
        fieldKey,
      })),
    };
    const entries = projectWorkbookQueryEntries(maximumContract, queryState);
    expect(entries).toHaveLength(25);
    expect(new Set(entries.map((entry) => entry.token)).size).toBe(25);
    expect(entries.map((entry) => entry.token)).toEqual([
      "G",
      ...Array.from({ length: 8 }, (_, index) => `S${index + 1}`),
      ...Array.from({ length: 16 }, (_, index) => `F${index + 1}`),
    ]);
    const layoutState = defaultWorkbookLayoutState(contract);
    for (const [chromeMode, capacity, visible, firstHidden] of [
      ["base", 3, ["G", "S1", "S2"], "S3"],
      ["narrow_desktop", 2, ["G", "S1"], "S2"],
      ["compact_desktop", 0, [], "G"],
    ] as const) {
      const projection = projectWorkbookGridQueryControls({
        chromeMode,
        contract: maximumContract,
        layoutState,
        queryState,
      });
      expect(projection.visibleChipCapacity, chromeMode).toBe(capacity);
      expect(
        projection.visibleChips.map((chip) => chip.token),
        chromeMode,
      ).toEqual(visible);
      expect(projection.hiddenChips, chromeMode).toHaveLength(25 - capacity);
      expect(projection.hiddenChips[0]?.token, chromeMode).toBe(firstHidden);
    }
  });

  it("projects one closure-free working set across saved-view, query, layout, and focus state", () => {
    const contract = requireViewContract(surface);
    const layoutState = defaultWorkbookLayoutState(contract);
    const groupField = contract.groupingFields[0];
    const sortField = contract.sortFields[0];
    const filterField = contract.filterFields[0];
    expect(groupField).toBeDefined();
    expect(sortField).toBeDefined();
    expect(filterField).toBeDefined();
    if (
      groupField === undefined ||
      sortField === undefined ||
      filterField === undefined
    ) {
      return;
    }
    const selectedSavedView = {
      display_name: "Priority investigations",
      layout_json: {},
      owner_user_id: "user-1",
      query_json: {},
      saved_view_id: "saved-1",
      incident_id: "incident-1",
      created_at: "2026-07-31T20:00:00Z",
      updated_at: "2026-07-31T20:00:00Z",
      saved_view_version: 4,
      scope: "private" as const,
      view_schema_id: surface,
    };
    const workingSet = projectWorkbookViewBarWorkingSet({
      availableActions: {
        createSavedView: true,
        deleteSavedView: true,
        duplicateSavedView: true,
        resetSavedView: true,
        setDefault: false,
        setHome: true,
        updateSavedView: true,
      },
      chromeMode: "base",
      contract,
      createAvailable: true,
      incidentId: "incident-1",
      inspectorAvailable: true,
      isSavedViewDirty: true,
      layoutState,
      queryState: {
        filters: [
          {
            arg: { value: "open" },
            fieldKey: filterField,
            op: "eq",
          },
        ],
        groupBy: groupField,
        sort: [{ direction: "desc", fieldKey: sortField }],
      },
      savedViewResourceKind: "ready",
      selectedSavedView,
      transient: {
        activeEntryKey: `filter:${filterField}`,
        openPanel: "filters",
        subjectKey: `incident-1:${surface}:saved_view:saved-1:4`,
      },
      viewSchemaId: surface,
    });

    expect(workingSet.controlOrder).toEqual([
      "saved_view",
      "sort",
      "group",
      "filters",
      "columns",
      "inspector",
      "create",
      "applied_query",
    ]);
    expect(workingSet.savedView).toMatchObject({
      accessibleName: "Priority investigations, Modified",
      displayName: "Priority investigations",
      mutable: true,
      primaryAction: "update",
      savedViewId: "saved-1",
      version: 4,
    });
    expect(workingSet.savedView.actionGroups).toEqual([
      { actions: ["create"], id: "create" },
      { actions: ["update", "reset"], id: "selected" },
      { actions: ["duplicate"], id: "duplicate" },
      { actions: ["set_home"], id: "startup" },
      { actions: ["delete"], id: "delete" },
    ]);
    expect(workingSet.filterEditor).toEqual({
      fieldKey: filterField,
      mode: "edit",
    });
    expect(workingSet.focusTargets).toMatchObject({
      invokingEntryKey: `filter:${filterField}`,
      ownerControlByKind: {
        filter: "filters",
        group: "group",
        sort: "sort",
      },
    });
    expect(workingSet.visibleQueryEntries.map((entry) => entry.token)).toEqual([
      "G",
      "S1",
      "F1",
    ]);
    expect(JSON.stringify(workingSet)).not.toContain("function");
  });

  it("resets the pure presentation seam when its semantic subject changes", () => {
    const contract = requireViewContract(surface);
    const filterDraft = defaultFilterDraft(contract);
    let state = createWorkbookGridControlsTransientState(
      "incident:timeline:base",
      filterDraft,
    );
    state = reduceWorkbookGridControlsTransientState(state, {
      panel: "filters",
      subjectKey: "incident:timeline:base",
      type: "toggle_panel",
    });
    expect(state.value.openPanel).toBe("filters");
    state = reduceWorkbookGridControlsTransientState(state, {
      filterDraft,
      subjectKey: "incident:timeline:saved_view:one:2",
      type: "activate_subject",
    });
    expect(state).toEqual(
      createWorkbookGridControlsTransientState(
        "incident:timeline:saved_view:one:2",
        filterDraft,
      ),
    );
  });

  it("scopes transient drafts to a subject and closes stale panels", () => {
    const contract = requireViewContract(surface);
    const firstDraft = defaultFilterDraft(contract);
    const secondDraft =
      firstDraft.op === "eq" ? { ...firstDraft, value: "second" } : firstDraft;
    let state = createWorkbookGridControlsTransientState(surface, firstDraft);
    state = reduceWorkbookGridControlsTransientState(state, {
      type: "toggle_panel",
      panel: "filters",
      subjectKey: surface,
    });
    state = reduceWorkbookGridControlsTransientState(state, {
      type: "change_filter_draft",
      filterDraft:
        firstDraft.op === "eq" ? { ...firstDraft, value: "local" } : firstDraft,
      subjectKey: surface,
    });
    state = reduceWorkbookGridControlsTransientState(state, {
      type: "sync_filter_draft",
      filterDraft: secondDraft,
      subjectKey: surface,
    });
    expect(
      workbookGridSurfaceTransientState(state, surface, firstDraft).filterDraft,
    ).toMatchObject({ value: "local" });

    state = reduceWorkbookGridControlsTransientState(state, {
      type: "activate_subject",
      filterDraft: secondDraft,
      subjectKey: "cartulary.view.hosts.v1",
    });
    expect(
      workbookGridSurfaceTransientState(state, surface, firstDraft).openPanel,
    ).toBeNull();
    expect(
      workbookGridSurfaceTransientState(
        state,
        "cartulary.view.hosts.v1",
        secondDraft,
      ),
    ).toMatchObject({
      activeEntryKey: null,
      editingFilterFieldKey: null,
      filterDraft: secondDraft,
      openPanel: null,
    });
  });

  it("rejects impossible date equality and reversed date ranges", () => {
    const contract = requireViewContract(surface);
    expect(
      validateFilterDraft(contract, {
        fieldKey: "timeline.date_entered_sort_day",
        op: "eq",
        operandKind: "value",
        value: "2026-04-31",
        valueType: "string",
        values: [],
      }).kind,
    ).toBe("invalid");
    expect(
      validateFilterDraft(contract, {
        fieldKey: "timeline.date_entered_sort_day",
        op: "range",
        lowerKind: "gte",
        lowerValue: "2026-04-19",
        upperKind: "lte",
        upperValue: "2026-04-18",
      }).kind,
    ).toBe("invalid");
  });

  it("parses controlled values exactly and rejects malformed filter drafts", () => {
    const contract = requireViewContract(surface);
    expect(
      parseDeclaredFieldKey("timeline.capture_state", contract.groupingFields),
    ).toBe("timeline.capture_state");
    expect(
      parseDeclaredFieldKey("Capture State", contract.groupingFields),
    ).toBeNull();
    expect(parseDeclaredGroupField("", contract.groupingFields)).toEqual({
      kind: "none",
    });
    expect(
      parseDeclaredGroupField("Capture State", contract.groupingFields),
    ).toBeNull();
    expect(
      validateFilterDraft(contract, {
        fieldKey: "Capture State",
        op: "eq",
        operandKind: "value",
        value: "reviewed",
        valueType: "string",
        values: [],
      }),
    ).toEqual({
      kind: "invalid",
      message: "Select a supported filter field.",
      controls: ["field"],
    });
  });
});
