package recovery

import (
	"context"
	"errors"
	"io"
	"sync"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// The capture fence orders backup capture against the removal of store-held
// recovery members (Core 04 REQ-04-113). Capture holds it shared from before
// its repeatable-read snapshot until it has copied every store-held member
// that snapshot lists. An owner removes such a member only while it holds the
// fence exclusively, and only once no committed row lists the member. A
// capture that holds the fence therefore finds every member its snapshot
// lists, and a capture that waits for a removal takes a snapshot that no
// longer lists the removed member.
//
// The fence is one advisory lock, keyed by the hash of its namespace, held in
// a read-committed transaction. The statements take no parameters and go
// over the simple protocol, which leaves no portal and so no snapshot behind:
// a capture holds the fence for as long as it streams objects.
const (
	captureFenceShared       = `SELECT pg_advisory_xact_lock_shared(hashtextextended('cartulary/recovery/capture-fence/v1',0))`
	captureFenceTryExclusive = `SELECT pg_try_advisory_xact_lock(hashtextextended('cartulary/recovery/capture-fence/v1',0))`
)

// HoldCaptureFence takes the fence shared for one capture, waiting for a
// removal that holds it. Close releases it.
func HoldCaptureFence(ctx context.Context, db dbport.DB) (io.Closer, error) {
	lease, err := beginFenceLease(ctx, db)
	if err != nil {
		return nil, err
	}
	if _, err := lease.tx.Exec(ctx, captureFenceShared, pgx.QueryExecModeSimpleProtocol); err != nil {
		return nil, errors.Join(err, lease.Close())
	}
	return lease, nil
}

// TryRemovalFence takes the fence exclusively without waiting. While a
// capture holds it, it reports false and returns no closer: the caller leaves
// its members for a later attempt.
func TryRemovalFence(ctx context.Context, db dbport.DB) (io.Closer, bool, error) {
	lease, err := beginFenceLease(ctx, db)
	if err != nil {
		return nil, false, err
	}
	var acquired bool
	if err := lease.tx.QueryRow(ctx, captureFenceTryExclusive, pgx.QueryExecModeSimpleProtocol).Scan(&acquired); err != nil {
		return nil, false, errors.Join(err, lease.Close())
	}
	if !acquired {
		return nil, false, lease.Close()
	}
	return lease, true, nil
}

// fenceLease holds the fence in an open transaction until it is closed.
type fenceLease struct {
	// ctx carries the values of the caller that took the fence. Close does
	// not observe its cancellation.
	ctx  context.Context
	tx   pgx.Tx
	once sync.Once
	err  error
}

func beginFenceLease(ctx context.Context, db dbport.DB) (*fenceLease, error) {
	if db == nil {
		return nil, errors.New("recovery capture fence: database required")
	}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, err
	}
	return &fenceLease{ctx: ctx, tx: tx}, nil
}

// Close releases the fence. It is idempotent and returns the first result.
func (l *fenceLease) Close() error {
	l.once.Do(func() { l.err = l.tx.Rollback(context.WithoutCancel(l.ctx)) })
	return l.err
}
