import { createContext, useContext, useLayoutEffect, useState } from "react";
import { revealWorkbookInspectorTarget } from "../inspector/presentation/workbookInspectorFieldReveal";

type Held = { readonly element: HTMLElement; readonly offset: number };

/**
 * Where the reader is in the inspector body. "top" shows the body from its
 * top. "placed" is a target that navigation or an owner put at a place and
 * asked to keep there. "focused" is the control focus last moved to within
 * the body. "reading" is the element a reader scroll left at the usable top.
 * Each later event replaces the earlier one, and an element that leaves the
 * body or loses its box ends its state.
 */
export type WorkbookInspectorReadingState =
  | { readonly kind: "none" }
  | { readonly kind: "top" }
  | (Held & { readonly kind: "placed" | "focused" | "reading" });

/**
 * The one owner of an inspector body's scroll position. Navigation, History
 * read continuity and focus reveal ask it to place, hold or reveal; only it,
 * and the field-reveal helper it calls, write the body's scroll position.
 * The body declares overflow-anchor: none, so the browser does not compete.
 */
export class WorkbookInspectorReadingPosition {
  readonly bodyRef: { current: HTMLDivElement | null } = { current: null };
  private current: WorkbookInspectorReadingState = { kind: "none" };
  // The position this owner wrote and has not yet seen in a scroll event.
  private expected: number | null = null;
  // The position at the last scroll event or owner write.
  private seen: number | null = null;
  private bodySize: DOMRect | null = null;
  // A reader scroll left the focused control out of view, so later resizes
  // leave it there instead of revealing it.
  private focusLeftBehind = false;
  private passive: (() => void) | null = null;

  get state() {
    return this.current;
  }

  /** Observes the body and its content, and returns the disconnect. */
  observe() {
    const body = this.bodyRef.current;
    if (!body || typeof ResizeObserver === "undefined") return () => {};
    this.seen = body.scrollTop;
    const resize = new ResizeObserver((entries) =>
      this.resized(entries.some((entry) => entry.target === body)),
    );
    resize.observe(body);
    // Content growth moves the reading position without resizing the body.
    for (const child of body.children) resize.observe(child);
    const content = new MutationObserver((records) => {
      for (const { target, addedNodes } of records)
        if (target === body)
          for (const node of addedNodes)
            if (node instanceof Element) resize.observe(node);
      this.changed();
    });
    content.observe(body, {
      attributes: true,
      characterData: true,
      childList: true,
      subtree: true,
    });
    return () => {
      resize.disconnect();
      content.disconnect();
      this.bodySize = null;
    };
  }

  /** Called after each reader scroll and each resize that leaves focus behind. */
  onPassive(listener: () => void) {
    this.passive = listener;
    return () => {
      if (this.passive === listener) this.passive = null;
    };
  }

  /** Forgets the reading position for a new subject or admitted section set. */
  reset() {
    this.current = { kind: "none" };
    this.focusLeftBehind = false;
  }

  /**
   * Places an element at the usable body top, as far as the scroll range
   * allows, and keeps it there. Returns the element, or null without a body.
   */
  place(element: HTMLElement) {
    const body = this.bodyRef.current;
    if (!body?.contains(element)) return null;
    this.alignTop(body, element);
    this.current = { kind: "placed", element, offset: offset(body, element) };
    this.focusLeftBehind = false;
    return element;
  }

  /** Shows the body from its top, which content arriving above cannot move. */
  showTop() {
    const body = this.bodyRef.current;
    if (!body) return;
    this.write(body, 0);
    this.current = { kind: "top" };
    this.focusLeftBehind = false;
  }

  /** Keeps an element where it is now, as a placement. */
  hold(element: HTMLElement) {
    const body = this.bodyRef.current;
    if (!body?.contains(element)) return;
    this.current = { kind: "placed", element, offset: offset(body, element) };
  }

  /** Marks the body top as the reading position when the body shows it. */
  holdTop() {
    if (this.bodyRef.current?.scrollTop === 0) this.current = { kind: "top" };
  }

  /**
   * Aligns an owner's element with the usable top without making it a
   * placement. The owner's focus on it then makes it the reading position.
   */
  reveal(element: HTMLElement) {
    const body = this.bodyRef.current;
    this.current = { kind: "none" };
    if (body?.contains(element)) this.alignTop(body, element);
  }

  /** Keeps a focused control and its focus ring fully visible. */
  revealFocus(target: HTMLElement) {
    const body = this.bodyRef.current;
    if (!body?.contains(target)) return;
    const { scrollTop, scrollLeft } = body;
    revealWorkbookInspectorTarget(body, target);
    if (scrollTop !== body.scrollTop || scrollLeft !== body.scrollLeft) {
      this.expected = body.scrollTop;
      this.seen = body.scrollTop;
    }
    this.rebase(body);
  }

  /**
   * Focus moving within the body makes the focused control the position. A
   * field editor keeps its own control, caret and context in view, so focus
   * entering one leaves the body to it.
   */
  observeFocus(target: EventTarget) {
    const body = this.bodyRef.current;
    this.focusLeftBehind = false;
    if (
      !body ||
      !(target instanceof HTMLElement) ||
      target === body ||
      !body.contains(target)
    )
      return;
    // Focus is the more recent of the two when the body moved and that
    // movement's scroll event is still to come, so the event does not decide.
    if (body.scrollTop !== this.seen) {
      this.expected = body.scrollTop;
      this.seen = body.scrollTop;
    }
    this.current = editorFocused(body)
      ? { kind: "none" }
      : { kind: "focused", element: target, offset: offset(body, target) };
  }

  /**
   * Classifies a scroll event. Returns true for a reader scroll, which makes
   * the element at the usable top the reading position. Owner writes and
   * clamps to a changed body size are not the reader's.
   */
  observeScroll() {
    const body = this.bodyRef.current;
    if (!body) return false;
    const position = body.scrollTop;
    const own = this.expected === position;
    this.expected = null;
    this.seen = position;
    if (own) return false;
    const bounds = body.getBoundingClientRect();
    const size = this.bodySize;
    if (size && (size.width !== bounds.width || size.height !== bounds.height))
      return false;
    // A field editor keeps its own control in view and scrolls the body for
    // it, so while one holds focus this owner keeps nothing.
    const reached = editorFocused(body) ? null : elementAtUsableTop(body);
    this.current = reached
      ? { kind: "reading", element: reached, offset: offset(body, reached) }
      : { kind: "none" };
    // PageDown, wheel and touch scrolling leave focus behind.
    const focused = focusedDestination(body)?.getBoundingClientRect();
    this.focusLeftBehind =
      !focused || focused.bottom <= bounds.top || focused.top >= bounds.bottom;
    this.passive?.();
    return true;
  }

  /** Restores the reading position after content changed synchronously. */
  settle() {
    const body = this.bodyRef.current;
    if (body?.isConnected) this.keep(body);
  }

  // A content change moves what follows it as soon as it commits, and its
  // resize notification waits for the next frame. A pointer released in
  // between meets another control where the reader pressed one, so the
  // position is restored in the turn of the change. A body movement not yet
  // reported may be the reader's; its scroll event decides first.
  private changed() {
    const body = this.bodyRef.current;
    const held = this.current.kind !== "none" && this.current.kind !== "top";
    if (held && body?.isConnected && body.scrollTop === this.seen)
      this.keep(body);
  }

  private resized(bodyResized: boolean) {
    const body = this.bodyRef.current;
    if (!body?.isConnected) return;
    this.keep(body);
    if (!bodyResized) return;
    this.bodySize = body.getBoundingClientRect();
    // A browser clamp can arrive on either side of this callback. One that
    // already moved the body has its scroll event still to come.
    if (body.scrollTop !== this.seen) this.expected = body.scrollTop;
    if (this.focusLeftBehind) {
      this.passive?.();
      return;
    }
    const target = focusedDestination(body);
    if (!target) return;
    // A heading alone at the lower edge hides the value or Add input. Keep
    // the group together when possible, without realigning a group that
    // already fits or overriding a deliberate scroll.
    if (target.hasAttribute("data-inspector-collection-heading")) {
      const group = target.parentElement?.getBoundingClientRect();
      const bounds = this.bodySize;
      const reasonTop = collectionReason(body, target)?.getBoundingClientRect()
        .top;
      if (
        group &&
        ((reasonTop ?? group.top) < bounds.top || group.bottom > bounds.bottom)
      )
        this.alignTop(body, target);
    }
    this.revealFocus(target);
  }

  // Moves the body by the drift of the held element since it was recorded.
  private keep(body: HTMLElement) {
    const state = this.current;
    if (state.kind === "none" || state.kind === "top") return;
    if (!body.contains(state.element) || boxless(state.element)) {
      this.current = { kind: "none" };
      return;
    }
    const drift = offset(body, state.element) - state.offset;
    if (Math.abs(drift) >= 0.5) this.write(body, body.scrollTop + drift);
  }

  // Records the held element's place again after an intended move.
  private rebase(body: HTMLElement) {
    const state = this.current;
    if (state.kind === "none" || state.kind === "top") return;
    this.current = { ...state, offset: offset(body, state.element) };
  }

  private alignTop(body: HTMLElement, element: HTMLElement) {
    this.write(
      body,
      body.scrollTop +
        offset(body, element) -
        collectionReasonInset(body, element),
    );
  }

  private write(body: HTMLElement, top: number) {
    const before = body.scrollTop;
    body.scrollTop = Math.max(
      0,
      Math.min(body.scrollHeight - body.clientHeight, top),
    );
    // Only a write that moved the body has a scroll event to recognize.
    if (body.scrollTop !== before) this.expected = body.scrollTop;
    this.seen = body.scrollTop;
  }
}

export const WorkbookInspectorReadingPositionContext =
  createContext<WorkbookInspectorReadingPosition | null>(null);

/** The reading position of the inspector body that contains the caller. */
export function useWorkbookInspectorReadingPositionOwner() {
  return useContext(WorkbookInspectorReadingPositionContext);
}

export function useWorkbookInspectorReadingPosition(scope: string) {
  const [owner] = useState(() => new WorkbookInspectorReadingPosition());
  // biome-ignore lint/correctness/useExhaustiveDependencies: A subject boundary re-baselines the observed content and body size.
  useLayoutEffect(() => owner.observe(), [owner, scope]);
  return owner;
}

// An element's place below the body top in CSS pixels, at any zoom.
function offset(body: HTMLElement, element: HTMLElement) {
  const bounds = body.getBoundingClientRect();
  return (element.getBoundingClientRect().top - bounds.top) / scale(body);
}

function scale(body: HTMLElement) {
  const height = body.getBoundingClientRect().height;
  const ratio = body.offsetHeight > 0 ? height / body.offsetHeight : 1;
  return ratio || 1;
}

function boxless(element: HTMLElement) {
  const { width, height } = element.getBoundingClientRect();
  return width === 0 && height === 0;
}

// The innermost element with a box that reaches the usable body top: the one
// spanning it, or else the first below it.
function elementAtUsableTop(body: HTMLElement) {
  const padding = Number.parseFloat(
    getComputedStyle(body).scrollPaddingBlockStart,
  );
  const line = body.getBoundingClientRect().top + (padding || 0) * scale(body);
  let reached: HTMLElement | null = null;
  let container: Element = body;
  for (;;) {
    let next: HTMLElement | null = null;
    for (const child of container.children) {
      if (!(child instanceof HTMLElement) || boxless(child)) continue;
      if (child.getBoundingClientRect().bottom > line) {
        next = child;
        break;
      }
    }
    if (!next) return reached;
    reached = next;
    if (next.getBoundingClientRect().top >= line) return reached;
    container = next;
  }
}

function collectionReason(body: HTMLElement, target: HTMLElement) {
  const id = target.getAttribute("aria-describedby");
  const reason = id && target.ownerDocument.getElementById(id);
  return reason && body.contains(reason) ? reason : null;
}

// The one access explanation moves just above the focused collection.
// Reserve its row in CSS pixels before focus, independent of preceding groups.
function collectionReasonInset(body: HTMLElement, target: HTMLElement) {
  if (!target.hasAttribute("data-inspector-collection-heading")) return 0;
  const reason = collectionReason(body, target);
  if (!reason?.parentElement) return 0;
  const gap = Number.parseFloat(getComputedStyle(reason.parentElement).rowGap);
  const padding = Number.parseFloat(
    getComputedStyle(body).scrollPaddingBlockStart,
  );
  return reason.offsetHeight + (gap || 0) + (padding || 0);
}

// Field editors own caret, context and recovery disclosure positioning.
function editorFocused(body: HTMLElement) {
  const target = body.ownerDocument.activeElement;
  return (
    target instanceof HTMLElement &&
    body.contains(target) &&
    target.closest("[data-inspector-editor-field]") !== null
  );
}

function focusedDestination(body: HTMLElement) {
  const target = body.ownerDocument.activeElement;
  return target instanceof HTMLElement &&
    body.contains(target) &&
    target.matches(
      "button, summary, a[href], [data-inspector-section-heading], [data-inspector-collection-heading]",
    ) &&
    !target.closest("[data-inspector-editor-field]")
    ? target
    : null;
}
