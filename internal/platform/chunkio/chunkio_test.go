package chunkio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

// memoryChunks is an owner's chunk table in memory.
type memoryChunks struct {
	chunks map[int64][]byte
	reads  int
}

func (m *memoryChunks) Chunk(_ context.Context, ordinal int64) ([]byte, bool, error) {
	m.reads++
	content, found := m.chunks[ordinal]
	return content, found, nil
}

func store(t *testing.T, data []byte) (*memoryChunks, *Rows) {
	t.Helper()
	rows := NewRows(bytes.NewReader(data), "owner-key")
	stored := &memoryChunks{chunks: map[int64][]byte{}}
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		if len(values) != 3 || values[0] != "owner-key" {
			t.Fatalf("row values = %v", values)
		}
		ordinal := values[1].(int64)
		stored.chunks[ordinal] = append([]byte(nil), values[2].([]byte)...)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return stored, rows
}

func digestOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestRowsAndOpenRoundTrip(t *testing.T) {
	// io.ReadFull masks a source error delivered with a full final buffer.
	for _, size := range []int{1, ChunkBytes} {
		source := iotest.DataErrReader(io.MultiReader(bytes.NewReader(make([]byte, size)), iotest.ErrReader(io.ErrUnexpectedEOF)))
		rows := NewRows(source)
		for rows.Next() {
		}
		if !errors.Is(rows.Err(), io.ErrUnexpectedEOF) {
			t.Fatalf("lost source failure after %d bytes: %v", size, rows.Err())
		}
	}
	for _, size := range []int{0, 1, ChunkBytes - 1, ChunkBytes, ChunkBytes + 1, 3*ChunkBytes + 17} {
		data := bytes.Repeat([]byte{0xa5, 0x01, 0x7f}, size/3+1)[:size]
		stored, rows := store(t, data)
		if rows.Chunks() != ChunkCount(int64(size)) || int64(len(stored.chunks)) != ChunkCount(int64(size)) {
			t.Fatalf("size %d: chunks = %d, stored %d, want %d", size, rows.Chunks(), len(stored.chunks), ChunkCount(int64(size)))
		}
		if rows.Size() != int64(size) || rows.SHA256() != digestOf(data) {
			t.Fatalf("size %d: rows report size %d digest %s", size, rows.Size(), rows.SHA256())
		}
		got, err := io.ReadAll(Open(context.Background(), stored, int64(size), digestOf(data)))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("size %d: read %d bytes, err %v", size, len(got), err)
		}
	}
}

func TestOpenReadsOneChunkAtATime(t *testing.T) {
	data := bytes.Repeat([]byte{1}, 4*ChunkBytes)
	stored, _ := store(t, data)
	file := Open(context.Background(), stored, int64(len(data)), digestOf(data))
	if _, err := io.ReadFull(file, make([]byte, ChunkBytes+1)); err != nil {
		t.Fatal(err)
	}
	if stored.reads != 2 {
		t.Fatalf("reading one chunk and a byte asked for %d chunks, want 2", stored.reads)
	}
}

func TestOpenRefusesEveryMismatch(t *testing.T) {
	data := bytes.Repeat([]byte{7, 8, 9}, ChunkBytes)
	digest := digestOf(data)
	cases := map[string]func(*memoryChunks) (int64, string){
		"changed byte": func(m *memoryChunks) (int64, string) {
			m.chunks[1][5] ^= 0xff
			return int64(len(data)), digest
		},
		"missing chunk": func(m *memoryChunks) (int64, string) {
			delete(m.chunks, 1)
			return int64(len(data)), digest
		},
		"short chunk": func(m *memoryChunks) (int64, string) {
			m.chunks[0] = m.chunks[0][:ChunkBytes-1]
			return int64(len(data)), digest
		},
		"extra chunk": func(m *memoryChunks) (int64, string) {
			m.chunks[int64(len(m.chunks))] = []byte{1}
			return int64(len(data)), digest
		},
		"smaller recorded size": func(*memoryChunks) (int64, string) { return int64(len(data)) - 1, digest },
		"larger recorded size":  func(*memoryChunks) (int64, string) { return int64(len(data)) + 1, digest },
		"other digest":          func(*memoryChunks) (int64, string) { return int64(len(data)), digestOf(nil) },
		"negative size":         func(*memoryChunks) (int64, string) { return -1, digest },
	}
	for name, tamper := range cases {
		t.Run(name, func(t *testing.T) {
			stored, _ := store(t, data)
			size, want := tamper(stored)
			_, err := io.ReadAll(Open(context.Background(), stored, size, want))
			if !errors.Is(err, ErrIntegrity) {
				t.Fatalf("err = %v, want ErrIntegrity", err)
			}
		})
	}
}

func TestOpenStopsWhenTheContextEnds(t *testing.T) {
	data := bytes.Repeat([]byte{3}, 2*ChunkBytes)
	stored, _ := store(t, data)
	ctx, cancel := context.WithCancel(context.Background())
	file := Open(ctx, stored, int64(len(data)), digestOf(data))
	if _, err := file.Read(make([]byte, 10)); err != nil {
		t.Fatal(err)
	}
	cancel()
	if _, err := io.ReadAll(file); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestClosedReaderReadsNothing(t *testing.T) {
	data := []byte("closed")
	stored, _ := store(t, data)
	file := Open(context.Background(), stored, int64(len(data)), digestOf(data))
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if n, err := file.Read(make([]byte, 4)); n != 0 || !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("read after close = %d, %v", n, err)
	}
}
