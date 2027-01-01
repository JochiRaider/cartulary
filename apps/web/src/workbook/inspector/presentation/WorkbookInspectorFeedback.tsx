import { cartularyTypeRoleStyle } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type KeyboardEvent,
  type ReactNode,
  useEffect,
  useRef,
} from "react";
import { Button, DisclosureSummary } from "../../../shared/controls/controls";
import { useWorkbookInspectorNotice } from "../useWorkbookInspectorNotice";
import type {
  WorkbookInspectorErrorPresentation,
  WorkbookInspectorFeedback,
  WorkbookInspectorNotice,
} from "../workbookInspectorErrorModel";
import type { WorkbookInspectorTechnicalField } from "./workbookInspectorPresentationModel";

export function WorkbookInspectorCompactMetadata({
  children,
}: {
  readonly children: ReactNode;
}) {
  return <div style={compactMetadataStyle}>{children}</div>;
}

// These are owner-produced technical values, never historical source values.
const technicalMetadataSurface: Readonly<Record<string, string>> = {
  "Record ID": "technical-record-id",
  "Actor ID": "technical-actor-id",
  "Source actor ID": "technical-source-actor-id",
  "History reference": "technical-history-reference",
  "History item": "technical-history-reference",
  "History entry": "technical-history-entry",
  "Change set ID": "technical-change-set-id",
};

/**
 * One Escape collapses the innermost expanded native disclosure holding the
 * keyboard target inside the handler's element and returns focus to its
 * summary (Design §§8.5, 12.7). A collapsed disclosure is no longer a layer:
 * focus left on its summary resolves the next expanded ancestor, then the
 * caller's own dismissal. Consumes the event only when it collapsed one.
 */
export function dismissWorkbookDisclosure(
  event: KeyboardEvent<HTMLElement>,
): boolean {
  if (
    event.key !== "Escape" ||
    event.defaultPrevented ||
    event.nativeEvent.isComposing ||
    !(event.target instanceof Element)
  )
    return false;
  const disclosure = event.target.closest("details[open]");
  if (
    !(disclosure instanceof HTMLDetailsElement) ||
    !event.currentTarget.contains(disclosure)
  )
    return false;
  event.preventDefault();
  event.stopPropagation();
  disclosure.open = false;
  disclosure.querySelector<HTMLElement>(":scope > summary")?.focus();
  return true;
}

export function WorkbookInspectorTechnicalDetails({
  children,
  fields,
  label = "Technical details",
}: {
  readonly children?: ReactNode;
  readonly fields: readonly WorkbookInspectorTechnicalField[];
  readonly label?: string;
}) {
  if (fields.length === 0) return null;
  return (
    <details style={technicalDetailsStyle}>
      <DisclosureSummary>{label}</DisclosureSummary>
      {children}
      <dl style={technicalListStyle}>
        {fields.map((field) => (
          <div key={field.label}>
            <dt style={technicalTermStyle}>{field.label}</dt>
            <dd
              data-generated-metadata={
                field.generatedMetadata ?? technicalMetadataSurface[field.label]
              }
              style={technicalValueStyle}
            >
              {field.value}
            </dd>
          </div>
        ))}
      </dl>
    </details>
  );
}

export function WorkbookInspectorPublicError({
  error,
  announce = true,
  testId,
}: {
  readonly announce?: boolean;
  readonly error: WorkbookInspectorErrorPresentation;
  readonly testId?: string | undefined;
}) {
  return (
    <div
      aria-live={announce ? "assertive" : undefined}
      data-testid={testId}
      role={announce ? "alert" : undefined}
      style={publicErrorStyle}
    >
      <p style={messageStyle}>{error.primaryMessage}</p>
      <WorkbookInspectorTechnicalDetails fields={error.technicalFields} />
    </div>
  );
}

export function WorkbookInspectorFeedbackView({
  feedback,
  neutralStyle,
  testId,
  announce = true,
}: {
  readonly feedback: WorkbookInspectorFeedback | null;
  readonly neutralStyle?: CSSProperties | undefined;
  readonly testId?: string | undefined;
  readonly announce?: boolean;
}) {
  if (feedback === null) return null;
  if (feedback.kind === "error") {
    return (
      <WorkbookInspectorPublicError
        error={feedback.error}
        testId={testId}
        announce={announce}
      />
    );
  }
  return (
    <p
      aria-live={
        announce && feedback.announcement === "polite" ? "polite" : undefined
      }
      data-testid={testId}
      role={
        announce && feedback.announcement === "polite" ? "status" : undefined
      }
      style={neutralStyle}
    >
      {feedback.message}
    </p>
  );
}

export function WorkbookInspectorNoticeView({
  notice,
  consume,
  messageStyle,
  visible = true,
}: {
  readonly notice: WorkbookInspectorNotice;
  readonly consume: (notice: WorkbookInspectorNotice) => boolean;
  /** How a message that is not an error is laid out among its neighbours. */
  readonly messageStyle?: CSSProperties | undefined;
  readonly visible?: boolean;
}) {
  const emission = useWorkbookInspectorNotice(notice, consume);
  const message =
    emission?.feedback.kind === "error"
      ? emission.feedback.error.primaryMessage
      : emission?.feedback.message;
  return (
    <>
      {visible ? (
        <WorkbookInspectorFeedbackView
          feedback={notice.feedback}
          neutralStyle={messageStyle}
          announce={false}
        />
      ) : null}
      <span
        style={{
          position: "absolute",
          inlineSize: 1,
          blockSize: 1,
          overflow: "hidden",
          clipPath: "inset(50%)",
        }}
        role={emission?.announcement === "assertive" ? "alert" : "status"}
        aria-live={
          emission?.announcement === "assertive" ? "assertive" : "polite"
        }
        aria-atomic="true"
      >
        <span
          key={
            emission ? `${emission.attemptId}:${emission.transitionId}` : "idle"
          }
        >
          {message}
        </span>
      </span>
    </>
  );
}

export function WorkbookInspectorConfirmation({
  cancelLabel = "Cancel",
  cancelTestId,
  confirmDisabled = false,
  confirmLabel,
  confirmTestId,
  destructive = false,
  onCancel,
  onConfirm,
  operation,
  subject,
  technicalFields = [],
  testId,
}: {
  readonly cancelLabel?: string | undefined;
  readonly cancelTestId?: string | undefined;
  // Disables only the confirming action; Cancel stays available so focus
  // never leaves an open confirmation.
  readonly confirmDisabled?: boolean | undefined;
  readonly confirmLabel: string;
  readonly confirmTestId?: string | undefined;
  readonly destructive?: boolean | undefined;
  readonly onCancel: () => void;
  readonly onConfirm: () => void;
  readonly operation: string;
  readonly subject: string;
  readonly technicalFields?: readonly WorkbookInspectorTechnicalField[];
  readonly testId?: string | undefined;
}) {
  const safeControlRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    safeControlRef.current?.focus({ preventScroll: true });
  }, []);
  const cancel = () => onCancel();
  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    event.stopPropagation();
    cancel();
  };
  return (
    <div
      aria-label={`${operation} confirmation`}
      data-testid={testId}
      role="alertdialog"
      style={confirmationStyle}
      onKeyDown={handleKeyDown}
    >
      <p style={confirmationTextStyle}>
        {operation} <strong>{subject}</strong>?
      </p>
      <WorkbookInspectorTechnicalDetails fields={technicalFields} />
      <div style={confirmationActionsStyle}>
        <Button
          data-testid={cancelTestId}
          ref={safeControlRef}
          tone="secondary"
          onClick={cancel}
        >
          {cancelLabel}
        </Button>
        <Button
          data-testid={confirmTestId}
          disabled={confirmDisabled}
          tone={destructive ? "danger" : "primary"}
          onClick={onConfirm}
        >
          {confirmLabel}
        </Button>
      </div>
    </div>
  );
}

const compactMetadataStyle = {
  ...cartularyTypeRoleStyle("compact-metadata"),
  display: "flex",
  flexWrap: "wrap" as const,
  gap: "var(--ct-spacing-xs)",
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;
const messageStyle = { margin: 0 } satisfies CSSProperties;
const publicErrorStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  color: "var(--ct-colors-semantic-conflict)",
} satisfies CSSProperties;
const technicalDetailsStyle = {
  ...cartularyTypeRoleStyle("metadata"),
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;
const technicalListStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  marginBlockEnd: 0,
} satisfies CSSProperties;
const technicalTermStyle = {
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;
const technicalValueStyle = {
  ...cartularyTypeRoleStyle("mono"),
  margin: 0,
  overflowWrap: "anywhere" as const,
} satisfies CSSProperties;
const confirmationStyle = {
  display: "grid",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-sm)",
  border: "var(--ct-border-hairline)",
  borderColor: "var(--ct-colors-semantic-caution)",
  borderRadius: "var(--ct-rounded-sm)",
  background: "var(--ct-colors-surface-2)",
} satisfies CSSProperties;
const confirmationTextStyle = { margin: 0 } satisfies CSSProperties;
const confirmationActionsStyle = {
  display: "flex",
  justifyContent: "flex-end",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;
