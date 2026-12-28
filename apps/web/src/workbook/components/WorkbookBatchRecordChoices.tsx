import { useMemo, useRef, useState } from "react";
import { Button, FieldLabelText } from "../../shared/controls/controls";
import { countNoun } from "../../shared/countNoun";
import { indexPaging, ListPaging } from "../../shared/ListPaging";
import { WorkbookInspectorTechnicalDetails } from "../inspector/presentation/WorkbookInspectorFeedback";
import { timelineViewSchemaId } from "../models/workbookSurfaceRegistry";
import type { WorkbookBatchReceipt } from "../runtime/workbookBatchOperation";
import { inputStyle } from "./workbookGridControlStyles";

export type BatchReviewRecord = {
  readonly recordId: string;
  readonly label: string;
};
const pageSize = 20;
const pagingStyle = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
} as const;

/** Disposable choices over the owner's receipt, never another retained inventory. */
export function WorkbookBatchRecordChoices({
  receipt,
  onReview,
}: {
  readonly receipt: WorkbookBatchReceipt;
  readonly onReview: (record: BatchReviewRecord) => void;
}) {
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(0);
  const list = useRef<HTMLUListElement>(null);
  const records = useMemo(() => {
    const seen = new Set<string>();
    return receipt.rows.flatMap((row, index) => {
      if (seen.has(row.record_id)) return [];
      seen.add(row.record_id);
      const synopsis = row.cells["timeline.activity_synopsis_text"]?.value;
      const text =
        typeof synopsis === "string"
          ? synopsis.trim().replace(/\s+/gu, " ")
          : "";
      const label = text
        ? `${text.slice(0, 120)}${text.length > 120 ? "…" : ""}`
        : `Timeline record ${index + 1}`;
      return [{ recordId: row.record_id, label }];
    });
  }, [receipt]);
  const filtered = records.filter((record) =>
    record.label
      .toLocaleLowerCase()
      .includes(search.trim().toLocaleLowerCase()),
  );
  const last = Math.max(0, Math.ceil(filtered.length / pageSize) - 1);
  const current = Math.min(page, last);
  const choices = filtered.slice(current * pageSize, (current + 1) * pageSize);
  if (
    receipt.viewSchemaId !== timelineViewSchemaId ||
    !receipt.changeSetId ||
    !records.length
  )
    return null;
  return (
    <section
      aria-label="Returned Timeline records"
      style={{ display: "grid", gap: "var(--ct-spacing-sm)", minInlineSize: 0 }}
    >
      <h3>Review an affected record</h3>
      <p>
        These labels describe records returned when the batch completed. History
        shows current state. The change may also affect other records.
      </p>
      <label>
        <FieldLabelText>Find a returned record</FieldLabelText>
        <input
          value={search}
          onChange={(event) => {
            setSearch(event.target.value);
            setPage(0);
          }}
          style={{
            ...inputStyle,
            inlineSize: "100%",
            minInlineSize: 0,
            boxSizing: "border-box",
          }}
        />
      </label>
      <p role="status">
        {filtered.length
          ? `Showing ${current * pageSize + 1}–${current * pageSize + choices.length} of ${countNoun(filtered.length, "returned record", "returned records")}`
          : "No returned records match"}
      </p>
      <ul
        ref={list}
        aria-label="Returned records"
        tabIndex={-1}
        style={{
          margin: 0,
          paddingInlineStart: "var(--ct-spacing-lg)",
          overflowWrap: "anywhere",
        }}
      >
        {choices.map((record) => (
          <li
            key={record.recordId}
            style={{ marginBlockEnd: "var(--ct-spacing-sm)" }}
          >
            <span>{record.label}</span>{" "}
            <Button
              tone="secondary"
              aria-label={`Review this change: ${record.label}`}
              onClick={() => onReview(record)}
            >
              Review this change
            </Button>
            <WorkbookInspectorTechnicalDetails
              fields={[{ label: "Record ID", value: record.recordId }]}
            />
          </li>
        ))}
      </ul>
      <ListPaging
        {...indexPaging({ go: setPage, page: current, pageCount: last + 1 })}
        focusList={() => list.current?.focus()}
        label="Returned record pages"
        style={pagingStyle}
      />
    </section>
  );
}
