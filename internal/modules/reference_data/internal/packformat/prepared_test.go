package packformat

import (
	"bytes"
	"errors"
	"testing"
)

func TestPreparedBoundAndSchemaReferenceConfinement_Unit(t *testing.T) {
	// The format library owns the hint byte guard; the facade keeps its code.
	for _, size := range []int{0, BundleHintMaxBytes + 1} {
		var failure *Failure
		if _, err := DecodeHint(bytes.Repeat([]byte(" "), size)); !errors.As(err, &failure) || failure.Code != "bundle_hint_invalid" {
			t.Fatal("bundle hint isolated byte guard", size, err)
		}
	}
	if !documentSizeAdmitted(67108864, successfulEnvelopeMaxBytes) || documentSizeAdmitted(67108865, successfulEnvelopeMaxBytes) || documentSizeAdmitted(0, successfulEnvelopeMaxBytes) {
		t.Fatal("successful envelope isolated byte guard")
	}
	// A complete valid object cannot reach this defensive ceiling under its
	// nested limits. Exercise the isolated guard without weakening those limits.
	if !documentSizeAdmitted(71303168, preparedMaxBytes) || documentSizeAdmitted(71303169, preparedMaxBytes) || documentSizeAdmitted(0, preparedMaxBytes) {
		t.Fatal("prepared byte guard boundary")
	}
	for _, ref := range []any{"https://example.invalid/schema.json", "../manifest.v1.schema.json", "#/properties/id", true} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("unconfined projection reference accepted")
				}
			}()
			compileShape(map[string]any{"$ref": ref}, map[string]bool{})
		}()
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("cyclic projection reference accepted")
			}
		}()
		compileShape(map[string]any{"$ref": "inline.schema.json"}, nil)
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Error("reference with silently ignored siblings accepted")
			}
		}()
		compileShape(map[string]any{"$ref": "successful_envelope.v1.schema.json", "type": "string"}, map[string]bool{})
	}()
}
