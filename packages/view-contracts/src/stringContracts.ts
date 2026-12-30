import {
  controlRanges,
  type StringContractId,
  type StringContractRules,
  stringContracts,
  whitespaceRanges,
} from "./generated/string-contracts.js";

/**
 * What a string contract makes of a text. "empty" means that nothing is left
 * after normalization: the field's binding decides whether that clears the
 * field or is refused. "unregistered" is a contract the registry does not
 * hold; no text passes it.
 */
export type ContractText = Readonly<{
  outcome: "value" | "empty" | "control" | "form" | "length" | "unregistered";
  value: string;
}>;

const refused = (outcome: ContractText["outcome"]): ContractText => ({
  outcome,
  value: "",
});

const contains = (
  ranges: readonly (readonly [number, number])[],
  scalar: string,
) => {
  const point = scalar.codePointAt(0) ?? 0;
  return ranges.some(([first, last]) => point >= first && point <= last);
};
const isWhitespace = (scalar: string) => contains(whitespaceRanges, scalar);

// A lone surrogate is no Unicode scalar and has no UTF-8 form.
const isLoneSurrogate = (scalar: string) => {
  const point = scalar.codePointAt(0) ?? 0;
  return point >= 0xd800 && point <= 0xdfff;
};

function registeredContract(contractId: string): StringContractRules | null {
  return Object.hasOwn(stringContracts, contractId)
    ? stringContracts[contractId as StringContractId]
    : null;
}

/** Trims by the registry's whitespace set; String.trim uses another one. */
function trimmed(scalars: readonly string[]): readonly string[] {
  let start = 0;
  let end = scalars.length;
  while (start < end && isWhitespace(scalars[start] ?? "")) start++;
  while (end > start && isWhitespace(scalars[end - 1] ?? "")) end--;
  return scalars.slice(start, end);
}

function collapsed(scalars: readonly string[]): readonly string[] {
  return scalars.flatMap((scalar, index) => {
    if (!isWhitespace(scalar)) return [scalar];
    return isWhitespace(scalars[index - 1] ?? "") ? [] : [" "];
  });
}

/**
 * Applies the steps that change text. Rejected control code points are looked
 * for before the text is trimmed, so trimming never hides one.
 */
function normalizedForm(
  contract: StringContractRules,
  raw: string,
): readonly string[] | null {
  let text = contract.nfc ? raw.normalize("NFC") : raw;
  if (contract.lineFeeds) text = text.replace(/\r\n?/gu, "\n");
  let scalars: readonly string[] = Array.from(text);
  if (
    scalars.some(
      (scalar) =>
        isLoneSurrogate(scalar) ||
        (contains(controlRanges, scalar) &&
          !contract.permittedControls.includes(scalar.codePointAt(0) ?? 0)),
    )
  )
    return null;
  if (contract.trims) scalars = trimmed(scalars);
  return contract.collapses ? collapsed(scalars) : scalars;
}

function passesRemainingCheck(
  check: StringContractRules["remainingCheck"],
  text: string,
  timezoneNames: ReadonlySet<string> | undefined,
): boolean {
  switch (check) {
    // The identifier's class decides the rest, which the entity owner checks.
    case "none":
    case "identifier_class":
      return true;
    case "email_address":
      return (
        /^[^@]+@[^@]+$/u.test(text) && !Array.from(text).some(isWhitespace)
      );
    case "timezone_name":
      return timezoneNames?.has(text) ?? false;
    case "not_only_whitespace":
      return !Array.from(text).every(isWhitespace);
  }
}

/**
 * Applies a Core 01 string contract to a text, by the same registry and the
 * same steps as the server. A caller that binds timezone_name_v1 supplies the
 * packaged names; without them no name is admitted.
 */
export function normalizeContractText(
  contractId: string,
  raw: string,
  timezoneNames?: ReadonlySet<string>,
): ContractText {
  const contract = registeredContract(contractId);
  if (!contract) return refused("unregistered");
  const scalars = normalizedForm(contract, raw);
  if (!scalars) return refused("control");
  if (scalars.length === 0 && contract.normalizedEmpty !== "value")
    return refused("empty");
  const value = scalars.join("");
  if (!passesRemainingCheck(contract.remainingCheck, value, timezoneNames))
    return refused("form");
  if (
    scalars.length < contract.minScalars ||
    scalars.length > contract.maxScalars
  )
    return refused("length");
  return { outcome: "value", value };
}

/** The normalized text where a contract's text is required, or null. */
export function requiredContractText(
  contractId: StringContractId,
  raw: string,
): string | null {
  const text = normalizeContractText(contractId, raw);
  return text.outcome === "value" ? text.value : null;
}

/** The scalar bounds of a contract, for messages that name them. */
export function stringContractBounds(
  contractId: string,
): Readonly<{ minScalars: number; maxScalars: number }> {
  const contract = registeredContract(contractId);
  return {
    minScalars: contract?.minScalars ?? 0,
    maxScalars: contract?.maxScalars ?? 0,
  };
}

/**
 * Strips the registry's whitespace around a typed scalar, such as a date or a
 * number, whose own grammar decides the rest. Text has contracts instead.
 */
export function trimScalarInput(raw: string): string {
  return trimmed(Array.from(raw)).join("");
}

/**
 * Normalizes text that no string contract binds, such as an operand compared
 * with stored text: the rules of the single-line contracts and no bound.
 */
export function normalizeLineText(raw: string): ContractText {
  const scalars = normalizedForm(stringContracts.display_name_line_v1, raw);
  if (!scalars) return refused("control");
  return scalars.length === 0
    ? refused("empty")
    : { outcome: "value", value: scalars.join("") };
}
