import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import {
  isRecordReferenceField,
  type ViewContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import {
  type CSSProperties,
  type FocusEventHandler,
  type ReactNode,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import {
  Button,
  DisclosureSummary,
  IconButton,
} from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { workbookTypography } from "../components/workbookFormStyles";
import { genericCellLabelForField } from "../models/genericWorkbookModel";
import { useWorkbookWorkbench } from "../navigation/WorkbookWorkbenchContext";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import { revealWorkbookInspectorTarget } from "./presentation/workbookInspectorFieldReveal";
import {
  inspectorRelatedRecords,
  WorkbookInspectorRelatedRecordOpen,
} from "./WorkbookInspectorRelatedRecordOpen";

// These are system-produced metadata, unlike source-derived sort timestamps.
const systemTimestampMetadata: Readonly<Record<string, string>> = {
  "timeline.recorded_at": "timeline-recorded-at",
  "timeline.edited_at": "timeline-edited-at",
  "evidence.edited_at": "evidence-inspector-edited-at",
  "decision.updated_at": "decision-inspector-updated-at",
};

type FieldPresentation = {
  readonly controls: ReactNode;
  readonly attachment: ReactNode;
  /**
   * The field's attached editor. It takes the value's place in the row and
   * receives the accepted value to show beside an unsaved change.
   */
  readonly editor?: ((accepted: ReactNode) => ReactNode) | undefined;
};
/** Reads only accepted values. Optional presentation slots do not own editing state. */
export function WorkbookInspectorSavedDetails({
  contract,
  row,
  fields,
  describedBy,
  onFieldElement,
  onFocusCapture,
}: {
  readonly contract: ViewContract;
  readonly row: WorkbookQueryRow;
  readonly fields?: ReadonlyMap<string, FieldPresentation>;
  readonly describedBy?: string | undefined;
  readonly onFieldElement?:
    | ((fieldKey: string, element: HTMLElement | null) => void)
    | undefined;
  readonly onFocusCapture?: FocusEventHandler<HTMLElement> | undefined;
}) {
  const workbench = useWorkbookWorkbench();
  const elements = useRef(new Map<string, HTMLElement>());
  const [fullField, setFullField] = useState<{
    recordId: string;
    fieldKey: string;
  } | null>(null);
  // Which value each field was expanded for. It is kept here because a saved
  // value is drawn anew when its editor attaches, shows it or detaches.
  const [expansion, setExpansion] = useState<{
    readonly recordId: string;
    readonly values: Readonly<Record<string, string>>;
  }>({ recordId: row.record_id, values: {} });
  const request = workbench?.inspectValue;
  useLayoutEffect(() => {
    if (
      !request ||
      request.viewSchemaId !== contract.viewSchemaId ||
      request.recordId !== row.record_id
    )
      return;
    const field = elements.current.get(request.fieldKey);
    if (!field) return;
    setFullField({ recordId: row.record_id, fieldKey: request.fieldKey });
    field.focus({ preventScroll: true });
    const body = field.closest<HTMLElement>("[data-inspector-scroll-body]");
    if (body) revealWorkbookInspectorTarget(body, field);
    workbench?.acknowledgeInspectValue(request.revision);
  }, [request, contract.viewSchemaId, row.record_id, workbench]);
  return (
    <dl
      style={detailsStyle}
      aria-describedby={describedBy}
      onFocusCapture={onFocusCapture}
    >
      <style>{`
        [data-inspector-field-layout="property"] { grid-template-columns: 30% minmax(0, 1fr) fit-content(40%); }
        [data-inspector-field-layout="property"] > [data-inspector-field-actions] { grid-column: 3; grid-row: 1; }
        [data-inspector-field-layout="property"][data-inspector-field-editing] > [data-inspector-field-value] { grid-column: 2 / -1; }
        [data-inspector-field-editing] textarea { field-sizing: content; max-block-size: 24lh; }
        [data-inspector-field-layout="narrative"][data-inspector-field-editing] textarea { min-block-size: 4lh; }
        @container inspector-fields (width < ${cartularyDesignPresentation.inspector.propertyStackBelowPx}px) {
          [data-inspector-field-layout="property"] { grid-template-columns: minmax(0, 1fr) fit-content(45%); }
          [data-inspector-field-layout="property"] > dt { grid-column: 1 / -1; }
          [data-inspector-field-layout="property"] > [data-inspector-field-value] { grid-column: 1; grid-row: 2; }
          [data-inspector-field-layout="property"] > [data-inspector-field-actions] { grid-column: 2; grid-row: 2; }
          [data-inspector-field-layout="property"][data-inspector-field-editing] > [data-inspector-field-value] { grid-column: 1 / -1; grid-row: 2; }
        }
      `}</style>
      {contract.fields.map((field) => {
        const cell = row.cells[field.fieldKey];
        const value = cell?.value;
        const saved =
          !cell || value === undefined
            ? "Not loaded"
            : value === null
              ? "Not set"
              : value === ""
                ? "Empty text"
                : typeof value === "boolean"
                  ? value
                    ? "True"
                    : "False"
                  : isRecordReferenceField(field) && typeof value === "string"
                    ? // A record reference reads as its record's label, never
                      // as an identifier.
                      (cell.display_text ?? "Unavailable record")
                    : typeof value === "string" && field.readKind === "text"
                      ? value
                      : genericCellLabelForField(
                          contract.viewSchemaId,
                          field.fieldKey,
                          value,
                        );
        const kind = inspectorSavedValueKind(field);
        const property =
          inspectorFieldLayout(contract.viewSchemaId, field) === "property";
        const slots = fields?.get(field.fieldKey);
        const savedValue = (
          <SavedValue
            key={JSON.stringify([row.record_id, field.fieldKey])}
            full={
              fullField?.recordId === row.record_id &&
              fullField.fieldKey === field.fieldKey
            }
            value={saved}
            expandedValue={
              expansion.recordId === row.record_id
                ? (expansion.values[field.fieldKey] ?? null)
                : null
            }
            onExpandedValue={(expanded) =>
              setExpansion((current) => {
                const { [field.fieldKey]: _previous, ...rest } =
                  current.recordId === row.record_id ? current.values : {};
                return {
                  recordId: row.record_id,
                  values:
                    expanded === null
                      ? rest
                      : { ...rest, [field.fieldKey]: expanded },
                };
              })
            }
            raw={field.fieldKey === "timeline.raw_activity_text"}
            label={field.label}
            generatedMetadata={
              field.writeKind === "read_only"
                ? systemTimestampMetadata[field.fieldKey]
                : undefined
            }
          />
        );
        // A reference offers the open-record command beside each related
        // record it names (Core 03 REQ-03-319).
        const related = inspectorRelatedRecords(field, cell);
        return (
          <div
            key={field.fieldKey}
            ref={(element) => {
              if (element) elements.current.set(field.fieldKey, element);
              else elements.current.delete(field.fieldKey);
              onFieldElement?.(field.fieldKey, element);
            }}
            tabIndex={-1}
            data-inspector-saved-field={field.fieldKey}
            data-inspector-field-write-kind={field.writeKind}
            data-inspector-value-kind={kind}
            data-inspector-field-layout={property ? "property" : "narrative"}
            data-inspector-field-editing={slots?.editor ? "true" : undefined}
            style={{
              ...fieldStyle,
              ...(!property
                ? { gridTemplateColumns: "minmax(0, 1fr) fit-content(45%)" }
                : {}),
            }}
          >
            <dt style={labelStyle}>{field.label}</dt>
            <dd
              data-inspector-field-value
              style={{
                ...valueStyle,
                ...(!property ? { gridColumn: "1 / -1", gridRow: 2 } : {}),
              }}
            >
              {slots?.editor ? slots.editor(savedValue) : savedValue}
            </dd>
            {slots?.editor ? null : (
              <SavedFieldActions
                key={row.record_id}
                property={property}
                label={field.label}
                copyValue={typeof value === "string" ? value : undefined}
              >
                {slots?.controls}
              </SavedFieldActions>
            )}
            {related.length > 0 ? (
              <dd
                data-inspector-field-related
                style={{
                  margin: 0,
                  minInlineSize: 0,
                  gridColumn: "1 / -1",
                  display: "grid",
                  gap: "var(--ct-spacing-xs)",
                }}
              >
                {related.map((target) => (
                  <WorkbookInspectorRelatedRecordOpen
                    key={target.recordId}
                    config={contract.inspectorConfig}
                    target={target}
                  />
                ))}
              </dd>
            ) : null}
            {slots?.attachment}
          </div>
        );
      })}
    </dl>
  );
}

/**
 * Whether a field reads as a compact property row or a full-width narrative.
 * The saved value and its attached editor take the same answer.
 */
export function inspectorFieldLayout(
  viewSchemaId: string,
  field: ViewFieldContract,
): "property" | "narrative" {
  const override =
    cartularyDesignPresentation.inspector.fieldLayoutOverrides.find(
      (layout) =>
        layout.viewSchemaId === viewSchemaId &&
        layout.fieldKey === field.fieldKey,
    );
  return (
    override
      ? override.layout === "property"
      : inspectorSavedValueKind(field) === "scalar"
  )
    ? "property"
    : "narrative";
}

/** Consume semantic source metadata; never infer field meaning from its label. */
function inspectorSavedValueKind(
  field: ViewFieldContract,
): "scalar" | "narrative" | "stacked" {
  if (
    field.stringContractId === "multiline_body_v1" ||
    field.stringContractId === "reason_note_v1" ||
    field.stringContractId === "timeline_visible_text_v1"
  )
    return "narrative";
  if (
    ["text", "timestamp", "date", "number", "boolean", "enum"].includes(
      field.readKind,
    )
  )
    return "scalar";
  return "stacked";
}

function SavedFieldActions({
  property,
  label,
  copyValue,
  children,
}: {
  readonly property: boolean;
  readonly label: string;
  readonly copyValue: string | undefined;
  readonly children: ReactNode;
}) {
  const [copyMessage, setCopyMessage] = useState<string | null>(null);
  const copyFailed = () =>
    setCopyMessage("Copy failed; select the saved text to copy it.");
  return (
    <>
      <dd
        data-inspector-field-actions
        style={{
          margin: 0,
          minInlineSize: 0,
          display: "flex",
          flexWrap: "wrap",
          justifyContent: "flex-end",
          alignItems: "baseline",
          gap: "var(--ct-spacing-xs)",
          ...(!property ? { gridColumn: 2, gridRow: 1 } : {}),
        }}
      >
        {copyValue !== undefined ? (
          <IconButton
            label={`Copy ${label}`}
            onClick={() => {
              if (!navigator.clipboard) return copyFailed();
              void navigator.clipboard
                .writeText(copyValue)
                .then(() => setCopyMessage("Copied saved value"), copyFailed);
            }}
          >
            <Icon id="copy_value" />
          </IconButton>
        ) : null}
        {children}
      </dd>
      {copyMessage ? (
        <dd
          style={{
            ...workbookTypography("metadata"),
            margin: 0,
            gridColumn: "1 / -1",
          }}
        >
          <span role="status">{copyMessage}</span>
        </dd>
      ) : null}
    </>
  );
}

function SavedValue({
  value,
  label,
  generatedMetadata,
  raw,
  full,
  expandedValue,
  onExpandedValue,
}: {
  readonly full: boolean;
  readonly raw: boolean;
  readonly value: string;
  readonly expandedValue: string | null;
  readonly onExpandedValue: (value: string | null) => void;
  readonly label: string;
  readonly generatedMetadata?: string | undefined;
}) {
  const id = useId();
  const text = useRef<HTMLDivElement>(null);
  const [wrap, setWrap] = useState(true);
  const [overflow, setOverflow] = useState(false);
  const expanded = raw || full || expandedValue === value;
  const lines = cartularyDesignPresentation.inspector.narrativePreviewLines;
  useLayoutEffect(() => {
    const element = text.current;
    if (!element || element.textContent !== value) return;
    const measure = () => {
      const height = Number.parseFloat(getComputedStyle(element).lineHeight);
      setOverflow(
        Number.isFinite(height) && element.scrollHeight > height * lines + 1,
      );
    };
    measure();
    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [lines, value]);
  return (
    <>
      {value !== "" && value.trim() === "" ? (
        <span style={workbookTypography("metadata")}>Whitespace only</span>
      ) : null}
      <div
        id={id}
        data-inspector-saved-text
        ref={text}
        data-generated-metadata={generatedMetadata}
        onCopy={(event) => {
          const selection = event.currentTarget.ownerDocument.getSelection();
          if (!selection || selection.isCollapsed || selection.rangeCount !== 1)
            return;
          const range = selection.getRangeAt(0);
          if (
            !event.currentTarget.contains(range.startContainer) ||
            !event.currentTarget.contains(range.endContainer)
          )
            return;
          // Native rendered-text serialization can drop trailing newlines.
          // A range wholly within this saved value copies its exact source text.
          event.clipboardData.setData("text/plain", range.toString());
          event.preventDefault();
          event.stopPropagation();
        }}
        style={{
          whiteSpace: wrap ? "pre-wrap" : "pre",
          overflowWrap: wrap ? "anywhere" : "normal",
          display: "-webkit-box",
          WebkitBoxOrient: "vertical",
          WebkitLineClamp: expanded ? "unset" : lines,
          overflowY: expanded ? "visible" : "hidden",
          overflowX: wrap ? "hidden" : "auto",
        }}
      >
        {value}
      </div>
      {value !== "" && value.trim() === "" ? (
        <details>
          <DisclosureSummary>Inspect source whitespace</DisclosureSummary>
          <code style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
            {JSON.stringify(value)}
          </code>
        </details>
      ) : null}
      {raw ? (
        <label>
          <input
            type="checkbox"
            checked={wrap}
            onChange={(event) => setWrap(event.target.checked)}
          />
          Soft wrap
        </label>
      ) : null}
      {!raw && !full && (overflow || expanded) ? (
        <Button
          tone="secondary"
          aria-expanded={expanded}
          aria-controls={id}
          onClick={() => onExpandedValue(expanded ? null : value)}
        >
          {expanded ? "Show less" : "Show full value"} for {label}
        </Button>
      ) : null}
    </>
  );
}

const detailsStyle = {
  containerType: "inline-size",
  containerName: "inspector-fields",
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  margin: 0,
  minInlineSize: 0,
} satisfies CSSProperties;
const fieldStyle = {
  display: "grid",
  alignItems: "baseline",
  columnGap: "var(--ct-spacing-sm)",
  rowGap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
} satisfies CSSProperties;
const labelStyle = {
  ...workbookTypography("metadata"),
  color: "var(--ct-colors-ink-muted)",
  minInlineSize: 0,
  overflowWrap: "anywhere",
} satisfies CSSProperties;
const valueStyle = {
  ...workbookTypography("ui"),
  margin: 0,
  minInlineSize: 0,
} satisfies CSSProperties;
