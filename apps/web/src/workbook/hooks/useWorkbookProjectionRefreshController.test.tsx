import { render, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useWorkbookProjectionRefreshController } from "./useWorkbookProjectionRefreshController";

function ProjectionRefreshHarness({
  loadAssessmentSurface,
  loadEntities,
  loadGenericSurface,
  refreshAuthorization,
  sheetReloadToken,
}: Parameters<typeof useWorkbookProjectionRefreshController>[0]) {
  useWorkbookProjectionRefreshController({
    loadAssessmentSurface,
    loadEntities,
    loadGenericSurface,
    refreshAuthorization,
    sheetReloadToken,
  });
  return null;
}

describe("useWorkbookProjectionRefreshController", () => {
  it("separates initial session/entity loading from sheet projection refresh", async () => {
    const loadAssessmentSurface = vi.fn(async () => undefined);
    const loadEntities = vi.fn(async () => undefined);
    const loadGenericSurface = vi.fn(async () => undefined);
    const refreshAuthorization = vi.fn(async () => undefined);
    const view = render(
      <ProjectionRefreshHarness
        loadAssessmentSurface={loadAssessmentSurface}
        loadEntities={loadEntities}
        loadGenericSurface={loadGenericSurface}
        refreshAuthorization={refreshAuthorization}
        sheetReloadToken={0}
      />,
    );
    await waitFor(() => {
      expect(loadEntities).toHaveBeenCalledTimes(1);
      expect(refreshAuthorization).toHaveBeenCalledTimes(1);
      expect(loadGenericSurface).toHaveBeenCalledTimes(1);
      expect(loadAssessmentSurface).toHaveBeenCalledTimes(1);
    });

    view.rerender(
      <ProjectionRefreshHarness
        loadAssessmentSurface={loadAssessmentSurface}
        loadEntities={loadEntities}
        loadGenericSurface={loadGenericSurface}
        refreshAuthorization={refreshAuthorization}
        sheetReloadToken={1}
      />,
    );
    await waitFor(() => {
      expect(loadEntities).toHaveBeenCalledTimes(2);
      expect(refreshAuthorization).toHaveBeenCalledTimes(1);
      expect(loadGenericSurface).toHaveBeenCalledTimes(2);
      expect(loadAssessmentSurface).toHaveBeenCalledTimes(2);
    });
    // A changed query or recovered reference broker changes the Entity reader.
    // It must not recover authority again and replace that broker in a loop.
    const changedEntityReader = vi.fn(async () => undefined);
    view.rerender(
      <ProjectionRefreshHarness
        loadAssessmentSurface={loadAssessmentSurface}
        loadEntities={changedEntityReader}
        loadGenericSurface={loadGenericSurface}
        refreshAuthorization={refreshAuthorization}
        sheetReloadToken={1}
      />,
    );
    await waitFor(() => expect(changedEntityReader).toHaveBeenCalledTimes(1));
    expect(refreshAuthorization).toHaveBeenCalledTimes(1);
    expect(loadGenericSurface).toHaveBeenCalledTimes(2);
    expect(loadAssessmentSurface).toHaveBeenCalledTimes(2);
  });
});
