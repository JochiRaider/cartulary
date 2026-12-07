package referenceassembly

import (
	"context"
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/jobassembly"
	"github.com/JochiRaider/cartulary/internal/modules/extensions"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrImportNotAdmitted reports a deployment whose claims do not admit the
// Reference Pack import Job.
var ErrImportNotAdmitted = errors.New("reference pack: operator import profile is not admitted")

// OperatorImport is the Jobs composition of a deployment that admits the local
// import command. It is the composition the server builds from the same
// claims.
type OperatorImport struct{ jobs jobassembly.Runtime }

// ResolveOperatorImport resolves the deployment's claims. It reads contracts
// and the claims and opens nothing, so the command calls it before it reaches
// the database, takes a lease or touches storage. A deployment that does not
// claim the profile returns ErrImportNotAdmitted.
func ResolveOperatorImport(requestedClaims []string) (*OperatorImport, error) {
	coordinator, err := extensions.NewGeneratedCoordinator()
	if err != nil {
		return nil, err
	}
	deployment, err := jobassembly.ResolveDeployment(coordinator, requestedClaims, nil)
	if err != nil {
		return nil, err
	}
	if _, admitted := deployment.Publication.Job(reference_data.ImportJobKind); !admitted {
		return nil, ErrImportNotAdmitted
	}
	runtime, err := deployment.Runtime(deploymentAdmissionProgress{}, reference_data.JobTerminalEffects{})
	if err != nil {
		return nil, err
	}
	return &OperatorImport{jobs: runtime}, nil
}

// JobReader reads one Job. The command observes the Job it admitted through
// it and holds no other Jobs capability.
type JobReader interface {
	Get(context.Context, uuid.UUID) (jobs.Resource, error)
}

// OperatorImportOptions names what import admission needs from the
// deployment the command runs in.
type OperatorImportOptions struct {
	Postgres     *pgxpool.Pool
	Storage      reference_data.ArtifactStorage
	ClockTrusted bool
	Limits       reference_data.Limits
	Now          func() time.Time
	Lifetime     *reference_data.VerificationLifetime
}

// Open composes only import admission and observation. Durable Jobs execution
// remains with the deployment's admitted lifecycle worker; this command
// creates neither a listener nor a second verification executor.
func (o *OperatorImport) Open(ctx context.Context, options OperatorImportOptions) (reference_data.ImportAdmission, JobReader, error) {
	// The platform's Manager is its only Job reader. The command receives it
	// as a reader and nothing else.
	manager, err := jobs.NewManager(jobs.ManagerOptions{Postgres: options.Postgres, Transactions: o.jobs.Transactions, Catalog: o.jobs.Catalog, Policy: jobs.ProductionRuntimePolicy(), Now: options.Now})
	if err != nil {
		return nil, nil, err
	}
	if err := manager.ValidateStorageCatalog(ctx); err != nil {
		return nil, nil, err
	}
	admission, err := reference_data.NewImportAdmission(reference_data.ImportAdmissionOptions{Lifetime: options.Lifetime, Postgres: options.Postgres, Storage: options.Storage, ClockTrusted: options.ClockTrusted, Limits: options.Limits, JobAdmission: o.jobs.Transactions, Now: options.Now})
	if err != nil {
		return nil, nil, err
	}
	return admission, manager, nil
}

// Deployment-scoped Job admissions never emit incident collaboration intents.
// Reject a composition error rather than silently dropping an incident event.
type deploymentAdmissionProgress struct{}

func (deploymentAdmissionProgress) AppendProgressIntentTx(context.Context, pgx.Tx, jobs.ProgressIntent) error {
	return errors.New("reference pack: incident progress is outside local import admission")
}
