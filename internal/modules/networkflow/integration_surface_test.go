package networkflow

import (
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/secretpurpose"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtures"
)

// External integration fixtures use only these test-build names. Ordinary
// application builds expose the Module facade and explicit owner contributions.
type CreateTableParams = createTableFixtureParams

var DefaultEffectiveLimits = defaultEffectiveLimits
var DeriveTableDisplayName = deriveTableDisplayName
var EndpointID = endpointID
var ErrGraphViewDeclarationInvalid = errGraphViewDeclarationInvalid
var ErrGraphViewPublicationStale = errGraphViewPublicationStale
var ErrSavedGraphCutoverIncompatible = errSavedGraphCutoverIncompatible
var ErrTableNotActive = errTableNotActive
var ErrTableVersionConflict = errTableVersionConflict

const FieldEndpointBIP = fieldEndpointBIP
const FieldEndpointAIP = fieldEndpointAIP
const FieldEndpointAPort = fieldEndpointAPort

type FlowRow = flowRow
type FlowFacts = flowFacts

type NormalizedRow = normalizedRow
type FlowDirection = flowDirection

var DeclaredEvidenceFixture = declaredEvidenceFixture
var DeclaredStoredEvidenceFixture = declaredStoredEvidenceFixture

const DeriveDeclaredDirection = deriveDeclaredDirection
const DeriveCiscoOrientation = deriveCiscoOrientation

// ValidStoredDirection reports whether the owner invariant admits a row's
// stored direction and evidence, with inputs value digests, under derivation.
func ValidStoredDirection(aIP string, aPort *int32, bIP string, bPort *int32, kind, from, reason, firstEndpoint, firstRole, secondRole string, inputs int, derivation string) bool {
	evidence := storedDirectionEvidence{FirstEndpoint: firstEndpoint, FirstRole: firstRole, SecondRole: secondRole, InputValueDigests: strings.Repeat("a", 64*inputs)}
	return validateStoredDirection(flowEndpoint{aIP, aPort}, flowEndpoint{bIP, bPort}, flowDirection{Kind: kind, FromEndpoint: from, Reason: reason}, evidence, derivation, inputs) == nil
}

func DeclaredApprovedMappingFixture() []byte {
	return marshalApprovedMapping(approvedMappingFixture(sourceProfileCiscoSNANetFlowCSV))
}

type GraphViewDeclaration = graphViewDeclaration

const GraphViewDeclarationStateActive = graphViewDeclarationStateActive
const GraphViewDeclarationStateRetired = graphViewDeclarationStateRetired

type GraphViewSelectedResultBinding = graphViewSelectedResultBinding

var GraphViewSemanticQuerySHA256 = graphViewSemanticQuerySHA256

const GraphViewWorkerKind = graphViewWorkerKind

type InvalidDisplayNameError = invalidDisplayNameError

var LifecycleStates = lifecycleStates
var NewReportingGraphSource = newReportingGraphSource
var NewStore = newStore
var ParseKeyRings = parseKeyRingsWithDefaultRegistry

const ParserProfileRFC4180HeaderedCSV = parserProfileRFC4180HeaderedCSV

type RejectedRowDiagnostic = rejectedRowDiagnostic
type RejectedRowsQueryRequest = rejectedRowsQueryRequest
type RenameTableParams = renameTableParams

var SafeDigest = safeDigest
var RunFixtureComparison = runFixtureComparison
var SanitizeSourceFilenameDisplay = sanitizeSourceFilenameDisplay

type SoftDeleteTableParams = softDeleteTableParams

const SourceProfileCiscoSNANetFlowCSV = sourceProfileCiscoSNANetFlowCSV

type Store = store
type StoreOption = storeOption
type TableLimitError = tableLimitError
type TableRecord = tableRecord

const TableStatusActive = tableStatusActive
const TableStatusSoftDeleted = tableStatusSoftDeleted

var WithEffectiveLimits = withEffectiveLimits
var WithOwnerParticipants = withOwnerParticipants
var WithResourceIntentAppender = withResourceIntentAppender
var WithSafeDigester = withSafeDigester
var WithTableIDEntropy = withTableIDEntropy

const WorkspaceKeyNetworkAnalysis = workspaceKeyNetworkAnalysis

func parseKeyRingsWithDefaultRegistry(raw []byte, env map[string]string, now time.Time) (*KeyRings, error) {
	copied := make(map[string]string, len(env)+1)
	for key, value := range env {
		copied[key] = value
	}
	if _, ok := copied[authn.AuthMasterKeyEnv]; !ok {
		copied[authn.AuthMasterKeyEnv] = strings.TrimSpace(string(fixtures.MustRead("auth", "master-key.base64")))
	}
	env = copied
	registry := secretpurpose.NewRegistry()
	if err := authn.RegisterMasterSecretPurpose(registry, env); err != nil {
		return nil, err
	}
	return parseKeyRings(raw, env, now, registry)
}

func lifecycleStates() []string {
	return []string{tableStatusActive, tableStatusSoftDeleted}
}

func defaultLimits() EffectiveLimits {
	return defaultEffectiveLimits()
}

func withEffectiveLimits(limits EffectiveLimits) storeOption {
	return func(s *store) {
		s.limits = limits
	}
}

var EncodeFixtureEvidence = encodeFixtureEvidence
