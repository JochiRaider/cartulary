package pgcontract

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// clientVisibleLiteral matches what only a declared entry may state: a SQL
// statement (written, as the repository writes SQL, in capitals), a container
// image, or a filesystem path or the name of a certificate or server file.
var clientVisibleLiteral = regexp.MustCompile(`^\s*(?:ALTER|CHECKPOINT|COPY|CREATE|DELETE|DO|DROP|GRANT|INSERT|REVOKE|SELECT|SET|TRUNCATE|UPDATE|VACUUM)\b|@sha256:|docker\.io/|(?:^|[\s=])/[A-Za-z]|\.(?:pem|key|conf|sql)\b`)

// The provisioning digest covers what declare made and nothing else, so it
// is complete only while this package states no client-visible value any
// other way, and declares each one before any caller can ask for the digest.
func TestClientVisibleLiteralsAreDeclared(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fileSet := token.NewFileSet()
	var findings []string
	checked := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fileSet, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		findings = append(findings, undeclaredFindings(fileSet, parsed)...)
	}
	if checked == 0 {
		t.Fatal("no source file of the package was checked")
	}
	if len(findings) != 0 {
		t.Fatalf("the contract states client-visible values outside declare:\n%s", strings.Join(findings, "\n"))
	}

	// Planted: a statement, an image, a path and a file name stated outside
	// declare, and a declaration made after initialization, are each found.
	// The same values inside a package-level declaration, and prose that
	// only resembles a statement, are not.
	planted := `package pgcontract

var kept = declare("kept", "SELECT 1 FROM planted WHERE image = 'docker.io/planted@sha256:00' AND path = '/etc/planted/root.pem'")

const statement = "DROP DATABASE planted"

var image = "docker.io/library/postgres:18@sha256:00"

func directory() string { return "/etc/planted" }

func file(login string) string { return login + ".key" }

func late() entry { return declare("late", "text") }

const note = "select a generation and/or create its database"
`
	parsed, err := parser.ParseFile(fileSet, "planted.go", planted, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	got := undeclaredFindings(fileSet, parsed)
	want := []string{`"DROP DATABASE planted"`, `"docker.io/library/postgres:18@sha256:00"`, `"/etc/planted"`, `".key"`, "declare is called outside a package-level variable"}
	if len(got) != len(want) {
		t.Fatalf("planted findings = %q, want %q", got, want)
	}
	for index, finding := range got {
		if !strings.HasPrefix(finding, "planted.go:") || !strings.HasSuffix(finding, want[index]) {
			t.Fatalf("planted finding %d = %q, want %q", index, finding, want[index])
		}
	}
}

// undeclaredFindings reports each string literal of a file that states a
// client-visible value outside a declare call, and each declare call that is
// not part of a package-level variable's initializer.
func undeclaredFindings(fileSet *token.FileSet, file *ast.File) []string {
	var findings []string
	for _, declaration := range file.Decls {
		general, _ := declaration.(*ast.GenDecl)
		if general != nil && general.Tok == token.IMPORT {
			continue
		}
		packageVariable := general != nil && general.Tok == token.VAR
		ast.Inspect(declaration, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CallExpr:
				if function, ok := node.Fun.(*ast.Ident); ok && function.Name == "declare" {
					if !packageVariable {
						findings = append(findings, fileSet.Position(node.Pos()).String()+": declare is called outside a package-level variable")
					}
					return false
				}
			case *ast.BasicLit:
				if node.Kind != token.STRING {
					return true
				}
				if value, err := strconv.Unquote(node.Value); err == nil && clientVisibleLiteral.MatchString(value) {
					findings = append(findings, fileSet.Position(node.Pos()).String()+": "+node.Value)
				}
			}
			return true
		})
	}
	return findings
}
