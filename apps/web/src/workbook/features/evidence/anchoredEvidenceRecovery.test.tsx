import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  partiesViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { deferred } from "../../../testing/fetchMockTestSupport";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import { fullWorkbookViewRow } from "../../../testing/workbookFixtureData";
import { createAnchoredEvidenceTransport } from "../../adapters/createAnchoredEvidenceTransport";
import type { RecordChangedMessage } from "../../collaboration/workbookCollaborationMessages";
import type { WorkbookMutationAuthority } from "../../mutations/workbookMutationAuthority";
import type { WorkbookAuthoringReadPort } from "../../ports/WorkbookAuthoringReadPort";
import type { WorkbookSourceWriteSettlement } from "../../ports/WorkbookSourceWriteCoordination";
import { AnchoredEvidenceContext } from "./AnchoredEvidenceContext";
import {
  anchoredEvidenceFeature,
  evidenceAnchorInput,
} from "./anchoredEvidenceModel";
import type {
  AnchoredEvidenceReceipt,
  AnchoredEvidenceTransport,
} from "./anchoredEvidenceOperation";
import { useAnchoredEvidenceAttachment } from "./useAnchoredEvidenceAttachment";
import { WorkbookAnchoredEvidenceOwner } from "./WorkbookAnchoredEvidenceOwner";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
const actor = "10000000-0000-4000-8000-000000000001",
  anchorId = "20000000-0000-4000-8000-000000000002",
  evidenceId = "30000000-0000-4000-8000-000000000003";
const authority: WorkbookMutationAuthority = {
  actorId: actor,
  incidentId: "40000000-0000-4000-8000-000000000004",
  sessionIdentity: "session",
  role: "editor",
  closed: false,
};
const attachment = Symbol("inspector");

function fixture(viewSchemaId: string = timelineViewSchemaId) {
  let sequence = 0;
  const ids = { create: vi.fn((prefix: string) => `${prefix}-${++sequence}`) };
  const effects = {
    coordinate: vi.fn<() => Promise<WorkbookSourceWriteSettlement>>(
      async () => ({ kind: "settled", minimumRowVersion: 0 }),
    ),
    accepted: vi.fn(),
    refresh: vi.fn(async () => {}),
  };
  const authorityRead = vi.fn(
    async (): Promise<WorkbookMutationAuthority | null> => authority,
  );
  const authorityPort = ownerAuthorityPortFake({
    read: authorityRead,
    apply: (observed) => owner.setAuthority(observed),
  });
  const owner = new WorkbookAnchoredEvidenceOwner(
    authority.incidentId,
    ids,
    authorityPort,
    effects,
  );
  owner.setAuthority(authority);
  const anchorRow = fullWorkbookViewRow(
    requireViewContract(viewSchemaId),
    anchorId,
    1,
    {},
  );
  const evidence = fullWorkbookViewRow(
    requireViewContract(evidenceViewSchemaId),
    evidenceId,
    1,
    {
      "evidence.title": "Disk image",
      "evidence.lifecycle_state": "requested",
    },
  );
  const feature = anchoredEvidenceFeature(viewSchemaId);
  if (!feature) throw new Error("Missing feature");
  const subject = {
    subject: {
      kind: "live" as const,
      recordId: anchorId,
      rowVersion: 1,
      viewSchemaId,
      label: "Original record",
      surfaceLabel: requireViewContract(viewSchemaId).title,
    },
    cells: anchorRow.cells,
  };
  const current = { anchor: anchorRow as typeof anchorRow | null };
  const reader: WorkbookAuthoringReadPort = {
    availableViews: async () => ({
      kind: "accepted" as const,
      value: [evidenceViewSchemaId, viewSchemaId, partiesViewSchemaId],
    }),
    verify: vi.fn(async () => {}),
    page: vi.fn(async ({ source: { viewSchemaId: view = null } }) => {
      const row = view === viewSchemaId ? current.anchor : null;
      return {
        kind: "accepted" as const,
        value: {
          candidates: row
            ? [
                {
                  recordId: row.record_id,
                  viewSchemaId: view,
                  displayText: "Record",
                  row,
                },
              ]
            : [],
          hasMore: false,
          nextCursor: null,
        },
      };
    }),
  };
  const fieldKey =
    viewSchemaId === timelineViewSchemaId
      ? "timeline.attached_evidence_ids"
      : null;
  const receipt: AnchoredEvidenceReceipt = {
    data: {
      view_schema_id: evidenceViewSchemaId,
      row: evidence,
      change_set_id: "50000000-0000-4000-8000-000000000005",
      anchor_record_id: anchorId,
      link_type: "attached_evidence",
      field_key: fieldKey,
    },
    meta: { request_id: "create-request" },
  };
  const transport = {
    ...createAnchoredEvidenceTransport("/original-api"),
    send: vi.fn<AnchoredEvidenceTransport["send"]>(async () => ({
      kind: "accepted",
      receipt,
    })),
  };
  owner.configure(reader, transport);
  owner.begin(
    subject,
    feature,
    { kind: "view_schema", id: viewSchemaId },
    attachment,
  );
  owner.update("evidence.title", "  Disk image  ");
  const entry = () => {
    const value = owner.getSnapshot().entries[0];
    if (!value) throw new Error("Missing entry");
    return value;
  };
  return {
    owner,
    ids,
    effects,
    reader,
    current,
    transport,
    authorityRead,
    authorityPort,
    receipt,
    subject,
    feature,
    entry,
  };
}

function recordChanged(
  clientTxnId: string,
  recordId: string,
  rowVersion: number,
  changeKind: "invalidate" | "remove" = "invalidate",
): RecordChangedMessage {
  return {
    type: "record_changed",
    incident_id: authority.incidentId,
    event_id: `${clientTxnId}:${recordId}:${rowVersion}:${changeKind}`,
    emitted_at: "2026-09-12T20:00:00Z",
    stream_seq: rowVersion,
    payload: {
      record_id: recordId,
      row_version: rowVersion,
      actor_user_id: actor,
      client_txn_id: clientTxnId,
      change_set_id: "50000000-0000-4000-8000-000000000005",
      changed_field_keys: [],
      affected_views: [
        { view_schema_id: evidenceViewSchemaId, change_kind: changeKind },
      ],
    },
  };
}

describe("Anchored Evidence recovery", () => {
  it("reserves duplicate activation and sends exactly one write carrying the anchor", async () => {
    const f = fixture(),
      gate = deferred<WorkbookSourceWriteSettlement>();
    f.effects.coordinate.mockReturnValueOnce(gate.promise);
    const submit = f.owner.submit(attachment);
    void f.owner.submit(attachment);
    f.owner.update("evidence.title", "Ignored during preparation");
    expect(f.transport.send).not.toHaveBeenCalled();
    gate.resolve({ kind: "settled", minimumRowVersion: 0 });
    await submit;
    await waitFor(() => expect(f.entry().refresh).toBe("complete"));
    expect(f.transport.send).toHaveBeenCalledTimes(1);
    const attempt = f.entry().attempt;
    expect(attempt.path).toBe(
      `/api/v1/incidents/${authority.incidentId}/views/${evidenceViewSchemaId}/rows`,
    );
    expect(JSON.parse(attempt.body)).toEqual({
      client_txn_id: attempt.clientTxnId,
      "evidence.title": "Disk image",
      [evidenceAnchorInput]: anchorId,
    });
    expect(Object.isFrozen(attempt.review.draft.values)).toBe(true);
    expect(f.entry().receipt).toEqual(f.receipt);
    expect(f.owner.getSnapshot().draft).toBeNull();
    expect(f.effects.accepted).toHaveBeenCalledTimes(1);
    expect(f.effects.refresh).toHaveBeenCalledWith(
      [evidenceViewSchemaId, timelineViewSchemaId, partiesViewSchemaId],
      [evidenceId, anchorId],
    );
    expect(f.owner.getAttentionSnapshot()).toEqual([]);
  });

  it("creates unanchored Evidence with an explicit null after Clear and needs no anchor coordination", async () => {
    const f = fixture(hostsViewSchemaId);
    f.owner.clearAnchor();
    f.transport.send.mockResolvedValueOnce({
      kind: "accepted",
      receipt: {
        data: {
          view_schema_id: evidenceViewSchemaId,
          row: f.receipt.data.row,
          change_set_id: f.receipt.data.change_set_id,
        },
        meta: f.receipt.meta,
      },
    });
    await f.owner.submit(attachment);
    await waitFor(() => expect(f.entry().refresh).toBe("complete"));
    expect(f.effects.coordinate).not.toHaveBeenCalled();
    expect(JSON.parse(f.entry().attempt.body)).toEqual({
      client_txn_id: f.entry().attempt.clientTxnId,
      "evidence.title": "Disk image",
      [evidenceAnchorInput]: null,
    });
    expect(f.effects.refresh).toHaveBeenCalledWith(
      [evidenceViewSchemaId, partiesViewSchemaId],
      [evidenceId],
    );
  });

  it("treats a receipt with other anchor members as unconfirmed and replays the exact request", async () => {
    const f = fixture();
    f.transport.send.mockResolvedValueOnce({
      kind: "accepted",
      receipt: {
        ...f.receipt,
        data: { ...f.receipt.data, anchor_record_id: evidenceId },
      },
    });
    await f.owner.submit(attachment);
    // Admission made exactly one freshness check before its dispatch.
    expect(f.authorityRead).toHaveBeenCalledOnce();
    expect(f.entry().phase).toBe("uncertain");
    expect(f.owner.busy).toBe(true);
    expect(
      f.owner
        .getAttentionSnapshot()
        .map(({ attention }) => attention.category)
        .sort(),
    ).toEqual(["draft", "uncertain"]);
    const original = f.entry().attempt;
    await f.owner.replay(original.clientTxnId);
    await waitFor(() => expect(f.entry().refresh).toBe("complete"));
    expect(f.transport.send).toHaveBeenCalledTimes(2);
    expect(f.transport.send.mock.calls[1]?.[0]).toBe(original);
    expect(f.ids.create).toHaveBeenCalledTimes(1);
    expect(f.entry().receipt).toEqual(f.receipt);
  });

  it("accepts a late receipt monotonically after a timeout", async () => {
    const f = fixture(),
      late = deferred<void>();
    f.transport.send.mockImplementationOnce(async () => {
      await late.promise;
      return { kind: "accepted", receipt: f.receipt };
    });
    let settle: (() => void) | null = null;
    const authorityPort = ownerAuthorityPortFake({
      read: f.authorityRead,
      apply: (observed) => owner.setAuthority(observed),
    });
    const owner = new WorkbookAnchoredEvidenceOwner(
      authority.incidentId,
      f.ids,
      authorityPort,
      f.effects,
      <T,>(operation: (signal: AbortSignal) => Promise<T>) => {
        const sent = operation(new AbortController().signal);
        return {
          result: new Promise<
            | { kind: "completed"; value: T }
            | { kind: "timeout" | "transport" | "cancelled" }
          >((resolve) => {
            settle = () => resolve({ kind: "timeout" });
          }),
          settled: sent.then(() => {}),
          cancel: () => {},
        };
      },
    );
    owner.setAuthority(authority);
    owner.configure(f.reader, f.transport);
    owner.begin(
      f.subject,
      f.feature,
      { kind: "view_schema", id: timelineViewSchemaId },
      attachment,
    );
    owner.update("evidence.title", "Disk image");
    const submit = owner.submit(attachment);
    await waitFor(() => expect(settle).not.toBeNull());
    act(() => settle?.());
    await submit;
    expect(owner.getSnapshot().entries[0]?.phase).toBe("uncertain");
    late.resolve();
    await waitFor(() =>
      expect(owner.getSnapshot().entries[0]?.receipt).toEqual(f.receipt),
    );
  });

  it("marks a rejected anchor on its input and keeps the draft for Clear", async () => {
    const f = fixture();
    f.transport.send.mockResolvedValueOnce({
      kind: "rejected",
      failure: {
        kind: "validation",
        message: "Correct the highlighted fields.",
        fields: [{ field: evidenceAnchorInput, message: "Invalid anchor" }],
      },
    });
    await f.owner.submit(attachment);
    expect(f.entry().phase).toBe("rejected");
    expect(f.owner.getSnapshot().errors).toHaveProperty(evidenceAnchorInput);
    expect(f.owner.getSnapshot().draft?.values["evidence.title"]).toBe(
      "  Disk image  ",
    );
    f.owner.clearAnchor();
    expect(f.owner.getSnapshot().errors).not.toHaveProperty(
      evidenceAnchorInput,
    );
    await f.owner.submit(attachment);
    expect(f.transport.send).toHaveBeenCalledTimes(2);
    const second = f.transport.send.mock.calls[1]?.[0];
    expect(second?.clientTxnId).not.toBe(f.entry().attempt.clientTxnId);
    expect(JSON.parse(second?.body ?? "{}")[evidenceAnchorInput]).toBeNull();
  });

  it("requires review after an anchor version change and writes nothing until then", async () => {
    const f = fixture();
    if (!f.current.anchor) throw new Error("Missing anchor");
    f.current.anchor = { ...f.current.anchor, row_version: 3 };
    await f.owner.submit(attachment);
    expect(f.transport.send).not.toHaveBeenCalled();
    expect(f.owner.getSnapshot().needsReview).toBe(true);
    expect(f.owner.getSnapshot().message).toBe(
      "The anchor changed. Review before creating.",
    );
    await f.owner.review();
    expect(f.owner.getSnapshot().needsReview).toBe(false);
    expect(f.owner.getSnapshot().draft?.anchor?.rowVersion).toBe(3);
    await f.owner.submit(attachment);
    expect(f.transport.send).toHaveBeenCalledTimes(1);
  });

  it("reports a removed anchor on review without discarding input", async () => {
    const f = fixture();
    f.owner.observeSocket(recordChanged("other", anchorId, 2, "remove"));
    expect(f.owner.getSnapshot().needsReview).toBe(true);
    await f.owner.review();
    expect(f.owner.getSnapshot().errors).toHaveProperty(evidenceAnchorInput);
    expect(f.owner.getSnapshot().draft?.anchor?.recordId).toBe(anchorId);
    expect(f.transport.send).not.toHaveBeenCalled();
  });

  it("writes nothing while earlier anchor saves are unsettled", async () => {
    const f = fixture();
    f.effects.coordinate.mockResolvedValueOnce({
      kind: "blocked",
      reason: "pending_recovery",
    });
    await f.owner.submit(attachment);
    expect(f.transport.send).not.toHaveBeenCalled();
    expect(f.owner.getSnapshot().draft).not.toBeNull();
    const coordinator = vi.fn(async () => false);
    f.owner.registerSourceCoordinator(coordinator);
    await f.owner.submit(attachment);
    expect(coordinator).toHaveBeenCalledWith(anchorId, expect.anything());
    expect(f.transport.send).not.toHaveBeenCalled();
  });

  it("calls the Timeline source coordinator only for Timeline anchors", async () => {
    const f = fixture(hostsViewSchemaId);
    const coordinator = vi.fn(async () => false);
    f.owner.registerSourceCoordinator(coordinator);
    await f.owner.submit(attachment);
    expect(coordinator).not.toHaveBeenCalled();
    expect(f.effects.coordinate).toHaveBeenCalledWith(
      expect.objectContaining({
        recordId: anchorId,
        viewSchemaId: hostsViewSchemaId,
      }),
      expect.anything(),
    );
    expect(f.transport.send).toHaveBeenCalledTimes(1);
  });

  it("keeps an accepted receipt through refresh failure and retries with reads only", async () => {
    const f = fixture();
    f.effects.refresh.mockRejectedValueOnce(new Error("refresh failed"));
    await f.owner.submit(attachment);
    await waitFor(() => expect(f.entry().refresh).toBe("required"));
    expect(f.entry().receipt).toEqual(f.receipt);
    expect(f.owner.getAttentionSnapshot()[0]?.attention.category).toBe(
      "refresh",
    );
    await f.owner.retryRefresh(f.entry().attempt.clientTxnId);
    expect(f.entry().refresh).toBe("complete");
    expect(f.transport.send).toHaveBeenCalledTimes(1);
    expect(f.effects.accepted).toHaveBeenCalledTimes(1);
  });

  it("correlates socket evidence by transaction and refreshes again after completion", async () => {
    const f = fixture();
    await f.owner.submit(attachment);
    await waitFor(() => expect(f.entry().refresh).toBe("complete"));
    const id = f.entry().attempt.clientTxnId;
    f.owner.observeSocket(recordChanged(id, anchorId, 2));
    await waitFor(() => expect(f.entry().observations).toHaveLength(1));
    await waitFor(() => expect(f.entry().refresh).toBe("complete"));
    expect(f.effects.refresh).toHaveBeenCalledTimes(2);
    f.owner.observeSocket(recordChanged("other", anchorId, 3));
    expect(f.entry().observations).toHaveLength(1);
  });

  it("retires protected state on account replacement", async () => {
    const f = fixture();
    f.owner.setAuthority({
      ...authority,
      actorId: "60000000-0000-4000-8000-000000000006",
    });
    expect(f.owner.getSnapshot().draft).toBeNull();
    expect(f.owner.getSnapshot().entries).toEqual([]);
  });

  it("detaches presentation on record or sheet changes without rebinding the draft", () => {
    const f = fixture();
    f.owner.discard();
    let sheet: { kind: "view_schema"; id: string } = {
      kind: "view_schema",
      id: timelineViewSchemaId,
    };
    const hook = renderHook(
      ({ subject }) => useAnchoredEvidenceAttachment(subject),
      {
        initialProps: { subject: f.subject },
        wrapper: ({ children }) => (
          <AnchoredEvidenceContext.Provider
            value={{ owner: f.owner, sheetRef: sheet }}
          >
            {children}
          </AnchoredEvidenceContext.Provider>
        ),
      },
    );
    act(() => {
      expect(hook.result.current.begin(f.feature)).toBe(true);
      f.owner.update("evidence.source_party_text", "retained text");
    });
    expect(hook.result.current.workflow?.featureGroup).toEqual(f.feature);
    hook.rerender({
      subject: {
        ...f.subject,
        subject: { ...f.subject.subject, recordId: evidenceId },
      },
    });
    expect(f.owner.getSnapshot().attachment).toBeNull();
    expect(f.owner.getSnapshot().draft?.anchor?.recordId).toBe(anchorId);
    act(() => f.owner.discard());
    hook.rerender({ subject: f.subject });
    act(() => {
      hook.result.current.begin(f.feature);
    });
    sheet = { kind: "view_schema", id: evidenceViewSchemaId };
    hook.rerender({ subject: f.subject });
    expect(f.owner.getSnapshot().attachment).toBeNull();
    hook.unmount();
    expect(f.owner.getSnapshot().draft).not.toBeNull();
  });

  it("validates lost malformed and uncorrelated responses for the exact transport", async () => {
    const f = fixture(),
      port = createAnchoredEvidenceTransport("/api");
    const draft = f.owner.getSnapshot().draft;
    if (!draft) throw new Error("Missing draft");
    const attempt = port.capture({ authority, draft }, "original-create");
    const unanchored = {
      ...f.receipt,
      data: {
        view_schema_id: evidenceViewSchemaId,
        row: f.receipt.data.row,
        change_set_id: f.receipt.data.change_set_id,
      },
    };
    const response = (body: unknown, requestId = "create-request") =>
      new Response(JSON.stringify(body), {
        status: 200,
        headers: {
          "Content-Type": "application/json",
          "X-Request-ID": requestId,
        },
      });
    const fetch = vi
      .fn()
      .mockRejectedValueOnce(new Error("lost"))
      .mockResolvedValueOnce(
        response({ ...f.receipt, meta: { request_id: 42 } }),
      )
      .mockResolvedValueOnce(response(f.receipt, "unrelated"))
      .mockResolvedValueOnce(response(unanchored))
      .mockResolvedValueOnce(response(f.receipt));
    vi.stubGlobal("fetch", fetch);
    for (let count = 0; count < 4; count++)
      expect(await port.send(attempt, new AbortController().signal)).toEqual({
        kind: "uncertain",
      });
    expect(await port.send(attempt, new AbortController().signal)).toEqual({
      kind: "accepted",
      receipt: f.receipt,
      status: 200,
    });
    expect(
      fetch.mock.calls.every(([, init]) => init.body === attempt.body),
    ).toBe(true);
  });
});
