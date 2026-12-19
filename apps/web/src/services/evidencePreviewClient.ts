import type { IssueEvidencePreviewHandleRequest } from "@cartulary/protocol-ts/http";
import {
  apiPath,
  decodeHTTPOperationError,
  fetchHTTPOperation,
} from "./browserApi";
import {
  type BeginProtectedRequest,
  protectedRequest,
} from "./protectedRequest";
import {
  type EvidenceAccessReasonCode,
  validatedPublicErrorReason,
} from "./publicErrorIdentity";
import { resolvePublicEvidenceHandleHref } from "./workbookEvidence";

/** A missing capability can conceal lost access even for a known record. */
export type EvidencePreviewRefusal =
  | "not_found"
  | "handle_not_found_or_revoked"
  | EvidenceAccessReasonCode;

export interface EvidencePreviewHandle {
  readonly recordId: string;
  /** A preview handle is not scoped to an incident; the caller compares this. */
  readonly incidentId: string;
  readonly previewKind: string | null;
  /** SHA-256 of the file the handle shows, when Evidence knows it. */
  readonly sha256: string | null;
  readonly href: string;
}

export type EvidencePreviewIssue =
  | { readonly kind: "issued"; readonly handle: EvidencePreviewHandle }
  | { readonly kind: "refused"; readonly reason: EvidencePreviewRefusal }
  | { readonly kind: "temporary" }
  | { readonly kind: "failed" };

export type EvidencePreviewRead =
  | { readonly kind: "read"; readonly bytes: Uint8Array }
  | { readonly kind: "refused"; readonly reason: EvidencePreviewRefusal }
  | { readonly kind: "temporary" }
  | { readonly kind: "failed" };

/**
 * Evidence's ordinary preview read for one record (Core 01 REQ-01-461):
 * issue a preview handle, then redeem it into the file's bytes.
 */
export interface EvidencePreviewClient {
  issue(recordId: string, signal: AbortSignal): Promise<EvidencePreviewIssue>;
  read(
    handle: EvidencePreviewHandle,
    signal: AbortSignal,
  ): Promise<EvidencePreviewRead>;
}

const failed = { kind: "failed" } as const;

function accessReason(code: string, details: unknown) {
  if (code === "service_unavailable") return { kind: "temporary" } as const;
  const reason = validatedPublicErrorReason(
    code,
    (details as { reason_code?: unknown } | undefined)?.reason_code,
  );
  return code === "evidence_access_unavailable" && reason !== undefined
    ? ({ kind: "refused", reason: reason as EvidenceAccessReasonCode } as const)
    : failed;
}

export function createEvidencePreviewClient(
  apiBase?: string,
  // Capture the shell revision at dispatch. A suspended shell permits no read.
  begin?: BeginProtectedRequest,
): EvidencePreviewClient {
  return {
    async issue(recordId, signal) {
      const response = await protectedRequest(
        signal,
        begin,
        "read",
        async (observer) => {
          const result = await fetchHTTPOperation({
            onResponse: observer.onResponse,
            apiBase,
            operationID: "issueEvidencePreviewHandle",
            pathParameters: { record_id: recordId },
            init: {
              method: "POST",
              body: JSON.stringify(
                {} satisfies IssueEvidencePreviewHandleRequest,
              ),
              signal,
              cache: "no-store",
            },
          });
          if (!result.ok) observer.onError(result.payload.error.code);
          return result;
        },
      ).catch(() => null);
      if (response === null) return failed;
      if (!response.ok) {
        const error = response.payload.error;
        return error.code === "evidence_record_not_found"
          ? { kind: "refused", reason: "not_found" }
          : accessReason(error.code, error.details);
      }
      const data = response.payload.data;
      const href = resolvePublicEvidenceHandleHref(data.href);
      if (
        href === null ||
        data.record_id !== recordId ||
        data.handle_kind !== "preview"
      )
        return failed;
      return {
        kind: "issued",
        handle: {
          recordId,
          incidentId: data.incident_id,
          previewKind: data.preview_kind ?? null,
          sha256: data.sha256 ?? null,
          href,
        },
      };
    },
    async read(handle, signal) {
      return protectedRequest<EvidencePreviewRead>(
        signal,
        begin,
        "read",
        async (observer) => {
          const response = await fetch(apiPath(apiBase, handle.href), {
            credentials: "include",
            cache: "no-store",
            signal,
          });
          observer.onResponse(response);
          if (response.status === 200)
            return {
              kind: "read",
              bytes: new Uint8Array(await response.arrayBuffer()),
            };
          // Evidence decides again when the handle is redeemed.
          const decoded = decodeHTTPOperationError(
            "redeemEvidenceHandle",
            response.status,
            await response.json().catch(() => null),
          );
          if (!decoded.ok) return failed;
          const { code, details } = decoded.error;
          observer.onError(code);
          if (response.status === 404 && code === "handle_not_found_or_revoked")
            return { kind: "refused", reason: code };
          return accessReason(code, details);
        },
      ).catch(() => failed);
    },
  };
}
