// The builder's menus (Design §13.2): a menu button in the ribbon, and the
// same items as a context menu at the pointer or under a focused element.
// Keyboard behavior comes from the shell's overlay navigation: arrows, Home
// and End move, Escape closes and returns focus (Design §8.5), Tab leaves.
// An item that cannot act now stays listed and is announced as unavailable
// (Design §13.2); the arrows pass over it, as over any unavailable control
// that does not hold focus (Design §12.2).

import type { StableTestId } from "@cartulary/ui-contracts";
import {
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
  Button,
  Menu,
  MenuItem as MenuItemControl,
  type MenuSurfaceStyle,
  PicturePart,
} from "../shared/controls/controls";
import { Icon, type IconId } from "../shared/controls/icons";
import {
  type RegisteredOverlayNavigation,
  useRegisteredOverlayNavigation,
} from "../shared/useRegisteredOverlayNavigation";

/**
 * Where a chosen item's menu was, for a menu that follows it: the point it
 * showed at, and where its Escape would have returned focus.
 */
export interface MenuOrigin {
  readonly at: { readonly x: number; readonly y: number };
  readonly returnFocus: HTMLElement | null;
}

export interface MenuItem {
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

/** Where an open menu shows: under its trigger, or at a point. */
type MenuPlace =
  | { readonly kind: "trigger" }
  | { readonly kind: "point"; readonly x: number; readonly y: number };

type Navigation = RegisteredOverlayNavigation<string>;

function useMenuNavigation(
  id: string,
  items: readonly MenuItem[],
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
  readonly items: readonly MenuItem[];
  readonly place: MenuPlace;
  readonly testId?: StableTestId | undefined;
  readonly navigation: Navigation;
  /** Where Escape returns focus: the trigger, or the context menu's element. */
  readonly returnFocus: RefObject<HTMLElement | null>;
}) {
  const listRef = useRef<HTMLDivElement>(null);
  // A menu at the pointer stays inside the window.
  const [style, setStyle] = useState<MenuSurfaceStyle | undefined>(
    place.kind === "point"
      ? { position: "fixed", left: place.x, top: place.y }
      : undefined,
  );
  useLayoutEffect(() => {
    if (place.kind !== "point") return;
    const list = listRef.current;
    if (!list) return;
    const { width, height } = list.getBoundingClientRect();
    setStyle({
      position: "fixed",
      left: Math.max(0, Math.min(place.x, innerWidth - width)),
      top: Math.max(0, Math.min(place.y, innerHeight - height)),
    });
  }, [place]);
  const choose = (item: MenuItem) => {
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
      className={`rb-menu${place.kind === "point" ? " rb-menu--point" : ""}`}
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
          className: "rb-menu-item",
          "data-testid": item.testId,
          ref: navigation.registerItem(item.key),
          tabIndex: navigation.tabIndexFor(item.key),
          onClick: () => choose(item),
          onMouseDown: (event: MouseEvent) => event.preventDefault(),
        } as const;
        const marked = item.checked ?? item.on;
        return marked === undefined ? (
          <MenuItemControl key={item.key} role="menuitem" {...shared}>
            {item.glyph}
            {item.label}
          </MenuItemControl>
        ) : (
          <MenuItemControl
            aria-checked={marked}
            key={item.key}
            role={item.on === undefined ? "menuitemradio" : "menuitemcheckbox"}
            {...shared}
          >
            {item.glyph}
            {item.label}
          </MenuItemControl>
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

/** A ribbon button that opens a menu under itself. */
export function MenuButton({
  icon,
  label,
  ariaLabel,
  menuLabel,
  items,
  testId,
  menuTestId,
  enabled = true,
  className,
  markerClassName,
}: {
  /** A ribbon button's icon, drawn before its label. A marker has none. */
  readonly icon?: IconId;
  readonly label: string;
  /** The button's accessible name when its label alone is ambiguous. */
  readonly ariaLabel?: string;
  /** The menu's accessible name; defaults to the button's label. */
  readonly menuLabel?: string;
  readonly items: readonly MenuItem[];
  readonly testId?: StableTestId;
  readonly menuTestId?: StableTestId;
  readonly enabled?: boolean;
  /** A layout or status class for the ribbon button. */
  readonly className?: string;
  /**
   * The class of a trigger that is not a ribbon button, such as a marker on
   * the slide. It is a plain button and not on the control layer.
   */
  readonly markerClassName?: string;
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
  const trigger = {
    "aria-controls": shown ? id : undefined,
    disabled: !usable,
    "aria-expanded": shown,
    "aria-haspopup": "menu",
    "aria-label": ariaLabel,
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
  } as const;
  return (
    <span className="rb-menu-anchor">
      {markerClassName === undefined ? (
        <Button
          tone="quiet"
          className={
            className ? `rb-menu-button ${className}` : "rb-menu-button"
          }
          {...trigger}
        >
          {icon === undefined ? null : <Icon id={icon} />}
          {label}
        </Button>
      ) : (
        <PicturePart className={markerClassName} kind="marker" {...trigger}>
          {label}
        </PicturePart>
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
  items: readonly MenuItem[],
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
