import type { GridGroupingScalar } from "@cartulary/grid-adapter";
import { loadTextFold, type ViewContract } from "@cartulary/view-contracts";
import { use, useCallback } from "react";
import { compareWorkbookGroupValues } from "../models/workbookQuery";

// Suspend at the workbook surface boundary. Never publish an intermediate
// ordering while the fold table is being fetched.
export function useGroupComparison(contract: ViewContract, key: string | null) {
  const field = key === null ? undefined : contract.fieldMap[key];
  const fold = field?.readKind === "text" ? use(loadTextFold()) : undefined;
  return useCallback(
    (left: GridGroupingScalar, right: GridGroupingScalar) =>
      compareWorkbookGroupValues(left, right, field, fold),
    [field, fold],
  );
}
