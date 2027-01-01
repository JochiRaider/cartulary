package httptestx

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// StoredDownload exercises the actual route against a disposable file larger
// than the transport buffers. Damage affects only the unread tail.
// The caller owns the file and supplies its storage-specific fixture edits.
type StoredDownload struct {
	DB        *sql.DB
	Relation  string
	Size      int64
	SHA256    string
	MediaType string
	Get       func() *http.Response
	Stray     func() func() // add a row beyond a gap and return its cleanup
	Corrupt   func()
	Delete    func()
	Restore   func()
}

func (d StoredDownload) Check(t testing.TB) {
	t.Helper()
	for _, scenario := range []string{"resume", "stray", "corrupt", "delete", "stall"} {
		resp := d.Get()
		func() {
			defer resp.Body.Close()
			if resp.StatusCode != 200 || resp.ContentLength != d.Size || resp.Header.Get("Content-Type") != d.MediaType ||
				!strings.HasPrefix(resp.Header.Get("Content-Disposition"), "attachment;") ||
				resp.Header.Get("Cache-Control") != APICacheControl || resp.Header.Get("X-Content-Type-Options") != "nosniff" ||
				resp.Header.Get("Content-Security-Policy") != "sandbox; default-src 'none'" {
				t.Fatalf("%s download headers: %d, length %d, type %q, policy %q", scenario, resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Header.Get("Content-Security-Policy"))
			}
			hash := sha256.New()
			n, err := io.CopyN(hash, resp.Body, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "resume":
				time.Sleep(time.Second)
				var held int
				if err := d.DB.QueryRowContext(t.Context(), `SELECT count(*) FROM pg_stat_activity
WHERE datname=current_database() AND state LIKE 'idle in transaction%' AND strpos(query, $1)>0`, d.Relation).Scan(&held); err != nil || held != 0 {
					t.Fatalf("paused %s download holds %d transactions: %v", d.Relation, held, err)
				}
			case "stray":
				remove := d.Stray()
				defer remove()
			case "corrupt":
				d.Corrupt()
				defer d.Restore()
			case "delete":
				d.Delete()
				defer d.Restore()
			case "stall":
				// Leave the socket full beyond the production 30 second write
				// deadline. A writer without one would resume to completion.
				time.Sleep(33 * time.Second)
			}
			m, err := io.Copy(hash, resp.Body)
			if scenario == "resume" {
				if err != nil || n+m != d.Size || hex.EncodeToString(hash.Sum(nil)) != d.SHA256 {
					t.Fatalf("resumed %s transfer returned %d bytes or wrong digest: %v", d.Relation, n+m, err)
				}
			} else if err == nil || n+m >= d.Size {
				t.Fatalf("%s: %s delivered %d of %d bytes: %v", scenario, d.Relation, n+m, d.Size, err)
			}
		}()
	}
}
