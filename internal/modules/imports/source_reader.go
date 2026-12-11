package imports

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const sourceReadChunkBytes = 64 * 1024

// sourceReadQuery reads a slice of a unit's session source. The reader asks
// for at most one 64 KiB chunk from a chunk-aligned offset. A missing chunk
// reads as empty, so a short source fails the reader's size check, and an
// unknown stream has no row.
const sourceReadQuery = `SELECT COALESCE(substring(chunks.source_bytes FROM (($2::bigint-1)%65536+1)::integer FOR $3),'\x'::bytea)
  FROM import_source_streams streams
  LEFT JOIN import_session_source_chunks chunks
    ON chunks.import_session_id = streams.import_session_id
   AND chunks.chunk_ordinal = ($2::bigint-1)/65536
 WHERE streams.source_stream_ref=$1`

// sessionSourceChunkQuery reads a slice of a session source by session, with
// the alignment and empty-chunk rule of sourceReadQuery. It always yields one
// row.
const sessionSourceChunkQuery = `SELECT COALESCE((SELECT substring(source_bytes FROM (($2::bigint-1)%65536+1)::integer FOR $3)
FROM import_session_source_chunks WHERE import_session_id=$1::uuid AND chunk_ordinal=($2::bigint-1)/65536),'\x'::bytea)`

// newSessionSourceReader reads a session source by session through tx and
// checks its size and digest like a unit's stream.
func newSessionSourceReader(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, digest string, size int64) *sourceReader {
	reader := newSourceReader(ctx, nil, ImportSourceCapability{SourceStreamRef: sessionID.String(), SourceContentSHA256: digest, SourceByteSize: size}, false)
	reader.readChunk = func(offset, length int64) ([]byte, error) {
		var data []byte
		err := tx.QueryRow(ctx, sessionSourceChunkQuery, sessionID, offset, length).Scan(&data)
		return data, err
	}
	return reader
}

// sourceReader retains at most one database slice. Every query is completed
// before Read returns, so a borrowed connection can also insert accepted rows.
type sourceReader struct {
	mu         sync.Mutex
	ctx        context.Context
	tx         pgx.Tx
	capability ImportSourceCapability
	owned      bool
	stop       func() bool
	terminal   error
	buffer     []byte
	offset     int64
	digest     hash.Hash
	readChunk  func(int64, int64) ([]byte, error)
	unitRead   *unitSourceRead
}

// unitSourceRead is one analytical unit transaction's record that its
// protected source was read to the end with the declared size and digest.
// Publication retains a source's bytes only after such a read. The owner's
// single pass over the stream it borrows is one, so publication reads the
// source itself only when no complete read is recorded.
type unitSourceRead struct {
	mu       sync.Mutex
	source   ImportSourceCapability
	complete bool
}

func (u *unitSourceRead) record(source ImportSourceCapability) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.source, u.complete = source, true
}

// covers reports whether a complete read of exactly this source is recorded.
// A nil record covers nothing.
func (u *unitSourceRead) covers(source ImportSourceCapability) bool {
	if u == nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.complete && u.source == source
}

type unitSourceReadKey struct{}

// withUnitSourceRead binds the unit's read record to the context of its
// transaction. The owner opens the source through ExtensionSourcePort with
// that context, which is the only Imports-owned value that reaches the call.
func withUnitSourceRead(ctx context.Context, unitRead *unitSourceRead) context.Context {
	return context.WithValue(ctx, unitSourceReadKey{}, unitRead)
}

func unitSourceReadFrom(ctx context.Context) *unitSourceRead {
	unitRead, _ := ctx.Value(unitSourceReadKey{}).(*unitSourceRead)
	return unitRead
}

func newSourceReader(ctx context.Context, tx pgx.Tx, capability ImportSourceCapability, owned bool) *sourceReader {
	r := &sourceReader{ctx: ctx, tx: tx, capability: capability, owned: owned, digest: sha256.New()}
	r.mu.Lock()
	r.stop = context.AfterFunc(ctx, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.finish(ctx.Err())
	})
	r.mu.Unlock()
	return r
}

func (r *sourceReader) Read(dst []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.terminal != nil {
		return 0, r.terminal
	}
	if err := r.ctx.Err(); err != nil {
		return 0, r.finish(err)
	}
	if len(dst) == 0 {
		return 0, nil
	}
	if len(r.buffer) == 0 {
		remaining := r.capability.SourceByteSize - r.offset
		if remaining < 0 {
			return 0, r.finish(importApplyBlockedError("source_changed"))
		}
		length := int64(sourceReadChunkBytes)
		if remaining < length {
			length = remaining + 1
		}
		var data []byte
		var err error
		if r.readChunk != nil {
			data, err = r.readChunk(r.offset+1, length)
		} else {
			err = r.tx.QueryRow(r.ctx, sourceReadQuery, r.capability.SourceStreamRef, r.offset+1, length).Scan(&data)
		}
		if err != nil {
			return 0, r.finish(err)
		}
		want := min(remaining, int64(sourceReadChunkBytes))
		if int64(len(data)) != want {
			return 0, r.finish(importApplyBlockedError("source_changed"))
		}
		if remaining == 0 {
			if hex.EncodeToString(r.digest.Sum(nil)) != r.capability.SourceContentSHA256 {
				return 0, r.finish(importApplyBlockedError("source_changed"))
			}
			return 0, r.finish(io.EOF)
		}
		r.offset += int64(len(data))
		_, _ = r.digest.Write(data)
		r.buffer = data
	}
	n := copy(dst, r.buffer)
	r.buffer = r.buffer[n:]
	return n, nil
}

func (r *sourceReader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.terminal != nil {
		return nil
	}
	err := r.finish(io.ErrClosedPipe)
	if err == io.ErrClosedPipe {
		return nil
	}
	return err
}

// finish is called with the mutex held. EOF is only recorded after integrity
// checks; explicit close and cancellation cannot certify the source. A
// certified end is also recorded for the unit transaction that lent the source.
func (r *sourceReader) finish(err error) error {
	if r.terminal != nil {
		return r.terminal
	}
	if r.stop != nil {
		r.stop()
	}
	r.buffer = nil
	if r.owned {
		if closeErr := closeSourceSnapshot(r.tx); closeErr != nil {
			if err == io.EOF {
				err = closeErr
			} else {
				err = errors.Join(err, closeErr)
			}
		}
	}
	if err == io.EOF && r.unitRead != nil {
		r.unitRead.record(r.capability)
	}
	r.terminal = err
	return err
}

func closeSourceSnapshot(tx pgx.Tx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := tx.Rollback(ctx)
	if errors.Is(err, pgx.ErrTxClosed) {
		return nil
	}
	return err
}
