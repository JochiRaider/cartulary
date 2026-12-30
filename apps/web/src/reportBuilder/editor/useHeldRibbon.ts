import { useLayoutEffect, useRef } from "react";

/**
 * Keeps the ribbon's room as it was while `held` (Design §13.2: starting to
 * edit a text block moves no character on the slide). The tools it then shows
 * change with the caret; a row of them more than the room holds lies over the
 * top of the region below, and one row fewer leaves room free. A window that
 * changes its size lays the slide out again, and the ribbon with it.
 */
export function useHeldRibbon(toolSlot: HTMLElement | null, held: boolean) {
  const height = useRef(0);
  useLayoutEffect(() => {
    const room = toolSlot?.closest<HTMLElement>(".rb-ribbon-room");
    if (room && !held) height.current = room.offsetHeight;
  });
  useLayoutEffect(() => {
    const room = toolSlot?.closest<HTMLElement>(".rb-ribbon-room");
    if (!room || !held || height.current === 0) return;
    room.style.blockSize = `${height.current}px`;
    const release = () => room.style.removeProperty("block-size");
    window.addEventListener("resize", release);
    return () => {
      window.removeEventListener("resize", release);
      release();
    };
  }, [toolSlot, held]);
}
