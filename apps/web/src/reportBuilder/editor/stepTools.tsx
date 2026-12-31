// The ribbon's step and dim tools (Design §13.2). The step control shows the
// slide at any of its steps as presenting shows it. The Step menu sets the
// step from which the selected content appears: `Always shown`, or a step
// from 1 to one past the slide's last step, at most 20; the current choice is
// marked, and none is when the selected parts appear on different steps.
// Dim turns dimming on for the selection, or off when all of it is dimmed.

import {
  type Block,
  deckLimits,
  type Slide,
  slideStepCount,
} from "@cartulary/slide-kit";
import {
  reportBuilderTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";
import { FieldGroup } from "../../shared/controls/controls";

import { MenuButton, type MenuEntry } from "../../shared/controls/MenuButton";
import { ToolButton, ToolToggle } from "./ToolButton";

/** The steps a choice can name: 1 to one past the slide's last, at most 20. */
function stepChoices(slide: Slide): number {
  return Math.min(slideStepCount(slide), deckLimits.step);
}

/** A step for the analyst: 0 is `Always shown`. */
const stepName = (step: number) =>
  step === 0 ? "Always shown" : `Step ${step}`;

/**
 * The view of a slide that first shows content of reveal `step`. Views are
 * counted from 1, the first holding only step 0 (Report Composition Table
 * 4-A: step 0 shows at once, a higher step appears on that click).
 */
export const viewOfStep = (step: number) => step + 1;

/**
 * The step control's words for a view, numbered as the Step menu numbers
 * steps: `Start`, then `Step 1 of 2` and so on.
 */
const viewName = (view: number, views: number) =>
  view <= 1 ? "Start" : `Step ${view - 1} of ${views - 1}`;

/** The step shared by every value, or null when they differ or are none. */
export function commonStep(steps: readonly number[]): number | null {
  const [first, ...rest] = steps;
  return first !== undefined && rest.every((step) => step === first)
    ? first
    : null;
}

export function StepNavigation({
  steps,
  shownStep,
  onStep,
}: {
  readonly steps: number;
  readonly shownStep: number;
  readonly onStep: (step: number) => void;
}) {
  if (steps <= 1) return null;
  return (
    <FieldGroup aria-label="Steps" className="rb-ribbon-group rb-ribbon-steps">
      <ToolButton
        enabled={shownStep > 1}
        icon="step_previous"
        label="Previous step"
        onPress={() => onStep(shownStep - 1)}
        testId={reportBuilderTestId("step-previous")}
      />
      <span data-testid={reportBuilderTestId("step-status")}>
        {viewName(shownStep, steps)}
      </span>
      <ToolButton
        enabled={shownStep < steps}
        icon="step_next"
        label="Next step"
        onPress={() => onStep(shownStep + 1)}
        testId={reportBuilderTestId("step-next")}
      />
    </FieldGroup>
  );
}

export function StepMenu({
  slide,
  current,
  enabled,
  subject,
  testId,
  onChoose,
}: {
  readonly slide: Slide;
  /** The selection's step, or null when its parts differ. */
  readonly current: number | null;
  readonly enabled: boolean;
  /** What the menu sets the step of, for its accessible name. */
  readonly subject: string;
  readonly testId: StableTestId;
  readonly onChoose: (step: number) => void;
}) {
  const items: MenuEntry[] = Array.from(
    { length: stepChoices(slide) + 1 },
    (_, step) => ({
      key: String(step),
      label: stepName(step),
      checked: current === step,
      onSelect: () => onChoose(step),
    }),
  );
  return (
    <MenuButton
      enabled={enabled}
      icon="step"
      items={items}
      label="Step"
      menuLabel={`Step of ${subject}`}
      testId={testId}
    />
  );
}

export function DimToggle({
  pressed,
  enabled,
  testId,
  onToggle,
}: {
  /** Everything the toggle acts on is dimmed now. */
  readonly pressed: boolean;
  readonly enabled: boolean;
  readonly testId: StableTestId;
  readonly onToggle: () => void;
}) {
  return (
    <ToolToggle
      enabled={enabled}
      icon="dim"
      label="Dim"
      pressed={pressed}
      testId={testId}
      onClick={onToggle}
    />
  );
}

/** Step and Dim for the selected block, also while its text is edited. */
export function BlockStepTools({
  slide,
  block,
  onStep,
  onDim,
}: {
  readonly slide: Slide;
  /** The selected block; null when there is none. */
  readonly block: Block | null;
  /** Sets the block's step; 0 shows it always. */
  readonly onStep: (step: number) => void;
  readonly onDim: (dimmed: boolean) => void;
}) {
  const dimmed = block?.dimmed ?? false;
  return (
    <FieldGroup aria-label="Steps and dimming" className="rb-ribbon-group">
      <StepMenu
        current={block?.step ?? null}
        enabled={block !== null}
        onChoose={onStep}
        slide={slide}
        subject="the selected block"
        testId={reportBuilderTestId("step-menu")}
      />
      <DimToggle
        enabled={block !== null}
        onToggle={() => onDim(!dimmed)}
        pressed={dimmed}
        testId={reportBuilderTestId("dim")}
      />
    </FieldGroup>
  );
}
