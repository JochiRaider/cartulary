import { type CSSProperties, Fragment, type ReactNode } from "react";
import { useTransientMessageController } from "./useTransientMessageController";

/**
 * One thing a workspace reports on the status strip, beside the workbook's
 * own save state. A state stays while it is true. A confirmation tells of a
 * finished action and leaves on the clock of Design §10.7. An error stays
 * until it is resolved, and is announced at once.
 */
export type WorkspaceStatusItem =
  | { readonly kind: "state"; readonly text: string }
  | {
      readonly kind: "confirmation";
      readonly text: string;
      /** Ends the confirmation where it is kept, when its time is up. */
      readonly onDismiss: () => void;
    }
  | { readonly kind: "error"; readonly text: string };

/** A workspace's status: its items in reading order, each reported once. */
export interface WorkspaceStatus {
  readonly items: readonly WorkspaceStatusItem[];
  /** Test ID of the line that the states and confirmations share. */
  readonly testId?: string;
}

/**
 * The shell's status strip, complete, as a workspace receives it: called with
 * the workspace's status, it returns the strip to place as the last row.
 */
export type WorkspaceStatusStrip = (status?: WorkspaceStatus) => ReactNode;

/**
 * A workspace's status as the strip shows it. This is the one place that
 * joins the items, gives them their live regions and times a confirmation,
 * so every workspace's status reads and behaves alike.
 */
export function WorkspaceStatusLine({
  status,
}: {
  readonly status: WorkspaceStatus;
}) {
  const said = status.items.filter((item) => item.kind !== "error");
  const errors = status.items.filter((item) => item.kind === "error");
  return (
    <>
      <span
        aria-atomic="true"
        aria-live="polite"
        data-testid={status.testId}
        role="status"
      >
        {said.map((item, index) => (
          <Fragment key={`${item.kind}:${item.text}`}>
            {index === 0 ? null : separator}
            {item.kind === "confirmation" ? (
              <Confirmation text={item.text} onDismiss={item.onDismiss} />
            ) : (
              item.text
            )}
          </Fragment>
        ))}
      </span>
      {errors.map((item, index) => (
        <Fragment key={item.text}>
          {index === 0 && said.length === 0 ? null : separator}
          <span aria-atomic="true" role="alert" style={errorStyle}>
            Error: {item.text}
          </span>
        </Fragment>
      ))}
    </>
  );
}

// An actionless confirmation: it leaves after its visible, unpaused time, and
// the pointer resting on it holds it.
function Confirmation({
  text,
  onDismiss,
}: {
  readonly text: string;
  readonly onDismiss: () => void;
}) {
  const { onMouseEnter, onMouseLeave } = useTransientMessageController({
    actionAvailable: false,
    enabled: true,
    messageKey: text,
    onDismiss,
  });
  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: a pointer resting on a timed message holds its clock (Design §10.7); the message is text, not a control.
    <span onMouseEnter={onMouseEnter} onMouseLeave={onMouseLeave}>
      {text}
    </span>
  );
}

const separator = " · ";

const errorStyle = {
  color: "var(--ct-colors-semantic-destructive)",
} satisfies CSSProperties;
