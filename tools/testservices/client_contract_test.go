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
)

// clientVisibleLiteral matches what a client of a test service can observe
// and only the service's client packages may state: a SQL statement the
// service runs (written, as the repository writes SQL, in capitals), or a
// container image it starts.
var clientVisibleLiteral = regexp.MustCompile(`^\s*(?:ALTER|CHECKPOINT|COPY|CREATE|DELETE|DROP|GRANT|INSERT|REVOKE|SELECT|SET|TRUNCATE|UPDATE|VACUUM)\b|@sha256:|docker\.io/`)

// A client unit's key holds the client packages of the services it uses,
// never this binary (TH-HARNESS-REQ-807, G133). That holds only while the
// binary takes everything a client observes from those packages: it states
// no SQL and no image of its own.
func TestServiceBinaryTakesClientVisibleValuesFromClientPackages(t *testing.T) {
	findings := clientVisibleLiterals(t, ".")
	if len(findings) != 0 {
		t.Fatalf("the service binary states client-visible values its client packages must own:\n%s", strings.Join(findings, "\n"))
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
