package harnessplan

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// A fixture's files are written moments before they are planned, so no
// answer made from them would be kept: these tests count every file settled.
func init() { gopackages.SettleMargin = -time.Hour }

// processGoTool is the Go command the test process itself runs under.
func processGoTool(t testing.TB) gopackages.Tool {
	t.Helper()
	executable := os.Getenv("GO")
	if executable == "" {
		var err error
		if executable, err = exec.LookPath("go"); err != nil {
			t.Fatal(err)
		}
	}
	return gopackages.Tool{Executable: executable, Environment: append(os.Environ(), "GOWORK=off")}
}
