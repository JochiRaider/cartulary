import {
  type CSSProperties,
  type RefObject,
  useCallback,
  useLayoutEffect,
  useState,
} from "react";

/** The block edges of a scrolling menu where content is cut off. */
export type MenuScrollCut = {
  readonly start: boolean;
  readonly end: boolean;
};

const uncut: MenuScrollCut = { start: false, end: false };

/**
 * Which block edges of an open menu cut its content. The menu is the element
 * that scrolls. It is read on every render of its owner, when it scrolls and
 * when its box changes size, so a menu whose content grows is read again.
 */
export function useMenuScrollCut(
  menu: RefObject<HTMLElement | null>,
  open: boolean,
): MenuScrollCut {
  const [cut, setCut] = useState(uncut);
  // Sets state only when an edge changes, so scrolling renders nothing else.
  const read = useCallback(() => {
    const element = menu.current;
    const next =
      element === null
        ? uncut
        : {
            start: element.scrollTop > 1,
            end:
              element.scrollTop + element.clientHeight <
              element.scrollHeight - 1,
          };
    setCut((current) =>
      current.start === next.start && current.end === next.end ? current : next,
    );
  }, [menu]);
  useLayoutEffect(read);
  useLayoutEffect(() => {
    const element = open ? menu.current : null;
    if (element === null) return;
    element.addEventListener("scroll", read, { passive: true });
    const observer = new ResizeObserver(read);
    observer.observe(element);
    return () => {
      element.removeEventListener("scroll", read);
      observer.disconnect();
    };
  }, [menu, open, read]);
  return cut;
}

const cue = "color-mix(in srgb, var(--ct-colors-ink) 45%, transparent)";

/**
 * The shadow of a menu that may scroll, and the attributes that say which
 * edges cut content. A cut edge gets a band inside the menu's box, beside the
 * menu's own elevation. The band stays at the edge while the entries scroll
 * and leaves the surface colour as it is, so the text on it keeps its
 * contrast. A menu that shows all of its content draws none.
 */
export function menuSurface(
  cut: MenuScrollCut,
  elevation: string,
): {
  readonly "data-cut-end": "" | undefined;
  readonly "data-cut-start": "" | undefined;
  readonly style: Pick<CSSProperties, "boxShadow">;
} {
  const band = (offset: string) => `inset 0 ${offset} 0.6rem -0.5rem ${cue}`;
  return {
    "data-cut-end": cut.end ? "" : undefined,
    "data-cut-start": cut.start ? "" : undefined,
    style: {
      boxShadow: [
        ...(cut.start ? [band("0.7rem")] : []),
        ...(cut.end ? [band("-0.7rem")] : []),
        elevation,
      ].join(", "),
    },
  };
}

/**
 * The most block size, in layout pixels, of an open menu that is placed above
 * its trigger: the room from the menu's lower edge up to the nearest edge
 * that would cut it, which is the top of the window or of an ancestor that
 * clips. The menu keeps the gap it has to its trigger from that edge too.
 * Null until the open menu has been measured.
 */
export function useMenuRoomAbove(
  menu: RefObject<HTMLElement | null>,
  trigger: RefObject<HTMLElement | null>,
  open: boolean,
): number | null {
  const [room, setRoom] = useState<number | null>(null);
  useLayoutEffect(() => {
    const element = open ? menu.current : null;
    const anchor = trigger.current;
    if (element === null || anchor === null) {
      setRoom(null);
      return;
    }
    const measure = () => {
      const box = element.getBoundingClientRect();
      // Rects include CSS zoom; a block size is set in layout pixels.
      const scale =
        element.offsetWidth > 0 && box.width > 0
          ? box.width / element.offsetWidth
          : 1;
      let top = window.visualViewport?.offsetTop ?? 0;
      for (
        let ancestor = element.offsetParent;
        ancestor !== null;
        ancestor = ancestor.parentElement
      )
        if (getComputedStyle(ancestor).overflowY !== "visible")
          top = Math.max(top, ancestor.getBoundingClientRect().top);
      const gap = Math.max(0, anchor.getBoundingClientRect().top - box.bottom);
      setRoom(Math.max(0, Math.floor((box.bottom - top - gap) / scale)));
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(document.documentElement);
    observer.observe(anchor);
    window.addEventListener("resize", measure);
    window.visualViewport?.addEventListener("resize", measure);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", measure);
      window.visualViewport?.removeEventListener("resize", measure);
    };
  }, [menu, open, trigger]);
  return room;
}

/**
 * Keeps the entry that takes focus inside an open menu's box, by scrolling
 * the menu alone. The menu's entries take focus without scrolling, because a
 * browser's own scroll into view may also move what the menu lies over.
 */
export function useMenuFocusInView(
  menu: RefObject<HTMLElement | null>,
  open: boolean,
): void {
  useLayoutEffect(() => {
    const element = open ? menu.current : null;
    if (element === null) return;
    const reveal = () => {
      const active = document.activeElement;
      if (
        !(active instanceof HTMLElement) ||
        active === element ||
        !element.contains(active)
      )
        return;
      // The first and the last entry have nothing beyond them to reach, so
      // they show the menu's own start and end with them.
      const entries = element.querySelectorAll('[role^="menuitem"]');
      if (active === entries[0]) {
        element.scrollTop = 0;
        return;
      }
      if (active === entries[entries.length - 1]) {
        element.scrollTop = element.scrollHeight;
        return;
      }
      const box = element.getBoundingClientRect();
      const entry = active.getBoundingClientRect();
      // Rects include CSS zoom; a scroll offset is in layout pixels.
      const scale =
        element.offsetWidth > 0 && box.width > 0
          ? box.width / element.offsetWidth
          : 1;
      const padding =
        (Number.parseFloat(getComputedStyle(element).paddingTop) || 0) * scale;
      if (entry.top < box.top + padding)
        element.scrollTop -= (box.top + padding - entry.top) / scale;
      else if (entry.bottom > box.bottom - padding)
        element.scrollTop += (entry.bottom - box.bottom + padding) / scale;
    };
    reveal();
    element.addEventListener("focusin", reveal);
    return () => element.removeEventListener("focusin", reveal);
  }, [menu, open]);
}
