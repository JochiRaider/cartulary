// A ribbon button (Design §13.2). One that cannot act now stays focusable and
// is announced as unavailable, so focus is not lost.

import type { StableTestId } from "@cartulary/ui-contracts";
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
      aria-disabled={enabled ? undefined : true}
      data-testid={testId}
      onClick={enabled ? onPress : undefined}
    >
      {label}
    </Button>
  );
}
