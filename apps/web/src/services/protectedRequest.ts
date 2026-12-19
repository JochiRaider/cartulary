import type { HTTPOperationID } from "@cartulary/protocol-ts/http";
import type { AuthorizationDenialReport } from "../shared/workbookShellContracts";
import {
  fetchHTTPOperation,
  type HTTPOperationFetchOptions,
} from "./browserApi";

export type BeginProtectedRequest = () => AuthorizationDenialReport | null;

export interface DenialObserver {
  readonly denied: boolean;
  onResponse(response: Response): void;
  onError(code: string): void;
}

export function authorityDenied(status: number | undefined, code?: string) {
  return (
    status === 401 ||
    status === 403 ||
    code === "incident_not_found" ||
    code === "credential_bootstrap_rejected"
  );
}

// Capture the committed revision at each dispatch. HTTP denials are
// observable before body decoding. Only decoded errors can establish
// concealed incident or bootstrap denial. Evidence refusals stay local.
export async function protectedRequest<T>(
  signal: AbortSignal,
  begin: BeginProtectedRequest | undefined,
  kind: "read" | "write",
  send: (observer: DenialObserver) => Promise<T>,
): Promise<T> {
  for (let attempt = 0; ; attempt++) {
    const report = begin?.();
    if (signal.aborted || report === null)
      throw new DOMException("Suspended", "AbortError");
    let outcome: ReturnType<AuthorizationDenialReport> | undefined;
    function deny() {
      if (!signal.aborted && !outcome) outcome = report?.() ?? "reported";
    }
    const observer: DenialObserver = {
      get denied() {
        return outcome !== undefined;
      },
      onResponse({ status }) {
        if (authorityDenied(status)) deny();
      },
      onError(code) {
        if (authorityDenied(undefined, code)) deny();
      },
    };
    try {
      const result = await send(observer);
      if (outcome !== "obsolete") return result;
    } catch (error) {
      if (outcome !== "obsolete") throw error;
    }
    // Mutation retry belongs to its transaction owner.
    if (attempt || kind === "write")
      throw new DOMException("Obsolete authorization", "AbortError");
  }
}

export function protectedJSON(begin?: BeginProtectedRequest) {
  // Bind the report before starting transport, even when decoding fails.
  // Only reads are safe to reissue here. Mutation retries belong to the
  // attempt owner, who retains the original transaction ID and payload.
  return async function dispatch<ID extends HTTPOperationID>(
    options: HTTPOperationFetchOptions<ID> & {
      init: RequestInit & { signal: AbortSignal };
    },
  ) {
    const { signal, method } = options.init;
    return protectedRequest(
      signal,
      begin,
      method ? "write" : "read",
      async (observer) => {
        const result = await fetchHTTPOperation({
          ...options,
          onResponse: observer.onResponse,
        });
        if (!result.ok) observer.onError(result.payload.error.code);
        return result;
      },
    );
  };
}
