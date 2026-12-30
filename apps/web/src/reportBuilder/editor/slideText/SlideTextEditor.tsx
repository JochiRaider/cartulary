import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { type Ref, useImperativeHandle, useLayoutEffect, useRef } from "react";

import {
  createSlideTextView,
  type SlideTextFrame,
  type SlideTextOptions,
  type SlideTextView,
} from "./slideTextView";

/** What the ribbon's text tools ask of the open editor. */
export type SlideTextHandle = Pick<SlideTextView, "focus" | "run">;

export interface SlideTextEditorProps extends SlideTextOptions {
  readonly ref: Ref<SlideTextHandle>;
  /** The slide's scale on the screen. */
  readonly scale: number;
}

/**
 * A text block's in-place editor (Design §13.2), over the block the slide kit
 * drew. The editor library loads with this module. It takes focus as it
 * opens; its caller decides when the edit ends.
 */
export default function SlideTextEditor(props: SlideTextEditorProps) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<SlideTextView | null>(null);
  const latest = useRef(props);
  latest.current = props;
  const { content, frame, scale } = props;
  const { x, y, width, height, size, dimmed, compact, smallTextSize } = frame;

  useLayoutEffect(() => {
    if (host.current === null) return;
    const now = latest.current;
    const created = createSlideTextView(host.current, {
      content: now.content,
      frame: now.frame,
      at: now.at,
      onChange: (...change) => latest.current.onChange(...change),
      onShown: (shown) => latest.current.onShown(shown),
      onForms: (forms) => latest.current.onForms(forms),
      onLeave: () => latest.current.onLeave(),
      onTools: () => latest.current.onTools(),
    });
    view.current = created;
    created.focus();
    return () => {
      view.current = null;
      created.destroy();
    };
  }, []);
  useLayoutEffect(() => view.current?.setContent(content), [content]);
  useLayoutEffect(() => {
    const next: SlideTextFrame = {
      x,
      y,
      width,
      height,
      size,
      dimmed,
      compact,
      smallTextSize,
    };
    view.current?.setFrame(next);
  }, [x, y, width, height, size, dimmed, compact, smallTextSize]);
  useImperativeHandle(
    props.ref,
    () => ({
      focus: () => view.current?.focus(),
      run: (command) => view.current?.run(command),
    }),
    [],
  );
  return (
    <div
      className="rb-canvas-text-editor"
      data-testid={reportBuilderTestId("canvas-text-editor")}
      ref={host}
      style={{ transform: `scale(${scale})` }}
    />
  );
}
