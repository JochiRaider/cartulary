package referenceassembly

import (
	"context"
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/app/jobassembly"
	"github.com/JochiRaider/cartulary/internal/modules/extensions"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewOperatorAdmission composes only import admission and observation. Durable
// Jobs execution remains with the deployment's admitted lifecycle worker; this
// command creates neither a listener nor a second verification executor.
func NewOperatorAdmission(ctx context.Context, pool *pgxpool.Pool, storage reference_data.ArtifactStorage, configuration reference_data.Configuration, limits reference_data.Limits, requestedClaims []string, now func() time.Time, lifetime *reference_data.VerificationLifetime) (reference_data.ImportAdmission, *jobs.Manager, error) {
	coordinator, err := extensions.NewGeneratedCoordinator()
	if err != nil {
		return nil, nil, err
	}
	resolved, err := coordinator.ResolveClaims(requestedClaims)
	if err != nil {
		return nil, nil, err
	}
	plan, err := coordinator.BuildPublicationPlan(resolved)
	if err != nil {
		return nil, nil, err
	}
	publication, err := extensionassembly.NewPublicationCatalog(plan, coordinator.ParticipantContracts())
	if err != nil {
		return nil, nil, err
	}
	if _, admitted := publication.Job(reference_data.ImportJobKind); !admitted {
		return nil, nil, errors.New("reference pack: operator import profile is not admitted")
	}
	recognized, err := jobassembly.RecognizedDefinitions(coordinator.JobKindContracts(), coordinator.WorkerRuntimeContracts())
	if err != nil {
		return nil, nil, err
	}
	jobRuntime, err := jobassembly.NewRuntime(jobassembly.RuntimeOptions{Recognized: recognized, Publication: publication, Progress: deploymentAdmissionProgress{}, TerminalEffects: reference_data.JobTerminalEffects{}})
	if err != nil {
		return nil, nil, err
	}
	catalog, transactions := jobRuntime.Catalog, jobRuntime.Transactions
	manager, err := jobs.NewManager(jobs.ManagerOptions{Postgres: pool, Transactions: transactions, Catalog: catalog, Policy: jobs.ProductionRuntimePolicy(), Now: now})
	if err != nil {
		return nil, nil, err
	}
	if err := manager.ValidateStorageCatalog(ctx); err != nil {
		return nil, nil, err
	}
	admission, err := reference_data.NewImportAdmission(reference_data.ImportAdmissionOptions{Lifetime: lifetime, Postgres: pool, Storage: storage, Configuration: configuration, Limits: limits, JobAdmission: transactions, Now: now})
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
