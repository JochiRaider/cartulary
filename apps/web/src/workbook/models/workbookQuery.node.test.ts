import type { GridColumn } from "@cartulary/grid-adapter";
import {
  listViewContracts,
  loadTextFold,
  requireViewContract,
} from "@cartulary/view-contracts";
import { describe, expect, it } from "vitest";
import {
  applyWorkbookLayoutToColumns,
  defaultWorkbookLayoutState,
  moveWorkbookColumn,
  reorderWorkbookColumns,
  setWorkbookColumnHidden,
  setWorkbookColumnWidth,
} from "../layout/workbookColumnLayout";
import {
  enumFilterChoices,
  toggleEnumFilterChoice,
} from "./workbookEnumFilterOperand";
import {
  applyFilterDraft,
  buildFilterFromDraft,
  buildQueryRequest,
  buildSavedViewQueryJson,
  changeFilterDraftOperandKind,
  clearFilterDraftValue,
  compareWorkbookGroupValues,
  defaultFilterDraft,
  emptyWorkbookQueryState,
  type FilterDraft,
  filterDraftForField,
  filterDraftFromFilter,
  filterDraftMembers,
  replaceWorkbookSort,
  updateGroupBy,
  validateFilterDraft,
  workbookGroupUserNames,
  workbookGroupValue,
  workbookQueryStateFromSavedViewQueryJson,
} from "./workbookQuery";
import { workbookContractForViewSchemaId } from "./workbookSurfaceQueryRuntime";

describe("workbookQuery", () => {
  it("validates every raw literal member without dropping blanks or imposing tag creation limits", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const initial = filterDraftForField(
      contract,
      "timeline.tags",
      "contains_any",
    );
    if (initial.op !== "contains_any") throw new Error("Expected membership");
    const values = filterDraftMembers([
      "  review,priority  ",
      '東京 "quoted"  text',
      "review,priority",
      "x".repeat(100),
    ]);
    const draft = { ...initial, values };
    const validation = validateFilterDraft(contract, draft);
    expect(validation).toMatchObject({
      kind: "valid",
      filter: {
        arg: {
          values: expect.arrayContaining([
            "review,priority",
            '東京 "quoted"  text',
            "x".repeat(100),
          ]),
        },
      },
    });
    expect(buildFilterFromDraft(draft)?.arg.values).toHaveLength(3);
    expect(draft.values).toBe(values);
    for (const raw of [
      "",
      "  ",
      "review\npriority",
      "review\u0000priority",
      "review\u0085priority",
      "\tpriority",
    ]) {
      const invalid = { ...draft, values: filterDraftMembers(["valid", raw]) };
      expect(validateFilterDraft(contract, invalid)).toMatchObject({
        kind: "invalid",
        controls: expect.arrayContaining(["member:1"]),
      });
      expect(
        applyFilterDraft(contract, emptyWorkbookQueryState(), invalid).filters,
      ).toEqual([]);
      expect(buildFilterFromDraft(invalid)).toBeNull();
      expect(invalid.values[1]?.value).toBe(raw);
    }
    // The single operands of a text field follow the same rule and say why.
    const evidence = requireViewContract("cartulary.view.evidence.v1");
    for (const op of ["eq", "prefix"] as const) {
      const text = filterDraftForField(evidence, "evidence.storage_ref", op);
      if (text.op !== "eq" && text.op !== "prefix")
        throw new Error("Expected a text operand");
      expect(
        validateFilterDraft(evidence, { ...text, value: " Ana \u2003" }),
      ).toMatchObject({ kind: "valid", filter: { arg: { value: "Ana" } } });
      for (const value of ["\tAna", "Ana\u0085", "A\u0000na", "\n"])
        expect(
          validateFilterDraft(evidence, { ...text, value }),
          JSON.stringify(value),
        ).toEqual({
          kind: "invalid",
          message: "Remove unsupported control characters.",
          controls: ["value"],
        });
    }
    expect(validateFilterDraft(contract, { ...draft, values: [] }).kind).toBe(
      "invalid",
    );
    const enumDraft = filterDraftForField(
      contract,
      "timeline.activity_time_pair_state",
      "eq",
    );
    if (enumDraft.op !== "eq") throw new Error("Expected enum equality");
    const clearedEnum = clearFilterDraftValue(
      {
        ...enumDraft,
        operandKind: "values",
        values: filterDraftMembers(["disabled"]),
      },
      contract,
    );
    if (clearedEnum.op !== "eq") throw new Error("Expected cleared equality");
    expect(clearedEnum.values).toEqual([]);
    expect(
      validateFilterDraft(
        contract,
        toggleEnumFilterChoice(clearedEnum, "empty", true),
      ).kind,
    ).toBe("valid");

    const numericFilter = {
      fieldKey: "extension.score",
      op: "eq" as const,
      arg: { values: [7, 3] },
    };
    expect(
      buildFilterFromDraft(filterDraftFromFilter(contract, numericFilter)),
    ).toEqual(numericFilter);
    const numeric = filterDraftFromFilter(contract, numericFilter);
    if (numeric.op !== "eq") throw new Error("Expected equality");
    for (const value of ["\ufeff", " \ufeff ", "\ufeff0"]) {
      expect(
        buildFilterFromDraft({ ...numeric, operandKind: "value", value }),
      ).toBeNull();
      expect(
        buildFilterFromDraft({
          ...numeric,
          values: filterDraftMembers(["7", value]),
        }),
      ).toBeNull();
    }
    expect(
      buildFilterFromDraft({ ...numeric, operandKind: "value", value: " 0 " })
        ?.arg.value,
    ).toBe(0);
  });
  it("preserves literal set boundaries through saved restoration and unchanged reapplication", () => {
    for (const [view, fieldKey, operators] of [
      [
        "cartulary.view.timeline.v2",
        "timeline.tags",
        ["contains_any", "contains_all"],
      ],
      [
        "cartulary.view.notes.v1",
        "note.tags",
        ["contains_any", "contains_all"],
      ],
      ["cartulary.view.parties.v1", "party.organization_name", ["eq"]],
    ] as const) {
      const contract = requireViewContract(view);
      for (const op of operators) {
        for (const values of [
          ["review,priority"],
          ["priority", "review"],
          ['Northwind, "東京"  Inc.'],
          ["\ufeff"],
          ["review", "\ufeffreview"],
          ["review\u200dpriority"],
          ["ß\u0301"],
        ]) {
          const filter = { fieldKey, op, arg: { values } };
          const saved = buildSavedViewQueryJson(contract, {
            ...emptyWorkbookQueryState(),
            filters: [filter],
          });
          const restored = workbookQueryStateFromSavedViewQueryJson(
            contract,
            saved,
          );
          expect(saved.filters[0]?.arg).toEqual({ values });
          expect(
            buildQueryRequest(contract, restored).filters?.[0]?.arg,
          ).toEqual({ values });
          const accepted = restored.filters[0];
          if (!accepted) throw new Error("Missing restored filter");
          const draft = filterDraftFromFilter(contract, accepted);
          expect(buildFilterFromDraft(draft)).toEqual(accepted);
          expect(
            buildSavedViewQueryJson(
              contract,
              applyFilterDraft(contract, restored, draft),
            ),
          ).toEqual(saved);
        }
      }
      if (operators[0] === "eq") {
        for (const arg of [
          { value: "Northwind, Inc." },
          { value: "\ufeffreview" },
          { values: ["Northwind, Inc."] },
          { value: null },
        ]) {
          const filter = { fieldKey, op: "eq" as const, arg };
          expect(
            buildFilterFromDraft(filterDraftFromFilter(contract, filter)),
          ).toEqual(filter);
        }
      }
    }
    const hosts = requireViewContract("cartulary.view.hosts.v1");
    for (const op of ["prefix", "eq"] as const) {
      const filter = {
        fieldKey: "host.location",
        op,
        arg: { value: "\ufeffß\u0301" },
      };
      expect(
        buildFilterFromDraft(filterDraftFromFilter(hosts, filter)),
      ).toEqual(filter);
    }
  });
  it("round trips declared boolean scalar set and null operands without changing JSON types", () => {
    const consumers = listViewContracts().flatMap((contract) =>
      contract.fields
        .filter(
          (field) =>
            field.readKind === "boolean" &&
            contract.filterFields.includes(field.fieldKey) &&
            field.filterOps.includes("eq"),
        )
        .map((field) => ({ contract, field })),
    );
    expect(consumers.length).toBeGreaterThan(0);
    for (const { contract, field } of consumers) {
      const initial = filterDraftForField(contract, field.fieldKey, "eq");
      expect(initial).toMatchObject({ valueType: "boolean" });
      expect(validateFilterDraft(contract, initial).kind).toBe("invalid");
      for (const arg of [
        { value: true },
        { value: false },
        { values: [true] },
        { values: [false] },
        { values: [false, true] },
        { value: null },
      ]) {
        const filter = { fieldKey: field.fieldKey, op: "eq" as const, arg };
        const state = { ...emptyWorkbookQueryState(), filters: [filter] };
        const saved = buildSavedViewQueryJson(contract, state);
        const restored = workbookQueryStateFromSavedViewQueryJson(
          contract,
          saved,
        );
        expect(restored.filters).toEqual([filter]);
        const draft = filterDraftFromFilter(contract, filter);
        expect(draft).toMatchObject({ valueType: "boolean" });
        expect(validateFilterDraft(contract, draft)).toEqual({
          kind: "valid",
          filter,
        });
        expect(
          buildQueryRequest(
            contract,
            applyFilterDraft(contract, emptyWorkbookQueryState(), draft),
          ).filters,
        ).toEqual(saved.filters);
        if (draft.op !== "eq") throw new Error("Expected equality");
        if (arg.value === null) {
          expect(
            validateFilterDraft(contract, { ...draft, operandKind: "value" })
              .kind,
          ).toBe("invalid");
          expect(
            validateFilterDraft(contract, { ...draft, operandKind: "values" })
              .kind,
          ).toBe("invalid");
        }
      }
    }
  });
  it("rejects malformed boolean operands without coercion and preserves contract overrides", () => {
    const contract = requireViewContract("cartulary.view.task_requests.v1");
    const fieldKey = "task.no_owner";
    const field = contract.fieldMap[fieldKey];
    if (!field) throw new Error("Missing declared Task Requests boolean");
    const draft = filterDraftForField(contract, fieldKey, "eq");
    if (draft.op !== "eq") throw new Error("Expected equality");
    const state = {
      ...emptyWorkbookQueryState(),
      filters: [{ fieldKey, op: "eq" as const, arg: { value: false } }],
    };
    for (const arg of [
      { value: "true" },
      { value: "false" },
      { value: 0 },
      { value: 1 },
      { values: [] },
      { values: Array(1) },
      { values: ["true"] },
      { values: [false, "false"] },
      { values: [true, null] },
      { values: [false, 0] },
      { values: "false" },
      { value: false, values: [true] },
      { value: null, extra: true },
      {},
    ]) {
      const filter = { fieldKey, op: "eq" as const, arg };
      const saved = buildSavedViewQueryJson(contract, {
        ...state,
        filters: [filter],
      });
      const restored = workbookQueryStateFromSavedViewQueryJson(
        contract,
        saved,
      );
      expect(restored.filters).toEqual([filter]);
      const invalid = filterDraftFromFilter(contract, filter);
      expect(validateFilterDraft(contract, invalid).kind).toBe("invalid");
      expect(applyFilterDraft(contract, state, invalid)).toBe(state);
      expect(buildFilterFromDraft(invalid)).toBeNull();
      if (invalid.op !== "eq") throw new Error("Expected equality");
      expect(invalid.booleanOperand?.invalidRestoredArg).toEqual(arg);
      expect(
        validateFilterDraft(
          contract,
          changeFilterDraftOperandKind(invalid, "null"),
        ),
      ).toEqual({
        kind: "valid",
        filter: { fieldKey, op: "eq", arg: { value: null } },
      });
    }
    for (const operandKind of ["value", "values", "null"] as const) {
      for (const valueType of ["string", "number"] as const) {
        const invalid = {
          ...draft,
          operandKind,
          valueType,
          value: "false",
          values: filterDraftMembers(["true"]),
          booleanOperand: { value: false, values: [true] },
        };
        expect(validateFilterDraft(contract, invalid).kind).toBe("invalid");
        expect(applyFilterDraft(contract, state, invalid)).toBe(state);
      }
    }
    for (const booleanOperand of [
      undefined,
      { value: "false", values: [] },
      { value: false, values: [false, "true"] },
      { value: 0, values: [true, null] },
    ]) {
      for (const operandKind of ["value", "values"] as const) {
        const invalid = {
          ...draft,
          operandKind,
          booleanOperand,
        } as FilterDraft;
        if (operandKind === "value" && booleanOperand?.value === false)
          continue;
        expect(validateFilterDraft(contract, invalid).kind).toBe("invalid");
        expect(applyFilterDraft(contract, state, invalid)).toBe(state);
      }
    }
    const duplicate = {
      ...draft,
      operandKind: "values" as const,
      booleanOperand: { value: undefined, values: [true, false, true, false] },
    };
    expect(validateFilterDraft(contract, duplicate)).toMatchObject({
      kind: "valid",
      filter: { arg: { values: [true, false, true, false] } },
    });
    expect(
      buildQueryRequest(contract, applyFilterDraft(contract, state, duplicate))
        .filters?.[0]?.arg,
    ).toEqual({ values: [true, false, true, false] });
    for (const overridden of [
      {
        ...contract,
        filterFields: contract.filterFields.filter((key) => key !== fieldKey),
      },
      {
        ...contract,
        fieldMap: {
          ...contract.fieldMap,
          [fieldKey]: { ...field, filterOps: [] },
        },
      },
      {
        ...contract,
        fieldMap: {
          ...contract.fieldMap,
          [fieldKey]: {
            ...field,
            readKind: "string" as const,
          },
        },
      },
    ]) {
      expect(validateFilterDraft(overridden, duplicate).kind).toBe("invalid");
      expect(applyFilterDraft(overridden, state, duplicate)).toBe(state);
      expect(filterDraftForField(overridden, fieldKey, "eq")).not.toMatchObject(
        { valueType: "boolean" },
      );
    }
  });

  it("projects active enum metadata and preserves exact set literals on reopening", () => {
    const indicators = requireViewContract("cartulary.view.indicators.v1");
    for (const [key, expected] of Object.entries({
      "indicator.indicator_type": [
        "ipv4_addr",
        "ipv6_addr",
        "domain_name",
        "url",
        "sha256",
        "email_addr",
        "registry_key",
        "process_name",
        "text",
      ],
      "indicator.value_kind": ["atomic", "pattern", "reference"],
      "indicator.lifecycle_summary": [
        "active",
        "benign",
        "false_positive",
        "retired",
      ],
    })) {
      const field = indicators.fieldMap[key];
      expect(field).toMatchObject({
        readKind: "enum",
        filterOps: ["eq"],
        enumValues: expected,
      });
      expect(
        [null, ...expected.slice().reverse()].sort((a, b) =>
          compareWorkbookGroupValues(a, b, field),
        ),
      ).toEqual([...expected, null]);
    }
    for (const contract of listViewContracts()) {
      for (const field of contract.fields.filter(
        (field) => field.readKind === "enum" && field.filterOps.includes("eq"),
      )) {
        const draft = filterDraftForField(contract, field.fieldKey, "eq");
        if (draft.op !== "eq") throw new Error("Expected equality");
        expect(enumFilterChoices(contract, draft)).toEqual(field.enumValues);
        const first = field.enumValues?.[0];
        if (!first) continue;
        const custom = ["Custom,with,commas", "CUSTOM", first];
        const filter = {
          fieldKey: field.fieldKey,
          op: "eq" as const,
          arg: { values: custom },
        };
        const reopened = filterDraftFromFilter(contract, filter);
        if (reopened.op !== "eq") throw new Error("Expected equality");
        expect(reopened.values).toEqual(filterDraftMembers(custom));
        const saved = buildSavedViewQueryJson(contract, {
          ...emptyWorkbookQueryState(),
          filters: [filter],
        });
        const restored = workbookQueryStateFromSavedViewQueryJson(
          contract,
          saved,
        ).filters[0];
        expect(restored).toEqual(filter);
        if (!restored) throw new Error("Missing restored enum filter");
        expect(filterDraftFromFilter(contract, restored)).toEqual(reopened);
        const twice = toggleEnumFilterChoice(
          toggleEnumFilterChoice(reopened, first, true),
          first,
          true,
        );
        expect(twice.values).toEqual(filterDraftMembers(custom));
        const removed = toggleEnumFilterChoice(twice, first, false);
        expect(removed.values).toEqual(filterDraftMembers(custom.slice(0, 2)));
        expect(buildFilterFromDraft(reopened)?.arg.values).toEqual(
          expect.arrayContaining(custom),
        );
        expect(
          buildFilterFromDraft({
            ...reopened,
            values: filterDraftMembers([first]),
          })?.arg,
        ).toEqual({ values: [first] });
        expect(
          buildFilterFromDraft({
            ...reopened,
            values: filterDraftMembers(["", " "]),
          }),
        ).toBeNull();
        expect(
          enumFilterChoices(contract, {
            fieldKey: field.fieldKey,
            op: "prefix",
            value: "pre",
          }),
        ).toBeNull();
        const missing = {
          ...contract,
          fieldMap: {
            ...contract.fieldMap,
            [field.fieldKey]: { ...field, enumValues: null },
          },
        };
        expect(enumFilterChoices(missing, draft)).toBeNull();
        expect(
          enumFilterChoices(
            {
              ...missing,
              fieldMap: {
                ...missing.fieldMap,
                [field.fieldKey]: { ...field, enumValues: [] },
              },
            },
            draft,
          ),
        ).toBeNull();
      }
    }
    const timeline = requireViewContract("cartulary.view.timeline.v2");
    expect(
      enumFilterChoices(
        timeline,
        filterDraftForField(timeline, "timeline.capture_state", "eq"),
      ),
    ).toEqual(["rough", "enriched", "reviewed", "superseded"]);
  });
  it("retains enum custom literals case variants and mixed equality shapes", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const draft = filterDraftForField(
      contract,
      "timeline.activity_time_pair_state",
      "eq",
    );
    if (draft.op !== "eq") throw new Error("Expected equality");
    for (const value of ["disable", "Disabled", "disabled", "empty", "unset"]) {
      const filter = buildFilterFromDraft({ ...draft, value });
      expect(filter?.arg).toEqual({ value });
      expect(validateFilterDraft(contract, { ...draft, value }).kind).toBe(
        "valid",
      );
      if (!filter) throw new Error("Expected filter");
      expect(
        buildFilterFromDraft(
          filterDraftFromFilter(
            requireViewContract("cartulary.view.timeline.v2"),
            filter,
          ),
        ),
      ).toEqual(filter);
    }
    const set = {
      ...draft,
      operandKind: "values" as const,
      values: filterDraftMembers([
        "disabled",
        "disable",
        "Disabled",
        "disabled",
      ]),
    };
    const filter = buildFilterFromDraft(set);
    expect(filter?.arg.values).toEqual(
      expect.arrayContaining(["Disabled", "disable", "disabled"]),
    );
    expect(filter?.arg.values).toHaveLength(3);
    if (!filter) throw new Error("Expected set");
    expect(
      buildFilterFromDraft(
        filterDraftFromFilter(
          requireViewContract("cartulary.view.timeline.v2"),
          filter,
        ),
      ),
    ).toEqual(filter);
    expect(
      buildFilterFromDraft({ ...set, values: filterDraftMembers(["", " "]) }),
    ).toBeNull();
    expect(
      buildFilterFromDraft({ ...draft, operandKind: "null" })?.arg,
    ).toEqual({ value: null });
  });

  it("validates calendar dates for every declared date filter", () => {
    const consumers = listViewContracts().flatMap((contract) =>
      contract.fields
        .filter(
          (field) =>
            field.readKind === "date" && field.filterOps.includes("eq"),
        )
        .map((field) => ({ contract, field })),
    );
    expect(consumers.length).toBeGreaterThan(0);
    for (const { contract, field } of consumers) {
      const draft = filterDraftForField(contract, field.fieldKey, "eq");
      if (draft.op !== "eq") throw new Error("Date equality unavailable");
      for (const value of [
        "0000-02-29",
        "0001-01-01",
        "0099-12-31",
        "2000-02-29",
        "2024-02-29",
        "2026-04-18",
        "9999-12-31",
        " 2026-04-18 \n",
      ]) {
        expect(
          validateFilterDraft(contract, { ...draft, value }).kind,
          `${field.fieldKey}: ${value}`,
        ).toBe("valid");
      }
      for (const value of [
        "",
        "1900-02-29",
        "2026-02-29",
        "2026-04-31",
        "2026-00-01",
        "2026-13-01",
        "2026-04-00",
        "2026-4-18",
        "26-04-18",
        "2026/04/18",
        "2026-04-18T00:00:00Z",
        "2026-04-18 extra",
        "10000-01-01",
      ]) {
        expect(
          validateFilterDraft(contract, { ...draft, value }).kind,
          `${field.fieldKey}: ${value}`,
        ).toBe("invalid");
      }
    }
  });

  it("preserves date equality sets null encoding and exact raw input", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const draft = filterDraftForField(
      contract,
      "timeline.date_entered_sort_day",
      "eq",
    );
    if (draft.op !== "eq") throw new Error("Expected equality");
    const values = filterDraftMembers([
      " 2026-04-19",
      "2026-04-18",
      "2026-04-19 ",
    ]);
    const set = { ...draft, operandKind: "values" as const, values };
    expect(
      applyFilterDraft(contract, emptyWorkbookQueryState(), set).filters[0]
        ?.arg,
    ).toEqual({ values: ["2026-04-18", "2026-04-19"] });
    expect(set.values).toBe(values);
    for (const values of [
      filterDraftMembers(["", " "]),
      filterDraftMembers(["2026-04-31", "2026-04-18"]),
      filterDraftMembers(["2026-04-18", "2026-04-31", "2026-04-19"]),
      filterDraftMembers(["2026-04-18", "null"]),
      filterDraftMembers(["2026-04-18", "2026-04-19T00:00:00Z"]),
    ]) {
      const invalid = { ...set, values };
      const state = emptyWorkbookQueryState();
      expect(applyFilterDraft(contract, state, invalid)).toBe(state);
      expect(invalid.values).toBe(values);
    }
    expect(
      applyFilterDraft(contract, emptyWorkbookQueryState(), {
        ...draft,
        operandKind: "null",
        value: "2026-04-31",
      }).filters[0]?.arg,
    ).toEqual({ value: null });
    expect(
      validateFilterDraft(contract, {
        ...draft,
        valueType: "number",
        value: "20260418",
      }).kind,
    ).toBe("invalid");
    expect(
      validateFilterDraft(contract, {
        ...draft,
        valueType: "boolean",
        booleanOperand: { value: true, values: [] },
      }).kind,
    ).toBe("invalid");
  });

  it("validates one-sided date ranges and inclusive boundaries", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const draft = filterDraftForField(
      contract,
      "timeline.date_entered_sort_day",
      "range",
    );
    if (draft.op !== "range") throw new Error("Expected range");
    for (const [lowerValue, upperValue, kind] of [
      ["", "", "invalid"],
      [" ", "\n", "invalid"],
      ["2026-04-18", "", "valid"],
      ["", "2026-04-18", "valid"],
      [" 2026-04-18 ", "2026-04-19", "valid"],
      ["2026-04-19", "2026-04-18", "invalid"],
      ["2026-04-31", "", "invalid"],
      ["", "2026-02-29", "invalid"],
      ["2026-4-18", "2026-04-19", "invalid"],
    ])
      expect(
        validateFilterDraft(contract, {
          ...draft,
          lowerValue: lowerValue ?? "",
          upperValue: upperValue ?? "",
        }).kind,
      ).toBe(kind);
    for (const lowerKind of ["gte", "gt"] as const) {
      for (const upperKind of ["lte", "lt"] as const) {
        expect(
          validateFilterDraft(contract, {
            ...draft,
            lowerKind,
            upperKind,
            lowerValue: "2026-04-18",
            upperValue: "2026-04-18",
          }).kind,
        ).toBe(
          lowerKind === "gte" && upperKind === "lte" ? "valid" : "invalid",
        );
        expect(
          validateFilterDraft(contract, {
            ...draft,
            lowerKind,
            upperKind,
            lowerValue: "2026-04-18",
            upperValue: "2026-04-19",
          }).kind,
        ).toBe("valid");
      }
    }
    expect(
      applyFilterDraft(contract, emptyWorkbookQueryState(), {
        ...draft,
        lowerKind: "gt",
        lowerValue: " 2026-04-18 ",
        upperValue: "",
      }).filters[0]?.arg,
    ).toEqual({ gt: "2026-04-18" });
  });

  it("keeps text operands unchanged and rejects malformed timestamp and wrong-schema drafts", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const text: FilterDraft = {
      fieldKey: "timeline.tags",
      op: "contains_any",
      values: filterDraftMembers(["  query words  "]),
    };
    expect(
      applyFilterDraft(contract, emptyWorkbookQueryState(), text).filters[0]
        ?.arg,
    ).toEqual({ values: ["query words"] });
    const timestampContract = requireViewContract(
      "cartulary.view.task_requests.v1",
    );
    const timestamp = filterDraftForField(
      timestampContract,
      "task.due_at",
      "range",
    );
    if (timestamp.op !== "range") throw new Error("Expected timestamp range");
    expect(
      validateFilterDraft(timestampContract, {
        ...timestamp,
        lowerValue: "unchanged timestamp input",
        upperValue: "2026-04-18T00:00:00+04:00",
      }).kind,
    ).toBe("invalid");
    const state = emptyWorkbookQueryState();
    expect(
      applyFilterDraft(requireViewContract("cartulary.view.hosts.v1"), state, {
        ...timestamp,
        fieldKey: "timeline.date_entered_sort_day",
        lowerValue: "2026-04-18",
      }),
    ).toBe(state);
  });

  it("validates timestamp equality for every declared timestamp filter without losing raw input", () => {
    const consumers = listViewContracts().flatMap((contract) =>
      contract.fields
        .filter(
          (field) =>
            field.readKind === "timestamp" &&
            contract.filterFields.includes(field.fieldKey),
        )
        .map((field) => ({ contract, field })),
    );
    expect(consumers.length).toBeGreaterThan(0);
    for (const { contract, field } of consumers) {
      const draft = filterDraftForField(contract, field.fieldKey, "eq");
      if (draft.op !== "eq") throw new Error("Expected timestamp equality");
      for (const value of [
        "0000-02-29T00:00:00Z",
        "0099-12-31T23:59:59Z",
        "2000-02-29T12:00:00Z",
        "2026-04-18T00:00:00Z",
        "2026-04-17T20:00:00-04:00",
        "2026-04-18T00:00:00.000000001Z",
        "2026-04-18T00:00:00.1234567899+05:30",
        " 2026-04-18T00:00:00.1Z \n",
      ]) {
        const raw = { ...draft, value };
        expect(
          validateFilterDraft(contract, raw),
          `${field.fieldKey}: ${value}`,
        ).toEqual({
          kind: "valid",
          filter: {
            fieldKey: field.fieldKey,
            op: "eq",
            arg: { value: value.trim() },
          },
        });
        expect(raw.value).toBe(value);
      }
      for (const value of [
        "",
        "tomorrow",
        "1900-02-29T00:00:00Z",
        "2026-02-29T00:00:00Z",
        "2026-04-31T00:00:00Z",
        "2026-04-18",
        "2026-04-18T00:00:00",
        "2026-04-18T24:00:00Z",
        "2026-04-18T00:60:00Z",
        "2026-04-18T00:00:60Z",
        "2026-04-18T00:00:00+24:00",
        "2026-04-18T00:00:00+01:60",
        "2026-04-18T0:00:00Z",
        "2026-04-18t00:00:00z",
        "2026-04-18T00:00:00,1Z",
      ]) {
        const state = emptyWorkbookQueryState();
        expect(
          validateFilterDraft(contract, { ...draft, value }),
          `${field.fieldKey}: ${value}`,
        ).toMatchObject({
          kind: "invalid",
          controls: ["value"],
          message: expect.stringContaining("2026-04-18T00:00:00Z"),
        });
        expect(applyFilterDraft(contract, state, { ...draft, value })).toBe(
          state,
        );
      }
      expect(
        validateFilterDraft(contract, { ...draft, operandKind: "null" }),
      ).toMatchObject({ kind: "valid", filter: { arg: { value: null } } });
      expect(
        validateFilterDraft(contract, {
          ...draft,
          valueType: "number",
          value: "42",
        }).kind,
      ).toBe("invalid");
    }
  });

  it("rejects every invalid timestamp set member and round trips valid saved operands", () => {
    const contract = requireViewContract("cartulary.view.notes.v1");
    const draft = filterDraftForField(contract, "note.updated_at", "eq");
    if (draft.op !== "eq") throw new Error("Expected equality");
    const a = "2026-04-18T00:00:00.000000001Z";
    const b = "2026-04-17T20:00:00.1-04:00";
    for (const values of [
      [],
      filterDraftMembers([a, "tomorrow"]),
      filterDraftMembers([a, ""]),
      filterDraftMembers([a, " ", b]),
      filterDraftMembers([a, null] as unknown as string[]),
      filterDraftMembers([a, 42] as unknown as string[]),
      filterDraftMembers(Object.assign(Array<string>(2), { 0: a })),
    ]) {
      const raw = { ...draft, operandKind: "values" as const, values };
      const state = emptyWorkbookQueryState();
      expect(applyFilterDraft(contract, state, raw)).toBe(state);
      expect(raw.values).toBe(values);
    }
    for (const arg of [
      { value: a },
      { values: [a, b].sort() },
      { value: null },
      { gte: a, lte: b },
    ]) {
      const filter = {
        fieldKey: draft.fieldKey,
        op: "gte" in arg ? ("range" as const) : ("eq" as const),
        arg,
      };
      const state = { ...emptyWorkbookQueryState(), filters: [filter] };
      const restored = workbookQueryStateFromSavedViewQueryJson(
        contract,
        buildSavedViewQueryJson(contract, state),
      );
      expect(restored).toEqual(state);
      const restoredFilter = restored.filters[0];
      if (!restoredFilter) throw new Error("Missing restored filter");
      expect(
        validateFilterDraft(
          contract,
          filterDraftFromFilter(contract, restoredFilter),
        ),
      ).toEqual({ kind: "valid", filter });
    }
  });

  it("compares timestamp ranges as nanosecond instants with offset and inclusive equality semantics", () => {
    const contract = requireViewContract("cartulary.view.task_requests.v1");
    const draft = filterDraftForField(contract, "task.due_at", "range");
    if (draft.op !== "range") throw new Error("Expected range");
    for (const [lowerValue, upperValue, kind] of [
      ["", "", "invalid"],
      ["tomorrow", "", "invalid"],
      ["", "tomorrow", "invalid"],
      ["2026-04-18T00:00:00Z", "", "valid"],
      ["", "2026-04-18T00:00:00Z", "valid"],
      ["2026-04-18T00:00:00Z", "2026-04-18T00:00:00.1Z", "valid"],
      ["2026-04-18T00:00:00.1Z", "2026-04-18T00:00:00Z", "invalid"],
      [
        "2026-04-18T00:00:00.000000001Z",
        "2026-04-18T00:00:00.000000002Z",
        "valid",
      ],
      [
        "2026-04-18T00:00:00.000000002Z",
        "2026-04-18T00:00:00.000000001Z",
        "invalid",
      ],
      ["2026-04-18T00:30:00+01:00", "2026-04-17T23:45:00Z", "valid"],
      ["2026-04-17T23:45:00Z", "2026-04-18T00:30:00+01:00", "invalid"],
    ] as const) {
      expect(
        validateFilterDraft(contract, { ...draft, lowerValue, upperValue })
          .kind,
        `${lowerValue}..${upperValue}`,
      ).toBe(kind);
    }
    for (const lowerKind of ["gt", "gte"] as const)
      for (const upperKind of ["lt", "lte"] as const) {
        for (const [lowerValue, upperValue] of [
          ["2026-04-18T00:00:00Z", "2026-04-17T20:00:00-04:00"],
          [
            "2026-04-18T00:00:00.1234567899Z",
            "2026-04-18T00:00:00.1234567891Z",
          ],
        ])
          expect(
            validateFilterDraft(contract, {
              ...draft,
              lowerKind,
              upperKind,
              lowerValue: lowerValue ?? "",
              upperValue: upperValue ?? "",
            }).kind,
          ).toBe(
            lowerKind === "gte" && upperKind === "lte" ? "valid" : "invalid",
          );
      }
    expect(
      validateFilterDraft(contract, {
        ...draft,
        lowerValue: "tomorrow",
        upperValue: "2026-04-18T00:00:00Z",
      }),
    ).toMatchObject({ kind: "invalid", controls: ["lower_value"] });
    expect(
      validateFilterDraft(contract, {
        ...draft,
        upperValue: "tomorrow",
        lowerValue: "2026-04-18T00:00:00Z",
      }),
    ).toMatchObject({ kind: "invalid", controls: ["upper_value"] });
  });

  it("refuses impossible date drafts without replacing query state", () => {
    const state = emptyWorkbookQueryState();
    expect(
      applyFilterDraft(
        requireViewContract("cartulary.view.timeline.v2"),
        state,
        {
          fieldKey: "timeline.date_entered_sort_day",
          op: "eq",
          operandKind: "value",
          value: " 2026-04-31 ",
          valueType: "string",
          values: [],
        },
      ),
    ).toBe(state);
  });

  it("builds every declared filter operator without losing argument shape", () => {
    const filters = [
      buildFilterFromDraft({
        fieldKey: "eq",
        op: "eq",
        operandKind: "null",
        value: "",
        valueType: "string",
        values: [],
      }),
      buildFilterFromDraft({
        fieldKey: "range",
        lowerKind: "gt",
        lowerValue: "1",
        op: "range",
        upperKind: "lte",
        upperValue: "9",
      }),
      buildFilterFromDraft({
        fieldKey: "any",
        op: "contains_any",
        values: filterDraftMembers(["b", "a"]),
      }),
      buildFilterFromDraft({
        fieldKey: "all",
        op: "contains_all",
        values: filterDraftMembers(["b", "a"]),
      }),
      buildFilterFromDraft({ fieldKey: "prefix", op: "prefix", value: "pre" }),
      buildFilterFromDraft({
        fieldKey: "text",
        op: "full_text",
        query: "one  two",
      }),
    ];
    expect(filters).toEqual([
      { arg: { value: null }, fieldKey: "eq", op: "eq" },
      { arg: { gt: "1", lte: "9" }, fieldKey: "range", op: "range" },
      { arg: { values: ["a", "b"] }, fieldKey: "any", op: "contains_any" },
      { arg: { values: ["a", "b"] }, fieldKey: "all", op: "contains_all" },
      { arg: { value: "pre" }, fieldKey: "prefix", op: "prefix" },
      { arg: { query: "one  two" }, fieldKey: "text", op: "full_text" },
    ]);
    expect(
      filters.map(
        (filter) =>
          filter &&
          filterDraftFromFilter(
            requireViewContract("cartulary.view.timeline.v2"),
            filter,
          ).op,
      ),
    ).toEqual([
      "eq",
      "range",
      "contains_any",
      "contains_all",
      "prefix",
      "full_text",
    ]);
  });

  it("builds tag and boolean filters from the client-local draft state", () => {
    const state = applyFilterDraft(
      requireViewContract("cartulary.view.timeline.v2"),
      emptyWorkbookQueryState(),
      {
        fieldKey: "timeline.tags",
        op: "contains_any",
        values: filterDraftMembers(["phish", "c2", "𐀀", "\uE000", "Zulu"]),
      },
    );

    expect(state.filters).toEqual([
      {
        fieldKey: "timeline.tags",
        op: "contains_any",
        arg: {
          values: ["Zulu", "c2", "phish", "\uE000", "𐀀"],
        },
      },
    ]);

    expect(
      applyFilterDraft(
        requireViewContract("cartulary.view.timeline.v2"),
        emptyWorkbookQueryState(),
        {
          booleanOperand: { value: true, values: [] },
          fieldKey: "timeline.has_evidence",
          op: "eq",
          operandKind: "value",
          value: "",
          valueType: "boolean",
          values: [],
        },
      ).filters,
    ).toEqual([
      {
        fieldKey: "timeline.has_evidence",
        op: "eq",
        arg: {
          value: true,
        },
      },
    ]);
  });

  it("keeps grouping separate from authored sorting and cleared overrides", async () => {
    const fold = await loadTextFold();
    const hosts = requireViewContract("cartulary.view.hosts.v1");
    const compare = (field: string) => (a: string | null, b: string | null) =>
      compareWorkbookGroupValues(a, b, hosts.fieldMap[field], fold);
    expect(
      [
        null,
        "Zeta",
        "gamma",
        "alpha",
        "Beta",
        "Straße",
        "STRASSE",
        "ꭰ",
        "Ꭰ",
        "𐀀",
        "\uE000",
      ].sort(compare("host.criticality")),
    ).toEqual([
      "alpha",
      "Beta",
      "gamma",
      "STRASSE",
      "Straße",
      "Zeta",
      "Ꭰ",
      "ꭰ",
      "\uE000",
      "𐀀",
      null,
    ]);
    expect(
      ["canonical", null, "stub"].sort(compare("host.host_state")),
    ).toEqual(["stub", "canonical", null]);

    // Users group in the order of their names and head each group with one.
    const findings = requireViewContract("cartulary.view.findings.v1");
    const owner = findings.fieldMap["finding.owner_user_id"];
    const names = workbookGroupUserNames(
      [
        { value: "user-1", display_text: "zoe" },
        { value: "user-2", display_text: "Ada" },
        { value: "user-4", display_text: "Ada" },
        { value: "user-3", display_text: "bob" },
        { value: null },
      ].map((cell) => ({ cells: { "finding.owner_user_id": cell } })),
      owner,
    );
    expect(names.get("user-1")).toBe("zoe");
    expect(
      [null, "user-1", "user-4", "user-3", "user-2"].sort((a, b) =>
        compareWorkbookGroupValues(a, b, owner, fold, names),
      ),
    ).toEqual(["user-2", "user-4", "user-3", "user-1", null]);
    expect(
      workbookGroupUserNames(
        [{ cells: { "host.criticality": { value: "high" } } }],
        hosts.fieldMap["host.criticality"],
      ).size,
    ).toBe(0);

    expect([null, "z", "a"].sort(compareWorkbookGroupValues)).toEqual([
      "a",
      "z",
      null,
    ]);
    expect([true, null, false].sort(compareWorkbookGroupValues)).toEqual([
      false,
      true,
      null,
    ]);
    expect([10, null, 2].sort(compareWorkbookGroupValues)).toEqual([
      2,
      10,
      null,
    ]);
    expect(
      workbookGroupValue({ group_values: { state: false } }, "state"),
    ).toBe(false);
    expect(
      workbookGroupValue({ group_values: { state: null } }, "state"),
    ).toBeNull();

    const contract = requireViewContract("cartulary.view.timeline.v2");
    const next = updateGroupBy(
      contract,
      replaceWorkbookSort(contract, emptyWorkbookQueryState(), [
        { direction: "asc", fieldKey: "timeline.activity_synopsis_text" },
      ]),
      "timeline.capture_state",
    );

    expect(buildQueryRequest(contract, next)).toEqual({
      group_by: "timeline.capture_state",
      sort: [
        { field_key: "timeline.activity_synopsis_text", direction: "asc" },
      ],
    });
    expect(buildQueryRequest(contract, { ...next, sort: [] })).toEqual({
      group_by: "timeline.capture_state",
    });
  });

  it("enforces the owner limit on a replaced sort", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const sortable = contract.fields
      .map((field) => field.fieldKey)
      .filter((fieldKey) => contract.sortableFieldMap[fieldKey])
      .slice(0, 9);
    expect(sortable).toHaveLength(9);
    const state = replaceWorkbookSort(
      contract,
      emptyWorkbookQueryState(),
      sortable.map((fieldKey) => ({ direction: "asc" as const, fieldKey })),
    );
    expect(state.sort.map((entry) => entry.fieldKey)).toEqual(
      sortable.slice(0, 8),
    );
  });

  it("initializes filter drafts from the declared contract operators", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    expect(defaultFilterDraft(contract).fieldKey).toBe(
      "timeline.date_entered_sort_day",
    );
    expect(
      workbookContractForViewSchemaId("cartulary.view.notes.v1").viewSchemaId,
    ).toBe("cartulary.view.notes.v1");
    expect(() =>
      workbookContractForViewSchemaId("cartulary.view.unknown.v1"),
    ).toThrow("Unknown workbook view schema");
  });

  it("keeps a full semantic layout permutation while compiling visible columns", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const initial = defaultWorkbookLayoutState(contract);
    const [first, second] = initial.columnOrder;
    expect(first).toBeDefined();
    expect(second).toBeDefined();
    if (first === undefined || second === undefined) return;
    const reordered = reorderWorkbookColumns(contract, initial, second, first);
    const hidden = setWorkbookColumnHidden(contract, reordered, first, true);
    const sized = setWorkbookColumnWidth(contract, hidden, second, 480);
    const columns = contract.fields.map(
      (field): GridColumn<Record<string, never>> => ({
        fieldKey: field.fieldKey,
        label: field.label,
        renderCell: () => null,
      }),
    );

    expect(sized.columnOrder).toHaveLength(contract.fields.length);
    expect(sized.columnOrder.slice(0, 2)).toEqual([second, first]);
    expect(
      applyWorkbookLayoutToColumns(contract, columns, sized)
        .slice(0, 1)
        .map((column) => ({ key: column.fieldKey, width: column.width })),
    ).toEqual([{ key: second, width: 480 }]);
    expect(moveWorkbookColumn(contract, sized, second, "earlier")).toEqual(
      sized,
    );
  });

  it("rejects structural layout keys and out-of-range widths", () => {
    const contract = requireViewContract("cartulary.view.timeline.v2");
    const initial = defaultWorkbookLayoutState(contract);
    expect(
      setWorkbookColumnWidth(contract, initial, "__selection__", 96),
    ).toEqual(initial);
    const fieldKey = initial.columnOrder[0] ?? "";
    expect(setWorkbookColumnWidth(contract, initial, fieldKey, 39)).toEqual(
      initial,
    );
    expect(setWorkbookColumnWidth(contract, initial, fieldKey, 4097)).toEqual(
      initial,
    );
  });
});
