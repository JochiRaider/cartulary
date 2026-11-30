import path from "node:path";
import os from "node:os";
import { readImmutableLocalFile } from "../../runtime/secure-local-files.mjs";
import { parseStrictJSON } from "../../contract/strict-json.mjs";
import validateHarnessReviewRegistry from "../../contract/generated/schema-validators/validateCartularyHarnessReviewRegistry.cjs";
import validateUiReviewSession from "../../contract/generated/schema-validators/validateCartularyUiReviewSession.cjs";
import { assertSchema } from "../../contract/schema-validation.mjs";
export function readRegistry(locatorFile) {
  const locator = parseStrictJSON(readImmutableLocalFile(locatorFile).toString());
  assertSchema(validateUiReviewSession, locator);
  const file = path.join(os.tmpdir(), `cartulary-ui-review-${process.getuid()}`, `${locator.session_id.slice(9)}.json`);
  const record = parseStrictJSON(readImmutableLocalFile(file).toString());
  assertSchema(validateHarnessReviewRegistry, record);
  return record;
}
