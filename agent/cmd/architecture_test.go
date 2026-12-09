package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

/*
 * This is a temporary helper that checks whether any package uses os.Exit or other ways to crash unpredictably.
 * I will replace it probably with something else that is more battle-tested.
 */

func TestProcessExitCallsAreLimitedToMainPackage(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not locate architecture test source")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), ".."))
	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && (entry.Name() == ".git" || entry.Name() == "bin" || entry.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		if file.Name.Name == "main" {
			return nil
		}

		imports := make(map[string]string, len(file.Imports))
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if spec.Name != nil {
				imports[spec.Name.Name] = importPath
			} else {
				imports[filepath.Base(importPath)] = importPath
			}
		}

		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := selector.X.(*ast.Ident)
			if !ok {
				return true
			}
			importPath := imports[pkg.Name]
			if isProcessExit(importPath, selector.Sel.Name) {
				t.Errorf("%s: process exit call %s.%s is only allowed in package main", fset.Position(call.Pos()), pkg.Name, selector.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(fmt.Errorf("scan Go source: %w", err))
	}
}

func isProcessExit(importPath, function string) bool {
	switch importPath {
	case "os":
		return function == "Exit"
	case "syscall":
		return function == "Exit"
	case "log":
		return function == "Fatal" || function == "Fatalf" || function == "Fatalln"
	default:
		return false
	}
}
