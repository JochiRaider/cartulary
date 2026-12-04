import type {
  WorkbookProtocolCreateViewRowReceipt,
  WorkbookProtocolCreateViewRowRequest,
} from "../../adapters/workbookProtocolTypes";
import type { RecordChangedMessage } from "../../collaboration/workbookCollaborationMessages";
import type { WorkbookMutationAuthority } from "../../mutations/workbookMutationAuthority";
import type { WorkbookOperationFailure } from "../../mutations/workbookOperationOutcome";
import type { AnchoredEvidenceDraft } from "./anchoredEvidenceModel";

export type AnchoredEvidenceReview = Readonly<{
  authority: WorkbookMutationAuthority;
  draft: AnchoredEvidenceDraft;
}>;
export type AnchoredEvidenceAttempt = Readonly<{
  operationID: "createViewRow";
  apiBase: string | undefined;
  path: string;
  pathParameters: Readonly<Record<string, string>>;
  request: WorkbookProtocolCreateViewRowRequest;
  body: string;
  clientTxnId: string;
  review: AnchoredEvidenceReview;
}>;
export type AnchoredEvidenceReceipt =
  Readonly<WorkbookProtocolCreateViewRowReceipt>;
export type AnchoredEvidenceOutcome =
  | { readonly kind: "accepted"; readonly receipt: AnchoredEvidenceReceipt }
  | { readonly kind: "rejected"; readonly failure: WorkbookOperationFailure }
  | { readonly kind: "uncertain" };
export interface AnchoredEvidenceTransport {
  capture(
    review: AnchoredEvidenceReview,
    clientTxnId: string,
  ): AnchoredEvidenceAttempt;
  send(
    attempt: AnchoredEvidenceAttempt,
    signal: AbortSignal,
  ): Promise<AnchoredEvidenceOutcome>;
}
export type AnchoredEvidenceEntry = Readonly<{
  attempt: AnchoredEvidenceAttempt;
  phase: "submitting" | "uncertain" | "rejected" | "accepted";
  uncertain: boolean;
  transportPending: boolean;
  receipt: AnchoredEvidenceReceipt | null;
  failure: WorkbookOperationFailure | null;
  refresh: "none" | "required" | "refreshing" | "complete";
  observations: readonly RecordChangedMessage[];
  message: string | null;
}>;
