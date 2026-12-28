import type { Area } from "@cartulary/slide-kit";
import { useId, useState } from "react";
import { FieldLabel } from "../../shared/controls/controls";
import { type ImageGrid, onGrid } from "./imageGrid";

type Field = "x" | "y" | "w" | "h";
type Drafts = Readonly<Record<Field, string>>;

const fields: readonly { readonly field: Field; readonly label: string }[] = [
  { field: "x", label: "X" },
  { field: "y", label: "Y" },
  { field: "w", label: "Width" },
  { field: "h", label: "Height" },
];

const pixelMessage = "Pixel values are whole numbers from 0.";

const texts = (area: Area | null): Drafts =>
  area === null
    ? { x: "", y: "", w: "", h: "" }
    : {
        x: String(area.x),
        y: String(area.y),
        w: String(area.w),
        h: String(area.h),
      };
const areaKey = (area: Area | null) =>
  area === null ? "" : `${area.x} ${area.y} ${area.w} ${area.h}`;

function pixel(text: string): number | null {
  if (!/^\d+$/.test(text)) return null;
  const value = Number(text);
  return Number.isSafeInteger(value) ? value : null;
}

/**
 * X, Y, width and height of an area in the image's stored pixel grid
 * (REQ-RC-126), each a whole number from 0. `area` is what the deck holds,
 * or the area shown when the deck holds none. Once all four fields hold a
 * number the area is handed on, kept on the grid when it is known; the model
 * refuses what a deck cannot hold. Typing that is not handed on stays in its
 * field until it is, or until the field loses focus while there is an area.
 */
export function ImageAreaFields({
  area,
  grid,
  testIds,
  onArea,
  onInvalid,
}: {
  readonly area: Area | null;
  readonly grid: ImageGrid | null;
  readonly testIds?: Readonly<Record<Field, string>>;
  readonly onArea: (area: Area) => void;
  readonly onInvalid: (message: string) => void;
}) {
  const id = useId();
  const key = areaKey(area);
  const [drafts, setDrafts] = useState({ key, values: texts(area) });
  let values = drafts.values;
  // The area changed: here, by another analyst, by an undo or a new grid.
  if (drafts.key !== key) {
    values = texts(area);
    setDrafts({ key, values });
  }

  const input = (field: Field, text: string) => {
    const next = { ...values, [field]: text };
    setDrafts({ key, values: next });
    if (text !== "" && pixel(text) === null) return onInvalid(pixelMessage);
    const [x, y, w, h] = [
      pixel(next.x),
      pixel(next.y),
      pixel(next.w),
      pixel(next.h),
    ];
    if (x === null || y === null || w === null || h === null) return;
    const kept = onGrid({ x, y, w, h }, grid);
    // A value past the image's edge that changes nothing shows the edge.
    if (areaKey(kept) === key) setDrafts({ key, values: texts(area) });
    else onArea(kept);
  };
  const largest: Readonly<Record<Field, number>> | null =
    grid === null
      ? null
      : {
          x: grid.width - 1,
          y: grid.height - 1,
          w: grid.width - Math.min(area?.x ?? 0, grid.width - 1),
          h: grid.height - Math.min(area?.y ?? 0, grid.height - 1),
        };

  return (
    <div className="rb-block-area">
      {fields.map(({ field, label }) => (
        <div className="rb-block-field" key={field}>
          <FieldLabel htmlFor={`${id}-${field}`}>{label}</FieldLabel>
          <input
            className="rb-input"
            data-testid={testIds?.[field]}
            id={`${id}-${field}`}
            inputMode="numeric"
            max={largest?.[field]}
            min={0}
            onBlur={() => {
              // Without an area, the fields hold the analyst's start of one.
              if (area !== null) setDrafts({ key, values: texts(area) });
            }}
            onChange={(event) => input(field, event.target.value)}
            step={1}
            type="number"
            value={values[field]}
          />
        </div>
      ))}
    </div>
  );
}
