import { buildHTTPOperationPath } from "@cartulary/protocol-ts/http";
import {
  anchoredEvidenceReceiptMatches,
  anchoredEvidenceRequest,
} from "../features/evidence/anchoredEvidenceModel";
import type { AnchoredEvidenceTransport } from "../features/evidence/anchoredEvidenceOperation";
import type { WorkbookReadScopeSource } from "../query/WorkbookQueryRow";
import { freezeWorkbookValue } from "../utils/freezeWorkbookValue";
import { sendWorkbookRecordMutation } from "./sendWorkbookRecordMutation";

/** The ordinary route atomically creates the Evidence and attaches its anchor. */
export function createAnchoredEvidenceTransport(
  apiBase: string | undefined,
  readScope?: WorkbookReadScopeSource,
): AnchoredEvidenceTransport {
  return {
    capture(review, clientTxnId) {
      const request = anchoredEvidenceRequest(review.draft, clientTxnId);
      if (!request)
        throw new Error("Review the Evidence metadata before creating.");
      const operationID = "createViewRow";
      const pathParameters = {
        incident_id: review.authority.incidentId,
        view_schema_id: review.draft.target.viewSchemaId,
      };
      return freezeWorkbookValue({
        operationID,
        apiBase,
        pathParameters,
        path: buildHTTPOperationPath(operationID, pathParameters),
        request,
        body: JSON.stringify(request),
        clientTxnId,
        review: structuredClone(review),
      });
    },
    async send(attempt, signal) {
      if (attempt.body !== JSON.stringify(attempt.request))
        return { kind: "uncertain" };
      const result = await sendWorkbookRecordMutation(
        { ...attempt, viewSchemaId: attempt.review.draft.target.viewSchemaId },
        signal,
        readScope?.() ?? null,
      );
      if (
        result.kind === "accepted" &&
        !anchoredEvidenceReceiptMatches(
          attempt.review.draft.anchor,
          result.receipt.data,
        )
      )
        return { kind: "uncertain" };
      return result;
    },
  };
}
