import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import type { ViewContract } from "@cartulary/view-contracts";
import type { WorkbookChromeMode } from "../layout/workbookResponsiveLayout";
import type { WorkbookFilter, WorkbookQueryState } from "./workbookQuery";
import { formatFilterSetMembers } from "./workbookQuery";

export type WorkbookViewBarPanelId =
  | "columns"
  | "filters"
  | "group"
  | "saved_view"
  | "sort";

export type WorkbookQueryEntryIdentity =
  | { readonly fieldKey: string; readonly kind: "filter" }
  | { readonly fieldKey: string; readonly kind: "group" }
  | { readonly fieldKey: string; readonly kind: "sort" };

export type WorkbookQueryEntryDescriptor = {
  readonly accessibleName: string;
  readonly detail: string;
  readonly editorPanel: Extract<
    WorkbookViewBarPanelId,
    "filters" | "group" | "sort"
  >;
  readonly identity: WorkbookQueryEntryIdentity;
  readonly key: string;
  /** What the entry's result covers, where its name alone could mislead. */
  readonly scopeNote?: string;
  readonly token: string;
};

/** A label the session holds for one pivot subject; null when it holds none. */
export type WorkbookRelatedSubjectLabel = (recordId: string) => string | null;

const relatedRecordSuffix = ".related_record";

/**
 * A related-record filter reads as the records related to its subject, never
 * as a complete inventory of one relationship (Core 03 REQ-03-319). Without a
 * known label it names no record: an identifier is not a label.
 */
function describeRelatedRecordFilter(
  filter: WorkbookFilter,
  subjectLabel: WorkbookRelatedSubjectLabel | undefined,
): string | null {
  if (
    !filter.fieldKey.endsWith(relatedRecordSuffix) ||
    filter.op !== "eq" ||
    typeof filter.arg.value !== "string"
  )
    return null;
  return `Related to ${subjectLabel?.(filter.arg.value) ?? "one record"}`;
}

/** The scope a related-record filter states beside its name. */
const relatedRecordScopeNote =
  "Shows related records, not a complete inventory of one relationship.";

/** Names where a pivot arrived and the filter it applied, for one announcement. */
export function describeWorkbookPivotArrival(
  surfaceTitle: string,
  queryState: WorkbookQueryState,
  subjectLabel?: WorkbookRelatedSubjectLabel,
): string {
  const related = queryState.filters.flatMap((filter) => {
    const description = describeRelatedRecordFilter(filter, subjectLabel);
    return description === null ? [] : [description];
  });
  return related.length === 0
    ? `${surfaceTitle} opened.`
    : `${surfaceTitle} opened. Filter: ${related.join("; ")}.`;
}

export function projectWorkbookQueryEntries(
  contract: ViewContract,
  queryState: WorkbookQueryState,
  subjectLabel?: WorkbookRelatedSubjectLabel,
): readonly (
  | WorkbookQueryEntryDescriptor
  | (WorkbookQueryEntryDescriptor & {
      readonly direction: "asc" | "desc";
      readonly priority: number;
    })
)[] {
  const entries: (
    | WorkbookQueryEntryDescriptor
    | (WorkbookQueryEntryDescriptor & {
        readonly direction: "asc" | "desc";
        readonly priority: number;
      })
  )[] = [];
  if (queryState.groupBy !== null) {
    const label = fieldLabel(contract, queryState.groupBy);
    entries.push({
      accessibleName: `Group by ${label}`,
      detail: label,
      editorPanel: "group",
      identity: { fieldKey: queryState.groupBy, kind: "group" },
      key: `group:${queryState.groupBy}`,
      token: "G",
    });
  }
  queryState.sort.forEach((sort, index) => {
    const priority = index + 1;
    const label = fieldLabel(contract, sort.fieldKey);
    const directionLabel =
      sort.direction === "asc" ? "ascending" : "descending";
    entries.push({
      accessibleName: `Sort ${priority}, ${label}, ${directionLabel}`,
      detail: `${label} ${sort.direction === "asc" ? "↑" : "↓"}`,
      direction: sort.direction,
      editorPanel: "sort",
      identity: { fieldKey: sort.fieldKey, kind: "sort" },
      key: `sort:${sort.fieldKey}`,
      priority,
      token: `S${priority}`,
    });
  });
  queryState.filters.forEach((filter, index) => {
    const position = index + 1;
    const label = fieldLabel(contract, filter.fieldKey);
    const description = describeFilter(filter);
    const related = describeRelatedRecordFilter(filter, subjectLabel);
    entries.push({
      accessibleName:
        related === null
          ? `Filter ${position}, ${label}, ${description}`
          : `Filter ${position}, ${related}`,
      detail: related ?? `${label} ${description}`,
      editorPanel: "filters",
      identity: { fieldKey: filter.fieldKey, kind: "filter" },
      key: `filter:${filter.fieldKey}`,
      ...(related === null ? {} : { scopeNote: relatedRecordScopeNote }),
      token: `F${position}`,
    });
  });
  return entries;
}

const queryChipCapacities =
  cartularyDesignPresentation.workbookChrome.queryChipCapacities;

/** How many entries the query strip shows in a band (Design §7.5). */
export function queryEntryCapacity(chromeMode: WorkbookChromeMode): number {
  return queryChipCapacities[chromeMode];
}

/** The most entries the strip shows in any band. */
export const queryStripSlotCount = Math.max(
  ...Object.values(queryChipCapacities),
);

function describeFilter(filter: WorkbookFilter): string {
  const value = describeFilterArgument(filter);
  const operator =
    {
      contains_all: "contains all",
      contains_any: "contains any",
      eq: "equals",
      full_text: "contains tokens",
      prefix: "starts with",
      range: "is in range",
    }[filter.op] ?? filter.op;
  return value === "" ? operator : `${operator} ${value}`;
}

function describeFilterArgument(filter: WorkbookFilter): string {
  if (Array.isArray(filter.arg.values))
    return formatFilterSetMembers(filter.arg.values);
  if (filter.arg.value === null) return "empty";
  if (
    typeof filter.arg.value === "string" ||
    typeof filter.arg.value === "number" ||
    typeof filter.arg.value === "boolean"
  ) {
    return String(filter.arg.value);
  }
  if (typeof filter.arg.query === "string") return filter.arg.query;
  return (["gt", "gte", "lt", "lte"] as const)
    .flatMap((bound) =>
      typeof filter.arg[bound] === "string" ||
      typeof filter.arg[bound] === "number"
        ? [`${bound} ${String(filter.arg[bound])}`]
        : [],
    )
    .join(" ");
}

function fieldLabel(contract: ViewContract, fieldKey: string): string {
  return contract.fieldMap[fieldKey]?.label ?? fieldKey;
}
