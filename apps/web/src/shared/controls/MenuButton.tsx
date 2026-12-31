// A button that opens a menu under itself, and the same entries as a context
// menu at the pointer or under a focused element (Design §12.6). Keyboard
// behavior comes from the shell's overlay navigation: arrows, Home and End
// move, Escape closes and returns focus (Design §8.5), Tab leaves. An entry
// that cannot act now stays listed and is announced as unavailable; the
// arrows pass over it, as over any unavailable control that does not hold
// focus (Design §12.2). The layer's stylesheet lays both forms out.

import {
  cartularyMenuButtonAttribute,
  cartularyMenuListAttribute,
  type StableTestId,
} from "@cartulary/ui-contracts";
import {
  type ComponentProps,
  type CSSProperties,
  type KeyboardEvent,
  type MouseEvent,
  type ReactNode,
  type RefObject,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import {
  type RegisteredOverlayNavigation,
  useRegisteredOverlayNavigation,
} from "../useRegisteredOverlayNavigation";
import { Button, Menu, MenuItem, type MenuSurfaceStyle } from "./controls";
import { Icon, type IconId } from "./icons";

/**
 * Where a chosen item's menu was, for a menu that follows it: the point it
 * showed at, and where its Escape would have returned focus.
 */
export interface MenuOrigin {
  readonly at: { readonly x: number; readonly y: number };
  readonly returnFocus: HTMLElement | null;
}

export interface MenuEntry {
  readonly key: string;
  readonly label: string;
  /**
   * A picture of what the item chooses, drawn before its label. It is
   * decoration: the label names the item.
   */
  readonly glyph?: ReactNode;
  readonly testId?: StableTestId;
  /**
   * What choosing the item leads to when its label does not say, as its
   * accessible description: an item that opens other controls says so
   * (Design §12.6).
   */
  readonly description?: string;
  /** False shows the item as unavailable. */
  readonly enabled?: boolean;
  /**
   * For one of a set of choices: whether it is the current one. The item is
   * then a radio item, marked when current.
   */
  readonly checked?: boolean;
  /**
   * For what the item turns on and off: whether it is on. The item is then a
   * checkbox item, marked while it is on.
   */
  readonly on?: boolean;
  readonly onSelect: (origin: MenuOrigin) => void;
}

/** What a menu's trigger says and does, whatever draws it. */
type MenuTriggerProps = Pick<
  ComponentProps<"button">,
  "aria-label" | "disabled" | "onClick" | "onKeyDown"
> & {
  readonly "aria-controls": string | undefined;
  readonly "aria-expanded": boolean;
  readonly "aria-haspopup": "menu";
  readonly "data-testid": StableTestId | undefined;
  readonly ref: RefObject<HTMLButtonElement | null>;
};

// The menu lies under this box, which is as large as its trigger.
const menuAnchorStyle = {
  position: "relative",
  display: "inline-flex",
} satisfies CSSProperties;

/** Where an open menu shows: under its trigger, or at a point. */
type MenuPlace =
  | { readonly kind: "trigger" }
  | { readonly kind: "point"; readonly x: number; readonly y: number };

type Navigation = RegisteredOverlayNavigation<string>;

function useMenuNavigation(
  id: string,
  items: readonly MenuEntry[],
  isOpen: boolean,
  onClose: () => void,
  triggerRef: RefObject<HTMLElement | null>,
): Navigation {
  return useRegisteredOverlayNavigation({
    initialItemKey: items[0]?.key ?? null,
    isOpen,
    itemKeys: items.map((item) => item.key),
    onRequestClose: onClose,
    subjectKey: id,
    triggerRef,
  });
}

function MenuList({
  id,
  label,
  items,
  place,
  testId,
  navigation,
  returnFocus,
}: {
  readonly id: string;
  readonly label: string;
  readonly items: readonly MenuEntry[];
  readonly place: MenuPlace;
  readonly testId?: StableTestId | undefined;
  readonly navigation: Navigation;
  /** Where Escape returns focus: the trigger, or the context menu's element. */
  readonly returnFocus: RefObject<HTMLElement | null>;
}) {
  const listRef = useRef<HTMLDivElement>(null);
  // A menu at the pointer stays inside the window.
  const [style, setStyle] = useState<MenuSurfaceStyle | undefined>(
    place.kind === "point" ? { left: place.x, top: place.y } : undefined,
  );
  useLayoutEffect(() => {
    if (place.kind !== "point") return;
    const list = listRef.current;
    if (!list) return;
    const { width, height } = list.getBoundingClientRect();
    setStyle({
      left: Math.max(0, Math.min(place.x, innerWidth - width)),
      top: Math.max(0, Math.min(place.y, innerHeight - height)),
    });
  }, [place]);
  // A menu whose entries all are unavailable has none to focus. It takes
  // focus itself, so its keys and a departure still close it.
  const inert = items.every((item) => item.enabled === false);
  useLayoutEffect(() => {
    if (inert) listRef.current?.focus({ preventScroll: true });
  }, [inert]);
  const choose = (item: MenuEntry) => {
    const box = listRef.current?.getBoundingClientRect();
    const origin: MenuOrigin = {
      at: { x: box?.left ?? 0, y: box?.top ?? 0 },
      returnFocus: returnFocus.current,
    };
    // Focus goes back first, so an action that moves it wins.
    navigation.close({ restoreTriggerFocus: true });
    item.onSelect(origin);
  };
  return (
    <Menu
      aria-label={label}
      {...{ [cartularyMenuListAttribute]: place.kind }}
      data-testid={testId}
      id={id}
      ref={listRef}
      // A menu under its button takes the room there; one at the pointer
      // takes the window's (Design §12.6).
      room={
        place.kind === "trigger"
          ? { side: "below", anchor: returnFocus }
          : undefined
      }
      style={style}
      tabIndex={-1}
      onBlur={navigation.onOverlayBlur}
      // On the list, not on each item: a press on an unavailable item leaves
      // focus on the list, and its keys still move and close the menu.
      onKeyDown={navigation.onOverlayKeyDown}
    >
      {items.map((item, index) => {
        const descriptionId = `${id}-description-${index}`;
        const shared = {
          "aria-describedby":
            item.description === undefined ? undefined : descriptionId,
          disabled: item.enabled === false,
          "data-testid": item.testId,
          ref: navigation.registerItem(item.key),
          tabIndex: navigation.tabIndexFor(item.key),
          onClick: () => choose(item),
          onMouseDown: (event: MouseEvent) => event.preventDefault(),
        } as const;
        const marked = item.checked ?? item.on;
        return marked === undefined ? (
          <MenuItem key={item.key} role="menuitem" {...shared}>
            {item.glyph}
            {item.label}
          </MenuItem>
        ) : (
          <MenuItem
            aria-checked={marked}
            key={item.key}
            role={item.on === undefined ? "menuitemradio" : "menuitemcheckbox"}
            {...shared}
          >
            {item.glyph}
            {item.label}
          </MenuItem>
        );
      })}
      {/* Outside the items, so an item's text is its label alone. */}
      {items.map((item, index) =>
        item.description === undefined ? null : (
          <span hidden id={`${id}-description-${index}`} key={item.key}>
            {item.description}
          </span>
        ),
      )}
    </Menu>
  );
}

/** A quiet button that opens a menu under itself. */
export function MenuButton({
  icon,
  label,
  hideLabel = false,
  ariaLabel,
  menuLabel,
  items,
  testId,
  menuTestId,
  enabled = true,
  className,
  renderTrigger,
}: {
  /** The button's icon, drawn before its label. */
  readonly icon?: IconId;
  readonly label: string;
  /**
   * The button shows its menu mark alone. The label is then its accessible
   * name and its tooltip, as an icon-only control's is.
   */
  readonly hideLabel?: boolean;
  /** The button's accessible name when its label alone is ambiguous. */
  readonly ariaLabel?: string;
  /** The menu's accessible name; defaults to the button's label. */
  readonly menuLabel?: string;
  readonly items: readonly MenuEntry[];
  readonly testId?: StableTestId;
  readonly menuTestId?: StableTestId;
  readonly enabled?: boolean;
  /** A layout or status class for the button. */
  readonly className?: string;
  /**
   * Draws a trigger that is no command of a bar, such as a mark on a picture:
   * a native button that takes these properties.
   */
  readonly renderTrigger?: (trigger: MenuTriggerProps) => ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const id = useId();
  const usable = enabled && items.length > 0;
  const shown = open && usable;
  const navigation = useMenuNavigation(
    id,
    items,
    shown,
    () => setOpen(false),
    triggerRef,
  );
  const show = () => {
    navigation.prepareOpen(items[0]?.key ?? null);
    setOpen(true);
  };
  const trigger: MenuTriggerProps = {
    "aria-controls": shown ? id : undefined,
    disabled: !usable,
    "aria-expanded": shown,
    "aria-haspopup": "menu",
    "aria-label": ariaLabel ?? (hideLabel ? label : undefined),
    "data-testid": testId,
    ref: triggerRef,
    onClick: () => {
      if (shown) navigation.close({ restoreTriggerFocus: false });
      else show();
    },
    onKeyDown: (event: KeyboardEvent<HTMLElement>) => {
      if (!usable || event.key !== "ArrowDown" || shown) return;
      event.preventDefault();
      show();
    },
  };
  return (
    <span style={menuAnchorStyle}>
      {renderTrigger === undefined ? (
        <Button
          tone="quiet"
          className={className}
          title={hideLabel ? label : undefined}
          {...{ [cartularyMenuButtonAttribute]: "" }}
          {...trigger}
        >
          {icon === undefined ? null : <Icon id={icon} />}
          {hideLabel ? null : label}
        </Button>
      ) : (
        renderTrigger(trigger)
      )}
      {shown ? (
        <MenuList
          id={id}
          items={items}
          label={menuLabel ?? ariaLabel ?? label}
          navigation={navigation}
          place={{ kind: "trigger" }}
          returnFocus={triggerRef}
          testId={menuTestId}
        />
      ) : null}
    </span>
  );
}

/**
 * A context menu over `items`: `open` shows it at a point and Escape returns
 * focus to the element given, as a menu button's Escape returns to it.
 */
export function useContextMenu(
  label: string,
  items: readonly MenuEntry[],
  testId?: StableTestId,
): {
  readonly open: (
    at: { readonly x: number; readonly y: number },
    returnFocus: HTMLElement | null,
  ) => void;
  readonly menu: ReactNode;
} {
  const [place, setPlace] = useState<{
    readonly x: number;
    readonly y: number;
  } | null>(null);
  const returnRef = useRef<HTMLElement | null>(null);
  const id = useId();
  const shown = place !== null && items.length > 0;
  const navigation = useMenuNavigation(
    id,
    items,
    shown,
    () => setPlace(null),
    returnRef,
  );
  return {
    open: (at, returnFocus) => {
      returnRef.current = returnFocus;
      navigation.prepareOpen(items[0]?.key ?? null);
      setPlace(at);
    },
    menu:
      shown && place !== null ? (
        <MenuList
          id={id}
          items={items}
          label={label}
          navigation={navigation}
          place={{ kind: "point", x: place.x, y: place.y }}
          returnFocus={returnRef}
          testId={testId}
        />
      ) : null,
  };
}
