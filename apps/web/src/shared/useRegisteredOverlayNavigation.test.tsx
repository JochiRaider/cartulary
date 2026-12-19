import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { type RefObject, useCallback, useRef, useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useRegisteredOverlayNavigation } from "./useRegisteredOverlayNavigation";

const itemKeys = ["first", "disabled", "last"] as const;
const formItemKeys = ["first", "second", "last"] as const;

afterEach(cleanup);

function OverlayHarness({
  ariaDisabled = false,
  hideTrigger = false,
  keys = itemKeys,
  reachUnavailableItems = false,
  restoreFocusOnSubjectChange = true,
  onRestoreFocus,
  reconcileItemKey,
  subjectKey,
}: {
  /** The "disabled" item is aria-disabled rather than natively disabled. */
  readonly ariaDisabled?: boolean;
  readonly hideTrigger?: boolean;
  readonly keys?: readonly string[];
  readonly reachUnavailableItems?: boolean;
  readonly restoreFocusOnSubjectChange?: boolean;
  readonly onRestoreFocus?: () => void;
  readonly reconcileItemKey?: (
    itemKey: string,
    previousKeys: readonly string[],
    eligibleKeys: readonly string[],
  ) => string | null;
  readonly subjectKey: string;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const fallbackRef = useRef<HTMLButtonElement | null>(null);
  const navigation = useRegisteredOverlayNavigation({
    reconcileItems: true,
    fallbackFocusRef: fallbackRef,
    initialItemKey: "first",
    isOpen,
    itemKeys: keys,
    onRequestClose: () => setIsOpen(false),
    reconcileItemKey,
    subjectKey,
    restoreFocusOnSubjectChange,
    reachUnavailableItems,
    triggerRef,
    ...(onRestoreFocus ? { onRestoreFocus } : {}),
  });

  return (
    <div>
      {hideTrigger ? null : (
        <button
          ref={triggerRef}
          type="button"
          onClick={() => {
            navigation.prepareOpen("first");
            setIsOpen(true);
          }}
        >
          Open
        </button>
      )}
      <button ref={fallbackRef} type="button">
        Fallback
      </button>
      {isOpen ? (
        <div
          role="menu"
          tabIndex={-1}
          onBlur={navigation.onOverlayBlur}
          onKeyDown={(event) => {
            if (navigation.activeKey !== null) {
              navigation.onItemKeyDown(event, navigation.activeKey);
            }
          }}
        >
          {keys.map((key) => (
            <button
              key={key}
              ref={navigation.registerItem(key)}
              aria-disabled={
                ariaDisabled && key === "disabled" ? true : undefined
              }
              disabled={!ariaDisabled && key === "disabled"}
              role="menuitem"
              tabIndex={navigation.tabIndexFor(key)}
              type="button"
              onFocus={() => navigation.onItemFocus(key)}
              onKeyDown={(event) => navigation.onItemKeyDown(event, key)}
            >
              {key}
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}

function UnmountingOverlayHarness({
  restoreFocusOnUnmount = true,
}: {
  readonly restoreFocusOnUnmount?: boolean;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const returnRef = useRef<HTMLSpanElement | null>(null);
  const fallbackRef = useRef<HTMLButtonElement | null>(null);
  return (
    <div>
      <span ref={returnRef}>Pointer target</span>
      <button ref={fallbackRef} type="button" onClick={() => setIsOpen(true)}>
        Open unmounting overlay
      </button>
      {isOpen ? (
        <UnmountingOverlay
          fallbackRef={fallbackRef}
          onClose={() => setIsOpen(false)}
          returnRef={returnRef}
          restoreFocusOnUnmount={restoreFocusOnUnmount}
        />
      ) : null}
    </div>
  );
}

function FormOverlayHarness({
  ariaDisabledKey,
  disableLast = false,
}: {
  readonly ariaDisabledKey?: "second" | "last";
  readonly disableLast?: boolean;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const onRequestClose = useCallback(() => setIsOpen(false), []);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const navigation = useRegisteredOverlayNavigation({
    initialItemKey: "first",
    isOpen,
    itemKeys: formItemKeys,
    keyboardMode: "form",
    onRequestClose,
    reconcileItems: true,
    subjectKey: "form",
    trapTab: true,
    triggerRef,
  });
  return (
    <div>
      <button ref={triggerRef} type="button" onClick={() => setIsOpen(true)}>
        Open form
      </button>
      {isOpen ? (
        <div
          role="dialog"
          aria-label="Form"
          onBlur={navigation.onOverlayBlur}
          onFocusCapture={navigation.onOverlayFocus}
          onKeyDown={navigation.onOverlayKeyDown}
        >
          <select ref={navigation.registerItem("first")} aria-label="First">
            <option value="a">A</option>
            <option value="b">B</option>
          </select>
          <input
            ref={navigation.registerItem("second")}
            aria-label="Second"
            aria-disabled={ariaDisabledKey === "second"}
          />
          <button
            ref={navigation.registerItem("last")}
            aria-disabled={ariaDisabledKey === "last"}
            disabled={disableLast}
            type="button"
          >
            Last
          </button>
        </div>
      ) : null}
    </div>
  );
}

function UnmountingOverlay({
  fallbackRef,
  onClose,
  returnRef,
  restoreFocusOnUnmount,
}: {
  readonly fallbackRef: RefObject<HTMLElement | null>;
  readonly onClose: () => void;
  readonly returnRef: RefObject<HTMLElement | null>;
  readonly restoreFocusOnUnmount: boolean;
}) {
  const navigation = useRegisteredOverlayNavigation({
    reconcileItems: true,
    fallbackFocusRef: fallbackRef,
    initialItemKey: "only",
    isOpen: true,
    itemKeys: ["only"],
    onRequestClose: onClose,
    subjectKey: "unmounting",
    restoreFocusOnUnmount,
    triggerRef: returnRef,
  });
  return (
    <button
      ref={navigation.registerItem("only")}
      type="button"
      onKeyDown={(event) => navigation.onItemKeyDown(event, "only")}
    >
      Only action
    </button>
  );
}

describe("registered overlay navigation", () => {
  it("preserves aria-disabled focus and ordinary navigation through asynchronous settlement", () => {
    const { rerender } = render(<FormOverlayHarness />);
    fireEvent.click(screen.getByRole("button", { name: "Open form" }));
    const second = screen.getByRole("textbox", { name: "Second" });
    const last = screen.getByRole("button", { name: "Last" });
    act(() => second.focus());
    rerender(<FormOverlayHarness ariaDisabledKey="second" />);
    expect(document.activeElement).toBe(second);
    for (const shiftKey of [false, true]) {
      const event = new KeyboardEvent("keydown", {
        bubbles: true,
        cancelable: true,
        key: "Tab",
        shiftKey,
      });
      second.dispatchEvent(event);
      expect(event.defaultPrevented).toBe(false);
    }
    rerender(<FormOverlayHarness />);
    expect(document.activeElement).toBe(second);
    act(() => last.focus());
    rerender(<FormOverlayHarness ariaDisabledKey="last" />);
    expect(document.activeElement).toBe(last);
    fireEvent.keyDown(last, { key: "Tab" });
    const first = screen.getByRole("combobox", { name: "First" });
    expect(document.activeElement).toBe(first);
    fireEvent.keyDown(first, { key: "Tab", shiftKey: true });
    expect(document.activeElement).toBe(second);
    rerender(<FormOverlayHarness />);
    expect(document.activeElement).toBe(second);
    rerender(<FormOverlayHarness ariaDisabledKey="second" />);
    fireEvent.blur(second, { relatedTarget: null });
    expect(screen.queryByRole("dialog", { name: "Form" })).toBeNull();
  });

  it("retains a form through native disabled blur without swallowing deliberate focus departure", () => {
    const { rerender } = render(<FormOverlayHarness />);
    fireEvent.click(screen.getByRole("button", { name: "Open form" }));
    const last = screen.getByRole<HTMLButtonElement>("button", {
      name: "Last",
    });
    act(() => last.focus());
    // jsdom does not emit the native blur caused by disabling a focused button.
    last.disabled = true;
    fireEvent.blur(last, { relatedTarget: null });
    expect(screen.getByRole("dialog", { name: "Form" })).toBeTruthy();
    rerender(<FormOverlayHarness disableLast />);
    const second = screen.getByRole("textbox", { name: "Second" });
    expect(document.activeElement).toBe(second);
    fireEvent.blur(second, { relatedTarget: null });
    expect(screen.queryByRole("dialog", { name: "Form" })).toBeNull();
  });
  it("keeps form control keys native, wraps only boundary Tab, and reconciles disabled focus", () => {
    const { rerender } = render(<FormOverlayHarness />);
    const trigger = screen.getByRole("button", { name: "Open form" });
    fireEvent.click(trigger);
    const first = screen.getByRole("combobox", { name: "First" });
    const second = screen.getByRole("textbox", { name: "Second" });
    const last = screen.getByRole("button", { name: "Last" });
    expect(document.activeElement).toBe(first);
    for (const [control, key] of [
      [first, "ArrowDown"],
      [second, "Home"],
      [second, "End"],
      [second, "Tab"],
    ] as const) {
      control.focus();
      const event = new KeyboardEvent("keydown", {
        bubbles: true,
        cancelable: true,
        key,
      });
      control.dispatchEvent(event);
      expect(event.defaultPrevented).toBe(false);
      expect(document.activeElement).toBe(control);
    }
    last.focus();
    fireEvent.keyDown(last, { key: "Tab" });
    expect(document.activeElement).toBe(first);
    fireEvent.keyDown(first, { key: "Tab", shiftKey: true });
    expect(document.activeElement).toBe(last);
    rerender(<FormOverlayHarness disableLast />);
    expect(document.activeElement).toBe(second);
    fireEvent.keyDown(second, { key: "Escape", isComposing: true });
    expect(screen.getByRole("dialog", { name: "Form" })).toBeTruthy();
    fireEvent.keyDown(second, { key: "Escape", ctrlKey: true });
    expect(screen.getByRole("dialog", { name: "Form" })).toBeTruthy();
    fireEvent.keyDown(second, { key: "Tab" });
    expect(document.activeElement).toBe(first);
    fireEvent.keyDown(first, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: "Form" })).toBeNull();
    expect(document.activeElement).toBe(trigger);
  });
  it("cancels requested restoration on unmount when the consumer owns that policy", () => {
    render(<UnmountingOverlayHarness restoreFocusOnUnmount={false} />);
    fireEvent.click(
      screen.getByRole("button", { name: "Open unmounting overlay" }),
    );
    fireEvent.keyDown(screen.getByRole("button", { name: "Only action" }), {
      key: "Escape",
    });
    expect(screen.queryByRole("button", { name: "Only action" })).toBeNull();
    expect(document.activeElement).not.toBe(
      screen.getByRole("button", { name: "Open unmounting overlay" }),
    );
    expect(document.activeElement).toBe(document.body);
  });

  it("reconciles a removed focused item without using its detached element", () => {
    const { rerender } = render(<OverlayHarness subjectKey="surface-a" />);
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    rerender(
      <OverlayHarness keys={["disabled", "last"]} subjectKey="surface-a" />,
    );
    expect(document.activeElement).toBe(
      screen.getByRole("menuitem", { name: "last" }),
    );
  });

  it("returns to the trigger when the last registered item disappears", () => {
    const { rerender } = render(<OverlayHarness subjectKey="surface-a" />);
    const trigger = screen.getByRole("button", { name: "Open" });
    fireEvent.click(trigger);
    expect(document.activeElement).toBe(
      screen.getByRole("menuitem", { name: "first" }),
    );
    rerender(<OverlayHarness keys={[]} subjectKey="surface-a" />);
    expect(document.activeElement).toBe(trigger);
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("validates a semantic replacement and never reclaims an outside destination", () => {
    const replacement = vi.fn(() => "extra");
    const { rerender } = render(
      <>
        <OverlayHarness subjectKey="surface-a" reconcileItemKey={replacement} />
        <button type="button">Outside destination</button>
      </>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    rerender(
      <>
        <OverlayHarness
          keys={["disabled", "last", "extra"]}
          subjectKey="surface-a"
          reconcileItemKey={replacement}
        />
        <button type="button">Outside destination</button>
      </>,
    );
    expect(replacement).toHaveBeenCalled();
    expect(document.activeElement).toBe(
      screen.getByRole("menuitem", { name: "extra" }),
    );
    const outside = screen.getByRole("button", { name: "Outside destination" });
    act(() => outside.focus());
    expect(screen.queryByRole("menu")).toBeNull();
    rerender(
      <>
        <OverlayHarness
          keys={["last"]}
          subjectKey="surface-a"
          reconcileItemKey={replacement}
        />
        <button type="button">Outside destination</button>
      </>,
    );
    expect(document.activeElement).toBe(outside);
  });

  it("allows a destination owner to suppress subject-change restoration", () => {
    const { rerender } = render(
      <OverlayHarness
        restoreFocusOnSubjectChange={false}
        subjectKey="surface-a"
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    rerender(
      <OverlayHarness
        restoreFocusOnSubjectChange={false}
        subjectKey="surface-b"
      />,
    );
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).not.toBe(
      screen.getByRole("button", { name: "Open" }),
    );
    expect(document.activeElement).toBe(document.body);
  });

  it("focuses on open, wraps, skips disabled items, and restores on Escape", () => {
    render(<OverlayHarness subjectKey="surface-a" />);
    const trigger = screen.getByRole("button", { name: "Open" });
    fireEvent.click(trigger);
    const first = screen.getByRole("menuitem", { name: "first" });
    const last = screen.getByRole("menuitem", { name: "last" });
    expect(document.activeElement).toBe(first);

    fireEvent.keyDown(first, { key: "ArrowDown" });
    expect(document.activeElement).toBe(last);
    fireEvent.keyDown(last, { key: "ArrowDown" });
    expect(document.activeElement).toBe(first);
    fireEvent.keyDown(first, { key: "End" });
    expect(document.activeElement).toBe(last);
    fireEvent.keyDown(last, { key: "Home" });
    expect(document.activeElement).toBe(first);

    fireEvent.keyDown(first, { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(trigger);
  });

  it("reaches aria-disabled items by arrow keys only when asked, and never natively disabled ones", () => {
    const opened = (props: {
      readonly ariaDisabled?: boolean;
      readonly reachUnavailableItems?: boolean;
    }) => {
      cleanup();
      render(<OverlayHarness subjectKey="surface-a" {...props} />);
      fireEvent.click(screen.getByRole("button", { name: "Open" }));
      const first = screen.getByRole("menuitem", { name: "first" });
      fireEvent.keyDown(first, { key: "ArrowDown" });
      return document.activeElement?.textContent;
    };
    expect(opened({ ariaDisabled: true })).toBe("last");
    expect(opened({ reachUnavailableItems: true })).toBe("last");
    expect(opened({ ariaDisabled: true, reachUnavailableItems: true })).toBe(
      "disabled",
    );
    const unavailable = screen.getByRole("menuitem", { name: "disabled" });
    fireEvent.keyDown(unavailable, { key: "ArrowDown" });
    expect(document.activeElement?.textContent).toBe("last");
    fireEvent.keyDown(document.activeElement as Element, { key: "ArrowUp" });
    expect(document.activeElement).toBe(unavailable);
  });

  it("closes without restoring when focus leaves the registered surface", () => {
    render(<OverlayHarness subjectKey="surface-a" />);
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    fireEvent.blur(screen.getByRole("menuitem", { name: "first" }), {
      relatedTarget: document.body,
    });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(document.body);
  });

  it("keeps a programmatically focused overlay root inside the focus boundary", () => {
    render(<OverlayHarness subjectKey="surface-a" />);
    const trigger = screen.getByRole("button", { name: "Open" });
    fireEvent.click(trigger);
    const menu = screen.getByRole("menu");
    fireEvent.focus(menu);
    expect(screen.queryByRole("menu")).toBe(menu);
    fireEvent.keyDown(menu, { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(trigger);
  });

  it("closes on subject change and restores to a registered fallback", () => {
    const { rerender } = render(<OverlayHarness subjectKey="surface-a" />);
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    rerender(<OverlayHarness hideTrigger subjectKey="surface-b" />);
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Fallback" }),
    );
  });

  it("restores through the fallback when closing unmounts the navigation owner", () => {
    render(<UnmountingOverlayHarness />);
    const fallback = screen.getByRole("button", {
      name: "Open unmounting overlay",
    });
    fireEvent.click(fallback);
    const action = screen.getByRole("button", { name: "Only action" });
    expect(document.activeElement).toBe(action);
    fireEvent.keyDown(action, { key: "Escape" });
    expect(screen.queryByRole("button", { name: "Only action" })).toBeNull();
    expect(document.activeElement).toBe(fallback);
  });
});

it("delegates Escape restoration to the semantic owner and leaves focus exit alone", () => {
  const restore = vi.fn();
  render(<OverlayHarness subjectKey="semantic" onRestoreFocus={restore} />);
  fireEvent.click(screen.getByText("Open"));
  fireEvent.keyDown(screen.getByText("first"), {
    key: "Escape",
    isComposing: true,
  });
  expect(restore).not.toHaveBeenCalled();
  expect(screen.getByRole("menu")).toBeTruthy();
  fireEvent.keyDown(screen.getByText("first"), { key: "Escape" });
  expect(restore).toHaveBeenCalledOnce();
  fireEvent.click(screen.getByText("Open"));
  fireEvent.blur(screen.getByText("first"), {
    relatedTarget: screen.getByText("Fallback"),
  });
  expect(screen.queryByRole("menu")).toBeNull();
  expect(restore).toHaveBeenCalledOnce();
});
