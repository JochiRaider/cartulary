package jobassembly

import (
	"fmt"

	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/modules/extensions"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// Deployment is what a deployment's requested claims select: the resolved
// claims, the publication plan and its catalog, and the Jobs definitions the
// process recognizes. Resolving it reads contracts and the claims and opens
// nothing. The server and the operator command both resolve it here, so the
// two processes that admit Jobs cannot disagree about the catalog.
type Deployment struct {
	Claims      extensions.ClaimResolution
	Plan        extensions.PublicationPlan
	Publication extensionassembly.PublicationCatalog
	// Recognized holds every Job definition that the coordinator's contracts
	// declare, then the retained definitions whose finished Jobs owners keep
	// as history, then the harness contributions. Retained definitions are
	// never selected for execution.
	Recognized []jobs.Definition

	harness []jobs.Contribution
}

// ResolveDeployment resolves the requested profile claims against the
// coordinator. Only the server-harness profile passes harness contributions
// (TH-HARNESS-REQ-450).
func ResolveDeployment(coordinator *extensions.Coordinator, requestedProfileIDs []string, harness []jobs.Contribution) (Deployment, error) {
	claims, err := coordinator.ResolveClaims(requestedProfileIDs)
	if err != nil {
		return Deployment{}, fmt.Errorf("resolve extension claims: %w", err)
	}
	plan, err := coordinator.BuildPublicationPlan(claims)
	if err != nil {
		return Deployment{}, fmt.Errorf("prepare extension publication: %w", err)
	}
	publication, err := extensionassembly.NewPublicationCatalog(plan, coordinator.ParticipantContracts())
	if err != nil {
		return Deployment{}, fmt.Errorf("prepare extension publication catalog: %w", err)
	}
	recognized, err := RecognizedDefinitions(coordinator.JobKindContracts(), coordinator.WorkerRuntimeContracts())
	if err != nil {
		return Deployment{}, fmt.Errorf("compose recognized extension job definitions: %w", err)
	}
	recognized = append(recognized, retainedDefinitions()...)
	for _, contribution := range harness {
		recognized = append(recognized, contribution.Definition)
	}
	return Deployment{Claims: claims, Plan: plan, Publication: publication, Recognized: recognized, harness: harness}, nil
}

// ResolveGeneratedDeployment resolves the requested profile claims against the
// generated coordinator, without harness contributions. Every operator-side
// composition (Reference Pack import admission, Recovery telemetry) resolves
// the deployment the server would build from the same claims here; only the
// server, which holds its coordinator and passes harness contributions, calls
// ResolveDeployment directly. The extensions import boundary keeps operator
// assemblies from building a coordinator of their own.
func ResolveGeneratedDeployment(requestedProfileIDs []string) (Deployment, error) {
	coordinator, err := extensions.NewGeneratedCoordinator()
	if err != nil {
		return Deployment{}, fmt.Errorf("load extension coordinator: %w", err)
	}
	return ResolveDeployment(coordinator, requestedProfileIDs, nil)
}

// Runtime is the durable Jobs catalog, its runtime selection and the
// transaction service bound to them.
type Runtime struct {
	Catalog      *jobs.Catalog
	Selection    *jobs.RuntimeSelection
	Transactions *jobs.TransactionService
}

// Runtime builds the deployment's Jobs runtime: the catalog of the recognized
// definitions, the selection that the publication admits and the transaction
// service bound to both.
func (d Deployment) Runtime(progress jobs.ProgressIntentAppender, effects jobs.TerminalEffects) (Runtime, error) {
	selected, err := SelectedDefinitions(d.Publication)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose extension job definitions: %w", err)
	}
	catalog, err := jobs.NewCatalog(d.Recognized)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs catalog: %w", err)
	}
	workers, err := WorkerContracts(d.Publication)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs worker runtime contracts: %w", err)
	}
	kinds := extensionassembly.JobKinds(selected)
	for _, contribution := range d.harness {
		kinds = append(kinds, contribution.Definition.JobKind)
		workers = append(workers, contribution.Worker)
	}
	selection, err := jobs.NewRuntimeSelection(catalog, kinds, workers)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs runtime selection: %w", err)
	}
	ports := extensionassembly.JobOwnerTransactionAdapters{}
	transactions, err := jobs.NewTransactionService(progress, jobs.OwnerTransactionPorts{
		RouteIdempotency:      ports,
		ExtensionCancellation: ports,
		TerminalEffects:       effects,
	}, catalog, selection)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs transaction service: %w", err)
	}
	return Runtime{Catalog: catalog, Selection: selection, Transactions: transactions}, nil
}

// retainedDefinitions lists, for every owner, the Job definitions it no longer
// admits but whose finished Jobs it retains (Core 01: every retained Job row
// carries a catalog-backed job kind).
func retainedDefinitions() []jobs.Definition {
	return reporting.RetainedJobDefinitions()
}
