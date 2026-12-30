import { stringContractBounds } from "@cartulary/view-contracts/string-contracts";
import { normalizeWorkbookContractText } from "../adapters/workbookStringContracts";

/**
 * Applies a declared string contract and words its refusal. Empty text comes
 * back as an empty value, which the field's binding clears or refuses. Raw
 * authoring never passes through this in place.
 */
export function normalizeWorkbookAuthoringText(
  raw: string,
  contract: string,
): { readonly value: string; readonly error?: string } {
  const text = normalizeWorkbookContractText(contract, raw);
  switch (text.outcome) {
    case "value":
    case "empty":
      return { value: text.value };
    case "control":
      return { value: raw, error: "Remove unsupported control characters." };
    case "length":
      return {
        value: raw,
        error: `Use at most ${stringContractBounds(contract).maxScalars} characters.`,
      };
    case "form":
      return {
        value: raw,
        error:
          contract === "timezone_name_v1"
            ? "Enter an available IANA timezone name."
            : "Enter a valid email address.",
      };
    case "unregistered":
      return { value: raw, error: "This text contract is unavailable." };
  }
}

// Blank space may disable submission. Controls still need a validation
// error, and format characters such as U+FEFF are significant label data.
export function blankTagLabel(raw: string) {
  return normalizeWorkbookContractText("tag_label_v1", raw).outcome === "empty";
}

export function normalizeTagLabel(raw: string) {
  return normalizeWorkbookAuthoringText(raw, "tag_label_v1");
}

export function validWorkbookTimestamp(value: unknown): value is string {
  if (typeof value !== "string") return false;
  const m =
    /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.\d{1,9})?(?:Z|([+-])(\d{2}):(\d{2}))$/u.exec(
      value,
    );
  if (!m) return false;
  const year = Number(m[1]),
    month = Number(m[2]),
    day = Number(m[3]);
  const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
  const days = [31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  return (
    month >= 1 &&
    month <= 12 &&
    day >= 1 &&
    day <= (days[month - 1] ?? 0) &&
    Number(m[4]) < 24 &&
    Number(m[5]) < 60 &&
    Number(m[6]) < 60 &&
    Number(m[8] ?? 0) < 24 &&
    Number(m[9] ?? 0) < 60 &&
    !Number.isNaN(Date.parse(value))
  );
}
export const exactWorkbookReferenceId = (raw: string) =>
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/u.test(raw);
