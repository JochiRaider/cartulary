import {
  assessmentsViewSchemaId,
  evidenceViewSchemaId,
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { isContextualCreateFeature } from "../features/coordination/contextualCreateModel";
import {
  inspectorContextualCapabilities,
  inspectorRelatedCreationOwner,
  isCoordinationCreateFeature,
  isNoteCreateFeature,
} from "./inspectorCapabilityResolver";
import { useInspectorCreateRelatedWorkflow } from "./useInspectorCreateRelatedWorkflow";
import {
  buildWorkbookInspectorSubject,
  type WorkbookInspectorLiveRowBinding,
} from "./workbookInspectorSubject";

const timeline = requireViewContract("cartulary.view.timeline.v2");

function liveTimelineSubject(): WorkbookInspectorLiveRowBinding {
  const subject = buildWorkbookInspectorSubject({
    config: timeline.inspectorConfig,
    kind: "live",
    label: "Timeline row",
    recordId: "11111111-1111-4111-8111-111111111111",
    rowVersion: 3,
    surfaceLabel: "Timeline",
  });
  if (subject?.kind !== "live") throw new Error("Live subject fixture");
  return { cells: {}, subject };
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

describe("useInspectorCreateRelatedWorkflow", () => {
  it("binds every authored creation feature to exactly one retained operation owner", () => {
    const owners = new Set<string>();
    for (const contract of listViewContracts()) {
      const declared = contract.inspectorConfig.featureGroups.filter(
        (feature) =>
          feature.routeBinding.kind === "view_row_create" ||
          isNoteCreateFeature(feature),
      );
      for (const feature of declared) {
        // Independent feature-owner predicates over typed facts must
        // partition the authored projection.
        const target = feature.routeBinding.targetViewSchemaId;
        const matches = [
          isContextualCreateFeature(feature) && "contextual",
          isCoordinationCreateFeature(feature) && "coordination",
          isNoteCreateFeature(feature) && "note",
          target === evidenceViewSchemaId && "timeline_evidence",
          target === assessmentsViewSchemaId && "assessment",
        ].filter(Boolean);
        expect(
          matches,
          `${contract.viewSchemaId}:${feature.featureGroupKey}`,
        ).toHaveLength(1);
        expect(
          inspectorRelatedCreationOwner(contract.viewSchemaId, feature),
        ).toBe(matches[0]);
        const capabilities = inspectorContextualCapabilities({
          config: contract.inspectorConfig,
          panelId: feature.panelId,
        });
        expect(
          capabilities.filter((c) => c.featureGroup === feature),
        ).toHaveLength(1);
        owners.add(String(matches[0]));
      }
    }
    expect([...owners].sort()).toEqual([
      "assessment",
      "contextual",
      "coordination",
      "note",
      "timeline_evidence",
    ]);
  });

  it("omits unbound additive creation and never dispatches a fallback", async () => {
    const feature = timeline.inspectorConfig.featureGroups.find(
      (f) => f.featureGroupKey === "create_related.task_request",
    );
    if (!feature) throw new Error("Missing authored feature");
    // Typed facts that select no owner: an unknown target surface.
    const unbound = {
      ...feature,
      featureGroupKey: "create_related.future",
      routeBinding: {
        ...feature.routeBinding,
        targetViewSchemaId: "cartulary.view.future.v1",
      },
    };
    // A command the surface does not declare, whatever owner its facts select.
    const undeclared = { ...feature, featureGroupKey: "create_related.future" };
    const fetch = vi.spyOn(globalThis, "fetch");
    const selectedSubject = liveTimelineSubject();
    const { result, unmount } = renderHook(() =>
      useInspectorCreateRelatedWorkflow({ selectedSubject }),
    );
    act(() => {
      expect(result.current.commands.begin(unbound)).toBe(false);
      result.current.commands.begin(undeclared);
      result.current.commands.cancel();
    });
    expect(
      inspectorRelatedCreationOwner(timeline.viewSchemaId, unbound),
    ).toBeNull();
    expect(result.current.snapshot.workflow).toBeNull();
    await act(settle);
    expect(fetch).not.toHaveBeenCalled();
    unmount();
    fetch.mockRestore();
  });

  it("does not replace a missing retained owner with a generic form or transport", async () => {
    const fetch = vi.spyOn(globalThis, "fetch");
    const selectedSubject = liveTimelineSubject();
    const { result, unmount } = renderHook(() =>
      useInspectorCreateRelatedWorkflow({ selectedSubject }),
    );
    const claimed: string[] = [];
    for (const feature of timeline.inspectorConfig.featureGroups) {
      act(() => {
        if (result.current.commands.begin(feature))
          claimed.push(feature.featureGroupKey);
      });
      expect(
        result.current.snapshot.workflow,
        feature.featureGroupKey,
      ).toBeNull();
    }
    // Every command a retained owner of this hook would own is claimed.
    const owned = timeline.inspectorConfig.featureGroups
      .filter((feature) =>
        ["contextual", "coordination", "note"].includes(
          inspectorRelatedCreationOwner(timeline.viewSchemaId, feature) ?? "",
        ),
      )
      .map((feature) => feature.featureGroupKey);
    expect(owned.length).toBeGreaterThan(0);
    expect(claimed.sort()).toEqual(owned.sort());
    await act(settle);
    expect(result.current.snapshot.workflow).toBeNull();
    expect(fetch).not.toHaveBeenCalled();
    expect(Object.keys(result.current.commands).sort()).toEqual([
      "begin",
      "cancel",
    ]);
    unmount();
    fetch.mockRestore();
  });
});
