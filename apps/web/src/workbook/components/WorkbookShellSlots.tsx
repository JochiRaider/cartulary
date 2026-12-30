import {
  type WorkbookShellSlot,
  workbookShellReadyTestId,
  workbookShellSlotLabel,
  workbookShellSlotTestId,
} from "@cartulary/ui-contracts";
import type {
  CSSProperties,
  KeyboardEventHandler,
  ReactNode,
  Ref,
} from "react";
import type { WorkbookChromeMode } from "../layout/workbookResponsiveLayout";
import {
  statusStripFixedHeightStyle,
  statusStripStyle,
  statusStripWrappingStyle,
} from "../utils/workbookStyles";

export const workbookShellId = workbookShellReadyTestId();

export function WorkbookShellSlotRegion({
  children,
  inert,
  onKeyDown,
  ref,
  slot,
  style,
  viewSchemaId,
}: {
  readonly children: ReactNode;
  readonly inert?: boolean | undefined;
  readonly onKeyDown?: KeyboardEventHandler<HTMLElement> | undefined;
  readonly ref?: Ref<HTMLElement> | undefined;
  readonly slot: WorkbookShellSlot;
  readonly style?: CSSProperties | undefined;
  readonly viewSchemaId?: string | undefined;
}) {
  return (
    <section
      ref={ref}
      aria-label={workbookShellSlotLabel(slot)}
      data-testid={workbookShellSlotTestId(slot)}
      data-workbook-slot={slot}
      data-view-schema-id={viewSchemaId}
      data-workbook-shell-id={workbookShellId}
      onKeyDown={onKeyDown}
      inert={inert || undefined}
      style={style}
    >
      {children}
    </section>
  );
}

/**
 * The status strip's container, the one every surface uses. The More views
 * menu opens upward from it over the work area, so the container never clips
 * or scrolls what it holds; an item that can be long shortens itself.
 */
export function WorkbookStatusStripRegion({
  children,
  chromeMode = "base",
  style,
  viewSchemaId,
}: {
  readonly children: ReactNode;
  /** Below the supported minimum the strip grows with what it must state. */
  readonly chromeMode?: WorkbookChromeMode | undefined;
  /** Where the surface's own layout places the strip. */
  readonly style?: Pick<CSSProperties, "gridRow"> | undefined;
  readonly viewSchemaId?: string | undefined;
}) {
  return (
    <WorkbookShellSlotRegion
      slot="status-strip"
      style={{
        ...statusStripStyle,
        ...(chromeMode === "below_supported_minimum"
          ? statusStripWrappingStyle
          : statusStripFixedHeightStyle),
        ...style,
      }}
      viewSchemaId={viewSchemaId}
    >
      {children}
    </WorkbookShellSlotRegion>
  );
}
