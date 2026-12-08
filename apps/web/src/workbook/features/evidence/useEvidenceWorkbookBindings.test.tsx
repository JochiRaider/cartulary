import {
  evidenceAccessMessageTestId,
  evidenceAttachFileInputTestId,
  evidenceDownloadButtonTestId,
  evidencePreviewButtonTestId,
  evidencePreviewFrameTestId,
  evidencePreviewPanelTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import type { ComponentProps } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import { classifyWorkbookOperationFailure } from "../../adapters/workbookOperationErrorPolicy";
import {
  inspectorPanel,
  WorkbookInspectorPanelContent,
} from "../../inspector/presentation/WorkbookInspectorPanelContent";
import type { EvidenceHandleOutcome } from "../../mutations/workbookMutationCommandPorts";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import { EvidenceAttachmentContext } from "./EvidenceAttachmentContext";
import { useEvidenceWorkbookBindings } from "./useEvidenceWorkbookBindings";
import { WorkbookEvidenceAttachmentOwner } from "./WorkbookEvidenceAttachmentOwner";

const row = {
  record_id: "evidence-1",
  row_version: 1,
  cells: {
    "evidence.title": { value: "Investigation screenshot" },
    "evidence.lifecycle_state": { value: "available" },
    "evidence.upload_state": { value: "available" },
  },
} as unknown as WorkbookQueryRow;
const otherRow = { ...row, record_id: "evidence-2" };
function deferred() {
  let resolve!: (outcome: EvidenceHandleOutcome) => void;
  const promise = new Promise<EvidenceHandleOutcome>((accept) => {
    resolve = accept;
  });
  return { promise, resolve };
}
const accepted = (suffix: string): EvidenceHandleOutcome => ({
  kind: "accepted",
  value: {
    href: `/api/v1/evidence-handles/${suffix}`,
    filename: "evidence.txt",
    previewKind: "text_inline",
  },
});
const rejected: EvidenceHandleOutcome = {
  kind: "rejected",
  failure: { kind: "terminal", message: "private_payload" },
};
function defaults() {
  return {
    mutationCommands: { issueHandle: vi.fn() },
    onRefresh: vi.fn(),
    ownerBindings: ["evidence_lifecycle"] as const,
    resetKey: "surface-1",
    rows: [row, otherRow],
    subjectRecordId: row.record_id,
    canRead: true,
    attachDisabledReason: null,
    density: "default" as const,
    onInspect: vi.fn(),
    onRestoreFocus: vi.fn(),
  };
}
function Harness(props: Parameters<typeof useEvidenceWorkbookBindings>[0]) {
  const bindings = useEvidenceWorkbookBindings(props);
  const regions = bindings.inspectorRegions(props.rows[0] ?? row);
  return (
    <>
      {props.rows.map((record) => (
        <div key={record.record_id}>{bindings.renderRowActions(record)}</div>
      ))}
      {regions ? (
        <WorkbookInspectorPanelContent model={inspectorPanel(...regions)} />
      ) : null}
      {bindings.overlay}
      {bindings.announcements}
    </>
  );
}
function clickPreview(id = row.record_id) {
  fireEvent.click(screen.getByTestId(evidencePreviewButtonTestId(id)));
}
function clickDownload(id = row.record_id) {
  fireEvent.click(screen.getByTestId(evidenceDownloadButtonTestId(id)));
}
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.useRealTimers();
});

describe("Evidence workbook bindings", () => {
  it("rejects an alternate port's external handle before rendering a preview", async () => {
    const anchorClick = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(() => undefined);
    for (const href of [
      "https://object-store.example.test/private-object",
      "/api/v1/object-blobs/private-object",
      "/api/v1/evidence-handles/%2fprivate-object",
    ]) {
      const props = defaults();
      props.mutationCommands.issueHandle.mockResolvedValue({
        kind: "accepted",
        value: { href, filename: "private.txt", previewKind: "text_inline" },
      });
      render(<Harness {...props} />);
      clickPreview();
      await act(async () => undefined);
      expect(
        screen.getByTestId(evidenceAccessMessageTestId(row.record_id))
          .textContent,
      ).toBe("Preview unavailable");
      expect(
        screen.queryByTestId(evidencePreviewFrameTestId(row.record_id)),
      ).toBeNull();
      clickDownload();
      await act(async () => undefined);
      expect(
        screen.getByTestId(evidenceAccessMessageTestId(row.record_id))
          .textContent,
      ).toBe("Download unavailable");
      expect(props.mutationCommands.issueHandle).toHaveBeenCalledTimes(2);
      expect(anchorClick).not.toHaveBeenCalled();
      cleanup();
    }
  });

  it("ignores duplicate pending activation and fences a superseded Preview", async () => {
    const oldPreview = deferred();
    const newDownload = deferred();
    const anchorClick = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(() => undefined);
    const props = defaults();
    props.mutationCommands.issueHandle
      .mockReturnValueOnce(oldPreview.promise)
      .mockReturnValueOnce(newDownload.promise);
    render(<Harness {...props} />);
    clickPreview();
    clickPreview();
    expect(props.mutationCommands.issueHandle).toHaveBeenCalledTimes(1);
    expect(
      screen
        .getByTestId(evidencePreviewButtonTestId(row.record_id))
        .getAttribute("aria-busy"),
    ).toBe("true");
    clickDownload();
    expect(props.mutationCommands.issueHandle).toHaveBeenCalledTimes(2);
    expect(screen.queryByTestId(evidencePreviewPanelTestId())).toBeNull();
    await act(async () => oldPreview.resolve(accepted("superseded")));
    expect(screen.queryByTestId(evidencePreviewPanelTestId())).toBeNull();
    await act(async () => newDownload.resolve(accepted("current-download")));
    expect(anchorClick).toHaveBeenCalledTimes(1);
  });

  it("does not restore focus from a disappearing Preview after focus moved elsewhere", async () => {
    const pending = deferred();
    const props = defaults();
    props.mutationCommands.issueHandle.mockReturnValue(pending.promise);
    render(<Harness {...props} />);
    clickPreview();
    const destination = screen.getByTestId(
      evidenceDownloadButtonTestId(otherRow.record_id),
    );
    destination.focus();
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(document.activeElement).toBe(destination);
    expect(props.onRestoreFocus).not.toHaveBeenCalled();
    await act(async () => pending.resolve(accepted("closed")));
    expect(document.activeElement).toBe(destination);
  });

  it("settles a stalled Preview and permits a fresh attempt despite ignored abort", async () => {
    vi.useFakeTimers();
    const stalled = deferred();
    const props = defaults();
    props.mutationCommands.issueHandle
      .mockReturnValueOnce(stalled.promise)
      .mockResolvedValueOnce(accepted("fresh-preview"));
    render(<Harness {...props} />);
    clickPreview();
    await act(async () => vi.advanceTimersByTimeAsync(30_000));
    expect(screen.queryByTestId(evidencePreviewPanelTestId())).toBeNull();
    expect(
      screen.getByTestId(evidencePreviewButtonTestId(row.record_id))
        .textContent,
    ).toBe("Retry Preview");
    clickPreview();
    await act(async () => undefined);
    expect(props.mutationCommands.issueHandle).toHaveBeenCalledTimes(2);
    expect(
      screen
        .getByTestId(evidencePreviewFrameTestId(row.record_id))
        .getAttribute("src"),
    ).toContain("fresh-preview");
    await act(async () => stalled.resolve(accepted("obsolete-preview")));
    expect(
      screen
        .getByTestId(evidencePreviewFrameTestId(row.record_id))
        .getAttribute("src"),
    ).toContain("fresh-preview");
  });

  it("settles a stalled Download and keeps a late obsolete handle inert", async () => {
    vi.useFakeTimers();
    const anchorClick = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(() => undefined);
    const stalled = deferred();
    const props = defaults();
    props.mutationCommands.issueHandle
      .mockReturnValueOnce(stalled.promise)
      .mockResolvedValueOnce(accepted("fresh-download"));
    render(<Harness {...props} />);
    clickDownload();
    await act(async () => vi.advanceTimersByTimeAsync(30_000));
    expect(
      screen.getByTestId(evidenceDownloadButtonTestId(row.record_id))
        .textContent,
    ).toBe("Retry Download");
    clickDownload();
    await act(async () => undefined);
    expect(anchorClick).toHaveBeenCalledTimes(1);
    await act(async () => stalled.resolve(accepted("obsolete-download")));
    expect(anchorClick).toHaveBeenCalledTimes(1);
  });

  it("offers a fresh Preview after canonical transient object-store failure", async () => {
    const props = defaults();
    props.mutationCommands.issueHandle
      .mockResolvedValueOnce({
        kind: "rejected",
        failure: classifyWorkbookOperationFailure(
          {
            code: "object_store_unavailable",
            status: 503,
            retryable: true,
            request_id: "request-1",
            message: "private",
            details: { reason_code: "endpoint_unreachable" },
          },
          "issueEvidencePreviewHandle",
        ),
      })
      .mockResolvedValueOnce(accepted("fresh-transient"));
    render(<Harness {...props} />);
    clickPreview();
    await act(async () => undefined);
    expect(
      screen.getByTestId(evidencePreviewButtonTestId(row.record_id))
        .textContent,
    ).toBe("Retry Preview");
    clickPreview();
    await act(async () => undefined);
    expect(
      screen
        .getByTestId(evidencePreviewFrameTestId(row.record_id))
        .getAttribute("src"),
    ).toContain("fresh-transient");
    expect(screen.queryByText("private")).toBeNull();
  });

  it("keeps the latest preview intent and does not claim loaded bytes on issuance", async () => {
    const first = deferred();
    const second = deferred();
    const props = defaults();
    props.mutationCommands.issueHandle
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise);
    render(
      <Harness {...props} attachDisabledReason="This incident is closed." />,
    );
    expect(
      (
        screen.getByTestId(
          evidenceAttachFileInputTestId(row.record_id),
        ) as HTMLInputElement
      ).disabled,
    ).toBe(true);
    clickPreview();
    clickPreview(otherRow.record_id);
    expect(
      screen.getByTestId(evidenceAccessMessageTestId(row.record_id))
        .textContent,
    ).toBe("Available");
    await act(async () => second.resolve(accepted("newer")));
    expect(screen.queryByText("Preview loaded inline.")).toBeNull();
    expect(
      screen
        .getByTestId(evidencePreviewFrameTestId(otherRow.record_id))
        .getAttribute("src"),
    ).toContain("newer");
    await act(async () => first.resolve(accepted("obsolete")));
    expect(
      screen
        .getByTestId(evidencePreviewFrameTestId(otherRow.record_id))
        .getAttribute("src"),
    ).toContain("newer");
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByTestId(evidencePreviewPanelTestId())).toBeNull();
    expect(props.onRestoreFocus).toHaveBeenCalledWith(otherRow.record_id);
  });

  it("discards pending preview completions after close retarget replacement deletion surface or access changes", async () => {
    const changes: Array<
      (props: ComponentProps<typeof Harness>) => ComponentProps<typeof Harness>
    > = [
      (props) => ({ ...props, subjectRecordId: otherRow.record_id }),
      (props) => ({ ...props, rows: [{ ...row, row_version: 2 }, otherRow] }),
      (props) => ({ ...props, rows: [otherRow] }),
      (props) => ({ ...props, resetKey: "surface-2" }),
      (props) => ({ ...props, canRead: false }),
    ];
    for (const change of [null, ...changes]) {
      const pending = deferred();
      const props = defaults();
      props.mutationCommands.issueHandle.mockReturnValue(pending.promise);
      const view = render(<Harness {...props} />);
      clickPreview();
      expect(screen.getByTestId(evidencePreviewPanelTestId())).toBeTruthy();
      if (change === null)
        fireEvent.click(screen.getByRole("button", { name: "Close" }));
      else view.rerender(<Harness {...change(props)} />);
      await act(async () => pending.resolve(accepted("obsolete")));
      expect(screen.queryByTestId(evidencePreviewPanelTestId())).toBeNull();
      expect(screen.queryByText("Preview opened.")).toBeNull();
      cleanup();
    }
  });

  it("orders record feedback and download effects and discards completions after unmount or access loss", async () => {
    const anchorClick = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(() => undefined);
    const older = deferred();
    const newer = deferred();
    const props = defaults();
    props.mutationCommands.issueHandle
      .mockReturnValueOnce(older.promise)
      .mockReturnValueOnce(newer.promise);
    const view = render(<Harness {...props} />);
    clickDownload();
    clickDownload();
    clickPreview();
    expect(props.mutationCommands.issueHandle).toHaveBeenCalledTimes(2);
    await act(async () => newer.resolve(accepted("preview")));
    expect(anchorClick).toHaveBeenCalledTimes(0);
    expect(
      screen.getByTestId(evidenceAccessMessageTestId(row.record_id))
        .textContent,
    ).toBe("Preview open");
    await act(async () => older.resolve(accepted("obsolete")));
    expect(anchorClick).toHaveBeenCalledTimes(0);
    view.unmount();
    const download = deferred();
    const denied = deferred();
    const secured = defaults();
    secured.mutationCommands.issueHandle
      .mockReturnValueOnce(download.promise)
      .mockReturnValueOnce(denied.promise);
    render(<Harness {...secured} />);
    clickDownload();
    clickPreview();
    await act(async () =>
      denied.resolve({
        kind: "rejected",
        failure: { kind: "authorization_lost", message: "private" },
      }),
    );
    await act(async () => download.resolve(accepted("revoked")));
    expect(anchorClick).toHaveBeenCalledTimes(0);
    expect(screen.queryByTestId(evidencePreviewPanelTestId())).toBeNull();
    expect(secured.onRefresh).toHaveBeenCalledTimes(1);
    expect(
      (
        screen.getByTestId(
          evidenceDownloadButtonTestId(row.record_id),
        ) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    cleanup();
    const retargetedDownload = deferred();
    const retargeted = defaults();
    retargeted.mutationCommands.issueHandle.mockReturnValue(
      retargetedDownload.promise,
    );
    const retargetedView = render(<Harness {...retargeted} />);
    clickDownload();
    retargetedView.rerender(
      <Harness {...retargeted} subjectRecordId={otherRow.record_id} />,
    );
    await act(async () => retargetedDownload.resolve(accepted("retargeted")));
    expect(anchorClick).toHaveBeenCalledTimes(0);
    expect(
      screen.getByTestId(evidenceAccessMessageTestId(row.record_id))
        .textContent,
    ).toBe("Available");
    cleanup();
    const invalidatedDownload = deferred();
    const invalidated = defaults();
    invalidated.mutationCommands.issueHandle.mockReturnValue(
      invalidatedDownload.promise,
    );
    const invalidatedView = render(<Harness {...invalidated} />);
    clickDownload();
    invalidatedView.rerender(
      <Harness
        {...invalidated}
        rows={[
          {
            ...row,
            cells: {
              ...row.cells,
              "evidence.upload_state": {
                ...row.cells["evidence.upload_state"],
                value: "failed",
              },
            },
          },
          otherRow,
        ]}
      />,
    );
    await act(async () =>
      invalidatedDownload.resolve(accepted("invalidated-blob")),
    );
    expect(anchorClick).toHaveBeenCalledTimes(0);
    expect(
      screen.getByTestId(evidenceAccessMessageTestId(row.record_id))
        .textContent,
    ).toBe("Inconsistent");
  });

  it("shares safe feedback across distinct row and inspector views and announces each outcome once", async () => {
    const props = defaults();
    props.mutationCommands.issueHandle.mockResolvedValue(rejected);
    render(<Harness {...props} />);
    clickPreview();
    await act(async () => undefined);
    expect(screen.getAllByRole("alert")).toHaveLength(1);
    expect(screen.getByRole("alert").textContent).toContain(
      "Investigation screenshot:",
    );
    clickPreview();
    expect(props.mutationCommands.issueHandle).toHaveBeenCalledTimes(1);
    expect(screen.queryByText("private_payload")).toBeNull();
    expect(screen.getByText("Evidence information")).not.toBeNull();
    expect(
      screen.getByRole("region", { name: "Evidence attachment and recovery" }),
    ).not.toBeNull();
    expect(
      screen
        .getByTestId(evidenceAccessMessageTestId(row.record_id))
        .getAttribute("aria-label"),
    ).toContain("Inspect evidence details");
    expect(
      screen.getByTestId(
        evidenceAccessMessageTestId(row.record_id, "inspector"),
      ).textContent,
    ).toContain("could not");
    fireEvent.click(
      screen.getByTestId(evidenceAccessMessageTestId(row.record_id)),
    );
    expect(props.onInspect).toHaveBeenCalledWith(row.record_id);
    expect(
      screen.getByTestId(
        evidenceAttachFileInputTestId(row.record_id, "inspector"),
      ),
    ).toBeTruthy();
  });

  it("delegates file admission from both presentations to the retained owner", () => {
    const owner = new WorkbookEvidenceAttachmentOwner(
      "incident",
      { create: () => "txn" },
      ownerAuthorityPortFake({ read: async () => null }),
      {
        coordinate: async () => ({ kind: "settled", minimumRowVersion: 0 }),
        accepted: () => {},
        refresh: async () => {},
      },
    );
    const begin = vi
      .spyOn(owner, "begin")
      .mockReturnValue("Choose one file at a time.");
    const props = defaults();
    render(
      <EvidenceAttachmentContext.Provider value={owner}>
        <Harness {...props} />
      </EvidenceAttachmentContext.Provider>,
    );
    const files = [new File(["one"], "one.txt"), new File(["two"], "two.txt")];
    for (const context of ["row", "inspector"] as const) {
      fireEvent.click(
        screen.getByTestId(
          evidenceAttachFileInputTestId(row.record_id, context),
        ),
      );
      fireEvent.change(
        screen.getByTestId(
          evidenceAttachFileInputTestId(row.record_id, context),
        ),
        { target: { files } },
      );
    }
    expect(begin).toHaveBeenCalledTimes(2);
    const attachment = screen.getByRole("region", {
      name: "File attachment for Investigation screenshot",
    });
    fireEvent.drop(attachment, { dataTransfer: { files } });
    fireEvent.paste(attachment, { clipboardData: { files } });
    expect(begin).toHaveBeenCalledTimes(4);
    expect(begin).toHaveBeenLastCalledWith(row, files);
    expect(owner.getSnapshot()).toEqual([]);
    expect(props.mutationCommands.issueHandle).not.toHaveBeenCalled();
    expect(screen.getByText("Choose one file at a time.")).toBeTruthy();
  });
});
