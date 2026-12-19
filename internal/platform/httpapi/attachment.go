package httpapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"
)

// Attachment is one stored file served as a download.
type Attachment struct {
	// MediaType is sent as Content-Type.
	MediaType string
	// Filename names the saved file in Content-Disposition.
	Filename string
	// Size is the exact byte count, sent as Content-Length.
	Size int64
	// Body yields exactly Size bytes. A body that verifies what it read
	// reports a mismatch as an error at or before its io.EOF. WriteAttachment
	// owns it and closes it however the stream ends.
	Body io.ReadCloser
}

// attachmentPieceBytes bounds one write of an attachment's body.
const attachmentPieceBytes = 32 << 10

// attachmentPieceDeadline bounds how long one piece may take to reach the
// client. A client that stops reading is cut off rather than keeping the
// stream, and whatever feeds it, without end.
var attachmentPieceDeadline = 30 * time.Second

// WriteAttachment streams a stored file as a download that a browser never
// renders as a document of the application's origin. It reads Body in bounded
// pieces and holds the last piece back until Body reports io.EOF. A read
// error, or a body longer or shorter than Size, aborts the response before
// its last byte, so a client never receives a complete substitute.
//
// Each piece must reach the client within attachmentPieceDeadline, or the
// response is aborted. net/http flushes the last piece under that deadline
// and clears it when the request ends, so a connection kept alive for another
// request does not inherit it.
//
// The caller has finished every check that can still answer with an error
// envelope; once headers are written the outcome is the stream. Body is
// closed when WriteAttachment returns or aborts.
func WriteAttachment(w http.ResponseWriter, attachment Attachment) {
	defer attachment.Body.Close()
	header := w.Header()
	header.Set("Content-Type", attachment.MediaType)
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": attachment.Filename}))
	header.Set("Content-Length", strconv.FormatInt(attachment.Size, 10))
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "sandbox; default-src 'none'")
	w.WriteHeader(http.StatusOK)
	controller := http.NewResponseController(w)
	write := func(piece []byte) error {
		// A writer with no connection, as in a recorder, has no deadline.
		if err := controller.SetWriteDeadline(time.Now().Add(attachmentPieceDeadline)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
		_, err := w.Write(piece)
		return err
	}
	if err := copyHeldBack(write, attachment.Body, attachment.Size); err != nil {
		panic(http.ErrAbortHandler)
	}
}

var errAttachmentSize = errors.New("httpapi: attachment body does not match its size")

// copyHeldBack copies body through write, writing each piece only once the
// next read has succeeded, and the last piece only after body reports io.EOF
// with exactly size bytes read.
func copyHeldBack(write func([]byte) error, body io.Reader, size int64) error {
	buffers := [2][]byte{make([]byte, attachmentPieceBytes), make([]byte, attachmentPieceBytes)}
	var held []byte
	var read int64
	for next := 0; ; next ^= 1 {
		n, err := body.Read(buffers[next])
		read += int64(n)
		if read > size {
			return errAttachmentSize
		}
		if n > 0 {
			if len(held) > 0 {
				if writeErr := write(held); writeErr != nil {
					return writeErr
				}
			}
			held = buffers[next][:n]
		} else {
			// The held piece stays in the other buffer.
			next ^= 1
		}
		if errors.Is(err, io.EOF) {
			if read != size {
				return errAttachmentSize
			}
			return write(held)
		}
		if err != nil {
			return err
		}
	}
}
