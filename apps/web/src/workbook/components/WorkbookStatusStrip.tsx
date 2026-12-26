import {
  saveStateActionButtonTestId,
  saveStateTestId,
  workbookPresenceSummaryTestId,
} from "@cartulary/ui-contracts";
import { type ComponentProps, type CSSProperties, useId } from "react";
import { Button } from "../../shared/controls/controls";
import type { SheetRef } from "../../shared/sheetRef";
import {
  type WorkspaceStatus,
  WorkspaceStatusLine,
} from "../../shared/WorkspaceStatusLine";
import {
  emptyPresenceScope,
  type PresenceScope,
} from "../collaboration/workbookPresencePresentation";
import { WorkbookContinuityAnchorStatus } from "../continuity/useWorkbookGridContinuity";
import type { WorkbookContinuityAnchor } from "../continuity/workbookContinuityPort";
import { WorkbookFooterNavigationHost } from "../layout/WorkbookAuxiliaryDock";
import type { WorkbookChromeMode } from "../layout/workbookResponsiveLayout";
import {
  useWorkbookMutationRuntime,
  type WorkbookMutationStatusSource,
} from "../runtime/useWorkbookMutationRuntime";
import type { WorkbookStatusPresentation } from "../runtime/workbookMutationStatusProjector";
import { displayInitials } from "../utils/workbookPresence";
import type { WorkbookStatusAction } from "../utils/workbookStatusSecondary";
import {
  presenceAvatarStyle,
  presenceEmptyStyle,
  presenceOverflowStyle,
  statusIconStyle,
  statusStripItemStyle,
  statusStripPresenceStyle,
  statusStripSecondaryItemStyle,
  visuallyHiddenStyle,
} from "../utils/workbookStyles";
import { presenceAccessibleLabel } from "./WorkbookPresenceMarkers";
import { WorkbookStatusStripRegion } from "./WorkbookShellSlots";

export type WorkbookConflictActivation = (
  invoker: HTMLButtonElement,
  action: WorkbookStatusAction,
) => void;

export function WorkbookObservedStatusStrip({
  source,
  sheetRef,
  ...props
}: Omit<ComponentProps<typeof WorkbookStatusStrip>, "status"> & {
  readonly source: WorkbookMutationStatusSource;
  readonly sheetRef: SheetRef;
}) {
  const status = useWorkbookMutationRuntime(source, sheetRef);
  return <WorkbookStatusStrip {...props} status={status} />;
}

/**
 * The status strip of an extension workspace, complete: the strip's one
 * container, the workbook's navigation and save status, then what the
 * workspace states about itself. A workspace receives this whole and places it
 * as its last row, so it has no strip of its own to build.
 */
export function WorkbookExtensionStatusStrip({
  workspaceStatus,
  ...status
}: Omit<
  ComponentProps<typeof WorkbookObservedStatusStrip>,
  "presence" | "showPresence" | "workbookFocusAnchor"
> & {
  /** What the workspace reports. The strip joins, announces and times it. */
  readonly workspaceStatus?: WorkspaceStatus | undefined;
}) {
  return (
    <WorkbookStatusStripRegion viewSchemaId="extension">
      <WorkbookObservedStatusStrip
        {...status}
        showPresence={false}
        workbookFocusAnchor={null}
      />
      {workspaceStatus === undefined ? null : (
        <span style={statusStripSecondaryItemStyle}>
          <WorkspaceStatusLine status={workspaceStatus} />
        </span>
      )}
    </WorkbookStatusStripRegion>
  );
}

/** Visible status is a projection. Save announcements belong to the shell host. */
export function WorkbookStatusStrip({
  presence = emptyPresenceScope,
  status,
  chromeMode,
  showPresence = true,
  onActivateConflict,
  workbookFocusAnchor,
}: {
  readonly presence?: PresenceScope | undefined;
  readonly status: WorkbookStatusPresentation;
  readonly chromeMode: WorkbookChromeMode;
  readonly showPresence?: boolean | undefined;
  readonly onActivateConflict?: WorkbookConflictActivation | undefined;
  readonly workbookFocusAnchor: WorkbookContinuityAnchor | null;
}) {
  const detailId = useId();
  const primaryDescriptionId = useId();
  const message = status.secondary?.message ?? null;
  const action = status.action;
  const canActivate = action !== null && onActivateConflict !== undefined;
  const label = (
    <strong
      data-density-role="narrow-metadata"
      data-testid={saveStateTestId()}
      data-pending-replay-count={status.queuedCount + status.inFlightCount}
    >
      {status.primaryLabel}
    </strong>
  );
  const narrowText =
    message === null
      ? null
      : Array.from(message).slice(0, 40).join("") +
        (Array.from(message).length > 40 ? "…" : "");
  const showSecondary =
    chromeMode !== "below_supported_minimum" && message !== null;
  return (
    <>
      <WorkbookFooterNavigationHost />
      <fieldset
        aria-label="Save status"
        style={{
          ...statusStripItemStyle,
          flex: "0 0 auto",
          margin: 0,
          padding: 0,
          border: 0,
          minInlineSize: 0,
        }}
      >
        <span aria-hidden="true" style={statusIconStyle(status.primaryLabel)} />
        {canActivate ? (
          <Button
            tone="quiet"
            aria-label={
              status.primaryLabel === "Conflict"
                ? "Open conflict recovery"
                : "Open save status details"
            }
            aria-describedby={`${primaryDescriptionId}${showSecondary ? ` ${detailId}` : ""}`}
            data-testid={saveStateActionButtonTestId()}
            data-grid-editor-external-action="true"
            style={statusStripActionButtonStyle}
            onClick={(event) => onActivateConflict(event.currentTarget, action)}
          >
            {label}
          </Button>
        ) : (
          label
        )}
        {canActivate ? (
          <span id={primaryDescriptionId} style={visuallyHiddenStyle}>
            {status.primaryLabel}
            {status.unresolvedConflictCount > 0
              ? `. ${status.unresolvedConflictCount} unresolved`
              : ""}
          </span>
        ) : null}
      </fieldset>
      {showSecondary ? (
        <span
          id={detailId}
          style={
            chromeMode === "compact_desktop"
              ? visuallyHiddenStyle
              : statusStripSecondaryItemStyle
          }
        >
          {chromeMode === "narrow_desktop" ? (
            <>
              <span aria-hidden="true">{narrowText}</span>
              <span style={visuallyHiddenStyle}>{message}</span>
            </>
          ) : (
            message
          )}
        </span>
      ) : null}
      {showPresence && chromeMode !== "below_supported_minimum" ? (
        <WorkbookPresenceSummary records={presence} />
      ) : null}
      <WorkbookContinuityAnchorStatus anchor={workbookFocusAnchor} />
    </>
  );
}

export function WorkbookPresenceSummary({
  records,
}: {
  readonly records: PresenceScope;
}) {
  const visible = records;
  return (
    <div
      aria-label={presenceAccessibleLabel(records, "present on this sheet")}
      data-testid={workbookPresenceSummaryTestId()}
      role="img"
      style={statusStripPresenceStyle}
    >
      <span>Presence</span>
      {visible.shown.length === 0 ? (
        <span style={presenceEmptyStyle}>0</span>
      ) : (
        visible.shown.map((presence) => (
          <span
            key={presence.user_id}
            aria-hidden="true"
            data-presence-user-id={presence.user_id}
            data-presence-mode={presence.mode}
            style={presenceAvatarStyle}
          >
            {displayInitials(presence.display_name)}
          </span>
        ))
      )}
      {visible.overflow > 0 ? (
        <span
          aria-label={`${visible.overflow} additional collaborators`}
          role="img"
          style={presenceOverflowStyle}
        >
          +{visible.overflow}
        </span>
      ) : null}
    </div>
  );
}

// Layout only: the action sits in the strip's line of status text.
const statusStripActionButtonStyle = {
  font: "inherit",
  padding: "0.1rem 0.2rem",
  minBlockSize: 0,
} satisfies CSSProperties;
