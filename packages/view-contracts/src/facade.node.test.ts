import { describe, expect, it } from "vitest";

import * as publicFacade from "./index";
import {
  getReferenceFieldContract,
  getReferencePickerTarget,
  getViewContract,
  isRecordReferenceField,
  listRecordContextEntries,
  listReferenceFieldContracts,
  listViewContracts,
  listWorkbookSurfaceContracts,
  loadTextFold,
  normalizeViewRowPatchV1,
  normalizeViewRowV1,
  referencePickerSources,
  requireViewContract,
  resolveHeaderSortFieldKey,
} from "./index";

describe("view-contracts façade", () => {
  it("exposes the supported public package facade", () => {
    for (const exportedFunction of [
      getReferenceFieldContract,
      getReferencePickerTarget,
      getViewContract,
      isRecordReferenceField,
      listRecordContextEntries,
      listReferenceFieldContracts,
      listViewContracts,
      listWorkbookSurfaceContracts,
      loadTextFold,
      normalizeViewRowPatchV1,
      normalizeViewRowV1,
      referencePickerSources,
      requireViewContract,
      resolveHeaderSortFieldKey,
    ]) {
      expect(typeof exportedFunction).toBe("function");
    }
    expect(Object.keys(publicFacade).sort()).toEqual(
      [
        "assessmentsViewSchemaId",
        "commLogViewSchemaId",
        "decisionsViewSchemaId",
        "evidenceViewSchemaId",
        "findingsViewSchemaId",
        "forensicKeywordsViewSchemaId",
        "getReferenceFieldContract",
        "getReferencePickerTarget",
        "getViewContract",
        "isRecordReferenceField",
        "handoffViewSchemaId",
        "hostsViewSchemaId",
        "identitiesViewSchemaId",
        "indicatorsViewSchemaId",
        "investigativeQueriesViewSchemaId",
        "lessonViewSchemaId",
        "listRecordContextEntries",
        "listReferenceFieldContracts",
        "listViewContracts",
        "listWorkbookSurfaceContracts",
        "loadTextFold",
        "normalizeViewRowPatchV1",
        "normalizeViewRowV1",
        "notesViewSchemaId",
        "optionalStandardizedWorkbookSurfaceIds",
        "partiesViewSchemaId",
        "referencePickerSources",
        "requiredBuiltInWorkbookSurfaceIds",
        "requiredSystemWorkbookSurfaceIds",
        "requireViewContract",
        "resolveHeaderSortFieldKey",
        "statusReviewViewSchemaId",
        "taskRequestsViewSchemaId",
        "timelineViewSchemaId",
      ].sort(),
    );
  });
});
