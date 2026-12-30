import { cartularyEvidenceVerificationContract as timing } from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { CommonJobResource } from "../../../services/commonJobContract";
import { deferred } from "../../../testing/fetchMockTestSupport";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import { fullWorkbookViewRow } from "../../../testing/workbookFixtureData";
import { createEvidenceFileTransport } from "../../adapters/createEvidenceFileTransport";
import { createTimelineFileLinkTransport } from "../../adapters/createTimelineFileLinkTransport";
import type { WorkbookMutationAuthority } from "../../mutations/workbookMutationAuthority";
import type { WorkbookAuthoringReadPort } from "../../ports/WorkbookAuthoringReadPort";
import { EvidenceBlobVerification } from "./EvidenceBlobVerification";
import { EvidenceFileFinalization } from "./EvidenceFileFinalization";
import { EvidenceUploadSession } from "./EvidenceUploadSession";
import {
  admitEvidenceFile,
  type EvidenceFileTransport,
} from "./evidenceFileOperation";
import { WorkbookEvidenceAttachmentOwner } from "./WorkbookEvidenceAttachmentOwner";
import { WorkbookTimelineFileOwner } from "./WorkbookTimelineFileOwner";

const incidentId = "40000000-0000-4000-8000-000000000004",
  evidenceId = "30000000-0000-4000-8000-000000000003",
  sourceId = "20000000-0000-4000-8000-000000000002",
  blobId = "50000000-0000-4000-8000-000000000005";
const authority: WorkbookMutationAuthority = {
  actorId: "10000000-0000-4000-8000-000000000001",
  incidentId,
  sessionIdentity: "session-one",
  role: "editor",
  closed: false,
};

function verificationJob(
  status: CommonJobResource["status"] = "succeeded",
): CommonJobResource {
  const terminal = ["succeeded", "failed", "canceled"].includes(status);
  return {
    job_id: "70000000-0000-4000-8000-000000000007",
    scope: { kind: "incident", incident_id: incidentId },
    status_route: "/api/v1/jobs/70000000-0000-4000-8000-000000000007",
    status,
    cancelable: !terminal && status !== "cancel_requested",
    submitted_by_user_id: authority.actorId,
    submitted_at: "2026-04-05T00:00:00Z",
    updated_at: terminal ? "2026-04-05T00:00:02Z" : "2026-04-05T00:00:01Z",
    started_at: "2026-04-05T00:00:01Z",
    finished_at: terminal ? "2026-04-05T00:00:02Z" : null,
    retained_until: terminal ? "2026-04-12T00:00:02Z" : null,
    progress: { completed: status === "succeeded" ? 3 : 0, total: 3 },
    result_summary:
      status === "succeeded"
        ? {
            code: "evidence_blob_verified",
            message: "Uploaded evidence verified.",
          }
        : status === "canceled"
          ? { code: "job_canceled", message: "Job canceled." }
          : null,
    error_summary:
      status === "failed"
        ? {
            code: "evidence_blob_verification_failed",
            message: "Verification failed.",
            retryable: true,
            details: { reason_code: "object_store_unavailable" },
          }
        : null,
  };
}

function fixture(associated = false) {
  let seq = 0;
  const ids = { create: vi.fn((prefix: string) => `${prefix}-${++seq}`) };
  const file = new File(["abc"], "capture.txt", { type: "text/plain" });
  const slot = {
    data: {
      incident_id: incidentId,
      object_blob_id: blobId,
      upload_state: "pending" as const,
      target_expires_at: new Date(Date.now() + 3_600_000).toISOString(),
      pending_expires_at: new Date(Date.now() + 86_400_000).toISOString(),
      upload_target: {
        method: "PUT" as const,
        href: "/api/v1/object-uploads/private-capability",
        expires_at: new Date(Date.now() + 3_600_000).toISOString(),
        headers: { "Content-Type": "text/plain" },
      },
      accepted_contract: {
        incident_id: incidentId,
        byte_size: 3,
        filename_hint: "capture.txt",
        content_type_hint: "text/plain",
        sha256_hex: null,
      },
    },
    meta: { request_id: "slot-request" },
  };
  slot.data.upload_target.expires_at = slot.data.target_expires_at;
  const evidence = fullWorkbookViewRow(
    requireViewContract(evidenceViewSchemaId),
    evidenceId,
    2,
    {
      "evidence.title": "capture.txt",
      "evidence.lifecycle_state": "requested",
      "evidence.storage_ref": `object://${blobId}`,
    },
  );
  const source = fullWorkbookViewRow(
    requireViewContract(timelineViewSchemaId),
    sourceId,
    1,
    {
      "timeline.raw_activity_text": "Original source",
      ...(associated
        ? {
            "timeline.attached_evidence_ids": {
              kind: "collection_value_v1",
              ordered: false,
              items: [
                {
                  linked_record_id: evidenceId,
                  item_ref: "existing-association",
                },
              ],
            },
          }
        : {}),
    },
  );
  const receipt = {
    data: {
      view_schema_id: evidenceViewSchemaId,
      row: evidence,
      change_set_id: "60000000-0000-4000-8000-000000000006",
      object_blob_id: blobId,
    },
    meta: { request_id: "finalize-request" },
  };
  const transport = {
    ...createEvidenceFileTransport(undefined),
    verify: vi.fn<EvidenceFileTransport["verify"]>(async () => ({
      kind: "accepted",
      receipt: verificationJob(),
    })),
    readVerification: vi.fn<EvidenceFileTransport["readVerification"]>(
      async () => ({ kind: "accepted", receipt: verificationJob() }),
    ),
    cancelVerification: vi.fn<EvidenceFileTransport["cancelVerification"]>(
      async () => ({ kind: "accepted", receipt: verificationJob("canceled") }),
    ),
    slot: vi.fn<EvidenceFileTransport["slot"]>(async () => ({
      kind: "accepted",
      receipt: slot,
    })),
    transfer: vi.fn<EvidenceFileTransport["transfer"]>(async () => ({
      kind: "accepted",
    })),
    finalize: vi.fn<EvidenceFileTransport["finalize"]>(async () => ({
      kind: "accepted",
      receipt,
    })),
  };
  const reader: WorkbookAuthoringReadPort = {
    availableViews: async () => ({
      kind: "accepted" as const,
      value: [evidenceViewSchemaId, timelineViewSchemaId],
    }),
    verify: async () => {},
    page: async ({ source: { viewSchemaId = null } }) => {
      const row =
        viewSchemaId === evidenceViewSchemaId
          ? { ...evidence, row_version: 1 }
          : source;
      return {
        kind: "accepted",
        value: {
          candidates: [
            {
              recordId: row.record_id,
              viewSchemaId,
              displayText: "Original record",
              row,
            },
          ],
          hasMore: false,
          nextCursor: null,
        },
      };
    },
  };
  const effects = {
    coordinate: vi.fn(async () => ({
      kind: "settled" as const,
      minimumRowVersion: 0,
    })),
    accepted: vi.fn(),
    refresh: vi.fn(async () => {}),
  };
  // Freshness checks confirm the authority the owner under test already holds;
  // a test that changes authority hands each observation to its owner.
  const authorityRead = vi.fn(
    async (): Promise<WorkbookMutationAuthority | null> => authority,
  );
  const authorityPort = ownerAuthorityPortFake({ read: authorityRead });
  return {
    ids,
    file,
    slot,
    evidence,
    source,
    receipt,
    transport,
    reader,
    effects,
    authorityRead,
    authorityPort,
  };
}

afterEach(() => vi.unstubAllGlobals());

describe("retained Evidence file recovery", () => {
  it("requires verified stored bytes before finalization and preserves uncertain admission identity", async () => {
    const mark = vi.fn();
    vi.stubGlobal("performance", {
      now: performance.now.bind(performance),
      mark,
    });
    const f = fixture();
    f.transport.verify.mockResolvedValueOnce({ kind: "uncertain" });
    const upload = new EvidenceUploadSession(
      f.file,
      f.transport,
      f.ids,
      vi.fn(),
      vi.fn(),
    );
    expect(await upload.prepare(authority)).toBe(false);
    expect(upload.isFinalizable).toBe(false);
    expect(f.transport.finalize).not.toHaveBeenCalled();
    expect(await upload.prepare(authority, true)).toBe(true);
    expect(f.transport.verify.mock.calls[1]?.[0]).toBe(
      f.transport.verify.mock.calls[0]?.[0],
    );
    expect(f.transport.transfer).toHaveBeenCalledTimes(1);
    expect(upload.isFinalizable).toBe(true);
    const attempt = f.transport.verify.mock.calls[0]?.[0];
    expect(
      mark.mock.calls.filter(([name]) => name === timing.start_mark),
    ).toEqual([
      [
        timing.start_mark,
        { detail: { transactionId: attempt?.clientTxnId, blobId } },
      ],
    ]);
    expect(
      mark.mock.calls.filter(([name]) => name === timing.dispatch_mark),
    ).toEqual(
      [false, true].map((replay) => [
        timing.dispatch_mark,
        { detail: { transactionId: attempt?.clientTxnId, blobId, replay } },
      ]),
    );
    expect(
      mark.mock.calls.filter(([name]) => name === timing.admission_mark),
    ).toEqual([
      [
        timing.admission_mark,
        {
          detail: {
            transactionId: attempt?.clientTxnId,
            blobId,
            jobId: verificationJob().job_id,
          },
        },
      ],
    ]);
  });
  it("retains cancellation identity and ignores a stale running read after cancellation", async () => {
    const f = fixture();
    const read =
      deferred<
        Awaited<ReturnType<EvidenceFileTransport["readVerification"]>>
      >();
    f.transport.verify.mockResolvedValue({
      kind: "accepted",
      receipt: verificationJob("running"),
    });
    f.transport.readVerification.mockImplementation(() => read.promise);
    f.transport.cancelVerification.mockResolvedValueOnce({ kind: "uncertain" });
    const verification = new EvidenceBlobVerification(
      f.transport,
      f.ids,
      vi.fn(),
      vi.fn(),
    );
    const observing = verification.verify(authority, blobId, false);
    await waitFor(() =>
      expect(f.transport.readVerification).toHaveBeenCalledTimes(1),
    );
    await verification.cancel();
    expect(verification.state.cancelUncertain).toBe(true);
    await verification.cancel();
    expect(f.transport.cancelVerification.mock.calls[1]?.[2]).toBe(
      f.transport.cancelVerification.mock.calls[0]?.[2],
    );
    read.resolve({ kind: "accepted", receipt: verificationJob("running") });
    expect(await observing).toBe(false);
    expect(verification.state.phase).toBe("canceled");
    expect(f.transport.finalize).not.toHaveBeenCalled();
  });
  it("requires an explicit new verification after a failed Job and fences observation on retirement", async () => {
    const f = fixture();
    f.transport.verify.mockResolvedValueOnce({
      kind: "accepted",
      receipt: verificationJob("failed"),
    });
    const verification = new EvidenceBlobVerification(
      f.transport,
      f.ids,
      vi.fn(),
      vi.fn(),
    );
    expect(await verification.verify(authority, blobId, false)).toBe(false);
    expect(await verification.verify(authority, blobId, false)).toBe(false);
    expect(f.transport.verify).toHaveBeenCalledTimes(1);
    expect(await verification.verify(authority, blobId, true)).toBe(true);
    expect(f.transport.verify.mock.calls[1]?.[0].clientTxnId).not.toBe(
      f.transport.verify.mock.calls[0]?.[0].clientTxnId,
    );
    const pending =
      deferred<Awaited<ReturnType<EvidenceFileTransport["verify"]>>>();
    f.transport.verify.mockImplementation(() => pending.promise);
    const abandoned = new EvidenceBlobVerification(
      f.transport,
      f.ids,
      vi.fn(),
      vi.fn(),
    );
    const result = abandoned.verify(authority, blobId, false);
    abandoned.retire();
    pending.resolve({ kind: "accepted", receipt: verificationJob() });
    expect(await result).toBe(false);
    expect(abandoned.state.job).toBe(null);
  });

  it("projects Timeline completion refresh debt and new work identities without changing retained receipts", async () => {
    const f = fixture();
    const linked = {
      data: {
        view_schema_id: timelineViewSchemaId,
        change_set_id: "70000000-0000-4000-8000-000000000007",
        row: { ...f.source, row_version: 2 },
      },
      meta: { request_id: "link" },
    };
    const links = {
      ...createTimelineFileLinkTransport(undefined),
      send: vi.fn(async () => ({ kind: "accepted" as const, receipt: linked })),
    };
    f.effects.refresh.mockRejectedValueOnce(new Error("refresh failed"));
    const owner = new WorkbookTimelineFileOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(f.reader, f.transport, links);
    owner.setAuthority(authority);
    const source = { key: sourceId, recordId: sourceId, rowVersion: 1 };
    owner.begin(source, [f.file]);
    await waitFor(() =>
      expect(owner.getSnapshot()[0]?.refreshRequired).toBe(true),
    );
    // Admission made exactly one freshness check before its writes.
    expect(f.authorityRead).toHaveBeenCalledTimes(1);
    const debt = owner.getSnapshot()[0];
    expect(debt).toMatchObject({
      feedbackKind: "needs_attention",
      evidenceAccepted: true,
      attached: true,
      attention: { category: "refresh" },
    });
    owner.acceptVersion(sourceId, 1);
    expect(owner.getSnapshot()[0]?.outcomeIdentity).toBe(debt?.outcomeIdentity);
    const read = deferred<void>();
    f.effects.refresh.mockReturnValueOnce(read.promise);
    const refreshing = owner.refresh(sourceId);
    expect(owner.getSnapshot()[0]?.feedbackKind).toBe("in_progress");
    read.resolve();
    await refreshing;
    expect(owner.getSnapshot()[0]).toMatchObject({
      feedbackKind: "completed",
      workId: debt?.workId,
      attention: null,
    });
    expect(f.effects.accepted).toHaveBeenCalledWith(linked, expect.any(String));
    expect(links.send).toHaveBeenCalledTimes(1);
    expect(f.transport.finalize).toHaveBeenCalledTimes(1);
    owner.begin(source, [f.file]);
    expect(owner.getSnapshot()[0]?.workId).not.toBe(debt?.workId);
    expect(owner.getSnapshot()[0]?.feedbackKind).toBe("in_progress");
    await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));

    // An authoritative existing association is complete without inventing a link receipt.
    const present = fixture(true);
    const verified = new WorkbookTimelineFileOwner(
      incidentId,
      present.ids,
      present.authorityPort,
      present.effects,
    );
    const verifiedLinks = {
      ...createTimelineFileLinkTransport(undefined),
      send: vi.fn(),
    };
    verified.configure(present.reader, present.transport, verifiedLinks);
    verified.setAuthority(authority);
    verified.begin(source, [present.file]);
    await waitFor(() =>
      expect(verified.getSnapshot()[0]?.refreshRequired).toBe(true),
    );
    expect(verified.getSnapshot()[0]?.feedbackKind).toBe("needs_attention");
    const oldWork = verified.getSnapshot()[0]?.workId;
    expect(verified.begin(source, [present.file])).toContain("unfinished file");
    await verified.refresh(sourceId);
    expect(verified.getSnapshot()[0]?.feedbackKind).toBe("completed");
    expect(verifiedLinks.send).not.toHaveBeenCalled();
    expect(present.effects.accepted).toHaveBeenCalledExactlyOnceWith(
      present.receipt,
      expect.any(String),
    );
    expect(verified.begin(source, [present.file])).toBeNull();
    expect(verified.getSnapshot()[0]?.workId).not.toBe(oldWork);
    expect(verified.getSnapshot()[0]?.feedbackKind).toBe("in_progress");
    await waitFor(() => expect(verified.getSnapshot()[0]?.busy).toBe(false));
    verified.retire();
  });
  it("keeps stopped Timeline rejection distinct from completion and gives identical admission errors distinct identities", async () => {
    const f = fixture();
    const pending =
      deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
    f.transport.finalize.mockReturnValueOnce(pending.promise);
    const owner = new WorkbookTimelineFileOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(
      f.reader,
      f.transport,
      createTimelineFileLinkTransport(undefined),
    );
    owner.setAuthority(authority);
    owner.begin({ key: sourceId, recordId: sourceId, rowVersion: 1 }, [f.file]);
    await waitFor(() => expect(f.transport.finalize).toHaveBeenCalledTimes(1));
    owner.discard(sourceId);
    pending.resolve({
      kind: "rejected",
      failure: { kind: "validation", message: "Rejected" },
    });
    await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));
    expect(owner.getSnapshot()[0]).toMatchObject({
      feedbackKind: "needs_attention",
      attached: false,
      attention: { category: "review" },
    });
    expect(owner.getSnapshot()[0]?.message).toContain("Stopped.");
    const retained = owner.getSnapshot()[0];
    owner.reportAdmission("Choose one file at a time.");
    const first = owner.getAdmissionNotice();
    owner.reportAdmission("Choose one file at a time.");
    expect(owner.getAdmissionNotice()?.identity).not.toBe(first?.identity);
    expect(owner.getSnapshot()[0]?.outcomeIdentity).toBe(
      retained?.outcomeIdentity,
    );
    expect(f.transport.finalize).toHaveBeenCalledTimes(1);
    owner.suspend();
    expect(owner.getAdmissionNotice()).toBeNull();
    expect(owner.getSnapshot()).toEqual([]);
  });
  it("starts no upload for an unavailable original Timeline source", async () => {
    for (const unavailable of [
      "missing",
      "superseded",
      "unverifiable",
      "draft",
    ] as const) {
      const f = fixture();
      const page = vi.fn<WorkbookAuthoringReadPort["page"]>(async () => {
        if (unavailable === "unverifiable") throw new Error("read unavailable");
        return {
          kind: "accepted",
          value: {
            candidates:
              unavailable === "superseded"
                ? [
                    {
                      recordId: sourceId,
                      viewSchemaId: timelineViewSchemaId,
                      displayText: "Original",
                      row: {
                        ...f.source,
                        cells: {
                          ...f.source.cells,
                          "timeline.capture_state": { value: "superseded" },
                        },
                      },
                    },
                  ]
                : [],
            hasMore: false,
            nextCursor: null,
          },
        };
      });
      const owner = new WorkbookTimelineFileOwner(
        incidentId,
        f.ids,
        f.authorityPort,
        f.effects,
      );
      owner.configure(
        { ...f.reader, page },
        f.transport,
        createTimelineFileLinkTransport(undefined),
      );
      owner.configureDrafts({
        subscribe: () => () => {},
        resolve: () => ({ kind: "unavailable" }),
        attachEvidence: vi.fn(),
      });
      owner.setAuthority(authority);
      owner.begin(
        {
          key: unavailable === "draft" ? "draft-original" : sourceId,
          recordId: unavailable === "draft" ? null : sourceId,
          rowVersion: unavailable === "draft" ? null : 1,
        },
        [f.file],
      );
      await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));
      expect(f.transport.slot).not.toHaveBeenCalled();
      expect(f.transport.transfer).not.toHaveBeenCalled();
      expect(f.transport.finalize).not.toHaveBeenCalled();
      expect(f.effects.coordinate).not.toHaveBeenCalled();
      owner.retire();
    }
  });
  it("rejects multiple files without choosing or discarding one", () => {
    const f = fixture();
    expect(admitEvidenceFile([f.file, f.file])).toEqual({
      kind: "rejected",
      message: "Choose one file at a time.",
    });
    expect(admitEvidenceFile([])).toEqual({ kind: "empty" });
  });
  it("retains an exact uncertain slot and never repeats an uncertain transfer", async () => {
    const f = fixture();
    f.transport.slot.mockResolvedValueOnce({ kind: "uncertain" });
    f.transport.transfer.mockResolvedValueOnce({ kind: "uncertain" });
    const upload = new EvidenceUploadSession(
      f.file,
      f.transport,
      f.ids,
      () => {},
      () => {},
    );
    expect(await upload.prepare(authority)).toBe(false);
    expect(await upload.prepare(authority)).toBe(false);
    expect(f.transport.slot.mock.calls[0]?.[0]).toBe(
      f.transport.slot.mock.calls[1]?.[0],
    );
    expect(upload.isFinalizable).toBe(false);
    expect(await upload.prepare(authority)).toBe(false);
    expect(f.transport.transfer).toHaveBeenCalledTimes(1);
    expect(f.transport.transfer.mock.calls[0]?.[1]).toBe(f.file);
    expect(upload.hasFile).toBe(true);
    upload.finalized();
    expect(upload.hasFile).toBe(false);
  });
  it("retires an unused capability after issuing-session replacement", async () => {
    const f = fixture();
    f.transport.transfer.mockResolvedValueOnce({ kind: "not_dispatched" });
    const upload = new EvidenceUploadSession(
      f.file,
      f.transport,
      f.ids,
      () => {},
      () => {},
    );
    await upload.prepare(authority);
    upload.setAuthority({ ...authority, sessionIdentity: "session-two" });
    expect(
      await upload.prepare({ ...authority, sessionIdentity: "session-two" }),
    ).toBe(false);
    expect(upload.status.phase).toBe("fresh_required");
    expect(f.transport.transfer).toHaveBeenCalledTimes(1);
    expect(upload.hasFile).toBe(true);
    upload.retire();
    expect(upload.hasFile).toBe(false);
  });
  it("retains existing-Evidence acceptance across detachment and failed refresh", async () => {
    const f = fixture();
    const pending =
      deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
    f.transport.finalize.mockReturnValueOnce(pending.promise);
    f.effects.refresh.mockRejectedValueOnce(new Error("read failed"));
    const owner = new WorkbookEvidenceAttachmentOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(f.reader, f.transport);
    owner.setAuthority(authority);
    const token = Symbol();
    owner.attach(token, evidenceId);
    owner.begin({ ...f.evidence, row_version: 1 }, [f.file]);
    owner.begin({ ...f.evidence, row_version: 1 }, [f.file]);
    await waitFor(() => expect(f.transport.finalize).toHaveBeenCalledTimes(1));
    const workId = owner.getSnapshot()[0]?.attention?.workId;
    expect(owner.getSnapshot()[0]?.attention?.category).toBe("in_progress");
    owner.detach(token);
    expect(owner.getSnapshot()[0]?.attention?.workId).toBe(workId);
    pending.resolve({ kind: "accepted", receipt: f.receipt });
    await waitFor(() =>
      expect(owner.getSnapshot()[0]?.refreshRequired).toBe(true),
    );
    expect(owner.getSnapshot()[0]?.accepted).toBe(true);
    expect(owner.getSnapshot()[0]?.attention).toMatchObject({
      workId,
      category: "refresh",
    });
    await owner.refresh(evidenceId);
    expect(owner.getSnapshot()[0]?.attention).toBeNull();
    expect(f.transport.slot).toHaveBeenCalledTimes(1);
    expect(f.transport.transfer).toHaveBeenCalledTimes(1);
    expect(f.transport.finalize).toHaveBeenCalledTimes(1);
    expect(JSON.stringify(owner.getSnapshot())).not.toContain(
      "private-capability",
    );
  });
  it("finalizes an uncertain transfer and exactly replays uncertain finalization", async () => {
    const f = fixture();
    f.transport.transfer.mockResolvedValueOnce({ kind: "uncertain" });
    f.transport.finalize.mockResolvedValueOnce({ kind: "uncertain" });
    const owner = new WorkbookEvidenceAttachmentOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(f.reader, f.transport);
    owner.setAuthority(authority);
    owner.begin({ ...f.evidence, row_version: 1 }, [f.file]);
    await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));
    expect(f.transport.finalize).not.toHaveBeenCalled();
    expect(owner.getSnapshot()[0]?.attention?.category).toBe("uncertain");
    await owner.resume(evidenceId);
    await owner.resume(evidenceId);
    expect(f.transport.finalize.mock.calls[0]?.[0]).toBe(
      f.transport.finalize.mock.calls[1]?.[0],
    );
    expect(owner.getSnapshot()[0]?.accepted).toBe(true);
    expect(f.transport.transfer).toHaveBeenCalledTimes(1);
  });
  it("preserves created Evidence after Timeline detachment and recovers only the link", async () => {
    const f = fixture();
    const pending =
      deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
    f.transport.finalize.mockReturnValueOnce(pending.promise);
    const linked = {
      data: {
        view_schema_id: timelineViewSchemaId,
        change_set_id: "70000000-0000-4000-8000-000000000007",
        row: { ...f.source, row_version: 2 },
      },
      meta: { request_id: "link-request" },
    };
    const links = {
      ...createTimelineFileLinkTransport(undefined),
      send: vi.fn(async () => ({ kind: "accepted" as const, receipt: linked })),
    };
    const owner = new WorkbookTimelineFileOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(f.reader, f.transport, links);
    owner.setAuthority(authority);
    owner.setPresentation("original");
    owner.begin({ key: sourceId, recordId: sourceId, rowVersion: 1 }, [f.file]);
    await waitFor(() => expect(f.transport.finalize).toHaveBeenCalledTimes(1));
    owner.setPresentation(null);
    pending.resolve({ kind: "accepted", receipt: f.receipt });
    await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));
    expect(links.send).not.toHaveBeenCalled();
    expect(owner.getSnapshot()[0]?.attention?.category).toBe("review");
    expect(owner.getSnapshot()[0]?.attention?.label).toContain(
      "Evidence saved",
    );
    owner.setPresentation("restored");
    await owner.review(sourceId);
    owner.confirmReview(sourceId);
    await owner.resume(sourceId);
    expect(links.send).toHaveBeenCalledTimes(1);
    expect(f.transport.finalize).toHaveBeenCalledTimes(1);
    expect(f.transport.transfer).toHaveBeenCalledTimes(1);
    expect(owner.getSnapshot()[0]?.attached).toBe(true);
    owner.suspend();
    expect(owner.getSnapshot()).toEqual([]);
    owner.setAuthority({ ...authority, sessionIdentity: "new" });
    expect(owner.getSnapshot()[0]?.attached).toBe(true);
    owner.setAuthority({ ...authority, actorId: "other-account" });
    expect(owner.getSnapshot()).toEqual([]);
  });
  it("retains timed-out finalization through replay denial and accepts its late receipt", async () => {
    vi.useFakeTimers();
    try {
      const f = fixture(),
        pending =
          deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
      f.transport.finalize
        .mockReturnValueOnce(pending.promise)
        .mockResolvedValueOnce({
          kind: "rejected",
          failure: { kind: "authorization_lost", message: "denied" },
        });
      const accepted = vi.fn(),
        finalization = new EvidenceFileFinalization(
          f.transport,
          () => {},
          accepted,
        );
      const attempt = f.transport.capture({
        stage: "attach",
        authority,
        clientTxnId: "same-finalize",
        recordId: evidenceId,
        baseRowVersion: 1,
        objectBlobId: blobId,
      });
      const first = finalization.send(attempt);
      await vi.advanceTimersByTimeAsync(30_001);
      await first;
      expect(finalization.state).toMatchObject({
        phase: "uncertain",
        pending: false,
      });
      await finalization.send(attempt);
      expect(finalization.state.phase).toBe("uncertain");
      expect(finalization.resetRejected()).toBe(false);
      pending.resolve({ kind: "accepted", receipt: f.receipt });
      await vi.advanceTimersByTimeAsync(0);
      expect(finalization.state.receipt).toBe(f.receipt);
      expect(accepted).toHaveBeenCalledTimes(1);
      expect(f.transport.finalize.mock.calls[0]?.[0]).toBe(
        f.transport.finalize.mock.calls[1]?.[0],
      );

      const stale =
        deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
      const current =
        deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
      f.transport.finalize
        .mockReturnValueOnce(stale.promise)
        .mockReturnValueOnce(current.promise);
      const later = new EvidenceFileFinalization(
        f.transport,
        () => {},
        accepted,
      );
      const original = later.send(attempt);
      await vi.advanceTimersByTimeAsync(30_001);
      await original;
      const replay = later.send(attempt);
      stale.resolve({
        kind: "rejected",
        failure: { kind: "authorization_lost", message: "denied" },
      });
      await vi.advanceTimersByTimeAsync(0);
      expect(later.state).toMatchObject({ phase: "submitting", pending: true });
      expect(later.resetRejected()).toBe(false);
      current.resolve({ kind: "accepted", receipt: f.receipt });
      await replay;
      expect(later.state.receipt).toBe(f.receipt);

      const oldSuccess =
        deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
      f.transport.finalize
        .mockReturnValueOnce(oldSuccess.promise)
        .mockReturnValueOnce(new Promise(() => {}));
      const lateOwner = new EvidenceFileFinalization(
        f.transport,
        () => {},
        accepted,
      );
      const initial = lateOwner.send(attempt);
      await vi.advanceTimersByTimeAsync(30_001);
      await initial;
      const outstanding = lateOwner.send(attempt);
      oldSuccess.resolve({ kind: "accepted", receipt: f.receipt });
      await vi.advanceTimersByTimeAsync(0);
      expect(lateOwner.state).toMatchObject({
        phase: "accepted",
        pending: false,
        receipt: f.receipt,
      });
      await vi.advanceTimersByTimeAsync(30_001);
      await outstanding;
      expect(lateOwner.state.pending).toBe(false);
    } finally {
      vi.useRealTimers();
    }
  });
  it("discards a transferring file without creating Evidence from a late callback", async () => {
    const f = fixture(),
      pending =
        deferred<Awaited<ReturnType<EvidenceFileTransport["transfer"]>>>();
    f.transport.transfer.mockReturnValueOnce(pending.promise);
    const owner = new WorkbookTimelineFileOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(
      f.reader,
      f.transport,
      createTimelineFileLinkTransport(undefined),
    );
    owner.setAuthority(authority);
    owner.begin({ key: sourceId, recordId: sourceId, rowVersion: 1 }, [f.file]);
    await waitFor(() => expect(f.transport.transfer).toHaveBeenCalledTimes(1));
    expect(owner.blocksRecord(sourceId)).toBe(false);
    owner.discard(sourceId);
    expect(owner.getSnapshot()).toEqual([]);
    pending.resolve({ kind: "accepted" });
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(f.transport.finalize).not.toHaveBeenCalled();
    expect(f.transport.transfer.mock.calls[0]?.[2].aborted).toBe(true);
    // Control: without discard, the same late transfer reaches finalize
    // within the same settle.
    const control = fixture(),
      controlPending =
        deferred<Awaited<ReturnType<EvidenceFileTransport["transfer"]>>>();
    control.transport.transfer.mockReturnValueOnce(controlPending.promise);
    const controlOwner = new WorkbookTimelineFileOwner(
      incidentId,
      control.ids,
      control.authorityPort,
      control.effects,
    );
    controlOwner.configure(
      control.reader,
      control.transport,
      createTimelineFileLinkTransport(undefined),
    );
    controlOwner.setAuthority(authority);
    controlOwner.begin({ key: sourceId, recordId: sourceId, rowVersion: 1 }, [
      control.file,
    ]);
    await waitFor(() =>
      expect(control.transport.transfer).toHaveBeenCalledTimes(1),
    );
    controlPending.resolve({ kind: "accepted" });
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(control.transport.finalize).toHaveBeenCalledTimes(1);
    controlOwner.retire();
  });
  it("requires displayed source review after edits and never links a missing source", async () => {
    const f = fixture(),
      pending =
        deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
    f.transport.finalize.mockReturnValueOnce(pending.promise);
    const links = {
      ...createTimelineFileLinkTransport(undefined),
      send: vi.fn(),
    };
    const owner = new WorkbookTimelineFileOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(f.reader, f.transport, links);
    owner.setAuthority(authority);
    owner.begin({ key: sourceId, recordId: sourceId, rowVersion: 1 }, [f.file]);
    await waitFor(() => expect(f.transport.finalize).toHaveBeenCalledTimes(1));
    owner.acceptVersion(sourceId, 2);
    pending.resolve({ kind: "accepted", receipt: f.receipt });
    await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));
    await owner.resume(sourceId);
    expect(links.send).not.toHaveBeenCalled();
    f.reader.page = async () => ({
      kind: "accepted",
      value: { candidates: [], hasMore: false, nextCursor: null },
    });
    await owner.review(sourceId);
    expect(owner.getSnapshot()[0]?.reviewText).toBe(null);
    owner.confirmReview(sourceId);
    await owner.resume(sourceId);
    expect(links.send).not.toHaveBeenCalled();
    expect(owner.getSnapshot()[0]?.evidenceAccepted).toBe(true);
    expect(f.transport.finalize).toHaveBeenCalledTimes(1);
  });
  it("recovers operation authorization denial only after current authority and explicit source review", async () => {
    for (const stage of ["slot", "finalize"] as const) {
      const f = fixture();
      f.transport[stage].mockResolvedValueOnce({
        kind: "rejected",
        failure: { kind: "authorization_lost", message: "denied" },
      });
      let current: WorkbookMutationAuthority | null = authority;
      f.authorityRead.mockImplementation(async () => {
        if (!current) throw new Error("uncertain session");
        return current;
      });
      const owner = new WorkbookEvidenceAttachmentOwner(
        incidentId,
        f.ids,
        f.authorityPort,
        f.effects,
      );
      f.authorityPort.apply = (observed) => owner.setAuthority(observed);
      owner.configure(f.reader, f.transport);
      owner.setAuthority(authority);
      owner.begin({ ...f.evidence, row_version: 1 }, [f.file]);
      await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));
      // Admission made one freshness check before dispatch. The denial reports
      // uncertainty under its dispatch revision; incident-wide suspension and
      // the authoritative read belong to the observation.
      expect(f.authorityRead).toHaveBeenCalledTimes(1);
      expect(f.authorityPort.reports).toEqual([0]);
      expect(owner.getSnapshot()).toHaveLength(1); // An operation denial does not revoke the incident.
      expect(owner.getSnapshot()[0]?.accepted).toBe(false);
      current = null;
      // A failed freshness check refuses review and recovery and changes nothing.
      await owner.review(evidenceId);
      expect(owner.getSnapshot()).toHaveLength(1);
      expect(owner.getSnapshot()[0]?.reviewText).toBeNull();
      const attempts = f.transport[stage].mock.calls.length;
      await owner.resume(evidenceId);
      expect(f.transport[stage]).toHaveBeenCalledTimes(attempts);
      expect(f.authorityPort.reports).toEqual([0]);
      // The recovered authority reaches the owner through the observation.
      current = { ...authority, sessionIdentity: "recovered-session" };
      await owner.review(evidenceId);
      expect(owner.getSnapshot()[0]?.reviewText).toContain("capture.txt");
      owner.confirmReview(evidenceId);
      await owner.resume(evidenceId);
      if (owner.getSnapshot()[0]?.canFreshSlot) {
        owner.freshSlot(evidenceId);
        await owner.review(evidenceId);
        owner.confirmReview(evidenceId);
        await owner.resume(evidenceId);
      }
      expect(owner.getSnapshot()[0]?.accepted).toBe(true);
      expect(f.transport[stage].mock.calls[1]?.[0].clientTxnId).not.toBe(
        f.transport[stage].mock.calls[0]?.[0].clientTxnId,
      );
      owner.retire();
    }
  });
  it("conceals retained files and fences late creation on role loss closure and account retirement", async () => {
    for (const boundary of [
      "none",
      "viewer",
      "closed",
      "suspend",
      "account",
      "retire",
    ] as const) {
      const f = fixture(),
        pending =
          deferred<Awaited<ReturnType<EvidenceFileTransport["finalize"]>>>();
      f.transport.finalize.mockReturnValueOnce(pending.promise);
      const links = {
        ...createTimelineFileLinkTransport(undefined),
        send: vi.fn(),
      };
      const owner = new WorkbookTimelineFileOwner(
        incidentId,
        f.ids,
        f.authorityPort,
        f.effects,
      );
      owner.configure(f.reader, f.transport, links);
      owner.setAuthority(authority);
      owner.begin({ key: sourceId, recordId: sourceId, rowVersion: 1 }, [
        f.file,
      ]);
      await waitFor(() =>
        expect(f.transport.finalize).toHaveBeenCalledTimes(1),
      );
      if (boundary === "viewer")
        owner.setAuthority({ ...authority, role: "viewer" });
      if (boundary === "closed") owner.closeIncident();
      if (boundary === "suspend") owner.suspend();
      if (boundary === "account")
        owner.setAuthority({ ...authority, actorId: "replacement-account" });
      if (boundary === "retire") owner.retire();
      pending.resolve({ kind: "accepted", receipt: f.receipt });
      await new Promise((resolve) => setTimeout(resolve, 0));
      if (boundary === "none") {
        // Control: with no boundary the same settle reaches the link send.
        expect(links.send).toHaveBeenCalledTimes(1);
        owner.retire();
        continue;
      }
      expect(links.send).not.toHaveBeenCalled();
      if (["suspend", "account", "retire"].includes(boundary))
        expect(owner.getSnapshot()).toEqual([]);
      else expect(owner.getSnapshot()[0]?.canResume).toBe(false);
      if (["account", "retire"].includes(boundary))
        expect(f.effects.accepted).not.toHaveBeenCalled();
      else expect(f.effects.accepted).toHaveBeenCalledTimes(1);
      owner.retire();
    }
  });
  it("preserves selected files on replacement refusal and resolves off-page sources through the incident reader", async () => {
    const f = fixture();
    f.transport.slot.mockResolvedValueOnce({ kind: "uncertain" });
    const linked = {
      data: {
        view_schema_id: timelineViewSchemaId,
        change_set_id: "70000000-0000-4000-8000-000000000007",
        row: { ...f.source, row_version: 2 },
      },
      meta: { request_id: "link" },
    };
    const links = {
      ...createTimelineFileLinkTransport(undefined),
      send: vi.fn(async () => ({ kind: "accepted" as const, receipt: linked })),
    };
    const page = f.reader.page;
    f.reader.page = vi.fn<WorkbookAuthoringReadPort["page"]>(async (input) =>
      input.cursor === null &&
      input.source.viewSchemaId === timelineViewSchemaId
        ? {
            kind: "accepted",
            value: { candidates: [], nextCursor: "off-page", hasMore: true },
          }
        : page(input),
    );
    const owner = new WorkbookTimelineFileOwner(
      incidentId,
      f.ids,
      f.authorityPort,
      f.effects,
    );
    owner.configure(f.reader, f.transport, links);
    owner.setAuthority(authority);
    const source = { key: sourceId, recordId: sourceId, rowVersion: 1 };
    owner.begin(source, [f.file]);
    await waitFor(() => expect(owner.getSnapshot()[0]?.busy).toBe(false));
    expect(
      owner.begin(source, [new File(["replacement"], "replacement.txt")]),
    ).toContain("Resume or discard");
    expect(owner.begin(source, [f.file, f.file])).toBe(
      "Choose one file at a time.",
    );
    expect(owner.getAdmissionNotice()?.message).toBe(
      "Choose one file at a time.",
    );
    expect(owner.getSnapshot()[0]?.filename).toBe(f.file.name);
    await owner.resume(sourceId);
    expect(f.transport.transfer.mock.calls[0]?.[1]).toBe(f.file);
    expect(links.send).toHaveBeenCalledTimes(1);
    expect(f.reader.page).toHaveBeenCalledWith(
      expect.objectContaining({
        cursor: "off-page",
        source: { identityKind: "record", viewSchemaId: timelineViewSchemaId },
      }),
    );
    owner.discard(sourceId);
    expect(owner.getSnapshot()).toEqual([]);
  });
});
