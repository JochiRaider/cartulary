import {
  networkAnalysisColumnActionTestId,
  networkAnalysisRowCellTestId,
  networkAnalysisTestId,
} from "@cartulary/ui-contracts";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { NetworkFlowAcceptedGrid } from "./NetworkFlowSemanticGrid";
import type { NetworkFlowRow } from "./networkFlowClient";
import { NetworkFlowRequestError } from "./networkFlowErrors";

describe("NetworkFlowSemanticGrid accessibility", () => {
  afterEach(cleanup);

  it("names the Row gutter header Source row and describes read-only rows without a state over them", () => {
    const { container, rerender } = renderGrid([flowRow("nfr_1", 1)]);
    // The gutter is too narrow for its name: it shows Row and keeps the name.
    expect(
      screen.getByRole("columnheader", { name: "Source row" }).textContent,
    ).toBe("Row");
    // These rows never edit, so nothing is drawn over them to say so: the
    // grid's description does (Design §12.8).
    const rows = screen.getByRole("grid", {
      name: "Accepted Network Flow rows",
    });
    expect(rows.getAttribute("aria-description")).toContain(
      "Network Flow rows are read-only. Range selection and copy are available.",
    );
    expect(
      container.querySelector(".cartulary-grid-operational-state-plane"),
    ).toBeNull();
    expect(screen.queryByRole("status")).toBeNull();
    rerender(grid([]));
    expect(
      screen.getByRole("columnheader", { name: "Source row" }).textContent,
    ).toBe("Row");
    // An empty result is a data state, and that is still drawn.
    expect(
      container.querySelector(".cartulary-grid-operational-state-plane")
        ?.textContent,
    ).toBe("No accepted Network Flow rows.");
  });

  it("clears a vanished page selection without moving focus from pagination", async () => {
    const onSelectionChange = vi.fn();
    const view = (rows: readonly NetworkFlowRow[]) => (
      <div>
        <button type="button">Next page</button>
        <NetworkFlowAcceptedGrid
          error={null}
          filtered={false}
          loadState="ready"
          resetKey="query"
          semanticPageSelection
          rows={rows}
          sort={[]}
          onResetQuery={vi.fn()}
          onRetry={vi.fn()}
          onSortChange={vi.fn()}
          onSelectionChange={onSelectionChange}
        />
      </div>
    );
    const row = flowRow("nfr_1", 1);
    const { rerender } = render(view([row]));
    fireEvent.click(semanticCell("nfr_1", "network_flow.endpoint_a_ip"));
    await screen.findByTestId(networkAnalysisTestId("inspector"));
    const next = screen.getByRole("button", { name: "Next page" });
    next.focus();
    rerender(view([row, flowRow("nfr_2", 2)]));
    expect(document.activeElement).toBe(next);
    expect(screen.getByTestId(networkAnalysisTestId("inspector"))).toBeTruthy();
    rerender(view([flowRow("nfr_3", 3)]));
    await waitFor(() =>
      expect(onSelectionChange).toHaveBeenLastCalledWith(null, null),
    );
    expect(screen.queryByTestId(networkAnalysisTestId("inspector"))).toBeNull();
    expect(document.activeElement).toBe(next);
  });

  it("restores semantic focus to the same field in the nearest replacement row and then the grid root", async () => {
    const initialRows = [flowRow("nfr_1", 1), flowRow("nfr_2", 2)];
    const { rerender } = renderGrid(initialRows);
    const selectedCell = semanticCell("nfr_2", "network_flow.endpoint_a_ip");
    fireEvent.click(selectedCell);
    expect(
      await screen.findByTestId(networkAnalysisTestId("inspector")),
    ).toBeTruthy();

    const closeInspector = screen.getByTestId(
      networkAnalysisTestId("inspector-close"),
    );
    closeInspector.focus();
    fireEvent.click(closeInspector);
    await waitFor(() => expect(document.activeElement).toBe(selectedCell));
    expect(screen.queryByTestId(networkAnalysisTestId("inspector"))).toBeNull();

    const replacementRows = [flowRow("nfr_3", 3), flowRow("nfr_4", 4)];
    rerender(grid(replacementRows));
    const replacementCell = semanticCell("nfr_4", "network_flow.endpoint_a_ip");
    await waitFor(() => expect(document.activeElement).toBe(replacementCell));
    expect(screen.queryByTestId(networkAnalysisTestId("inspector"))).toBeNull();

    rerender(grid(replacementRows, "filtered-query"));
    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("grid")),
    );
  });

  it("supports keyboard column reordering with a polite semantic announcement", async () => {
    const user = userEvent.setup();
    renderGrid([flowRow("nfr_1", 1)]);
    await user.click(screen.getByText("Columns"));
    const moveSourceEarlier = screen.getByTestId(
      networkAnalysisColumnActionTestId(
        "network_flow.endpoint_a_ip",
        "move-earlier",
      ),
    );
    moveSourceEarlier.focus();
    await user.keyboard("{Enter}");

    const headers = screen
      .getAllByRole("columnheader")
      .map((header) => header.textContent ?? "");
    expect(headers).toContain("Endpoint A IP");
    expect(headers.indexOf("Endpoint A IP")).toBeLessThan(
      headers.indexOf("Flow end"),
    );
    expect(
      screen.getByText("Endpoint A IP column moved earlier."),
    ).toBeTruthy();

    // Moving it later puts it back, and its checkbox hides and shows it.
    await user.click(
      screen.getByTestId(
        networkAnalysisColumnActionTestId(
          "network_flow.endpoint_a_ip",
          "move-later",
        ),
      ),
    );
    expect(screen.getByText("Endpoint A IP column moved later.")).toBeTruthy();
    const shown = screen.getByTestId(
      networkAnalysisColumnActionTestId("network_flow.endpoint_a_ip", "toggle"),
    );
    await user.click(shown);
    expect(
      screen.queryByRole("columnheader", { name: /Endpoint A IP/ }),
    ).toBeNull();
    await user.click(shown);
    expect(
      screen.getByRole("columnheader", { name: /Endpoint A IP/ }),
    ).toBeTruthy();
    await user.click(screen.getByTestId(networkAnalysisTestId("layout-reset")));
  });

  it("maps typed protected-state loss to permission denial without retaining rows or inventing Retry", () => {
    const protectedError = new NetworkFlowRequestError({
      code: "authorization_denied",
      retryAction: "do_not_retry",
      retryable: false,
      safeMessage: "You no longer have access to this incident.",
      status: 403,
    });
    render(
      <div style={{ blockSize: 480, inlineSize: 1200 }}>
        <NetworkFlowAcceptedGrid
          error={protectedError}
          filtered={false}
          loadState="error"
          resetKey="access-lost"
          rows={[flowRow("protected-row", 1)]}
          sort={[]}
          onResetQuery={() => undefined}
          onRetry={() => undefined}
          onSelectionChange={() => undefined}
          onSortChange={() => undefined}
        />
      </div>,
    );

    expect(screen.getByRole("alert").textContent).toContain(
      "You no longer have access to this incident.",
    );
    expect(
      screen.queryByTestId(
        networkAnalysisRowCellTestId(
          "protected-row",
          "network_flow.endpoint_a_ip",
        ),
      ),
    ).toBeNull();
    expect(screen.queryByRole("button", { name: "Retry" })).toBeNull();
  });

  it("retains authorized rows for a retryable stale refresh failure", async () => {
    const onRetry = vi.fn();
    const refreshError = new NetworkFlowRequestError({
      code: "network_flow_query_failed",
      retryAction: "retry_with_backoff",
      retryable: true,
      safeMessage: "Network Flow refresh failed.",
      status: 503,
    });
    render(
      <div style={{ blockSize: 480, inlineSize: 1200 }}>
        <NetworkFlowAcceptedGrid
          error={refreshError}
          filtered={false}
          loadState="error"
          resetKey="stale-refresh"
          rows={[flowRow("retained-row", 1)]}
          sort={[]}
          onResetQuery={() => undefined}
          onRetry={onRetry}
          onSelectionChange={() => undefined}
          onSortChange={() => undefined}
        />
      </div>,
    );

    expect(
      screen.getByTestId(
        networkAnalysisRowCellTestId(
          "retained-row",
          "network_flow.endpoint_a_ip",
        ),
      ),
    ).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toContain(
      "Network Flow refresh failed. Previously loaded rows may be stale.",
    );
    await userEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(onRetry).toHaveBeenCalledOnce();
  });
});

function renderGrid(rows: readonly NetworkFlowRow[]) {
  return render(grid(rows));
}

function grid(rows: readonly NetworkFlowRow[], resetKey = "stable-query") {
  return (
    <div style={{ blockSize: 480, inlineSize: 1200 }}>
      <NetworkFlowAcceptedGrid
        error={null}
        filtered={false}
        loadState="ready"
        resetKey={resetKey}
        rows={rows}
        sort={[]}
        onResetQuery={() => undefined}
        onRetry={() => undefined}
        onSelectionChange={() => undefined}
        onSortChange={() => undefined}
      />
    </div>
  );
}

function semanticCell(rowId: string, fieldKey: string): HTMLElement {
  const content = screen.getByTestId(
    networkAnalysisRowCellTestId(rowId, fieldKey),
  );
  const cell = content.closest('[role="gridcell"]');
  if (!(cell instanceof HTMLElement)) {
    throw new Error(`Missing semantic grid cell for ${rowId}:${fieldKey}`);
  }
  return cell;
}

function flowRow(rowId: string, sourceRowNumber: number): NetworkFlowRow {
  return {
    network_flow_row_id: rowId,
    network_flow_table_id: "nft_1",
    source_row_number: sourceRowNumber,
    "network_flow.flow_start_utc": "2026-07-16T00:00:00Z",
    "network_flow.flow_end_utc": "2026-07-16T00:01:00Z",

    "network_flow.direction": {
      kind: "source_to_destination",
      from_endpoint: "a",
    },
    "network_flow.direction_evidence": {
      derivation_id: "declared_source_destination_v1",
      first_endpoint: "a",
      first_role: "",
      second_role: "",
      inputs: [
        {
          input_key: "network_flow.input_first_ip",
          source_column_ordinal: 1,
          raw_header_sha256: "a".repeat(64),
          raw_value_sha256: "b".repeat(64),
        },
        {
          input_key: "network_flow.input_second_ip",
          source_column_ordinal: 2,
          raw_header_sha256: "c".repeat(64),
          raw_value_sha256: "d".repeat(64),
        },
      ],
    },
    "network_flow.endpoint_a": { ip: `192.0.2.${sourceRowNumber}`, port: 443 },

    "network_flow.endpoint_b": { ip: "203.0.113.20", port: 8443 },

    "network_flow.ip_protocol": 6,
    "network_flow.bytes_count": "100",
    "network_flow.packets_count": "2",
    "network_flow.input_interface": null,
    "network_flow.output_interface": null,
  } as NetworkFlowRow;
}
