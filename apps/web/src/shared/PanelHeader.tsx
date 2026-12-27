import type { CSSProperties, ReactNode, RefObject } from "react";
import { IconButton } from "./controls/controls";
import { Icon } from "./controls/icons";

/**
 * The header of a panel that closes: the line that says what the panel belongs
 * to, the panel's title, and its one close control. The control is an icon
 * button named for what it closes, so every panel of the shell closes the same
 * way and a pointer or a screen reader is told which panel that is.
 */
export function PanelHeader({
  context,
  title,
  titleId,
  closeLabel,
  closeRef,
  closeTestId,
  onClose,
}: {
  readonly context: string;
  readonly title: ReactNode;
  readonly titleId?: string | undefined;
  readonly closeLabel: `Close ${string}`;
  readonly closeRef?: RefObject<HTMLButtonElement | null> | undefined;
  readonly closeTestId?: string | undefined;
  readonly onClose: () => void;
}) {
  return (
    <header style={headerStyle}>
      <div>
        <p style={contextStyle}>{context}</p>
        <h2 id={titleId} style={titleStyle}>
          {title}
        </h2>
      </div>
      <IconButton
        ref={closeRef}
        label={closeLabel}
        data-testid={closeTestId}
        style={closeStyle}
        onClick={onClose}
      >
        <Icon id="close" />
      </IconButton>
    </header>
  );
}

const headerStyle: CSSProperties = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: "var(--ct-spacing-md)",
  minWidth: 0,
  // The side inset is the one a panel's body uses, so a title starts on the
  // edge of the content under it.
  padding: "0.7rem var(--ct-spacing-md)",
  borderBottom: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-2)",
};

const contextStyle: CSSProperties = {
  margin: 0,
  fontSize: "0.69rem",
  lineHeight: 1.2,
  letterSpacing: 0,
  textTransform: "uppercase",
  color: "var(--ct-colors-ink-subtle)",
  fontWeight: 700,
};

const titleStyle: CSSProperties = {
  margin: "0.15rem 0 0",
  fontSize: "1rem",
  lineHeight: 1.2,
};

const closeStyle = { flex: "0 0 auto" } as const;
