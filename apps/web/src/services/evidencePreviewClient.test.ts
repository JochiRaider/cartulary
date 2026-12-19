import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { errorEnvelope, successEnvelope } from "../testing/workbookFixtureData";
import { createEvidencePreviewClient } from "./evidencePreviewClient";

const recordId = "20000000-0000-4000-8000-000000000002";
const incidentId = "10000000-0000-4000-8000-000000000001";

function handleData(overrides: Record<string, unknown> = {}) {
  return {
    incident_id: incidentId,
    record_id: recordId,
    object_blob_id: "00000000-0000-4000-8000-000000003001",
    handle_kind: "preview",
    href: "/api/v1/evidence-handles/preview-token?disposition=inline",
    method: "GET",
    expires_at: "2026-12-17T12:05:00Z",
    single_use: false,
    media_class: "image",
    filename: "screen.png",
    preview_kind: "image_inline",
    disposition: "inline",
    content_type: "image/png",
    size_bytes: 3,
    sha256: null,
    evidence_lifecycle_state: "available",
    upload_state: "available",
    ...overrides,
  };
}

function accessUnavailable(status: number, reasonCode: string) {
  return new Response(
    JSON.stringify({
      error: {
        status,
        code: "evidence_access_unavailable",
        message: "unavailable",
        request_id: "req-error",
        retryable: false,
        details: { reason_code: reasonCode },
      },
    }),
    { status, headers: { "Content-Type": "application/json" } },
  );
}

describe("Evidence preview client", () => {
  let fetchMock: ReturnType<typeof vi.fn>;
  const signal = new AbortController().signal;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("issues a preview handle for the record through Evidence's route and keeps its incident, preview kind and file SHA-256", async () => {
    const sha256 = "c".repeat(64);
    fetchMock.mockResolvedValueOnce(successEnvelope(handleData({ sha256 })));
    const issued = await createEvidencePreviewClient("/base").issue(
      recordId,
      signal,
    );
    expect(issued).toEqual({
      kind: "issued",
      handle: {
        recordId,
        incidentId,
        previewKind: "image_inline",
        sha256,
        href: "/api/v1/evidence-handles/preview-token?disposition=inline",
      },
    });
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe(
      `/base/api/v1/evidence-records/${recordId}/preview-handle`,
    );
    expect(init.method).toBe("POST");
    expect(init.body).toBe("{}");
    expect(init.signal).toBe(signal);
    // Evidence may name no SHA-256 for the file.
    fetchMock.mockResolvedValueOnce(successEnvelope(handleData()));
    const unnamed = await createEvidencePreviewClient().issue(recordId, signal);
    expect(unnamed.kind === "issued" && unnamed.handle.sha256).toBeNull();
  });

  it("refuses with not_found or Evidence's access reason and fails on anything else", async () => {
    const first = vi.fn();
    const next = vi.fn();
    let report: (() => "reported" | "obsolete") | null = first;
    const client = createEvidencePreviewClient(undefined, () => report);
    fetchMock.mockResolvedValueOnce(
      errorEnvelope("evidence_record_not_found", 404),
    );
    expect(await client.issue(recordId, signal)).toEqual({
      kind: "refused",
      reason: "not_found",
    });
    fetchMock.mockResolvedValueOnce(
      accessUnavailable(409, "evidence_quarantined"),
    );
    expect(await client.issue(recordId, signal)).toEqual({
      kind: "refused",
      reason: "evidence_quarantined",
    });
    fetchMock.mockResolvedValueOnce(errorEnvelope("session_required", 401));
    const pending = client.issue(recordId, signal);
    report = next;
    expect(await pending).toEqual({ kind: "failed" });
    expect(first).toHaveBeenCalledTimes(1);
    const stopped = new AbortController();
    fetchMock.mockResolvedValueOnce(errorEnvelope("session_required", 401));
    const late = client.issue(recordId, stopped.signal);
    stopped.abort();
    await late;
    expect(next).not.toHaveBeenCalled();
    for (const denied of [
      new Response("unreadable", { status: 403 }),
      errorEnvelope("csrf_verification_failed", 403),
      errorEnvelope("credential_bootstrap_rejected", 409),
    ]) {
      next.mockClear();
      fetchMock.mockResolvedValueOnce(denied);
      await client.issue(recordId, signal);
      expect(next).toHaveBeenCalledOnce();
    }
    next.mockClear();
    fetchMock.mockClear();
    report = null;
    await client.issue(recordId, signal);
    expect(fetchMock).not.toHaveBeenCalled();
    report = next;
    fetchMock.mockRejectedValueOnce(new TypeError("network"));
    expect(await client.issue(recordId, signal)).toEqual({ kind: "failed" });
    expect(next).not.toHaveBeenCalled();
  });

  it("fails a handle for another record, of another kind or with a link outside Evidence's handle route", async () => {
    const client = createEvidencePreviewClient();
    for (const overrides of [
      { record_id: "20000000-0000-4000-8000-000000000003" },
      { href: "https://object-store.example/blob" },
      { href: "/api/v1/object-blobs/blob-1" },
    ]) {
      fetchMock.mockResolvedValueOnce(successEnvelope(handleData(overrides)));
      expect(await client.issue(recordId, signal)).toEqual({ kind: "failed" });
    }
  });

  it("redeems a handle into the file's bytes and passes on Evidence's refusal at redemption", async () => {
    const report = vi.fn();
    const client = createEvidencePreviewClient("/base", () => report);
    const handle = {
      recordId,
      incidentId,
      previewKind: "image_inline",
      sha256: null,
      href: "/api/v1/evidence-handles/preview-token?disposition=inline",
    };
    fetchMock.mockResolvedValueOnce(
      new Response(Uint8Array.from([1, 2, 3]), { status: 200 }),
    );
    expect(await client.read(handle, signal)).toEqual({
      kind: "read",
      bytes: Uint8Array.from([1, 2, 3]),
    });
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe(
      "/base/api/v1/evidence-handles/preview-token?disposition=inline",
    );
    expect(init).toMatchObject({
      credentials: "include",
      cache: "no-store",
      signal,
    });

    for (const invalid of [
      accessUnavailable(500, "evidence_quarantined"),
      accessUnavailable(409, "unknown"),
      errorEnvelope("handle_not_found_or_revoked", 410),
      new Response("{", { status: 409 }),
    ]) {
      fetchMock.mockResolvedValueOnce(invalid);
      expect(await client.read(handle, signal)).toEqual({ kind: "failed" });
    }
    fetchMock.mockResolvedValueOnce(accessUnavailable(409, "blob_missing"));
    expect(await client.read(handle, signal)).toEqual({
      kind: "refused",
      reason: "blob_missing",
    });
    fetchMock.mockResolvedValueOnce(errorEnvelope("handle_expired", 410));
    expect(await client.read(handle, signal)).toEqual({ kind: "failed" });
    fetchMock.mockResolvedValueOnce(
      new Response(Uint8Array.from([1]), { status: 206 }),
    );
    expect(await client.read(handle, signal)).toEqual({ kind: "failed" });
    fetchMock.mockRejectedValueOnce(new TypeError("network"));
    expect(await client.read(handle, signal)).toEqual({ kind: "failed" });
    expect(report).not.toHaveBeenCalled();
    for (const denied of [
      errorEnvelope("session_required", 401),
      new Response("{", { status: 401 }),
      errorEnvelope("credential_bootstrap_rejected", 409),
    ]) {
      report.mockClear();
      fetchMock.mockResolvedValueOnce(denied);
      expect(await client.read(handle, signal)).toEqual({ kind: "failed" });
      expect(denied.bodyUsed).toBe(true);
      expect(report).toHaveBeenCalledTimes(1);
    }
    fetchMock
      .mockResolvedValueOnce(errorEnvelope("service_unavailable", 503))
      .mockResolvedValueOnce(errorEnvelope("internal_error", 503));
    expect(await client.read(handle, signal)).toEqual({ kind: "temporary" });
    expect(await client.read(handle, signal)).toEqual({ kind: "failed" });
    const obsolete = vi.fn(() => "obsolete" as const);
    const retry = createEvidencePreviewClient(undefined, () => obsolete);
    fetchMock
      .mockResolvedValueOnce(errorEnvelope("session_required", 401))
      .mockResolvedValueOnce(new Response(new Uint8Array([1])));
    expect((await retry.read(handle, signal)).kind).toBe("read");
    expect(obsolete).toHaveBeenCalledOnce();
  });
});
