import {
  type CSSProperties,
  createContext,
  type ReactNode,
  useContext,
} from "react";
import { createPortal } from "react-dom";

// Only a presentation destination. Query/editor state stays with its controller.
export const WorkbookQuerySummaryHost = createContext<
  HTMLElement | null | undefined
>(undefined);

export function WorkbookQuerySummarySlot({
  children,
}: {
  readonly children: ReactNode;
}) {
  const host = useContext(WorkbookQuerySummaryHost);
  if (host === undefined) return children;
  return host === null ? null : createPortal(children, host);
}

/** The container whose width decides what the query strip shows. */
export const workbookQuerySummaryContainer = "workbook-query-summary";

// The host spans the surface, so its width is the width the shell takes its
// band from, also under page zoom.
export const workbookQuerySummaryHostStyle = {
  containerName: workbookQuerySummaryContainer,
  containerType: "inline-size",
  gridRow: 2,
  minWidth: 0,
  position: "relative",
  zIndex: 8,
} satisfies CSSProperties;
