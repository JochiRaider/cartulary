package incidentbundles

import (
	"context"
	"errors"
	"slices"
	"time"
)

// heldResources are the resources one job attempt holds, in the order it
// acquired them. Each has one release site: the attempt releases what it
// still holds, most recent first, when it ends. A release's error changes no
// attempt result: storage reconciliation and the staged-object janitor remove
// what a release leaves (Core 01 REQ-01-486), and the reconciliation signal
// reports a pass that cannot.
type heldResources struct {
	held []heldResource
	// unknown records that the job's outcome may have committed or may still
	// commit. Recovery, not this attempt, then settles the resources that
	// outcome may need.
	unknown bool
}

type heldResource struct {
	name    string
	release func(context.Context) error
	// forOutcome marks a resource that whichever attempt settles the job's
	// outcome may still need: the attempt keeps it while that outcome is
	// unknown. Other resources belong to this attempt alone.
	forOutcome bool
}

// hold records a resource that belongs to this attempt alone.
func (r *heldResources) hold(name string, release func(context.Context) error) {
	r.held = append(r.held, heldResource{name: name, release: release})
}

// holdForOutcome records a resource that the job's outcome may still need.
func (r *heldResources) holdForOutcome(name string, release func(context.Context) error) {
	r.held = append(r.held, heldResource{name: name, release: release, forOutcome: true})
}

// keep gives up the named resources without releasing them: the committed
// outcome now references them.
func (r *heldResources) keep(names ...string) {
	r.held = slices.DeleteFunc(r.held, func(resource heldResource) bool {
		return slices.Contains(names, resource.name)
	})
}

// outcomeUnknown keeps every resource the job's outcome may still need.
func (r *heldResources) outcomeUnknown() { r.unknown = true }

// releaseAfter releases, most recent first, each resource acquired after the
// named one, through complete, and returns complete's own errors joined. The
// named resource and those before it stay held; when none has that name, all
// are released.
func (r *heldResources) releaseAfter(name string, complete func(func(context.Context)) error) error {
	floor := slices.IndexFunc(r.held, func(resource heldResource) bool { return resource.name == name }) + 1
	return r.releaseFrom(floor, complete)
}

// release releases every resource still held, most recent first. It is the
// one place cleanup leaves the attempt's cancellation: the releases run on a
// context detached from it and bounded by timeout, the Jobs attempt-operation
// timeout, so a storage call that hangs ends at the timeout instead of holding
// the worker slot.
func (r *heldResources) release(ctx context.Context, timeout time.Duration) {
	bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	_ = r.releaseFrom(0, func(release func(context.Context)) error {
		release(bounded)
		return nil
	})
}

// releaseFrom releases, most recent first, each resource from floor on that
// the attempt may release, through complete, and returns complete's own errors
// joined. A release reports nothing to complete, so an owner that runs it
// cannot take a release's failure for a fault of its own; reconciliation
// removes what a failed release leaves (Core 01 REQ-01-486).
func (r *heldResources) releaseFrom(floor int, complete func(func(context.Context)) error) error {
	var joined error
	for index := len(r.held) - 1; index >= floor; index-- {
		if resource := r.held[index]; !resource.forOutcome || !r.unknown {
			joined = errors.Join(joined, complete(func(ctx context.Context) {
				_ = resource.release(ctx)
			}))
		}
	}
	r.held = r.held[:floor]
	return joined
}
