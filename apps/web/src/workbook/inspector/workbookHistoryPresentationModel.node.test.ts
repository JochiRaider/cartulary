import { describe, expect, it } from "vitest";
import { historyDiffFixture } from "../../testing/workbookHistoryTestSupport";
import {
  workbookHistoryEventPresentation,
  workbookHistoryLinkLabels,
  workbookHistoryPendingTechnicalFields,
  workbookHistoryRollbackLabel,
} from "./workbookHistoryPresentationModel";

describe("workbook history presentation model", () => {
  it("shows source attribution and keeps technical references ordered", () => {
    const item = {
      actor_user_id: "40000000-0000-4000-8000-000000000001",
      available_rollback_actions: ["history_entry" as const],
      change_set_id: "change-set-1",
      committed_at: "2026-08-30T20:00:00Z",
      diff_summary: historyDiffFixture("Changed title"),
      history_entry_ref: "entry-1",
      history_item_ref: "history-1",
      operation: "patch",
      reversible: true,
      revision_no: 4,
    };

    expect(workbookHistoryEventPresentation(item)).toMatchObject({
      binding: {
        actorId: item.actor_user_id,
        changeSetId: "change-set-1",
        operation: "patch",
        revision: 4,
      },
      committedAt: "2026-08-30T20:00:00Z",
      key: "history-1",
      operationContext: null,
      actorLabel: `Identifier ${item.actor_user_id}`,
      summary: "Raw activity text updated",
      technicalFields: [
        { label: "Actor ID", value: item.actor_user_id },
        { label: "Source operation", value: "patch" },
        { label: "History reference", value: "history-1" },
        { label: "Change set ID", value: "change-set-1" },
        { label: "History entry", value: "entry-1" },
        { label: "Revision", value: "4" },
      ],
    });
    expect(
      workbookHistoryEventPresentation({
        ...item,
        source_actor_id: "source-person",
      }).actorLabel,
    ).toBe("Identifier source-person");
    expect(
      workbookHistoryEventPresentation(item, "Alex Analyst").actorLabel,
    ).toBe("Alex Analyst");
    const unit = item.diff_summary.units[0];
    const present = (value: string) => ({ state: "present" as const, value });
    const absent = { state: "absent" as const };
    const describeUnit = (changes: Partial<typeof unit>) =>
      workbookHistoryEventPresentation({
        ...item,
        diff_summary: {
          ...item.diff_summary,
          summary: "Untrusted display text",
          units: [{ ...unit, ...changes }],
        },
      }).summary;
    for (const [type, label] of [
      ["references_artifact", "Artifact reference"],
      ["references_indicator", "Indicator reference"],
      ["references_record", "Record reference"],
      ["unknown_type", "Link"],
    ] as const) {
      const link = {
        field_key: "link.link_type",
        before: absent,
        after: present(type),
      };
      expect(
        describeUnit({
          kind: "link",
          operation: "add",
          changes: [...unit.changes, link],
        }),
      ).toBe(`${label} added`);
      expect(
        describeUnit({
          kind: "link",
          operation: "remove",
          changes: [{ ...link, before: link.after, after: absent }],
        }),
      ).toBe(`${label} removed`);
    }
    const reference = (
      ref: string,
      source: string,
      destination: string,
      operation: "add" | "remove" = "add",
    ) => {
      const change = (field_key: string, value: string) => ({
        field_key,
        before: operation === "remove" ? present(value) : absent,
        after: operation === "add" ? present(value) : absent,
      });
      return {
        ...item,
        history_item_ref: ref,
        diff_summary: {
          ...item.diff_summary,
          summary: "Untrusted artifact name",
          units: [
            {
              ...unit,
              kind: "link" as const,
              operation,
              changes: [
                change("link.link_type", "references_artifact"),
                change("link.field_key", "timeline.raw_activity_text"),
                change("link.src_record_id", source),
                change("link.dst_record_id", destination),
              ],
            },
          ] as const,
        },
      };
    };
    const first = reference("first", "row", "alpha");
    const items = [first, reference("second", "row", "beta")];
    const labels = workbookHistoryLinkLabels({ record_id: "row", items });
    expect([...labels]).toEqual([
      ["first", "Destination 1"],
      ["second", "Destination 2"],
    ]);
    const older = reference("older", "row", "alpha", "remove");
    const extended = workbookHistoryLinkLabels({
      record_id: "row",
      items: [
        ...items,
        item,
        older,
        reference("incoming", "gamma", "row"),
        reference("incomplete", "row", ""),
        reference("unrelated", "other", "beta"),
      ],
    });
    expect([...extended]).toEqual([
      ...labels,
      ["older", "Destination 1"],
      ["incoming", "Source 1"],
    ]);
    expect(
      workbookHistoryEventPresentation(older, undefined, extended.get("older"))
        .summary,
    ).toBe("Artifact reference removed in Raw activity text · Destination 1");
    expect(
      describeUnit({ kind: "evidence_association", operation: "add" }),
    ).toBe("Evidence association added");
    expect(
      describeUnit({
        kind: "mention",
        changes: [
          {
            field_key: "mention.entity_type",
            before: present("identity"),
            after: present("identity"),
          },
          {
            field_key: "mention.resolution_status",
            before: present("unresolved"),
            after: present("resolved"),
          },
        ],
      }),
    ).toBe("Identity mention resolved");
    expect(
      describeUnit({
        kind: "capture_state",
        changes: [
          {
            field_key: "timeline.capture_state",
            before: present("enriched"),
            after: present("reviewed"),
          },
        ],
      }),
    ).toBe("Capture state changed to reviewed");
    expect(
      describeUnit({
        kind: "tag",
        operation: "add",
        changes: [
          { field_key: "tag.tag_name", before: absent, after: present("VPN") },
        ],
      }),
    ).toBe("Tag “VPN” added");
    for (const [operation, context] of [
      ["rollback_entry", "Reversed"],
      ["row_restore", "Row fields restored"],
    ] as const) {
      expect(
        workbookHistoryEventPresentation({ ...item, operation })
          .operationContext,
      ).toBe(context);
    }
  });

  it("shares rollback labels and pending field order", () => {
    expect(workbookHistoryRollbackLabel("history_entry")).toBe(
      "Reverse history entry",
    );
    expect(workbookHistoryRollbackLabel("change_set")).toBe(
      "Reverse change set",
    );
    expect(workbookHistoryRollbackLabel("row_restore")).toBe(
      "Restore row fields",
    );
    expect(
      workbookHistoryPendingTechnicalFields({
        recordId: "record-1",
        rowVersion: null,
      }),
    ).toEqual([
      { label: "Record ID", value: "record-1" },
      { label: "Row version", value: "unknown" },
    ]);
  });
});
