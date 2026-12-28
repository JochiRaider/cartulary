import { cartularyFieldHostAttributes } from "@cartulary/ui-contracts";
import { useLayoutEffect, useRef } from "react";
import {
  createDiagramTextView,
  type DiagramTextMarks,
  type DiagramTextView,
} from "./diagramTextView";

export interface DiagramTextFieldProps {
  readonly value: string;
  /** The analyst changed the text; false refuses the change. */
  readonly onChange: (value: string) => boolean;
  /** Focus left the text. */
  readonly onLeave: () => void;
  /** The ID of the element that names the field. */
  readonly labelledBy: string;
  /** The IDs of the messages that describe the field, or null. */
  readonly describedBy: string | null;
  /** A fault keeps the diagram from being drawn. */
  readonly invalid: boolean;
  readonly marks: DiagramTextMarks;
}

/**
 * The drawer's Mermaid text field (design §13.2). The editor library loads
 * with this module, which the drawer asks for when a diagram block's text
 * first shows.
 */
export default function DiagramTextField(props: DiagramTextFieldProps) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<DiagramTextView | null>(null);
  const latest = useRef(props);
  latest.current = props;
  const { value, labelledBy, describedBy, invalid } = props;
  const { invalid: invalidLine, unread: unreadLine } = props.marks;

  useLayoutEffect(() => {
    if (host.current === null) return;
    const now = latest.current;
    const created = createDiagramTextView({
      parent: host.current,
      text: now.value,
      attributes: {
        labelledBy: now.labelledBy,
        describedBy: now.describedBy,
        invalid: now.invalid,
      },
      onChange: (text) => latest.current.onChange(text),
      onLeave: () => latest.current.onLeave(),
    });
    created.setMarks(now.marks);
    view.current = created;
    return () => {
      view.current = null;
      created.destroy();
    };
  }, []);
  useLayoutEffect(() => view.current?.setText(value), [value]);
  useLayoutEffect(
    () => view.current?.setMarks({ invalid: invalidLine, unread: unreadLine }),
    [invalidLine, unreadLine],
  );
  useLayoutEffect(
    () => view.current?.setAttributes({ labelledBy, describedBy, invalid }),
    [labelledBy, describedBy, invalid],
  );
  return (
    <div
      ref={host}
      {...cartularyFieldHostAttributes}
      className="rb-block-mermaid rb-diagram-text"
    />
  );
}
