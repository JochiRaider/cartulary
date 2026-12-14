import { describe, expect, expectTypeOf, it } from "vitest";
import {
  type IncidentStreamMessage,
  incidentStreamMessageDecoder,
} from "./entrypoints/collaboration.js";
import { errorRegistry } from "./entrypoints/errors.js";
import { extensionClientSupportRegistry } from "./entrypoints/extensions.js";
import {
  type ApplyImportSessionRequest,
  type AttachBlobToEvidenceRecordRequest,
  type AttachBlobToEvidenceRecordResponse,
  buildHTTPOperationPath,
  type CancelJobRequest,
  type CreateIncidentMembershipRequest,
  type CreateIncidentMembershipResponse,
  type CreateIncidentRequest,
  type CreateIncidentResponse,
  type CreateObjectBlobSlotRequest,
  type CreateObjectBlobSlotResponse,
  type CreateViewRowResponse,
  type ErrorEnvelope,
  encodeHTTPOperationQuery,
  errorEnvelopeDecoder,
  type GetCurrentAccountPreferencesResponse,
  type GetCurrentAccountProfileResponse,
  type GetDeploymentUserResponse,
  type GetRecordHistoryResponse,
  type HTTPOperationErrorCode,
  type HTTPOperationErrorStatus,
  type HTTPOperationRequest,
  type HTTPOperationResponse,
  httpOperationBindings,
  type IssueEvidencePreviewHandleRequest,
  type IssueEvidencePreviewHandleResponse,
  type ListImportUnitsResponse,
  type LoginLocalUserRequest,
  type LoginLocalUserResponse,
  type LogoutCurrentSessionRequest,
  type LogoutCurrentSessionResponse,
  type PatchCurrentAccountProfileRequest,
  type PatchCurrentAccountProfileResponse,
  type PutCurrentAccountPreferencesRequest,
  type PutCurrentAccountPreferencesResponse,
  type QueryWorkbookViewRequest,
  type QueryWorkbookViewResponse,
  type RecordHistoryData,
  type RecordHistoryItem,
  type SafeUserResource,
  type SelectImportUnitResponse,
  type SessionResource,
  timezoneNameRegistry,
  type ViewRow,
  validateHTTPOperationResponse,
} from "./entrypoints/http.js";
import { importTargetRegistry } from "./entrypoints/import-targets.js";
import {
  networkFlowContractDescriptor,
  networkFlowDecoders,
  networkFlowErrorRegistry,
} from "./entrypoints/network-flow.js";
import {
  listViewSchemaRegistryEntries,
  viewReferenceRegistry,
  viewSchemaRegistry,
} from "./entrypoints/view-schemas.js";
import {
  validateCartularyWsHelloV1,
  validateCartularyWsPongV1,
  validateCartularyWsPresenceUpdateV1,
  validateCartularyWsResumeV1,
} from "./generated/collaboration-validators.js";

type ObjectBlobUploadTarget =
  CreateObjectBlobSlotResponse["data"]["upload_target"];
type AccountProfileResource = GetCurrentAccountProfileResponse["data"];
type AccountPreferencesResource = GetCurrentAccountPreferencesResponse["data"];
type DensityMode = Exclude<AccountPreferencesResource["density_mode"], null>;

const requiredBaseViewSchemaIds = [
  "cartulary.view.timeline.v2",
  "cartulary.view.hosts.v1",
  "cartulary.view.identities.v1",
  "cartulary.view.evidence.v1",
  "cartulary.view.notes.v1",
  "cartulary.view.indicators.v1",
  "cartulary.view.assessments.v1",
  "cartulary.view.task_requests.v1",
  "cartulary.view.decisions.v1",
  "cartulary.view.parties.v1",
  "cartulary.view.comm_log.v1",
  "cartulary.view.handoff.v1",
  "cartulary.view.status_review.v1",
  "cartulary.view.lesson.v1",
] as const;

function expectDeepFrozen(
  value: unknown,
  visited = new WeakSet<object>(),
): void {
  if (value === null || typeof value !== "object" || visited.has(value)) return;
  visited.add(value);
  expect(Object.isFrozen(value)).toBe(true);
  for (const child of Object.values(value)) expectDeepFrozen(child, visited);
}

describe("@cartulary/protocol-ts family conformance", () => {
  it("emits owner-selected registries as deeply readonly stable values", () => {
    for (const registry of [
      errorRegistry,
      extensionClientSupportRegistry,
      importTargetRegistry,
      networkFlowErrorRegistry,
      timezoneNameRegistry,
      viewReferenceRegistry,
      viewSchemaRegistry,
    ]) {
      expectDeepFrozen(registry);
    }
    expect(errorRegistry.registry_id).toBe("cartulary.errors.phase3.v1");
    expect(networkFlowErrorRegistry.schema_id).toBe(
      "cartulary.network_flow_error_contracts.v2",
    );
    expect(viewSchemaRegistry.registry_id).toBe(
      "cartulary.view_schemas.base.v1",
    );
  });

  it("requires complete collection paging and consistent continuation metadata", () => {
    for (const [operation, data] of [
      ["listVisibleIncidents", { incidents: [] }],
      ["listDeploymentUsers", { users: [] }],
      ["listAdministrativeAuditEvents", { audit_events: [] }],
      ["listIncidentMembershipAuditEvents", { audit_events: [] }],
    ] as const) {
      const validate = (paging: unknown) =>
        validateHTTPOperationResponse(operation, {
          data,
          meta: {
            request_id: "request-test",
            ...(paging === undefined ? {} : { paging }),
          },
        });
      for (const paging of [
        { limit: 100, has_more: false, next_cursor: null },
        { limit: 1, has_more: true, next_cursor: "opaque next +/%" },
        { limit: 500, has_more: false, next_cursor: null },
      ])
        expect(validate(paging).ok, operation).toBe(true);
      for (const paging of [
        undefined,
        null,
        {},
        { limit: 100, has_more: false },
        { limit: 0, has_more: false, next_cursor: null },
        { limit: 501, has_more: false, next_cursor: null },
        { limit: 1.5, has_more: false, next_cursor: null },
        { limit: 100, has_more: true, next_cursor: null },
        { limit: 100, has_more: true, next_cursor: "" },
        { limit: 100, has_more: false, next_cursor: "unexpected" },
      ])
        expect(
          validate(paging).ok,
          `${operation}: ${JSON.stringify(paging)}`,
        ).toBe(false);
    }
  });

  it("projects declared error codes by operation and status", () => {
    // createIncident references component error responses and declares 413 inline.
    expect(httpOperationBindings.createIncident.error_codes_by_status).toEqual({
      "400": ["invalid_incident_create"],
      "401": ["session_required"],
      "403": ["csrf_verification_failed"],
      "409": [
        "client_txn_conflict",
        "credential_bootstrap_rejected",
        "incident_key_conflict",
      ],
      "413": ["request_body_too_large"],
      "500": ["internal_error"],
      "503": ["service_unavailable"],
    });
    // Every operation declares 500 internal_error and 503
    // service_unavailable, and an operation in a reserved extension route
    // family declares 404 extension_profile_not_claimed (REQ-01-702).
    expect(
      Object.keys(
        httpOperationBindings.activateReferencePackVersion
          .error_codes_by_status,
      ),
    ).toEqual(["400", "401", "403", "404", "409", "413", "500", "503"]);
    expect(
      httpOperationBindings.activateReferencePackVersion.error_codes_by_status[
        "404"
      ],
    ).toContain("extension_profile_not_claimed");
    for (const [operationID, binding] of Object.entries(
      httpOperationBindings,
    )) {
      const table: Readonly<Record<string, readonly string[]>> =
        binding.error_codes_by_status;
      expect(table["500"], operationID).toContain("internal_error");
      expect(table["503"], operationID).toContain("service_unavailable");
    }
    const registeredStatus = new Map<string, number>(
      errorRegistry.errors.map((entry) => [entry.code, entry.http_status]),
    );
    for (const [operationID, binding] of Object.entries(
      httpOperationBindings,
    )) {
      const table: Readonly<Record<string, readonly string[]>> =
        binding.error_codes_by_status;
      expect(Object.keys(table).length, operationID).toBeGreaterThan(0);
      for (const [status, codes] of Object.entries(table)) {
        expect(Number(status), operationID).toBeGreaterThanOrEqual(400);
        expect(codes.length, `${operationID} ${status}`).toBeGreaterThan(0);
        expect([...new Set(codes)].sort(), `${operationID} ${status}`).toEqual(
          codes,
        );
        for (const code of codes)
          expect(
            registeredStatus.get(code),
            `${operationID} ${status} ${code}`,
          ).toBe(Number(status));
      }
    }
    expectTypeOf<HTTPOperationErrorStatus<"createIncident">>().toEqualTypeOf<
      400 | 401 | 403 | 409 | 413 | 500 | 503
    >();
    expectTypeOf<HTTPOperationErrorCode<"createIncident", 409>>().toEqualTypeOf<
      | "client_txn_conflict"
      | "credential_bootstrap_rejected"
      | "incident_key_conflict"
    >();
    expectTypeOf<
      HTTPOperationErrorCode<"createIncident", 401 | 413>
    >().toEqualTypeOf<"request_body_too_large" | "session_required">();
    // The implied declarations are part of every operation's error codes.
    expectTypeOf<
      "extension_profile_not_claimed" | "internal_error" | "service_unavailable"
    >().toMatchTypeOf<HTTPOperationErrorCode<"activateReferencePackVersion">>();
    expectTypeOf<
      HTTPOperationErrorCode<"activateReferencePackVersion", 503>
    >().toEqualTypeOf<"service_unavailable">();
  });

  it("exposes deterministic generated HTTP operation bindings without payload leakage", () => {
    expect(httpOperationBindings.patchIncidentMembership.method).toBe("PATCH");
    expect(httpOperationBindings.deleteIncidentMembership.method).toBe(
      "DELETE",
    );
    expect(
      httpOperationBindings.deleteIncidentMembership.success_statuses,
    ).toEqual([204]);
    expect(
      validateHTTPOperationResponse("deleteIncidentMembership", undefined, 204),
    ).toEqual({ ok: true });
    expect(
      validateHTTPOperationResponse("deleteIncidentMembership", undefined, 200)
        .ok,
    ).toBe(false);
    expect(
      httpOperationBindings.listIncidentMemberships.query_parameters,
    ).toEqual(["cursor_token", "limit"]);
    const pack = {
      pack_key: "type_registry.host",
      pack_kind: "type_registry",
      pack_version: "1",
      pack_version_state: "verified_available",
      health: "verified_available",
      administratively_disabled: false,
      distribution_kind: "operator_imported",
      removed: false,
      missing_reason: null,
      last_failure_code: null,
      content_profile_id: "cartulary.reference_pack.type_registry.host.v1",
      content_profile_version: "1",
      pack_release_sequence: 1,
      source_profile_id: "test.fixture.v1",
      source_profile_sha256: "d".repeat(64),
      source_version: "1",
      source_as_of: null,
      license_expression: "MIT",
      redistribution: "allowed",
      trust_repository_id: "test.repo",
      last_verified_at: "2026-01-01T00:00:00Z",
      trust_valid_until: "2027-01-01T00:00:00Z",
      verified_signer_key_ids: ["c".repeat(64)],
      active: true,
      pending_work: false,
      reproducibility_pinned: false,
      fallback_from_version: null,
      dependencies: [],
      source_identifier: null,
      manifest_sha256: "a".repeat(64),
      payload_sha256: "b".repeat(64),
      pack_contract_version: "cartulary.reference_pack_contract.v1",
      verification_method: "tuf_1_0_35_offline_bundle_v1",
      previous_active_version: null,
      imported_by_user_id: null,
      imported_at: "2026-01-01T00:00:00Z",
      activated_by_user_id: null,
      activated_at: null,
    };
    const job = {
      job_id: "11111111-1111-4111-8111-111111111111",
      scope: { kind: "deployment" },
      status_route: "/api/v1/jobs/11111111-1111-4111-8111-111111111111",
      status: "queued",
      cancelable: true,
      submitted_by_user_id: "22222222-2222-4222-8222-222222222222",
      submitted_at: "2026-01-01T00:00:00Z",
      updated_at: "2026-01-01T00:00:00Z",
      progress: { completed: 0, total: null },
      started_at: null,
      finished_at: null,
      retained_until: null,
      result_summary: null,
      error_summary: null,
    };
    const inline = {
      data: { pack_version: pack },
      meta: { request_id: "inline" },
    };
    const accepted = { data: job, meta: { request_id: "accepted" } };
    // Activate, disable and remove settle inline and never admit a Job.
    for (const operation of [
      "activateReferencePackVersion",
      "disableReferencePackVersion",
      "removeReferencePackVersion",
    ] as const) {
      expect(httpOperationBindings[operation].success_statuses).toEqual([200]);
      expect(validateHTTPOperationResponse(operation, inline, 200).ok).toBe(
        true,
      );
      expect(validateHTTPOperationResponse(operation, inline).ok).toBe(true);
      for (const status of [202, 201]) {
        expect(
          validateHTTPOperationResponse(operation, inline, status).ok,
        ).toBe(false);
        expect(
          validateHTTPOperationResponse(operation, accepted, status).ok,
        ).toBe(false);
      }
      expect(validateHTTPOperationResponse(operation, accepted, 200).ok).toBe(
        false,
      );
      expect(validateHTTPOperationResponse(operation, accepted).ok).toBe(false);
    }
    // Reverify always admits a Job; its envelope keeps exact date-time checks.
    const reverify = "reverifyReferencePackVersion";
    expect(httpOperationBindings[reverify].success_statuses).toEqual([202]);
    expect(validateHTTPOperationResponse(reverify, accepted, 202).ok).toBe(
      true,
    );
    expect(validateHTTPOperationResponse(reverify, accepted).ok).toBe(true);
    for (const updated_at of [
      "2024-02-29T23:59:59.123456Z",
      "2000-02-29T00:00:00Z",
    ]) {
      expect(
        validateHTTPOperationResponse(
          reverify,
          { ...accepted, data: { ...job, updated_at } },
          202,
        ).ok,
      ).toBe(true);
    }
    for (const updated_at of [
      "must-not-leak-date",
      "1900-02-29T00:00:00Z",
      "2026-02-29T00:00:00Z",
      "2026-01-01T24:00:00Z",
      "2026-01-01T00:00:00",
    ]) {
      const invalid = validateHTTPOperationResponse(
        reverify,
        { ...accepted, data: { ...job, updated_at } },
        202,
      );
      expect(invalid.ok).toBe(false);
      expect(JSON.stringify(invalid)).not.toContain("must-not-leak-date");
    }
    expect(validateHTTPOperationResponse(reverify, inline, 202).ok).toBe(false);
    expect(validateHTTPOperationResponse(reverify, accepted, 200).ok).toBe(
      false,
    );
    expect(
      validateHTTPOperationResponse(
        reverify,
        { data: { job_id: job.job_id }, meta: accepted.meta },
        202,
      ).ok,
    ).toBe(false);
    expect([
      buildHTTPOperationPath("loginLocalUser"),
      buildHTTPOperationPath("logoutCurrentSession"),
      buildHTTPOperationPath("createIncident"),
      buildHTTPOperationPath("createIncidentMembership", {
        incident_id: "incident/id",
      }),
    ]).toEqual([
      "/api/v1/auth/login",
      "/api/v1/auth/logout",
      "/api/v1/incidents",
      "/api/v1/incidents/incident%2Fid/memberships",
    ]);
    expect(
      [
        "loginLocalUser",
        "logoutCurrentSession",
        "createIncident",
        "createIncidentMembership",
      ].map((operationID) => {
        const binding =
          httpOperationBindings[
            operationID as keyof typeof httpOperationBindings
          ];
        return [binding.method, binding.success_statuses];
      }),
    ).toEqual([
      ["POST", [200]],
      ["POST", [200]],
      ["POST", [200, 201]],
      ["POST", [200, 201]],
    ]);

    const loginRequest: LoginLocalUserRequest = {
      password: "password",
      username: "operator@example.test",
    };
    const incidentRequest: CreateIncidentRequest = {
      client_txn_id: "txn-incident",
      incident_key: "INC-1",
      title: "Incident",
    };
    const membershipRequest: CreateIncidentMembershipRequest = {
      client_txn_id: "txn-membership",
      email: "member@example.test",
      role: "reviewer",
    };
    expectTypeOf<LogoutCurrentSessionRequest>().toEqualTypeOf<undefined>();
    expectTypeOf(loginRequest).toMatchTypeOf<LoginLocalUserRequest>();
    expectTypeOf(incidentRequest).toMatchTypeOf<CreateIncidentRequest>();
    expectTypeOf(
      membershipRequest,
    ).toMatchTypeOf<CreateIncidentMembershipRequest>();
    expectTypeOf<
      LoginLocalUserResponse["data"]
    >().toEqualTypeOf<SessionResource>();
    expectTypeOf<LogoutCurrentSessionResponse["data"]>().toMatchTypeOf<{
      logged_out: true;
    }>();
    expectTypeOf<CreateIncidentResponse["data"]>().toMatchTypeOf<{
      incident_id: string;
    }>();
    expectTypeOf<CreateIncidentMembershipResponse["data"]>().toMatchTypeOf<{
      role: "viewer" | "editor" | "reviewer" | "admin";
    }>();
    expectTypeOf<
      GetDeploymentUserResponse["data"]
    >().toEqualTypeOf<SafeUserResource>();
    expectTypeOf<
      CreateViewRowResponse["data"]["row"]
    >().toEqualTypeOf<ViewRow>();
    expectTypeOf<
      GetRecordHistoryResponse["data"]
    >().toEqualTypeOf<RecordHistoryData>();
    expectTypeOf<
      RecordHistoryData["items"][number]
    >().toEqualTypeOf<RecordHistoryItem>();

    expect(
      buildHTTPOperationPath("getDeploymentUser", {
        user_id: "user/id",
      }),
    ).toBe("/api/v1/users/user%2Fid");
    expect(
      encodeHTTPOperationQuery("listDeploymentUsers", {
        search: "Alice Example",
        limit: 25,
      }),
    ).toBe("?limit=25&search=Alice%20Example");
    expect(() =>
      encodeHTTPOperationQuery("getDeploymentUser", {
        unsupported: "must-not-pass",
      }),
    ).toThrow("unexpected query parameter unsupported");

    expect([
      buildHTTPOperationPath("createImportSession"),
      buildHTTPOperationPath("getImportSession", {
        import_session_id: "session/id",
      }),
      buildHTTPOperationPath("listImportUnits", {
        import_session_id: "session/id",
      }),
      buildHTTPOperationPath("getImportUnit", {
        import_session_id: "session/id",
        import_unit_id: "unit/id",
      }),
      buildHTTPOperationPath("getImportUnitPreview", {
        import_session_id: "session/id",
        import_unit_id: "unit/id",
      }),
      buildHTTPOperationPath("createImportUnitRegion", {
        import_session_id: "session/id",
        base_unit_id: "unit/id",
      }),
      buildHTTPOperationPath("previewImportUnitExtensionMapping", {
        import_session_id: "session/id",
        import_unit_id: "unit/id",
      }),
      buildHTTPOperationPath("putImportUnitMapping", {
        import_session_id: "session/id",
        import_unit_id: "unit/id",
      }),
      buildHTTPOperationPath("selectImportUnit", {
        import_session_id: "session/id",
        import_unit_id: "unit/id",
      }),
      buildHTTPOperationPath("skipImportUnit", {
        import_session_id: "session/id",
        import_unit_id: "unit/id",
      }),
      buildHTTPOperationPath("applyImportSession", {
        import_session_id: "session/id",
      }),
      buildHTTPOperationPath("getJob", { job_id: "job/id" }),
      buildHTTPOperationPath("cancelJob", { job_id: "job/id" }),
    ]).toEqual([
      "/api/v1/import-sessions",
      "/api/v1/import-sessions/session%2Fid",
      "/api/v1/import-sessions/session%2Fid/units",
      "/api/v1/import-sessions/session%2Fid/units/unit%2Fid",
      "/api/v1/import-sessions/session%2Fid/units/unit%2Fid/preview",
      "/api/v1/import-sessions/session%2Fid/units/unit%2Fid/regions",
      "/api/v1/import-sessions/session%2Fid/units/unit%2Fid/mapping-preview",
      "/api/v1/import-sessions/session%2Fid/units/unit%2Fid/mapping",
      "/api/v1/import-sessions/session%2Fid/units/unit%2Fid/select",
      "/api/v1/import-sessions/session%2Fid/units/unit%2Fid/skip",
      "/api/v1/import-sessions/session%2Fid/apply",
      "/api/v1/jobs/job%2Fid",
      "/api/v1/jobs/job%2Fid/cancel",
    ]);
    expect(
      encodeHTTPOperationQuery("listImportUnits", {
        cursor_token: "opaque /+ cursor",
        limit: 50,
      }),
    ).toBe("?cursor_token=opaque%20%2F%2B%20cursor&limit=50");
    expect(
      buildHTTPOperationPath("queryWorkbookView", {
        incident_id: "incident/id",
        view_schema_id: "cartulary.view.timeline.v2",
      }),
    ).toBe(
      "/api/v1/incidents/incident%2Fid/views/cartulary.view.timeline.v2/query",
    );
    expect(
      buildHTTPOperationPath("patchRecord", { record_id: "record/id" }),
    ).toBe("/api/v1/records/record%2Fid");
    expect([
      buildHTTPOperationPath("getIncident", { incident_id: "incident/id" }),
      buildHTTPOperationPath("listIncidentMemberships", {
        incident_id: "incident/id",
      }),
      buildHTTPOperationPath("listIncidentSavedViews", {
        incident_id: "incident/id",
      }),
      buildHTTPOperationPath("createIncidentSavedView", {
        incident_id: "incident/id",
      }),
      buildHTTPOperationPath("patchIncidentSavedView", {
        incident_id: "incident/id",
        saved_view_id: "saved/view",
      }),
      buildHTTPOperationPath("deleteIncidentSavedView", {
        incident_id: "incident/id",
        saved_view_id: "saved/view",
      }),
    ]).toEqual([
      "/api/v1/incidents/incident%2Fid",
      "/api/v1/incidents/incident%2Fid/memberships",
      "/api/v1/incidents/incident%2Fid/saved-views",
      "/api/v1/incidents/incident%2Fid/saved-views",
      "/api/v1/incidents/incident%2Fid/saved-views/saved%2Fview",
      "/api/v1/incidents/incident%2Fid/saved-views/saved%2Fview",
    ]);
    expect(
      encodeHTTPOperationQuery("listIncidentSavedViews", {
        cursor_token: "opaque /+ cursor",
        limit: 50,
      }),
    ).toBe("?cursor_token=opaque%20%2F%2B%20cursor&limit=50");
    expect(
      [
        "getIncident",
        "listIncidentMemberships",
        "listIncidentSavedViews",
        "createIncidentSavedView",
        "patchIncidentSavedView",
        "deleteIncidentSavedView",
      ].map(
        (operationID) =>
          httpOperationBindings[
            operationID as keyof typeof httpOperationBindings
          ].method,
      ),
    ).toEqual(["GET", "GET", "GET", "POST", "PATCH", "DELETE"]);

    const applyRequest: ApplyImportSessionRequest = {
      client_txn_id: "txn-apply",
      selected_unit_ids: ["00000000-0000-4000-8000-000000000011"],
    };
    const cancelRequest: CancelJobRequest = {
      client_txn_id: "txn-cancel",
    };
    expectTypeOf(applyRequest).toMatchTypeOf<ApplyImportSessionRequest>();
    expectTypeOf(cancelRequest).toMatchTypeOf<CancelJobRequest>();
    expectTypeOf<ListImportUnitsResponse>().toMatchTypeOf<{
      data: { import_units: unknown[] };
      meta: { request_id: string };
    }>();
    expectTypeOf<SelectImportUnitResponse>().toMatchTypeOf<{
      data: {
        import_session_id: string;
        selected_unit_ids: string[];
        session_status: string;
      };
      meta: { request_id: string };
    }>();
    expectTypeOf<
      HTTPOperationRequest<"queryWorkbookView">
    >().toEqualTypeOf<QueryWorkbookViewRequest>();
    expectTypeOf<
      HTTPOperationResponse<"queryWorkbookView">
    >().toEqualTypeOf<QueryWorkbookViewResponse>();

    const strictWorkbookOperations = [
      "applyWorkbookBulkMutation",
      "createIncidentSavedView",
      "createRecordLinkedNote",
      "createViewRow",
      "deleteIncidentSavedView",
      "deleteRecord",
      "getCurrentUserWorkbookPreferences",
      "getIncident",
      "getIncidentDefaultWorkbookPreferences",
      "getIncidentWorkbookStartup",
      "getRecordHistory",
      "getTimelineTimeConversionProfile",
      "listIncidentMemberships",
      "listIncidentSavedViews",
      "markTimelineRecordReviewed",
      "mergeEntityRecord",
      "pasteWorkbookClipboard",
      "patchIncidentSavedView",
      "patchRecord",
      "putCurrentUserWorkbookPreferences",
      "putIncidentDefaultWorkbookPreferences",
      "putTimelineTimeConversionProfile",
      "queryWorkbookView",
      "resolveEntityMention",
      "resolveRecordSameFieldConflict",
      "restoreRecord",
      "rollbackRecord",
      "supersedeRecord",
    ] as const;
    for (const operationID of strictWorkbookOperations) {
      expect(validateHTTPOperationResponse(operationID, {})).toEqual(
        expect.objectContaining({ ok: false }),
      );
    }

    const optionalSurfaceResponse = (viewSchemaId: string) => ({
      data: {
        change_set_id: "00000000-0000-4000-8000-000000000002",
        row: {
          cells: {
            "extension.value": {
              value: "strict optional surface",
              future_cell_member: { must_remain_inert: true },
            },
          },
          group_values: { "extension.group": "strict" },
          record_id: "00000000-0000-4000-8000-000000000001",
          row_version: 2,
          future_row_member: ["must", "remain", "inert"],
        },
        view_schema_id: viewSchemaId,
      },
      meta: { request_id: "request-optional-surface" },
    });
    for (const viewSchemaId of [
      "cartulary.view.findings.v1",
      "cartulary.view.investigative_queries.v1",
      "cartulary.view.forensic_keywords.v1",
    ]) {
      expect(
        validateHTTPOperationResponse(
          "patchRecord",
          optionalSurfaceResponse(viewSchemaId),
        ),
      ).toEqual(expect.objectContaining({ ok: true }));
    }
    // Only the view schema ID differs from the accepted bodies above.
    expect(
      validateHTTPOperationResponse(
        "patchRecord",
        optionalSurfaceResponse("cartulary.view.unsupported.v1"),
      ),
    ).toEqual({
      ok: false,
      schemaId: "cartulary.core_http.ViewMutationEnvelope.v1",
      instancePath: "/data/view_schema_id",
    });

    const objectBlobResponse = {
      data: {
        accepted_contract: {
          byte_size: 42,
          content_type_hint: "text/plain",
          filename_hint: "evidence.txt",
          incident_id: "00000000-0000-4000-8000-000000000001",
          sha256_hex: null,
        },
        incident_id: "00000000-0000-4000-8000-000000000001",
        object_blob_id: "00000000-0000-4000-8000-000000000002",
        pending_expires_at: "2026-08-04T01:00:00Z",
        target_expires_at: "2026-08-04T00:30:00Z",
        upload_state: "pending",
        upload_target: {
          expires_at: "2026-08-04T00:30:00Z",
          headers: { "X-Upload-Contract": "generated-protocol" },
          href: "/api/v1/object-uploads/upload-token",
          method: "PUT",
        },
      },
      meta: { request_id: "request-create-blob" },
    };
    expect(
      validateHTTPOperationResponse("createObjectBlobSlot", objectBlobResponse),
    ).toEqual(expect.objectContaining({ ok: true }));
    expect(
      validateHTTPOperationResponse("createObjectBlobSlot", {
        ...objectBlobResponse,
        data: {
          ...objectBlobResponse.data,
          upload_target: {
            ...objectBlobResponse.data.upload_target,
            headers: { "X-Upload-Contract": 42 },
          },
        },
      }),
    ).toEqual(expect.objectContaining({ ok: false }));

    const malformedImportUnits = validateHTTPOperationResponse(
      "listImportUnits",
      {
        data: { import_units: [] },
        meta: {
          request_id: "request-test",
          paging: { has_more: true, limit: 50 },
        },
      },
    );
    expect(malformedImportUnits).toEqual(
      expect.objectContaining({
        ok: false,
        schemaId: "cartulary.core_http.ImportUnitsEnvelope.v1",
      }),
    );
    expect(
      validateHTTPOperationResponse("putImportUnitMapping", {
        data: {
          import_session_id: "00000000-0000-4000-8000-000000000001",
          import_unit_id: "00000000-0000-4000-8000-000000000002",
          locator_kind: "csv_file",
          locator: { file: "source" },
          source_rect_a1: "A1:A2",
          header_row_ref: 1,
          data_start_row_ref: 2,
          inferred_row_count: 1,
          inferred_column_count: 1,
          warning_codes: [],
          unit_status: "mapped",
          mapping_fingerprint: "mapping-fingerprint",
          approved_mapping: {
            target_kind: "network_flow_table",
            extension_profile_id: "network_flow_activity",
            owner_mapping_schema_id:
              "cartulary.network_flow_mapping_candidate.v1",
            owner_mapping: { target_kind: "network_flow_table" },
            source_columns: [
              {
                source_column_ordinal: 1,
                source_header_text: "Source IP",
                field_key: null,
                entity_binding_mode: null,
                transform_id: null,
                transform_options: {},
                empty_value_policy: "omit_field",
              },
            ],
          },
        },
        meta: { request_id: "request-test" },
      }),
    ).toEqual(expect.objectContaining({ ok: true }));

    const invalid = validateHTTPOperationResponse(
      "listAdministrativeAuditEvents",
      {
        data: {
          audit_events: [
            {
              unexpected_secret: "must-not-leak",
            },
          ],
        },
        meta: {
          request_id: "request-test",
          paging: { limit: 100, has_more: false, next_cursor: null },
        },
      },
    );
    expect(invalid).toEqual(
      expect.objectContaining({
        ok: false,
        schemaId: "cartulary.core_http.AdministrativeAuditEnvelope.v1",
      }),
    );
    expect(JSON.stringify(invalid)).not.toContain("must-not-leak");

    const futureVocabularyAuditEnvelope = {
      data: {
        audit_events: [
          {
            action_code: "future_owner_action",
            actor_kind: "system",
            actor_user_id: null,
            audit_event_id: "00000000-0000-4000-8000-000000000001",
            changes: [
              {
                after: "safe",
                before: null,
                field_path: "future_field",
                value_state: "visible",
              },
            ],
            occurred_at: "2026-08-04T02:00:00Z",
            reason_code: null,
            scope_id: null,
            scope_kind: "deployment",
            source: "system",
            target_id: "future-target",
            target_kind: "future_owner_target",
          },
        ],
      },
      meta: {
        request_id: "request-future-audit",
        paging: { limit: 100, has_more: false, next_cursor: null },
      },
    };
    for (const operationID of [
      "listAdministrativeAuditEvents",
      "listIncidentMembershipAuditEvents",
    ] as const) {
      expect(
        validateHTTPOperationResponse(
          operationID,
          futureVocabularyAuditEnvelope,
        ),
      ).toEqual({ ok: true });
    }

    for (const unsafeAuditEnvelope of [
      {
        ...futureVocabularyAuditEnvelope,
        data: {
          audit_events: [
            {
              ...futureVocabularyAuditEnvelope.data.audit_events[0],
              changes: [
                {
                  after: "must-not-leak",
                  before: null,
                  field_path: "password",
                  value_state: "redacted",
                },
              ],
            },
          ],
        },
      },
      {
        ...futureVocabularyAuditEnvelope,
        data: {
          audit_events: [
            {
              ...futureVocabularyAuditEnvelope.data.audit_events[0],
              changes: [
                {
                  after: { nested_secret: "must-not-leak" },
                  before: null,
                  field_path: "safe_field",
                  value_state: "visible",
                },
              ],
            },
          ],
        },
      },
      {
        ...futureVocabularyAuditEnvelope,
        data: {
          audit_events: [
            {
              ...futureVocabularyAuditEnvelope.data.audit_events[0],
              future_structure: true,
            },
          ],
        },
      },
    ]) {
      const validation = validateHTTPOperationResponse(
        "listAdministrativeAuditEvents",
        unsafeAuditEnvelope,
      );
      expect(validation).toEqual(
        expect.objectContaining({
          ok: false,
          schemaId: "cartulary.core_http.AdministrativeAuditEnvelope.v1",
        }),
      );
      expect(JSON.stringify(validation)).not.toContain("must-not-leak");
    }
  });

  it("exposes stable current-profile view schema identifiers", () => {
    const registry = viewSchemaRegistry;
    const ids = listViewSchemaRegistryEntries().map(
      (entry) => entry.view_schema_id,
    );

    expect(registry.registry_id).toBe("cartulary.view_schemas.base.v1");
    expect(ids).toEqual(expect.arrayContaining([...requiredBaseViewSchemaIds]));
    for (const viewSchemaId of requiredBaseViewSchemaIds) {
      expect(
        registry.view_schemas.find(
          (entry) => entry.view_schema_id === viewSchemaId,
        )?.artifact_path,
      ).toBe(`contracts/view-schemas/${viewSchemaId}.json`);
    }
    expect(
      registry.view_schemas.find(
        (entry) => entry.view_schema_id === "cartulary.view.missing.v1",
      ),
    ).toBeUndefined();
  });

  it("exposes the typed error and reason-code registry", () => {
    const requireReasonCodeRegistry = (errorCode: string) => {
      const registry = errorRegistry.reason_registries.find(
        (candidate) => candidate.error_code === errorCode,
      );
      if (!registry) throw new Error(`missing reason registry ${errorCode}`);
      return registry;
    };
    expect(errorRegistry.registry_id).toBe("cartulary.errors.phase3.v1");
    expect(
      requireReasonCodeRegistry("invalid_mutation_payload").reason_codes,
    ).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ code: "unknown_view_schema" }),
        expect.objectContaining({ code: "unknown_field_key" }),
      ]),
    );
    const startupReasonCodes = requireReasonCodeRegistry(
      "invalid_startup_request",
    ).reason_codes;
    expect(startupReasonCodes).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ code: "unsupported_sheet_ref_kind" }),
      ]),
    );
    expect(
      startupReasonCodes.map((reason) => String(reason.code)),
    ).not.toContain("ambiguous_explicit_sheet_ref");
  });

  it("implements extension discovery tolerance through the HTTP owner policy", () => {
    const additiveEnvelope = {
      data: {
        extensions: [
          {
            capabilities: [],
            claimable: true,
            claimed: true,
            contract_major: 2,
            future_additive_member: { executable: "must-remain-inert" },
            profile_id: "network_flow_activity",
            route_families: ["/api/v1/incidents/{incident_id}/network-flow"],
            workspace_keys: ["network_analysis"],
          },
        ],
      },
      meta: { request_id: "request-test" },
    };
    expect(
      validateHTTPOperationResponse(
        "listDeploymentExtensions",
        additiveEnvelope,
      ),
    ).toEqual({ ok: true });
    for (const invalidEnvelope of [
      {
        ...additiveEnvelope,
        data: {
          extensions: [
            {
              ...additiveEnvelope.data.extensions[0],
              route_families: ["/api/v1/z", "/api/v1/a"],
            },
          ],
        },
      },
      { ...additiveEnvelope, future_envelope_member: true },
    ]) {
      const validation = validateHTTPOperationResponse(
        "listDeploymentExtensions",
        invalidEnvelope,
      );
      expect(validation).toEqual(
        expect.objectContaining({
          ok: false,
          schemaId: "cartulary.core_http.ExtensionDiscoveryEnvelope.v1",
        }),
      );
      expect(JSON.stringify(validation)).not.toContain("must-remain-inert");
    }
  });

  it("decodes exact Network Flow contracts without exposing payload data on failure", () => {
    expect(networkFlowContractDescriptor).toEqual({
      profile_id: "network_flow_activity",
      contract_major: 11,
    });

    const valid = networkFlowDecoders.tableList.decode({
      schema_id: "cartulary.network_flow_table_list.v3",
      tables: [],
      meta: { count: 0 },
    });
    expect(valid).toEqual({
      ok: true,
      value: {
        schema_id: "cartulary.network_flow_table_list.v3",
        tables: [],
        meta: { count: 0 },
      },
    });

    const invalid = networkFlowDecoders.tableList.decode({
      schema_id: "cartulary.network_flow_table_list.v3",
      tables: [],
      meta: { count: 0 },
      raw_source_value: "must-not-leak",
    });
    expect(invalid).toEqual({
      ok: false,
      error: {
        boundary: "generated_protocol",
        instancePath: "/raw_source_value",
        reasonCategory: "unknown_member",
        schemaId: "cartulary.network_flow_table_list.v3",
      },
    });
    expect(JSON.stringify(invalid)).not.toContain("must-not-leak");
  });

  it("validates every WebSocket family with its directional envelope", () => {
    const validTimestamps = [
      "2000-02-29T23:59:59Z",
      "2024-02-29T00:00:00.123456789+00:00",
      "2026-12-31T23:59:59Z",
    ];
    const invalidTimestamps = [
      "must-not-leak-invalid-timestamp",
      "1900-02-29T00:00:00Z",
      "2026-02-29T00:00:00Z",
      "2026-04-31T00:00:00Z",
      "2026-13-01T00:00:00Z",
      "2026-01-00T00:00:00Z",
      "2026-01-01T24:00:00Z",
      "2026-01-01T00:60:00Z",
      "2026-01-01T00:00:61Z",
      "2026-01-01T00:00:00",
      "2026-01-01T00:00:00+01:00",
      "2026-01-01 00:00:00Z",
      "2026-01-01T00:00:00,123Z",
      "",
    ];
    const presence = {
      sheet_ref: { kind: "view_schema", id: "timeline" },
      mode: "viewing",
    };
    for (const [type, validate, payload] of [
      [
        "hello",
        validateCartularyWsHelloV1,
        { client_instance_id: "client-1", presence },
      ],
      [
        "resume",
        validateCartularyWsResumeV1,
        {
          client_instance_id: "client-1",
          presence,
          resume_token: "resume-1",
          last_seen_stream_seq: 0,
        },
      ],
      ["presence_update", validateCartularyWsPresenceUpdateV1, { presence }],
      ["pong", validateCartularyWsPongV1, {}],
    ] as const) {
      const client = {
        type,
        incident_id: "incident-1",
        emitted_at: "2026-08-03T23:00:00Z",
        payload,
      };
      expect(validate(client), type).toBe(true);
      for (const emitted_at of validTimestamps) {
        expect(
          validate({ ...client, emitted_at }),
          `${type}/${emitted_at}`,
        ).toBe(true);
      }
      for (const emitted_at of invalidTimestamps) {
        expect(
          validate({ ...client, emitted_at }),
          `${type}/${emitted_at}`,
        ).toBe(false);
      }
      expect(validate({ ...client, future: true }), type).toBe(true);
      expect(
        validate({
          ...client,
          payload: { ...payload, future: { nested: [1, null] } },
        }),
        `${type}/additive payload`,
      ).toBe(true);
      if (type !== "pong") {
        for (const sheet_ref of [
          { kind: "view_schema", id: "timeline" },
          { kind: "saved_view", id: "saved-1" },
          {
            kind: "extension_workspace",
            extension_profile_id: "network_flow_activity",
            workspace_key: "network_analysis",
          },
        ]) {
          expect(
            validate({
              ...client,
              payload: {
                ...payload,
                presence: {
                  mode: "viewing",
                  future: [false],
                  MODE: false,
                  sheet_ref: {
                    ...sheet_ref,
                    future: { nested: [1, null] },
                    KIND: false,
                  },
                },
              },
            }),
            `${type}/additive presence`,
          ).toBe(true);
        }
        expect(
          validate({
            ...client,
            payload: {
              ...payload,
              presence: {
                ...presence,
                mode: "editing",
                record_id: "row-1",
                field_key: "title",
              },
            },
          }),
          `${type}/anchored editing`,
        ).toBe(true);
        for (const presence of [
          {
            mode: "editing",
            sheet_ref: { kind: "view_schema", id: "timeline" },
            field_key: "title",
          },
          {
            mode: "editing",
            sheet_ref: { kind: "saved_view", id: "saved-1" },
            record_id: "",
            field_key: "title",
          },
          null,
          {
            mode: "viewing",
            sheet_ref: { kind: "view_schema", id: "timeline" },
            record_id: null,
          },
          {
            mode: "viewing",
            sheet_ref: { kind: "view_schema", id: "timeline" },
            field_key: "title",
          },
          {
            mode: "viewing",
            sheet_ref: {
              kind: "extension_workspace",
              extension_profile_id: "network_flow_activity",
              workspace_key: "network_analysis",
              id: null,
            },
          },
          {
            mode: "viewing",
            sheet_ref: {
              kind: "extension_workspace",
              extension_profile_id: "network_flow_activity",
              workspace_key: "network_analysis",
            },
            record_id: "row",
          },
        ]) {
          expect(
            validate({ ...client, payload: { ...payload, presence } }),
            `${type}/invalid presence`,
          ).toBe(false);
        }
      }
      if (type === "resume") {
        for (const sequence of [undefined, null, -1, 1.5, "0", false]) {
          const changed: Record<string, unknown> = {
            ...payload,
            last_seen_stream_seq: sequence,
          };
          if (sequence === undefined) delete changed.last_seen_stream_seq;
          expect(
            validate({ ...client, payload: changed }),
            "resume/sequence",
          ).toBe(false);
        }
      }
      for (const field of ["incident_id", "emitted_at", "payload", "type"]) {
        const missing: Record<string, unknown> = { ...client };
        delete missing[field];
        expect(validate(missing), `${type}/${field}`).toBe(false);
      }
      for (const stream_seq of [null, 0, 1]) {
        expect(validate({ ...client, stream_seq }), type).toBe(false);
      }
      expect(validate({ ...client, incident_id: "" }), type).toBe(false);
    }
    const envelope = {
      emitted_at: "2026-08-03T23:00:00Z",
      event_id: "event-1",
      incident_id: "incident-1",
    } as const;
    const messages = [
      {
        ...envelope,
        type: "hello_ack",
        payload: {
          connection_id: "connection-1",
          heartbeat_interval_ms: 15_000,
          presence_ttl_ms: 45_000,
          resume_token: "resume-1",
          resume_window_ms: 300_000,
          server_time: "2026-08-03T23:00:00Z",
        },
      },
      {
        ...envelope,
        type: "resume_ack",
        payload: {
          resume_token: "resume-2",
          server_high_water_stream_seq: 4,
          status: "replayed",
        },
      },
      { ...envelope, type: "presence_snapshot", payload: { presences: [] } },
      {
        ...envelope,
        type: "presence_delta",
        payload: {
          delta_kind: "remove",
          presence: { connection_id: "connection-1" },
        },
      },
      {
        ...envelope,
        type: "record_changed",
        payload: {
          actor_user_id: "user-1",
          affected_views: [
            {
              change_kind: "invalidate",
              view_schema_id: "cartulary.view.timeline.v2",
            },
          ],
          change_set_id: "change-1",
          changed_field_keys: [],
          client_txn_id: "txn-1",
          record_id: "record-1",
          row_version: 2,
        },
        stream_seq: 1,
      },
      {
        ...envelope,
        type: "extension_resource_changed",
        payload: {
          change_kind: "invalidate",
          extension_profile_id: "network_flow_activity",
          reason_code: "renamed",
          resource_id: "resource-1",
          resource_kind: "network_flow_table",
        },
        stream_seq: 2,
      },
      {
        ...envelope,
        type: "job_progress",
        payload: {
          job_id: "job-1",
          progress: { completed: 0, total: null },
          scope: { incident_id: "incident-1", kind: "incident" },
          status: "queued",
          updated_at: "2026-08-03T23:00:00Z",
        },
        stream_seq: 3,
      },
      { ...envelope, type: "ping", payload: {} },
      {
        ...envelope,
        type: "error",
        payload: {
          code: "invalid_message",
          message: "Invalid.",
          retryable: false,
        },
      },
      {
        ...envelope,
        type: "session_revoked",
        payload: { reason_code: "incident_access_revoked" },
      },
    ] as const;

    expect(messages.map((message) => message.type)).toEqual([
      "hello_ack",
      "resume_ack",
      "presence_snapshot",
      "presence_delta",
      "record_changed",
      "extension_resource_changed",
      "job_progress",
      "ping",
      "error",
      "session_revoked",
    ]);
    for (const message of messages) {
      const result = incidentStreamMessageDecoder.decode(message);
      expect(result).toEqual({ ok: true, value: message });
      if (result.ok) {
        expect(result.value).not.toBe(message);
        expect(result.value.payload).not.toBe(message.payload);
      }
      for (const emitted_at of validTimestamps) {
        expect(
          incidentStreamMessageDecoder.decode({ ...message, emitted_at }),
        ).toEqual({ ok: true, value: { ...message, emitted_at } });
      }
      for (const emitted_at of invalidTimestamps) {
        const invalid = incidentStreamMessageDecoder.decode({
          ...message,
          emitted_at,
        });
        expect(invalid.ok, `${message.type}/${emitted_at}`).toBe(false);
        expect(JSON.stringify(invalid)).not.toContain(
          "must-not-leak-invalid-timestamp",
        );
      }
    }
    const presenceRecord = {
      connection_id: "connection-1",
      user_id: "user-1",
      display_name: "Analyst",
      sheet_ref: { kind: "view_schema", id: "cartulary.view.timeline.v2" },
      mode: "viewing",
      observed_at: envelope.emitted_at,
      expires_at: envelope.emitted_at,
    };
    for (const sheet_ref of [
      presenceRecord.sheet_ref,
      { kind: "saved_view", id: "saved-1" },
    ]) {
      for (const [anchors, valid] of [
        [{ mode: "viewing" }, true],
        [{ mode: "editing", record_id: "row-1" }, true],
        [{ mode: "editing", record_id: "row-1", field_key: "title" }, true],
        [{ mode: "editing", field_key: "title" }, false],
        [{ mode: "editing", record_id: "", field_key: "title" }, false],
        [{ mode: "viewing", record_id: "row-1", field_key: "title" }, false],
      ] as const) {
        const presence = { ...presenceRecord, sheet_ref, ...anchors };
        for (const message of [
          { type: "presence_snapshot", payload: { presences: [presence] } },
          {
            type: "presence_delta",
            payload: { delta_kind: "upsert", presence },
          },
          {
            type: "presence_delta",
            payload: { delta_kind: "remove", presence },
          },
        ]) {
          expect(
            incidentStreamMessageDecoder.decode({ ...envelope, ...message }).ok,
            `${message.type}/${sheet_ref.kind}/${JSON.stringify(anchors)}`,
          ).toBe(valid);
        }
      }
    }
    for (const presence of [
      { connection_id: "connection-1" },
      {
        ...presenceRecord,
        sheet_ref: {
          kind: "extension_workspace",
          extension_profile_id: "network_flow_activity",
          workspace_key: "network_analysis",
        },
      },
    ]) {
      expect(
        incidentStreamMessageDecoder.decode({
          ...envelope,
          type: "presence_delta",
          payload: { delta_kind: "remove", presence },
        }).ok,
      ).toBe(true);
    }
    for (const presence of [
      { connection_id: "connection-1", field_key: "title", record_id: "row-1" },
      {
        ...presenceRecord,
        sheet_ref: {
          kind: "extension_workspace",
          extension_profile_id: "network_flow_activity",
          workspace_key: "network_analysis",
        },
        record_id: "row-1",
      },
    ]) {
      expect(
        incidentStreamMessageDecoder.decode({
          ...envelope,
          type: "presence_delta",
          payload: { delta_kind: "remove", presence },
        }).ok,
      ).toBe(false);
    }
    for (const timestamp of [...validTimestamps, ...invalidTimestamps]) {
      const valid = validTimestamps.includes(timestamp);
      for (const field of ["observed_at", "expires_at"]) {
        expect(
          incidentStreamMessageDecoder.decode({
            ...envelope,
            type: "presence_snapshot",
            payload: { presences: [{ ...presenceRecord, [field]: timestamp }] },
          }).ok,
          `presence/${field}/${timestamp}`,
        ).toBe(valid);
      }
      const helloAck = messages[0];
      expect(
        incidentStreamMessageDecoder.decode({
          ...helloAck,
          payload: { ...helloAck.payload, server_time: timestamp },
        }).ok,
        `hello_ack/${timestamp}`,
      ).toBe(valid);
      const job = messages[6];
      for (const field of ["updated_at", "retained_until"]) {
        expect(
          incidentStreamMessageDecoder.decode({
            ...job,
            payload: { ...job.payload, [field]: timestamp },
          }).ok,
          `job_progress/${field}/${timestamp}`,
        ).toBe(valid);
      }
    }
    for (const reason of [
      "session_expired",
      "session_revoked",
      "incident_access_revoked",
      "concurrency_limit",
    ]) {
      const message = {
        ...envelope,
        type: "session_revoked",
        payload: { reason_code: reason, future_member: "ignored" },
      };
      expect(incidentStreamMessageDecoder.decode(message)).toEqual({
        ok: true,
        value: { ...message, payload: { reason_code: reason } },
      });
    }
    for (const payload of [
      {},
      { reason_code: "membership_removed" },
      { reason_code: "future_reason" },
      { reason_code: "" },
      { reason_code: null },
      { reason_code: 42 },
    ]) {
      expect(
        incidentStreamMessageDecoder.decode({
          ...envelope,
          type: "session_revoked",
          payload,
        }).ok,
      ).toBe(false);
    }
  });

  it("projects replayable messages to fresh known members at every additive boundary", () => {
    // The fixtures below cover every replayable (stream_seq-bearing) family.
    expectTypeOf<
      Extract<IncidentStreamMessage, { stream_seq: number }>["type"]
    >().toEqualTypeOf<
      "record_changed" | "extension_resource_changed" | "job_progress"
    >();
    const envelope = {
      emitted_at: "2026-08-03T23:00:00Z",
      event_id: "event-1",
      incident_id: "incident-1",
      ignored_envelope: { route: "/must-not-dispatch" },
    } as const;
    const fixtures = [
      {
        input: {
          ...envelope,
          type: "record_changed",
          payload: {
            actor_user_id: "user-1",
            affected_views: [
              {
                change_kind: "patch",
                ignored_view: "must-not-render",
                patch_cells: {
                  cells: {
                    "timeline.title": {
                      ignored_cell: "must-not-render",
                      value: { retained_owner_value: true },
                    },
                  },
                  group_values: {
                    "timeline.group": { retained_owner_value: true },
                  },
                  ignored_patch: "must-not-render",
                  record_id: "record-1",
                  row_version: 2,
                },
                view_schema_id: "cartulary.view.timeline.v2",
              },
            ],
            change_set_id: "change-1",
            changed_field_keys: ["timeline.title"],
            client_txn_id: "txn-1",
            ignored_payload: { action: "must-not-execute" },
            record_id: "record-1",
            row_version: 2,
          },
          stream_seq: 1,
        },
        forbidden: [
          "ignored_envelope",
          "ignored_payload",
          "ignored_view",
          "ignored_patch",
          "ignored_cell",
        ],
      },
      {
        input: {
          ...envelope,
          type: "extension_resource_changed",
          payload: {
            change_kind: "invalidate",
            extension_profile_id: "network_flow_activity",
            ignored_payload: { discriminator: "must-not-dispatch" },
            reason_code: "retained_owner_reason",
            resource_id: "resource-1",
            resource_kind: "network_flow_table",
            workspace_refs: [
              {
                extension_profile_id: "network_flow_activity",
                ignored_workspace: "must-not-render",
                kind: "extension_workspace",
                workspace_key: "network_analysis",
              },
            ],
          },
          stream_seq: 2,
        },
        forbidden: ["ignored_envelope", "ignored_payload", "ignored_workspace"],
      },
      {
        input: {
          ...envelope,
          type: "job_progress",
          payload: {
            error_summary: {
              code: "job_failed",
              details: { retained_owner_detail: { nested: true } },
              ignored_summary: "must-not-render",
              message: "Failed.",
              retryable: false,
            },
            ignored_payload: { route: "/must-not-follow" },
            job_id: "job-1",
            progress: { completed: 1, ignored_progress: 100, total: 2 },
            scope: {
              ignored_scope: "deployment",
              incident_id: "incident-1",
              kind: "incident",
            },
            status: "failed",
            updated_at: "2026-08-03T23:00:00Z",
          },
          stream_seq: 3,
        },
        forbidden: [
          "ignored_envelope",
          "ignored_payload",
          "ignored_progress",
          "ignored_scope",
          "ignored_summary",
        ],
      },
    ] as const;

    for (const fixture of fixtures) {
      const result = incidentStreamMessageDecoder.decode(fixture.input);
      expect(result.ok).toBe(true);
      if (!result.ok) continue;
      expect(result.value).not.toBe(fixture.input);
      const encoded = JSON.stringify(result.value);
      for (const member of fixture.forbidden) {
        expect(encoded).not.toContain(member);
      }
      expect(encoded).toContain("retained_owner");
    }
  });

  it("rejects incomplete envelopes, invalid payloads, and non-server families", () => {
    const validRecordPayload = {
      actor_user_id: "user-1",
      affected_views: [
        {
          change_kind: "invalidate",
          view_schema_id: "cartulary.view.timeline.v2",
        },
      ],
      change_set_id: "change-1",
      changed_field_keys: [],
      client_txn_id: "txn-1",
      record_id: "record-1",
      row_version: 2,
    } as const;
    const validRecordChanged = {
      emitted_at: "2026-08-03T23:00:00Z",
      event_id: "event-1",
      incident_id: "incident-1",
      payload: validRecordPayload,
      stream_seq: 1,
      type: "record_changed",
    } as const;
    expect(incidentStreamMessageDecoder.decode(validRecordChanged).ok).toBe(
      true,
    );
    // The decoder reports one-of mismatches as a root constraint violation,
    // so the cases are isolated rather than reason-pinned.
    for (const invalid of [
      { ...validRecordChanged, secret: "must-not-leak", type: "unknown" },
      { ...validRecordChanged, secret: "must-not-leak", type: "hello" },
      {
        emitted_at: "2026-08-03T23:00:00Z",
        incident_id: "incident-1",
        payload: validRecordPayload,
        stream_seq: 1,
        type: "record_changed",
      },
      {
        emitted_at: "2026-08-03T23:00:00Z",
        event_id: "event-1",
        incident_id: "incident-1",
        payload: validRecordPayload,
        type: "record_changed",
      },
      {
        emitted_at: "2026-08-03T23:00:00Z",
        event_id: "event-1",
        incident_id: "incident-1",
        payload: {},
        stream_seq: 99,
        type: "ping",
      },
      {
        emitted_at: "2026-08-03T23:00:00Z",
        event_id: "event-1",
        incident_id: "incident-1",
        payload: { ...validRecordPayload, affected_views: [] },
        stream_seq: 1,
        type: "record_changed",
      },
      {
        emitted_at: "2026-08-03T23:00:00Z",
        event_id: "event-1",
        incident_id: "incident-1",
        payload: {
          job_id: "job-1",
          progress: { completed: 0, total: null },
          scope: { kind: "deployment" },
          status: "queued",
          updated_at: "2026-08-03T23:00:00Z",
        },
        stream_seq: 3,
        type: "job_progress",
      },
    ]) {
      const result = incidentStreamMessageDecoder.decode(invalid);
      expect(result).toEqual(
        expect.objectContaining({
          ok: false,
          error: expect.objectContaining({
            boundary: "generated_protocol",
            schemaId: "cartulary.ws.incident_stream_message.v1",
          }),
        }),
      );
      expect(JSON.stringify(result)).not.toContain("must-not-leak");
      expect(result).not.toHaveProperty("value");
    }
  });

  it("checks evidence protocol values through generated types", () => {
    const createRequest = {
      incident_id: "00000000-0000-4000-8000-000000000021",
      client_txn_id: "txn-create-blob",
      byte_size: 42,
      filename_hint: "evidence.txt",
      content_type_hint: "text/plain",
      sha256_hex: null,
    } satisfies CreateObjectBlobSlotRequest;
    const uploadTarget = {
      href: "/api/v1/object-uploads/upload-token",
      method: "PUT",
      expires_at: "2026-06-07T12:00:00Z",
      headers: { "X-Upload-Contract": "generated-protocol" },
    } satisfies ObjectBlobUploadTarget;
    const createEnvelope = {
      data: {
        accepted_contract: {
          byte_size: 42,
          content_type_hint: "text/plain",
          filename_hint: "evidence.txt",
          incident_id: "00000000-0000-4000-8000-000000000021",
          sha256_hex: null,
        },
        incident_id: "00000000-0000-4000-8000-000000000021",
        object_blob_id: "00000000-0000-4000-8000-000000000022",
        pending_expires_at: "2026-06-07T12:00:00Z",
        target_expires_at: "2026-06-07T12:00:00Z",
        upload_state: "pending",
        upload_target: uploadTarget,
      },
      meta: { request_id: "req-create-blob" },
    } satisfies CreateObjectBlobSlotResponse;
    const attachRequest = {
      object_blob_id: createEnvelope.data.object_blob_id,
      base_row_version: 1,
      client_txn_id: "txn-attach-blob",
    } satisfies AttachBlobToEvidenceRecordRequest;
    const attachEnvelope = {
      data: {
        change_set_id: "00000000-0000-4000-8000-000000000023",
        object_blob_id: attachRequest.object_blob_id,
        row: {
          record_id: "00000000-0000-4000-8000-000000000024",
          row_version: 2,
          cells: {},
        },
        view_schema_id: "cartulary.view.evidence.v1",
      },
      meta: { request_id: "req-attach-blob" },
    } satisfies AttachBlobToEvidenceRecordResponse;
    const handleRequest = {} satisfies IssueEvidencePreviewHandleRequest;
    const handleEnvelope = {
      data: {
        content_type: "text/plain",
        disposition: "inline",
        evidence_lifecycle_state: "available",
        expires_at: "2026-06-07T12:00:00Z",
        filename: "evidence.txt",
        handle_kind: "preview",
        href: "/api/v1/evidence-handles/preview-token",
        incident_id: "00000000-0000-4000-8000-000000000021",
        media_class: "text",
        method: "GET",
        object_blob_id: "00000000-0000-4000-8000-000000000022",
        preview_kind: "text_inline",
        record_id: "00000000-0000-4000-8000-000000000024",
        sha256: null,
        single_use: true,
        size_bytes: 42,
        upload_state: "available",
      },
      meta: { request_id: "req-handle" },
    } satisfies IssueEvidencePreviewHandleResponse;
    const errorEnvelope = {
      error: {
        status: 409,
        code: "evidence_attach_rejected",
        message: "Evidence attach was rejected.",
        request_id: "req-error",
        retryable: false,
        details: { reason_code: "blob_failed" },
      },
    } satisfies ErrorEnvelope;

    expectTypeOf(createRequest).toMatchTypeOf<CreateObjectBlobSlotRequest>();
    expectTypeOf(
      attachRequest,
    ).toMatchTypeOf<AttachBlobToEvidenceRecordRequest>();
    expectTypeOf(
      handleRequest,
    ).toMatchTypeOf<IssueEvidencePreviewHandleRequest>();
    expect(
      validateHTTPOperationResponse("createObjectBlobSlot", createEnvelope),
    ).toEqual({ ok: true });
    expect(
      validateHTTPOperationResponse(
        "attachBlobToEvidenceRecord",
        attachEnvelope,
      ),
    ).toEqual({ ok: true });
    expect(
      validateHTTPOperationResponse(
        "issueEvidencePreviewHandle",
        handleEnvelope,
      ),
    ).toEqual({ ok: true });
    expect(errorEnvelopeDecoder.decode(errorEnvelope)).toEqual({
      ok: true,
      value: errorEnvelope,
    });
  });

  it("checks account preference values through generated types", () => {
    const densityMode = "compact" satisfies DensityMode;
    const profileResource = {
      user_id: "af0f2c88-1fd2-42ad-9631-4fbbef243f30",
      email: "operator@example.test",
      display_name: "Operator",
      user_version: 1,
      created_at: "2026-06-07T12:00:00Z",
      updated_at: "2026-06-07T12:00:00Z",
    } satisfies AccountProfileResource;
    const preferencesResource = {
      user_id: profileResource.user_id,
      density_mode: densityMode,
      preferences_version: 2,
      created_at: "2026-06-07T12:00:00Z",
      updated_at: "2026-06-07T12:05:00Z",
    } satisfies AccountPreferencesResource;
    const profilePatchRequest = {
      base_user_version: profileResource.user_version,
      client_txn_id: "txn-profile",
      display_name: "Operator Prime",
    } satisfies PatchCurrentAccountProfileRequest;
    const preferencesPutRequest = {
      base_preferences_version: preferencesResource.preferences_version,
      client_txn_id: "txn-preferences",
      density_mode: null,
    } satisfies PutCurrentAccountPreferencesRequest;
    const profileEnvelope = {
      data: profileResource,
      meta: { request_id: "req-profile" },
    } satisfies PatchCurrentAccountProfileResponse;
    const preferencesEnvelope = {
      data: preferencesResource,
      meta: { request_id: "req-preferences" },
    } satisfies PutCurrentAccountPreferencesResponse;

    expectTypeOf(
      profilePatchRequest,
    ).toMatchTypeOf<PatchCurrentAccountProfileRequest>();
    expectTypeOf(
      preferencesPutRequest,
    ).toMatchTypeOf<PutCurrentAccountPreferencesRequest>();
    expect(
      validateHTTPOperationResponse(
        "patchCurrentAccountProfile",
        profileEnvelope,
      ),
    ).toEqual({ ok: true });
    expect(
      validateHTTPOperationResponse(
        "putCurrentAccountPreferences",
        preferencesEnvelope,
      ),
    ).toEqual({ ok: true });
  });
});
