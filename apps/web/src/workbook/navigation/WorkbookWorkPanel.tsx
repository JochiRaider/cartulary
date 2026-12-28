import { workbookNavigationStatusTestId } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type RefCallback,
  type RefObject,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import {
  Button,
  DisclosureSummary,
  MenuItem,
} from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { useWorkbookSecondaryPanel } from "../../shared/WorkbookRecoveryBoundary";
import { useWorkbookCommand } from "../commands/WorkbookCommands";
import {
  workbookFormHeadingStyle,
  workbookTypography,
} from "../components/workbookFormStyles";
import {
  fixedMenuFrameStyle,
  menuStyle,
} from "../components/workbookGridControlStyles";
import { useWorkbookMenuPlacement } from "../layout/useWorkbookMenuPlacement";
import { WorkbookAuxiliaryDock } from "../layout/WorkbookAuxiliaryDock";
import {
  decisionsViewSchemaId,
  handoffViewSchemaId,
  listWorkbookSurfaceRegistryEntries,
  statusReviewViewSchemaId,
  taskRequestsViewSchemaId,
} from "../models/workbookSurfaceRegistry";
import { visuallyHiddenStyle } from "../utils/workbookStyles";
import { useWorkPinRemovalFocus } from "./useWorkPinRemovalFocus";
import {
  type WorkbookSessionPin,
  workbookPinIdentity,
} from "./WorkbookSessionNavigation";
import { useWorkbookWorkbench } from "./WorkbookWorkbenchContext";

const subscribeEmpty = () => () => {};
const emptySnapshot = () => null;
export function WorkbookWorkControls() {
  const workbench = useWorkbookWorkbench();
  const state = useSyncExternalStore(
    workbench?.session.subscribe ?? subscribeEmpty,
    workbench?.session.getSnapshot ?? emptySnapshot,
  );
  const [open, setOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const dock = useRef<HTMLElement>(null);
  const close = () => setOpen(false);
  const coordinated = useWorkbookSecondaryPanel(open, close);
  const before = useRef(false);
  const focusedOpening = useRef(false);
  if (!open) focusedOpening.current = false;
  useLayoutEffect(() => {
    if (!state?.readable) setOpen(false);
  }, [state?.readable]);
  useLayoutEffect(() => {
    if (
      before.current &&
      !open &&
      !coordinated.current &&
      document.activeElement === document.body
    )
      trigger.current?.focus();
    before.current = open;
  }, [open, coordinated]);
  useWorkbookCommand({
    id: "work.open",
    family: "Follow up",
    label: "Open Work",
    terms: ["session", "working set", "pins", "tasks"],
    targetKind: "shell",
    availability: () =>
      state?.readable ? null : "Incident access is being checked.",
    invoke: () => {
      setOpen(true);
      return true;
    },
  });
  useWorkbookCommand({
    id: "view.return",
    family: "View",
    label: "Return to previous context",
    terms: ["back", "navigation"],
    targetKind: "shell",
    availability: () =>
      state?.trail.length
        ? null
        : "There is no previous context in this session.",
    invoke: () => {
      workbench?.returnToOrigin();
      return true;
    },
  });
  if (!workbench || !state) return null;
  return (
    <>
      <Button
        tone="quiet"
        ref={trigger}
        aria-expanded={open}
        data-grid-editor-external-action="true"
        onClick={() => setOpen((value) => !value)}
      >
        Work
      </Button>
      {open && state.readable ? (
        <WorkbookAuxiliaryDock
          ref={dock}
          label="Work"
          onClose={close}
          onNavigationClose={() => {
            coordinated.current = true;
            setOpen(false);
          }}
        >
          <WorkContents
            onClose={close}
            focusedOpening={focusedOpening}
            dockRef={dock}
          />
        </WorkbookAuxiliaryDock>
      ) : null}
    </>
  );
}
function WorkContents({
  onClose,
  focusedOpening,
  dockRef,
}: {
  readonly onClose: () => void;
  readonly focusedOpening: { current: boolean };
  readonly dockRef: RefObject<HTMLElement | null>;
}) {
  const workbench = useWorkbookWorkbench();
  const state = useSyncExternalStore(
    workbench?.session.subscribe ?? subscribeEmpty,
    workbench?.session.getSnapshot ?? emptySnapshot,
  );
  const heading = useRef<HTMLHeadingElement>(null);
  const pinView = useRef<HTMLButtonElement>(null);
  const removal = useWorkPinRemovalFocus(workbench?.session, dockRef, pinView);
  useLayoutEffect(() => {
    if (!focusedOpening.current) {
      heading.current?.focus();
      focusedOpening.current = true;
    }
  }, [focusedOpening]);
  if (!workbench || !state?.readable) return null;
  return (
    <div>
      <style>{`
        [data-work-pin-removal-focus]:focus {
          outline: var(--ct-component-focus-ring-border);
          outline-offset: var(--ct-component-focus-ring-offset);
        }
      `}</style>
      <header
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
        }}
      >
        <h2 style={workbookFormHeadingStyle} ref={heading} tabIndex={-1}>
          Work
        </h2>
        <Button tone="quiet" onClick={onClose}>
          Close Work
        </Button>
      </header>
      <h3 style={workbookFormHeadingStyle}>Session working set</h3>
      <p>Session only · {state.pins.length}/20 pins</p>
      <p>
        To keep something beyond this session, use Notes, Task Requests,
        Decisions or a saved view.
      </p>
      <Button tone="quiet" ref={pinView} onClick={workbench.pinCurrentView}>
        {workbench.pinViewLabel}
      </Button>
      <p role="status">{state.message}</p>
      {state.pins.length ? (
        <ol
          aria-label="Session pins"
          style={{ paddingInlineStart: "var(--ct-spacing-xl)", minWidth: 0 }}
        >
          {state.pins.map((pin) => (
            <WorkPinItem
              key={workbookPinIdentity(pin)}
              pin={pin}
              pending={state.pending}
              open={() => workbench.openPin(pin)}
              remove={(source) => removal.remove(pin, source)}
              removeRef={removal.buttonRef(workbookPinIdentity(pin))}
            />
          ))}
        </ol>
      ) : (
        <p>No pins yet. Pin a view here or a record from its inspector.</p>
      )}
      <h3 style={workbookFormHeadingStyle}>Coordination</h3>
      <nav aria-label="Coordination views">
        {[
          ["Task Requests", taskRequestsViewSchemaId],
          ["Decisions", decisionsViewSchemaId],
          ["Handoffs", handoffViewSchemaId],
          ["Status Reviews", statusReviewViewSchemaId],
        ].map(([label, id]) => (
          <p key={id}>
            <Button
              tone="quiet"
              data-workbook-navigation="true"
              onClick={() => {
                workbench.open({
                  sheetRef: { kind: "view_schema", id: id ?? "" },
                });
              }}
            >
              {label}
            </Button>
          </p>
        ))}
      </nav>
    </div>
  );
}

const pinTextStyle = {
  minWidth: 0,
  maxWidth: "100%",
  whiteSpace: "normal",
  overflowWrap: "anywhere",
} satisfies CSSProperties;

function WorkPinItem({
  pin,
  pending,
  open,
  remove,
  removeRef,
}: {
  readonly pin: WorkbookSessionPin;
  readonly pending: boolean;
  readonly open: () => void;
  readonly remove: (source: HTMLButtonElement) => void;
  readonly removeRef: RefCallback<HTMLButtonElement>;
}) {
  const labelId = useId();
  const contextId = useId();
  const label = pin.unavailable ? "Unavailable item" : pin.label;
  const sheet = pin.sheetRef;
  const surface =
    sheet.kind === "view_schema"
      ? listWorkbookSurfaceRegistryEntries().find(
          (entry) => entry.viewSchemaId === sheet.id,
        )?.title
      : undefined;
  const kind =
    sheet.kind === "saved_view"
      ? "Saved view"
      : sheet.kind === "extension_workspace"
        ? "Extension root"
        : pin.recordId
          ? "Record"
          : "Base surface";
  const context = surface ? `${surface} · ${kind}` : kind;
  const identity: readonly (readonly [string, string])[] =
    sheet.kind === "extension_workspace"
      ? [
          ["Extension profile", sheet.extension_profile_id],
          ["Workspace", sheet.workspace_key],
        ]
      : sheet.kind === "saved_view"
        ? [["Saved view ID", sheet.id]]
        : [
            ["View schema", sheet.id],
            ...(pin.recordId ? [["Record ID", pin.recordId] as const] : []),
          ];
  return (
    <li
      aria-labelledby={labelId}
      style={{ ...pinTextStyle, marginBlockEnd: "var(--ct-spacing-md)" }}
    >
      <Button
        tone="quiet"
        id={labelId}
        style={{
          ...pinTextStyle,
          textAlign: "start",
          justifyContent: "flex-start",
        }}
        aria-describedby={pin.unavailable ? undefined : contextId}
        disabled={pending}
        data-workbook-navigation="true"
        onClick={open}
      >
        {label}
      </Button>
      {!pin.unavailable ? (
        <div
          id={contextId}
          style={{ ...workbookTypography("metadata"), ...pinTextStyle }}
        >
          {context}
        </div>
      ) : null}
      <div
        style={{
          display: "flex",
          flexWrap: "wrap",
          alignItems: "start",
          gap: "var(--ct-spacing-xs)",
          minWidth: 0,
        }}
      >
        <Button
          tone="quiet"
          ref={removeRef}
          aria-label={`Remove ${label} from working set`}
          aria-describedby={pin.unavailable ? undefined : contextId}
          onClick={(event) => remove(event.currentTarget)}
        >
          Remove
        </Button>
        {!pin.unavailable ? (
          <details style={{ ...pinTextStyle, flex: "1 1 auto" }}>
            <DisclosureSummary aria-label={`Identity for ${label}`}>
              Identity
            </DisclosureSummary>
            <dl
              style={{
                ...workbookTypography("metadata"),
                ...pinTextStyle,
                marginBlock: "var(--ct-spacing-xs)",
              }}
            >
              {identity.map(([name, value]) => (
                <div key={name}>
                  <dt>{name}</dt>
                  <dd style={{ ...pinTextStyle, marginInlineStart: 0 }}>
                    {value}
                  </dd>
                </div>
              ))}
            </dl>
          </details>
        ) : null}
      </div>
    </li>
  );
}
/** Navigation owns feedback; footer placement never changes the active surface's tracks. */
export function WorkbookNavigationStatus({
  compact = false,
}: {
  readonly compact?: boolean;
}) {
  const workbench = useWorkbookWorkbench();
  const state = useSyncExternalStore(
    workbench?.session.subscribe ?? subscribeEmpty,
    workbench?.session.getSnapshot ?? emptySnapshot,
  );
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  useWorkbookMenuPlacement(open, panel, trigger);
  useLayoutEffect(() => {
    if (!state?.readable) setOpen(false);
  }, [state?.readable]);
  useLayoutEffect(() => {
    if (open) panel.current?.focus({ preventScroll: true });
  }, [open]);
  useEffect(() => {
    if (!open) return;
    const outside = (event: PointerEvent) => {
      if (event.target instanceof Node && !root.current?.contains(event.target))
        setOpen(false);
    };
    document.addEventListener("pointerdown", outside);
    return () => document.removeEventListener("pointerdown", outside);
  }, [open]);
  if (!workbench || !state?.readable) return null;
  const pending = state.outcome === "pending" || state.outcome === "admitted";
  const message = pending
    ? "Opening destination…"
    : (workbench.message ??
      // A pivot or hand-off names its destination and filter once it arrives.
      workbench.arrival ??
      (state.outcome === "failed"
        ? "Navigation failed."
        : state.outcome === "cancelled"
          ? "Navigation cancelled."
          : state.outcome === "succeeded"
            ? "Destination ready."
            : "No navigation in progress."));
  const close = () => {
    setOpen(false);
    trigger.current?.focus({ preventScroll: true });
  };
  return (
    <div
      ref={root}
      data-workbook-navigation="true"
      data-workbook-navigation-feedback="true"
      data-testid={workbookNavigationStatusTestId()}
      data-navigation-attempt-id={state.attemptId}
      data-navigation-outcome={state.outcome}
      style={{ ...fixedMenuFrameStyle, marginInlineStart: "auto" }}
    >
      <Button
        tone="quiet"
        ref={trigger}
        aria-label="Navigation"
        aria-expanded={open}
        aria-haspopup="dialog"
        title={message}
        onClick={() => setOpen(!open)}
      >
        {compact ? "Nav" : "Navigation"}
        <span
          aria-hidden="true"
          style={{ display: "inline-block", inlineSize: "1em" }}
        >
          {pending
            ? "…"
            : workbench.message || state.outcome === "failed"
              ? "!"
              : ""}
        </span>
      </Button>
      <span
        role="status"
        aria-label="Navigation updates"
        style={visuallyHiddenStyle}
      >
        {message}
      </span>
      {open ? (
        <div
          ref={panel}
          popover="manual"
          role="dialog"
          aria-label="Navigation details"
          tabIndex={-1}
          style={menuStyle}
          onKeyDown={(event) => {
            if (event.key === "Escape") {
              event.preventDefault();
              event.stopPropagation();
              close();
            }
          }}
          onBlur={(event) => {
            if (
              event.relatedTarget instanceof Node &&
              !root.current?.contains(event.relatedTarget)
            )
              setOpen(false);
          }}
        >
          <p>{message}</p>
          {pending || workbench.message ? (
            <Button
              tone="quiet"
              onClick={() => {
                workbench.cancelNavigation();
                panel.current?.focus({ preventScroll: true });
              }}
            >
              {pending ? "Cancel navigation" : "Dismiss navigation message"}
            </Button>
          ) : null}
          {workbench.retry ? (
            <Button
              tone="quiet"
              onClick={() => {
                workbench.retry?.();
                panel.current?.focus({ preventScroll: true });
              }}
            >
              Retry navigation
            </Button>
          ) : null}
          {workbench.openBase ? (
            <Button
              tone="quiet"
              onClick={() => {
                workbench.openBase?.();
                panel.current?.focus({ preventScroll: true });
              }}
            >
              Open base view
            </Button>
          ) : null}
          <Button tone="quiet" onClick={close}>
            Close navigation details
          </Button>
        </div>
      ) : null}
    </div>
  );
}

export function WorkbookReturnControl() {
  const workbench = useWorkbookWorkbench();
  const state = useSyncExternalStore(
    workbench?.session.subscribe ?? subscribeEmpty,
    workbench?.session.getSnapshot ?? emptySnapshot,
  );
  if (!workbench || !state) return null;
  return (
    <div style={{ display: "flex", gap: "var(--ct-spacing-xs)" }}>
      <Button
        tone="quiet"
        disabled={!state.readable || !state.trail.length || state.pending}
        data-workbook-navigation="true"
        onClick={() => workbench.returnToOrigin()}
      >
        <Icon id="return" />
        Return
      </Button>
      <details style={{ position: "relative" }}>
        {/* These options are a menu drawn as a disclosure. Until they are a
            menu of the layer they keep their own glyph and show no marker. */}
        <DisclosureSummary
          style={{ listStyle: "none" }}
          aria-label="Return options"
        >
          ▾
        </DisclosureSummary>
        <MenuItem
          style={returnAndInspectLayoutStyle}
          disabled={
            !state.readable || !state.trail.at(-1)?.recordId || state.pending
          }
          data-workbook-navigation="true"
          onClick={(event) => {
            event.currentTarget.closest("details")?.removeAttribute("open");
            workbench.returnToOrigin(true);
          }}
        >
          Return and inspect
        </MenuItem>
      </details>
    </div>
  );
}

// Layout only: the one item of the Return control's menu, below its summary.
const returnAndInspectLayoutStyle = {
  position: "absolute",
  insetBlockStart: "100%",
  insetInlineStart: 0,
  zIndex: 30,
  inlineSize: "max-content",
  whiteSpace: "nowrap",
} satisfies CSSProperties;
