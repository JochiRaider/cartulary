package incidentbundles

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

const (
	ImportTransactionParticipantID = "incident_portability.import_v2"
	importTransactionInputSchema   = "cartulary.incident_portability_import_transaction_input.v2"
)

func ImportTransactionDescriptor() crossownertransaction.Descriptor {
	descriptor := crossownertransaction.Descriptor{
		ParticipantID:         ImportTransactionParticipantID,
		OwnerProfileID:        ProfileID,
		InputSchemaID:         importTransactionInputSchema,
		PrepareAlgorithmID:    "incident_portability.import_prepare_v2",
		ValidationAlgorithmID: "incident_portability.import_validate_v2",
		WriteAlgorithmID:      "incident_portability.import_write_v2",
		SerializationKeyKinds: []string{"incident_portability.incident"},
		OwnedStateFamilyIDs:   []string{"core.incident", "incident_portability.job"},
	}
	descriptor.ContractSHA256 = crossownertransaction.DescriptorDigest(descriptor)
	return descriptor
}

// ValidateImportTransactionInput is the closed, side-effect-free schema
// resolver for the Core incident import participant.
func ValidateImportTransactionInput(value any) bool {
	object, ok := value.(map[string]any)
	if !ok || len(object) != 4 || object["schema_id"] != importTransactionInputSchema {
		return false
	}
	for _, key := range []string{"incident_id", "job_id"} {
		text, ok := object[key].(string)
		if !ok {
			return false
		}
		id, err := uuid.Parse(text)
		if err != nil || id == uuid.Nil || id.String() != text {
			return false
		}
	}
	digest, ok := object["manifest_sha256"].(string)
	return ok && isLowerHexSHA256(digest)
}

type importTransactionResult struct {
	IncidentID uuid.UUID
}

type importReadCapability interface {
	crossownertransaction.ReadCapability
	ValidateIncidentBundleImport(context.Context, jobs.Execution) error
}

type importWriteCapability interface {
	crossownertransaction.WriteCapability
	ApplyIncidentBundleImport(context.Context, *preparedImport, importParams) (importTransactionResult, error)
}

type importTransactionReader struct {
	tx   pgx.Tx
	jobs interface {
		ValidateExecutionTx(context.Context, pgx.Tx, jobs.Execution) error
	}
}

type importTransactionWriter struct {
	tx       pgx.Tx
	importer importer
	jobs     interface {
		ExtensionFinalizationContextTx(context.Context, pgx.Tx, jobs.Execution) (jobs.ExtensionFinalizationContext, error)
	}
}

func (*importTransactionReader) ParticipantScope() string { return ImportTransactionParticipantID }
func (*importTransactionWriter) ParticipantScope() string { return ImportTransactionParticipantID }

// ValidateIncidentBundleImport proves only that the Job may still publish.
// Incident uniqueness is the writer's check: the coordinator replaces any owner
// error from Validate with an extension validation failure, which the Job then
// records as internal_error instead of duplicate_incident_id.
func (c *importTransactionReader) ValidateIncidentBundleImport(ctx context.Context, execution jobs.Execution) error {
	if c == nil || c.tx == nil || c.jobs == nil || execution.JobID() == uuid.Nil {
		return crossownertransaction.ErrUnavailable
	}
	return importExecutionError(c.jobs.ValidateExecutionTx(ctx, c.tx, execution))
}

// importExecutionError reports a Job that may no longer publish as a
// cancelled transaction, and passes any other error through.
func importExecutionError(err error) error {
	if errors.Is(err, jobs.ErrCancellationRequested) || errors.Is(err, jobs.ErrInvalidTransition) {
		return crossownertransaction.ErrCanceled
	}
	return err
}

// ApplyIncidentBundleImport writes the imported incident. Its first
// membership's audit row carries the request's client transaction identity,
// which the Job holds as its required idempotency identity.
func (c *importTransactionWriter) ApplyIncidentBundleImport(ctx context.Context, prepared *preparedImport, params importParams) (importTransactionResult, error) {
	if c == nil || c.tx == nil || c.jobs == nil || prepared == nil {
		return importTransactionResult{}, crossownertransaction.ErrUnavailable
	}
	job, err := c.jobs.ExtensionFinalizationContextTx(ctx, c.tx, params.Execution)
	if err != nil {
		return importTransactionResult{}, importExecutionError(err)
	}
	if job.ClientTxnID == "" {
		return importTransactionResult{}, errors.New("incident bundle import job has no client transaction identity")
	}
	params.ClientTxnID = &job.ClientTxnID
	incidentID, err := c.importer.applyPreparedImportTx(ctx, c.tx, prepared, params)
	if err != nil {
		return importTransactionResult{}, err
	}
	return importTransactionResult{IncidentID: incidentID}, nil
}

type importTransactionParticipant struct {
	prepared    *preparedImport
	params      importParams
	execution   jobs.Execution
	manifestSHA string
}

func newImportTransactionParticipant(prepared *preparedImport, params importParams, execution jobs.Execution, manifestSHA string) (*importTransactionParticipant, error) {
	if prepared == nil || prepared.IncidentID == uuid.Nil || params.ActorUserID == uuid.Nil ||
		execution.JobID() == uuid.Nil || manifestSHA == "" {
		return nil, ErrPortabilityPayload
	}
	return &importTransactionParticipant{
		prepared: prepared, params: params, execution: execution, manifestSHA: manifestSHA,
	}, nil
}

func (p *importTransactionParticipant) ID() string { return ImportTransactionParticipantID }

func (p *importTransactionParticipant) BuildInput(context.Context, crossownertransaction.OperationContext) (crossownertransaction.Input, error) {
	if p == nil || p.prepared == nil {
		return crossownertransaction.Input{}, ErrPortabilityPayload
	}
	payload, err := canonicaljson.MarshalExtension(map[string]any{
		"schema_id":       importTransactionInputSchema,
		"incident_id":     p.prepared.IncidentID.String(),
		"job_id":          p.execution.JobID().String(),
		"manifest_sha256": p.manifestSHA,
	})
	return crossownertransaction.Input{SchemaID: importTransactionInputSchema, CanonicalBytes: payload}, err
}

func (p *importTransactionParticipant) Prepare(context.Context, crossownertransaction.Invocation) (crossownertransaction.PrepareResult, error) {
	if p == nil || p.prepared == nil {
		return crossownertransaction.PrepareResult{}, ErrPortabilityPayload
	}
	return crossownertransaction.PrepareResult{SerializationKeys: []crossownertransaction.SerializationKey{{
		KeyKind: "incident_portability.incident", Key: p.prepared.IncidentID.String(),
	}}}, nil
}

func (p *importTransactionParticipant) Validate(ctx context.Context, invocation crossownertransaction.Invocation) (crossownertransaction.ValidationResult, error) {
	capability, ok := invocation.ReadAccess.(importReadCapability)
	if !ok {
		return crossownertransaction.ValidationResult{}, crossownertransaction.ErrUnavailable
	}
	if err := capability.ValidateIncidentBundleImport(ctx, p.execution); err != nil {
		return crossownertransaction.ValidationResult{}, err
	}
	return crossownertransaction.Valid(), nil
}

func (p *importTransactionParticipant) Write(ctx context.Context, invocation crossownertransaction.Invocation) (crossownertransaction.WriteResult, error) {
	capability, ok := invocation.WriteAccess.(importWriteCapability)
	if !ok {
		return crossownertransaction.WriteResult{}, crossownertransaction.ErrUnavailable
	}
	result, err := capability.ApplyIncidentBundleImport(ctx, p.prepared, p.params)
	if err != nil {
		return crossownertransaction.WriteResult{}, err
	}
	return crossownertransaction.Written(result), nil
}
