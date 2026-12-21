// Package architecture_test keeps the module boundaries that the folder layout only suggests.
package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const root = "../.."

// imports maps each package directory (like "modules/order/client") to the app packages it imports.
func imports(t *testing.T, dir string) map[string][]string {
	t.Helper()

	found := map[string][]string{}
	err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		rel = filepath.ToSlash(rel)
		for _, spec := range file.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			if after, ok := strings.CutPrefix(imported, "app/"); ok {
				found[rel] = append(found[rel], after)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestSharedCodeDoesNotDependOnModules(t *testing.T) {
	for pkg, deps := range imports(t, "shared") {
		for _, dep := range deps {
			if !strings.HasPrefix(dep, "shared/") {
				t.Errorf("%s imports app/%s; shared code may import only app/shared", pkg, dep)
			}
		}
	}
}

func TestModulesTalkOnlyThroughEachOthersRootPackage(t *testing.T) {
	for pkg, deps := range imports(t, "modules") {
		module := strings.Split(pkg, "/")[1]
		isRoot := pkg == "modules/"+module

		for _, dep := range deps {
			parts := strings.Split(dep, "/")
			switch {
			case parts[0] == "shared":
			case parts[0] != "modules":
				t.Errorf("%s imports app/%s; modules may import only app/shared and app/modules", pkg, dep)
			case parts[1] != module && len(parts) > 2:
				t.Errorf("%s imports app/%s; use the %s module's root package instead", pkg, dep, parts[1])
			case isRoot && (parts[1] != module || len(parts) != 3 || parts[2] != "domain"):
				t.Errorf("%s imports app/%s; a module's root package may import only its own domain", pkg, dep)
			}
		}
	}
}

// Calls between modules run one way, so any module can move to its own service (in any language) without a cycle:
// a module imports the roots of the modules it depends on, and hears back only through messages wired in listeners/.
// The one exception is the role table in auth/domain, which reads each module's permission names.
func TestModulesDependOnEachOtherWithoutACycle(t *testing.T) {
	uses := map[string]map[string]bool{}
	for pkg, deps := range imports(t, "modules") {
		if pkg == "modules/auth/domain" {
			continue
		}
		module := strings.Split(pkg, "/")[1]
		for _, dep := range deps {
			parts := strings.Split(dep, "/")
			if parts[0] == "modules" && parts[1] != module {
				if uses[module] == nil {
					uses[module] = map[string]bool{}
				}
				uses[module][parts[1]] = true
			}
		}
	}

	var visit func(module string, path []string)
	visit = func(module string, path []string) {
		for _, next := range slices.Sorted(maps.Keys(uses[module])) {
			if i := slices.Index(path, next); i >= 0 {
				t.Fatalf("modules depend on each other in a cycle: %s", strings.Join(slices.Concat(path[i:], []string{next}), " → "))
			}
			visit(next, append(slices.Clip(path), next))
		}
	}
	for _, module := range slices.Sorted(maps.Keys(uses)) {
		visit(module, []string{module})
	}
}

// What crosses a module boundary is plain data, so a module in another language can offer the same surface: a root
// package's exported functions, methods and types never mention its domain models.
func TestRootPackagesShowNoDomainModels(t *testing.T) {
	roots, err := filepath.Glob(filepath.Join(root, "modules", "*", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range roots {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		module := filepath.Base(filepath.Dir(path))
		for _, decl := range file.Decls {
			var name string
			var surface ast.Node
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				name, surface = decl.Name.Name, decl.Type
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if spec, ok := spec.(*ast.TypeSpec); ok && spec.Name.IsExported() {
						if leaked := domainTypeIn(spec.Type); leaked != "" {
							t.Errorf("modules/%s type %s holds %s; cross the boundary with plain data", module, spec.Name.Name, leaked)
						}
					}
				}
			}
			if surface == nil || !ast.IsExported(name) {
				continue
			}
			if leaked := domainTypeIn(surface); leaked != "" {
				t.Errorf("modules/%s func %s takes or returns %s; cross the boundary with plain data", module, name, leaked)
			}
		}
	}
}

// domainTypeIn returns the first domain.X that node mentions, or "".
func domainTypeIn(node ast.Node) string {
	found := ""
	ast.Inspect(node, func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok && found == "" {
			if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "domain" {
				found = "domain." + selector.Sel.Name
			}
		}

		return found == ""
	})

	return found
}
