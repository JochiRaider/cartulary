package referenceassembly_test

import (
	"errors"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	verificationtest "github.com/JochiRaider/cartulary/internal/testutil/referencetest"
	"github.com/jackc/pgx/v5/pgxpool"
)

// No operation is executed here; live Jobs tests exercise the constructed ports.
type constructionStorage struct{ reference_data.ArtifactStorage }
type constructionFinalizer struct {
	reference_data.JobSuccessFinalizer
}
type constructionRunner struct{ registered bool }

func (r *constructionRunner) RegisterHandler(kind string, handler jobs.HandlerFunc) error {
	if r.registered {
		return errors.New("duplicate worker")
	}
	if kind != reference_data.LifecycleWorkerKind || handler == nil {
		return errors.New("wrong worker")
	}
	r.registered = true
	return nil
}

func TestReferencePackAdministrationConstruction_Unit(t *testing.T) {
	validRuntime := reference_data.RuntimeOptions{
		Postgres: &pgxpool.Pool{}, Storage: constructionStorage{}, Limits: verificationtest.DefaultLimits(),
		Finalizer: constructionFinalizer{}, Now: time.Now, Lifetime: verificationtest.Lifetime(t),
	}
	validJobs := reference_data.AdministrationJobs{
		Admission: &jobs.TransactionService{}, Operations: &jobs.Manager{}, ExecutionGuard: &jobs.TransactionService{},
		RegistryUsage: referenceassembly.RegistryUsage{}, Finalizer: constructionFinalizer{},
	}
	for _, test := range []struct {
		name string
		omit func(*reference_data.RuntimeOptions)
	}{
		{"database", func(o *reference_data.RuntimeOptions) { o.Postgres = nil }},
		{"storage", func(o *reference_data.RuntimeOptions) { o.Storage = nil }},
		{"mutation finalizer", func(o *reference_data.RuntimeOptions) { o.Finalizer = nil }},
		{"clock", func(o *reference_data.RuntimeOptions) { o.Now = nil }},
		{"verification lifetime", func(o *reference_data.RuntimeOptions) { o.Lifetime = nil }},
		{"verification seconds", func(o *reference_data.RuntimeOptions) { o.Limits.ReferencePacks.MaxVerificationSeconds = 0 }},
		{"extracted bytes", func(o *reference_data.RuntimeOptions) { o.Limits.ReferencePacks.MaxExtractedBytes = 0 }},
		{"compression ratio", func(o *reference_data.RuntimeOptions) { o.Limits.Archives.MaxCompressionRatio = 1001 }},
	} {
		t.Run("runtime "+test.name, func(t *testing.T) {
			options := validRuntime
			test.omit(&options)
			if runtime, err := reference_data.NewRuntime(options); err == nil || runtime != nil {
				t.Fatal("incomplete runtime admitted", runtime, err)
			}
		})
	}
	runtime, err := reference_data.NewRuntime(validRuntime)
	if err != nil || runtime == nil {
		t.Fatal("valid runtime rejected", err)
	}
	for _, test := range []struct {
		name string
		omit func(*reference_data.AdministrationJobs)
	}{
		{"admission", func(o *reference_data.AdministrationJobs) { o.Admission = nil }},
		{"operations", func(o *reference_data.AdministrationJobs) { o.Operations = nil }},
		{"guard", func(o *reference_data.AdministrationJobs) { o.ExecutionGuard = nil }},
		{"finalizer", func(o *reference_data.AdministrationJobs) { o.Finalizer = nil }},
		{"registry usage", func(o *reference_data.AdministrationJobs) { o.RegistryUsage = nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := validJobs
			test.omit(&options)
			runner := &constructionRunner{}
			if app, err := referenceassembly.NewAdministration(runtime, options, runner); err == nil || app != nil || runner.registered {
				t.Fatal("incomplete application registered", app, err)
			}
		})
	}
	if app, err := referenceassembly.NewAdministration(runtime, validJobs, nil); err == nil || app != nil {
		t.Fatal("missing runner admitted", err)
	}
	if app, err := referenceassembly.NewAdministration(nil, validJobs, &constructionRunner{}); err == nil || app != nil {
		t.Fatal("missing runtime admitted", err)
	}
	runner := &constructionRunner{}
	if app, err := referenceassembly.NewAdministration(runtime, validJobs, runner); err != nil || app == nil || !runner.registered {
		t.Fatal("route-free construction failed", err)
	}
	if app, err := referenceassembly.NewAdministration(runtime, validJobs, runner); err == nil || app != nil {
		t.Fatal("duplicate registration admitted", err)
	}
	admissionOptions := reference_data.ImportAdmissionOptions{Postgres: validRuntime.Postgres, Storage: validRuntime.Storage, Limits: validRuntime.Limits, JobAdmission: validJobs.Admission, Now: validRuntime.Now, Lifetime: validRuntime.Lifetime}
	if admission, err := reference_data.NewImportAdmission(admissionOptions); err != nil || admission == nil {
		t.Fatal("admission-only construction requires executor", err)
	}
	admissionOptions.Lifetime = nil
	if admission, err := reference_data.NewImportAdmission(admissionOptions); err == nil || admission != nil {
		t.Fatal("admission-only construction accepted missing verification lifetime", err)
	}
}
