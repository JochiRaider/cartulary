import {
  hostsViewSchemaId,
  identitiesViewSchemaId,
  requireViewContract,
} from "@cartulary/view-contracts";
import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import {
  mergeAuthority as authority,
  mergeEntityRow as entityRow,
  mergeIncidentId as incidentId,
  mergeLoserId as loserId,
  mergeReceipt,
  mergeSurvivorId as survivorId,
} from "../../../testing/entityMergeTestSupport";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import { acceptedQueryMetadata } from "../../../testing/workbookFixtureData";
import { workbookEntityCandidatePolicy } from "../../adapters/createWorkbookEntityCandidateReader";
import { createWorkbookEntityMergeAdapter } from "../../adapters/createWorkbookEntityMergeAdapter";
import type { EntityRow } from "../../models/entityWorkbookModel";
import type { WorkbookEntityCandidatePort } from "../../ports/WorkbookEntityCandidatePort";
import type { WorkbookRecordLocatorPort } from "../../query/WorkbookRecordLocatorPort";
import type { EntityMergeTransportOutcome } from "./entityMergeOperation";
import { useEntityMergeController } from "./useEntityMergeController";
import { WorkbookEntityMergeOwner } from "./WorkbookEntityMergeOwner";

const otherId = "00000000-0000-4000-8000-000000007102";
const goneId = "00000000-0000-4000-8000-000000007104";
type Props = Parameters<typeof useEntityMergeController>[0];
function accepted(type: "host" | "identity"): EntityMergeTransportOutcome {
  return { kind: "acknowledged", receipt: mergeReceipt(type) };
}

function setup(type: "host" | "identity" = "host") {
  const owner = new WorkbookEntityMergeOwner(
    incidentId,
    { create: () => "merge-id" },
    ownerAuthorityPortFake({ read: async () => null }),
    { canReserve: () => true, coordinate: async () => true },
  );
  owner.setAuthority(authority);
  const merge = vi.fn(
    async (): Promise<EntityMergeTransportOutcome> => accepted(type),
  );
  owner.configure({
    ...createWorkbookEntityMergeAdapter({ apiBase: undefined, incidentId }),
    send: merge,
  });
  const survivor = entityRow(survivorId, 7, type);
  const loser = entityRow(loserId, 2, type);
  const contract = requireViewContract(
    type === "host" ? hostsViewSchemaId : identitiesViewSchemaId,
  );
  // The entity-candidates read: the survivor, the duplicate, an unrelated
  // record and one the locator no longer finds.
  const listed = [
    survivor,
    loser,
    entityRow(otherId, 1, type),
    entityRow(goneId, 4, type),
  ];
  const page = vi.fn<WorkbookEntityCandidatePort["page"]>(async () => ({
    kind: "accepted",
    value: {
      candidates: listed.map((row) => ({
        recordId: row.recordId,
        rowVersion: row.rowVersion,
        entityType: type,
        displayText: row.label,
      })),
      nextCursor: null,
      hasMore: false,
    },
  }));
  const current = new Map<string, EntityRow>(
    listed
      .filter((row) => row.recordId !== goneId)
      .map((row) => [row.recordId, row]),
  );
  const locate = vi.fn<WorkbookRecordLocatorPort["locate"]>(
    async ({ recordId }) => {
      const row = current.get(recordId);
      return {
        kind: "accepted",
        value:
          row === undefined
            ? { outcome: "unavailable" }
            : {
                outcome: "located",
                page: {
                  incidentId,
                  viewSchemaId: contract.viewSchemaId,
                  rows: [row.rawRow],
                  ...acceptedQueryMetadata(contract.viewSchemaId),
                },
              },
      };
    },
  );
  const discard = vi.fn();
  const drafts = vi.fn(() => false);
  const refresh = vi.fn(async () => undefined);
  const preview = vi.fn(async () => undefined);
  owner.registerProjectionRefresh(refresh);
  let props: Props = {
    canMerge: true,
    candidatePort: { policy: workbookEntityCandidatePolicy, page },
    contract,
    discardAffectedDrafts: discard,
    hasAffectedDraft: drafts,
    knownRows: [survivor],
    lifecycleResetKey: "lifecycle",
    loadSurvivorPreview: preview,
    locator: { locate },
    originSurface: type,
    owner,
    selectedEntity: survivor,
  };
  const hook = renderHook(
    (current: Props) => useEntityMergeController(current),
    { initialProps: props },
  );
  const rerender = (patch: Partial<Props>) => {
    props = { ...props, ...patch };
    hook.rerender(props);
  };
  const open = async () => {
    act(() => hook.result.current.commands.start());
    await vi.waitFor(() =>
      expect(hook.result.current.candidates.phase).toBe("ready"),
    );
  };
  const choose = async (id: string) => {
    await act(async () => hook.result.current.commands.selectCandidate(id));
    await vi.waitFor(() =>
      expect(hook.result.current.snapshot.target?.phase).not.toBe("reading"),
    );
  };
  const review = async () => {
    await open();
    await choose(loserId);
    act(() => hook.result.current.commands.review());
    expect(hook.result.current.snapshot.reviewed).not.toBeNull();
  };
  return {
    ...hook,
    rerender,
    review,
    open,
    choose,
    merge,
    owner,
    page,
    locate,
    survivor,
    loser,
    discard,
    drafts,
    refresh,
    preview,
  };
}

describe("useEntityMergeController", () => {
  it("lists candidates only from the entity-candidates read, reads the chosen one once and gates submission on a choosable record", async () => {
    for (const type of ["host", "identity"] as const) {
      const t = setup(type);
      expect(t.page).not.toHaveBeenCalled();
      expect(t.result.current.snapshot.open).toBe(false);
      await t.open();
      expect(t.page).toHaveBeenCalledTimes(1);
      expect(t.page.mock.calls[0]?.[0]).toMatchObject({
        entityType: type,
        search: "",
        cursor: null,
      });
      // No loaded row other than the survivor exists; the read still lists
      // every candidate, and the controller never offers the survivor.
      expect(
        t.result.current.candidates.candidates.map((row) => row.recordId),
      ).toContain(loserId);
      act(() => t.result.current.commands.selectCandidate(survivorId));
      expect(t.result.current.snapshot.candidateId).toBe("");
      expect(t.locate).not.toHaveBeenCalled();
      expect(t.result.current.snapshot.loser).toBeNull();
      await t.choose(goneId);
      expect(t.locate).toHaveBeenCalledTimes(1);
      expect(t.locate.mock.calls[0]?.[0]).toMatchObject({
        recordId: goneId,
        queryState: { sort: [], filters: [] },
      });
      expect(t.result.current.snapshot.loser).toBeNull();
      expect(t.result.current.snapshot.candidateId).toBe("");
      expect(t.result.current.snapshot.unavailable[goneId]).toMatch(
        /^Unavailable: /,
      );
      await t.choose(goneId);
      expect(t.locate).toHaveBeenCalledTimes(1);
      await t.choose(loserId);
      expect(t.locate).toHaveBeenCalledTimes(2);
      expect(t.result.current.snapshot.loser?.recordId).toBe(loserId);
      expect(t.result.current.snapshot.plan).not.toBeNull();
      act(() => t.result.current.commands.review());
      expect(t.result.current.snapshot.reviewed).not.toBeNull();
      expect(t.locate).toHaveBeenCalledTimes(2);
      t.unmount();
    }
  });

  it("captures the reviewed pair and synchronously admits only one confirmation", async () => {
    for (const type of ["host", "identity"] as const) {
      const t = setup(type);
      await t.review();
      const reviewed = t.result.current.snapshot.reviewed;
      expect(reviewed).toMatchObject({
        entityType: type,
        authority,
        originSurface: type,
        survivor: { recordId: survivorId, baseRowVersion: 7 },
        loser: { recordId: loserId, baseRowVersion: 2 },
      });
      expect(Object.isFrozen(reviewed)).toBe(true);
      await act(async () => {
        const confirm = t.result.current.commands.confirm;
        await Promise.all([confirm(), confirm()]);
      });
      expect(t.merge).toHaveBeenCalledTimes(1);
      expect(t.merge).toHaveBeenCalledWith(
        expect.objectContaining({
          id: "merge-id",
          review: reviewed,
        }),
        expect.any(AbortSignal),
      );
      expect(t.discard).not.toHaveBeenCalled();
      expect(t.refresh).toHaveBeenCalledTimes(1);
      expect(t.preview).toHaveBeenCalledWith(survivorId);
      await act(() => t.result.current.commands.confirm());
      expect(t.merge).toHaveBeenCalledTimes(1);
      t.unmount();
    }
  });

  it("invalidates confirmation synchronously for either participant, reason, eligibility, view or authority", async () => {
    for (const type of ["host", "identity"] as const)
      for (const change of [
        "survivor",
        "loser",
        "survivor_version",
        "loser_version",
        "merged",
        "reason",
        "view",
        "role",
        "session",
        "actor",
        "closed",
        "closure",
        "access",
      ] as const) {
        const t = setup(type);
        await t.review();
        const confirm = t.result.current.commands.confirm;
        act(() => {
          switch (change) {
            case "survivor":
              t.rerender({ selectedEntity: entityRow(otherId, 1, type) });
              break;
            case "loser":
              t.result.current.commands.selectCandidate(otherId);
              break;
            case "survivor_version": {
              const updated = entityRow(survivorId, 8, type);
              t.rerender({ selectedEntity: updated, knownRows: [updated] });
              break;
            }
            case "loser_version":
              t.rerender({
                knownRows: [t.survivor, entityRow(loserId, 3, type)],
              });
              break;
            case "merged":
              t.rerender({
                knownRows: [t.survivor, { ...t.loser, state: "merged" }],
              });
              break;
            case "reason":
              t.result.current.commands.setReason("Changed after review");
              break;
            case "view":
              t.rerender({ originSurface: "other-view" });
              break;
            case "role":
              t.owner.setAuthority({ ...authority, role: "viewer" });
              break;
            case "session":
              t.owner.setAuthority({
                ...authority,
                sessionIdentity: "replacement",
              });
              break;
            case "actor":
              t.owner.setAuthority({ ...authority, actorId: "different" });
              break;
            case "closed":
              t.owner.closeIncident();
              break;
            case "closure":
              t.result.current.commands.reset();
              break;
            case "access":
              t.owner.suspend();
              break;
          }
          void confirm();
        });
        await act(async () => {});
        expect(t.merge, `${type}:${change}`).not.toHaveBeenCalled();
        expect(t.result.current.snapshot.reviewed).toBeNull();
        t.unmount();
      }
  });

  it("requires explicit completion or scoped discard of participant drafts before review", async () => {
    const t = setup();
    t.drafts.mockReturnValue(true);
    t.rerender({});
    await t.open();
    await t.choose(loserId);
    act(() => t.result.current.commands.review());
    expect(t.result.current.snapshot.reviewed).toBeNull();
    expect(t.discard).not.toHaveBeenCalled();
    act(() => t.result.current.commands.discardDrafts());
    expect(t.discard).toHaveBeenCalledWith([survivorId, loserId]);
    t.drafts.mockReturnValue(false);
    t.rerender({});
    act(() => t.result.current.commands.review());
    expect(t.result.current.snapshot.reviewed).not.toBeNull();
    t.unmount();
  });

  it("fences presentation callbacks after closure or authorization loss", async () => {
    for (const detach of ["closure", "access"] as const) {
      const t = setup();
      let settle: ((value: EntityMergeTransportOutcome) => void) | undefined;
      t.merge.mockImplementation(
        () =>
          new Promise((resolve) => {
            settle = resolve;
          }),
      );
      await t.review();
      let pending: Promise<void> | undefined;
      act(() => {
        pending = t.result.current.commands.confirm();
      });
      await act(async () => {
        await vi.waitFor(() => expect(settle).toBeDefined());
      });
      act(() => {
        if (detach === "closure") t.result.current.commands.reset();
        else t.owner.suspend();
      });
      await act(async () => {
        settle?.(accepted("host"));
        await pending;
      });
      expect(t.preview).not.toHaveBeenCalled();
      expect(t.discard).not.toHaveBeenCalled();
      t.unmount();
    }
  });
});
