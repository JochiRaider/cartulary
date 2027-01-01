import { describe, expect, it } from "vitest";
import {
  isNetworkFlowAuthorizationLoss,
  isNetworkFlowLifecycleLoss,
  isNetworkFlowProtectedStateLoss,
  networkFlowRequestError,
} from "./networkFlowErrors";

describe("Network Flow structured errors", () => {
  it("preserves status, code, reason, field, retry action, and a safe message", () => {
    expect(
      networkFlowRequestError(502, {
        error: {
          code: "network_flow_graph_projection_failed",
          details: {
            retry_action: "do_not_retry",
            reason_code: "adapter_contract_rejected",
          },
          retryable: true,
        },
      }).retryAction,
    ).toBe("do_not_retry");
    expect(
      networkFlowRequestError(400, {
        error: {
          code: "network_flow_cursor_invalid",
          details: {
            retry_action: "future_unknown_action",
            reason_code: "expired",
          },
        },
      }).retryAction,
    ).toBe("do_not_retry");
    expect(
      networkFlowRequestError(400, {
        error: {
          code: "network_flow_invalid_utf8",
          message: "private filename",
          details: { retry_action: "retry_with_backoff", field: "private" },
          retryable: true,
        },
      }),
    ).toMatchObject({
      status: 400,
      code: "network_flow_response_invalid",
      retryAction: "do_not_retry",
      retryable: false,
      field: null,
      message:
        "The server's answer could not be read, so nothing in it was used.",
    });
    const error = networkFlowRequestError(400, {
      error: {
        code: "network_flow_cursor_invalid",
        message: "The cursor is invalid.",
        details: { reason_code: "expired", field: "cursor_token" },
      },
    });

    const filterError = networkFlowRequestError(400, {
      error: {
        code: "network_flow_invalid_filter",
        message: "Correct the filter.",
        details: {
          reason_code: "duplicate_filter",
          field_key: "network_flow.ip_protocol",
          op: "in",
          filter_index: 2,
          retry_action: "correct_request",
        },
      },
    });
    expect(filterError).toMatchObject({
      field: "network_flow.ip_protocol",
      operator: "in",
      filterIndex: 2,
      reasonCode: "duplicate_filter",
      retryAction: "correct_request",
    });
    expect(error).toMatchObject({
      status: 400,
      code: "network_flow_cursor_invalid",
      reasonCode: "expired",
      field: "cursor_token",
      retryAction: "restart_query",
      retryable: false,
      brief: "This page of the list has expired.",
      message:
        "This page of the list has expired. Start it again from page one.",
    });
    const refusal = (limit: unknown) =>
      networkFlowRequestError(413, {
        error: {
          code: "network_flow_graph_limit_exceeded",
          message: "graph exceeds one of its limits",
          details: { reason_code: "vertex_limit_exceeded", limit },
        },
      });
    expect(refusal(5_000).brief).toBe(
      "The graph is over its limit of 5,000 vertices.",
    );
    // A limit that is no count is left out of the words.
    for (const limit of [undefined, "5000", -1, 0.5])
      expect(refusal(limit).brief).toBe(
        "The graph has more vertices than a graph can have.",
      );
  });

  it("uses exact structured authorization signals instead of message substrings", () => {
    const unrelated = networkFlowRequestError(500, {
      error: {
        code: "network_flow_graph_projection_failed",
        message: "authorization_denied appeared in an upstream note",
      },
    });
    const denied = networkFlowRequestError(403, {
      error: { code: "authorization_denied", message: "Access denied." },
    });

    expect(isNetworkFlowAuthorizationLoss(unrelated)).toBe(false);
    expect(isNetworkFlowAuthorizationLoss(denied)).toBe(true);
  });

  it("falls back to status-safe text when the server message is unsafe", () => {
    const error = networkFlowRequestError(502, {
      error: {
        code: "network_flow_graph_projection_failed",
        message: "stack trace at /home/service/query.go",
      },
    });
    expect(error.message).toBe("The graph could not be built.");
  });

  it("classifies lifecycle and hidden-resource failures for fail-closed clearing", () => {
    const softDeleted = networkFlowRequestError(409, {
      error: {
        code: "network_flow_table_not_active",
        message: "The table is not active.",
        details: { reason_code: "soft_deleted" },
      },
    });
    const hidden = networkFlowRequestError(404, {
      error: {
        code: "network_flow_table_not_found",
        message: "The table was not found.",
      },
    });
    const transport = networkFlowRequestError(503, {
      error: { code: "network_flow_unavailable", message: "Unavailable." },
    });

    expect(isNetworkFlowLifecycleLoss(softDeleted)).toBe(true);
    expect(isNetworkFlowProtectedStateLoss(hidden)).toBe(true);
    expect(isNetworkFlowProtectedStateLoss(transport)).toBe(false);
  });
});
