import { cartularyFileChooserAttribute } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type RefObject,
  useId,
  useLayoutEffect,
  useState,
} from "react";
import { FieldLabel } from "./controls/controls";

/**
 * Choosing a file for a form whose command sends it (Design §12.5).
 *
 * The form's command stays available while no file is chosen. It calls
 * `take`, which returns the chosen file. With none, `take` returns null,
 * marks the chooser, shows the message at it and moves focus to it; the
 * message is the chooser's description, so the focus move presents it.
 * Choosing a file clears the message.
 */
export type FileSubmission = {
  readonly chooser: RefObject<HTMLInputElement | null>;
  /** A submission was refused for want of a file, and none is chosen since. */
  readonly missing: boolean;
  readonly take: () => File | null;
};

/**
 * `file` is the form's chosen file, held by its owner. `chooser` is the
 * native input, which the owner may also use as a focus target.
 */
export function useFileSubmission(
  file: File | null,
  chooser: RefObject<HTMLInputElement | null>,
): FileSubmission {
  const [refused, setRefused] = useState(false);
  // A refusal ends with the next choice: a later loss of that file is not one.
  if (refused && file !== null) setRefused(false);
  return {
    chooser,
    missing: refused && file === null,
    take() {
      if (file !== null) return file;
      setRefused(true);
      chooser.current?.focus();
      return null;
    },
  };
}

/**
 * The chooser of a file submission: the native file input, whose button the
 * control layer paints as a secondary button, with the chosen file's name
 * beside it. The name is the owner's, so it stays right when the owner keeps
 * or drops a file without the input's doing.
 */
export function FileChooser({
  submission,
  file,
  label,
  missingMessage,
  onChoose,
  accept,
  disabled,
  describedBy,
  testId,
  style,
}: {
  readonly submission: FileSubmission;
  readonly file: File | null;
  readonly label: string;
  /** Names the file to choose, such as "Select an incident bundle file." */
  readonly missingMessage: string;
  readonly onChoose: (file: File | null) => void;
  readonly accept?: string | undefined;
  readonly disabled?: boolean | undefined;
  /** The ID of the form's own help for this field. */
  readonly describedBy?: string | undefined;
  readonly testId?: string | undefined;
  /** Layout of the field in its form. */
  readonly style?: CSSProperties | undefined;
}) {
  const id = useId();
  const { chooser, missing } = submission;
  // When the owner lets go of the file, so does the input: the same file
  // can then be chosen again.
  useLayoutEffect(() => {
    if (file === null && chooser.current) chooser.current.value = "";
  }, [file, chooser]);
  return (
    <div style={{ ...fieldStyle, ...style }}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <div style={chooserRowStyle}>
        <input
          {...{ [cartularyFileChooserAttribute]: "" }}
          id={id}
          ref={chooser}
          type="file"
          accept={accept}
          disabled={disabled}
          data-testid={testId}
          aria-invalid={missing || undefined}
          aria-describedby={[
            `${id}-name`,
            describedBy,
            missing ? `${id}-missing` : undefined,
          ]
            .filter((part) => part !== undefined)
            .join(" ")}
          onChange={(event) => onChoose(event.currentTarget.files?.[0] ?? null)}
        />
        <span id={`${id}-name`} style={nameStyle}>
          {file === null ? "No file chosen" : file.name}
        </span>
      </div>
      {missing ? (
        <p id={`${id}-missing`} style={missingStyle}>
          {missingMessage}
        </p>
      ) : null}
    </div>
  );
}

const fieldStyle: CSSProperties = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
};
const chooserRowStyle: CSSProperties = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
  minInlineSize: 0,
};
const nameStyle: CSSProperties = {
  minInlineSize: 0,
  color: "var(--ct-colors-ink-muted)",
  overflowWrap: "anywhere",
};
const missingStyle: CSSProperties = {
  margin: 0,
  color: "var(--ct-colors-semantic-conflict)",
  fontWeight: "var(--ct-typography-compact-metadata-fontWeight)",
  overflowWrap: "anywhere",
};
