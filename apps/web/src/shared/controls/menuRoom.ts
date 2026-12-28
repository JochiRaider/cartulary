import { type RefObject, useCallback, useLayoutEffect, useState } from "react";

/** The block edges of a scrolling menu where content is cut off. */
export type MenuScrollCut = {
  readonly start: boolean;
  readonly end: boolean;
};

const uncut: MenuScrollCut = { start: false, end: false };

/**
 * Which block edges of a menu's surface cut its content. The surface is the
 * element that scrolls, and it is mounted while its menu is open. It is read
 * on every render of the surface, when it scrolls and when its box changes
 * size, so a menu whose content grows is read again.
 */
export function useMenuScrollCut(
  menu: RefObject<HTMLElement | null>,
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
    const element = menu.current;
    if (element === null) return;
    element.addEventListener("scroll", read, { passive: true });
    const observer = new ResizeObserver(read);
    observer.observe(element);
    return () => {
      element.removeEventListener("scroll", read);
      observer.disconnect();
    };
  }, [menu, read]);
  return cut;
}

/**
 * Where a menu's owner places its surface: on which side of the control it
 * opens from, which is `anchor`.
 */
export type MenuRoom = {
  readonly side: "above" | "below";
  readonly anchor: RefObject<HTMLElement | null>;
};

/**
 * The most block size, in layout pixels, of a menu's surface that its owner
 * places above or below a control: the room from the surface's edge at that
 * control to the nearest edge that would cut it, which is the edge of the
 * window or of an ancestor that clips. The surface keeps the gap it has to
 * its control from that edge too. Null without a place, and until the surface
 * has been measured.
 */
export function useMenuRoom(
  menu: RefObject<HTMLElement | null>,
  side: MenuRoom["side"] | undefined,
  anchor: MenuRoom["anchor"] | undefined,
): number | null {
  const [room, setRoom] = useState<number | null>(null);
  useLayoutEffect(() => {
    const element = menu.current;
    const control = anchor?.current ?? null;
    if (element === null || control === null || side === undefined) {
      setRoom(null);
      return;
    }
    const measure = () => {
      const box = element.getBoundingClientRect();
      const from = control.getBoundingClientRect();
      // Rects include CSS zoom; a block size is set in layout pixels.
      const scale =
        element.offsetWidth > 0 && box.width > 0
          ? box.width / element.offsetWidth
          : 1;
      const viewport = window.visualViewport;
      let top = viewport?.offsetTop ?? 0;
      let bottom = top + (viewport?.height ?? window.innerHeight);
      for (
        let ancestor = element.offsetParent;
        ancestor !== null;
        ancestor = ancestor.parentElement
      )
        if (getComputedStyle(ancestor).overflowY !== "visible") {
          const clip = ancestor.getBoundingClientRect();
          top = Math.max(top, clip.top);
          bottom = Math.min(bottom, clip.bottom);
        }
      // The surface's edge at its control stays where its owner put it, so
      // the room does not depend on the size it is given.
      const size =
        side === "above"
          ? box.bottom - top - Math.max(0, from.top - box.bottom)
          : bottom - box.top - Math.max(0, box.top - from.bottom);
      setRoom(Math.max(0, Math.floor(size / scale)));
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(document.documentElement);
    observer.observe(control);
    window.addEventListener("resize", measure);
    window.visualViewport?.addEventListener("resize", measure);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", measure);
      window.visualViewport?.removeEventListener("resize", measure);
    };
  }, [menu, side, anchor]);
  return room;
}

/**
 * Keeps the entry that takes focus inside the box of a menu's surface, by
 * scrolling the surface alone. The menu's entries take focus without
 * scrolling, because a browser's own scroll into view may also move what the
 * menu lies over.
 */
export function useMenuFocusInView(menu: RefObject<HTMLElement | null>): void {
  useLayoutEffect(() => {
    const element = menu.current;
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
  }, [menu]);
}
