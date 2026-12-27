import { createContext, useContext, useLayoutEffect, useState } from "react";
import { revealWorkbookInspectorTarget } from "../inspector/presentation/workbookInspectorFieldReveal";

// A scrollport between a held element and the body, and the place its
// content gives the element, or the scrollport inside it that holds the
// element.
type Nested = {
  readonly port: HTMLElement;
  readonly inner: HTMLElement;
  readonly offset: number;
};

// A held element, the place content gives it below the body top, and its
// place in each scrollport between it and the body, innermost first.
type Held = {
  readonly element: HTMLElement;
  readonly offset: number;
  readonly nested: readonly Nested[];
};

/**
 * Where the reader is in the inspector body. "top" shows the body from its
 * top. "placed" is a target that navigation or an owner put at a place and
 * asked to keep there. "focused" is the control focus last moved to within
 * the body. "reading" is the element a reader scroll left at the usable top.
 * Each later event replaces the earlier one, and an element that leaves the
 * body or loses its box ends its state. A held element's place is the one
 * content gives it, so a scrollport inside the body that scrolls its own
 * content moves the element and not its place. Content that arrives inside
 * such a scrollport is taken by that scrollport, so the element stays in its
 * view and the body does not move for it.
 *
 * A press is not one of these states. While it lasts, the pressed element
 * keeps its place ahead of the state, so the release meets what was pressed.
 */
type WorkbookInspectorReadingState =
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
  // The element under a press that has not ended, and its place.
  private pressed: Held | null = null;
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
    // The window's capture phase is where a press is first heard. Work that a
    // later listener of the same event starts can commit content before the
    // press moves focus, so the press is recorded ahead of those listeners.
    const press = (event: Event) => this.observePress(event.target);
    const release = () => this.endPress();
    window.addEventListener("pointerdown", press, true);
    window.addEventListener("pointerup", release, true);
    window.addEventListener("pointercancel", release, true);
    return () => {
      resize.disconnect();
      content.disconnect();
      window.removeEventListener("pointerdown", press, true);
      window.removeEventListener("pointerup", release, true);
      window.removeEventListener("pointercancel", release, true);
      this.bodySize = null;
      this.pressed = null;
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
    this.pressed = null;
  }

  /**
   * Places an element at the usable body top, as far as the scroll range
   * allows, and keeps it there. Returns the element, or null without a body.
   */
  place(element: HTMLElement) {
    const body = this.bodyRef.current;
    if (!body?.contains(element)) return null;
    this.pressed = null;
    this.alignTop(body, element);
    this.current = { kind: "placed", ...heldAt(body, element) };
    this.focusLeftBehind = false;
    return element;
  }

  /** Shows the body from its top, which content arriving above cannot move. */
  showTop() {
    const body = this.bodyRef.current;
    if (!body) return;
    this.pressed = null;
    this.write(body, 0);
    this.current = { kind: "top" };
    this.focusLeftBehind = false;
  }

  /** Keeps an element where it is now, as a placement. */
  hold(element: HTMLElement) {
    const body = this.bodyRef.current;
    if (!body?.contains(element)) return;
    this.current = { kind: "placed", ...heldAt(body, element) };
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
    this.pressed = null;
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
    this.supersedeScroll(body);
    // The focused control takes over from the press that focused it.
    this.pressed = null;
    this.current = editorFocused(body)
      ? { kind: "none" }
      : { kind: "focused", ...heldAt(body, target) };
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
    this.pressed = null;
    // A field editor keeps its own control in view and scrolls the body for
    // it, so while one holds focus this owner keeps nothing.
    const reached = editorFocused(body) ? null : elementAtUsableTop(body);
    this.current = reached
      ? { kind: "reading", ...heldAt(body, reached) }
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
    const held =
      this.pressed !== null ||
      (this.current.kind !== "none" && this.current.kind !== "top");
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

  /**
   * A press on an element in the body keeps that element where it is until
   * the press ends: at its release, when focus moves within the body, at a
   * reader scroll or at a placement. A field editor keeps its own controls
   * in view, so a press inside one is left to it.
   */
  private observePress(target: EventTarget | null) {
    this.endPress();
    const body = this.bodyRef.current;
    const element = pressedElement(target);
    if (
      !body ||
      !element ||
      element === body ||
      !body.contains(element) ||
      element.closest("[data-inspector-editor-field]") !== null
    )
      return;
    this.supersedeScroll(body);
    this.pressed = heldAt(body, element);
  }

  // The body stays where the press left it, so the state holds from there.
  private endPress() {
    if (!this.pressed) return;
    this.pressed = null;
    const body = this.bodyRef.current;
    if (body) this.rebase(body);
  }

  // A press or a focus move is more recent than a body movement whose scroll
  // event is still to come, so that event does not decide.
  private supersedeScroll(body: HTMLElement) {
    if (body.scrollTop === this.seen) return;
    this.expected = body.scrollTop;
    this.seen = body.scrollTop;
  }

  // Moves the body by the drift of the held element since it was recorded.
  private keep(body: HTMLElement) {
    const pressed = this.pressed;
    if (
      pressed &&
      body.contains(pressed.element) &&
      !boxless(pressed.element)
    ) {
      this.pressed = this.restore(body, pressed);
      return;
    }
    this.endPress();
    const state = this.current;
    if (state.kind === "none" || state.kind === "top") return;
    if (!body.contains(state.element) || boxless(state.element)) {
      this.current = { kind: "none" };
      return;
    }
    this.current = { ...state, ...this.restore(body, state) };
  }

  // Undoes the drift of a held element since it was recorded, and returns
  // its record as it then stands. Each nested scrollport first scrolls by
  // what arrived in it above the element. The body's place for the element
  // counts those scroll offsets, so it moves with them, and the body scrolls
  // only by what they could not take.
  private restore(body: HTMLElement, held: Held): Held {
    let taken = 0;
    for (const { port, inner, offset } of held.nested) {
      if (!port.contains(inner) || boxless(port)) continue;
      const drift = placeIn(body, port, inner) - offset;
      if (Math.abs(drift) < 0.5) continue;
      const before = port.scrollTop;
      port.scrollTop = before + drift;
      taken += port.scrollTop - before;
    }
    const settled =
      taken === 0 ? held : { ...held, offset: held.offset + taken };
    const drift = contentOffset(body, settled.element) - settled.offset;
    if (Math.abs(drift) >= 0.5) this.write(body, body.scrollTop + drift);
    return settled;
  }

  // Records the held elements' places again after an intended move.
  private rebase(body: HTMLElement) {
    const pressed = this.pressed;
    if (pressed)
      this.pressed = {
        ...pressed,
        offset: contentOffset(body, pressed.element),
      };
    const state = this.current;
    if (state.kind === "none" || state.kind === "top") return;
    this.current = { ...state, offset: contentOffset(body, state.element) };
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

// Where an element shows below the body top in CSS pixels, at any zoom.
function offset(body: HTMLElement, element: HTMLElement) {
  const bounds = body.getBoundingClientRect();
  return (element.getBoundingClientRect().top - bounds.top) / scale(body);
}

// The place content gives an element below the body top: where it shows with
// every scrollport between it and the body at its start. Content arriving
// above the element changes this; a scroll inside one of those scrollports
// does not, so it is never restored against.
function contentOffset(body: HTMLElement, element: HTMLElement) {
  let scrolled = 0;
  for (
    let parent = element.parentElement;
    parent && parent !== body;
    parent = parent.parentElement
  )
    scrolled += parent.scrollTop;
  return offset(body, element) + scrolled;
}

function heldAt(body: HTMLElement, element: HTMLElement): Held {
  return {
    element,
    offset: contentOffset(body, element),
    nested: nestedPlaces(body, element),
  };
}

// The scrollports between an element and the body, innermost first. Each
// records where its content puts what it holds of the chain: the element,
// or the scrollport inside it. Its own scroll offset does not change that.
function nestedPlaces(body: HTMLElement, element: HTMLElement) {
  const places: Nested[] = [];
  let inner = element;
  for (
    let parent = element.parentElement;
    parent && parent !== body;
    parent = parent.parentElement
  ) {
    const overflow = getComputedStyle(parent).overflowY;
    if (overflow !== "auto" && overflow !== "scroll") continue;
    places.push({
      port: parent,
      inner,
      offset: placeIn(body, parent, inner),
    });
    inner = parent;
  }
  return places;
}

function placeIn(body: HTMLElement, port: HTMLElement, inner: HTMLElement) {
  return (
    (inner.getBoundingClientRect().top - port.getBoundingClientRect().top) /
      scale(body) +
    port.scrollTop
  );
}

function scale(body: HTMLElement) {
  const height = body.getBoundingClientRect().height;
  const ratio = body.offsetHeight > 0 ? height / body.offsetHeight : 1;
  return ratio || 1;
}

// The element a press landed on: the target, or the element that holds it
// when the target is a shape inside an icon.
function pressedElement(target: EventTarget | null) {
  let element = target instanceof Element ? target : null;
  while (element && !(element instanceof HTMLElement))
    element = element.parentElement;
  return element;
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
