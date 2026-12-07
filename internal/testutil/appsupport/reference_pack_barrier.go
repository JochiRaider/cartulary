package appsupport

import (
	"context"
	"sync"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
)

// ReferencePackVerificationBarrier holds the next verification attempt of one
// server at one of the hook points that Reference Data names. It belongs to
// one server's dependency graph: its hooks are that server's options, so it
// never holds another runtime, a portable verification or an admission
// transaction.
type ReferencePackVerificationBarrier struct {
	mu   sync.Mutex
	next *referencePackHold
}

type referencePackHold struct {
	index   bool
	failure error
	entered chan<- struct{}
	release <-chan struct{}
}

// Hooks returns the hooks for server.Options.ReferencePackVerificationHooks.
func (b *ReferencePackVerificationBarrier) Hooks() reference_data.VerificationHooks {
	return reference_data.VerificationHooks{
		BeforePreparation: func(ctx context.Context) error { return b.hold(ctx, false) },
		BeforeIndex:       func(ctx context.Context) error { return b.hold(ctx, true) },
	}
}

// BlockNext holds the next attempt after its durable admission, before
// preparation reads the configuration.
func (b *ReferencePackVerificationBarrier) BlockNext(entered chan<- struct{}, release <-chan struct{}) {
	b.arm(&referencePackHold{entered: entered, release: release})
}

// BlockNextIndex holds the next attempt before private indexing, after
// extraction has allocated real scratch. A failure, if given, fails the
// attempt there once it is released.
func (b *ReferencePackVerificationBarrier) BlockNextIndex(entered chan<- struct{}, release <-chan struct{}, failure error) {
	b.arm(&referencePackHold{index: true, entered: entered, release: release, failure: failure})
}

func (b *ReferencePackVerificationBarrier) arm(next *referencePackHold) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.next != nil {
		panic("reference pack barrier already armed")
	}
	b.next = next
}

// hold waits at one hook point when the barrier is armed for it. A context
// that ends first fails the attempt with the context's error.
func (b *ReferencePackVerificationBarrier) hold(ctx context.Context, index bool) error {
	b.mu.Lock()
	next := b.next
	if next != nil && next.index == index {
		b.next = nil
	} else {
		next = nil
	}
	b.mu.Unlock()
	if next == nil {
		return nil
	}
	close(next.entered)
	select {
	case <-next.release:
	case <-ctx.Done():
		return ctx.Err()
	}
	return next.failure
}
