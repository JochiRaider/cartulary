import {
  timelineDraftEvidenceFileInputTestId,
  timelineEvidenceFileInputTestId,
  timelineInspectorSectionTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { taskAuthority } from "../../../testing/taskWorkbookTestSupport";
import { ownerAuthorityPortFake } from "../../../testing/workbookAuthorizationTestSupport";
import { TimelineFileContext } from "../../features/evidence/EvidenceAttachmentContext";
import { WorkbookTimelineFileOwner } from "../../features/evidence/WorkbookTimelineFileOwner";
import { readTimelineEvidenceLinks } from "../models/timelineEvidenceLinks";
import type { WorkbookRow } from "../models/timelineRowModel";
import { TimelineEvidencePanel } from "./TimelineEvidencePanel";

const rowValues = {
  dateEnteredText: "",
  analystText: "",
  mitreStageText: "",
  deviceObjectText: "",
  ipAddressText: "",
  activityUTCText: "",
  activityLocalText: "",
  rawActivityText: "",
  activitySynopsisText: "",
  dataSourceText: "",
};

function workbookRow(recordId: string | null): WorkbookRow {
  return {
    key: recordId ?? "draft",
    recordId,
    rowVersion: recordId === null ? null : 1,
    viewSchemaId: "cartulary.view.timeline.v2",
    captureState: "rough",
    values: rowValues,
    committedValues: rowValues,
    collectionValues: {
      hostRefs: [],
      identityRefs: [],
      tags: [],
    },
    collectionDrafts: {
      hostRefs: "",
      identityRefs: "",
      tags: "",
    },
    pendingSignature: null,
    rawRow: null,
  };
}

describe("TimelineEvidencePanel", () => {
  afterEach(() => {
    cleanup();
  });

  it("does not render draft rows as row-bound inspector evidence", () => {
    render(
      <TimelineEvidencePanel
        countDisplay={{ displayCount: "0", stateKey: "empty" }}
        row={workbookRow(null)}
        onFilesSelected={vi.fn()}
      />,
    );

    expect(
      screen.queryByTestId(timelineInspectorSectionTestId("evidence")),
    ).toBeNull();
    expect(
      screen.queryByTestId(timelineDraftEvidenceFileInputTestId()),
    ).toBeNull();
  });

  it("uses row-specific file inputs for committed row evidence", () => {
    const owner = new WorkbookTimelineFileOwner(
      taskAuthority.incidentId,
      { create: () => "unused" },
      ownerAuthorityPortFake({ read: async () => taskAuthority }),
      {
        coordinate: async () => ({ kind: "settled", minimumRowVersion: 0 }),
        accepted: vi.fn(),
        refresh: async () => {},
      },
    );
    owner.setAuthority(taskAuthority);
    const selected = vi.fn();
    render(
      <TimelineFileContext value={owner}>
        <TimelineEvidencePanel
          countDisplay={{ displayCount: "1", stateKey: "available" }}
          row={workbookRow("record-1")}
          onFilesSelected={selected}
        />
      </TimelineFileContext>,
    );

    expect(
      screen.getByTestId(timelineEvidenceFileInputTestId("record-1")),
    ).toBeInstanceOf(HTMLInputElement);
    expect(
      screen.queryByTestId(timelineDraftEvidenceFileInputTestId()),
    ).toBeNull();
    const region = screen.getByRole("region", {
      name: "File attachment for this Timeline record",
    });
    const button = screen.getByRole("button", {
      name: "Attach file to this Timeline record",
    });
    const file = new File(["content"], "evidence.txt", { type: "text/plain" });
    fireEvent.click(button);
    fireEvent.change(
      screen.getByTestId(timelineEvidenceFileInputTestId("record-1")),
      { target: { files: [file] } },
    );
    fireEvent.drop(region, { dataTransfer: { files: [file] } });
    act(() => button.focus());
    fireEvent.paste(button, { clipboardData: { files: [file] } });
    expect(selected).toHaveBeenCalledTimes(3);
    for (const call of selected.mock.calls) expect(call[1]).toEqual([file]);
    act(() => owner.setAuthority({ ...taskAuthority, role: "viewer" }));
    // The command became unavailable while it held keyboard focus. It stays
    // focusable and says it is disabled, and nothing it offers acts.
    const input = screen.getByTestId(
      timelineEvidenceFileInputTestId("record-1"),
    ) as HTMLInputElement;
    const chooserOpened = vi.spyOn(input, "click");
    expect(document.activeElement).toBe(button);
    expect((button as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(button);
    expect(chooserOpened).not.toHaveBeenCalled();
    expect(button.getAttribute("aria-disabled")).toBe("true");
    fireEvent.drop(region, { dataTransfer: { files: [file] } });
    fireEvent.paste(button, { clipboardData: { files: [file] } });
    expect(selected).toHaveBeenCalledTimes(3);
    expect(input.disabled).toBe(true);
    // Once focus departs, the command is no tab stop.
    act(() => button.blur());
    expect(document.activeElement).not.toBe(button);
    expect((button as HTMLButtonElement).disabled).toBe(true);
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(
      screen.getByRole("region", { name: "Evidence information" }).textContent,
    ).toContain("Attached evidence count: 1");
  });

  it("withholds linked file actions until metadata is admitted", () => {
    const row = workbookRow("record-1");
    render(
      <TimelineEvidencePanel
        countDisplay={{ displayCount: "1", stateKey: "available" }}
        row={{
          ...row,
          rawRow: {
            record_id: "record-1",
            row_version: 1,
            view_schema_id: "cartulary.view.timeline.v2",
            cells: {
              "timeline.attached_evidence_ids": {
                value: {
                  items: [
                    {
                      item_ref: "record_ref:link-1",
                      item_kind: "record_ref",
                      display_text: "Synthetic acquisition notes",
                      linked_record_id: "evidence-1",
                    },
                  ],
                },
              },
            },
          },
        }}
        onFilesSelected={vi.fn()}
      />,
    );
    expect(screen.getByText("Linked evidence: 1")).toBeTruthy();
    expect(
      screen.queryByRole("button", {
        name: /Preview.*Synthetic acquisition notes/u,
      }),
    ).toBeNull();
    expect(
      screen.queryByRole("button", {
        name: /Download.*Synthetic acquisition notes/u,
      }),
    ).toBeNull();
  });

  it("keeps collection identity and count separate from unavailable observation", () => {
    const row = workbookRow("record-1");
    expect(readTimelineEvidenceLinks(row).kind).toBe("unavailable");
    const empty = {
      ...row,
      rawRow: {
        view_schema_id: "cartulary.view.timeline.v2",
        record_id: "record-1",
        row_version: 1,
        cells: { "timeline.attached_evidence_ids": { value: { items: [] } } },
      },
    };
    expect(readTimelineEvidenceLinks(empty)).toEqual({
      kind: "empty",
      items: [],
    });
    const linked = {
      ...empty,
      rawRow: {
        ...empty.rawRow,
        cells: {
          "timeline.attached_evidence_ids": {
            value: {
              items: [
                {
                  item_ref: "record_ref:opaque-link",
                  item_kind: "record_ref",
                  display_text: "Long original title",
                  linked_record_id: "evidence-target-id",
                  view_schema_id: "cartulary.view.evidence.v1",
                },
              ],
            },
          },
        },
      },
    };
    expect(readTimelineEvidenceLinks(linked)).toEqual({
      kind: "available",
      items: [
        {
          itemRef: "record_ref:opaque-link",
          evidenceRecordId: "evidence-target-id",
          title: "Long original title",
          viewSchemaId: "cartulary.view.evidence.v1",
        },
      ],
    });
    render(
      <TimelineEvidencePanel
        countDisplay={{ displayCount: "3", stateKey: "available" }}
        row={linked}
        onFilesSelected={vi.fn()}
      />,
    );
    expect(screen.getByText(/Attached evidence count: 3/u)).toBeTruthy();
    expect(screen.getByText("Linked evidence: 1")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Preview/u })).toBeNull();
    cleanup();
    render(
      <TimelineEvidencePanel
        countDisplay={{ displayCount: "0", stateKey: "empty" }}
        row={row}
        onFilesSelected={vi.fn()}
      />,
    );
    expect(screen.getByText("Linked Evidence is unavailable.")).toBeTruthy();
    cleanup();
    render(
      <TimelineEvidencePanel
        countDisplay={{ displayCount: "0", stateKey: "empty" }}
        row={empty}
        onFilesSelected={vi.fn()}
      />,
    );
    expect(screen.getByText("No linked Evidence records.")).toBeTruthy();
  });
});
