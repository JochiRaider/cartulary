export function isInteractiveCellActionTarget(target: EventTarget): boolean {
  return (
    target instanceof Element &&
    target.closest(
      "button, a, input, select, textarea, [role='button'], [role='checkbox'], [role='link'], [contenteditable], [data-grid-editor-interaction], [data-grid-prevent-cell-edit='true']",
    ) !== null
  );
}

/** Shift reverses departure; Alt, Ctrl and Meta do not create grid commands. */
export function gridEditorDepartureChord(event: {
  readonly key: string;
  readonly altKey?: boolean | undefined;
  readonly ctrlKey?: boolean | undefined;
  readonly metaKey?: boolean | undefined;
}): "Enter" | "Tab" | null {
  if (event.altKey || event.ctrlKey || event.metaKey) return null;
  return event.key === "Enter" || event.key === "Tab" ? event.key : null;
}

/**
 * Alt+Enter enters a line break in a multiline editor and leaves the editor
 * open. A browser need not give the chord a meaning, so the editor asks for the
 * line break through the browser's own text entry: the control reports it as
 * input, and Undo takes it back. Answers whether the chord was a line break's.
 */
export function enterEditorLineBreak(event: {
  readonly target: EventTarget;
  readonly key: string;
  readonly altKey: boolean;
  readonly ctrlKey: boolean;
  readonly metaKey: boolean;
  readonly shiftKey: boolean;
  preventDefault(): void;
}): boolean {
  if (
    event.key !== "Enter" ||
    !event.altKey ||
    event.ctrlKey ||
    event.metaKey ||
    event.shiftKey ||
    !(event.target instanceof HTMLTextAreaElement)
  )
    return false;
  event.preventDefault();
  event.target.ownerDocument.execCommand("insertText", false, "\n");
  return true;
}

/** Browser option interaction takes priority over grid departure. */
export function nativeEditorOwnsKey(event: {
  readonly target: EventTarget;
  readonly key: string;
}): boolean {
  if (!(event.target instanceof HTMLSelectElement)) return false;
  if (
    event.key === "Enter" ||
    event.key.startsWith("Arrow") ||
    event.key === " "
  )
    return true;
  return (
    event.key === "Escape" &&
    typeof CSS !== "undefined" &&
    CSS.supports?.("selector(select:open)") === true &&
    event.target.matches(":open")
  );
}

export function isGridFillHandleTarget(target: EventTarget): boolean {
  return (
    target instanceof Element &&
    target.closest(".rdg-cell-drag-handle") !== null
  );
}

export function visibleGridPageSize(
  gridElement: HTMLDivElement | null,
  rowHeight: number,
): number {
  if (gridElement === null || rowHeight <= 0) return 1;
  return Math.max(1, Math.floor(gridElement.clientHeight / rowHeight) - 2);
}

export function focusAdjacentOutsideGrid(
  gridElement: HTMLDivElement | null,
  backwards: boolean,
): boolean {
  if (gridElement === null) return false;
  const focusable = Array.from(
    document.querySelectorAll<HTMLElement>(
      "a[href], button, input, select, textarea, [tabindex]",
    ),
  ).filter(
    (element) =>
      !element.hasAttribute("disabled") &&
      element.getAttribute("aria-hidden") !== "true" &&
      element.tabIndex >= 0,
  );
  const gridIndexes = focusable.flatMap((element, index) =>
    element === gridElement || gridElement.contains(element) ? [index] : [],
  );
  if (gridIndexes.length === 0) return false;
  const targetIndex = backwards
    ? Math.min(...gridIndexes) - 1
    : Math.max(...gridIndexes) + 1;
  const target = focusable[targetIndex];
  if (target === undefined) {
    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur();
    }
    return !gridElement.contains(document.activeElement);
  }
  target.focus();
  return document.activeElement === target;
}

/** Capture a native Tab destination before asynchronous source settlement. */
export function adjacentTabStop(
  source: HTMLElement,
  backwards: boolean,
): HTMLElement | null {
  const elements = [
    ...document.querySelectorAll<HTMLElement>(
      "a[href], button, input, select, textarea, [tabindex]",
    ),
  ]
    .filter(
      (element) =>
        element.tabIndex >= 0 &&
        !element.hasAttribute("disabled") &&
        !element.closest('[hidden], [inert], [aria-hidden="true"]') &&
        element.getClientRects().length > 0,
    )
    .sort(
      (a, b) =>
        (a.tabIndex > 0 ? a.tabIndex : Infinity) -
        (b.tabIndex > 0 ? b.tabIndex : Infinity),
    );
  const index = elements.indexOf(source);
  return index < 0 ? null : (elements[index + (backwards ? -1 : 1)] ?? null);
}
