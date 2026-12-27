export type WorkbookContinuityAnchor = {
  readonly viewSchemaId: string;
  readonly recordId: string;
  readonly fieldKey: string;
};

export type WorkbookContinuitySnapshot = {
  readonly anchor: WorkbookContinuityAnchor | null;
};

type WorkbookContinuityDriver = {
  readonly focus: (
    anchor: WorkbookContinuityAnchor,
    signal: AbortSignal,
  ) => Promise<boolean>;
  readonly select: (anchor: WorkbookContinuityAnchor | null) => void;
};

export type WorkbookContinuityPort = {
  readonly focus: (anchor: WorkbookContinuityAnchor) => Promise<boolean>;
  readonly select: (anchor: WorkbookContinuityAnchor | null) => void;
  readonly clear: () => void;
  readonly snapshot: () => WorkbookContinuitySnapshot;
  readonly dispose: () => void;
};

export function createWorkbookContinuityPort(
  driver: WorkbookContinuityDriver,
): WorkbookContinuityPort {
  let disposed = false;
  let pending: {
    controller: AbortController;
    anchor: WorkbookContinuityAnchor | null;
  } | null = null;
  const cancel = () => {
    pending?.controller.abort();
    pending = null;
  };
  const begin = (anchor: WorkbookContinuityAnchor | null) => {
    cancel();
    const request = { controller: new AbortController(), anchor };
    pending = request;
    return request;
  };
  let selectedAnchor: WorkbookContinuityAnchor | null = null;

  const select = (anchor: WorkbookContinuityAnchor | null) => {
    if (disposed || continuityAnchorsEqual(selectedAnchor, anchor)) {
      return;
    }
    if (pending !== null && !continuityAnchorsEqual(pending.anchor, anchor))
      cancel();
    selectedAnchor = anchor;
    driver.select(anchor);
  };

  return {
    focus: async (anchor) => {
      if (disposed) return false;
      const request = begin(anchor);
      const focused = await driver.focus(anchor, request.controller.signal);
      const current = pending === request && !request.controller.signal.aborted;
      if (pending === request) pending = null;
      return current && focused;
    },
    select,
    clear: () => {
      if (disposed) {
        return;
      }
      cancel();
      selectedAnchor = null;
      driver.select(null);
    },
    snapshot: () => ({ anchor: selectedAnchor }),
    dispose: () => {
      if (disposed) {
        return;
      }
      disposed = true;
      cancel();
      selectedAnchor = null;
      driver.select(null);
    },
  };
}

function continuityAnchorsEqual(
  left: WorkbookContinuityAnchor | null,
  right: WorkbookContinuityAnchor | null,
): boolean {
  return (
    left === right ||
    (left !== null &&
      right !== null &&
      left.viewSchemaId === right.viewSchemaId &&
      left.recordId === right.recordId &&
      left.fieldKey === right.fieldKey)
  );
}
