// Package chunkio streams a stored file as fixed-size database chunks. A file
// of n bytes is chunks 0 to ceil(n/ChunkBytes)-1; every chunk but the last holds
// exactly ChunkBytes bytes, and an empty file has no chunk. Owners keep their
// own tables and SQL: Rows feeds an owner's COPY, and Open reads an owner's
// chunks one at a time through its ChunkSource.
package chunkio

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"hash"
	"io"
)

// ChunkBytes is the size of every chunk but a file's last.
const ChunkBytes = 64 << 10

// ErrIntegrity reports stored chunks that do not reproduce the file's recorded
// size and SHA-256: a missing, short, long or extra chunk, or changed bytes.
var ErrIntegrity = errors.New("chunkio: stored chunks do not match the recorded file")

// Rows is a COPY source that splits one file into chunk rows. Each row is the
// owner's key values, then the chunk ordinal, then the chunk's bytes. Only one
// chunk is resident; its buffer is reused for the next row.
type Rows struct {
	source  io.Reader
	key     []any
	buffer  []byte
	length  int
	ordinal int64
	size    int64
	digest  hash.Hash
	err     error
	done    bool
}

// NewRows returns the COPY source for source's bytes under the owner's key.
func NewRows(source io.Reader, key ...any) *Rows {
	return &Rows{source: source, key: append([]any(nil), key...), buffer: make([]byte, ChunkBytes), digest: sha256.New()}
}

func (r *Rows) Next() bool {
	if r.done {
		return false
	}
	// Only an explicit EOF may end a partial chunk. ReadFull would turn
	// a clean short tail and a truncated upstream stream into the same
	// error, and discard errors returned with a full buffer.
	n := 0
	for n < len(r.buffer) {
		read, err := r.source.Read(r.buffer[n:])
		n += read
		if err != nil {
			r.done = true
			if err != io.EOF {
				r.err = err
				return false
			}
			break
		}
	}
	if n == 0 {
		return false
	}
	r.length = n
	r.ordinal++
	r.size += int64(n)
	_, _ = r.digest.Write(r.buffer[:n])
	return true
}

func (r *Rows) Values() ([]any, error) {
	values := make([]any, 0, len(r.key)+2)
	values = append(values, r.key...)
	return append(values, r.ordinal-1, r.buffer[:r.length]), nil
}

func (r *Rows) Err() error { return r.err }

// Chunks is the number of rows produced so far.
func (r *Rows) Chunks() int64 { return r.ordinal }

// Size is the number of bytes produced so far.
func (r *Rows) Size() int64 { return r.size }

// SHA256 is the lowercase hex digest of the bytes produced so far.
func (r *Rows) SHA256() string { return hex.EncodeToString(r.digest.Sum(nil)) }

// ChunkCount is the number of chunks that store size bytes.
func ChunkCount(size int64) int64 {
	if size <= 0 {
		return 0
	}
	return 1 + (size-1)/ChunkBytes
}

// ScanChunk checks the first row at or after ordinal. Each owner orders
// its seek by chunk_ordinal and limits it to one row. An exact lookup
// cannot distinguish EOF from an unexpected chunk beyond a gap.
func ScanChunk(row interface{ Scan(...any) error }, ordinal int64) ([]byte, bool, error) {
	var got int64
	var data []byte
	if err := row.Scan(&got, &data); errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	if got != ordinal {
		return nil, false, ErrIntegrity
	}
	return data, true, nil
}

// ChunkSource reads one stored chunk of one file. found is false only
// when the owner stores no chunk at or after the requested ordinal.
type ChunkSource interface {
	Chunk(ctx context.Context, ordinal int64) (content []byte, found bool, err error)
}

// Open reads the file of size bytes whose lowercase hex SHA-256 is digest. It
// asks source for one chunk at a time and checks each chunk's length. At the
// end it checks that no further chunk exists and that the digest matches; only
// then does Read return io.EOF. Every mismatch is ErrIntegrity.
func Open(ctx context.Context, source ChunkSource, size int64, digest string) io.ReadCloser {
	return &reader{ctx: ctx, source: source, size: size, want: digest, digest: sha256.New()}
}

type reader struct {
	ctx      context.Context
	source   ChunkSource
	size     int64
	want     string
	digest   hash.Hash
	ordinal  int64
	loaded   int64
	buffer   []byte
	terminal error
}

func (r *reader) Read(p []byte) (int, error) {
	if r.terminal != nil {
		return 0, r.terminal
	}
	if err := r.ctx.Err(); err != nil {
		r.terminal = err
		return 0, err
	}
	if len(p) == 0 {
		return 0, nil
	}
	if len(r.buffer) == 0 {
		if err := r.load(); err != nil {
			r.terminal, r.buffer = err, nil
			return 0, err
		}
	}
	n := copy(p, r.buffer)
	r.buffer = r.buffer[n:]
	return n, nil
}

// load fetches the next chunk, or proves the end of the file.
func (r *reader) load() error {
	if r.size < 0 {
		return ErrIntegrity
	}
	content, found, err := r.source.Chunk(r.ctx, r.ordinal)
	if err != nil {
		return err
	}
	if r.loaded == r.size {
		if found || hex.EncodeToString(r.digest.Sum(nil)) != r.want {
			return ErrIntegrity
		}
		return io.EOF
	}
	if !found || int64(len(content)) != min(int64(ChunkBytes), r.size-r.loaded) {
		return ErrIntegrity
	}
	_, _ = r.digest.Write(content)
	r.loaded += int64(len(content))
	r.ordinal++
	r.buffer = content
	return nil
}

func (r *reader) Close() error {
	if r.terminal == nil {
		r.terminal = io.ErrClosedPipe
	}
	r.buffer = nil
	return nil
}
