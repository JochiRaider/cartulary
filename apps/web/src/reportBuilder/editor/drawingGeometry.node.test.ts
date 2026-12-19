import type { FlowchartPlaces } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import {
  boxStep,
  boxStepLarge,
  drawingControls,
  drawingFit,
  drawnPointOnSlide,
  labelRect,
  movedBox,
  steppedBox,
} from "./drawingGeometry";

const places: FlowchartPlaces = {
  view: { x: -8, y: -8, width: 200, height: 100 },
  boxes: [
    { id: "a", rect: { x: 0, y: 10, width: 40, height: 20 } },
    { id: "b", rect: { x: 120, y: 10, width: 41, height: 21 } },
  ],
  groups: [{ id: "g", rect: { x: -4, y: 0, width: 180, height: 60 } }],
  arrows: [
    {
      index: 0,
      id: null,
      from: "a",
      to: "b",
      start: { x: 40, y: 20 },
      middle: { x: 80, y: 20 },
      end: { x: 120, y: 20 },
    },
  ],
};

// A 400 by 300 block: the 200 by 100 view box fits at scale 2, centred down.
const block = { x: 100, y: 50, width: 400, height: 300 };

describe("drawing geometry", () => {
  it("fits the drawing's view box into its block as the slide kit draws it, centred at the largest scale", () => {
    const fit = drawingFit(block, places.view);
    expect(fit).toEqual({ scale: 2, originX: 116, originY: 116 });
    if (fit === null) return;
    expect(drawnPointOnSlide(fit, { x: -8, y: -8 })).toEqual({
      x: 100,
      y: 100,
    });
    expect(drawnPointOnSlide(fit, { x: 192, y: 92 })).toEqual({
      x: 500,
      y: 300,
    });
    expect(drawingFit(block, { ...places.view, width: 0 })).toBeNull();
    expect(drawingFit({ ...block, height: 0 }, places.view)).toBeNull();
  });

  it("places a control on each box, along each group's title band and on each arrow's middle, in that Tab order, and a label field at least 160 px wide centred on its part", () => {
    const fit = drawingFit(block, places.view);
    if (fit === null) throw new Error("no fit");
    // Two screen pixels per slide unit: handles are 16 px, 8 slide units.
    const controls = drawingControls(places, fit, 2);
    expect(controls.map((control) => control.part)).toEqual([
      { kind: "box", id: "a" },
      { kind: "box", id: "b" },
      { kind: "group", id: "g" },
      { kind: "arrow", index: 0 },
    ]);
    expect(controls[0]?.rect).toEqual({
      x: 116,
      y: 136,
      width: 80,
      height: 40,
    });
    expect(controls[2]?.rect).toEqual({
      x: 108,
      y: 116,
      width: 360,
      height: 30,
    });
    expect(controls[3]?.rect).toEqual({ x: 272, y: 152, width: 8, height: 8 });
    // A low group keeps a band the handle's size, never taller than itself.
    const band = (height: number) =>
      drawingControls(
        {
          ...places,
          groups: [{ id: "g", rect: { x: 0, y: 0, width: 50, height } }],
        },
        fit,
        2,
      )[2]?.rect.height;
    expect(band(6)).toBe(8);
    expect(band(3)).toBe(6);
    // The label field is 28 screen px tall and at least 160 px wide.
    const [boxA, , , arrow] = controls;
    if (boxA === undefined || arrow === undefined) throw new Error("controls");
    expect(labelRect(boxA, 2)).toEqual({
      x: 116,
      y: 149,
      width: 80,
      height: 14,
    });
    expect(labelRect(arrow, 2)).toEqual({
      x: 236,
      y: 149,
      width: 80,
      height: 14,
    });
    expect(labelRect(boxA, 1)).toEqual({
      x: 76,
      y: 142,
      width: 160,
      height: 28,
    });
  });

  it("moves a box's centre by a drag or an arrow key, in whole drawing units, stepping from a placement not yet drawn", () => {
    const fit = drawingFit(block, places.view);
    if (fit === null) throw new Error("no fit");
    // 25 slide units right is 12.5 drawing units; the centre was 20, 20.
    expect(movedBox(places, fit, "a", { x: 25, y: -7 })).toEqual({
      box: "a",
      x: 33,
      y: 17,
    });
    expect(movedBox(places, fit, "gone", { x: 0, y: 0 })).toBeNull();
    // b's centre is 140.5, 20.5: a step lands on whole units.
    expect(steppedBox(places, [], "b", "ArrowRight", false)).toEqual({
      box: "b",
      x: 151,
      y: 21,
    });
    expect(steppedBox(places, [], "b", "ArrowUp", true)).toEqual({
      box: "b",
      x: 141,
      y: 21 - boxStepLarge,
    });
    expect(steppedBox(places, [], "a", "ArrowLeft", false)?.x).toBe(
      20 - boxStep,
    );
    expect(steppedBox(places, [], "a", "Enter", false)).toBeNull();
    // A placement not yet drawn is where the next step starts.
    expect(
      steppedBox(places, [{ box: "a", x: 30, y: 20 }], "a", "ArrowDown", false),
    ).toEqual({ box: "a", x: 30, y: 20 + boxStep });
    expect(steppedBox(places, [], "gone", "ArrowDown", false)).toBeNull();
  });
});
