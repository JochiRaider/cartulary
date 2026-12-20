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
import type { WorkbookInspectorReadingPosition } from "./workbookInspectorReadingPosition";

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

/**
 * Section navigation state: the current and retained section, explicit
 * navigation, the Sections chooser and focus transfer between presentations.
 * Capacity decides the presentation and the reading position owns the body's
 * scroll position; this hook observes no geometry.
 */
export function useWorkbookInspectorNavigation(
  scope: string,
  sections: readonly NavigationSection[],
  capacity: {
    readonly fits: boolean;
    readonly navigationRef: RefObject<HTMLFieldSetElement | null>;
  },
  reading: WorkbookInspectorReadingPosition,
) {
  const retainedNavigation = useContext(WorkbookInspectorNavigationContext);
  const [selection, setSelection] = useState(
    retainedNavigation?.current ?? null,
  );
  const [menuScope, setMenuScope] = useState<string | null>(null);
  const { fits, navigationRef } = capacity;
  const triggerRef = useRef<HTMLButtonElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const elements = useRef(new Map<InspectorPanelId, HTMLElement>());
  const displacedFocus = useRef(false);
  const reconciledBoundary = useRef<string | null>(null);
  const reconciledScope = useRef(scope);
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
  const remember = (panelId: InspectorPanelId) => {
    const next = { scope, panelId };
    if (retainedNavigation) retainedNavigation.current = next;
    setSelection((previous) =>
      previous?.scope === scope && previous.panelId === panelId
        ? previous
        : next,
    );
  };
  // Passive selection names the section at the usable top, or the last one
  // once the body reaches its end.
  const indicatePosition = () => {
    const body = reading.bodyRef.current;
    if (!body) return;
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
  const indicate = useRef(indicatePosition);
  indicate.current = indicatePosition;
  useLayoutEffect(() => reading.onPassive(() => indicate.current()), [reading]);
  // Returns the placed section, or null when the body shows its top.
  const placeSection = (element: HTMLElement): HTMLElement | null => {
    const body = reading.bodyRef.current;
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
      reading.showTop();
      return null;
    }
    return reading.place(element);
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
    const body = reading.bodyRef.current;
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
      placement === "start" ? placeSection(scrollTarget) : null;
    destination.focus({ preventScroll: true });
    if (document.activeElement !== destination) return "pending";
    // Even with start alignment the entry control can be below the visible
    // body (for example Open history with enlarged text).
    if (
      body &&
      currentNavigation.current.scope === scope &&
      destination.isConnected
    )
      reading.revealFocus(destination);
    // Focus made the destination the reading position. A start placement
    // keeps its section or the body top instead; a nearest one keeps focus.
    if (placement === "start") {
      if (positioned) reading.hold(positioned);
      else reading.holdTop();
    }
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
    reading.reset();
    setMenuScope(null);
    const focused = sections.find(({ panel }) =>
      elements.current.get(panel.panelId)?.contains(document.activeElement),
    );
    if (focused) remember(focused.panel.panelId);
    else if (active) {
      remember(active.panel.panelId);
      const element = elements.current.get(active.panel.panelId);
      if (element) placeSection(element);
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
  }, [menuOpen, navigationRef]);
  return {
    active,
    menuOpen,
    direct,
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
    triggerRef,
    closeRef,
    choose,
    navigateExplicit,
    // A reader scroll cancels pending owner work only where sections exist.
    observeScroll: () => reading.observeScroll() && sections.length > 0,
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
