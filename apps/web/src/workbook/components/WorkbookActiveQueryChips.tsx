import {
  workbookLayoutMetrics,
  workbookQueryEntryTestId,
} from "@cartulary/ui-contracts";
import {
  type KeyboardEvent,
  type RefObject,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { Chip } from "../../shared/controls/controls";
import { workbookQuerySummaryContainer } from "../layout/WorkbookQuerySummarySlot";
import type { WorkbookChromeMode } from "../layout/workbookResponsiveLayout";
import type {
  WorkbookGridQueryCommand,
  WorkbookGridQueryControlProjection,
  WorkbookQueryChip,
} from "../models/workbookGridQueryControls";
import { queryEntryCapacity } from "../models/workbookViewBarWorkingSet";
import { visuallyHiddenStyle } from "../utils/workbookStyles";

/**
 * The active entries of the query, in a strip of their own. The strip's chips
 * are in the page in every band; how many show is a rule of style. The size
 * of the window and the strip are then one layout, and the grid below keeps
 * its scroll position through a change of band.
 */
export function WorkbookActiveQueryChips({
  activeKey,
  entryRefs,
  onActivate,
  onCommand,
  onFallbackFocus,
  onRovingEntryChange,
  projection,
  surface,
}: {
  readonly activeKey: string | null;
  readonly entryRefs: RefObject<Map<string, HTMLButtonElement>>;
  readonly onActivate: (
    chip: WorkbookQueryChip,
    element: HTMLButtonElement,
  ) => void;
  readonly onCommand: (command: WorkbookGridQueryCommand) => void;
  readonly onFallbackFocus: (chip: WorkbookQueryChip) => void;
  readonly onRovingEntryChange: (entryKey: string | null) => void;
  readonly projection: WorkbookGridQueryControlProjection;
  readonly surface: string;
}) {
  const chips = projection.visibleChips;
  const focusedChip = useRef<WorkbookQueryChip | null>(null);
  const [describedKey, setDescribedKey] = useState<string | null>(null);
  const resolvedActiveKey = chips.some((chip) => chip.key === activeKey)
    ? activeKey
    : (chips[0]?.key ?? null);

  useEffect(() => {
    if (resolvedActiveKey === activeKey) return;
    onRovingEntryChange(resolvedActiveKey);
  }, [activeKey, onRovingEntryChange, resolvedActiveKey]);

  useLayoutEffect(() => {
    const focused = focusedChip.current;
    if (focused && !chips.some((chip) => chip.key === focused.key)) {
      focusedChip.current = null;
      onFallbackFocus(focused);
    }
  }, [chips, onFallbackFocus]);

  const focusAt = (index: number) => {
    const chip = chips[index];
    if (chip === undefined) return;
    onRovingEntryChange(chip.key);
    entryRefs.current.get(chip.key)?.focus({ preventScroll: true });
  };

  const deleteChip = (chip: WorkbookQueryChip) => {
    focusedChip.current = null;
    onRovingEntryChange(null);
    onCommand(chip.removeCommand);
    queueMicrotask(() => onFallbackFocus(chip));
  };

  const onChipKeyDown = (
    event: KeyboardEvent<HTMLButtonElement>,
    chip: WorkbookQueryChip,
  ) => {
    const index = chips.findIndex((candidate) => candidate.key === chip.key);
    switch (event.key) {
      case "ArrowLeft":
      case "ArrowUp":
        event.preventDefault();
        focusAt(index <= 0 ? chips.length - 1 : index - 1);
        return;
      case "ArrowRight":
      case "ArrowDown":
        event.preventDefault();
        focusAt(index >= chips.length - 1 ? 0 : index + 1);
        return;
      case "Home":
        event.preventDefault();
        focusAt(0);
        return;
      case "End":
        event.preventDefault();
        focusAt(chips.length - 1);
        return;
      case "Delete":
        event.preventDefault();
        deleteChip(chip);
        return;
      case "Enter":
      case " ":
        event.preventDefault();
        onActivate(chip, event.currentTarget);
        return;
    }
  };

  if (projection.stripChips.length === 0) return null;
  return (
    <div
      aria-label="Active query chips"
      data-query-strip=""
      role="toolbar"
      style={chipRailStyle}
    >
      <style>{chipStripRules}</style>
      <span style={visuallyHiddenStyle}>Active query chips</span>
      {projection.stripChips.map((chip) => {
        const testId = workbookQueryEntryTestId(
          surface,
          chip.identity.kind,
          chip.identity.fieldKey,
        );
        const tooltipId = `${testId}-description`;
        return (
          <span data-query-strip-chip="" key={chip.key} style={chipFrameStyle}>
            <Chip
              ref={(element) => {
                if (element === null) entryRefs.current.delete(chip.key);
                else entryRefs.current.set(chip.key, element);
              }}
              aria-describedby={tooltipId}
              aria-label={chip.accessibleName}
              data-query-entry-key={chip.key}
              data-testid={testId}
              style={chipButtonStyle}
              tabIndex={chip.key === resolvedActiveKey ? 0 : -1}
              onBlur={(event) => {
                // A chip that a narrower band hides loses focus before the
                // shell knows the band: it hands its focus on after that.
                if (event.currentTarget.checkVisibility?.() !== false)
                  focusedChip.current = null;
                setDescribedKey(null);
              }}
              onClick={(event) => onActivate(chip, event.currentTarget)}
              onFocus={() => {
                focusedChip.current = chip;
                onRovingEntryChange(chip.key);
                setDescribedKey(chip.key);
              }}
              onKeyDown={(event) => onChipKeyDown(event, chip)}
              onMouseEnter={() => setDescribedKey(chip.key)}
              onMouseLeave={() => setDescribedKey(null)}
            >
              <span aria-hidden="true" style={chipTokenStyle}>
                {chip.token}
              </span>
              <span aria-hidden="true" style={chipDetailStyle}>
                {chip.detail}
              </span>
            </Chip>
            <span
              id={tooltipId}
              role="tooltip"
              style={
                describedKey === chip.key
                  ? chipTooltipStyle
                  : visuallyHiddenStyle
              }
            >
              {chip.scopeNote
                ? `${chip.accessibleName}. ${chip.scopeNote}`
                : chip.accessibleName}
            </span>
          </span>
        );
      })}
    </div>
  );
}

/** What a band shows of the strip, below the width where the next one starts. */
function chipBandRules(band: WorkbookChromeMode, belowCssPx: number): string {
  const capacity = queryEntryCapacity(band);
  return `
@container ${workbookQuerySummaryContainer} (width < ${belowCssPx}px) {
  [data-query-strip] { gap: var(--ct-spacing-xxs); }
  ${
    capacity === 0
      ? "[data-query-strip]"
      : `[data-query-strip-chip]:nth-child(n + ${capacity + 1} of [data-query-strip-chip])`
  } { display: none; }
}`;
}

const bandWidths = workbookLayoutMetrics(0);
const chipStripRules = `
[data-query-strip] { display: flex; gap: var(--ct-spacing-xs); }
[data-query-strip-chip] { display: inline-flex; }
${chipBandRules("narrow_desktop", bandWidths.baseMinWidthCssPx)}
${chipBandRules("compact_desktop", bandWidths.narrowMinWidthCssPx)}
${chipBandRules("below_supported_minimum", bandWidths.compactMinWidthCssPx)}
`;

// `display` and `gap` are the rules' above: a rule cannot change an inline
// style.
const chipRailStyle = {
  boxSizing: "border-box" as const,
  alignItems: "center",
  border: 0,
  padding: "0 var(--ct-spacing-sm)",
  minBlockSize: "var(--ct-layout-querySummaryHeight)",
  borderBlockEnd: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
  margin: 0,
  inlineSize: "100%",
  maxInlineSize: "100%",
  minWidth: 0,
  minInlineSize: 0,
  flex: "1 1 auto",
  overflow: "visible",
};
const chipFrameStyle = {
  position: "relative" as const,
  flex: "1 1 var(--ct-layout-querySummaryChipMaxInlineSize)",
  minInlineSize: "var(--ct-layout-viewBarQueryChipMinInlineSize)",
  maxInlineSize: "var(--ct-layout-querySummaryChipMaxInlineSize)",
};
// Layout only: the chip fills its frame and clips its detail.
const chipButtonStyle = {
  justifyContent: "flex-start",
  inlineSize: "100%",
  minInlineSize: 0,
  minBlockSize: "var(--ct-component-button-quiet-minBlockSize)",
  overflow: "hidden",
  whiteSpace: "nowrap" as const,
};
const chipTokenStyle = {
  flex: "0 0 auto",
  color: "var(--ct-colors-ink)",
  fontWeight: 700,
};
const chipDetailStyle = {
  display: "block",
  minInlineSize: 0,
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};
const chipTooltipStyle = {
  position: "absolute" as const,
  zIndex: 40,
  insetBlockStart: "calc(100% + var(--ct-spacing-xs))",
  insetInlineStart: 0,
  inlineSize: "max-content",
  maxInlineSize: "min(var(--ct-layout-viewBarOverlayMaxInlineSize), 88vw)",
  padding: "var(--ct-spacing-xs) var(--ct-spacing-sm)",
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-xs)",
  background: "var(--ct-colors-surface-2)",
  color: "var(--ct-colors-ink)",
  boxShadow: "var(--ct-elevation-panel)",
  overflowWrap: "anywhere" as const,
};
