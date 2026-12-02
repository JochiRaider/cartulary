// Package sqlcguard_test holds the SQLC boundary guard alone. It walks test
// support as well as the runtime trees, so its reads stay out of the keys of
// the other code-generation guards.
package sqlcguard_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/sourcecheck"
)

const sqlcImportPath = "github.com/JochiRaider/cartulary/internal/gen/sql"

func TestSQLCImportsStayBehindPersistenceAdapters(t *testing.T) {
	// SQLC is private to the owning persistence packages. Source-file splitting
	// and renaming within an owner must not change this architectural boundary.
	allowed := map[string]bool{
		"internal/modules/incidents":                   true,
		"internal/modules/workbook/startup/postgres":   true,
		"internal/modules/recovery":                    true,
		"internal/modules/reporting":                   true,
		"internal/modules/savedviews":                  true,
		"internal/modules/timeline":                    true,
		"internal/modules/timeline/workbookprojection": true,
	}

	var offenders []string
	// Every production Go file under cmd and internal but generated code.
	//cartulary:reads cmd internal/app internal/modules internal/platform internal/testutil
	scope := sourcecheck.GoFileScope{
		Roots:   []string{"cmd", "internal"},
		Exclude: func(name string) bool { return name == "internal/gen" },
	}
	scanned := 0
	err := sourcecheck.WalkGoFiles(os.DirFS(checkout.Root(t)), scope, func(name string, data []byte) error {
		scanned++
		sqlcAliases := sqlcImportAliases(t, name, data)
		if len(sqlcAliases) == 0 {
			return nil
		}
		if !allowed[path.Dir(name)] {
			offenders = append(offenders, name)
			return nil
		}
		if exportedDeclExposesSQLC(t, name, data, sqlcAliases) {
			offenders = append(offenders, name+" exposes sqlc types through an exported declaration")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan repository Go files: %v", err)
	}
	if scanned == 0 {
		t.Fatal("the SQLC scope contains no production Go files")
	}
	t.Logf("scanned %d production Go files", scanned)
	if len(offenders) > 0 {
		sort.Strings(offenders)
		t.Fatalf("SQLC imports must stay behind owner persistence adapters:\n%s", strings.Join(offenders, "\n"))
	}
}

func sqlcImportAliases(t *testing.T, filePath string, source []byte) map[string]bool {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), filePath, source, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse imports for %s: %v", filePath, err)
	}
	aliases := map[string]bool{}
	for _, importSpec := range parsed.Imports {
		importPath, err := strconv.Unquote(importSpec.Path.Value)
		if err != nil {
			t.Fatalf("unquote import in %s: %v", filePath, err)
		}
		if importPath != sqlcImportPath {
			continue
		}
		alias := "sqlc"
		if importSpec.Name != nil {
			alias = importSpec.Name.Name
		}
		aliases[alias] = true
	}
	return aliases
}

func exportedDeclExposesSQLC(t *testing.T, filePath string, source []byte, aliases map[string]bool) bool {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), filePath, source, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse file for %s: %v", filePath, err)
	}
	for _, decl := range parsed.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() && nodeReferencesSQLCAlias(d.Type, aliases) {
				return true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() && nodeReferencesSQLCAlias(s.Type, aliases) {
						return true
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name.IsExported() && nodeReferencesSQLCAlias(s.Type, aliases) {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func nodeReferencesSQLCAlias(node ast.Node, aliases map[string]bool) bool {
	if node == nil {
		return false
	}
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if found || child == nil {
			return false
		}
		selector, ok := child.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := selector.X.(*ast.Ident)
		if ok && aliases[ident.Name] {
			found = true
			return false
		}
		return true
	})
	return found
}
