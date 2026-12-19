// The selection in drawing editing (Design §13.2). A click selects a box,
// group or arrow alone; Shift with a click, or Space, adds it to the
// selection or takes it out. Selecting an arrow also selects its two ends.
// The selection keeps the order chosen: Connect and the Incident panel's
// arrow insertion use its first two boxes. An arrow is held with its ends, so
// after the text changes it never stands for another arrow.
//
// The Step and Dim tools act on the boxes the selection covers, a group's
// boxes included, and Step on its arrows too. The step a box or arrow has is
// the step of the reveal naming it (Report Composition REQ-RC-116), 0 when
// none does; an arrow without an ID has none.

import type { DiagramBody, Flowchart } from "@cartulary/slide-kit";

import type { DrawingPart } from "./drawingGeometry";

export type PickedPart =
  | { readonly kind: "box"; readonly id: string }
  | { readonly kind: "group"; readonly id: string }
  | {
      readonly kind: "arrow";
      readonly index: number;
      readonly from: string;
      readonly to: string;
    };

export const pickedKey = (part: PickedPart | DrawingPart) =>
  part.kind === "arrow" ? `arrow:${part.index}` : `${part.kind}:${part.id}`;

/** A box or group the chart holds by that name. */
function partNamed(chart: Flowchart, id: string): PickedPart | null {
  if (chart.boxes.some((box) => box.id === id)) return { kind: "box", id };
  if (chart.groups.some((group) => group.id === id))
    return { kind: "group", id };
  return null;
}

function pickedOf(chart: Flowchart, part: DrawingPart): PickedPart | null {
  if (part.kind !== "arrow") return partNamed(chart, part.id);
  const arrow = chart.arrows[part.index];
  return arrow === undefined
    ? null
    : { kind: "arrow", index: part.index, from: arrow.from, to: arrow.to };
}

/** The parts of a selection the chart still holds, in their order. */
export function selectionNow(
  chart: Flowchart,
  picked: readonly PickedPart[],
): PickedPart[] {
  return picked.filter((part) => {
    if (part.kind !== "arrow") return partNamed(chart, part.id) !== null;
    const arrow = chart.arrows[part.index];
    return arrow?.from === part.from && arrow.to === part.to;
  });
}

/** The selection after choosing `part`, alone or, with `add`, as a toggle. */
export function pick(
  chart: Flowchart,
  current: readonly PickedPart[],
  part: DrawingPart,
  add: boolean,
): PickedPart[] {
  const chosen = pickedOf(chart, part);
  const now = selectionNow(chart, current);
  if (chosen === null) return now;
  const key = pickedKey(chosen);
  if (add && now.some((each) => pickedKey(each) === key))
    return now.filter((each) => pickedKey(each) !== key);
  const next = add ? [...now, chosen] : [chosen];
  if (chosen.kind === "arrow")
    for (const end of [chosen.from, chosen.to]) {
      const named = partNamed(chart, end);
      if (
        named !== null &&
        !next.some((each) => pickedKey(each) === pickedKey(named))
      )
        next.push(named);
    }
  return next;
}

/** The selected boxes, in the order chosen. */
export const pickedBoxes = (picked: readonly PickedPart[]) =>
  picked.flatMap((part) => (part.kind === "box" ? [part.id] : []));

/** Whether a box is in the group or in a group inside it. */
function inGroup(chart: Flowchart, box: string, group: string): boolean {
  let at = chart.boxes.find((each) => each.id === box)?.group ?? null;
  const seen = new Set<string>();
  while (at !== null && !seen.has(at)) {
    if (at === group) return true;
    seen.add(at);
    at = chart.groups.find((each) => each.id === at)?.parent ?? null;
  }
  return false;
}

/** The boxes and arrows the Step and Dim tools act on. */
export function pickedTargets(
  chart: Flowchart,
  picked: readonly PickedPart[],
): { readonly boxes: readonly string[]; readonly arrows: readonly number[] } {
  const boxes = new Set<string>();
  const arrows = new Set<number>();
  for (const part of picked)
    if (part.kind === "box") boxes.add(part.id);
    else if (part.kind === "arrow") arrows.add(part.index);
    else
      for (const box of chart.boxes)
        if (inGroup(chart, box.id, part.id)) boxes.add(box.id);
  return { boxes: [...boxes], arrows: [...arrows] };
}

/**
 * Each box's and named arrow's step, by name; absent means always shown. A
 * name in several reveals shows once the last of them does, as the slide kit
 * draws it.
 */
export function revealSteps(diagram: DiagramBody): ReadonlyMap<string, number> {
  const steps = new Map<string, number>();
  for (const reveal of diagram.reveals)
    for (const name of [...reveal.boxes, ...reveal.arrows])
      steps.set(name, Math.max(steps.get(name) ?? 0, reveal.step));
  return steps;
}

/** The step of each target, 0 for always shown. */
export function targetSteps(
  chart: Flowchart,
  diagram: DiagramBody,
  targets: ReturnType<typeof pickedTargets>,
): number[] {
  const steps = revealSteps(diagram);
  return [
    ...targets.boxes.map((box) => steps.get(box) ?? 0),
    ...targets.arrows.map((index) => {
      const id = chart.arrows[index]?.id ?? null;
      return id === null ? 0 : (steps.get(id) ?? 0);
    }),
  ];
}
