import { useLayoutEffect, useRef, useState } from "react";

/**
 * Decides whether every section label fits as a direct button or the labels
 * fold into the Sections chooser. It measures rendered boxes only and never
 * writes the inspector body's scroll position.
 */
export function useWorkbookInspectorCapacity(labels: string, scope: string) {
  const navigationRef = useRef<HTMLFieldSetElement>(null);
  const measurementRef = useRef<HTMLDivElement>(null);
  const [fits, setFits] = useState(false);
  // biome-ignore lint/correctness/useExhaustiveDependencies: The DOM labels and subject boundary invalidate geometry even though measurement reads the DOM rather than their values.
  useLayoutEffect(() => {
    const container = navigationRef.current;
    const measurement = measurementRef.current;
    if (!container || !measurement) return;
    const measure = () => {
      // Both widths are rendered boxes, so CSS zoom scales them alike.
      // clientWidth would stay unzoomed and fold navigation that fits.
      const available = container.getBoundingClientRect().width;
      const required = measurement.getBoundingClientRect().width;
      setFits(
        document.fonts?.status !== "loading" &&
          available > 0 &&
          required > 0 &&
          required <= available,
      );
    };
    measure();
    const resize =
      typeof ResizeObserver === "undefined"
        ? null
        : new ResizeObserver(measure);
    resize?.observe(container);
    resize?.observe(measurement);
    const spacing = new MutationObserver(measure);
    for (const element of [document.documentElement, document.body, container])
      spacing.observe(element, {
        attributes: true,
        attributeFilter: ["style", "class"],
      });
    document.fonts?.addEventListener("loadingdone", measure);
    window.addEventListener("resize", measure);
    return () => {
      resize?.disconnect();
      spacing.disconnect();
      document.fonts?.removeEventListener("loadingdone", measure);
      window.removeEventListener("resize", measure);
    };
  }, [labels, scope]);
  return { fits, navigationRef, measurementRef };
}
