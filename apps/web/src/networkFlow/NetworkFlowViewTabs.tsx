import type { CSSProperties, KeyboardEvent, ReactNode } from "react";
import { Tab, tabListKeyTarget } from "../shared/controls/controls";

/** Selects and focuses the tab that a tablist key moves to. */
export function followTabListKey(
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
 * A tablist of views. One tab is selected and names the
 * panel. It is the tablist's one tab stop, and the arrows select as they
 * move, as the table tabs do.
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
  readonly selected: View;
  readonly style: CSSProperties;
  /** The element ID of a view's tab, which names the panel. */
  readonly tabId: (view: View) => string;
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
  return (
    <div aria-label={label} role="tablist" style={style}>
      {tabs.map((tab, index) => (
        <Tab
          key={tab.value}
          aria-controls={panelId}
          aria-selected={tab.value === selected}
          data-testid={tab.testId}
          disabled={!tab.enabled}
          id={tabId(tab.value)}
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
