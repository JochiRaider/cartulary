import {
  normalizeContractText,
  requiredContractText,
  stringContractBounds,
} from "@cartulary/view-contracts/string-contracts";

/** email_address_v1, required for local authentication and provisioning. */
export function validateAccountEmail(input: string) {
  const text = normalizeContractText("email_address_v1", input);
  return {
    value: text.value,
    error: text.outcome === "value" ? null : "Enter a valid email address.",
  };
}

/** local_password_provision_v1 counts scalars and preserves the exact input. */
export function validateProvisioningPassword(value: string): string | null {
  if (requiredContractText("local_password_provision_v1", value) !== null)
    return null;
  const bounds = stringContractBounds("local_password_provision_v1");
  return `Use ${bounds.minScalars}–${bounds.maxScalars} characters, without control characters or only whitespace.`;
}

export { validateDisplayName as validateAccountDisplayName } from "../shared/displayName";
