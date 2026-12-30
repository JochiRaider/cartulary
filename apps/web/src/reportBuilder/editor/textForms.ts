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
}

/** One use of a text tool, a menu or the `Start at` field. */
export type TextCommand =
  | { readonly kind: "form"; readonly form: TextForm }
  | { readonly kind: "language"; readonly language: CodeLanguage | null }
  | { readonly kind: "color"; readonly color: Color }
  | { readonly kind: "start"; readonly start: number };

/** The most digits a list's start has (REQ-RC-109). */
export const startDigits = 14;
