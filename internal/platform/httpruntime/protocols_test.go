package httpruntime

// Core 04 AC-704 for REQ-04-177: the protocols an application listener offers,
// and the limits that close a connection which carries no request.
//
// The limits are 120 and 5 seconds. The cases that wait for one run inside a
// synctest bubble: the listener serves in-memory connections and every timer
// reads the bubble's clock, so each case runs at the listener's own values and
// each time it compares is exact.

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"

	"github.com/JochiRaider/cartulary/internal/platform/cryptography"
	"github.com/JochiRaider/cartulary/internal/platform/ws"
	tlstest "github.com/JochiRaider/cartulary/internal/testutil/tlstest/transport"
)

const (
	// The criterion's two limits, stated here and not read from the listener:
	// a listener with other values must fail.
	wantIdleLimit   = 120 * time.Second
	wantHeaderLimit = 5 * time.Second

	// slowAnswer is how long /slow takes, longer than the idle limit.
	slowAnswer = 150 * time.Second
	// A /session WebSocket carries a ping every sessionPingInterval and stays
	// open for sessionPings of them, longer than the idle limit.
	sessionPingInterval = 15 * time.Second
	sessionPings        = 10
	// stillOpen bounds every wait for the server's side of a connection, so
	// that a listener without a limit fails a case and does not hang it.
	stillOpen = 10 * time.Minute
)

// protocolProbeHandler answers /proto with the request's protocol at once and
// /slow with it after slowAnswer. /echo is a WebSocket that answers its first
// message with the protocol of the request that opened it. /session is a
// WebSocket whose server sends a ping every sessionPingInterval, expects a
// pong to each, and names the opening request's protocol after the last.
func protocolProbeHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/proto", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.Proto) })
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(slowAnswer):
			_, _ = io.WriteString(w, r.Proto)
		case <-r.Context().Done():
		}
	})
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		connection, err := ws.Accept(w, r, "")
		if err != nil {
			return
		}
		defer connection.CloseNow()
		if _, _, err := connection.Read(r.Context()); err == nil {
			_ = connection.Write(r.Context(), ws.MessageText, []byte(r.Proto))
		}
	})
	mux.HandleFunc("/session", func(w http.ResponseWriter, r *http.Request) {
		connection, err := ws.Accept(w, r, "")
		if err != nil {
			return
		}
		defer connection.CloseNow()
		for range sessionPings {
			select {
			case <-time.After(sessionPingInterval):
			case <-r.Context().Done():
				return
			}
			if err := connection.Write(r.Context(), ws.MessageText, []byte("ping")); err != nil {
				return
			}
			if _, payload, err := connection.Read(r.Context()); err != nil || string(payload) != "pong" {
				return
			}
		}
		_ = connection.Write(r.Context(), ws.MessageText, []byte(r.Proto))
		_, _, _ = connection.Read(r.Context())
	})
	return mux
}

// HTTP/2 as a client writes it by hand (RFC 9113): the cases need a
// connection that stops part-way, which no client library produces.
const (
	http2Data     = 0x0
	http2Headers  = 0x1
	http2Settings = 0x4
	http2GoAway   = 0x7

	http2EndStream  = 0x1
	http2EndHeaders = 0x4
	http2Ack        = 0x1

	// The setting of RFC 8441 that announces the extended CONNECT protocol.
	http2EnableConnectProtocol = 0x8
)

var (
	http2Preface       = []byte("PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n")
	http2EmptySettings = []byte{0, 0, 0, http2Settings, 0, 0, 0, 0, 0}
	http2SettingsAck   = []byte{0, 0, 0, http2Settings, http2Ack, 0, 0, 0, 0}
)

// http2Get is one HEADERS frame on stream 1 that asks for path and ends the
// stream. With http2EndHeaders its header block is complete and the request is
// open; without, the block waits for a continuation that never comes.
func http2Get(path string, flags byte) []byte {
	// HPACK without Huffman coding: ":method GET" and ":scheme https" are the
	// static entries 2 and 7; ":path" and ":authority" are literals that are
	// not indexed, under the static names 4 and 1.
	block := []byte{0x82, 0x87, 0x04, byte(len(path))}
	block = append(block, path...)
	block = append(block, 0x01, byte(len("127.0.0.1")))
	block = append(block, "127.0.0.1"...)
	frame := []byte{0, 0, byte(len(block)), http2Headers, http2EndStream | flags, 0, 0, 0, 1}
	return append(frame, block...)
}

type http2Frame struct {
	kind, flags byte
	stream      uint32
	payload     []byte
	// at is when the frame arrived, counted from the reader's mark.
	at time.Duration
}

// readHTTP2 reads the server's frames, acknowledging its settings as a client
// must, until stop accepts a frame or the connection ends. It returns the
// frames, when the connection ended counted from since, and the read's error:
// io.EOF after the server's own close, a timeout when the connection was still
// open at its deadline.
func readHTTP2(conn net.Conn, since time.Time, stop func(http2Frame) bool) ([]http2Frame, time.Duration, error) {
	var frames []http2Frame
	header := make([]byte, 9)
	for {
		if _, err := io.ReadFull(conn, header); err != nil {
			return frames, time.Since(since), err
		}
		frame := http2Frame{kind: header[3], flags: header[4], stream: binary.BigEndian.Uint32(header[5:]) & 0x7fffffff, at: time.Since(since)}
		frame.payload = make([]byte, int(header[0])<<16|int(header[1])<<8|int(header[2]))
		if _, err := io.ReadFull(conn, frame.payload); err != nil {
			return frames, time.Since(since), err
		}
		frames = append(frames, frame)
		if frame.kind == http2Settings && frame.flags&http2Ack == 0 {
			if _, err := conn.Write(http2SettingsAck); err != nil {
				return frames, time.Since(since), err
			}
		}
		if stop != nil && stop(frame) {
			return frames, time.Since(since), nil
		}
	}
}

// http2Answer reports when the response on stream 1 began and what its body
// is. Go's server writes ":status: 200" as the static entry 8, one byte, first
// in the block.
func http2Answer(t *testing.T, frames []http2Frame) (time.Duration, string) {
	t.Helper()
	began, body, answered := time.Duration(0), "", false
	for _, frame := range frames {
		switch {
		case frame.kind == http2Headers && frame.stream == 1:
			if len(frame.payload) == 0 || frame.payload[0] != 0x88 {
				t.Fatalf("the response's header block does not begin with status 200: %x", frame.payload)
			}
			began, answered = frame.at, true
		case frame.kind == http2Data && frame.stream == 1:
			body += string(frame.payload)
		}
	}
	if !answered {
		t.Fatalf("the request on stream 1 was not answered: %s", describeHTTP2(frames))
	}
	return began, body
}

func http2ResponseEnded(frame http2Frame) bool {
	return frame.stream == 1 && (frame.kind == http2Data || frame.kind == http2Headers) && frame.flags&http2EndStream != 0
}

func describeHTTP2(frames []http2Frame) string {
	names := map[byte]string{http2Data: "DATA", http2Headers: "HEADERS", 0x3: "RST_STREAM", http2Settings: "SETTINGS", 0x6: "PING", http2GoAway: "GOAWAY", 0x8: "WINDOW_UPDATE"}
	described := ""
	for _, frame := range frames {
		name := names[frame.kind]
		if name == "" {
			name = fmt.Sprintf("frame type %d", frame.kind)
		}
		described += fmt.Sprintf(" %s(stream %d, flags %#x, %d bytes) at %s;", name, frame.stream, frame.flags, len(frame.payload), frame.at)
	}
	return described
}

// stayedOpen reports whether a read ended at its deadline and not at the
// server's close.
func stayedOpen(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

// expectIdleClose checks the frames and the end of an HTTP/2 connection that
// the idle limit closed: one GOAWAY with NO_ERROR at goAwayAt that names
// lastStream, and then the server's close.
func expectIdleClose(t *testing.T, frames []http2Frame, ended time.Duration, err error, goAwayAt time.Duration, lastStream uint32) {
	t.Helper()
	if stayedOpen(err) {
		t.Fatalf("the connection was still open after %s:%s", ended, describeHTTP2(frames))
	}
	var goAways []http2Frame
	for _, frame := range frames {
		if frame.kind == http2GoAway {
			goAways = append(goAways, frame)
		}
	}
	if len(goAways) != 1 || len(goAways[0].payload) < 8 {
		t.Fatalf("the connection ended after %s (%v) with %d GOAWAY frames, want one:%s", ended, err, len(goAways), describeHTTP2(frames))
	}
	goAway := goAways[0]
	if code := binary.BigEndian.Uint32(goAway.payload[4:]); code != 0 {
		t.Errorf("GOAWAY carries error code %d, want 0 (NO_ERROR)", code)
	}
	if last := binary.BigEndian.Uint32(goAway.payload) & 0x7fffffff; last != lastStream {
		t.Errorf("GOAWAY names stream %d as the last one, want %d", last, lastStream)
	}
	if goAway.at != goAwayAt {
		t.Errorf("GOAWAY arrived after %s, want %s", goAway.at, goAwayAt)
	}
	if ended < goAway.at {
		t.Errorf("the connection ended after %s, before its GOAWAY at %s", ended, goAway.at)
	}
}

// getHTTP1 asks for path over HTTP/1.1 and returns the answer's body. The
// connection stays open for a further request.
func getHTTP1(t *testing.T, conn net.Conn, reader *bufio.Reader, path string) string {
	t.Helper()
	if _, err := fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n", path); err != nil {
		t.Fatalf("write the request for %s: %v", path, err)
	}
	response, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatalf("read the answer to %s: %v", path, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || response.ProtoMajor != 1 {
		t.Fatalf("the answer to %s is %s %d with %q (%v), want HTTP/1.1 200", path, response.Proto, response.StatusCode, body, err)
	}
	return string(body)
}

// endOfHTTP1 reads until the connection ends and reports when, counted from
// since. Bytes the server still sends are read and dropped: the cases compare
// when the server closes, not what it says last.
func endOfHTTP1(reader io.Reader, since time.Time) (time.Duration, error) {
	buffer := make([]byte, 512)
	for {
		if _, err := reader.Read(buffer); err != nil {
			return time.Since(since), err
		}
	}
}

func expectClosedAfter(t *testing.T, ended time.Duration, err error, want time.Duration) {
	t.Helper()
	if stayedOpen(err) {
		t.Fatalf("the connection was still open after %s, want it closed after %s", ended, want)
	}
	if ended != want {
		t.Errorf("the connection was closed after %s (%v), want %s", ended, err, want)
	}
}

func mustWrite(t *testing.T, conn net.Conn, parts ...[]byte) {
	t.Helper()
	for _, part := range parts {
		if _, err := conn.Write(part); err != nil {
			t.Fatalf("write to the listener: %v", err)
		}
	}
}

func TestServeOffersHTTP2AndHTTP1(t *testing.T) {
	identity := tlstest.NewServer(t, "127.0.0.1")
	clientTLS, err := cryptography.TLSClient(cryptography.TLSClientOptions{ServerName: "127.0.0.1", RootCertificatePath: identity.RootCertificatePath})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var output synchronizedBuffer
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, protocolProbeHandler(), Options{TLS: identity.TLS, Address: "127.0.0.1:0", Logger: slog.New(slog.NewTextHandler(&output, nil))})
	}()
	defer func() {
		cancel()
		if err := waitServe(t, done); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	}()
	effective := regexp.MustCompile(`addr=(127\.0\.0\.1:[1-9][0-9]*)`)
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline) && !effective.MatchString(output.String()); {
		time.Sleep(10 * time.Millisecond)
	}
	match := effective.FindStringSubmatch(output.String())
	if match == nil {
		t.Fatalf("the listener did not log its address: %q", output.String())
	}
	address := match[1]
	dial := func(t *testing.T, offer []string) *tls.Conn {
		t.Helper()
		config := clientTLS.Clone()
		config.NextProtos = offer
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", address, config)
		if err != nil {
			t.Fatalf("handshake with the offer %q: %v", offer, err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		return conn
	}

	for _, client := range []struct {
		name     string
		offer    []string
		selected string
		answered string
	}{
		{"h2 and http/1.1", []string{"h2", "http/1.1"}, "h2", "HTTP/2.0"},
		// The listener's order of preference decides, not the client's.
		{"http/1.1 before h2", []string{"http/1.1", "h2"}, "h2", "HTTP/2.0"},
		{"http/1.1 alone", []string{"http/1.1"}, "http/1.1", "HTTP/1.1"},
		{"no protocol", nil, "", "HTTP/1.1"},
	} {
		t.Run("a client that offers "+client.name, func(t *testing.T) {
			conn := dial(t, client.offer)
			if selected := conn.ConnectionState().NegotiatedProtocol; selected != client.selected {
				t.Fatalf("the handshake selected %q, want %q", selected, client.selected)
			}
			if client.selected != "h2" {
				if body := getHTTP1(t, conn, bufio.NewReader(conn), "/proto"); body != client.answered {
					t.Errorf("the request was served as %q, want %q", body, client.answered)
				}
				return
			}
			mustWrite(t, conn, http2Preface, http2EmptySettings, http2Get("/proto", http2EndHeaders))
			frames, _, err := readHTTP2(conn, time.Now(), http2ResponseEnded)
			if err != nil {
				t.Fatalf("read the HTTP/2 answer: %v:%s", err, describeHTTP2(frames))
			}
			if _, body := http2Answer(t, frames); body != client.answered {
				t.Errorf("the request was served as %q, want %q", body, client.answered)
			}
			// The server's settings are its first frame. A WebSocket opens
			// over HTTP/1.1 only, so they must not announce RFC 8441.
			if frames[0].kind != http2Settings || frames[0].flags&http2Ack != 0 {
				t.Fatalf("the listener's first frame is not its settings:%s", describeHTTP2(frames))
			}
			for offset := 0; offset+6 <= len(frames[0].payload); offset += 6 {
				setting, value := binary.BigEndian.Uint16(frames[0].payload[offset:]), binary.BigEndian.Uint32(frames[0].payload[offset+2:])
				if setting == http2EnableConnectProtocol && value != 0 {
					t.Errorf("the listener's HTTP/2 settings announce the extended CONNECT protocol")
				}
			}
		})
	}

	t.Run("a WebSocket opens over HTTP/1.1", func(t *testing.T) {
		// A browser opens a WebSocket on a connection of its own, for which it
		// offers http/1.1 alone.
		transport := &http.Transport{DialTLSContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			config := clientTLS.Clone()
			config.NextProtos = []string{"http/1.1"}
			return (&tls.Dialer{NetDialer: &net.Dialer{Timeout: 5 * time.Second}, Config: config}).DialContext(ctx, network, address)
		}}
		defer transport.CloseIdleConnections()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		client, _, err := websocket.Dial(ctx, "wss://"+address+"/echo", &websocket.DialOptions{HTTPClient: &http.Client{Transport: transport}})
		if err != nil {
			t.Fatalf("open the WebSocket: %v", err)
		}
		defer client.CloseNow()
		if err := client.Write(ctx, websocket.MessageText, []byte("which protocol?")); err != nil {
			t.Fatal(err)
		}
		if _, payload, err := client.Read(ctx); err != nil || string(payload) != "HTTP/1.1" {
			t.Errorf("the WebSocket's opening request was served as %q (%v), want HTTP/1.1", payload, err)
		}
	})
}

// memoryListener is a transport listener whose connections are in-memory
// pipes. Inside a synctest bubble a goroutine that waits on one is blocked on
// the bubble alone, which a loopback socket never is, so the bubble's clock
// can advance to the listener's next limit.
type memoryListener struct {
	accepted chan net.Conn
	closed   chan struct{}
	once     sync.Once
}

type memoryAddr struct{}

func (memoryAddr) Network() string { return "memory" }
func (memoryAddr) String() string  { return "memory" }

func newMemoryListener() *memoryListener {
	return &memoryListener{accepted: make(chan net.Conn), closed: make(chan struct{})}
}

func (listener *memoryListener) Accept() (net.Conn, error) {
	select {
	case conn := <-listener.accepted:
		return conn, nil
	case <-listener.closed:
		return nil, net.ErrClosed
	}
}

func (listener *memoryListener) Close() error {
	listener.once.Do(func() { close(listener.closed) })
	return nil
}

func (listener *memoryListener) Addr() net.Addr { return memoryAddr{} }

// connect returns the client's end of a connection that the listener has
// accepted.
func (listener *memoryListener) connect() (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case listener.accepted <- server:
		return client, nil
	case <-listener.closed:
		return nil, net.ErrClosed
	}
}

// memoryApplication is an application listener that serves protocolProbeHandler
// over in-memory connections, inside the bubble that started it.
type memoryApplication struct {
	listener *memoryListener
	client   *tls.Config
}

// serveInMemory starts the listener through serveTransport, which is all of
// Serve but the opening of a socket. It issues the TLS identity inside the
// bubble, because a certificate is valid by the clock that reads it.
func serveInMemory(t *testing.T) memoryApplication {
	t.Helper()
	identity := tlstest.NewServer(t, "127.0.0.1")
	client, err := cryptography.TLSClient(cryptography.TLSClientOptions{ServerName: "127.0.0.1", RootCertificatePath: identity.RootCertificatePath})
	if err != nil {
		t.Fatal(err)
	}
	listener := newMemoryListener()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- serveTransport(ctx, protocolProbeHandler(), listener, false, normalizeOptions(Options{TLS: identity.TLS}))
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("the listener stopped with %v", err)
		}
		_ = listener.Close()
	})
	return memoryApplication{listener: listener, client: client}
}

// connect has the listener accept a connection, waits beforeHandshake, and
// completes a TLS handshake that offers protocol, or none when it is empty.
// Reads on the connection end after stillOpen.
func (application memoryApplication) connect(beforeHandshake time.Duration, protocol string) (*tls.Conn, error) {
	transport, err := application.listener.connect()
	if err != nil {
		return nil, err
	}
	time.Sleep(beforeHandshake)
	config := application.client.Clone()
	if protocol != "" {
		config.NextProtos = []string{protocol}
	}
	conn := tls.Client(transport, config)
	if err := conn.Handshake(); err != nil {
		_ = transport.Close()
		return nil, fmt.Errorf("handshake that offers %q: %w", protocol, err)
	}
	if selected := conn.ConnectionState().NegotiatedProtocol; selected != protocol {
		_ = conn.Close()
		return nil, fmt.Errorf("the handshake selected %q, want %q", selected, protocol)
	}
	_ = conn.SetReadDeadline(time.Now().Add(stillOpen))
	return conn, nil
}

func (application memoryApplication) dial(t *testing.T, beforeHandshake time.Duration, protocol string) *tls.Conn {
	t.Helper()
	conn, err := application.connect(beforeHandshake, protocol)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestServeClosesConnectionsThatCarryNoRequest(t *testing.T) {
	// A later request is sent this long after the answer to the first, and a
	// client waits this long before a step whose moment must not count.
	const pause = 30 * time.Second
	answeredOverHTTP1 := func(t *testing.T, application memoryApplication) (*tls.Conn, *bufio.Reader, time.Time) {
		t.Helper()
		conn := application.dial(t, 0, "http/1.1")
		reader := bufio.NewReader(conn)
		if body := getHTTP1(t, conn, reader, "/proto"); body != "HTTP/1.1" {
			t.Fatalf("the request was served as %q, want HTTP/1.1", body)
		}
		return conn, reader, time.Now()
	}
	for _, c := range []struct {
		name string
		run  func(*testing.T, memoryApplication)
	}{
		{"HTTP/2 with its preface and settings and no request", func(t *testing.T, application memoryApplication) {
			conn := application.dial(t, 0, "h2")
			// The limit counts from the preface, not from the handshake.
			time.Sleep(3 * time.Second)
			mustWrite(t, conn, http2Preface, http2EmptySettings)
			frames, ended, err := readHTTP2(conn, time.Now(), nil)
			expectIdleClose(t, frames, ended, err, wantIdleLimit, 0)
		}},
		{"HTTP/2 with a header block that never ends", func(t *testing.T, application memoryApplication) {
			conn := application.dial(t, 0, "h2")
			mustWrite(t, conn, http2Preface, http2EmptySettings)
			prefaced := time.Now()
			// No frame may follow inside an open header block, so the two
			// sides' settings are acknowledged before it begins.
			exchanged, _, err := readHTTP2(conn, prefaced, func(frame http2Frame) bool {
				return frame.kind == http2Settings && frame.flags&http2Ack != 0
			})
			if err != nil {
				t.Fatalf("exchange the settings: %v:%s", err, describeHTTP2(exchanged))
			}
			// A header block without its end opens no request, so the limit
			// still counts from the preface.
			time.Sleep(pause)
			mustWrite(t, conn, http2Get("/proto", 0))
			frames, ended, err := readHTTP2(conn, prefaced, nil)
			expectIdleClose(t, append(exchanged, frames...), ended, err, wantIdleLimit, 0)
		}},
		{"HTTP/2 whose only request was answered later than the limit", func(t *testing.T, application memoryApplication) {
			conn := application.dial(t, 0, "h2")
			mustWrite(t, conn, http2Preface, http2EmptySettings, http2Get("/slow", http2EndHeaders))
			frames, ended, err := readHTTP2(conn, time.Now(), nil)
			// The open request outlives the limit and completes; the limit
			// then counts from the end of its response.
			if began, body := http2Answer(t, frames); began != slowAnswer || body != "HTTP/2.0" {
				t.Errorf("the request was answered after %s with %q, want %s and HTTP/2.0", began, body, slowAnswer)
			}
			expectIdleClose(t, frames, ended, err, slowAnswer+wantIdleLimit, 1)
		}},
		{"HTTP/2 selected and no preface", func(t *testing.T, application memoryApplication) {
			conn := application.dial(t, 0, "h2")
			frames, ended, err := readHTTP2(conn, time.Now(), nil)
			if stayedOpen(err) || ended > wantIdleLimit {
				t.Errorf("the connection ended after %s (%v), want it closed within %s:%s", ended, err, wantIdleLimit, describeHTTP2(frames))
			}
		}},
		{"HTTP/1.1 that sends nothing", func(t *testing.T, application memoryApplication) {
			// The limit counts from the handshake, not from the acceptance.
			conn := application.dial(t, 3*time.Second, "http/1.1")
			ended, err := endOfHTTP1(conn, time.Now())
			expectClosedAfter(t, ended, err, wantHeaderLimit)
		}},
		{"HTTP/1.1 that offers no protocol and sends half a request header", func(t *testing.T, application memoryApplication) {
			conn := application.dial(t, 3*time.Second, "")
			handshaken := time.Now()
			// The limit counts from the handshake, not from the first bytes.
			time.Sleep(2 * time.Second)
			mustWrite(t, conn, []byte("GET /proto HTTP/1.1\r\nHost: 127.0.0.1\r\n"))
			ended, err := endOfHTTP1(conn, handshaken)
			expectClosedAfter(t, ended, err, wantHeaderLimit)
		}},
		{"HTTP/1.1 whose request was answered later than the limit", func(t *testing.T, application memoryApplication) {
			conn := application.dial(t, 0, "http/1.1")
			reader, asked := bufio.NewReader(conn), time.Now()
			if body := getHTTP1(t, conn, reader, "/slow"); body != "HTTP/1.1" || time.Since(asked) != slowAnswer {
				t.Errorf("the request was answered after %s with %q, want %s and HTTP/1.1", time.Since(asked), body, slowAnswer)
			}
			// The limit then counts from the answer.
			ended, err := endOfHTTP1(reader, asked)
			expectClosedAfter(t, ended, err, slowAnswer+wantIdleLimit)
		}},
		{"HTTP/1.1 with three bytes of a further request", func(t *testing.T, application memoryApplication) {
			conn, reader, answered := answeredOverHTTP1(t, application)
			time.Sleep(pause)
			mustWrite(t, conn, []byte("GET"))
			ended, err := endOfHTTP1(reader, answered)
			expectClosedAfter(t, ended, err, wantIdleLimit)
		}},
		{"HTTP/1.1 with four bytes of a further request", func(t *testing.T, application memoryApplication) {
			conn, reader, answered := answeredOverHTTP1(t, application)
			time.Sleep(pause)
			mustWrite(t, conn, []byte("GET "))
			ended, err := endOfHTTP1(reader, answered)
			expectClosedAfter(t, ended, err, pause+wantHeaderLimit)
		}},
		{"HTTP/1.1 with half the header of a further request", func(t *testing.T, application memoryApplication) {
			conn, reader, answered := answeredOverHTTP1(t, application)
			time.Sleep(pause)
			mustWrite(t, conn, []byte("GET /proto HTTP/1.1\r\nHost: 127.0.0.1\r\n"))
			ended, err := endOfHTTP1(reader, answered)
			expectClosedAfter(t, ended, err, pause+wantHeaderLimit)
		}},
		{"a WebSocket whose client answers each ping", func(t *testing.T, application memoryApplication) {
			transport := &http.Transport{DialTLSContext: func(context.Context, string, string) (net.Conn, error) {
				return application.connect(0, "http/1.1")
			}}
			defer transport.CloseIdleConnections()
			ctx, cancel := context.WithTimeout(context.Background(), stillOpen)
			defer cancel()
			client, _, err := websocket.Dial(ctx, "wss://127.0.0.1/session", &websocket.DialOptions{HTTPClient: &http.Client{Transport: transport}})
			if err != nil {
				t.Fatalf("open the WebSocket: %v", err)
			}
			defer client.CloseNow()
			opened, pings := time.Now(), 0
			for {
				_, payload, err := client.Read(ctx)
				if err != nil {
					t.Fatalf("the WebSocket ended after %s and %d pings: %v", time.Since(opened), pings, err)
				}
				if string(payload) != "ping" {
					if open := time.Since(opened); pings != sessionPings || open != sessionPings*sessionPingInterval || open <= wantIdleLimit || string(payload) != "HTTP/1.1" {
						t.Errorf("the WebSocket carried %q after %s and %d pings, want HTTP/1.1 after %s and %d", payload, open, pings, sessionPings*sessionPingInterval, sessionPings)
					}
					break
				}
				pings++
				if err := client.Write(ctx, websocket.MessageText, []byte("pong")); err != nil {
					t.Fatalf("answer ping %d: %v", pings, err)
				}
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { c.run(t, serveInMemory(t)) })
		})
	}
}
