import {
  requireViewContract,
  type ViewContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import { describe, expect, it } from "vitest";
import { buildGenericCreateRequest } from "../features/generic/genericCreateRequestBuilder";
import { supportedPartyPairs } from "../features/parties/partyLinkModel";
import { prepareWorkbookInspectorChange } from "../inspector/prepareWorkbookInspectorChange";
import {
  buildGenericPatchChange,
  extractEmailFromPartyText,
  genericCellLabel,
  genericCellLabelForCell,
  genericCellLabelForField,
  genericCollectionItems,
  genericContractColumnWidth,
  genericCreateMinimumMessage,
  genericInspectorRowLabel,
  genericReferenceOptionsFromRows,
  genericRowLabel,
  initialGenericCreateDraft,
  isMultilineGenericField,
  normalizeGenericTextValue,
  savedCellReference,
  workbookCreateMinimumSatisfied,
  workbookCreationAvailable,
} from "./genericWorkbookModel";
import { workbookGridRows } from "./workbookContractRows";
import {
  commLogViewSchemaId,
  decisionsViewSchemaId,
  evidenceViewSchemaId,
  findingsViewSchemaId,
  forensicKeywordsViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  indicatorsViewSchemaId,
  notesViewSchemaId,
  partiesViewSchemaId,
} from "./workbookSurfaceRegistry";

function requireField(
  contract: ViewContract,
  fieldKey: string,
): ViewFieldContract {
  const field = contract.fieldMap[fieldKey];
  if (!field) {
    throw new Error(`Missing field ${fieldKey} on ${contract.viewSchemaId}`);
  }
  return field;
}

describe("genericWorkbookModel", () => {
  it("keeps untouched ordinary Evidence timestamps omitted", () => {
    const request = buildGenericCreateRequest(
      requireViewContract(evidenceViewSchemaId),
      {
        "evidence.title": "Capture request",
      },
      "ordinary-omission",
    );
    expect(request).not.toHaveProperty("evidence.requested_at");
    expect(request).not.toHaveProperty("evidence.received_at");
  });

  it("builds generic creates with omitted fields, trims, explicit clears, and minimum checks", () => {
    const evidence = requireViewContract(evidenceViewSchemaId);
    const rows = [
      { record_id: "party-1", row_version: 1, cells: {} },
      { record_id: "party-2", row_version: 2, cells: {} },
    ];

    expect(
      workbookGridRows({
        getRecordId: (row) => row.record_id,
        getRowVersion: (row) => row.row_version,
        rows,
        surface: partiesViewSchemaId,
      }),
    ).toEqual([
      {
        kind: "data",
        mutationIdentity: {
          kind: "core_row_version",
          baseRowVersion: 1,
        },
        rowIdentity: { kind: "core_record", recordId: "party-1" },
        data: rows[0],
        testId: "grid-row-cartulary.view.parties.v1-party-1",
      },
      {
        kind: "data",
        mutationIdentity: {
          kind: "core_row_version",
          baseRowVersion: 2,
        },
        rowIdentity: { kind: "core_record", recordId: "party-2" },
        data: rows[1],
        testId: "grid-row-cartulary.view.parties.v1-party-2",
      },
    ]);

    expect(
      buildGenericCreateRequest(evidence, {}, "txn-evidence-missing"),
    ).toBeNull();
    expect(
      buildGenericCreateRequest(
        evidence,
        { "evidence.collector_party_id": "party-1" },
        "txn-evidence-reference-only",
      ),
    ).toBeNull();
    expect(normalizeGenericTextValue(" Endpoint package ")).toBe(
      "Endpoint package",
    );
    expect(
      buildGenericCreateRequest(
        evidence,
        {
          "evidence.title": " Endpoint package ",
          "evidence.requested_at": "2026-04-24T12:00:00Z",
          "evidence.collector_party_id": "",
        },
        "txn-evidence-create",
      ),
    ).toMatchObject({
      client_txn_id: "txn-evidence-create",
      "evidence.title": "Endpoint package",
      "evidence.requested_at": "2026-04-24T12:00:00Z",
      "evidence.collector_party_id": null,
    });
    expect(
      buildGenericCreateRequest(
        evidence,
        {
          "evidence.title": "Endpoint package",
          "evidence.initial_object_blob_id":
            "00000000-0000-4000-8000-000000003001",
        },
        "txn-evidence-finalized-blob",
      ),
    ).toMatchObject({
      client_txn_id: "txn-evidence-finalized-blob",
      "evidence.title": "Endpoint package",
      "evidence.initial_object_blob_id": "00000000-0000-4000-8000-000000003001",
    });
  });

  it("keeps indicator identity readiness in the owner-specific validator", () => {
    const indicators = requireViewContract(indicatorsViewSchemaId);

    expect(
      buildGenericCreateRequest(
        indicators,
        {
          "indicator.indicator_type": "ipv4_addr",
          "indicator.value_kind": "atomic",
          "indicator.display_value": "203.0.113.7",
        },
        "txn-indicator-create",
      ),
    ).toEqual({
      client_txn_id: "txn-indicator-create",
      "indicator.indicator_type": "ipv4_addr",
      "indicator.value_kind": "atomic",
      "indicator.display_value": "203.0.113.7",
    });
    expect(
      buildGenericCreateRequest(
        indicators,
        {
          "indicator.indicator_type": "file_hash",
          "indicator.value_kind": "hash",
          "indicator.display_value": "digest",
          "indicator.hash_algorithm": "sha256",
        },
        "txn-indicator-incomplete-hash",
      ),
    ).toBeNull();
  });

  it("builds typed direct and collection patch changes", () => {
    const evidence = requireViewContract(evidenceViewSchemaId);
    const notes = requireViewContract(notesViewSchemaId);
    const decisions = requireViewContract(decisionsViewSchemaId);

    expect(
      buildGenericPatchChange(
        requireField(evidence, "evidence.source_party_id"),
        "",
      ),
    ).toEqual({ field_key: "evidence.source_party_id", value: null });
    const tags = (raw: string) =>
      prepareWorkbookInspectorChange(
        requireField(notes, "note.tags"),
        raw,
        "add",
        notesViewSchemaId,
      );
    for (const raw of [
      "\tpriority",
      "ok\ninvalid\u0085",
      "\u0000",
      "a".repeat(65),
    ])
      expect(tags(raw)).toHaveProperty("error");
    expect(tags("  \uFEFFe\u0301 \n\uFEFF")).toMatchObject({
      change: {
        action_payload: {
          actions: [
            { op: "add_tag", tag_name: "\uFEFFé" },
            { op: "add_tag", tag_name: "\uFEFF" },
          ],
        },
      },
    });
    expect(
      buildGenericPatchChange(requireField(notes, "note.tags"), " urgent "),
    ).toEqual({
      field_key: "note.tags",
      action_payload: {
        kind: "collection_actions_v1",
        actions: [{ op: "add_tag", tag_name: "urgent" }],
      },
    });
    expect(
      buildGenericPatchChange(
        requireField(decisions, "decision.support_refs"),
        "record-1",
      ),
    ).toEqual({
      field_key: "decision.support_refs",
      action_payload: {
        kind: "collection_actions_v1",
        actions: [{ op: "add_record_ref", linked_record_id: "record-1" }],
      },
    });
  });

  it("uses contract create minima and canonical alias actions for entity sheets", () => {
    const hosts = requireViewContract(hostsViewSchemaId);
    const identities = requireViewContract(identitiesViewSchemaId);

    expect(
      workbookCreateMinimumSatisfied(hosts, {
        "host.aliases": "VPN Gateway",
      }),
    ).toBe(false);
    expect(
      buildGenericCreateRequest(
        hosts,
        {
          "host.aliases": "VPN Gateway",
        },
        "txn-host-alias-only",
      ),
    ).toBeNull();
    expect(
      buildGenericCreateRequest(
        hosts,
        {
          "host.location": "Datacenter A",
        },
        "txn-host-operational-only",
      ),
    ).toBeNull();
    expect(
      buildGenericCreateRequest(
        hosts,
        {
          "host.hostname": " GATEWAY-01 ",
          "host.aliases": " VPN Gateway ",
        },
        "txn-host-create",
      ),
    ).toMatchObject({
      client_txn_id: "txn-host-create",
      "host.hostname": "GATEWAY-01",
      "host.aliases": {
        kind: "collection_actions_v1",
        actions: [{ op: "add_alias", alias_text: "VPN Gateway" }],
      },
    });
    expect(
      buildGenericPatchChange(
        requireField(hosts, "host.aliases"),
        "entity_alias:host-1",
        "remove",
      ),
    ).toEqual({
      field_key: "host.aliases",
      action_payload: {
        kind: "collection_actions_v1",
        actions: [{ op: "remove_alias", item_ref: "entity_alias:host-1" }],
      },
    });

    expect(
      buildGenericCreateRequest(
        identities,
        {
          "identity.mfa_state": "enabled",
        },
        "txn-identity-operational-only",
      ),
    ).toBeNull();
    expect(
      buildGenericCreateRequest(
        identities,
        {
          "identity.email": " alex.analyst@example.test ",
          "identity.aliases": " Analyst Alex ",
        },
        "txn-identity-create",
      ),
    ).toMatchObject({
      client_txn_id: "txn-identity-create",
      "identity.email": "alex.analyst@example.test",
      "identity.aliases": {
        kind: "collection_actions_v1",
        actions: [{ op: "add_alias", alias_text: "Analyst Alex" }],
      },
    });
  });

  it("rejects invalid number and boolean direct payload values", () => {
    const evidence = requireViewContract(evidenceViewSchemaId);
    const forensicKeywords = requireViewContract(forensicKeywordsViewSchemaId);
    const findings = requireViewContract(findingsViewSchemaId);
    const booleanField = requireField(
      forensicKeywords,
      "forensic_keyword.case_sensitive",
    );
    const confidenceScoreField = requireField(
      findings,
      "finding.confidence_score",
    );
    const timestampField = requireField(evidence, "evidence.requested_at");

    expect(buildGenericPatchChange(booleanField, "false")).toEqual({
      field_key: "forensic_keyword.case_sensitive",
      value: false,
    });
    expect(buildGenericPatchChange(booleanField, "yes")).toBeNull();
    expect(buildGenericPatchChange(confidenceScoreField, "10")).toEqual({
      field_key: "finding.confidence_score",
      value: 10,
    });
    expect(buildGenericPatchChange(confidenceScoreField, "10.5")).toBeNull();
    expect(
      buildGenericPatchChange(
        confidenceScoreField,
        String(Number.MAX_SAFE_INTEGER + 1),
      ),
    ).toBeNull();
    expect(
      buildGenericPatchChange(timestampField, "2026-07-15T16:20:00Z"),
    ).toEqual({
      field_key: "evidence.requested_at",
      value: "2026-07-15T16:20:00Z",
    });
    expect(
      buildGenericPatchChange(timestampField, "tomorrow at noon"),
    ).toBeNull();
  });

  it("seeds owner defaults and known generic create minimums", () => {
    const findings = requireViewContract(findingsViewSchemaId);
    const forensicKeywords = requireViewContract(forensicKeywordsViewSchemaId);

    expect(initialGenericCreateDraft(findings, "user-1")).toMatchObject({
      "finding.kind": "finding",
      "finding.owner_user_id": "user-1",
      "finding.state": "open",
    });
    expect(initialGenericCreateDraft(forensicKeywords, null)).toMatchObject({
      "forensic_keyword.case_sensitive": "false",
      "forensic_keyword.match_mode": "literal",
    });
    expect(
      workbookCreateMinimumSatisfied(requireViewContract(notesViewSchemaId), {
        "note.body": "body",
      }),
    ).toBe(true);
    expect(
      workbookCreateMinimumSatisfied(requireViewContract(notesViewSchemaId), {
        "note.body": "",
      }),
    ).toBe(false);
    expect(
      workbookCreationAvailable({
        ...requireViewContract(notesViewSchemaId),
        createCapable: false,
      }),
    ).toBe(false);
  });

  it("keeps display labels, widths, and minimum messages contract-driven", () => {
    const evidence = requireViewContract(evidenceViewSchemaId);
    const notes = requireViewContract(notesViewSchemaId);

    expect(genericCellLabel(null)).toBe("None");
    expect(genericCellLabel(true)).toBe("Yes");
    expect(
      genericCellLabel({
        items: [
          { display_text: "Display" },
          { alias_text: "Alias" },
          { tag_name: "Tag" },
        ],
      }),
    ).toBe("Display, Alias, Tag");
    expect(
      genericCellLabelForField(
        evidenceViewSchemaId,
        "evidence.storage_ref",
        "object://12345678-1234-4234-8234-123456789abc",
      ),
    ).toBe("Managed object");
    expect(
      genericCellLabel({
        items: [
          { raw_text: "raw" },
          { linked_record_id: "record-1" },
          { item_ref: "item-1" },
        ],
      }),
    ).toBe("raw, record-1, item-1");
    expect(genericCreateMinimumMessage(evidence)).toBe(
      "Evidence needs at least one user-entered evidence value or a finalized attachment.",
    );
    expect(genericCreateMinimumMessage(notes)).toBe(
      "One of Title or Body is required.",
    );
    expect(genericContractColumnWidth(requireField(notes, "note.body"))).toBe(
      320,
    );
    expect(
      genericContractColumnWidth(requireField(evidence, "evidence.edited_at")),
    ).toBe(180);
  });

  it("builds reference labels, party-link pairs, and collection item view models", () => {
    const evidence = requireViewContract(evidenceViewSchemaId);
    const commLog = requireViewContract(commLogViewSchemaId);
    const row = {
      record_id: "evidence-1",
      row_version: 2,
      cells: {
        "evidence.title": { value: "Endpoint package" },
        "evidence.related_records": {
          value: {
            items: [
              { item_ref: "record-ref-1", display_text: "Record one" },
              { item_ref: "record-ref-2", display_text: "" },
              { display_text: "missing ref" },
            ],
          },
        },
      },
    };

    // A user reads as the name the server sends, and never as "unavailable":
    // the server sends one with every user (Core 01 REQ-01-725).
    const owner = { value: "user-1", display_text: "Ada Example" };
    expect(
      genericCellLabelForCell(
        evidenceViewSchemaId,
        "evidence.owner_user_id",
        owner,
      ),
    ).toBe("Ada Example");
    expect(
      genericCellLabelForCell(evidenceViewSchemaId, "evidence.owner_user_id", {
        value: null,
      }),
    ).toBe("None");
    expect(savedCellReference(owner)).toEqual([
      { recordId: "user-1", displayText: "Ada Example", viewSchemaId: null },
    ]);
    expect(savedCellReference({ value: null })).toEqual([]);
    expect(genericRowLabel(evidence, row)).toBe(
      "Endpoint package (evidence-1)",
    );
    expect(genericInspectorRowLabel(evidence, row)).toBe("Endpoint package");
    expect(
      genericReferenceOptionsFromRows(evidenceViewSchemaId, [row]),
    ).toEqual([
      {
        recordId: "evidence-1",
        label: "Endpoint package (evidence-1)",
        viewSchemaId: evidenceViewSchemaId,
      },
    ]);
    expect(supportedPartyPairs(evidence).map((pair) => pair.label)).toEqual([
      "Collector",
      "Source",
    ]);
    expect(
      supportedPartyPairs(commLog).some((pair) => pair.label === "Requester"),
    ).toBe(false);
    expect(genericCollectionItems(row, "evidence.related_records")).toEqual([
      { itemRef: "record-ref-1", displayText: "Record one" },
      { itemRef: "record-ref-2", displayText: "record-ref-2" },
    ]);
  });

  it("keeps multiline detection and party email extraction stable", () => {
    const notes = requireViewContract(notesViewSchemaId);
    expect(isMultilineGenericField(requireField(notes, "note.body"))).toBe(
      true,
    );
    expect(extractEmailFromPartyText("Alice <alice@example.test>")).toBe(
      "alice@example.test",
    );
    expect(extractEmailFromPartyText("No address")).toBeNull();
  });
});
