package packformat

import (
	"encoding/json"
	"errors"
)

type PortableVerificationContext struct {
	SchemaID            string `json:"schema_id"`
	ConfigurationSHA256 string `json:"configuration_sha256"`
	ClockTrusted        bool   `json:"clock_trusted"`
	TimeoutSeconds      int64  `json:"timeout_seconds"`
}

var portableContextShape = compileProjection("portable_verification_context.v1.schema.json")

func DecodePortableVerificationContext(data []byte) (PortableVerificationContext, error) {
	invalid := errors.New("reference pack: invalid frozen portable verification context")
	if _, ok := admitDocument(data, portableContextShape, portableContextMaxBytes); !ok {
		return PortableVerificationContext{}, invalid
	}
	var result PortableVerificationContext
	if err := json.Unmarshal(data, &result); err != nil {
		return PortableVerificationContext{}, invalid
	}
	return result, nil
}

const portableContextMaxBytes = 4096
