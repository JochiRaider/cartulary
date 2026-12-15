package incidentbundles

import (
	"context"
	"errors"
	"slices"
)

// heldResources are the resources one job attempt holds, in the order it
// acquired them. Each has one release site: the attempt releases what it
// still holds, most recent first, when it ends.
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
// named one, through complete, and joins their errors. The named resource and
// those before it stay held; when none has that name, all are released.
func (r *heldResources) releaseAfter(name string, complete func(func(context.Context) error) error) error {
	floor := slices.IndexFunc(r.held, func(resource heldResource) bool { return resource.name == name }) + 1
	return r.releaseFrom(floor, complete)
}

// release releases every resource still held, most recent first, outside the
// attempt's cancellation, and joins their errors.
func (r *heldResources) release(ctx context.Context) error {
	detached := context.WithoutCancel(ctx)
	return r.releaseFrom(0, func(release func(context.Context) error) error { return release(detached) })
}

func (r *heldResources) releaseFrom(floor int, complete func(func(context.Context) error) error) error {
	var joined error
	for index := len(r.held) - 1; index >= floor; index-- {
		if resource := r.held[index]; !resource.forOutcome || !r.unknown {
			joined = errors.Join(joined, complete(resource.release))
		}
	}
	r.held = r.held[:floor]
	return joined
}
