package suiteservices

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/harnessredact"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/objectstorereadinessdiagnostic"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/testservicesjournalevent"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/testservicesscope"
)

const (
	ServicePostgres    = "postgres"
	ServiceObjectStore = "object_store"
)

const (
	EventWrapperOwnedStart      = "wrapper-owned-start"
	EventWrapperPassThrough     = "wrapper-pass-through"
	EventServiceStarted         = "service-started"
	EventFailureRecorded        = "failure-recorded"
	EventCleanupCompleted       = "cleanup-completed"
	EventPostgresAttach         = "postgres-attach"
	EventPostgresDBCreated      = "postgres-db-created"
	EventPostgresDBDropped      = "postgres-db-dropped"
	EventPostgresDBRetired      = "postgres-db-retired"
	EventPostgresDropAttempt    = "postgres-drop-attempt"
	EventPostgresReady          = "postgres-ready"
	EventPostgresDBMigrated     = "postgres-db-migrated"
	EventPostgresTransaction    = "postgres-transaction"
	EventPostgresTemplateUse    = "postgres-template-clone"
	EventS3Attach               = "s3-attach"
	EventS3BucketReserved       = "s3-bucket-reserved"
	EventS3BucketCreated        = "s3-bucket-created"
	EventS3BucketCleaned        = "s3-bucket-cleaned"
	EventS3PrefixCleaned        = "s3-prefix-cleaned"
	EventTimingSpan             = "timing-span"
	EventSuitePreflight         = "suite-preflight"
	EventWebE2EFixtureRetired   = "web-e2e-fixture-retired"
	EventWebE2EFixtureCleaned   = "web-e2e-fixture-cleaned"
	EventWebE2EFixtureReclaimed = "web-e2e-fixture-reclaimed"
)

const (
	PostgresPreparationTemplate       = "template"
	PostgresPreparationTemplateClone  = "template-clone"
	PostgresPreparationFreshMigration = "fresh-migration"
)

const (
	PostgresFixturePolicyTemplateClone    = "template_clone"
	PostgresFixturePolicyMigrationScratch = "migration_scratch"
	PostgresFixturePolicyTransaction      = "transaction"
	// PostgresFixturePolicySuiteTemplate marks the events of the template a
	// cluster's owner prepares for its borrowers.
	PostgresFixturePolicySuiteTemplate = "suite_template"
)

const (
	FixtureReusePerTest            = "per-test"
	FixtureReuseObjectStorePackage = "object-store-package"
	FixtureReuseTransaction        = "transaction"
	FixtureReusePrefix             = "prefix-reused"
	FixtureReuseSuiteTemplate      = "suite-template"
	FixtureReuseMigrationScratch   = "migration-scratch"
)

const (
	FailureClassInfra    = "infra"
	FailureClassHelper   = "harness"
	FailureClassArtifact = "artifact"
)

type Event struct {
	SchemaID   string         `json:"schema_id"`
	ProducerID string         `json:"producer_id"`
	Sequence   uint64         `json:"seq"`
	Type       string         `json:"type"`
	Timestamp  string         `json:"timestamp"`
	PID        int            `json:"pid"`
	Service    string         `json:"service,omitempty"`
	Name       string         `json:"name,omitempty"`
	Kind       string         `json:"kind,omitempty"`
	Status     string         `json:"status,omitempty"`
	Details    map[string]any `json:"details,omitempty"`
}

type ServiceScope struct {
	SchemaID            string               `json:"schema_id"`
	Target              string               `json:"target"`
	SuiteID             string               `json:"suite_id"`
	RunID               string               `json:"run_id"`
	ArtifactDir         string               `json:"artifact_dir"`
	ReadinessGeneration string               `json:"readiness_generation"`
	Wrapper             WrapperSummary       `json:"wrapper"`
	Preflight           PreflightSummary     `json:"preflight"`
	Failure             *FailureSummary      `json:"failure,omitempty"`
	Failures            FailureDiagnostics   `json:"failures"`
	Cleanup             CleanupSummary       `json:"cleanup"`
	Postgres            PostgresSummary      `json:"postgres"`
	ObjectStore         ObjectStoreSummary   `json:"object_store"`
	BrowserE2E          BrowserE2ESummary    `json:"browser_e2e"`
	Fixture             FixtureSummary       `json:"fixture"`
	StartedNames        StartedServiceRecord `json:"started_services"`
	Extensions          map[string]any       `json:"extensions,omitempty"`
}

const (
	ObjectStoreReadinessExtensionKey     = "cartulary.object_store_readiness"
	ObjectStoreReadinessDiagnosticSchema = objectstorereadinessdiagnostic.ID
)

// ObjectStoreReadinessDiagnostic is the bounded evidence of an object-store
// readiness failure. CleanupOutcome is the probe object and namespace;
// LaneCleanupOutcome is an owned lane's container. StoreContact says whether
// the client ever obtained a connection to the endpoint, and StoreListener
// whether a socket listened on the store's port inside an owned container.
type ObjectStoreReadinessDiagnostic struct {
	SchemaID            string         `json:"schema_id"`
	Phase               string         `json:"phase"`
	Stage               string         `json:"stage"`
	Outcome             string         `json:"outcome"`
	AttemptCount        int            `json:"attempt_count"`
	AttemptTimeoutCount int            `json:"attempt_timeout_count"`
	ElapsedMS           int64          `json:"elapsed_ms"`
	CleanupOutcome      string         `json:"cleanup_outcome"`
	CauseCounts         map[string]int `json:"cause_counts"`
	StoreContact        string         `json:"store_contact"`
	LaneCleanupOutcome  string         `json:"lane_cleanup_outcome,omitempty"`
	ContainerState      string         `json:"container_state,omitempty"`
	HealthState         string         `json:"health_state,omitempty"`
	StoreListener       string         `json:"store_listener,omitempty"`
	ExitCode            *int           `json:"exit_code,omitempty"`
	OOMKilled           *bool          `json:"oom_killed,omitempty"`
}

type WrapperSummary struct {
	OwnedCount       int `json:"owned_count"`
	PassThroughCount int `json:"pass_through_count"`
}

type PreflightSummary struct {
	Status                      string `json:"status,omitempty"`
	FailureClass                string `json:"failure_class,omitempty"`
	FailureReason               string `json:"failure_reason,omitempty"`
	DockerOK                    bool   `json:"docker_ok"`
	ReaperReady                 bool   `json:"reaper_ready"`
	StaleContainersScanned      int    `json:"stale_containers_scanned"`
	StaleContainersRemoved      int    `json:"stale_containers_removed"`
	StaleContainersDeferred     int    `json:"stale_containers_deferred"`
	RyukDisabledForSuiteStartup bool   `json:"ryuk_disabled_for_suite_startup"`
	Message                     string `json:"message,omitempty"`
}

type FailureSummary struct {
	FailureClass          string                          `json:"failure_class,omitempty"`
	FailureReason         string                          `json:"failure_reason,omitempty"`
	Service               string                          `json:"service,omitempty"`
	Stage                 string                          `json:"stage,omitempty"`
	Operation             string                          `json:"operation,omitempty"`
	Message               string                          `json:"message,omitempty"`
	AttemptsStarted       int                             `json:"attempts_started"`
	MaxAttempts           int                             `json:"max_attempts"`
	Retryable             bool                            `json:"retryable"`
	RetryBlockedByContext bool                            `json:"retry_blocked_by_context"`
	ObjectStoreReadiness  *ObjectStoreReadinessDiagnostic `json:"-"`
	PostgresReadiness     *PostgresReadinessDiagnostic    `json:"-"`
}

type FailureDiagnostics struct {
	Counts    map[string]int              `json:"counts,omitempty"`
	Reasons   map[string]int              `json:"reasons,omitempty"`
	Exemplars map[string][]FailureSummary `json:"exemplars,omitempty"`
}

type CleanupSummary struct {
	PhysicalSettlement string `json:"physical_settlement,omitempty"`
	Status             string `json:"status,omitempty"`
	CompletedAt        string `json:"completed_at,omitempty"`
	ChildExitStatus    *int   `json:"child_exit_status,omitempty"`
}

type PostgresSummary struct {
	AllocationRef         string                        `json:"allocation_ref,omitempty"`
	DropAttempts          []PostgresDropAttempt         `json:"drop_attempts,omitempty"`
	OmittedDropAttempts   int                           `json:"omitted_drop_attempts,omitempty"`
	Started               bool                          `json:"started"`
	StartedAt             string                        `json:"started_at,omitempty"`
	User                  string                        `json:"user,omitempty"`
	TemplateDatabase      string                        `json:"template_database,omitempty"`
	Startup               ServiceStartupSummary         `json:"startup"`
	AttachedHarnessCount  int                           `json:"attached_harness_count"`
	CreatedDatabaseCount  int                           `json:"created_database_count"`
	MigratedDatabaseCount int                           `json:"migrated_database_count"`
	TemplateCloneCount    int                           `json:"template_clone_count"`
	DatabasePreparations  []PostgresDatabasePreparation `json:"preparation_examples,omitempty"`
}

type PostgresDropAttempt struct {
	CompletedAt string                      `json:"completed_at"`
	Attempt     postgrescleanup.DropAttempt `json:"attempt"`
}

type PostgresDatabasePreparation struct {
	Name             string `json:"name"`
	Strategy         string `json:"strategy"`
	TemplateDatabase string `json:"template_database,omitempty"`
	SchemaHash       string `json:"schema_hash,omitempty"`
	FixtureClass     string `json:"fixture_class,omitempty"`
	Target           string `json:"target,omitempty"`
	PID              int    `json:"pid"`
	Timestamp        string `json:"timestamp"`
}

type ObjectStoreSummary struct {
	Started              bool                  `json:"started"`
	StartedAt            string                `json:"started_at,omitempty"`
	Secure               bool                  `json:"secure"`
	Startup              ServiceStartupSummary `json:"startup"`
	AttachedHarnessCount int                   `json:"attached_harness_count"`
	BucketCreateCount    int                   `json:"bucket_create_count"`
	BucketCleanupCount   int                   `json:"bucket_cleanup_count"`
}

type ServiceStartupSummary struct {
	AttemptCount               int                     `json:"attempt_count"`
	RetryCount                 int                     `json:"retry_count"`
	SlowestAttemptDurationMS   int64                   `json:"slowest_attempt_duration_ms"`
	FinalAttempt               int                     `json:"final_attempt"`
	FinalStatus                string                  `json:"final_status,omitempty"`
	FinalRetryable             bool                    `json:"final_retryable"`
	FinalRetryBlockedByContext bool                    `json:"final_retry_blocked_by_context"`
	Attempts                   []ServiceStartupAttempt `json:"attempts,omitempty"`
}

type ServiceStartupAttempt struct {
	Attempt               int    `json:"attempt"`
	MaxAttempts           int    `json:"max_attempts"`
	Status                string `json:"status,omitempty"`
	DurationMS            int64  `json:"duration_ms"`
	Retryable             bool   `json:"retryable"`
	RetryScheduled        bool   `json:"retry_scheduled"`
	RetryBlockedByContext bool   `json:"retry_blocked_by_context"`
	Message               string `json:"message,omitempty"`
	Timestamp             string `json:"timestamp,omitempty"`
}

type BrowserE2ESummary struct {
	RetiredFixtureCount   int `json:"retired_fixture_count"`
	CleanedFixtureCount   int `json:"cleaned_fixture_count"`
	ReclaimedFixtureCount int `json:"reclaimed_fixture_count"`
}

type BrowserE2EFixtureRef struct {
	DatabaseName    string `json:"database_name,omitempty"`
	Bucket          string `json:"bucket,omitempty"`
	Target          string `json:"target,omitempty"`
	ReclaimStrategy string `json:"reclaim_strategy,omitempty"`
	Timestamp       string `json:"timestamp,omitempty"`
	PID             int    `json:"pid,omitempty"`
}

const (
	fixtureStrategyDiagnosticLimit = 32
	fixtureSlowestDiagnosticLimit  = 10
)

type FixtureSummary struct {
	TotalCount             int               `json:"total_count"`
	TotalDurationMS        int64             `json:"total_duration_ms"`
	StrategyAggregateCount int               `json:"strategy_aggregate_count"`
	ByPackage              []FixtureActivity `json:"-"`
	ByTest                 []FixtureActivity `json:"-"`
	ByStrategy             []FixtureActivity `json:"by_strategy,omitempty"`
	Slowest                []FixtureActivity `json:"slowest,omitempty"`
}

type FixtureActivity struct {
	Service         string `json:"service,omitempty"`
	Target          string `json:"target,omitempty"`
	Operation       string `json:"operation,omitempty"`
	Strategy        string `json:"strategy,omitempty"`
	FixturePolicy   string `json:"fixture_policy,omitempty"`
	FixtureClass    string `json:"fixture_class,omitempty"`
	ReuseScope      string `json:"reuse_scope,omitempty"`
	ReuseGroup      string `json:"reuse_group,omitempty"`
	CallerPackage   string `json:"caller_package,omitempty"`
	CallerFile      string `json:"caller_file,omitempty"`
	TestName        string `json:"test_name,omitempty"`
	Count           int    `json:"count"`
	TotalDurationMS int64  `json:"total_duration_ms"`
}

type StartedServiceRecord struct {
	Names []string `json:"names,omitempty"`
}

var journalState = struct {
	sync.Mutex
	sequences map[string]uint64
}{sequences: make(map[string]uint64)}

var producerIdentity = currentProducerIdentity()

// journalEventSchema identifies a journal record. v3 places each journal
// under its target: journals/<target>/<producer>.ndjson (G79).
const journalEventSchema = testservicesjournalevent.ID

// journalDefaultTarget holds the events of a producer that names no target.
const journalDefaultTarget = "test-services"

var journalTargetName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,254}$`)

// journalTarget names the target an event belongs to: the one the event
// states, else the producer's own. A target summary reads only its own
// target's journals, so another target's journal cannot fail it.
func journalTarget(env map[string]string, event Event) string {
	for _, candidate := range []string{stringDetail(event.Details, "target"), LookupEnvValue(env, TargetEnv)} {
		if candidate = strings.TrimSpace(candidate); journalTargetName.MatchString(candidate) {
			return candidate
		}
	}
	return journalDefaultTarget
}

func RecordEvent(env map[string]string, event Event) error {
	suiteDir, ok, err := ResolveSuiteArtifactDir(env)
	if err != nil || !ok {
		return err
	}

	if strings.TrimSpace(event.Type) == "" {
		return fmt.Errorf("record suite-service event: type is required")
	}
	if strings.TrimSpace(event.Timestamp) == "" {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if event.PID == 0 {
		event.PID = os.Getpid()
	}
	event.SchemaID = journalEventSchema
	event.ProducerID = producerIdentity
	event = sanitizeEvent(event)

	journalDir := filepath.Join(suiteDir, "journals", journalTarget(env, event))
	if err := os.MkdirAll(journalDir, 0o700); err != nil {
		return fmt.Errorf("create suite-service journal dir: %w", err)
	}

	journalPath := filepath.Join(journalDir, event.ProducerID+".ndjson")
	journalState.Lock()
	defer journalState.Unlock()
	if journalState.sequences[journalPath] == 0 {
		last, err := lastJournalSequence(journalPath, event.ProducerID)
		if err != nil {
			return err
		}
		journalState.sequences[journalPath] = last
	}
	event.Sequence = journalState.sequences[journalPath] + 1
	// Keep the redaction marker literal for the retained-secret scan
	// (TH-HARNESS-REQ-617); encoding/json would escape it.
	payload, err := harnessredact.JSON(event)
	if err != nil {
		return fmt.Errorf("encode suite-service event: %w", err)
	}
	payload = bytes.TrimSuffix(payload, []byte("\n"))
	if len(payload) > 64*1024 {
		return fmt.Errorf("encode suite-service event: record exceeds 65536-byte bound")
	}
	journal, err := os.OpenFile(journalPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return fmt.Errorf("open suite-service journal: %w", err)
	}
	if err := journal.Chmod(0o600); err != nil {
		_ = journal.Close()
		return fmt.Errorf("secure suite-service journal: %w", err)
	}
	journalInfo, err := journal.Stat()
	if err != nil || !journalInfo.Mode().IsRegular() || journalInfo.Mode().Perm() != 0o600 {
		_ = journal.Close()
		return fmt.Errorf("suite-service journal must be a mode-0600 regular file")
	}
	if _, err := journal.Write(append(payload, '\n')); err != nil {
		_ = journal.Close()
		return fmt.Errorf("append suite-service journal: %w", err)
	}
	if err := journal.Sync(); err != nil {
		_ = journal.Close()
		return fmt.Errorf("sync suite-service journal: %w", err)
	}
	if err := journal.Close(); err != nil {
		return fmt.Errorf("close suite-service journal: %w", err)
	}
	journalState.sequences[journalPath] = event.Sequence

	return nil
}

func RefreshSummary(env map[string]string) error {
	scope, ok, err := Summarize(env)
	if err != nil || !ok {
		return err
	}

	suiteDir, _, err := ResolveSuiteArtifactDir(env)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(suiteDir, 0o700); err != nil {
		return fmt.Errorf("create suite-service artifact dir: %w", err)
	}

	payload, err := json.MarshalIndent(scope, "", "  ")
	if err != nil {
		return fmt.Errorf("encode suite-service summary: %w", err)
	}
	if err := writeFileAtomically(filepath.Join(suiteDir, "service-scope.json"), append(payload, '\n'), 0o600); err != nil {
		return fmt.Errorf("write suite-service summary: %w", err)
	}
	return refreshResourceLedger(env)
}

func writeFileAtomically(destination string, payload []byte, mode os.FileMode) (returnErr error) {
	directory := filepath.Dir(destination)
	temporary, err := os.CreateTemp(directory, "."+filepath.Base(destination)+".*.tmp")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer func() {
		if returnErr != nil {
			_ = temporary.Close()
		}
		_ = os.Remove(temporaryPath)
	}()
	if err := temporary.Chmod(mode); err != nil {
		return err
	}
	if _, err := temporary.Write(payload); err != nil {
		return err
	}
	if err := temporary.Sync(); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, destination); err != nil {
		return err
	}
	directoryHandle, err := os.Open(directory)
	if err != nil {
		return err
	}
	defer directoryHandle.Close()
	return directoryHandle.Sync()
}

func Summarize(env map[string]string) (ServiceScope, bool, error) {
	suiteDir, ok, err := ResolveSuiteArtifactDir(env)
	if err != nil || !ok {
		return ServiceScope{}, ok, err
	}

	scope := ServiceScope{
		SchemaID:    testservicesscope.ID,
		Target:      firstNonEmpty(strings.TrimSpace(LookupEnvValue(env, TargetEnv)), "test-services"),
		SuiteID:     SuiteID(env),
		RunID:       ResolveRunID(env),
		ArtifactDir: suiteDir,
	}

	events, err := readJournalEvents(suiteDir)
	if err != nil {
		return ServiceScope{}, true, err
	}

	startedServices := make(map[string]struct{})
	databasePreparations := make(map[string]PostgresDatabasePreparation)
	packageFixtures := make(map[string]FixtureActivity)
	testFixtures := make(map[string]FixtureActivity)
	strategyFixtures := make(map[string]FixtureActivity)
	slowestFixtures := make([]FixtureActivity, 0)

	for _, event := range events {
		switch event.Type {
		case EventWrapperOwnedStart:
			scope.Wrapper.OwnedCount++
			scope.Postgres.AllocationRef = stringDetail(event.Details, "postgres_allocation_ref")
		case EventWrapperPassThrough:
			scope.Wrapper.PassThroughCount++
		case EventSuitePreflight:
			scope.Preflight = PreflightSummary{
				Status:                      event.Status,
				FailureClass:                stringDetail(event.Details, "failure_class"),
				FailureReason:               stringDetail(event.Details, "failure_reason"),
				DockerOK:                    boolDetail(event.Details, "docker_ok"),
				ReaperReady:                 boolDetail(event.Details, "reaper_ready"),
				StaleContainersScanned:      intValue(event.Details, "stale_containers_scanned"),
				StaleContainersRemoved:      intValue(event.Details, "stale_containers_removed"),
				StaleContainersDeferred:     intValue(event.Details, "stale_containers_deferred"),
				RyukDisabledForSuiteStartup: boolDetail(event.Details, "ryuk_disabled_for_suite_startup"),
				Message:                     stringDetail(event.Details, "message"),
			}
		case EventFailureRecorded:
			failure := FailureSummary{
				FailureClass:          stringDetail(event.Details, "failure_class"),
				FailureReason:         stringDetail(event.Details, "failure_reason"),
				Service:               event.Service,
				Stage:                 stringDetail(event.Details, "stage"),
				Operation:             stringDetail(event.Details, "operation"),
				Message:               stringDetail(event.Details, "message"),
				AttemptsStarted:       intValue(event.Details, "attempts_started"),
				MaxAttempts:           intValue(event.Details, "max_attempts"),
				Retryable:             boolDetail(event.Details, "retryable"),
				RetryBlockedByContext: boolDetail(event.Details, "retry_blocked_by_context"),
			}
			if scope.Failures.Counts == nil {
				scope.Failures.Counts = make(map[string]int)
				scope.Failures.Reasons = make(map[string]int)
				scope.Failures.Exemplars = make(map[string][]FailureSummary)
			}
			failureClass := firstNonEmpty(failure.FailureClass, "unknown")
			failureReason := firstNonEmpty(failure.FailureReason, "unknown_failure")
			scope.Failures.Counts[failureClass]++
			scope.Failures.Reasons[failureReason]++
			if len(scope.Failures.Exemplars[failureClass]) < 10 {
				scope.Failures.Exemplars[failureClass] = append(scope.Failures.Exemplars[failureClass], failure)
			}
			if scope.Failure == nil {
				scope.Failure = &failure
			}
			diagnostic, diagnosticPresent, diagnosticErr := objectStoreReadinessDiagnosticDetail(event.Details)
			if diagnosticErr != nil {
				return ServiceScope{}, true, fmt.Errorf("decode object-store readiness diagnostic: %w", diagnosticErr)
			}
			if diagnosticPresent {
				if scope.Extensions == nil {
					scope.Extensions = make(map[string]any)
				}
				if _, present := scope.Extensions[ObjectStoreReadinessExtensionKey]; !present {
					scope.Extensions[ObjectStoreReadinessExtensionKey] = diagnostic
				}
			}
			postgresDiagnostic, postgresPresent, postgresErr := postgresReadinessDiagnosticDetail(event.Details)
			if postgresErr != nil {
				return ServiceScope{}, true, fmt.Errorf("decode postgres readiness diagnostic: %w", postgresErr)
			}
			if postgresPresent {
				if scope.Extensions == nil {
					scope.Extensions = make(map[string]any)
				}
				if _, present := scope.Extensions[PostgresReadinessExtensionKey]; !present {
					scope.Extensions[PostgresReadinessExtensionKey] = postgresDiagnostic
				}
			}
		case EventServiceStarted:
			startedServices[event.Service] = struct{}{}
			switch event.Service {
			case ServicePostgres:
				scope.Postgres.Started = true
				scope.Postgres.StartedAt = earliestTimestamp(scope.Postgres.StartedAt, event.Timestamp)
				scope.Postgres.User = stringDetail(event.Details, "user")
				if templateDB := stringDetail(event.Details, "template_database"); templateDB != "" {
					scope.Postgres.TemplateDatabase = templateDB
				}
			case ServiceObjectStore:
				scope.ObjectStore.Started = true
				scope.ObjectStore.StartedAt = earliestTimestamp(scope.ObjectStore.StartedAt, event.Timestamp)
				scope.ObjectStore.Secure = boolDetail(event.Details, "secure")
			}
		case EventCleanupCompleted:
			scope.Cleanup.Status = event.Status
			scope.Cleanup.PhysicalSettlement = stringDetail(event.Details, "physical_settlement")
			scope.Cleanup.CompletedAt = latestTimestamp(scope.Cleanup.CompletedAt, event.Timestamp)
			if childExit, ok := intDetail(event.Details, "child_exit_status"); ok {
				value := childExit
				scope.Cleanup.ChildExitStatus = &value
			}
		case EventPostgresAttach:
			scope.Postgres.AttachedHarnessCount++
		case EventPostgresReady:
			diagnostic, present, err := postgresReadinessDiagnosticDetail(event.Details)
			if err != nil || !present {
				return ServiceScope{}, true, errors.New("invalid PostgreSQL readiness observation")
			}
			if scope.Extensions == nil {
				scope.Extensions = map[string]any{}
			}
			scope.Extensions[PostgresReadinessExtensionKey] = diagnostic
		case EventPostgresDBCreated:
			scope.Postgres.CreatedDatabaseCount++
			if event.Kind == "template" && event.Name != "" {
				scope.Postgres.TemplateDatabase = event.Name
			}
			upsertPostgresPreparation(databasePreparations, event, strategyForPostgresCreateEvent(event))
			recordFixtureActivity(&scope.Fixture, packageFixtures, testFixtures, strategyFixtures, &slowestFixtures, event)
		case EventPostgresDBDropped, EventPostgresDBRetired:
			recordFixtureActivity(&scope.Fixture, packageFixtures, testFixtures, strategyFixtures, &slowestFixtures, event)
		case EventPostgresDropAttempt:
			if len(scope.Postgres.DropAttempts) >= 32 {
				scope.Postgres.OmittedDropAttempts++
				continue
			}
			data, err := json.Marshal(event.Details["attempt"])
			var attempt postgrescleanup.DropAttempt
			if err != nil || json.Unmarshal(data, &attempt) != nil || attempt.Validate() != nil {
				return ServiceScope{}, true, errors.New("invalid PostgreSQL drop observation")
			}
			scope.Postgres.DropAttempts = append(scope.Postgres.DropAttempts, PostgresDropAttempt{CompletedAt: event.Timestamp, Attempt: attempt})
		case EventPostgresDBMigrated:
			scope.Postgres.MigratedDatabaseCount++
			upsertPostgresPreparation(databasePreparations, event, strategyForPostgresMigratedEvent(event))
			recordFixtureActivity(&scope.Fixture, packageFixtures, testFixtures, strategyFixtures, &slowestFixtures, event)
		case EventPostgresTransaction:
			recordFixtureActivity(&scope.Fixture, packageFixtures, testFixtures, strategyFixtures, &slowestFixtures, event)
		case EventPostgresTemplateUse:
			scope.Postgres.TemplateCloneCount++
			upsertPostgresPreparation(databasePreparations, event, PostgresPreparationTemplateClone)
		case EventS3Attach:
			scope.ObjectStore.AttachedHarnessCount++
		case EventS3BucketCreated:
			scope.ObjectStore.BucketCreateCount++
			recordFixtureActivity(&scope.Fixture, packageFixtures, testFixtures, strategyFixtures, &slowestFixtures, event)
		case EventS3BucketCleaned:
			scope.ObjectStore.BucketCleanupCount++
			recordFixtureActivity(&scope.Fixture, packageFixtures, testFixtures, strategyFixtures, &slowestFixtures, event)
		case EventS3PrefixCleaned:
			recordFixtureActivity(&scope.Fixture, packageFixtures, testFixtures, strategyFixtures, &slowestFixtures, event)
		case EventTimingSpan:
			recordStartupAttempt(&scope, event)
		case EventWebE2EFixtureRetired:
			scope.BrowserE2E.RetiredFixtureCount++
		case EventWebE2EFixtureCleaned:
			scope.BrowserE2E.CleanedFixtureCount++
		case EventWebE2EFixtureReclaimed:
			scope.BrowserE2E.ReclaimedFixtureCount++
		}
	}

	scope.Postgres.DatabasePreparations = firstPostgresPreparations(sortedPostgresPreparations(databasePreparations), 10)
	scope.Postgres.Startup = finalizeStartupSummary(scope.Postgres.Startup)
	scope.ObjectStore.Startup = finalizeStartupSummary(scope.ObjectStore.Startup)
	scope.StartedNames.Names = sortedKeys(startedServices)
	scope.Fixture.ByPackage = sortedFixtureActivities(packageFixtures)
	scope.Fixture.ByTest = sortedFixtureActivities(testFixtures)
	scope.Fixture.StrategyAggregateCount = len(strategyFixtures)
	scope.Fixture.ByStrategy = firstFixtureActivities(sortedFixtureActivities(strategyFixtures), fixtureStrategyDiagnosticLimit)
	scope.Fixture.Slowest = topFixtureActivities(slowestFixtures, fixtureSlowestDiagnosticLimit)
	readinessBytes := []byte(strings.Join([]string{
		scope.SuiteID,
		scope.Postgres.StartedAt,
		scope.ObjectStore.StartedAt,
		strings.Join(scope.StartedNames.Names, ","),
	}, "\x00"))
	scope.ReadinessGeneration = fmt.Sprintf("sha256:%x", sha256.Sum256(readinessBytes))

	return scope, true, nil
}

func objectStoreReadinessDiagnosticDetail(details map[string]any) (ObjectStoreReadinessDiagnostic, bool, error) {
	raw, present := details[ObjectStoreReadinessExtensionKey]
	if !present || raw == nil {
		return ObjectStoreReadinessDiagnostic{}, false, nil
	}
	payload, err := json.Marshal(raw)
	if err != nil {
		return ObjectStoreReadinessDiagnostic{}, true, err
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	var diagnostic ObjectStoreReadinessDiagnostic
	if err := decoder.Decode(&diagnostic); err != nil || ensureJSONEOF(decoder) != nil {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic is not a closed object")
	}
	if diagnostic.SchemaID != ObjectStoreReadinessDiagnosticSchema ||
		diagnostic.AttemptCount < 1 || diagnostic.AttemptCount > 10000 ||
		diagnostic.AttemptTimeoutCount < 0 || diagnostic.AttemptTimeoutCount > 10000 ||
		diagnostic.AttemptTimeoutCount > diagnostic.AttemptCount || diagnostic.ElapsedMS < 0 ||
		diagnostic.ElapsedMS > 600000 ||
		!memberOf(diagnostic.Phase, "first_contact", "initial_lane", "broker_namespace", "package_admission") ||
		!memberOf(diagnostic.Stage, "list", "create_namespace", "put", "head", "delete", "delete_verify") ||
		!memberOf(diagnostic.Outcome, "deadline_expired", "capability_rejected", "cancelled", "unavailable") ||
		!memberOf(diagnostic.CleanupOutcome, "not_needed", "completed", "failed") ||
		!memberOf(diagnostic.StoreContact, "made", "never") ||
		len(diagnostic.CauseCounts) == 0 || len(diagnostic.CauseCounts) > 7 {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic fields are outside their closed bounds")
	}
	counted := 0
	for cause, count := range diagnostic.CauseCounts {
		if !memberOf(cause, "transport_unreachable", "operation_timeout", "service_error", "capability_rejected", "semantic_mismatch", "cancelled", "unknown_transient") {
			return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic cause is not recognized")
		}
		if count < 1 || count > 10000 {
			return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic cause counts must be positive")
		}
		counted += count
	}
	if counted != diagnostic.AttemptCount {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic cause counts must equal attempt_count")
	}
	if diagnostic.ContainerState != "" && !memberOf(diagnostic.ContainerState, "created", "running", "paused", "restarting", "removing", "exited", "dead", "unavailable") {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic container_state is not recognized")
	}
	if diagnostic.HealthState != "" && !memberOf(diagnostic.HealthState, "healthy", "unhealthy", "starting", "none", "unavailable") {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic health_state is not recognized")
	}
	if diagnostic.LaneCleanupOutcome != "" && !memberOf(diagnostic.LaneCleanupOutcome, "completed", "failed") {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic lane_cleanup_outcome is not recognized")
	}
	if diagnostic.StoreListener != "" && !memberOf(diagnostic.StoreListener, "present", "absent", "unavailable") {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic store_listener is not recognized")
	}
	// A first-contact wait ends at contact and mutates nothing, so a failure of
	// that phase can state neither.
	if diagnostic.Phase == "first_contact" && (diagnostic.StoreContact != "never" || diagnostic.Stage != "list" || diagnostic.CleanupOutcome != "not_needed") {
		return ObjectStoreReadinessDiagnostic{}, true, errors.New("diagnostic first_contact fields contradict the phase")
	}
	return diagnostic, true, nil
}

func memberOf(value string, allowed ...string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}

func firstPostgresPreparations(values []PostgresDatabasePreparation, limit int) []PostgresDatabasePreparation {
	if len(values) > limit {
		return values[:limit]
	}
	return values
}

func firstFixtureActivities(values []FixtureActivity, limit int) []FixtureActivity {
	if len(values) > limit {
		return values[:limit]
	}
	return values
}

func lastJournalSequence(path string, producerID string) (uint64, error) {
	events, err := readJournal(path, producerID)
	if errorsIsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if len(events) == 0 {
		return 0, nil
	}
	return events[len(events)-1].Sequence, nil
}

func errorsIsNotExist(err error) bool { return err != nil && os.IsNotExist(err) }

// readJournalEvents reads every target's journals of a suite. A journal that
// sits outside a target directory comes from a session older than per-target
// journals; it is rejected, never skipped, so no resource record is lost.
func readJournalEvents(suiteDir string) ([]Event, error) {
	root := filepath.Join(suiteDir, "journals")
	targets, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("list suite-service journals: %w", err)
	}
	var paths []string
	for _, target := range targets {
		if !target.IsDir() {
			return nil, fmt.Errorf("suite-service journal %s is outside a target directory; recreate the test-services session", filepath.Join(root, target.Name()))
		}
		journals, err := filepath.Glob(filepath.Join(root, target.Name(), "*.ndjson"))
		if err != nil {
			return nil, fmt.Errorf("list suite-service journals: %w", err)
		}
		paths = append(paths, journals...)
	}
	sort.Strings(paths)
	events := make([]Event, 0)
	for _, path := range paths {
		producerID := strings.TrimSuffix(filepath.Base(path), ".ndjson")
		journalEvents, err := readJournal(path, producerID)
		if err != nil {
			return nil, err
		}
		events = append(events, journalEvents...)
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].Timestamp != events[j].Timestamp {
			return events[i].Timestamp < events[j].Timestamp
		}
		if events[i].ProducerID != events[j].ProducerID {
			return events[i].ProducerID < events[j].ProducerID
		}
		return events[i].Sequence < events[j].Sequence
	})
	return events, nil
}

func ReadJournalEvents(env map[string]string) ([]Event, bool, error) {
	suiteDir, ok, err := ResolveSuiteArtifactDir(env)
	if err != nil || !ok {
		return nil, ok, err
	}
	events, err := readJournalEvents(suiteDir)
	return events, true, err
}

func ReadJournalEventsDir(suiteDir string) ([]Event, error) {
	return readJournalEvents(suiteDir)
}

func readJournal(path string, producerID string) ([]Event, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != 0o600 {
		return nil, fmt.Errorf("suite-service journal %s must be a mode-0600 non-symlink regular file", path)
	}
	raw, err := os.ReadFile(path) // #nosec G304 -- path is rooted beneath the resolved suite directory.
	if err != nil {
		return nil, err
	}
	complete := bytes.HasSuffix(raw, []byte{'\n'})
	lines := bytes.Split(raw, []byte{'\n'})
	if !complete && len(lines) > 0 {
		lines = lines[:len(lines)-1]
	}
	events := make([]Event, 0, len(lines))
	for _, line := range lines {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		decoder := json.NewDecoder(bufio.NewReader(bytes.NewReader(line)))
		decoder.DisallowUnknownFields()
		var event Event
		if err := decoder.Decode(&event); err != nil {
			return nil, fmt.Errorf("decode completed suite-service journal record %s: %w", path, err)
		}
		if err := ensureJSONEOF(decoder); err != nil {
			return nil, fmt.Errorf("decode completed suite-service journal record %s: %w", path, err)
		}
		expected := uint64(len(events) + 1)
		if event.SchemaID != journalEventSchema || event.ProducerID != producerID || event.Sequence != expected {
			return nil, fmt.Errorf("suite-service journal %s has invalid producer identity or sequence: got %s/%d, want %s/%d", path, event.ProducerID, event.Sequence, producerID, expected)
		}
		if event.Type == "" || event.PID < 1 {
			return nil, fmt.Errorf("suite-service journal %s has an incomplete event identity", path)
		}
		if _, err := time.Parse(time.RFC3339Nano, event.Timestamp); err != nil {
			return nil, fmt.Errorf("suite-service journal %s has an invalid timestamp: %w", path, err)
		}
		events = append(events, event)
	}
	return events, nil
}

func ensureJSONEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values in one journal record")
		}
		return err
	}
	return nil
}

func currentProducerIdentity() string {
	raw, err := os.ReadFile("/proc/self/stat")
	if err == nil {
		text := string(raw)
		if closeIndex := strings.LastIndex(text, ")"); closeIndex >= 0 {
			fields := strings.Fields(text[closeIndex+1:])
			if len(fields) > 19 {
				return fmt.Sprintf("process-%d-%s", os.Getpid(), fields[19])
			}
		}
	}
	return fmt.Sprintf("process-%d", os.Getpid())
}

func recordStartupAttempt(scope *ServiceScope, event Event) {
	if !boolDetail(event.Details, "startup_attempt") {
		return
	}
	service := stringDetail(event.Details, "service")
	attempt := ServiceStartupAttempt{
		Attempt:               intValue(event.Details, "attempt"),
		MaxAttempts:           intValue(event.Details, "max_attempts"),
		Status:                stringDetail(event.Details, "status"),
		DurationMS:            int64Value(event.Details, "duration_ms"),
		Retryable:             boolDetail(event.Details, "retryable"),
		RetryScheduled:        boolDetail(event.Details, "retry_scheduled"),
		RetryBlockedByContext: boolDetail(event.Details, "retry_blocked_by_context"),
		Message:               stringDetail(event.Details, "message"),
		Timestamp:             event.Timestamp,
	}
	if attempt.Attempt < 1 {
		return
	}
	switch service {
	case ServicePostgres:
		scope.Postgres.Startup.Attempts = append(scope.Postgres.Startup.Attempts, attempt)
	case ServiceObjectStore:
		scope.ObjectStore.Startup.Attempts = append(scope.ObjectStore.Startup.Attempts, attempt)
	}
}

func finalizeStartupSummary(summary ServiceStartupSummary) ServiceStartupSummary {
	if len(summary.Attempts) == 0 {
		return summary
	}
	sort.Slice(summary.Attempts, func(i, j int) bool {
		if summary.Attempts[i].Attempt != summary.Attempts[j].Attempt {
			return summary.Attempts[i].Attempt < summary.Attempts[j].Attempt
		}
		return summary.Attempts[i].Timestamp < summary.Attempts[j].Timestamp
	})
	summary.AttemptCount = len(summary.Attempts)
	for _, attempt := range summary.Attempts {
		if attempt.RetryScheduled {
			summary.RetryCount++
		}
		if attempt.DurationMS > summary.SlowestAttemptDurationMS {
			summary.SlowestAttemptDurationMS = attempt.DurationMS
		}
	}
	finalAttempt := summary.Attempts[len(summary.Attempts)-1]
	summary.FinalAttempt = finalAttempt.Attempt
	summary.FinalStatus = finalAttempt.Status
	summary.FinalRetryable = finalAttempt.Retryable
	summary.FinalRetryBlockedByContext = finalAttempt.RetryBlockedByContext
	return summary
}

func recordFixtureActivity(summary *FixtureSummary, byPackage map[string]FixtureActivity, byTest map[string]FixtureActivity, byStrategy map[string]FixtureActivity, slowest *[]FixtureActivity, event Event) {
	activity := fixtureActivityFromEvent(event)
	if activity.Service == "" {
		return
	}

	summary.TotalCount++
	summary.TotalDurationMS += activity.TotalDurationMS
	upsertFixtureActivity(byPackage, fixtureKey(activity.Service, activity.Target, activity.CallerPackage, activity.FixturePolicy, activity.Operation, activity.ReuseScope), activity, func(existing *FixtureActivity) {
		existing.Service = activity.Service
		existing.Target = activity.Target
		existing.CallerPackage = activity.CallerPackage
		existing.FixturePolicy = activity.FixturePolicy
		existing.Operation = activity.Operation
		existing.ReuseScope = activity.ReuseScope
	})
	upsertFixtureActivity(byTest, fixtureKey(activity.Service, activity.Target, activity.TestName, activity.FixturePolicy, activity.Operation, activity.ReuseScope), activity, func(existing *FixtureActivity) {
		existing.Service = activity.Service
		existing.Target = activity.Target
		existing.TestName = activity.TestName
		existing.FixturePolicy = activity.FixturePolicy
		existing.Operation = activity.Operation
		existing.ReuseScope = activity.ReuseScope
	})
	upsertFixtureActivity(byStrategy, fixtureKey(activity.Service, activity.Target, activity.Operation, activity.Strategy, activity.FixturePolicy, activity.FixtureClass, activity.ReuseScope), activity, func(existing *FixtureActivity) {
		existing.Service = activity.Service
		existing.Target = activity.Target
		existing.Operation = activity.Operation
		existing.Strategy = activity.Strategy
		existing.FixturePolicy = activity.FixturePolicy
		existing.FixtureClass = activity.FixtureClass
		existing.ReuseScope = activity.ReuseScope
	})
	*slowest = append(*slowest, activity)
}

// PostgresFixtureDetails is the detail of a PostgreSQL fixture event: a
// database created, migrated, dropped or retired, or a rollback transaction
// begun. fixtureActivityFromEvent and upsertPostgresPreparation read it back.
// The PostgreSQL client and a cluster's owner both publish these events, so
// their detail has one writer, here beside its readers.
type PostgresFixtureDetails struct {
	// Strategy is the preparation strategy. A drop, a retirement and a
	// transaction have none.
	Strategy string
	// TemplateDatabase names the template a preparation cloned or made.
	TemplateDatabase string
	// ReuseScope defaults to FixtureReusePerTest.
	ReuseScope    string
	Target        string
	TestName      string
	CallerFile    string
	CallerPackage string
	FixturePolicy string
	SchemaHash    string
	ReuseGroup    string
	Duration      time.Duration
}

// Details encodes the event detail. The duration, reuse scope, strategy and
// target are always written; attribution, the schema hash, the fixture class
// and the template are written only when they have a value.
func (d PostgresFixtureDetails) Details() map[string]any {
	reuseScope := d.ReuseScope
	if reuseScope == "" {
		reuseScope = FixtureReusePerTest
	}
	details := map[string]any{
		"duration_ms":          d.Duration.Milliseconds(),
		"reuse_scope":          reuseScope,
		"strategy":             d.Strategy,
		"preparation_strategy": d.Strategy,
		"target":               d.Target,
	}
	if d.TemplateDatabase != "" {
		details["template_database"] = d.TemplateDatabase
	}
	if d.TestName != "" {
		details["test_name"] = d.TestName
	}
	if d.CallerFile != "" {
		details["caller_file"] = d.CallerFile
	}
	if d.CallerPackage != "" {
		details["caller_package"] = d.CallerPackage
	}
	if d.FixturePolicy != "" {
		details["fixture_policy"] = d.FixturePolicy
	}
	if d.SchemaHash != "" {
		details["schema_hash"] = d.SchemaHash
	}
	if fixtureClass := postgresFixtureClass(d.FixturePolicy, reuseScope); fixtureClass != "" {
		details["fixture_class"] = fixtureClass
	}
	if d.ReuseGroup != "" {
		details["reuse_group"] = d.ReuseGroup
	}
	return details
}

// postgresFixtureClass names the kind of fixture an event concerns: the
// policy decides it, and where an event states no policy its reuse scope
// does.
func postgresFixtureClass(policy string, reuseScope string) string {
	switch policy {
	case PostgresFixturePolicyTransaction:
		return "transaction"
	case PostgresFixturePolicyTemplateClone:
		return "isolated_clone"
	case PostgresFixturePolicySuiteTemplate:
		return "suite_template"
	}
	switch reuseScope {
	case FixtureReuseMigrationScratch:
		return "migration_scratch"
	case FixtureReuseTransaction:
		return "transaction"
	}
	return ""
}

func fixtureActivityFromEvent(event Event) FixtureActivity {
	service := fixtureServiceForEvent(event.Type)
	if service == "" {
		return FixtureActivity{}
	}
	activity := FixtureActivity{
		Service:         service,
		Target:          stringDetail(event.Details, "target"),
		Operation:       fixtureOperationForEvent(event.Type),
		Strategy:        firstNonEmpty(stringDetail(event.Details, "strategy"), stringDetail(event.Details, "preparation_strategy")),
		FixturePolicy:   stringDetail(event.Details, "fixture_policy"),
		FixtureClass:    stringDetail(event.Details, "fixture_class"),
		ReuseScope:      firstNonEmpty(stringDetail(event.Details, "reuse_scope"), FixtureReusePerTest),
		ReuseGroup:      stringDetail(event.Details, "reuse_group"),
		CallerPackage:   stringDetail(event.Details, "caller_package"),
		CallerFile:      stringDetail(event.Details, "caller_file"),
		TestName:        stringDetail(event.Details, "test_name"),
		Count:           1,
		TotalDurationMS: int64Value(event.Details, "duration_ms"),
	}
	return activity
}

func fixtureServiceForEvent(eventType string) string {
	switch eventType {
	case EventPostgresDBCreated, EventPostgresDBDropped, EventPostgresDBRetired, EventPostgresDBMigrated, EventPostgresTransaction:
		return ServicePostgres
	case EventS3BucketCreated, EventS3BucketCleaned, EventS3PrefixCleaned:
		return ServiceObjectStore
	default:
		return ""
	}
}

func fixtureOperationForEvent(eventType string) string {
	switch eventType {
	case EventPostgresDBCreated:
		return "database-create"
	case EventPostgresDBDropped:
		return "database-drop"
	case EventPostgresDBRetired:
		return "database-retire"
	case EventPostgresDBMigrated:
		return "database-migrate"
	case EventPostgresTransaction:
		return "transaction"
	case EventS3BucketCreated:
		return "bucket-create"
	case EventS3BucketCleaned:
		return "bucket-clean"
	case EventS3PrefixCleaned:
		return "prefix-clean"
	default:
		return eventType
	}
}

func upsertFixtureActivity(values map[string]FixtureActivity, key string, activity FixtureActivity, initialize func(*FixtureActivity)) {
	if key == "" {
		return
	}
	existing := values[key]
	if existing.Count == 0 {
		initialize(&existing)
	}
	existing.Count += activity.Count
	existing.TotalDurationMS += activity.TotalDurationMS
	values[key] = existing
}

func sortedFixtureActivities(values map[string]FixtureActivity) []FixtureActivity {
	if len(values) == 0 {
		return nil
	}
	activities := make([]FixtureActivity, 0, len(values))
	for _, activity := range values {
		activities = append(activities, activity)
	}
	sort.Slice(activities, func(i, j int) bool {
		if activities[i].TotalDurationMS != activities[j].TotalDurationMS {
			return activities[i].TotalDurationMS > activities[j].TotalDurationMS
		}
		if activities[i].Count != activities[j].Count {
			return activities[i].Count > activities[j].Count
		}
		return fixtureActivitySortKey(activities[i]) < fixtureActivitySortKey(activities[j])
	})
	return activities
}

func topFixtureActivities(values []FixtureActivity, limit int) []FixtureActivity {
	if len(values) == 0 || limit <= 0 {
		return nil
	}
	sort.Slice(values, func(i, j int) bool {
		if values[i].TotalDurationMS != values[j].TotalDurationMS {
			return values[i].TotalDurationMS > values[j].TotalDurationMS
		}
		return fixtureActivitySortKey(values[i]) < fixtureActivitySortKey(values[j])
	})
	if len(values) > limit {
		values = values[:limit]
	}
	return values
}

func fixtureKey(parts ...string) string {
	trimmed := make([]string, 0, len(parts))
	nonEmpty := false
	for _, part := range parts {
		value := strings.TrimSpace(part)
		trimmed = append(trimmed, value)
		nonEmpty = nonEmpty || value != ""
	}
	if !nonEmpty {
		return ""
	}
	return strings.Join(trimmed, "\x1f")
}

func fixtureActivitySortKey(activity FixtureActivity) string {
	return strings.Join([]string{
		activity.Service,
		activity.Target,
		activity.Operation,
		activity.Strategy,
		activity.FixturePolicy,
		activity.FixtureClass,
		activity.ReuseScope,
		activity.CallerPackage,
		activity.TestName,
	}, "\x1f")
}

func strategyForPostgresCreateEvent(event Event) string {
	if strategy := stringDetail(event.Details, "preparation_strategy"); strategy != "" {
		return normalizePostgresPreparationStrategy(strategy)
	}
	switch event.Kind {
	case PostgresPreparationTemplate:
		return PostgresPreparationTemplate
	case PostgresPreparationTemplateClone:
		return PostgresPreparationTemplateClone
	case "scratch":
		return PostgresPreparationFreshMigration
	default:
		return ""
	}
}

func strategyForPostgresMigratedEvent(event Event) string {
	if strategy := stringDetail(event.Details, "preparation_strategy"); strategy != "" {
		return normalizePostgresPreparationStrategy(strategy)
	}
	if event.Kind == PostgresPreparationTemplate {
		return PostgresPreparationTemplate
	}
	return PostgresPreparationFreshMigration
}

func normalizePostgresPreparationStrategy(strategy string) string {
	switch strategy {
	case PostgresPreparationTemplate, PostgresPreparationTemplateClone, PostgresPreparationFreshMigration:
		return strategy
	default:
		return ""
	}
}

func upsertPostgresPreparation(preparations map[string]PostgresDatabasePreparation, event Event, strategy string) {
	if event.Name == "" || strategy == "" {
		return
	}

	existing := preparations[event.Name]
	if existing.Name == "" {
		existing.Name = event.Name
	}
	if existing.Timestamp == "" || event.Timestamp < existing.Timestamp {
		existing.Timestamp = event.Timestamp
	}
	if existing.PID == 0 {
		existing.PID = event.PID
	}
	if strategy != "" {
		existing.Strategy = strategy
	}
	if target := stringDetail(event.Details, "target"); target != "" {
		existing.Target = target
	}
	if templateDB := stringDetail(event.Details, "template_database"); templateDB != "" {
		existing.TemplateDatabase = templateDB
	}
	if schemaHash := stringDetail(event.Details, "schema_hash"); schemaHash != "" {
		existing.SchemaHash = schemaHash
	}
	if fixtureClass := stringDetail(event.Details, "fixture_class"); fixtureClass != "" {
		existing.FixtureClass = fixtureClass
	}
	preparations[event.Name] = existing
}

func sortedPostgresPreparations(preparations map[string]PostgresDatabasePreparation) []PostgresDatabasePreparation {
	if len(preparations) == 0 {
		return nil
	}
	values := make([]PostgresDatabasePreparation, 0, len(preparations))
	for _, preparation := range preparations {
		values = append(values, preparation)
	}
	sort.Slice(values, func(i, j int) bool {
		if values[i].Name != values[j].Name {
			return values[i].Name < values[j].Name
		}
		return values[i].Timestamp < values[j].Timestamp
	})
	return values
}

func upsertWebE2EFixture(fixtures map[string]BrowserE2EFixtureRef, event Event) {
	fixture := webE2EFixtureFromEvent(event)
	key := fixtureKey(fixture.DatabaseName, fixture.Bucket, fixture.Target)
	if key == "" {
		return
	}
	existing := fixtures[key]
	if existing.Timestamp == "" || fixture.Timestamp > existing.Timestamp {
		fixtures[key] = fixture
	}
}

func sortedWebE2EFixtures(fixtures map[string]BrowserE2EFixtureRef) []BrowserE2EFixtureRef {
	if len(fixtures) == 0 {
		return nil
	}
	values := make([]BrowserE2EFixtureRef, 0, len(fixtures))
	for _, fixture := range fixtures {
		values = append(values, fixture)
	}
	sort.Slice(values, func(i, j int) bool {
		if values[i].Target != values[j].Target {
			return values[i].Target < values[j].Target
		}
		if values[i].DatabaseName != values[j].DatabaseName {
			return values[i].DatabaseName < values[j].DatabaseName
		}
		if values[i].Bucket != values[j].Bucket {
			return values[i].Bucket < values[j].Bucket
		}
		return values[i].Timestamp < values[j].Timestamp
	})
	return values
}

func earliestTimestamp(current string, candidate string) string {
	if current == "" || candidate < current {
		return candidate
	}
	return current
}

func latestTimestamp(current string, candidate string) string {
	if current == "" || candidate > current {
		return candidate
	}
	return current
}

func sortedKeys(values map[string]struct{}) []string {
	if len(values) == 0 {
		return nil
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func stringDetail(details map[string]any, key string) string {
	if details == nil {
		return ""
	}
	value, ok := details[key]
	if !ok {
		return ""
	}
	text, ok := value.(string)
	if !ok {
		return ""
	}
	return text
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func boolDetail(details map[string]any, key string) bool {
	if details == nil {
		return false
	}
	value, ok := details[key]
	if !ok {
		return false
	}
	boolValue, ok := value.(bool)
	return ok && boolValue
}

func intDetail(details map[string]any, key string) (int, bool) {
	if details == nil {
		return 0, false
	}
	value, ok := details[key]
	if !ok {
		return 0, false
	}
	switch typed := value.(type) {
	case float64:
		return int(typed), true
	case int:
		return typed, true
	default:
		return 0, false
	}
}

func intValue(details map[string]any, key string) int {
	value, _ := intDetail(details, key)
	return value
}

func int64Value(details map[string]any, key string) int64 {
	if details == nil {
		return 0
	}
	value, ok := details[key]
	if !ok {
		return 0
	}
	switch typed := value.(type) {
	case float64:
		return int64(typed)
	case int:
		return int64(typed)
	case int64:
		return typed
	default:
		return 0
	}
}
