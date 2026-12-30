import { timezoneNameRegistry } from "@cartulary/protocol-ts/http";
import { normalizeContractText } from "@cartulary/view-contracts/string-contracts";

/** Exact packaged membership; host Intl/tzdb is not an admission authority. */
const timezoneNames: ReadonlySet<string> = new Set(
  timezoneNameRegistry.identifiers.map((item) => item.name),
);

/** Applies the string contract that a workbook field or action declares. */
export const normalizeWorkbookContractText = (
  contractId: string,
  raw: string,
) => normalizeContractText(contractId, raw, timezoneNames);
