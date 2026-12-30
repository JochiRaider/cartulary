// What the ribbon's text tools show and ask for while a text block is edited
// in place (Design §13.2; Report Composition REQ-RC-109). The slide text
// editor reads the state out of its selection and carries out the commands;
// neither the ribbon nor the canvas knows how it does so.

import type { CodeLanguage, Color } from "@cartulary/slide-kit";

/** A form a text tool gives and takes away. */
export type TextForm =
  | "bold"
  | "italic"
  | "code"
  | "bullets"
  | "numbers"
  | "code_block"
  | "strip"
  | "table"
  | "badge"
  | "swatch";

export interface TextFormState {
  /** The forms the whole selection has. */
  readonly selected: ReadonlySet<TextForm>;
  /** The forms the selection can be given, or already has. */
  readonly available: ReadonlySet<TextForm>;
  /** With the caret in code blocks: their language, null for none and
   * undefined when they differ. */
  readonly language: { readonly value: CodeLanguage | null | undefined } | null;
  /** With the caret in badges, swatches or strip segments: their color,
   * undefined when they differ. */
  readonly color: { readonly value: Color | undefined } | null;
  /** With the caret in a numbered list: the number it starts from, null when
   * its first item is not numbered with one. */
  readonly start: { readonly value: number | null } | null;
  /** With the caret or selected cells in a table: whether its first row holds
   * headings, and the part of its width that the caret's column takes. */
  readonly table: {
    readonly header: boolean;
    readonly columnPercent: number;
  } | null;
}

/** A command on a table by the caret's cell or the selected cells. */
export type TableCommand =
  | {
      readonly kind:
        | "row_above"
        | "row_below"
        | "column_left"
        | "column_right"
        | "remove_rows"
        | "remove_columns"
        | "header_row";
    }
  | { readonly kind: "column_width"; readonly percent: number };

/** One use of a text tool, a menu or a field of the ribbon. */
export type TextCommand =
  | { readonly kind: "form"; readonly form: TextForm }
  | { readonly kind: "language"; readonly language: CodeLanguage | null }
  | { readonly kind: "color"; readonly color: Color }
  | { readonly kind: "start"; readonly start: number }
  | TableCommand;

/** The commands of the `Rows and columns` menu that add or remove. */
export const cellCommands = {
  row_above: "Row above",
  row_below: "Row below",
  column_left: "Column left",
  column_right: "Column right",
  remove_rows: "Remove rows",
  remove_columns: "Remove columns",
} as const;

export const isTableCommand = (command: TextCommand): command is TableCommand =>
  command.kind in cellCommands ||
  command.kind === "header_row" ||
  command.kind === "column_width";

/** The most digits a list's start has (REQ-RC-109). */
export const startDigits = 14;
