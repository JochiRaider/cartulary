import {
  saveStateActionButtonTestId,
  saveStateTestId,
  workbookPresenceSummaryTestId,
} from "@cartulary/ui-contracts";
import {
  type ComponentProps,
  type CSSProperties,
  type MouseEvent,
  useId,
} from "react";
import { Button, FieldGroup } from "../../shared/controls/controls";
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
import {
  type WorkbookStatusAction,
  workbookStatusActionIsInRecovery,
} from "../utils/workbookStatusSecondary";
import {
  presenceAvatarStyle,
  presenceEmptyStyle,
  presenceOverflowStyle,
  statusIconStyle,
  statusStripItemStyle,
  statusStripPresenceStyle,
  statusStripSecondaryItemStyle,
  statusStripWrappedItemStyle,
  statusStripWrappedMessageStyle,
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
    <WorkbookStatusStripRegion
      chromeMode={status.chromeMode}
      viewSchemaId="extension"
    >
      <WorkbookObservedStatusStrip
        {...status}
        showPresence={false}
        workbookFocusAnchor={null}
      />
      {workspaceStatus === undefined ? null : (
        <span
          style={
            status.chromeMode === "below_supported_minimum"
              ? statusStripWrappedItemStyle
              : statusStripSecondaryItemStyle
          }
        >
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
  const activate = onActivateConflict;
  const action = activate === undefined ? null : status.action;
  const inRecovery =
    action !== null && workbookStatusActionIsInRecovery(action);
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
  const belowMinimum = chromeMode === "below_supported_minimum";
  // A band that hides the message shows it while it says what to review.
  const showSecondary = message !== null && (!belowMinimum || inRecovery);
  const actionProps = {
    tone: "quiet",
    "aria-describedby": `${primaryDescriptionId}${showSecondary ? ` ${detailId}` : ""}`,
    "data-testid": saveStateActionButtonTestId(),
    "data-grid-editor-external-action": "true",
    onClick: (event: MouseEvent<HTMLButtonElement>) => {
      if (action !== null) activate?.(event.currentTarget, action);
    },
  } as const;
  return (
    <>
      <WorkbookFooterNavigationHost wrapping={belowMinimum} />
      <FieldGroup
        aria-label="Save status"
        style={{
          ...statusStripItemStyle,
          flex: "0 0 auto",
        }}
      >
        <span aria-hidden="true" style={statusIconStyle(status.primaryLabel)} />
        {action === null || inRecovery ? (
          label
        ) : (
          <Button
            {...actionProps}
            aria-label="Open save status details"
            style={statusStripLabelButtonStyle}
          >
            {label}
          </Button>
        )}
        {inRecovery ? <Button {...actionProps}>Review recovery</Button> : null}
        {action !== null ? (
          <span id={primaryDescriptionId} style={visuallyHiddenStyle}>
            {status.primaryLabel}
            {status.unresolvedConflictCount > 0
              ? `. ${status.unresolvedConflictCount} unresolved`
              : ""}
          </span>
        ) : null}
      </FieldGroup>
      {showSecondary ? (
        <span
          id={detailId}
          style={
            belowMinimum
              ? statusStripWrappedMessageStyle
              : chromeMode === "compact_desktop" && !inRecovery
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
      {showPresence &&
      !belowMinimum &&
      !(chromeMode === "compact_desktop" && inRecovery) ? (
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

// Layout only: the label sits in the strip's line of status text.
const statusStripLabelButtonStyle = {
  font: "inherit",
  padding: "0.1rem 0.2rem",
  minBlockSize: 0,
} satisfies CSSProperties;
