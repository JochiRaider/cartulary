package reference_data

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// objectCollector reclaims abandoned scratch, removal tombstones, unreferenced
// objects and, on the serving cadence, index generations that nothing reads.
// Collection is maintenance, not part of an administrative mutation's outcome:
// failure retains bytes and rows and cannot reverse an acknowledged removal.
type objectCollector struct {
	db         dbport.DB
	storage    CollectionStorage
	workspaces WorkspaceReconciler
	observer   OperationObserver
}

func newObjectCollector(db dbport.DB, storage CollectionStorage, workspaces WorkspaceReconciler, observer OperationObserver) (*objectCollector, error) {
	if db == nil || storage == nil || workspaces == nil {
		return nil, errors.New("reference pack: incomplete collector dependencies")
	}
	return &objectCollector{db: db, storage: storage, workspaces: workspaces, observer: observer}, nil
}

// SweepObjects runs one collection sweep. A process that uses Reference Pack
// storage calls it once before it does: the serving runtime before readiness,
// and the operator command before it admits an import. A failure fails that
// start. The serving runtime then repeats the sweep on a cadence through
// Runtime.Maintenance, where it also collects index generations. The observer
// may be nil.
func SweepObjects(ctx context.Context, db dbport.DB, storage CollectionStorage, workspaces WorkspaceReconciler, observer OperationObserver) error {
	c, err := newObjectCollector(db, storage, workspaces, observer)
	if err != nil {
		return err
	}
	return c.sweep(ctx)
}

// sweep is the sweep a process runs before it uses storage: scratch and
// published objects. It deletes no derived rows, so a start never waits on
// them or fails for them (RP-REQ-285).
func (c *objectCollector) sweep(ctx context.Context) error { return c.run(ctx, false) }

// servingSweep is the cadence sweep of the serving runtime: the same stages
// and then index-generation collection.
func (c *objectCollector) servingSweep(ctx context.Context) error { return c.run(ctx, true) }

// run executes the stages in order within one collection budget and reports
// one collection operation. A failed stage does not skip a later one while
// budget remains (RP-REQ-239). Budget that runs out before published-object
// collection fails the sweep; index-generation collection only stops.
func (c *objectCollector) run(ctx context.Context, generations bool) (resultErr error) {
	ctx, cancel := context.WithTimeout(ctx, collectionTimeout)
	defer cancel()
	ctx, end := observeReferenceOperation(ctx, c.observer, operationCollection)
	defer func() { end(referenceOutcome(resultErr)) }()
	result := c.workspaces.ReconcileWorkspaces(ctx)
	if err := ctx.Err(); err != nil {
		return errors.Join(result, err)
	}
	result = errors.Join(result, collectUnreferencedObjects(ctx, c.db, c.storage))
	if !generations {
		return result
	}
	return errors.Join(result, collectIndexGenerations(ctx, c.db))
}
