import { bindGridEditorControlReveal } from "@cartulary/grid-adapter";
import {
  cartularyTypeRoleStyle,
  draftTimelineCollectionInputTestId,
  gridCellEditorControlClassName,
  relationshipItemsTestId,
  relationshipOverflowButtonTestId,
  timelineCollectionInputTestId,
} from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type KeyboardEvent,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  useSyncExternalStore,
} from "react";
import {
  Chip,
  FieldGroup,
  fieldFillStyle,
  InformationChip,
  TextField,
} from "../../../shared/controls/controls";
import {
  WorkbookRelationshipChip,
  workbookRelationshipChipBaseStyle,
} from "../../components/WorkbookRelationshipChip";
import { listenForWorkbookUserIntent } from "../../components/workbookUserIntent";
import { WorkbookExplicitPatchRecovery } from "../../inspector/WorkbookExplicitPatchRecovery";
import { useWorkbookInspectorReadingPositionOwner } from "../../layout/workbookInspectorReadingPosition";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import { projectTimelineCollectionPresentation } from "../models/timelineCollectionPresentation";
import {
  type CollectionFieldKey,
  hasCollectionDraft,
  inputFocusKey,
  type TimelineCollectionBinding,
} from "../models/timelineFieldRegistry";
import { buildTagRemovalChange } from "../models/timelineMutationIntents";
import {
  normalizeTimelineFullRow,
  readTimelineTagItems,
  type TimelineCollectionTarget,
  timelineCellEditorName,
} from "../models/timelineRowModel";
import type { TimelineInspectorDetailsOwner } from "./TimelineInspectorDetails";
import type {
  RegisterTimelineInput,
  TimelineCollectionKeyDown,
  TimelineCollectionPlacement,
  TimelineCollectionSave,
  TimelineEntityIndex,
} from "./TimelineWorkbookRendererTypes";
import { emptyInspectorRelationshipStyle } from "./TimelineWorkbookStyles";

type TimelineCollectionCellProps = {
  readonly editorDraftRegistry: TimelineEditorDraftRegistry;
  readonly binding: TimelineCollectionBinding;
  readonly entityIndex: TimelineEntityIndex;
  readonly focusTargetRef?:
    | ((element: HTMLInputElement | null) => void)
    | undefined;
  readonly handleCollectionKeyDown: TimelineCollectionKeyDown;
  readonly handleSelectRow: (recordId: string) => void;
  readonly handleInspectCollection: (
    recordId: string,
    fieldKey: CollectionFieldKey,
    itemRef: string,
  ) => void;
  readonly label: string;
  readonly isInspectionControlTarget: (target: EventTarget | null) => boolean;
  readonly queueCollectionSave: TimelineCollectionSave;
  readonly readOnly: boolean;
  readonly tagRemovalOwner?: TimelineInspectorDetailsOwner | undefined;
  readonly registerInput: RegisterTimelineInput;
  readonly registerTrigger: (
    recordId: string,
    fieldKey: string,
    itemRef: string | null,
    element: HTMLElement | null,
  ) => void;
  readonly rememberReturnFocus: (
    recordId: string,
    fieldKey: string,
    itemRef: string | null,
  ) => void;
  readonly registerCollectionItem: (
    recordId: string,
    fieldKey: string,
    itemRef: string,
    element: HTMLElement | null,
  ) => void;
  readonly updateTimelineSurfaceFocusAnchor: (
    recordId: string | null,
    fieldKey: string,
  ) => void;
} & TimelineCollectionPlacement;

export function TimelineCollectionCell(props: TimelineCollectionCellProps) {
  const { binding, label, row, surface } = props;
  const readingPosition = useWorkbookInspectorReadingPositionOwner();
  const cellRef = useRef<HTMLFieldSetElement>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const controls = useRef(new Map<string, HTMLButtonElement>());
  const suppressInspectionBlur = useRef(false);
  const composing = useRef(false);
  const focusOnActivation = useRef(false);
  const removalFocus = useRef<{
    recordId: string;
    itemRef: string;
    source: HTMLButtonElement;
    order: readonly string[];
    acknowledged: boolean;
  } | null>(null);
  const removalControls = useRef(new Map<string, HTMLButtonElement>());
  const cancelRemovalFocus = useCallback(() => {
    removalFocus.current = null;
  }, []);
  const patchOwner = props.tagRemovalOwner?.patches;
  const readPatchState = useMemo(() => {
    let previous: { canSubmit: boolean; blocked: boolean } | undefined;
    return () => {
      const canSubmit = patchOwner?.canSubmit() ?? false;
      const blocked = row.recordId
        ? (patchOwner?.blocksRecord(row.recordId) ?? false)
        : false;
      if (previous?.canSubmit === canSubmit && previous.blocked === blocked)
        return previous;
      previous = { canSubmit, blocked };
      return previous;
    };
  }, [patchOwner, row.recordId]);
  const patchState = useSyncExternalStore(
    patchOwner?.subscribe ?? noopSubscribe,
    readPatchState,
  );
  const registry = props.editorDraftRegistry;
  const focusKey = inputFocusKey(row.key, binding.draftKey, surface);
  useSyncExternalStore(
    useCallback(
      (listener) => registry.subscribeInput(focusKey, listener),
      [registry, focusKey],
    ),
    useCallback(
      () => registry.collectionInputSnapshot(focusKey),
      [registry, focusKey],
    ),
  );
  const retainedDraft = registry.draftValue({
    rowKey: row.key,
    field: binding.draftKey,
    surface,
  });
  const retainDraft = (value: string, newRevision = false) =>
    registry.setDraft(
      { rowKey: row.key, field: binding.draftKey, surface },
      value,
      undefined,
      newRevision,
    );
  const presentation = projectTimelineCollectionPresentation({
    binding,
    entityIndex: props.entityIndex,
    row,
  });
  const isInspector = surface === "inspector";
  const target: TimelineCollectionTarget =
    props.surface === "inspector"
      ? { surface: "inspector", recordId: props.row.recordId }
      : { surface: "grid", rowKey: row.key };
  const canRemoveTags =
    !props.readOnly &&
    (props.tagRemovalOwner === undefined || patchState.canSubmit);
  const draft =
    retainedDraft ??
    (surface === "grid" ? row.collectionDrafts[binding.draftKey] : "");
  const isInputActive = isInspector
    ? !props.readOnly
    : row.recordId === null ||
      (!props.readOnly && registry.isCollectionInputActive(focusKey));
  useLayoutEffect(() => {
    if (isInspector || !isInputActive || !inputRef.current) return;
    const reveal = bindGridEditorControlReveal(inputRef.current);
    return () => reveal?.dispose();
  }, [isInspector, isInputActive]);
  const { focusTargetRef, registerInput } = props;
  const register = useCallback(
    (element: HTMLInputElement | null) => {
      inputRef.current = element;
      focusTargetRef?.(element);
      registerInput(row.key, binding.draftKey, surface, element);
    },
    [focusTargetRef, registerInput, row.key, binding.draftKey, surface],
  );
  useLayoutEffect(
    () => () => registry.deactivateCollectionInput(focusKey),
    [registry, focusKey],
  );
  useLayoutEffect(() => {
    const input = inputRef.current;
    if (props.readOnly) {
      composing.current = false;
      suppressInspectionBlur.current = false;
      registry.deactivateCollectionInput(focusKey);
    }
    if (!isInputActive || !input || composing.current) return;
    if (input.value !== draft) input.value = draft;
    if (focusOnActivation.current && !props.readOnly) {
      focusOnActivation.current = false;
      input.focus({ preventScroll: true });
      input.setSelectionRange(input.value.length, input.value.length);
    }
    if (draft === "" && document.activeElement !== input)
      registry.deactivateCollectionInput(focusKey);
  }, [draft, isInputActive, props.readOnly, registry, focusKey]);
  const activateInput = () => {
    if (props.readOnly) return;
    focusOnActivation.current = true;
    registry.activateCollectionInput(focusKey);
  };
  const inspect = (itemRef: string, triggerRef: string | null = itemRef) => {
    if (row.recordId === null) return;
    suppressInspectionBlur.current =
      document.activeElement === inputRef.current;
    if (!isInspector)
      props.rememberReturnFocus(row.recordId, binding.fieldKey, triggerRef);
    if (inputRef.current) retainDraft(inputRef.current.value);
    props.updateTimelineSurfaceFocusAnchor(row.recordId, binding.fieldKey);
    props.handleInspectCollection(row.recordId, binding.fieldKey, itemRef);
  };
  const registerControl = (
    key: string,
    element: HTMLButtonElement | null,
    itemRef: string | null = key,
  ) => {
    if (!isInspector && row.recordId !== null)
      props.registerTrigger(row.recordId, binding.fieldKey, itemRef, element);
    if (element === null) controls.current.delete(key);
    else controls.current.set(key, element);
  };
  const navigateControl = (
    event: KeyboardEvent<HTMLButtonElement>,
    key: string,
  ) => {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    const keys = [...controls.current.keys()];
    const index = keys.indexOf(key);
    const next = keys[index + (event.key === "ArrowLeft" ? -1 : 1)];
    if (next !== undefined) {
      event.preventDefault();
      controls.current.get(next)?.focus({ preventScroll: true });
    }
    event.stopPropagation();
  };
  // A new-row cell without items is its token input alone: the input takes
  // the grid's editor box, and the field label starts where the column's text
  // does.
  const wholeCellInput =
    surface === "grid" &&
    row.recordId === null &&
    presentation.items.length === 0;
  const showSummary =
    !wholeCellInput && (!isInspector || presentation.kind === "tag");
  const tagItems =
    presentation.kind === "tag"
      ? isInspector
        ? presentation.items
        : presentation.visibleItems
      : [];
  useLayoutEffect(() => {
    const intent = removalFocus.current;
    if (!intent) return;
    if (
      !isInspector ||
      !canRemoveTags ||
      row.recordId !== intent.recordId ||
      !patchState.canSubmit
    ) {
      cancelRemovalFocus();
      return;
    }
    if (
      !intent.acknowledged ||
      tagItems.some((item) => item.itemRef === intent.itemRef)
    )
      return;
    if (
      document.activeElement !== intent.source &&
      document.activeElement !== document.body
    ) {
      cancelRemovalFocus();
      return;
    }
    // The record's other tags cannot take focus until its change has settled
    // (Design §12.2).
    if (patchState.blocked) return;
    const index = intent.order.indexOf(intent.itemRef);
    const surviving = new Set(tagItems.map((item) => item.itemRef));
    const next = intent.order
      .slice(index + 1)
      .find((itemRef) => surviving.has(itemRef));
    const previous = intent.order
      .slice(0, index)
      .reverse()
      .find((itemRef) => surviving.has(itemRef));
    const target =
      (next && removalControls.current.get(next)) ||
      (previous && removalControls.current.get(previous)) ||
      inputRef.current ||
      cellRef.current;
    cancelRemovalFocus();
    target?.focus({ preventScroll: true });
    if (target && cellRef.current?.contains(target))
      readingPosition?.revealFocus(target);
  }, [
    readingPosition,
    isInspector,
    canRemoveTags,
    row.recordId,
    tagItems,
    patchState.blocked,
    patchState.canSubmit,
    cancelRemovalFocus,
  ]);
  useLayoutEffect(() => {
    const cancelOnNewIntent = (event: Event) => {
      const intent = removalFocus.current;
      if (!intent) return;
      if (event.type === "wheel" || event.type === "touchstart") {
        cancelRemovalFocus();
        return;
      }
      if (event.target !== intent.source) {
        cancelRemovalFocus();
        return;
      }
      if (
        event instanceof globalThis.KeyboardEvent &&
        event.key !== "Enter" &&
        event.key !== " "
      )
        cancelRemovalFocus();
    };
    const stop = listenForWorkbookUserIntent(cancelOnNewIntent);
    return () => {
      cancelRemovalFocus();
      stop();
    };
  }, [cancelRemovalFocus]);
  const removeTag = (
    itemRef: string,
    displayText: string,
    source: HTMLButtonElement,
  ) => {
    const owner = props.tagRemovalOwner;
    const baseline = row.rawRow;
    if (
      !owner ||
      !baseline ||
      !row.recordId ||
      props.readOnly ||
      !owner.patches.canSubmit() ||
      owner.patches.blocksRecord(row.recordId) ||
      removalFocus.current?.itemRef === itemRef ||
      !tagItems.some((item) => item.itemRef === itemRef)
    )
      return;
    const change = buildTagRemovalChange(itemRef);
    if (!change) return;
    const capturedRecordId = row.recordId;
    const capturedRowKey = row.key;
    removalFocus.current = {
      recordId: capturedRecordId,
      itemRef,
      source,
      order: tagItems.map((item) => item.itemRef),
      acknowledged: false,
    };
    void owner.patches
      .submit(
        {
          viewSchemaId: timelineViewSchemaId,
          baseline,
          changes: [change],
          purpose: "timeline-remove-tag",
          sheetRef: owner.sheetRef,
          surfaceLabel: "Timeline",
          operationLabel: `Remove tag: ${displayText}`,
          recoveryDestination: {
            kind: "region",
            panel: "relationships",
            regionId: "mentions",
          },
        },
        [
          {
            validate: (current) =>
              current.record_id === capturedRecordId &&
              readTimelineTagItems(current).some(
                (item) => item.itemRef === itemRef,
              )
                ? null
                : {
                    kind: "stale_target",
                    message:
                      "The saved tag is no longer on this record. Review the current Tags collection.",
                  },
            acknowledged: (entry) => {
              if (!entry.receipt) return;
              if (
                removalFocus.current?.recordId === capturedRecordId &&
                removalFocus.current.itemRef === itemRef
              )
                removalFocus.current.acknowledged = true;
              owner.accepted(capturedRowKey, {
                row: normalizeTimelineFullRow(
                  entry.receipt.row,
                  "Timeline saved tag removal",
                ),
                viewSchemaId: timelineViewSchemaId,
              });
            },
          },
        ],
      )
      .then((entry) => {
        if (
          !entry ||
          entry.phase === "rejected" ||
          entry?.phase === "preparation_failed" ||
          entry?.phase === "conflict"
        )
          cancelRemovalFocus();
      });
  };
  // TimelineMentionsPanel owns the readable mention lists. Only tags and
  // retained draft cues need this contribution when authoring is unavailable.
  const reading = isInspector && props.readOnly;
  if (reading && !showSummary && draft === "") return null;
  const addLabel =
    binding.collectionKind === "tag"
      ? "Add tag"
      : `Add ${binding.entityType} mention`;
  return (
    <FieldGroup
      ref={cellRef}
      tabIndex={isInspector ? -1 : undefined}
      data-inspector-collection={isInspector ? binding.fieldKey : undefined}
      data-grid-sizing-draft={
        isInputActive || draft !== "" ? "true" : undefined
      }
      aria-label={
        reading
          ? `${label} (read-only)`
          : `${label} collection ${isInspector ? "editor" : "cell"}`
      }
      style={
        isInspector
          ? inspectorCollectionStyle
          : wholeCellInput
            ? wholeCellInputCellStyle
            : collectionCellStyle
      }
    >
      {showSummary ? (
        <div
          data-testid={
            row.recordId === null
              ? undefined
              : relationshipItemsTestId(row.recordId, binding.fieldKey, surface)
          }
          style={
            isInspector
              ? inspectorCollectionItemsStyle
              : relationshipItemsWrapStyle
          }
          onPointerDownCapture={() => {
            if (document.activeElement === inputRef.current)
              suppressInspectionBlur.current = true;
          }}
        >
          {presentation.items.length === 0 && row.recordId !== null ? (
            isInspector ? (
              <span style={emptyInspectorRelationshipStyle}>No tags.</span>
            ) : (
              <span style={emptyRelationshipStyle}>No items</span>
            )
          ) : null}
          {presentation.kind === "relationship"
            ? presentation.visibleItems.map((item) => (
                <WorkbookRelationshipChip
                  key={item.itemRef}
                  elementRef={(element) =>
                    registerControl(item.itemRef, element)
                  }
                  onKeyDown={(event) => navigateControl(event, item.itemRef)}
                  presentation={{
                    ...item.chip,
                    ...(row.recordId === null
                      ? {}
                      : { onSelect: () => inspect(item.itemRef) }),
                  }}
                />
              ))
            : tagItems.map((item) =>
                isInspector ? (
                  <InformationChip
                    key={item.itemRef}
                    role="note"
                    aria-label={`Tag: ${item.displayText}`}
                    aria-description={reading ? "Read-only" : undefined}
                    tabIndex={canRemoveTags ? undefined : -1}
                    ref={(element) => {
                      if (!canRemoveTags && row.recordId !== null)
                        props.registerCollectionItem(
                          row.recordId,
                          binding.fieldKey,
                          item.itemRef,
                          element,
                        );
                    }}
                    style={inspectorTagStyle}
                  >
                    <span style={tagLabelStyle}>{item.displayText}</span>
                    {canRemoveTags && row.recordId !== null ? (
                      <Chip
                        aria-label={`Remove tag: ${item.displayText}`}
                        disabled={patchState.blocked}
                        style={tagRemoveButtonStyle}
                        ref={(element) => {
                          if (element)
                            removalControls.current.set(item.itemRef, element);
                          else removalControls.current.delete(item.itemRef);
                          if (row.recordId !== null)
                            props.registerCollectionItem(
                              row.recordId,
                              binding.fieldKey,
                              item.itemRef,
                              element,
                            );
                        }}
                        onClick={(event) => {
                          event.stopPropagation();
                          removeTag(
                            item.itemRef,
                            item.displayText,
                            event.currentTarget,
                          );
                        }}
                        onKeyDown={(event) => {
                          if (event.key !== "Tab" && event.key !== "Escape")
                            event.stopPropagation();
                        }}
                      >
                        Remove
                      </Chip>
                    ) : null}
                  </InformationChip>
                ) : (
                  <Chip
                    key={item.itemRef}
                    aria-label={`Inspect tag: ${item.displayText}`}
                    style={tagChipStyle}
                    ref={(element) => registerControl(item.itemRef, element)}
                    onClick={(event) => {
                      event.stopPropagation();
                      inspect(item.itemRef);
                    }}
                    onKeyDown={(event) => {
                      navigateControl(event, item.itemRef);
                      if (event.key !== "Tab" && event.key !== "Escape")
                        event.stopPropagation();
                    }}
                  >
                    {item.displayText}
                  </Chip>
                ),
              )}
          {!isInspector &&
          row.recordId !== null &&
          presentation.hiddenItemCount > 0 &&
          presentation.firstHiddenItemRef !== null ? (
            <Chip
              aria-label={`Inspect ${presentation.hiddenItemCount} more ${label.toLowerCase()}`}
              data-testid={relationshipOverflowButtonTestId(
                row.recordId,
                binding.fieldKey,
              )}
              style={collectionOverflowButtonStyle}
              ref={(element) => registerControl("overflow", element, null)}
              onClick={(event) => {
                event.stopPropagation();
                if (presentation.firstHiddenItemRef !== null)
                  inspect(presentation.firstHiddenItemRef, null);
              }}
              onKeyDown={(event) => {
                navigateControl(event, "overflow");
                if (event.key !== "Tab" && event.key !== "Escape")
                  event.stopPropagation();
              }}
            >
              +{presentation.hiddenItemCount}
            </Chip>
          ) : null}
        </div>
      ) : null}
      {!isInspector &&
      row.recordId !== null &&
      !props.readOnly &&
      !isInputActive ? (
        <Chip
          style={collectionOverflowButtonStyle}
          aria-label={`Add ${label.toLowerCase()} token`}
          onClick={(event) => {
            event.stopPropagation();
            activateInput();
          }}
          onKeyDown={(event) => {
            if (event.key === "F2") {
              event.preventDefault();
              activateInput();
            }
            if (event.key !== "Tab" && event.key !== "Escape")
              event.stopPropagation();
          }}
        >
          Add
        </Chip>
      ) : null}
      {!isInputActive && draft !== "" ? (
        <span
          style={emptyRelationshipStyle}
          role="note"
          aria-label={`${label}, unsaved draft`}
        >
          {reading ? "Unsaved draft kept" : "Draft"}
        </span>
      ) : null}
      {isInputActive ? (
        <TextField
          aria-label={
            isInspector
              ? `${addLabel} for ${row.values.activitySynopsisText.trim() || "the selected Timeline record"}`
              : timelineCellEditorName(label, row)
          }
          data-testid={
            row.recordId === null
              ? draftTimelineCollectionInputTestId(binding.fieldKey)
              : timelineCollectionInputTestId(
                  row.recordId,
                  binding.fieldKey,
                  surface,
                )
          }
          key={focusKey}
          ref={register}
          readOnly={props.readOnly}
          className={
            wholeCellInput ? gridCellEditorControlClassName() : undefined
          }
          // In the grid the input takes its box from the cell (Design
          // §12.1); in the inspector it is a field of the layer.
          {...(isInspector
            ? ({ box: "field", style: fieldFillStyle } as const)
            : ({
                box: "content",
                style: wholeCellInput ? undefined : collectionCellInputStyle,
              } as const))}
          defaultValue={draft}
          onCompositionStart={(event) => {
            composing.current = true;
            if (!props.readOnly) retainDraft(event.currentTarget.value, true);
          }}
          onCompositionEnd={(event) => {
            composing.current = false;
            if (!props.readOnly) retainDraft(event.currentTarget.value);
          }}
          onInput={(event) => {
            if (!props.readOnly) {
              retainDraft(event.currentTarget.value, true);
            }
          }}
          onBlur={(event) => {
            if (props.readOnly || composing.current) return;
            const inspecting =
              suppressInspectionBlur.current ||
              props.isInspectionControlTarget(event.relatedTarget) ||
              (event.relatedTarget instanceof Element &&
                event.relatedTarget.closest(
                  '[data-grid-editor-external-action="true"]',
                ) !== null) ||
              (event.relatedTarget instanceof Node &&
                cellRef.current?.contains(event.relatedTarget));
            suppressInspectionBlur.current = false;
            if (inspecting) {
              retainDraft(event.currentTarget.value);
              return;
            }
            props.queueCollectionSave(
              target,
              binding.fieldKey,
              binding.draftKey,
              event.currentTarget.value,
            );
            if (
              !hasCollectionDraft(binding.fieldKey, event.currentTarget.value)
            )
              registry.deactivateCollectionInput(focusKey);
          }}
          onFocus={() => {
            if (!isInspector) registry.activateCollectionInput(focusKey);
            props.updateTimelineSurfaceFocusAnchor(
              row.recordId,
              binding.fieldKey,
            );
            if (row.recordId !== null) props.handleSelectRow(row.recordId);
          }}
          onKeyDown={(event) => {
            if (event.nativeEvent.isComposing || composing.current) {
              event.stopPropagation();
              return;
            }
            if (event.defaultPrevented) return;
            if (event.key === "Escape") {
              event.preventDefault();
              event.stopPropagation();
              if (!props.readOnly) {
                event.currentTarget.value = "";
                retainDraft("", true);
                registry.deactivateCollectionInput(focusKey);
              }
              if (isInspector) cellRef.current?.focus({ preventScroll: true });
              else if (row.recordId !== null)
                props.handleCollectionKeyDown(
                  event,
                  target,
                  binding.fieldKey,
                  binding.draftKey,
                );
              return;
            }
            if (!props.readOnly)
              props.handleCollectionKeyDown(
                event,
                target,
                binding.fieldKey,
                binding.draftKey,
              );
            if (event.key !== "Tab" && event.key !== "Escape")
              event.stopPropagation();
          }}
          placeholder={
            isInspector
              ? addLabel
              : row.recordId === null
                ? label
                : `Add ${label.toLowerCase()} token`
          }
        />
      ) : null}
      {isInspector &&
      binding.fieldKey === "timeline.tags" &&
      row.recordId &&
      props.tagRemovalOwner ? (
        <WorkbookExplicitPatchRecovery
          owner={props.tagRemovalOwner.patches}
          viewSchemaId={timelineViewSchemaId}
          recordId={row.recordId}
          fieldKey="timeline.tags"
          includeInitialFailures
        />
      ) : null}
    </FieldGroup>
  );
}

const noopSubscribe = () => () => {};

const gridCellInputStyle = {
  ...cartularyTypeRoleStyle("ui"),
  boxSizing: "border-box",
  display: "block",
  minWidth: 0,
  width: "100%",
  minHeight: 0,
  minBlockSize: 0,
  border: "1px solid transparent",
  borderRadius: "var(--ct-component-text-input-rounded)",
  background: "transparent",
  padding: "var(--cartulary-grid-cell-padding)",
  color: "var(--ct-colors-ink)",
  fontSize: "var(--cartulary-grid-font-size)",
  lineHeight: "var(--cartulary-grid-line-height)",
} satisfies CSSProperties;
const relationshipItemsWrapStyle = {
  display: "flex",
  alignItems: "center",
  flex: "1 1 auto",
  flexWrap: "nowrap" as const,
  gap: "0.2rem",
  marginBottom: 0,
  maxWidth: "100%",
  minWidth: 0,
  overflow: "hidden",
  whiteSpace: "nowrap" as const,
};
const tagStyle = {
  ...workbookRelationshipChipBaseStyle,
  flex: "0 1 auto",
  minWidth: 0,
  textOverflow: "ellipsis",
};
// In a cell a chip takes its height from its line, as a mention chip does, so
// a compact row holds it and its focus ring whole.
const tagChipStyle = { ...tagStyle, paddingBlock: 0 };
// Layout only: an Inspector tag is read, not pressed, and the control layer
// paints it as an information chip.
const inspectorTagStyle = {
  ...tagStyle,
  display: "inline-flex",
  alignItems: "center",
  gap: "0.35rem",
  whiteSpace: "pre-wrap" as const,
  overflowWrap: "anywhere" as const,
};
// Layout only.
const tagRemoveButtonStyle = {
  flex: "0 0 auto",
  font: "inherit",
  padding: "0.1rem 0.45rem",
};
const tagLabelStyle = {
  flex: "1 1 auto",
  minWidth: 0,
  overflowWrap: "anywhere" as const,
  whiteSpace: "pre-wrap" as const,
};
const emptyRelationshipStyle = {
  display: "inline-block",
  minWidth: 0,
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
  color: "var(--ct-colors-ink-muted)",
  fontSize: "var(--cartulary-grid-font-size)",
  lineHeight: "var(--cartulary-grid-line-height)",
};
const collectionCellStyle = {
  position: "relative" as const,
  display: "flex",
  alignItems: "center",
  gap: "0.25rem",
  maxWidth: "100%",
  minBlockSize: 0,
  blockSize: "100%",
  fontSize: "var(--cartulary-grid-font-size)",
  lineHeight: "var(--cartulary-grid-line-height)",
  overflow: "hidden",
  whiteSpace: "nowrap" as const,
};
// The grid's editor box is laid out against the cell, not against this group.
const wholeCellInputCellStyle = {
  ...collectionCellStyle,
  position: "static" as const,
};
const collectionCellInputStyle = {
  ...gridCellInputStyle,
  flex: "1 1 4.5rem",
  minWidth: "4.25rem",
  inlineSize: "auto",
  blockSize: "100%",
  paddingBlock: 0,
  paddingInline: "0.1rem",
} satisfies CSSProperties;
// Layout only: the count is set in the row's own type size.
const collectionOverflowButtonStyle = {
  flex: "0 0 auto",
  fontFamily: "var(--ct-typography-mono-fontFamily)",
  fontSize: "inherit",
  fontWeight: 700,
  lineHeight: "inherit",
  padding: "0 var(--ct-spacing-xs)",
};

const inspectorCollectionStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
};
const inspectorCollectionItemsStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minWidth: 0,
};
