import type { WorkbookOperationOutcome } from "../mutations/workbookOperationOutcome";
export type WorkbookEntityCandidate = Readonly<{
  recordId: string;
  rowVersion: number;
  displayText: string;
  entityType: "host" | "identity";
}>;
export type WorkbookEntityCandidateRequest = Readonly<{
  entityType: WorkbookEntityCandidate["entityType"];
  search: string;
  cursor: string | null;
}>;
export interface WorkbookEntityCandidatePort {
  readonly policy: Readonly<{
    pageSize: number;
    previousCursorLimit: number;
    settledInputMs: number;
  }>;
  page(
    request: WorkbookEntityCandidateRequest,
    signal: AbortSignal,
  ): Promise<
    | WorkbookOperationOutcome<
        Readonly<{
          candidates: readonly WorkbookEntityCandidate[];
          nextCursor: string | null;
          hasMore: boolean;
        }>
      >
    | { readonly kind: "aborted" }
  >;
}
