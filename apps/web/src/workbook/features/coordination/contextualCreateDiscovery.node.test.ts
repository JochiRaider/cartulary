import {
  decisionsViewSchemaId,
  findingsViewSchemaId,
  getReferenceFieldContract,
  getReferencePickerTarget,
  listViewContracts,
  listWorkbookSurfaceContracts,
  partiesViewSchemaId,
  requireViewContract,
} from "@cartulary/view-contracts";
import { afterEach, describe, expect, it, vi } from "vitest";
import { jsonResponse } from "../../../testing/fetchMockTestSupport";
import { fullWorkbookViewRow } from "../../../testing/workbookFixtureData";
import { publicWorkbookSchema } from "../../../testing/workbookSchemaTestSupport";
import { createWorkbookAuthoringReader } from "../../adapters/createWorkbookAuthoringReader";
import { emptyWorkbookQueryState } from "../../models/workbookQuery";
import {
  contextualCreateDraft,
  contextualReferenceTarget,
  isContextualCreateFeature,
} from "./contextualCreateModel";
import {
  coordinationReferenceFields,
  coordinationTarget,
} from "./coordinationCreateModel";

afterEach(() => vi.unstubAllGlobals());
const incident = "10000000-0000-4000-8000-000000000001",
  id = "20000000-0000-4000-8000-000000000002";
const queryState = emptyWorkbookQueryState();
describe("contextual target reference discovery", () => {
  it("gives every create-writable reference field of a contextual or coordination target the registry's picker target", () => {
    const order = listWorkbookSurfaceContracts().map(
      (surface) => surface.viewSchemaId,
    );
    const flows = {
      contextual: new Set<string>(),
      coordination: new Set<string>(),
    };
    for (const view of listViewContracts())
      for (const feature of view.inspectorConfig.featureGroups) {
        const coordination = coordinationTarget(feature);
        if (coordination) flows.coordination.add(coordination.viewSchemaId);
        else if (
          isContextualCreateFeature(feature) &&
          feature.routeBinding.targetViewSchemaId
        )
          flows.contextual.add(feature.routeBinding.targetViewSchemaId);
      }
    expect(flows.contextual.size).toBeGreaterThan(0);
    expect(flows.coordination.size).toBeGreaterThan(0);
    let checked = 0;
    for (const flow of ["contextual", "coordination"] as const)
      for (const view of flows[flow]) {
        const target = requireViewContract(view);
        for (const field of target.fields.filter(
          (item) => item.createWritable,
        )) {
          const label = `${flow} ${field.fieldKey}`;
          const registered = getReferenceFieldContract(view, field.fieldKey);
          // Every reference field these flows create is registered.
          if (field.directReferenceContractId !== null)
            expect(registered, label).toBeDefined();
          const expected =
            registered === undefined
              ? undefined
              : registered.identityKind === "incident_member"
                ? { identityKind: "incident_member" }
                : {
                    identityKind: registered.identityKind,
                    viewSchemaIds: order.filter((surface) =>
                      registered.targetViewSchemaIds.includes(surface),
                    ),
                  };
          if (flow === "contextual")
            expect(contextualReferenceTarget(target, field), label).toEqual(
              expected,
            );
          else {
            expect(
              getReferencePickerTarget(view, field.fieldKey),
              label,
            ).toEqual(expected);
            // The owner retains and verifies labels for exactly these fields.
            expect(
              coordinationReferenceFields(target).includes(field),
              label,
            ).toBe(expected !== undefined);
          }
          if (expected) checked++;
        }
      }
    expect(checked).toBeGreaterThan(0);
  });
  it("verifies every declared route and seed structurally against public discovery and rejects changed capabilities", async () => {
    let unavailable = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: unknown) => {
        const view = String(url).split("/view-schemas/")[1];
        const contract = requireViewContract(decodeURIComponent(view ?? ""));
        const data = publicWorkbookSchema(contract);
        return jsonResponse({
          data: { ...data, create_capable: !unavailable },
          meta: { request_id: "discovery" },
        });
      }),
    );
    const reader = createWorkbookAuthoringReader({
      apiBase: undefined,
      incidentId: incident,
      authority: { revision: () => 0, reportUncertain: () => {} },
    });
    let checked = 0;
    for (const source of listViewContracts()) {
      for (const feature of source.inspectorConfig.featureGroups.filter(
        (group) => isContextualCreateFeature(group),
      )) {
        const draft = contextualCreateDraft(
          1,
          {
            actorId: id,
            incidentId: incident,
            sessionIdentity: "session",
            role: "editor",
            closed: false,
          },
          {
            cells: {},
            subject: {
              kind: "live",
              recordId: id,
              rowVersion: 1,
              viewSchemaId: source.viewSchemaId,
              label: "Source",
              surfaceLabel: source.title,
            },
          },
          feature,
          { kind: "view_schema", id: source.viewSchemaId },
        );
        if (!draft) throw new Error("Expected contextual draft");
        await expect(
          reader.verify(draft, new AbortController().signal),
        ).resolves.toBeUndefined();
        unavailable = true;
        await expect(
          reader.verify(draft, new AbortController().signal),
        ).rejects.toThrow("What you can create has changed");
        unavailable = false;
        checked++;
      }
    }
    // Every contextual entry point the registry declares was verified; the
    // adopted per-surface counts are checked once, at generation.
    expect(checked).toBe(
      listViewContracts().flatMap((source) =>
        source.inspectorConfig.featureGroups.filter((group) =>
          isContextualCreateFeature(group),
        ),
      ).length,
    );
    expect(checked).toBeGreaterThan(0);
  });
  it("reads pages of 100 for every implemented record surface, including Parties, Decisions and optional collections", async () => {
    const fetch = vi.fn(async (_url: unknown, init: RequestInit) => {
      const view = String(_url).split("/views/")[1]?.split("/")[0];
      if (!view) throw new Error("Expected view query");
      const contract = requireViewContract(decodeURIComponent(view));
      const body = JSON.parse(init.body as string);
      return jsonResponse({
        data: {
          incident_id: incident,
          view_schema_id: contract.viewSchemaId,
          rows: [fullWorkbookViewRow(contract, id, 1, {})],
        },
        meta: {
          request_id: "query",
          query: {
            sort: contract.defaultSort.map((item) => ({
              field_key: item.fieldKey,
              direction: item.direction,
            })),
            filters: body.filters ?? [],
          },
          paging: { limit: 100, has_more: true, next_cursor: "next" },
        },
      });
    });
    vi.stubGlobal("fetch", fetch);
    const reportUncertain = vi.fn(),
      reader = createWorkbookAuthoringReader({
        apiBase: undefined,
        incidentId: incident,
        authority: { revision: () => 0, reportUncertain },
      });
    for (const contract of listViewContracts()) {
      const result = await reader.page({
        source: { identityKind: "record", viewSchemaId: contract.viewSchemaId },
        queryState,
        cursor: null,
        signal: new AbortController().signal,
      });
      expect(result).toMatchObject({
        kind: "accepted",
        value: {
          hasMore: true,
          nextCursor: "next",
          candidates: [{ recordId: id, viewSchemaId: contract.viewSchemaId }],
        },
      });
    }
    expect(
      fetch.mock.calls.every(
        ([, init]) => JSON.parse(init.body as string).limit === 100,
      ),
    ).toBe(true);
    expect(
      fetch.mock.calls
        .map(([url]) => String(url))
        .some((url) => url.includes(encodeURIComponent(partiesViewSchemaId))),
    ).toBe(true);
    expect(
      fetch.mock.calls
        .map(([url]) => String(url))
        .some((url) => url.includes(encodeURIComponent(decisionsViewSchemaId))),
    ).toBe(true);
    expect(
      fetch.mock.calls
        .map(([url]) => String(url))
        .some((url) => url.includes(encodeURIComponent(findingsViewSchemaId))),
    ).toBe(true);
    fetch.mockRejectedValueOnce(new TypeError("Network disconnected"));
    const failedInput = {
      source: {
        identityKind: "party",
        viewSchemaId: partiesViewSchemaId,
      } as const,
      queryState,
      cursor: "captured-cursor",
      signal: new AbortController().signal,
    };
    expect(await reader.page(failedInput)).toMatchObject({
      kind: "rejected",
      failure: { kind: "retryable" },
    });
    expect(await reader.page(failedInput)).toMatchObject({ kind: "accepted" });
    expect(fetch.mock.calls.at(-1)?.[1].body).toEqual(
      fetch.mock.calls.at(-2)?.[1].body,
    );
    expect(reportUncertain).not.toHaveBeenCalled();
  });
  it("paginates membership inventory and rejects mismatched incident and cursor responses", async () => {
    const membership = {
      incident_id: incident,
      user_id: id,
      display_name: "Incident member",
      role: "editor",
      added_by_user_id: id,
      joined_at: "2026-09-12T20:00:00Z",
      membership_version: 1,
      updated_at: "2026-09-12T20:00:00Z",
      updated_by_user_id: null,
    };
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(
        jsonResponse({
          data: { memberships: [membership] },
          meta: {
            request_id: "members",
            paging: { limit: 100, has_more: true, next_cursor: "opaque" },
          },
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          data: { memberships: [] },
          meta: {
            request_id: "members2",
            paging: { limit: 100, has_more: false, next_cursor: null },
          },
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          data: { memberships: [{ ...membership, incident_id: id }] },
          meta: {
            request_id: "members3",
            paging: { limit: 100, has_more: false, next_cursor: null },
          },
        }),
      );
    vi.stubGlobal("fetch", fetch);
    const reader = createWorkbookAuthoringReader({
      apiBase: undefined,
      incidentId: incident,
      authority: { revision: () => 0, reportUncertain: () => {} },
    });
    const input = {
      source: { identityKind: "incident_member" } as const,
      queryState,
      cursor: null,
      signal: new AbortController().signal,
    };
    expect(await reader.page(input)).toMatchObject({
      kind: "accepted",
      value: {
        candidates: [{ recordId: id, displayText: "Incident member" }],
        hasMore: true,
        nextCursor: "opaque",
      },
    });
    expect(await reader.page({ ...input, cursor: "opaque" })).toMatchObject({
      kind: "accepted",
      value: { candidates: [], hasMore: false },
    });
    expect(String(fetch.mock.calls[1]?.[0])).toContain("cursor_token=opaque");
    expect(String(fetch.mock.calls[1]?.[0])).toContain("limit=100");
    expect(await reader.page(input)).toMatchObject({ kind: "rejected" });
  });
});
