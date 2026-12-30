import type { ViewFieldContract } from "@cartulary/view-contracts";
import { describe, expect, it } from "vitest";
import { resolveGenericMutationControl } from "./genericMutationControlModel";

const baseField: ViewFieldContract = {
  clearable: true,
  conflictResolutionClass: null,
  createWritable: true,
  patchWritable: true,
  defaultHidden: false,
  directReferenceContractId: null,
  directScalarContractId: null,
  entityBindingMode: null,
  enumValues: null,
  fieldKey: "test.value",
  filterOps: [],
  gridEditable: true,
  groupable: false,
  headerSortFieldKey: null,
  label: "Test value",
  readKind: "text",
  sortable: false,
  stringContractId: null,
  writeAction: null,
  writeKind: "direct_value",
};

describe("GenericMutationControl descriptor", () => {
  it("resolves every field-control variant in form and grid modes", () => {
    const cases = [
      {
        collectionItems: [{ displayText: "Alias A", itemRef: "alias-a" }],
        collectionMode: "remove" as const,
        field: {
          ...baseField,
          fieldKey: "host.aliases",
          readKind: "collection",
          writeKind: "action_payload" as const,
        },
        kind: "collection_removal",
      },
      {
        collectionMode: "add" as const,
        field: {
          ...baseField,
          fieldKey: "decision.support_refs",
          readKind: "collection",
          writeKind: "action_payload" as const,
        },
        kind: "multiline_text",
      },
      {
        collectionMode: "add" as const,
        field: {
          ...baseField,
          directReferenceContractId: "incident_member_user_ref_v1",
        },
        kind: "text",
      },
      {
        collectionMode: "add" as const,
        field: { ...baseField, enumValues: ["open", "closed"] },
        kind: "enumerated_value",
      },
      {
        collectionMode: "add" as const,
        field: { ...baseField, readKind: "boolean" },
        kind: "boolean",
      },
      {
        collectionMode: "add" as const,
        field: { ...baseField, readKind: "number" },
        kind: "number",
      },
      {
        collectionMode: "add" as const,
        field: { ...baseField, fieldKey: "assessment.rationale" },
        kind: "multiline_text",
      },
      {
        collectionMode: "add" as const,
        field: {
          ...baseField,
          directScalarContractId: "timestamp_instant_v1",
        },
        kind: "text",
      },
      {
        // Source-preserving text keeps its line breaks, which a single-line
        // input cannot hold.
        collectionMode: "add" as const,
        field: {
          ...baseField,
          fieldKey: "timeline.analyst_text",
          stringContractId: "timeline_visible_text_v1",
        },
        kind: "multiline_text",
      },
    ] as const;

    for (const testCase of cases) {
      for (const surface of ["form", "grid", "property"] as const) {
        expect(
          resolveGenericMutationControl({
            collectionItems:
              "collectionItems" in testCase ? testCase.collectionItems : [],
            collectionMode: testCase.collectionMode,
            field: testCase.field,
            surface,
          }).kind,
          `${testCase.kind} on ${surface}`,
        ).toBe(testCase.kind);
      }
    }
  });

  it("derives options, sizing, clear labels, rows, number types, and timestamp hints", () => {
    const collectionField = {
      ...baseField,
      fieldKey: "decision.support_refs",
      readKind: "collection",
      writeKind: "action_payload" as const,
    };
    expect(
      resolveGenericMutationControl({
        collectionItems: [],
        collectionMode: "add",
        field: collectionField,
        surface: "form",
      }),
    ).toMatchObject({
      kind: "multiline_text",
      rows: 3,
    });
    expect(
      resolveGenericMutationControl({
        collectionItems: [],
        collectionMode: "add",
        field: collectionField,
        surface: "grid",
      }),
    ).toMatchObject({ kind: "multiline_text", rows: 1 });
    expect(
      resolveGenericMutationControl({
        collectionItems: [],
        collectionMode: "add",
        field: {
          ...baseField,
          clearable: false,
          directReferenceContractId: "incident_member_user_ref_v1",
        },
        surface: "form",
      }),
    ).toMatchObject({ kind: "text" });
    expect(
      resolveGenericMutationControl({
        collectionItems: [],
        collectionMode: "add",
        field: { ...baseField, readKind: "number" },
        surface: "grid",
      }),
    ).toMatchObject({ inputType: "text", kind: "number" });
    expect(
      resolveGenericMutationControl({
        collectionItems: [],
        collectionMode: "add",
        field: { ...baseField, fieldKey: "assessment.rationale" },
        surface: "form",
      }),
    ).toMatchObject({ kind: "multiline_text", rows: 3 });
    expect(
      resolveGenericMutationControl({
        collectionItems: [],
        collectionMode: "add",
        field: {
          ...baseField,
          directScalarContractId: "timestamp_instant_v1",
        },
        surface: "form",
      }),
    ).toMatchObject({ kind: "text", placeholder: "Timestamp with time zone" });
    // An inspector property row holds the cell's one-line control.
    for (const [surface, rows, inputType] of [
      ["form", 3, "number"],
      ["grid", 1, "text"],
      ["property", 1, "text"],
    ] as const) {
      expect(
        resolveGenericMutationControl({
          collectionItems: [],
          collectionMode: "add",
          field: {
            ...baseField,
            stringContractId: "timeline_visible_text_v1",
          },
          surface,
        }),
        surface,
      ).toMatchObject({ kind: "multiline_text", rows });
      expect(
        resolveGenericMutationControl({
          collectionItems: [],
          collectionMode: "add",
          field: { ...baseField, readKind: "number" },
          surface,
        }),
        surface,
      ).toMatchObject({ kind: "number", inputType });
    }
  });
});
