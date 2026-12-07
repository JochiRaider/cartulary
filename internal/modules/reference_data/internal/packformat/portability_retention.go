package packformat

import (
	"errors"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	"github.com/google/uuid"
)

var portabilityInputShape = compileProjection("portability_input.v3.schema.json")
var portabilityResolutionShape = compileProjection("portability_resolution.v1.schema.json")
var errPortabilityRetention = errors.New("reference pack: invalid portability retention evidence")

type PortabilityInput struct {
	IncidentID        uuid.UUID
	SourceOperationID uuid.UUID
	Content           PortableContent
}

func decodePortabilityObject(data []byte, rule *shape) (map[string]any, error) {
	document, ok := admission{shape: rule, maxBytes: unboundedDocument}.object(data)
	if !ok {
		return nil, errPortabilityRetention
	}
	return document, nil
}

// Admission and recovery validate frozen input without fabricating a terminal
// resolution for a private or aborted cohort.
func DecodePortabilityInput(input []byte, refs PortableReferences) (PortabilityInput, error) {
	invalid := func() (PortabilityInput, error) { return PortabilityInput{}, errPortabilityRetention }
	in, err := decodePortabilityObject(input, portabilityInputShape)
	if err != nil {
		return invalid()
	}
	incident, incidentOK := documentUUID(in["incident_id"])
	source, sourceOK := documentUUID(in["source_operation_id"])
	if !incidentOK || !sourceOK {
		return invalid()
	}
	canonical, err := canonicaljson.Marshal(refs)
	if err != nil || in["catalog_sha256"] != Digest(canonical) {
		return invalid()
	}
	contentBytes, err := canonicaljson.Marshal(in["content_manifest"])
	if err != nil {
		return invalid()
	}
	content, err := DecodePortableContent(contentBytes, refs)
	if err != nil {
		return invalid()
	}
	return PortabilityInput{incident, source, content}, nil
}

func ValidatePortabilityRetention(input, result []byte, refs PortableReferences) error {
	in, err := DecodePortabilityInput(input, refs)
	if err != nil {
		return err
	}
	required := RequiredPortableVersions(in.Content, refs)
	out, err := decodePortabilityObject(result, portabilityResolutionShape)
	if err != nil {
		return err
	}
	versions := out["versions"].([]any)
	if len(versions) != len(refs.Versions) {
		return errPortabilityRetention
	}
	for index, item := range versions {
		v := item.(map[string]any)
		if v["pack_key"] != refs.Versions[index].Key || v["pack_version"] != refs.Versions[index].Version || v["available"].(bool) != (v["reason_code"] == nil) || required[refs.Versions[index].Key+"\x00"+refs.Versions[index].Version] && !v["available"].(bool) {
			return errPortabilityRetention
		}
	}
	return nil
}
