import {
  evidenceViewSchemaId,
  getReferenceFieldContract,
  getViewContract,
  listViewContracts,
  partiesViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { useSyncExternalStore } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import { isAnchoredEvidenceCreateFeature } from "../../inspector/inspectorCapabilityResolver";
import type { WorkbookMutationAuthority } from "../../mutations/workbookMutationAuthority";
import type { WorkbookAuthoringReadPort } from "../../ports/WorkbookAuthoringReadPort";
import { AnchoredEvidenceForm } from "./AnchoredEvidenceForm";
import {
  anchoredEvidenceFeature,
  anchoredEvidenceReceiptMatches,
  anchoredEvidenceRequest,
  evidenceAnchorInput,
  prepareAnchoredEvidence,
} from "./anchoredEvidenceModel";
import { WorkbookAnchoredEvidenceOwner } from "./WorkbookAnchoredEvidenceOwner";

afterEach(cleanup);
const authority: WorkbookMutationAuthority = {
  actorId: "10000000-0000-4000-8000-000000000001",
  incidentId: "incident",
  sessionIdentity: "session",
  role: "editor",
  closed: false,
};
const sourceId = "20000000-0000-4000-8000-000000000002",
  partyId = "30000000-0000-4000-8000-000000000003",
  token = Symbol("inspector");
function fixture(viewSchemaId: string = timelineViewSchemaId) {
  const owner = new WorkbookAnchoredEvidenceOwner(
    authority.incidentId,
    { create: () => "txn" },
    ownerAuthorityPortFake({ read: async () => authority }),
  );
  owner.setAuthority(authority);
  const feature = anchoredEvidenceFeature(viewSchemaId);
  if (!feature) throw new Error("Missing feature");
  const subject = {
    subject: {
      kind: "live" as const,
      recordId: sourceId,
      rowVersion: 1,
      viewSchemaId,
      label: "Raw original text",
      surfaceLabel: requireViewContract(viewSchemaId).title,
    },
    cells: {},
  };
  const reader: WorkbookAuthoringReadPort = {
    verify: vi.fn(async () => {}),
    availableViews: async () => ({
      kind: "accepted" as const,
      value: [evidenceViewSchemaId, timelineViewSchemaId, partiesViewSchemaId],
    }),
    page: vi.fn(async ({ source: { viewSchemaId = null } }) => ({
      kind: "accepted" as const,
      value: {
        candidates: [
          {
            recordId: sourceId,
            displayText: "Source",
            viewSchemaId,
            row: { record_id: sourceId, row_version: 1, cells: {} },
          },
        ],
        hasMore: false,
        nextCursor: null,
      },
    })),
  };
  owner.configure(reader);
  owner.begin(
    subject,
    feature,
    { kind: "view_schema", id: viewSchemaId },
    token,
  );
  const draft = () => {
    const value = owner.getSnapshot().draft;
    if (!value) throw new Error("Missing draft");
    return value;
  };
  return { owner, feature, subject, reader, draft };
}
const anchor = { [evidenceAnchorInput]: sourceId };
describe("Anchored Evidence authoring", () => {
  it("offers one anchored command on exactly the anchor surfaces the registry binds", () => {
    const anchoring = listViewContracts()
      .filter((contract) =>
        contract.inspectorConfig.featureGroups.some((feature) =>
          isAnchoredEvidenceCreateFeature(feature),
        ),
      )
      .map((contract) => contract.viewSchemaId)
      .sort();
    expect(anchoring.length).toBeGreaterThan(0);
    for (const viewSchemaId of anchoring) {
      const { owner, draft } = fixture(viewSchemaId);
      expect(draft().anchor).toEqual({
        recordId: sourceId,
        viewSchemaId,
        rowVersion: 1,
        label: "Raw original text",
        surfaceLabel: requireViewContract(viewSchemaId).title,
      });
      expect(draft().origin.feature.label).toBe("New evidence");
      owner.discard();
    }
    const evidence = getViewContract(evidenceViewSchemaId);
    expect(evidence?.createInputs).toContainEqual(
      expect.objectContaining({
        inputKey: evidenceAnchorInput,
        nullable: true,
      }),
    );
  });
  it("offers each registered Evidence field its registry picker, the Owner from incident members", async () => {
    const { owner, reader } = fixture();
    render(
      <AnchoredEvidenceForm
        owner={owner}
        attachment={token}
        onSubmit={() => {}}
        onReview={() => {}}
      />,
    );
    const registered = requireViewContract(evidenceViewSchemaId).fields.filter(
      (field) =>
        field.createWritable &&
        getReferenceFieldContract(evidenceViewSchemaId, field.fieldKey),
    );
    expect(registered.map((field) => field.fieldKey)).toContain(
      "evidence.owner_user_id",
    );
    for (const field of registered)
      expect(
        screen.getByRole("button", { name: `Choose ${field.label}` }),
      ).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Choose Owner" }));
    await waitFor(() =>
      expect(reader.page).toHaveBeenCalledWith(
        expect.objectContaining({
          source: { identityKind: "incident_member" },
        }),
      ),
    );
    expect(screen.getByRole("button", { name: "Apply member" })).not.toBeNull();
    expect(
      screen.queryByRole("combobox", { name: "Reference surface" }),
    ).toBeNull();
  });
  it("shows the anchor by label and surface, clears it on request and labels the commit by its presence", () => {
    const { owner, draft } = fixture();
    owner.update("evidence.title", "Disk image");
    render(
      <AnchoredEvidenceForm
        owner={owner}
        attachment={token}
        onSubmit={() => {}}
        onReview={() => {}}
      />,
    );
    const row = screen.getByRole("group", { name: "Anchor" });
    // The sections of the form are headed, not captioned: a legend takes
    // the label's type, and these two title a section of the inspector.
    for (const name of ["Anchor", "Evidence metadata"])
      expect(
        screen.getByRole("heading", { level: 4, name }).tagName,
        name,
      ).toBe("H4");
    expect(row.textContent).toContain("Raw original text");
    expect(row.textContent).toContain("Timeline");
    expect(
      screen.getByRole("button", { name: "Create evidence and link" }),
    ).not.toBeNull();
    expect(anchoredEvidenceRequest(draft(), "txn")).toEqual({
      client_txn_id: "txn",
      "evidence.title": "Disk image",
      ...anchor,
    });
    fireEvent.click(screen.getByRole("button", { name: "Clear" }));
    expect(screen.queryByRole("group", { name: "Anchor" })).toBeNull();
    expect(
      screen.getByRole("button", { name: "Create evidence" }),
    ).not.toBeNull();
    expect(draft().anchor).toBeNull();
    expect(draft().values["evidence.title"]).toBe("Disk image");
    expect(owner.getSnapshot().needsReview).toBe(false);
    expect(anchoredEvidenceRequest(draft(), "txn")).toEqual({
      client_txn_id: "txn",
      "evidence.title": "Disk image",
      [evidenceAnchorInput]: null,
    });
  });
  it("accepts only receipts whose anchor members match the request", () => {
    const { draft } = fixture();
    const anchored = draft().anchor;
    const linked = {
      anchor_record_id: sourceId,
      link_type: "attached_evidence",
      field_key: "timeline.attached_evidence_ids",
    };
    expect(anchoredEvidenceReceiptMatches(anchored, linked)).toBe(true);
    expect(
      anchoredEvidenceReceiptMatches(anchored, { ...linked, field_key: null }),
    ).toBe(true);
    for (const wrong of [
      {},
      { ...linked, anchor_record_id: partyId },
      { ...linked, link_type: "references_artifact" },
      { ...linked, field_key: "evidence.title" },
      { anchor_record_id: sourceId, link_type: "attached_evidence" },
    ])
      expect(anchoredEvidenceReceiptMatches(anchored, wrong)).toBe(false);
    expect(anchoredEvidenceReceiptMatches(null, {})).toBe(true);
    expect(anchoredEvidenceReceiptMatches(null, linked)).toBe(false);
  });
  it("retains original identity and exact input until explicit discard across presentation and authority changes", () => {
    const { owner, subject, feature, draft } = fixture();
    owner.update("evidence.title", "  retained title  ");
    owner.update("evidence.requested_at", "invalid timestamp");
    const original = draft();
    owner.detach(token);
    owner.observe(sourceId, 9);
    expect(
      owner.begin(
        { ...subject, subject: { ...subject.subject, recordId: partyId } },
        feature,
        { kind: "view_schema", id: evidenceViewSchemaId },
        Symbol(),
      ),
    ).toBe(false);
    owner.resume(token);
    expect(draft().values).toEqual(original.values);
    expect(draft().anchor).toEqual(original.anchor);
    expect(owner.getSnapshot().needsReview).toBe(true);
    owner.setAuthority({ ...authority, role: "viewer" });
    expect(owner.canSubmit()).toBe(false);
    expect(draft().values).toEqual(original.values);
    owner.suspend();
    expect(owner.getSnapshot().draft).toBeNull();
    owner.setAuthority(authority);
    expect(draft().values).toEqual(original.values);
    owner.discard();
    expect(owner.getSnapshot().draft).toBeNull();
    expect(
      owner.begin(
        subject,
        feature,
        { kind: "view_schema", id: timelineViewSchemaId },
        token,
      ),
    ).toBe(true);
    owner.setAuthority({ ...authority, actorId: partyId });
    expect(owner.getSnapshot().draft).toBeNull();
  });
  it("restores a suspended form in place without moving focus and focuses only an explicit open", () => {
    const { owner } = fixture();
    owner.update("evidence.title", "Retained");
    function Host() {
      const state = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
      return (
        <>
          <button type="button">Elsewhere</button>
          {state.draft && state.attachment === token ? (
            <AnchoredEvidenceForm
              owner={owner}
              attachment={token}
              onSubmit={() => {}}
              onReview={() => {}}
            />
          ) : null}
        </>
      );
    }
    render(<Host />);
    const form = () => {
      const section = screen
        .getByDisplayValue("Retained")
        .closest("section[aria-label]");
      if (!section) throw new Error("Missing form");
      return section;
    };
    const metadata = () =>
      screen.getByRole("group", {
        name: "Evidence metadata",
      }) as HTMLFieldSetElement;
    expect(form().contains(document.activeElement)).toBe(true);
    const elsewhere = screen.getByRole("button", { name: "Elsewhere" });
    elsewhere.focus();
    act(() => owner.suspend());
    expect(screen.queryByDisplayValue("Retained")).toBeNull();
    act(() => owner.setAuthority(authority));
    expect(owner.getSnapshot().attachment).toBe(token);
    expect(metadata().getAttribute("aria-disabled")).toBeNull();
    expect(document.activeElement).toBe(elsewhere);
    act(() => owner.suspend());
    act(() => owner.setAuthority({ ...authority, role: "viewer" }));
    expect(metadata().getAttribute("aria-disabled")).toBe("true");
    expect(document.activeElement).toBe(elsewhere);
    // Resuming a detached draft is an explicit open, so focus follows it.
    act(() => owner.setAuthority(authority));
    act(() => owner.detach(token));
    expect(screen.queryByDisplayValue("Retained")).toBeNull();
    act(() => owner.resume(token));
    expect(form().contains(document.activeElement)).toBe(true);
  });
  it("rejects blank default-only and Party-only input while accepting every non-title minimum with exact omission", () => {
    const { owner, draft } = fixture();
    expect(anchoredEvidenceRequest(draft(), "txn")).toBeNull();
    owner.update("evidence.collector_party_id", partyId);
    expect(anchoredEvidenceRequest(draft(), "txn")).toBeNull();
    const signals = {
      "evidence.storage_ref": "external://case/file",
      "evidence.collector_party_text": "Analyst",
      "evidence.source_party_text": "Source witness",
      "evidence.requested_at": "2026-09-12T14:30:00Z",
      "evidence.received_at": "2026-09-12T14:30:00Z",
      "evidence.lifecycle_state": "requested",
    };
    for (const [key, value] of Object.entries(signals)) {
      owner.update(key, value);
      expect(anchoredEvidenceRequest(draft(), "txn")).toEqual({
        client_txn_id: "txn",
        ...anchor,
        "evidence.collector_party_id": partyId,
        [key]: value,
      });
      owner.update(key, "");
    }
    owner.update("evidence.title", " \u0085 ");
    expect(anchoredEvidenceRequest(draft(), "txn")).toBeNull();
    owner.update("evidence.title", " Cafe\u0301  title ");
    expect(anchoredEvidenceRequest(draft(), "txn")).toEqual({
      client_txn_id: "txn",
      ...anchor,
      "evidence.collector_party_id": partyId,
      "evidence.title": "Café  title",
    });
    owner.update("initial_object_blob_id", partyId);
    owner.update("evidence.blob_hash", "derived");
    expect(draft().values).not.toHaveProperty("initial_object_blob_id");
    expect(draft().values).not.toHaveProperty("evidence.blob_hash");
  });
  it("validates initial lifecycle timestamps strings and exact Party IDs without erasing invalid input", () => {
    const { owner, draft } = fixture();
    for (const state of [
      "requested",
      "pending_receipt",
      "received",
      "quarantined",
    ]) {
      owner.update("evidence.lifecycle_state", state);
      expect(anchoredEvidenceRequest(draft(), "txn")).not.toBeNull();
    }
    for (const state of ["available", "released", "unknown"]) {
      owner.update("evidence.lifecycle_state", state);
      expect(prepareAnchoredEvidence(draft()).errors).toHaveProperty(
        "evidence.lifecycle_state",
      );
      expect(draft().values["evidence.lifecycle_state"]).toBe(state);
    }
    owner.update("evidence.lifecycle_state", "");
    for (const stamp of [
      "2026-02-30T12:00:00Z",
      "2026-09-12",
      "2026-09-12T12:00:00",
      "2026-09-12T24:00:00Z",
    ]) {
      owner.update("evidence.requested_at", stamp);
      expect(prepareAnchoredEvidence(draft()).errors).toHaveProperty(
        "evidence.requested_at",
      );
      expect(draft().values["evidence.requested_at"]).toBe(stamp);
    }
    owner.update("evidence.requested_at", "2026-09-12T14:30:00.123456-04:00");
    expect(anchoredEvidenceRequest(draft(), "txn")).toEqual({
      client_txn_id: "txn",
      ...anchor,
      "evidence.requested_at": "2026-09-12T18:30:00.123456Z",
    });
    for (const [key, value] of [
      ["evidence.title", "x".repeat(513)],
      ["evidence.source_party_text", "bad\ntext"],
      ["evidence.storage_ref", `object://${partyId}`],
      ["evidence.collector_party_id", ` ${partyId}`],
    ]) {
      if (!key || !value) throw new Error("Missing case");
      owner.update(key, value);
      expect(prepareAnchoredEvidence(draft()).errors).toHaveProperty(key);
      owner.update(key, "");
    }
  });
  it("discovers Parties with staged paging cancellation off-page selection and independent text", async () => {
    const { owner, reader, draft } = fixture();
    owner.update(
      "evidence.collector_party_text",
      "Preserved collector spelling",
    );
    owner.update("evidence.collector_party_id", partyId, {
      [partyId]: "Earlier selection",
    });
    reader.page = vi.fn<WorkbookAuthoringReadPort["page"]>(
      async ({ cursor, source: { viewSchemaId = null } }) => ({
        kind: "accepted",
        value: {
          candidates: [
            {
              recordId: cursor ? sourceId : authority.actorId,
              displayText: cursor ? "Second page" : "First page",
              viewSchemaId,
            },
          ],
          hasMore: cursor === null,
          nextCursor: cursor === null ? "next" : null,
        },
      }),
    );
    render(
      <AnchoredEvidenceForm
        owner={owner}
        attachment={token}
        onSubmit={() => {}}
        onReview={() => {}}
      />,
    );
    expect(
      (screen.getByLabelText("Lifecycle") as HTMLSelectElement).value,
    ).toBe("");
    expect(
      screen.getByRole("option", { name: "Use server default (Requested)" }),
    ).not.toBeNull();
    expect(screen.queryByRole("option", { name: "available" })).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: "Choose Collector Party" }),
    );
    expect(
      await screen.findByRole("radio", {
        name: `First page (${authority.actorId})`,
      }),
    ).toHaveProperty("checked", false);
    expect(
      screen.getByRole("button", {
        name: "Remove selected Collector Party Earlier selection",
      }),
    ).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    const secondPage = await screen.findByRole("radio", {
      name: `Second page (${sourceId})`,
    });
    fireEvent.click(secondPage);
    expect(secondPage).toHaveProperty("checked", true);
    expect(draft().values["evidence.collector_party_id"]).toBe(partyId);
    fireEvent.click(
      screen.getByRole("button", { name: "Cancel Party selection" }),
    );
    expect(draft().values["evidence.collector_party_id"]).toBe(partyId);
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Choose Collector Party" }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: "Choose Collector Party" }),
    );
    fireEvent.click(
      await screen.findByRole("radio", {
        name: `First page (${authority.actorId})`,
      }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Apply Party" }));
    expect(draft().values["evidence.collector_party_id"]).toBe(
      authority.actorId,
    );
    expect(draft().values["evidence.collector_party_text"]).toBe(
      "Preserved collector spelling",
    );
    expect(reader.page).toHaveBeenCalledWith(
      expect.objectContaining({
        source: { identityKind: "party", viewSchemaId: partiesViewSchemaId },
        cursor: "next",
      }),
    );
  });
  it("exposes loading empty and failed discovery and rejects unavailable references on renewed review", async () => {
    const { owner, reader, draft } = fixture();
    reader.page = vi.fn(async () => {
      throw new Error("Party discovery failed");
    });
    render(
      <AnchoredEvidenceForm
        owner={owner}
        attachment={token}
        onSubmit={() => {}}
        onReview={() => {}}
      />,
    );
    fireEvent.click(
      screen.getByRole("button", { name: "Choose Source Party" }),
    );
    expect(screen.getByText("Loading reference surfaces…")).not.toBeNull();
    await screen.findByRole("button", { name: "Retry candidates" });
    reader.page = vi.fn<WorkbookAuthoringReadPort["page"]>(async () => ({
      kind: "accepted",
      value: { candidates: [], hasMore: false, nextCursor: null },
    }));
    act(() => owner.observe());
    await screen.findByText("No candidates match this query.");
    fireEvent.click(
      screen.getByRole("button", { name: "Cancel Party selection" }),
    );
    reader.page = vi.fn<WorkbookAuthoringReadPort["page"]>(
      async ({ source: { viewSchemaId = null } }) => ({
        kind: "accepted",
        value: {
          candidates:
            viewSchemaId === timelineViewSchemaId
              ? [
                  {
                    recordId: sourceId,
                    viewSchemaId,
                    displayText: "source",
                    row: { record_id: sourceId, row_version: 2, cells: {} },
                  },
                ]
              : [],
          hasMore: false,
          nextCursor: null,
        },
      }),
    );
    act(() => {
      owner.update("evidence.source_party_text", "Witness");
      owner.update("evidence.source_party_id", partyId);
    });
    await act(async () => {
      await owner.review();
    });
    expect(owner.getSnapshot().needsReview).toBe(true);
    await waitFor(() =>
      expect(owner.getSnapshot().errors).toHaveProperty(
        "evidence.source_party_id",
      ),
    );
    expect(draft().values["evidence.source_party_id"]).toBe(partyId);
    expect(draft().values["evidence.source_party_text"]).toBe("Witness");
  });
});
