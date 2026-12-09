package imports

import (
	"errors"
	"io"
)

// sourceChunkRows feeds one source to COPY as consecutive 64 KiB chunks keyed
// by key, the layout of both the session and the committed chunk tables. It
// holds one chunk at a time; bytes counts what it has emitted.
type sourceChunkRows struct {
	reader  io.Reader
	key     any
	buffer  []byte
	chunk   []byte
	ordinal int64
	bytes   int64
	done    bool
	err     error
}

func newSourceChunkRows(reader io.Reader, key any) *sourceChunkRows {
	return &sourceChunkRows{reader: reader, key: key, buffer: make([]byte, sourceReadChunkBytes)}
}

func (c *sourceChunkRows) Next() bool {
	if c.done || c.err != nil {
		return false
	}
	n, err := io.ReadFull(c.reader, c.buffer)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		c.done = true
	} else if err != nil {
		c.err = err
		return false
	}
	if n == 0 {
		return false
	}
	c.chunk = c.buffer[:n]
	c.bytes += int64(n)
	return true
}

func (c *sourceChunkRows) Values() ([]any, error) {
	ordinal := c.ordinal
	c.ordinal++
	return []any{c.key, ordinal, c.chunk}, nil
}

func (c *sourceChunkRows) Err() error { return c.err }
