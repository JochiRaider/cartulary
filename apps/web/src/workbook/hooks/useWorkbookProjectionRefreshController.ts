import { useEffect } from "react";

export function useWorkbookProjectionRefreshController({
  loadAssessmentSurface,
  loadEntities,
  loadGenericSurface,
  refreshAuthorization,
  sheetReloadToken,
}: {
  readonly loadAssessmentSurface: () => Promise<void>;
  readonly loadEntities: () => Promise<void>;
  readonly loadGenericSurface: () => Promise<void>;
  /** Reads incident authorization once at startup without suspending work. */
  readonly refreshAuthorization: () => Promise<void>;
  readonly sheetReloadToken: number;
}) {
  useEffect(() => {
    void refreshAuthorization();
  }, [refreshAuthorization]);

  useEffect(() => {
    void sheetReloadToken;
    void loadEntities();
  }, [loadEntities, sheetReloadToken]);

  useEffect(() => {
    void sheetReloadToken;
    void loadGenericSurface();
  }, [loadGenericSurface, sheetReloadToken]);

  useEffect(() => {
    void sheetReloadToken;
    void loadAssessmentSurface();
  }, [loadAssessmentSurface, sheetReloadToken]);
}
