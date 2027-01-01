import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { NetworkFlowAcceptedQueryControls } from "./NetworkFlowQueryControls";
import {
  compileAcceptedDraft,
  type NetworkFlowAcceptedQuery,
  reconstructAcceptedQuery,
} from "./networkFlowQueryModel";

afterEach(cleanup);

describe("Network Flow query authoring integrity", () => {
  it("retains protocol lists and complete counter predicates on unchanged Apply", () => {
    const query: NetworkFlowAcceptedQuery = {
      filters: [
        { field_key: "network_flow.ip_protocol", op: "in", value: [6, 17] },
        {
          field_key: "network_flow.bytes_count",
          op: "eq",
          value: "18446744073709551615",
        },
        {
          field_key: "network_flow.packets_count",
          op: "range",
          value: { gte: null, lte: "42" },
        },
      ],
      sort: [],
      timeWindow: null,
    };
    const onChange = vi.fn();
    const draft = reconstructAcceptedQuery(query);
    render(
      <NetworkFlowAcceptedQueryControls
        graphMode={false}
        tableLabel="Table A"
        draft={draft}
        onDraftChange={vi.fn()}
        appliedQuery={query}
        issues={[]}
        status="applied"
        earlier={null}
        onClear={vi.fn()}
        onApply={() => {
          const result = compileAcceptedDraft(draft);
          if (result.ok) onChange(result.value);
          return result.ok;
        }}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Apply query" }));
    expect(onChange).toHaveBeenCalledWith(query);
  });

  it("opens the query controls from their command and returns focus to it on Apply and Escape", () => {
    const query: NetworkFlowAcceptedQuery = {
      filters: [],
      sort: [],
      timeWindow: null,
    };
    let accepts = false;
    render(
      <NetworkFlowAcceptedQueryControls
        graphMode={false}
        tableLabel="Table A"
        draft={reconstructAcceptedQuery(query)}
        onDraftChange={vi.fn()}
        appliedQuery={query}
        issues={[]}
        status="applied"
        earlier={null}
        onClear={vi.fn()}
        onApply={() => accepts}
      />,
    );
    const command = screen.getByRole("button", { name: "Query controls" });
    const fields = document.getElementById(
      command.getAttribute("aria-controls") ?? "",
    );
    if (fields === null) throw new Error("The command controls no element");
    const apply = screen.getByRole("button", { name: "Apply query" });
    expect(fields.contains(apply)).toBe(true);
    expect(command.getAttribute("aria-expanded")).toBe("false");
    expect(fields.hasAttribute("data-open")).toBe(false);

    fireEvent.click(command);
    expect(command.getAttribute("aria-expanded")).toBe("true");
    expect(fields.hasAttribute("data-open")).toBe(true);

    // A refused query stays open on its fields.
    fireEvent.click(apply);
    expect(command.getAttribute("aria-expanded")).toBe("true");

    accepts = true;
    fireEvent.click(apply);
    expect(command.getAttribute("aria-expanded")).toBe("false");
    expect(fields.hasAttribute("data-open")).toBe(false);
    expect(document.activeElement).toBe(command);

    command.blur();
    fireEvent.click(command);
    fireEvent.keyDown(apply, { key: "Escape" });
    expect(command.getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement).toBe(command);

    // Never opened, as in the full form: Apply leaves focus where it is.
    command.blur();
    fireEvent.click(apply);
    expect(document.activeElement).not.toBe(command);
  });

  it("closes the Graph view's controls at every size, names the applied graph query in their row, and enters each view with them closed", () => {
    const query: NetworkFlowAcceptedQuery = {
      filters: [],
      sort: [],
      timeWindow: null,
    };
    const controls = (graphMode: boolean) => (
      <NetworkFlowAcceptedQueryControls
        graphMode={graphMode}
        tableLabel="Table A"
        draft={reconstructAcceptedQuery(query)}
        onDraftChange={vi.fn()}
        appliedQuery={query}
        issues={[]}
        status="applied"
        earlier={null}
        onClear={vi.fn()}
        onApply={() => true}
        graphTabs={<div role="tablist" aria-label="Graph workspace mode" />}
        graphApplied={<span>Applied graph scope: Table A.</span>}
      />
    );
    const { rerender } = render(controls(false));
    const band = screen.getByRole("region", { name: "Network Flow filters" });
    const command = screen.getByRole("button", { name: "Query controls" });
    const row = command.parentElement;
    // The rows view's band closes by the surface's size alone, and holds
    // nothing of the Graph view.
    expect(band.classList.contains("network-flow-query-band--closed")).toBe(
      false,
    );
    expect(screen.queryByRole("tablist")).toBeNull();
    expect(screen.queryByText("Applied graph scope: Table A.")).toBeNull();
    fireEvent.click(command);
    expect(command.getAttribute("aria-expanded")).toBe("true");

    // The Graph view: closed whatever the size, and entered closed. Its own
    // tablist leads the row that names what is applied.
    rerender(controls(true));
    expect(band.classList.contains("network-flow-query-band--closed")).toBe(
      true,
    );
    expect(command.getAttribute("aria-expanded")).toBe("false");
    expect(row?.textContent).toContain("Applied graph scope: Table A.");
    const tabs = screen.getByRole("tablist", { name: "Graph workspace mode" });
    expect(tabs.parentElement).toBe(row?.parentElement);
    expect(tabs.nextElementSibling).toBe(row);
    fireEvent.click(command);
    expect(command.getAttribute("aria-expanded")).toBe("true");

    // Back in the rows view, what was open in either view is closed.
    rerender(controls(false));
    expect(command.getAttribute("aria-expanded")).toBe("false");
    rerender(controls(true));
    expect(command.getAttribute("aria-expanded")).toBe("false");
  });

  it("claims an earlier query beside a failure only where one still applies, and gives the reason below its row", () => {
    const query: NetworkFlowAcceptedQuery = {
      filters: [],
      sort: [],
      timeWindow: null,
    };
    const controls = (earlier: string | null) => (
      <NetworkFlowAcceptedQueryControls
        graphMode
        tableLabel="Table A"
        draft={reconstructAcceptedQuery(query)}
        onDraftChange={vi.fn()}
        appliedQuery={query}
        issues={[{ path: "query", message: "The graph is too large." }]}
        status="failed"
        earlier={earlier}
        onClear={vi.fn()}
        onApply={() => true}
      />
    );
    const { rerender } = render(controls(null));
    expect(screen.getByRole("alert").textContent).toBe(
      "The graph is too large.",
    );
    expect(screen.getByText("Query failed.")).toBeTruthy();
    rerender(controls("The earlier graph still applies."));
    expect(screen.getByText("Query failed.")).toBeTruthy();
    expect(
      [...screen.getByRole("alert").children].map((line) => line.textContent),
    ).toEqual(["The graph is too large.", "The earlier graph still applies."]);

    // The reason stands below the row, which stays one line.
    const row = screen.getByRole("button", {
      name: "Query controls",
    }).parentElement;
    expect(row?.nextElementSibling).toBe(screen.getByRole("alert"));
  });
});
