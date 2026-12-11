package recoveryassembly

import (
	"context"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/jobassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry"
	telemetryconfiguration "github.com/JochiRaider/cartulary/internal/platform/telemetry/configuration"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// recoveryOperations are the operation tokens of Core 01 REQ-01-594 that the
// cartulary.recovery scope observes (OpenTelemetry NLSpec OTEL-REQ-060).
var recoveryOperations = []string{
	string(application.OperationBackupInspectLatest),
	string(application.OperationBackupCreate),
	string(application.OperationBackupPrune),
	string(application.OperationBackupExportLatest),
	string(application.OperationRestoreLatest),
	string(application.OperationRestoreBundle),
	string(application.OperationRestoreVerifyLatest),
	string(application.OperationRestoreVerifyDue),
}

// recoveryPhases are the progress phase tokens of Core 01 REQ-01-594.
var recoveryPhases = []string{
	"preflight", "catalog_select", "artifact_validate", "artifact_sweep", "backup_disposal",
	"postgres_backup", "object_backup", "attestation_write", "transfer_copy", "postgres_restore",
	"object_restore", "projection_rebuild", "invariant_check", "workbook_probe", "attestation_update",
	"journal_write", "finalize",
}

// recoveryErrorClasses maps each Core 01 REQ-01-595 operator code to its
// cartulary.error_class (OpenTelemetry NLSpec OTEL-REQ-153). The class agrees
// with the result telemetryResult gives the code: the lock conflict is
// concurrency_conflict and the timeout is timeout.
var recoveryErrorClasses = map[string]string{
	"invalid_operator_request":       "request_invalid",
	"recovery_key_unavailable":       "dependency_unavailable",
	"backup_set_not_found":           "not_found",
	"backup_integrity_failed":        "policy_rejected",
	"unsafe_restore_target":          "policy_rejected",
	"recovery_operation_in_progress": "concurrency_conflict",
	"operation_timed_out":            "timeout",
	"backup_create_failed":           "internal_error",
	"backup_prune_failed":            "internal_error",
	"backup_export_failed":           "internal_error",
	"restore_failed":                 "internal_error",
	"verification_failed":            "internal_error",
}

// OperationOutcome is how an operator invocation ended, as its result object
// states it.
type OperationOutcome struct {
	// Result is the result object's result: succeeded, no_op or failed.
	Result string
	// ErrorCode is the result object's error code, empty when it carries no
	// error.
	ErrorCode string
	ExitCode  int
	// Canceled reports an invocation that was cancelled.
	Canceled bool
}

// telemetryResult maps an outcome to cartulary.result as OTEL-REQ-060 states.
func telemetryResult(outcome OperationOutcome) string {
	switch {
	case outcome.Result == "succeeded" || outcome.Result == "no_op":
		return "success"
	case outcome.ErrorCode == "recovery_operation_in_progress":
		return "conflict"
	case outcome.ErrorCode == "operation_timed_out":
		return "timeout"
	case outcome.Canceled:
		return "canceled"
	case outcome.ExitCode == 2 || outcome.ExitCode == 3:
		return "rejected"
	default:
		return "failed"
	}
}

func errorStatus(result string) bool {
	return result != "success" && result != "canceled"
}

// errorAttributes are the error attributes of a span that ends with result
// (OTEL-REQ-060): on rejected, conflict, timeout and failed, the code, its
// class and error.type equal to the class; on success and canceled, none.
// Every failure carries one of the REQ-01-595 codes; a code outside them is
// not emitted, and its span is classed internal_error.
func errorAttributes(result string, code string) []attribute.KeyValue {
	if !errorStatus(result) {
		return nil
	}
	class, known := recoveryErrorClasses[code]
	attrs := make([]attribute.KeyValue, 0, 3)
	if known {
		attrs = append(attrs, attribute.String("cartulary.error_code", code))
	} else {
		class = "internal_error"
	}
	attrs = append(attrs, attribute.String("cartulary.error_class", class), attribute.String("error.type", class))
	return telemetry.SafeAttributes(attrs...)
}

// OperationInvocation is the telemetry of one operator invocation: its
// `recovery.<operation>` span, one `recovery.phase` child span per phase it
// enters, and one duration point. Every attribute is a closed token. Its
// methods are safe on a nil invocation, which observes nothing, and none of
// them returns an error: a failure to record changes nothing else.
type OperationInvocation struct {
	mu            sync.Mutex
	ctx           context.Context
	tracer        trace.Tracer
	operation     string
	startedAt     time.Time
	span          trace.Span
	phase         string
	phaseSpan     trace.Span
	releaseFailed bool
	duration      metric.Float64Histogram
	instrumentErr error
	ended         bool
}

// BeginOperation starts the operation span of one invocation at startedAt,
// which carries the monotonic reading its duration is measured from. Tracer
// and meter come from the current global providers, so the operator calls it
// after bootstrap. An operation outside the eight tokens is not observed.
func BeginOperation(ctx context.Context, serviceVersion string, operation string, startedAt time.Time) *OperationInvocation {
	if !slices.Contains(recoveryOperations, operation) {
		return nil
	}
	tracer := telemetry.Tracer(telemetry.ScopeRecovery, serviceVersion)
	ctx, span := tracer.Start(ctx, "recovery."+operation,
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithTimestamp(startedAt),
		trace.WithAttributes(telemetry.SafeAttributes(attribute.String("cartulary.operation", operation))...))
	duration, instrumentErr := telemetry.Meter(telemetry.ScopeRecovery, serviceVersion).Float64Histogram(
		telemetry.RecoveryOperationDurationMetricName,
		metric.WithUnit("s"),
		metric.WithDescription("Recovery operator operation duration by closed outcome."))
	return &OperationInvocation{
		ctx: ctx, tracer: tracer, operation: operation, startedAt: startedAt, span: span,
		duration: duration, instrumentErr: instrumentErr,
	}
}

// ReportProgress starts a phase span when the invocation enters a phase other
// than the one it is in, and ends the previous one as a success. Progress
// within a phase, and a token outside the closed phase list, start nothing.
func (invocation *OperationInvocation) ReportProgress(phase string) {
	if invocation == nil {
		return
	}
	invocation.mu.Lock()
	defer invocation.mu.Unlock()
	if invocation.ended || phase == invocation.phase || !slices.Contains(recoveryPhases, phase) {
		return
	}
	invocation.endPhase("success", nil)
	_, invocation.phaseSpan = invocation.tracer.Start(invocation.ctx, "recovery.phase",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(telemetry.SafeAttributes(
			attribute.String("cartulary.operation", invocation.operation),
			attribute.String("cartulary.phase", phase))...))
	invocation.phase = phase
}

// TargetReleaseFailed records that the target serving lease's release failed.
// An operation span that ends with success or canceled then carries the
// diagnostic class target_release_failed, with no error.type and no status
// change; on an error result the code's class stands (OTEL-REQ-060). The
// result never changes.
func (invocation *OperationInvocation) TargetReleaseFailed() {
	if invocation == nil {
		return
	}
	invocation.mu.Lock()
	defer invocation.mu.Unlock()
	if !invocation.ended {
		invocation.releaseFailed = true
	}
}

// End ends the open phase span and the operation span with the outcome's
// result and records the duration point. Only the first call counts.
func (invocation *OperationInvocation) End(outcome OperationOutcome) {
	if invocation == nil {
		return
	}
	invocation.mu.Lock()
	defer invocation.mu.Unlock()
	if invocation.ended {
		return
	}
	invocation.ended = true
	result := telemetryResult(outcome)
	errorAttrs := errorAttributes(result, outcome.ErrorCode)
	invocation.endPhase(result, errorAttrs)
	attrs := telemetry.SafeAttributes(
		attribute.String("cartulary.operation", invocation.operation),
		attribute.String("cartulary.result", result))
	spanAttrs := append(slices.Clone(attrs), errorAttrs...)
	if invocation.releaseFailed && !errorStatus(result) {
		spanAttrs = append(spanAttrs, telemetry.SafeAttributes(attribute.String("cartulary.error_class", "target_release_failed"))...)
	}
	invocation.span.SetAttributes(spanAttrs...)
	if errorStatus(result) {
		invocation.span.SetStatus(codes.Error, "")
	}
	invocation.span.End()
	if invocation.instrumentErr == nil {
		invocation.duration.Record(invocation.ctx, max(time.Since(invocation.startedAt).Seconds(), 0), metric.WithAttributes(attrs...))
	}
}

// endPhase ends the open phase span with result and the error attributes of
// that result.
func (invocation *OperationInvocation) endPhase(result string, errorAttrs []attribute.KeyValue) {
	if invocation.phaseSpan == nil {
		return
	}
	invocation.phaseSpan.SetAttributes(append(telemetry.SafeAttributes(attribute.String("cartulary.result", result)), errorAttrs...)...)
	if errorStatus(result) {
		invocation.phaseSpan.SetStatus(codes.Error, "")
	}
	invocation.phaseSpan.End()
	invocation.phaseSpan = nil
}

// OperatorTelemetrySettings is what the operator's telemetry boundary needs
// from a deployment configuration.
type OperatorTelemetrySettings struct {
	Telemetry           telemetryconfiguration.Config
	DeploymentProfile   string
	RequestedProfileIDs []string
}

// OperatorTelemetry is the operator process's telemetry boundary for one
// Recovery command (OpenTelemetry NLSpec, operator bootstrap). It bootstraps
// from the command's configuration once that loads and before the operation
// starts, with the resource identity the server would resolve from the same
// claims, and shuts down once after the result is written, flushing for at
// most telemetry.shutdown.flush_timeout_ms. A configuration, claim or
// bootstrap failure leaves telemetry off and changes nothing else. It is also
// the Recovery service's observer, so a failed target lease release reaches
// the invocation's operation span.
type OperatorTelemetry struct {
	load    func(configPath string) (OperatorTelemetrySettings, error)
	environ func() []string

	mu         sync.Mutex
	began      bool
	shut       bool
	runtime    *telemetry.Runtime
	flush      time.Duration
	invocation *OperationInvocation
}

var _ application.Observer = (*OperatorTelemetry)(nil)

// NewOperatorTelemetry returns the boundary; load reads a command's
// configuration.
func NewOperatorTelemetry(load func(configPath string) (OperatorTelemetrySettings, error)) *OperatorTelemetry {
	return &OperatorTelemetry{load: load, environ: os.Environ}
}

// Begin loads the configuration at configPath, bootstraps telemetry and
// starts the operation span. It runs once and returns nil when telemetry does
// not run.
func (boundary *OperatorTelemetry) Begin(ctx context.Context, operation string, configPath string, startedAt time.Time) *OperationInvocation {
	boundary.mu.Lock()
	defer boundary.mu.Unlock()
	if boundary.began {
		return boundary.invocation
	}
	boundary.began = true
	settings, err := boundary.load(configPath)
	if err != nil {
		return nil
	}
	// The identity comes from the same plan resolution the server uses. A
	// plan that does not resolve starts no telemetry.
	deployment, err := jobassembly.ResolveGeneratedDeployment(settings.RequestedProfileIDs)
	if err != nil {
		return nil
	}
	claims := deployment.Plan.ResolvedClaims()
	runtime, err := telemetry.Bootstrap(ctx, settings.Telemetry, settings.DeploymentProfile, processEnvironment(boundary.environ()),
		telemetry.WithResolvedClaimIdentity(telemetry.ResolvedClaimIdentity{ProfileIDs: claims.ProfileIDs(), SHA256: claims.SHA256()}))
	if err != nil {
		return nil
	}
	boundary.runtime = runtime
	boundary.flush = time.Duration(settings.Telemetry.Shutdown.FlushTimeoutMS) * time.Millisecond
	boundary.invocation = BeginOperation(ctx, settings.Telemetry.Resource.ServiceVersion, operation, startedAt)
	return boundary.invocation
}

// TargetReleaseFailed implements application.Observer.
func (boundary *OperatorTelemetry) TargetReleaseFailed() {
	boundary.mu.Lock()
	invocation := boundary.invocation
	boundary.mu.Unlock()
	invocation.TargetReleaseFailed()
}

// Shutdown flushes and shuts telemetry down once.
func (boundary *OperatorTelemetry) Shutdown() {
	boundary.mu.Lock()
	defer boundary.mu.Unlock()
	if boundary.shut {
		return
	}
	boundary.shut = true
	if boundary.runtime == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), boundary.flush)
	defer cancel()
	_ = boundary.runtime.Shutdown(ctx)
}

func processEnvironment(entries []string) map[string]string {
	env := make(map[string]string, len(entries))
	for _, entry := range entries {
		key, value, ok := strings.Cut(entry, "=")
		if ok && key != "" {
			env[key] = value
		}
	}
	return env
}
