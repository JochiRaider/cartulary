/**
 * Newer user intent, to which a pending focus continuation yields (Core 03).
 * Only input events count. Scroll events do not: the inspector's reading
 * position, browser clamps and focus reveals scroll without the user, and the
 * user's own scrolling arrives first as wheel, touch, key or pointer input.
 */
const workbookUserIntentEvents = [
  "focusin",
  "keydown",
  "pointerdown",
  "input",
  "wheel",
  "touchstart",
] as const;

/** Listens in the capture phase for newer user intent; returns the cleanup. */
export function listenForWorkbookUserIntent(listener: (event: Event) => void) {
  for (const type of workbookUserIntentEvents)
    document.addEventListener(type, listener, true);
  return () => {
    for (const type of workbookUserIntentEvents)
      document.removeEventListener(type, listener, true);
  };
}
