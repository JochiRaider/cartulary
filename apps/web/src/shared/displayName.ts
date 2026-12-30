import {
  normalizeContractText,
  stringContractBounds,
} from "@cartulary/view-contracts/string-contracts";

/** Words the outcome of display_name_line_v1, which a display name requires. */
export function validateDisplayName(input: string): {
  value: string;
  error: string | null;
} {
  const text = normalizeContractText("display_name_line_v1", input);
  switch (text.outcome) {
    case "value":
      return { value: text.value, error: null };
    case "empty":
      return { value: "", error: "Enter a display name." };
    case "control":
      return {
        value: "",
        error: "Remove control characters from the display name.",
      };
    default:
      return {
        value: "",
        error: `Use ${stringContractBounds("display_name_line_v1").maxScalars} characters or fewer.`,
      };
  }
}
