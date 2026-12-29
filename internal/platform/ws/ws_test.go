package ws

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestConnectionFrameIOAndOrigin(t *testing.T) {
	t.Run("frames over the read limit fail the read", func(t *testing.T) {
		readErrors := make(chan error, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			connection, err := Accept(w, r, "")
			if err != nil {
				readErrors <- err
				return
			}
			defer connection.CloseNow()
			connection.SetReadLimit(4)
			_, _, err = connection.Read(r.Context())
			readErrors <- err
		}))
		defer server.Close()

		target := "ws" + strings.TrimPrefix(server.URL, "http")
		client, _, err := websocket.Dial(context.Background(), target, nil)
		if err != nil {
			t.Fatalf("dial transport server: %v", err)
		}
		defer client.CloseNow()
		// One byte over the limit; the 4-byte "ping" below is accepted.
		if err := client.Write(context.Background(), websocket.MessageText, []byte("pings")); err != nil {
			t.Fatalf("write client frame: %v", err)
		}
		select {
		case err := <-readErrors:
			if err == nil {
				t.Fatal("server read accepted a frame over the read limit")
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for the over-limit read")
		}
	})

	t.Run("text frame I/O stays transport generic", func(t *testing.T) {
		serverErrors := make(chan error, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			connection, err := Accept(w, r, "")
			if err != nil {
				serverErrors <- err
				return
			}
			defer connection.CloseNow()
			connection.SetReadLimit(4)
			kind, payload, err := connection.Read(r.Context())
			if err != nil {
				serverErrors <- err
				return
			}
			if kind != MessageText || string(payload) != "ping" {
				serverErrors <- &transportTestError{message: "unexpected inbound frame"}
				return
			}
			serverErrors <- connection.Write(r.Context(), MessageText, []byte("pong"))
		}))
		defer server.Close()

		target := "ws" + strings.TrimPrefix(server.URL, "http")
		client, _, err := websocket.Dial(context.Background(), target, nil)
		if err != nil {
			t.Fatalf("dial transport server: %v", err)
		}
		defer client.CloseNow()
		if err := client.Write(context.Background(), websocket.MessageText, []byte("ping")); err != nil {
			t.Fatalf("write client frame: %v", err)
		}
		kind, payload, err := client.Read(context.Background())
		if err != nil {
			t.Fatalf("read server frame: %v", err)
		}
		if kind != websocket.MessageText || string(payload) != "pong" {
			t.Fatalf("outbound frame = %v %q", kind, payload)
		}
		select {
		case err := <-serverErrors:
			if err != nil {
				t.Fatalf("server transport: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for transport server")
		}
	})

	t.Run("a request over HTTP/2 is answered 400 without an upgrade", func(t *testing.T) {
		type answer struct {
			err    error
			header http.Header
		}
		answers := make(chan answer, 1)
		server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			connection, err := Accept(w, r, "")
			if connection != nil {
				_ = connection.CloseNow()
			}
			answers <- answer{err: err, header: w.Header().Clone()}
		}))
		server.EnableHTTP2 = true
		server.StartTLS()
		defer server.Close()

		// An opening handshake less the Connection and Upgrade fields, which
		// HTTP/2 cannot carry.
		request, err := http.NewRequest(http.MethodGet, server.URL, nil)
		if err != nil {
			t.Fatalf("build request: %v", err)
		}
		request.Header.Set("Sec-WebSocket-Version", "13")
		request.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
		response, err := server.Client().Do(request)
		if err != nil {
			t.Fatalf("request over HTTP/2: %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("read response body: %v", err)
		}
		if response.ProtoMajor != 2 {
			t.Fatalf("the request travelled over %s, want HTTP/2", response.Proto)
		}
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", response.StatusCode)
		}
		if got, want := string(body), "a WebSocket opens over HTTP/1.1 only\n"; got != want {
			t.Fatalf("body = %q, want %q", got, want)
		}
		select {
		case got := <-answers:
			if !errors.Is(got.err, errNotHTTP1) {
				t.Fatalf("Accept returned %v, want the error for a request that is not HTTP/1.1", got.err)
			}
			// HTTP/2 forbids both fields in a response (RFC 9113 §8.2.2), and
			// Go's server sends an Upgrade field that a handler sets. They are
			// read from the header Accept wrote to: Go's HTTP/2 client deletes
			// them from the response it returns.
			for _, field := range []string{"Upgrade", "Connection"} {
				if values := got.header.Values(field); len(values) != 0 {
					t.Fatalf("Accept set the response field %s: %q", field, values)
				}
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for Accept")
		}
	})

	t.Run("only a missing or configured Origin passes the Origin check", func(t *testing.T) {
		const configured = "https://cartulary.example"
		for _, tc := range []struct {
			name    string
			origins []string
			cookie  bool
			allowed bool
		}{
			{name: "no Origin", allowed: true},
			{name: "no Origin with a session cookie", cookie: true, allowed: true},
			{name: "configured origin", origins: []string{configured}, allowed: true},
			{name: "configured origin with a session cookie", origins: []string{configured}, cookie: true, allowed: true},
			{name: "untrusted origin with a session cookie", origins: []string{"https://untrusted.example"}, cookie: true},
			{name: "untrusted origin without a session cookie", origins: []string{"https://untrusted.example"}},
			{name: "configured host on another scheme", origins: []string{"http://cartulary.example"}},
			{name: "opaque origin", origins: []string{"null"}},
			{name: "empty Origin header", origins: []string{""}},
			{name: "repeated Origin headers", origins: []string{configured, configured}},
		} {
			request := httptest.NewRequest(http.MethodGet, "http://cartulary.test/ws", nil)
			for _, origin := range tc.origins {
				request.Header.Add("Origin", origin)
			}
			if tc.cookie {
				request.AddCookie(&http.Cookie{Name: "cartulary_session", Value: "session"})
			}
			if got := OriginAllowed(request, configured); got != tc.allowed {
				t.Fatalf("%s: OriginAllowed = %t, want %t", tc.name, got, tc.allowed)
			}
		}
	})
}

type transportTestError struct {
	message string
}

func (e *transportTestError) Error() string {
	return e.message
}
