import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ListAppend } from "./ListAppend";

type Failure = {
  readonly label?: string;
  readonly retry: () => void;
  readonly text: string;
};

// A list that appends, with a control after it for focus to leave to.
function Appending({
  box,
  disabled,
  failure = null,
  more,
  onAppend = () => {},
  pending = false,
}: {
  readonly box?: string;
  readonly disabled?: boolean;
  readonly failure?: Failure | null;
  readonly more: boolean;
  readonly onAppend?: () => void;
  readonly pending?: boolean;
}) {
  return (
    <>
      <ul aria-label="Results">
        <li>One</li>
      </ul>
      <ListAppend
        box={box === undefined ? undefined : { className: box }}
        data-kind="append"
        disabled={disabled}
        failure={
          failure
            ? {
                label: failure.label,
                retry: failure.retry,
                text: <p role="alert">{failure.text}</p>,
              }
            : null
        }
        label="Load more results"
        more={more}
        pending={pending}
        onAppend={onAppend}
      />
      <button type="button">Elsewhere</button>
    </>
  );
}

const command = () =>
  screen.queryByRole("button", { name: "Load more results" });
const focus = (element: HTMLElement | null) => act(() => element?.focus());

afterEach(cleanup);

describe("ListAppend", () => {
  it("draws its command while a later page exists and reads the next page on activation", () => {
    const append = vi.fn();
    const { container, rerender } = render(
      <Appending box="more" more onAppend={append} />,
    );
    const drawn = command();
    expect(drawn).not.toBeNull();
    expect(drawn?.getAttribute("data-kind")).toBe("append");
    expect(drawn?.hasAttribute("aria-disabled")).toBe(false);
    expect(drawn?.parentElement?.className).toBe("more");
    if (drawn) fireEvent.click(drawn);
    expect(append).toHaveBeenCalledTimes(1);

    // After the last page a command that does not hold focus is not drawn,
    // and neither is the box it stood in.
    rerender(<Appending box="more" more={false} onAppend={append} />);
    expect(command()).toBeNull();
    expect(container.querySelector(".more")).toBeNull();
  });

  it("marks the command busy and inert while its page is read and keeps its focus", () => {
    const append = vi.fn();
    const { rerender } = render(<Appending more onAppend={append} />);
    focus(command());
    rerender(<Appending more pending onAppend={append} />);
    const busy = command();
    expect(busy?.getAttribute("aria-busy")).toBe("true");
    expect(busy?.getAttribute("aria-disabled")).toBe("true");
    expect((busy as HTMLButtonElement).disabled).toBe(false);
    expect(document.activeElement).toBe(busy);
    if (busy) fireEvent.click(busy);
    expect(append).not.toHaveBeenCalled();

    // The page arrived and a later one exists: the same command, available.
    rerender(<Appending more onAppend={append} />);
    expect(command()).toBe(busy);
    expect(document.activeElement).toBe(busy);
    expect(busy?.hasAttribute("aria-busy")).toBe(false);
    expect(busy?.hasAttribute("aria-disabled")).toBe(false);
  });

  it("keeps a focused command, unavailable, after the last page and stops drawing it once focus has left", () => {
    const append = vi.fn();
    const { rerender } = render(<Appending more onAppend={append} />);
    focus(command());
    rerender(<Appending more pending onAppend={append} />);
    rerender(<Appending more={false} onAppend={append} />);
    const kept = command();
    expect(kept).not.toBeNull();
    expect(document.activeElement).toBe(kept);
    expect(kept?.hasAttribute("aria-busy")).toBe(false);
    expect(kept?.getAttribute("aria-disabled")).toBe("true");
    expect((kept as HTMLButtonElement).disabled).toBe(false);
    if (kept) fireEvent.click(kept);
    expect(append).not.toHaveBeenCalled();

    focus(screen.getByRole("button", { name: "Elsewhere" }));
    expect(command()).toBeNull();
  });

  it("keeps a pending command that does not hold focus drawn until its page arrives", () => {
    const { rerender } = render(<Appending more={false} pending />);
    expect(command()?.getAttribute("aria-busy")).toBe("true");
    rerender(<Appending more={false} />);
    expect(command()).toBeNull();
  });

  it("states a failed read beside the command and makes the same command the retry", () => {
    const append = vi.fn();
    const retry = vi.fn();
    const { rerender } = render(<Appending more onAppend={append} />);
    const pressed = command();
    focus(pressed);
    rerender(<Appending more pending onAppend={append} />);
    rerender(
      <Appending
        more
        failure={{ retry, text: "More results could not be loaded." }}
        onAppend={append}
      />,
    );
    expect(screen.getByRole("alert").textContent).toBe(
      "More results could not be loaded.",
    );
    const again = screen.getByRole("button", { name: "Retry" });
    expect(again).toBe(pressed);
    expect(document.activeElement).toBe(again);
    expect(again.hasAttribute("aria-disabled")).toBe(false);
    expect(command()).toBeNull();
    fireEvent.click(again);
    expect(retry).toHaveBeenCalledTimes(1);
    expect(append).not.toHaveBeenCalled();

    // The owner names the retry, and a failure is stated whether or not the
    // owner still counts a later page.
    rerender(
      <Appending
        more={false}
        failure={{
          label: "Retry results",
          retry,
          text: "More results could not be loaded.",
        }}
        onAppend={append}
      />,
    );
    expect(screen.getByRole("button", { name: "Retry results" })).toBe(pressed);

    // The retry succeeded: the command reads the next page again.
    rerender(<Appending more onAppend={append} />);
    expect(command()).toBe(pressed);
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("keeps the command unavailable for the owner's other reason", () => {
    const append = vi.fn();
    render(<Appending more disabled onAppend={append} />);
    const blocked = command();
    expect(blocked?.getAttribute("aria-disabled")).toBe("true");
    expect(blocked?.hasAttribute("aria-busy")).toBe(false);
    expect((blocked as HTMLButtonElement).disabled).toBe(true);
  });
});
