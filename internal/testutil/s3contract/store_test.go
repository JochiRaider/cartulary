package s3contract

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// clientVisibleLiteral matches what only a package-level declaration may
// state: a container image, a command flag, a path or the name of a
// certificate or key file, a browser origin, or the server's identity
// variables.
var clientVisibleLiteral = regexp.MustCompile(`@sha256:|docker\.io/|^-[A-Za-z]|^/[A-Za-z]|\.(?:pem|key)\b|^https?://|^AWS_`)

// Each value is declared once, at package level, and read through an
// accessor. A literal inside a function would be a second statement of a
// value, which the declarations and their comments would not show.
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
		t.Fatalf("the contract states client-visible values outside its package-level declarations:\n%s", strings.Join(findings, "\n"))
	}

	// Planted: an image and a flag stated in a function, and a path stated in
	// a function value, are each found. The same kinds of value in a
	// package-level declaration, a plain command word and prose are not.
	planted := `package s3contract

const kept = "docker.io/planted/store:1@sha256:00"

var command = []string{"server", "-s3", "-dir=/planted"}

func plantedImage() string { return "docker.io/planted/store:2@sha256:00" }

func plantedFlags() []string { return []string{"server", "-s3.port=1"} }

var plantedPath = func() string { return "/etc/planted/server.key" }

func note() string { return "a store serves one listener" }
`
	parsed, err := parser.ParseFile(fileSet, "planted.go", planted, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	got := undeclaredFindings(fileSet, parsed)
	want := []string{`"docker.io/planted/store:2@sha256:00"`, `"-s3.port=1"`, `"/etc/planted/server.key"`}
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
// client-visible value inside a function: a function declaration's body or a
// function value.
func undeclaredFindings(fileSet *token.FileSet, file *ast.File) []string {
	var findings []string
	report := func(body ast.Node) {
		ast.Inspect(body, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			if value, err := strconv.Unquote(literal.Value); err == nil && clientVisibleLiteral.MatchString(value) {
				findings = append(findings, fileSet.Position(literal.Pos()).String()+": "+literal.Value)
			}
			return true
		})
	}
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok {
			if function.Body != nil {
				report(function.Body)
			}
			continue
		}
		ast.Inspect(declaration, func(node ast.Node) bool {
			if function, ok := node.(*ast.FuncLit); ok {
				report(function.Body)
				return false
			}
			return true
		})
	}
	return findings
}

// The command starts one TLS listener on the declared port for the origins a
// caller names, and reads its identity from the declared paths. Each call
// returns its own copy, so a caller cannot change what the next one receives.
func TestServerCommandServesTheDeclaredListenerForTheGivenOrigins(t *testing.T) {
	const origins = "https://first.example,https://second.example"
	command := ServerCommand(origins)
	for _, required := range []string{
		"-s3.port=" + strconv.Itoa(ListenPort()),
		"-s3.allowedOrigins=" + origins,
		"-s3.port.https=0",
		"-s3.cert.file=" + ServerCertificatePath(),
		"-s3.key.file=" + ServerKeyPath(),
	} {
		if count := len(slices.DeleteFunc(slices.Clone(command), func(argument string) bool { return argument != required })); count != 1 {
			t.Errorf("the server command names %q %d times, want once: %q", required, count, command)
		}
	}
	if Port() != strconv.Itoa(ListenPort())+"/tcp" {
		t.Errorf("the published port %q is not the listener's port %d", Port(), ListenPort())
	}
	if joined := strings.Join(command, " "); strings.Contains(joined, allowedOriginsPlaceholder) {
		t.Errorf("the server command kept its origins placeholder: %q", joined)
	}
	if got := ServerCommand(NoBrowserOrigin()); !slices.Contains(got, "-s3.allowedOrigins="+NoBrowserOrigin()) || slices.Contains(got, "-s3.allowedOrigins="+origins) {
		t.Errorf("a second command did not take its own origins: %q", got)
	}

	command[0] = "changed"
	environment := ServerEnvironment()
	environment["AWS_ACCESS_KEY_ID"] = "changed"
	if ServerCommand(origins)[0] == "changed" || ServerEnvironment()["AWS_ACCESS_KEY_ID"] != AccessKey() || ServerEnvironment()["AWS_SECRET_ACCESS_KEY"] != SecretKey() {
		t.Error("a caller changed the declared command or environment")
	}
}
