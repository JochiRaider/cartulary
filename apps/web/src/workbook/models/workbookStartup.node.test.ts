import { describe, expect, it } from "vitest";
import type { SheetRef } from "../../shared/sheetRef";
import {
  normalizeWorkbookStartupSelection,
  workbookStartupQueryFromURLParams,
} from "./workbookStartup";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  timelineViewSchemaId,
} from "./workbookSurfaceRegistry";

const savedViewId = "11111111-1111-4111-8111-111111111111";

function viewSchemaRef(viewSchemaId: string): SheetRef {
  return { kind: "view_schema", id: viewSchemaId };
}

function savedViewRef(id: string): SheetRef {
  return { kind: "saved_view", id };
}

function extensionWorkspaceRef(): SheetRef {
  return {
    kind: "extension_workspace",
    extension_profile_id: "network_flow_activity",
    workspace_key: "network_analysis",
  };
}

describe("workbook startup model", () => {
  it("forwards only the sheet_ref members of a startup URL", () => {
    expect(
      workbookStartupQueryFromURLParams(
        new URLSearchParams({ view_schema_id: hostsViewSchemaId }),
      ),
    ).toEqual({
      sheetRefId: hostsViewSchemaId,
      sheetRefKind: "view_schema",
    });

    expect(
      workbookStartupQueryFromURLParams(
        new URLSearchParams({
          ignored: "not-forwarded",
          sheet_ref_id: savedViewId,
          sheet_ref_kind: "saved_view",
        }),
      ),
    ).toEqual({
      sheetRefId: savedViewId,
      sheetRefKind: "saved_view",
    });

    expect(
      workbookStartupQueryFromURLParams(
        new URLSearchParams({
          extension_profile_id: "network_flow_activity",
          sheet_ref_id: "network_analysis",
          sheet_ref_kind: "extension_workspace",
          workspace_key: "legacy-alias-is-not-forwarded",
        }),
      ),
    ).toEqual({
      extensionProfileId: "network_flow_activity",
      sheetRefId: "network_analysis",
      sheetRefKind: "extension_workspace",
    });
  });

  it("rejects unsupported startup sheet_ref kinds at the frontend boundary", () => {
    expect(
      workbookStartupQueryFromURLParams(
        new URLSearchParams({
          sheet_ref_id: "legacy-surface",
          sheet_ref_kind: "legacy_workspace",
        }),
      ),
    ).toEqual({
      sheetRefId: "legacy-surface",
      sheetRefKind: "legacy_workspace",
    });

    expect(
      normalizeWorkbookStartupSelection({
        cleared_pointers: [],
        default_sheet_ref: null,
        home_sheet_ref: null,
        incident_id: "incident-1",
        selected_saved_view: null,
        selected_sheet_ref: { kind: "legacy_workspace", id: "legacy-surface" },
        selected_view_schema_id: timelineViewSchemaId,
        source: "explicit",
      }),
    ).toBeNull();

    const normalized = normalizeWorkbookStartupSelection({
      cleared_pointers: [
        {
          reason_code: "unsupported_sheet_ref_kind",
          sheet_ref: { kind: "legacy_workspace", id: "legacy-surface" },
          source: "home",
        },
      ],
      default_sheet_ref: null,
      home_sheet_ref: null,
      incident_id: "incident-1",
      selected_saved_view: null,
      selected_sheet_ref: viewSchemaRef(timelineViewSchemaId),
      selected_view_schema_id: timelineViewSchemaId,
      source: "timeline",
    });
    expect(normalized?.clearedPointers).toEqual([
      {
        reasonCode: "unsupported_sheet_ref_kind",
        sheetRef: { kind: "legacy_workspace", id: "legacy-surface" },
        source: "home",
      },
    ]);
  });

  it("rejects backend startup selections with non-standardized view_schema_id", () => {
    expect(
      normalizeWorkbookStartupSelection({
        cleared_pointers: [],
        default_sheet_ref: null,
        home_sheet_ref: null,
        incident_id: "incident-1",
        selected_saved_view: null,
        selected_sheet_ref: {
          kind: "view_schema",
          id: "cartulary.view.experimental.v1",
        },
        selected_view_schema_id: "cartulary.view.experimental.v1",
        source: "explicit",
      }),
    ).toBeNull();
  });

  it("applies selected saved-view identity without collapsing base view_schema_id", () => {
    const selected = normalizeWorkbookStartupSelection({
      cleared_pointers: [],
      default_sheet_ref: null,
      home_sheet_ref: savedViewRef(savedViewId),
      incident_id: "incident-1",
      selected_saved_view: {
        saved_view_id: savedViewId,
        view_schema_id: evidenceViewSchemaId,
      },
      selected_sheet_ref: savedViewRef(savedViewId),
      selected_view_schema_id: evidenceViewSchemaId,
      source: "home",
    });

    expect(selected).toMatchObject({
      selectedSheetRef: savedViewRef(savedViewId),
      selectedViewSchemaId: evidenceViewSchemaId,
      source: "home",
    });
    if (selected?.selectedSheetRef.kind !== "saved_view") {
      throw new Error("expected saved-view startup identity");
    }
    expect(selected.selectedSheetRef.id).not.toBe(
      selected.selectedViewSchemaId,
    );
    expect(selected?.selectedSavedView).toMatchObject({
      saved_view_id: savedViewId,
      view_schema_id: evidenceViewSchemaId,
    });
  });

  it("preserves extension workspace identity with no base schema or saved view", () => {
    const selected = normalizeWorkbookStartupSelection({
      cleared_pointers: [],
      default_sheet_ref: null,
      home_sheet_ref: extensionWorkspaceRef(),
      incident_id: "incident-1",
      selected_saved_view: null,
      selected_sheet_ref: extensionWorkspaceRef(),
      selected_view_schema_id: null,
      source: "home",
    });

    expect(selected).toMatchObject({
      selectedSavedView: null,
      selectedSheetRef: extensionWorkspaceRef(),
      selectedViewSchemaId: null,
      source: "home",
    });
    expect(
      normalizeWorkbookStartupSelection({
        cleared_pointers: [],
        default_sheet_ref: null,
        home_sheet_ref: null,
        incident_id: "incident-1",
        selected_saved_view: null,
        selected_sheet_ref: {
          ...extensionWorkspaceRef(),
          id: "network_analysis",
        },
        selected_view_schema_id: null,
        source: "explicit",
      }),
    ).toBeNull();
  });
});
