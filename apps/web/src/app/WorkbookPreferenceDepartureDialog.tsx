import type { RefObject } from "react";
import { Button } from "../shared/controls/controls";
import type { WorkbookPreferenceController } from "../workbook/preferences/WorkbookPreferenceController";
import { useWorkbookPreferencesSnapshot } from "../workbook/preferences/WorkbookPreferencesPanel";
import { AccountDialog } from "./AccountDialog";
export function WorkbookPreferenceDepartureDialog({
  controller,
  fallbackFocusRef,
}: {
  controller: WorkbookPreferenceController;
  fallbackFocusRef?: RefObject<HTMLElement | null> | undefined;
}) {
  const state = useWorkbookPreferencesSnapshot(controller);
  if (!state?.departure) return null;
  return (
    <AccountDialog
      style={{
        display: "grid",
        gap: "var(--ct-spacing-md)",
        padding: "var(--ct-spacing-lg)",
        background: "var(--ct-colors-surface-1)",
        color: "var(--ct-colors-ink)",
        border: "var(--ct-border-hairline)",
        maxInlineSize: "var(--ct-layout-viewBarOverlayMaxInlineSize)",
      }}
      labelledBy="preference-departure-title"
      describedBy="preference-departure-description"
      fallbackFocusRef={fallbackFocusRef}
      onClose={() => controller.resolveDeparture("stay")}
    >
      {(dismiss) => (
        <>
          <h2 id="preference-departure-title">
            Leave workbook preference recovery?
          </h2>
          <p id="preference-departure-description">
            Leaving discards this incident's preference changes that are still
            running or whose outcome is unknown. It does not cancel them, and it
            does not show whether they went through.
          </p>
          <Button tone="secondary" onClick={dismiss}>
            Stay
          </Button>
          <Button
            tone="secondary"
            onClick={() => controller.resolveDeparture("discard")}
          >
            Leave and forget recovery
          </Button>
        </>
      )}
    </AccountDialog>
  );
}
