package recoveryassembly

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
)

// lockSessionEndTimeout bounds the goodbye a session sends as it closes.
const lockSessionEndTimeout = 5 * time.Second

// lockSession is one PostgreSQL connection taken out of the pool for good. The
// pool configured it, so it has the pool's role and settings, and it is closed
// rather than returned: whatever the session held ends with it. The
// connection's own statement methods are the session's.
type lockSession struct {
	*pgx.Conn
}

// OpenLockSession takes one session of its own from an admitted pool, for the
// recovery-operation lock.
func OpenLockSession(ctx context.Context, pool application.PostgresPool) (application.LockSession, error) {
	admitted, ok := pool.(postgres.AdmittedPool)
	if !ok || admitted == nil || admitted.Pool() == nil {
		return nil, errors.New("recovery operation lock requires an admitted PostgreSQL pool")
	}
	acquired, err := admitted.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	return &lockSession{Conn: acquired.Hijack()}, nil
}

func (session *lockSession) Ended() bool {
	return session.IsClosed()
}

// HoldIdentity takes the journal's per-ID lock for the session. A journal
// transaction on the same session takes it again without waiting; one on any
// other session waits until ReleaseIdentity or the session's end.
func (session *lockSession) HoldIdentity(ctx context.Context, operationID uuid.UUID) error {
	_, err := session.Conn.Exec(ctx, `SELECT pg_advisory_lock($1, $2)`, recoveryIdentityLockClass, recoveryIdentityLockKey(operationID))
	return err
}

func (session *lockSession) ReleaseIdentity(ctx context.Context, operationID uuid.UUID) error {
	_, err := session.Conn.Exec(ctx, `SELECT pg_advisory_unlock($1, $2)`, recoveryIdentityLockClass, recoveryIdentityLockKey(operationID))
	return err
}

func (session *lockSession) End() {
	ctx, cancel := context.WithTimeout(context.Background(), lockSessionEndTimeout)
	defer cancel()
	_ = session.Close(ctx)
}

// recoveryIdentityLockKey is the second key of the per-ID journal lock: a
// digest of the operation ID. Two IDs that share it only wait for each other.
func recoveryIdentityLockKey(operationID uuid.UUID) int32 {
	digest := sha256.Sum256(operationID[:])
	return int32(binary.BigEndian.Uint32(digest[:4]) & 0x7fffffff)
}
