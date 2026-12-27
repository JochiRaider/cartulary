import { describe, expect, it, vi } from "vitest";
import {
  createWorkbookContinuityPort,
  type WorkbookContinuityAnchor,
} from "./workbookContinuityPort";

const anchor = (
  recordId = "record-1",
  fieldKey = "timeline.activity_synopsis_text",
): WorkbookContinuityAnchor => ({
  fieldKey,
  recordId,
  viewSchemaId: "cartulary.view.timeline.v2",
});

describe("WorkbookContinuityPort", () => {
  it("focuses and selects only stable schema, record, and field identities", async () => {
    const focus = vi.fn(async () => true);
    const select = vi.fn();
    const port = createWorkbookContinuityPort({ focus, select });

    expect(await port.focus(anchor("record-2", "timeline.tags"))).toBe(true);
    port.select(anchor("record-2", "timeline.tags"));

    expect(focus).toHaveBeenCalledWith(
      anchor("record-2", "timeline.tags"),
      expect.any(AbortSignal),
    );
    expect(select).toHaveBeenCalledWith(anchor("record-2", "timeline.tags"));
  });

  it("clears selection and disposes idempotently", async () => {
    const select = vi.fn();
    const port = createWorkbookContinuityPort({
      focus: async () => true,
      select,
    });
    port.select(anchor());

    port.clear();
    expect(port.snapshot().anchor).toBeNull();
    expect(select).toHaveBeenLastCalledWith(null);

    port.dispose();
    port.dispose();
    expect(await port.focus(anchor())).toBe(false);
    port.select(anchor());
    expect(port.snapshot().anchor).toBeNull();
  });
});
