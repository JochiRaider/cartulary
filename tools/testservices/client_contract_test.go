package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// clientVisibleLiteral matches what a client of a test service can observe
// and only the service's contract may state: a SQL statement the service
// runs (written, as the repository writes SQL, in capitals), or a container
// image it starts.
var clientVisibleLiteral = regexp.MustCompile(`^\s*(?:ALTER|CHECKPOINT|COPY|CREATE|DELETE|DROP|GRANT|INSERT|REVOKE|SELECT|SET|TRUNCATE|UPDATE|VACUUM)\b|@sha256:|docker\.io/`)

// A client unit's key holds the client package of each service it uses, with
// the contract that package imports, and never this binary or the packages
// that start the services (TH-HARNESS-REQ-807). That holds only while they
// take everything a client observes from the contracts: they state no SQL
// and no image of their own.
func TestTestServicesStateNoClientVisibleValues(t *testing.T) {
	//cartulary:reads internal/testutil/pgservice internal/testutil/s3service
	directories := []string{".", checkout.Path(t, "internal", "testutil", "pgservice"), checkout.Path(t, "internal", "testutil", "s3service")}
	for _, directory := range directories {
		findings := clientVisibleLiterals(t, directory)
		if len(findings) != 0 {
			t.Fatalf("%s states client-visible values a service contract must own:\n%s", directory, strings.Join(findings, "\n"))
		}
	}
	// A planted statement and image are found; a log message is not.
	planted := t.TempDir()
	source := "package main\n\nconst seed = `CREATE ROLE planted`\nconst image = \"docker.io/library/postgres:18@sha256:00\"\nconst note = \"select a generation\"\n"
	if err := os.WriteFile(filepath.Join(planted, "planted.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := clientVisibleLiterals(t, planted); len(got) != 2 || !strings.Contains(got[0], "CREATE ROLE") || !strings.Contains(got[1], "@sha256:") {
		t.Fatalf("planted findings = %q, want the statement and the image", got)
	}
}

// clientVisibleLiterals reports every string literal of the directory's
// non-test Go files that states a client-visible value.
func clientVisibleLiterals(t *testing.T, directory string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(directory, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var findings []string
	fileSet := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fileSet, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(literal.Value)
			if err == nil && clientVisibleLiteral.MatchString(value) {
				findings = append(findings, fileSet.Position(literal.Pos()).String()+": "+literal.Value)
			}
			return true
		})
	}
	return findings
}
