import {
  incidentControlsCloseButtonTestId,
  incidentControlsPanelTestId,
  incidentControlsScrollportTestId,
} from "@cartulary/ui-contracts";
import type { ReactNode, RefObject } from "react";
import { PanelHeader } from "../../shared/PanelHeader";
import type { WorkbookIncidentControlsMenuItem } from "../../shared/workbookShellContracts";

type IncidentControlsDrawerProps = {
  readonly activeMenuItem: WorkbookIncidentControlsMenuItem;
  readonly children: ReactNode;
  readonly closeButtonRef: RefObject<HTMLButtonElement | null>;
  readonly onClose: (options: {
    readonly restoreTriggerFocus: boolean;
  }) => void;
};

export function IncidentControlsDrawer({
  activeMenuItem,
  children,
  closeButtonRef,
  onClose,
}: IncidentControlsDrawerProps) {
  return (
    <section
      aria-labelledby="incident-controls-panel-title"
      data-testid={incidentControlsPanelTestId()}
      data-workbook-shell-region="support"
      id={incidentControlsPanelTestId()}
      role="dialog"
      style={supportRegionStyle}
      onKeyDown={(event) => {
        if (
          event.key === "Escape" &&
          !event.defaultPrevented &&
          event.target instanceof Element &&
          event.target.closest('dialog, [role="dialog"]') ===
            event.currentTarget
        ) {
          event.preventDefault();
          onClose({ restoreTriggerFocus: true });
        }
      }}
    >
      <PanelHeader
        context="Controls"
        title={activeMenuItem.label}
        titleId="incident-controls-panel-title"
        closeLabel="Close incident controls"
        closeRef={closeButtonRef}
        closeTestId={incidentControlsCloseButtonTestId()}
        onClose={() => {
          onClose({ restoreTriggerFocus: true });
        }}
      />
      <div
        data-testid={incidentControlsScrollportTestId()}
        style={supportRegionBodyStyle}
      >
        {children}
      </div>
    </section>
  );
}

const supportRegionStyle = {
  position: "absolute" as const,
  zIndex: 12,
  top: "var(--ct-spacing-md)",
  right: "var(--ct-spacing-md)",
  bottom: "var(--ct-spacing-md)",
  display: "grid",
  gridTemplateRows: "auto minmax(0, 1fr)",
  inlineSize: "min(52rem, calc(100% - var(--ct-spacing-xl)))",
  maxInlineSize: "calc(100% - var(--ct-spacing-xl))",
  minBlockSize: 0,
  overflow: "hidden",
  boxSizing: "border-box" as const,
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-sm)",
  background: "var(--ct-colors-surface-1)",
  boxShadow: "var(--ct-elevation-drawer)",
};

const supportRegionBodyStyle = {
  minBlockSize: 0,
  minWidth: 0,
  overflow: "auto",
  padding: "var(--ct-spacing-md)",
};
