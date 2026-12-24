import { useLayoutEffect, useMemo, useState } from "react";
import { recordReadLimit } from "../../services/incidentRecordCatalog";
import { Button } from "../../shared/controls/controls";
import { temporaryUnavailabilityText } from "../../shared/publicError";
import { useBuilder } from "../builderContext";

type Page<T> =
  | { kind: "page"; items: readonly T[] }
  | { kind: "failed" | "refused" | "temporary" };
type Result<T> = {
  items: readonly T[];
  temporary?: boolean;
  retry?: () => void;
};

// REQ-01-720 limits each request. Keep partial batches private, and resume
// at the failed batch only while the same selection remains authorized.
export function useLinkedRecords<T extends { readonly recordId: string }>(
  ids: readonly string[],
  read: (batch: string[], signal: AbortSignal) => Promise<Page<T>>,
  slideId?: string | null,
): Result<T> {
  const { accessSuspended } = useBuilder();
  const key = ids.join(" ");
  const selection = useMemo(
    () => ({ key, read, slideId, accessSuspended }),
    [key, read, slideId, accessSuspended],
  );
  const [result, publish] = useState<
    (Result<T> & { selection: typeof selection }) | null
  >(null);
  useLayoutEffect(() => {
    const { key, read, accessSuspended } = selection;
    const setResult = (next: Result<T>) => publish({ ...next, selection });
    if (accessSuspended || !key) return;
    const controller = new AbortController();
    const unique = [...new Set(key.split(" "))];
    const items: T[] = [];
    let at = 0;
    let pending = false;
    async function resume() {
      if (pending || controller.signal.aborted) return;
      pending = true;
      setResult({ items: [] });
      while (at < unique.length) {
        const batch = unique.slice(at, at + recordReadLimit);
        const page = await read(batch, controller.signal);
        if (controller.signal.aborted) return;
        if (page.kind !== "page") {
          pending = false;
          if (page.kind !== "refused")
            setResult({
              items: [],
              temporary: page.kind === "temporary",
              retry: resume,
            });
          return;
        }
        const byId = new Map(page.items.map((item) => [item.recordId, item]));
        for (const id of batch) {
          const item = byId.get(id);
          if (item) items.push(item);
        }
        at += batch.length;
      }
      setResult({ items });
    }
    void resume();
    return () => controller.abort();
  }, [selection]);
  return result?.selection === selection ? result : { items: [] };
}

export function LinkedReadFailure({
  retry,
  temporary,
}: {
  temporary: boolean | undefined;
  retry: (() => void) | undefined;
}) {
  return retry ? (
    <div className="rb-error" role="status">
      {temporary
        ? temporaryUnavailabilityText()
        : "Attached screenshots could not be loaded."}{" "}
      <Button tone="secondary" onClick={retry}>
        Retry attached screenshots
      </Button>
    </div>
  ) : null;
}
