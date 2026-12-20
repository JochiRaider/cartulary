import type {
  InspectorPanel,
  InspectorPanelId,
} from "@cartulary/view-contracts";
import {
  createContext,
  type RefObject,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { revealWorkbookInspectorTarget } from "../inspector/presentation/workbookInspectorFieldReveal";

// One bounded presentation selection survives closing the layout's inspector.
// It contains no record content, authoring, request or permission state.
export type WorkbookInspectorNavigationSelection = {
  readonly scope: string;
  readonly panelId: InspectorPanelId;
};
export const WorkbookInspectorNavigationContext =
  createContext<RefObject<WorkbookInspectorNavigationSelection | null> | null>(
    null,
  );

type NavigationSection = {
  readonly panel: InspectorPanel;
  readonly focusDestination: (section: HTMLElement) => HTMLElement;
};

export type WorkbookInspectorExplicitNavigation = (
  panelId: InspectorPanelId,
  target?: HTMLElement | null,
  placement?: "start" | "nearest",
) => "applied" | "pending" | "unavailable";

export function workbookInspectorSectionFocusDestination(
  section: HTMLElement,
): HTMLElement {
  return (
    section.querySelector<HTMLElement>(
      "[data-inspector-section-entry]:not(:disabled)",
    ) ??
    section.querySelector<HTMLElement>("[data-inspector-section-heading]") ??
    section
  );
}

export function useWorkbookInspectorNavigation(
  scope: string,
  sections: readonly NavigationSection[],
) {
  const retainedNavigation = useContext(WorkbookInspectorNavigationContext);
  const [selection, setSelection] = useState(
    retainedNavigation?.current ?? null,
  );
  const [menuScope, setMenuScope] = useState<string | null>(null);
  const bodyRef = useRef<HTMLDivElement>(null);
  const navigationRef = useRef<HTMLFieldSetElement>(null);
  const measurementRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const elements = useRef(new Map<InspectorPanelId, HTMLElement>());
  const displacedFocus = useRef(false);
  const reconciledBoundary = useRef<string | null>(null);
  const reconciledScope = useRef(scope);
  const positionedScroll = useRef<number | null>(null);
  const bodySize = useRef<DOMRect | null>(null);
  const readingAway = useRef(false);
  // The section this hook positioned and its place below the body top, held
  // while content above it settles (a reopened subject's references, a
  // preview, owner attention). Reading scrolls, focus in the body and owner
  // reveals release it.
  const anchor = useRef<{ element: HTMLElement; offset: number } | null>(null);
  const [fits, setFits] = useState(false);
  const navigationFocus = useRef<string | null>(null);
  const previousDirect = useRef(false);
  const currentNavigation = useRef({ scope, sections });
  currentNavigation.current = { scope, sections };
  const active =
    sections.find(
      ({ panel }) =>
        selection?.scope === scope && panel.panelId === selection.panelId,
    ) ?? sections[0];
  const menuOpen = menuScope === scope && sections.length > 0;
  const direct = fits && !menuOpen;
  const labels = JSON.stringify(sections.map(({ panel }) => panel.label));
  const remember = (panelId: InspectorPanelId) => {
    const next = { scope, panelId };
    if (retainedNavigation) retainedNavigation.current = next;
    setSelection((previous) =>
      previous?.scope === scope && previous.panelId === panelId
        ? previous
        : next,
    );
  };
  const revealFocus = (body: HTMLElement, destination: HTMLElement) => {
    const { scrollTop, scrollLeft } = body;
    revealWorkbookInspectorTarget(body, destination);
    if (scrollTop !== body.scrollTop || scrollLeft !== body.scrollLeft)
      positionedScroll.current = body.scrollTop;
  };
  const holdPosition = (element: HTMLElement | null) => {
    const body = bodyRef.current;
    anchor.current =
      element && body?.contains(element)
        ? { element, offset: bodyOffset(body, element) }
        : null;
  };
  const indicatePosition = (body: HTMLElement) => {
    const panels = currentNavigation.current.sections;
    if (body.scrollHeight <= body.clientHeight) {
      if (panels[0]) remember(panels[0].panel.panelId);
      return;
    }
    const top = body.getBoundingClientRect().top;
    const preceding = panels.filter(
      ({ panel }) =>
        (elements.current.get(panel.panelId)?.getBoundingClientRect().top ??
          Infinity) <=
        top + 1,
    );
    const current =
      body.scrollTop + body.clientHeight >= body.scrollHeight - 1
        ? panels.at(-1)
        : (preceding.at(-1) ?? panels[0]);
    if (current) remember(current.panel.panelId);
  };
  // biome-ignore lint/correctness/useExhaustiveDependencies: The DOM labels and subject boundary invalidate geometry even though measurement reads the DOM rather than their values.
  useLayoutEffect(() => {
    const container = navigationRef.current;
    const measurement = measurementRef.current;
    if (!container || !measurement) return;
    const measure = () => {
      // Both widths are rendered boxes, so CSS zoom scales them alike.
      // clientWidth would stay unzoomed and fold navigation that fits.
      const available = container.getBoundingClientRect().width;
      const required = measurement.getBoundingClientRect().width;
      setFits(
        document.fonts?.status !== "loading" &&
          available > 0 &&
          required > 0 &&
          required <= available,
      );
    };
    measure();
    const body = bodyRef.current;
    const resize =
      typeof ResizeObserver === "undefined"
        ? null
        : new ResizeObserver((entries) => {
            measure();
            if (!body?.isConnected || currentNavigation.current.scope !== scope)
              return;
            const held = anchor.current;
            if (held && body.contains(held.element)) {
              const drift = bodyOffset(body, held.element) - held.offset;
              if (Math.abs(drift) >= 0.5) {
                body.scrollTop += drift;
                positionedScroll.current = body.scrollTop;
              }
            } else anchor.current = null;
            if (!entries.some((entry) => entry.target === body)) return;
            bodySize.current = body.getBoundingClientRect();
            // A browser scroll clamp can arrive on either side of this callback.
            positionedScroll.current = body.scrollTop;
            if (readingAway.current) return indicatePosition(body);
            const target = focusedDestination(body);
            if (!target) return;
            // A heading alone at the lower edge hides the value or Add input.
            // Keep the group together when possible, without realigning a
            // group that already fits or overriding a deliberate scroll.
            if (target.hasAttribute("data-inspector-collection-heading")) {
              const group = target.parentElement?.getBoundingClientRect();
              const bounds = bodySize.current;
              const reason = collectionReason(body, target);
              const reasonTop = reason?.getBoundingClientRect().top;
              if (
                group &&
                ((reasonTop ?? group.top) < bounds.top ||
                  group.bottom > bounds.bottom)
              )
                scrollToSection(target);
            }
            revealFocus(body, target);
            if (anchor.current) holdPosition(anchor.current.element);
          });
    resize?.observe(container);
    resize?.observe(measurement);
    if (body) resize?.observe(body);
    // Content growth moves sections without resizing the body itself.
    const content =
      body && resize
        ? new MutationObserver((records) => {
            for (const { addedNodes } of records)
              for (const node of addedNodes)
                if (node instanceof Element) resize.observe(node);
          })
        : null;
    if (body && content) {
      for (const child of body.children) resize?.observe(child);
      content.observe(body, { childList: true });
    }
    const spacing = new MutationObserver(measure);
    for (const element of [document.documentElement, document.body, container])
      spacing.observe(element, {
        attributes: true,
        attributeFilter: ["style", "class"],
      });
    document.fonts?.addEventListener("loadingdone", measure);
    window.addEventListener("resize", measure);
    return () => {
      resize?.disconnect();
      content?.disconnect();
      bodySize.current = null;
      spacing.disconnect();
      document.fonts?.removeEventListener("loadingdone", measure);
      window.removeEventListener("resize", measure);
    };
  }, [labels, scope]);
  // Returns the element whose place the body now shows, or null for the top
  // of the body, which later content above cannot displace.
  const scrollToSection = (element: HTMLElement): HTMLElement | null => {
    const body = bodyRef.current;
    if (!body) return null;
    // Keep the collapsed record context with Details on both initial selection
    // and row inspection. Expanded context and unfinished work can be long.
    const context = body.firstElementChild;
    if (
      element === elements.current.get("details") &&
      context instanceof HTMLDetailsElement &&
      !context.open &&
      context.nextElementSibling === element
    ) {
      body.scrollTop = 0;
      positionedScroll.current = body.scrollTop;
      return null;
    }
    const offset = bodyOffset(body, element);
    body.scrollTop = Math.max(
      0,
      Math.min(
        body.scrollHeight - body.clientHeight,
        body.scrollTop + offset - collectionReasonInset(body, element),
      ),
    );
    positionedScroll.current = body.scrollTop;
    return element;
  };
  const activate = (
    section: NavigationSection,
    element: HTMLElement,
    destination: HTMLElement,
    scrollTarget: HTMLElement,
    placement: "start" | "nearest" = "start",
  ) => {
    if (!destination.isConnected || !scrollTarget.isConnected) return "pending";
    if (
      destination.hidden ||
      destination.closest("[hidden], [aria-hidden='true']") !== null ||
      ("disabled" in destination && destination.disabled === true)
    )
      return "pending";
    const body = bodyRef.current;
    if (placement === "nearest") {
      if (
        !body?.isConnected ||
        !body.contains(element) ||
        !availableNavigationTarget(destination)
      )
        return "pending";
    } else {
      let ancestor = destination.parentElement;
      while (ancestor && ancestor !== element) {
        if (ancestor instanceof HTMLDetailsElement) ancestor.open = true;
        ancestor = ancestor.parentElement;
      }
    }
    setMenuScope(null);
    remember(section.panel.panelId);
    const positioned =
      placement === "start" ? scrollToSection(scrollTarget) : null;
    destination.focus({ preventScroll: true });
    if (document.activeElement !== destination) return "pending";
    readingAway.current = false;
    // Even with start alignment the entry control can be below the visible
    // body (for example Open history with enlarged text).
    if (
      body &&
      currentNavigation.current.scope === scope &&
      destination.isConnected
    )
      revealFocus(body, destination);
    // After focus, which reports body focus and releases any earlier hold.
    holdPosition(positioned);
    return document.activeElement === destination ? "applied" : "pending";
  };
  const navigateExplicit: WorkbookInspectorExplicitNavigation = (
    panelId,
    target,
    placement = "start",
  ) => {
    if (currentNavigation.current.scope !== scope) return "unavailable";
    const section = currentNavigation.current.sections.find(
      ({ panel }) => panel.panelId === panelId,
    );
    if (!section) return "unavailable";
    const element = elements.current.get(panelId);
    if (!element || target === null) return "pending";
    // Inspect can supply the entire Details section. Reveal its heading,
    // since aligning the full section would scroll the context out of view.
    const destination =
      target === undefined || (panelId === "details" && target === element)
        ? section.focusDestination(element)
        : target;
    if (!element.contains(destination)) return "pending";
    return activate(
      section,
      element,
      destination,
      target ?? element,
      placement,
    );
  };
  const choose = (
    section: NavigationSection,
    destination?: (element: HTMLElement) => HTMLElement | null,
  ) => {
    if (
      currentNavigation.current.scope !== scope ||
      !currentNavigation.current.sections.includes(section)
    )
      return;
    const element = elements.current.get(section.panel.panelId);
    if (!element) return;
    const target = destination?.(element) ?? section.focusDestination(element);
    if (element.contains(target))
      activate(section, element, target, destination ? target : element);
  };
  const observeScroll = () => {
    const body = bodyRef.current;
    if (!body || !sections.length) return false;
    if (positionedScroll.current === body.scrollTop) {
      positionedScroll.current = null;
      return false;
    }
    positionedScroll.current = null;
    const bounds = body.getBoundingClientRect();
    const size = bodySize.current;
    if (size && (size.width !== bounds.width || size.height !== bounds.height))
      return false;
    // PageDown, wheel and touch scrolling leave focus behind. Only a scroll
    // at settled geometry can release the focused destination from reflow.
    anchor.current = null;
    const target = focusedDestination(body)?.getBoundingClientRect();
    readingAway.current =
      !target || target.bottom <= bounds.top || target.top >= bounds.bottom;
    indicatePosition(body);
    return true;
  };
  const admittedIds = sections.map(({ panel }) => panel.panelId).join(",");
  useLayoutEffect(() => {
    const navigationControl = () =>
      direct
        ? navigationRef.current?.querySelector<HTMLElement>(
            `[data-inspector-navigation-panel="${active?.panel.panelId}"]`,
          )
        : triggerRef.current;
    if (
      previousDirect.current !== direct &&
      navigationFocus.current &&
      document.activeElement === document.body
    )
      navigationControl()?.focus({ preventScroll: true });
    previousDirect.current = direct;
    // A subject retarget belongs to its opener (often a grid pointer gesture).
    // Only recover focus removed by concealment within the same subject.
    if (
      reconciledScope.current === scope &&
      displacedFocus.current &&
      document.activeElement === document.body
    )
      (
        navigationRef.current?.querySelector<HTMLElement>("button") ??
        closeRef.current
      )?.focus({ preventScroll: true });
    reconciledScope.current = scope;
    displacedFocus.current = false;
    const boundary = JSON.stringify([scope, admittedIds]);
    if (reconciledBoundary.current === boundary) return;
    reconciledBoundary.current = boundary;
    readingAway.current = false;
    anchor.current = null;
    setMenuScope(null);
    const focused = sections.find(({ panel }) =>
      elements.current.get(panel.panelId)?.contains(document.activeElement),
    );
    if (focused) remember(focused.panel.panelId);
    else if (active) {
      remember(active.panel.panelId);
      const element = elements.current.get(active.panel.panelId);
      if (element) holdPosition(scrollToSection(element));
    }
    // Scope/admission changes reset presentation; ordinary content refresh does not.
  });
  useEffect(() => {
    if (!menuOpen) return;
    const dismiss = (event: PointerEvent) => {
      if (
        event.target instanceof Node &&
        !navigationRef.current?.contains(event.target)
      )
        setMenuScope(null);
    };
    document.addEventListener("pointerdown", dismiss);
    return () => document.removeEventListener("pointerdown", dismiss);
  }, [menuOpen]);
  return {
    active,
    menuOpen,
    direct,
    measurementRef,
    onNavigationFocus: (target: EventTarget) => {
      navigationFocus.current =
        target instanceof HTMLElement
          ? (target.dataset.inspectorNavigationPanel ?? "chooser")
          : null;
    },
    onNavigationBlur: (target: EventTarget | null) => {
      if (target instanceof Node && !navigationRef.current?.contains(target))
        navigationFocus.current = null;
    },
    bodyRef,
    navigationRef,
    triggerRef,
    closeRef,
    choose,
    navigateExplicit,
    reveal: (element: HTMLElement) => {
      anchor.current = null;
      scrollToSection(element);
    },
    onBodyFocus: () => {
      readingAway.current = false;
      anchor.current = null;
    },
    observeScroll,
    toggleMenu: () => setMenuScope(menuOpen ? null : scope),
    dismissMenu: () => {
      setMenuScope(null);
      triggerRef.current?.focus({ preventScroll: true });
    },
    remember,
    registerSection: (
      panelId: InspectorPanelId,
      element: HTMLElement | null,
    ) => {
      const previous = elements.current.get(panelId);
      if (!element && previous?.contains(document.activeElement))
        displacedFocus.current = true;
      if (element) elements.current.set(panelId, element);
      else elements.current.delete(panelId);
    },
  };
}

// An element's place below the body top in CSS pixels, at any zoom.
function bodyOffset(body: HTMLElement, element: HTMLElement) {
  const bounds = body.getBoundingClientRect();
  const scale = body.offsetHeight > 0 ? bounds.height / body.offsetHeight : 1;
  return (element.getBoundingClientRect().top - bounds.top) / (scale || 1);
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

function availableNavigationTarget(destination: HTMLElement) {
  if (destination.closest("[hidden], [aria-hidden='true'], [inert]"))
    return false;
  for (
    let node: HTMLElement | null = destination;
    node;
    node = node.parentElement
  ) {
    const style = getComputedStyle(node);
    if (
      style.display === "none" ||
      style.visibility === "hidden" ||
      style.visibility === "collapse"
    )
      return false;
    if (
      node instanceof HTMLDetailsElement &&
      !node.open &&
      !node.querySelector(":scope > summary")?.contains(destination)
    )
      return false;
  }
  return true;
}
