package httpapi

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// verifyingBody yields data in pieces of at most piece bytes, then reports
// end, which fails when the verdict says so, as a digest check at the end
// would.
type verifyingBody struct {
	data    []byte
	piece   int
	verdict error
	reads   int
	closed  int
}

func (b *verifyingBody) Close() error {
	b.closed++
	return nil
}

func (b *verifyingBody) Read(p []byte) (int, error) {
	b.reads++
	if len(b.data) == 0 {
		if b.verdict != nil {
			return 0, b.verdict
		}
		return 0, io.EOF
	}
	n := copy(p, b.data[:min(len(b.data), b.piece)])
	b.data = b.data[n:]
	return n, nil
}

func TestWriteAttachmentHeadersAndBody(t *testing.T) {
	data := bytes.Repeat([]byte("%PDF-"), 30000)
	recorder := httptest.NewRecorder()
	body := &verifyingBody{data: append([]byte(nil), data...), piece: 7000}
	WriteAttachment(recorder, Attachment{MediaType: "application/pdf", Filename: "release-1.pdf", Size: int64(len(data)), Body: body})
	if recorder.Code != http.StatusOK || !bytes.Equal(recorder.Body.Bytes(), data) {
		t.Fatalf("status %d, %d bytes", recorder.Code, recorder.Body.Len())
	}
	if body.closed != 1 {
		t.Fatalf("the body was closed %d times, want once", body.closed)
	}
	want := map[string]string{
		"Content-Type":            "application/pdf",
		"Content-Disposition":     `attachment; filename=release-1.pdf`,
		"Content-Length":          "150000",
		"Cache-Control":           "", // the platform's, for every answer under /api
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": "sandbox; default-src 'none'",
	}
	for name, value := range want {
		if got := recorder.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
}

func TestWriteAttachmentWithholdsTheLastPieceUntilTheBodyEnds(t *testing.T) {
	cases := map[string]struct {
		data    []byte
		size    int64
		verdict error
	}{
		"digest mismatch at the end": {data: bytes.Repeat([]byte{1}, 100000), size: 100000, verdict: errors.New("digest mismatch")},
		"short body":                 {data: bytes.Repeat([]byte{1}, 99999), size: 100000},
		"long body":                  {data: bytes.Repeat([]byte{1}, 100001), size: 100000},
		"one piece mismatch":         {data: []byte("tiny"), size: 4, verdict: errors.New("digest mismatch")},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			body := &verifyingBody{data: tc.data, piece: 4096, verdict: tc.verdict}
			aborted := func() (aborted bool) {
				defer func() {
					aborted = recover() == http.ErrAbortHandler
				}()
				WriteAttachment(recorder, Attachment{MediaType: "application/pdf", Filename: "f.pdf", Size: tc.size, Body: body})
				return false
			}()
			if !aborted {
				t.Fatal("the response was not aborted")
			}
			if body.closed != 1 {
				t.Fatalf("the body was closed %d times, want once", body.closed)
			}
			if int64(recorder.Body.Len()) >= tc.size {
				t.Fatalf("the client received %d of %d bytes", recorder.Body.Len(), tc.size)
			}
		})
	}
}

func TestWriteAttachmentEmptyFile(t *testing.T) {
	recorder := httptest.NewRecorder()
	WriteAttachment(recorder, Attachment{MediaType: "image/svg+xml", Filename: "e.svg", Size: 0, Body: io.NopCloser(&verifyingBody{})})
	if recorder.Code != http.StatusOK || recorder.Body.Len() != 0 || recorder.Header().Get("Content-Length") != "0" {
		t.Fatalf("status %d, %d bytes", recorder.Code, recorder.Body.Len())
	}
}

// endless yields zero bytes for as long as it is read, and reports its close.
type endless struct{ closed chan struct{} }

func (endless) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func (b endless) Close() error {
	close(b.closed)
	return nil
}

// shortenPieceDeadline makes a piece that does not reach the client within
// a tenth of a second fail, for one test.
func shortenPieceDeadline(t *testing.T) {
	saved := attachmentPieceDeadline
	attachmentPieceDeadline = 100 * time.Millisecond
	t.Cleanup(func() { attachmentPieceDeadline = saved })
}

func TestWriteAttachmentCutsOffAClientThatStopsReading(t *testing.T) {
	shortenPieceDeadline(t)
	ended := make(chan struct{})
	body := endless{closed: make(chan struct{})}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		defer close(ended)
		WriteAttachment(w, Attachment{MediaType: "application/pdf", Filename: "f.pdf", Size: 1 << 40, Body: body})
	}))
	defer server.Close()
	connection, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if _, err := io.WriteString(connection, "GET / HTTP/1.1\r\nHost: x\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	// The client reads nothing more; the socket buffers fill and a piece
	// stops reaching it.
	select {
	case <-ended:
	case <-time.After(20 * time.Second):
		t.Fatal("the stream kept going for a client that stopped reading")
	}
	select {
	case <-body.closed:
	default:
		t.Fatal("the body of a cut-off stream was not closed")
	}
}

func TestWriteAttachmentLeavesNoDeadlineOnAKeptAliveConnection(t *testing.T) {
	shortenPieceDeadline(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file" {
			WriteAttachment(w, Attachment{MediaType: "application/pdf", Filename: "f.pdf", Size: 5, Body: io.NopCloser(strings.NewReader("hello"))})
			return
		}
		_, _ = io.WriteString(w, "later")
	}))
	defer server.Close()
	connection, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	reader := bufio.NewReader(connection)
	get := func(path string) string {
		t.Helper()
		if _, err := io.WriteString(connection, "GET "+path+" HTTP/1.1\r\nHost: x\r\n\r\n"); err != nil {
			t.Fatal(err)
		}
		response, err := http.ReadResponse(reader, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("%s on the same connection: %v", path, err)
		}
		return string(body)
	}
	if body := get("/file"); body != "hello" {
		t.Fatalf("the file: %q", body)
	}
	// Well past the last piece's deadline, the same connection serves the
	// next request.
	time.Sleep(300 * time.Millisecond)
	if body := get("/later"); body != "later" {
		t.Fatalf("the next request: %q", body)
	}
}
