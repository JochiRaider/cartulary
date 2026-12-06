package jobassembly

import (
	"fmt"

	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// RuntimeOptions selects the Jobs runtime for one admitted publication plan.
// The server and the operator command build it the same way; only the server
// adds harness kinds and workers.
type RuntimeOptions struct {
	Recognized      []jobs.Definition
	Publication     extensionassembly.PublicationCatalog
	Progress        jobs.ProgressIntentAppender
	TerminalEffects jobs.TerminalEffects
	ExtraKinds      []string
	ExtraWorkers    []jobs.WorkerRuntimeContract
}

// Runtime is the durable Jobs catalog, its runtime selection and the
// transaction service bound to them.
type Runtime struct {
	Catalog      *jobs.Catalog
	Selection    *jobs.RuntimeSelection
	Transactions *jobs.TransactionService
}

func NewRuntime(options RuntimeOptions) (Runtime, error) {
	selected, err := SelectedDefinitions(options.Publication)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose extension job definitions: %w", err)
	}
	catalog, err := jobs.NewCatalog(options.Recognized)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs catalog: %w", err)
	}
	workers, err := WorkerContracts(options.Publication)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs worker runtime contracts: %w", err)
	}
	kinds := append(extensionassembly.JobKinds(selected), options.ExtraKinds...)
	workers = append(workers, options.ExtraWorkers...)
	selection, err := jobs.NewRuntimeSelection(catalog, kinds, workers)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs runtime selection: %w", err)
	}
	ports := extensionassembly.JobOwnerTransactionAdapters{}
	transactions, err := jobs.NewTransactionService(options.Progress, jobs.OwnerTransactionPorts{
		RouteIdempotency:      ports,
		ExtensionCancellation: ports,
		TerminalEffects:       options.TerminalEffects,
	}, catalog, selection)
	if err != nil {
		return Runtime{}, fmt.Errorf("compose Jobs transaction service: %w", err)
	}
	return Runtime{Catalog: catalog, Selection: selection, Transactions: transactions}, nil
}
