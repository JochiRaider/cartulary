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
});
