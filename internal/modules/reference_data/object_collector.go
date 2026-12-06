package reference_data

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// ObjectCollector reclaims abandoned scratch, removal tombstones and
// unreferenced objects. Collection is maintenance, not part of an
// administrative mutation's outcome: failure retains bytes and cannot reverse
// an acknowledged removal. The serving runtime sweeps on a cadence through
// Runtime.Maintenance; the operator command sweeps once.
type ObjectCollector struct {
	db         dbport.DB
	storage    CollectionStorage
	workspaces WorkspaceReconciler
	observer   OperationObserver
}

func NewObjectCollector(db dbport.DB, storage CollectionStorage, workspaces WorkspaceReconciler, observer OperationObserver) (*ObjectCollector, error) {
	if db == nil || storage == nil || workspaces == nil {
		return nil, errors.New("reference pack: incomplete collector dependencies")
	}
	return &ObjectCollector{db: db, storage: storage, workspaces: workspaces, observer: observer}, nil
}

// Sweep reconciles scratch and then collects unreferenced objects, both within
// the caller's budget. It reports one collection operation.
func (c *ObjectCollector) Sweep(ctx context.Context) (resultErr error) {
	ctx, end := observeReferenceOperation(ctx, c.observer, "reference_pack.collection")
	defer func() { end(referenceOutcome(resultErr)) }()
	scratchErr := c.workspaces.ReconcileWorkspaces(ctx)
	if err := ctx.Err(); err != nil {
		return errors.Join(scratchErr, err)
	}
	return errors.Join(scratchErr, collectUnreferencedObjects(ctx, c.db, c.storage))
}
