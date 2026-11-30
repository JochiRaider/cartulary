import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { validateInspectorFieldLayouts } from "../design-presentation/design-presentation.mjs";
import validateDesignPresentation from "../../contract/generated/schema-validators/validateCartularyDesignPresentation.cjs";
import { assertSchema } from "../../contract/schema-validation.mjs";
test("inspector presentation v2 rejects invalid authored field layouts", () => {
  const root = path.resolve(import.meta.dirname, "../../../..");
  const presentation = JSON.parse(readFileSync(path.join(root, "contracts/design/presentation.v2.json"), "utf8"));
  const layouts = presentation.inspector.field_layout_overrides;
  const viewSchemas = path.join(root, "contracts/view-schemas");
  assertSchema(validateDesignPresentation, presentation);
  validateInspectorFieldLayouts(layouts, viewSchemas);
  for (const candidate of [
    [...layouts, { ...layouts[0], layout: "narrative" }],
    [{ ...layouts[0], view_schema_id: "unknown" }],
    [{ ...layouts[0], field_key: "timeline.nonexistent" }],
    [{ ...layouts[0], layout: "unknown" }],
  ])
    assert.throws(() => validateInspectorFieldLayouts(candidate, viewSchemas));
  const unknownLayout = structuredClone(presentation);
  unknownLayout.inspector.field_layout_overrides[0].layout = "unknown";
  assert.throws(() => assertSchema(validateDesignPresentation, unknownLayout));
});
