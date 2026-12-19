import { describe, expect, expectTypeOf, it } from "vitest";

import {
  evidenceViewSchemaId,
  getViewContract,
  indicatorsViewSchemaId,
  listRecordContextEntries,
  listViewContracts,
  loadTextFold,
  requireViewContract,
  resolveHeaderSortFieldKey,
  timelineViewSchemaId,
} from "./index";
import { listProjectedViewContracts } from "./projection";

describe("view contracts", () => {
  it("initializes all generated view artifacts by stable identity", () => {
    expectTypeOf(
      timelineViewSchemaId,
    ).toEqualTypeOf<"cartulary.view.timeline.v2">();
    expectTypeOf(
      evidenceViewSchemaId,
    ).toEqualTypeOf<"cartulary.view.evidence.v1">();
    expect(listViewContracts()).toHaveLength(17);
    for (const contract of listViewContracts()) {
      expect(getViewContract(contract.viewSchemaId)).toBe(contract);
      expect(requireViewContract(contract.viewSchemaId)).toBe(contract);
      expect(contract.inspectorConfig.viewSchemaId).toBe(contract.viewSchemaId);
    }
    // Which surfaces offer each action is registry data, proven against the
    // registry and the Artifacts matrix at generation; these assertions hold
    // for whatever members the registry declares.
    const groups = listViewContracts().flatMap((contract) =>
      contract.inspectorConfig.featureGroups.map((feature) => ({
        source: contract.viewSchemaId,
        feature,
      })),
    );
    const noteActions = groups.filter(
      ({ feature }) =>
        feature.routeBinding.owner === "record_linked_note_create_route",
    );
    expect(noteActions.length).toBeGreaterThan(0);
    expect(
      new Set(noteActions.map(({ feature }) => feature.featureGroupKey)).size,
    ).toBe(1);
    for (const { feature } of noteActions) {
      expect(feature.routeBinding).toEqual({
        kind: "record_action",
        owner: "record_linked_note_create_route",
        actionKey: feature.featureGroupKey,
      });
      expect(feature.seedBindings).toEqual([]);
      expect(feature.disabledWhen).toEqual([
        "no_row_selected",
        "incident_closed",
        "authorization_lost",
        "row_version_changed",
        "record_deleted",
      ]);
    }
    const coordinationInput = "coordination.source_record_id";
    const declaresCoordinationInput = (viewSchemaId: string | undefined) =>
      getViewContract(viewSchemaId ?? "")?.createInputs.some(
        (input) => input.inputKey === coordinationInput,
      ) ?? false;
    const coordination = groups.filter(
      ({ feature }) =>
        feature.routeBinding.kind === "view_row_create" &&
        declaresCoordinationInput(feature.routeBinding.targetViewSchemaId),
    );
    expect(coordination.length).toBeGreaterThan(0);
    // Only a coordination target receives the source input.
    expect(
      groups.filter(({ feature }) =>
        feature.seedBindings.some(
          (seed) => seed.targetInputKey === coordinationInput,
        ),
      ),
    ).toEqual(coordination);
    for (const { source, feature } of coordination) {
      expect(feature.seedBindings).toEqual([
        {
          targetInputKey: coordinationInput,
          source: { kind: "selected_record_id" },
        },
      ]);
      const target = requireViewContract(
        feature.routeBinding.targetViewSchemaId ?? "",
      );
      expect(target.viewSchemaId).not.toBe(source);
      expect(target.fieldMap[coordinationInput]).toBeUndefined();
      expect(target.createInputs).toContainEqual({
        inputKey: coordinationInput,
        valueContractId: "same_incident_record_ref_v1",
        required: false,
        nullable: true,
      });
      expect(feature.disabledWhen).toContain("record_deleted");
      expect(feature.disabledWhen).toContain("row_version_changed");
    }
    expect(() => requireViewContract("cartulary.view.missing.v1")).toThrow(
      "Unknown view schema contract: cartulary.view.missing.v1",
    );
  });

  it("matches generated contract projections by shared identity", () => {
    expect(listViewContracts()).toBe(listProjectedViewContracts());
  });

  it("freezes contracts and Inspector metadata", () => {
    expect(Object.isFrozen(listViewContracts())).toBe(true);
    // Object.isFrozen(undefined or null) is true, so require each member first.
    for (const contract of listViewContracts()) {
      for (const member of [contract.fieldMap, contract.inspectorConfig]) {
        expect(typeof member === "object" && member !== null).toBe(true);
        expect(Object.isFrozen(member)).toBe(true);
      }
    }
  });

  it("derives the four exact Indicator feature signatures from the owner registry", () => {
    const specialized = [
      requireViewContract(timelineViewSchemaId),
      requireViewContract(indicatorsViewSchemaId),
    ]
      .flatMap((contract) => contract.inspectorConfig.featureGroups)
      .filter((group) => group.featureGroupKey.startsWith("indicator."));
    expect(
      specialized.map((group) => [
        group.featureGroupKey,
        group.panelId,
        group.routeBinding.kind,
        group.routeBinding.owner,
        group.routeBinding.actionKey,
      ]),
    ).toEqual([
      [
        "indicator.observations.manage",
        "relationships",
        "indicator_observations",
        "indicator_observations_route",
        "indicator.observations.manage",
      ],
      [
        "indicator.observations.pivot",
        "relationships",
        "indicator_observations",
        "indicator_observations_route",
        "indicator.observations.pivot",
      ],
      [
        "indicator.lifecycle.read",
        "history",
        "indicator_lifecycle",
        "indicator_lifecycle_route",
        "indicator.lifecycle.read",
      ],
      [
        "indicator.lifecycle.manage",
        "history",
        "indicator_lifecycle",
        "indicator_lifecycle_route",
        "indicator.lifecycle.manage",
      ],
    ]);
  });

  it("requires explicit boolean grid_editable inputs", () => {
    for (const contract of listViewContracts()) {
      expect(typeof contract.createCapable).toBe("boolean");
      expect(Array.isArray(contract.createInputs)).toBe(true);
      for (const input of contract.createInputs) {
        expect(input.inputKey).not.toBe("");
        expect(input.valueContractId).not.toBe("");
        expect(typeof input.required).toBe("boolean");
        expect(typeof input.nullable).toBe("boolean");
      }
      for (const field of contract.fields) {
        expect(typeof field.gridEditable).toBe("boolean");
        expect(typeof field.createWritable).toBe("boolean");
        if (field.gridEditable) {
          expect(field.createWritable).toBe(true);
        }
      }
    }
  });

  it("requires an exact inline_create policy", () => {
    const semanticCreateExceptions = new Set<string>([
      evidenceViewSchemaId,
      indicatorsViewSchemaId,
      timelineViewSchemaId,
    ]);
    for (const contract of listViewContracts()) {
      expect(typeof contract.permitsZeroFieldCreate).toBe("boolean");
      expect(Array.isArray(contract.minimumCreateFieldSets)).toBe(true);
      if (!semanticCreateExceptions.has(contract.viewSchemaId)) {
        expect(contract.minimumCreateFieldSets.length).toBeGreaterThan(0);
      }
      for (const fieldSet of contract.minimumCreateFieldSets) {
        expect(fieldSet.length).toBeGreaterThan(0);
        for (const fieldKey of fieldSet) {
          expect(contract.fieldMap[fieldKey]?.createWritable).toBe(true);
        }
      }
    }
  });

  it("exposes sortable, filterable, groupable, and inline-create metadata", () => {
    expect(
      listViewContracts().some((contract) =>
        Object.values(contract.sortableFieldMap).includes(true),
      ),
    ).toBe(true);
    expect(
      listViewContracts().some((contract) =>
        Object.values(contract.filterableFieldMap).includes(true),
      ),
    ).toBe(true);
    expect(
      listViewContracts().some((contract) =>
        Object.values(contract.groupableFieldMap).includes(true),
      ),
    ).toBe(true);
  });

  it("exposes synthetic filter predicates as filter-only fields", () => {
    const contract = listViewContracts().find((candidate) =>
      candidate.filterFields.some(
        (fieldKey) =>
          !candidate.fields.some((field) => field.fieldKey === fieldKey),
      ),
    );
    expect(contract).toBeDefined();
    const syntheticKey = contract?.filterFields.find(
      (fieldKey) =>
        !contract.fields.some((field) => field.fieldKey === fieldKey),
    );
    expect(syntheticKey).toBeDefined();
    expect(contract?.fieldMap[syntheticKey ?? ""]?.readKind).toBe(
      "synthetic_filter",
    );
  });

  it("resolves header sort keys from contract metadata", () => {
    const candidate = listViewContracts()
      .flatMap((contract) =>
        contract.fields.map((field) => ({ contract, field })),
      )
      .find(({ field }) => field.headerSortFieldKey !== null);
    expect(candidate).toBeDefined();
    if (candidate) {
      expect(
        resolveHeaderSortFieldKey(candidate.contract, candidate.field.fieldKey),
      ).toBe(candidate.field.headerSortFieldKey);
    }
  });

  it("exposes mutation metadata needed by workbook controls", () => {
    const timeline = requireViewContract(timelineViewSchemaId);
    expect(
      timeline.inspectorConfig.featureGroups.some((group) => group.mutates),
    ).toBe(true);
  });

  it("exposes inspector config by stable view_schema_id and semantic keys", () => {
    for (const contract of listViewContracts()) {
      expect(contract.inspectorConfig.viewSchemaId).toBe(contract.viewSchemaId);
      expect(contract.inspectorConfig.defaultOpen).toBe(false);
      expect(contract.inspectorConfig.unsupportedFeatureBehavior).toBe(
        "omit_feature",
      );
    }
  });

  it("exposes record-context entries outside every inspector config", () => {
    const entries = listRecordContextEntries();
    const identities = entries.map((entry) =>
      JSON.stringify([entry.profileId, entry.entryKey]),
    );
    expect(new Set(identities).size).toBe(identities.length);
    for (const entry of entries) {
      expect(Object.isFrozen(entry)).toBe(true);
      // REQ-01-711: an incident control receives the record identifier; an
      // extension workspace receives one field value.
      expect(entry.seed.kind).toBe(
        entry.destination.kind === "incident_control"
          ? "selected_record_id"
          : "selected_field_value",
      );
      if (entry.eligibility.kind === "field_in") {
        expect(entry.eligibility.values.length).toBeGreaterThan(0);
        expect(entry.eligibility.values.length).toBeLessThanOrEqual(16);
      }
      expect(entry.sourceViewSchemaIds.length).toBeGreaterThan(0);
      for (const viewSchemaId of entry.sourceViewSchemaIds)
        expect(getViewContract(viewSchemaId)).toBeDefined();
    }
    // A hand-off is never a feature group: no configuration names an entry.
    for (const contract of listViewContracts())
      expect(JSON.stringify(contract.inspectorConfig)).not.toMatch(
        /recordContext|record_context/u,
      );
  });

  it("uses generated Inspector panels and feature groups validated before browser initialization", () => {
    for (const contract of listViewContracts()) {
      const panelIds = contract.inspectorConfig.panels.map(
        (panel) => panel.panelId,
      );
      const featureKeys = contract.inspectorConfig.featureGroups.map(
        (group) => group.featureGroupKey,
      );
      expect(new Set(panelIds).size).toBe(panelIds.length);
      expect(new Set(featureKeys).size).toBe(featureKeys.length);
      for (const group of contract.inspectorConfig.featureGroups) {
        expect(panelIds).toContain(group.panelId);
      }
    }
  });
});

it("matches the Go fold over every Unicode scalar", async () => {
  const fold = await loadTextFold();
  const { scalarFold } = await import("./generated/text-fold-fixture.js");
  for (let cp = 0; cp <= 0x10ffff; cp++) {
    if (cp >= 0xd800 && cp <= 0xdfff) continue;
    const scalar = String.fromCodePoint(cp);
    const expected = scalarFold[scalar] ?? scalar;
    if (fold(scalar) !== expected)
      throw new Error("Unicode fold mismatch at U+" + cp.toString(16));
  }
});
