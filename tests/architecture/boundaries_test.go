// Package architecture_test keeps the module boundaries that the folder layout only suggests.
package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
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
			case isRoot && parts[1] != module:
				// A root may name another module's root, but not reach into its subpackages (checked above).
			case isRoot && len(parts) > 2 && parts[2] != "domain":
				t.Errorf("%s imports app/%s; a module's root package may import only its own domain", pkg, dep)
			}
		}
	}
}
