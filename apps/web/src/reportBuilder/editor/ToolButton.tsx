// A ribbon button (Design §13.2). One that cannot act now is unavailable; the
// control layer keeps it focusable while it holds focus, so pressing a
// command until it has nothing left to do does not lose focus. A toggle is a ribbon
// button that is pressed while its tool is armed or its property is on
// (Design §12.2): it is of the same family as the ribbon's commands.

import type { StableTestId } from "@cartulary/ui-contracts";
import type { ComponentProps } from "react";
import { Button } from "../../shared/controls/controls";

export function ToolButton({
  testId,
  label,
  enabled = true,
  onPress,
}: {
  readonly testId?: StableTestId;
  readonly label: string;
  readonly enabled?: boolean;
  readonly onPress: () => void;
}) {
  return (
    <Button
      tone="quiet"
      disabled={!enabled}
      data-testid={testId}
      onClick={onPress}
    >
      {label}
    </Button>
  );
}

export function ToolToggle({
  testId,
  label,
  pressed,
  enabled = true,
  onClick,
  onKeyDown,
}: {
  readonly testId: StableTestId;
  readonly label: string;
  readonly pressed: boolean;
  readonly enabled?: boolean;
  readonly onClick: NonNullable<ComponentProps<typeof Button>["onClick"]>;
  readonly onKeyDown?: ComponentProps<typeof Button>["onKeyDown"];
}) {
  return (
    <Button
      tone="quiet"
      disabled={!enabled}
      aria-pressed={pressed}
      data-testid={testId}
      onClick={onClick}
      onKeyDown={onKeyDown}
    >
      {label}
    </Button>
  );
}
