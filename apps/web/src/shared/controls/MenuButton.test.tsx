import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { MenuButton, type MenuEntry } from "./MenuButton";

afterEach(cleanup);

const entry = (key: string, more: Partial<MenuEntry> = {}): MenuEntry => ({
  key,
  label: key,
  onSelect: vi.fn(),
  ...more,
});

describe("MenuButton", () => {
  it("shows its mark alone with its label as name and tooltip, and opens, chooses and returns focus by keyboard", () => {
    const go = entry("Go there");
    render(
      <MenuButton
        hideLabel
        items={[entry("Off", { enabled: false }), go]}
        label="More ways"
      />,
    );
    const button = screen.getByRole("button", { name: "More ways" });
    expect(button.childNodes).toHaveLength(0);
    expect(button.title).toBe("More ways");
    expect(button.getAttribute("aria-haspopup")).toBe("menu");

    act(() => button.focus());
    fireEvent.keyDown(button, { key: "ArrowDown" });
    expect(button.getAttribute("aria-expanded")).toBe("true");
    const item = screen.getByRole("menuitem", { name: "Go there" });
    expect(document.activeElement).toBe(item);
    fireEvent.keyDown(item, { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(button);

    fireEvent.click(button);
    fireEvent.click(screen.getByRole("menuitem", { name: "Go there" }));
    expect(go.onSelect).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(button);
  });

  it("holds focus on a menu whose entries all are unavailable, so its key and a press outside close it", () => {
    render(
      <>
        <MenuButton items={[entry("Off", { enabled: false })]} label="Ways" />
        <button type="button">Elsewhere</button>
      </>,
    );
    const button = screen.getByRole("button", { name: "Ways" });
    const open = () => {
      act(() => button.focus());
      fireEvent.click(button);
      const menu = screen.getByRole("menu", { name: "Ways" });
      expect(document.activeElement).toBe(menu);
      return menu;
    };
    fireEvent.keyDown(open(), { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(button);

    open();
    act(() => screen.getByRole("button", { name: "Elsewhere" }).focus());
    expect(screen.queryByRole("menu")).toBeNull();
  });
});
