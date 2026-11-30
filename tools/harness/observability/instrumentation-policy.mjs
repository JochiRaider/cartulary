import { readFileSync } from "node:fs";
import { validateSchemaSync } from "../contract/schema-registry.mjs";
import { semanticJSONDigest } from "../contract/semantic-json.mjs";

export function instrumentationPolicy() {
  const policy = JSON.parse(readFileSync(new URL("../../harness_instrumentation_policy.json", import.meta.url)));
  validateSchemaSync(policy.schema_id, policy);
  return { policy, digest: semanticJSONDigest(policy) };
}
