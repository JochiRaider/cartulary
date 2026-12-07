package packformat

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
)

// OperationInput is the current closed durable operation format shared by
// startup admission and execution. Content profiles are validated on their
// manifests and sets; operation inputs contain references, not nested entries.
type OperationInput struct {
	SchemaID            string    `json:"schema_id"`
	Contract            string    `json:"pack_contract_version"`
	Kind                string    `json:"kind"`
	AdmittedAt          time.Time `json:"admitted_at"`
	PackSetID           *string   `json:"pack_set_id"`
	SetRevision         int64     `json:"set_revision"`
	ConfigurationSHA256 string    `json:"configuration_sha256"`
	ClockTrusted        bool      `json:"clock_trusted"`
	TimeoutSeconds      int64     `json:"timeout_seconds"`
	ContainerReference  *string   `json:"container_reference"`
	ContainerSHA256     *string   `json:"container_sha256"`
	ContainerBytes      *int64    `json:"container_bytes"`
}

// operationInputKinds are the operation kinds whose frozen input is an
// OperationInputSchemaID object, as the contract's kind list declares them. The
// two other stored kinds carry their own input contract: reconcile
// (ReconciliationSchemaID or RootBootstrapSchemaID) and portable_retention
// (PortabilityInputSchemaID).
func operationInputKinds() []string {
	return []string{"import", "reverify", "refresh", "activate", "disable", "remove", "integrity"}
}

func DecodeOperationInput(data []byte) (OperationInput, error) {
	var value OperationInput
	// The operation-input contract states its import and integrity cases with
	// conditional keywords, which the shape language does not compile. The
	// shared rule admits the bytes, and the member checks follow here.
	object, ok := admission{maxBytes: unboundedDocument}.object(data)
	if !ok || len(object) != 12 {
		return value, errors.New("reference pack: invalid retained operation input")
	}
	for _, name := range []string{"schema_id", "pack_contract_version", "kind", "admitted_at", "set_revision", "configuration_sha256", "clock_trusted", "timeout_seconds"} {
		if object[name] == nil {
			return value, errors.New("reference pack: incomplete retained operation input")
		}
	}
	for _, name := range []string{"pack_set_id", "container_reference", "container_sha256", "container_bytes"} {
		if _, ok := object[name]; !ok {
			return value, errors.New("reference pack: omitted nullable operation input")
		}
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, err
	}
	if value.Contract != ContractID || value.SchemaID != OperationInputSchemaID || value.AdmittedAt.IsZero() || !VerificationSeconds.Admits(value.TimeoutSeconds) || !slices.Contains(operationInputKinds(), value.Kind) || (value.PackSetID == nil && value.Kind != "integrity" || value.PackSetID != nil && !validOperationSetID(*value.PackSetID)) || value.SetRevision < 1 || !validOperationDigest(value.ConfigurationSHA256) {
		return value, errors.New("reference pack: invalid retained operation input")
	}
	if value.Kind == "import" {
		if value.ContainerReference == nil || value.ContainerSHA256 == nil || value.ContainerBytes == nil || *value.ContainerBytes < 0 || !validOperationDigest(*value.ContainerSHA256) {
			return value, errors.New("reference pack: incomplete retained import input")
		}
		if *value.ContainerReference == "" {
			return value, errors.New("reference pack: empty retained input reference")
		}
	} else if value.ContainerReference != nil || value.ContainerSHA256 != nil || value.ContainerBytes != nil {
		return value, errors.New("reference pack: unexpected retained upload input")
	}
	return value, nil
}

func validOperationDigest(value string) bool {
	_, ok := formatschema.HexBytes(value, 32)
	return ok
}

func validOperationSetID(value string) bool {
	return strings.HasPrefix(value, "rpset_") && validOperationDigest(strings.TrimPrefix(value, "rpset_"))
}

var reconciliationInputShape = compileProjection("reconciliation.v2.schema.json")
var rootBootstrapInputShape = compileProjection("root_bootstrap.v2.schema.json")

// Schema IDs of the frozen inputs that operations retain. Each is written by
// one operation kind and read back by ValidateRetainedOperationInput.
const (
	OperationInputSchemaID   = "cartulary.reference_pack_operation_input.v4"
	PortabilityInputSchemaID = "cartulary.reference_pack_portability_input.v3"
	ReconciliationSchemaID   = "cartulary.reference_pack_reconciliation.v2"
	RootBootstrapSchemaID    = "cartulary.reference_pack_root_bootstrap.v2"
)

// ValidateRetainedOperationInput admits every current durable operation input,
// including completed bootstrap and Base reconciliation operations. Unknown and
// predecessor contracts fail closed regardless of their operation's terminality.
// It dispatches on the schema id of an object that the shared rule has
// admitted, so no lenient decoder reads retained bytes first.
func ValidateRetainedOperationInput(data []byte) error {
	header, ok := admission{maxBytes: unboundedDocument}.object(data)
	if !ok {
		return errors.New("reference pack: invalid retained operation input")
	}
	schemaID, _ := header["schema_id"].(string)
	switch schemaID {
	case OperationInputSchemaID:
		_, err := DecodeOperationInput(data)
		return err
	case PortabilityInputSchemaID:
		_, err := decodePortabilityObject(data, portabilityInputShape)
		return err
	case ReconciliationSchemaID:
		_, err := decodePortabilityObject(data, reconciliationInputShape)
		return err
	case RootBootstrapSchemaID:
		_, err := decodePortabilityObject(data, rootBootstrapInputShape)
		return err
	default:
		return errors.New("reference pack: unsupported retained operation input contract")
	}
}
