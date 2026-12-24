import { useMemo } from "react";
import { WorkbookLocalDraftStore } from "../../models/WorkbookLocalDraftStore";
import { storedTextAfterEdit } from "../../models/workbookLineEndings";
import { TimelineCaptureLifecycle } from "../models/TimelineCaptureLifecycle";
import {
  type FocusFieldKey,
  inputFocusKey,
  type RowValues,
  type TimelineScalarEditorSurface,
  timelineCollectionBindings,
  timelineScalarBindings,
  timelineScalarEditorSurfaces,
} from "../models/timelineFieldRegistry";
import type { WorkbookRow } from "../models/timelineRowModel";

type TimelineScalarEditorIdentity = {
  readonly field: keyof RowValues;
  readonly rowKey: string;
  readonly surface: TimelineScalarEditorSurface;
};

type TimelineInputIdentity = {
  readonly field: FocusFieldKey;
  readonly rowKey: string;
  readonly surface: TimelineScalarEditorSurface;
};

type TimelineEditorElement = HTMLInputElement | HTMLTextAreaElement;

function isUsableEditorElement(
  element: TimelineEditorElement | undefined,
): element is TimelineEditorElement {
  if (
    element === undefined ||
    !element.isConnected ||
    element.disabled ||
    element.hidden ||
    element.closest("[hidden], [aria-hidden='true']") !== null
  ) {
    return false;
  }
  const style = window.getComputedStyle(element);
  return style.display !== "none" && style.visibility !== "hidden";
}

export type TimelineEditorDraftRegistry = ReturnType<
  typeof createTimelineEditorDraftRegistry
>;

export function createTimelineEditorDraftRegistry(
  store = new WorkbookLocalDraftStore(),
  capture = new TimelineCaptureLifecycle(store),
) {
  const { draftValues, focusKeysByRow } = store;
  const inputIdentities = new Map<string, TimelineInputIdentity>();
  const inputElements = new Map<string, TimelineEditorElement>();
  const rowListeners = new Map<string, Set<() => void>>();
  const inputListeners = new Map<string, Set<() => void>>();
  const composingRows = new Set<string>();
  const afterComposition = new Map<string, () => void>();
  let activeCollectionInputKey: string | null = null;
  const publishInput = (key: string | null) => {
    if (key !== null)
      for (const listener of inputListeners.get(key) ?? []) listener();
  };
  const activateCollectionInput = (key: string) => {
    if (activeCollectionInputKey === key) return;
    const previous = activeCollectionInputKey;
    activeCollectionInputKey = key;
    publishInput(previous);
    publishInput(key);
  };
  const deactivateCollectionInput = (key: string) => {
    if (activeCollectionInputKey !== key) return;
    activeCollectionInputKey = null;
    publishInput(key);
  };
  const publishRow = (rowKey: string) => {
    for (const listener of rowListeners.get(rowKey) ?? []) listener();
    for (const key of inputListeners.keys()) {
      if (key.startsWith(`${rowKey}:`)) publishInput(key);
    }
  };

  const rememberFocusKey = (rowKey: string, focusKey: string) => {
    const rowFocusKeys = focusKeysByRow.get(rowKey) ?? new Set<string>();
    rowFocusKeys.add(focusKey);
    focusKeysByRow.set(rowKey, rowFocusKeys);
  };

  const forgetFocusKeyIfUnused = (rowKey: string, focusKey: string) => {
    if (draftValues.has(focusKey) || inputElements.has(focusKey)) {
      return;
    }
    const rowFocusKeys = focusKeysByRow.get(rowKey);
    rowFocusKeys?.delete(focusKey);
    if (rowFocusKeys?.size === 0) focusKeysByRow.delete(rowKey);
  };

  const clearRow = (rowKey: string) => {
    for (const focusKey of focusKeysByRow.get(rowKey) ?? []) {
      store.remove(focusKey);
      deactivateCollectionInput(focusKey);
      inputElements.delete(focusKey);
      inputIdentities.delete(focusKey);
    }
    focusKeysByRow.delete(rowKey);
    publishRow(rowKey);
  };

  const draftValueForFocusKey = (focusKey: string) => draftValues.get(focusKey);

  return {
    isComposing: (rowKey: string) => composingRows.has(rowKey),
    beginComposition(rowKey: string) {
      composingRows.add(rowKey);
    },
    endComposition(rowKey: string) {
      composingRows.delete(rowKey);
      const complete = afterComposition.get(rowKey);
      afterComposition.delete(rowKey);
      complete?.();
    },
    deferWhileComposing(rowKey: string, complete: () => void) {
      if (!composingRows.has(rowKey)) return false;
      afterComposition.set(rowKey, complete);
      return true;
    },
    activateCollectionInput,
    deactivateCollectionInput,
    isCollectionInputActive: (key: string) => activeCollectionInputKey === key,
    collectionInputSnapshot: (key: string) =>
      JSON.stringify([draftValues.get(key), activeCollectionInputKey === key]),
    subscribeInput(key: string, listener: () => void) {
      const listeners = inputListeners.get(key) ?? new Set<() => void>();
      listeners.add(listener);
      inputListeners.set(key, listeners);
      return () => {
        listeners.delete(listener);
        if (!listeners.size) inputListeners.delete(key);
      };
    },
    hasUnsubmittedScalarDraft(
      rowKey: string,
      field: keyof RowValues,
      admitted: readonly ReadonlyMap<string, number>[],
    ) {
      return timelineScalarEditorSurfaces.some((surface) => {
        const key = inputFocusKey(rowKey, field, surface);
        return (
          draftValues.has(key) &&
          !admitted.some(
            (revisions) => revisions.get(key) === store.revision(key),
          )
        );
      });
    },
    activeInput(target: EventTarget | null = document.activeElement) {
      for (const [focusKey, element] of inputElements) {
        if (element === target) {
          const identity = inputIdentities.get(focusKey);
          if (identity) return { ...identity, focusKey };
        }
      }
      return null;
    },
    batch: store.batch,
    subscribe: store.subscribe,
    getSnapshot: store.getSnapshot,
    retainedGridDrafts() {
      return [...focusKeysByRow.keys()]
        .filter((key) => !key.startsWith("draft-"))
        .flatMap((rowKey) =>
          [...timelineScalarBindings, ...timelineCollectionBindings].flatMap(
            (binding) => {
              const scalar = "key" in binding;
              const field = scalar ? binding.key : binding.draftKey;
              const key = inputFocusKey(rowKey, field, "grid"),
                value = draftValues.get(key);
              return value === undefined || (!scalar && value === "")
                ? []
                : [
                    {
                      key,
                      rowKey,
                      fieldKey: binding.fieldKey,
                      value,
                      discard: () => {
                        store.remove(key);
                        forgetFocusKeyIfUnused(rowKey, key);
                        publishRow(rowKey);
                      },
                    },
                  ];
            },
          ),
        );
    },
    capture,
    resolveRowKey: capture.resolveRowKey,
    beginCapture: capture.beginCapture,
    hasCapture: capture.hasCapture,
    captureEditor(rowKey: string, committed: WorkbookRow) {
      if (rowKey === committed.key) return null;
      let active: {
        fieldKey: string;
        collectionFocusKey?: string;
        value: string;
        selectionRange: { start: number; end: number };
      } | null = null;
      for (const binding of [
        ...timelineScalarBindings,
        ...timelineCollectionBindings,
      ]) {
        const field = "key" in binding ? binding.key : binding.draftKey;
        for (const surface of timelineScalarEditorSurfaces) {
          const oldKey = inputFocusKey(rowKey, field, surface);
          const nextKey = inputFocusKey(committed.key, field, surface);
          const element = inputElements.get(oldKey);
          if (
            surface === "grid" &&
            element !== undefined &&
            element === document.activeElement
          ) {
            active = {
              fieldKey: binding.fieldKey,
              ...("key" in binding ? {} : { collectionFocusKey: nextKey }),
              // A text field's control holds line feeds only; its draft is
              // the value.
              value:
                "key" in binding
                  ? storedTextAfterEdit(
                      draftValues.get(oldKey) ?? "",
                      element.value,
                    )
                  : element.value,
              selectionRange: {
                start: element.selectionStart ?? element.value.length,
                end: element.selectionEnd ?? element.value.length,
              },
            };
            if (!("key" in binding)) activateCollectionInput(nextKey);
          }
        }
      }
      publishRow(committed.key);
      return active;
    },
    subscribeRow(rowKey: string, listener: () => void) {
      const listeners = rowListeners.get(rowKey) ?? new Set<() => void>();
      listeners.add(listener);
      rowListeners.set(rowKey, listeners);
      return () => {
        listeners.delete(listener);
        if (!listeners.size) rowListeners.delete(rowKey);
      };
    },
    rowDraftSnapshot(rowKey: string) {
      return JSON.stringify(
        [...(focusKeysByRow.get(rowKey) ?? [])]
          .filter((key) => draftValues.has(key))
          .sort()
          .map((key) => [key, draftValues.get(key)]),
      );
    },
    clearAll() {
      store.clear();
      activeCollectionInputKey = null;
      capture.clear();
      composingRows.clear();
      afterComposition.clear();
      inputElements.clear();
      inputIdentities.clear();
      for (const rowKey of rowListeners.keys()) publishRow(rowKey);
      for (const key of inputListeners.keys()) publishInput(key);
    },
    clearRow,
    clearScalarDraftsForRow(
      rowKey: string,
      preserveFocusKeys: ReadonlySet<string> = new Set(),
    ) {
      for (const binding of timelineScalarBindings) {
        for (const surface of timelineScalarEditorSurfaces) {
          const focusKey = inputFocusKey(rowKey, binding.key, surface);
          if (!preserveFocusKeys.has(focusKey)) {
            store.remove(focusKey);
            forgetFocusKeyIfUnused(rowKey, focusKey);
          }
        }
      }
      publishRow(rowKey);
    },
    clearCapturedScalarField(
      rowKey: string,
      field: keyof RowValues,
      revisions?: ReadonlyMap<string, number>,
    ) {
      let cleared = false;
      for (const surface of timelineScalarEditorSurfaces) {
        const focusKey = inputFocusKey(rowKey, field, surface);
        if (!revisions || revisions.get(focusKey) !== store.revision(focusKey))
          continue;
        store.remove(focusKey);
        cleared = true;
        forgetFocusKeyIfUnused(rowKey, focusKey);
      }
      publishRow(rowKey);
      return cleared;
    },
    settleRevisions(rowKey: string, revisions: ReadonlyMap<string, number>) {
      const originalRowKey = rowKey;
      rowKey = capture.resolveRowKey(rowKey);
      const owns = (
        field: FocusFieldKey,
        surface: TimelineScalarEditorSurface,
      ) =>
        revisions.get(inputFocusKey(originalRowKey, field, surface)) ===
        store.revision(inputFocusKey(rowKey, field, surface));
      for (const binding of timelineCollectionBindings) {
        for (const surface of timelineScalarEditorSurfaces) {
          const focusKey = inputFocusKey(rowKey, binding.draftKey, surface);
          if (draftValues.has(focusKey) && owns(binding.draftKey, surface)) {
            store.remove(focusKey);
            forgetFocusKeyIfUnused(rowKey, focusKey);
          }
        }
      }
      for (const binding of timelineScalarBindings) {
        for (const surface of timelineScalarEditorSurfaces) {
          const focusKey = inputFocusKey(rowKey, binding.key, surface);
          if (owns(binding.key, surface)) {
            store.remove(focusKey);
            forgetFocusKeyIfUnused(rowKey, focusKey);
          }
        }
      }
      publishRow(rowKey);
    },
    deleteDraft(identity: TimelineScalarEditorIdentity) {
      const focusKey = inputFocusKey(
        identity.rowKey,
        identity.field,
        identity.surface,
      );
      store.remove(focusKey);
      forgetFocusKeyIfUnused(identity.rowKey, focusKey);
      publishRow(identity.rowKey);
    },
    deleteDraftForFocusKey(focusKey: string) {
      store.remove(focusKey);
      for (const [rowKey, focusKeys] of focusKeysByRow) {
        if (focusKeys.has(focusKey)) {
          forgetFocusKeyIfUnused(rowKey, focusKey);
          publishRow(rowKey);
          break;
        }
      }
    },
    draftValue(identity: TimelineInputIdentity) {
      return draftValueForFocusKey(
        inputFocusKey(
          capture.resolveRowKey(identity.rowKey),
          identity.field,
          identity.surface,
        ),
      );
    },
    draftValueForFocusKey,
    revisionForFocusKey: (focusKey: string) => store.revision(focusKey),
    captureRow(
      rowKey: string,
      surface: TimelineScalarEditorSurface,
      fields?: ReadonlySet<string>,
    ) {
      return new Map(
        [
          ...timelineScalarBindings
            .filter(
              (binding) => fields === undefined || fields.has(binding.fieldKey),
            )
            .map((binding) => inputFocusKey(rowKey, binding.key, surface)),
          ...timelineCollectionBindings
            .filter(
              (binding) => fields === undefined || fields.has(binding.fieldKey),
            )
            .map((binding) => inputFocusKey(rowKey, binding.draftKey, surface)),
        ]
          .filter((key) => draftValues.has(key))
          .map((key) => [key, store.revision(key)]),
      );
    },
    inputElementForFocusKey(focusKey: string) {
      const separator = focusKey.indexOf(":");
      const acceptedRowKey = capture.resolveRowKey(
        focusKey.slice(0, separator),
      );
      if (separator >= 0) focusKey = acceptedRowKey + focusKey.slice(separator);
      const element = inputElements.get(focusKey);
      if (isUsableEditorElement(element)) return element;
      if (element !== undefined) inputElements.delete(focusKey);
      return null;
    },
    materializeRow(
      row: WorkbookRow,
      preferred?: {
        readonly field?: keyof RowValues;
        readonly value?: string | undefined;
        readonly surface?: TimelineScalarEditorSurface;
      },
    ): WorkbookRow {
      let nextValues: RowValues | null =
        preferred?.surface === "inspector" && row.recordId !== null
          ? { ...row.committedValues }
          : null;
      for (const binding of timelineScalarBindings) {
        let draftValue =
          preferred?.field === binding.key ? preferred.value : undefined;
        if (draftValue === undefined) {
          draftValue = draftValueForFocusKey(
            inputFocusKey(row.key, binding.key, preferred?.surface ?? "grid"),
          );
        }
        if (
          draftValue === undefined ||
          draftValue === (nextValues ?? row.values)[binding.key]
        ) {
          continue;
        }
        nextValues ??= { ...row.values };
        nextValues[binding.key] = draftValue;
      }
      let collections =
        preferred?.surface === "inspector" && row.recordId !== null
          ? { hostRefs: "", identityRefs: "", tags: "" }
          : row.collectionDrafts;
      for (const binding of timelineCollectionBindings) {
        const value = draftValueForFocusKey(
          inputFocusKey(
            row.key,
            binding.draftKey,
            preferred?.surface ?? "grid",
          ),
        );
        if (value !== undefined && value !== collections[binding.draftKey])
          collections = { ...collections, [binding.draftKey]: value };
      }
      return nextValues === null && collections === row.collectionDrafts
        ? row
        : {
            ...row,
            values: nextValues ?? row.values,
            collectionDrafts: collections,
          };
    },
    authoringRow(
      row: WorkbookRow,
      surface: TimelineScalarEditorSurface,
    ): WorkbookRow {
      const committedValues = { ...row.committedValues };
      for (const binding of timelineScalarBindings) {
        const baseline = store.baseline(
          inputFocusKey(row.key, binding.key, surface),
        );
        if (baseline !== undefined) committedValues[binding.key] = baseline;
      }
      return { ...row, committedValues };
    },
    needsReview(identity: TimelineScalarEditorIdentity, row: WorkbookRow) {
      const baseline = store.baseline(
        inputFocusKey(
          capture.resolveRowKey(identity.rowKey),
          identity.field,
          identity.surface,
        ),
      );
      return (
        baseline !== undefined &&
        baseline !== row.committedValues[identity.field]
      );
    },
    review(identity: TimelineScalarEditorIdentity, row: WorkbookRow) {
      store.reviewBaseline(
        inputFocusKey(
          capture.resolveRowKey(identity.rowKey),
          identity.field,
          identity.surface,
        ),
        row.committedValues[identity.field],
      );
      publishRow(identity.rowKey);
    },
    acceptPredecessor(
      row: WorkbookRow,
      fields: readonly string[],
      previousValues?: RowValues,
    ) {
      for (const binding of timelineScalarBindings) {
        if (!fields.includes(binding.fieldKey)) continue;
        for (const surface of timelineScalarEditorSurfaces) {
          const key = inputFocusKey(row.key, binding.key, surface);
          // Clear admission excludes existing unsubmitted drafts, so omitted
          // prior values advance only authoring begun after that command.
          if (
            previousValues === undefined ||
            store.baseline(key) === previousValues[binding.key]
          )
            store.advanceBaseline(key, row.committedValues[binding.key]);
        }
      }
      publishRow(row.key);
    },
    registerInput(
      identity: TimelineInputIdentity,
      element: TimelineEditorElement | null,
    ) {
      const focusKey = inputFocusKey(
        identity.rowKey,
        identity.field,
        identity.surface,
      );
      if (element === null) {
        inputElements.delete(focusKey);
        inputIdentities.delete(focusKey);
        forgetFocusKeyIfUnused(identity.rowKey, focusKey);
        return;
      }
      rememberFocusKey(identity.rowKey, focusKey);
      inputElements.set(focusKey, element);
      inputIdentities.set(focusKey, identity);
    },
    retainRows(rowKeys: ReadonlySet<string>) {
      for (const rowKey of focusKeysByRow.keys()) {
        if (!rowKeys.has(rowKey)) {
          for (const key of focusKeysByRow.get(rowKey) ?? [])
            inputElements.delete(key);
        }
      }
    },
    setDraft(
      identity: TimelineInputIdentity,
      value: string,
      baseline?: WorkbookRow,
      newRevision = false,
    ) {
      const rowKey = capture.resolveRowKey(identity.rowKey);
      const focusKey = inputFocusKey(rowKey, identity.field, identity.surface);
      rememberFocusKey(rowKey, focusKey);
      store.write(
        focusKey,
        value,
        baseline && identity.field in baseline.committedValues
          ? baseline.committedValues[identity.field as keyof RowValues]
          : undefined,
        newRevision,
      );
      publishRow(identity.rowKey);
    },
  };
}

/** Rebinds mounted input refs without replacing the runtime-owned local draft values. */
export function useTimelineEditorDraftRegistry(
  store: WorkbookLocalDraftStore,
  capture: TimelineCaptureLifecycle,
): TimelineEditorDraftRegistry {
  return useMemo(
    () => createTimelineEditorDraftRegistry(store, capture),
    [store, capture],
  );
}
