package operator

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	"github.com/JochiRaider/cartulary/internal/app/configassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/contractadmission"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/processlease"
	"github.com/google/uuid"
)

const referencePackImportUsage = "operator reference-pack import <bundle_name> [--timeout-seconds <seconds>]"

const (
	referencePackResultSchemaID = "cartulary.reference_pack_operator_result.v1"
	// referencePackTimeoutMarginSeconds is added to
	// limits.reference_packs.max_verification_seconds for the default command
	// bound, so a healthy import never reaches it.
	referencePackTimeoutMarginSeconds = 60
	// referencePackObservationInterval paces Job observation.
	referencePackObservationInterval = time.Second
)

// The closed internal_error reasons of the import command (RP-REQ-182). Each
// names the step that failed, and the last one names the Job's own failure. A
// step is classified by where it failed and by typed errors, never by error
// text.
const (
	referencePackConfigurationUnavailable = "configuration_unavailable"
	referencePackSchemaNotReady           = "schema_not_ready"
	referencePackRetainedStateUnavailable = "retained_state_unavailable"
	referencePackProcessLeaseUnavailable  = "process_lease_unavailable"
	referencePackStorageUnavailable       = "storage_unavailable"
	referencePackAdmissionFailed          = "admission_failed"
	referencePackObservationFailed        = "observation_failed"
	referencePackJobExecutionFailed       = "job_execution_failed"
)

// errReferencePackLeaseLost is the cancellation cause of the local runtime
// when its serving lease is lost or uncertain.
var errReferencePackLeaseLost = errors.New("reference pack: operator serving lease lost")

type referencePackOperatorResult struct {
	SchemaID        string  `json:"schema_id"`
	OperationID     string  `json:"operation_id"`
	Result          string  `json:"result"`
	ContainerSHA256 *string `json:"container_sha256"`
	PackKey         *string `json:"pack_key"`
	PackVersion     *string `json:"pack_version"`
	JobID           *string `json:"job_id"`
	ErrorCode       *string `json:"error_code"`
	ReasonCode      *string `json:"reason_code"`
}

func newReferencePackOperatorResult(id uuid.UUID) referencePackOperatorResult {
	return referencePackOperatorResult{SchemaID: referencePackResultSchemaID, OperationID: id.String(), Result: "failed"}
}

// fail records a failure and keeps the attribution already known. An empty
// reason leaves reason_code null.
func (r *referencePackOperatorResult) fail(code, reason string) {
	r.Result = "failed"
	r.ErrorCode = &code
	r.ReasonCode = nil
	if reason != "" {
		r.ReasonCode = &reason
	}
}

// referencePackImportCommand is a parsed import command.
type referencePackImportCommand struct {
	bundle string
	// timeout is the supplied command bound, or zero when the flag is omitted.
	timeout time.Duration
}

// parseReferencePackImport accepts one bundle name and at most one
// --timeout-seconds flag, in either order. The flag takes its value as the
// next argument or after an equals sign.
func parseReferencePackImport(args []string) (referencePackImportCommand, bool) {
	var command referencePackImportCommand
	if len(args) < 2 || args[0] != "reference-pack" || args[1] != "import" {
		return command, false
	}
	hasBundle, hasTimeout := false, false
	for index := 2; index < len(args); index++ {
		token := args[index]
		// A bundle name never starts with a hyphen.
		if !strings.HasPrefix(token, "-") {
			if hasBundle || !reference_data.ValidOperatorBundleName(token) {
				return command, false
			}
			command.bundle, hasBundle = token, true
			continue
		}
		name, value, hasEquals := strings.Cut(token, "=")
		if name != "--timeout-seconds" || hasTimeout {
			return command, false
		}
		hasTimeout = true
		if !hasEquals {
			index++
			if index >= len(args) {
				return command, false
			}
			value = args[index]
		}
		seconds, err := strconv.Atoi(value)
		if err != nil || strconv.Itoa(seconds) != value || seconds < 1 || int64(seconds) > referencePackMaxTimeoutSeconds() {
			return command, false
		}
		command.timeout = time.Duration(seconds) * time.Second
	}
	return command, hasBundle
}

// referencePackMaxTimeoutSeconds is the greatest command bound: the greatest
// verification limit that a deployment may configure, plus the margin.
func referencePackMaxTimeoutSeconds() int64 {
	return reference_data.VerificationSecondsCeiling() + referencePackTimeoutMarginSeconds
}

// referencePackDefaultTimeout is the command bound when the flag is omitted:
// limits.reference_packs.max_verification_seconds plus the margin. A
// configuration that startup validation rejects can hold any value, so the
// limit is clamped to its valid ceiling.
func referencePackDefaultTimeout(loaded configassembly.Loaded) time.Duration {
	seconds := loaded.Deployment().Limits.ReferencePacks.MaxVerificationSeconds
	seconds = min(max(seconds, 0), reference_data.VerificationSecondsCeiling())
	return time.Duration(seconds+referencePackTimeoutMarginSeconds) * time.Second
}

// referencePackLocalImport admits one import and observes its Job. It returns
// the result and, when the import stopped on an operational failure instead of
// a typed outcome, the internal_error reason of the step that failed.
type referencePackLocalImport interface {
	importAndObserve(context.Context, uuid.UUID, string) (referencePackOperatorResult, string)
}

// referencePackOpenFailure is the step at which opening the local runtime
// failed. The cause is kept for typed checks and is never written out.
type referencePackOpenFailure struct {
	step string
	err  error
}

// refusal returns the typed refusal that the cause carries, if any. A refusal
// is an outcome of its own and not an internal_error: the deployment does not
// claim the profile, or its retained content is incompatible.
func (f *referencePackOpenFailure) refusal() (code, reason string, ok bool) {
	switch {
	case errors.Is(f.err, referenceassembly.ErrImportNotAdmitted):
		return "extension_profile_not_claimed", "", true
	case contractadmission.IsIncompatible(f.err):
		return "reference_pack_operation_rejected", "contract_incompatible", true
	}
	return "", "", false
}

type referencePackExecutor struct {
	transport      operatorTransport
	loadConfig     func(string) (configassembly.Loaded, error)
	newOperationID func() uuid.UUID
	// now starts the command deadline. Production uses time.Now, whose
	// monotonic reading the deadline keeps.
	now  func() time.Time
	open func(context.Context, configassembly.Loaded) (referencePackLocalImport, func(), *referencePackOpenFailure)
}

func (e referencePackExecutor) runCommand(ctx context.Context, args []string) int {
	id := e.newOperationID()
	result := newReferencePackOperatorResult(id)
	exit := e.execute(ctx, args, id, &result)
	data, err := canonicaljson.Marshal(result)
	if err != nil {
		return 3
	}
	if n, err := normalizeOperatorWriter(e.transport.stdout).Write(append(data, '\n')); err != nil || n != len(data)+1 {
		return 3
	}
	return exit
}

// execute runs the command under its deadline and fills the result. The
// deadline starts when argument parsing succeeds and covers every later step.
// A step that fails after the deadline or after the caller cancelled reports
// that, with exit 4; a typed rejection or a terminal Job keeps its own code.
func (e referencePackExecutor) execute(caller context.Context, args []string, id uuid.UUID, result *referencePackOperatorResult) int {
	command, ok := parseReferencePackImport(args)
	if !ok {
		result.fail("invalid_operator_request", "")
		_, _ = fmt.Fprintln(normalizeOperatorWriter(e.transport.stderr), "usage: "+referencePackImportUsage)
		return 2
	}
	started := e.now()
	loaded, loadErr := e.loadConfig("")
	timeout := command.timeout
	if timeout == 0 {
		timeout = referencePackDefaultTimeout(loaded)
	}
	ctx, cancel := context.WithDeadline(caller, started.Add(timeout))
	defer cancel()
	// A caller that ended, by cancellation or by a deadline of its own, is
	// caller cancellation. With a live caller only the command deadline ends
	// the context.
	stopped := func(step string) int {
		switch {
		case caller.Err() != nil:
			result.fail("operation_cancelled", "caller_cancelled")
			return 4
		case ctx.Err() != nil:
			result.fail("operation_timed_out", "timeout_elapsed")
			return 4
		}
		result.fail("internal_error", step)
		return 3
	}
	if loadErr != nil {
		return stopped(referencePackConfigurationUnavailable)
	}
	port, closePort, failure := e.open(ctx, loaded)
	if failure != nil {
		if code, reason, ok := failure.refusal(); ok {
			result.fail(code, reason)
			return 3
		}
		return stopped(failure.step)
	}
	defer closePort()
	imported, step := port.importAndObserve(ctx, id, command.bundle)
	*result = imported
	switch {
	case step != "":
		return stopped(step)
	case result.Result == "succeeded":
		return 0
	}
	return 3
}

type referencePackLocalRuntime struct {
	ctx       context.Context
	storage   *referenceassembly.RootStorage
	admission reference_data.ImportAdmission
	jobs      referenceassembly.JobReader
	// ticker paces Job observation.
	ticker func(time.Duration) (<-chan time.Time, func())
}

// referencePackRuntimeOpener opens the local runtime of the import command.
// A fatal record of its verification lifetime goes to stderr, which is the
// command's transport.
func referencePackRuntimeOpener(stderr io.Writer) func(context.Context, configassembly.Loaded) (referencePackLocalImport, func(), *referencePackOpenFailure) {
	return func(ctx context.Context, loaded configassembly.Loaded) (referencePackLocalImport, func(), *referencePackOpenFailure) {
		return openReferencePackLocalRuntime(ctx, loaded, stderr)
	}
}

// openReferencePackLocalRuntime opens what the import needs: configuration,
// the deployment's claims, the database, the import lease, storage, one
// collection sweep and then admission. Nothing before the lease changes the
// deployment, and a deployment that does not admit the import is refused
// before the database is reached.
func openReferencePackLocalRuntime(ctx context.Context, loaded configassembly.Loaded, stderr io.Writer) (port referencePackLocalImport, close func(), failure *referencePackOpenFailure) {
	failed := func(step string, err error) (referencePackLocalImport, func(), *referencePackOpenFailure) {
		return nil, nil, &referencePackOpenFailure{step: step, err: err}
	}
	if err := loaded.ValidateForStartup(); err != nil {
		return failed(referencePackConfigurationUnavailable, err)
	}
	cfg := loaded.Deployment()
	lifetime, err := referenceVerificationLifetime(time.Duration(cfg.Timeouts.Extensions.CancellationGraceSeconds)*time.Second, stderr)
	if err != nil {
		return failed(referencePackConfigurationUnavailable, err)
	}
	// A deployment that does not claim the profile is refused here, from the
	// configuration and the claim contracts alone. The caller reads that typed
	// refusal from the cause.
	admitted, err := referenceassembly.ResolveOperatorImport(loaded.RequestedClaims().ProfileIDs())
	if err != nil {
		return failed(referencePackAdmissionFailed, err)
	}
	settings, err := postgres.ResolveSettings(configassembly.PostgresBinding(cfg), postgres.PurposeRuntime, nil)
	if err != nil {
		return failed(referencePackConfigurationUnavailable, err)
	}
	pool, err := postgres.Setup(ctx, settings)
	if err != nil {
		return failed(referencePackSchemaNotReady, err)
	}
	cleanups := []func(){pool.Close}
	cleanup := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}
	defer func() {
		if failure != nil {
			cleanup()
		}
	}()
	if err := database_migrations.RequireApplicationCryptoFormat(ctx, pool.Pool()); err != nil {
		return failed(referencePackSchemaNotReady, err)
	}
	source, err := dbmigrations.Source()
	if err != nil {
		return failed(referencePackSchemaNotReady, err)
	}
	if err := database_migrations.EnsureSchemaReady(ctx, pool.Pool(), source); err != nil {
		return failed(referencePackSchemaNotReady, err)
	}
	// An incompatible retained state is a typed rejection, which the caller
	// reads from the cause. Any other failure here is an operational failure
	// of the retained-state checks; the schema was found ready above.
	if err := referenceassembly.ValidateRetainedRuntimeState(ctx, pool.Pool()); err != nil {
		return failed(referencePackRetainedStateUnavailable, err)
	}
	operationCtx, cancel := context.WithCancelCause(ctx)
	cleanups = append(cleanups, func() { cancel(nil) })
	lease, err := processlease.AcquireApplicationRecoveryServing(operationCtx, pool.Pool(), time.Duration(cfg.Timeouts.Extensions.ProcessLeaseAcquireSeconds)*time.Second, time.Duration(cfg.Timeouts.Extensions.ProcessLeaseLossDetectionSeconds)*time.Second)
	if err != nil {
		return failed(referencePackProcessLeaseUnavailable, err)
	}
	cleanups = append(cleanups, lease.Close)
	lease.StartMonitor(operationCtx)
	go func() {
		for {
			select {
			case <-operationCtx.Done():
				return
			case event := <-lease.Events():
				if event.State == processlease.StateLost || event.State == processlease.StateUncertain {
					cancel(errReferencePackLeaseLost)
					return
				}
			}
		}
	}()
	// A step that fails after the lease is lost failed because of that loss.
	afterLease := func(step string, err error) (referencePackLocalImport, func(), *referencePackOpenFailure) {
		return failed(referencePackLeaseStep(operationCtx, step), err)
	}

	storage, err := referenceassembly.NewRootStorage(cfg.Roots.TemporaryWork.Path, cfg.Roots.ReferencePackStorage.Path)
	if err != nil {
		return afterLease(referencePackStorageUnavailable, err)
	}
	cleanups = append(cleanups, storage.Close)
	// The sweep that the server runs before it serves: scratch, then
	// unreferenced objects, within the collection budget.
	if err := reference_data.SweepObjects(operationCtx, pool.Pool(), storage, storage, nil); err != nil {
		return afterLease(referencePackStorageUnavailable, err)
	}
	admission, jobReader, err := admitted.Open(operationCtx, referenceassembly.OperatorImportOptions{
		Postgres: pool.Pool(), Storage: storage, ClockTrusted: cfg.ReferencePacks.ClockTrusted, Limits: configassembly.ReferencePackLimits(cfg),
		Now: func() time.Time { return time.Now().UTC() }, Lifetime: lifetime,
	})
	if err != nil {
		return afterLease(referencePackAdmissionFailed, err)
	}
	return &referencePackLocalRuntime{ctx: operationCtx, storage: storage, admission: admission, jobs: jobReader, ticker: func(interval time.Duration) (<-chan time.Time, func()) {
		ticker := time.NewTicker(interval)
		return ticker.C, ticker.Stop
	}}, cleanup, nil
}

// referencePackLeaseStep returns the lease reason when the runtime stopped
// because its serving lease was lost, and the failing step otherwise.
func referencePackLeaseStep(runtime context.Context, step string) string {
	if errors.Is(context.Cause(runtime), errReferencePackLeaseLost) {
		return referencePackProcessLeaseUnavailable
	}
	return step
}

// importAndObserve runs under the caller's context and also stops when the
// runtime's serving lease is lost. It never cancels or replays an admitted
// Job: a result that stops early keeps the Job, digest and pack identity it
// already knows.
func (r *referencePackLocalRuntime) importAndObserve(ctx context.Context, id uuid.UUID, name string) (referencePackOperatorResult, string) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(r.ctx, cancel)()
	result := newReferencePackOperatorResult(id)
	stopped := func(step string) (referencePackOperatorResult, string) {
		step = referencePackLeaseStep(r.ctx, step)
		result.fail("internal_error", step)
		return result, step
	}
	reader, err := r.storage.OpenIncoming(ctx, name)
	if err != nil {
		return stopped(referencePackStorageUnavailable)
	}
	pending, err := r.admission.PrepareImport(ctx, reader)
	closeErr := reader.Close()
	if pending != nil {
		defer pending.Close()
	}
	if closeErr != nil {
		return stopped(referencePackStorageUnavailable)
	}
	if err != nil {
		if rejected, ok := reference_data.ImportContentRejection(err); ok {
			result.fail("reference_pack_verification_failed", rejected.Code)
			return result, ""
		}
		// Reading the incoming file and publishing its input bytes are storage
		// steps of preparation.
		var storageFailure *reference_data.ImportStorageError
		if errors.As(err, &storageFailure) {
			return stopped(referencePackStorageUnavailable)
		}
		return stopped(referencePackAdmissionFailed)
	}
	digest := pending.SHA256()
	result.ContainerSHA256 = &digest
	key, version := pending.Identity()
	if key != "" {
		result.PackKey = &key
		result.PackVersion = &version
	}
	accepted, err := pending.AcceptLocalOperator(ctx, id)
	if err != nil {
		var rejection *reference_data.OperationRejection
		if errors.As(err, &rejection) {
			result.fail("reference_pack_operation_rejected", rejection.Reason)
			return result, ""
		}
		return stopped(referencePackAdmissionFailed)
	}
	result.JobID = &accepted.Job.JobID
	jobID, err := uuid.Parse(accepted.Job.JobID)
	if err != nil {
		return stopped(referencePackObservationFailed)
	}
	if !r.observe(ctx, jobID, &result) {
		return stopped(referencePackObservationFailed)
	}
	return result, ""
}

// observe reads the admitted Job until it is terminal and records the
// terminal outcome. It reports false when a read failed or the context ended
// first. It only reads: the Job continues under the deployment's worker.
func (r *referencePackLocalRuntime) observe(ctx context.Context, jobID uuid.UUID, result *referencePackOperatorResult) bool {
	ticks, stop := r.ticker(referencePackObservationInterval)
	defer stop()
	for {
		job, err := r.jobs.Get(ctx, jobID)
		if err != nil {
			return false
		}
		switch job.Status {
		case jobs.StatusSucceeded:
			result.Result = "succeeded"
			result.ErrorCode = nil
			result.ReasonCode = nil
			return true
		case jobs.StatusFailed:
			// A failed Job without a summary declares no code: the command
			// read no outcome, which is its observation step.
			result.fail("internal_error", referencePackObservationFailed)
			if job.ErrorSummary != nil {
				reason, _ := job.ErrorSummary.Details["reason_code"].(string)
				// A Job's own internal_error is the Job's failure and no step
				// of this command. It takes the one registry reason that says
				// so, whatever detail the Job carried.
				if job.ErrorSummary.Code == "internal_error" {
					reason = referencePackJobExecutionFailed
				}
				result.fail(job.ErrorSummary.Code, reason)
			}
			return true
		case jobs.StatusCanceled:
			result.fail("job_canceled", "")
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticks:
		}
	}
}
