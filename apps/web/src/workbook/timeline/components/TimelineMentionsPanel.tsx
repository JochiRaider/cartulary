import {
  mentionItemTestId,
  relationshipItemsTestId,
  timelineInspectorSectionTestId,
} from "@cartulary/ui-contracts";
import {
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import {
  type CSSProperties,
  Fragment,
  type ReactNode,
  useId,
  useState,
} from "react";
import {
  WorkbookRelationshipChip,
  WorkbookRelationshipChipDetails,
} from "../../components/WorkbookRelationshipChip";
import { workbookTypography } from "../../components/workbookFormStyles";
import { WorkbookInspectorFeedbackView } from "../../inspector/presentation/WorkbookInspectorFeedback";
import { WorkbookInspectorRelatedRecordOpen } from "../../inspector/WorkbookInspectorRelatedRecordOpen";
import type { WorkbookInspectorFeedback } from "../../inspector/workbookInspectorErrorModel";
import { relationshipChipAccessibleName } from "../../models/workbookRelationshipChip";
import type { TimelineInspectorElementRegistry } from "../focus/timelineInspectorElementRegistry";
import type { CollectionFieldKey } from "../models/timelineFieldRegistry";
import {
  type InspectorMention,
  timelineRelationshipChipPresentation,
} from "../models/workbookMentionChips";
import {
  TimelineMentionActionControls,
  type TimelineMentionActions,
} from "./TimelineMentionActionControls";
import {
  emptyInspectorRelationshipStyle,
  inspectorSectionStyle,
  relationshipHeadingStyle,
} from "./TimelineWorkbookStyles";

const timeline = requireViewContract(timelineViewSchemaId);
const inspectorConfig = timeline.inspectorConfig;

type TimelineMentionsPanelProps = {
  readonly sourceRecordId: string | null;
  readonly readOnlyReason: string | null;
  readonly registerCollectionItem: TimelineInspectorElementRegistry["registerCollectionItem"];
  readonly entityIndex: Record<string, { label: string }>;
  readonly getRelationshipLabel: (
    fieldKey: InspectorMention["fieldKey"],
  ) => string;
  readonly inspectorMentions: readonly InspectorMention[];
  readonly relationshipEditors?: Readonly<
    Record<CollectionFieldKey, ReactNode>
  >;
  readonly feedback?: WorkbookInspectorFeedback | null;
  readonly registerMention: (
    sourceRecordId: string,
    itemRef: string,
    element: HTMLButtonElement | null,
  ) => void;
  readonly onSelectMention: (rowRecordId: string, itemRef: string) => void;
  readonly onFocusMention: (rowRecordId: string, itemRef: string) => boolean;
  readonly selectedMention: InspectorMention | null;
  readonly actions: TimelineMentionActions;
};
export function TimelineMentionsPanel({
  sourceRecordId,
  readOnlyReason,
  entityIndex,
  inspectorMentions,
  relationshipEditors,
  registerMention,
  registerCollectionItem,
  onSelectMention,
  onFocusMention,
  selectedMention,
  actions,
  getRelationshipLabel,
  feedback,
}: TimelineMentionsPanelProps) {
  const reasonId = useId();
  // Keep one explanation. Place it immediately before the focused group,
  // even when an earlier collection has an expanded correction form.
  const [focusedGroup, setFocusedGroup] = useState<CollectionFieldKey | null>(
    null,
  );
  const reasonBefore = (fieldKey: CollectionFieldKey) =>
    readOnlyReason !== null &&
    (focusedGroup ?? "timeline.host_refs") === fieldKey ? (
      <p id={reasonId} style={{ ...workbookTypography("ui"), margin: 0 }}>
        {readOnlyReason}
      </p>
    ) : null;
  const collectionHeading = (fieldKey: CollectionFieldKey) => (
    <h4
      data-inspector-collection-heading
      tabIndex={-1}
      ref={(element) => {
        if (sourceRecordId !== null)
          registerCollectionItem(sourceRecordId, fieldKey, null, element);
      }}
      aria-describedby={readOnlyReason !== null ? reasonId : undefined}
      onFocus={() => {
        if (readOnlyReason !== null) setFocusedGroup(fieldKey);
      }}
      onBlur={() => setFocusedGroup(null)}
      style={relationshipHeadingStyle}
    >
      {timeline.fieldMap[fieldKey]?.label ?? fieldKey}
    </h4>
  );
  const selectedDetails = selectedMention ? (
    <section
      style={inspectorSectionStyle}
      aria-label={`Selected ${getRelationshipLabel(selectedMention.fieldKey)} item`}
    >
      <details>
        <summary>Mention details</summary>
        <WorkbookRelationshipChipDetails
          presentation={timelineRelationshipChipPresentation({
            entityIndex,
            item: selectedMention,
            selected: true,
          })}
        />
      </details>
      {selectedMention.status === "resolved" &&
      selectedMention.resolvedRecordId ? (
        <WorkbookInspectorRelatedRecordOpen
          config={inspectorConfig}
          target={{
            recordId: selectedMention.resolvedRecordId,
            label:
              entityIndex[selectedMention.resolvedRecordId]?.label ??
              (selectedMention.displayText || selectedMention.rawText),
            viewSchemaId: selectedMention.targetViewSchemaId ?? null,
          }}
        />
      ) : null}
      <TimelineMentionActionControls
        key={`${selectedMention.rowRecordId}:${selectedMention.fieldKey}:${selectedMention.itemRef}`}
        actions={actions}
      />
    </section>
  ) : null;
  const renderMention = (
    item: InspectorMention,
    items: readonly InspectorMention[],
  ) => {
    const presentation = timelineRelationshipChipPresentation({
      entityIndex,
      item,
      selected: selectedMention?.itemRef === item.itemRef,
    });
    return (
      <Fragment key={`${item.rowRecordId}:${item.fieldKey}:${item.itemRef}`}>
        {item.status === "dismissed" && items[0]?.itemRef === item.itemRef ? (
          <div>
            <p style={relationshipHeadingStyle}>Dismissed in this session</p>
            <p>Observed here; use History for durable changes.</p>
          </div>
        ) : null}
        <button
          type="button"
          data-testid={mentionItemTestId(item.itemRef)}
          aria-label={relationshipChipAccessibleName(presentation)}
          aria-pressed={presentation.selected}
          ref={(element) => {
            registerMention(item.rowRecordId, item.itemRef, element);
            registerCollectionItem(
              item.rowRecordId,
              item.fieldKey,
              item.itemRef,
              element,
            );
          }}
          style={{
            ...mentionListButtonStyle,
            ...(presentation.selected ? mentionListButtonSelectedStyle : null),
          }}
          onClick={() => onSelectMention(item.rowRecordId, item.itemRef)}
          onKeyDown={(event) => {
            if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
              const index = items.findIndex(
                (candidate) => candidate.itemRef === item.itemRef,
              );
              const next = items[index + (event.key === "ArrowLeft" ? -1 : 1)];
              if (next) onFocusMention(next.rowRecordId, next.itemRef);
              event.preventDefault();
            }
            if (event.key !== "Tab" && event.key !== "Escape")
              event.stopPropagation();
          }}
        >
          {presentation.rawText !== presentation.label ? (
            <span style={mentionRawStyle}>{presentation.rawText}</span>
          ) : null}
          <span style={mentionSummaryStyle}>
            <WorkbookRelationshipChip decorative presentation={presentation} />
            <span style={workbookTypography("metadata")}>
              {presentation.state === "auto_resolved"
                ? "Automatically resolved"
                : presentation.state === "resolved"
                  ? "Resolved"
                  : presentation.state === "dismissed"
                    ? "Dismissed"
                    : "Unresolved"}
            </span>
          </span>
        </button>
        {selectedMention?.rowRecordId === item.rowRecordId &&
        selectedMention.fieldKey === item.fieldKey &&
        selectedMention.itemRef === item.itemRef
          ? selectedDetails
          : null}
        {feedback?.destination?.kind === "relationship_item" &&
        feedback.destination.fieldKey === item.fieldKey &&
        feedback.destination.itemRef === item.itemRef &&
        feedback.sourceRecordId === item.rowRecordId ? (
          <WorkbookInspectorFeedbackView feedback={feedback} />
        ) : null}
      </Fragment>
    );
  };
  return (
    <div
      data-testid={timelineInspectorSectionTestId("relationships")}
      style={inspectorSectionStyle}
    >
      {(["timeline.host_refs", "timeline.identity_refs"] as const).map(
        (fieldKey) => {
          const items = inspectorMentions.filter(
            (item) => item.fieldKey === fieldKey,
          );
          const active = items.filter((item) => item.isActiveRelationshipValue);
          const dismissed = items.filter((item) => item.status === "dismissed");
          const recordId = sourceRecordId;
          return (
            <Fragment key={fieldKey}>
              {reasonBefore(fieldKey)}
              <section
                aria-describedby={
                  readOnlyReason !== null ? reasonId : undefined
                }
                aria-label={
                  fieldKey === "timeline.host_refs"
                    ? "Host mentions"
                    : "Identity mentions"
                }
                style={mentionGroupColumnStyle}
              >
                {collectionHeading(fieldKey)}
                <div
                  data-testid={
                    recordId === null
                      ? undefined
                      : relationshipItemsTestId(recordId, fieldKey)
                  }
                  style={mentionGroupColumnStyle}
                >
                  {active.length === 0 ? (
                    <span style={emptyInspectorRelationshipStyle}>
                      {fieldKey === "timeline.host_refs"
                        ? "No active host mentions."
                        : "No active identity mentions."}
                    </span>
                  ) : null}
                  {[...active, ...dismissed].map((item) =>
                    renderMention(
                      item,
                      item.status === "dismissed" ? dismissed : active,
                    ),
                  )}
                </div>
                {relationshipEditors?.[fieldKey]}
              </section>
            </Fragment>
          );
        },
      )}
      {reasonBefore("timeline.tags")}
      {relationshipEditors?.["timeline.tags"] ? (
        <div style={mentionGroupColumnStyle}>
          {collectionHeading("timeline.tags")}
          {relationshipEditors["timeline.tags"]}
        </div>
      ) : null}
    </div>
  );
}

const mentionGroupColumnStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

const mentionListButtonStyle = {
  ...workbookTypography("ui"),
  display: "grid",
  gap: "var(--ct-spacing-xxs)",
  border: "none",
  background: "transparent",
  color: "var(--ct-colors-ink)",
  padding: "var(--ct-spacing-xs)",
  textAlign: "left",
  cursor: "pointer",
} satisfies CSSProperties;

const mentionRawStyle = {
  display: "-webkit-box",
  WebkitBoxOrient: "vertical",
  WebkitLineClamp: 2,
  overflow: "hidden",
  overflowWrap: "anywhere",
  whiteSpace: "pre-wrap",
} satisfies CSSProperties;
const mentionSummaryStyle = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs)",
  alignItems: "baseline",
  minWidth: 0,
} satisfies CSSProperties;

const mentionListButtonSelectedStyle = {
  boxShadow: "0 0 0 2px var(--ct-colors-accent)",
  outline: "2px solid transparent",
  outlineOffset: "2px",
} satisfies CSSProperties;
