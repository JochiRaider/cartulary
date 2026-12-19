// A ribbon button (Design §13.2). One that cannot act now stays focusable and
// is announced as unavailable, so focus is not lost.

import type { StableTestId } from "@cartulary/ui-contracts";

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
    <button
      aria-disabled={enabled ? undefined : true}
      className="rb-button rb-button--quiet"
      data-testid={testId}
      onClick={enabled ? onPress : undefined}
      type="button"
    >
      {label}
    </button>
  );
}
