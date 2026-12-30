import type {
  ViewInspectorActionKey,
  ViewInspectorDisabledCondition,
  ViewInspectorFailureResultBehavior,
  ViewInspectorIncidentRole,
  ViewInspectorPanelID,
  ViewInspectorRouteKind,
  ViewInspectorRouteOwner,
  ViewInspectorSeedSourceKind,
  ViewInspectorSuccessResultBehavior,
} from "@cartulary/protocol-ts/view-schemas";

export type SortEntry = {
  readonly fieldKey: string;
  readonly direction: "asc" | "desc";
};

export type ViewFieldContract = {
  readonly fieldKey: string;
  readonly label: string;
  readonly createWritable: boolean;
  readonly patchWritable: boolean;
  readonly defaultHidden: boolean;
  readonly stringContractId: string | null;
  readonly directScalarContractId: string | null;
  readonly directReferenceContractId: string | null;
  readonly writeAction: string | null;
  readonly enumValues: readonly string[] | null;
  readonly headerSortFieldKey: string | null;
  readonly filterOps: readonly string[];
  readonly groupable: boolean;
  readonly sortable: boolean;
  readonly readKind: string;
  readonly writeKind: "read_only" | "direct_value" | "action_payload";
  readonly gridEditable: boolean;
  readonly clearable: boolean;
  readonly conflictResolutionClass: string | null;
  readonly entityBindingMode: string | null;
};

export type InspectorPanelId = ViewInspectorPanelID;
export type InspectorRouteBindingKind = ViewInspectorRouteKind;
export type InspectorRouteBindingOwner = ViewInspectorRouteOwner;
export type InspectorDisabledCondition = ViewInspectorDisabledCondition;
export type InspectorSuccessResultBehavior = ViewInspectorSuccessResultBehavior;
export type InspectorFailureResultBehavior = ViewInspectorFailureResultBehavior;
export type InspectorSeedSourceKind = ViewInspectorSeedSourceKind;
export type InspectorActionKey = ViewInspectorActionKey;

export type InspectorPanel = {
  readonly panelId: InspectorPanelId;
  readonly label: string;
};

export type InspectorRouteBinding = {
  readonly kind: InspectorRouteBindingKind;
  readonly owner: InspectorRouteBindingOwner;
  readonly targetViewSchemaId?: string | undefined;
  readonly actionKey?: string | undefined;
};

export type InspectorSeedSource = {
  readonly kind: InspectorSeedSourceKind;
  readonly sourceFieldKey?: string | undefined;
  readonly value?: unknown;
};

export type InspectorSeedBinding = { readonly source: InspectorSeedSource } & (
  | { readonly targetFieldKey: string; readonly targetInputKey?: never }
  | { readonly targetFieldKey?: never; readonly targetInputKey: string }
);

export type InspectorFeatureGroup = {
  readonly featureGroupKey: string;
  readonly panelId: InspectorPanelId;
  readonly label: string;
  readonly minimumIncidentRole: ViewInspectorIncidentRole | null;
  readonly mutates: boolean;
  readonly requiresConfirmation: boolean;
  readonly routeBinding: InspectorRouteBinding;
  readonly seedBindings: readonly InspectorSeedBinding[];
  readonly disabledWhen: readonly InspectorDisabledCondition[];
  readonly successResultBehavior: InspectorSuccessResultBehavior;
  readonly failureResultBehavior: InspectorFailureResultBehavior;
};

export type InspectorConfig = {
  readonly inspectorConfigSchemaId: "cartulary.inspector_config.v1";
  readonly viewSchemaId: string;
  readonly defaultOpen: false;
  readonly subjectBinding: {
    readonly kind: "selected_record";
  };
  readonly noRowState: "no_row_selected";
  readonly unsupportedFeatureBehavior: "omit_feature";
  readonly panels: readonly InspectorPanel[];
  readonly featureGroups: readonly InspectorFeatureGroup[];
};

/**
 * One Core 01 REQ-01-711 hand-off from a selected record to an entry that a
 * claimed profile owns. It is never part of an inspector configuration.
 */
export type RecordContextEntry = {
  readonly profileId: string;
  readonly entryKey: string;
  readonly routeFamily: string;
  readonly sourceViewSchemaIds: readonly string[];
  readonly label: string;
  readonly seed: RecordContextSeed;
  readonly eligibility: RecordContextEligibility;
  readonly destination: RecordContextDestination;
  readonly minimumIncidentRole: ViewInspectorIncidentRole;
  readonly closedIncident: "available" | "unavailable";
};

/** What the destination receives: the record identifier or one field value. */
export type RecordContextSeed =
  | { readonly kind: "selected_record_id" }
  | { readonly kind: "selected_field_value"; readonly fieldKey: string };

/** The predicate on the selected record's current view row. */
export type RecordContextEligibility =
  | { readonly kind: "always" }
  | {
      readonly kind: "field_in";
      readonly fieldKey: string;
      readonly values: readonly string[];
    };

export type RecordContextDestination =
  | {
      readonly kind: "incident_control";
      readonly controlKey: "committed_sources";
    }
  | {
      readonly kind: "extension_workspace";
      readonly workspaceKey: string;
      readonly entryTarget: string;
    };

export type ViewCreateInputContract = {
  readonly inputKey: string;
  readonly nullable: boolean;
  readonly required: boolean;
  readonly valueContractId: string;
};

export type ViewContract = {
  readonly createCapable: boolean;
  readonly createInputs: readonly ViewCreateInputContract[];
  readonly viewSchemaId: string;
  readonly title: string;
  readonly surfaceKind: string;
  readonly defaultHiddenFields: readonly string[];
  readonly defaultSort: readonly SortEntry[];
  readonly defaultVisibleFields: readonly string[];
  readonly filterFields: readonly string[];
  readonly fields: readonly ViewFieldContract[];
  readonly fieldMap: Readonly<Record<string, ViewFieldContract>>;
  readonly groupingFields: readonly string[];
  readonly inspectorConfig: InspectorConfig;
  readonly minimumCreateFieldSets: readonly (readonly string[])[];
  readonly permitsZeroFieldCreate: boolean;
  readonly requiredReferencePackKeys: readonly string[];
  readonly sortableFieldMap: Readonly<Record<string, true>>;
  readonly filterableFieldMap: Readonly<Record<string, true>>;
  readonly groupableFieldMap: Readonly<Record<string, true>>;
  readonly sortFields: readonly string[];
  readonly sortNullOrder: "last";
  readonly technicalFields: readonly string[];
};

export type WorkbookSurfaceStatus =
  | "required_built_in_sheet"
  | "required_system_view"
  | "standardized_optional_workbook_surface";

export type WorkbookSurfaceKind = "built_in_sheet" | "system_view";

export type WorkbookSurfaceContract = {
  readonly contract: ViewContract;
  readonly requiredReferencePackKeys: readonly string[];
  readonly sourceRecordTypes: readonly string[];
  readonly surfaceKind: WorkbookSurfaceKind;
  readonly surfaceStatus: WorkbookSurfaceStatus;
  readonly title: string;
  readonly viewSchemaId: string;
};

export type ViewRowCellV1 = {
  readonly value: unknown;
  /** Label of the record, or name of the user, a single reference names. */
  readonly display_text?: string;
  /** Base surface of that record; absent when it has none or is not active. */
  readonly view_schema_id?: string;
};

type NormalizedViewRowDataV1 = {
  readonly recordId: string;
  readonly rowVersion: number;
  readonly viewSchemaId: string;
  readonly cells: Readonly<Record<string, ViewRowCellV1>>;
  readonly groupValues?: Readonly<Record<string, unknown>> | undefined;
};

declare const normalizedViewRowFullBrand: unique symbol;
declare const normalizedViewRowPatchBrand: unique symbol;

export type NormalizedViewRowV1 = NormalizedViewRowDataV1 & {
  readonly [normalizedViewRowFullBrand]: "full";
};

export type NormalizedViewRowPatchV1 = NormalizedViewRowDataV1 & {
  readonly [normalizedViewRowPatchBrand]: "patch";
};
