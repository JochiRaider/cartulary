package operator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/gen/contractreferencepacks"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// referencePackInternalReasons is the closed internal_error registry of
// RP-REQ-182, written out here so that a change to the command's reasons is a
// change to this list too.
var referencePackInternalReasons = []string{
	"configuration_unavailable", "schema_not_ready", "retained_state_unavailable", "process_lease_unavailable",
	"storage_unavailable", "admission_failed", "observation_failed", "job_execution_failed",
}

// requireReferencePackResult checks one line of the command's stdout: it is
// one canonical JSON object and a line feed, it conforms to the packaged
// result schema, and an internal_error carries a reason of the closed
// registry.
func requireReferencePackResult(t *testing.T, stdout []byte) referencePackOperatorResult {
	t.Helper()
	artifact, ok := contractreferencepacks.Index["contracts/reference-packs/operator_result.v1.schema.json"]
	var projected, emitted any
	if !ok || json.Unmarshal([]byte(artifact.JSON), &projected) != nil {
		t.Fatal("operator result schema is not packaged")
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	location := "https://reference-packs.invalid/operator_result.v1.schema.json"
	if err := compiler.AddResource(location, projected); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(location)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout, &emitted); err != nil {
		t.Fatal("result is not JSON", string(stdout), err)
	}
	if err := schema.Validate(emitted); err != nil {
		t.Fatal("result violates its packaged schema", string(stdout), err)
	}
	var result referencePackOperatorResult
	if err := json.Unmarshal(stdout, &result); err != nil {
		t.Fatal(err)
	}
	if canonical, err := canonicaljson.Marshal(result); err != nil || !bytes.Equal(stdout, append(canonical, '\n')) {
		t.Fatal("result is not one canonical JSON object and a line feed", string(stdout), err)
	}
	if referencePackTestCode(result.ErrorCode) == "internal_error" && !slices.Contains(referencePackInternalReasons, referencePackTestCode(result.ReasonCode)) {
		t.Fatal("internal_error reason outside the closed registry", string(stdout))
	}
	return result
}
