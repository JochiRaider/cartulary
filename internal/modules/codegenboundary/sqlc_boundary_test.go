package codegenboundary_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

const (
	repoImportPrefix = "github.com/JochiRaider/cartulary/"
	sqlcImportPath   = repoImportPrefix + "internal/gen/sql"
)

func TestSQLCImportsStayBehindPersistenceAdapters(t *testing.T) {
	repoRoot := checkout.Root(t)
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
	for _, sourceRoot := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, sourceRoot), func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				switch filepath.ToSlash(path) {
				case filepath.ToSlash(filepath.Join(repoRoot, ".git")),
					filepath.ToSlash(filepath.Join(repoRoot, ".cartulary")),
					filepath.ToSlash(filepath.Join(repoRoot, "internal", "gen")),
					filepath.ToSlash(filepath.Join(repoRoot, "tmp")):
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}

			relPath, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			relPath = filepath.ToSlash(relPath)
			sqlcAliases := sqlcImportAliases(t, path)
			if len(sqlcAliases) == 0 {
				return nil
			}
			if !allowed[filepath.ToSlash(filepath.Dir(relPath))] {
				offenders = append(offenders, relPath)
				return nil
			}
			if exportedDeclExposesSQLC(t, path, sqlcAliases) {
				offenders = append(offenders, relPath+" exposes sqlc types through an exported declaration")
			}
			return nil
		})
		if err != nil {
			t.Fatalf("scan repository Go files: %v", err)
		}
	}
	if len(offenders) > 0 {
		sort.Strings(offenders)
		t.Fatalf("SQLC imports must stay behind owner persistence adapters:\n%s", strings.Join(offenders, "\n"))
	}
}

func sqlcImportAliases(t *testing.T, filePath string) map[string]bool {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), filePath, nil, parser.ImportsOnly)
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

func exportedDeclExposesSQLC(t *testing.T, filePath string, aliases map[string]bool) bool {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), filePath, nil, parser.ParseComments)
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
