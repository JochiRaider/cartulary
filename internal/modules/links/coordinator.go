package links

// Coordinator is the Links capability of entity merge repointing (Core 02
// REQ-02-170) and of projection-dependency reads. Neither adds a link, so the
// coordinator holds no merged-entity facts and offers no method that could
// make a fresh addition.
type Coordinator struct{}

// NewCoordinator returns the coordinator capability.
func NewCoordinator() Coordinator { return Coordinator{} }
