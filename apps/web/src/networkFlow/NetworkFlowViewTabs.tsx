import {
  type CSSProperties,
  type KeyboardEvent,
  type ReactNode,
  useLayoutEffect,
  useRef,
} from "react";
import { Tab, tabListKeyTarget } from "../shared/controls/controls";

/** Selects and focuses the tab that a tablist key moves to. */
function followTabListKey(
  event: KeyboardEvent<HTMLButtonElement>,
  index: number,
  enabled: readonly boolean[],
  select: (index: number) => void,
): void {
  const target = tabListKeyTarget(event.key, index, enabled);
  if (target === null) return;
  event.preventDefault();
  select(target);
  event.currentTarget.parentElement
    ?.querySelectorAll<HTMLButtonElement>('[role="tab"]')
    [target]?.focus();
}

/**
 * Scrolls a strip of tabs, and nothing else, by the least that shows a tab
 * whole between the strip's paddings, which hold the tab's focus ring. A tab
 * wider than that shows its start.
 */
function showWhole(strip: HTMLElement, tab: Element): void {
  const room = strip.getBoundingClientRect();
  const { left, right } = tab.getBoundingClientRect();
  const { paddingLeft, paddingRight } = getComputedStyle(strip);
  const before = left - room.left - Number.parseFloat(paddingLeft);
  const after = right - room.right + Number.parseFloat(paddingRight);
  if (before < 0) strip.scrollLeft += before;
  else if (after > 0) strip.scrollLeft += Math.min(Math.ceil(after), before);
}

/**
 * Keeps the chosen tab whole inside a strip that has more tabs than room
 * (Design §13.1). It looks when another tab is chosen, when the strip holds
 * other tabs, and when the strip or one of its tabs changes size. Between
 * these, where the analyst scrolled the strip to stands.
 */
function useChosenTabInView(chosen: number, order: string) {
  const strip = useRef<HTMLDivElement>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: other tabs are observed anew.
  useLayoutEffect(() => {
    const element = strip.current;
    const tab = element?.children[chosen];
    if (!element || !tab) return;
    // An observer also reports every size once when it starts, before the next
    // paint. That is the look a new choice and other tabs need.
    const observer = new ResizeObserver(() => showWhole(element, tab));
    observer.observe(element);
    for (const each of element.children) observer.observe(each);
    return () => observer.disconnect();
  }, [chosen, order]);
  return strip;
}

/**
 * A tablist of the workspace: its tables, its views, the Graph view's
 * surfaces or a graph's presentations. One tab is selected. It is the
 * tablist's one tab stop, the arrows select as they move, and a strip that
 * scrolls keeps it in view.
 */
export function ViewTabs<View extends string>({
  label,
  panelId,
  selected,
  style,
  tabs,
  tabId,
  onSelect,
}: {
  readonly label: string;
  readonly panelId: string;
  readonly selected: View | null;
  readonly style: CSSProperties;
  /** The element ID of a view's tab, where the tab names the panel. */
  readonly tabId?: (view: View) => string;
  readonly tabs: readonly {
    readonly value: View;
    readonly testId: string;
    readonly enabled: boolean;
    readonly content: ReactNode;
  }[];
  readonly onSelect: (view: View) => void;
}) {
  const enabled = tabs.map((tab) => tab.enabled);
  // The selected tab is the stop, or the first available one while the
  // selected view is not available.
  const chosen = tabs.findIndex((tab) => tab.value === selected);
  const stop = enabled[chosen] ? chosen : enabled.indexOf(true);
  const strip = useChosenTabInView(
    chosen,
    tabs.map((tab) => tab.value).join(" "),
  );
  return (
    <div ref={strip} aria-label={label} role="tablist" style={style}>
      {tabs.map((tab, index) => (
        <Tab
          key={tab.value}
          aria-controls={panelId}
          aria-selected={tab.value === selected}
          data-testid={tab.testId}
          disabled={!tab.enabled}
          id={tabId?.(tab.value)}
          role="tab"
          tabIndex={index === stop ? 0 : -1}
          onClick={() => onSelect(tab.value)}
          onKeyDown={(event) =>
            followTabListKey(event, index, enabled, (target) => {
              const next = tabs[target];
              if (next) onSelect(next.value);
            })
          }
        >
          {tab.content}
        </Tab>
      ))}
    </div>
  );
}
