import { describe, expect, it } from "vitest";
import { networkFlowErrorMetadata } from "../services/networkFlowContractAdapter";
import { networkFlowRequestError } from "./networkFlowErrors";
import {
  networkFlowBuildFailureText,
  networkFlowFailureText,
  networkFlowFailureWords,
} from "./networkFlowFailureWords";

const routeErrors = networkFlowErrorMetadata.errors.flatMap((entry) =>
  (entry.contexts as readonly string[]).includes("route") &&
  entry.http_status !== null
    ? [{ ...entry, http_status: entry.http_status }]
    : [],
);
/** Some reason registries serve several codes and name them in one key. */
function reasonsOf(code: string): readonly string[] {
  return networkFlowErrorMetadata.reason_registries.flatMap((registry) =>
    registry.error_code.split(",").includes(code) ||
    (registry.error_code.includes("indicator") && code.includes("indicator"))
      ? [...registry.reason_codes]
      : [],
  );
}
const answer = (
  entry: { readonly code: string; readonly http_status: number },
  details: Readonly<Record<string, unknown>>,
) =>
  networkFlowRequestError(entry.http_status, {
    error: {
      code: entry.code,
      message: "Words of the server.",
      details: { retry_action: "do_not_retry", ...details },
    },
  });

describe("Network Flow failure words", () => {
  it("has words of its own for every route code and reason, without a code, reason token, limit key or the server's text", () => {
    expect(routeErrors).toHaveLength(31);
    const briefs = new Set<string>();
    for (const entry of routeErrors) {
      const fallback = networkFlowFailureWords({
        code: "code_of_another_owner",
        status: entry.http_status,
      });
      const plain = answer(entry, {});
      expect(plain.brief, entry.code).not.toBe(fallback.brief);
      expect(briefs.has(plain.brief), entry.code).toBe(false);
      briefs.add(plain.brief);
      for (const reason of [null, ...reasonsOf(entry.code)])
        for (const limit of [undefined, 1, 5_000]) {
          const error = answer(entry, {
            limit_key: "network_flow.max_graph_vertices",
            limit,
            actual: 5_001,
            ...(reason === null ? {} : { reason_code: reason }),
          });
          const said = `${entry.code} ${reason} ${limit}: ${error.message}`;
          expect(error.message.startsWith(error.brief), said).toBe(true);
          expect(error.message, said).toMatch(/^[A-Z][^_]*\.$/u);
          expect(error.message, said).not.toContain(entry.code);
          expect(error.message, said).not.toMatch(/network_flow|max_graph/u);
          expect(error.message, said).not.toContain("Words of the server");
        }
    }
  });

  it("names a refused limit with its value and the way under it that the analyst has", () => {
    // Nothing lowers the number of tables and saved graphs that are retained.
    const noWay = new Set([
      "retained_table_limit_exceeded",
      "retained_graph_view_limit_exceeded",
    ]);
    const refusals = routeErrors.filter(
      (entry) => entry.retry_action === "reduce_scope_or_limits",
    );
    expect(refusals).toHaveLength(5);
    for (const entry of refusals) {
      const general = networkFlowFailureWords({
        code: entry.code,
        limit: 5_000,
        status: entry.http_status,
      });
      const reasons = reasonsOf(entry.code);
      expect(reasons.length, entry.code).toBeGreaterThan(0);
      for (const reason of reasons) {
        const of = (limit: number | null) =>
          networkFlowFailureWords({
            code: entry.code,
            limit,
            reason,
            status: entry.http_status,
          });
        // A registry can serve another code too, whose reasons are not these.
        if (of(5_000).brief === general.brief) continue;
        expect(of(5_000).brief, reason).toContain("5,000 ");
        expect(of(null).brief, reason).not.toMatch(/\d/u);
        expect(of(null).way === undefined, reason).toBe(noWay.has(reason));
      }
    }
    const vertices = answer(
      { code: "network_flow_graph_limit_exceeded", http_status: 413 },
      { reason_code: "vertex_limit_exceeded", limit: 5_000, actual: 5_001 },
    );
    expect(vertices.message).toBe(
      "The graph is over its limit of 5,000 vertices. Narrow it with a filter, a shorter time window or fewer tables.",
    );
    expect(
      answer(
        { code: "network_flow_graph_limit_exceeded", http_status: 413 },
        { reason_code: "time_bucket_limit_exceeded", limit: 1 },
      ).message,
    ).toBe(
      "The graph is over its limit of 1 time bucket. Choose a shorter time window or a larger bucket width.",
    );
    // The answer that carries no usable value names none.
    for (const limit of [null, "5000", 0, -1, 1.5])
      expect(
        answer(
          { code: "network_flow_graph_limit_exceeded", http_status: 413 },
          { reason_code: "edge_limit_exceeded", limit },
        ).brief,
      ).toBe("The graph has more edges than a graph can have.");
    expect(
      networkFlowFailureWords({
        code: "network_flow_table_limit_exceeded",
        limit: 100,
        reason: "active_table_limit_exceeded",
        status: 409,
      }),
    ).toEqual({
      brief: "This incident is at its limit of 100 active Network Flow tables.",
      way: "Delete one to make room.",
    });
  });

  it("words a saved graph's failed build by its stored reason, and codes it has no words for by their status", () => {
    const texts = [
      "source_invalid",
      "projection_rejected",
      "projection_unavailable",
      "publication_conflict",
      "cancelled",
      "timeout",
      "retry_exhausted",
    ].map((reason) =>
      networkFlowBuildFailureText(
        `network_flow_graph_materialization_${reason}`,
      ),
    );
    const general =
      "The saved graph could not be built. Refresh it to try again.";
    expect(new Set([general, ...texts]).size).toBe(8);
    for (const text of texts) expect(text).not.toContain("_");
    expect(networkFlowBuildFailureText(null)).toBe(general);
    expect(networkFlowBuildFailureText("reason_of_a_later_release")).toBe(
      general,
    );
    const status = (value: number) =>
      networkFlowFailureText(
        networkFlowFailureWords({ code: "constructor", status: value }),
      );
    expect(status(401)).toBe("Your session has ended. Sign in again.");
    expect(status(403)).toBe(
      "You do not have permission for this in this incident.",
    );
    expect(status(400)).toBe("The server did not accept this request.");
    expect(status(500)).toBe("The server could not finish this request.");
  });
});
