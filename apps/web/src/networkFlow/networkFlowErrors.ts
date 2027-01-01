import { extractError, publicErrorView } from "../services/browserApi";
import {
  NetworkFlowContractDecodeError,
  networkFlowRouteError,
} from "../services/networkFlowContractAdapter";
import {
  type NetworkFlowClientCode,
  networkFlowFailureText,
  networkFlowFailureWords,
} from "./networkFlowFailureWords";

export type NetworkFlowRetryAction =
  | "correct_request"
  | "refresh_resource"
  | "restart_query"
  | "reduce_scope_or_limits"
  | "retry_with_backoff"
  | "do_not_retry";

/**
 * A failed Network Flow request. Its text is the page's own, from the typed
 * code and reason (Design §13.1): `message` says it in full, and `brief`
 * names it where another place says it in full.
 */
export class NetworkFlowRequestError extends Error {
  readonly brief: string;
  readonly code: string;
  readonly field: string | null;
  readonly filterIndex: number | null;
  readonly operator: string | null;
  readonly reasonCode: string | null;
  readonly retryAction: NetworkFlowRetryAction;
  readonly retryable: boolean;
  readonly status: number;

  constructor(options: {
    readonly code: string;
    readonly field?: string | null;
    readonly filterIndex?: number | null;
    /** The value of the limit that a refusal names. */
    readonly limit?: number | null;
    readonly operator?: string | null;
    readonly reasonCode?: string | null;
    readonly retryAction: NetworkFlowRetryAction;
    readonly retryable: boolean;
    /** What the browser says of a failure it found itself. */
    readonly statement?: string | undefined;
    readonly status: number;
  }) {
    const words =
      options.statement === undefined
        ? networkFlowFailureWords({
            code: options.code,
            limit: options.limit,
            reason: options.reasonCode,
            status: options.status,
          })
        : { brief: options.statement };
    super(networkFlowFailureText(words));
    this.brief = words.brief;
    this.name = "NetworkFlowRequestError";
    this.code = options.code;
    this.field = options.field ?? null;
    this.filterIndex = options.filterIndex ?? null;
    this.operator = options.operator ?? null;
    this.reasonCode = options.reasonCode ?? null;
    this.retryAction = options.retryAction;
    this.retryable = options.retryable;
    this.status = options.status;
  }
}

export type NetworkFlowWorkspaceError = NetworkFlowRequestError | string;

export function networkFlowRequestError(
  status: number,
  payload: unknown,
): NetworkFlowRequestError {
  const apiError = extractError(payload);
  const code =
    publicErrorView(apiError, status)?.code ?? "unknown_public_error";
  const contract = networkFlowRouteError(code, status);
  if (code.startsWith("network_flow_") && contract === undefined) {
    return networkFlowClientError("network_flow_response_invalid", status);
  }
  const suppliedAction = apiError?.details?.retry_action;
  const retryAction =
    suppliedAction === undefined
      ? (contract?.retry_action ?? defaultRetryAction(status, code))
      : isRetryAction(suppliedAction)
        ? suppliedAction
        : "do_not_retry";
  return new NetworkFlowRequestError({
    code,
    field:
      safeDetail(apiError?.details?.field_key) ??
      safeDetail(apiError?.details?.field),
    filterIndex:
      typeof apiError?.details?.filter_index === "number" &&
      Number.isSafeInteger(apiError.details.filter_index) &&
      apiError.details.filter_index >= 0
        ? apiError.details.filter_index
        : null,
    limit: positiveDetail(apiError?.details?.limit),
    operator: safeDetail(apiError?.details?.op),
    reasonCode: safeDetail(apiError?.details?.reason_code),
    retryAction,
    retryable:
      typeof apiError?.retryable === "boolean"
        ? apiError.retryable
        : retryAction === "retry_with_backoff",
    status,
  });
}

/** A failure the browser found itself; `statement` says what it was doing. */
export function networkFlowClientError(
  code: NetworkFlowClientCode,
  status = 0,
  statement?: string,
): NetworkFlowRequestError {
  const retryable = code !== "network_flow_response_invalid";
  return new NetworkFlowRequestError({
    code,
    retryAction: retryable ? "retry_with_backoff" : "do_not_retry",
    retryable,
    statement,
    status,
  });
}

export function networkFlowErrorFromUnknown(
  caught: unknown,
  statement: string,
): NetworkFlowRequestError {
  if (caught instanceof NetworkFlowRequestError) {
    return caught;
  }
  if (
    caught instanceof NetworkFlowContractDecodeError ||
    caught instanceof SyntaxError
  ) {
    return networkFlowClientError("network_flow_response_invalid");
  }
  return networkFlowClientError("network_flow_transport_failed", 0, statement);
}

export function isNetworkFlowAuthorizationLoss(
  error: NetworkFlowRequestError,
): boolean {
  return (
    error.status === 401 ||
    error.code === "session_required" ||
    error.code === "incident_not_found" ||
    error.code === "authorization_denied" ||
    (error.code === "network_flow_cursor_invalid" &&
      (error.reasonCode === "authorization_lost" ||
        error.reasonCode === "actor_mismatch"))
  );
}

function isRetryAction(value: unknown): value is NetworkFlowRetryAction {
  return (
    typeof value === "string" &&
    [
      "correct_request",
      "refresh_resource",
      "restart_query",
      "reduce_scope_or_limits",
      "retry_with_backoff",
      "do_not_retry",
    ].includes(value)
  );
}

export function isNetworkFlowLifecycleLoss(
  error: NetworkFlowRequestError,
): boolean {
  return (
    error.code === "incident_closed" ||
    error.code === "network_flow_table_not_active" ||
    error.code === "network_flow_table_not_found"
  );
}

export function isNetworkFlowProtectedStateLoss(
  error: NetworkFlowRequestError,
): boolean {
  return (
    isNetworkFlowAuthorizationLoss(error) || isNetworkFlowLifecycleLoss(error)
  );
}

function safeDetail(value: unknown): string | null {
  return typeof value === "string" && value.length <= 128 ? value : null;
}

function positiveDetail(value: unknown): number | null {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0
    ? value
    : null;
}

function defaultRetryAction(
  status: number,
  code: string,
): NetworkFlowRetryAction {
  if (status === 401 || status === 403 || code === "session_required") {
    return "do_not_retry";
  }
  if (status === 404 || status === 409) {
    return "refresh_resource";
  }
  if (status >= 500 || status === 0) {
    return "retry_with_backoff";
  }
  return "correct_request";
}
