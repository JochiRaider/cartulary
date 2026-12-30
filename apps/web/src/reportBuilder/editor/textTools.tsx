// The ribbon's text tools, shown while a text block is edited in place
// (Design §13.2). Each acts on the text's selection and gives focus back to
// the text, so pressing one with the pointer never takes focus from it.

import type { CodeLanguage, Color } from "@cartulary/slide-kit";
import {
  type ReportBuilderSelector,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  type FocusEventHandler,
  type ReactNode,
  type Ref,
  useId,
  useState,
} from "react";

import {
  FieldGroup,
  FieldLabel,
  TextField,
} from "../../shared/controls/controls";
import type { IconId } from "../../shared/controls/icons";
import { MenuButton } from "../MenuButton";
import { colorNames } from "./imageParts";
import { ToolButton, ToolToggle } from "./ToolButton";
import {
  startDigits,
  type TextCommand,
  type TextForm,
  type TextFormState,
} from "./textForms";

interface FormTool {
  readonly form: TextForm;
  readonly label: string;
  readonly icon: IconId;
  readonly testId: ReportBuilderSelector;
}

const formGroups: readonly {
  readonly label: string;
  readonly tools: readonly FormTool[];
}[] = [
  {
    label: "Text form",
    tools: [
      { form: "bold", label: "Bold", icon: "bold", testId: "text-bold" },
      {
        form: "italic",
        label: "Italic",
        icon: "italic",
        testId: "text-italic",
      },
      { form: "code", label: "Code", icon: "inline_code", testId: "text-code" },
    ],
  },
  {
    label: "Line form",
    tools: [
      {
        form: "bullets",
        label: "Bulleted list",
        icon: "bulleted_list",
        testId: "text-bullets",
      },
      {
        form: "numbers",
        label: "Numbered list",
        icon: "numbered_list",
        testId: "text-numbers",
      },
      {
        form: "code_block",
        label: "Code block",
        icon: "code_block",
        testId: "text-code-block",
      },
      { form: "strip", label: "Strip", icon: "strip", testId: "text-strip" },
    ],
  },
  {
    label: "Labels",
    tools: [
      { form: "badge", label: "Badge", icon: "badge", testId: "text-badge" },
      {
        form: "swatch",
        label: "Swatch",
        icon: "swatch",
        testId: "text-swatch",
      },
    ],
  },
];

const languageNames: Readonly<Record<CodeLanguage, string>> = {
  powershell: "PowerShell",
  shell: "Shell",
  kql: "KQL",
  spl: "SPL",
  log: "Log",
  json: "JSON",
  sql: "SQL",
};

const entries = <K extends string>(names: Readonly<Record<K, string>>) =>
  Object.entries(names) as [K, string][];

/** The number a numbered list starts from. Enter sets it. */
function StartField({
  start,
  onStart,
  onReturn,
}: {
  readonly start: number | null;
  readonly onStart: (start: number) => void;
  readonly onReturn: () => void;
}) {
  const id = useId();
  // What is typed until Enter sets it; leaving the field without Enter
  // keeps the list's own number.
  const [typed, setTyped] = useState<string | null>(null);
  return (
    <span className="rb-canvas-field">
      <FieldLabel htmlFor={id} row="command">
        Start at
      </FieldLabel>
      <TextField
        autoComplete="off"
        className="rb-text-start"
        data-testid={reportBuilderTestId("text-start")}
        id={id}
        inputMode="numeric"
        maxLength={startDigits}
        onBlur={() => setTyped(null)}
        onChange={(event) => setTyped(event.target.value.replaceAll(/\D/g, ""))}
        onKeyDown={(event) => {
          if (event.key !== "Enter" || event.nativeEvent.isComposing) return;
          event.preventDefault();
          if (typed === null || typed === "") onReturn();
          else onStart(Number(typed));
        }}
        value={typed ?? start?.toString() ?? ""}
      />
    </span>
  );
}

export function TextTools({
  forms,
  onCommand,
  onReturn,
  onDone,
  onBlur,
  ref,
  children,
}: {
  /** What the text's selection has; null until the editor is open. */
  readonly forms: TextFormState | null;
  /** Acts on the selection and returns focus to the text. */
  readonly onCommand: (command: TextCommand) => void;
  /** Returns focus to the text. */
  readonly onReturn: () => void;
  /** Ends the edit, with focus on the block. */
  readonly onDone: () => void;
  readonly onBlur: FocusEventHandler<HTMLDivElement>;
  readonly ref: Ref<HTMLDivElement>;
  /** Further tools for the block. */
  readonly children?: ReactNode;
}) {
  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: its parts are the controls; it only watches focus among them.
    <div
      className="rb-ribbon-tools"
      onBlur={onBlur}
      onKeyDown={(event) => {
        // An open menu closes first (Design §8.5).
        if (
          event.key !== "Escape" ||
          event.defaultPrevented ||
          event.nativeEvent.isComposing
        )
          return;
        event.preventDefault();
        event.stopPropagation();
        onReturn();
      }}
      onMouseDown={(event) => {
        // Focus, and with it the text's selection, stays where it is.
        if (!(event.target instanceof HTMLInputElement)) event.preventDefault();
      }}
      ref={ref}
    >
      {formGroups.map((group) => (
        <FieldGroup
          aria-label={group.label}
          className="rb-ribbon-group"
          key={group.label}
        >
          {group.tools.map(({ form, label, icon, testId }) => (
            <ToolToggle
              enabled={forms?.available.has(form) ?? false}
              icon={icon}
              key={form}
              label={label}
              onClick={() => onCommand({ kind: "form", form })}
              pressed={forms?.selected.has(form) ?? false}
              testId={reportBuilderTestId(testId)}
            />
          ))}
        </FieldGroup>
      ))}
      {forms !== null && (forms.language || forms.color || forms.start) ? (
        <FieldGroup aria-label="At the caret" className="rb-ribbon-group">
          {forms.language ? (
            <MenuButton
              icon="code_language"
              items={[
                {
                  key: "none",
                  label: "No language",
                  checked: forms.language.value === null,
                  onSelect: () =>
                    onCommand({ kind: "language", language: null }),
                },
                ...entries(languageNames).map(([language, label]) => ({
                  key: language,
                  label,
                  checked: forms.language?.value === language,
                  onSelect: () => onCommand({ kind: "language", language }),
                })),
              ]}
              label="Language"
              testId={reportBuilderTestId("text-language")}
            />
          ) : null}
          {forms.color ? (
            <MenuButton
              icon="color"
              items={entries<Color>(colorNames).map(([color, label]) => ({
                key: color,
                label,
                checked: forms.color?.value === color,
                onSelect: () => onCommand({ kind: "color", color }),
              }))}
              label="Color"
              testId={reportBuilderTestId("text-color")}
            />
          ) : null}
          {forms.start ? (
            <StartField
              onReturn={onReturn}
              onStart={(start) => onCommand({ kind: "start", start })}
              start={forms.start.value}
            />
          ) : null}
        </FieldGroup>
      ) : null}
      {children}
      <FieldGroup aria-label="Text edit" className="rb-ribbon-group">
        <ToolButton
          icon="done"
          label="Done"
          onPress={onDone}
          testId={reportBuilderTestId("text-done")}
        />
      </FieldGroup>
    </div>
  );
}
