import { createContext } from "react";
import type { SheetRef } from "../../../shared/sheetRef";
import type { WorkbookAnchoredEvidenceOwner } from "./WorkbookAnchoredEvidenceOwner";

export const AnchoredEvidenceContext = createContext<{
  readonly owner: WorkbookAnchoredEvidenceOwner;
  readonly sheetRef: SheetRef;
} | null>(null);
