import {
  type InspectorConfig,
  type InspectorFeatureGroup,
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  admitCanonicalInspectorFeature,
  inspectorFeatureIdentity,
} from "./canonicalInspectorAdmission";
import {
  inspectorContextualCapabilities,
  inspectorDetailsUpdateFeature,
  inspectorRecordHistoryActions,
} from "./inspectorCapabilityResolver";
import {
  workbookInspectorCommandFamily,
  workbookInspectorCreateCommitLabel,
} from "./presentation/workbookInspectorPresentationModel";

afterEach(() => {
  vi.doUnmock("@cartulary/view-contracts");
  vi.resetModules();
});

describe("inspector capability resolver", () => {
  it("admits every declared feature group as its canonical object", () => {
    const identities = new Set<string>();
    let featureCount = 0;

    for (const contract of listViewContracts()) {
      expect(contract.inspectorConfig.featureGroups.length).toBeGreaterThan(0);
      for (const featureGroup of contract.inspectorConfig.featureGroups) {
        expect(
          admitCanonicalInspectorFeature(
            contract.inspectorConfig,
            featureGroup.featureGroupKey,
          ),
        ).toBe(featureGroup);
        identities.add(
          inspectorFeatureIdentity(contract.viewSchemaId, featureGroup),
        );
        featureCount += 1;
      }
    }

    expect(identities.size).toBe(featureCount);
  });

  it("classifies every contextual and history binding by its declared route", () => {
    for (const contract of listViewContracts()) {
      const contextual = contract.inspectorConfig.panels.flatMap((panel) =>
        inspectorContextualCapabilities({
          config: contract.inspectorConfig,
          panelId: panel.panelId,
        }),
      );
      const kindByIdentity = new Map(
        contextual.map((capability) => [
          inspectorFeatureIdentity(
            contract.viewSchemaId,
            capability.featureGroup,
          ),
          capability.kind,
        ]),
      );
      expect(kindByIdentity.size, contract.viewSchemaId).toBe(
        contextual.length,
      );
      for (const capability of contextual) {
        expect(
          contract.inspectorConfig.featureGroups.includes(
            capability.featureGroup,
          ),
        ).toBe(true);
      }
      let historyFeatures = 0;
      for (const featureGroup of contract.inspectorConfig.featureGroups) {
        const identity = inspectorFeatureIdentity(
          contract.viewSchemaId,
          featureGroup,
        );
        const historyActions = inspectorRecordHistoryActions(
          withFeatureGroups(contract.inspectorConfig, [featureGroup]),
        ).size;
        expect(historyActions, identity).toBeLessThanOrEqual(1);
        const isHistory = historyActions === 1;
        if (isHistory) historyFeatures += 1;
        expect(kindByIdentity.get(identity) ?? null, identity).toBe(
          expectedContextualKind(featureGroup),
        );
        expect(isHistory, identity).toBe(
          featureGroup.routeBinding.kind === "record_action" &&
            [
              "record_delete_route",
              "record_restore_route",
              "record_rollback_route",
            ].includes(featureGroup.routeBinding.owner),
        );
        expect(kindByIdentity.has(identity) && isHistory, identity).toBe(false);
      }
      expect(historyFeatures, contract.viewSchemaId).toBe(
        inspectorRecordHistoryActions(contract.inspectorConfig).size,
      );
    }
  });

  it("admits ordinary Details submission only through the declared details.update binding", () => {
    let declared = 0;
    for (const contract of listViewContracts()) {
      const config = contract.inspectorConfig;
      const feature = config.featureGroups.find(
        (group) => group.featureGroupKey === "details.update",
      );
      // The binding exists exactly where an existing row has a writable field.
      expect(feature !== undefined, contract.viewSchemaId).toBe(
        contract.fields.some(
          (field) => field.patchWritable && field.writeKind !== "read_only",
        ),
      );
      expect(inspectorDetailsUpdateFeature(config) ?? undefined).toBe(feature);
      if (!feature) continue;
      declared += 1;
      // A surface that stops declaring it, or alters it, offers no submission.
      expect(
        inspectorDetailsUpdateFeature(
          withFeatureGroups(
            config,
            config.featureGroups.filter((group) => group !== feature),
          ),
        ),
      ).toBeNull();
      for (const altered of [
        { ...feature, panelId: "workflow" as const },
        {
          ...feature,
          routeBinding: {
            ...feature.routeBinding,
            kind: "record_action" as const,
          },
        },
        {
          ...feature,
          routeBinding: { ...feature.routeBinding, actionKey: "details.other" },
        },
      ])
        expect(
          inspectorDetailsUpdateFeature(
            withFeatureGroups(
              config,
              config.featureGroups.map((group) =>
                group === feature ? altered : group,
              ),
            ),
          ),
        ).toBeNull();
    }
    expect(declared).toBeGreaterThan(0);
  });

  it("derives each command family from the binding and its panel, never from a label", () => {
    const families = new Set<string>();
    for (const contract of listViewContracts())
      for (const group of contract.inspectorConfig.featureGroups) {
        const kind = group.routeBinding.kind;
        const expected =
          group.panelId === "history"
            ? "Review"
            : kind === "panel_read" ||
                // Referenced by contributes one Inspect command (REQ-03-325).
                kind === "record_references" ||
                kind === "evidence_access" ||
                group.featureGroupKey === "details.update"
              ? "Inspect"
              : kind === "view_row_create" ||
                  kind === "surface_pivot" ||
                  kind === "record_location" ||
                  group.panelId === "workflow"
                ? "Follow up"
                : "Relate";
        expect(
          workbookInspectorCommandFamily(group),
          `${contract.viewSchemaId}/${group.featureGroupKey}`,
        ).toBe(expected);
        expect(
          workbookInspectorCommandFamily({ ...group, label: "Renamed" }),
        ).toBe(expected);
        families.add(expected);
      }
    expect([...families].sort()).toEqual([
      "Follow up",
      "Inspect",
      "Relate",
      "Review",
    ]);
  });

  it("names every create command for its opening and derives the commit text from the same label", () => {
    const labels = new Map<string, string>();
    for (const contract of listViewContracts())
      for (const feature of contract.inspectorConfig.featureGroups) {
        // One authored label for a key on every surface that carries it.
        const known = labels.get(feature.featureGroupKey);
        expect(
          known ?? feature.label,
          `${contract.viewSchemaId}:${feature.featureGroupKey}`,
        ).toBe(feature.label);
        labels.set(feature.featureGroupKey, feature.label);
        if (!feature.featureGroupKey.startsWith("create_related.")) continue;
        expect(feature.label.startsWith("New ")).toBe(true);
        const commit = workbookInspectorCreateCommitLabel(feature.label);
        expect(commit).toBe(`Create ${feature.label.slice(4)}`);
        expect(commit.toLowerCase()).not.toBe(feature.label.toLowerCase());
      }
    expect(labels.size).toBeGreaterThan(0);
    // A label that is not a create command label has no commit text.
    expect(() => workbookInspectorCreateCommitLabel("Show details")).toThrow();
  });

  it("isolates additive, altered, and duplicate addressed tuples without losing siblings", () => {
    const canonicalConfig = requireViewContract(
      "cartulary.view.timeline.v2",
    ).inspectorConfig;
    const canonical = requireFeature(canonicalConfig, "create_related.note");
    const sibling = requireFeature(canonicalConfig, "details.read");
    const additive = { ...canonical, featureGroupKey: "future.unknown_action" };
    const additiveConfig = withFeatureGroups(canonicalConfig, [
      ...canonicalConfig.featureGroups,
      additive,
    ]);

    expect(
      admitCanonicalInspectorFeature(additiveConfig, additive.featureGroupKey),
    ).toBeNull();
    expect(
      admitCanonicalInspectorFeature(additiveConfig, canonical.featureGroupKey),
    ).toBe(canonical);

    for (const altered of [
      { ...canonical, featureGroupKey: "create_related.changed" },
      { ...canonical, panelId: "details" as const },
      {
        ...canonical,
        routeBinding: {
          ...canonical.routeBinding,
          kind: "record_patch" as const,
        },
      },
      {
        ...canonical,
        routeBinding: {
          ...canonical.routeBinding,
          owner: "record_patch_route" as const,
        },
      },
      {
        ...canonical,
        routeBinding: {
          ...canonical.routeBinding,
          actionKey: "create_related.changed",
        },
      },
    ]) {
      const alteredConfig = replaceFeature(canonicalConfig, canonical, altered);
      expect(
        admitCanonicalInspectorFeature(alteredConfig, altered.featureGroupKey),
      ).toBeNull();
      expect(
        admitCanonicalInspectorFeature(alteredConfig, sibling.featureGroupKey),
      ).toBe(sibling);
    }

    const duplicateConfig = withFeatureGroups(canonicalConfig, [
      ...canonicalConfig.featureGroups,
      canonical,
    ]);
    expect(
      admitCanonicalInspectorFeature(
        duplicateConfig,
        canonical.featureGroupKey,
      ),
    ).toBeNull();
    expect(
      admitCanonicalInspectorFeature(duplicateConfig, sibling.featureGroupKey),
    ).toBe(sibling);
  });

  it("admits label-only variants but returns the canonical projected feature", () => {
    const canonicalConfig = requireViewContract(
      "cartulary.view.timeline.v2",
    ).inspectorConfig;
    const canonical = requireFeature(canonicalConfig, "create_related.note");
    const localizedConfig = replaceFeature(canonicalConfig, canonical, {
      ...canonical,
      label: "Localized label",
    });

    expect(
      admitCanonicalInspectorFeature(
        localizedConfig,
        canonical.featureGroupKey,
      ),
    ).toBe(canonical);
    expect(
      inspectorContextualCapabilities({
        config: localizedConfig,
        panelId: canonical.panelId,
      }).find(
        (capability) =>
          capability.featureGroup.featureGroupKey === canonical.featureGroupKey,
      )?.featureGroup,
    ).toBe(canonical);
  });

  it("omits a canonically declared future confirmed capability", async () => {
    const actual = await vi.importActual<
      typeof import("@cartulary/view-contracts")
    >("@cartulary/view-contracts");
    const contract = actual.requireViewContract("cartulary.view.timeline.v2");
    const confirmedFeature = {
      ...requireFeature(contract.inspectorConfig, "create_related.note"),
      requiresConfirmation: true,
    };
    const mockedContract = {
      ...contract,
      inspectorConfig: replaceFeature(
        contract.inspectorConfig,
        requireFeature(contract.inspectorConfig, "create_related.note"),
        confirmedFeature,
      ),
    };
    vi.resetModules();
    vi.doMock("@cartulary/view-contracts", () => ({
      ...actual,
      listViewContracts: () => [mockedContract],
    }));
    const resolver = await import("./inspectorCapabilityResolver");

    expect(
      resolver
        .inspectorContextualCapabilities({
          config: mockedContract.inspectorConfig,
          panelId: confirmedFeature.panelId,
        })
        .some(
          (capability) =>
            capability.featureGroup.featureGroupKey ===
            confirmedFeature.featureGroupKey,
        ),
    ).toBe(false);
  });
});

function requireFeature(
  config: InspectorConfig,
  featureGroupKey: string,
): InspectorFeatureGroup {
  const featureGroup = config.featureGroups.find(
    (candidate) => candidate.featureGroupKey === featureGroupKey,
  );
  if (featureGroup === undefined) {
    throw new Error(`Missing inspector feature ${featureGroupKey}`);
  }
  return featureGroup;
}

/** The contextual capability a binding must resolve to, from its route alone. */
function expectedContextualKind(featureGroup: InspectorFeatureGroup) {
  const route = featureGroup.routeBinding;
  if (
    route.kind === "indicator_observations" ||
    route.kind === "indicator_lifecycle"
  )
    return "indicator";
  if (route.kind === "view_row_create") return "create_related";
  if (route.kind === "surface_pivot") return "surface_pivot";
  if (route.owner === "record_linked_note_create_route") return "note_create";
  if (route.owner === "record_mark_reviewed_route") return "timeline_capture";
  if (route.owner === "record_supersede_route")
    return featureGroup.featureGroupKey === "decision.supersede"
      ? "decision_supersede"
      : "timeline_capture";
  return null;
}

function withFeatureGroups(
  config: InspectorConfig,
  featureGroups: readonly InspectorFeatureGroup[],
): InspectorConfig {
  return { ...config, featureGroups };
}

function replaceFeature(
  config: InspectorConfig,
  current: InspectorFeatureGroup,
  replacement: InspectorFeatureGroup,
): InspectorConfig {
  return withFeatureGroups(
    config,
    config.featureGroups.map((feature) =>
      feature === current ? replacement : feature,
    ),
  );
}
