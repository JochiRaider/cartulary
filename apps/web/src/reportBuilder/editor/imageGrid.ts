// The stored pixel grid of an image block's file (Report Composition
// REQ-RC-126), read through Evidence's preview like the slide view reads it,
// so the crop and cover fields can start from the whole image and stay on it.

import type { Area, ImageBody } from "@cartulary/slide-kit";
import { useEffect, useState } from "react";

import { useBuilder } from "../builderContext";

export interface ImageGrid {
  readonly width: number;
  readonly height: number;
}

/** The two controls ask the same store that paints the slide. */
export function useImageGrid(image: ImageBody | null) {
  const {
    slideView: { images },
  } = useBuilder();
  const record = image?.evidence_record_id;
  const digest = image?.file_sha256;
  const [read, setRead] = useState<{
    record: string;
    digest: string;
    grid: ImageGrid | null;
    retry?: () => void;
  } | null>(null);
  useEffect(() => {
    if (!record || !digest) return;
    let controller: AbortController | null = null;
    function open(record: string, digest: string) {
      controller?.abort();
      const next = new AbortController();
      controller = next;
      images.grid(record, digest, next.signal).then(
        (grid) => {
          if (next.signal.aborted) return;
          if (grid.kind === "grid") setRead({ record, digest, grid });
          else if (grid.reason === "temporary")
            setRead({
              record,
              digest,
              grid: null,
              retry: () => {
                if (next.signal.aborted) return;
                setRead(null);
                open(record, digest);
              },
            });
          else setRead(null);
        },
        () => undefined,
      );
    }
    open(record, digest);
    const stop = images.onInvalidate(
      (affected, reason, _refusal, replacement) => {
        // Restoration spares the original digest from eviction, but the
        // mounted controls lost their grid when it was replaced.
        if (replacement === digest && affected(record, "")) {
          open(record, digest);
          return;
        }
        if (!affected(record, digest)) return;
        controller?.abort();
        setRead(null);
        if (reason === "forget") open(record, digest);
      },
    );
    return () => {
      stop();
      controller?.abort();
    };
  }, [images, record, digest]);
  return read && read.record === record && read.digest === digest
    ? read
    : { grid: null, retry: undefined };
}

/** The whole image as an area. */
export const wholeImage = (grid: ImageGrid): Area => ({
  x: 0,
  y: 0,
  w: grid.width,
  h: grid.height,
});

/**
 * An area kept on the grid: its corner inside the image and its size no
 * larger than the image beyond that corner. Without a grid it is unchanged.
 */
export function onGrid(area: Area, grid: ImageGrid | null): Area {
  if (grid === null) return area;
  const x = Math.min(area.x, grid.width - 1);
  const y = Math.min(area.y, grid.height - 1);
  return {
    x,
    y,
    w: Math.min(area.w, grid.width - x),
    h: Math.min(area.h, grid.height - y),
  };
}
