import {
  clipboardTextWithinLimit,
  type GridEditorFocusTarget,
} from "@cartulary/grid-adapter";
import { gridCellEditorControlClassName } from "@cartulary/ui-contracts";
import {
  type ClipboardEvent as ReactClipboardEvent,
  type FocusEvent as ReactFocusEvent,
  type FormEvent as ReactFormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  useCallback,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import { TextArea } from "../../../shared/controls/controls";
import {
  storedTextAfterEdit,
  textAreaText,
} from "../../models/workbookLineEndings";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import type {
  FocusFieldKey,
  RowValues,
  TimelineScalarEditorSurface,
} from "../models/timelineFieldRegistry";

/** The grid is the only place this editor renders; its drafts carry that. */
const surface: TimelineScalarEditorSurface = "grid";

/**
 * The grid's editor of a Timeline text field, in a committed cell and in the
 * new row. All ten fields share one string contract, which stores line
 * endings exactly, so the control is one that can hold them: a single-line
 * input drops every line break of the value it is given.
 */
export function TimelineScalarEditor({
  accessibleLabel,
  blockedByConflict,
  committedValue,
  controlId,
  dataTestId,
  editorDraftRegistry,
  field,
  onBlurCommit,
  onDraftChange,
  onEditModeChange,
  onCloseGridEditor,
  onFocusAnchor,
  onFocusRecord,
  focusTargetRef,
  onKeyCommit,
  registerInput,
  readOnly = false,
  presenceFieldKey,
  prompt,
  rowKey,
  rowRecordId,
}: {
  readonly accessibleLabel?: string | undefined;
  readonly blockedByConflict?: boolean | undefined;
  readonly committedValue: string;
  readonly controlId: string;
  readonly dataTestId: string;
  readonly editorDraftRegistry: TimelineEditorDraftRegistry;
  readonly field: keyof RowValues;
  readonly focusTargetRef?:
    | ((element: GridEditorFocusTarget | null) => void)
    | undefined;
  readonly onBlurCommit: (
    rowKey: string,
    field: keyof RowValues,
    surface: TimelineScalarEditorSurface,
    value: string,
  ) => void;
  readonly onDraftChange: (
    rowKey: string,
    field: keyof RowValues,
    surface: TimelineScalarEditorSurface,
    value: string,
    input?: { readonly composing: boolean; readonly pasteCompleted: boolean },
  ) => void;
  readonly onEditModeChange: (
    recordId: string | null,
    fieldKey: string,
    editing: boolean,
  ) => void;
  readonly onCloseGridEditor?:
    | ((commit: boolean, draftValue: string) => void)
    | undefined;
  readonly onFocusAnchor: (recordId: string | null, fieldKey: string) => void;
  readonly onFocusRecord: (recordId: string) => void;
  readonly onKeyCommit: (
    event: ReactKeyboardEvent<HTMLInputElement | HTMLTextAreaElement>,
    rowKey: string,
    field: keyof RowValues,
    surface: TimelineScalarEditorSurface,
    value: string,
  ) => void;
  readonly registerInput: (
    rowKey: string,
    field: FocusFieldKey,
    surface: TimelineScalarEditorSurface,
    element: HTMLInputElement | HTMLTextAreaElement | null,
  ) => void;
  readonly presenceFieldKey: string;
  /** Shown while the control is empty; the new row passes its field label. */
  readonly prompt?: string | undefined;
  readonly rowKey: string;
  readonly rowRecordId: string | null;
  readonly readOnly?: boolean | undefined;
}) {
  const editorValue = useSyncExternalStore(
    editorDraftRegistry.subscribe,
    useCallback(
      () =>
        editorDraftRegistry.draftValue({ rowKey, field, surface }) ??
        committedValue,
      [editorDraftRegistry, rowKey, field, committedValue],
    ),
  );
  // The control holds line feeds only. A draft read from it keeps every line
  // ending of the value that the edit did not change, and nothing else reads
  // the control's text.
  const draftFrom = (control: HTMLInputElement | HTMLTextAreaElement) =>
    storedTextAfterEdit(editorValue, control.value);
  const hasActiveEditRef = useRef(false);
  const [clipboardError, setClipboardError] = useState<string | null>(null);

  useEffect(
    () => () => {
      if (hasActiveEditRef.current) {
        onEditModeChange(rowRecordId, presenceFieldKey, false);
      }
    },
    [onEditModeChange, presenceFieldKey, rowRecordId],
  );

  const handleFocus = () => {
    hasActiveEditRef.current = !readOnly;
    onFocusAnchor(rowRecordId, presenceFieldKey);
    // Managed grid editors publish cell focus/presence. Explicit pointer
    // inspection is already owned by the Adapter's admitted click.
    if (rowRecordId && onCloseGridEditor === undefined)
      onFocusRecord(rowRecordId);
    if (!readOnly) onEditModeChange(rowRecordId, presenceFieldKey, true);
  };
  const markTypingAcknowledgement = (
    event: ReactFormEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    const inputEvent = event.nativeEvent;
    if (
      rowRecordId !== null &&
      presenceFieldKey === "timeline.activity_synopsis_text" &&
      typeof InputEvent !== "undefined" &&
      inputEvent instanceof InputEvent &&
      inputEvent.data === "x" &&
      !inputEvent.isComposing &&
      draftFrom(event.currentTarget) === `${editorValue}x` &&
      event.currentTarget.selectionStart === event.currentTarget.value.length &&
      event.currentTarget.selectionEnd === event.currentTarget.value.length
    ) {
      performance.mark("cartulary.workbook.typing_ack_accepted", {
        detail: { field: presenceFieldKey, surface },
      });
    }
  };
  const handleInput = (
    event: ReactFormEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    if (readOnly) return;
    markTypingAcknowledgement(event);
    const native = event.nativeEvent;
    const value = draftFrom(event.currentTarget);
    setClipboardError(null);
    onDraftChange(rowKey, field, surface, value, {
      composing:
        editorDraftRegistry.isComposing(rowKey) ||
        (native instanceof InputEvent && native.isComposing),
      pasteCompleted:
        native instanceof InputEvent && native.inputType === "insertFromPaste",
    });
  };
  const handleBlur = (
    event: ReactFocusEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    if (readOnly) return;
    hasActiveEditRef.current = false;
    onEditModeChange(rowRecordId, presenceFieldKey, false);
    if (
      blockedByConflict ||
      onCloseGridEditor !== undefined ||
      (event.relatedTarget instanceof Element &&
        event.relatedTarget.closest(
          '[data-grid-editor-external-action="true"]',
        ))
    )
      return;
    onBlurCommit(rowKey, field, surface, draftFrom(event.currentTarget));
  };
  const handleKeyDown = (
    event: ReactKeyboardEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    if (event.defaultPrevented) return;
    if (
      event.nativeEvent.isComposing ||
      (event.key === "Enter" && event.shiftKey)
    ) {
      event.stopPropagation();
      return;
    }
    if (readOnly) return;
    if (
      event.key === "Escape" &&
      (editorValue !== committedValue || onCloseGridEditor !== undefined)
    ) {
      event.preventDefault();
      if (editorValue !== committedValue) {
        onDraftChange(rowKey, field, surface, committedValue);
      }
      onCloseGridEditor?.(false, committedValue);
      return;
    }
    onKeyCommit(event, rowKey, field, surface, draftFrom(event.currentTarget));
  };
  const handlePaste = (
    event: ReactClipboardEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    event.stopPropagation();
    if (readOnly) return;
    // Only admission is ours; the browser owns insertion and its editing history.
    if (!clipboardTextWithinLimit(event.clipboardData.getData("text/plain"))) {
      event.preventDefault();
      setClipboardError("Clipboard text exceeds the 8 MiB limit.");
    }
  };
  const isolateClipboard = (
    event: ReactClipboardEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => event.stopPropagation();
  const inputRef = (element: HTMLInputElement | HTMLTextAreaElement | null) => {
    focusTargetRef?.(element);
    registerInput(rowKey, field, surface, element);
  };

  const controlProps = {
    "aria-label": accessibleLabel,
    "aria-describedby": clipboardError
      ? `${controlId}-clipboard-error`
      : undefined,
    "data-testid": dataTestId,
    id: controlId,
    placeholder: prompt,
    ref: inputRef,
    readOnly,
    value: textAreaText(editorValue),
    onBlur: handleBlur,
    onInput: handleInput,
    onCompositionStart: (
      event: ReactFormEvent<HTMLInputElement | HTMLTextAreaElement>,
    ) => {
      if (readOnly) return;
      editorDraftRegistry.beginComposition(rowKey);
      onDraftChange(rowKey, field, surface, draftFrom(event.currentTarget), {
        composing: true,
        pasteCompleted: false,
      });
    },
    onCompositionEnd: (
      event: ReactFormEvent<HTMLInputElement | HTMLTextAreaElement>,
    ) => {
      if (!readOnly)
        onDraftChange(rowKey, field, surface, draftFrom(event.currentTarget), {
          composing: false,
          pasteCompleted: false,
        });
      editorDraftRegistry.endComposition(rowKey);
    },
    onFocus: handleFocus,
    onKeyDown: handleKeyDown,
    onCopy: isolateClipboard,
    onCut: isolateClipboard,
    onPaste: handlePaste,
  };
  // The grid adapter's stylesheet owns the box of a text control in a cell.
  return (
    <>
      <TextArea
        {...controlProps}
        box="content"
        className={gridCellEditorControlClassName()}
        rows={1}
      />
      {clipboardError && (
        <span
          id={`${controlId}-clipboard-error`}
          role="alert"
          data-grid-editor-toolbar="true"
        >
          {clipboardError}
        </span>
      )}
    </>
  );
}
