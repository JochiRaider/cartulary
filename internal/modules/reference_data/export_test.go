package reference_data

import (
	"context"
	"io"

	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/google/uuid"
)

// The names below build one role, or run one startup step, without a Runtime.
// Production composes them only through Runtime; this directory's tests use
// them to exercise a role or a step in isolation.
type (
	BaseReleaseOptions = baseReleaseOptions
	IntegrityOptions   = integrityOptions
)

var (
	ReconcileBaseRelease  = reconcileBaseRelease
	ValidateRequiredState = validateRequiredState
)

func NewConsumer(pool dbport.DB, storage ArtifactStorage, codec *pagination.Codec, now func() time.Time, integrity IntegrityOptions) (Consumer, error) {
	service, err := newIntegrityService(pool, storage, now, integrity)
	if err != nil {
		return nil, err
	}
	return service.consumer(codec)
}

// ScanRetainedVersions runs one integrity-scan pass, as the runtime's
// maintenance loop does on each tick.
func ScanRetainedVersions(ctx context.Context, pool dbport.DB, storage ArtifactStorage, now func() time.Time, integrity IntegrityOptions) error {
	service, err := newIntegrityService(pool, storage, now, integrity)
	if err != nil {
		return err
	}
	return service.scanRetainedVersions(ctx)
}

// InvalidateUnavailablePack reports one version to the invalidation entry
// point, as a detector does after a content finding. The entry point rechecks
// the retained bytes itself before it publishes anything.
func InvalidateUnavailablePack(ctx context.Context, pool dbport.DB, storage ArtifactStorage, now func() time.Time, integrity IntegrityOptions, key, version string) error {
	service, err := newIntegrityService(pool, storage, now, integrity)
	if err != nil {
		return err
	}
	return service.InvalidateUnavailablePack(ctx, key, version)
}

// MaintenanceIntervals reports the cadence of each maintenance loop: collection
// first, then the integrity scan.
func MaintenanceIntervals(m *Maintenance) []time.Duration {
	intervals := make([]time.Duration, 0, len(m.loops))
	for _, loop := range m.loops {
		intervals = append(intervals, loop.interval)
	}
	return intervals
}

func NewRetention(pool dbport.DB, storage ArtifactStorage, now func() time.Time, integrity IntegrityOptions) (Retention, error) {
	service, err := newIntegrityService(pool, storage, now, integrity)
	if err != nil {
		return nil, err
	}
	return service.retention(), nil
}

type IncidentReferenceOptions struct {
	Lifetime      *VerificationLifetime
	Postgres      dbport.DB
	Storage       ArtifactStorage
	Configuration Configuration
	Limits        Limits
	JobExecutions portableExecutionGuard
	JobOperations referenceJobOperations
	Observer      OperationObserver
	Now           func() time.Time
}

func NewIncidentReferences(options IncidentReferenceOptions) (IncidentReferences, error) {
	if options.Lifetime == nil || options.Postgres == nil || options.Storage == nil || options.Now == nil {
		return nil, errors.New("reference pack: incident retention dependencies required")
	}
	if err := options.Limits.Validate(); err != nil {
		return nil, err
	}
	return newIncidentReferences(&referenceDependencies{lifetime: options.Lifetime, pool: options.Postgres, storage: options.Storage, clockTrusted: options.Configuration.ClockTrusted, limits: options.Limits, observer: options.Observer, now: options.Now}, options.JobExecutions, options.JobOperations)
}

// DefaultLimits returns the limits of an unconfigured deployment for this
// directory's tests. Production code has no default: every runtime takes its
// limits from the deployment configuration. Tests of other packages use
// testsupport.DefaultLimits, which holds the same values.
func DefaultLimits() Limits {
	limits := packformat.DefaultArchiveLimits()
	return Limits{Archives: ArchiveLimits{DefaultMaxExtractedBytes: limits.ExtractedBytes, MaxCompressionRatio: limits.CompressionRatio, MaxMembers: limits.Members}, ReferencePacks: ReferenceLimits{MaxExtractedBytes: limits.ExtractedBytes, MaxContainerBytes: limits.ContainerBytes, MaxVerificationSeconds: 1800}}
}

// Import prepares and admits one container for a user without the HTTP upload
// envelope. It is test support only: production admission always runs
// PrepareImport and then Accept or AcceptLocalOperator, behind the envelope and
// media-type gates.
func (c *Coordinator) Import(ctx context.Context, actor uuid.UUID, clientTxnID string, source io.Reader) (JobAcceptedResult, error) {
	pending, err := c.PrepareImport(ctx, source)
	if err != nil {
		return JobAcceptedResult{}, err
	}
	defer pending.Close()
	return pending.Accept(ctx, actor, clientTxnID)
}

// CollectUnreferencedObjects runs one collection pass without the workspace
// reconciliation that ObjectCollector.Sweep performs first.
var CollectUnreferencedObjects = collectUnreferencedObjects

// Names below are unexported in production; only this package's external tests
// use them.
const (
	ConditionDisabled             = conditionDisabled
	ConditionFailed               = conditionFailed
	ConditionMissing              = conditionMissing
	ConditionVerifiedAvailable    = conditionVerifiedAvailable
	ImportOperation               = importOperation
	MediaTypeOctetStream          = mediaTypeOctetStream
	MediaTypeZip                  = mediaTypeZip
	ResultReferencePackImported   = resultReferencePackImported
	ResultReferencePackReverified = resultReferencePackReverified
	ReverifyJobKind               = reverifyJobKind
	ReverifyOperation             = reverifyOperation
)

type IncidentBundleReferenceValidationError = incidentBundleReferenceValidationError

var PinCurrentTx = pinCurrentTx
