import path from "node:path";

import { secureMkdir, secureWriteFile } from "../../contract/artifact-writer.mjs";
import { prettyJSONString } from "../../contract/harness-contract.mjs";
import { assertSchema } from "../../contract/schema-validation.mjs";

/**
 * Write `value` to `file` as redacted, indented JSON, creating the file's
 * directory, once it satisfies the generated validator `validate`. Every
 * summary the test-output tools write has a schema its writer knows, so the
 * writer passes the validator it imports.
 */
export function writeValidatedJson(file, validate, value) {
  assertSchema(validate, value);
  secureMkdir(path.dirname(file));
  secureWriteFile(file, prettyJSONString(value));
}
