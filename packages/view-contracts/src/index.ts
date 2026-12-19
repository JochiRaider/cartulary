export {
  assessmentsViewSchemaId,
  commLogViewSchemaId,
  decisionsViewSchemaId,
  evidenceViewSchemaId,
  findingsViewSchemaId,
  forensicKeywordsViewSchemaId,
  getViewContract,
  handoffViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  indicatorsViewSchemaId,
  investigativeQueriesViewSchemaId,
  lessonViewSchemaId,
  listRecordContextEntries,
  listViewContracts,
  listWorkbookSurfaceContracts,
  notesViewSchemaId,
  optionalStandardizedWorkbookSurfaceIds,
  partiesViewSchemaId,
  requiredBuiltInWorkbookSurfaceIds,
  requiredSystemWorkbookSurfaceIds,
  requireViewContract,
  resolveHeaderSortFieldKey,
  statusReviewViewSchemaId,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "./contracts.js";
export type {
  ReferenceFieldContract,
  ReferenceIdentityKind,
  ReferencePickerSource,
  ReferencePickerTarget,
} from "./references.js";
export {
  getReferenceFieldContract,
  getReferencePickerTarget,
  isRecordReferenceField,
  listReferenceFieldContracts,
  referencePickerSources,
} from "./references.js";
export { normalizeViewRowPatchV1, normalizeViewRowV1 } from "./rows.js";
export type {
  InspectorActionKey,
  InspectorConfig,
  InspectorDisabledCondition,
  InspectorFailureResultBehavior,
  InspectorFeatureGroup,
  InspectorPanel,
  InspectorPanelId,
  InspectorRouteBinding,
  InspectorRouteBindingKind,
  InspectorRouteBindingOwner,
  InspectorSeedBinding,
  InspectorSeedSource,
  InspectorSeedSourceKind,
  InspectorSuccessResultBehavior,
  NormalizedViewRowPatchV1,
  NormalizedViewRowV1,
  RecordContextDestination,
  RecordContextEligibility,
  RecordContextEntry,
  RecordContextSeed,
  SortEntry,
  ViewContract,
  ViewFieldContract,
  ViewRowCellV1,
  WorkbookSurfaceContract,
  WorkbookSurfaceKind,
  WorkbookSurfaceStatus,
} from "./types.js";

let textFold: Promise<typeof import("./textFold.js").foldText> | undefined;
export function loadTextFold() {
  textFold ??= import("./textFold.js").then((module) => module.foldText);
  return textFold;
}
