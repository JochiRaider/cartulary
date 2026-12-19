import type { GridGroupingScalar } from "@cartulary/grid-adapter";
import {
  resolveHeaderSortFieldKey,
  type ViewContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import type { WorkbookProtocolQueryViewRequest } from "../adapters/workbookProtocolTypes";
import {
  type BooleanFilterOperandDraft,
  booleanFilterOperandDecision,
  emptyBooleanFilterOperand,
  isBooleanEqualityFilter,
  restoreBooleanFilterOperand,
} from "./workbookBooleanFilterOperand";
import { isWorkbookColumnWidth } from "./workbookColumnSizing";
import {
  timestampFilterGuidance,
  timestampFilterInstant,
} from "./workbookTimestampFilterOperand";

export type WorkbookFilter = {
  readonly arg: Record<string, unknown>;
  readonly fieldKey: string;
  readonly op: WorkbookFilterOperator;
};

// JavaScript compares UTF-16 units. A scalar comparison also agrees with
// UTF-8 byte order for supplementary characters and BMP private-use keys.
function compareScalars(left: string, right: string): number {
  let i = 0;
  while (i < left.length && i < right.length) {
    const a = left.codePointAt(i) ?? 0;
    const b = right.codePointAt(i) ?? 0;
    if (a !== b) return a - b;
    i += a > 0xffff ? 2 : 1;
  }
  return left.length - right.length;
}

/** Core 03 group order leaves the server's row order within each group alone. */
export function compareWorkbookGroupValues(
  left: GridGroupingScalar,
  right: GridGroupingScalar,
  field?: Pick<ViewFieldContract, "readKind" | "enumValues">,
  fold?: (value: string) => string,
): number {
  if (left === right) return 0;
  if (left === null) return 1;
  if (right === null) return -1;
  if (typeof left === "string" && typeof right === "string") {
    if (field?.readKind === "enum" && field.enumValues) {
      return field.enumValues.indexOf(left) - field.enumValues.indexOf(right);
    }
    if (field?.readKind === "text") {
      if (!fold) throw new Error("Text grouping requires the Unicode fold");
      return (
        compareScalars(fold(left), fold(right)) || compareScalars(left, right)
      );
    }
    if (field?.readKind === "timestamp") {
      const a = timestampFilterInstant(left),
        b = timestampFilterInstant(right);
      if (a !== null && b !== null) return a === b ? 0 : a < b ? -1 : 1;
    }
    return compareScalars(left, right);
  }
  return left < right ? -1 : 1;
}

export function workbookGroupValue(
  row: { readonly group_values?: Record<string, unknown> },
  fieldKey: string,
): GridGroupingScalar {
  const value = row.group_values?.[fieldKey];
  return typeof value === "string" ||
    typeof value === "boolean" ||
    typeof value === "number"
    ? value
    : null;
}

export type WorkbookFilterOperator =
  | "contains_all"
  | "contains_any"
  | "eq"
  | "full_text"
  | "prefix"
  | "range";

export type WorkbookSortEntry = {
  readonly direction: "asc" | "desc";
  readonly fieldKey: string;
};

export type WorkbookQueryState = {
  readonly filters: readonly WorkbookFilter[];
  readonly groupBy: string | null;
  readonly sort: readonly WorkbookSortEntry[];
};

export type WorkbookSavedViewFilterJson = {
  readonly arg: Record<string, unknown>;
  readonly field_key: string;
  readonly op: WorkbookFilterOperator;
};

export type WorkbookSavedViewQueryJson = {
  readonly filters: readonly WorkbookSavedViewFilterJson[];
  readonly group_by?: string;
  readonly sort: readonly WorkbookSavedViewSortJson[];
};

export type WorkbookSavedViewSortJson = {
  readonly direction: "asc" | "desc";
  readonly field_key: string;
};

export type WorkbookLayoutColumnWidth = {
  readonly fieldKey: string;
  readonly widthPx: number;
};

export type WorkbookLayoutState = {
  readonly frozenThroughFieldKey?: string | null | undefined;
  readonly columnOrder?: readonly string[] | undefined;
  readonly columnWidths?:
    | Readonly<Record<string, number>>
    | readonly WorkbookLayoutColumnWidth[]
    | undefined;
  readonly hiddenFieldKeys?: readonly string[] | undefined;
};

export type WorkbookSavedViewLayoutJson = {
  readonly column_order: readonly string[];
  readonly column_widths: readonly {
    readonly field_key: string;
    readonly width_px: number;
  }[];
  readonly hidden_field_keys: readonly string[];
  readonly layout_schema_id: "cartulary.layout.v2";
  readonly frozen_through_field_key: string | null;
};

export type FilterDraftMember = {
  readonly id: number;
  readonly value: string;
};

/** IDs address editing slots only; they never enter query JSON. */
export function filterDraftMembers(
  values: readonly string[],
): readonly FilterDraftMember[] {
  return values.map((value, id) => ({ id, value }));
}

export function appendFilterDraftMember(
  members: readonly FilterDraftMember[],
  value = "",
): readonly FilterDraftMember[] {
  return [
    ...members,
    { id: Math.max(-1, ...members.map((member) => member.id)) + 1, value },
  ];
}

export function filterMemberControlKeys(
  members: readonly FilterDraftMember[],
): readonly string[] {
  return [
    ...members.flatMap((member) => [
      `member:${member.id}`,
      `member_remove:${member.id}`,
    ]),
    "member_add",
  ];
}

export function formatFilterSetMembers(values: readonly unknown[]): string {
  return `[${values.map((value) => JSON.stringify(value)).join(", ")}]`;
}

export type FilterDraft =
  | {
      readonly booleanOperand?: BooleanFilterOperandDraft;
      readonly fieldKey: string;
      readonly op: "eq";
      readonly operandKind: "null" | "value" | "values";
      readonly value: string;
      readonly valueType: "boolean" | "number" | "string";
      readonly values: readonly FilterDraftMember[];
    }
  | {
      readonly fieldKey: string;
      readonly lowerKind: "gt" | "gte";
      readonly lowerValue: string;
      readonly op: "range";
      readonly upperKind: "lt" | "lte";
      readonly upperValue: string;
    }
  | {
      readonly fieldKey: string;
      readonly op: "contains_all" | "contains_any";
      readonly values: readonly FilterDraftMember[];
    }
  | {
      readonly fieldKey: string;
      readonly op: "prefix";
      readonly value: string;
    }
  | {
      readonly fieldKey: string;
      readonly op: "full_text";
      readonly query: string;
    };

export type FilterDraftControl =
  | "field"
  | "operator"
  | "value"
  | `member:${number}`
  | "lower_kind"
  | "lower_value"
  | "upper_kind"
  | "upper_value";

export type FilterDraftValidation =
  | { readonly kind: "valid"; readonly filter: WorkbookFilter }
  | {
      readonly kind: "invalid";
      readonly message: string;
      readonly controls: readonly FilterDraftControl[];
    };

/** One contract-aware decision for editor feedback and draft admission. Raw input is untouched. */
export function validateFilterDraft(
  contract: ViewContract,
  draft: FilterDraft,
): FilterDraftValidation {
  const invalid = (
    message: string,
    controls: readonly FilterDraftControl[],
  ): FilterDraftValidation => ({ kind: "invalid", message, controls });
  if (!contract.filterFields.includes(draft.fieldKey)) {
    return invalid("Select a supported filter field.", ["field"]);
  }
  const field = contract.fieldMap[draft.fieldKey];
  if (!field?.filterOps.includes(draft.op)) {
    return invalid("Select a supported operator for this field.", ["operator"]);
  }
  if (
    isBooleanEqualityFilter(contract, draft.fieldKey, draft.op) &&
    draft.op === "eq"
  ) {
    if (draft.valueType !== "boolean") {
      return invalid(
        "Choose a boolean value for this field: true, false, or empty.",
        ["value"],
      );
    }
    const decision = booleanFilterOperandDecision(
      draft.operandKind,
      draft.booleanOperand,
    );
    return decision.kind === "invalid"
      ? invalid(decision.message, ["value"])
      : {
          kind: "valid",
          filter: { fieldKey: draft.fieldKey, op: "eq", arg: decision.arg },
        };
  }
  if (
    draft.op === "eq" &&
    draft.valueType === "boolean" &&
    field.readKind !== "boolean"
  ) {
    return invalid("Select this field again to use its declared value type.", [
      "field",
    ]);
  }
  if (
    draft.op === "contains_any" ||
    draft.op === "contains_all" ||
    (draft.op === "eq" && draft.operandKind === "values")
  ) {
    const invalidMembers = Array.from(draft.values).filter(
      isInvalidDraftMember,
    );
    if (draft.values.length === 0 || invalidMembers.length > 0) {
      return invalid(
        "Every member needs a valid value. Edit or remove empty values and unsupported control characters.",
        [
          "value",
          ...invalidMembers.flatMap((member) =>
            member ? [`member:${member.id}` as const] : [],
          ),
        ],
      );
    }
  }
  if (field.readKind === "timestamp") {
    if (draft.op === "eq" && draft.operandKind !== "null") {
      // Check every raw member before the serializer trims, sorts and coalesces values.
      const values =
        draft.operandKind === "values"
          ? draft.values.map((member) => member.value)
          : [draft.value];
      if (
        draft.valueType !== "string" ||
        values.length === 0 ||
        Array.from(values).some(
          (value) =>
            typeof value !== "string" ||
            timestampFilterInstant(value.trim()) === null,
        )
      ) {
        return invalid(
          draft.operandKind === "values"
            ? `Every set member must be a timestamp. ${timestampFilterGuidance}`
            : timestampFilterGuidance,
          ["value"],
        );
      }
    }
    if (draft.op === "range") {
      const lower = draft.lowerValue.trim(),
        upper = draft.upperValue.trim();
      if (lower === "" && upper === "")
        return invalid(
          `Enter at least one timestamp bound. ${timestampFilterGuidance}`,
          ["lower_value", "upper_value"],
        );
      const lowerInstant = timestampFilterInstant(lower),
        upperInstant = timestampFilterInstant(upper);
      const badLower = lower !== "" && lowerInstant === null,
        badUpper = upper !== "" && upperInstant === null;
      if (badLower || badUpper)
        return invalid(timestampFilterGuidance, [
          ...(badLower ? ["lower_value" as const] : []),
          ...(badUpper ? ["upper_value" as const] : []),
        ]);
      if (lowerInstant !== null && upperInstant !== null) {
        if (lowerInstant > upperInstant)
          return invalid(
            "The lower-bound timestamp must be at or before the upper-bound timestamp.",
            ["lower_value", "upper_value"],
          );
        if (
          lowerInstant === upperInstant &&
          (draft.lowerKind === "gt" || draft.upperKind === "lt")
        )
          return invalid(
            "Equal instants require inclusive lower and upper bounds.",
            ["lower_value", "upper_value", "lower_kind", "upper_kind"],
          );
      }
    }
  }
  const filter = buildFilterFromDraft(draft);
  if (field.readKind === "date" && draft.op === "range") {
    const lower = draft.lowerValue.trim();
    const upper = draft.upperValue.trim();
    if (lower === "" && upper === "") {
      return invalid("Enter at least one date bound in YYYY-MM-DD.", [
        "lower_value",
        "upper_value",
      ]);
    }
    const badLower = lower !== "" && !validCalendarDate(lower);
    const badUpper = upper !== "" && !validCalendarDate(upper);
    if (badLower || badUpper) {
      return invalid(
        badLower && badUpper
          ? "Enter real lower- and upper-bound dates in YYYY-MM-DD."
          : badLower
            ? "Enter a real lower-bound date in YYYY-MM-DD."
            : "Enter a real upper-bound date in YYYY-MM-DD.",
        [
          ...(badLower ? ["lower_value" as const] : []),
          ...(badUpper ? ["upper_value" as const] : []),
        ],
      );
    }
    if (lower !== "" && upper !== "") {
      if (lower > upper) {
        return invalid(
          "The lower-bound date must be on or before the upper-bound date.",
          ["lower_value", "upper_value"],
        );
      }
      if (
        lower === upper &&
        (draft.lowerKind === "gt" || draft.upperKind === "lt")
      ) {
        return invalid(
          "Equal dates require inclusive lower and upper bounds.",
          ["lower_value", "upper_value", "lower_kind", "upper_kind"],
        );
      }
    }
  }
  if (filter === null) {
    return invalid(
      field.readKind === "date"
        ? "Enter a real date in YYYY-MM-DD before applying this filter."
        : "Enter a value before applying this filter.",
      draft.op === "range" ? ["lower_value", "upper_value"] : ["value"],
    );
  }
  if (field.readKind === "date" && draft.op === "eq") {
    if (draft.operandKind === "values") {
      const values = filter.arg.values;
      if (!Array.isArray(values) || !values.every(validCalendarDate)) {
        return invalid("Every date value must be a real date in YYYY-MM-DD.", [
          "value",
        ]);
      }
    } else if (
      filter.arg.value !== null &&
      !validCalendarDate(filter.arg.value)
    ) {
      return invalid("Enter a real date in YYYY-MM-DD.", ["value"]);
    }
  }
  return { kind: "valid", filter };
}

function validCalendarDate(value: unknown): value is string {
  if (typeof value !== "string") return false;
  const parts = /^(\d{4})-(\d{2})-(\d{2})$/u.exec(value);
  if (parts === null) return false;
  const year = Number(parts[1]),
    month = Number(parts[2]),
    day = Number(parts[3]);
  const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
  const days = [31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  return month >= 1 && month <= 12 && day >= 1 && day <= (days[month - 1] ?? 0);
}

export function emptyWorkbookQueryState(): WorkbookQueryState {
  return {
    filters: [],
    groupBy: null,
    sort: [],
  };
}

export function defaultFilterDraft(contract: ViewContract): FilterDraft {
  const [fieldKey] = contract.filterFields;
  return filterDraftForField(contract, fieldKey ?? "");
}

export function filterDraftForField(
  contract: ViewContract,
  fieldKey: string,
  requestedOperator?: WorkbookFilterOperator,
): FilterDraft {
  const field = contract.fieldMap[fieldKey];
  const allowed = field?.filterOps.filter(isWorkbookFilterOperator) ?? [];
  const op =
    requestedOperator !== undefined && allowed.includes(requestedOperator)
      ? requestedOperator
      : (allowed[0] ?? "eq");
  switch (op) {
    case "range":
      return {
        fieldKey,
        lowerKind: "gte",
        lowerValue: "",
        op,
        upperKind: "lte",
        upperValue: "",
      };
    case "contains_all":
    case "contains_any":
      return { fieldKey, op, values: filterDraftMembers([""]) };
    case "prefix":
      return { fieldKey, op, value: "" };
    case "full_text":
      return { fieldKey, op, query: "" };
    case "eq":
      return {
        ...(isBooleanEqualityFilter(contract, fieldKey, op)
          ? { booleanOperand: emptyBooleanFilterOperand() }
          : {}),
        fieldKey,
        op,
        operandKind: "value",
        value: "",
        valueType: isBooleanEqualityFilter(contract, fieldKey, op)
          ? "boolean"
          : "string",
        values: filterDraftMembers(
          field?.readKind === "enum" || field?.readKind === "boolean"
            ? []
            : [""],
        ),
      };
  }
}

/** Mode changes keep independently authored values; malformed restoration needs replacement. */
export function changeFilterDraftOperandKind(
  draft: Extract<FilterDraft, { readonly op: "eq" }>,
  operandKind: "value" | "values" | "null",
): Extract<FilterDraft, { readonly op: "eq" }> {
  return {
    ...draft,
    operandKind,
    ...(draft.booleanOperand?.invalidRestoredArg === undefined
      ? {}
      : {
          booleanOperand: emptyBooleanFilterOperand(),
        }),
  };
}

export function filterDraftFromFilter(
  contract: ViewContract,
  filter: WorkbookFilter,
): FilterDraft {
  switch (filter.op) {
    case "range":
      return {
        fieldKey: filter.fieldKey,
        lowerKind: "gt" in filter.arg ? "gt" : "gte",
        lowerValue: String(filter.arg.gt ?? filter.arg.gte ?? ""),
        op: "range",
        upperKind: "lt" in filter.arg ? "lt" : "lte",
        upperValue: String(filter.arg.lt ?? filter.arg.lte ?? ""),
      };
    case "contains_all":
    case "contains_any":
      return {
        fieldKey: filter.fieldKey,
        op: filter.op,
        values: Array.isArray(filter.arg.values)
          ? filterDraftMembers(filter.arg.values.map(String))
          : [],
      };
    case "prefix":
      return {
        fieldKey: filter.fieldKey,
        op: "prefix",
        value: typeof filter.arg.value === "string" ? filter.arg.value : "",
      };
    case "full_text":
      return {
        fieldKey: filter.fieldKey,
        op: "full_text",
        query: typeof filter.arg.query === "string" ? filter.arg.query : "",
      };
    case "eq": {
      if (isBooleanEqualityFilter(contract, filter.fieldKey, filter.op)) {
        return {
          fieldKey: filter.fieldKey,
          op: "eq",
          valueType: "boolean",
          operandKind: Object.hasOwn(filter.arg, "values")
            ? "values"
            : filter.arg.value === null
              ? "null"
              : "value",
          booleanOperand: restoreBooleanFilterOperand(filter.arg),
          value: "",
          values: [],
        };
      }
      const values = Array.isArray(filter.arg.values)
        ? filterDraftMembers(filter.arg.values.map(String))
        : [];
      const rawValue = filter.arg.value;
      return {
        fieldKey: filter.fieldKey,
        op: "eq",
        operandKind: Array.isArray(filter.arg.values)
          ? "values"
          : rawValue === null
            ? "null"
            : "value",
        value:
          typeof rawValue === "string" || typeof rawValue === "number"
            ? String(rawValue)
            : "",
        valueType:
          typeof rawValue === "number" ||
          (Array.isArray(filter.arg.values) &&
            typeof filter.arg.values[0] === "number")
            ? "number"
            : "string",
        values,
      };
    }
  }
}

export function clearFilterDraftValue(
  draft: FilterDraft,
  contract: ViewContract,
): FilterDraft {
  switch (draft.op) {
    case "eq":
      return {
        ...draft,
        ...(draft.booleanOperand
          ? { booleanOperand: emptyBooleanFilterOperand() }
          : {}),
        value: "",
        values: filterDraftMembers(
          draft.valueType === "boolean" ||
            contract.fieldMap[draft.fieldKey]?.readKind === "enum"
            ? []
            : [""],
        ),
      };
    case "range":
      return { ...draft, lowerValue: "", upperValue: "" };
    case "contains_all":
    case "contains_any":
      return { ...draft, values: filterDraftMembers([""]) };
    case "prefix":
      return { ...draft, value: "" };
    case "full_text":
      return { ...draft, query: "" };
  }
}

export function isWorkbookFilterOperator(
  value: string,
): value is WorkbookFilterOperator {
  return (
    value === "eq" ||
    value === "range" ||
    value === "contains_any" ||
    value === "contains_all" ||
    value === "prefix" ||
    value === "full_text"
  );
}

export function toggleSortField(
  contract: ViewContract,
  state: WorkbookQueryState,
  fieldKey: string,
): WorkbookQueryState {
  return cycleWorkbookSortField(contract, state, fieldKey, false);
}

export function cycleWorkbookSortField(
  contract: ViewContract,
  state: WorkbookQueryState,
  fieldKey: string,
  additive: boolean,
): WorkbookQueryState {
  const sortableFieldKey = resolveHeaderSortFieldKey(contract, fieldKey);
  if (!sortableFieldKey || !contract.sortableFieldMap[sortableFieldKey]) {
    return state;
  }

  const existing = state.sort.find(
    (entry) => entry.fieldKey === sortableFieldKey,
  );
  if (!existing) {
    return {
      ...state,
      sort: additive
        ? [
            ...state.sort,
            { fieldKey: sortableFieldKey, direction: "asc" as const },
          ].slice(0, 8)
        : [{ fieldKey: sortableFieldKey, direction: "asc" }],
    };
  }
  if (existing.direction === "asc") {
    return {
      ...state,
      sort: additive
        ? state.sort.map((entry) =>
            entry.fieldKey === sortableFieldKey
              ? { ...entry, direction: "desc" as const }
              : entry,
          )
        : [{ fieldKey: sortableFieldKey, direction: "desc" }],
    };
  }
  return {
    ...state,
    sort: additive
      ? state.sort.filter((entry) => entry.fieldKey !== sortableFieldKey)
      : [],
  };
}

export function replaceWorkbookSort(
  contract: ViewContract,
  state: WorkbookQueryState,
  sort: readonly WorkbookSortEntry[],
): WorkbookQueryState {
  return {
    ...state,
    sort: normalizeUserSortForPersistence(contract, { ...state, sort }).slice(
      0,
      8,
    ),
  };
}

export function updateGroupBy(
  contract: ViewContract,
  state: WorkbookQueryState,
  groupBy: string | null,
): WorkbookQueryState {
  if (groupBy === null || groupBy === "") {
    return {
      ...state,
      groupBy: null,
    };
  }
  if (!contract.groupableFieldMap[groupBy]) {
    return state;
  }
  return {
    ...state,
    groupBy,
  };
}

export function applyFilterDraft(
  contract: ViewContract,
  state: WorkbookQueryState,
  draft: FilterDraft,
): WorkbookQueryState {
  const validation = validateFilterDraft(contract, draft);
  if (validation.kind === "invalid") {
    return state;
  }
  const nextFilter = validation.filter;
  return {
    ...state,
    filters: [
      ...state.filters.filter(
        (filter) => filter.fieldKey !== nextFilter.fieldKey,
      ),
      nextFilter,
    ].sort((left, right) => left.fieldKey.localeCompare(right.fieldKey)),
  };
}

export function removeFilterField(
  state: WorkbookQueryState,
  fieldKey: string,
): WorkbookQueryState {
  return {
    ...state,
    filters: state.filters.filter((filter) => filter.fieldKey !== fieldKey),
  };
}

export function buildQueryRequest(
  contract: ViewContract,
  state: WorkbookQueryState,
): WorkbookProtocolQueryViewRequest {
  const request: WorkbookProtocolQueryViewRequest = {};
  const sort = normalizeUserSortForPersistence(contract, state);
  if (sort.length > 0) {
    request.sort = sort.map((entry) => ({
      direction: entry.direction,
      field_key: entry.fieldKey,
    }));
  }
  const filters = normalizeFiltersForWire(contract, state);
  if (filters.length > 0) {
    request.filters = [...filters];
  }
  if (state.groupBy && contract.groupableFieldMap[state.groupBy]) {
    request.group_by = state.groupBy;
  }
  return request;
}

export function buildSavedViewQueryJson(
  contract: ViewContract,
  state: WorkbookQueryState,
): WorkbookSavedViewQueryJson {
  const queryJson: WorkbookSavedViewQueryJson = {
    filters: normalizeFiltersForWire(contract, state),
    sort: normalizeUserSortForPersistence(contract, state).map((entry) => ({
      direction: entry.direction,
      field_key: entry.fieldKey,
    })),
  };
  if (state.groupBy && contract.groupableFieldMap[state.groupBy]) {
    return {
      ...queryJson,
      group_by: state.groupBy,
    };
  }
  return queryJson;
}

export function buildSavedViewLayoutJson(
  contract: ViewContract,
  state: WorkbookLayoutState = {},
): WorkbookSavedViewLayoutJson {
  const fieldKeys = contract.fields.map((field) => field.fieldKey);
  const allowed = new Set(fieldKeys);
  const columnOrder = canonicalColumnOrder(fieldKeys, state.columnOrder);
  return {
    layout_schema_id: "cartulary.layout.v2",
    frozen_through_field_key: state.frozenThroughFieldKey ?? null,
    column_order: columnOrder,
    hidden_field_keys: canonicalHiddenFieldKeys(
      allowed,
      state.hiddenFieldKeys ?? contract.defaultHiddenFields,
    ),
    column_widths: canonicalColumnWidths(allowed, state.columnWidths),
  };
}

export function workbookQueryStateFromSavedViewQueryJson(
  contract: ViewContract,
  value: unknown,
): WorkbookQueryState {
  if (!isObjectRecord(value)) {
    return emptyWorkbookQueryState();
  }
  const state: WorkbookQueryState = {
    filters: savedViewFiltersFromQueryJson(contract, value.filters),
    groupBy:
      typeof value.group_by === "string" &&
      contract.groupableFieldMap[value.group_by]
        ? value.group_by
        : null,
    sort: savedViewSortFromQueryJson(contract, value.sort),
  };
  return {
    ...state,
    filters: normalizeFiltersForWire(contract, state).map((filter) => ({
      arg: { ...filter.arg },
      fieldKey: filter.field_key,
      op: filter.op,
    })),
    sort: normalizeUserSortForPersistence(contract, state),
  };
}

/** Strict stored-layout boundary. Failure must never become a default layout. */
export function workbookLayoutStateFromSavedViewLayoutJson(
  contract: ViewContract,
  value: unknown,
): WorkbookLayoutState | null {
  if (!isObjectRecord(value)) return null;
  if (value.layout_schema_id !== "cartulary.layout.v2") return null;
  const keys = [
    "layout_schema_id",
    "column_order",
    "hidden_field_keys",
    "column_widths",
    "frozen_through_field_key",
  ];
  if (
    Object.keys(value).length !== keys.length ||
    keys.some((key) => !Object.hasOwn(value, key))
  )
    return null;
  const allowed = new Set(contract.fields.map((field) => field.fieldKey));
  const validKeys = (input: unknown): input is string[] =>
    Array.isArray(input) &&
    input.every((key) => typeof key === "string" && allowed.has(key)) &&
    new Set(input).size === input.length;
  if (!validKeys(value.column_order) || !validKeys(value.hidden_field_keys))
    return null;
  const order = [...value.column_order];
  const hidden = [...value.hidden_field_keys];
  if (
    hidden.some((key, index) => {
      const previous = hidden[index - 1];
      return previous !== undefined && previous > key;
    })
  )
    return null;
  const boundary = value.frozen_through_field_key;
  if (
    boundary !== null &&
    (typeof boundary !== "string" || !order.includes(boundary))
  )
    return null;
  for (const field of contract.fields) {
    if (order.includes(field.fieldKey)) continue;
    if (!field.defaultHidden || field.writeKind !== "read_only") return null;
    order.push(field.fieldKey);
    if (!hidden.includes(field.fieldKey)) hidden.push(field.fieldKey);
  }
  hidden.sort();
  if (!Array.isArray(value.column_widths)) return null;
  const widths: WorkbookLayoutColumnWidth[] = [];
  let previous = "";
  for (const entry of value.column_widths) {
    if (
      !isObjectRecord(entry) ||
      Object.keys(entry).length !== 2 ||
      typeof entry.field_key !== "string" ||
      !allowed.has(entry.field_key) ||
      entry.field_key <= previous ||
      typeof entry.width_px !== "number" ||
      !isWorkbookColumnWidth(entry.width_px)
    )
      return null;
    widths.push({ fieldKey: entry.field_key, widthPx: entry.width_px });
    previous = entry.field_key;
  }
  return {
    columnOrder: order,
    columnWidths: widths,
    hiddenFieldKeys: hidden,
    frozenThroughFieldKey: boundary,
  };
}

export function filterChipLabel(
  contract: ViewContract,
  filter: WorkbookFilter,
): string {
  const field = contract.fieldMap[filter.fieldKey];
  const label = field?.label ?? filter.fieldKey;
  return `${label}: ${stringifyFilterValue(filter)}`;
}

function savedViewSortFromQueryJson(
  contract: ViewContract,
  value: unknown,
): readonly WorkbookSortEntry[] {
  if (!Array.isArray(value)) {
    return [];
  }
  const seen = new Set<string>();
  const sort: WorkbookSortEntry[] = [];
  for (const entry of value) {
    if (!isObjectRecord(entry)) {
      continue;
    }
    if (
      typeof entry.field_key !== "string" ||
      !contract.sortableFieldMap[entry.field_key] ||
      seen.has(entry.field_key) ||
      (entry.direction !== "asc" && entry.direction !== "desc")
    ) {
      continue;
    }
    seen.add(entry.field_key);
    sort.push({
      direction: entry.direction,
      fieldKey: entry.field_key,
    });
    if (sort.length === 8) {
      break;
    }
  }
  return sort;
}

function savedViewFiltersFromQueryJson(
  contract: ViewContract,
  value: unknown,
): readonly WorkbookFilter[] {
  if (!Array.isArray(value)) {
    return [];
  }
  const filters = new Map<string, WorkbookFilter>();
  for (const entry of value) {
    if (!isObjectRecord(entry) || !isObjectRecord(entry.arg)) {
      continue;
    }
    if (
      typeof entry.field_key !== "string" ||
      typeof entry.op !== "string" ||
      !isWorkbookFilterOperator(entry.op) ||
      !contract.filterableFieldMap[entry.field_key]
    ) {
      continue;
    }
    const field = contract.fieldMap[entry.field_key];
    if (!field?.filterOps.includes(entry.op)) {
      continue;
    }
    const candidate: WorkbookFilter = {
      arg: { ...entry.arg },
      fieldKey: entry.field_key,
      op: entry.op,
    };
    if (normalizeFilterArg(candidate) === null) {
      continue;
    }
    filters.set(entry.field_key, candidate);
  }
  return [...filters.values()].sort((left, right) =>
    left.fieldKey.localeCompare(right.fieldKey),
  );
}

function isObjectRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value);
}

function normalizeUserSortForPersistence(
  contract: ViewContract,
  state: WorkbookQueryState,
): readonly WorkbookSortEntry[] {
  const seen = new Set<string>();
  const sort: WorkbookSortEntry[] = [];
  for (const entry of state.sort) {
    if (
      !contract.sortableFieldMap[entry.fieldKey] ||
      seen.has(entry.fieldKey)
    ) {
      continue;
    }
    seen.add(entry.fieldKey);
    sort.push(entry);
    if (sort.length === 8) {
      break;
    }
  }
  return sort;
}

function normalizeFiltersForWire(
  contract: ViewContract,
  state: WorkbookQueryState,
): readonly WorkbookSavedViewFilterJson[] {
  const filters = new Map<string, WorkbookSavedViewFilterJson>();
  for (const filter of state.filters) {
    const field = contract.fieldMap[filter.fieldKey];
    if (
      !field ||
      !contract.filterableFieldMap[filter.fieldKey] ||
      !field.filterOps.includes(filter.op)
    ) {
      continue;
    }
    const normalized = normalizeFilterArg(filter);
    if (normalized === null) {
      continue;
    }
    filters.set(filter.fieldKey, {
      arg: normalized,
      field_key: filter.fieldKey,
      op: filter.op,
    });
  }
  return [...filters.values()].sort((left, right) =>
    left.field_key.localeCompare(right.field_key),
  );
}

function normalizeFilterArg(
  filter: WorkbookFilter,
): Record<string, unknown> | null {
  if (
    (filter.op === "contains_any" || filter.op === "contains_all") &&
    Array.isArray(filter.arg.values)
  ) {
    const values = canonicalStringValues(filter.arg.values);
    return values.length > 0 ? { values } : null;
  }
  return filter.arg;
}

// Core 01 uses Unicode White_Space. ECMAScript trim also removes U+FEFF,
// which is significant data in an accepted text or tag operand.
function normalizedOperand(value: string): string {
  return value
    .normalize("NFC")
    .replace(/^\p{White_Space}+|\p{White_Space}+$/gu, "");
}

function canonicalStringValues(values: readonly unknown[]): readonly string[] {
  return [
    ...new Set(
      values
        .filter((value): value is string => typeof value === "string")
        .map(normalizedOperand)
        .filter((value) => value !== ""),
    ),
  ].sort(compareScalars);
}

function canonicalColumnOrder(
  fieldKeys: readonly string[],
  requested: readonly string[] = [],
): readonly string[] {
  const allowed = new Set(fieldKeys);
  const seen = new Set<string>();
  const ordered: string[] = [];
  for (const fieldKey of requested) {
    if (!allowed.has(fieldKey) || seen.has(fieldKey)) {
      continue;
    }
    seen.add(fieldKey);
    ordered.push(fieldKey);
  }
  for (const fieldKey of fieldKeys) {
    if (seen.has(fieldKey)) {
      continue;
    }
    ordered.push(fieldKey);
  }
  return ordered;
}

function canonicalHiddenFieldKeys(
  allowed: ReadonlySet<string>,
  values: readonly string[],
): readonly string[] {
  return [...new Set(values.filter((fieldKey) => allowed.has(fieldKey)))].sort(
    (left, right) => left.localeCompare(right),
  );
}

function canonicalColumnWidths(
  allowed: ReadonlySet<string>,
  values: WorkbookLayoutState["columnWidths"],
): WorkbookSavedViewLayoutJson["column_widths"] {
  const widths = new Map<string, number>();
  const entries = Array.isArray(values)
    ? values.map((value) => [value.fieldKey, value.widthPx] as const)
    : Object.entries(values ?? {});
  for (const [fieldKey, widthPx] of entries) {
    if (!allowed.has(fieldKey) || !isWorkbookColumnWidth(widthPx)) {
      continue;
    }
    widths.set(fieldKey, widthPx);
  }
  return [...widths.entries()]
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([fieldKey, widthPx]) => ({
      field_key: fieldKey,
      width_px: widthPx,
    }));
}

// Number also consumes U+FEFF and turns empty input into zero. Only
// accept decimal operands after stripping the contract's whitespace.
function numericOperand(raw: string): number {
  const value = normalizedOperand(raw);
  return /^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$/u.test(
    value,
  )
    ? Number(value)
    : Number.NaN;
}

function isInvalidDraftMember(member: FilterDraftMember | undefined): boolean {
  return (
    typeof member?.value !== "string" ||
    normalizedOperand(member.value) === "" ||
    /\p{Cc}/u.test(member.value)
  );
}

export function buildFilterFromDraft(
  draft: FilterDraft,
): WorkbookFilter | null {
  if (draft.fieldKey === "") {
    return null;
  }
  if (
    (draft.op === "contains_any" ||
      draft.op === "contains_all" ||
      (draft.op === "eq" &&
        draft.valueType !== "boolean" &&
        draft.operandKind === "values")) &&
    (draft.values.length === 0 ||
      Array.from(draft.values).some(isInvalidDraftMember))
  )
    return null;
  switch (draft.op) {
    case "eq": {
      if (draft.valueType === "boolean") {
        const decision = booleanFilterOperandDecision(
          draft.operandKind,
          draft.booleanOperand,
        );
        return decision.kind === "valid"
          ? { arg: decision.arg, fieldKey: draft.fieldKey, op: "eq" }
          : null;
      }
      if (draft.operandKind === "null") {
        return { arg: { value: null }, fieldKey: draft.fieldKey, op: "eq" };
      }
      if (draft.operandKind === "values") {
        if (draft.valueType === "number") {
          const values = draft.values.map((member) =>
            numericOperand(member.value),
          );
          return values.every(Number.isFinite)
            ? { arg: { values }, fieldKey: draft.fieldKey, op: "eq" }
            : null;
        }
        const values = canonicalStringValues(
          draft.values.map((member) => member.value),
        );
        return values.length === 0
          ? null
          : { arg: { values }, fieldKey: draft.fieldKey, op: "eq" };
      }
      const value = normalizedOperand(draft.value);
      if (value === "" || /\p{Cc}/u.test(value)) return null;
      if (draft.valueType === "number") {
        const numberValue = numericOperand(draft.value);
        return Number.isFinite(numberValue)
          ? { arg: { value: numberValue }, fieldKey: draft.fieldKey, op: "eq" }
          : null;
      }
      return { arg: { value }, fieldKey: draft.fieldKey, op: "eq" };
    }
    case "range": {
      const lower = draft.lowerValue.trim();
      const upper = draft.upperValue.trim();
      if (lower === "" && upper === "") return null;
      return {
        arg: {
          ...(lower === "" ? {} : { [draft.lowerKind]: lower }),
          ...(upper === "" ? {} : { [draft.upperKind]: upper }),
        },
        fieldKey: draft.fieldKey,
        op: "range",
      };
    }
    case "contains_all":
    case "contains_any": {
      const values = canonicalStringValues(
        draft.values.map((member) => member.value),
      );
      return values.length === 0
        ? null
        : { arg: { values }, fieldKey: draft.fieldKey, op: draft.op };
    }
    case "prefix": {
      const value = normalizedOperand(draft.value);
      return value === "" || /\p{Cc}/u.test(value)
        ? null
        : { arg: { value }, fieldKey: draft.fieldKey, op: "prefix" };
    }
    case "full_text": {
      const query = draft.query.trim();
      return query === ""
        ? null
        : { arg: { query }, fieldKey: draft.fieldKey, op: "full_text" };
    }
  }
}

function stringifyFilterValue(filter: WorkbookFilter): string {
  if (Array.isArray(filter.arg.values)) {
    return formatFilterSetMembers(filter.arg.values);
  }
  if (typeof filter.arg.value === "boolean") {
    return filter.arg.value ? "true" : "false";
  }
  if (typeof filter.arg.value === "string") {
    return filter.arg.value;
  }
  const rangeValues = ["gte", "gt", "lte", "lt"]
    .map((key) =>
      typeof filter.arg[key] === "string"
        ? `${key} ${String(filter.arg[key])}`
        : null,
    )
    .filter((value): value is string => value !== null);
  return rangeValues.join(" ");
}
