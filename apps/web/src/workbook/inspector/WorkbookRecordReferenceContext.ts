import { createContext } from "react";
import type {
  WorkbookRecordReferenceChanges,
  WorkbookRecordReferencePort,
} from "../ports/WorkbookRecordReferencePort";

/**
 * Whether the Referenced by region is expanded. It lives in memory for the
 * browser runtime: it is not saved-view state, a workbook preference, or URL
 * state (Core 03 REQ-03-325).
 */
export class WorkbookRecordReferenceExpansion {
  private expanded = false;
  private readonly listeners = new Set<() => void>();

  getSnapshot = (): boolean => this.expanded;

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  };

  set(expanded: boolean): void {
    if (this.expanded === expanded) return;
    this.expanded = expanded;
    for (const listener of [...this.listeners]) listener();
  }
}

export type WorkbookRecordReferenceRuntime = Readonly<{
  reader: WorkbookRecordReferencePort;
  changes: WorkbookRecordReferenceChanges;
  expansion: WorkbookRecordReferenceExpansion;
}>;

/** Absent outside a workbook shell; the region then does not render. */
export const WorkbookRecordReferenceContext =
  createContext<WorkbookRecordReferenceRuntime | null>(null);
