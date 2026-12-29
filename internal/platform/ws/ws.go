package ws

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"

	"github.com/coder/websocket"
)

var ErrMessageTooLarge = errors.New("websocket message exceeds configured read limit")

type MessageKind uint8

const (
	MessageText MessageKind = iota + 1
	MessageBinary
)

// Connection is a transport-only WebSocket. It owns frame I/O, bounded reads,
// serialized writes, and close mechanics without knowing application messages.
type Connection struct {
	conn      *websocket.Conn
	writeMu   sync.Mutex
	readLimit int64
}

// errNotHTTP1 reports a request that Accept answered itself because it did not
// arrive over HTTP/1.x.
var errNotHTTP1 = errors.New("websocket request did not arrive over HTTP/1.1")

// Accept upgrades a request using the configured public application origin as
// the only allowed cross-origin browser source.
//
// A WebSocket opens over HTTP/1.1 only (Core 04 REQ-04-177), so a request of
// another HTTP version is no opening handshake. Accept answers it 400 itself:
// the library would answer 426 with an Upgrade field, which HTTP/2 forbids in
// a response (RFC 9113 §8.2.2).
func Accept(w http.ResponseWriter, r *http.Request, publicOrigin string) (*Connection, error) {
	if r.ProtoMajor != 1 {
		http.Error(w, "a WebSocket opens over HTTP/1.1 only", http.StatusBadRequest)
		return nil, errNotHTTP1
	}
	options := &websocket.AcceptOptions{}
	if publicOrigin != "" {
		parsed, err := url.Parse(publicOrigin)
		if err != nil {
			http.Error(w, "invalid websocket origin configuration", http.StatusInternalServerError)
			return nil, err
		}
		options.OriginPatterns = []string{parsed.Scheme + "://" + parsed.Host}
	}
	conn, err := websocket.Accept(w, r, options)
	if err != nil {
		return nil, err
	}
	// The wrapper enforces its configured bound while reading at most one byte
	// beyond it. Disabling the library limit lets the application choose a
	// stable close reason without permitting an unbounded allocation.
	conn.SetReadLimit(-1)
	return &Connection{conn: conn}, nil
}

// OriginAllowed reports whether r may proceed past the Origin check: a request
// without an Origin header, or one whose Origin is exactly the configured
// public application origin. Any other Origin, including the opaque "null",
// is not allowed, whether or not the request carries a session cookie. The
// caller writes the rejection.
func OriginAllowed(r *http.Request, publicOrigin string) bool {
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return true
	}
	return len(origins) == 1 && origins[0] == publicOrigin
}

func (c *Connection) SetReadLimit(limit int64) {
	if c == nil {
		return
	}
	c.readLimit = limit
}

func (c *Connection) Read(ctx context.Context) (MessageKind, []byte, error) {
	messageType, reader, err := c.conn.Reader(ctx)
	if err != nil {
		return 0, nil, err
	}
	readerLimit := c.readLimit
	if readerLimit < 1 {
		readerLimit = 32_768
	}
	payload, err := io.ReadAll(io.LimitReader(reader, readerLimit+1))
	if err != nil {
		return 0, nil, err
	}
	if int64(len(payload)) > readerLimit {
		return 0, nil, ErrMessageTooLarge
	}
	switch messageType {
	case websocket.MessageText:
		return MessageText, payload, nil
	case websocket.MessageBinary:
		return MessageBinary, payload, nil
	default:
		return 0, nil, errors.New("unsupported websocket message kind")
	}
}

func (c *Connection) Write(ctx context.Context, kind MessageKind, payload []byte) error {
	var messageType websocket.MessageType
	switch kind {
	case MessageText:
		messageType = websocket.MessageText
	case MessageBinary:
		messageType = websocket.MessageBinary
	default:
		return errors.New("unsupported websocket message kind")
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.conn.Write(ctx, messageType, payload)
}

func (c *Connection) Close(code uint16, reason string) error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close(websocket.StatusCode(code), reason)
}

func (c *Connection) CloseNow() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.CloseNow()
}
