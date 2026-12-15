package incidentbundles

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

const (
	portabilityModeNoAuthoritativeState = "no_authoritative_incident_state"
	portabilityModeParticipant          = "participant"
	portabilityModeBlockedWhenPresent   = "blocked_when_present"

	ClaimStateClaimed               = "claimed"
	ClaimStateUnclaimed             = "unclaimed"
	ClaimStateRecognizedUnclaimable = "recognized_unclaimable"

	ExtensionExportResultSchema  = "cartulary.extension_portability_export_result.v2"
	ExtensionImportResultSchema  = "cartulary.extension_portability_import_preparation_result.v2"
	extensionMemberCatalogSchema = "cartulary.incident_bundle_extension_members.v2"
)

// The portability verdicts. A participant, or the provider of its
// dependencies, reports only ErrPortabilityLimit and ErrPortabilityPayload; the
// unexported verdicts are the orchestrator's own, so no other package can
// create one. errPortabilityUnavailable is a profile with portable state and
// no claimed participant; a capability that cannot serve a claimed profile is
// a wiring fault and returns a plain error.
var (
	errPortabilityUnavailable = errors.New("extension_state_unavailable_for_portability")
	errPortabilityBlocked     = errors.New("extension_portability_blocked")
	ErrPortabilityPayload     = errors.New("extension_portability_payload_invalid")
	ErrPortabilityLimit       = errors.New("extension_portability_input_limit")
	errPortabilityResult      = errors.New("extension_portability_result_invalid")
)

// ExtensionPolicy is the Incident Bundles owner's immutable view of one
// Extensions declaration. Application composition translates the registry
// projection and resolved serving claim into this shape.
type ExtensionPolicy struct {
	ProfileID  string
	ClaimState string
	// ContractMajor is absent (zero) only for recognized-unclaimable profiles.
	// Such a policy never emits a payload or invokes a profile participant.
	ContractMajor          int
	Mode                   string
	ParticipantID          string
	ParticipantSHA256      string
	ParticipantSchemaID    string
	Export                 PortabilityOperationPolicy
	Import                 PortabilityOperationPolicy
	AuthoritativeFamilyIDs []string
	BlockingFamilyIDs      []string
}

type PortabilityOperationPolicy struct {
	OutputSchemaID     string
	StateFamilyIDs     []string
	MaximumInputBytes  int64
	MaximumOutputBytes int64
	MaximumItems       int
}

// maxPortabilityItems bounds the items a participant policy may admit per
// operation.
const maxPortabilityItems = 1 << 20

func validPortabilityOperation(policy PortabilityOperationPolicy) bool {
	return policy.OutputSchemaID != "" && policy.MaximumInputBytes > 0 &&
		policy.MaximumInputBytes <= incidentportability.MaxControlMemberBytes && policy.MaximumOutputBytes >= 0 &&
		policy.MaximumOutputBytes <= incidentportability.MaxControlMemberBytes && policy.MaximumItems >= 0 && policy.MaximumItems <= maxPortabilityItems
}

// StatePresence is the declarative storage-binding port. Implementations count
// retained authoritative members only and never invoke profile workers,
// migrations, probes, or participant code.
type StatePresence interface {
	AuthoritativeStatePresent(context.Context, StatePresenceQuery, uuid.UUID, string, []string) (bool, error)
}

// StatePresenceQuery is the transaction-bound read capability supplied by the
// Incident Bundles owner to declarative extension state bindings.
type StatePresenceQuery interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

// ExportSnapshotQuery is available only to application assembly and the owner's
// physical capability factory. Participant code receives the refined logical
// capability, never this query interface or a transaction handle.
type ExportSnapshotQuery interface {
	StatePresenceQuery
	incidentportability.Queryer
}

type ExportReadCapability interface {
	ProfileScope() string
	IncidentScope() uuid.UUID
}

type ExportReadFactory interface {
	ForSnapshot(ExportSnapshotQuery, uuid.UUID, string, []string) (ExportReadCapability, error)
}

type ExportInvocation struct {
	ProfileID     string
	ContractMajor int
	ClaimState    string
	IncidentID    uuid.UUID
	ReadAccess    ExportReadCapability
	Members       incidentportability.MemberWriter
	Actors        incidentportability.ActorReferences
}

type ExportResult struct {
	SchemaID        string
	Kind            string
	ContentSchemaID string
	ContractMajor   int
	StateVersion    int
}

type PortabilityImportContext struct {
	OperationID string
	IncidentID  uuid.UUID
	ActorUserID uuid.UUID
	Actors      sourceport.ActorCatalog
	// PreparedSources exposes this operation's completed core source
	// preparation to application composition, which reuses it for extension
	// dependencies instead of preparing the same members again.
	PreparedSources PreparedSourceValues
}

// PreparedSourceValues looks up one core source family's admitted preparation
// for the same import operation.
type PreparedSourceValues interface {
	PreparedSourceValue(familyID string) (any, bool)
}

// ImportDependencyAccess is refined by each owner to the admitted logical source
// dependencies it needs. The participant never receives the whole bundle.
type ImportDependencyAccess interface {
	ProfileScope() string
	IncidentScope() uuid.UUID
}
type ImportDependencyFactory interface {
	ForImport(context.Context, PortabilityImportContext, incidentportability.MemberReader, string) (ImportDependencyAccess, error)
}

// PreparationMembers holds derived, operation-owned scratch inputs. It is
// sealed after preparation and abandoned after either commit or rollback; it
// never becomes an incident artifact or an exported bundle member.
type PreparationMembers interface {
	incidentportability.MemberReader
	incidentportability.MemberWriter
}

type ImportInvocation struct {
	PreparationMembers PreparationMembers
	Dependencies       ImportDependencyAccess
	PortabilityImportContext
	ProfileID       string
	ContractMajor   int
	ClaimState      string
	StateVersion    int
	ContentSchemaID string
	CatalogSHA256   string
	Members         incidentportability.MemberReader
}

type ImportPreparation struct {
	SchemaID               string
	Status                 string
	ParticipantInput       []byte
	ParticipantInputSHA256 string
	StagedOutputRefs       []string
	TransactionParticipant crossownertransaction.Participant
}

// ExtensionParticipant is the closed, owner-injected portability specialization.
// Export and import preparation are separate methods and result shapes.
type ExtensionParticipant interface {
	ID() string
	ContractSHA256() string
	SpecializationSchemaID() string
	Export(context.Context, ExportInvocation) (ExportResult, error)
	PrepareImport(context.Context, ImportInvocation, *PortabilityStagedOutputScope) (ImportPreparation, error)
}

// PortabilityStagedOutputScope exposes only non-authorizing logical references
// to participant code. The underlying staging identity remains private to the
// shared staged-object owner and is retained solely for abandon/transfer.
type PortabilityStagedOutputScope struct {
	scope        *stagedobjects.Scope
	references   []stagedobjects.Reference
	budget       *participantBudget
	publications []stagedobjects.Publication
}

// memberBudget is the byte and member allowance every participant of one
// import shares.
type memberBudget struct{ bytes, members int64 }

// participantBudget bounds one participant's import output. What its staged
// output scope and its preparation store hold together counts against its
// declared item limit and against the allowance all participants share. Past
// either, the participant fails ErrPortabilityLimit, which the orchestrator
// attributes to its profile as extension_payload.resource_bounded (Core 01
// §3.3.6.2, REQ-01-640).
type participantBudget struct {
	shared *memberBudget
	items  int
}

// remaining returns the bytes the participant's next output may hold.
func (b *participantBudget) remaining() (int64, error) {
	if b.items <= 0 || b.shared.members <= 0 {
		return 0, ErrPortabilityLimit
	}
	return b.shared.bytes, nil
}

func (b *participantBudget) room(int, int64) (int64, error) { return b.remaining() }

func (b *participantBudget) exceeded() error { return ErrPortabilityLimit }

func (b *participantBudget) took(bytes int64) {
	b.shared.bytes -= bytes
	b.shared.members--
	b.items--
}

func (s *PortabilityStagedOutputScope) Allocate(ctx context.Context, operationID string, resource stagedobjects.ResourceBinding, payload []byte) (string, error) {
	if s == nil || s.scope == nil || s.budget == nil || !resource.Valid() {
		return "", stagedobjects.ErrScopeDenied
	}
	remaining, err := s.budget.remaining()
	if err != nil {
		return "", err
	}
	if int64(len(payload)) > remaining || int64(len(payload)) > incidentportability.MaxControlMemberBytes {
		return "", ErrPortabilityLimit
	}
	stagingID, err := s.scope.Allocate(ctx, operationID, payload)
	if err != nil {
		return "", err
	}
	s.budget.took(int64(len(payload)))
	s.references = append(s.references, stagedobjects.Reference{StagingID: stagingID})
	s.publications = append(s.publications, stagedobjects.Publication{StagingID: stagingID, ResourceKind: resource.Kind, ResourceID: resource.ID, ByteSize: int64(len(payload)), SHA256: hashHex(payload)})
	return stagedOutputLogicalRef(stagingID), nil
}

// AllocateStream retains bytes under the operation lease and returns a logical
// content binding. Physical identity and publication remain with shared owners.
func (s *PortabilityStagedOutputScope) AllocateStream(ctx context.Context, operationID string, resource stagedobjects.ResourceBinding, source io.Reader, maximumBytes int64) (string, stagedobjects.ContentBinding, error) {
	if s == nil || s.scope == nil || s.budget == nil || !resource.Valid() {
		return "", stagedobjects.ContentBinding{}, stagedobjects.ErrScopeDenied
	}
	remaining, err := s.budget.remaining()
	if err != nil {
		return "", stagedobjects.ContentBinding{}, err
	}
	if maximumBytes < 0 || maximumBytes > remaining {
		return "", stagedobjects.ContentBinding{}, ErrPortabilityLimit
	}
	sealed, err := s.scope.AllocateStream(ctx, operationID, source, maximumBytes)
	if err != nil {
		return "", stagedobjects.ContentBinding{}, err
	}
	s.budget.took(sealed.ByteSize)
	s.references = append(s.references, sealed.Reference)
	s.publications = append(s.publications, stagedobjects.Publication{StagingID: sealed.StagingID, ResourceKind: resource.Kind, ResourceID: resource.ID, ByteSize: sealed.ByteSize, SHA256: sealed.SHA256})
	return stagedOutputLogicalRef(sealed.StagingID), sealed.ContentBinding, nil
}

func (s *PortabilityStagedOutputScope) Refs() []string {
	if s == nil {
		return nil
	}
	result := make([]string, len(s.references))
	for index, reference := range s.references {
		result[index] = stagedOutputLogicalRef(reference.StagingID)
	}
	sort.Strings(result)
	return result
}

type preparedPortability struct {
	Participants      []crossownertransaction.Participant
	Publications      []stagedobjects.PublicationPlan
	scopes            []*stagedobjects.Scope
	preparationScopes []*stagedobjects.Scope
	allocator         stagedobjects.StreamAllocator
	references        []stagedobjects.Reference
}

func (p *preparedPortability) abandon(ctx context.Context) error {
	var joined error
	for _, scope := range p.preparationScopes {
		joined = errors.Join(joined, scope.Abandon(ctx))
	}
	p.preparationScopes = nil
	for _, scope := range p.scopes {
		joined = errors.Join(joined, scope.Abandon(ctx))
	}
	for _, reference := range p.references {
		joined = errors.Join(joined, p.allocator.Abandon(ctx, reference))
	}
	p.scopes = nil
	p.Publications = nil
	p.Participants = nil
	p.references = nil
	return joined
}

func (p *preparedPortability) committed(ctx context.Context) error {
	var joined error
	for _, scope := range p.preparationScopes {
		joined = errors.Join(joined, scope.Abandon(ctx))
	}
	p.preparationScopes = nil
	p.scopes = nil
	p.references = nil
	p.Publications = nil
	p.Participants = nil
	return joined
}

type PortabilityOrchestrator struct {
	policies     []ExtensionPolicy
	presence     StatePresence
	participants map[string]ExtensionParticipant
	allocator    stagedobjects.StreamAllocator
	reads        ExportReadFactory
	dependencies ImportDependencyFactory
	limits       Limits
	timeout      time.Duration
	grace        time.Duration
	fatalSink    func(error)
}

type PortabilityOptions struct {
	Policies     []ExtensionPolicy
	Presence     StatePresence
	Participants []ExtensionParticipant
	// Allocator stages each participant's import preparation and outputs.
	Allocator          stagedobjects.StreamAllocator
	SnapshotReads      ExportReadFactory
	ImportDependencies ImportDependencyFactory
	Limits             Limits
	// ParticipantTimeout is timeouts.extensions.portability_participant_seconds.
	// CancellationGrace and FatalSink follow EXT-REQ-215; deadlines read the
	// process monotonic clock.
	ParticipantTimeout time.Duration
	CancellationGrace  time.Duration
	FatalSink          func(error)
}

func NewPortabilityOrchestrator(options PortabilityOptions) (*PortabilityOrchestrator, error) {
	policies, presence, participants, allocator := options.Policies, options.Presence, options.Participants, options.Allocator
	if allocator == nil || options.ImportDependencies == nil {
		return nil, errors.New("incident portability requires a stream allocator and import dependencies")
	}
	resolved := append([]ExtensionPolicy(nil), policies...)
	sort.Slice(resolved, func(i, j int) bool {
		return bytes.Compare([]byte(resolved[i].ProfileID), []byte(resolved[j].ProfileID)) < 0
	})
	participantMap := make(map[string]ExtensionParticipant, len(participants))
	for _, participant := range participants {
		if participant == nil || participant.ID() == "" ||
			participant.ContractSHA256() == "" || participant.SpecializationSchemaID() == "" {
			return nil, errPortabilityResult
		}
		if _, duplicate := participantMap[participant.ID()]; duplicate {
			return nil, errPortabilityResult
		}
		participantMap[participant.ID()] = participant
	}
	previous := ""
	admittedParticipants := make(map[string]struct{}, len(participantMap))
	for index := range resolved {
		policy := &resolved[index]
		policy.AuthoritativeFamilyIDs = canonicalStringSet(policy.AuthoritativeFamilyIDs)
		policy.BlockingFamilyIDs = canonicalStringSet(policy.BlockingFamilyIDs)
		policy.Export.StateFamilyIDs = append([]string(nil), policy.Export.StateFamilyIDs...)
		policy.Import.StateFamilyIDs = append([]string(nil), policy.Import.StateFamilyIDs...)
		validMajor := policy.ClaimState == ClaimStateRecognizedUnclaimable && policy.ContractMajor == 0 ||
			policy.ClaimState != ClaimStateRecognizedUnclaimable && policy.ContractMajor >= 1 && policy.ContractMajor <= math.MaxInt32
		if policy.ProfileID == "" || policy.ProfileID == previous || !validMajor ||
			(policy.ClaimState != ClaimStateClaimed && policy.ClaimState != ClaimStateUnclaimed && policy.ClaimState != ClaimStateRecognizedUnclaimable) {
			return nil, errPortabilityResult
		}
		switch policy.Mode {
		case portabilityModeNoAuthoritativeState:
			if policy.ParticipantID != "" || len(policy.BlockingFamilyIDs) != 0 {
				return nil, errPortabilityResult
			}
		case portabilityModeBlockedWhenPresent:
			if policy.ParticipantID != "" || len(policy.BlockingFamilyIDs) == 0 || presence == nil {
				return nil, errPortabilityResult
			}
		case portabilityModeParticipant:
			if policy.ParticipantID == "" || !validPortabilityOperation(policy.Export) || !validPortabilityOperation(policy.Import) {
				return nil, errPortabilityResult
			}
			if policy.ClaimState == ClaimStateClaimed {
				participant, installed := participantMap[policy.ParticipantID]
				if !installed {
					return nil, fmt.Errorf("claimed extension profile %s has no installed participant %s", policy.ProfileID, policy.ParticipantID)
				}
				if participant.ContractSHA256() != policy.ParticipantSHA256 ||
					participant.SpecializationSchemaID() != policy.ParticipantSchemaID {
					return nil, errPortabilityResult
				}
				admittedParticipants[policy.ParticipantID] = struct{}{}
			}
		default:
			return nil, errPortabilityResult
		}
		if len(policy.AuthoritativeFamilyIDs) > 0 && presence == nil {
			return nil, errPortabilityResult
		}
		previous = policy.ProfileID
	}
	if len(admittedParticipants) != len(participantMap) || len(participantMap) > 0 && options.SnapshotReads == nil {
		return nil, errPortabilityResult
	}
	// Every admitted participant invocation runs under the Table 9-C deadline.
	if len(participantMap) > 0 && (options.ParticipantTimeout <= 0 || options.CancellationGrace < 0 || options.FatalSink == nil) {
		return nil, errors.New("extension participants require a participant timeout, a cancellation grace and a fatal sink")
	}
	if err := options.Limits.validate(); err != nil {
		return nil, err
	}
	return &PortabilityOrchestrator{
		policies: resolved, presence: presence, participants: participantMap, allocator: allocator, reads: options.SnapshotReads, dependencies: options.ImportDependencies, limits: options.Limits,
		timeout: options.ParticipantTimeout, grace: options.CancellationGrace, fatalSink: options.FatalSink,
	}, nil
}

func (o *PortabilityOrchestrator) export(ctx context.Context, query ExportSnapshotQuery, incidentID uuid.UUID, members incidentportability.MemberWriter, actors incidentportability.ActorReferences) error {
	var inputBytes, metadataBytes int64
	for _, policy := range o.policies {
		if err := ctx.Err(); err != nil {
			return err
		}
		families := policy.AuthoritativeFamilyIDs
		if policy.Mode == portabilityModeBlockedWhenPresent {
			families = policy.BlockingFamilyIDs
		}
		present := false
		if len(families) > 0 {
			var err error
			present, err = o.presence.AuthoritativeStatePresent(ctx, query, incidentID, policy.ProfileID, families)
			if err != nil {
				return err
			}
		}
		switch policy.Mode {
		case portabilityModeNoAuthoritativeState:
			if present {
				return newPortabilityFailure(errPortabilityResult, policy.ProfileID)
			}
		case portabilityModeBlockedWhenPresent:
			if present {
				return newPortabilityFailure(errPortabilityBlocked, policy.ProfileID)
			}
		case portabilityModeParticipant:
			if !present {
				continue
			}
			if policy.ClaimState != ClaimStateClaimed {
				return newPortabilityFailure(errPortabilityUnavailable, policy.ProfileID)
			}
			contextBytes, err := canonicaljson.MarshalExtension(portabilityContextMetadata(policy, incidentID, exportJob))
			if err != nil {
				return fmt.Errorf("encode extension participant %s export context: %w", policy.ProfileID, err)
			}
			contextSize := int64(len(contextBytes))
			if len(policy.Export.StateFamilyIDs) > policy.Export.MaximumItems || contextSize > policy.Export.MaximumInputBytes || contextSize > incidentportability.MaxControlMemberBytes-inputBytes {
				return newPortabilityFailure(ErrPortabilityLimit, policy.ProfileID)
			}
			inputBytes += contextSize
			access, err := o.reads.ForSnapshot(snapshotReadOnly{query}, incidentID, policy.ProfileID, append([]string(nil), policy.Export.StateFamilyIDs...))
			if err != nil {
				return participantError(policy.ProfileID, err)
			}
			if access == nil || access.ProfileScope() != policy.ProfileID || access.IncidentScope() != incidentID {
				return fmt.Errorf("extension participant %s received read access of another scope", policy.ProfileID)
			}
			emitter := &extensionMemberWriter{destination: members, profileID: policy.ProfileID, paths: map[string]incidentportability.Member{}, maximumItems: policy.Export.MaximumItems}
			encoded, outputSize, err := o.exportParticipant(ctx, policy, incidentID, access, emitter, actors, metadataBytes)
			if err != nil {
				return err
			}
			metadataBytes += outputSize
			if _, err := members.WriteMember(ctx, extensionCatalogPath(policy.ProfileID), bytes.NewReader(encoded)); err != nil {
				return err
			}
		}
	}
	return nil
}

// exportParticipant applies the Table 9-E boundary: the deadline starts
// immediately before the participant invocation and ends after the result,
// catalog and limits validate. Expiry discards the result and writes no catalog.
func (o *PortabilityOrchestrator) exportParticipant(ctx context.Context, policy ExtensionPolicy, incidentID uuid.UUID, access ExportReadCapability, emitter *extensionMemberWriter, actors incidentportability.ActorReferences, metadataBytes int64) ([]byte, int64, error) {
	deadline := o.startParticipantDeadline(ctx, policy.ProfileID, exportJob)
	defer deadline.close()
	result, err := invokeParticipant(deadline, func(callCtx context.Context) (ExportResult, error) {
		return o.participants[policy.ParticipantID].Export(callCtx, ExportInvocation{
			ProfileID: policy.ProfileID, ContractMajor: policy.ContractMajor, ClaimState: policy.ClaimState,
			IncidentID: incidentID, ReadAccess: access, Members: emitter, Actors: actors,
		})
	})
	emitter.closed = true
	if lifetime := participantLifetimeError(ctx, err); lifetime != nil {
		return nil, 0, lifetime
	}
	if err != nil {
		return nil, 0, participantError(policy.ProfileID, err)
	}
	if result.SchemaID != ExtensionExportResultSchema || result.Kind != "members" ||
		result.ContentSchemaID != policy.Export.OutputSchemaID || result.ContractMajor != policy.ContractMajor || result.StateVersion < 1 || len(emitter.paths) == 0 {
		return nil, 0, fmt.Errorf("extension participant %s returned an invalid export result", policy.ProfileID)
	}
	catalog := extensionMemberCatalog{SchemaID: extensionMemberCatalogSchema, ProfileID: policy.ProfileID,
		ContractMajor: result.ContractMajor, StateVersion: result.StateVersion, ContentSchemaID: result.ContentSchemaID, Members: emitter.members()}
	encoded, err := encodeExtensionCatalog(catalog, o.limits.Archives.MaxMembers)
	if err != nil {
		return nil, 0, err
	}
	resultBytes, err := canonicaljson.MarshalExtension(map[string]any{
		"schema_id": result.SchemaID, "kind": result.Kind, "content_schema_id": result.ContentSchemaID,
		"contract_major": result.ContractMajor, "state_version": result.StateVersion,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("encode extension participant %s export result: %w", policy.ProfileID, err)
	}
	outputSize := int64(len(encoded)) + int64(len(resultBytes))
	if outputSize > policy.Export.MaximumOutputBytes || outputSize > incidentportability.MaxControlMemberBytes-metadataBytes {
		return nil, 0, newPortabilityFailure(ErrPortabilityLimit, policy.ProfileID)
	}
	if err := deadline.finish(); err != nil {
		return nil, 0, err
	}
	return encoded, outputSize, nil
}

func portabilityContextMetadata(policy ExtensionPolicy, incidentID uuid.UUID, operation string) map[string]any {
	return map[string]any{
		"schema_id": "cartulary.extension_portability_participant_context.v2", "operation_kind": operation,
		"profile_id": policy.ProfileID, "contract_major": policy.ContractMajor, "claim_state": policy.ClaimState,
		"incident_id": incidentID.String(), "content_schema_id": policy.Export.OutputSchemaID,
	}
}

// This wrapper deliberately hides any Exec, Commit or Rollback methods on the
// caller's concrete transaction before invoking the trusted capability factory.
type snapshotReadOnly struct{ ExportSnapshotQuery }

// validatePublication is the authoritative last-moment guard. It evaluates
// only declarative blockers and never invokes extension participant code.
func (o *PortabilityOrchestrator) validatePublication(ctx context.Context, query StatePresenceQuery, incidentID uuid.UUID) error {
	for _, policy := range o.policies {
		if policy.Mode != portabilityModeBlockedWhenPresent {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		present, err := o.presence.AuthoritativeStatePresent(ctx, query, incidentID, policy.ProfileID, policy.BlockingFamilyIDs)
		if err != nil {
			return err
		}
		if present {
			return newPortabilityFailure(errPortabilityBlocked, policy.ProfileID)
		}
	}
	return nil
}

func (o *PortabilityOrchestrator) prepareImport(ctx context.Context, input PortabilityImportContext, files incidentportability.MemberReader) (_ preparedPortability, resultErr error) {
	operationID, incidentID := input.OperationID, input.IncidentID
	payloads, err := decodeExtensionCatalogs(ctx, files, o.limits.Archives.MaxMembers)
	if err != nil {
		return preparedPortability{}, err
	}
	if len(payloads) == 0 {
		return preparedPortability{Participants: []crossownertransaction.Participant{}, Publications: []stagedobjects.PublicationPlan{}}, nil
	}
	policies := make(map[string]ExtensionPolicy, len(o.policies))
	for _, policy := range o.policies {
		policies[policy.ProfileID] = policy
	}
	// prepared owns every scope and reference allocated so far until the
	// preparation is returned; a failed preparation abandons them all.
	prepared := preparedPortability{allocator: o.allocator}
	defer func() {
		if resultErr == nil {
			return
		}
		// A failed preparation is not yet held by the attempt, so it releases
		// what it allocated itself, outside the preparation's cancellation and
		// within one participant timeout.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), o.timeout)
		defer cancel()
		if abandonErr := prepared.abandon(cleanup); abandonErr != nil {
			resultErr = errors.Join(resultErr, abandonErr)
		}
	}()
	var aggregate, preparedBytes int64
	budget := memberBudget{bytes: o.limits.IncidentBundles.MaxExtractedBytes, members: o.limits.Archives.MaxMembers}
	for _, payload := range payloads {
		if err := ctx.Err(); err != nil {
			return preparedPortability{}, err
		}
		policy, recognized := policies[payload.ProfileID]
		if !recognized || policy.Mode != portabilityModeParticipant || policy.ClaimState != ClaimStateClaimed {
			return preparedPortability{}, newPortabilityFailure(errPortabilityUnavailable, payload.ProfileID)
		}
		if payload.ContractMajor != policy.ContractMajor {
			return preparedPortability{}, newPortabilityFailure(errPortabilityResult, payload.ProfileID)
		}
		if payload.ContentSchemaID != policy.Export.OutputSchemaID || payload.StateVersion < 1 {
			return preparedPortability{}, newPortabilityFailure(ErrPortabilityPayload, payload.ProfileID)
		}
		metadata := portabilityContextMetadata(policy, incidentID, importJob)
		metadata["operation_id"], metadata["actor_user_id"] = input.OperationID, input.ActorUserID.String()
		metadata["state_version"], metadata["catalog_sha256"] = payload.StateVersion, payload.sha256
		contextBytes, err := canonicaljson.MarshalExtension(metadata)
		if err != nil {
			return preparedPortability{}, fmt.Errorf("encode extension participant %s import context: %w", payload.ProfileID, err)
		}
		size := payload.byteSize + int64(len(contextBytes))
		if len(payload.Members) > policy.Import.MaximumItems || size > policy.Import.MaximumInputBytes || aggregate > incidentportability.MaxControlMemberBytes-size {
			return preparedPortability{}, newPortabilityFailure(ErrPortabilityLimit, payload.ProfileID)
		}
		aggregate += size
		// Construction installed the participant of every claimed policy.
		participant := o.participants[policy.ParticipantID]
		scope, err := stagedobjects.NewScope(operationID, payload.ProfileID, o.allocator)
		if err != nil {
			return preparedPortability{}, err
		}
		prepared.scopes = append(prepared.scopes, scope)
		allowance := &participantBudget{shared: &budget, items: policy.Import.MaximumItems}
		participantScope := &PortabilityStagedOutputScope{scope: scope, budget: allowance}
		preparationScope, err := stagedobjects.NewScope(operationID, payload.ProfileID, o.allocator)
		if err != nil {
			return preparedPortability{}, err
		}
		prepared.preparationScopes = append(prepared.preparationScopes, preparationScope)
		preparation, err := newMemberStore(operationID, preparationScope, allowance)
		if err != nil {
			return preparedPortability{}, err
		}
		preparation.pathPrefix = "prepared/" + payload.ProfileID + "/"
		dependencies, err := o.dependencies.ForImport(ctx, input, files, payload.ProfileID)
		if err != nil {
			return preparedPortability{}, participantError(payload.ProfileID, err)
		}
		if dependencies == nil || dependencies.ProfileScope() != payload.ProfileID || dependencies.IncidentScope() != incidentID {
			return preparedPortability{}, fmt.Errorf("extension participant %s received dependencies of another scope", payload.ProfileID)
		}
		// Table 9-E: the deadline starts immediately before the invocation and
		// ends after the result, staged references and limits validate.
		deadline := o.startParticipantDeadline(ctx, payload.ProfileID, importJob)
		// The participant reads its declared bundle members only while it
		// prepares; the reader retires when preparation returns, so the final
		// transaction cannot reopen a bundle member (Core 01 REQ-01-641).
		bundle := newRetiringMembers(payload.bound)
		// The deadline ends after the result, staged references and limits
		// validate; every earlier return closes it.
		result, resultSize, err := func() (ImportPreparation, int64, error) {
			defer deadline.close()
			result, err := invokeParticipant(deadline, func(callCtx context.Context) (ImportPreparation, error) {
				return participant.PrepareImport(callCtx, ImportInvocation{
					PreparationMembers: preparation, Dependencies: dependencies, PortabilityImportContext: input, ProfileID: payload.ProfileID, ContractMajor: policy.ContractMajor,
					ClaimState: policy.ClaimState, StateVersion: payload.StateVersion,
					ContentSchemaID: payload.ContentSchemaID, CatalogSHA256: payload.sha256, Members: bundle,
				}, participantScope)
			})
			bundle.retire()
			preparation.Seal()
			if lifetime := participantLifetimeError(ctx, err); lifetime != nil {
				return ImportPreparation{}, 0, lifetime
			}
			if err != nil {
				return ImportPreparation{}, 0, participantError(payload.ProfileID, err)
			}
			if !validImportPreparation(result, participantScope) {
				return ImportPreparation{}, 0, fmt.Errorf("extension participant %s returned an invalid import preparation", payload.ProfileID)
			}
			resultMetadata, err := canonicaljson.MarshalExtension(map[string]any{
				"schema_id": result.SchemaID, "status": result.Status,
				"participant_input":        json.RawMessage(result.ParticipantInput),
				"participant_input_sha256": result.ParticipantInputSHA256,
				"staged_output_refs":       result.StagedOutputRefs,
			})
			if err != nil {
				return ImportPreparation{}, 0, fmt.Errorf("encode extension participant %s import result: %w", payload.ProfileID, err)
			}
			publicationMetadata, err := canonicaljson.MarshalExtension(append([]stagedobjects.Publication{}, participantScope.publications...))
			if err != nil {
				return ImportPreparation{}, 0, fmt.Errorf("encode extension participant %s publications: %w", payload.ProfileID, err)
			}
			resultSize := int64(len(resultMetadata)) + int64(len(publicationMetadata))
			if resultSize > policy.Import.MaximumOutputBytes || resultSize > incidentportability.MaxControlMemberBytes-preparedBytes {
				return ImportPreparation{}, 0, newPortabilityFailure(ErrPortabilityLimit, payload.ProfileID)
			}
			return result, resultSize, deadline.finish()
		}()
		if err != nil {
			return preparedPortability{}, err
		}
		preparedBytes += resultSize
		prepared.references = append(prepared.references, participantScope.references...)
		transfer, transferErr := scope.Transfer(operationID)
		if transferErr != nil {
			return preparedPortability{}, transferErr
		}
		prepared.Publications = append(prepared.Publications, stagedobjects.PublicationPlan{Transfer: transfer, Publications: participantScope.publications})
		prepared.Participants = append(prepared.Participants, &preparedPortabilityParticipant{
			delegate:    result.TransactionParticipant,
			operationID: operationID,
			input:       bytes.Clone(result.ParticipantInput),
			sha256:      result.ParticipantInputSHA256,
		})
	}
	prepared.scopes = nil
	return prepared, nil
}

// validImportPreparation reports whether a participant's preparation has the
// shape the participant contract requires. A participant is server code, so
// an invalid preparation is a server fault, never a verdict on the bundle.
func validImportPreparation(result ImportPreparation, scope *PortabilityStagedOutputScope) bool {
	return result.SchemaID == ExtensionImportResultSchema && result.Status == "prepared" &&
		result.TransactionParticipant != nil && result.ParticipantInput != nil &&
		int64(len(result.ParticipantInput)) <= incidentportability.MaxControlMemberBytes &&
		result.ParticipantInputSHA256 == hashHex(result.ParticipantInput) &&
		slices.Equal(canonicalStringSet(result.StagedOutputRefs), result.StagedOutputRefs) &&
		slices.Equal(result.StagedOutputRefs, scope.Refs())
}

// preparedPortabilityParticipant binds the side-effect-free preparation bytes
// to the later admitted transaction participant. A participant cannot replace
// or reinterpret those bytes after the bundle owner has accepted them.
type preparedPortabilityParticipant struct {
	delegate    crossownertransaction.Participant
	input       []byte
	sha256      string
	operationID string
}

// ID names the delegate, which validImportPreparation proved present.
func (p *preparedPortabilityParticipant) ID() string {
	return p.delegate.ID()
}

func (p *preparedPortabilityParticipant) BuildInput(ctx context.Context, operation crossownertransaction.OperationContext) (crossownertransaction.Input, error) {
	if p.sha256 != hashHex(p.input) || operation.OperationID != p.operationID {
		return crossownertransaction.Input{}, errors.New("prepared extension participant does not match its operation")
	}
	input, err := p.delegate.BuildInput(ctx, operation)
	if err != nil {
		return crossownertransaction.Input{}, fmt.Errorf("extension participant %s input: %w", p.delegate.ID(), err)
	}
	if !bytes.Equal(input.CanonicalBytes, p.input) {
		return crossownertransaction.Input{}, fmt.Errorf("extension participant %s input changed after preparation", p.delegate.ID())
	}
	input.CanonicalBytes = bytes.Clone(p.input)
	return input, nil
}

func (p *preparedPortabilityParticipant) Prepare(ctx context.Context, invocation crossownertransaction.Invocation) (crossownertransaction.PrepareResult, error) {
	return p.delegate.Prepare(ctx, invocation)
}

func (p *preparedPortabilityParticipant) Validate(ctx context.Context, invocation crossownertransaction.Invocation) (crossownertransaction.ValidationResult, error) {
	return p.delegate.Validate(ctx, invocation)
}

func (p *preparedPortabilityParticipant) Write(ctx context.Context, invocation crossownertransaction.Invocation) (crossownertransaction.WriteResult, error) {
	return p.delegate.Write(ctx, invocation)
}

func stagedOutputLogicalRef(stagingID string) string {
	return "cartulary:staged_output:" + stagingID
}

// portabilityFailure is a portability verdict on one profile's state. Kind is
// the verdict; Cause, when a participant reached the verdict, is the
// participant's own error.
type portabilityFailure struct {
	Kind      error
	ProfileID string
	Cause     error
}

func (e *portabilityFailure) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %s", e.Kind, e.ProfileID, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Kind, e.ProfileID)
}

func (e *portabilityFailure) Unwrap() []error {
	if e.Cause != nil {
		return []error{e.Kind, e.Cause}
	}
	return []error{e.Kind}
}

func newPortabilityFailure(kind error, profileID string) error {
	return &portabilityFailure{Kind: kind, ProfileID: profileID}
}

// participantVerdicts is the closed vocabulary in which a participant, or its
// dependency provider, rejects the state it was given.
var participantVerdicts = []error{ErrPortabilityLimit, ErrPortabilityPayload}

// participantError classifies an error a participant or its dependency
// provider returned. An error in the participant vocabulary is that verdict,
// carrying the participant's error as its cause. Any other error is the
// participant's own failure: an operational error that keeps its cause and is
// never reported as a verdict on the bundle or the incident.
func participantError(profileID string, err error) error {
	for _, verdict := range participantVerdicts {
		if errors.Is(err, verdict) {
			return &portabilityFailure{Kind: verdict, ProfileID: profileID, Cause: err}
		}
	}
	return fmt.Errorf("extension participant %s failed: %w", profileID, err)
}
