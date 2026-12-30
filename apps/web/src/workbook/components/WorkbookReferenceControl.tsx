import {
  getViewContract,
  type ReferenceFieldContract,
} from "@cartulary/view-contracts";
import {
  type CSSProperties,
  createContext,
  type RefCallback,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import {
  Button,
  FieldGroup,
  FieldLabelText,
  fieldFillStyle,
  Select,
  TextArea,
  TextField,
} from "../../shared/controls/controls";
import { countNoun } from "../../shared/countNoun";
import { ListPaging } from "../../shared/ListPaging";
import { DecisionSupersessionContext } from "../features/coordination/DecisionSupersessionContext";
import { NoteCreateContext } from "../features/notes/NoteCreateContext";
import { genericInspectorRowLabel } from "../models/genericWorkbookModel";
import type { WorkbookChosenUserNames } from "../models/WorkbookChosenUserNames";
import type { WorkbookOperationFailure } from "../mutations/workbookOperationOutcome";
import {
  type WorkbookReference,
  type WorkbookReferenceReadPort,
  workbookReferenceKey,
} from "../ports/WorkbookReferenceReadPort";
import type { WorkbookCommittedRecordPort } from "../query/WorkbookCommittedRecordPort";
import { WorkbookReferenceSelection } from "../services/WorkbookReferenceSelection";
import { useSelectedReferenceRemovalFocus } from "./useSelectedReferenceRemovalFocus";
import { WorkbookCandidateQueryControl } from "./WorkbookCandidateQueryControl";
import { WorkbookMultiCandidatePicker } from "./WorkbookMultiCandidatePicker";
import { menuStyle } from "./workbookGridControlStyles";

export const WorkbookReferenceContext = createContext<{
  readonly reader: WorkbookReferenceReadPort;
  readonly evidence: WorkbookCommittedRecordPort;
  readonly actorPresentation?:
    | Readonly<{
        userId: string;
        displayName: string;
      }>
    | undefined;
  /** Where the names of accepted members are kept for the cells they go to. */
  readonly chosenUserNames: WorkbookChosenUserNames;
  readonly onAuthorityFailure: (failure: WorkbookOperationFailure) => void;
} | null>(null);
const noSubscribe = () => () => {};
const noSnapshot = () => null;
type Props = Readonly<{
  field: ReferenceFieldContract;
  label: string;
  /** The value input's accessible name, where the field label alone is not one. */
  inputLabel?: string | undefined;
  value: string;
  sourceRecordId?: string | undefined;
  retained?:
    | readonly {
        readonly recordId: string;
        readonly displayText: string;
        readonly viewSchemaId: string | null;
      }[]
    | undefined;
  disabled?: boolean | undefined;
  compact?: boolean | undefined;
  invalid?: boolean | undefined;
  describedBy?: string | undefined;
  id?: string | undefined;
  testId: string;
  focusTargetRef?:
    | RefCallback<
        | HTMLInputElement
        | HTMLTextAreaElement
        | HTMLSelectElement
        | HTMLButtonElement
      >
    | undefined;
  onChange: (value: string) => void;
  onAccept: (references: readonly WorkbookReference[]) => void;
}>;

/** Raw parent input and an optional staged picker. Reading never edits that input. */
export function WorkbookReferenceControl(props: Props) {
  const boundary = useContext(WorkbookReferenceContext);
  const decisions = useContext(DecisionSupersessionContext);
  useSyncExternalStore(
    boundary?.evidence.subscribe ?? noSubscribe,
    boundary?.evidence.getSnapshot ?? noSnapshot,
  );
  useSyncExternalStore(
    decisions?.subscribe ?? noSubscribe,
    decisions?.getSnapshot ?? noSnapshot,
  );
  const [open, setOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const input = useRef<HTMLInputElement | HTMLTextAreaElement | null>(null);
  const panel = useRef<HTMLDivElement>(null);
  const panelId = useId();
  const present = (item: WorkbookReference): WorkbookReference => {
    if (
      item.identity.kind === "incident_member" &&
      item.identity.id === boundary?.actorPresentation?.userId
    )
      return {
        ...item,
        displayText: boundary.actorPresentation.displayName,
        presentation: "observed",
      };
    const row =
      decisions?.latestRow(item.identity.id) ??
      boundary?.evidence.latestRow(item.identity.id);
    const contract =
      item.viewSchemaId === null
        ? undefined
        : getViewContract(item.viewSchemaId);
    return row && contract
      ? {
          ...item,
          displayText: genericInspectorRowLabel(contract, row),
          presentation: "observed",
        }
      : item;
  };
  const selected: WorkbookReference[] = (
    props.value
      ? props.field.kind === "direct"
        ? [props.value]
        : props.value.split("\n").filter(Boolean)
      : []
  ).map((id) => {
    const retained = props.retained?.find((item) => item.recordId === id);
    const label =
      retained?.displayText || boundary?.chosenUserNames.read(id) || null;
    const viewSchemaId =
      props.field.identityKind === "incident_member"
        ? null
        : retained?.viewSchemaId ||
          (props.field.targetViewSchemaIds.length === 1
            ? (props.field.targetViewSchemaIds[0] ?? null)
            : null);
    return present({
      identity: { kind: props.field.identityKind, id },
      viewSchemaId,
      displayText: label ?? id,
      presentation: label === null ? "unresolved" : "retained",
    });
  });
  const close = () => {
    setOpen(false);
    if (input.current?.isConnected)
      input.current.focus({ preventScroll: true });
    else if (trigger.current?.isConnected)
      trigger.current.focus({ preventScroll: true });
  };
  const attachment = useRef({
    reader: boundary?.reader,
    field: props.field,
    recordId: props.sourceRecordId,
    disabled: props.disabled,
  });
  useLayoutEffect(() => {
    const current = {
      reader: boundary?.reader,
      field: props.field,
      recordId: props.sourceRecordId,
      disabled: props.disabled,
    };
    if (
      attachment.current.reader !== current.reader ||
      attachment.current.field !== current.field ||
      attachment.current.recordId !== current.recordId ||
      attachment.current.disabled !== current.disabled
    ) {
      attachment.current = current;
      setOpen(false);
    }
  }, [boundary?.reader, props.field, props.disabled, props.sourceRecordId]);
  useLayoutEffect(() => {
    const popup = panel.current;
    const anchor = trigger.current;
    if (!open || !popup || !anchor || props.disabled) return;
    popup.showPopover?.();
    const position = () => {
      const viewport = window.visualViewport;
      const left = viewport?.offsetLeft ?? 0,
        top = viewport?.offsetTop ?? 0;
      const width = viewport?.width ?? window.innerWidth,
        height = viewport?.height ?? window.innerHeight;
      const bounds = anchor.getBoundingClientRect();
      // Fixed CSS coordinates must account for inherited CSS zoom. Rectangles
      // and visualViewport are in screen CSS pixels; declared sizes are local.
      const cssWidth = Number.parseFloat(getComputedStyle(popup).width);
      const scale =
        cssWidth > 0 ? popup.getBoundingClientRect().width / cssWidth : 1;
      popup.style.maxWidth = `${width / scale}px`;
      popup.style.maxHeight = `${height / scale}px`;
      const size = popup.getBoundingClientRect();
      popup.style.left = `${Math.max(left, Math.min(bounds.left, left + width - size.width)) / scale}px`;
      popup.style.top = `${Math.max(top, Math.min(bounds.bottom, top + height - size.height)) / scale}px`;
    };
    position();
    const observer = new ResizeObserver(position);
    observer.observe(popup);
    window.addEventListener("resize", position);
    window.addEventListener("scroll", position, true);
    window.visualViewport?.addEventListener("resize", position);
    pickerFocusControls(popup)[0]?.focus({ preventScroll: true });
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", position);
      window.removeEventListener("scroll", position, true);
      window.visualViewport?.removeEventListener("resize", position);
    };
  }, [open, props.disabled]);
  const inputProps = {
    id: props.id,
    "aria-label": props.inputLabel ?? `${props.label} value`,
    "aria-describedby": props.describedBy,
    "aria-invalid": props.invalid,
    "data-testid": props.testId,
    disabled: props.disabled,
    value: props.value,
    ref: (element: HTMLInputElement | HTMLTextAreaElement | null) => {
      input.current = element;
      props.focusTargetRef?.(element);
    },
    onChange: (
      event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
    ) => props.onChange(event.currentTarget.value),
    // In a grid cell the control takes the cell's box (Design §12.1);
    // elsewhere it is a field of the layer.
    ...(props.compact
      ? ({ box: "content", style: compactInputStyle } as const)
      : ({ box: "field", style: fieldFillStyle } as const)),
  };
  return (
    <div style={{ minWidth: 0 }}>
      {props.field.kind === "direct" ? (
        <TextField {...inputProps} autoComplete="off" spellCheck={false} />
      ) : (
        <TextArea {...inputProps} rows={2} />
      )}
      <Button
        ref={trigger}
        data-grid-editor-interaction="true"
        type="button"
        tone="secondary"
        disabled={props.disabled || !boundary}
        aria-label={`Choose ${props.label.toLowerCase()}`}
        aria-expanded={open}
        aria-controls={open ? panelId : undefined}
        style={
          props.compact
            ? {
                position: "absolute",
                insetInlineEnd: 0,
                top: 0,
                bottom: 0,
                padding: "0 var(--ct-spacing-xs)",
                minWidth: 0,
              }
            : undefined
        }
        onClick={() => setOpen(true)}
      >
        {props.compact ? "…" : `Choose ${props.label.toLowerCase()}`}
      </Button>
      {!props.compact && selected.length ? (
        <span role="status">
          {selected.map((item) => item.displayText).join(", ")}
          {selected.some((item) => item.presentation === "unresolved")
            ? " — selected identifier; label not loaded"
            : ""}
        </span>
      ) : null}
      {open && !props.disabled && boundary ? (
        <div
          ref={panel}
          id={panelId}
          popover="auto"
          role="dialog"
          aria-label={`Choose ${props.label.toLowerCase()}`}
          data-grid-editor-interaction="true"
          style={{
            ...menuStyle,
            position: "fixed",
            inset: "auto",
            margin: 0,
            overflow: "auto",
            width: "min(30rem, 100vw)",
            boxSizing: "border-box",
            color: "var(--ct-colors-ink)",
          }}
          onToggle={(event) => {
            if (event.newState === "closed") setOpen(false);
          }}
          onKeyDown={(event) => {
            if (event.key === "Escape") {
              event.preventDefault();
              event.stopPropagation();
              close();
            }
            if (event.key === "Tab") {
              const controls = pickerFocusControls(event.currentTarget);
              const index = controls.indexOf(
                document.activeElement as HTMLElement,
              );
              if (
                (event.shiftKey && index === 0) ||
                (!event.shiftKey && index === controls.length - 1)
              ) {
                event.preventDefault();
                controls[event.shiftKey ? controls.length - 1 : 0]?.focus();
              }
            }
            // Text operands must not implicitly submit the enclosing editor form.
            if (
              event.key === "Enter" &&
              event.target instanceof HTMLInputElement &&
              event.target.type === "text"
            )
              event.preventDefault();
            event.stopPropagation();
          }}
        >
          <ReferencePicker
            {...props}
            boundary={boundary}
            selected={selected}
            present={present}
            onCancel={close}
            onAccept={(items) => {
              close();
              boundary.chosenUserNames.record(items);
              props.onAccept(items);
            }}
          />
        </div>
      ) : null}
    </div>
  );
}

/** Closed query disclosures contribute only their summary to keyboard navigation. */
function pickerFocusControls(popup: HTMLElement) {
  return Array.from(
    popup.querySelectorAll<HTMLElement>(
      "summary,button:not(:disabled),input:not(:disabled),select:not(:disabled),textarea:not(:disabled)",
    ),
  ).filter((control) => {
    const closed = control.closest("details:not([open])");
    return !closed || control === closed.querySelector("summary");
  });
}

function ReferencePicker(
  props: Props & {
    boundary: NonNullable<React.ContextType<typeof WorkbookReferenceContext>>;
    selected: readonly WorkbookReference[];
    present: (item: WorkbookReference) => WorkbookReference;
    onCancel: () => void;
  },
) {
  const latest = useRef(props);
  latest.current = props;
  const controller = useMemo(
    () =>
      new WorkbookReferenceSelection({
        field: props.field,
        reader: props.boundary.reader,
        selected: latest.current.selected,
        sourceRecordId: props.sourceRecordId,
        onAuthorityFailure: (failure) =>
          latest.current.boundary.onAuthorityFailure(failure),
      }),
    [props.field, props.boundary.reader, props.sourceRecordId],
  );
  const snapshot = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const note = useContext(NoteCreateContext);
  const noteSnapshot = useSyncExternalStore(
    note?.owner.subscribe ?? noSubscribe,
    note?.owner.getSnapshot ?? noSnapshot,
  );
  const acceptedNotes =
    noteSnapshot?.entries
      .filter((entry) => entry.receipt)
      .map((entry) => entry.attempt.clientTxnId)
      .join(",") ?? "";
  useEffect(() => {
    void controller.first();
    return () => controller.dispose();
  }, [controller]);
  const previousNoteRevision = useRef(acceptedNotes);
  useEffect(() => {
    if (previousNoteRevision.current !== acceptedNotes) {
      previousNoteRevision.current = acceptedNotes;
      if (snapshot.surface === "cartulary.view.notes.v1")
        void controller.first();
    }
  }, [controller, acceptedNotes, snapshot.surface]);
  const surface =
    snapshot.surface === null ? undefined : getViewContract(snapshot.surface);
  const selectedKeys = snapshot.selected.map(workbookReferenceKey);
  const presentedSelected = snapshot.selected.map(props.present);
  const pickerId = useId();
  const selector = useRef<HTMLElement | null>(null);
  const selectionGroup = useRef<HTMLFieldSetElement>(null);
  const scopeKey = `${pickerId}:${props.field.viewSchemaId}:${props.field.fieldKey}:${props.sourceRecordId ?? ""}:${snapshot.surface ?? ""}:${JSON.stringify(snapshot.queryState)}`;
  const removalFocus = useSelectedReferenceRemovalFocus({
    ids: selectedKeys,
    scopeKey,
    disabled: Boolean(props.disabled || snapshot.concealed),
    fallback: () => selector.current,
    groupRef: selectionGroup,
  });
  const hasPrevious = snapshot.previousCount > 0;
  const hasNext = Boolean(snapshot.page?.paging.hasMore);
  const paged = hasPrevious || hasNext;
  // The candidates take focus when a paging command or Retry is no longer
  // drawn; the selected references do when no candidate can.
  const focusCandidates = () => {
    const candidates = selector.current;
    if (candidates && !candidates.matches(":disabled")) candidates.focus();
    else selectionGroup.current?.focus();
  };
  if (snapshot.concealed)
    return (
      <div role="status">
        Your access has to be checked before references load. Your draft is
        kept.
        <Button type="button" tone="secondary" onClick={props.onCancel}>
          Close references
        </Button>
      </div>
    );
  return (
    <div style={{ display: "grid", gap: "var(--ct-spacing-sm)", minWidth: 0 }}>
      {controller.surfaces().length > 1 ? (
        <label>
          <FieldLabelText>Reference surface</FieldLabelText>
          <Select
            aria-label="Reference surface"
            style={fieldFillStyle}
            value={snapshot.surface ?? ""}
            onChange={(event) =>
              void controller.replace(event.currentTarget.value)
            }
          >
            {controller.surfaces().map((view) => (
              <option key={view} value={view}>
                {getViewContract(view)?.title ?? view}
              </option>
            ))}
          </Select>
        </label>
      ) : null}
      {surface ? (
        <WorkbookCandidateQueryControl
          key={surface.viewSchemaId}
          view={surface.viewSchemaId}
          label={props.label}
          query={snapshot.queryState}
          onApply={(query) =>
            void controller.replace(surface.viewSchemaId, query)
          }
        />
      ) : null}
      {snapshot.loading ? <p role="status">Loading references…</p> : null}
      {snapshot.failure ? (
        <p role="alert">
          {snapshot.failure.phase === "continuation"
            ? "Could not load another page. The page loaded before is still shown. "
            : "This source could not be loaded. "}
          {snapshot.failure.detail.message}
        </p>
      ) : null}
      {snapshot.page ? (
        <>
          {props.field.kind === "collection" ? (
            <WorkbookMultiCandidatePicker
              focusTargetRef={(element) => {
                selector.current = element;
              }}
              label={`${props.label} candidates`}
              candidates={snapshot.page.candidates
                .map(props.present)
                .map((item) => ({
                  key: workbookReferenceKey(item),
                  displayText: item.displayText,
                  identityText: item.identity.id,
                }))}
              selectedKeys={selectedKeys}
              disabled={!snapshot.page.candidates.length}
              onToggle={(key, checked) =>
                controller.selectCandidate(key, checked)
              }
            />
          ) : (
            <label>
              <FieldLabelText>{props.label}</FieldLabelText>
              <Select
                ref={(element) => {
                  selector.current = element;
                }}
                aria-label={`${props.label} candidates`}
                style={fieldFillStyle}
                disabled={!snapshot.page.candidates.length}
                size={Math.min(6, Math.max(2, snapshot.page.candidates.length))}
                value={
                  snapshot.page.candidates.some(
                    (item) => workbookReferenceKey(item) === selectedKeys[0],
                  )
                    ? selectedKeys[0]
                    : ""
                }
                onChange={(event) =>
                  controller.selectCandidate(event.currentTarget.value, true)
                }
              >
                <option value="" disabled>
                  Select a candidate on this page
                </option>
                {snapshot.page.candidates.map(props.present).map((item) => (
                  <option
                    key={workbookReferenceKey(item)}
                    value={workbookReferenceKey(item)}
                  >
                    {item.displayText} ({item.identity.id})
                  </option>
                ))}
              </Select>
            </label>
          )}
          <p role="status">
            {snapshot.page.candidates.length === 0 && !paged
              ? "No candidates match this query."
              : `${countNoun(snapshot.page.candidates.length, "candidate", "candidates")}${paged ? " on this page" : ""}.`}
          </p>
        </>
      ) : null}
      <ListPaging
        focusList={focusCandidates}
        label={`${props.label} candidate pages`}
        next={{
          available: !snapshot.loading && hasNext,
          busy: snapshot.pendingRead === "next",
          go: () => void controller.next(),
        }}
        paged={paged}
        position={`Page ${snapshot.pageNumber}`}
        previous={{
          available: !snapshot.loading && hasPrevious,
          busy: snapshot.pendingRead === "previous",
          go: () => void controller.previous(),
        }}
      >
        {/* First and Retry stay drawn while their own read is in flight. */}
        {snapshot.pageNumber > 1 || snapshot.pendingRead === "first" ? (
          <Button
            type="button"
            tone="secondary"
            pending={snapshot.pendingRead === "first"}
            disabled={snapshot.loading}
            onClick={() => {
              void controller.first();
            }}
          >
            First
          </Button>
        ) : null}
        {snapshot.failure || snapshot.pendingRead === "retry" ? (
          <Button
            type="button"
            tone="secondary"
            pending={snapshot.pendingRead === "retry"}
            disabled={snapshot.loading}
            onClick={() => {
              void controller.retry();
            }}
          >
            Retry references
          </Button>
        ) : null}
      </ListPaging>
      <FieldGroup
        ref={selectionGroup}
        aria-label={`${props.label} selected references`}
        tabIndex={-1}
        data-reference-focus-fallback
      >
        <p role="status">
          Selected for this edit: {snapshot.selected.length}. Your selection is
          kept across pages and sources.
        </p>
        <ul
          style={{
            margin: 0,
            paddingInlineStart: "var(--ct-spacing-lg)",
            overflowWrap: "anywhere",
          }}
        >
          {presentedSelected.map((item) => (
            <li key={workbookReferenceKey(item)}>
              {item.displayText}
              {item.presentation === "unresolved" ? " (label not loaded)" : ""}
              <Button
                ref={removalFocus.buttonRef(workbookReferenceKey(item))}
                type="button"
                tone="secondary"
                aria-label={`Remove selected ${item.displayText}${presentedSelected.filter((selected) => selected.displayText === item.displayText).length > 1 ? ` (${item.identity.id})` : ""}`}
                onClick={(event) =>
                  removalFocus.remove(
                    workbookReferenceKey(item),
                    event.currentTarget,
                    () => controller.remove(workbookReferenceKey(item)),
                  )
                }
              >
                Remove
              </Button>
            </li>
          ))}
        </ul>
      </FieldGroup>
      {snapshot.selectionError ? (
        <p role="alert">{snapshot.selectionError}</p>
      ) : null}
      <Button
        type="button"
        tone="secondary"
        disabled={!!snapshot.selectionError || !snapshot.selected.length}
        onClick={() => props.onAccept(snapshot.selected.map(props.present))}
      >
        Use selection
      </Button>
      <Button type="button" tone="secondary" onClick={props.onCancel}>
        Cancel references
      </Button>
    </div>
  );
}
const compactInputStyle = {
  boxSizing: "border-box",
  position: "absolute",
  inset: 0,
  width: "100%",
  minWidth: 0,
  height: "100%",
  padding: "var(--cartulary-grid-cell-padding)",
  paddingInlineEnd: "2.5em",
  border: "none",
  background: "transparent",
  font: "inherit",
  color: "var(--ct-component-text-input-textColor)",
} satisfies CSSProperties;
