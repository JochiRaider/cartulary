import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useRef } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ListPaging } from "./ListPaging";

type Page = { readonly number: number; readonly count: number };

// A list of `count` pages with its own Refresh command and a focusable list.
function PagedList({
  onRefresh,
  onTurn,
  page,
  withRefresh = true,
}: {
  readonly onRefresh?: () => void;
  readonly onTurn: (to: number) => void;
  readonly page: Page;
  readonly withRefresh?: boolean;
}) {
  const list = useRef<HTMLUListElement>(null);
  return (
    <>
      <ListPaging
        focusList={() => list.current?.focus()}
        label="Result pages"
        next={{
          available: page.number < page.count,
          go: () => onTurn(page.number + 1),
        }}
        paged={page.count > 1}
        position={`Page ${page.number} of ${page.count}`}
        previous={{
          available: page.number > 1,
          go: () => onTurn(page.number - 1),
        }}
      >
        {withRefresh ? (
          <button type="button" onClick={onRefresh}>
            Refresh
          </button>
        ) : null}
      </ListPaging>
      <ul ref={list} aria-label="Results" tabIndex={-1} />
      <button type="button">Elsewhere</button>
    </>
  );
}

afterEach(cleanup);

describe("ListPaging", () => {
  it("draws Previous, the position and Next only while the result has another page and keeps the list's own commands", () => {
    const refresh = vi.fn();
    const { container, rerender } = render(
      <PagedList
        page={{ number: 1, count: 1 }}
        onRefresh={refresh}
        onTurn={vi.fn()}
      />,
    );
    const navigation = screen.getByRole("navigation", { name: "Result pages" });
    expect(screen.queryByRole("button", { name: "Previous" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Next" })).toBeNull();
    expect(navigation.textContent).toBe("Refresh");
    fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
    expect(refresh).toHaveBeenCalledOnce();

    rerender(
      <PagedList
        page={{ number: 1, count: 3 }}
        onRefresh={refresh}
        onTurn={vi.fn()}
      />,
    );
    expect(navigation.textContent).toBe("PreviousPage 1 of 3NextRefresh");
    const position = screen.getByText("Page 1 of 3");
    expect(position.getAttribute("aria-live")).toBe("polite");
    expect(position.getAttribute("aria-atomic")).toBe("true");

    // With no paging and no command of its own, the part renders nothing.
    rerender(
      <PagedList
        page={{ number: 1, count: 1 }}
        withRefresh={false}
        onTurn={vi.fn()}
      />,
    );
    expect(container.querySelector("nav")).toBeNull();
  });

  it("keeps a command with no page in its direction in place, unavailable and inert, and omits Previous for a list that only reads forward", () => {
    const turn = vi.fn();
    const { rerender } = render(
      <PagedList page={{ number: 1, count: 2 }} onTurn={turn} />,
    );
    const previous = screen.getByRole("button", { name: "Previous" });
    const next = screen.getByRole("button", { name: "Next" });
    expect(previous.getAttribute("aria-disabled")).toBe("true");
    // It does not hold focus, so it is no tab stop.
    expect(previous.hasAttribute("disabled")).toBe(true);
    expect(next.getAttribute("aria-disabled")).toBeNull();
    fireEvent.click(previous);
    expect(turn).not.toHaveBeenCalled();
    fireEvent.click(next);
    expect(turn).toHaveBeenCalledExactlyOnceWith(2);

    rerender(<PagedList page={{ number: 2, count: 2 }} onTurn={turn} />);
    expect(next.isConnected).toBe(true);
    expect(next.getAttribute("aria-disabled")).toBe("true");
    fireEvent.click(next);
    expect(turn).toHaveBeenCalledOnce();

    cleanup();
    render(
      <ListPaging
        focusList={vi.fn()}
        label="Forward pages"
        next={{ available: true, go: turn }}
        paged
        position="Page 2"
      />,
    );
    expect(screen.queryByRole("button", { name: "Previous" })).toBeNull();
    expect(
      screen.getByRole("navigation", { name: "Forward pages" }).textContent,
    ).toBe("Page 2Next");
  });

  it("moves focus to the list when the focused paging command is no longer drawn and leaves focus elsewhere alone", () => {
    const { rerender } = render(
      <PagedList page={{ number: 2, count: 2 }} onTurn={vi.fn()} />,
    );
    screen.getByRole("button", { name: "Previous" }).focus();
    rerender(<PagedList page={{ number: 1, count: 1 }} onTurn={vi.fn()} />);
    expect(document.activeElement).toBe(screen.getByRole("list"));

    // Focus that left the command before paging went away stays where it is.
    rerender(<PagedList page={{ number: 2, count: 2 }} onTurn={vi.fn()} />);
    screen.getByRole("button", { name: "Previous" }).focus();
    screen.getByRole("button", { name: "Elsewhere" }).focus();
    rerender(<PagedList page={{ number: 1, count: 1 }} onTurn={vi.fn()} />);
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Elsewhere" }),
    );

    // A blur that names no new target does not end the hold: it is what a
    // browser may send as the command leaves the document.
    rerender(<PagedList page={{ number: 2, count: 2 }} onTurn={vi.fn()} />);
    screen.getByRole("button", { name: "Previous" }).focus();
    fireEvent.blur(screen.getByRole("button", { name: "Previous" }));
    rerender(<PagedList page={{ number: 1, count: 1 }} onTurn={vi.fn()} />);
    expect(document.activeElement).toBe(screen.getByRole("list"));

    // Focus that reached another element after such a blur stays there.
    rerender(<PagedList page={{ number: 2, count: 2 }} onTurn={vi.fn()} />);
    screen.getByRole("button", { name: "Previous" }).focus();
    screen.getByRole("button", { name: "Previous" }).blur();
    screen.getByRole("button", { name: "Elsewhere" }).focus();
    rerender(<PagedList page={{ number: 1, count: 1 }} onTurn={vi.fn()} />);
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Elsewhere" }),
    );

    // A command that stays drawn keeps focus when it becomes unavailable.
    rerender(<PagedList page={{ number: 1, count: 2 }} onTurn={vi.fn()} />);
    const next = screen.getByRole("button", { name: "Next" });
    next.focus();
    rerender(<PagedList page={{ number: 2, count: 2 }} onTurn={vi.fn()} />);
    expect(document.activeElement).toBe(next);
  });

  it("marks a command whose read is in flight busy and inert", () => {
    const go = vi.fn();
    render(
      <ListPaging
        focusList={vi.fn()}
        label="Result pages"
        next={{ available: true, busy: true, go }}
        paged
        position="Page 1"
        previous={{ available: true, go }}
      />,
    );
    const next = screen.getByRole("button", { name: "Next" });
    expect(next.getAttribute("aria-busy")).toBe("true");
    expect(next.getAttribute("aria-disabled")).toBe("true");
    expect(next).toHaveProperty("disabled", false);
    next.focus();
    fireEvent.click(next);
    expect(go).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(next);
    const previous = screen.getByRole("button", { name: "Previous" });
    expect(previous.hasAttribute("aria-busy")).toBe(false);
    fireEvent.click(previous);
    expect(go).toHaveBeenCalledTimes(1);
  });

  it("moves focus to the list when one of the list's own commands leaves while it holds focus", () => {
    // With no paging drawn, the navigation leaves with its last command.
    const { rerender } = render(
      <PagedList page={{ number: 1, count: 1 }} onTurn={vi.fn()} />,
    );
    screen.getByRole("button", { name: "Refresh" }).focus();
    rerender(
      <PagedList
        page={{ number: 1, count: 1 }}
        onTurn={vi.fn()}
        withRefresh={false}
      />,
    );
    expect(document.activeElement).toBe(screen.getByRole("list"));

    // With paging drawn, the command leaves and the navigation stays.
    rerender(<PagedList page={{ number: 1, count: 2 }} onTurn={vi.fn()} />);
    screen.getByRole("button", { name: "Refresh" }).focus();
    rerender(
      <PagedList
        page={{ number: 1, count: 2 }}
        onTurn={vi.fn()}
        withRefresh={false}
      />,
    );
    expect(document.activeElement).toBe(screen.getByRole("list"));

    // A command the user left before it went away moves no focus.
    rerender(<PagedList page={{ number: 1, count: 2 }} onTurn={vi.fn()} />);
    screen.getByRole("button", { name: "Refresh" }).focus();
    screen.getByRole("button", { name: "Next" }).focus();
    rerender(
      <PagedList
        page={{ number: 1, count: 2 }}
        onTurn={vi.fn()}
        withRefresh={false}
      />,
    );
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Next" }),
    );
  });
});
