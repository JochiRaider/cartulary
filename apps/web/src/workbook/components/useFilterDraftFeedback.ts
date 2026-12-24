import type { ViewContract } from "@cartulary/view-contracts";
import {
  type AriaAttributes,
  type CSSProperties,
  useId,
  useState,
} from "react";
import {
  type FilterDraft,
  type FilterDraftControl,
  type FilterDraftValidation,
  validateFilterDraft,
} from "../models/workbookQuery";

export type FilterFeedbackFor = (
  control: FilterDraftControl,
) => Pick<AriaAttributes, "aria-invalid" | "aria-describedby">;

/**
 * How a filter form states what its draft still needs. `hint` is the
 * requirement before the analyst has entered anything; `error` is the same
 * requirement once they have (Design §12.8).
 */
export type FilterFeedbackPosture = "none" | "hint" | "error";

export type FilterDraftFeedback = {
  readonly validation: FilterDraftValidation;
  readonly posture: FilterFeedbackPosture;
  /** Attributes of the element that holds the message. */
  readonly messageProps: {
    readonly id: string;
    readonly role: "status";
    readonly "aria-atomic": true;
    readonly "data-filter-feedback": FilterFeedbackPosture;
    readonly style: CSSProperties;
  };
  readonly message: string;
  /** Attributes of a control the message is about. */
  readonly feedbackFor: FilterFeedbackFor;
  /** The analyst changed the operand of the current field and operator. */
  readonly operandEdited: () => void;
  /** The form starts again on a new draft, as when it is reset. */
  readonly startOver: () => void;
};

/**
 * One use of a filter form: `key` changes when the form opens, closes or
 * turns to another filter, and `entered` says whether the draft it starts
 * with holds a value the analyst entered before, as a stored filter does.
 */
export type FilterFormSession = {
  readonly key: string;
  readonly entered: boolean;
};

const newDraftSession: FilterFormSession = { key: "", entered: false };

/**
 * Validates a filter draft and decides how the form says so. The analyst has
 * entered the operand of one field and operator when they edited it, or when
 * the session began with it. Choosing another field or operator, or a new
 * session on a new draft, starts over, so a form opens on an error only for a
 * value that was entered before.
 */
export function useFilterDraftFeedback(
  contract: ViewContract,
  draft: FilterDraft,
  session: FilterFormSession = newDraftSession,
): FilterDraftFeedback {
  const id = useId();
  const subject = `${draft.fieldKey}:${draft.op}`;
  const begin = () => ({
    session: session.key,
    subject: session.entered ? subject : null,
  });
  const [entered, setEntered] = useState(begin);
  // A new session replaces what the last one recorded, in this render.
  const current = entered.session === session.key ? entered : begin();
  if (current !== entered) setEntered(current);
  const validation = validateFilterDraft(contract, draft);
  const posture: FilterFeedbackPosture =
    validation.kind === "valid"
      ? "none"
      : current.subject === subject
        ? "error"
        : "hint";
  return {
    validation,
    posture,
    message: validation.kind === "invalid" ? validation.message : "",
    messageProps: {
      id,
      role: "status",
      "aria-atomic": true,
      "data-filter-feedback": posture,
      style: posture === "error" ? errorStyle : hintStyle,
    },
    feedbackFor: (control) =>
      validation.kind === "invalid" &&
      (validation.controls.includes(control) ||
        (control.startsWith("member:") &&
          validation.controls.includes("value") &&
          !validation.controls.some((key) => key.startsWith("member:"))))
        ? {
            ...(posture === "error" ? { "aria-invalid": true } : {}),
            "aria-describedby": id,
          }
        : {},
    operandEdited: () => setEntered({ session: session.key, subject }),
    startOver: () => setEntered({ session: session.key, subject: null }),
  };
}

const messageStyle = { margin: 0, fontSize: "0.8rem" } satisfies CSSProperties;

const hintStyle = {
  ...messageStyle,
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;

const errorStyle = {
  ...messageStyle,
  color: "var(--ct-colors-semantic-conflict)",
  fontWeight: 700,
} satisfies CSSProperties;
