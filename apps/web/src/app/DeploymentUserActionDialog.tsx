import type { CSSProperties, ReactNode, RefObject } from "react";
import { PanelHeader } from "../shared/PanelHeader";
import { AccountDialog } from "./AccountDialog";

/**
 * A reviewed deployment-user action: a modal form under the shell's panel
 * header. The header's close control and the form's own Cancel both dismiss
 * it through the dialog, so it closes once whichever is used.
 */
export function DeploymentUserActionDialog({
  label,
  context,
  title,
  closeLabel,
  onClose,
  onSubmit,
  fallbackFocusRef,
  children,
}: {
  label: string;
  context: string;
  title: string;
  closeLabel: `Close ${string}`;
  onClose: () => void;
  onSubmit: () => void;
  fallbackFocusRef?: RefObject<HTMLElement | null> | undefined;
  children: (dismiss: () => void) => ReactNode;
}) {
  return (
    <AccountDialog
      label={label}
      onClose={onClose}
      style={dialogStyle}
      fallbackFocusRef={fallbackFocusRef}
    >
      {(dismiss) => (
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            onSubmit();
          }}
        >
          <PanelHeader
            context={context}
            title={title}
            closeLabel={closeLabel}
            onClose={dismiss}
          />
          <div style={bodyStyle}>{children(dismiss)}</div>
        </form>
      )}
    </AccountDialog>
  );
}

const dialogStyle: CSSProperties = {
  width: "min(44rem, 100%)",
  overflow: "auto",
  padding: 0,
  borderRadius: "var(--ct-rounded-md)",
  border: "var(--ct-border-strong)",
  background: "var(--ct-colors-surface-1)",
  boxShadow: "var(--ct-elevation-panel)",
};

const bodyStyle: CSSProperties = {
  display: "grid",
  gap: "var(--ct-spacing-md)",
  padding: "var(--ct-spacing-md)",
};
